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

// TestCommandsAgainstRealScreen runs the session commands against a real screen session in a
// socket directory of its own.
func TestCommandsAgainstRealScreen(t *testing.T) {
	if _, err := exec.LookPath("screen"); err != nil {
		t.Skip("screen not installed")
	}
	dir := isolate(t)
	screens, err := os.MkdirTemp("/tmp", "sbc")
	if err != nil {
		t.Fatal(err)
	}
	os.Chmod(screens, 0o700)
	t.Setenv("SCREENDIR", screens)
	t.Setenv("STY", "")
	t.Cleanup(func() {
		exec.Command("screen", "-S", "clitest", "-X", "quit").Run()
		os.RemoveAll(screens)
	})

	work := filepath.Join(dir, "work")
	os.MkdirAll(work, 0o755)
	script := "while read -r line; do printf 'got: %s\\n' \"$line\"; done"
	out, err := run(t, "", "new", "clitest", "-C", work, "--", "sh", "-c", script)
	if err != nil {
		t.Fatalf("new: %v %q", err, out)
	}

	var id string
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(100 * time.Millisecond) {
		out, _ = run(t, "", "list", "--json")
		var infos []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		}
		if json.Unmarshal([]byte(out), &infos) == nil {
			for _, i := range infos {
				if i.Name == "clitest" {
					id = i.ID
				}
			}
		}
		if id != "" {
			break
		}
	}
	if id == "" {
		t.Fatalf("list --json does not show the new session: %q", out)
	}
	if out, _ := run(t, "", "list", "-a"); !strings.Contains(out, id) {
		t.Errorf("list -a lacks the agent started with new: %q", out)
	}

	if _, err := run(t, "", "send", "clitest", "hello", "world"); err != nil {
		t.Fatal(err)
	}
	if _, err := run(t, "piped $HOME ^x \\n\n", "send", id, "-"); err != nil {
		t.Fatal(err)
	}
	for end := time.Now().Add(5 * time.Second); ; time.Sleep(100 * time.Millisecond) {
		out, _ = run(t, "", "peek", "clitest", "-n", "0")
		if strings.Contains(out, "got: hello world") && strings.Contains(out, `got: piped $HOME ^x \n`) {
			break
		}
		if time.Now().After(end) {
			t.Fatalf("peek does not show the sent lines: %q", out)
		}
	}

	if _, err := run(t, "", "send", "clitest", "-w", "7", "lost"); err == nil || !strings.Contains(err.Error(), "no window 7") {
		t.Errorf("send to a missing window: %v", err)
	}
	if _, err := run(t, "from windows\r\n", "send", id, "-"); err != nil {
		t.Fatal(err)
	}
	for end := time.Now().Add(5 * time.Second); ; time.Sleep(100 * time.Millisecond) {
		out, _ = run(t, "", "peek", "clitest", "-n", "0")
		if strings.Contains(out, "got: from windows\n") || strings.HasSuffix(strings.TrimSpace(out), "got: from windows") {
			break
		}
		if time.Now().After(end) {
			t.Fatalf("CRLF input: %q", out)
		}
	}
	if strings.Contains(out, "got: \n") {
		t.Errorf("the CR of CRLF input sent an extra Enter: %q", out)
	}
	if _, err := run(t, "", "notify", "--session", id, "--status", "waiting", "Need a decision"); err != nil {
		t.Fatal(err)
	}
	if out, _ := run(t, "", "list"); !strings.Contains(out, "waiting") || !strings.Contains(out, "Need a decision") {
		t.Errorf("list after notify: %q", out)
	}
	if out, err := run(t, "", "history", "clitest"); err != nil || !strings.Contains(out, "waiting") {
		t.Errorf("history: %v %q", err, out)
	}
	if _, err := run(t, "", "answer", "clitest"); err == nil {
		t.Error("answer found a dialog in a session without one")
	}
	if _, err := run(t, "", "peek", "nosuchsession"); err == nil || !strings.Contains(err.Error(), "nosuchsession") {
		t.Errorf("peek of a missing session: %v", err)
	}
	if _, err := run(t, "", "list", "--host", "nohost"); err == nil || !strings.Contains(err.Error(), `no host "nohost"`) {
		t.Errorf("list --host with an unknown host: %v", err)
	}
	if _, err := run(t, "", "new", "clitest2", "-C", filepath.Join(dir, "missing"), "--", "true"); err == nil {
		t.Error("new in a missing directory succeeded")
	}
}
