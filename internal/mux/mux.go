// Package mux is the one place that knows in which terminal multiplexer a session runs: it offers
// what switchboard needs of GNU screen, of tmux and of herdr-core, and hands each call to the right one.
// IDs have the same form for all, see package tmux.
package mux

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jagottsicher/switchboard/internal/detect"
	"github.com/jagottsicher/switchboard/internal/herdr"
	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/state"
	"github.com/jagottsicher/switchboard/internal/tmux"
)

// ErrNoneInstalled says that there is nothing that sessions could run in.
var ErrNoneInstalled = errors.New("neither GNU screen nor tmux nor herdr-core is installed or in PATH")

// screens holds the IDs that screen listed last in this process, so that calls for them need not
// ask tmux.
var screens sync.Map

func init() {
	tmux.OtherNames = func() []string { return append(screenNames(), names(herdr.List())...) }
	herdr.OtherNames = func() []string { return append(screenNames(), names(tmux.List())...) }
}

func screenNames() []string { return names(screen.List()) }

func names(list []screen.Session, _ error) (names []string) {
	for _, s := range list {
		if s.State != screen.StateDead {
			names = append(names, s.Name)
		}
	}
	return names
}

// ErrIncomplete comes with a list that lacks the agents of a tmux or herdr-core that does not answer.
// Sessions that are missing from it may well be running.
var ErrIncomplete = errors.New("something that runs agents did not answer")

// incomplete is the reason for an ErrIncomplete.
type incomplete struct {
	error
	backends []string
}

func (incomplete) Is(target error) bool { return target == ErrIncomplete }
func (i incomplete) Unwrap() error      { return i.error }

// asIncomplete returns an ErrIncomplete if asking tmux or herdr-core failed, and otherwise nil.
func asIncomplete(inTmux, inHerdr error) error {
	var missing []string
	if inTmux != nil {
		missing = append(missing, tmux.Backend)
	}
	if inHerdr != nil {
		missing = append(missing, herdr.Backend)
	}
	if missing == nil {
		return nil
	}
	return incomplete{errors.Join(inTmux, inHerdr), missing}
}

// Missing returns the backends of which an ErrIncomplete lacks agents.
func Missing(err error) []string {
	var i incomplete
	errors.As(err, &i)
	return i.backends
}

// List lists the screen sessions, and the tmux panes and terminals of herdr-core that run agents. That
// one of them is not installed is no error. With ErrIncomplete, the list holds what is known.
func List() ([]screen.Session, error) {
	list, err := screen.List()
	if err != nil && !errors.Is(err, screen.ErrNotInstalled) {
		return nil, err
	}
	if err != nil && !tmux.Installed() && !herdr.Installed() {
		return nil, ErrNoneInstalled
	}
	for _, s := range list {
		screens.Store(s.ID, true)
	}
	inTmux, terr := tmux.List()
	inHerdr, herr := herdr.List()
	for _, p := range append(inTmux, inHerdr...) {
		panes.Store(strconv.Itoa(p.PID), p.Backend)
	}
	return append(append(list, inTmux...), inHerdr...), asIncomplete(terr, herr)
}

// Discover finds the agents that run in tmux or herdr-core and have not reported themselves, by their
// screens.
func Discover() {
	isAgent := func(lines []string) bool { _, ok := detect.Detect(lines); return ok }
	tmux.Tidy()
	tmux.Discover(isAgent)
	herdr.Discover(isAgent)
}

// panes holds what the panes of tmux and terminals of herdr-core that were listed in this process run
// in, by PID: one that is gone must not be taken for a session of screen.
var panes sync.Map

// pane is a session that does not run in screen.
type pane interface {
	Visible() ([]string, error)
	Hardcopy() ([]string, error)
	Snapshot() ([]string, error)
	Type(text string, enter bool, pause func()) error
	AttachCmd() *exec.Cmd
	ViewArgs() []string
}

// find returns the pane of tmux or the terminal of herdr-core that session id is, or nil if it is one
// of screen.
func find(id string) (pane, error) {
	if _, ok := screens.Load(id); ok {
		return nil, nil
	}
	pid, _, _ := strings.Cut(id, ".")
	backend, known := panes.Load(pid)
	var terr, herr error
	if !known || backend == tmux.Backend {
		p, ok, err := tmux.Find(id)
		if ok {
			return p, nil
		}
		terr = err
	}
	if !known || backend == herdr.Backend {
		t, ok, err := herdr.Find(id)
		if ok {
			return t, nil
		}
		herr = err
	}
	if err := asIncomplete(terr, herr); err != nil {
		return nil, err
	}
	if known {
		return nil, fmt.Errorf("%s has closed in %s", id, backend)
	}
	return nil, nil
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

// Visible reads the visible lines of a session. Outside of screen, window means nothing
// here and in all other calls.
func Visible(id string, window int) ([]string, error) {
	if p, err := find(id); err != nil {
		return nil, err
	} else if p != nil {
		return p.Visible()
	}
	return screen.Visible(id, window)
}

// Hardcopy is Visible with the scrollback.
func Hardcopy(id string, window int) ([]string, error) {
	if p, err := find(id); err != nil {
		return nil, err
	} else if p != nil {
		return p.Hardcopy()
	}
	return screen.Hardcopy(id, window)
}

// Snapshot is Visible with the colors.
func Snapshot(id string, window int) ([]string, error) {
	if p, err := find(id); err != nil {
		return nil, err
	} else if p != nil {
		return p.Snapshot()
	}
	return screen.Snapshot(id, window)
}

// Stuff types text into a session and presses Enter if enter is set, see screen.Stuff.
func Stuff(id string, window int, text string, enter bool) error {
	if p, err := find(id); err != nil {
		return fmt.Errorf("nothing was typed: %w", err)
	} else if p != nil {
		defer screen.LockSend(id)()
		// Looked up again: the pane may have changed while another sender typed.
		p, err := find(id)
		if p == nil || err != nil {
			return errors.Join(errors.New("the session has closed; nothing was typed"), err)
		}
		return p.Type(text, enter, screen.EnterPause)
	}
	return screen.Stuff(id, window, text, enter)
}

// Free returns why nothing can be typed into a session now, or nil.
func Free(id string) error {
	p, err := find(id)
	if p, ok := p.(tmux.Pane); ok {
		return p.Free()
	}
	return err
}

// ToggleMouse switches the mouse tracking of a session, see screen.ToggleMouse. tmux passes mouse
// reports on whole, and has its own switch for them.
func ToggleMouse(id string, window int) (bool, error) {
	if p, err := find(id); err != nil {
		return false, err
	} else if p != nil {
		if _, ok := p.(herdr.Terminal); ok {
			return false, errors.New("herdr-core passes the mouse on as the program wants it")
		}
		return false, errors.New("in tmux, use its option mouse instead (set -g mouse on or off)")
	}
	return screen.ToggleMouse(id, window)
}

// Resize gives the window of a screen session a size. Others get theirs when they start.
func Resize(id string, window, cols, rows int) error {
	if p, err := find(id); p != nil || err != nil {
		return err
	}
	return screen.Resize(id, window, cols, rows)
}

// AttachCmd returns the command that attaches the terminal of the caller to a session.
func AttachCmd(id string) *exec.Cmd {
	p, err := find(id)
	if err != nil {
		return &exec.Cmd{Path: "switchboard", Err: err}
	}
	if p != nil {
		return p.AttachCmd()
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

// New starts command in a new detached session of in: "screen", "tmux" or "herdr-core". at says where
// exactly in tmux, and its Socket which herdr-core.
func New(in, name string, at tmux.Place, dir string, command []string, cols, rows int) (screen.Session, error) {
	// Each one looks among its own.
	list, err := List()
	if err != nil && !errors.Is(err, ErrIncomplete) && !errors.Is(err, ErrNoneInstalled) {
		return screen.Session{}, err
	}
	for _, s := range list {
		if s.Name == name && s.State != screen.StateDead {
			return screen.Session{}, &screen.NameTakenError{Name: name, ID: s.ID}
		}
	}
	switch in {
	case tmux.Backend:
		return tmux.New(name, at, dir, command, cols, rows)
	case herdr.Backend:
		return herdr.New(name, at.Socket, dir, command, cols, rows)
	}
	return screen.New(name, dir, command)
}

// Default decides where a new session starts: setting is "screen", "tmux", "herdr-core" or "" for what
// this process runs in itself, and outside of all for screen where a usable one is installed and tmux
// elsewhere. The screen that macOS brings along is from 2006.
func Default(setting string) string {
	if setting != "" {
		return setting
	}
	c, ok := innermost(os.Getenv)
	switch {
	case ok && c.backend == tmux.Backend && tmux.Installed(), ok && c.backend == herdr.Backend && herdr.Installed():
		return c.backend
	case screen.Usable():
		return "screen"
	case tmux.Installed():
		return tmux.Backend
	case herdr.Installed():
		return herdr.Backend
	}
	return "screen"
}

// Own returns the ID of the session a process with the given environment runs in, or "". Of the
// panes of tmux and the terminals of herdr-core, only those that run agents are sessions.
func Own(getenv func(string) string) string { return own(getenv, false) }

// Claim is Own for what an agent calls, such as its hooks: a pane of tmux or terminal
// of herdr-core is a session from then on.
func Claim(getenv func(string) string) string { return own(getenv, true) }

// ClaimForHook is Claim for a hook. One of an agent that another agent started, for example with codex
// exec, says nothing about the session: that is the one of the outer agent, whose status and
// conversation it would replace.
func ClaimForHook(getenv func(string) string) string {
	if sty := Claim(getenv); sty != "" && !detect.Nested(ancestors()) {
		return sty
	}
	return ""
}

// around is something that the environment of a process says it runs in.
type around struct {
	backend string        // "" for screen
	id      string        // of the session, or in tmux and herdr-core the one these gave
	socket  string        //
	pid     func() string // the program in it
}

// surroundings returns all that the environment names.
func surroundings(getenv func(string) string) (out []around) {
	get := func(name string) string {
		if v := getenv(name); !strings.HasPrefix(v, "$") {
			return v
		}
		return "" // the settings of an agent named a variable that is not set
	}
	if sty := get("STY"); sty != "" {
		out = append(out, around{id: sty, pid: func() string { pid, _, _ := strings.Cut(sty, "."); return pid }})
	}
	if socket, _, _ := strings.Cut(get("TMUX"), ","); socket != "" && get("TMUX_PANE") != "" {
		id := get("TMUX_PANE")
		out = append(out, around{tmux.Backend, id, socket, func() string { return tmux.PID(socket, id) }})
	}
	if socket, id := get("HC_TERMINAL_SOCKET"), get("HC_TERMINAL_ID"); socket != "" && id != "" {
		out = append(out, around{herdr.Backend, id, socket, func() string { return herdr.PID(socket, id) }})
	}
	return out
}

// innermost returns what a process with the given environment runs in directly. A server of tmux that was
// started inside screen hands $STY on to its panes, and a screen session started inside tmux gets $TMUX,
// and so on. With more than one set, the one closest among the parents of this process counts.
func innermost(getenv func(string) string) (around, bool) {
	all := surroundings(getenv)
	if len(all) < 2 {
		return append(all, around{})[0], len(all) == 1
	}
	byPID := map[string]around{}
	unknown := false
	for _, a := range all {
		pid := a.pid()
		unknown = unknown || pid == ""
		byPID[pid] = a
	}
	pid := os.Getppid()
	for range 64 {
		if pid <= 1 {
			break
		}
		if a, ok := byPID[strconv.Itoa(pid)]; ok {
			return a, true
		}
		pid = parent(pid)
	}
	// If one did not answer, it may be that one. What an agent reports must not count for another session.
	return all[0], !unknown
}

func own(getenv func(string) string, claim bool) string {
	a, ok := innermost(getenv)
	if !ok || InSharedServer() {
		return ""
	}
	switch a.backend {
	case tmux.Backend:
		return tmux.Own(a.socket, a.id, claim)
	case herdr.Backend:
		return herdr.Own(a.socket, a.id, claim)
	}
	return a.id
}

// InSharedServer reports whether this process was started by the background server of Codex, whose
// environment does not tell the session, see detect.SharedServer.
func InSharedServer() bool { return slices.ContainsFunc(ancestors(), detect.SharedServer) }

// ancestors returns the command lines of the processes this one descends from. Swappable for tests.
var ancestors = func() []string {
	var out []string
	pid := os.Getppid()
	if _, err := os.Stat("/proc/self/cmdline"); err == nil {
		for range 64 {
			data, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/cmdline")
			if pid <= 1 || err != nil {
				break
			}
			out = append(out, strings.ReplaceAll(strings.TrimRight(string(data), "\x00"), "\x00", " "))
			pid = parent(pid)
		}
		return out
	}
	cmd := exec.Command("ps", "-axo", "pid=,ppid=,args=")
	cmd.WaitDelay = time.Second
	data, _ := cmd.Output()
	type proc struct {
		parent int
		args   string
	}
	procs := map[int]proc{}
	for _, l := range strings.Split(string(data), "\n") {
		if f := strings.Fields(l); len(f) > 2 {
			n, _ := strconv.Atoi(f[0])
			p, _ := strconv.Atoi(f[1])
			procs[n] = proc{p, strings.Join(f[2:], " ")}
		}
	}
	for range 64 {
		p, ok := procs[pid]
		if pid <= 1 || !ok {
			break
		}
		out = append(out, p.args)
		pid = p.parent
	}
	return out
}

// parent returns the parent of process pid, or 0. Swappable for tests.
var parent = state.ParentPID

// ViewArgs returns the arguments with which switchboard shows the session id to a guest, if it runs in
// tmux or herdr-core, see package paneview.
func ViewArgs(id string) ([]string, error) {
	p, err := find(id)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, fmt.Errorf("%s runs in screen", id)
	}
	return p.ViewArgs(), nil
}

// BackendOf returns what the session id runs in: "tmux", "herdr-core", or "" for screen and for one that is gone.
func BackendOf(id string) string {
	switch p, _ := find(id); p.(type) {
	case tmux.Pane:
		return tmux.Backend
	case herdr.Terminal:
		return herdr.Backend
	}
	return ""
}
