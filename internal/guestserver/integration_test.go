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

	"github.com/jagottsicher/switchboard/internal/guests"
	"github.com/jagottsicher/switchboard/internal/host"
	"github.com/jagottsicher/switchboard/internal/screen"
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

// TestGuestThroughOpenSSH lets a guest connect with the real ssh client, send text to a real
// screen session, attach to it, detach, and lose the right to attach while attached.
func TestGuestThroughOpenSSH(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_STATE_HOME", filepath.Join(dir, "state"))
	oe := enforceEvery
	enforceEvery = 100 * time.Millisecond
	t.Cleanup(func() { enforceEvery = oe })

	// A session that echoes what it gets, one line at a time.
	s, err := screen.New("itest-api", dir, []string{"sh", "-c", "while read -r line; do echo \"got: $line\"; done"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { exec.Command("screen", "-S", s.ID, "-X", "quit").Run() })
	hidden, err := screen.New("itest-hidden", dir, []string{"sleep", "600"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { exec.Command("screen", "-S", hidden.ID, "-X", "quit").Run() })

	// The guest's key, as a file for ssh.
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	block, _ := ssh.MarshalPrivateKey(priv, "")
	keyFile := filepath.Join(dir, "anna")
	os.WriteFile(keyFile, pem.EncodeToMemory(block), 0o600)
	signer, _ := ssh.NewSignerFromKey(priv)

	guestsFile := filepath.Join(dir, "guests.toml")
	save := func(allow string) {
		err := guests.Save(guestsFile, &guests.File{
			Guests: []guests.Guest{{Name: "anna", Keys: []string{authorized(signer, "anna")}}},
			Shares: []guests.Share{{Session: "itest-api", Guest: "anna", Allow: allow}},
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	save("attach")
	stateDir := filepath.Join(dir, "state", "switchboard")
	os.MkdirAll(stateDir, 0o700)
	srv, err := New(Options{
		HostKey: filepath.Join(dir, "host_key"), GuestsFile: guestsFile, StateDir: stateDir,
		Local: host.NewLocal(), Name: "itest", Log: log.New(io.Discard, "", 0),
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
	term := &terminal{t: t, ptmx: ptmx, cmd: cmd}
	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := ptmx.Read(buf)
			term.mu.Lock()
			term.out.Write(buf[:n])
			term.mu.Unlock()
			if err != nil {
				return
			}
		}
	}()
	t.Cleanup(func() { cmd.Process.Kill(); cmd.Wait(); ptmx.Close() })

	term.waitFor("guest anna on itest")
	term.waitFor("enter attach")
	if strings.Contains(term.text(), "itest-hidden") {
		t.Error("the guest sees a session that is not shared")
	}

	// Send a line.
	term.send("s")
	term.waitFor("Send to " + s.ID)
	term.send("hello from anna\r")
	sessionShows(t, s.ID, "got: hello from anna")

	// Attach, type, detach.
	term.send("\r")
	term.send("typed while attached\r")
	sessionShows(t, s.ID, "got: typed while attached")
	term.send("\x01d")
	term.waitFor("Back from " + s.ID)

	// Attach again and lose the right to attach.
	term.send("\r")
	time.Sleep(time.Second)
	save("send")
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

	entries, _ := guests.ReadLog(stateDir, 50)
	var events []string
	for _, e := range entries {
		if e.Guest == "anna" {
			events = append(events, e.Event)
		}
	}
	want := "connect send attach detach attach revoked detach disconnect"
	if got := strings.Join(events, " "); got != want {
		t.Errorf("audit log: %s, want %s", got, want)
	}
}
