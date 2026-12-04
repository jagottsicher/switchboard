package tui

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/jagottsicher/switchboard/internal/host"
	"github.com/jagottsicher/switchboard/internal/restore"
	"github.com/jagottsicher/switchboard/internal/sessions"
	"github.com/jagottsicher/switchboard/internal/state"
)

func TestRestoreFromTheOverview(t *testing.T) {
	setup(t)
	pending := map[string][]restore.Entry{
		"":    {{Name: "api-claude", Agent: true}, {Name: "proxy-sh"}},
		"box": {{Name: "web"}},
	}
	var restored []string
	oR, oDo, oF := restorableOf, restoreOn, forgetOn
	t.Cleanup(func() { restorableOf, restoreOn, forgetOn = oR, oDo, oF })
	asked := 0
	restorableOf = func(_ registry, h string) ([]restore.Entry, error) {
		asked++
		return pending[h], nil
	}
	restoreOn = func(_ registry, h string, size host.Size) ([]restore.Result, error) {
		var out []restore.Result
		for _, e := range pending[h] {
			restored = append(restored, fmt.Sprintf("%s:%s|%dx%d", h, e.Name, size.Cols, size.Rows))
			r := restore.Result{Name: e.Name, Session: "9." + e.Name}
			if e.Name == "web" {
				r = restore.Result{Name: e.Name, Error: "screen failed"}
			}
			out = append(out, r)
		}
		delete(pending, h)
		return out, nil
	}
	forgetOn = func(registry, string) error { return errors.New("no forgetting here") }

	m, _ := update(t, New("", "box"), tea.WindowSizeMsg{Width: 160, Height: 20})
	// R without anything to restore only says so.
	m, _ = update(t, m, key("R"))
	if m.mode != modeList || !strings.Contains(m.status, "Nothing to restore") {
		t.Fatalf("R with nothing: mode %v, status %q", m.mode, m.status)
	}
	// The first listing of each host asks what it can restore; later ones do not.
	for _, h := range []string{"", "box"} {
		_, cmd := update(t, m, sessionsMsg{host: h, infos: []sessions.Info{agent("1.x", state.StatusIdle, "")}})
		for _, msg := range collectMsgs(cmd) {
			if r, ok := msg.(restorableMsg); ok {
				m, _ = update(t, m, r)
			}
		}
		m, _ = update(t, m, sessionsMsg{host: h, infos: []sessions.Info{agent("1.x", state.StatusIdle, "")}})
	}
	m, cmd := update(t, m, sessionsMsg{host: "", infos: []sessions.Info{agent("1.x", state.StatusIdle, "")}})
	collectMsgs(cmd)
	if asked != 2 || m.restorableCount() != 3 {
		t.Fatalf("asked %d times, %d restorable", asked, m.restorableCount())
	}
	if v := ansi.Strip(m.View()); !strings.Contains(v, "R restore 3") {
		t.Errorf("footer does not offer R:\n%s", v)
	}
	// A burst of keys stops at the question.
	m, _ = update(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("Ry")})
	if m.mode != modeRestore {
		t.Fatalf("mode %v after R", m.mode)
	}
	if v := ansi.Strip(m.View()); !strings.Contains(v, "Restore 3 sessions from before the restart") ||
		!strings.Contains(v, "api-claude, proxy-sh, box:web") {
		t.Errorf("question:\n%s", v)
	}
	// Any other key cancels.
	m, cmd = update(t, m, key("x"))
	if m.mode != modeList || cmd != nil {
		t.Fatalf("x: mode %v", m.mode)
	}
	m, _ = update(t, m, key("R"))
	m, cmd = update(t, m, key("y"))
	// While it runs, R does not start a second one.
	if again, c := update(t, m, key("R")); again.mode != modeList || c != nil || !strings.Contains(again.status, "still running") {
		t.Errorf("R during a restore: mode %v, status %q", again.mode, again.status)
	}
	m, cmd = update(t, m, cmd())
	if strings.Join(restored, " ") != ":api-claude|160x20 :proxy-sh|160x20 box:web|160x20" {
		t.Errorf("restored %v", restored)
	}
	if !m.statusErr || m.status != "Restored 2 sessions; box: web: screen failed" {
		t.Errorf("status %q", m.status)
	}
	for _, msg := range collectMsgs(cmd) {
		if r, ok := msg.(restorableMsg); ok {
			m, _ = update(t, m, r)
		}
	}
	if m.restorableCount() != 0 {
		t.Errorf("still %d restorable", m.restorableCount())
	}

	// f forgets, and a failure says so.
	m.restorable[""] = []restore.Entry{{Name: "old"}}
	m, _ = update(t, m, key("R"))
	m, cmd = update(t, m, key("f"))
	m, _ = update(t, m, cmd())
	if !m.statusErr || !strings.Contains(m.status, "Forgetting failed: no forgetting here") {
		t.Errorf("status after f: %q", m.status)
	}
}

func TestGuestsCannotRestore(t *testing.T) {
	setup(t)
	m := loaded(t, "")
	m.guest = &Guest{Name: "g"}
	m.restorable[""] = []restore.Entry{{Name: "old"}}
	m, _ = update(t, m, key("R"))
	if m.mode != modeList || m.restorableCmd("") != nil {
		t.Errorf("a guest got to restore: mode %v", m.mode)
	}
}

// TestHostThatComesBackIsAskedAgain: a host that was unreachable may have restarted.
func TestHostThatComesBackIsAskedAgain(t *testing.T) {
	setup(t)
	o := restorableOf
	t.Cleanup(func() { restorableOf = o })
	asked := 0
	restorableOf = func(registry, string) ([]restore.Entry, error) { asked++; return nil, nil }
	m, _ := update(t, New("", "box"), tea.WindowSizeMsg{Width: 100, Height: 20})
	list := sessionsMsg{host: "box", infos: []sessions.Info{agent("1.x", state.StatusIdle, "")}}
	for _, msg := range []sessionsMsg{list, list, {host: "box", err: errors.New("offline")}, list, list} {
		var cmd tea.Cmd
		m, cmd = update(t, m, msg)
		collectMsgs(cmd)
	}
	if asked != 2 {
		t.Errorf("asked %d times, want 2", asked)
	}
}
