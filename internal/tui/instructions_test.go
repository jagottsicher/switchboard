package tui

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/jagottsicher/switchboard/internal/sessions"
	"github.com/jagottsicher/switchboard/internal/state"
	"github.com/jagottsicher/switchboard/internal/talk"
)

func TestEditTeamInstructions(t *testing.T) {
	var opened []string
	orig := instructionsEditor
	t.Cleanup(func() { instructionsEditor = orig })
	instructionsEditor = func(team string) (*exec.Cmd, func() (bool, error), error) {
		opened = append(opened, team)
		return exec.Command("true"), func() (bool, error) { return true, nil }, nil
	}
	m := New("")
	m.width = 160
	m.teams = &talk.Teams{Teams: []talk.Team{
		{Name: "shop", Members: []string{"api"}, Allow: "talk"},
		{Name: "ops", Members: []string{"api", "box:web"}, Allow: "talk"},
	}}
	m, _ = update(t, m, sessionsMsg{infos: []sessions.Info{agent("1.api", state.StatusIdle, "")}})
	if v := ansi.Strip(m.View()); !strings.Contains(v, "i instruct team") {
		t.Errorf("the key help does not offer i:\n%s", v)
	}

	// Several teams: choose one.
	m, cmd := update(t, m, key("i"))
	if m.mode != modeTeam || cmd != nil || !strings.Contains(ansi.Strip(m.View()), "1/2 ↑↓: ops") {
		t.Fatalf("mode %v:\n%s", m.mode, ansi.Strip(m.View()))
	}
	m, _ = update(t, m, key("j"))
	m, cmd = update(t, m, key("enter"))
	if m.mode != modeList || cmd == nil || strings.Join(opened, " ") != "shop" {
		t.Fatalf("mode %v, opened %v", m.mode, opened)
	}
	m, _ = update(t, m, instructionsMsg{team: "shop", changed: true})
	if m.statusErr || !strings.Contains(m.status, "shop saved") {
		t.Errorf("status %q", m.status)
	}

	// One team: straight to the editor. A session of another host counts by its address.
	remote := agent("2.web", state.StatusIdle, "")
	remote.Host = "box"
	if got := m.teamsOf(remote); len(got) != 1 || got[0] != "ops" {
		t.Errorf("teams of box:web: %v", got)
	}
	m.teams.Teams = m.teams.Teams[:1]
	if _, cmd = update(t, m, key("i")); cmd == nil || len(opened) != 2 {
		t.Errorf("opened %v", opened)
	}
	m.teams.Teams = nil
	if m, cmd = update(t, m, key("i")); cmd != nil || !strings.Contains(m.status, "in no team") {
		t.Errorf("status %q", m.status)
	}
}
