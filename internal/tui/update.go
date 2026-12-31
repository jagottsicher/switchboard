package tui

import (
	"errors"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jagottsicher/switchboard/internal/config"
	"github.com/jagottsicher/switchboard/internal/guests"
	"github.com/jagottsicher/switchboard/internal/host"
)

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.clampOffset()
		return m, nil

	case tickMsg:
		cmd := tea.Batch(tickCmd(), m.refreshAll(), m.onlineCmd(), m.relayCmd(), m.chatLoad(false))
		return m, cmd

	case chatLoadedMsg:
		m.chatLoaded(msg)
		return m, nil

	case chatPostedMsg:
		cmd := m.chatPosted(msg)
		return m, cmd

	case chatDoneMsg:
		cmd := m.chatDone(msg)
		return m, cmd

	case onlineMsg:
		m.online, m.talkPaused, m.invitations = msg.guests, msg.paused, msg.invitations
		if msg.teamsSeq == m.teamsSeq {
			m.setTeams(msg.teams, msg.teamsErr)
			m.settleTeam()
		}
		return m, nil

	case teamsEditedMsg:
		return m.teamsEdited(msg), nil

	case sessionsMsg:
		var bell tea.Cmd
		m.refreshing[msg.host] = false
		if msg.user != "" {
			m.hostUser[msg.host] = msg.user
		}
		if msg.host == "" {
			m.loaded = true
			m.listErr = msg.err
			m.guestAccess = msg.access
		}
		if msg.err != nil {
			if msg.host == "" {
				m.hostErr[msg.host] = msg.err
				return m, nil
			}
			if m.hostErr[msg.host] == nil {
				m.setStatus(msg.err.Error(), true)
			}
			m.hostErr[msg.host] = msg.err
			m.byHost[msg.host] = nil
			// A host that comes back may have restarted: ask it again what it can restore.
			delete(m.listed, msg.host)
		} else {
			delete(m.hostErr, msg.host)
			if !m.listed[msg.host] {
				// Once per host: what ran there before it restarted.
				bell = m.restorableCmd(msg.host)
			}
			if m.notify.Bell && m.listed[msg.host] && alerts(m.byHost[msg.host], msg.infos, m.notify) {
				bell = tea.Batch(bell, func() tea.Msg { ringBell(); return nil })
			}
			m.listed[msg.host] = true
			m.byHost[msg.host] = msg.infos
		}
		if msg.warn != nil {
			prefix := "Warning: "
			if msg.host != "" {
				prefix += msg.host + ": "
			}
			m.setStatus(prefix+msg.warn.Error(), true)
		}
		before := m.selected
		m.merge()
		if m.pendingKey != "" {
			for _, s := range m.all {
				if s.Key() == m.pendingKey {
					m.selected, m.pendingKey = s.Key(), ""
					m.selectedByUser = true
					m.reveal(s)
					break
				}
			}
		}
		m.applyView()
		m.clampOffset()
		if cmd := m.selectionChanged(before); cmd != nil {
			return m, tea.Batch(cmd, bell)
		}
		if !m.peek.pending && m.peek.scroll == 0 {
			cmd := m.startPeek()
			return m, tea.Batch(cmd, bell)
		}
		return m, bell

	case peekStartMsg:
		if msg.seq != m.peek.seq {
			return m, nil
		}
		cmd := m.startPeek()
		return m, cmd

	case peekMsg:
		if msg.seq == m.peek.seq {
			m.peek.pending = false
		}
		if msg.seq != m.peek.seq || msg.id != m.selected || m.peek.scroll > 0 {
			return m, nil
		}
		m.peek.id, m.peek.lines, m.peek.err, m.peek.colored = msg.id, msg.lines, msg.err, msg.colored
		return m, nil

	case sentMsg:
		if errors.Is(msg.err, host.ErrDialogOpen) {
			m.unsentKey, m.unsentText = msg.id, msg.text
			status := fmt.Sprintf("Nothing sent: %s shows a dialog. Answer it with 1-9; s offers the text again.", msg.id)
			if len(msg.notes) > 0 {
				status = strings.Join(msg.notes, "; ") + "; " + status
			}
			m.setStatus(status, true)
			return m, m.startPeek()
		}
		if msg.err != nil {
			status := fmt.Sprintf("Sending to %s failed: %v", msg.id, msg.err)
			if len(msg.notes) > 0 {
				status = strings.Join(msg.notes, "; ") + "; " + status
			}
			m.setStatus(status, true)
			return m, nil
		}
		status := "Sent to " + msg.id + "."
		if len(msg.notes) > 0 {
			status = strings.Join(msg.notes, "; ") + "; " + status
		}
		m.setStatus(status, false)
		cmd := tea.Batch(m.refreshAll(), m.startPeek())
		return m, cmd

	case noUploadMsg:
		return m, nil

	case putFiledMsg:
		if msg.err != nil {
			m.setStatus(fmt.Sprintf("Uploading %s to %s failed: %v", msg.name, msg.id, msg.err), true)
			return m, nil
		}
		m.setStatus(fmt.Sprintf("Uploaded %s → %s", msg.name, msg.path), false)
		return m, nil

	case dialogMsg:
		if m.mode != modeAnswer || m.answering.ready || msg.id != m.answering.target.Key() || msg.n != m.answering.n ||
			msg.seq != m.answering.seq {
			return m, nil
		}
		switch {
		case msg.err != nil:
			m.mode = modeList
			m.setStatus(fmt.Sprintf("%s: %v", msg.id, msg.err), true)
		case msg.n > len(msg.d.Options):
			m.mode = modeList
			m.setStatus(fmt.Sprintf("%s: the dialog has only %d choices.", msg.id, len(msg.d.Options)), true)
		default:
			m.answering.dialog, m.answering.ready = msg.d, true
		}
		return m, nil

	case answeredMsg:
		if msg.err != nil {
			m.setStatus(fmt.Sprintf("Answering %s failed: %v", msg.id, msg.err), true)
		} else {
			text := fmt.Sprintf("Answered %s: %d. %s", msg.id, msg.n, msg.label)
			if msg.text != "" {
				text += fmt.Sprintf(", with %q", msg.text)
			}
			m.setStatus(text, false)
		}
		cmd := tea.Batch(m.refreshAll(), m.startPeek())
		return m, cmd

	case startedMsg:
		if msg.err != nil {
			what := "an agent"
			if msg.shell {
				what = "a session"
			}
			m.setStatus("Starting "+what+" failed: "+msg.err.Error(), true)
			return m, nil
		}
		key := msg.s.ID
		if msg.host != "" {
			key = msg.host + ":" + key
		}
		m.pendingKey = key
		m.setStatus(fmt.Sprintf("Started %s in %s.", key, msg.dir), false)
		return m, m.refreshAll()

	case mouseMsg:
		if msg.err != nil {
			m.setStatus("Switching the mouse of "+msg.key+" failed: "+msg.err.Error(), true)
			return m, nil
		}
		if msg.on {
			m.setStatus("Mouse tracking of "+msg.key+" is on: the program there gets clicks.", false)
		} else {
			text := "Mouse tracking of " + msg.key + " is off: mouse moves no longer reach it."
			if msg.claude {
				text = "Mouse tracking of " + msg.key + " is off for now. Claude Code switches it on again " +
					"unless it runs with " + host.NoMouseEnv + "=1; switchboard hooks install sets that in " +
					"~/.claude/settings.json, then restart the agent."
			}
			m.setStatus(text, false)
		}
		return m, nil

	case completedMsg:
		return m.completed(msg), nil

	case startOptionsMsg:
		return m.startOptions(msg), nil

	case proxySavedMsg:
		text := "proxy saved"
		if msg.err != nil {
			text = "proxy not saved: " + msg.err.Error()
		} else if !config.Loopback(m.start.proxy) {
			text += ", needs its token file on the agent's host"
		}
		if m.mode == modeStartCommand {
			m.start.note = text
		} else if msg.err != nil {
			m.setStatus(text, true)
		}
		return m, nil

	case instructionsMsg:
		return m.instructionsSaved(msg), nil

	case restorableMsg:
		m.restorable[msg.host] = msg.entries
		return m, nil

	case restoredMsg:
		return m.restored(msg)

	case reviewedMsg:
		if msg.err != nil {
			m.setStatus("Reviewing the invitations failed: "+msg.err.Error(), true)
		}
		return m, m.onlineCmd()

	case restartPlanMsg:
		return m.restartPlanned(msg)

	case restartedMsg:
		return m.restarted(msg)

	case attachedMsg:
		if m.guest != nil {
			m.guest.Host.Detached(msg.id)
			m.report(false)
			if msg.err == nil && m.guest.Host.Access(msg.id) < guests.Attach {
				m.setStatus("Detached from "+msg.id+": attaching is no longer shared with you.", true)
				refresh := m.refreshAll()
				refresh = tea.Sequence(markUsedCmd(m.reg, msg.host, msg.sessionID), refresh)
				cmd := tea.Batch(refresh, m.startPeek())
				return m, cmd
			}
		}
		if msg.err != nil {
			m.setStatus(fmt.Sprintf("Attaching to %s failed: %v", msg.id, msg.err), true)
		} else {
			m.setStatus("Back from "+msg.id+".", false)
		}
		refresh := m.refreshAll()
		if msg.err == nil {
			refresh = tea.Sequence(markUsedCmd(m.reg, msg.host, msg.sessionID), refresh)
		}
		cmd := tea.Batch(refresh, m.startPeek())
		return m, cmd

	case tea.KeyMsg:
		// Over ssh, several keys typed quickly can arrive as one message. In the list, each
		// of them is a command of its own; once one opens an input, the rest is typed there.
		if (m.mode == modeList || m.mode == modeTeams) && msg.Type == tea.KeyRunes && len(msg.Runes) > 1 && !msg.Paste {
			// A choice, restoring and deleting a team must be confirmed with a key of its own, so the rest of
			// the burst after a digit or R is dropped. So is what follows t: keys there change teams.
			var model tea.Model = m
			var cmds []tea.Cmd
			for _, r := range msg.Runes {
				var cmd tea.Cmd
				model, cmd = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
				cmds = append(cmds, cmd)
				if mode := model.(Model).mode; mode == modeAnswer || mode == modeRestore || mode == modeTeamDelete ||
					(m.mode == modeList && mode == modeTeams) {
					break
				}
			}
			return model, tea.Batch(cmds...)
		}
		// A drop or a paste of a local file onto the list, with a remote session selected,
		// uploads it there directly instead of being typed as text. Nothing to upload (no
		// session selected, a local session, or no existing path in the pasted text) falls
		// through unchanged, same as any other paste the list does not recognise today. A
		// guest's paste never triggers this, for the same reason sendCmd excludes guests.
		if m.mode == modeList && msg.Paste && m.guest == nil {
			if cmd := m.pasteUploadCmd(string(msg.Runes)); cmd != nil {
				return m, cmd
			}
		}
		switch m.mode {
		case modeFilter:
			return m.updateFilter(msg)
		case modeSend:
			return m.updateSend(msg)
		case modeAnswer:
			return m.updateAnswer(msg)
		case modeStart:
			return m.updateStart(msg)
		case modeStartCommand:
			return m.updateStartCommand(msg)
		case modeStartProxy:
			return m.updateStartProxy(msg)
		case modeAnswerText:
			return m.updateAnswerText(msg)
		case modeTeam:
			return m.updateTeam(msg)
		case modeTeams:
			return m.updateTeams(msg)
		case modeTeamName:
			return m.updateTeamName(msg)
		case modeTeamDelete:
			return m.updateTeamDelete(msg)
		case modeRestore:
			return m.updateRestore(msg)
		case modeRestart:
			return m.updateRestart(msg)
		case modeChat:
			return m.updateChat(msg)
		}
		return m.updateList(msg)
	}
	return m, nil
}
