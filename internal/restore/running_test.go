package restore

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/sessions"
	"github.com/jagottsicher/switchboard/internal/state"
)

func TestResumeThroughOtherPrograms(t *testing.T) {
	for in, want := range map[string]string{
		"switchboard proxied --url http://p:1 -- claude --resume": "switchboard proxied --url http://p:1 -- claude --resume ID",
		"node /opt/bin/codex -s read-only 'do it'":                "node /opt/bin/codex resume ID -s read-only -C .",
		"claude --dangerously-skip-permissions 'first task'":      "claude --dangerously-skip-permissions --resume ID",
		"claude --resume old --fork-session":                      "claude --resume ID",
		"node server.js claude":                                   "node server.js claude",
		"aider":                                                   "aider --restore-chat-history",
	} {
		if got := Resume(in, "ID"); got != want {
			t.Errorf("Resume(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestWithMode(t *testing.T) {
	for _, tt := range []struct{ in, mode, want string }{
		{"claude -v", "auto", "claude --permission-mode auto -v"},
		{"claude --permission-mode auto --ide", "manual", "claude --permission-mode manual --ide"},
		{"claude --dangerously-skip-permissions", "plan", "claude --permission-mode plan --allow-dangerously-skip-permissions"},
		{"claude", "", "claude"},
		{"codex resume x", "auto", "codex resume x"},
	} {
		if got := LineWithMode(tt.in, tt.mode); got != tt.want {
			t.Errorf("%q in %s: %q, want %q", tt.in, tt.mode, got, tt.want)
		}
	}
}

func TestShownHidesSecrets(t *testing.T) {
	line := ShownEnv([]string{"PATH=/bin", "ANTHROPIC_CUSTOM_HEADERS=x: s3cret", "ANTHROPIC_BASE_URL=http://h:1/s3cret"}) + " " +
		Shown([]string{"env", "API_KEY=s3cret", "claude", "--api-token", "s3cret", "--model", "m"})
	if want := "ANTHROPIC_BASE_URL=http://h:1 ANTHROPIC_CUSTOM_HEADERS=*** env API_KEY=*** claude --api-token '***' --model m"; strings.Contains(line, "s3cret") ||
		strings.ReplaceAll(line, "'", "") != strings.ReplaceAll(want, "'", "") {
		t.Errorf("%s", line)
	}
}

// What the user started in the shell that was left counts, not what switchboard once started.
func TestLiveCommandBeatsTheOldRecord(t *testing.T) {
	rec := &state.Record{Agent: true, Status: state.StatusIdle, Command: "env ANTHROPIC_BASE_URL=http://old claude"}
	info := sessions.Info{Agent: rec, Status: rec.Status}
	e := Entry{Command: "switchboard proxied --url http://new -- claude", Shell: true, PID: 7}
	withAgent(&e, info)
	if !strings.Contains(e.Command, "http://new") {
		t.Errorf("command %q", e.Command)
	}
	rec.CommandPID = 7 // restarted by switchboard since
	withAgent(&e, info)
	if e.Command != rec.Command {
		t.Errorf("after a restart: %q", e.Command)
	}
}

func TestRelaunch(t *testing.T) {
	dir := t.TempDir()
	path, err := Relaunch{Args: []string{"tool"}, Env: []string{"A=old", "STY=1.x", "NEW=n"}, Dir: dir}.Write(dir)
	if err != nil {
		t.Fatal(err)
	}
	if info, _ := os.Stat(path); info.Mode().Perm() != 0o600 {
		t.Errorf("mode %v", info.Mode())
	}
	r, err := ReadRelaunch(path)
	if _, gone := os.Stat(path); err != nil || gone == nil {
		t.Errorf("read: %v, still there: %v", err, gone == nil)
	}
	if got := r.Environ([]string{"A=shell", "B=b", "STY=2.y"}); !slices.Equal(got, []string{"B=b", "STY=2.y", "A=old", "NEW=n"}) {
		t.Errorf("environment %q", got)
	}
	if _, err := r.Program([]string{"PATH=" + dir}); err == nil {
		t.Error("a missing program was found")
	}
	os.WriteFile(filepath.Join(dir, "tool"), nil, 0o755)
	if p, err := r.Program([]string{"PATH=" + dir}); err != nil || p != filepath.Join(dir, "tool") {
		t.Errorf("%q, %v", p, err)
	}
}

func TestAgents(t *testing.T) {
	orig := runPS
	t.Cleanup(func() { runPS = orig })
	runPS = func() ([]byte, error) {
		return []byte(`  10 1 Ss -bash
  11 10 S+ node /usr/lib/node_modules/.bin/codex resume
  20 1 Ss -bash
  21 20 T codex
  30 1 Ss SCREEN -S api
  31 30 Ss+ /bin/bash
  40 1 Ss SCREEN -S web
  41 40 Ss /bin/bash
  42 41 S+ claude --resume x
  50 1 Ss -bash
  51 50 S+ vim codex
`), nil
	}
	info := func(id, backend string) sessions.Info {
		return sessions.Info{Session: screen.Session{ID: id, Backend: backend}}
	}
	got := Agents([]sessions.Info{info("10.a", "tmux"), info("20.stopped", "tmux"), info("30.api", ""), info("40.web", ""), info("50.vim", "tmux"), info("60.gone", "tmux")})
	if len(got) != 2 || got["10.a"] != "codex" || got["40.web"] != "claude" {
		t.Errorf("Agents() = %v", got)
	}
	runPS = func() ([]byte, error) { return nil, errors.New("no ps") }
	if got := Agents([]sessions.Info{info("10.a", "tmux")}); len(got) != 0 {
		t.Errorf("without ps: %v", got)
	}
}
