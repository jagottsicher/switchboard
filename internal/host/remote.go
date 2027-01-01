package host

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/jagottsicher/switchboard/internal/answer"
	"github.com/jagottsicher/switchboard/internal/restore"
	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/sessions"
	"github.com/jagottsicher/switchboard/internal/state"
	"github.com/jagottsicher/switchboard/internal/talk"
)

// Swappable for tests.
var (
	sshCommand    = "ssh"
	callTimeout   = 20 * time.Second
	helloTimeout  = 20 * time.Second
	controlDirFor = controlDir
	// retryAfter is how long a host that could not be reached is not tried again. Calls in
	// that time fail at once with the last error, so that an overview refreshing every few
	// seconds does not start ssh for an unreachable host each time.
	retryAfter = 30 * time.Second
)

// ErrOffline means that the host could not be reached.
var ErrOffline = errors.New("host is offline")

// ErrNoAnswer means that the host did not answer in time. The request may still have been
// carried out there, so it should not simply be repeated.
var ErrNoAnswer = errors.New("no answer in time; the request may still have been carried out there, so check before repeating it")

// Remote is a machine reached through the system ssh. Only the host alias is passed to ssh, so
// that ~/.ssh/config applies with its user, port, keys and jump hosts.
type Remote struct {
	name   string
	alias  string
	binary string

	mu        sync.Mutex
	elsewhere map[string]bool // the sessions of the last list that do not run in screen
	cmd       *exec.Cmd
	stdin     io.WriteCloser
	lines     chan []byte
	stderr    *bytes.Buffer
	nextID    int
	// readErr is the error that ended reading the answers, set before lines is closed.
	readErr *error

	failedAt time.Time // when the connection last failed
	lastErr  error
	user     string // the user switchboard runs as there, from the hello line
	mode     string // the mode of the server there, from the hello line

	// relayOnly marks a host that is reached only for the relay, see config.Host.RelayOnly.
	relayOnly bool

	// socket is the control socket of an open ssh connection, the only one to use, see Connected.
	socket string
	known  Known // the listing last written by remember
}

// NewRelayRemote returns a host that is reached only to carry messages between agents. It asks
// for serve --stdio --relay-only, and its ssh connection is kept apart from that of a host of
// the same machine and user that is reached with another key.
func NewRelayRemote(name, alias, binary string) *Remote {
	r := NewRemote(name, alias, binary)
	r.relayOnly = true
	return r
}

// RelayOnly reports whether the host is reached only for the relay: configured so, or because
// its server said so.
func (r *Remote) RelayOnly() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.relayOnly || r.mode == ModeRelayOnly
}

// ServerMode returns the mode the server reported, ModeRelayOnly or "", once it has been
// connected to.
func (r *Remote) ServerMode() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.mode
}

// NewRemote returns the host called name, reached with `ssh alias`. binary is the path of
// switchboard on that host; "~/" at its start stands for the home directory there.
func NewRemote(name, alias, binary string) *Remote {
	if alias == "" {
		alias = name
	}
	if binary == "" {
		binary = "switchboard"
	}
	return &Remote{name: name, alias: alias, binary: binary}
}

func (r *Remote) Name() string { return r.name }

// User returns the user switchboard runs as on the host, once it has been connected to, or ""
// before that and for servers that do not report it.
func (r *Remote) User() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.user
}

// controlDir returns a private directory for the ssh control sockets. Its path stays short,
// because Unix socket paths are limited to about 108 bytes.
func controlDir() (string, error) {
	dir := filepath.Join(os.Getenv("XDG_RUNTIME_DIR"), "switchboard")
	if os.Getenv("XDG_RUNTIME_DIR") == "" {
		dir = fmt.Sprintf("/tmp/switchboard-%d", os.Getuid())
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	return dir, os.Chmod(dir, 0o700)
}

// sshArgs returns the ssh arguments up to and including the host alias. Interactive sessions
// get a terminal and may ask for a password; the connection for requests may not.
func (r *Remote) sshArgs(interactive bool) []string {
	if r.socket != "" {
		// ProxyCommand=false keeps ssh from connecting by itself if the open connection is gone.
		return []string{"-T", "-o", "BatchMode=yes", "-o", "ConnectTimeout=1", "-o", "ControlMaster=no",
			"-o", "ControlPath=" + r.socket, "-o", "ProxyCommand=false", "--", r.alias}
	}
	args := []string{"-o", "ConnectTimeout=10", "-o", "ServerAliveInterval=15", "-o", "ServerAliveCountMax=3"}
	if interactive {
		// Without "Shared connection to HOST closed." after the attach; errors still show.
		args = append([]string{"-t", "-o", "LogLevel=ERROR"}, args...)
	} else {
		args = append([]string{"-T", "-o", "BatchMode=yes"}, args...)
	}
	if dir, err := controlDirFor(); err == nil {
		args = append(args, "-o", "ControlMaster=auto", "-o", "ControlPersist=10m",
			"-o", "ControlPath="+filepath.Join(dir, r.controlName()))
	}
	return append(args, "--", r.alias)
}

// controlName is the name of the control socket for ssh. %C hashes the real host, port and user,
// not the alias: a relay key for the same account must not share the connection of the full one,
// either way round.
func (r *Remote) controlName() string {
	if r.relayOnly {
		return "r-%C"
	}
	return "%C"
}

// shellQuote quotes s for a POSIX shell.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// remoteBinary returns the binary path for the remote shell. A leading "~/" becomes $HOME,
// because a quoted tilde is not expanded.
func remoteBinary(b string) string {
	if b == "~" {
		return `"$HOME"`
	}
	if rest, ok := strings.CutPrefix(b, "~/"); ok {
		return `"$HOME"/` + shellQuote(rest)
	}
	return shellQuote(b)
}

func (r *Remote) AttachCmd(id string) *exec.Cmd {
	args := r.sshArgs(true)
	r.mu.Lock()
	elsewhere := r.elsewhere[id]
	r.mu.Unlock()
	if elsewhere {
		// Only the host knows the server and the pane or terminal.
		return exec.Command(sshCommand, append(args, remoteBinary(r.binary), "attach", shellQuote(id))...)
	}
	for _, a := range screen.FitAttachArgs(id) {
		args = append(args, shellQuote(a))
	}
	return exec.Command(sshCommand, args...)
}

// start opens the connection and reads the hello line. r.mu is held.
func (r *Remote) start() error {
	args := append(r.sshArgs(false), remoteBinary(r.binary), "serve", "--stdio")
	if r.relayOnly {
		// With a forced command, sshd runs that one instead; without, the server restricts
		// itself all the same.
		args = append(args, "--relay-only")
	}
	cmd := exec.Command(sshCommand, args...)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	stderr := &bytes.Buffer{}
	cmd.Stderr = &limitedWriter{buf: stderr, max: 4096}
	// A background ssh master (ControlPersist) must not keep Wait from returning by holding a
	// pipe open.
	cmd.WaitDelay = 2 * time.Second
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("%s: starting ssh: %w", r.name, err)
	}
	lines := make(chan []byte, 1)
	readErr := new(error)
	go func() {
		defer close(lines)
		sc := bufio.NewScanner(stdout)
		sc.Buffer(make([]byte, 64<<10), maxLine)
		for sc.Scan() {
			lines <- append([]byte(nil), sc.Bytes()...)
		}
		*readErr = sc.Err()
	}()
	r.cmd, r.stdin, r.lines, r.stderr, r.readErr = cmd, stdin, lines, stderr, readErr

	var line []byte
	select {
	case l, ok := <-lines:
		if !ok {
			return r.fail(nil)
		}
		line = l
	case <-time.After(helloTimeout):
		return r.fail(fmt.Errorf("%s: %w: no answer within %s", r.name, ErrOffline, helloTimeout))
	}
	var h hello
	if err := json.Unmarshal(line, &h); err != nil || h.Switchboard != "switchboard" {
		return r.fail(fmt.Errorf("%s: unexpected output instead of switchboard: %q "+
			"(does the login shell print something?)", r.name, shorten(string(line))))
	}
	if h.Protocol != ProtocolVersion {
		return r.fail(fmt.Errorf("%s runs switchboard %s with protocol %d, this one speaks protocol %d; "+
			"install the same version on both machines", r.name, h.Version, h.Protocol, ProtocolVersion))
	}
	r.user, r.mode = h.User, h.Mode
	return nil
}

// fail closes the connection and returns err, or, if err is nil, an error derived from how ssh
// ended. r.mu is held.
func (r *Remote) fail(err error) error {
	cmd, stderr, lines := r.cmd, r.stderr, r.lines
	r.stdin.Close()
	r.cmd, r.stdin, r.lines, r.stderr = nil, nil, nil, nil
	go func() {
		for range lines {
		}
	}()
	if err != nil {
		cmd.Process.Kill()
		go cmd.Wait()
		return err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	var waitErr error
	select {
	case waitErr = <-done:
	case <-time.After(5 * time.Second):
		cmd.Process.Kill()
		waitErr = <-done
	}
	msg := strings.TrimSpace(stderr.String())
	var exit *exec.ExitError
	switch {
	case errors.As(waitErr, &exit) && exit.ExitCode() == 255:
		return fmt.Errorf("%s: %w: %s", r.name, ErrOffline, msg)
	case errors.As(waitErr, &exit) && exit.ExitCode() == 127:
		return fmt.Errorf("%s: switchboard not found as %q (exit 127); set binary for this host "+
			"in the config, for example ~/.local/bin/switchboard", r.name, r.binary)
	case strings.Contains(msg, `unknown command "serve"`):
		return fmt.Errorf("%s: the switchboard there is too old for remote use; update it", r.name)
	case strings.Contains(msg, "unknown flag: --relay-only"):
		return fmt.Errorf("%s: the switchboard there is too old for relay_only; update it there", r.name)
	case msg != "":
		return fmt.Errorf("%s: connection ended: %s", r.name, msg)
	}
	return fmt.Errorf("%s: connection ended", r.name)
}

func (r *Remote) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.cmd != nil {
		r.fail(errors.New("closed"))
	}
	r.lastErr = nil
	return nil
}

// call sends req and returns the response. Requests are sent one at a time over the same
// connection; a broken connection is reopened by the next call.
func (r *Remote) call(req request) (response, error) { return r.callFor(req, callTimeout) }

// minRate is the slowest link a transfer is given time for, in bytes per second.
const minRate = 128 << 10

// transferTime is how long payload bytes may take on top of callTimeout.
func transferTime(payload int64) time.Duration {
	return time.Duration(payload/minRate+1) * time.Second
}

// readFailed returns the error that ended reading the answers, if reading failed for another
// reason than the end of the connection.
func (r *Remote) readFailed() error {
	if r.readErr == nil || *r.readErr == nil {
		return nil
	}
	if errors.Is(*r.readErr, bufio.ErrTooLong) {
		return fmt.Errorf("%s: an answer was longer than %d MB", r.name, maxLine>>20)
	}
	return fmt.Errorf("%s: reading the answer: %w", r.name, *r.readErr)
}

// callFor is call with timeout for writing the request and reading the response together.
func (r *Remote) callFor(req request, timeout time.Duration) (response, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.cmd == nil {
		if r.lastErr != nil && time.Since(r.failedAt) < retryAfter {
			return response{}, r.lastErr
		}
		if err := r.start(); err != nil {
			r.failedAt, r.lastErr = time.Now(), err
			return response{}, err
		}
		r.lastErr = nil
	}
	r.nextID++
	req.ID = r.nextID
	data, err := json.Marshal(req)
	if err != nil {
		return response{}, err
	}
	deadline := time.NewTimer(timeout)
	defer deadline.Stop()
	noAnswer := func() error {
		return r.fail(fmt.Errorf("%s: %w (waited %s)", r.name, ErrNoAnswer, timeout))
	}
	// A large request on a stalled link blocks the write; the deadline covers it too.
	written := make(chan error, 1)
	stdin := r.stdin
	go func() {
		_, err := stdin.Write(append(data, '\n'))
		written <- err
	}()
	select {
	case err := <-written:
		if err != nil {
			return response{}, r.fail(nil)
		}
	case <-deadline.C:
		return response{}, noAnswer()
	}
	var line []byte
	select {
	case l, ok := <-r.lines:
		if !ok {
			if err := r.readFailed(); err != nil {
				return response{}, r.fail(err)
			}
			return response{}, r.fail(nil)
		}
		line = l
	case <-deadline.C:
		return response{}, noAnswer()
	}
	var resp response
	if err := json.Unmarshal(line, &resp); err != nil || resp.ID != req.ID {
		return response{}, r.fail(fmt.Errorf("%s: invalid response %q", r.name, shorten(string(line))))
	}
	if resp.Error != "" {
		if strings.HasPrefix(resp.Error, "unknown operation") {
			return resp, fmt.Errorf("%s: %w", r.name, talk.ErrTooOld)
		}
		return resp, remoteError{msg: resp.Error, code: codes[resp.Code]}
	}
	return resp, nil
}

func (r *Remote) List() (sessions.Listing, error) {
	resp, err := r.call(request{Op: opList, Tmux: true, Herdr: true})
	if err != nil {
		return sessions.Listing{}, err
	}
	var warn error
	if resp.Warn != "" {
		warn = errors.New(resp.Warn)
	}
	r.mu.Lock()
	mismatch := r.mode == ModeRelayOnly && !r.relayOnly
	r.mu.Unlock()
	if mismatch {
		warn = fmt.Errorf("%s only serves the relay of messages between agents; set relay_only = true "+
			"for it in the configuration", r.name)
	}
	elsewhere := map[string]bool{}
	for i := range resp.Infos {
		resp.Infos[i].Host = r.name
		if resp.Infos[i].Backend != "" {
			elsewhere[resp.Infos[i].ID] = true
		}
	}
	r.mu.Lock()
	r.elsewhere = elsewhere
	r.mu.Unlock()
	r.remember(resp.Infos)
	return sessions.Listing{Sessions: resp.Infos, Warn: warn}, nil
}

func (r *Remote) Find(query string) (screen.Session, int, error) {
	resp, err := r.call(request{Op: opFind, Query: query})
	if err != nil {
		return screen.Session{}, 0, err
	}
	if resp.Session == nil {
		return screen.Session{}, 0, fmt.Errorf("%s: no session in response", r.name)
	}
	return *resp.Session, resp.Window, nil
}

// TalkOutbox returns the messages in the outbox of the host, for a relay.
func (r *Remote) TalkOutbox() ([]talk.Outgoing, error) {
	out, _, err := r.TalkOutboxPage("", 0)
	return out, err
}

// TalkOutboxPage returns one page of the outbox of the host, see talk.Store.OutboxPage. A host
// with an older switchboard returns the whole outbox, and more is false.
func (r *Remote) TalkOutboxPage(after string, maxBytes int64) ([]talk.Outgoing, bool, error) {
	timeout := callTimeout
	if maxBytes > 0 {
		timeout += transferTime(maxBytes)
	}
	resp, err := r.callFor(request{Op: opTalkOutbox, After: after, MaxBytes: maxBytes}, timeout)
	return resp.Outbox, resp.More, err
}

// TalkAck removes delivered messages from the outbox of the host.
func (r *Remote) TalkAck(ids []string) error {
	_, err := r.call(request{Op: opTalkAck, IDs: ids})
	return err
}

// TalkDeliver puts a message into a mailbox on the host.
func (r *Remote) TalkDeliver(o talk.Outgoing) (talk.Message, error) {
	var payload int64
	for _, f := range o.Files {
		payload += int64(len(f.Data))
	}
	resp, err := r.callFor(request{Op: opTalkDeliver, Outgoing: &o}, callTimeout+transferTime(payload*4/3))
	if resp.Message == nil {
		return talk.Message{}, err
	}
	return *resp.Message, err
}

// TalkDirectory tells the host which agents of other hosts its agents may see and talk to.
func (r *Remote) TalkDirectory(d talk.Directory) error {
	_, err := r.call(request{Op: opTalkDirectory, Directory: &d})
	return err
}

// TalkInvitations exchanges the invitations to teams with the host, see talk.SyncInvitations.
func (r *Remote) TalkInvitations(set talk.InvitationSet) ([]talk.Decision, error) {
	resp, err := r.call(request{Op: opTalkInvitations, Invitations: &set})
	return resp.Decisions, err
}

func (r *Remote) Snapshot(id string, window int) ([]string, error) {
	resp, err := r.call(request{Op: opSnapshot, Session: id, Window: window})
	return resp.Lines, err
}

func (r *Remote) Hardcopy(id string, window int, scrollback bool) ([]string, error) {
	resp, err := r.call(request{Op: opHardcopy, Session: id, Window: window, Scrollback: scrollback})
	return resp.Lines, err
}

func (r *Remote) ToggleMouse(id string, window int) (bool, error) {
	resp, err := r.call(request{Op: opToggleMouse, Session: id, Window: window})
	if err != nil {
		return false, err
	}
	if resp.Mouse == nil {
		return false, fmt.Errorf("%s: no mouse state in response", r.name)
	}
	return *resp.Mouse, nil
}

func (r *Remote) Stuff(id string, window int, text string, enter bool) error {
	_, err := r.call(request{Op: opStuff, Session: id, Window: window, Text: text, Enter: enter})
	return err
}

func (r *Remote) ReadDialog(id string, window int) (answer.Dialog, error) {
	resp, err := r.call(request{Op: opReadDialog, Session: id, Window: window})
	if err != nil {
		return answer.Dialog{}, err
	}
	if resp.Dialog == nil {
		return answer.Dialog{}, fmt.Errorf("%s: no dialog in response", r.name)
	}
	return *resp.Dialog, nil
}

func (r *Remote) SendChoice(id string, window, n int, label, fingerprint string) error {
	_, err := r.call(request{Op: opSendChoice, Session: id, Window: window, N: n, Label: label, Fingerprint: fingerprint})
	return err
}

func (r *Remote) Start(dir, command string, size Size) (screen.Session, error) {
	resp, err := r.call(request{Op: opStart, Dir: dir, Command: command, Size: sizeRef(size)})
	if err != nil {
		return screen.Session{}, err
	}
	if resp.Session == nil {
		return screen.Session{}, fmt.Errorf("%s: no session in response", r.name)
	}
	return *resp.Session, nil
}

func (r *Remote) StartShell(dir string, size Size) (screen.Session, error) {
	resp, err := r.call(request{Op: opStartShell, Dir: dir, Size: sizeRef(size)})
	if err != nil {
		return screen.Session{}, err
	}
	if resp.Session == nil {
		return screen.Session{}, fmt.Errorf("%s: no session in response", r.name)
	}
	return *resp.Session, nil
}

func (r *Remote) StartOptions() (StartOptions, error) {
	resp, err := r.call(request{Op: opStartOptions, Herdr: true})
	if err != nil {
		return StartOptions{}, err
	}
	if resp.StartOptions == nil {
		return StartOptions{}, fmt.Errorf("%s: no options in response", r.name)
	}
	return *resp.StartOptions, nil
}

func (r *Remote) StartIn(in, dir, command string, shell bool, size Size) (screen.Session, error) {
	resp, err := r.call(request{Op: opStartIn, In: in, Dir: dir, Command: command, Shell: shell, Size: sizeRef(size)})
	if err != nil {
		return screen.Session{}, err
	}
	if resp.Session == nil {
		return screen.Session{}, fmt.Errorf("%s: no session in response", r.name)
	}
	return *resp.Session, nil
}

// sizeRef returns size for a request, or nil for the zero Size.
func sizeRef(size Size) *Size {
	if size == (Size{}) {
		return nil
	}
	return &size
}

func (r *Remote) CompleteDir(prefix string) ([]string, error) {
	resp, err := r.call(request{Op: opCompleteDir, Dir: prefix})
	return resp.Lines, err
}

// MarkUsed tells the host to record that id was just attached to and worked in by hand.
func (r *Remote) MarkUsed(id string) error {
	_, err := r.call(request{Op: opMarkUsed, Session: id})
	return err
}

func (r *Remote) PutFile(id string, window int, name string, data []byte) (string, error) {
	resp, err := r.callFor(request{Op: opPutFile, Session: id, Window: window,
		File: &UploadFile{Name: name, Data: data}}, callTimeout+transferTime(int64(len(data))*4/3))
	return resp.Path, err
}

func (r *Remote) SendText(id string, window, n int, label, fingerprint, text string) error {
	_, err := r.call(request{Op: opSendText, Session: id, Window: window, N: n, Label: label,
		Fingerprint: fingerprint, Text: text})
	return err
}

func (r *Remote) History(id string) ([]state.Event, error) {
	resp, err := r.call(request{Op: opHistory, Session: id})
	return resp.Events, err
}

func shorten(s string) string {
	if len(s) > 200 {
		return s[:200] + "…"
	}
	return s
}

// limitedWriter keeps the first max bytes written to it.
type limitedWriter struct {
	mu  sync.Mutex
	buf *bytes.Buffer
	max int
}

func (w *limitedWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if room := w.max - w.buf.Len(); room > 0 {
		w.buf.Write(p[:min(len(p), room)])
	}
	return len(p), nil
}

func (r *Remote) Restorable() ([]restore.Entry, error) {
	resp, err := r.call(request{Op: opRestorable})
	return resp.Restorable, err
}

// Restore restores one session per call, so that no call takes long enough to look like a broken
// connection: each shell may wait for its prompt.
func (r *Remote) Restore(names []string, size Size) ([]restore.Result, error) {
	pending, err := r.Restorable()
	if err != nil {
		return nil, err
	}
	var out []restore.Result
	for _, e := range restore.Select(pending, names, &out) {
		resp, err := r.call(request{Op: opRestore, Names: []string{e.ID}, Size: sizeRef(size)})
		if err != nil {
			return out, err
		}
		out = append(out, resp.Restored...)
	}
	return out, nil
}

func (r *Remote) Forget(names []string) error {
	_, err := r.call(request{Op: opRestoreForget, Names: names})
	return err
}

func (r *Remote) RestartPlan(ids []string) ([]Restart, error) {
	resp, err := r.call(request{Op: opRestartPlan, Names: ids})
	return resp.Restarts, err
}

func (r *Remote) Restart(id string, force bool) (Restart, error) {
	resp, err := r.callFor(request{Op: opRestart, Session: id, Force: force}, restartCheck)
	if err != nil {
		return Restart{}, err
	}
	if len(resp.Restarts) != 1 {
		return Restart{}, fmt.Errorf("%s: no answer to the restart", r.name)
	}
	return resp.Restarts[0], nil
}
