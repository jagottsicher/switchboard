//go:build integration

package sessions

import (
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/state"
)

// TestCollectIgnoresItsOwnColoredCapture: the TUI's colored peek reads a session's screen with
// screen.Snapshot, which briefly attaches a display of its own; that display is visible to
// screen -ls as "attached" while it runs (confirmed separately against a real screen). Collect
// must not read that as someone attaching to the session by hand and then detaching again.
func TestCollectIgnoresItsOwnColoredCapture(t *testing.T) {
	if _, err := exec.LookPath("screen"); err != nil {
		t.Skip("screen not installed")
	}
	screens, err := os.MkdirTemp("/tmp", "sbsc")
	if err != nil {
		t.Fatal(err)
	}
	os.Chmod(screens, 0o700)
	t.Setenv("SCREENDIR", screens)
	t.Setenv("TMUX_TMPDIR", screens)
	t.Setenv("TMUX", "")
	t.Cleanup(func() { os.RemoveAll(screens) })

	dir := t.TempDir()
	store, err := state.Open(dir)
	if err != nil {
		t.Fatal(err)
	}

	s, err := screen.New("captest", t.TempDir(), []string{"sh"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { exec.Command("screen", "-S", s.ID, "-X", "quit").Run() })
	time.Sleep(300 * time.Millisecond)

	if _, err := Collect(store, Options{}); err != nil {
		t.Fatal(err)
	}

	// A refresh landing while the capture's display is still attached must not read that as a
	// hand attach; one landing right after it detaches must not read that as a hand detach
	// either. Poll concurrently with the capture to give both a chance to happen, the same as
	// an overview polling every couple of seconds could land during a real peek.
	done := make(chan error, 1)
	go func() { _, err := screen.Snapshot(s.ID, 0); done <- err }()

	check := func() {
		listing, err := Collect(store, Options{})
		if err != nil {
			t.Fatal(err)
		}
		for _, info := range listing.Sessions {
			if info.ID == s.ID && !info.UsedAt.IsZero() {
				t.Fatalf("UsedAt stamped from switchboard's own colored capture: %+v", info)
			}
		}
	}
	for {
		check()
		select {
		case snapErr := <-done:
			if snapErr != nil {
				t.Fatalf("Snapshot: %v", snapErr)
			}
			time.Sleep(200 * time.Millisecond) // give the cooldown's stamp, if any, time to land
			check()
			return
		default:
			time.Sleep(5 * time.Millisecond)
		}
	}
}
