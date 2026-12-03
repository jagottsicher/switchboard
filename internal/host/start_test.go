package host

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/state"
)

func TestSessionName(t *testing.T) {
	for dir, want := range map[string]string{
		"/src/billing-api":  "billing-api",
		"/src/my.repo/":     "my-repo",
		"/src/with space":   "with-space",
		"/src/2026":         "agent-2026",
		"/":                 "agent",
		"/src/.hidden":      "hidden",
		"/src/host:session": "host-session",
	} {
		if got := sessionName(dir); got != want {
			t.Errorf("sessionName(%q) = %q, want %q", dir, got, want)
		}
	}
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
			{ID: "1.api", Name: "api", State: screen.StateDetached},
			{ID: "2.api-2", Name: "api-2", State: screen.StateAttached},
			{ID: "3.api-3", Name: "api-3", State: screen.StateDead},
		}, nil
	}
	newSession = func(name, dir string, command []string) (screen.Session, error) {
		started = append(started, name+"|"+dir+"|"+strings.Join(command, " "))
		return screen.Session{ID: "9." + name, Name: name}, nil
	}

	s, err := startAgent("~/src/api", "agent --resume")
	if err != nil {
		t.Fatal(err)
	}
	if s.ID != "9.api-3" || len(started) != 1 || started[0] != "api-3|"+repo+"|/bin/zsh -lc agent --resume" {
		t.Errorf("started %v as %+v", started, s)
	}
	store, _ := state.Open("")
	if rec, ok, _ := store.Get("9.api-3"); !ok || !rec.Agent || rec.Cwd != repo || rec.Window != "0" {
		t.Errorf("record = %+v, %v", rec, ok)
	}

	if _, err := startAgent(repo, ""); err != nil || !strings.HasSuffix(started[1], "-lc "+DefaultStartCommand) {
		t.Errorf("default command: %v, %v", started, err)
	}
	if _, err := startAgent("~/nope", "x"); err == nil {
		t.Error("a missing directory was accepted")
	}
	if _, err := startAgent(filepath.Join(home, "file"), "x"); err == nil {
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
		return []screen.Session{{ID: "1.api", Name: "api", State: screen.StateDetached}}, nil
	}
	newSession = func(name, dir string, command []string) (screen.Session, error) {
		started = append(started, name+"|"+dir+"|"+strings.Join(command, " "))
		return screen.Session{ID: "9." + name, Name: name}, nil
	}
	s, err := startShell("~/src/api")
	if err != nil {
		t.Fatal(err)
	}
	if s.ID != "9.api-2" || len(started) != 1 || started[0] != "api-2|"+repo+"|/bin/zsh -l" {
		t.Errorf("started %v as %+v", started, s)
	}
	// A shell is not an agent.
	store, _ := state.Open("")
	if rec, ok, _ := store.Get("9.api-2"); ok && rec.Agent {
		t.Errorf("the shell was marked as an agent: %+v", rec)
	}
	if _, err := startShell("~/nope"); err == nil {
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

// TestSessionNameFitsScreen: screen refuses names over 80 bytes, so long directory names are
// cut at a character boundary, with room for a number.
func TestSessionNameFitsScreen(t *testing.T) {
	for _, dir := range []string{"/src/" + strings.Repeat("a", 120), "/src/" + strings.Repeat("ä", 60)} {
		name := sessionName(dir)
		if len(name)+len("-99") > screen.MaxNameLength || !utf8.ValidString(name) || screen.ValidateName(name) != nil {
			t.Errorf("sessionName(%q) = %q (%d bytes)", dir, name, len(name))
		}
	}
}
