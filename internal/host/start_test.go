package host

import (
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
	"testing"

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
