//go:build integration

package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/jagottsicher/switchboard/internal/state"
)

// TestAttachMarksUsedBeforeItReplacesItself: the attach command never returns once it execs
// into screen, so it has to record that the session was used before that, not after.
func TestAttachMarksUsedBeforeItReplacesItself(t *testing.T) {
	if _, err := exec.LookPath("screen"); err != nil {
		t.Skip("screen not installed")
	}
	dir := isolate(t)
	screens, err := os.MkdirTemp("/tmp", "sbat")
	if err != nil {
		t.Fatal(err)
	}
	os.Chmod(screens, 0o700)
	t.Setenv("SCREENDIR", screens)
	t.Setenv("TMUX_TMPDIR", screens)
	t.Setenv("TMUX", "")
	t.Setenv("STY", "")
	t.Cleanup(func() {
		exec.Command("screen", "-S", "attachtest", "-X", "quit").Run()
		os.RemoveAll(screens)
	})

	work := filepath.Join(dir, "work")
	os.MkdirAll(work, 0o755)
	if out, err := run(t, "", "new", "attachtest", "-C", work, "--", "sleep", "60"); err != nil {
		t.Fatalf("new: %v %q", err, out)
	}

	var id string
	for end := time.Now().Add(15 * time.Second); time.Now().Before(end); time.Sleep(100 * time.Millisecond) {
		out, _ := run(t, "", "list", "--json")
		var infos []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		}
		if json.Unmarshal([]byte(out), &infos) == nil {
			for _, i := range infos {
				if i.Name == "attachtest" {
					id = i.ID
				}
			}
		}
		if id != "" {
			break
		}
	}
	if id == "" {
		t.Fatal("list --json does not show the new session")
	}

	st, err := state.Open("")
	if err != nil {
		t.Fatal(err)
	}

	origExec := execAttach
	var execArgs []string
	execAttach = func(args, env []string) error {
		// The real execAttach never returns, so this is the only point from which the test
		// can still observe state: the stamp must already be there by the time this runs.
		execArgs = args
		u, ok, err := st.GetUsed(id)
		if err != nil || !ok || u.At.IsZero() {
			t.Errorf("GetUsed(%s) inside execAttach = %+v, %v, %v, want a recent timestamp already recorded", id, u, ok, err)
		}
		return nil
	}
	t.Cleanup(func() { execAttach = origExec })

	if out, err := run(t, "", "attach", id); err != nil {
		t.Fatalf("attach: %v %q", err, out)
	}
	if len(execArgs) == 0 {
		t.Fatal("execAttach was not called")
	}
}
