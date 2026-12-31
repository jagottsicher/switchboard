// Package tmux reads and controls panes of tmux that run agents, the way package screen does for
// sessions of GNU screen. A pane takes the place of a session: its ID is "<pid>.<name>" as well,
// with the PID of the process that tmux started in the pane. That is unique across all servers and
// across screen, and stays when the pane is moved or its window renamed, unlike the ID of tmux,
// which starts over at %0 with every server.
//
// Only panes that are marked count: a pane option holds the name of the agent in it. A pane is
// marked when switchboard starts an agent in it, when an agent reports through its hooks, or when
// its screen is recognized. Shells and editors in other panes stay out of the way.
package tmux

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/state"
)

// Backend is the value of screen.Session.Backend for a pane of tmux.
const Backend = "tmux"

// option is the pane option that marks a pane and holds its name.
const option = "@switchboard"

// viewPrefix starts the names of the sessions that Attach makes for a view of its own.
const viewPrefix = "switchboard-view-"

// timeout bounds every call of tmux that is not an attach.
var timeout = 10 * time.Second

// ErrNotInstalled reports that the tmux binary was not found.
var ErrNotInstalled = errors.New("tmux is not installed or not in PATH")

var lookPath = exec.LookPath

// Installed reports whether there is a tmux to call.
func Installed() bool {
	_, err := lookPath("tmux")
	return err == nil
}

// run calls tmux for the server at socket with stdin and returns what it prints. Swappable for
// tests.
var run = func(socket, stdin string, args ...string) (string, error) {
	path, err := lookPath("tmux")
	if err != nil {
		return "", ErrNotInstalled
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, append([]string{"-S", socket}, args...)...)
	cmd.WaitDelay = time.Second
	cmd.Stdin = strings.NewReader(stdin)
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return "", fmt.Errorf("tmux did not answer within %s", timeout)
		}
		return "", fmt.Errorf("tmux %s: %w: %s", args[0], err, strings.TrimSpace(errOut.String()))
	}
	return out.String(), nil
}

// Pane is a pane as tmux lists it.
type Pane struct {
	Socket, ID      string // ID is that of tmux, such as %3
	Session, Window string // their IDs, such as $1 and @2
	PID             int
	Mark            string // the name it is marked with, or "" for a pane without an agent
	WindowName      string
	AutoName        bool // tmux names the window after what runs in it
	Dir, Command    string
	Attached        bool
	Dead, Copying   bool // Copying is set in the modes of tmux, which take the keys
	Synchronized    bool // what is typed goes to every pane of the window
	Cols, Rows      int
	view            bool
}

var fields = []string{"pane_id", "session_id", "window_id", "pane_pid", option, "window_name", "automatic-rename",
	"pane_current_path", "pane_current_command", "session_attached", "window_active", "pane_dead", "pane_in_mode",
	"pane_synchronized", "pane_width", "pane_height", "session_name"}

func format() string {
	f := make([]string, len(fields))
	for i, name := range fields {
		f[i] = "#{" + name + "}"
	}
	return strings.Join(f, "\t")
}

// parse reads the output of list-panes with format. A pane is listed once per session of a group;
// it counts as attached if any of them shows it, and belongs to the one that is no view.
func parse(socket, out string) []Pane {
	var panes []Pane
	for _, line := range strings.Split(out, "\n") {
		f := strings.Split(line, "\t")
		if len(f) != len(fields) {
			continue
		}
		pid, err := strconv.Atoi(f[3])
		if err != nil || pid <= 0 {
			continue
		}
		on := func(s string) bool { return s != "" && s != "0" }
		p := Pane{Socket: socket, ID: f[0], Session: f[1], Window: f[2], PID: pid, Mark: f[4], WindowName: f[5],
			AutoName: on(f[6]), Dir: f[7], Command: f[8], Attached: on(f[9]) && on(f[10]), Dead: on(f[11]),
			Copying: on(f[12]), Synchronized: on(f[13]), view: strings.HasPrefix(f[16], viewPrefix)}
		p.Cols, _ = strconv.Atoi(f[14])
		p.Rows, _ = strconv.Atoi(f[15])
		if i := slices.IndexFunc(panes, func(x Pane) bool { return x.ID == p.ID }); i >= 0 {
			p.Attached = p.Attached || panes[i].Attached
			if p.view {
				panes[i].Attached = p.Attached
				continue
			}
			panes[i] = p
			continue
		}
		panes = append(panes, p)
	}
	return panes
}

// Name is the name of the agent in the pane: the one the user gave its window, or the one it is
// marked with. A window that only has the name of its shell was not named by anybody.
func (p Pane) Name() string {
	if name := clean(p.WindowName); !p.AutoName && name != "" && !idle[p.WindowName] {
		return name
	}
	if name := clean(p.Mark); name != "" {
		return name
	}
	if name := clean(filepath.Base(p.Dir)); name != "" {
		return name
	}
	return "tmux"
}

// SessionID is the ID of the pane as a session.
func (p Pane) SessionID() string { return strconv.Itoa(p.PID) + "." + p.Name() }

func (p Pane) session() screen.Session {
	s := screen.Session{ID: p.SessionID(), PID: p.PID, Name: p.Name(), State: screen.StateDetached, Backend: Backend}
	if p.Attached {
		s.State = screen.StateAttached
	}
	if p.Dead {
		s.State = screen.StateDead
	}
	return s
}

var unclean = regexp.MustCompile(`[^\pL\pN_-]+`)

// clean makes a name that teams and commands can use: no dots, colons, slashes or spaces, and not
// digits only.
func clean(name string) string {
	name = strings.Trim(unclean.ReplaceAllString(name, "-"), "-")
	for len(name) > screen.MaxNameLength-10 {
		_, size := utf8.DecodeLastRuneInString(name)
		name = name[:len(name)-size]
	}
	if _, err := strconv.Atoi(name); err == nil {
		return "tmux-" + name
	}
	return name
}

// idle are commands that are certainly no agent. Panes that run them are not read to find one.
var idle = map[string]bool{"sh": true, "bash": true, "zsh": true, "fish": true, "dash": true, "ash": true, "ksh": true,
	"csh": true, "tcsh": true, "vi": true, "vim": true, "nvim": true, "nano": true, "emacs": true, "less": true,
	"man": true, "tail": true, "top": true, "htop": true, "btop": true, "watch": true, "ssh": true, "mosh-client": true,
	"tmux": true, "screen": true, "switchboard": true, "swb": true}

// Sockets returns the servers to look at: the default one of the user, the one this process runs
// in, and those whose agents reported themselves.
func Sockets() []string {
	out := []string{defaultSocket()}
	if s, _, _ := strings.Cut(os.Getenv("TMUX"), ","); s != "" {
		out = append(out, s)
	}
	out = append(out, knownSockets()...)
	slices.Sort(out)
	return slices.DeleteFunc(slices.Compact(out), func(s string) bool {
		info, err := os.Stat(s)
		return err != nil || info.Mode()&os.ModeSocket == 0
	})
}

func defaultSocket() string {
	dir := os.Getenv("TMUX_TMPDIR")
	if dir == "" {
		dir = "/tmp"
	}
	return filepath.Join(dir, fmt.Sprintf("tmux-%d", os.Getuid()), "default")
}

func socketsPath() (string, error) {
	dir, err := state.DefaultDir()
	return filepath.Join(dir, "tmux-servers.json"), err
}

func knownSockets() (sockets []string) {
	if p, err := socketsPath(); err == nil {
		if data, err := os.ReadFile(p); err == nil {
			json.Unmarshal(data, &sockets)
		}
	}
	return sockets
}

// remember keeps the socket of a server that is not the default one, so that other processes find
// its panes. Sockets that are gone are forgotten.
func remember(socket string) {
	known := knownSockets()
	if socket == defaultSocket() || slices.Contains(known, socket) {
		return
	}
	p, err := socketsPath()
	if err != nil || os.MkdirAll(filepath.Dir(p), 0o700) != nil {
		return
	}
	known = slices.DeleteFunc(append(known, socket), func(s string) bool { _, err := os.Stat(s); return err != nil })
	if data, err := json.Marshal(known); err == nil {
		tmp := p + "." + strconv.Itoa(os.Getpid())
		if os.WriteFile(tmp, data, 0o600) == nil {
			os.Rename(tmp, p)
		}
	}
}

// panes lists the panes of all servers. A server that does not answer is left out: its socket may
// be all that is left of it.
func panes() []Pane {
	var out []Pane
	for _, socket := range Sockets() {
		if text, err := run(socket, "", "list-panes", "-a", "-F", format()); err == nil {
			out = append(out, parse(socket, text)...)
		}
	}
	return out
}

// List returns the panes that run agents.
func List() []screen.Session {
	var out []screen.Session
	for _, p := range panes() {
		if p.Mark != "" {
			out = append(out, p.session())
		}
	}
	return out
}

// Discover marks the panes that are not marked yet and in which isAgent recognizes an agent by the
// visible lines.
func Discover(isAgent func(lines []string) bool) {
	for _, p := range panes() {
		if p.Mark != "" || p.Dead || idle[p.Command] {
			continue
		}
		if lines, err := p.capture(); err == nil && isAgent(lines) {
			p.mark()
		}
	}
}

func (p Pane) mark() error {
	_, err := run(p.Socket, "", "set-option", "-p", "-t", p.ID, option, p.Name())
	return err
}

// Own returns the session ID of the pane id of the server at socket, as $TMUX and $TMUX_PANE name
// them in its environment, and marks the pane. It returns "" if there is no such pane.
func Own(socket, id string) string {
	text, err := run(socket, "", "list-panes", "-a", "-F", format())
	if err != nil {
		return ""
	}
	for _, p := range parse(socket, text) {
		if p.ID != id {
			continue
		}
		if p.Mark == "" {
			if p.mark() == nil {
				remember(socket)
			}
			p.Mark = p.Name()
		}
		return p.SessionID()
	}
	return ""
}

// Find returns the pane of the session id, which may still have the name it had before a rename.
func Find(id string) (Pane, bool) {
	pid, _, _ := strings.Cut(id, ".")
	for _, p := range panes() {
		if p.Mark != "" && strconv.Itoa(p.PID) == pid {
			return p, true
		}
	}
	return Pane{}, false
}

func (p Pane) capture(args ...string) ([]string, error) {
	out, err := run(p.Socket, "", append([]string{"capture-pane", "-p", "-t", p.ID}, args...)...)
	if err != nil {
		return nil, err
	}
	return strings.Split(strings.TrimSuffix(out, "\n"), "\n"), nil
}

// Visible returns the lines the pane shows.
func (p Pane) Visible() ([]string, error) { return p.capture() }

// Snapshot is Visible with the colors as SGR sequences.
func (p Pane) Snapshot() ([]string, error) { return p.capture("-e") }

// Hardcopy returns the scrollback and the visible lines.
func (p Pane) Hardcopy() ([]string, error) { return p.capture("-S", "-") }

// ErrTaken says that the keys would not reach only the agent.
var ErrTaken = errors.New("nothing was typed")

// control matches an escape sequence or a control character that is a key. tmux writes them out as
// text when they are pasted.
var control = regexp.MustCompile("\x1b(?:\\[[0-9;?]*[@-~]|O.|[^\\[O])?|[\x00-\x08\x0b-\x1f\x7f]")

// Type types text into the pane, and presses Enter after pause if enter is set.
func (p Pane) Type(text string, enter bool, pause func()) error {
	switch {
	case p.Dead:
		return fmt.Errorf("%w: the program in the pane has ended", ErrTaken)
	case p.Copying:
		return fmt.Errorf("%w: the pane is in copy mode of tmux; leave it with q there", ErrTaken)
	case p.Synchronized:
		return fmt.Errorf("%w: synchronize-panes is on in the window, so it would reach every pane of it", ErrTaken)
	}
	paste := func(s string) error {
		if s == "" {
			return nil
		}
		buffer := fmt.Sprintf("switchboard-%d", os.Getpid())
		if _, err := run(p.Socket, s, "load-buffer", "-b", buffer, "-"); err != nil {
			return err
		}
		args := []string{"paste-buffer", "-d", "-r", "-b", buffer, "-t", p.ID}
		if strings.Contains(s, "\n") {
			args = append(args, "-p") // as one paste, if the program knows those
		}
		_, err := run(p.Socket, "", args...)
		return err
	}
	at := 0
	for _, m := range control.FindAllStringIndex(text, -1) {
		if err := paste(text[at:m[0]]); err != nil {
			return err
		}
		keys := []string{"send-keys", "-t", p.ID, "-H"}
		for _, b := range []byte(text[m[0]:m[1]]) {
			keys = append(keys, fmt.Sprintf("%02x", b))
		}
		if _, err := run(p.Socket, "", keys...); err != nil {
			return err
		}
		at = m[1]
	}
	if err := paste(text[at:]); err != nil {
		return err
	}
	if !enter {
		return nil
	}
	if text != "" {
		pause()
	}
	_, err := run(p.Socket, "", "send-keys", "-t", p.ID, "Enter")
	return err
}

// attachScript shows the pane $4 in window $3 of session $2 of the server at $1. Inside that
// server, it switches the client there. Elsewhere it attaches to a session of its own in the same
// group: attached to $2 itself, it would switch everybody else who looks at it to the window, and
// shrink the windows they look at to the size of this terminal. That session goes when the client
// does.
const attachScript = `if [ -n "$TMUX" ] && [ "${TMUX%%,*}" = "$1" ]; then exec tmux -S "$1" switch-client -t "$4"; fi
unset TMUX TMUX_PANE
v=` + viewPrefix + `$$
tmux -S "$1" new-session -d -t "$2" -s "$v" || exit
tmux -S "$1" select-window -t "$v:$3" && tmux -S "$1" select-pane -t "$4"
tmux -S "$1" attach-session -t "$v" \; set-option destroy-unattached on || { e=$?; tmux -S "$1" kill-session -t "$v" 2>/dev/null; exit $e; }`

// AttachArgs returns the command that attaches the terminal it runs on to the pane.
func (p Pane) AttachArgs() []string {
	return []string{"sh", "-c", attachScript, "sh", p.Socket, p.Session, p.Window, p.ID}
}

// New starts command in dir in a new session of the default server, named name.
func New(name, dir string, command []string, cols, rows int) (screen.Session, error) {
	if err := screen.ValidateName(name); err != nil {
		return screen.Session{}, err
	}
	if len(command) == 0 {
		return screen.Session{}, errors.New("no command given")
	}
	for _, s := range List() {
		if s.Name == name && s.State != screen.StateDead {
			return screen.Session{}, &screen.NameTakenError{Name: name, ID: s.ID}
		}
	}
	if cols < 1 || rows < 1 {
		cols, rows = 80, 24
	}
	socket := defaultSocket()
	if err := os.MkdirAll(filepath.Dir(socket), 0o700); err != nil {
		return screen.Session{}, err
	}
	args := []string{"new-session", "-d", "-P", "-F", "#{pane_id}", "-s", name, "-n", name, "-c", dir,
		"-x", strconv.Itoa(cols), "-y", strconv.Itoa(rows), "--"}
	for _, a := range command {
		if strings.HasSuffix(a, ";") {
			a = a[:len(a)-1] + `\;` // or tmux takes what follows for a command of its own
		}
		args = append(args, a)
	}
	// If a session of that name runs no agent, it is not in the list, and tmux refuses.
	out, err := run(socket, "", args...)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate session") {
			return screen.Session{}, &screen.NameTakenError{Name: name, ID: "tmux session " + name}
		}
		return screen.Session{}, err
	}
	id := strings.TrimSpace(out)
	text, err := run(socket, "", "list-panes", "-a", "-F", format())
	if err != nil {
		return screen.Session{}, err
	}
	for _, p := range parse(socket, text) {
		if p.ID == id {
			if p.Mark == "" {
				p.Mark = name
				p.mark()
			}
			return p.session(), nil
		}
	}
	return screen.Session{}, fmt.Errorf("the tmux session %q ended at once", name)
}
