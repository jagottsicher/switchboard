// Package tui is the interactive overview of switchboard: a list of all screen sessions with
// the status of their agents, a live view of the selected session, sending text, answering
// dialogs, and attaching with screen -x.
package tui

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/jagottsicher/switchboard/internal/alert"
	"github.com/jagottsicher/switchboard/internal/answer"
	"github.com/jagottsicher/switchboard/internal/chat"
	"github.com/jagottsicher/switchboard/internal/config"
	"github.com/jagottsicher/switchboard/internal/guests"
	"github.com/jagottsicher/switchboard/internal/history"
	"github.com/jagottsicher/switchboard/internal/hook"
	"github.com/jagottsicher/switchboard/internal/host"
	"github.com/jagottsicher/switchboard/internal/relay"
	"github.com/jagottsicher/switchboard/internal/restore"
	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/sessions"
	"github.com/jagottsicher/switchboard/internal/state"
	"github.com/jagottsicher/switchboard/internal/talk"
)

// registry holds the hosts of an overview by name; "" is this machine.
type registry map[string]host.Host

// ownHosts are the hosts of the owner's overview. A guest's overview has a registry of its own
// with nothing but the guest's view of this machine.
var ownHosts = registry{"": host.NewLocal()}

func (r registry) lookup(name string) (host.Host, error) {
	if h, ok := r[name]; ok {
		return h, nil
	}
	return nil, fmt.Errorf("unknown host %q", name)
}

// Calls into the hosts. They are package variables so that tests can replace them; none of them
// runs inside Update.
var (
	collect = func(reg registry, hostName string) (sessions.Listing, error) {
		h, err := reg.lookup(hostName)
		if err != nil {
			return sessions.Listing{}, err
		}
		return h.List()
	}
	snapshot = func(reg registry, hostName, id string, window int) ([]string, error) {
		h, err := reg.lookup(hostName)
		if err != nil {
			return nil, err
		}
		return h.Snapshot(id, window)
	}
	hardcopy = func(reg registry, hostName, id string, window int) ([]string, error) {
		h, err := reg.lookup(hostName)
		if err != nil {
			return nil, err
		}
		return h.Hardcopy(id, window, true)
	}
	stuff = func(reg registry, hostName, id string, window int, text string, enter bool) error {
		h, err := reg.lookup(hostName)
		if err != nil {
			return err
		}
		return h.Stuff(id, window, text, enter)
	}
	// sendPrompt types text and Enter, unless the agent shows a dialog, see host.SendPrompt.
	sendPrompt = func(reg registry, hostName, id string, window int, text string) error {
		h, err := reg.lookup(hostName)
		if err != nil {
			return err
		}
		return host.SendPrompt(h, id, window, text)
	}
	readDialog = func(reg registry, hostName, id string, window int) (answer.Dialog, error) {
		h, err := reg.lookup(hostName)
		if err != nil {
			return answer.Dialog{}, err
		}
		return h.ReadDialog(id, window)
	}
	sendChoice = func(reg registry, hostName, id string, window, n int, label, fingerprint string) error {
		h, err := reg.lookup(hostName)
		if err != nil {
			return err
		}
		return h.SendChoice(id, window, n, label, fingerprint)
	}
	sendText = func(reg registry, hostName, id string, window, n int, label, fingerprint, text string) error {
		h, err := reg.lookup(hostName)
		if err != nil {
			return err
		}
		return h.SendText(id, window, n, label, fingerprint, text)
	}
	toggleMouse = func(reg registry, hostName, id string, window int) (bool, error) {
		h, err := reg.lookup(hostName)
		if err != nil {
			return false, err
		}
		return h.ToggleMouse(id, window)
	}
	historyOf = func(reg registry, hostName, id string) ([]state.Event, error) {
		h, err := reg.lookup(hostName)
		if err != nil {
			return nil, err
		}
		return h.History(id)
	}
	startAgent = func(reg registry, hostName, dir, command string, size host.Size) (screen.Session, error) {
		h, err := reg.lookup(hostName)
		if err != nil {
			return screen.Session{}, err
		}
		return h.Start(dir, command, size)
	}
	startShell = func(reg registry, hostName, dir string, size host.Size) (screen.Session, error) {
		h, err := reg.lookup(hostName)
		if err != nil {
			return screen.Session{}, err
		}
		return h.StartShell(dir, size)
	}
	completeDir = func(reg registry, hostName, prefix string) ([]string, error) {
		h, err := reg.lookup(hostName)
		if err != nil {
			return nil, err
		}
		return h.CompleteDir(prefix)
	}
	attachCmd = func(reg registry, hostName, id string) *exec.Cmd {
		h, err := reg.lookup(hostName)
		if err != nil {
			return &exec.Cmd{Path: "screen", Err: err}
		}
		return h.AttachCmd(id)
	}
)

const (
	// refreshInterval is how often the list and the view of the selected session are updated.
	refreshInterval = 2 * time.Second
	// peekDelay is the pause after moving the selection before the new session is read, so
	// that scrolling through the list does not start a hardcopy for every row passed.
	peekDelay = 150 * time.Millisecond
)

// now is the clock; swappable for tests.
var now = time.Now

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
	modeAnswerText
	modeRestore
	modeChat // the chat input has the keys
)

type (
	tickMsg     struct{}
	sessionsMsg struct {
		host      string
		user      string // the user switchboard runs as on the host, if it reports one
		infos     []sessions.Info
		warn, err error
		// access is what a guest may do with each session, read with the list so that drawing
		// the overview reads no files; nil for the owner.
		access map[string]guests.Access
	}
	peekStartMsg struct{ seq int }
	peekMsg      struct {
		id    string
		seq   int
		lines []string
		// colored is the visible screen with its colors, when it could be read.
		colored []string
		err     error
	}
	sentMsg struct {
		id   string
		text string
		err  error
	}
	mouseMsg struct {
		key string
		on  bool
		err error
		// claude marks a Claude Code agent that may switch mouse tracking on again.
		claude bool
	}
	startedMsg struct {
		host  string
		dir   string
		shell bool
		s     screen.Session
		err   error
	}
	completedMsg struct {
		prefix string // the input the directories complete
		dirs   []string
		err    error
	}
	attachedMsg struct {
		id  string
		err error
	}
	dialogMsg struct {
		id  string
		n   int
		seq int
		d   answer.Dialog
		err error
	}
	answeredMsg struct {
		id    string
		n     int
		label string
		text  string
		err   error
	}
)

// Model is the Bubble Tea model of the overview.
type Model struct {
	all        []sessions.Info // as collected, sorted
	visible    []sessions.Info // after the agents-only switch and the filter
	selected   string          // key (HOST:ID) of the selected session
	cursor     int
	offset     int // first visible row of the list
	agentsOnly bool
	filter     string

	mode       mode
	input      textinput.Model
	sendTarget sessions.Info
	// unsentKey and unsentText keep text that could not be sent because a dialog was open, to
	// offer it again on the next s for that session.
	unsentKey, unsentText string

	// Answering a dialog: the choice the user pressed, and the dialog as read from the screen
	// right after the key press. answerReady is false while that read is still running.
	answerTarget sessions.Info
	answerN      int
	// answerSeq counts the dialog reads, so that an older read that arrives late is dropped.
	answerSeq    int
	answerDialog answer.Dialog
	answerReady  bool

	peekID    string // key of the session the view shows
	peekLines []string
	// peekColored is the visible screen of the session with its colors, shown while the view is
	// not scrolled back; nil when it could not be read.
	peekColored []string
	colors      bool // read screens with their colors
	peekErr     error
	peekSeq     int // number of the latest peek request; older answers are dropped
	// peekPending is true while the read with number peekSeq runs. Reads with older numbers
	// are ignored, so a slow read of another session never holds up the selected one.
	peekPending bool
	// peekScroll is how many lines the view of the session is scrolled up. While it is above 0,
	// the view keeps the screen it shows instead of following the session live.
	peekScroll int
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

	startHost    string // host to start a new agent or shell on
	startShell   bool   // n starts an agent, N a plain shell
	startCommand string // command for new agents; empty means the host's default
	// startProfiles are the commands offered after the directory; see profiles.
	startProfiles []config.Profile
	startProfile  int      // the profile chosen last
	startDirValue string   // the directory typed in the first step
	startDir      string   // working directory of the overview, the first suggestion on this machine
	completions   []string // directories offered by the last tab that did not complete further
	pendingKey    string   // session to select once it appears in the list

	// relay carries messages between the agents of different hosts while the overview runs.
	relay      *relay.Relay
	relayBusy  *atomic.Bool
	relayStore *talk.Store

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
}

// Guest describes the overview of a guest of the SSH server. A guest sees only this machine, as
// Host shows it, and is offered only the keys the shares allow.
type Guest struct {
	// Name is the guest; Server is the name of this machine, for the title.
	Name, Server string
	// Host is the guest's view of this machine. It enforces the shares.
	Host *guests.Host
	// Report is called when the guest selects a session, and when the guest attaches to a
	// session or comes back from it. It must not block.
	Report func(session string, attached bool)
}

// NewGuest returns the overview for a guest of the SSH server.
func NewGuest(g Guest) Model {
	m := New("")
	m.reg = registry{"": g.Host}
	m.guest = &g
	return m
}

// access returns what the user of the overview may do with s: everything for the owner, what the
// shares allow for a guest.
func (m Model) access(s sessions.Info) guests.Access {
	if m.guest == nil {
		return guests.Attach
	}
	if a, ok := m.guestAccess[s.ID]; ok {
		return a
	}
	return m.guest.Host.Access(s.ID)
}

// allowed reports whether the user may do what need stands for with s, and otherwise puts the
// reason into the status line.
func (m *Model) allowed(s sessions.Info, need guests.Access) bool {
	got := m.access(s)
	if got >= need {
		return true
	}
	if m.guest != nil {
		// One short line in the audit log, only on a refused key: written right here, so that
		// it is complete when the overview ends.
		m.guest.Host.Denied(s.ID, need)
	}
	if got == guests.None {
		m.setStatus(s.Key()+" is no longer shared with you.", true)
	} else {
		m.setStatus(fmt.Sprintf("%s is shared with you to %s only.", s.Key(), got), true)
	}
	return false
}

// report tells the server of a guest's overview what the guest is doing.
func (m Model) report(attached bool) {
	if m.guest != nil && m.guest.Report != nil {
		m.guest.Report(m.selected, attached)
	}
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
		reg:        ownHosts,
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

// loadConfig is swappable for tests.
var loadConfig = config.Load

// Run starts the overview on the terminal with this machine and the configured hosts, and
// returns when the user quits.
func Run() error {
	ownHosts[""] = host.Local{Self: os.Getenv("STY"), ObserveInBackground: true}
	m, hosts := newFromConfig(os.Getenv("STY"))
	for _, h := range append(hosts, m.relayOnlyHosts...) {
		defer h.Close()
	}
	_, err := tea.NewProgram(m, tea.WithAltScreen()).Run()
	return err
}

// ownerChat offers the owner the chat of this machine as configured in cfg: under its name, or
// the login name if it has none, and with its retention. Without a state directory, there is no
// chat.
func (m *Model) ownerChat(cfg config.Chat) {
	if store, err := chat.Open(""); err == nil {
		store.SetRetention(cfg.Keep, cfg.KeepFor())
		m.SetChat(store, chat.OwnerName(cfg.Name), chat.RoleOwner, "")
	}
}

// newFromConfig returns the model for this machine and the configured hosts and registers the
// hosts. A configuration that cannot be read leaves only this machine, with the error in the
// status line, so a typo in the file never keeps the overview from starting.
func newFromConfig(self string) (Model, []host.Host) {
	cfg, err := loadConfig()
	if err != nil {
		m := New(self)
		m.ownerChat(config.Chat{})
		m.setStatus(err.Error(), true)
		return m, nil
	}
	hosts := host.FromConfig(cfg)
	var names []string
	for _, h := range hosts {
		ownHosts[h.Name()] = h
		names = append(names, h.Name())
	}
	m := New(self, names...)
	m.ownerChat(cfg.Chat)
	m.notify = cfg.Notify
	m.startCommand = cfg.Start.Command
	m.startProfiles = cfg.Start.Profiles
	if wd, err := os.Getwd(); err == nil {
		m.startDir = wd
	}
	m.colors = cfg.Overview.ColorsOn()
	// Relay-only hosts take part in the relay but are not shown.
	relayOnly := host.RelayOnlyFromConfig(cfg)
	if cfg.Talk.RelayOn() && len(hosts)+len(relayOnly) > 0 {
		if dir, err := state.DefaultDir(); err == nil {
			if store, err := talk.Open(dir); err == nil {
				var named []relay.NamedHost
				for _, h := range append(append([]host.Host{}, hosts...), relayOnly...) {
					named = append(named, relay.NamedHost{Name: h.Name(), Host: h})
				}
				m.relayOnlyHosts = relayOnly
				m.relay = relay.New(relay.Name(cfg.Talk.Name), relay.Local{Machine: ownHosts[""], Store: store}, named,
					func() (*talk.Teams, error) {
						p, err := talk.TeamsPath()
						if err != nil {
							return nil, err
						}
						return talk.LoadTeams(p)
					})
				m.relayStore = store
				m.relayBusy = &atomic.Bool{}
			}
		}
	}
	return m, hosts
}

func (m Model) Init() tea.Cmd {
	cmds := []tea.Cmd{tickCmd(), m.onlineCmd()}
	for _, h := range m.hosts {
		m.refreshing[h] = true
		cmds = append(cmds, m.refreshCmd(h))
	}
	return tea.Batch(cmds...)
}

// refreshAll starts reading the hosts whose list is not being read already.
func (m *Model) refreshAll() tea.Cmd {
	var cmds []tea.Cmd
	for _, h := range m.hosts {
		if !m.refreshing[h] {
			m.refreshing[h] = true
			cmds = append(cmds, m.refreshCmd(h))
		}
	}
	return tea.Batch(cmds...)
}

// merge rebuilds the list of all sessions from the lists of the hosts.
func (m *Model) merge() {
	m.all = m.all[:0:0]
	for _, h := range m.hosts {
		m.all = append(m.all, m.byHost[h]...)
	}
	sessions.Sort(m.all)
	m.overlap = findOverlaps(m.all, m.shortLabel)
}

// alerts reports whether an agent in the new list of a host started to wait or finished its turn
// since the old list, as far as n wants to hear about it. A finished turn only counts when the
// agent reported it, so that a screen that briefly looks idle does not ring.
func alerts(old, new []sessions.Info, n config.Notify) bool {
	before := map[string]state.Status{}
	for _, s := range old {
		before[s.Key()] = s.Status
	}
	for _, s := range new {
		prev, ok := before[s.Key()]
		if !ok || !s.IsAgent() {
			continue
		}
		if s.Status == state.StatusWaiting && prev != state.StatusWaiting && n.Alerts(config.AlertWaiting) {
			return true
		}
		reported := s.Agent != nil && alert.TurnEnded(s.Agent.Event)
		if s.Status == state.StatusIdle && (prev == state.StatusWorking || prev == state.StatusWaiting) && reported &&
			n.Alerts(config.AlertDone) {
			return true
		}
	}
	return false
}

// isSelf reports whether s is the session the overview runs in.
func (m Model) isSelf(s sessions.Info) bool {
	return m.self != "" && s.Host == "" && s.ID == m.self
}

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

// onlineMsg carries the guests connected to this machine and whether talking between agents is
// paused.
type onlineMsg struct {
	guests []guests.Presence
	paused bool
}

// talkPaused reports whether messages between agents are paused. Swappable for tests.
var talkPaused = func() bool {
	dir, err := state.DefaultDir()
	if err != nil {
		return false
	}
	s, err := talk.Open(dir)
	return err == nil && s.Paused()
}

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

// onlineCmd reads who is connected to this machine's SSH server, for the owner's overview.
func (m Model) onlineCmd() tea.Cmd {
	if m.guest != nil {
		return nil
	}
	return func() tea.Msg { return onlineMsg{guests: onlineGuests(), paused: talkPaused()} }
}

// execCmd runs a command for tea.Exec on the terminal of the overview, except for the streams the
// command has set itself: a guest's attach brings the guest's terminal along. started, if set,
// learns the process once it runs.
type execCmd struct {
	*exec.Cmd
	started func(*os.Process)
}

func (c execCmd) Run() error {
	if err := c.Start(); err != nil {
		return err
	}
	if c.started != nil {
		c.started(c.Process)
	}
	return c.Wait()
}

func (c execCmd) SetStdin(r io.Reader) {
	if c.Stdin == nil {
		c.Stdin = r
	}
}

func (c execCmd) SetStdout(w io.Writer) {
	if c.Stdout == nil {
		c.Stdout = w
	}
}

func (c execCmd) SetStderr(w io.Writer) {
	if c.Stderr == nil {
		c.Stderr = w
	}
}

func tickCmd() tea.Cmd {
	return tea.Tick(refreshInterval, func(time.Time) tea.Msg { return tickMsg{} })
}

func (m Model) refreshCmd(hostName string) tea.Cmd {
	reg := m.reg
	return func() tea.Msg {
		list, err := collect(reg, hostName)
		infos := list.Sessions
		msg := sessionsMsg{host: hostName, infos: infos, warn: list.Warn, err: err}
		if h, lookupErr := reg.lookup(hostName); lookupErr == nil {
			if g, ok := h.(*guests.Host); ok {
				msg.access = make(map[string]guests.Access, len(infos))
				for _, info := range infos {
					msg.access[info.ID] = g.Access(info.ID)
				}
			}
			if u, ok := h.(interface{ User() string }); ok {
				msg.user = u.User()
			}
		}
		return msg
	}
}

// peekCmd reads what the lower part of the overview shows for s: its screen, or its history.
func (m Model) peekCmd(s sessions.Info, seq int, showHistory bool) tea.Cmd {
	reg, hostName, id, key, window := m.reg, s.Host, s.ID, s.Key(), s.Window()
	if showHistory {
		return func() tea.Msg {
			events, err := historyOf(reg, hostName, id)
			lines := history.Lines(history.Build(events), now())
			if err == nil && len(lines) == 0 {
				lines = []string{"No history: this session has not reported through hooks or notify."}
			}
			return peekMsg{id: key, seq: seq, lines: lines, err: err}
		}
	}
	colors := m.colors
	return func() tea.Msg {
		lines, err := hardcopy(reg, hostName, id, window)
		msg := peekMsg{id: key, seq: seq, lines: lines, err: err}
		if colors && err == nil {
			if colored, cerr := snapshot(reg, hostName, id, window); cerr == nil {
				msg.colored = colored
			}
		}
		return msg
	}
}

func (m Model) sendCmd(s sessions.Info, text string) tea.Cmd {
	reg, hostName, id, key, window := m.reg, s.Host, s.ID, s.Key(), s.Window()
	return func() tea.Msg {
		return sentMsg{id: key, text: text, err: sendPrompt(reg, hostName, id, window, text)}
	}
}

func (m Model) readDialogCmd(s sessions.Info, n, seq int) tea.Cmd {
	reg, hostName, id, key, window := m.reg, s.Host, s.ID, s.Key(), s.Window()
	return func() tea.Msg {
		d, err := readDialog(reg, hostName, id, window)
		return dialogMsg{id: key, n: n, seq: seq, d: d, err: err}
	}
}

func (m Model) answerCmd(s sessions.Info, n int, label, fingerprint string) tea.Cmd {
	reg, hostName, id, key, window := m.reg, s.Host, s.ID, s.Key(), s.Window()
	return func() tea.Msg {
		return answeredMsg{id: key, n: n, label: label, err: sendChoice(reg, hostName, id, window, n, label, fingerprint)}
	}
}

func (m Model) answerTextCmd(s sessions.Info, n int, label, fingerprint, text string) tea.Cmd {
	reg, hostName, id, key, window := m.reg, s.Host, s.ID, s.Key(), s.Window()
	return func() tea.Msg {
		err := sendText(reg, hostName, id, window, n, label, fingerprint, text)
		return answeredMsg{id: key, n: n, label: label, text: text, err: err}
	}
}

// choices returns the choices of the dialog that s shows, if they could be read.
func choices(s sessions.Info) []string {
	if s.Status != state.StatusWaiting || s.Detected == nil {
		return nil
	}
	return s.Detected.Options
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

// mayRestoreMouse reports whether s runs Claude Code that may switch mouse tracking on again by
// itself: it was not started by switchboard, which gives it host.NoMouseEnv. Whether the
// variable comes from its settings is not known here.
func mayRestoreMouse(s sessions.Info) bool {
	claude := s.Detected != nil && s.Detected.IsClaudeCode()
	if a := s.Agent; a != nil {
		if strings.Contains(" "+a.Command, " "+host.NoMouseEnv+"=") {
			return false
		}
		claude = claude || strings.HasPrefix(a.Account, "claude:")
	}
	return claude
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
// still there.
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
	for i, s := range m.visible {
		if s.Key() == m.selected {
			m.cursor = i
			break
		}
	}
	m.cursor = max(m.cursor, 0)
	if s, ok := m.current(); ok {
		m.selected = s.Key()
	} else {
		m.selected = ""
	}
}

func searchText(s sessions.Info) string {
	t := s.Key() + " " + string(s.Status) + " " + s.Message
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
	m.peekSeq++
	m.peekPending = false
	m.peekID, m.peekLines, m.peekErr, m.peekColored = "", nil, nil, nil
	m.peekScroll = 0
	chatCmd := m.chatRoomChanged()
	if m.selected == "" {
		return chatCmd
	}
	seq := m.peekSeq
	return tea.Batch(tea.Tick(peekDelay, func(time.Time) tea.Msg { return peekStartMsg{seq: seq} }), chatCmd)
}

// startPeek reads the selected session now.
func (m *Model) startPeek() tea.Cmd {
	s, ok := m.current()
	if !ok || m.isSelf(s) {
		return nil
	}
	m.peekSeq++
	m.peekPending = true
	if m.showMessages {
		hostName, id, key, seq := s.Host, s.ID, s.Key(), m.peekSeq
		return func() tea.Msg {
			lines, err := talkLines(hostName, id)
			return peekMsg{id: key, seq: seq, lines: lines, err: err}
		}
	}
	return m.peekCmd(s, m.peekSeq, m.showHistory)
}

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
		m.online, m.talkPaused = msg.guests, msg.paused
		return m, nil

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
		if !m.peekPending && m.peekScroll == 0 {
			cmd := m.startPeek()
			return m, tea.Batch(cmd, bell)
		}
		return m, bell

	case peekStartMsg:
		if msg.seq != m.peekSeq {
			return m, nil
		}
		cmd := m.startPeek()
		return m, cmd

	case peekMsg:
		if msg.seq == m.peekSeq {
			m.peekPending = false
		}
		if msg.seq != m.peekSeq || msg.id != m.selected || m.peekScroll > 0 {
			return m, nil
		}
		m.peekID, m.peekLines, m.peekErr, m.peekColored = msg.id, msg.lines, msg.err, msg.colored
		return m, nil

	case sentMsg:
		if errors.Is(msg.err, host.ErrDialogOpen) {
			m.unsentKey, m.unsentText = msg.id, msg.text
			m.setStatus(fmt.Sprintf("Nothing sent: %s shows a dialog. Answer it with 1-9; s offers the text again.", msg.id), true)
			return m, m.startPeek()
		}
		if msg.err != nil {
			m.setStatus(fmt.Sprintf("Sending to %s failed: %v", msg.id, msg.err), true)
			return m, nil
		}
		m.setStatus("Sent to "+msg.id+".", false)
		cmd := tea.Batch(m.refreshAll(), m.startPeek())
		return m, cmd

	case dialogMsg:
		if m.mode != modeAnswer || m.answerReady || msg.id != m.answerTarget.Key() || msg.n != m.answerN ||
			msg.seq != m.answerSeq {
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
			m.answerDialog, m.answerReady = msg.d, true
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

	case restorableMsg:
		m.restorable[msg.host] = msg.entries
		return m, nil

	case restoredMsg:
		return m.restored(msg)

	case attachedMsg:
		if m.guest != nil {
			m.guest.Host.Detached(msg.id)
			m.report(false)
			if msg.err == nil && m.guest.Host.Access(msg.id) < guests.Attach {
				m.setStatus("Detached from "+msg.id+": attaching is no longer shared with you.", true)
				cmd := tea.Batch(m.refreshAll(), m.startPeek())
				return m, cmd
			}
		}
		if msg.err != nil {
			m.setStatus(fmt.Sprintf("Attaching to %s failed: %v", msg.id, msg.err), true)
		} else {
			m.setStatus("Back from "+msg.id+".", false)
		}
		cmd := tea.Batch(m.refreshAll(), m.startPeek())
		return m, cmd

	case tea.KeyMsg:
		// Over ssh, several keys typed quickly can arrive as one message. In the list, each
		// of them is a command of its own; once one opens an input, the rest is typed there.
		if m.mode == modeList && msg.Type == tea.KeyRunes && len(msg.Runes) > 1 && !msg.Paste {
			// A choice, and restoring, must be confirmed with a key of its own, so the rest of
			// the burst after a digit or R is dropped.
			var model tea.Model = m
			var cmds []tea.Cmd
			for _, r := range msg.Runes {
				var cmd tea.Cmd
				model, cmd = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
				cmds = append(cmds, cmd)
				if mode := model.(Model).mode; mode == modeAnswer || mode == modeRestore {
					break
				}
			}
			return model, tea.Batch(cmds...)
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
		case modeAnswerText:
			return m.updateAnswerText(msg)
		case modeRestore:
			return m.updateRestore(msg)
		case modeChat:
			return m.updateChat(msg)
		}
		return m.updateList(msg)
	}
	return m, nil
}

func (m Model) updateList(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	before := m.selected
	move := func(to int) (tea.Model, tea.Cmd) {
		if len(m.visible) == 0 {
			return m, nil
		}
		m.cursor = min(max(to, 0), len(m.visible)-1)
		m.selected = m.visible[m.cursor].Key()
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
		m.peekSeq++
		m.peekPending = false
		m.peekID, m.peekLines, m.peekErr, m.peekScroll, m.peekColored = "", nil, nil, 0, nil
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
		if m.peekScroll > 0 {
			return m.scrollPeek(-m.peekScroll)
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
			m.setStatus(s.Key()+" is dead; screen -wipe removes it.", true)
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
			m.setStatus(s.Key()+" is dead; screen -wipe removes it.", true)
			return m, nil
		}
		if !m.allowed(s, guests.Send) {
			return m, nil
		}
		reg, hostName, id, key, window := m.reg, s.Host, s.ID, s.Key(), s.Window()
		claude := mayRestoreMouse(s)
		return m, func() tea.Msg {
			on, err := toggleMouse(reg, hostName, id, window)
			if claude && hostName == "" {
				claude = !claudeSettingsNoMouse()
			}
			return mouseMsg{key: key, on: on, err: err, claude: claude}
		}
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
		m.startShell = msg.String() == "N"
		m.startHost = ""
		var cwd string
		if s, ok := m.current(); ok {
			m.startHost = s.Host
			if s.Agent != nil {
				cwd = s.Agent.Cwd
			}
		}
		// On this machine the dialog starts where the overview was started; on another host,
		// next to the selected agent, or in the home directory.
		dir := "~/"
		switch {
		case m.startHost == "" && m.startDir != "":
			dir = strings.TrimSuffix(homeShort(m.startDir), "/") + "/"
		case cwd != "":
			dir = strings.TrimSuffix(homeShort(filepath.Dir(cwd)), "/") + "/"
		}
		m.completions = nil
		m.mode = modeStart
		m.input.SetValue(dir)
		m.input.CursorEnd()
		m.setStatus("", false)
		cmd := m.input.Focus()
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
		key := s.Key()
		m.report(true)
		run := execCmd{Cmd: attachCmd(m.reg, s.Host, s.ID)}
		if m.guest != nil {
			run.started = m.guest.Host.Started
		}
		return m, tea.Exec(run, func(err error) tea.Msg {
			return attachedMsg{id: key, err: err}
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
	if m.peekID == "" || m.peekID != m.selected {
		return m, nil
	}
	before := m.peekScroll
	m.peekScroll = min(max(m.peekScroll+n, 0), max(len(m.peekLines)-m.peekBody(), 0))
	if before > 0 && m.peekScroll == 0 {
		cmd := m.startPeek()
		return m, cmd
	}
	return m, nil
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
	m.answerTarget, m.answerN = s, n
	m.answerDialog, m.answerReady = answer.Dialog{}, false
	m.answerSeq++
	m.setStatus("", false)
	return m, m.readDialogCmd(s, n, m.answerSeq)
}

func (m Model) updateAnswer(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	if key == "ctrl+c" {
		return m, tea.Quit
	}
	if !m.answerReady {
		// The dialog is still being read: only esc does something, and there is no label yet.
		if key == "esc" {
			m.mode = modeList
			m.setStatus("Nothing sent.", false)
		}
		return m, nil
	}
	m.mode = modeList
	label := m.answerDialog.Options[m.answerN-1]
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
	m.setStatus(fmt.Sprintf("Answering %s: %d. %s …", m.answerTarget.Key(), m.answerN, label), false)
	return m, m.answerCmd(m.answerTarget, m.answerN, label, m.answerDialog.Fingerprint)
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
		label := m.answerDialog.Options[m.answerN-1]
		m.setStatus(fmt.Sprintf("Answering %s: %d. %s, with %q …", m.answerTarget.Key(), m.answerN, label, text), false)
		return m, m.answerTextCmd(m.answerTarget, m.answerN, label, m.answerDialog.Fingerprint, text)
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

// canAttach refuses sessions that cannot or must not be attached from here.
func (m Model) canAttach(s sessions.Info) error {
	switch {
	case s.State == screen.StateDead:
		return fmt.Errorf("%s is dead; screen -wipe removes it", s.Key())
	case m.isSelf(s):
		return errors.New("this is the session switchboard runs in; attaching to it would loop")
	}
	return nil
}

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

// updateStart reads the directory for a new agent or shell. It starts on the host of the session
// that was selected when n or N was pressed. Tab completes the directory on that host. For an
// agent, enter leads to the command, see updateStartCommand.
func (m Model) updateStart(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	m.completions = nil
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.mode = modeList
		m.input.Blur()
		m.setStatus("Nothing started.", false)
		return m, nil
	case "tab":
		reg, hostName, prefix := m.reg, m.startHost, m.input.Value()
		return m, func() tea.Msg {
			dirs, err := completeDir(reg, hostName, prefix)
			return completedMsg{prefix: prefix, dirs: dirs, err: err}
		}
	case "enter":
		dir := strings.TrimSpace(m.input.Value())
		if dir == "" {
			m.mode = modeList
			m.input.Blur()
			m.setStatus("Nothing started: no directory given.", true)
			return m, nil
		}
		if !m.startShell {
			// An agent: choose or edit its command in a second step.
			profiles := m.profiles()
			m.startProfile = min(m.startProfile, len(profiles)-1)
			m.startDirValue = dir
			m.mode = modeStartCommand
			m.input.SetValue(profiles[m.startProfile].Line())
			m.input.CursorEnd()
			return m, nil
		}
		m.mode = modeList
		m.input.Blur()
		return m, m.startCmd(dir, "")
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

// profiles returns the commands that the overview offers for a new agent: the configured
// profiles, or the configured command, and for the default command also its --resume variant.
func (m Model) profiles() []config.Profile {
	if len(m.startProfiles) > 0 {
		return m.startProfiles
	}
	command := strings.TrimSpace(m.startCommand)
	if command == "" {
		command = host.DefaultStartCommand
	}
	out := []config.Profile{{Command: command}}
	if command == host.DefaultStartCommand {
		out = append(out, config.Profile{Command: command + " --resume"})
	}
	return out
}

// updateStartCommand reads the command line for a new agent. Up and down go through the
// profiles; the line can be edited, and NAME=value in front sets environment variables.
func (m Model) updateStartCommand(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	profiles := m.profiles()
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "esc":
		// Back to the directory.
		m.mode = modeStart
		m.input.SetValue(m.startDirValue)
		m.input.CursorEnd()
		return m, nil
	case "up", "down":
		step := 1
		if msg.String() == "up" {
			step = len(profiles) - 1
		}
		m.startProfile = (m.startProfile + step) % len(profiles)
		m.input.SetValue(profiles[m.startProfile].Line())
		m.input.CursorEnd()
		return m, nil
	case "enter":
		line := strings.TrimSpace(m.input.Value())
		m.mode = modeList
		m.input.Blur()
		if line == "" {
			m.setStatus("Nothing started: no command given.", true)
			return m, nil
		}
		return m, m.startCmd(m.startDirValue, host.AgentCommand(line))
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

// startCmd starts an agent with command, or a shell if the n or N dialog was for one, in dir on
// the host of the dialog.
func (m *Model) startCmd(dir, command string) tea.Cmd {
	what := "an agent"
	if m.startShell {
		what = "a session"
	}
	reg, hostName, shell := m.reg, m.startHost, m.startShell
	// The new window gets the size of this terminal, so that it fills it when attached and shows
	// in full in the overview right away.
	size := host.Size{Cols: m.width, Rows: m.height}
	m.setStatus("Starting "+what+" in "+dir+" …", false)
	return func() tea.Msg {
		var s screen.Session
		var err error
		if shell {
			s, err = startShell(reg, hostName, dir, size)
		} else {
			s, err = startAgent(reg, hostName, dir, command, size)
		}
		return startedMsg{host: hostName, dir: dir, shell: shell, s: s, err: err}
	}
}

// completed applies the directories that complete the input, as a shell does: the input grows to
// what all of them have in common, and if that adds nothing, they are listed after the input.
func (m Model) completed(msg completedMsg) Model {
	if m.mode != modeStart || m.input.Value() != msg.prefix || msg.err != nil || len(msg.dirs) == 0 {
		return m
	}
	common := msg.dirs[0]
	for _, d := range msg.dirs[1:] {
		common = commonPrefix(common, d)
	}
	if len(common) > len(msg.prefix) {
		m.input.SetValue(common)
		m.input.CursorEnd()
		return m
	}
	m.completions = msg.dirs
	return m
}

// commonPrefix returns the longest common prefix of a and b that ends on a whole character.
func commonPrefix(a, b string) string {
	n := 0
	for n < len(a) && n < len(b) && a[n] == b[n] {
		n++
	}
	for n > 0 && n < len(a) && !utf8.RuneStart(a[n]) {
		n--
	}
	return a[:n]
}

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
