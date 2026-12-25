//go:build integration

package screen

import (
	"fmt"
	"io"
	"os/exec"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/creack/pty"
)

// attachWith attaches a terminal of the given size with args and returns a function that hangs
// it up.
func attachWith(t *testing.T, args []string, cols, rows uint16) (detach func()) {
	t.Helper()
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Env = append(AttachEnv(), "TERM=xterm-256color")
	tty, err := pty.StartWithSize(cmd, &pty.Winsize{Cols: cols, Rows: rows})
	if err != nil {
		t.Fatal(err)
	}
	go io.Copy(io.Discard, tty)
	var once sync.Once
	detach = func() {
		once.Do(func() {
			cmd.Process.Signal(syscall.SIGHUP)
			cmd.Wait()
			tty.Close()
		})
	}
	t.Cleanup(detach)
	return detach
}

func hasCols(id string, want int) func() bool {
	return func() bool {
		cols, _, err := WindowSize(id, 0)
		return err == nil && cols == want
	}
}

// TestIntegrationFitAttach: the window takes the size of the terminal that attaches with
// FitAttachArgs although a wider one is attached, also if yet another one attaches right after
// it; a plain attach leaves the size alone while somebody else is attached.
func TestIntegrationFitAttach(t *testing.T) {
	s := startSession(t, "sh")
	attachWith(t, AttachArgs(s.ID), 190, 52)
	waitFor(t, hasCols(s.ID, 190))

	plain := attachWith(t, AttachArgs(s.ID), 90, 30)
	time.Sleep(700 * time.Millisecond)
	if !hasCols(s.ID, 190)() {
		t.Error("a plain attach resized the window of somebody else")
	}
	plain()

	fitted := attachWith(t, FitAttachArgs(s.ID), 80, 40)
	time.Sleep(100 * time.Millisecond)
	attachWith(t, AttachArgs(s.ID), 150, 30)
	waitFor(t, hasCols(s.ID, 80))
	// The repeats must not go on to the display that attached last.
	time.Sleep(1700 * time.Millisecond)
	if !hasCols(s.ID, 80)() {
		cols, rows, err := WindowSize(s.ID, 0)
		t.Errorf("size = %s, %v, want 80 columns", fmt.Sprintf("%dx%d", cols, rows), err)
	}
	fitted()
}

func TestIntegrationWaitDetached(t *testing.T) {
	s := startSession(t, "sh")
	start := time.Now()
	WaitDetached(s.ID, 2*time.Second)
	if d := time.Since(start); d > time.Second {
		t.Errorf("waited %s for a detached session", d)
	}
	detach := attachWith(t, AttachArgs(s.ID), 80, 24)
	waitFor(t, func() bool {
		list, _ := List()
		for _, x := range list {
			if x.ID == s.ID {
				return x.State != StateDetached
			}
		}
		return false
	})
	start = time.Now()
	WaitDetached(s.ID, 300*time.Millisecond)
	if d := time.Since(start); d < 300*time.Millisecond {
		t.Errorf("waited only %s for an attached session", d)
	}
	time.AfterFunc(300*time.Millisecond, detach)
	start = time.Now()
	WaitDetached(s.ID, 10*time.Second)
	if d := time.Since(start); d > 5*time.Second {
		t.Errorf("did not notice the detach for %s", d)
	}
}

// TestIntegrationSnapshotForgetsWrongExtraRows: a wrong idea of the lines of a caption must not
// make the window grow with every snapshot.
func TestIntegrationSnapshotForgetsWrongExtraRows(t *testing.T) {
	orig := screenrcFiles
	screenrcFiles = func() []string { return nil }
	t.Cleanup(func() { screenrcFiles = orig })
	s := startSession(t, "sh")
	time.Sleep(300 * time.Millisecond)
	if err := Resize(s.ID, 0, 100, 30); err != nil {
		t.Fatal(err)
	}
	extraMu.Lock()
	extraRows[s.ID] = 2
	extraMu.Unlock()
	Snapshot(s.ID, 0)
	time.Sleep(200 * time.Millisecond)
	if _, err := Snapshot(s.ID, 0); err != nil {
		t.Errorf("second snapshot: %v", err)
	}
	if cols, rows, err := WindowSize(s.ID, 0); err != nil || cols != 100 || rows != 30 {
		t.Errorf("size = %dx%d, %v, want 100x30", cols, rows, err)
	}
}
