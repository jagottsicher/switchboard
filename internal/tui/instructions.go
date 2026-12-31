package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jagottsicher/switchboard/internal/sessions"
	"github.com/jagottsicher/switchboard/internal/talk"
)

// instructionsMsg is the result of editing the instructions of a team.
type instructionsMsg struct {
	team    string
	remote  bool // the selected session is on another host
	changed bool
	err     error
}

// instructionsEditor opens the instructions of a team in an editor. Swappable for tests.
var instructionsEditor = talk.EditorCmd

// teamsOf returns the names of the teams the session belongs to.
func (m Model) teamsOf(s sessions.Info) []string {
	if m.teams == nil {
		return nil
	}
	addr := s.ID
	if s.Host != "" {
		addr = s.Host + ":" + s.ID
	}
	return m.teams.Names(addr)
}

// editInstructions edits the instructions of the team of the selected session, after asking which
// one if there are several.
func (m Model) editInstructions() (tea.Model, tea.Cmd) {
	s, ok := m.current()
	if !ok || m.guest != nil {
		return m, nil
	}
	m.editTeams, m.editTeam = m.teamsOf(s), 0
	switch len(m.editTeams) {
	case 0:
		m.setStatus(s.Key()+" is in no team; see switchboard team --help.", false)
		return m, nil
	case 1:
		return m, editTeamCmd(m.editTeams[0], s.Host != "")
	}
	m.mode = modeTeam
	return m, nil
}

// updateTeam chooses the team whose instructions to edit.
func (m Model) updateTeam(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	n := len(m.editTeams)
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "up", "k", "shift+tab":
		m.editTeam = (m.editTeam + n - 1) % n
	case "down", "j", "tab":
		m.editTeam = (m.editTeam + 1) % n
	case "enter":
		m.mode = modeList
		s, _ := m.current()
		return m, editTeamCmd(m.editTeams[m.editTeam], s.Host != "")
	case "esc", "q":
		m.mode = modeList
	}
	return m, nil
}

func (m Model) teamFooter() string {
	return fit(fmt.Sprintf("Instructions of team %d/%d ↑↓: %s", m.editTeam+1, len(m.editTeams), m.editTeams[m.editTeam])+
		styleDim.Render("  enter edit · esc cancel"), m.width)
}

func editTeamCmd(team string, remote bool) tea.Cmd {
	cmd, save, err := instructionsEditor(team)
	if err != nil {
		return func() tea.Msg { return instructionsMsg{team: team, err: err} }
	}
	return tea.Exec(execCmd{Cmd: cmd}, func(err error) tea.Msg {
		if err != nil {
			return instructionsMsg{team: team, err: fmt.Errorf("the editor failed: %w", err)}
		}
		changed, err := save()
		return instructionsMsg{team: team, remote: remote, changed: changed, err: err}
	})
}

func (m Model) instructionsSaved(msg instructionsMsg) Model {
	switch {
	case msg.err != nil:
		m.setStatus(fmt.Sprintf("Instructions of team %s not saved: %v", msg.team, msg.err), true)
	case !msg.changed:
		m.setStatus("Instructions of team "+msg.team+" unchanged.", false)
	case msg.remote:
		m.setStatus("Instructions of team "+msg.team+" saved; on other hosts, only invited agents get them, once their user accepts.", false)
	default:
		m.setStatus("Instructions of team "+msg.team+" saved; running agents get them with their next prompt.", false)
	}
	return m
}
