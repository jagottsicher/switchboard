package tui

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jagottsicher/switchboard/internal/guests"
	"github.com/jagottsicher/switchboard/internal/relay"
	"github.com/jagottsicher/switchboard/internal/state"
	"github.com/jagottsicher/switchboard/internal/talk"
)

// runRelay runs one cycle of the relay, unless another relay runs on this machine. Swappable for
// tests.
var runRelay = func(r *relay.Relay, store *talk.Store) {
	unlock, ok := store.TryRelayLock()
	if !ok {
		return
	}
	defer unlock()
	r.Cycle()
}

// relayCmd relays messages between hosts in the background, one cycle at a time.
func (m Model) relayCmd() tea.Cmd {
	if m.relay == nil || !m.relayBusy.CompareAndSwap(false, true) {
		return nil
	}
	r, store, busy := m.relay, m.relayStore, m.relayBusy
	return func() tea.Msg {
		defer busy.Store(false)
		runRelay(r, store)
		return nil
	}
}

// onlineGuests returns the guests connected to this machine's SSH server. Swappable for tests.
var onlineGuests = func() []guests.Presence {
	dir, err := state.DefaultDir()
	if err != nil {
		return nil
	}
	return guests.Online(dir)
}

// onlineMsg carries the guests connected to this machine, whether talking between agents is
// paused, and the current teams, for the overview's lanes and team-aware sorting.
type onlineMsg struct {
	guests []guests.Presence
	paused bool
	teams  *talk.Teams
	// teamsErr is why the teams could not be read, and teamsSeq the state of Model.teamsSeq when
	// reading them began.
	teamsErr error
	teamsSeq int
	// invitations is how many invitations of other hosts wait for an answer.
	invitations int
}

// openInvitations counts the invitations that wait for the user. Swappable for tests.
var openInvitations = func() int {
	list, _ := talk.ReceivedInvitations()
	n := 0
	for _, r := range list {
		if r.Open() {
			n++
		}
	}
	return n
}

// reviewInvitations returns the command that shows the invitations and asks for the decisions. It
// is a program of its own, because an invitation holds a text that may be longer than the screen.
// Swappable for tests.
var reviewInvitations = func() *exec.Cmd {
	exe, err := os.Executable()
	if err != nil {
		return &exec.Cmd{Path: "switchboard", Err: err}
	}
	return exec.Command(exe, "team", "review")
}

type reviewedMsg struct{ err error }

// talkPaused reports whether messages between agents are paused. Swappable for tests.
var talkPaused = func() bool {
	dir, err := state.DefaultDir()
	if err != nil {
		return false
	}
	s, err := talk.Open(dir)
	return err == nil && s.Paused()
}

// loadOverviewTeams reads teams.toml for the overview's lanes and team-aware sorting. Swappable
// for tests. A missing file yields no teams.
var loadOverviewTeams = talk.CurrentTeams

// talkLines returns the messages of a session for the lower part of the overview. Swappable for
// tests.
var talkLines = func(hostName, id string) ([]string, error) {
	if hostName != "" {
		return []string{"Messages between agents stay within one machine so far; open the overview on " +
			hostName + " to see them."}, nil
	}
	dir, err := state.DefaultDir()
	if err != nil {
		return nil, err
	}
	s, err := talk.Open(dir)
	if err != nil {
		return nil, err
	}
	entries, err := s.Log(500, id)
	if err != nil {
		return nil, err
	}
	return formatTalk(entries), nil
}

// formatTalk turns the talk log into lines for the overview.
func formatTalk(entries []talk.LogEntry) []string {
	var out []string
	for _, e := range entries {
		at := e.Time.Local().Format("15:04:05") + "  "
		switch e.Event {
		case "message", "queued":
			line := fmt.Sprintf("%s%s → %s: %s", at, e.From.Label(), e.To.Label(), strings.ReplaceAll(e.Detail, "\n", " "))
			if e.Event == "queued" {
				line += " (for the relay)"
			}
			if e.Files == 1 {
				line += " (1 file)"
			} else if e.Files > 1 {
				line += fmt.Sprintf(" (%d files)", e.Files)
			}
			out = append(out, line)
		case "wake":
			out = append(out, fmt.Sprintf("%s%s was woken (%s)", at, e.To.Name, e.Detail))
		case "waiter":
			out = append(out, fmt.Sprintf("%s%s no longer waits for messages: %s", at, e.To.Name, e.Detail))
		case "read":
			out = append(out, fmt.Sprintf("%s%s read %s", at, e.To.Name, e.Detail))
		case "refused":
			out = append(out, fmt.Sprintf("%srefused %s → %s: %s", at, e.From.Label(), e.To.Label(), e.Detail))
		}
	}
	if len(out) == 0 {
		out = []string{"No messages: this session has not sent or received any. See switchboard team --help."}
	}
	return out
}

// onlineCmd reads who is connected to this machine's SSH server, for the owner's overview. A
// guest never gets teams either: see buildLanes and groupByTeam.
func (m Model) onlineCmd() tea.Cmd {
	if m.guest != nil {
		return nil
	}
	seq := m.teamsSeq
	return func() tea.Msg {
		teams, err := loadOverviewTeams()
		return onlineMsg{guests: onlineGuests(), paused: talkPaused(), teams: teams, teamsErr: err, teamsSeq: seq,
			invitations: openInvitations()}
	}
}
