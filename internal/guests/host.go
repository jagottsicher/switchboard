package guests

import (
	"errors"
	"fmt"
	"github.com/jagottsicher/switchboard/internal/safetext"
	"os"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/jagottsicher/switchboard/internal/answer"
	"github.com/jagottsicher/switchboard/internal/herdr"
	"github.com/jagottsicher/switchboard/internal/host"
	"github.com/jagottsicher/switchboard/internal/mux"
	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/sessions"
	"github.com/jagottsicher/switchboard/internal/state"
	"github.com/jagottsicher/switchboard/internal/tmux"
)

// Errors of a guest's requests.
var (
	ErrNotShared  = errors.New("this session is not shared with you")
	ErrNotAllowed = errors.New("not allowed")
	ErrGone       = errors.New("you are no longer a guest here")
)

// Host is this machine as one guest sees it: only the sessions shared with the guest, and only
// what the shares allow. It is the one place where the shares are enforced; the overview only
// hides keys that would be refused anyway. Every request checks the current guests.toml, so a
// share that is taken back applies at once, also to guests who are connected.
type Host struct {
	inner   host.Host
	watcher *Watcher
	log     *Log
	guest   string
	key     string // fingerprint of the key the guest connected with
	addr    string

	// TTY and Term are the guest's terminal, for attaching.
	TTY  *os.File
	Term string

	mu        sync.Mutex
	backends  map[string]string // what each session ever listed runs in, see Access
	listed    []sessions.Info   // shared sessions, as last listed
	listedAt  time.Time
	attachID  string // the session the guest is attached to, if any
	attachPID int    // the screen -x of that attach, once started
}

// NewHost returns the view of guest, who connected from addr with the key with the given
// fingerprint, onto inner.
func NewHost(inner host.Host, w *Watcher, log *Log, guest, key, addr string) *Host {
	return &Host{inner: inner, watcher: w, log: log, guest: guest, key: key, addr: addr}
}

// Guest returns the name of the guest.
func (h *Host) Guest() string { return h.guest }

func (h *Host) record(event, session, detail string) {
	if h.log != nil {
		h.log.Add(Entry{Event: event, Guest: h.guest, Key: h.key, Addr: h.addr, Session: session, Detail: detail})
	}
}

// Chatted records that the guest wrote text in the chat room room.
func (h *Host) Chatted(room, text string) {
	h.record(EventChat, room, clip(text))
}

// Denied records that the overview refused the guest something the shares do not allow, such
// as sending to a session shared for viewing.
func (h *Host) Denied(id string, need Access) {
	h.record(EventDenied, SessionName(id), need.String())
}

// Check returns ErrGone when the guest or the key the guest connected with has been removed,
// or the error that keeps guests.toml from being read. The server closes the connection then.
func (h *Host) Check() error {
	f, err := h.watcher.Current()
	if err != nil {
		return err
	}
	if name, ok := f.GuestForKey(h.key); !ok || name != h.guest {
		return ErrGone
	}
	return nil
}

// Access returns what the guest may do with the session with the given ID now.
func (h *Host) Access(id string) Access {
	if h.Check() != nil {
		return None
	}
	f, err := h.watcher.Current()
	if err != nil {
		return None
	}
	look := func() (backend string, known, listed bool) {
		h.mu.Lock()
		defer h.mu.Unlock()
		backend, known = h.backends[id]
		return backend, known, h.backends != nil
	}
	backend, known, listed := look()
	if !known && !listed {
		_, _ = h.List()
		backend, known, _ = look()
	}
	if !known {
		// It may have ended, and only its chat is left. A share for screen alone says nothing about
		// what ran elsewhere, so without knowing, all must be shared.
		least := min(f.Access(h.guest, id, ""), f.Access(h.guest, id, tmux.Backend))
		if herdr.Installed() {
			least = min(least, f.Access(h.guest, id, herdr.Backend))
		}
		return least
	}
	return f.Access(h.guest, id, backend)
}

// listTTL is how long the list of shared sessions is used to check requests before it is read
// again.
const listTTL = 5 * time.Second

// Name is empty: guests only ever see this machine.
func (h *Host) Name() string { return "" }

func (h *Host) List() (sessions.Listing, error) {
	if err := h.Check(); err != nil {
		return sessions.Listing{}, err
	}
	list, err := h.inner.List()
	if err != nil {
		return sessions.Listing{}, err
	}
	h.mu.Lock()
	if h.backends == nil {
		h.backends = map[string]string{}
	}
	for _, s := range list.Sessions {
		h.backends[s.ID] = s.Backend
	}
	h.mu.Unlock()
	var shared []sessions.Info
	for _, s := range list.Sessions {
		if h.Access(s.ID) >= View {
			// Guests see the branch and the counts, not which files changed or where the
			// repository lives.
			if s.Git != nil {
				g := s.Git.Public()
				s.Git = &g
			}
			s.Reach = nil // about messages between agents
			s.Where = ""  // names the owner's tmux session
			// "Woken by ..." names another session, which may not be shared with this guest
			// at all; whether it is or not, a guest does not need to know who runs it.
			if strings.HasPrefix(s.Message, sessions.WokenByPrefix) {
				s.Message = ""
			}
			shared = append(shared, s)
		}
	}
	h.mu.Lock()
	h.listed, h.listedAt = shared, time.Now()
	h.mu.Unlock()
	// Warnings are about this machine's own bookkeeping, which is none of the guest's business.
	return sessions.Listing{Sessions: shared}, nil
}

// session returns the shared session id if the guest has at least access need to it. Only
// IDs of listed sessions are accepted: screen resolves names loosely, so a made-up ID might
// otherwise reach a session that is not shared.
func (h *Host) session(id string, need Access) (sessions.Info, error) {
	if err := h.Check(); err != nil {
		return sessions.Info{}, err
	}
	if got := h.Access(id); got < need {
		h.record(EventDenied, SessionName(id), need.String())
		if got == None {
			return sessions.Info{}, ErrNotShared
		}
		return sessions.Info{}, fmt.Errorf("%w: %s is shared with you to %s only", ErrNotAllowed, SessionName(id), got)
	}
	find := func() (sessions.Info, bool) {
		h.mu.Lock()
		defer h.mu.Unlock()
		if time.Since(h.listedAt) > listTTL {
			return sessions.Info{}, false
		}
		for _, s := range h.listed {
			if s.ID == id {
				return s, true
			}
		}
		return sessions.Info{}, false
	}
	if s, ok := find(); ok {
		return s, nil
	}
	if _, err := h.List(); err != nil {
		return sessions.Info{}, err
	}
	if s, ok := find(); ok {
		return s, nil
	}
	return sessions.Info{}, ErrNotShared
}

func (h *Host) Find(query string) (screen.Session, int, error) {
	listed, err := h.List()
	if err != nil {
		return screen.Session{}, 0, err
	}
	infos := listed.Sessions
	list := make([]screen.Session, len(infos))
	for i, s := range infos {
		list[i] = s.Session
	}
	s, err := screen.Resolve(list, query)
	if err != nil {
		return s, 0, err
	}
	for _, info := range infos {
		if info.ID == s.ID {
			return s, info.Window(), nil
		}
	}
	return s, 0, nil
}

func (h *Host) Hardcopy(id string, window int, scrollback bool) ([]string, error) {
	if _, err := h.session(id, View); err != nil {
		return nil, err
	}
	return h.inner.Hardcopy(id, window, scrollback)
}

func (h *Host) Snapshot(id string, window int) ([]string, error) {
	if _, err := h.session(id, View); err != nil {
		return nil, err
	}
	return h.inner.Snapshot(id, window)
}

// maxLogged is how much of a text a guest sent goes into the audit log.
const maxLogged = 2000

func clip(s string) string { return safetext.Clip(s, maxLogged) }

func (h *Host) Stuff(id string, window int, text string, enter bool) error {
	if _, err := h.session(id, Send); err != nil {
		return err
	}
	err := h.inner.Stuff(id, window, text, enter)
	if err == nil {
		h.record(EventSend, SessionName(id), clip(text))
	}
	return err
}

// ToggleMouse needs send access: it changes what the terminal of everyone attached sends.
func (h *Host) ToggleMouse(id string, window int) (bool, error) {
	if _, err := h.session(id, Send); err != nil {
		return false, err
	}
	on, err := h.inner.ToggleMouse(id, window)
	if err == nil {
		state := "off"
		if on {
			state = "on"
		}
		h.record(EventSend, SessionName(id), "mouse tracking "+state)
	}
	return on, err
}

// MarkUsed is a no-op: "last used" shows what the owner last worked on by hand, not a guest.
// A guest attaching still changes screen's own attached state, though, which a listing's
// NoteAttached picks up regardless of who caused it; see "Known limitations" in the README.
func (h *Host) MarkUsed(string) error {
	return nil
}

func (h *Host) ReadDialog(id string, window int) (answer.Dialog, error) {
	if _, err := h.session(id, Send); err != nil {
		return answer.Dialog{}, err
	}
	return h.inner.ReadDialog(id, window)
}

func (h *Host) SendChoice(id string, window, n int, label, fingerprint string) error {
	if _, err := h.session(id, Send); err != nil {
		return err
	}
	err := h.inner.SendChoice(id, window, n, label, fingerprint)
	if err == nil {
		h.record(EventAnswer, SessionName(id), fmt.Sprintf("%d. %s", n, label))
	}
	return err
}

func (h *Host) SendText(id string, window, n int, label, fingerprint, text string) error {
	if _, err := h.session(id, Send); err != nil {
		return err
	}
	err := h.inner.SendText(id, window, n, label, fingerprint, text)
	if err == nil {
		h.record(EventAnswer, SessionName(id), clip(fmt.Sprintf("%d. %s: %s", n, label, text)))
	}
	return err
}

func (h *Host) Start(dir, command string, size host.Size) (screen.Session, error) {
	h.record(EventDenied, "", "start")
	return screen.Session{}, fmt.Errorf("%w: guests cannot start agents", ErrNotAllowed)
}

func (h *Host) StartShell(dir string, size host.Size) (screen.Session, error) {
	h.record(EventDenied, "", "start")
	return screen.Session{}, fmt.Errorf("%w: guests cannot start sessions", ErrNotAllowed)
}

func (h *Host) CompleteDir(prefix string) ([]string, error) {
	return nil, fmt.Errorf("%w: guests cannot start sessions", ErrNotAllowed)
}

// PutFile always refuses: it would let a guest read files on the owner's machine by naming them,
// since the upload reads a local path on whichever machine's switchboard calls it. Only the
// owner's own CLI and TUI ever call Host.PutFile with a path to read.
func (h *Host) PutFile(id string, _ int, _ string, _ []byte) (string, error) {
	h.record(EventDenied, SessionName(id), "put_file")
	return "", fmt.Errorf("%w: guests cannot upload files", ErrNotAllowed)
}

func (h *Host) History(id string) ([]state.Event, error) {
	if _, err := h.session(id, View); err != nil {
		return nil, err
	}
	return h.inner.History(id)
}

// previewWait is how long an attach waits for the display of a preview to go away. A preview
// usually takes about 100 ms; when somebody is attached, the guest waits this long for nothing.
const previewWait = 400 * time.Millisecond

// AttachCmd returns screen -x, or for an agent in tmux or herdr-core a view of its pane alone (see package paneview), on the guest's terminal, in a process group of its
// own. The terminal is deliberately not its controlling terminal: on macOS and the BSDs, the
// end of a session leader takes its controlling terminal away from every process, and the
// guest's overview must go on using it after the detach. Resized tells screen about a new window
// size instead. The window takes the size of the guest's terminal only while nobody else is
// attached, which is what a plain screen -x does. When attaching is not allowed, the command
// fails to start with the reason.
func (h *Host) AttachCmd(id string) *exec.Cmd {
	s, err := h.session(id, Attach)
	if err != nil {
		return &exec.Cmd{Path: "screen", Err: err}
	}
	if h.TTY == nil {
		return &exec.Cmd{Path: "screen", Err: errors.New("attaching needs a terminal")}
	}
	args := screen.AttachArgs(id)
	if s.Backend != "" {
		if args, err = mux.ViewArgs(id); err != nil {
			return &exec.Cmd{Path: s.Backend, Err: err}
		}
		self, err := Executable()
		if err != nil {
			return &exec.Cmd{Path: s.Backend, Err: err}
		}
		args = append([]string{self}, args...)
	}
	path, err := exec.LookPath(args[0])
	if err != nil {
		return &exec.Cmd{Path: args[0], Err: screen.ErrNotInstalled}
	}
	if s.Backend == "" {
		// A preview being read is not somebody else.
		screen.WaitDetached(id, previewWait)
	}
	cmd := exec.Command(path, args[1:]...)
	cmd.Env = attachEnv(h.Term)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = h.TTY, h.TTY, h.TTY
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	h.mu.Lock()
	h.attachID, h.attachPID = id, 0
	h.mu.Unlock()
	h.record(EventAttach, SessionName(id), "")
	return cmd
}

// Started tells the host the process of the attach it returned last. The overview calls it right
// after starting the command, so that a revoked share can end the attach.
func (h *Host) Started(p *os.Process) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.attachID != "" && p != nil {
		h.attachPID = p.Pid
	}
}

// attachEnv is the environment of screen -x for a guest: this process's environment without
// STY and with the guest's TERM. Nothing else the guest's client sent is passed on.
func attachEnv(term string) []string {
	var env []string
	for _, e := range screen.AttachEnv() {
		if strings.HasPrefix(e, "TERM=") || strings.HasPrefix(e, "TMUX=") || strings.HasPrefix(e, "TMUX_PANE=") {
			continue
		}
		env = append(env, e)
	}
	if term == "" {
		term = "xterm-256color"
	}
	return append(env, "TERM="+term)
}

// Detached records that the guest is back from attaching to id.
func (h *Host) Detached(id string) {
	h.mu.Lock()
	was := h.attachID == id
	if was {
		h.attachID, h.attachPID = "", 0
	}
	h.mu.Unlock()
	if was {
		h.record(EventDetach, SessionName(id), "")
	}
}

// Executable is this program, which also shows an agent in tmux to a guest. Swappable for tests.
var Executable = os.Executable

// Enforce applies changes of guests.toml to a connected guest. It ends a running attach whose
// share no longer allows attaching, and returns an error when the guest must be disconnected.
func (h *Host) Enforce() error {
	err := h.Check()
	h.mu.Lock()
	id, pid := h.attachID, h.attachPID
	h.mu.Unlock()
	if id != "" && pid > 0 && (err != nil || h.Access(id) < Attach) && h.endAttach(id, pid) {
		h.record(EventRevoked, SessionName(id), "attach ended")
	}
	if err != nil {
		h.record(EventRevoked, "", err.Error())
	}
	return err
}

// Resized tells a running attach that the guest's window changed size, as the terminal would tell
// a process it controls.
func (h *Host) Resized() {
	h.mu.Lock()
	pid := h.attachPID
	h.mu.Unlock()
	if pid > 0 {
		syscall.Kill(-pid, syscall.SIGWINCH)
	}
}

// EndAttach ends a running attach of the guest and reports whether there was one. screen -x runs
// in a session and process group of its own; it detaches when it is hung up, and the session
// itself keeps running.
func (h *Host) EndAttach() bool {
	h.mu.Lock()
	id, pid := h.attachID, h.attachPID
	h.mu.Unlock()
	return h.endAttach(id, pid)
}

// endAttach ends the attach to id with the process pid, if that is still the running attach, so
// that a decision about one attach never ends another one the guest started in the meantime.
func (h *Host) endAttach(id string, pid int) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if pid <= 0 || h.attachID != id || h.attachPID != pid {
		return false
	}
	h.attachPID = 0
	return syscall.Kill(-pid, syscall.SIGHUP) == nil
}

// Close records the end of an attach that was still running when the guest's overview ended,
// for instance because the guest's connection broke.
func (h *Host) Close() error {
	h.mu.Lock()
	id := h.attachID
	h.mu.Unlock()
	if id != "" {
		h.Detached(id)
	}
	return nil
}

var _ host.Host = (*Host)(nil)
