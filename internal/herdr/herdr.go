package herdr

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"

	"github.com/jagottsicher/switchboard/internal/detect"
	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/state"
	"github.com/jagottsicher/switchboard/internal/vterm"
)

// Backend is the value of screen.Session.Backend for a terminal of herdr-core.
const Backend = "herdr-core"

// label marks a terminal and holds its name. herdr-core cannot rename a terminal, and its own names
// know no capitals, so this is the name that counts here. Other labels are left alone.
const label = "switchboard.name"

// OtherNames returns the names that sessions outside herdr-core have. Package mux sets it.
var OtherNames = func() []string { return nil }

// ErrNotInstalled reports that the program of herdr-core was not found.
var ErrNotInstalled = errors.New("herdr-core is not installed or not in PATH")

// Terminal is a terminal as a core lists it.
type Terminal struct {
	Socket  string            `json:"-"`
	Address string            `json:"address"` // such as t7; never used again by the same core
	Name    string            `json:"name"`
	State   string            `json:"state"`
	PID     int               `json:"pid"`
	Labels  map[string]string `json:"labels"`
	Argv    []string          `json:"argv"`
	Dir     string            `json:"cwd"`
	Cols    int               `json:"cols"`
	Rows    int               `json:"rows"`
	Keep    bool              `json:"keep"` // herdr-core starts a program in it again if it is lost
	Status  *Status           `json:"status"`
	// Foreground is what runs in it now, by its process group.
	Foreground *struct {
		PID  int      `json:"pid"`
		Name string   `json:"name"`
		Argv []string `json:"argv"`
		Dir  string   `json:"cwd"`
	} `json:"foreground"`
}

// Status is what the program in a terminal reports about itself, see
// https://www.superlogical.com/rex/docs/build/program-status.
type Status struct {
	State   string `json:"state"`
	Kind    string `json:"kind"`
	App     string `json:"app"`
	Message string `json:"msg"`
}

// session returns the terminal as a session.
func (t Terminal) session() screen.Session {
	s := screen.Session{ID: t.SessionID(), PID: t.PID, Name: t.Labels[label], State: screen.StateDetached, Backend: Backend,
		Where: t.Address, Socket: t.Socket, Server: holder(t.PID), Keep: t.Keep}
	if t.Status != nil {
		s.Reported = &screen.Reported{App: t.Status.App, State: t.Status.State, Kind: t.Status.Kind, Message: t.Status.Message}
	}
	return s
}

// SessionID is the ID of the terminal as a session.
func (t Terminal) SessionID() string { return strconv.Itoa(t.PID) + "." + t.Labels[label] }

// holders remembers the parents of programs, which do not change while both run.
var holders sync.Map

// holder returns the process that holds the program pid: when it ends, all its terminals do.
func holder(pid int) int {
	if h, ok := holders.Load(pid); ok {
		return h.(int)
	}
	h := state.ParentPID(pid)
	if h > 1 {
		holders.Store(pid, h)
	}
	return h
}

// terminals lists the live terminals of all cores on this machine. If one does not answer, the error
// is ErrNoAnswer, and the terminals are those of the others.
func terminals() (out []Terminal, err error) {
	for _, socket := range Sockets() {
		if until, ok := silent.Load(socket); ok && time.Now().Before(until.(time.Time)) {
			err = ErrNoAnswer
			continue
		}
		var list struct {
			Terminals []Terminal `json:"terminals"`
		}
		start := time.Now()
		cerr := call(socket, "terminal.list", struct{}{}, &list)
		switch {
		case errors.Is(cerr, errNotRunning):
			continue
		case cerr != nil:
			if time.Since(start) > listTimeout/2 {
				silent.Store(socket, time.Now().Add(5*listTimeout))
			}
			if err = cerr; !errors.Is(cerr, ErrNoAnswer) {
				err = fmt.Errorf("%w: %w", ErrNoAnswer, cerr)
			}
			continue
		}
		silent.Delete(socket)
		for _, t := range list.Terminals {
			// Those of other machines have a slash: switchboard asks these machines itself.
			if t.State == "live" && t.PID > 0 && !strings.Contains(t.Address, "/") {
				t.Socket = socket
				if name := t.Labels[label]; name != "" {
					t.Labels[label] = clean(name) // people set it by hand
				}
				out = append(out, t)
			}
		}
	}
	return out, err
}

// List returns the terminals that run agents. If a core does not answer, the error is ErrNoAnswer, and
// the terminals are those of the others. It only reads, see Discover.
func List() ([]screen.Session, error) {
	all, err := terminals()
	var out []screen.Session
	for _, t := range all {
		if t.Labels[label] != "" {
			out = append(out, t.session())
		}
	}
	return out, err
}

var unclean = regexp.MustCompile(`[^\pL\pN_-]+`)

// clean makes a name that teams and commands can use, see package tmux.
func clean(name string) string {
	name = strings.Trim(unclean.ReplaceAllString(name, "-"), "-")
	for len(name) > screen.MaxNameLength-10 {
		_, size := utf8.DecodeLastRuneInString(name)
		name = name[:len(name)-size]
	}
	if _, err := strconv.Atoi(name); err == nil {
		return "herdr-" + name
	}
	return name
}

// base is the name the terminal gets when it is marked: its own, or after the directory, or in the home
// directory after the program.
func (t Terminal) base() string {
	if name := clean(t.Name); name != "" {
		return name
	}
	dir, program := t.Dir, ""
	if f := t.Foreground; f != nil {
		dir, program = f.Dir, detect.Program(strings.Join(f.Argv, " "))
	}
	if program == "" && t.Status != nil {
		program = clean(t.Status.App)
	}
	if home, err := os.UserHomeDir(); err == nil && dir == home && program != "" {
		return program
	}
	if name := clean(filepath.Base(dir)); name != "" {
		return name
	}
	return "herdr"
}

// mark makes t one of the terminals that run agents, under a name that no other session has yet.
func mark(t Terminal, base string) (Terminal, error) {
	taken := map[string]bool{}
	for _, name := range OtherNames() {
		taken[name] = true
	}
	all, _ := terminals()
	for _, x := range all {
		name := x.Labels[label]
		if name != "" && x.Socket == t.Socket && x.Address == t.Address {
			return x, nil // somebody else was faster
		}
		taken[name] = true
	}
	name := base
	for i := 2; taken[name]; i++ {
		name = fmt.Sprintf("%s-%d", base, i)
	}
	socket := t.Socket
	err := call(socket, "terminal.label", map[string]any{"terminal": t.Address, "labels": map[string]string{label: name}}, &t)
	t.Socket = socket
	return t, err
}

// Discover marks the terminals that are not marked yet and run an agent: one that reports its status to
// herdr-core, or that isAgent recognizes by the visible lines.
func Discover(isAgent func(lines []string) bool) {
	all, _ := terminals()
	for _, t := range all {
		if t.Labels[label] != "" {
			continue
		}
		if t.Status == nil {
			if f := t.Foreground; f == nil || len(f.Argv) == 0 || others[strings.TrimPrefix(filepath.Base(f.Argv[0]), "-")] {
				continue
			}
			if lines, err := t.Visible(); err != nil || !isAgent(lines) {
				continue
			}
		}
		_, _ = mark(t, t.base())
	}
}

// others are programs that are no agent: shells, and what may show the screen of an agent that runs
// elsewhere and is listed there.
var others = map[string]bool{"sh": true, "bash": true, "zsh": true, "fish": true, "dash": true, "ash": true, "ksh": true,
	"tmux": true, "screen": true, "hc": true, "herdr-core": true, "ssh": true, "mosh-client": true, "switchboard": true, "swb": true}

// find returns the terminal at address of the core at socket.
func find(socket, address string) (Terminal, error) {
	var t Terminal
	err := call(socket, "terminal.get", map[string]any{"terminal": address}, &t)
	t.Socket = socket
	return t, err
}

// Own returns the session ID of the terminal at address of the core at socket, as
// $HC_TERMINAL_ID and $HC_TERMINAL_SOCKET name them in its environment. One that is not marked is
// marked if claim is set, which only an agent may ask for; otherwise Own returns "".
func Own(socket, address string, claim bool) string {
	t, err := find(resolved(socket), address)
	if err != nil || t.PID == 0 {
		return ""
	}
	if t.Labels[label] == "" {
		if !claim {
			return ""
		}
		if t, err = mark(t, t.base()); err != nil {
			return ""
		}
	}
	return t.SessionID()
}

// PID returns the PID of the program in the terminal at address of the core at socket, or "".
func PID(socket, address string) string {
	if t, err := find(resolved(socket), address); err == nil && t.PID > 0 {
		return strconv.Itoa(t.PID)
	}
	return ""
}

// Find returns the terminal of the session id, which may still have the name it had before a rename.
// With ErrNoAnswer, it is not known whether there is one.
func Find(id string) (Terminal, bool, error) {
	pid, _, _ := strings.Cut(id, ".")
	all, err := terminals()
	for _, t := range all {
		if t.Labels[label] != "" && strconv.Itoa(t.PID) == pid {
			return t, true, nil
		}
	}
	return Terminal{}, false, err
}

// paint is what a terminal shows, as the sequences that draw it.
type paint struct {
	cols, rows int
	data       []byte
}

// painted ends the first picture a viewer gets: whether the program wants the keys of Windows.
var painted = regexp.MustCompile("\x1b\\[\\?9001[hl]")

// look reads the screen of t with up to history lines above it. It watches for a moment, which neither
// changes the size of the terminal nor reaches the program.
func (t Terminal) look(history int) (paint, error) {
	c, err := dial(t.Socket, true, callTimeout)
	if err != nil {
		return paint{}, err
	}
	defer c.Close()
	var a struct {
		Channel uint32 `json:"channel"`
		Resizes bool   `json:"resize_notifications"`
	}
	err = c.call("terminal.attach", map[string]any{"terminal": t.Address, "observe": true, "resize_notifications": true,
		"cols": 1, "rows": 1, "history": history}, &a)
	if err != nil {
		return paint{}, err
	}
	p := paint{cols: t.Cols, rows: t.Rows}
	from := 0
	for {
		f, err := c.next(a.Channel)
		switch {
		case err != nil:
			return paint{}, fmt.Errorf("%w with the screen: %w", ErrNoAnswer, err)
		case f.kind == frameClose:
			return paint{}, errors.New("the terminal has closed")
		case f.kind == frameResize && len(f.data) >= 4:
			p.cols, p.rows = int(binary.LittleEndian.Uint16(f.data)), int(binary.LittleEndian.Uint16(f.data[2:]))
			p.data, from = nil, 0
		case f.kind == frameData:
			p.data = append(p.data, f.data...)
			if painted.Match(p.data[from:]) {
				_ = c.write(a.Channel, frameClose, nil)
				return p, nil
			}
			from = max(len(p.data)-8, 0) // it may come in two pieces
		}
	}
}

// lines returns the visible lines with their colors.
func (p paint) lines() []string {
	s := vterm.New(p.cols, p.rows)
	s.Write(p.data)
	return s.Lines()
}

// plain removes colors and the blanks at the ends of lines.
func plain(lines []string) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = strings.TrimRight(ansi.Strip(l), " ")
	}
	return out
}

// Snapshot returns the lines the terminal shows, with the colors as SGR sequences.
func (t Terminal) Snapshot() ([]string, error) {
	p, err := t.look(0)
	if err != nil {
		return nil, err
	}
	return p.lines(), nil
}

// Visible is Snapshot without the colors.
func (t Terminal) Visible() ([]string, error) {
	lines, err := t.Snapshot()
	return plain(lines), err
}

// historyLines is how far Hardcopy goes back.
const historyLines = 10000

var cleared = []byte("\x1b[H\x1b[2J")

// above returns the lines above the screen. A program that fills the screen has none.
func (p paint) above() []string {
	start, end := bytes.Index(p.data, cleared), bytes.LastIndex(p.data, cleared)
	if start < 0 || start == end || bytes.Contains(p.data, []byte("\x1b[?1049h")) {
		return nil
	}
	text := strings.ReplaceAll(ansi.Strip(string(p.data[start:end])), "\r", "")
	// What follows the last line only pushes it out of the screen.
	return plain(strings.Split(strings.TrimRight(text, "\n"), "\n"))
}

// Hardcopy returns the scrollback and the visible lines.
func (t Terminal) Hardcopy() ([]string, error) {
	p, err := t.look(historyLines)
	if err != nil {
		return nil, err
	}
	return append(p.above(), plain(p.lines())...), nil
}

// keyNames are the keys that herdr-core presses by name.
var keyNames = map[string]string{"\r": "enter", "\n": "enter", "\x1b": "esc", "\t": "tab", "\x1b[Z": "shift+tab", " ": "space",
	"\x7f": "backspace", "\x1b[3~": "delete", "\x1b[A": "up", "\x1b[B": "down", "\x1b[C": "right", "\x1b[D": "left",
	"\x1bOA": "up", "\x1bOB": "down", "\x1bOC": "right", "\x1bOD": "left", "\x1b[H": "home", "\x1b[F": "end",
	"\x1b[5~": "pageup", "\x1b[6~": "pagedown"}

var (
	key = regexp.MustCompile("(?s)\x1b(?:\\[[0-9;?]*[@-~]|O.)|.")
	// plainKey matches what stands for itself as the name of a key.
	plainKey = regexp.MustCompile("^[a-z0-9]$")
	// control matches what is a key and not text.
	control = regexp.MustCompile("[\x00-\x08\x0b-\x1f\x7f]")
)

// maxKeys is how much is pressed key by key: each one takes a moment.
const maxKeys = 8

// keys returns the names of the keys that text consists of, or nil if it is not a few such keys.
func keys(text string) (names []string) {
	for _, k := range key.FindAllString(text, maxKeys+1) {
		switch name := keyNames[k]; {
		case name != "":
			names = append(names, name)
		case plainKey.MatchString(k):
			names = append(names, k)
		case len(k) == 1 && k[0] >= 1 && k[0] <= 26:
			names = append(names, "ctrl+"+string(rune('a'+k[0]-1)))
		default:
			return nil
		}
	}
	if len(names) > maxKeys {
		return nil
	}
	return names
}

// ErrTaken says that somebody else types into the terminal.
var ErrTaken = errors.New("nothing was typed: somebody is typing in the terminal")

// Type types text into the terminal, and presses Enter after pause if enter is set.
func (t Terminal) Type(text string, enter bool, pause func()) error {
	pressed := func(names []string) error {
		return taken(call(t.Socket, "terminal.keys", map[string]any{"terminal": t.Address, "keys": names}, nil))
	}
	switch names := keys(text); {
	case text == "" && enter:
		return pressed([]string{"enter"})
	case text == "":
		return nil
	case enter && !control.MatchString(text):
		// herdr-core pastes it, pauses and presses Enter, and does not mix it with what a person types.
		// With force also into a dialog: whether that is wanted was decided before.
		return taken(call(t.Socket, "terminal.send", map[string]any{"terminal": t.Address, "text": text, "force": true}, nil))
	case !enter && names != nil:
		return pressed(names)
	}
	return t.raw(text, strings.Contains(text, "\n") && !control.MatchString(text), enter, pause)
}

func taken(err error) error {
	if errors.Is(err, os.ErrDeadlineExceeded) {
		return ErrTaken // closing the connection took it back
	}
	return err
}

// raw types text as somebody does who is attached: herdr-core has no other way for text without Enter.
// With paste, the program gets it as one, if it knows that.
func (t Terminal) raw(text string, paste, enter bool, pause func()) error {
	p, err := t.look(0) // for the modes and the size, which then stays
	if err != nil {
		return err
	}
	c, err := dial(t.Socket, true, callTimeout)
	if err != nil {
		return err
	}
	defer c.Close()
	var a struct {
		Channel uint32 `json:"channel"`
	}
	if err := c.call("terminal.attach", map[string]any{"terminal": t.Address, "cols": p.cols, "rows": p.rows}, &a); err != nil {
		return err
	}
	switch {
	case paste && p.mode("2004"):
		text = "\x1b[200~" + text + "\x1b[201~"
	case !paste && p.mode("1"):
		text = arrow.ReplaceAllString(text, "\x1bO$1")
	}
	if err := c.write(a.Channel, frameData, []byte(text)); err != nil {
		return err
	}
	if enter {
		pause()
		if err := c.write(a.Channel, frameData, []byte("\r")); err != nil {
			return err
		}
	}
	// The core answers the end of the stream once it has read what came before.
	if err := c.write(a.Channel, frameClose, nil); err != nil {
		return err
	}
	for {
		if f, err := c.next(a.Channel); err != nil || f.kind == frameClose {
			return nil
		}
	}
}

var arrow = regexp.MustCompile("\x1b\\[([ABCDHF])")

// mode reports whether the program switched the private mode n on.
func (p paint) mode(n string) bool {
	return bytes.LastIndex(p.data, []byte("\x1b[?"+n+"h")) > bytes.LastIndex(p.data, []byte("\x1b[?"+n+"l"))
}

// program returns the path of the command of herdr-core. Its installer puts it where the shell finds it,
// but not always ssh. Swappable for tests.
var program = func() (string, error) {
	if path, err := exec.LookPath("herdr-core"); err == nil {
		return path, nil
	}
	if home, err := os.UserHomeDir(); err == nil {
		path := filepath.Join(home, ".local", "bin", "herdr-core")
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() && info.Mode()&0o111 != 0 {
			return path, nil
		}
	}
	return "", ErrNotInstalled
}

// Installed reports whether there is a herdr-core to start terminals in.
func Installed() bool {
	_, err := program()
	return err == nil
}

// InUse reports whether agents may run in herdr-core here.
func InUse() bool { return Installed() || len(Sockets()) > 0 }

// AttachCmd returns the command that attaches the terminal it runs on to t.
func (t Terminal) AttachCmd() *exec.Cmd {
	path, err := program()
	if err != nil {
		return &exec.Cmd{Path: "herdr-core", Err: err}
	}
	cmd := exec.Command(path, "attach", t.Address)
	cmd.Env = append(state.ServerEnv(), "HC_SOCKET="+t.Socket)
	return cmd
}

// ownName matches the names that herdr-core allows.
var ownName = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,31}$`)

// New starts command in dir in a new terminal named name of the core at socket, or of the default one
// if socket is empty. That core is started if it does not run.
func New(name, socket, dir string, command []string, cols, rows int) (screen.Session, error) {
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
	all, err := terminals()
	if err != nil {
		return screen.Session{}, err
	}
	for _, t := range all {
		if t.Labels[label] == name {
			return screen.Session{}, &screen.NameTakenError{Name: name, ID: t.SessionID()}
		}
	}
	if socket == "" || errors.Is(call(socket, "hello", struct{}{}, nil), errNotRunning) {
		if socket, err = start(); err != nil {
			return screen.Session{}, err
		}
	}
	// No parent: started from within a terminal, the agent would otherwise end with that one.
	params := map[string]any{"argv": command, "cwd": dir, "no_parent": true, "no_notify": true,
		"size": map[string]int{"cols": cols, "rows": rows}, "labels": map[string]string{label: name}}
	if ownName.MatchString(name) {
		params["name"] = name
	}
	var t Terminal
	err = call(socket, "terminal.run", params, &t)
	if isKind(err, "name_taken") || isKind(err, "invalid_params") {
		delete(params, "name") // only the label counts
		err = call(socket, "terminal.run", params, &t)
	}
	if err != nil {
		return screen.Session{}, err
	}
	t.Socket = socket
	return t.session(), nil
}

// start starts the default core of the user, if it does not run, and returns its socket.
func start() (string, error) {
	path, err := program()
	if err != nil {
		return "", err
	}
	// Any other command than "server start" gives the core the environment of a login, and not that of this
	// process, which every terminal in it would get from then on.
	cmd := exec.Command(path, "server", "status")
	cmd.Env = state.ServerEnv()
	cmd.Dir = "/"
	cmd.WaitDelay = time.Second
	timer := time.AfterFunc(20*time.Second, func() { cmd.Process.Kill() })
	defer timer.Stop()
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("starting herdr-core: %w: %s", err, strings.TrimSpace(string(out)))
	}
	// HC_SOCKET and HC_SESSION were left out, so this is the default one.
	if data, err := os.ReadFile(filepath.Join(stateHome(), "herdr-core", "default", "core.lock")); err == nil {
		if s := strings.TrimSpace(string(data)); filepath.IsAbs(s) {
			return resolved(s), nil
		}
	}
	for _, dir := range runtimeDirs() {
		if s := filepath.Join(dir, "default.sock"); call(s, "hello", struct{}{}, nil) == nil {
			return resolved(s), nil
		}
	}
	return "", fmt.Errorf("%w after it was started", ErrNoAnswer)
}

// ViewArgs returns the arguments with which switchboard shows the terminal to a guest.
func (t Terminal) ViewArgs() []string {
	return []string{"pane-view", t.Socket, t.Address, strconv.Itoa(t.PID), t.Labels[label]}
}
