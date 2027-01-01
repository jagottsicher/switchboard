package host

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/jagottsicher/switchboard/internal/answer"
	"github.com/jagottsicher/switchboard/internal/gitinfo"
	"github.com/jagottsicher/switchboard/internal/herdr"
	"github.com/jagottsicher/switchboard/internal/mux"
	"github.com/jagottsicher/switchboard/internal/restore"
	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/sessions"
	"github.com/jagottsicher/switchboard/internal/state"
	"github.com/jagottsicher/switchboard/internal/talk"
	"github.com/jagottsicher/switchboard/internal/tmux"
)

// Local is this machine.
type Local struct {
	// Self is the session switchboard runs in, if any. Its screen is not read.
	Self string
	// ObserveInBackground makes List record the running sessions for restore in the background,
	// so that a slow ps or lsof never holds up the list. Processes that list again and again, such
	// as the overview and serve, set it; for one-off commands the record is written before List
	// returns, as the process may end right after. While one observation runs, lists do not start
	// another; the next list after it catches up.
	ObserveInBackground bool
}

// NewLocal returns this machine, with Self taken from the environment.
func NewLocal() Local { return Local{Self: mux.Own(os.Getenv)} }

func (Local) Name() string { return "" }

// User returns the user switchboard runs as on this machine.
func (Local) User() string { return CurrentUser() }

// CurrentUser returns the name of the user this process runs as, or "" if it cannot be found.
func CurrentUser() string {
	if u, err := user.Current(); err == nil && u.Username != "" {
		return u.Username
	}
	return os.Getenv("USER")
}

func (l Local) List() (sessions.Listing, error) {
	store, err := state.Open("")
	if err != nil {
		return sessions.Listing{}, err
	}
	listed := time.Now()
	list, err := sessions.Collect(store, sessions.Options{Prune: true, Detect: true, Self: l.Self, Running: restore.Agents})
	if err == nil {
		// The mailboxes of ended sessions go with their records.
		if ts, terr := talk.Open(store.Dir()); terr == nil {
			alive := map[string]bool{}
			for _, s := range list.Sessions {
				alive[s.ID] = true
			}
			if !list.Incomplete {
				ts.Prune(alive, listed)
			}
			if teams, err := talk.CurrentTeams(); err == nil {
				sessions.AddReach(list.Sessions, ts, teams)
			}
		}
		// Remember what runs, to start it again after a restart.
		observe(store.Dir(), list.Sessions, list.Missing, l.ObserveInBackground)
		addGit(store.Dir(), list.Sessions)
	}
	return list, err
}

var (
	observeMu sync.Mutex
	// observeDone is closed when the observation in the background ends; nil while none runs.
	observeDone chan struct{}
	// Replaced in tests.
	observeSessions = restore.Observe
	observeTmux     = restore.ObserveTmux
	observeHerdr    = restore.ObserveHerdr
)

// observe records infos for restore, in the background if background is set.
func observe(dir string, infos []sessions.Info, missing []string, background bool) {
	record := func(infos []sessions.Info) {
		in := func(backend string) []sessions.Info {
			return slices.DeleteFunc(slices.Clone(infos), func(s sessions.Info) bool { return s.Backend != backend })
		}
		err := observeSessions(dir, in(""))
		// What does not answer would look like agents that were closed.
		if !slices.Contains(missing, tmux.Backend) {
			err = errors.Join(err, observeTmux(dir, in(tmux.Backend)))
		}
		if !slices.Contains(missing, herdr.Backend) {
			err = errors.Join(err, observeHerdr(dir, in(herdr.Backend)))
		}
		if err != nil {
			state.LogError(dir, "restore: "+err.Error())
		}
	}
	if !background {
		record(infos)
		return
	}
	observeMu.Lock()
	if observeDone != nil {
		observeMu.Unlock()
		return
	}
	done := make(chan struct{})
	observeDone = done
	observeMu.Unlock()
	infos = slices.Clone(infos)
	go func() {
		defer func() {
			observeMu.Lock()
			observeDone = nil
			observeMu.Unlock()
			close(done)
		}()
		record(infos)
	}()
}

// WaitObservations waits up to d for a recording for restore that runs in the background, so that
// a process about to end, such as serve after a single list, does not cut it off. It reports
// whether the recording finished in time.
func WaitObservations(d time.Duration) bool {
	observeMu.Lock()
	done := observeDone
	observeMu.Unlock()
	if done == nil {
		return true
	}
	select {
	case <-done:
		return true
	case <-time.After(d):
		return false
	}
}

// gitCache keeps the git state of the sessions' directories between lists, so that git runs at
// most every few seconds per directory and never holds up the list for long.
var gitCache gitinfo.Cache

// addGit sets the git state of each session whose directory is known: the one its agent reported,
// or else the one last seen for the restore file.
func addGit(stateDir string, infos []sessions.Info) {
	var observed map[string]string
	dirs := make([]string, len(infos))
	for i, s := range infos {
		if s.Agent != nil && s.Agent.Cwd != "" {
			dirs[i] = s.Agent.Cwd
			continue
		}
		if observed == nil {
			observed = restore.Dirs(stateDir)
		}
		dirs[i] = observed[s.ID]
	}
	got := gitCache.Lookup(dirs)
	for i := range infos {
		if g, ok := got[dirs[i]]; ok {
			infos[i].Git = &g
		}
	}
}

func (Local) Find(query string) (screen.Session, int, error) {
	s, err := mux.Find(query)
	if err != nil {
		return s, 0, err
	}
	if store, err := state.Open(""); err == nil {
		if rec, ok, _ := store.Get(s.ID); ok && rec.Window != "" {
			if w, err := strconv.Atoi(rec.Window); err == nil {
				return s, w, nil
			}
		}
	}
	return s, 0, nil
}

func (Local) Hardcopy(id string, window int, scrollback bool) ([]string, error) {
	if scrollback {
		return mux.Hardcopy(id, window)
	}
	return mux.Visible(id, window)
}

func (Local) Snapshot(id string, window int) ([]string, error) {
	return mux.Snapshot(id, window)
}

func (Local) Stuff(id string, window int, text string, enter bool) error {
	return mux.Stuff(id, window, text, enter)
}

func (Local) ToggleMouse(id string, window int) (bool, error) {
	return mux.ToggleMouse(id, window)
}

// MarkUsed stores that id was just attached to and worked in by hand.
func (Local) MarkUsed(id string) error {
	store, err := state.Open("")
	if err != nil {
		return err
	}
	return store.MarkUsed(id, state.Now())
}

func (Local) ReadDialog(id string, window int) (answer.Dialog, error) {
	return answer.Read(id, window)
}

func (Local) SendChoice(id string, window, n int, label, fingerprint string) error {
	return answer.Send(id, window, n, label, fingerprint)
}

func (Local) SendText(id string, window, n int, label, fingerprint, text string) error {
	return answer.SendText(id, window, n, label, fingerprint, text)
}

func (Local) Start(dir, command string, size Size) (screen.Session, error) {
	return startAgent(dir, command, size)
}

func (Local) StartShell(dir string, size Size) (screen.Session, error) {
	return startShell(dir, size)
}

func (Local) CompleteDir(prefix string) ([]string, error) {
	return completeDir(prefix)
}

func (Local) PutFile(id string, _ int, name string, data []byte) (string, error) {
	dir := ""
	if store, err := state.Open(""); err == nil {
		if rec, ok, _ := store.Get(id); ok {
			dir = rec.Cwd
		}
	}
	if dir == "" || !isDir(dir) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("no working directory known for %s, and no home directory: %w", id, err)
		}
		dir = home
	}
	return writeUploadedFile(dir, name, data)
}

// maxHistory is how many events History returns.
const maxHistory = 2000

func (Local) History(id string) ([]state.Event, error) {
	store, err := state.Open("")
	if err != nil {
		return nil, err
	}
	return store.Events(id, maxHistory)
}

func (Local) AttachCmd(id string) *exec.Cmd { return mux.AttachCmd(id) }

func (Local) Close() error { return nil }
