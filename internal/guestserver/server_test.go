package guestserver

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"io"
	"log"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"

	"github.com/jagottsicher/switchboard/internal/answer"
	"github.com/jagottsicher/switchboard/internal/guests"
	"github.com/jagottsicher/switchboard/internal/host"
	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/sessions"
	"github.com/jagottsicher/switchboard/internal/state"
)

// machine is a fake machine with two sessions.
type machine struct{}

func (machine) Name() string                                { return "" }
func (machine) Snapshot(id string, _ int) ([]string, error) { return []string{"screen of " + id}, nil }
func (machine) List() (sessions.Listing, error) {
	return sessions.Listing{Sessions: []sessions.Info{
		{Session: screen.Session{ID: "1.api", Name: "api", State: screen.StateDetached}},
		{Session: screen.Session{ID: "2.secret", Name: "secret", State: screen.StateDetached}},
	}}, nil
}
func (machine) Find(string) (screen.Session, int, error) {
	return screen.Session{}, 0, errors.New("no")
}
func (machine) Hardcopy(id string, _ int, _ bool) ([]string, error) {
	return []string{"screen of " + id}, nil
}
func (machine) Stuff(string, int, string, bool) error             { return nil }
func (machine) ReadDialog(string, int) (answer.Dialog, error)     { return answer.Dialog{}, nil }
func (machine) SendChoice(string, int, int, string, string) error { return nil }
func (machine) SendText(string, int, int, string, string, string) error {
	return nil
}
func (machine) Start(string, string, host.Size) (screen.Session, error) { return screen.Session{}, nil }
func (machine) ToggleMouse(string, int) (bool, error)                   { return false, nil }
func (machine) StartShell(string, host.Size) (screen.Session, error)    { return screen.Session{}, nil }
func (machine) CompleteDir(string) ([]string, error)                    { return nil, nil }
func (machine) PutFile(string, int, string, []byte) (string, error)     { return "/machine/upload", nil }
func (machine) History(string) ([]state.Event, error)                   { return nil, nil }
func (machine) AttachCmd(string) *exec.Cmd                              { return exec.Command("true") }
func (machine) MarkUsed(string) error                                   { return nil }
func (machine) Close() error                                            { return nil }

type fixture struct {
	addr       string
	guestsFile string
	stateDir   string
	anna       ssh.Signer
	hostKey    ssh.PublicKey
}

func newSigner(t *testing.T) ssh.Signer {
	t.Helper()
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	s, err := ssh.NewSignerFromKey(priv)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func authorized(s ssh.Signer, comment string) string {
	return strings.TrimSpace(string(ssh.MarshalAuthorizedKey(s.PublicKey()))) + " " + comment
}

// start runs a server for the guest anna, who may view the session api.
func start(t *testing.T) *fixture {
	t.Helper()
	oe, ok := enforceEvery, keepaliveEvery
	enforceEvery, keepaliveEvery = 50*time.Millisecond, time.Hour
	t.Cleanup(func() { enforceEvery, keepaliveEvery = oe, ok })
	dir := t.TempDir()
	f := &fixture{guestsFile: filepath.Join(dir, "guests.toml"), stateDir: filepath.Join(dir, "state"), anna: newSigner(t)}
	os.MkdirAll(f.stateDir, 0o700)
	err := guests.Save(f.guestsFile, &guests.File{
		Guests: []guests.Guest{{Name: "anna", Keys: []string{authorized(f.anna, "anna@test")}}},
		Shares: []guests.Share{{Session: "api", Guest: "anna", Allow: "view"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	srv, err := New(Options{
		HostKey: filepath.Join(dir, "host_key"), GuestsFile: f.guestsFile, StateDir: f.stateDir,
		Local: machine{}, Name: "testbox", Log: log.New(io.Discard, "", 0),
	})
	if err != nil {
		t.Fatal(err)
	}
	f.hostKey = srv.signer.PublicKey()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	f.addr = l.Addr().String()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- srv.Serve(ctx, l) }()
	t.Cleanup(func() {
		cancel()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Error("the server did not stop")
		}
	})
	return f
}

func (f *fixture) dial(t *testing.T, auth ...ssh.AuthMethod) (*ssh.Client, error) {
	t.Helper()
	return ssh.Dial("tcp", f.addr, &ssh.ClientConfig{
		User: "whoever", Auth: auth, HostKeyCallback: ssh.FixedHostKey(f.hostKey), Timeout: 5 * time.Second,
	})
}

func (f *fixture) connect(t *testing.T) *ssh.Client {
	t.Helper()
	c, err := f.dial(t, ssh.PublicKeys(f.anna))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	return c
}

func (f *fixture) log(t *testing.T) string {
	t.Helper()
	entries, err := guests.ReadLog(f.stateDir, 100)
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	for _, e := range entries {
		b.WriteString(e.Event + " " + e.Guest + " " + e.Detail + "\n")
	}
	return b.String()
}

func eventually(t *testing.T, what string, cond func() bool, show ...*screenOutput) {
	t.Helper()
	for end := time.Now().Add(8 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		if cond() {
			return
		}
	}
	for _, o := range show {
		txt := o.text()
		t.Logf("terminal output ends with:\n%s", txt[max(len(txt)-1500, 0):])
	}
	t.Fatalf("timed out waiting for %s", what)
}

func TestUnknownKeysAndPasswordsAreRejected(t *testing.T) {
	f := start(t)
	mallory := newSigner(t)
	if _, err := f.dial(t, ssh.PublicKeys(mallory)); err == nil {
		t.Fatal("unknown key let in")
	}
	if _, err := f.dial(t, ssh.Password("secret")); err == nil {
		t.Fatal("password let in")
	}
	fp := ssh.FingerprintSHA256(mallory.PublicKey())
	eventually(t, "the rejection in the log", func() bool { return strings.Contains(f.log(t), "rejected  keys "+fp) })
}

func TestCommandsSubsystemsAndForwardingAreRefused(t *testing.T) {
	f := start(t)
	c := f.connect(t)

	s, _ := c.NewSession()
	var stderr bytes.Buffer
	s.Stderr = &stderr
	err := s.Run("cat /etc/passwd")
	var exit *ssh.ExitError
	if !errors.As(err, &exit) || exit.ExitStatus() != 1 || !strings.Contains(stderr.String(), "only shows the overview") {
		t.Errorf("exec: %v, stderr %q", err, stderr.String())
	}

	s, _ = c.NewSession()
	if err := s.RequestSubsystem("sftp"); err == nil {
		t.Error("sftp accepted")
	}
	s.Close()

	s, _ = c.NewSession()
	stderr.Reset()
	s.Stderr = &stderr
	s.Shell()
	if err := s.Wait(); !errors.As(err, &exit) || !strings.Contains(stderr.String(), "needs a terminal") {
		t.Errorf("shell without a terminal: %v, stderr %q", err, stderr.String())
	}

	if conn, err := c.Dial("tcp", "127.0.0.1:22"); err == nil {
		conn.Close()
		t.Error("local port forwarding accepted")
	}
	if l, err := c.Listen("tcp", "127.0.0.1:0"); err == nil {
		l.Close()
		t.Error("remote port forwarding accepted")
	}
	log := f.log(t)
	for _, want := range []string{"refused anna command cat /etc/passwd", "refused anna subsystem sftp",
		"refused anna session without a terminal", "refused anna channel direct-tcpip"} {
		if !strings.Contains(log, want) {
			t.Errorf("log lacks %q:\n%s", want, log)
		}
	}
}

var ansiSeq = regexp.MustCompile(`\x1b\[[0-9;?]*[A-Za-z]|\x1b[()][0-9A-Za-z]|\x1b[=>]`)

// screenOutput collects what the guest's terminal receives.
type screenOutput struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (o *screenOutput) Write(p []byte) (int, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.buf.Write(p)
}

func (o *screenOutput) text() string {
	o.mu.Lock()
	defer o.mu.Unlock()
	return ansiSeq.ReplaceAllString(o.buf.String(), "")
}

// overview opens a guest session with a terminal and returns its input and output.
func overview(t *testing.T, c *ssh.Client) (*ssh.Session, io.Writer, *screenOutput) {
	t.Helper()
	s, err := c.NewSession()
	if err != nil {
		t.Fatal(err)
	}
	out := &screenOutput{}
	s.Stdout, s.Stderr = out, out
	in, _ := s.StdinPipe()
	if err := s.RequestPty("xterm-256color", 24, 100, ssh.TerminalModes{}); err != nil {
		t.Fatal(err)
	}
	if err := s.Shell(); err != nil {
		t.Fatal(err)
	}
	return s, in, out
}

func TestGuestSeesOnlySharedSessions(t *testing.T) {
	f := start(t)
	c := f.connect(t)
	s, in, out := overview(t, c)
	eventually(t, "the overview", func() bool {
		txt := out.text()
		return strings.Contains(txt, "guest anna on testbox") && strings.Contains(txt, "screen of 1.api")
	})
	if strings.Contains(out.text(), "secret") {
		t.Error("an unshared session is visible")
	}
	eventually(t, "the presence file", func() bool {
		o := guests.Online(f.stateDir)
		return len(o) == 1 && o[0].Guest == "anna" && o[0].Session == "api"
	})
	// view access offers neither sending nor attaching.
	if txt := out.text(); strings.Contains(txt, "s send") || strings.Contains(txt, "enter attach") {
		t.Errorf("view access offers more keys: %q", txt[max(len(txt)-200, 0):])
	}
	in.Write([]byte("s"))
	eventually(t, "the refusal", func() bool { return strings.Contains(out.text(), "shared with you to view only") })

	// A smaller window reaches the overview, which then draws the session view lower down.
	if err := s.WindowChange(12, 60); err != nil {
		t.Fatal(err)
	}
	in.Write([]byte("q"))
	if err := s.Wait(); err != nil {
		t.Errorf("quitting: %v", err)
	}
	eventually(t, "the presence file to go", func() bool { return len(guests.Online(f.stateDir)) == 0 })
	c.Close()
	eventually(t, "the disconnect in the log", func() bool { return strings.Contains(f.log(t), "disconnect anna") })
}

func TestRemovedGuestIsDisconnected(t *testing.T) {
	f := start(t)
	c := f.connect(t)
	s, _, out := overview(t, c)
	eventually(t, "the overview", func() bool { return strings.Contains(out.text(), "screen of 1.api") })

	// Taking back the share hides the session at the next refresh.
	file, _ := guests.Load(f.guestsFile)
	file.Shares = nil
	guests.Save(f.guestsFile, file)
	eventually(t, "the session to disappear", func() bool {
		return strings.Contains(out.text(), "No session is shared with you")
	}, out)

	file.Guests = nil
	guests.Save(f.guestsFile, file)
	done := make(chan error, 1)
	go func() { done <- s.Wait() }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the removed guest stayed connected")
	}
	if !strings.Contains(out.text(), "you are no longer a guest here") {
		t.Error("the guest was not told why")
	}
	eventually(t, "the revocation in the log", func() bool {
		return strings.Contains(f.log(t), "revoked anna you are no longer a guest here")
	})
	if _, err := f.dial(t, ssh.PublicKeys(f.anna)); err == nil {
		t.Error("the removed guest could connect again")
	}
}

func TestHostKeyIsCreatedOnceAndPrivate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "keys", "host_key")
	a, err := LoadHostKey(path)
	if err != nil {
		t.Fatal(err)
	}
	info, _ := os.Stat(path)
	if info.Mode().Perm() != 0o600 {
		t.Errorf("mode %v", info.Mode().Perm())
	}
	b, err := LoadHostKey(path)
	if err != nil || !bytes.Equal(a.PublicKey().Marshal(), b.PublicKey().Marshal()) {
		t.Errorf("second load gave another key: %v", err)
	}
	os.Chmod(path, 0o644)
	if _, err := LoadHostKey(path); err == nil {
		t.Error("readable host key accepted")
	}
}

func TestBrokenGuestsFileKeepsTheServerFromStarting(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "guests.toml")
	os.WriteFile(file, []byte("[[guest]]\nname = 'Not Valid'\n"), 0o600)
	_, err := New(Options{HostKey: filepath.Join(dir, "key"), GuestsFile: file, StateDir: dir, Local: machine{}})
	if err == nil || !strings.Contains(err.Error(), "guest name") {
		t.Errorf("New = %v", err)
	}
}

// TestIdleConnectionsCannotKeepGuestsOut opens more silent connections than may wait for
// authentication; a guest must still get in.
func TestIdleConnectionsCannotKeepGuestsOut(t *testing.T) {
	f := start(t)
	var idle []net.Conn
	for range maxPending + 4 {
		c, err := net.Dial("tcp", f.addr)
		if err != nil {
			t.Fatal(err)
		}
		idle = append(idle, c)
	}
	defer func() {
		for _, c := range idle {
			c.Close()
		}
	}()
	time.Sleep(100 * time.Millisecond)
	c, err := f.dial(t, ssh.PublicKeys(f.anna))
	if err != nil {
		t.Fatalf("a guest could not connect past idle connections: %v", err)
	}
	c.Close()
}

// TestRemovedGuestWithoutOverviewIsDisconnected covers a connection that runs no overview, as
// with ssh -N.
func TestRemovedGuestWithoutOverviewIsDisconnected(t *testing.T) {
	f := start(t)
	c := f.connect(t)
	file, _ := guests.Load(f.guestsFile)
	file.Guests, file.Shares = nil, nil
	guests.Save(f.guestsFile, file)
	done := make(chan error, 1)
	go func() { done <- c.Wait() }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the removed guest without an overview stayed connected")
	}
	eventually(t, "the revocation in the log", func() bool {
		return strings.Contains(f.log(t), "revoked anna you are no longer a guest here")
	})
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

// What the overview writes is read on after the guest's connection broke off.
func TestForwardReadsOnWithoutAGuest(t *testing.T) {
	r, w := io.Pipe()
	go forward(brokenWriter{}, r)
	written := make(chan struct{})
	go func() {
		for range 3 {
			w.Write([]byte("output"))
		}
		close(written)
	}()
	select {
	case <-written:
	case <-time.After(5 * time.Second):
		t.Fatal("writing blocks")
	}
	w.Close()
}
