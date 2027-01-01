package host

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/jagottsicher/switchboard/internal/mux"
	"github.com/jagottsicher/switchboard/internal/restore"
	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/state"
	"github.com/jagottsicher/switchboard/internal/tmux"
)

// Restorer is a host that can start its sessions again after it restarted. Local and Remote are;
// the host a guest sees is not.
type Restorer interface {
	// Restorable returns the sessions that ran before the host restarted and have not come back.
	Restorable() ([]restore.Entry, error)
	// Restore starts the restorable sessions named by keys, each a name or an old session ID,
	// or all if keys is empty, in the given size, and forgets them. Sessions without an agent come first, so that what
	// the agents need, such as a proxy, runs before them.
	Restore(names []string, size Size) ([]restore.Result, error)
	// Forget forgets the restorable sessions with the given names, or all if names is empty.
	Forget(names []string) error
}

var (
	_ Restorer = Local{}
	_ Restorer = (*Remote)(nil)
)

// Swappable for tests.
var (
	stuffText   = mux.Stuff
	readVisible = mux.Visible
	// shellReady is how long Restore waits for a new shell to show its prompt before it types.
	shellReady = 5 * time.Second
	promptPoll = 150 * time.Millisecond
)

func storeDir() (string, error) {
	store, err := state.Open("")
	if err != nil {
		return "", err
	}
	return store.Dir(), nil
}

func (Local) Restorable() ([]restore.Entry, error) {
	dir, err := storeDir()
	if err != nil {
		return nil, err
	}
	running, incomplete := listSessions()
	missing := mux.Missing(incomplete)
	if incomplete != nil && len(missing) == 0 {
		return nil, incomplete
	}
	pending, err := restore.Pending(dir, running)
	// Where nothing is known about what runs, nothing is started again.
	pending = slices.DeleteFunc(pending, func(e restore.Entry) bool { return slices.Contains(missing, e.In()) })
	if len(pending) == 0 && err == nil {
		err = incomplete
	}
	return pending, err
}

func (Local) Forget(names []string) error {
	dir, err := storeDir()
	if err != nil {
		return err
	}
	return restore.Forget(dir, names)
}

func (l Local) Restore(keys []string, size Size) ([]restore.Result, error) {
	dir, err := storeDir()
	if err != nil {
		return nil, err
	}
	// One restore at a time: a second one waits and then finds what the first started gone.
	unlock, err := restore.RunLock(dir)
	if err != nil {
		return nil, err
	}
	defer unlock()
	pending, err := l.Restorable()
	if err != nil {
		return nil, err
	}
	var out []restore.Result
	for _, e := range restore.Select(pending, keys, &out) {
		r := restoreOne(e, size)
		if r.Error == "" {
			if err := restore.Forget(dir, []string{e.ID}); err != nil {
				return append(out, r), err
			}
		}
		out = append(out, r)
	}
	return out, nil
}

// restoreOne starts e again under its old name, or with a number if that is taken.
func restoreOne(e restore.Entry, size Size) restore.Result {
	p := restore.PlanFor(e)
	r := restore.Result{Name: e.Name, Plan: p}
	var warnings []string
	if e.Windows > 1 {
		warnings = append(warnings, fmt.Sprintf("only the main window of %d was restored", e.Windows))
	}
	dir := p.Dir
	// A command is typed without Enter, to be checked first, where it may not do what it did:
	// in another directory, or when its arguments were not known exactly.
	enter := !e.Unquoted
	if d, err := expandHome(dir); err != nil || d == "" || !isDir(d) {
		if dir != "" {
			warnings = append(warnings, dir+" is gone, started in the home directory")
			enter = false
		}
		dir = "~"
	}
	if p.How == restore.StartShell && p.Command != "" && !enter {
		warnings = append(warnings, "the command was typed without Enter; check it and press Enter")
	}
	r.Warning = strings.Join(warnings, "; ")
	base := restoreName(e.Name)
	if e.Keep {
		if ok, id, err := continueIn(e, p); ok {
			if r.Session = id; err != nil {
				r.Error = err.Error()
			}
			return r
		}
	}
	at := place{in: e.In(), at: tmux.Place{Socket: e.Socket, Group: e.Group}}
	if e.Socket != "" && !isDir(filepath.Dir(e.Socket)) {
		at.at.Socket = "" // it was in a directory that is gone
	}
	var s screen.Session
	var err error
	if p.How == restore.StartAgent {
		s, err = startAgentNamed(base, at, dir, p.Command, e.Path, size)
	} else {
		s, err = startShellNamed(base, at, dir, size)
		if err == nil && p.Command != "" {
			waitForPrompt(s.ID)
			err = stuffText(s.ID, 0, p.Command, enter)
		}
	}
	if err != nil {
		r.Error = err.Error()
		return r
	}
	r.Session = s.ID
	return r
}

// continueIn types the command of p into the terminal of herdr-core that e ran in, if that is there
// again with an empty shell. It reports whether it is: herdr-core brings back the terminals the user
// wanted to keep, but not every agent in them.
func continueIn(e restore.Entry, p restore.Plan) (ok bool, id string, err error) {
	list, err := listSessions()
	if err != nil {
		return false, "", nil
	}
	s, ok := e.Back(list)
	if !ok || p.How != restore.StartAgent {
		return false, "", nil
	}
	if waits, err := shellIdle(s.ID, true, 0); err != nil || !waits {
		return false, "", nil
	}
	// As at a restart: typed out, the command would lose its proxy, and show its variables.
	r := restore.Relaunch{Session: s.ID, Dir: e.Dir, Command: AgentCommand(p.Command)}
	if r.Args, err = agentRun(r.Command, e.Path); err != nil {
		return true, s.ID, err
	}
	if err := proxyReady(r.Args); err != nil {
		return true, s.ID, err
	}
	exe, err := executable()
	if err != nil {
		return true, s.ID, err
	}
	dir, err := storeDir()
	if err != nil {
		return true, s.ID, err
	}
	path, err := r.Write(dir)
	if err != nil {
		return true, s.ID, err
	}
	waitForPrompt(s.ID)
	if err := stuffText(s.ID, 0, " "+restore.Join([]string{exe, "relaunch", path}), true); err != nil {
		os.Remove(path)
		return true, s.ID, err
	}
	return true, s.ID, nil
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// waitForPrompt waits until the shell in a new session shows something and its screen has stopped
// changing for a moment: its prompt. Some shells print a notice first and only then set up the
// terminal, which drops what was typed before, as bash does on macOS.
func waitForPrompt(id string) {
	deadline := time.Now().Add(shellReady)
	last, same := "", 0
	for time.Now().Before(deadline) {
		lines, err := readVisible(id, 0)
		shown := strings.TrimSpace(strings.Join(lines, "\n"))
		switch {
		case err != nil || shown == "":
			same = 0
		case shown == last:
			if same++; same >= 3 {
				return
			}
		default:
			same = 0
		}
		last = shown
		time.Sleep(promptPoll)
	}
}

// restoreName returns the name for a restored session: the old one, with the characters that a
// new name must not contain replaced. Sessions started by hand often have names such as
// "pts-0.host".
func restoreName(old string) string {
	name := cleanName(old)
	if screen.ValidateName(name) != nil {
		// Digits only, or nothing left: let the directory name it.
		return ""
	}
	return name
}
