//go:build integration

package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestSendRefusesAnOpenDialog shows a recorded permission dialog in a real screen session: send
// with Enter must type nothing there, while --no-enter and --force still do.
func TestSendRefusesAnOpenDialog(t *testing.T) {
	if _, err := exec.LookPath("screen"); err != nil {
		t.Skip("screen not installed")
	}
	dir := isolate(t)
	screens, err := os.MkdirTemp("/tmp", "sbd")
	if err != nil {
		t.Fatal(err)
	}
	os.Chmod(screens, 0o700)
	t.Setenv("SCREENDIR", screens)
	t.Setenv("TMUX_TMPDIR", screens)
	t.Setenv("TMUX", "")
	t.Setenv("STY", "")
	t.Cleanup(func() {
		exec.Command("screen", "-S", "dialogtest", "-X", "quit").Run()
		os.RemoveAll(screens)
	})
	fixture, err := filepath.Abs("../../internal/detect/testdata/permission.txt")
	if err != nil {
		t.Fatal(err)
	}
	// The dialog stays on screen; whatever is typed is logged to a file, not echoed.
	typed := filepath.Join(dir, "typed")
	script := "clear; cat '" + fixture + "'; stty -echo; cat > '" + typed + "'"
	if out, err := run(t, "", "new", "dialogtest", "-C", dir, "--", "sh", "-c", script); err != nil {
		t.Fatalf("new: %v %q", err, out)
	}
	ready := false
	for end := time.Now().Add(15 * time.Second); time.Now().Before(end); time.Sleep(100 * time.Millisecond) {
		out, _ := run(t, "", "list", "--json")
		var infos []struct {
			Name   string `json:"name"`
			Status string `json:"status"`
		}
		if json.Unmarshal([]byte(out), &infos) == nil {
			for _, i := range infos {
				if i.Name == "dialogtest" && i.Status == "waiting" {
					ready = true
				}
			}
		}
		if ready {
			break
		}
	}
	if !ready {
		t.Fatal("the dialog was not detected")
	}

	_, err = run(t, "", "type", "dialogtest", "1")
	if err == nil || !strings.Contains(err.Error(), "shows a dialog") {
		t.Fatalf("send into a dialog: %v", err)
	}
	if _, err := run(t, "", "type", "dialogtest", "--no-enter", "x"); err != nil {
		t.Fatalf("--no-enter: %v", err)
	}
	if _, err := run(t, "", "type", "dialogtest", "--force", "y"); err != nil {
		t.Fatalf("--force: %v", err)
	}
	for end := time.Now().Add(15 * time.Second); ; time.Sleep(100 * time.Millisecond) {
		data, _ := os.ReadFile(typed)
		if string(data) == "xy\n" {
			break
		}
		if time.Now().After(end) {
			t.Fatalf("typed %q, want %q", data, "xy\n")
		}
	}
}
