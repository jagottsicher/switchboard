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
	"cmp"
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
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/state"
)

// Backend is the value of screen.Session.Backend for a pane of tmux.
const Backend = "tmux"

// option is the pane option that marks a pane and holds its name, and suffixOption holds what tells
// it from others of that name, such as "-2". It stays when the window is renamed.
const (
	option       = "@switchboard"
	suffixOption = "@switchboard-suffix"
	// homeOption holds the window in which the pane got its name, and what the window was called
	// then: only a rename of that window renames the agent, not a move into another one.
	homeOption = "@switchboard-window"
)

// OtherNames returns the names that sessions outside tmux have. Package mux sets it.
var OtherNames = func() []string { return nil }

// viewPrefix starts the names of the sessions that Attach makes for a view of its own.
const viewPrefix = "switchboard-view-"

// timeout bounds every call of tmux that is not an attach, listTimeout the one that lists the panes
// of a server: the overview waits for it.
var (
	timeout     = 10 * time.Second
	listTimeout = 2 * time.Second
)

// ErrNoAnswer says that a server of tmux hangs, so that nothing is known about its panes.
var ErrNoAnswer = errors.New("tmux did not answer")

// silent holds the servers that did not answer lately and when to ask them again, so that each
// look at the panes does not wait for them anew.
var silent sync.Map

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
	limit := timeout
	if args[0] == "list-panes" {
		limit = listTimeout
	}
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	// Without -u and a UTF-8 locale, as over ssh or in cron, tmux prints "_" for tabs and umlauts.
	cmd := exec.CommandContext(ctx, path, append([]string{"-u", "-S", socket}, args...)...)
	cmd.WaitDelay = time.Second
	cmd.Stdin = strings.NewReader(stdin)
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return "", fmt.Errorf("%w within %s", ErrNoAnswer, limit)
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
	Suffix          string
	Home            string // the value of homeOption
	Where           string // SESSION:WINDOW.PANE
	Server          int    // the PID of the server
	Group           string // the name of the session
	WindowName      string
	AutoName        bool // tmux names the window after what runs in it
	Titles          bool // programs may name the window
	Dir, Command    string
	Attached        bool
	Dead, Copying   bool // Copying is set in the modes of tmux, which take the keys
	Synchronized    bool // what is typed goes to every pane of the window
	Cols, Rows      int
	Panes           int // how many there are in its window
	view            bool
}

var fields = []string{"pane_id", "session_id", "window_id", "pane_pid", option, "window_name", "automatic-rename",
	"pane_current_path", "pane_current_command", "session_attached", "window_active", "pane_dead", "pane_in_mode",
	"pane_synchronized", "pane_width", "pane_height", "session_name", suffixOption, homeOption,
	"window_index", "pane_index", "allow-rename", "pid", "window_panes"}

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
			Copying: on(f[12]), Synchronized: on(f[13]), view: strings.HasPrefix(f[16], viewPrefix), Suffix: f[17], Home: f[18],
			Where: f[16] + ":" + f[19] + "." + f[20], Titles: on(f[21]), Group: f[16]}
		p.Server, _ = strconv.Atoi(f[22])
		p.Panes, _ = strconv.Atoi(f[23])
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

// Name is the name of the agent in the pane: the one it is marked with, which settle keeps up to
// date, or for a pane without a mark the one it would get.
func (p Pane) Name() string {
	if name := clean(p.Mark); name != "" {
		return name + p.Suffix
	}
	return p.base() + p.Suffix
}

// named returns the name the user gave the window, or "". A window that only has the name of its
// shell was not named by anybody.
func (p Pane) named() string {
	if p.AutoName || idle[p.WindowName] {
		return ""
	}
	return clean(p.WindowName)
}

func (p Pane) base() string {
	if name := p.named(); name != "" {
		return name
	}
	if name := clean(filepath.Base(p.Dir)); name != "" {
		return name
	}
	return "tmux"
}

// home is the value of homeOption for a pane that got its name just now.
func (p Pane) home() string { return p.Window + " " + p.WindowName }

// settle lets the marked panes follow a rename of their windows, and returns those whose options
// have to change. A pane that was moved into another window keeps its name: with that of another
// agent there, or one that just ended there, it would also get its teams. Nor does it follow the
// titles that programs set. No two sessions get the same name.
func settle(panes []Pane) (changed []int) {
	others := false // whether taken has the names outside tmux as well
	taken := map[string]int{}
	for _, p := range panes {
		if p.Mark != "" && !p.Dead {
			taken[p.Name()]++
		}
	}
	for i := range panes {
		p := &panes[i]
		if p.Mark == "" || p.home() == p.Home {
			continue
		}
		window, _, _ := strings.Cut(p.Home, " ")
		before := p.Name()
		// Versions before 0.24.2 set no home; the name of the window counted then.
		if name := p.named(); name != "" && name != p.Mark && !p.Titles && (p.Home == "" || window == p.Window) {
			if !others {
				others = true
				for _, n := range OtherNames() {
					taken[n]++
				}
			}
			taken[before]--
			p.Mark = name
			if p.Suffix == "" || taken[p.Name()] > 0 {
				p.Suffix = ""
				for n := 2; taken[p.Name()] > 0; n++ {
					p.Suffix = fmt.Sprintf("-%d", n)
				}
			}
			taken[p.Name()]++
		}
		p.Home = p.home()
		changed = append(changed, i)
	}
	return changed
}

// write stores the options of a marked pane.
func (p Pane) write() error {
	for _, o := range [][2]string{{suffixOption, p.Suffix}, {homeOption, p.Home}, {option, p.Mark}} {
		if _, err := run(p.Socket, "", "set-option", "-p", "-t", p.ID, o[0], o[1]); err != nil {
			return err
		}
	}
	return nil
}

// SessionID is the ID of the pane as a session.
func (p Pane) SessionID() string { return strconv.Itoa(p.PID) + "." + p.Name() }

func (p Pane) session() screen.Session {
	s := screen.Session{ID: p.SessionID(), PID: p.PID, Name: p.Name(), State: screen.StateDetached, Backend: Backend,
		Where: p.Where, Server: p.Server, Group: p.Group}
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
	for i := range out {
		out[i] = resolved(out[i])
	}
	slices.Sort(out)
	return slices.DeleteFunc(slices.Compact(out), func(s string) bool {
		info, err := os.Stat(s)
		return err != nil || info.Mode()&os.ModeSocket == 0
	})
}

// resolved follows the links in the path of a socket. tmux names its socket that way, and on macOS
// /tmp is a link: the same server must not count twice.
func resolved(socket string) string {
	if s, err := filepath.EvalSymlinks(socket); err == nil {
		return s
	}
	return socket
}

func defaultSocket() string {
	if dir := os.Getenv("TMUX_TMPDIR"); dir != "" {
		return socketIn(dir)
	}
	return socketIn("/tmp")
}

func socketIn(dir string) string {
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
	// The default is that of all processes: $TMUX_TMPDIR may be set only where the agent runs.
	if socket == resolved(socketIn("/tmp")) || slices.Contains(known, socket) {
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

// panes lists the panes of all servers. A server that is gone is left out, as its socket may be all
// that is left of it. If one hangs, the error is ErrNoAnswer, and the panes are those of the others.
func panes() ([]Pane, error) {
	out, _, _, err := look()
	return out, err
}

// look is panes, and also returns which of them are to be written, and the views nobody looks at.
func look() (out []Pane, changed []int, views []view, err error) {
	for _, socket := range Sockets() {
		if until, ok := silent.Load(socket); ok && time.Now().Before(until.(time.Time)) {
			err = ErrNoAnswer
			continue
		}
		text, lerr := run(socket, "", "list-panes", "-a", "-F", format())
		switch {
		case lerr == nil:
			silent.Delete(socket)
			out = append(out, parse(socket, text)...)
			views = append(views, leftViews(socket, text)...)
		case errors.Is(lerr, ErrNoAnswer):
			silent.Store(socket, time.Now().Add(5*listTimeout))
			err = lerr
		case !gone(lerr):
			err = fmt.Errorf("%w: %w", ErrNoAnswer, lerr)
		}
	}
	return out, settle(out), views, err
}

// gone reports whether err says that there is no server at a socket. Anything else leaves open what
// runs there.
func gone(err error) bool {
	if errors.Is(err, ErrNotInstalled) {
		return true
	}
	for _, s := range []string{"no server running", "No such file or directory", "Connection refused"} {
		if strings.Contains(err.Error(), s) {
			return true
		}
	}
	return false
}

type view struct{ socket, session string }

// leftViews returns the sessions that attaching made and that stayed although their client is gone,
// for example because it was killed. One that holds the last link to a pane is not among them: with
// it, the agent there would end.
func leftViews(socket, out string) (views []view) {
	elsewhere := map[string]bool{}
	seen := map[string]bool{}
	hold := map[string]bool{}
	for pass := range 2 {
		for _, line := range strings.Split(out, "\n") {
			f := strings.Split(line, "\t")
			if len(f) != len(fields) {
				continue
			}
			pid, isView := strings.CutPrefix(f[16], viewPrefix)
			n, err := strconv.Atoi(pid)
			switch {
			case !isView || err != nil:
				elsewhere[f[0]] = true
			case pass == 1 && f[9] == "0" && !running(n):
				if !seen[f[16]] {
					seen[f[16]] = true
					views = append(views, view{socket, f[16]})
				}
				hold[f[16]] = hold[f[16]] || !elsewhere[f[0]]
			}
		}
	}
	return slices.DeleteFunc(views, func(v view) bool { return hold[v.session] })
}

// running reports whether process pid exists. Swappable for tests.
var running = func(pid int) bool { return !errors.Is(syscall.Kill(pid, 0), syscall.ESRCH) }

// mark makes p one of the panes that run agents, under a name that no other session has yet.
func mark(p Pane) (Pane, error) {
	taken := map[string]bool{}
	for _, name := range OtherNames() {
		taken[name] = true
	}
	all, _ := panes()
	for _, x := range all {
		if x.PID == p.PID && x.Mark != "" {
			return x, nil // somebody else was faster
		}
		if x.Mark != "" && !x.Dead {
			taken[x.Name()] = true
		}
	}
	p.Suffix = ""
	base := p.base()
	for i := 2; taken[p.Name()]; i++ {
		p.Suffix = fmt.Sprintf("-%d", i)
	}
	p.Mark, p.Home = base, p.home()
	return p, p.write()
}

// List returns the panes that run agents. If a server hangs, the error is ErrNoAnswer, and the
// panes are those of the others. It only reads, see Tidy.
func List() ([]screen.Session, error) {
	all, err := panes()
	var out []screen.Session
	for _, p := range all {
		if p.Mark != "" {
			out = append(out, p.session())
		}
	}
	return out, err
}

// Tidy stores the names of the panes whose windows were renamed or that moved, and closes the views
// that stayed behind. What cannot be done now is done the next time.
func Tidy() {
	all, changed, views, _ := look()
	for _, i := range changed {
		_ = all[i].write()
	}
	for _, v := range views {
		_, _ = run(v.socket, "", "kill-session", "-t", "="+v.session)
	}
}

// Discover marks the panes that are not marked yet and in which isAgent recognizes an agent by the
// visible lines.
func Discover(isAgent func(lines []string) bool) {
	all, _ := panes()
	for _, p := range all {
		if p.Mark != "" || p.Dead || idle[p.Command] {
			continue
		}
		if lines, err := p.capture(); err == nil && isAgent(lines) {
			mark(p)
		}
	}
}

// Own returns the session ID of the pane id of the server at socket, as $TMUX and $TMUX_PANE name
// them in its environment. A pane that is not marked is marked if claim is set, which only an agent
// may ask for; otherwise, and if there is no such pane, Own returns "".
func Own(socket, id string, claim bool) string {
	socket = resolved(socket)
	text, err := run(socket, "", "list-panes", "-a", "-F", format())
	if err != nil {
		return ""
	}
	all := parse(socket, text)
	settle(all)
	for _, p := range all {
		if p.ID != id {
			continue
		}
		if claim {
			remember(socket)
			if p.Mark == "" {
				p, _ = mark(p)
			}
		}
		if p.Mark == "" {
			return ""
		}
		return p.SessionID()
	}
	return ""
}

// PID returns the PID of the process in the pane id of the server at socket, or "".
func PID(socket, id string) string {
	out, _ := run(resolved(socket), "", "display-message", "-p", "-t", id, "#{pane_pid}")
	return strings.TrimSpace(out)
}

// Find returns the pane of the session id, which may still have the name it had before a rename.
// With ErrNoAnswer, it is not known whether there is one.
func Find(id string) (Pane, bool, error) {
	pid, _, _ := strings.Cut(id, ".")
	all, err := panes()
	for _, p := range all {
		if p.Mark != "" && strconv.Itoa(p.PID) == pid {
			return p, true, nil
		}
	}
	return Pane{}, false, err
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

// Free returns why nothing can be typed into the pane now, or nil.
func (p Pane) Free() error {
	switch {
	case p.Dead:
		return fmt.Errorf("%w: the program in the pane has ended", ErrTaken)
	case p.Copying:
		return fmt.Errorf("%w: the pane is in copy mode of tmux; leave it with q there", ErrTaken)
	case p.Synchronized:
		return fmt.Errorf("%w: synchronize-panes is on in the window, so it would reach every pane of it", ErrTaken)
	}
	return nil
}

var buffers atomic.Int64

// Type types text into the pane, and presses Enter after pause if enter is set.
func (p Pane) Type(text string, enter bool, pause func()) error {
	if err := p.Free(); err != nil {
		return err
	}
	paste := func(s string) error {
		if s == "" {
			return nil
		}
		// One of its own for each text: others may be typing into other panes at the same time.
		buffer := fmt.Sprintf("switchboard-%d-%d", os.Getpid(), buffers.Add(1))
		if _, err := run(p.Socket, s, "load-buffer", "-b", buffer, "-"); err != nil {
			return err
		}
		args := []string{"paste-buffer", "-d", "-r", "-b", buffer, "-t", p.ID}
		if strings.Contains(s, "\n") {
			args = append(args, "-p") // as one paste, if the program knows those
		}
		_, err := run(p.Socket, "", args...)
		if err != nil {
			_, _ = run(p.Socket, "", "delete-buffer", "-b", buffer)
		}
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
// server, it switches the client there, and names the key that leads back: that depends on whether
// the pane is in the same window or session. $5 says which agent it is. A popup of tmux has no pane to
// switch from, so there it attaches as well. Elsewhere it attaches to a session of its own in the same
// group: attached to $2 itself, it would switch everybody else who looks at it to the window, and
// shrink the windows they look at to the size of this terminal. That session goes when the client
// does: the option is for a lost connection. It names its session, because the client may be gone
// again by then, and tmux would set it for the session of somebody else.
const attachScript = `if [ -n "$TMUX" ] && [ -n "$TMUX_PANE" ] && [ "${TMUX%%,*}" -ef "$1" ]; then
	at() { tmux -S "$1" display-message -p -t "$2" "$3"; }
	key=L
	[ "$(at "$1" "$TMUX_PANE" "#{session_id}")" = "$(at "$1" "$4" "#{session_id}")" ] && key=l
	[ "$(at "$1" "$TMUX_PANE" "#{window_id}")" = "$(at "$1" "$4" "#{window_id}")" ] && key=";"
	tmux -S "$1" switch-client -t "$4" || exit
	msg="This is $5. $(tmux -S "$1" show-options -gv prefix) $key leads back to switchboard"
	tmux -S "$1" display-message -d 5000 "$msg" 2>/dev/null || tmux -S "$1" display-message "$msg"
	exit 0
fi
unset TMUX TMUX_PANE
v=` + viewPrefix + `$$
tmux -S "$1" new-session -d -t "$2" -s "$v" || exit
tmux -S "$1" set-option -t "$v" status-left-length 100
tmux -S "$1" set-option -t "$v" status-left "[$5 · $(tmux -S "$1" show-options -gv prefix) d: back] "
tmux -S "$1" select-window -t "$v:$3" && tmux -S "$1" select-pane -t "$4"
tmux -S "$1" attach-session -t "$v" \; set-option -t "$v" destroy-unattached on
e=$?; tmux -S "$1" kill-session -t "=$v" 2>/dev/null; exit $e`

// AttachArgs returns the command that attaches the terminal it runs on to the pane.
func (p Pane) AttachArgs() []string {
	return []string{"sh", "-c", attachScript, "sh", p.Socket, p.Session, p.Window, p.ID,
		strings.ReplaceAll(p.Name()+" in "+p.Where, "#", "##")} // or tmux would expand it
}

// Alone returns why a guest must not see the window of the pane, or nil: a client of tmux shows whole
// windows, and only this pane is shared.
func (p Pane) Alone() error {
	if p.Panes != 1 {
		return fmt.Errorf("there are other panes beside %s, which a guest would see as well; it can be attached again when it is alone in its window", p.Name())
	}
	return nil
}

// guestTable starts the names of the key tables of guests.
const guestTable = "switchboard-guest"

// guestScript attaches a guest to the window $2 of the server at $1, called $3. An ordinary client of
// tmux could go to every session, open windows and run commands of tmux. So the guest gets a session
// that holds only this window, in which no key of tmux works but Ctrl-b d, and Ctrl-b Ctrl-b to send
// one Ctrl-b. When the window closes, the client ends instead of moving on to another session. The
// guest's terminal only counts for the size if nobody else looks at the window; $4 is ignore-size
// then. The options are set before the client is there.
const guestScript = `unset TMUX TMUX_PANE
t() { tmux -S "$s" "$@"; }
s=$1
v=` + viewPrefix + `$$
trap 't kill-session -t "=$v" 2>/dev/null' EXIT
trap 'exit 1' HUP TERM
t bind-key -T ` + guestTable + ` C-b switch-client -T ` + guestTable + `-prefix &&
t bind-key -T ` + guestTable + `-prefix d detach-client &&
t bind-key -T ` + guestTable + `-prefix C-b send-keys C-b &&
t new-session -d -s "$v" "exec sleep 2147483" &&
t set-option -t "$v" destroy-unattached off &&
t set-option -t "$v" prefix None &&
t set-option -t "$v" prefix2 None &&
t set-option -t "$v" key-table ` + guestTable + ` &&
t set-option -t "$v" mouse off &&
t set-option -t "$v" detach-on-destroy on &&
t set-option -t "$v" lock-after-time 0 &&
t set-option -t "$v" status-left-length 80 &&
t set-option -t "$v" status-left "[$3 · Ctrl-b d: back] " &&
t set-option -t "$v" status-right "" &&
t link-window -k -s "$2" -t "$v:$(t display-message -p -t "$v:" "#{window_index}")" || exit 1
t attach-session $4 -t "$v" \; set-option -t "$v" destroy-unattached on`

// GuestArgs returns the command that attaches a guest to the pane, and only to it.
func (p Pane) GuestArgs() ([]string, error) {
	if err := p.Alone(); err != nil {
		return nil, err
	}
	out, err := run(p.Socket, "", "display-message", "-p", "#{version}")
	if err != nil {
		return nil, err
	}
	if v := version(out); v < 302 {
		return nil, fmt.Errorf("attaching guests needs tmux 3.2 or newer, and this is %s", strings.TrimSpace(out))
	}
	args := []string{"sh", "-c", guestScript, "sh", p.Socket, p.Window, strings.ReplaceAll(p.Name(), "#", "##")}
	if p.Attached {
		args = append(args, "-fignore-size")
	}
	return args, nil
}

var versionNumber = regexp.MustCompile(`(\d+)\.(\d+)`)

// version returns the version of tmux in out as 302 for "3.2a". One without a number, such as master,
// is new.
func version(out string) int {
	m := versionNumber.FindStringSubmatch(out)
	if m == nil {
		return 9999
	}
	major, _ := strconv.Atoi(m[1])
	minor, _ := strconv.Atoi(m[2])
	return major*100 + minor
}

// New starts command in dir in a new window named name of the default server: in the session group if
// there is one of that name, otherwise in a new session named group, or name if group is empty.
func New(name, group, dir string, command []string, cols, rows int) (screen.Session, error) {
	if err := screen.ValidateName(name); err != nil {
		return screen.Session{}, err
	}
	if len(command) == 0 {
		return screen.Session{}, errors.New("no command given")
	}
	if dir == "" {
		var err error
		if dir, err = os.Getwd(); err != nil {
			return screen.Session{}, err
		}
	}
	if cols < 1 || rows < 1 {
		cols, rows = 80, 24
	}
	socket := defaultSocket()
	if err := os.MkdirAll(filepath.Dir(socket), 0o700); err != nil {
		return screen.Session{}, err
	}
	socket = resolved(socket)
	args := []string{"new-session", "-d", "-P", "-F", "#{pane_id}", "-s", cmp.Or(group, name), "-n", name, "-c", dir,
		"-x", strconv.Itoa(cols), "-y", strconv.Itoa(rows), "--"}
	if group != "" {
		if _, err := run(socket, "", "has-session", "-t", "="+group); err == nil {
			args = []string{"new-window", "-d", "-P", "-F", "#{pane_id}", "-t", "=" + group + ":", "-n", name, "-c", dir, "--"}
		}
	}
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
			p, err := mark(p)
			return p.session(), err
		}
	}
	return screen.Session{}, fmt.Errorf("the tmux session %q ended at once", name)
}
