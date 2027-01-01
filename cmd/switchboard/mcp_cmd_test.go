package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fakeAgentCLI(t *testing.T) *[]string {
	t.Helper()
	var calls []string
	ob, or := binaryPath, runAgentCLI
	t.Cleanup(func() { binaryPath, runAgentCLI = ob, or })
	binaryPath = func() (string, error) { return "/opt/tools/switchboard", nil }
	runAgentCLI = func(name string, args ...string) ([]byte, error) {
		calls = append(calls, name+" "+strings.Join(args, " "))
		return nil, nil
	}
	return &calls
}

func TestMCPInstallClaude(t *testing.T) {
	dir := isolate(t)
	t.Setenv("CLAUDE_CONFIG_DIR", dir)
	calls := fakeAgentCLI(t)
	settings := filepath.Join(dir, "settings.json")
	os.WriteFile(settings, []byte(`{"permissions":{"allow":["Bash(ls)"]},"model":"x"}`), 0o600)

	out, err := run(t, "", "mcp", "install", "--yes")
	if err != nil {
		t.Fatalf("install: %v\n%s", err, out)
	}
	if strings.Join(*calls, "|") != "claude mcp remove --scope user switchboard|claude mcp add --scope user switchboard -- /opt/tools/switchboard mcp" {
		t.Errorf("calls %q", *calls)
	}
	data, _ := os.ReadFile(settings)
	if !strings.Contains(string(data), `"mcp__switchboard"`) || !strings.Contains(string(data), `"Bash(ls)"`) || !strings.Contains(string(data), `"model"`) {
		t.Errorf("settings after install:\n%s", data)
	}
	if _, err := run(t, "", "mcp", "install", "--yes"); err != nil {
		t.Fatal(err)
	}
	if again, _ := os.ReadFile(settings); strings.Count(string(again), "mcp__switchboard") != 1 {
		t.Errorf("the rule was added twice:\n%s", again)
	}
	if _, err := run(t, "", "mcp", "uninstall", "--yes"); err != nil {
		t.Fatal(err)
	}
	data, _ = os.ReadFile(settings)
	if strings.Contains(string(data), "mcp__switchboard") || !strings.Contains(string(data), `"Bash(ls)"`) {
		t.Errorf("settings after uninstall:\n%s", data)
	}

	// Declining the question keeps the permissions.
	out, _ = run(t, "n\n", "mcp", "install")
	if data, _ := os.ReadFile(settings); strings.Contains(string(data), "mcp__switchboard") || !strings.Contains(out, "unchanged") {
		t.Errorf("declined install changed the permissions:\n%s\n%s", out, data)
	}
}

func TestMCPInstallCodexKeepsTheRestOfTheFile(t *testing.T) {
	dir := isolate(t)
	t.Setenv("CODEX_HOME", dir)
	fakeAgentCLI(t)
	config := filepath.Join(dir, "config.toml")
	orig := "# my settings\nmodel = \"o4\"\n\n[mcp_servers.other]\ncommand = \"other\"\n"
	os.WriteFile(config, []byte(orig), 0o600)
	if _, err := run(t, "", "mcp", "install", "--agent", "codex", "--yes"); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(config)
	for _, want := range []string{"# my settings", "[mcp_servers.other]", "[mcp_servers.switchboard]", `command = "/opt/tools/switchboard"`, `env_vars = ["STY", "WINDOW", "TMUX", "TMUX_PANE", "HC_TERMINAL_ID", "HC_TERMINAL_SOCKET"]`} {
		if !strings.Contains(string(data), want) {
			t.Errorf("config lacks %q:\n%s", want, data)
		}
	}
	if out, _ := run(t, "", "mcp", "install", "--agent", "codex", "--yes"); !strings.Contains(out, "already up to date") {
		t.Errorf("second install: %s", out)
	}
	if _, err := run(t, "", "mcp", "uninstall", "--agent", "codex", "--yes"); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(config); strings.TrimSpace(string(data)) != strings.TrimSpace(orig) {
		t.Errorf("after uninstall:\n%s", data)
	}
}

func TestMCPInstallGemini(t *testing.T) {
	dir := isolate(t)
	t.Setenv("HOME", dir)
	fakeAgentCLI(t)
	settings := filepath.Join(dir, ".gemini", "settings.json")
	os.MkdirAll(filepath.Dir(settings), 0o700)
	os.WriteFile(settings, []byte(`{"theme":"Default"}`), 0o600)
	if _, err := run(t, "", "mcp", "install", "--agent", "gemini", "--yes"); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(settings)
	if !strings.Contains(string(data), `"switchboard"`) || !strings.Contains(string(data), `"STY": "$STY"`) || !strings.Contains(string(data), `"theme"`) {
		t.Errorf("settings:\n%s", data)
	}
	run(t, "", "mcp", "uninstall", "--agent", "gemini", "--yes")
	if data, _ := os.ReadFile(settings); strings.Contains(string(data), "switchboard") {
		t.Errorf("after uninstall:\n%s", data)
	}
	if _, err := run(t, "", "mcp", "install", "--agent", "vim"); err == nil {
		t.Error("unknown agent accepted")
	}
}

func TestMCPInstallQwenAndCopilot(t *testing.T) {
	dir := isolate(t)
	t.Setenv("HOME", dir)
	t.Setenv("COPILOT_HOME", "")
	fakeAgentCLI(t)
	if _, err := run(t, "", "mcp", "install", "--agent", "qwen", "--yes"); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(dir, ".qwen", "settings.json"))
	if !strings.Contains(string(data), `"switchboard"`) || !strings.Contains(string(data), `"STY": "$STY"`) {
		t.Errorf("qwen settings:\n%s", data)
	}
	if _, err := run(t, "", "mcp", "install", "--agent", "copilot", "--yes"); err != nil {
		t.Fatal(err)
	}
	data, _ = os.ReadFile(filepath.Join(dir, ".copilot", "mcp-config.json"))
	for _, want := range []string{`"type": "local"`, `"STY": "${STY}"`, `"tools": [`, `"mcp"`} {
		if !strings.Contains(string(data), want) {
			t.Errorf("copilot mcp-config lacks %s:\n%s", want, data)
		}
	}
}
