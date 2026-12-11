package tui

import (
	"path/filepath"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jagottsicher/switchboard/internal/answer"
	"github.com/jagottsicher/switchboard/internal/history"
	"github.com/jagottsicher/switchboard/internal/host"
	"github.com/jagottsicher/switchboard/internal/pathfind"
	"github.com/jagottsicher/switchboard/internal/sessions"
	"github.com/jagottsicher/switchboard/internal/state"
)

func tickCmd() tea.Cmd {
	return tea.Tick(refreshInterval, func(time.Time) tea.Msg { return tickMsg{} })
}

// peekCmd reads what the lower part of the overview shows for s: its screen, or its history.
func (m Model) peekCmd(s sessions.Info, seq int, showHistory bool) tea.Cmd {
	reg, hostName, id, key, window := m.reg, s.Host, s.ID, s.Key(), s.Window()
	if showHistory {
		return func() tea.Msg {
			events, err := onHost(reg, hostName, func(h host.Host) ([]state.Event, error) { return h.History(id) })
			lines := history.Lines(history.Build(events), now())
			if err == nil && len(lines) == 0 {
				lines = []string{"No history: this session has not reported through hooks or notify."}
			}
			return peekMsg{id: key, seq: seq, lines: lines, err: err}
		}
	}
	colors := m.colors
	return func() tea.Msg {
		lines, err := onHost(reg, hostName, func(h host.Host) ([]string, error) { return h.Hardcopy(id, window, true) })
		msg := peekMsg{id: key, seq: seq, lines: lines, err: err}
		if colors && err == nil {
			snap := func(h host.Host) ([]string, error) { return h.Snapshot(id, window) }
			if colored, cerr := onHost(reg, hostName, snap); cerr == nil {
				msg.colored = colored
			}
		}
		return msg
	}
}

func (m Model) sendCmd(s sessions.Info, text string) tea.Cmd {
	reg, hostName, id, key, window := m.reg, s.Host, s.ID, s.Key(), s.Window()
	// A guest's text must never trigger an upload: it would let the guest read local files on
	// the owner's machine by naming them in a message. Only the owner's own sends are scanned.
	owner := m.guest == nil
	return func() tea.Msg {
		var notes []string
		if owner {
			type uploaded struct {
				text  string
				notes []string
			}
			up, err := onHost(reg, hostName, func(h host.Host) (uploaded, error) {
				t, n, uerr := host.UploadPaths(h, id, window, text)
				return uploaded{t, n}, uerr
			})
			if err != nil {
				return sentMsg{id: key, text: text, notes: up.notes, err: err}
			}
			text, notes = up.text, up.notes
		}
		// SendPrompt types text and Enter, unless the agent shows a dialog.
		err := doOnHost(reg, hostName, func(h host.Host) error { return host.SendPrompt(h, id, window, text) })
		return sentMsg{id: key, text: text, notes: notes, err: err}
	}
}

// pasteUploadCmd returns a command that uploads the first local file pasted text names to the
// currently selected session's working directory, or nil if nothing could even apply: no session
// selected, or a local session (its own path is already valid there, nothing to upload). The
// caller excludes guests, for the reason given at sendCmd.
//
// Scanning text for a path and reading the file both happen inside the returned command, not
// here: growWindowsPath can run wslpath once per word of an unquoted Windows path, and reading a
// large file takes time, so neither belongs on Update's own call stack. When text names nothing
// that exists, the command reports noUploadMsg, which does nothing — the same as today's silent
// drop of a paste updateList does not recognise.
func (m Model) pasteUploadCmd(text string) tea.Cmd {
	s, ok := m.current()
	if !ok || s.Host == "" {
		return nil
	}
	reg, hostName, id, key, window := m.reg, s.Host, s.ID, s.Key(), s.Window()
	return func() tea.Msg {
		found := pathfind.Scan(text)
		if len(found) == 0 {
			return noUploadMsg{}
		}
		name := filepath.Base(found[0].Resolved)
		data, err := host.ReadUploadCandidate(found[0].Resolved)
		if err != nil {
			return putFiledMsg{id: key, name: name, err: err}
		}
		path, err := onHost(reg, hostName, func(h host.Host) (string, error) { return h.PutFile(id, window, name, data) })
		return putFiledMsg{id: key, name: name, path: path, err: err}
	}
}

func (m Model) readDialogCmd(s sessions.Info, n, seq int) tea.Cmd {
	reg, hostName, id, key, window := m.reg, s.Host, s.ID, s.Key(), s.Window()
	return func() tea.Msg {
		d, err := onHost(reg, hostName, func(h host.Host) (answer.Dialog, error) { return h.ReadDialog(id, window) })
		return dialogMsg{id: key, n: n, seq: seq, d: d, err: err}
	}
}

func (m Model) answerCmd(s sessions.Info, n int, label, fingerprint string) tea.Cmd {
	reg, hostName, id, key, window := m.reg, s.Host, s.ID, s.Key(), s.Window()
	return func() tea.Msg {
		err := doOnHost(reg, hostName, func(h host.Host) error { return h.SendChoice(id, window, n, label, fingerprint) })
		return answeredMsg{id: key, n: n, label: label, err: err}
	}
}

func (m Model) answerTextCmd(s sessions.Info, n int, label, fingerprint, text string) tea.Cmd {
	reg, hostName, id, key, window := m.reg, s.Host, s.ID, s.Key(), s.Window()
	return func() tea.Msg {
		err := doOnHost(reg, hostName, func(h host.Host) error { return h.SendText(id, window, n, label, fingerprint, text) })
		return answeredMsg{id: key, n: n, label: label, text: text, err: err}
	}
}
