// Package mux is the one place that knows in which terminal multiplexer a session runs: it offers
// what switchboard needs of GNU screen and of tmux, and hands each call to the right one. IDs have
// the same form for both, see package tmux.
package mux

import (
	"errors"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jagottsicher/switchboard/internal/detect"
	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/tmux"
)

// ErrNoneInstalled says that there is neither screen nor tmux.
var ErrNoneInstalled = errors.New("neither GNU screen nor tmux is installed or in PATH")

// screens holds the IDs that screen listed last in this process, so that calls for them need not
// ask tmux.
var screens sync.Map

func init() {
	tmux.OtherNames = func() (names []string) {
		list, _ := screen.List()
		for _, s := range list {
			if s.State != screen.StateDead {
				names = append(names, s.Name)
			}
		}
		return names
	}
}

// ErrIncomplete comes with a list that lacks the panes of a tmux that hangs. Sessions that are
// missing from it may well be running.
var ErrIncomplete = tmux.ErrNoAnswer

// List lists the screen sessions and the tmux panes that run agents. That one of the two is not
// installed is no error. With ErrIncomplete, the list holds what is known.
func List() ([]screen.Session, error) {
	list, err := screen.List()
	if err != nil && !errors.Is(err, screen.ErrNotInstalled) {
		return nil, err
	}
	if err != nil && !tmux.Installed() {
		return nil, ErrNoneInstalled
	}
	for _, s := range list {
		screens.Store(s.ID, true)
	}
	panes, err := tmux.List()
	return append(list, panes...), err
}

// Discover finds the agents that run in tmux and have not reported themselves, by their screens.
func Discover() {
	tmux.Tidy()
	tmux.Discover(func(lines []string) bool { _, ok := detect.Detect(lines); return ok })
}

// pane returns the pane of tmux that session id is, if it is one.
func pane(id string) (tmux.Pane, bool) {
	if _, ok := screens.Load(id); ok {
		return tmux.Pane{}, false
	}
	return tmux.Find(id)
}

// Find lists the sessions and resolves query.
func Find(query string) (screen.Session, error) {
	list, incomplete := List()
	if incomplete != nil && !errors.Is(incomplete, ErrIncomplete) {
		return screen.Session{}, incomplete
	}
	s, err := screen.Resolve(list, query)
	if err != nil && incomplete != nil {
		return s, incomplete
	}
	return s, err
}

// Visible reads the visible lines of a session. For a pane of tmux, window means nothing here and
// in all other calls.
func Visible(id string, window int) ([]string, error) {
	if p, ok := pane(id); ok {
		return p.Visible()
	}
	return screen.Visible(id, window)
}

// Hardcopy is Visible with the scrollback.
func Hardcopy(id string, window int) ([]string, error) {
	if p, ok := pane(id); ok {
		return p.Hardcopy()
	}
	return screen.Hardcopy(id, window)
}

// Snapshot is Visible with the colors.
func Snapshot(id string, window int) ([]string, error) {
	if p, ok := pane(id); ok {
		return p.Snapshot()
	}
	return screen.Snapshot(id, window)
}

// Stuff types text into a session and presses Enter if enter is set, see screen.Stuff.
func Stuff(id string, window int, text string, enter bool) error {
	if _, ok := pane(id); ok {
		defer screen.LockSend(id)()
		// Looked up again: the pane may have changed while another sender typed.
		p, ok := pane(id)
		if !ok {
			return errors.New("the pane has closed; nothing was typed")
		}
		return p.Type(text, enter, screen.EnterPause)
	}
	return screen.Stuff(id, window, text, enter)
}

// Free returns why nothing can be typed into a session now, or nil.
func Free(id string) error {
	if p, ok := pane(id); ok {
		return p.Free()
	}
	return nil
}

// ToggleMouse switches the mouse tracking of a session, see screen.ToggleMouse. tmux passes mouse
// reports on whole, and has its own switch for them.
func ToggleMouse(id string, window int) (bool, error) {
	if _, ok := pane(id); ok {
		return false, errors.New("in tmux, use its option mouse instead (set -g mouse on or off)")
	}
	return screen.ToggleMouse(id, window)
}

// Resize gives the window of a screen session a size. Panes of tmux get theirs when they start.
func Resize(id string, window, cols, rows int) error {
	if _, ok := pane(id); ok {
		return nil
	}
	return screen.Resize(id, window, cols, rows)
}

// AttachCmd returns the command that attaches the terminal of the caller to a session.
func AttachCmd(id string) *exec.Cmd {
	if p, ok := pane(id); ok {
		args := p.AttachArgs()
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Env = without(os.Environ(), "STY") // the agent's own business is none of the client's
		return cmd
	}
	args := screen.FitAttachArgs(id)
	if _, err := exec.LookPath("screen"); err != nil {
		// Let the command fail with the name of what is missing, not somewhere in the shell.
		args = screen.AttachArgs(id)
	}
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Env = screen.AttachEnv()
	return cmd
}

func without(env []string, name string) []string {
	var out []string
	for _, e := range env {
		if !strings.HasPrefix(e, name+"=") {
			out = append(out, e)
		}
	}
	return out
}

// New starts command in a new detached session, in tmux if inTmux is set.
func New(inTmux bool, name, dir string, command []string, cols, rows int) (screen.Session, error) {
	// screen.New looks among its own.
	others, _ := tmux.List()
	if inTmux {
		if list, err := List(); err == nil || errors.Is(err, ErrIncomplete) {
			others = list
		}
	}
	for _, s := range others {
		if s.Name == name && s.State != screen.StateDead {
			return screen.Session{}, &screen.NameTakenError{Name: name, ID: s.ID}
		}
	}
	if inTmux {
		return tmux.New(name, dir, command, cols, rows)
	}
	return screen.New(name, dir, command)
}

// UseTmux decides where a new session starts: setting is "screen", "tmux" or "" for screen where a
// usable one is installed and tmux elsewhere. The screen that macOS brings along is from 2006.
func UseTmux(setting string) bool {
	if setting != "" {
		return setting == tmux.Backend
	}
	return tmux.Installed() && !screen.Usable()
}

// Own returns the ID of the session a process with the given environment runs in, or "". Of the
// panes of tmux, only those that run agents are sessions.
func Own(getenv func(string) string) string { return own(getenv, false) }

// Claim is Own for what an agent calls, such as its hooks: a pane of tmux is a
// session from then on.
func Claim(getenv func(string) string) string { return own(getenv, true) }

// A server
// of tmux that was started inside screen hands $STY on to its panes, and a screen session started
// inside tmux gets $TMUX. With both set, the one closer among the parents of this process counts.
func own(getenv func(string) string, claim bool) string {
	get := func(name string) string {
		if v := getenv(name); !strings.HasPrefix(v, "$") {
			return v
		}
		return "" // the settings of an agent named a variable that is not set
	}
	sty, id := get("STY"), get("TMUX_PANE")
	socket, _, _ := strings.Cut(get("TMUX"), ",")
	if socket == "" || id == "" {
		return sty
	}
	if sty == "" {
		return tmux.Own(socket, id, claim)
	}
	panePID := tmux.PID(socket, id)
	screenPID, _, _ := strings.Cut(sty, ".")
	pid := os.Getppid()
	for range 64 {
		if pid <= 1 {
			break
		}
		switch strconv.Itoa(pid) {
		case screenPID:
			return sty
		case panePID:
			return tmux.Own(socket, id, claim)
		}
		pid = parent(pid)
	}
	return sty
}

// parent returns the parent of process pid, or 0. Swappable for tests.
var parent = func(pid int) int {
	if data, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat"); err == nil {
		if f := strings.Fields(string(data[strings.LastIndexByte(string(data), ')')+1:])); len(f) > 1 {
			n, _ := strconv.Atoi(f[1])
			return n
		}
	}
	cmd := exec.Command("ps", "-o", "ppid=", "-p", strconv.Itoa(pid))
	cmd.WaitDelay = time.Second
	out, _ := cmd.Output()
	n, _ := strconv.Atoi(strings.TrimSpace(string(out)))
	return n
}
