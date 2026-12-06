package tui

import (
	tea "github.com/charmbracelet/bubbletea"
)

func (m Model) updateFilter(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	before := m.selected
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "enter":
		m.mode = modeList
		m.input.Blur()
		return m, nil
	case "esc":
		m.mode = modeList
		m.input.Blur()
		m.filter = ""
		m.applyView()
		m.clampOffset()
		cmd := m.selectionChanged(before)
		return m, cmd
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	m.filter = m.input.Value()
	m.applyView()
	m.clampOffset()
	cmd = tea.Batch(cmd, m.selectionChanged(before))
	return m, cmd
}
