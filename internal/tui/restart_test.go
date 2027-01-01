package tui

import (
	"slices"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/jagottsicher/switchboard/internal/host"
	"github.com/jagottsicher/switchboard/internal/sessions"
	"github.com/jagottsicher/switchboard/internal/state"
)

func TestRestartFromTheOverview(t *testing.T) {
	f := setup(t)
	plans := []host.Restart{
		{Session: "1.api", Name: "api", Command: "claude --resume a"},
		{Session: "2.web", Name: "web", Command: "claude --resume b", Skip: "it is working", Forcible: true},
		{Session: "3.old", Name: "old", Command: "codex resume c"},
		{Session: "4.me", Name: "me", Skip: "Switchboard itself runs in it"},
	}
	f.restartPlan = func(string) ([]host.Restart, error) { return plans, nil }
	var calls []string
	result := host.Restart{Restarted: true}
	f.restart = func(_, id string, force bool) (host.Restart, error) {
		if force {
			id += " by force"
		}
		calls = append(calls, id)
		return result, nil
	}
	infos := []sessions.Info{agent("1.api", state.StatusIdle, ""), agent("2.web", state.StatusIdle, ""),
		agent("3.old", state.StatusIdle, ""), agent("4.me", state.StatusIdle, "")}
	m, _ := update(t, New("", ""), tea.WindowSizeMsg{Width: 200, Height: 20})
	m, _ = update(t, m, sessionsMsg{infos: infos})

	// press selects a session, presses x and lets the plan arrive, then presses the answer.
	press := func(id, answer string) {
		t.Helper()
		calls = nil
		m.mode, m.selected = modeList, id
		m.applyView()
		run := func(k string) {
			var cmd tea.Cmd
			m, cmd = update(t, m, key(k))
			for cmd != nil {
				var next tea.Cmd
				for _, msg := range collectMsgs(cmd) {
					switch msg.(type) {
					case restartPlanMsg, restartedMsg:
						m, next = update(t, m, msg)
					}
				}
				cmd = next
			}
		}
		run("x")
		if answer != "" {
			run(answer)
		}
	}
	press("1.api", "")
	if v := ansi.Strip(m.View()); m.mode != modeRestart || !strings.Contains(v, "Restart api? y restarts it, a all 2 idle agents (other key cancels): claude --resume a") {
		t.Errorf("question: %s", v)
	}
	press("1.api", "n")
	if len(calls) != 0 || m.mode != modeList {
		t.Errorf("canceled, but %q", calls)
	}
	press("1.api", "y")
	if !slices.Equal(calls, []string{"1.api"}) || m.status != "Restarted api; it continues its conversation." {
		t.Errorf("y: %q, %q", calls, m.status)
	}
	press("2.web", "y")
	if !slices.Equal(calls, []string{"2.web by force"}) {
		t.Errorf("although it works: %q", calls)
	}
	press("2.web", "a")
	if !slices.Equal(calls, []string{"1.api", "3.old"}) || m.status != "Restarted 2 agents." || m.restart.running {
		t.Errorf("a: %q, %q", calls, m.status)
	}
	press("4.me", "y")
	if len(calls) != 0 || !strings.Contains(m.status, "cannot be restarted") {
		t.Errorf("own session: %q, %q", calls, m.status)
	}
	result = host.Restart{Error: "it broke"}
	press("1.api", "a")
	if len(calls) != 1 || !strings.Contains(m.status, "it broke; 1 after it left as they were") {
		t.Errorf("after a failure: %q, %q", calls, m.status)
	}
}
