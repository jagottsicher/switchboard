package host

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/state"
)

func TestSessionName(t *testing.T) {
	for _, c := range []struct{ dir, kind, want string }{
		{"/src/billing-api", "claude", "billing-api-claude"},
		{"/src/my.repo/", "sh", "my-repo-sh"},
		{"/src/with space", "claude", "with-space-claude"},
		{"/src/2026", "sh", "2026-sh"},
		{"/", "claude", "claude"},
		{"/src/.hidden", "sh", "hidden-sh"},
		{"/src/host:session", "sh", "host-session-sh"},
		{"/src/a@b", "sh", "a-b-sh"},
		{"/src/api", "", "api-agent"},
	} {
		if got := sessionName(c.dir, c.kind); got != c.want {
			t.Errorf("sessionName(%q, %q) = %q, want %q", c.dir, c.kind, got, c.want)
		}
	}
}

func TestCommandKind(t *testing.T) {
	for command, want := range map[string]string{
		"claude":                       "claude",
		"claude --resume":              "claude",
		"/opt/bin/aider --model x":     "aider",
		"env FOO=1 BAR=2 codex":        "codex",
		"exec gemini":                  "gemini",
		`env A='x y' B="1 2" codex -m`: "codex",
		"FOO=1 claude":                 "claude",
		"":                             "agent",
		"my.agent.sh":                  "my-agent-sh",
		strings.Repeat("x", 40) + " a": strings.Repeat("x", maxKind),
	} {
		if got := CommandKind(command); got != want {
			t.Errorf("CommandKind(%q) = %q, want %q", command, got, want)
		}
	}
}

// TestAskOnExit runs the script that follows a command started in a new session: it reports
// a failure, reports the session as exited, closes on y and otherwise replaces itself with the
// login shell (here /bin/echo, which shows that it was started with -l).
func TestAskOnExit(t *testing.T) {
	dir := t.TempDir()
	log := filepath.Join(dir, "notify.log")
	fake := filepath.Join(dir, "switchboard")
	if err := os.WriteFile(fake, []byte("#!/bin/sh\necho \"$@\" >> '"+log+"'\necho noise\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	o := executable
	t.Cleanup(func() { executable = o })
	executable = func() (string, error) { return fake, nil }
	run := func(command, input string) string {
		args := AskOnExit([]string{"/bin/sh", "-c", command}, "/bin/echo")
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Stdin = strings.NewReader(input)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v\n%s", command, err, out)
		}
		return string(out)
	}
	for _, c := range []struct{ command, input, want, not string }{
		{"echo ran", "y\n", "Close this session? [y/N]", "-l"},
		{"echo ran", "Yes\n", "ran", "-l"},
		{"echo ran", "\n", "[y/N] -l\n", "exited with status"},
		{"echo ran", "", "[y/N] -l\n", "noise"},
		{"exit 3", "n\n", "The command exited with status 3.", "noise"},
	} {
		got := run(c.command, c.input)
		if !strings.Contains(got, c.want) || strings.Contains(got, c.not) {
			t.Errorf("%q with input %q:\n%s\nwant %q and not %q", c.command, c.input, got, c.want, c.not)
		}
	}
	data, _ := os.ReadFile(log)
	if strings.Count(string(data), "notify --status exited The agent has exited.\n") != 5 {
		t.Errorf("notify calls:\n%s", data)
	}

	// Without the switchboard binary, for example in a test binary, nothing is reported.
	executable = func() (string, error) { return "/tmp/host.test", nil }
	if s := strings.Join(AskOnExit([]string{"x"}, "/bin/zsh"), " "); strings.Contains(s, "notify") ||
		!strings.Contains(s, "exec /bin/zsh -l; }") || !strings.HasSuffix(s, "\nkeep sh x") {
		t.Errorf("AskOnExit() = %q", s)
	}
}

// wrapped is how startAgent starts command under zsh.
func wrapped(command string) string {
	return strings.Join(AskOnExit([]string{"/bin/zsh", "-lc", command}, "/bin/zsh"), " ")
}

func TestStartAgent(t *testing.T) {
	home := t.TempDir()
	repo := filepath.Join(home, "src", "api")
	if err := os.MkdirAll(repo, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
	t.Setenv("SHELL", "/bin/zsh")
	var started []string
	oNew, oList := newSession, listSessions
	t.Cleanup(func() { newSession, listSessions = oNew, oList })
	listSessions = func() ([]screen.Session, error) {
		return []screen.Session{
			{ID: "1.api-agent", Name: "api-agent", State: screen.StateDetached},
			{ID: "2.api-agent-2", Name: "api-agent-2", State: screen.StateAttached},
			{ID: "3.api-agent-3", Name: "api-agent-3", State: screen.StateDead},
			{ID: "4.api-sh", Name: "api-sh", State: screen.StateDetached},
		}, nil
	}
	newSession = func(name, dir string, command []string) (screen.Session, error) {
		started = append(started, name+"|"+dir+"|"+strings.Join(command, " "))
		return screen.Session{ID: "9." + name, Name: name}, nil
	}

	s, err := startAgent("~/src/api", "agent --resume", Size{})
	if err != nil {
		t.Fatal(err)
	}
	wantCommand := "env " + NoMouseEnv + "=1 agent --resume"
	if s.ID != "9.api-agent-3" || len(started) != 1 ||
		started[0] != "api-agent-3|"+repo+"|"+wrapped(wantCommand) {
		t.Errorf("started %v as %+v", started, s)
	}
	store, _ := state.Open("")
	if rec, ok, _ := store.Get("9.api-agent-3"); !ok || !rec.Agent || rec.Cwd != repo || rec.Window != "0" ||
		rec.Command != wantCommand {
		t.Errorf("record = %+v, %v", rec, ok)
	}

	wantDefault := "env " + NoMouseEnv + "=1 " + DefaultStartCommand
	if _, err := startAgent(repo, "", Size{}); err != nil ||
		started[1] != "api-claude|"+repo+"|"+wrapped(wantDefault) {
		t.Errorf("default command: %v, %v", started, err)
	}
	if _, err := startAgent("~/nope", "x", Size{}); err == nil {
		t.Error("a missing directory was accepted")
	}
	if _, err := startAgent(filepath.Join(home, "file"), "x", Size{}); err == nil {
		t.Error("a missing file was accepted")
	}
}

func TestStartShell(t *testing.T) {
	home := t.TempDir()
	repo := filepath.Join(home, "src", "api")
	if err := os.MkdirAll(repo, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
	t.Setenv("SHELL", "/bin/zsh")
	var started []string
	oNew, oList := newSession, listSessions
	t.Cleanup(func() { newSession, listSessions = oNew, oList })
	listSessions = func() ([]screen.Session, error) {
		return []screen.Session{
			{ID: "1.api-claude", Name: "api-claude", State: screen.StateDetached},
			{ID: "2.api-sh", Name: "api-sh", State: screen.StateDetached},
		}, nil
	}
	newSession = func(name, dir string, command []string) (screen.Session, error) {
		started = append(started, name+"|"+dir+"|"+strings.Join(command, " "))
		return screen.Session{ID: "9." + name, Name: name}, nil
	}
	s, err := startShell("~/src/api", Size{})
	if err != nil {
		t.Fatal(err)
	}
	if s.ID != "9.api-sh-2" || len(started) != 1 || started[0] != "api-sh-2|"+repo+"|/bin/zsh -l" {
		t.Errorf("started %v as %+v", started, s)
	}
	// A shell is not an agent.
	store, _ := state.Open("")
	if rec, ok, _ := store.Get("9.api-sh-2"); ok && rec.Agent {
		t.Errorf("the shell was marked as an agent: %+v", rec)
	}
	if _, err := startShell("~/nope", Size{}); err == nil {
		t.Error("a missing directory was accepted")
	}
}

func TestCompleteDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	for _, d := range []string{"src/api", "src/api.old", "src/app", "src/web", "src/.cache", "work"} {
		if err := os.MkdirAll(filepath.Join(home, d), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(home, "src", "apple.txt"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(home, "work"), filepath.Join(home, "src", "aw")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(home, "src", "apple.txt"), filepath.Join(home, "src", "af")); err != nil {
		t.Fatal(err)
	}
	t.Chdir(home)
	for prefix, want := range map[string]string{
		"~":         "~/",
		"~/":        "~/src/ ~/work/",
		"~/src/a":   "~/src/api/ ~/src/api.old/ ~/src/app/ ~/src/aw/",
		"~/src/ap":  "~/src/api/ ~/src/api.old/ ~/src/app/",
		"~/src/":    "~/src/api/ ~/src/api.old/ ~/src/app/ ~/src/aw/ ~/src/web/",
		"~/src/.":   "~/src/.cache/",
		"~/src/x":   "",
		home + "/s": home + "/src/",
		"sr":        "src/",
		"src/w":     "src/web/",
		"":          "src/ work/",
	} {
		got, err := completeDir(prefix)
		if err != nil {
			t.Errorf("completeDir(%q): %v", prefix, err)
			continue
		}
		if strings.Join(got, " ") != want {
			t.Errorf("completeDir(%q) = %q, want %q", prefix, got, want)
		}
	}
	if _, err := completeDir("~/nope/x"); err == nil {
		t.Error("a missing directory gave no error")
	}
}

// TestStartResizesTheWindow: a new session gets the size of the caller's terminal; without a
// size it keeps the one of screen, and a failed resize still leaves the session started.
func TestStartResizesTheWindow(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
	oNew, oList, oResize := newSession, listSessions, resizeWindow
	t.Cleanup(func() { newSession, listSessions, resizeWindow = oNew, oList, oResize })
	listSessions = func() ([]screen.Session, error) { return nil, nil }
	newSession = func(name, dir string, command []string) (screen.Session, error) {
		return screen.Session{ID: "9." + name, Name: name}, nil
	}
	var resized []string
	resizeWindow = func(id string, window, cols, rows int) error {
		resized = append(resized, fmt.Sprintf("%s:%d %dx%d", id, window, cols, rows))
		return errors.New("no display")
	}
	if _, err := startShell(home, Size{Cols: 200, Rows: 50}); err != nil {
		t.Fatalf("a failed resize failed the start: %v", err)
	}
	if _, err := startAgent(home, "agent", Size{}); err != nil {
		t.Fatal(err)
	}
	base := sessionName(home, "sh")
	if len(resized) != 1 || resized[0] != "9."+base+":0 200x50" {
		t.Errorf("resized %v", resized)
	}
}

// TestSessionNameFitsScreen: screen refuses names over 80 bytes, so long directory names are
// cut at a character boundary, with room for a number.
func TestSessionNameFitsScreen(t *testing.T) {
	for _, dir := range []string{"/src/" + strings.Repeat("a", 120), "/src/" + strings.Repeat("ä", 60)} {
		name := sessionName(dir, strings.Repeat("k", 40))
		if len(name)+len("-99") > screen.MaxNameLength || !utf8.ValidString(name) || screen.ValidateName(name) != nil {
			t.Errorf("sessionName(%q) = %q (%d bytes)", dir, name, len(name))
		}
	}
}

func TestAgentCommand(t *testing.T) {
	for line, want := range map[string]string{
		"":                               "env " + NoMouseEnv + "=1 " + DefaultStartCommand,
		"agent --resume":                 "env " + NoMouseEnv + "=1 agent --resume",
		"A=1 agent":                      "env " + NoMouseEnv + "=1 A=1 agent",
		"env A=1 agent":                  "env " + NoMouseEnv + "=1 A=1 agent",
		NoMouseEnv + "=0 agent":          "env " + NoMouseEnv + "=0 agent",
		"A=1 " + NoMouseEnv + "=0 agent": "env A=1 " + NoMouseEnv + "=0 agent",
	} {
		if got := AgentCommand(line); got != want {
			t.Errorf("AgentCommand(%q) = %q, want %q", line, got, want)
		}
	}
}

func TestWithEnv(t *testing.T) {
	for line, want := range map[string]string{
		"claude --resume": "claude --resume",
		"ANTHROPIC_BASE_URL=http://127.0.0.1:8787 claude": "env ANTHROPIC_BASE_URL=http://127.0.0.1:8787 claude",
		"  A=1 B='x y' claude  ":                          "env A=1 B='x y' claude",
		"env A=1 claude":                                  "env A=1 claude",
		"./run --opt=1":                                   "./run --opt=1",
		"1A=x claude":                                     "1A=x claude",
	} {
		if got := WithEnv(line); got != want {
			t.Errorf("WithEnv(%q) = %q, want %q", line, got, want)
		}
	}
	if k := CommandKind(WithEnv("ANTHROPIC_BASE_URL=http://x claude --resume")); k != "claude" {
		t.Errorf("kind = %q", k)
	}
}

// TestStartTakesTheNextNameWhenTaken: when another start took the chosen name after the list was
// read, the session gets the next free name instead of failing.
func TestStartTakesTheNextNameWhenTaken(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
	oNew, oList := newSession, listSessions
	t.Cleanup(func() { newSession, listSessions = oNew, oList })
	listSessions = func() ([]screen.Session, error) { return nil, nil }
	newSession = func(name, dir string, command []string) (screen.Session, error) {
		if name == "work" {
			return screen.Session{}, &screen.NameTakenError{Name: name, ID: "8.work"}
		}
		return screen.Session{ID: "9." + name, Name: name}, nil
	}
	s, err := startShellNamed("work", place{}, home, Size{})
	if err != nil || s.Name != "work-2" {
		t.Errorf("startShellNamed() = %+v, %v", s, err)
	}
}
