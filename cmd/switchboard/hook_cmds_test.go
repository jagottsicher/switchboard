package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHooksPrintForEveryAgent(t *testing.T) {
	isolate(t)
	for _, agent := range []string{"claude", "codex", "gemini"} {
		out, err := run(t, "", "hooks", "print", "--agent", agent, "--command", "/opt/switchboard hook")
		if err != nil {
			t.Fatalf("%s: %v", agent, err)
		}
		var v map[string]any
		if err := json.Unmarshal([]byte(out), &v); err != nil || !strings.Contains(out, "/opt/switchboard hook") {
			t.Errorf("%s: not JSON with the hook command: %v\n%s", agent, err, out)
		}
	}
	out, err := run(t, "", "hooks", "print", "--agent", "aider", "--command", "/opt/switchboard hook")
	if err != nil || !strings.Contains(out, `notifications_command: "/opt/switchboard notify --status idle 'waiting for input'"`) {
		t.Errorf("aider: %v %q", err, out)
	}
	if _, err := run(t, "", "hooks", "print", "--agent", "vim"); err == nil {
		t.Error("unknown agent accepted")
	}
}

func TestHooksInstallAndUninstallKeepOtherSettings(t *testing.T) {
	dir := isolate(t)
	settings := filepath.Join(dir, "settings.json")
	orig := `{"model":"opus","hooks":{"Stop":[{"hooks":[{"type":"command","command":"my-own-hook"}]}]}}`
	os.WriteFile(settings, []byte(orig), 0o600)

	if out, err := run(t, "", "hooks", "install", "--yes", "--settings", settings, "--command", "/opt/switchboard hook"); err != nil {
		t.Fatalf("install: %v %q", err, out)
	}
	data, _ := os.ReadFile(settings)
	for _, want := range []string{`"model"`, "my-own-hook", "/opt/switchboard hook", "statusLine"} {
		if !strings.Contains(string(data), want) {
			t.Errorf("after install, settings lack %q:\n%s", want, data)
		}
	}
	backups, _ := filepath.Glob(settings + ".bak*")
	if len(backups) == 0 {
		t.Error("no backup was written")
	}

	// Installing again replaces the entries instead of adding them twice.
	run(t, "", "hooks", "install", "--yes", "--settings", settings, "--command", "/opt/switchboard hook")
	data, _ = os.ReadFile(settings)
	var parsed struct {
		Hooks map[string][]struct {
			Hooks []struct{ Command string } `json:"hooks"`
		} `json:"hooks"`
	}
	json.Unmarshal(data, &parsed)
	count := 0
	for _, groups := range parsed.Hooks["Stop"] {
		for _, h := range groups.Hooks {
			if h.Command == "/opt/switchboard hook" {
				count++
			}
		}
	}
	if count != 1 {
		t.Errorf("the Stop hook is installed %d times", count)
	}

	if out, err := run(t, "", "hooks", "uninstall", "--yes", "--settings", settings); err != nil {
		t.Fatalf("uninstall: %v %q", err, out)
	}
	data, _ = os.ReadFile(settings)
	if strings.Contains(string(data), "/opt/switchboard hook") || !strings.Contains(string(data), "my-own-hook") ||
		!strings.Contains(string(data), `"model"`) {
		t.Errorf("after uninstall:\n%s", data)
	}
}

func TestHooksInstallForAiderShowsTheLines(t *testing.T) {
	isolate(t)
	_, err := run(t, "", "hooks", "install", "--agent", "aider", "--yes", "--command", "/opt/switchboard hook")
	if err == nil || !strings.Contains(err.Error(), "notifications_command") {
		t.Errorf("install --agent aider: %v", err)
	}
}

func TestNotifyAndHistory(t *testing.T) {
	isolate(t)
	t.Setenv("STY", "")
	if _, err := run(t, "", "notify", "hello"); err == nil || !strings.Contains(err.Error(), "--session") {
		t.Errorf("notify outside screen: %v", err)
	}
	if _, err := run(t, "", "notify", "--session", "1.x"); err == nil {
		t.Error("notify without text or status succeeded")
	}
	if _, err := run(t, "", "notify", "--session", "1.x", "--status", "sleepy"); err == nil {
		t.Error("notify with an unknown status succeeded")
	}
	if _, err := run(t, "", "notify", "--session", "1.x", "--status", "waiting", "Need input"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("STY", "2.y")
	t.Setenv("WINDOW", "3")
	if _, err := run(t, "", "notify", "--status", "idle", "done"); err != nil {
		t.Fatal(err)
	}
}

func TestUniquePath(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "settings.json.bak")
	if got := uniquePath(p); got != p {
		t.Errorf("free path: %q", got)
	}
	os.WriteFile(p, nil, 0o600)
	os.WriteFile(p+"-2", nil, 0o600)
	if got := uniquePath(p); got != p+"-3" {
		t.Errorf("taken path: %q", got)
	}
}
