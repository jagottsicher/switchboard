package tui

import (
	"os"
	"sync/atomic"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/jagottsicher/switchboard/internal/answer"
	"github.com/jagottsicher/switchboard/internal/config"
	"github.com/jagottsicher/switchboard/internal/guests"
	"github.com/jagottsicher/switchboard/internal/host"
	"github.com/jagottsicher/switchboard/internal/relay"
	"github.com/jagottsicher/switchboard/internal/restore"
	"github.com/jagottsicher/switchboard/internal/sessions"
	"github.com/jagottsicher/switchboard/internal/talk"
)

const (
	// refreshInterval is how often the list and the view of the selected session are updated.
	refreshInterval = 2 * time.Second
	// peekDelay is the pause after moving the selection before the new session is read, so
	// that scrolling through the list does not start a hardcopy for every row passed.
	peekDelay = 150 * time.Millisecond
)

// now is the clock, and tick sends a message later; swappable for tests.
var (
	now  = time.Now
	tick = tea.Tick
)

// ringBell rings the terminal bell. It is a single byte, written in one call, so it cannot end up
// inside a frame of the view. Swappable for tests.
var ringBell = func() { os.Stdout.WriteString("\a") }

type mode int

const (
	modeList mode = iota
	modeFilter
	modeSend
	modeAnswer
	modeStart
	modeStartCommand
	modeStartProxy
	modeAnswerText
	modeRestore
	modeRestart
	modeTeam       // choosing the team whose instructions to edit
	modeChat       // the chat input has the keys
	modeTeams      // the teams pane has the keys, see teams.go
	modeTeamName   // typing the name of a new team, or a new name for the one in the teams pane
	modeTeamDelete // confirming that the team in the teams pane is deleted
)

// answerState is a dialog being answered: the choice the user pressed, and the dialog as read
// from the screen right after the key press.
type answerState struct {
	target sessions.Info
	n      int
	// seq counts the dialog reads, so that an older read that arrives late is dropped.
	seq    int
	dialog answer.Dialog
	ready  bool // false while the read of the dialog still runs
}

// peekState is what the lower part of the overview shows of the selected session.
type peekState struct {
	id    string // key of the session the view shows
	lines []string
	// colored is the visible screen of the session with its colors, shown while the view is not
	// scrolled back; nil when it could not be read.
	colored []string
	err     error
	seq     int // number of the latest peek request; older answers are dropped
	// pending is true while the read with number seq runs. Reads with older numbers are ignored,
	// so a slow read of another session never holds up the selected one.
	pending bool
	// scroll is how many rows, after wrapping, the view of the session is scrolled up. While it
	// is above 0, the view keeps the screen it shows instead of following the session live.
	scroll int
}

// reset empties the view and drops the answers of the reads still running.
func (p *peekState) reset() { *p = peekState{seq: p.seq + 1} }

// startState is the start of a new agent or shell, and what it starts from.
type startState struct {
	host    string // host to start a new agent or shell on
	shell   bool   // n starts an agent, N a plain shell
	command string // command for new agents; empty means the host's default
	proxy   string // base URL of proxied agents; empty means config.DefaultProxy
	// codexProxy is that of Codex, empty if it follows from proxy, and tokenHeader the header in which
	// the proxy wants its token, empty for headroom.
	codexProxy, tokenHeader string
	line                    string // the command line while its proxy is edited
	note                    string // result of editing the proxy, shown instead of the key hints until the next key
	// profiles are the commands offered after the directory; see profiles.
	profiles    []config.Profile
	profile     int      // the profile shown
	chosen      string   // the line of the profile chosen last, on whatever host
	dirValue    string   // the directory typed in the first step
	dir         string   // working directory of the overview, the first suggestion on this machine
	completions []string // directories offered by the last tab that did not complete further
	// options are what the hosts can start, as far as they have answered, and in is where the next
	// session runs, or "" for where the host puts it.
	options map[string]host.StartOptions
	in      string
	// last is where the last session of each host was started.
	last map[string]string
	// resume is whether the commands offered go on with an earlier conversation.
	resume bool
}

// Model is the Bubble Tea model of the overview.
type Model struct {
	all      []sessions.Info // as collected, sorted
	visible  []sessions.Info // after the agents-only switch and the filter
	selected string          // key (HOST:ID) of the selected session
	// selectedByUser is false while selected is only where the list put the cursor (on startup,
	// or after the previously selected session disappeared), as opposed to a session the user
	// actually moved to. n and N use it to tell a deliberate host for the new session from one
	// that just happens to be at the top of the list right now, for instance every local session
	// gone after a restart, with only restored remote ones left (see Restoring After a Restart).
	selectedByUser bool
	cursor         int
	offset         int // first visible row of the list
	agentsOnly     bool
	filter         string

	mode       mode
	input      textinput.Model
	sendTarget sessions.Info
	// unsentKey and unsentText keep text that could not be sent because a dialog was open, to
	// offer it again on the next s for that session.
	unsentKey, unsentText string

	answering answerState // the dialog being answered
	peek      peekState   // the screen of the selected session in the lower part
	colors    bool        // read screens with their colors
	// groupByHost sorts the list by host before recency, as switchboard did before 0.12.1; the
	// config setting overview.group_by_host.
	groupByHost bool
	// showHistory makes the lower part show the history of the session instead of its screen.
	showHistory bool
	// showMessages makes it show the messages the session sent and received instead.
	showMessages bool
	talkPaused   bool // messages between agents are paused

	hosts      []string                   // names of the hosts; "" is this machine
	byHost     map[string][]sessions.Info // sessions as collected per host
	hostErr    map[string]error           // hosts that could not be listed
	refreshing map[string]bool            // hosts whose list is being read
	loaded     bool                       // this machine has been listed once
	listErr    error                      // listing this machine failed
	status     string
	statusErr  bool

	self          string // $STY of the screen session the TUI itself runs in
	width, height int

	notify config.Notify   // when to ring the bell
	listed map[string]bool // hosts that have been listed once
	// hostUser is the user switchboard runs as on each host, as far as the host reports it. A
	// remote user that differs from the one of this machine is shown as user@host.
	hostUser map[string]string

	start      startState // starting a new agent or shell, see n and N
	pendingKey string     // session to select once it appears in the list

	// relay carries messages between the agents of different hosts while the overview runs.
	relay      *relay.Relay
	relayBusy  *atomic.Bool
	relayStore *talk.Store
	// teams is reloaded on every poll, so that switchboard team add and remove show up in the
	// overview's lanes and sorting without a restart. nil for a guest's overview.
	teams *talk.Teams
	// editTeams are the teams of the selected session while i asks for one, editTeam the chosen.
	editTeams []string
	editTeam  int
	// teamsErr is why teams could not be read. teamsSeq counts the edits of the teams made here,
	// so that teams read before an edit are not shown after it.
	teamsErr  error
	teamsSeq  int
	teamsPane teamsPane

	reg   registry // the hosts this overview reaches
	guest *Guest   // set in the overview of a guest of the SSH server
	chat  chatPane // the chat between people, see chat.go
	// overlap holds, by session key, the agents in other working trees of the same repository
	// that changed some of the same files; see findOverlaps.
	overlap map[string][]gitOverlap
	// relayOnlyHosts are the hosts only the relay uses; they are closed with the overview.
	relayOnlyHosts []host.Host
	// guestAccess is what the guest may do with each listed session, see sessionsMsg.access.
	guestAccess map[string]guests.Access
	online      []guests.Presence // guests connected to this machine, in the owner's overview
	// restorable holds per host the sessions that ran before it restarted, see restore.go.
	restorable map[string][]restore.Entry
	restoring  bool // a restore runs; R waits for it
	restart    restartState
	// invitations is how many invitations to teams of other hosts wait for an answer.
	invitations int
}

// New returns the initial model for this machine and the given other hosts. self is the ID of
// the screen session switchboard runs in, or empty.
func New(self string, hosts ...string) Model {
	in := textinput.New()
	in.Prompt = ""
	in.CharLimit = 0
	return Model{
		self: self, input: in, width: 80, height: 24,
		hosts:      append([]string{""}, hosts...),
		reg:        newRegistry(self, hosts),
		colors:     true,
		byHost:     map[string][]sessions.Info{},
		hostErr:    map[string]error{},
		refreshing: map[string]bool{},
		listed:     map[string]bool{},
		restorable: map[string][]restore.Entry{},
		hostUser:   map[string]string{},
		chat:       chatPane{input: newChatInput()},
	}
}

func (m Model) Init() tea.Cmd {
	cmds := []tea.Cmd{tickCmd(), m.onlineCmd()}
	for _, h := range m.hosts {
		m.refreshing[h] = true
		cmds = append(cmds, m.refreshCmd(h))
	}
	return tea.Batch(cmds...)
}

// current returns the selected session.
func (m Model) current() (sessions.Info, bool) {
	if m.cursor < 0 || m.cursor >= len(m.visible) {
		return sessions.Info{}, false
	}
	return m.visible[m.cursor], true
}

func (m *Model) setStatus(msg string, isErr bool) {
	m.status, m.statusErr = msg, isErr
}
