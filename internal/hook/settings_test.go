package hook

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jagottsicher/switchboard/internal/talk"
)

const cmd = "/home/u/go/bin/switchboard hook"

func TestSnippetIsValidAndComplete(t *testing.T) {
	out, err := Snippet(cmd)
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Hooks map[string][]matcherGroup `json:"hooks"`
	}
	if err := json.Unmarshal(out, &v); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, out)
	}
	seen := map[string]int{}
	for _, ev := range Events {
		groups := v.Hooks[ev.Name]
		i := seen[ev.Name]
		seen[ev.Name]++
		if len(groups) <= i || groups[i].Hooks[0].Command != cmd+ev.Suffix || groups[i].Hooks[0].AsyncRewake != ev.AsyncRewake {
			t.Errorf("%s: %+v", ev.Name, groups)
			continue
		}
		if ev.ToolMatcher != (groups[i].Matcher == "*") {
			t.Errorf("%s: matcher %q", ev.Name, groups[i].Matcher)
		}
	}
	for _, name := range []string{"SessionStart", "Stop", "StopFailure"} {
		if g := v.Hooks[name]; len(g) != 2 || !g[1].Hooks[0].AsyncRewake || g[1].Hooks[0].Timeout != WakeTimeout {
			t.Errorf("the wake hook of %s is missing: %+v", name, g)
		}
	}
	if WakeTimeout*time.Second <= talk.WaitFor || WakeTimeout*1000 > math.MaxInt32 {
		t.Errorf("the wake hook may run for %d seconds, its waiter waits %s", WakeTimeout, talk.WaitFor)
	}

	// Settings of an older version get the longer timeout and the additional hooks.
	old := strings.ReplaceAll(string(out), fmt.Sprint(WakeTimeout), "86400")
	if merged, changed, err := Merge([]byte(old), cmd, false); err != nil || !changed || strings.Contains(string(merged), "86400,") ||
		strings.Count(string(merged), fmt.Sprint(WakeTimeout)) != 3 {
		t.Errorf("after an update: %v, %v\n%s", changed, err, merged)
	}
}

// names counts the different event names of a profile.
func names(events []hookEvent) int {
	m := map[string]bool{}
	for _, ev := range events {
		m[ev.Name] = true
	}
	return len(m)
}

func TestMergeKeepsOtherContentAndOrder(t *testing.T) {
	in := `{
  "model": "x",
  "hooks": {
    "PreToolUse": [
      {"matcher": "Bash", "hooks": [{"type": "command", "command": "/opt/guard.py"}]}
    ],
    "Stop": [
      {"hooks": [{"type": "command", "command": "notify-send done"}]}
    ]
  },
  "permissions": {"allow": ["Bash(ls)"]}
}`
	out, changed, err := Merge([]byte(in), cmd, false)
	if err != nil {
		t.Fatal(err)
	}
	if !changed {
		t.Error("changed = false")
	}
	s := string(out)
	if !(strings.Index(s, `"model"`) < strings.Index(s, `"hooks"`) && strings.Index(s, `"hooks"`) < strings.Index(s, `"permissions"`)) {
		t.Errorf("top-level order changed:\n%s", s)
	}
	for _, keep := range []string{"/opt/guard.py", "notify-send done", "Bash(ls)"} {
		if !strings.Contains(s, keep) {
			t.Errorf("lost %q:\n%s", keep, s)
		}
	}
	if strings.Index(s, "/opt/guard.py") > strings.Index(s, cmd) {
		t.Errorf("own PreToolUse entry should come after the existing one:\n%s", s)
	}
	if got := strings.Count(s, cmd); got != len(Events) {
		t.Errorf("%d switchboard entries, want %d", got, len(Events))
	}
}

func TestMergeIsIdempotentAndReplacesOldPath(t *testing.T) {
	first, _, err := Merge(nil, "/old/path/switchboard hook", false)
	if err != nil {
		t.Fatal(err)
	}
	second, changed, err := Merge(first, cmd, false)
	if err != nil {
		t.Fatal(err)
	}
	if !changed || strings.Contains(string(second), "/old/path") || strings.Count(string(second), cmd) != len(Events) {
		t.Errorf("old path not replaced:\n%s", second)
	}
	third, changed, err := Merge(second, cmd, false)
	if err != nil {
		t.Fatal(err)
	}
	if changed || string(third) != string(second) {
		t.Errorf("second install changed the file:\n%s", third)
	}
}

func TestMergeRemove(t *testing.T) {
	in := `{"hooks": {"Stop": [{"hooks": [{"type": "command", "command": "notify-send done"}, {"type": "command", "command": "'/my dir/switchboard' hook"}]}], "PreToolUse": [{"matcher": "*", "hooks": [{"type": "command", "command": "switchboard hook"}]}]}}`
	out, changed, err := Merge([]byte(in), "", true)
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	if !changed || strings.Contains(s, "switchboard") || strings.Contains(s, "PreToolUse") || !strings.Contains(s, "notify-send done") {
		t.Errorf("Merge(remove) =\n%s", s)
	}
	out, _, _ = Merge([]byte(`{"hooks": {"Stop": [{"hooks": [{"type": "command", "command": "switchboard hook"}]}]}, "x": 1}`), "", true)
	if strings.Contains(string(out), "hooks") {
		t.Errorf("empty hooks object should be removed:\n%s", out)
	}
}

func TestMergeRejectsInvalidSettings(t *testing.T) {
	for _, in := range []string{"[1,2]", "{broken", `{"hooks": []}`, `{"a":1} {"b":2}`} {
		if _, _, err := Merge([]byte(in), cmd, false); err == nil {
			t.Errorf("Merge(%q) should fail", in)
		}
	}
}

func TestIsSwitchboardCommand(t *testing.T) {
	yes := []string{"switchboard hook", "/home/u/go/bin/switchboard hook", "'/my dir/switchboard' hook", "  switchboard hook  ", "swb hook", "/home/u/.local/bin/swb hook"}
	no := []string{"switchboard notify", "/opt/other hook", "switchboard-hook", "echo switchboard hook x", "swbx hook"}
	for _, c := range yes {
		if !IsSwitchboardCommand(c) {
			t.Errorf("IsSwitchboardCommand(%q) = false", c)
		}
	}
	for _, c := range no {
		if IsSwitchboardCommand(c) {
			t.Errorf("IsSwitchboardCommand(%q) = true", c)
		}
	}
}

func TestShellQuote(t *testing.T) {
	tests := map[string]string{
		"/home/u/go/bin/switchboard": "/home/u/go/bin/switchboard",
		"/my dir/switchboard":        "'/my dir/switchboard'",
		"/it's/switchboard":          `'/it'\''s/switchboard'`,
	}
	for in, want := range tests {
		if got := shellQuote(in); got != want {
			t.Errorf("shellQuote(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCommandRejectsTemporaryBuilds(t *testing.T) {
	origLook, origExe := lookPath, executable
	t.Cleanup(func() { lookPath, executable = origLook, origExe })
	lookPath = func(string) (string, error) { return "", errors.New("not found") }
	executable = func() (string, error) { return "/tmp/go-build123/b001/exe/switchboard", nil }
	if _, err := Command(); err == nil {
		t.Error("temporary build path was accepted")
	}

	lookPath = func(string) (string, error) { return "/usr/local/bin/switchboard", nil }
	got, err := Command()
	if err != nil || got != "/usr/local/bin/switchboard hook" {
		t.Errorf("Command() = %q, %v", got, err)
	}
}

func TestWriteSettingsFollowsSymlinkKeepsModeAndBacksUp(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "dotfiles", "settings.json")
	if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte(`{"old":true}`), 0o640); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "settings.json")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	backup := filepath.Join(dir, "settings.json.bak")
	if err := WriteSettings(link, []byte(`{"new":true}`), backup); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Lstat(link); err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Errorf("symlink was replaced: %v", err)
	}
	data, _ := os.ReadFile(target)
	if string(data) != `{"new":true}` {
		t.Errorf("target = %q", data)
	}
	if fi, _ := os.Stat(target); fi.Mode().Perm() != 0o640 {
		t.Errorf("mode = %v, want 0640", fi.Mode().Perm())
	}
	if b, _ := os.ReadFile(backup); string(b) != `{"old":true}` {
		t.Errorf("backup = %q", b)
	}
}

func TestAgentSettings(t *testing.T) {
	cmd := "/usr/local/bin/switchboard hook"

	// Gemini CLI: its own events, a named entry, the timeout in milliseconds, no status line, and
	// other settings of the file stay.
	in := []byte(`{"theme": "Default", "hooks": {"AfterAgent": [{"hooks": [{"type": "command", "command": "mine.sh"}]}]}}`)
	out, changed, err := Gemini.Merge(in, cmd, false)
	if err != nil || !changed {
		t.Fatalf("Gemini.Merge() = %v, %v", changed, err)
	}
	var got struct {
		Theme      string                    `json:"theme"`
		Hooks      map[string][]matcherGroup `json:"hooks"`
		StatusLine any                       `json:"statusLine"`
	}
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err)
	}
	if got.Theme != "Default" || got.StatusLine != nil || len(got.Hooks) != names(Gemini.Events) {
		t.Errorf("gemini settings:\n%s", out)
	}
	if g := got.Hooks["AfterAgent"]; len(g) != 3 || g[0].Hooks[0].Command != "mine.sh" ||
		g[1].Hooks[0] != (hookEntry{Name: "switchboard", Type: "command", Command: cmd, Timeout: 10000}) ||
		g[2].Hooks[0].Command != cmd+" remind" {
		t.Errorf("AfterAgent = %+v", g)
	}
	if g := got.Hooks["BeforeTool"]; len(g) != 1 || g[0].Matcher != "*" {
		t.Errorf("BeforeTool = %+v", g)
	}
	again, changed, _ := Gemini.Merge(out, cmd, false)
	if changed || string(again) != string(out) {
		t.Error("merging twice changed the settings")
	}
	removed, _, _ := Gemini.Merge(out, cmd, true)
	if !strings.Contains(string(removed), "mine.sh") || strings.Contains(string(removed), "switchboard") {
		t.Errorf("uninstall:\n%s", removed)
	}

	// Codex: the event names of Claude Code plus Interrupt, short timeouts where Codex limits them.
	out, _, err = Codex.Merge(nil, cmd, false)
	if err != nil {
		t.Fatal(err)
	}
	got.Hooks = nil
	json.Unmarshal(out, &got)
	if len(got.Hooks) != names(Codex.Events) || got.Hooks["Interrupt"][0].Hooks[0].Timeout != 3 ||
		got.Hooks["Stop"][1].Hooks[0].Command != cmd+" remind" ||
		got.Hooks["Stop"][0].Hooks[0].Timeout != 10 || got.Hooks["PermissionRequest"][0].Matcher != "*" ||
		strings.Contains(string(out), "statusLine") {
		t.Errorf("codex hooks:\n%s", out)
	}

	// Qwen Code: the hooks of Claude Code in its settings, a reminder instead of waking, timeout
	// in seconds and no status line.
	out, _, err = Qwen.Merge([]byte(`{"model": {"name": "qwen3"}}`), cmd, false)
	if err != nil {
		t.Fatal(err)
	}
	got.Hooks = nil
	json.Unmarshal(out, &got)
	if len(got.Hooks) != names(Qwen.Events) || got.Hooks["Stop"][1].Hooks[0].Command != cmd+" remind" ||
		got.Hooks["Stop"][0].Hooks[0].Timeout != 10 || got.Hooks["Notification"] == nil ||
		!strings.Contains(string(out), "qwen3") || strings.Contains(string(out), "statusLine") ||
		strings.Contains(string(out), "asyncRewake") {
		t.Errorf("qwen hooks:\n%s", out)
	}

	// GitHub Copilot CLI: a file of its own in its format, replaced as a whole.
	out, changed, err = Copilot.Merge([]byte(`{"version": 1, "hooks": {"Stop": []}}`), cmd, false)
	if err != nil || !changed {
		t.Fatalf("Copilot.Merge() = %v, %v", changed, err)
	}
	var cp struct {
		Version int                       `json:"version"`
		Hooks   map[string][]copilotEntry `json:"hooks"`
	}
	if err := json.Unmarshal(out, &cp); err != nil {
		t.Fatal(err)
	}
	if cp.Version != 1 || len(cp.Hooks) != names(Copilot.Events) ||
		cp.Hooks["Stop"][0] != (copilotEntry{Type: "command", Bash: cmd + " copilot", TimeoutSec: 10}) ||
		cp.Hooks["Stop"][1].Bash != cmd+" remind" || cp.Hooks["notification"] == nil {
		t.Errorf("copilot hooks:\n%s", out)
	}
	if snippet, _ := Copilot.Snippet(cmd); string(snippet) != string(out) {
		t.Errorf("copilot snippet:\n%s", snippet)
	}
	if again, changed, _ := Copilot.Merge(out, cmd, false); changed || string(again) != string(out) {
		t.Error("installing twice changed the copilot file")
	}
	if removed, changed, _ := Copilot.Merge(out, cmd, true); !changed || strings.Contains(string(removed), "switchboard") ||
		!strings.Contains(string(removed), `"version": 1`) {
		t.Errorf("copilot uninstall:\n%s", removed)
	}

	if a, err := AgentNamed("codex"); err != nil || a.Name != "codex" {
		t.Errorf("AgentNamed(codex) = %v, %v", a.Name, err)
	}
	if _, err := AgentNamed("vim"); err == nil || !strings.Contains(err.Error(), "aider") {
		t.Errorf("AgentNamed(vim) = %v", err)
	}
}

func TestAgentPaths(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("CODEX_HOME", "")
	if p, _ := Codex.Settings(); p != filepath.Join(home, ".codex", "hooks.json") {
		t.Errorf("codex path %s", p)
	}
	t.Setenv("CODEX_HOME", "/opt/codex")
	if p, _ := Codex.Settings(); p != "/opt/codex/hooks.json" {
		t.Errorf("codex path with CODEX_HOME %s", p)
	}
	if p, _ := Gemini.Settings(); p != filepath.Join(home, ".gemini", "settings.json") {
		t.Errorf("gemini path %s", p)
	}
	if p, _ := Qwen.Settings(); p != filepath.Join(home, ".qwen", "settings.json") {
		t.Errorf("qwen path %s", p)
	}
	t.Setenv("COPILOT_HOME", "")
	if p, _ := Copilot.Settings(); p != filepath.Join(home, ".copilot", "hooks", "switchboard.json") {
		t.Errorf("copilot path %s", p)
	}
	t.Setenv("COPILOT_HOME", "/opt/copilot")
	if p, _ := Copilot.Settings(); p != "/opt/copilot/hooks/switchboard.json" {
		t.Errorf("copilot path with COPILOT_HOME %s", p)
	}
}

func TestCommandKeepsTheLinkOfAPackageManager(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("TMPDIR", "/nonexistent-tmp") // dir must not count as a temporary build
	cellar := filepath.Join(dir, "Cellar", "switchboard", "0.2.1", "bin", "switchboard")
	os.MkdirAll(filepath.Dir(cellar), 0o755)
	os.WriteFile(cellar, []byte("#!/bin/sh\n"), 0o755)
	link := filepath.Join(dir, "bin", "switchboard")
	os.MkdirAll(filepath.Dir(link), 0o755)
	os.Symlink("../Cellar/switchboard/0.2.1/bin/switchboard", link)

	origLook := lookPath
	t.Cleanup(func() { lookPath = origLook })
	lookPath = func(string) (string, error) { return link, nil }
	got, err := Command()
	if err != nil || got != link+" hook" {
		t.Errorf("Command() = %q, %v; want the stable link %s", got, err, link)
	}
}

func TestMergeKeepsTheTextOfOtherCommands(t *testing.T) {
	old := []byte(`{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"a && b > /tmp/x <y>"}]}]},` +
		`"statusLine":{"type":"command","command":"cd ~ && foo <x>"}}`)
	out, _, err := ClaudeCode.Merge(old, "/usr/bin/switchboard hook", false)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"a && b > /tmp/x <y>"`, `cd ~ && foo <x>`} {
		if !strings.Contains(string(out), want) {
			t.Errorf("install changed %q:\n%s", want, out)
		}
	}
	back, _, err := ClaudeCode.Merge(out, "", true)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(back), `"a && b > /tmp/x <y>"`) || !strings.Contains(string(back), `"cd ~ && foo <x>"`) {
		t.Errorf("uninstall changed the user's commands:\n%s", back)
	}
}

// A command of the user's that only ends in switchboard's must not count as switchboard's:
// install and uninstall replace or remove switchboard's entries, and would take the user's part
// with them. Everything switchboard writes, or ever wrote, must still count.
func TestCompoundCommandsAreNotSwitchboards(t *testing.T) {
	ours := []string{
		"/home/u/go/bin/switchboard hook",
		"'/home/u/my tools/switchboard' hook",
		`"/opt/switchboard" hook`,
		"swb hook",
		"switchboard hook wake",
		"/x/switchboard hook remind",
	}
	for _, c := range ours {
		if !IsSwitchboardCommand(c) {
			t.Errorf("%q is not recognized", c)
		}
	}
	// What install writes is recognized, whatever the path.
	for _, p := range []string{"/usr/bin/switchboard", "/home/u/my tools/switchboard", "/opt/it's/swb"} {
		c := shellQuote(p) + " hook"
		if !IsSwitchboardCommand(c) || !IsSwitchboardCommand(c+" wake") {
			t.Errorf("written command %q is not recognized", c)
		}
		if _, ok := parseStatusLineCommand(StatusLineCommand(c, "my status | cut -c1-9")); !ok {
			t.Errorf("written status line for %q is not recognized", c)
		}
	}
	for _, c := range []string{
		"/opt/x/pre.sh; ~/go/bin/switchboard hook",
		"check && switchboard hook",
		"check || switchboard hook",
		"log | swb hook",
		"sleep 1 & switchboard hook",
		"$(which switchboard) hook",
		"`which switchboard` hook",
		"pre.sh\nswitchboard hook",
	} {
		if IsSwitchboardCommand(c) {
			t.Errorf("compound command %q counts as switchboard's", c)
		}
	}
	for _, c := range []string{"mystatus.sh | /usr/bin/switchboard statusline", "a; switchboard statusline"} {
		if _, ok := parseStatusLineCommand(c); ok {
			t.Errorf("compound status line %q counts as switchboard's", c)
		}
	}
	if then, ok := parseStatusLineCommand("switchboard statusline --then 'a | b'"); !ok || then != "a | b" {
		t.Errorf("--then with an operator inside quotes: %q, %v", then, ok)
	}
}

func TestMergeSetsNoMouseEnv(t *testing.T) {
	env := func(t *testing.T, out []byte) map[string]any {
		t.Helper()
		var v struct {
			Env map[string]any `json:"env"`
		}
		if err := json.Unmarshal(out, &v); err != nil {
			t.Fatal(err)
		}
		return v.Env
	}
	for _, tc := range []struct {
		name, old string
		want      map[string]any
		sets      bool
	}{
		{"no file", ``, map[string]any{NoMouseEnv: "1"}, true},
		{"no env", `{"model":"x"}`, map[string]any{NoMouseEnv: "1"}, true},
		{"other variables", `{"env":{"FOO":"bar"}}`, map[string]any{"FOO": "bar", NoMouseEnv: "1"}, true},
		{"user's own value", `{"env":{"` + NoMouseEnv + `":"0"}}`, map[string]any{NoMouseEnv: "0"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := ClaudeCode.SetsNoMouse([]byte(tc.old)); got != tc.sets {
				t.Errorf("SetsNoMouse = %v, want %v", got, tc.sets)
			}
			out, _, err := ClaudeCode.Merge([]byte(tc.old), cmd, false)
			if err != nil {
				t.Fatal(err)
			}
			if got := env(t, out); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("env = %v, want %v", got, tc.want)
			}
			if ClaudeCode.SetsNoMouse(out) {
				t.Error("SetsNoMouse is still true after the merge")
			}
			again, changed, err := ClaudeCode.Merge(out, cmd, false)
			if err != nil || changed || string(again) != string(out) {
				t.Errorf("second merge changed = %v, err = %v", changed, err)
			}
			back, _, err := ClaudeCode.Merge(out, "", true)
			if err != nil {
				t.Fatal(err)
			}
			if got := env(t, back); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("env after uninstall = %v, want it kept as %v", got, tc.want)
			}
		})
	}
	if _, _, err := ClaudeCode.Merge([]byte(`{"env":[1]}`), cmd, false); err == nil {
		t.Error("an env that is not an object was accepted")
	}
	for _, a := range []Agent{Codex, Gemini} {
		if a.SetsNoMouse(nil) {
			t.Errorf("%s gets %s", a.Name, NoMouseEnv)
		}
	}
	snip, err := ClaudeCode.Snippet(cmd)
	if err != nil {
		t.Fatal(err)
	}
	if got := env(t, snip); !reflect.DeepEqual(got, map[string]any{NoMouseEnv: "1"}) {
		t.Errorf("snippet env = %v", got)
	}
}
