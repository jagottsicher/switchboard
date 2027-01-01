//go:build integration

package guestserver

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/creack/pty"
	"golang.org/x/crypto/ssh"

	"github.com/jagottsicher/switchboard/internal/chat"
	"github.com/jagottsicher/switchboard/internal/guests"
	"github.com/jagottsicher/switchboard/internal/host"
	"github.com/jagottsicher/switchboard/internal/mux"
	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/tmux"
)

// TestMain isolates the tests in their own socket directory, so they never touch the user's
// real sessions. The path stays short because Unix socket paths are limited to about 108 bytes.
func TestMain(m *testing.M) {
	for _, tool := range []string{"screen", "ssh"} {
		if _, err := exec.LookPath(tool); err != nil {
			fmt.Println(tool, "not installed, skipping integration tests")
			os.Exit(0)
		}
	}
	dir, err := os.MkdirTemp("/tmp", "sb")
	if err != nil {
		panic(err)
	}
	os.Chmod(dir, 0o700)
	os.Setenv("SCREENDIR", dir)
	os.Setenv("TMUX_TMPDIR", dir)
	os.Unsetenv("TMUX")
	code := m.Run()
	exec.Command("screen", "-wipe").Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

// terminal is the guest's side: the real OpenSSH client in a pseudo terminal.
type terminal struct {
	t    *testing.T
	ptmx *os.File
	cmd  *exec.Cmd
	mu   sync.Mutex
	out  bytes.Buffer
}

func (term *terminal) text() string {
	term.mu.Lock()
	defer term.mu.Unlock()
	return ansiSeq.ReplaceAllString(term.out.String(), "")
}

func (term *terminal) waitFor(what string) {
	term.t.Helper()
	for end := time.Now().Add(15 * time.Second); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		if strings.Contains(term.text(), what) {
			return
		}
	}
	txt := term.text()
	term.t.Fatalf("timed out waiting for %q; the terminal ends with:\n%s", what, txt[max(len(txt)-2000, 0):])
}

func (term *terminal) send(s string) {
	term.ptmx.Write([]byte(s))
	time.Sleep(150 * time.Millisecond)
}

// sessionShows waits until the screen of session id shows text.
func sessionShows(t *testing.T, id, text string) {
	t.Helper()
	var lines []string
	for end := time.Now().Add(10 * time.Second); time.Now().Before(end); time.Sleep(100 * time.Millisecond) {
		lines, _ = screen.Visible(id, 0)
		if strings.Contains(strings.Join(lines, "\n"), text) {
			return
		}
	}
	t.Fatalf("session %s does not show %q:\n%s", id, text, strings.Join(lines, "\n"))
}

// world is a server with one shared and one hidden real session, and the guest anna connected
// with the real ssh client.
type world struct {
	t               *testing.T
	session, hidden screen.Session
	stateDir        string
	chat            *chat.Store
	save            func(allow string)
	term            *terminal
	ssh             *exec.Cmd
}

func newWorld(t *testing.T, allow string) *world { return newWorldIn(t, allow, false) }

// newWorldIn is newWorld with the sessions in tmux if inTmux is set.
func newWorldIn(t *testing.T, allow string, inTmux bool) *world {
	t.Helper()
	w := &world{t: t}
	dir := t.TempDir()
	t.Setenv("XDG_STATE_HOME", filepath.Join(dir, "state"))
	oe := enforceEvery
	enforceEvery = 100 * time.Millisecond
	t.Cleanup(func() { enforceEvery = oe })

	// A session that echoes what it gets, one line at a time.
	var err error
	start := func(name string, command []string) (screen.Session, error) {
		return mux.New(map[bool]string{true: "tmux"}[inTmux], name, tmux.Place{}, dir, command, 80, 24)
	}
	w.session, err = start("itest-api", []string{"sh", "-c", "while read -r line; do echo \"got: $line\"; [ \"$line\" = size ] && stty size; done"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if inTmux {
			exec.Command("tmux", "kill-server").Run()
			return
		}
		exec.Command("screen", "-S", w.session.ID, "-X", "quit").Run()
	})
	w.hidden, err = start("itest-hidden", []string{"sleep", "600"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { exec.Command("screen", "-S", w.hidden.ID, "-X", "quit").Run() })

	// The guest's key, as a file for ssh.
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	block, _ := ssh.MarshalPrivateKey(priv, "")
	keyFile := filepath.Join(dir, "anna")
	os.WriteFile(keyFile, pem.EncodeToMemory(block), 0o600)
	signer, _ := ssh.NewSignerFromKey(priv)

	guestsFile := filepath.Join(dir, "guests.toml")
	w.save = func(allow string) {
		err := guests.Save(guestsFile, &guests.File{
			Guests: []guests.Guest{{Name: "anna", Keys: []string{authorized(signer, "anna")}}},
			Shares: []guests.Share{{Session: "itest-api", Guest: "anna", Allow: allow, Tmux: inTmux}},
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	w.save(allow)
	w.stateDir = filepath.Join(dir, "state", "switchboard")
	os.MkdirAll(w.stateDir, 0o700)
	w.chat, _ = chat.Open(filepath.Join(dir, "chat"))
	srv, err := New(Options{
		HostKey: filepath.Join(dir, "host_key"), GuestsFile: guestsFile, StateDir: w.stateDir,
		Local: host.NewLocal(), Name: "itest", Log: log.New(io.Discard, "", 0),
		Chat: w.chat, Owner: "jens",
	})
	if err != nil {
		t.Fatal(err)
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	served := make(chan struct{})
	go func() { srv.Serve(ctx, l); close(served) }()
	t.Cleanup(func() { cancel(); <-served })

	// The guest's ssh trusts the host key as a guest would after checking its fingerprint.
	_, port, _ := net.SplitHostPort(l.Addr().String())
	knownHosts := filepath.Join(dir, "known_hosts")
	os.WriteFile(knownHosts, []byte(fmt.Sprintf("[127.0.0.1]:%s %s", port,
		ssh.MarshalAuthorizedKey(srv.signer.PublicKey()))), 0o600)
	cmd := exec.Command("ssh", "-tt", "-p", port, "-i", keyFile, "-F", "/dev/null",
		"-o", "IdentitiesOnly=yes", "-o", "IdentityAgent=none", "-o", "BatchMode=yes",
		"-o", "UserKnownHostsFile="+knownHosts, "-o", "StrictHostKeyChecking=yes", "-l", "anyone", "127.0.0.1")
	cmd.Env = append(os.Environ(), "TERM=xterm-256color")
	ptmx, err := pty.StartWithSize(cmd, &pty.Winsize{Cols: 100, Rows: 24})
	if err != nil {
		t.Fatal(err)
	}
	w.ssh = cmd
	w.term = &terminal{t: t, ptmx: ptmx, cmd: cmd}
	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := ptmx.Read(buf)
			w.term.mu.Lock()
			w.term.out.Write(buf[:n])
			w.term.mu.Unlock()
			if err != nil {
				return
			}
		}
	}()
	t.Cleanup(func() { cmd.Process.Kill(); cmd.Wait(); ptmx.Close() })
	t.Cleanup(func() {
		if out := w.term.text(); t.Failed() {
			t.Logf("the guest saw last: %q", out[max(len(out)-1500, 0):])
		}
	})
	w.term.waitFor("guest anna on itest")
	return w
}

// events returns the audit log entries of anna, as their kinds.
func (w *world) events() string {
	entries, _ := guests.ReadLog(w.stateDir, 50)
	var events []string
	for _, e := range entries {
		if e.Guest == "anna" {
			events = append(events, e.Event)
		}
	}
	return strings.Join(events, " ")
}

// TestGuestThroughOpenSSH lets a guest connect with the real ssh client, send text to a real
// screen session, attach to it while changing the window size, detach, and lose the right to
// attach while attached.
func TestGuestThroughOpenSSH(t *testing.T) {
	w := newWorld(t, "attach")
	term, s, cmd := w.term, w.session, w.ssh
	term.waitFor("enter attach")
	if strings.Contains(term.text(), "itest-hidden") {
		t.Error("the guest sees a session that is not shared")
	}

	// Send a line.
	term.send("s")
	term.waitFor("Send to " + s.ID)
	term.send("hello from anna\r")
	sessionShows(t, s.ID, "got: hello from anna")

	// Attach, drag the window around, type, detach. The window changes must not hold up the
	// keys that follow.
	term.send("\r")
	sessionShows(t, s.ID, "got: hello from anna")
	for i := range 40 {
		pty.Setsize(term.ptmx, &pty.Winsize{Cols: uint16(80 + i%30), Rows: uint16(20 + i%10)})
		time.Sleep(5 * time.Millisecond)
	}
	term.send("typed while attached\r")
	sessionShows(t, s.ID, "got: typed while attached")
	// The session follows the guest's window.
	pty.Setsize(term.ptmx, &pty.Winsize{Cols: 90, Rows: 22})
	time.Sleep(500 * time.Millisecond)
	term.send("size\r")
	sessionShows(t, s.ID, "22 90")
	term.send("\x01d")
	term.waitFor("back from " + s.ID)

	// Attach again and lose the right to attach.
	term.send("\r")
	time.Sleep(time.Second)
	w.save("send")
	term.waitFor("attaching is no longer shared with you")
	if _, err := screen.Find(s.ID); err != nil {
		t.Errorf("the session ended with the attach: %v", err)
	}

	term.send("q")
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("ssh ended with %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("ssh did not end after q")
	}

	want := "connect send attach detach attach revoked detach disconnect"
	if got := w.events(); got != want {
		t.Errorf("audit log: %s, want %s", got, want)
	}
}

// TestGuestConnectionBreaksWhileAttached kills the guest's ssh while it is attached: the session
// must go on, detached, and the log must show the end of the attach.
func TestGuestConnectionBreaksWhileAttached(t *testing.T) {
	w := newWorld(t, "attach")
	w.term.waitFor("enter attach")
	w.term.send("\r")
	w.term.send("before the break\r")
	sessionShows(t, w.session.ID, "got: before the break")
	w.ssh.Process.Kill()
	w.ssh.Wait()
	for end := time.Now().Add(10 * time.Second); ; time.Sleep(100 * time.Millisecond) {
		list, _ := screen.List()
		state := screen.StateUnknown
		for _, x := range list {
			if x.ID == w.session.ID {
				state = x.State
			}
		}
		if state == screen.StateDetached && strings.HasSuffix(w.events(), "detach disconnect") {
			break
		}
		if time.Now().After(end) {
			t.Fatalf("session state %s, log %q", state, w.events())
		}
	}
	if out, _ := exec.Command("pgrep", "-f", "screen -x "+w.session.ID).Output(); len(out) > 0 {
		t.Errorf("screen -x is still running: %s", out)
	}
}

// TestGuestChatThroughOpenSSH: the owner writes in the room of a shared session, the guest reads
// it in the overview and answers, and the answer is logged.
func TestGuestChatThroughOpenSSH(t *testing.T) {
	w := newWorld(t, "view")
	term, s := w.term, w.session
	term.waitFor("c chat")
	if _, err := w.chat.Post(chat.SessionRoom(s.ID), "jens", chat.RoleOwner, "hi anna, look at the test"); err != nil {
		t.Fatal(err)
	}
	term.waitFor("chat 1")
	term.send("c")
	term.waitFor("jens (owner): hi anna, look at the test")
	term.send("on it\r")
	for end := time.Now().Add(15 * time.Second); ; time.Sleep(100 * time.Millisecond) {
		msgs, _ := w.chat.Read(chat.SessionRoom(s.ID), 0)
		if len(msgs) == 2 && msgs[1].From == "anna" && msgs[1].Role == chat.RoleGuest && msgs[1].Text == "on it" {
			break
		}
		if time.Now().After(end) {
			t.Fatalf("the answer did not arrive: %+v", msgs)
		}
	}
	// The overview logs the message right after posting it, so the log may lag a moment.
	for end := time.Now().Add(5 * time.Second); ; time.Sleep(50 * time.Millisecond) {
		ev := w.events()
		if strings.Contains(ev, "chat") {
			break
		}
		if time.Now().After(end) {
			t.Fatalf("audit log: %s", ev)
		}
	}
	// The room of a session that is not shared stays closed to the guest.
	w.chat.Post(chat.SessionRoom(w.hidden.ID), "jens", chat.RoleOwner, "secret")
	term.send("\x1b")
	time.Sleep(2500 * time.Millisecond)
	if strings.Contains(term.text(), "secret") {
		t.Error("the guest sees the chat of a session that is not shared")
	}
}

// TestGuestInTmuxThroughOpenSSH is TestGuestThroughOpenSSH with an agent in tmux: the guest sees its
// pane alone and does not change it.
func TestGuestInTmuxThroughOpenSSH(t *testing.T) {
	if _, err := exec.LookPath("tmux"); err != nil {
		t.Skip("tmux is not installed")
	}
	bin := filepath.Join(t.TempDir(), "switchboard")
	if out, err := exec.Command("go", "build", "-o", bin, "../../cmd/switchboard").CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	orig := guests.Executable
	t.Cleanup(func() { guests.Executable = orig })
	guests.Executable = func() (string, error) { return bin, nil }

	w := newWorldIn(t, "attach", true)
	term, id := w.term, w.session.ID
	term.waitFor("enter attach")
	if text := term.text(); strings.Contains(text, "itest-hidden") || strings.Contains(text, "itest-api:0") {
		t.Error("the guest learns of other sessions, or of the names in the owner's tmux")
	}
	shows := func(text string) {
		t.Helper()
		for end := time.Now().Add(10 * time.Second); ; time.Sleep(100 * time.Millisecond) {
			lines, err := mux.Hardcopy(id, 0)
			if strings.Contains(strings.Join(lines, "\n"), text) {
				return
			}
			if time.Now().After(end) {
				t.Fatalf("%q does not show up: %v %q", text, err, lines)
			}
		}
	}
	term.send("s")
	term.waitFor("Send to " + id)
	term.send("hello from anna\r")
	shows("got: hello from anna")

	term.send("\r")
	term.waitFor("Ctrl-b d: back")
	for i := range 40 {
		pty.Setsize(term.ptmx, &pty.Winsize{Cols: uint16(80 + i%30), Rows: uint16(20 + i%10)})
		time.Sleep(5 * time.Millisecond)
	}
	term.send("typed while attached\r")
	shows("got: typed while attached")
	pty.Setsize(term.ptmx, &pty.Winsize{Cols: 60, Rows: 15})
	term.send("size\r")
	shows("24 80") // the size it has for its owner
	pty.Setsize(term.ptmx, &pty.Winsize{Cols: 100, Rows: 24})
	term.send("\x02d")
	term.waitFor("back from " + id)

	term.send("\r")
	time.Sleep(time.Second)
	w.save("send")
	term.waitFor("attaching is no longer shared with you")
	shows("got: typed while attached") // the agent goes on
	w.save("attach")
	time.Sleep(3 * time.Second)

	// The connection breaks while the guest is attached.
	term.send("\r")
	time.Sleep(time.Second)
	w.ssh.Process.Kill()
	w.ssh.Wait()
	want := "connect send attach detach attach revoked detach attach detach disconnect"
	for end := time.Now().Add(10 * time.Second); w.events() != want; time.Sleep(100 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("audit log: %s, want %s", w.events(), want)
		}
	}
	for end := time.Now().Add(5 * time.Second); ; time.Sleep(100 * time.Millisecond) {
		out, _ := exec.Command("pgrep", "-f", bin+" pane-view").Output()
		if len(out) == 0 {
			break
		}
		if time.Now().After(end) {
			t.Fatalf("a view is left behind: %s", out)
		}
	}
	shows("got: typed while attached")
}
