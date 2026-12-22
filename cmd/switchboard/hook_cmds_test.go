package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/state"
	"github.com/jagottsicher/switchboard/internal/talk"
)

// TestMailHookWakeRecordsWokenBy: when the async rewake hook wakes an idle session for a
// teammate's message, the overview must be able to show who triggered the turn, even though the
// UserPromptSubmit the wake itself causes clears the ordinary Message field within milliseconds.
func TestMailHookWakeRecordsWokenBy(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_STATE_HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("STY", "1.worker")

	origList := talk.ListSessions
	t.Cleanup(func() { talk.ListSessions = origList })
	talk.ListSessions = func() ([]screen.Session, error) {
		return []screen.Session{{ID: "1.worker", PID: 1, Name: "worker"}, {ID: "2.helper", PID: 2, Name: "helper"}}, nil
	}

	oFor, oPoll, oIdle := talk.WaitFor, talk.WaitPoll, talk.IdlePoll
	t.Cleanup(func() { talk.WaitFor, talk.WaitPoll, talk.IdlePoll = oFor, oPoll, oIdle })
	talk.WaitFor, talk.WaitPoll, talk.IdlePoll = 2*time.Second, 5*time.Millisecond, 5*time.Millisecond

	teamsPath, err := talk.TeamsPath()
	if err != nil {
		t.Fatal(err)
	}
	teams := &talk.Teams{Teams: []talk.Team{{Name: "pair", Members: []string{"worker", "helper"}, Allow: "talk"}}}
	if err := talk.SaveTeams(teamsPath, teams); err != nil {
		t.Fatal(err)
	}

	store, err := talkStore()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Send(teams, "2.helper", "worker", "ready for review", talk.SendOptions{}); err != nil {
		t.Fatal(err)
	}

	var stderr bytes.Buffer
	code := mailHook("wake", strings.NewReader(""), io.Discard, &stderr)
	if code != 2 {
		t.Fatalf("mailHook(wake) = %d, want 2; stderr=%s", code, stderr.String())
	}

	st, err := state.Open("")
	if err != nil {
		t.Fatal(err)
	}
	rec, ok, err := st.Get("1.worker")
	if err != nil || !ok {
		t.Fatalf("record of 1.worker missing: ok=%v err=%v", ok, err)
	}
	if rec.WokenBy != "helper" {
		t.Errorf("woken by = %q, want %q", rec.WokenBy, "helper")
	}
}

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
	out, err := run(t, "", "hooks", "install", "--agent", "aider", "--yes", "--command", "/opt/switchboard hook")
	if err != nil || !strings.Contains(out, "notifications_command") {
		t.Errorf("install --agent aider: %v\n%s", err, out)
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

func TestHooksCommandMustRunSwitchboard(t *testing.T) {
	isolate(t)
	for _, c := range []string{"/opt/sb hook", "/opt/switchboard hook 2>/dev/null", "/usr/bin/env switchboard hook"} {
		if _, err := run(t, "", "hooks", "print", "--command", c); err == nil || !strings.Contains(err.Error(), "must run switchboard") {
			t.Errorf("--command %q: %v", c, err)
		}
	}
	if _, err := run(t, "", "hooks", "print", "--command", "'/opt/my tools/swb' hook"); err != nil {
		t.Errorf("quoted swb path refused: %v", err)
	}
}

// changingReader changes the settings file while the question is open, as an agent might.
type changingReader struct {
	path string
	done bool
}

func (r *changingReader) Read(p []byte) (int, error) {
	if r.done {
		return 0, io.EOF
	}
	r.done = true
	os.WriteFile(r.path, []byte(`{"model":"changed meanwhile"}`), 0o600)
	return copy(p, "y\n"), nil
}

func TestHooksInstallDoesNotOverwriteChangesMadeMeanwhile(t *testing.T) {
	dir := isolate(t)
	settings := filepath.Join(dir, "settings.json")
	os.WriteFile(settings, []byte(`{"model":"opus"}`), 0o600)
	cmd := newRootCmd()
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	cmd.SetIn(&changingReader{path: settings})
	cmd.SetArgs([]string{"hooks", "install", "--settings", settings, "--command", "/opt/switchboard hook"})
	if err := cmd.Execute(); err == nil || !strings.Contains(err.Error(), "changed in the meantime") {
		t.Errorf("install: %v", err)
	}
	if data, _ := os.ReadFile(settings); string(data) != `{"model":"changed meanwhile"}` {
		t.Errorf("settings were overwritten: %s", data)
	}
}

// The commands the agent runs print nothing (their output can end up in the agent's context)
// and succeed, whatever their input.
func TestAgentCommandsPrintNothingAndSucceed(t *testing.T) {
	isolate(t)
	t.Setenv("STY", "4242.cli-hook")
	t.Setenv("WINDOW", "0")
	cases := []struct {
		name  string
		stdin string
		args  []string
	}{
		{"event", `{"hook_event_name":"UserPromptSubmit","session_id":"s","cwd":"/tmp"}`, []string{"hook"}},
		{"broken input", `{not json`, []string{"hook"}},
		{"unknown event", `{"hook_event_name":"Whatever"}`, []string{"hook"}},
		{"remind without mail", `{}`, []string{"hook", "remind"}},
		{"wake without mail outside screen", `{}`, []string{"hook", "wake"}},
		{"status line", `{"model":{"display_name":"x"}}`, []string{"statusline"}},
		{"status line with broken input", `{not json`, []string{"statusline"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if c.name == "wake without mail outside screen" {
				t.Setenv("STY", "")
			}
			out, err := run(t, c.stdin, c.args...)
			if err != nil || out != "" {
				t.Errorf("%v: %v, output %q", c.args, err, out)
			}
		})
	}
	// The first event was stored for the session.
	store, err := state.Open("")
	if err != nil {
		t.Fatal(err)
	}
	if rec, ok, err := store.Get("4242.cli-hook"); err != nil || !ok || rec.Status != state.StatusWorking {
		t.Errorf("stored record: %+v %v %v", rec, ok, err)
	}
}

func TestExitWith(t *testing.T) {
	if exitWith(0) != nil {
		t.Error("status 0 is an error")
	}
	var code exitCode
	if err := exitWith(2); !errors.As(err, &code) || code != 2 {
		t.Errorf("exitWith(2) = %v", err)
	}
}
