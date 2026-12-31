//go:build integration

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/jagottsicher/switchboard/internal/restore"
)

// TestRestoreAgainstRealScreen starts a session by hand, as outside switchboard, with a command in
// the foreground of its shell, lets list remember it, ends it as a restart would, and restores it.
func TestRestoreAgainstRealScreen(t *testing.T) {
	if _, err := exec.LookPath("screen"); err != nil {
		t.Skip("screen not installed")
	}
	dir := isolate(t)
	screens, err := os.MkdirTemp("/tmp", "sbr")
	if err != nil {
		t.Fatal(err)
	}
	os.Chmod(screens, 0o700)
	t.Setenv("SCREENDIR", screens)
	t.Setenv("TMUX_TMPDIR", screens)
	t.Setenv("TMUX", "")
	t.Setenv("STY", "")
	t.Setenv("SHELL", "/bin/sh")
	t.Cleanup(func() {
		for _, n := range []string{"hand.made", "hand-made"} {
			exec.Command("screen", "-S", n, "-X", "quit").Run()
		}
		os.RemoveAll(screens)
	})
	work := filepath.Join(dir, "work")
	os.MkdirAll(work, 0o755)
	// The directory as the processes report it: on macOS, the temporary directory is behind a
	// symbolic link.
	if w, err := filepath.EvalSymlinks(work); err == nil {
		work = w
	}

	// A name with a dot, as screens started by hand often have, and an interactive shell.
	hand := exec.Command("screen", "-dmS", "hand.made", "/bin/sh", "-i")
	hand.Dir = work
	if out, err := hand.CombinedOutput(); err != nil {
		t.Fatalf("screen: %v %s", err, out)
	}
	time.Sleep(300 * time.Millisecond)
	if err := exec.Command("screen", "-S", "hand.made", "-p", "0", "-X", "stuff", "sleep 321\r").Run(); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "the command runs", func() bool {
		out, _ := exec.Command("ps", "-A", "-o", "args=").Output()
		return strings.Contains(string(out), "sleep 321")
	})
	if out, err := run(t, "", "list"); err != nil || !strings.Contains(out, "hand.made") {
		t.Fatalf("list: %v %q", err, out)
	}

	// The restart: the session ends and the boot of the remembered sessions is another one.
	exec.Command("screen", "-S", "hand.made", "-X", "quit").Run()
	file := restore.Path(filepath.Join(dir, "state", "switchboard"))
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	data = regexp.MustCompile(`"boot": "[^"]*"`).ReplaceAll(data, []byte(`"boot": "before"`))
	os.WriteFile(file, data, 0o600)

	out, err := run(t, "", "restore", "--dry-run")
	if err != nil || !strings.Contains(out, "hand.made") || !strings.Contains(out, work) || !strings.Contains(out, "sleep 321") {
		t.Fatalf("restore --dry-run: %v %q", err, out)
	}
	restored, err := run(t, "", "restore")
	if err != nil || !strings.Contains(restored, ".hand-made") {
		t.Fatalf("restore: %v %q", err, restored)
	}
	// A long prompt, as on the macOS runners, wraps the command, so spaces and line breaks do not
	// count.
	var screen string
	typed := func() bool { return strings.Contains(strings.Join(strings.Fields(screen), ""), "sleep321") }
	for end := time.Now().Add(15 * time.Second); !typed(); time.Sleep(100 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("the command was not typed again\nrestore: %q\nscreen: %q", restored, screen)
		}
		screen, _ = run(t, "", "peek", "hand-made", "-n", "0")
	}
	// The command runs in the old directory again, as the next listing finds.
	run(t, "", "list")
	if data, _ := os.ReadFile(file); !strings.Contains(string(data), `"dir": "`+work+`"`) ||
		!strings.Contains(string(data), `"name": "hand-made"`) {
		t.Errorf("remembered after restoring: %s", data)
	}
	if out, _ := run(t, "", "restore", "--dry-run"); !strings.Contains(out, "Nothing to restore") {
		t.Errorf("after restoring: %q", out)
	}
}

func waitUntil(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(15 * time.Second); !ok(); time.Sleep(100 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("timed out waiting until %s", what)
		}
	}
}
