package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jagottsicher/switchboard/internal/answer"
	"github.com/jagottsicher/switchboard/internal/guests"
	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/sessions"
	"github.com/jagottsicher/switchboard/internal/state"
)

// choices returns the choices of the dialog that s shows, if they could be read.
func choices(s sessions.Info) []string {
	if s.Status != state.StatusWaiting || s.Detected == nil {
		return nil
	}
	return s.Detected.Options
}

// startAnswer begins answering the dialog of the selected session with choice n. The dialog is
// read again from the screen, and the choice is only sent after the user confirmed its label.
func (m Model) startAnswer(n int) (tea.Model, tea.Cmd) {
	s, ok := m.current()
	if !ok {
		return m, nil
	}
	opts := choices(s)
	switch {
	case s.State == screen.StateDead:
		m.setStatus(s.Key()+" is dead; screen -wipe removes it.", true)
		return m, nil
	case m.isSelf(s):
		m.setStatus("This is the session switchboard runs in.", true)
		return m, nil
	case s.Status != state.StatusWaiting:
		m.setStatus(s.Key()+" shows no dialog.", true)
		return m, nil
	case len(opts) == 0:
		m.setStatus(s.Key()+": the choices of the dialog cannot be read; attach to answer it.", true)
		return m, nil
	case n > len(opts):
		m.setStatus(fmt.Sprintf("%s: the dialog has only %d choices.", s.Key(), len(opts)), true)
		return m, nil
	case !m.allowed(s, guests.Send):
		return m, nil
	}
	m.mode = modeAnswer
	m.answering = answerState{target: s, n: n, seq: m.answering.seq + 1}
	m.setStatus("", false)
	return m, m.readDialogCmd(s, n, m.answering.seq)
}

func (m Model) updateAnswer(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	if key == "ctrl+c" {
		return m, tea.Quit
	}
	if !m.answering.ready {
		// The dialog is still being read: only esc does something, and there is no label yet.
		if key == "esc" {
			m.mode = modeList
			m.setStatus("Nothing sent.", false)
		}
		return m, nil
	}
	m.mode = modeList
	label := m.answering.dialog.Options[m.answering.n-1]
	// A text choice only makes sense with its text, so y asks for it as t does.
	if key == "t" || (key == "y" && answer.IsTextChoice(label)) {
		m.mode = modeAnswerText
		m.input.SetValue("")
		cmd := m.input.Focus()
		return m, cmd
	}
	if key != "y" {
		m.setStatus("Nothing sent.", false)
		return m, nil
	}
	m.setStatus(fmt.Sprintf("Answering %s: %d. %s …", m.answering.target.Key(), m.answering.n, label), false)
	return m, m.answerCmd(m.answering.target, m.answering.n, label, m.answering.dialog.Fingerprint)
}

// updateAnswerText reads the text that goes with the confirmed choice.
func (m Model) updateAnswerText(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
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
		text := strings.TrimSpace(m.input.Value())
		if text == "" {
			m.setStatus("Nothing sent: no text given.", false)
			return m, nil
		}
		label := m.answering.dialog.Options[m.answering.n-1]
		m.setStatus(fmt.Sprintf("Answering %s: %d. %s, with %q …", m.answering.target.Key(), m.answering.n, label, text), false)
		return m, m.answerTextCmd(m.answering.target, m.answering.n, label, m.answering.dialog.Fingerprint, text)
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}
