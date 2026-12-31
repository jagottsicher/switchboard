package tui

import (
	"os/exec"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func TestInvitationsInTheOverview(t *testing.T) {
	setup(t)
	orig := reviewInvitations
	t.Cleanup(func() { reviewInvitations = orig })
	asked := 0
	reviewInvitations = func() *exec.Cmd { asked++; return exec.Command("true") }
	m, _ := update(t, New("", ""), tea.WindowSizeMsg{Width: 160, Height: 20})
	m, cmd := update(t, m, key("I"))
	if cmd != nil || asked != 0 || !strings.Contains(m.status, "No invitation") {
		t.Errorf("without an invitation: %q", m.status)
	}
	m, _ = update(t, m, onlineMsg{invitations: 2, teamsSeq: m.teamsSeq})
	m.setStatus("", false)
	if v := ansi.Strip(m.View()); !strings.Contains(v, "I team invitation 2") {
		t.Errorf("not announced: %s", v)
	}
	if _, cmd = update(t, m, key("I")); cmd == nil || asked != 1 {
		t.Error("I does not open them")
	}
}
