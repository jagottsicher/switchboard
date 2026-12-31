// Package restore remembers the screen sessions of this machine, so that they can be started
// again after the machine restarted. screen sessions do not survive a restart: without this,
// every agent has to be started again by hand, in the right directory and with the right
// command.
//
// One file in the state directory holds the sessions that run now (live) and those that ran
// before the last restart and have not come back yet (pending). Whenever switchboard lists the
// sessions, it records what runs in each of them. When it finds that the machine restarted since
// the last time, the live sessions become pending. A session that ends while the machine keeps
// running has been ended on purpose and is forgotten.
package restore

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/sessions"
	"github.com/jagottsicher/switchboard/internal/state"
)

// Entry is what is known about one session: enough to start it again.
type Entry struct {
	// ID is the screen ID the session had, Name its name.
	ID   string `json:"id"`
	Name string `json:"name"`
	// Dir is the working directory of what ran in the session.
	Dir string `json:"dir,omitempty"`
	// Command is the command line that ran in the main window, empty for a shell alone.
	Command string `json:"command,omitempty"`
	// Shell tells that Command ran in an interactive shell, which is started first.
	Shell bool `json:"shell,omitempty"`
	// Unquoted tells that Command is the line ps shows, with its arguments not quoted, so it
	// may not be the command that ran.
	Unquoted bool `json:"unquoted,omitempty"`
	// Agent marks a session that runs an agent; AgentSession is the agent's own session ID.
	Agent        bool   `json:"agent,omitempty"`
	AgentSession string `json:"agent_session,omitempty"`
	// Windows is the number of windows of the session. Only the main window is restored.
	Windows int `json:"windows,omitempty"`
	// PID is the process of Command, where the processes could be read.
	PID int `json:"pid,omitempty"`
	// Seen is when the session was last seen running.
	Seen time.Time `json:"seen"`
}

// file is the content of the restore file.
type file struct {
	// Boot identifies the start of the machine the live sessions belong to.
	Boot string `json:"boot"`
	// Scanned is when the processes of the live sessions were last read.
	Scanned time.Time `json:"scanned,omitzero"`
	Live    []Entry   `json:"live,omitempty"`
	Pending []Entry   `json:"pending,omitempty"`
}

// Swappable for tests.
var (
	now         = time.Now
	currentBoot = bootKey
	hostName    = func() string { h, _ := os.Hostname(); return h }
)

// rescan is how often the processes of unchanged sessions are read again, for a command or a
// directory that changed.
var rescan = time.Minute

// path returns the restore file of this machine in dir. It carries the name of the machine, so
// that machines that share their home directory keep their own.
func path(dir string) string { return filepath.Join(dir, "restore-"+fileHost()+".json") }

// Path returns the restore file of this machine in the state directory dir.
func Path(dir string) string { return path(dir) }

func fileHost() string {
	h := strings.Map(func(r rune) rune {
		if r == '/' || r <= ' ' {
			return '-'
		}
		return r
	}, hostName())
	if h == "" {
		return "local"
	}
	return h
}

// Dirs returns the working directory of each live session by its screen ID, as last observed.
func Dirs(dir string) map[string]string {
	out := map[string]string{}
	for _, e := range read(dir).Live {
		if e.Dir != "" {
			out[e.ID] = e.Dir
		}
	}
	return out
}

// read returns the content of the restore file without taking its lock, for a decision that
// update makes again under the lock.
func read(dir string) file {
	var f file
	if data, err := os.ReadFile(path(dir)); err == nil {
		_ = json.Unmarshal(data, &f)
	}
	return f
}

// update reads the file in dir under its lock, lets fn change it, and writes it back if it
// changed. Before fn, it applies a restart of the machine: when the boot differs from the one
// the live sessions belong to, they become pending.
func update(dir string, fn func(f *file)) (file, error) {
	unlock, err := state.LockFile(strings.TrimSuffix(path(dir), ".json") + ".lock")
	if err != nil {
		return file{}, err
	}
	defer unlock()
	var f file
	data, err := os.ReadFile(path(dir))
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return file{}, err
	default:
		// A damaged file must not stop the listing; it is written anew.
		_ = json.Unmarshal(data, &f)
	}
	before, _ := json.Marshal(f)
	if boot := currentBoot(); boot != "" && boot != f.Boot {
		if f.Boot != "" {
			f.Pending = merge(f.Pending, f.Live)
		}
		f.Boot, f.Live, f.Scanned = boot, nil, time.Time{}
	}
	fn(&f)
	after, err := json.Marshal(f)
	if err != nil {
		return f, err
	}
	if string(after) == string(before) {
		return f, nil
	}
	out, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return f, err
	}
	return f, state.WriteAtomic(path(dir), append(out, '\n'))
}

// merge adds the entries of newer to older; an entry of newer replaces one of the same name.
func merge(older, newer []Entry) []Entry {
	out := slices.DeleteFunc(slices.Clone(older), func(o Entry) bool {
		return slices.ContainsFunc(newer, func(n Entry) bool { return n.Name == o.Name })
	})
	return append(out, newer...)
}

// dropRunning removes the pending entries whose name runs again: they are back. Names that screen
// gives by default, such as "pts-0.host", do not count: the next screen started on the same
// terminal gets the same name without being the same session.
func dropRunning(f *file, running []screen.Session) {
	f.Pending = slices.DeleteFunc(f.Pending, func(e Entry) bool {
		if strings.Contains(e.Name, ".") {
			return false
		}
		return slices.ContainsFunc(running, func(s screen.Session) bool {
			return s.Name == e.Name && s.State != screen.StateDead
		})
	})
}

// Observe records the sessions in infos, the result of a successful listing of this machine, as
// the live sessions. It reads the processes of the sessions when the set of sessions changed and
// otherwise at most every minute; in between, it only takes over what the agents reported. The
// processes are read before the file is locked, so that the hooks of agents, which update the
// file too, never wait for ps or lsof.
func Observe(dir string, infos []sessions.Info) error {
	running := make([]screen.Session, 0, len(infos))
	for _, i := range infos {
		running = append(running, i.Session)
	}
	last := read(dir)
	known := map[string]bool{}
	for _, e := range last.Live {
		known[e.ID] = true
	}
	scan := now().Sub(last.Scanned) >= rescan
	for _, i := range infos {
		if !known[i.ID] && i.State != screen.StateDead {
			scan = true
		}
	}
	var fresh map[string]Entry
	if scan {
		procs, err := listProcs()
		if err != nil {
			state.LogError(dir, "restore: reading the processes: "+err.Error())
		} else {
			fresh = map[string]Entry{}
			for _, i := range infos {
				if i.State != screen.StateDead {
					fresh[i.ID] = entryFor(i, procs, true)
				}
			}
		}
	}
	_, err := update(dir, func(f *file) {
		dropRunning(f, running)
		old := map[string]Entry{}
		for _, e := range f.Live {
			old[e.ID] = e
		}
		if fresh != nil {
			f.Scanned = now()
		}
		live := make([]Entry, 0, len(infos))
		for _, i := range infos {
			if i.State == screen.StateDead {
				continue
			}
			e, ok := fresh[i.ID]
			if !ok {
				if e, ok = old[i.ID]; !ok {
					e = entryFor(i, nil, false)
				}
			}
			withAgent(&e, i)
			e.ID, e.Name = i.ID, i.Name
			if _, scanned := fresh[i.ID]; scanned || e.Seen.IsZero() {
				e.Seen = now()
			}
			live = append(live, e)
		}
		f.Live = live
	})
	return err
}

// withAgent takes over what the agent of a session reported: its own session ID, its directory
// and the command switchboard started it with, which carries environment variables that the
// process list does not show.
func withAgent(e *Entry, i sessions.Info) {
	// An agent that runs without reporting, as in a session started by hand before its hooks
	// were set up, is known by its program.
	rec := i.Agent
	exited := i.Status == state.StatusExited || (rec != nil && rec.Status == state.StatusExited)
	e.Agent = (i.IsAgent() && !exited) || startsAgent(e.Command)
	if rec == nil || !rec.Agent || exited {
		return
	}
	if rec.AgentSession != "" {
		e.AgentSession = rec.AgentSession
	}
	if rec.Cwd != "" {
		e.Dir = rec.Cwd
	}
	// What switchboard started may have ended since, and the user started the agent again in the
	// shell that was left, with other options or through another proxy. Then what runs counts.
	if rec.Command != "" && (!e.Shell || e.Command == "" || (rec.CommandPID != 0 && rec.CommandPID == e.PID)) {
		e.Command, e.Shell, e.Unquoted = rec.Command, false, false
	}
}

// Touch updates the live entry of session from the record an agent's hook just wrote, so that
// the agent's session ID and directory stay current while no overview runs. It never adds a
// session; the next listing does that.
func Touch(dir, session string, rec state.Record) error {
	if _, err := os.Stat(path(dir)); err != nil {
		return nil
	}
	// Hooks fire on every tool call, and nearly always nothing changes. Only a change takes the
	// lock and works out the boot, which runs ps where there is no /proc. What is read here
	// without the lock is checked again under it.
	if !touchChanges(read(dir), session, rec) {
		return nil
	}
	_, err := update(dir, func(f *file) {
		for k := range f.Live {
			if f.Live[k].ID == session {
				withAgent(&f.Live[k], sessions.Info{Agent: &rec, Status: rec.Status})
			}
		}
	})
	return err
}

// touchChanges reports whether Touch would change a live entry of f.
func touchChanges(f file, session string, rec state.Record) bool {
	for _, e := range f.Live {
		if e.ID != session {
			continue
		}
		changed := e
		withAgent(&changed, sessions.Info{Agent: &rec, Status: rec.Status})
		if !reflect.DeepEqual(changed, e) {
			return true
		}
	}
	return false
}

// Pending returns the sessions that ran before the machine restarted and have not come back,
// given the sessions that run now.
func Pending(dir string, running []screen.Session) ([]Entry, error) {
	f, err := update(dir, func(f *file) { dropRunning(f, running) })
	return f.Pending, err
}

// Waiting returns what Pending does, but only reads the file: it neither waits for its lock nor
// records a restart of the machine that nobody has noticed yet.
func Waiting(dir string, running []screen.Session) []Entry {
	f := read(dir)
	if boot := currentBoot(); boot != "" && boot != f.Boot && f.Boot != "" {
		f.Pending, f.Live = merge(f.Pending, f.Live), nil
	}
	dropRunning(&f, running)
	return f.Pending
}

// Forget removes the pending entries named by keys, each the name or the old ID of a session, or
// all if keys is empty.
func Forget(dir string, keys []string) error {
	_, err := update(dir, func(f *file) {
		f.Pending = slices.DeleteFunc(f.Pending, func(e Entry) bool {
			return len(keys) == 0 || slices.Contains(keys, e.Name) || slices.Contains(keys, e.ID)
		})
	})
	return err
}

// RunLock takes the lock that one restore holds from reading the pending sessions until it has
// forgotten those it started, so that two restores never start the same session twice.
func RunLock(dir string) (func(), error) {
	return state.LockFile(strings.TrimSuffix(path(dir), ".json") + ".run.lock")
}
