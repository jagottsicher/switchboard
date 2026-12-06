package tui

import (
	tea "github.com/charmbracelet/bubbletea"
)

func (m Model) updateSend(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.mode = modeList
		m.input.Blur()
		m.setStatus("Nothing sent.", false)
		return m, nil
	case "enter":
		m.mode = modeList
		m.input.Blur()
		text := m.input.Value()
		m.setStatus("Sending to "+m.sendTarget.Key()+" …", false)
		return m, m.sendCmd(m.sendTarget, text)
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}
