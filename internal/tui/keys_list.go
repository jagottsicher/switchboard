package tui

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jagottsicher/switchboard/internal/guests"
	"github.com/jagottsicher/switchboard/internal/hook"
	"github.com/jagottsicher/switchboard/internal/host"
	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/sessions"
	"github.com/jagottsicher/switchboard/internal/state"
)

// mayRestoreMouse reports whether s runs Claude Code that may switch mouse tracking on again by
// itself: it was not started by switchboard, which gives it host.NoMouseEnv. Whether the
// variable comes from its settings is not known here.
func mayRestoreMouse(s sessions.Info) bool {
	if s.Agent != nil && strings.Contains(" "+s.Agent.Command, " "+host.NoMouseEnv+"=") {
		return false
	}
	return s.RunsClaudeCode()
}

// claudeSettingsNoMouse reports whether the settings of Claude Code on this machine set
// host.NoMouseEnv. Swappable for tests.
var claudeSettingsNoMouse = func() bool {
	path, err := hook.SettingsPath()
	if err != nil {
		return false
	}
	data, err := os.ReadFile(path)
	return err == nil && !hook.ClaudeCode.SetsNoMouse(data)
}

// reveal makes s visible after it was started from the overview: a new shell is no agent, and
// its name may not match the filter. Without this, the session would run unseen.
func (m *Model) reveal(s sessions.Info) {
	var undone []string
	if m.agentsOnly && !s.IsAgent() {
		m.agentsOnly = false
		undone = append(undone, "agents only")
	}
	if m.filter != "" && !strings.Contains(strings.ToLower(searchText(s)), strings.ToLower(m.filter)) {
		m.filter = ""
		undone = append(undone, "the filter")
	}
	if len(undone) > 0 && !m.statusErr {
		m.setStatus(m.status+" Switched off "+strings.Join(undone, " and ")+" to show it.", false)
	}
}

// applyView recomputes the visible rows and keeps the selection on the same session if it is
// still there. If it is not -- gone from the list, or filtered out -- the cursor falls back to
// wherever it now clamps to, which is not a choice of the user's, so selectedByUser is cleared.
func (m *Model) applyView() {
	m.visible = m.visible[:0:0]
	needle := strings.ToLower(m.filter)
	for _, s := range m.all {
		if m.agentsOnly && !s.IsAgent() {
			continue
		}
		if needle != "" && !strings.Contains(strings.ToLower(searchText(s)), needle) {
			continue
		}
		m.visible = append(m.visible, s)
	}
	m.cursor = min(m.cursor, len(m.visible)-1)
	found := false
	for i, s := range m.visible {
		if s.Key() == m.selected {
			m.cursor = i
			found = true
			break
		}
	}
	if !found {
		m.selectedByUser = false
	}
	m.cursor = max(m.cursor, 0)
	if s, ok := m.current(); ok {
		m.selected = s.Key()
	} else {
		m.selected = ""
	}
}

func searchText(s sessions.Info) string {
	t := s.Key() + " " + string(s.Status) + " " + s.Backend + " " + s.Where + " " + s.Message
	if s.Agent != nil {
		t += " " + s.Agent.Cwd
	}
	return t
}

// selectionChanged starts reading the newly selected session after a short delay.
func (m *Model) selectionChanged(before string) tea.Cmd {
	if m.selected == before {
		return nil
	}
	m.report(false)
	m.peek.reset()
	chatCmd := m.chatRoomChanged()
	if m.selected == "" {
		return chatCmd
	}
	seq := m.peek.seq
	return tea.Batch(tick(peekDelay, func(time.Time) tea.Msg { return peekStartMsg{seq: seq} }), chatCmd)
}

// startPeek reads the selected session now.
func (m *Model) startPeek() tea.Cmd {
	s, ok := m.current()
	if !ok || m.isSelf(s) {
		return nil
	}
	m.peek.seq++
	m.peek.pending = true
	if m.showMessages {
		hostName, id, key, seq := s.Host, s.ID, s.Key(), m.peek.seq
		return func() tea.Msg {
			lines, err := talkLines(hostName, id)
			return peekMsg{id: key, seq: seq, lines: lines, err: err}
		}
	}
	return m.peekCmd(s, m.peek.seq, m.showHistory)
}

func (m Model) updateList(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	before := m.selected
	move := func(to int) (tea.Model, tea.Cmd) {
		if len(m.visible) == 0 {
			return m, nil
		}
		m.cursor = min(max(to, 0), len(m.visible)-1)
		m.selected = m.visible[m.cursor].Key()
		m.selectedByUser = true
		m.clampOffset()
		cmd := m.selectionChanged(before)
		return m, cmd
	}
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "up", "k":
		// The list wraps around like a carousel: up on the first row
		// selects the last one.
		if m.cursor <= 0 {
			return move(len(m.visible) - 1)
		}
		return move(m.cursor - 1)
	case "down", "j":
		// Down on the last row selects the first one.
		if m.cursor >= len(m.visible)-1 {
			return move(0)
		}
		return move(m.cursor + 1)
	case "pgup", "pgdown":
		if m.chat.open {
			// While the chat is open, it is what scrolls, as in its input.
			return m.updateChat(msg)
		}
		if msg.String() == "pgup" {
			return m.scrollPeek(m.peekPage())
		}
		return m.scrollPeek(-m.peekPage())
	case "c", "C":
		if !m.chatOn() {
			return m, nil
		}
		cmd := m.chatOpen(msg.String() == "C")
		return m, cmd
	case "tab", "shift+tab":
		step := 1
		if msg.String() == "shift+tab" {
			step = -1
		}
		i, ok := m.nextWaiting(step)
		if !ok {
			m.setStatus("No agent is waiting.", false)
			return m, nil
		}
		return move(i)
	case "home", "g":
		return move(0)
	case "end", "G":
		return move(len(m.visible) - 1)
	case "r":
		m.setStatus("", false)
		return m, m.refreshAll()
	case "h", "m":
		if msg.String() == "m" {
			if m.guest != nil {
				return m, nil
			}
			m.showMessages, m.showHistory = !m.showMessages, false
		} else {
			m.showHistory, m.showMessages = !m.showHistory, false
		}
		m.peek.reset()
		cmd := m.startPeek()
		return m, cmd
	case "a":
		m.agentsOnly = !m.agentsOnly
		m.applyView()
		m.clampOffset()
		cmd := m.selectionChanged(before)
		return m, cmd
	case "/":
		m.mode = modeFilter
		m.input.SetValue(m.filter)
		m.input.CursorEnd()
		cmd := m.input.Focus()
		return m, cmd
	case "esc":
		if m.peek.scroll > 0 {
			return m.scrollPeek(-m.peek.scroll)
		}
		if m.filter != "" {
			m.filter = ""
			m.applyView()
			m.clampOffset()
			cmd := m.selectionChanged(before)
			return m, cmd
		}
		if m.chat.open {
			m.chatClose()
			return m, nil
		}
		m.setStatus("", false)
		return m, nil
	case "s":
		s, ok := m.current()
		if !ok {
			return m, nil
		}
		if s.State == screen.StateDead {
			m.setStatus(s.Key()+" "+s.Wipe()+".", true)
			return m, nil
		}
		if !m.allowed(s, guests.Send) {
			return m, nil
		}
		m.mode = modeSend
		m.sendTarget = s
		m.input.SetValue("")
		if m.unsentKey == s.Key() {
			m.input.SetValue(m.unsentText)
			m.input.CursorEnd()
			m.unsentKey, m.unsentText = "", ""
		}
		cmd := m.input.Focus()
		return m, cmd
	case "M":
		s, ok := m.current()
		if !ok {
			return m, nil
		}
		if s.State == screen.StateDead {
			m.setStatus(s.Key()+" "+s.Wipe()+".", true)
			return m, nil
		}
		if !m.allowed(s, guests.Send) {
			return m, nil
		}
		reg, hostName, id, key, window := m.reg, s.Host, s.ID, s.Key(), s.Window()
		claude := mayRestoreMouse(s)
		return m, func() tea.Msg {
			enabled, err := onHost(reg, hostName, func(h host.Host) (bool, error) { return h.ToggleMouse(id, window) })
			if claude && hostName == "" {
				claude = !claudeSettingsNoMouse()
			}
			return mouseMsg{key: key, on: enabled, err: err, claude: claude}
		}
	case "i":
		return m.editInstructions()
	case "t":
		return m.openTeams(), nil
	case "I":
		if m.guest != nil {
			return m, nil
		}
		if m.invitations == 0 {
			m.setStatus("No invitation waits for an answer.", false)
			return m, nil
		}
		return m, tea.Exec(execCmd{Cmd: reviewInvitations()}, func(err error) tea.Msg { return reviewedMsg{err: err} })
	case "x":
		s, ok := m.current()
		if !ok || m.guest != nil {
			return m, nil
		}
		return m.askRestart(s)
	case "R":
		if m.guest != nil {
			return m, nil
		}
		if m.restoring {
			m.setStatus("A restore is still running.", false)
			return m, nil
		}
		if m.restorableCount() == 0 {
			m.setStatus("Nothing to restore: no session is missing since the last restart.", false)
			return m, nil
		}
		m.mode = modeRestore
		return m, nil
	case "n", "N":
		if m.guest != nil {
			m.setStatus("Guests cannot start sessions.", true)
			return m, nil
		}
		m.start.shell = msg.String() == "N"
		m.start.host, m.start.in, m.start.note = "", "", ""
		m.start.resume = false
		m.start.last = startPlaces()
		var cwd string
		// Only a session the user actually moved to lends its host to the new one; one that
		// merely happens to be at the top of the list (nothing selected yet, or every local
		// session gone after a restart) must not quietly turn n or N into a remote start.
		if s, ok := m.current(); ok && m.selectedByUser {
			m.start.host = s.Host
			if s.Agent != nil {
				cwd = s.Agent.Cwd
			}
		}
		// On this machine the dialog starts where the overview was started; on another host,
		// next to the selected agent, or in the home directory.
		dir := "~/"
		switch {
		case m.start.host == "" && m.start.dir != "":
			dir = strings.TrimSuffix(homeShort(m.start.dir), "/") + "/"
		case cwd != "":
			dir = strings.TrimSuffix(homeShort(filepath.Dir(cwd)), "/") + "/"
		}
		m.start.completions = nil
		m.mode = modeStart
		m.input.SetValue(dir)
		m.input.CursorEnd()
		m.setStatus("", false)
		cmd := tea.Batch(m.input.Focus(), m.startOptionsCmd())
		return m, cmd
	case "1", "2", "3", "4", "5", "6", "7", "8", "9":
		n, _ := strconv.Atoi(msg.String())
		return m.startAnswer(n)
	case "enter":
		s, ok := m.current()
		if !ok {
			return m, nil
		}
		if err := m.canAttach(s); err != nil {
			m.setStatus(err.Error(), true)
			return m, nil
		}
		if !m.allowed(s, guests.Attach) {
			return m, nil
		}
		key, hostName, sessionID := s.Key(), s.Host, s.ID
		m.report(true)
		attach, err := onHost(m.reg, s.Host, func(h host.Host) (*exec.Cmd, error) { return h.AttachCmd(s.ID), nil })
		if err != nil {
			attach = &exec.Cmd{Path: "screen", Err: err}
		}
		run := execCmd{Cmd: attach, session: sessionID, gone: func() bool {
			_, err := onHost(m.reg, hostName, func(h host.Host) (screen.Session, error) {
				s, _, err := h.Find(sessionID)
				return s, err
			})
			// Without an answer, the session counts as ended: that erases less.
			return err != nil
		}}
		if m.guest != nil {
			run.started = m.guest.Host.Started
		}
		return m, tea.Exec(run, func(err error) tea.Msg {
			return attachedMsg{id: key, host: hostName, sessionID: sessionID, err: err}
		})
	}
	return m, nil
}

// nextWaiting returns the row of the next waiting agent after the cursor, or before it for a
// negative step, wrapping around the list. The selected session itself only counts if no other
// agent is waiting.
func (m Model) nextWaiting(step int) (int, bool) {
	n := len(m.visible)
	for k := 1; k <= n; k++ {
		i := ((m.cursor+step*k)%n + n) % n
		if s := m.visible[i]; s.IsAgent() && s.Status == state.StatusWaiting {
			return i, true
		}
	}
	return 0, false
}

// peekBody returns the number of screen lines the view of the selected session shows.
func (m Model) peekBody() int {
	_, rows := m.layout()
	return max(rows-1, 1)
}

// peekPage is how far one key scrolls the view of the session: a page, minus one line that stays
// visible for orientation.
func (m Model) peekPage() int {
	return max(m.peekBody()-1, 1)
}

// scrollPeek scrolls the view of the selected session by n lines, up for n > 0. Scrolled back to
// the bottom, the view follows the session live again.
func (m Model) scrollPeek(n int) (tea.Model, tea.Cmd) {
	if m.peek.id == "" || m.peek.id != m.selected {
		return m, nil
	}
	before := m.peek.scroll
	// The top may have moved below the current position when the terminal became wider.
	body := m.peekBody()
	top := max(len(m.peekRows(before+max(n, 0)+body))-body, 0)
	m.peek.scroll = min(max(min(before, top)+n, 0), top)
	if before > 0 && m.peek.scroll == 0 {
		cmd := m.startPeek()
		return m, cmd
	}
	return m, nil
}

// canAttach refuses sessions that cannot or must not be attached from here.
func (m Model) canAttach(s sessions.Info) error {
	switch {
	case s.State == screen.StateDead:
		return fmt.Errorf("%s %s", s.Key(), s.Wipe())
	case m.isSelf(s):
		return errors.New("this is the session Switchboard runs in; attaching to it would loop")
	}
	return nil
}
