// Package mux is the one place that knows in which terminal multiplexer a session runs: it offers
// what switchboard needs of GNU screen and of tmux, and hands each call to the right one. IDs have
// the same form for both, see package tmux.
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
	found, err := tmux.List()
	for _, p := range found {
		panes.Store(strconv.Itoa(p.PID), true)
	}
	return append(list, found...), err
}

// Discover finds the agents that run in tmux and have not reported themselves, by their screens.
func Discover() {
	tmux.Tidy()
	tmux.Discover(func(lines []string) bool { _, ok := detect.Detect(lines); return ok })
}

// panes holds the PIDs of the panes that tmux listed in this process: one that is gone must not be
// taken for a session of screen.
var panes sync.Map

// pane returns the pane of tmux that session id is, or nil if it is one of screen.
func pane(id string) (*tmux.Pane, error) {
	if _, ok := screens.Load(id); ok {
		return nil, nil
	}
	p, ok, err := tmux.Find(id)
	if ok {
		return &p, nil
	}
	if err != nil {
		return nil, err
	}
	pid, _, _ := strings.Cut(id, ".")
	if _, ok := panes.Load(pid); ok {
		return nil, fmt.Errorf("the tmux pane of %s has closed", id)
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

// Visible reads the visible lines of a session. For a pane of tmux, window means nothing here and
// in all other calls.
func Visible(id string, window int) ([]string, error) {
	if p, err := pane(id); err != nil {
		return nil, err
	} else if p != nil {
		return p.Visible()
	}
	return screen.Visible(id, window)
}

// Hardcopy is Visible with the scrollback.
func Hardcopy(id string, window int) ([]string, error) {
	if p, err := pane(id); err != nil {
		return nil, err
	} else if p != nil {
		return p.Hardcopy()
	}
	return screen.Hardcopy(id, window)
}

// Snapshot is Visible with the colors.
func Snapshot(id string, window int) ([]string, error) {
	if p, err := pane(id); err != nil {
		return nil, err
	} else if p != nil {
		return p.Snapshot()
	}
	return screen.Snapshot(id, window)
}

// Stuff types text into a session and presses Enter if enter is set, see screen.Stuff.
func Stuff(id string, window int, text string, enter bool) error {
	if p, err := pane(id); err != nil {
		return fmt.Errorf("nothing was typed: %w", err)
	} else if p != nil {
		defer screen.LockSend(id)()
		// Looked up again: the pane may have changed while another sender typed.
		p, ok, err := tmux.Find(id)
		if !ok {
			return errors.Join(errors.New("the pane has closed; nothing was typed"), err)
		}
		return p.Type(text, enter, screen.EnterPause)
	}
	return screen.Stuff(id, window, text, enter)
}

// Free returns why nothing can be typed into a session now, or nil.
func Free(id string) error {
	p, err := pane(id)
	if p == nil {
		return err
	}
	return p.Free()
}

// ToggleMouse switches the mouse tracking of a session, see screen.ToggleMouse. tmux passes mouse
// reports on whole, and has its own switch for them.
func ToggleMouse(id string, window int) (bool, error) {
	if p, err := pane(id); err != nil {
		return false, err
	} else if p != nil {
		return false, errors.New("in tmux, use its option mouse instead (set -g mouse on or off)")
	}
	return screen.ToggleMouse(id, window)
}

// Resize gives the window of a screen session a size. Panes of tmux get theirs when they start.
func Resize(id string, window, cols, rows int) error {
	if p, err := pane(id); p != nil || err != nil {
		return err
	}
	return screen.Resize(id, window, cols, rows)
}

// AttachCmd returns the command that attaches the terminal of the caller to a session.
func AttachCmd(id string) *exec.Cmd {
	p, err := pane(id)
	if err != nil {
		return &exec.Cmd{Path: "tmux", Err: err}
	}
	if p != nil {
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

// New starts command in a new detached session, in tmux at the place at if inTmux is set.
func New(inTmux bool, name string, at tmux.Place, dir string, command []string, cols, rows int) (screen.Session, error) {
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
		return tmux.New(name, at, dir, command, cols, rows)
	}
	return screen.New(name, dir, command)
}

// UseTmux decides where a new session starts: setting is "screen", "tmux" or "" for the one this
// process runs in itself, and outside of both for screen where a usable one is installed and tmux
// elsewhere. The screen that macOS brings along is from 2006.
func UseTmux(setting string) bool {
	if setting != "" {
		return setting == tmux.Backend
	}
	return tmux.Installed() && (inTmux(os.Getenv) || !screen.Usable())
}

// inTmux reports whether the environment is that of a process in tmux, and not in a screen in it.
func inTmux(getenv func(string) string) bool {
	socket, _, _ := strings.Cut(getenv("TMUX"), ",")
	if socket == "" {
		return false
	}
	sty := getenv("STY")
	return sty == "" || closer(sty, socket, getenv("TMUX_PANE")) == tmux.Backend
}

// Own returns the ID of the session a process with the given environment runs in, or "". Of the
// panes of tmux, only those that run agents are sessions.
func Own(getenv func(string) string) string { return own(getenv, false) }

// Claim is Own for what an agent calls, such as its hooks: a pane of tmux is a
// session from then on.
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
	if (sty != "" || (socket != "" && id != "")) && InSharedServer() {
		return ""
	}
	if socket == "" || id == "" {
		return sty
	}
	if sty == "" {
		return tmux.Own(socket, id, claim)
	}
	if closer(sty, socket, id) == tmux.Backend {
		return tmux.Own(socket, id, claim)
	}
	return sty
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

// closer returns which of the two this process runs in directly, "tmux" for the pane id of the server
// at socket or "" for the screen session sty, when one of them runs in the other.
func closer(sty, socket, id string) string {
	panePID := tmux.PID(socket, id)
	screenPID, _, _ := strings.Cut(sty, ".")
	pid := os.Getppid()
	for range 64 {
		if pid <= 1 {
			break
		}
		switch strconv.Itoa(pid) {
		case screenPID:
			return ""
		case panePID:
			return tmux.Backend
		}
		pid = parent(pid)
	}
	return ""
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

// ViewArgs returns the arguments with which switchboard shows the pane id to a guest, see tmux.View.
func ViewArgs(id string) ([]string, error) {
	p, err := pane(id)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, fmt.Errorf("%s does not run in tmux", id)
	}
	return p.ViewArgs(), nil
}

// BackendOf returns what the session id runs in: "tmux", or "" for screen and for one that is gone.
func BackendOf(id string) string {
	if p, _ := pane(id); p != nil {
		return tmux.Backend
	}
	return ""
}
