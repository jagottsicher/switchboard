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

	"github.com/jagottsicher/switchboard/internal/host"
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
	t.Setenv("TMUX_TMPDIR", screens)
	t.Setenv("TMUX", "")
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
	for end := time.Now().Add(15 * time.Second); time.Now().Before(end); time.Sleep(100 * time.Millisecond) {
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

	if _, err := run(t, "", "type", "clitest", "hello", "world"); err != nil {
		t.Fatal(err)
	}
	if _, err := run(t, "piped $HOME ^x \\n\n", "type", id, "-"); err != nil {
		t.Fatal(err)
	}
	for end := time.Now().Add(15 * time.Second); ; time.Sleep(100 * time.Millisecond) {
		out, _ = run(t, "", "peek", "clitest", "-n", "0")
		if strings.Contains(out, "got: hello world") && strings.Contains(out, `got: piped $HOME ^x \n`) {
			break
		}
		if time.Now().After(end) {
			t.Fatalf("peek does not show the sent lines: %q", out)
		}
	}

	if _, err := run(t, "", "type", "clitest", "-w", "7", "lost"); err == nil || !strings.Contains(err.Error(), "no window 7") {
		t.Errorf("send to a missing window: %v", err)
	}
	if _, err := run(t, "from windows\r\n", "type", id, "-"); err != nil {
		t.Fatal(err)
	}
	for end := time.Now().Add(15 * time.Second); ; time.Sleep(100 * time.Millisecond) {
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
	if _, err := run(t, "", "list", "--on", "nohost"); err == nil || !strings.Contains(err.Error(), `no host "nohost"`) {
		t.Errorf("list --on with an unknown host: %v", err)
	}
	if _, err := run(t, "", "new", "clitest2", "-C", filepath.Join(dir, "missing"), "--", "true"); err == nil {
		t.Error("new in a missing directory succeeded")
	}
}

// TestTalkBetweenRealSessions sends messages between real screen sessions of a team.
func TestTalkBetweenRealSessions(t *testing.T) {
	if _, err := exec.LookPath("screen"); err != nil {
		t.Skip("screen not installed")
	}
	isolate(t)
	screens, err := os.MkdirTemp("/tmp", "sbt")
	if err != nil {
		t.Fatal(err)
	}
	os.Chmod(screens, 0o700)
	t.Setenv("SCREENDIR", screens)
	t.Setenv("TMUX_TMPDIR", screens)
	t.Setenv("TMUX", "")
	t.Setenv("STY", "")
	t.Cleanup(func() {
		for _, n := range []string{"talk-api", "talk-web", "talk-other"} {
			exec.Command("screen", "-S", n, "-X", "quit").Run()
		}
		os.RemoveAll(screens)
	})
	ids := map[string]string{}
	for _, n := range []string{"talk-api", "talk-web", "talk-other"} {
		out, err := run(t, "", "new", n, "--", "sleep", "600")
		if err != nil {
			t.Fatal(err)
		}
		ids[n] = strings.TrimSpace(out)
	}
	if _, err := run(t, "", "team", "create", "shop", "talk-api", "talk-web"); err != nil {
		t.Fatal(err)
	}
	attachment := filepath.Join(t.TempDir(), "api.yaml")
	os.WriteFile(attachment, []byte("openapi: 3.1.0"), 0o644)

	t.Setenv("STY", ids["talk-api"])
	if _, err := run(t, "", "tell", "talk-web", "The orders API is ready.", "--file", attachment); err != nil {
		t.Fatal(err)
	}
	if _, err := run(t, "", "tell", "talk-other", "psst"); err == nil {
		t.Error("a message outside the team was sent")
	}

	t.Setenv("STY", ids["talk-web"])
	out, err := run(t, "", "talk", "inbox")
	if err != nil || !strings.Contains(out, "from the agent in session "+ids["talk-api"]) ||
		!strings.Contains(out, "The orders API is ready.") || !strings.Contains(out, "file: ") {
		t.Fatalf("inbox: %v\n%s", err, out)
	}
	if out, _ := run(t, "", "talk", "inbox"); !strings.Contains(out, "No new messages") {
		t.Errorf("second inbox: %q", out)
	}

	t.Setenv("STY", "")
	if _, err := run(t, "", "tell", "talk-other", "from the shell"); err != nil {
		t.Errorf("a shell may write to any session: %v", err)
	}
	log, _ := run(t, "", "talk", "log")
	for _, want := range []string{"message  talk-api  talk-web", "refused  talk-api  talk-other", "message  shell     talk-other"} {
		if !strings.Contains(log, want) {
			t.Errorf("log lacks %q:\n%s", want, log)
		}
	}
}

// TestNewSetsEnvironment: -e passes environment variables to the command of a new session.
func TestNewSetsEnvironment(t *testing.T) {
	if _, err := exec.LookPath("screen"); err != nil {
		t.Skip("screen not installed")
	}
	dir := isolate(t)
	screens, err := os.MkdirTemp("/tmp", "sbe")
	if err != nil {
		t.Fatal(err)
	}
	os.Chmod(screens, 0o700)
	t.Setenv("SCREENDIR", screens)
	t.Setenv("TMUX_TMPDIR", screens)
	t.Setenv("TMUX", "")
	t.Setenv("STY", "")
	t.Cleanup(func() {
		exec.Command("screen", "-S", "envtest", "-X", "quit").Run()
		os.RemoveAll(screens)
	})
	got := filepath.Join(dir, "env")
	out, err := run(t, "", "new", "envtest", "-e", "PROXY_URL=http://127.0.0.1:8787", "-e", "NOTE=a b",
		"--", "sh", "-c", `printf '%s|%s|%s' "$PROXY_URL" "$NOTE" "$`+host.NoMouseEnv+`" > `+got+`; sleep 30`)
	if err != nil {
		t.Fatalf("new: %v %q", err, out)
	}
	var b []byte
	for end := time.Now().Add(15 * time.Second); time.Now().Before(end); time.Sleep(100 * time.Millisecond) {
		if b, _ = os.ReadFile(got); len(b) > 0 {
			break
		}
	}
	if string(b) != "http://127.0.0.1:8787|a b|1" {
		t.Errorf("the command saw %q", b)
	}
	if _, err := run(t, "", "new", "envbad", "-e", "1X=y", "--", "true"); err == nil {
		t.Error("an invalid -e was accepted")
	}
}
