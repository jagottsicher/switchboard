package guests

import (
	"errors"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestHostReadOnlyRequests(t *testing.T) {
	h, _, _, _ := guestHost(t, Share{Session: "api", Guest: "anna", Allow: "view"})
	if _, err := h.History("1.api"); err != nil {
		t.Errorf("History with view access: %v", err)
	}
	if _, err := h.History("2.web"); !errors.Is(err, ErrNotShared) {
		t.Errorf("History of an unshared session: %v", err)
	}
	if _, err := h.ReadDialog("1.api", 0); !errors.Is(err, ErrNotAllowed) {
		t.Errorf("ReadDialog with view access: %v", err)
	}
	if h.Name() != "" || h.Guest() != "anna" {
		t.Errorf("Name %q, Guest %q", h.Name(), h.Guest())
	}
}

func TestAttachEnvKeepsOnlyTheGuestsTerm(t *testing.T) {
	t.Setenv("TERM", "dumb")
	t.Setenv("STY", "123.outer")
	env := strings.Join(attachEnv("xterm-kitty"), "\n")
	if !strings.Contains(env, "TERM=xterm-kitty") || strings.Contains(env, "TERM=dumb") || strings.Contains(env, "STY=") {
		t.Errorf("env:\n%s", env)
	}
	if !strings.Contains(strings.Join(attachEnv(""), "\n"), "TERM=xterm-256color") {
		t.Error("no default TERM")
	}
}

func TestAttachNeedsATerminal(t *testing.T) {
	h, _, _, _ := guestHost(t, Share{Session: "api", Guest: "anna", Allow: "attach"})
	if err := h.AttachCmd("1.api").Start(); err == nil || !strings.Contains(err.Error(), "terminal") {
		t.Errorf("attach without a terminal: %v", err)
	}
}

// TestRevokedAttachIsHungUp runs a stand-in for screen -x in a process group of its own, as
// AttachCmd starts it, and checks that taking back the share hangs it up.
func TestRevokedAttachIsHungUp(t *testing.T) {
	h, _, path, dir := guestHost(t, Share{Session: "api", Guest: "anna", Allow: "attach"})
	tty, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer tty.Close()
	h.TTY = tty
	cmd := h.AttachCmd("1.api")
	if cmd.Err != nil {
		t.Skipf("screen is not installed: %v", cmd.Err)
	}
	// Run sleep instead of screen, with the settings of the attach.
	stand := exec.Command("sleep", "30")
	stand.SysProcAttr = cmd.SysProcAttr
	if err := stand.Start(); err != nil {
		t.Fatal(err)
	}
	h.Started(stand.Process)
	done := make(chan error, 1)
	go func() { done <- stand.Wait() }()

	h.Resized() // SIGWINCH is ignored by sleep; it must not end it
	select {
	case <-done:
		t.Fatal("a window change ended the attach")
	case <-time.After(100 * time.Millisecond):
	}
	if err := h.Enforce(); err != nil {
		t.Fatal(err)
	}

	f, _ := Load(path)
	f.Shares[0].Allow = "send"
	time.Sleep(10 * time.Millisecond)
	Save(path, f)
	if err := h.Enforce(); err != nil {
		t.Fatalf("Enforce: %v", err)
	}
	select {
	case err := <-done:
		var exit *exec.ExitError
		if !errors.As(err, &exit) || exit.Sys().(syscall.WaitStatus).Signal() != syscall.SIGHUP {
			t.Errorf("the attach ended with %v, want SIGHUP", err)
		}
	case <-time.After(3 * time.Second):
		stand.Process.Kill()
		t.Fatal("the revoked attach kept running")
	}
	h.Close()
	entries, _ := ReadLog(dir, 20)
	var events []string
	for _, e := range entries {
		events = append(events, e.Event)
	}
	if got := strings.Join(events, " "); got != "attach revoked detach" {
		t.Errorf("log: %s", got)
	}
	if h.EndAttach() {
		t.Error("EndAttach found an attach after the end")
	}
}

// TestEndAttachLeavesANewerAttachAlone checks that a decision about one attach does not end the
// next one.
func TestEndAttachLeavesANewerAttachAlone(t *testing.T) {
	h, _, _, _ := guestHost(t, Share{Session: "*", Guest: "anna", Allow: "attach"})
	stand := exec.Command("sleep", "30")
	stand.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := stand.Start(); err != nil {
		t.Fatal(err)
	}
	defer stand.Process.Kill()
	h.mu.Lock()
	h.attachID, h.attachPID = "2.web", stand.Process.Pid
	h.mu.Unlock()
	if h.endAttach("1.api", stand.Process.Pid) {
		t.Error("ended the attach to 2.web for a decision about 1.api")
	}
	if h.endAttach("2.web", stand.Process.Pid+1) {
		t.Error("ended an attach with another process")
	}
	if !h.endAttach("2.web", stand.Process.Pid) {
		t.Error("did not end the matching attach")
	}
}

func TestSnapshotNeedsAShare(t *testing.T) {
	h, _, _, _ := guestHost(t, Share{Session: "api", Guest: "anna", Allow: "view"})
	if lines, err := h.Snapshot("1.api", 0); err != nil || lines[0] != "colored 1.api" {
		t.Errorf("Snapshot of a shared session: %q, %v", lines, err)
	}
	if _, err := h.Snapshot("2.web", 0); !errors.Is(err, ErrNotShared) {
		t.Errorf("Snapshot of an unshared session: %v", err)
	}
}
