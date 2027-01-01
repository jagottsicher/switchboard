package tui

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/jagottsicher/switchboard/internal/answer"
	"github.com/jagottsicher/switchboard/internal/config"
	"github.com/jagottsicher/switchboard/internal/guests"
	"github.com/jagottsicher/switchboard/internal/host"
	"github.com/jagottsicher/switchboard/internal/restore"
	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/sessions"
	"github.com/jagottsicher/switchboard/internal/state"
	"github.com/jagottsicher/switchboard/internal/talk"
)

func agent(id string, st state.Status, msg string) sessions.Info {
	return sessions.Info{
		Session: screen.Session{ID: id, State: screen.StateDetached},
		Agent:   &state.Record{Agent: true, Status: st, Message: msg, Window: "1"},
		Status:  st,
		Message: msg,
	}
}

func plain(id string) sessions.Info {
	return sessions.Info{Session: screen.Session{ID: id, State: screen.StateAttached}}
}

// fakes stands in for the hosts of the overview: each function answers for every host, which it
// gets by name, and sends are recorded. A function left nil fails the call.
type fakes struct {
	sent []string

	list        func(hostName string) (sessions.Listing, error)
	hardcopy    func(hostName, id string, window int) ([]string, error)
	snapshot    func(hostName, id string, window int) ([]string, error)
	stuff       func(hostName, id string, window int, text string, enter bool) error
	readDialog  func(hostName, id string, window int) (answer.Dialog, error)
	sendChoice  func(hostName, id string, window, n int, label, fingerprint string) error
	sendText    func(hostName, id string, window, n int, label, fingerprint, text string) error
	toggleMouse func(hostName, id string, window int) (bool, error)
	history     func(hostName, id string) ([]state.Event, error)
	start       func(hostName, dir, command string, size host.Size) (screen.Session, error)
	shell       func(hostName, dir string, size host.Size) (screen.Session, error)
	completeDir func(hostName, prefix string) ([]string, error)
	putFile     func(hostName, id string, window int, name string, data []byte) (string, error)
	attach      func(hostName, id string) *exec.Cmd
	markUsed    func(hostName, id string) error
	restorable  func(hostName string) ([]restore.Entry, error)
	restore     func(hostName string, size host.Size) ([]restore.Result, error)
	forget      func(hostName string) error
	restartPlan func(hostName string) ([]host.Restart, error)
	restart     func(hostName, id string, force bool) (host.Restart, error)
}

var errNotFaked = errors.New("not faked in this test")

// fakeHost is one host of the overview in the tests; it hands every call to its fakes. The
// embedded host.Host is nil, so that a call the tests do not expect panics.
type fakeHost struct {
	host.Host
	name string
	f    *fakes
}

func (h fakeHost) Name() string { return h.name }
func (h fakeHost) Close() error { return nil }
func (h fakeHost) List() (sessions.Listing, error) {
	if h.f.list == nil {
		return sessions.Listing{}, nil
	}
	return h.f.list(h.name)
}
func (h fakeHost) Hardcopy(id string, window int, _ bool) ([]string, error) {
	if h.f.hardcopy == nil {
		return nil, errNotFaked
	}
	return h.f.hardcopy(h.name, id, window)
}
func (h fakeHost) Snapshot(id string, window int) ([]string, error) {
	if h.f.snapshot == nil {
		return nil, errNotFaked
	}
	return h.f.snapshot(h.name, id, window)
}
func (h fakeHost) Stuff(id string, window int, text string, enter bool) error {
	if h.f.stuff == nil {
		return errNotFaked
	}
	return h.f.stuff(h.name, id, window, text, enter)
}
func (h fakeHost) ReadDialog(id string, window int) (answer.Dialog, error) {
	if h.f.readDialog == nil {
		return answer.Dialog{}, errNotFaked
	}
	return h.f.readDialog(h.name, id, window)
}
func (h fakeHost) SendChoice(id string, window, n int, label, fingerprint string) error {
	if h.f.sendChoice == nil {
		return errNotFaked
	}
	return h.f.sendChoice(h.name, id, window, n, label, fingerprint)
}
func (h fakeHost) SendText(id string, window, n int, label, fingerprint, text string) error {
	if h.f.sendText == nil {
		return errNotFaked
	}
	return h.f.sendText(h.name, id, window, n, label, fingerprint, text)
}
func (h fakeHost) ToggleMouse(id string, window int) (bool, error) {
	if h.f.toggleMouse == nil {
		return false, errNotFaked
	}
	return h.f.toggleMouse(h.name, id, window)
}
func (h fakeHost) History(id string) ([]state.Event, error) {
	if h.f.history == nil {
		return nil, errNotFaked
	}
	return h.f.history(h.name, id)
}
func (h fakeHost) Start(dir, command string, size host.Size) (screen.Session, error) {
	if h.f.start == nil {
		return screen.Session{}, errNotFaked
	}
	return h.f.start(h.name, dir, command, size)
}
func (h fakeHost) StartShell(dir string, size host.Size) (screen.Session, error) {
	if h.f.shell == nil {
		return screen.Session{}, errNotFaked
	}
	return h.f.shell(h.name, dir, size)
}
func (h fakeHost) CompleteDir(prefix string) ([]string, error) {
	if h.f.completeDir == nil {
		return nil, errNotFaked
	}
	return h.f.completeDir(h.name, prefix)
}
func (h fakeHost) PutFile(id string, window int, name string, data []byte) (string, error) {
	if h.f.putFile == nil {
		return "", errNotFaked
	}
	return h.f.putFile(h.name, id, window, name, data)
}
func (h fakeHost) AttachCmd(id string) *exec.Cmd {
	if h.f.attach == nil {
		return &exec.Cmd{Path: "screen", Err: errNotFaked}
	}
	return h.f.attach(h.name, id)
}
func (h fakeHost) MarkUsed(id string) error {
	if h.f.markUsed == nil {
		return errNotFaked
	}
	return h.f.markUsed(h.name, id)
}
func (h fakeHost) Restorable() ([]restore.Entry, error) {
	if h.f.restorable == nil {
		return nil, errNotFaked
	}
	return h.f.restorable(h.name)
}
func (h fakeHost) Restore(_ []string, size host.Size) ([]restore.Result, error) {
	if h.f.restore == nil {
		return nil, errNotFaked
	}
	return h.f.restore(h.name, size)
}
func (h fakeHost) RestartPlan([]string) ([]host.Restart, error) {
	if h.f.restartPlan == nil {
		return nil, errNotFaked
	}
	return h.f.restartPlan(h.name)
}

func (h fakeHost) Restart(id string, force bool) (host.Restart, error) {
	if h.f.restart == nil {
		return host.Restart{}, errNotFaked
	}
	return h.f.restart(h.name, id, force)
}

func (h fakeHost) Forget([]string) error {
	if h.f.forget == nil {
		return errNotFaked
	}
	return h.f.forget(h.name)
}

// setup makes every overview created in the test reach fake hosts, this machine and the hosts
// named to New, and returns the fakes that answer for them.
func setup(t *testing.T) *fakes {
	t.Helper()
	f := &fakes{}
	or, og, op := newRegistry, onlineGuests, talkPaused
	t.Cleanup(func() { newRegistry, onlineGuests, talkPaused = or, og, op })
	newRegistry = func(_ string, hosts []string) registry {
		reg := registry{}
		for _, name := range append([]string{""}, hosts...) {
			reg[name] = fakeHost{name: name, f: f}
		}
		return reg
	}
	places := map[string]string{}
	osp, osv := startPlaces, saveStartPlace
	t.Cleanup(func() { startPlaces, saveStartPlace = osp, osv })
	startPlaces = func() map[string]string { return maps.Clone(places) }
	saveStartPlace = func(hostName, in string) { places[hostName] = in }
	onlineGuests = func() []guests.Presence { return nil }
	talkPaused = func() bool { return false }
	f.snapshot = func(string, string, int) ([]string, error) { return nil, errors.New("no colors in tests") }
	f.hardcopy = func(hostName, id string, window int) ([]string, error) {
		return []string{"screen of " + id}, nil
	}
	f.stuff = func(hostName, id string, window int, text string, enter bool) error {
		f.sent = append(f.sent, id+":"+text)
		return nil
	}
	f.attach = func(hostName, id string) *exec.Cmd { return exec.Command("true") }
	return f
}

func update(t *testing.T, m Model, msg tea.Msg) (Model, tea.Cmd) {
	t.Helper()
	next, cmd := m.Update(msg)
	return next.(Model), cmd
}

func key(s string) tea.KeyMsg {
	switch s {
	case "enter":
		return tea.KeyMsg{Type: tea.KeyEnter}
	case "esc":
		return tea.KeyMsg{Type: tea.KeyEsc}
	case "down":
		return tea.KeyMsg{Type: tea.KeyDown}
	case "ctrl+c":
		return tea.KeyMsg{Type: tea.KeyCtrlC}
	case "tab":
		return tea.KeyMsg{Type: tea.KeyTab}
	}
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
}

func typeText(t *testing.T, m Model, text string) Model {
	t.Helper()
	for _, r := range text {
		m, _ = update(t, m, key(string(r)))
	}
	return m
}

func loaded(t *testing.T, self string, infos ...sessions.Info) Model {
	t.Helper()
	m, _ := update(t, New(self), tea.WindowSizeMsg{Width: 100, Height: 20})
	m, _ = update(t, m, sessionsMsg{infos: infos})
	return m
}

func isQuit(cmd tea.Cmd) bool {
	if cmd == nil {
		return false
	}
	_, ok := cmd().(tea.QuitMsg)
	return ok
}

func TestSelectionFollowsSessionAcrossRefresh(t *testing.T) {
	setup(t)
	m := loaded(t, "", agent("1.a", state.StatusWorking, ""), agent("2.b", state.StatusIdle, ""))
	m, _ = update(t, m, key("down"))
	if m.selected != "2.b" {
		t.Fatalf("selected = %q", m.selected)
	}
	// 2.b now waits and moves to the top; the selection stays on it.
	m, _ = update(t, m, sessionsMsg{infos: []sessions.Info{
		agent("2.b", state.StatusWaiting, "Permission requested: Bash"), agent("1.a", state.StatusWorking, ""),
	}})
	if m.selected != "2.b" || m.cursor != 0 {
		t.Errorf("selected = %q, cursor = %d", m.selected, m.cursor)
	}
}

func TestStalePeekIsDropped(t *testing.T) {
	setup(t)
	m := loaded(t, "", agent("1.a", state.StatusIdle, ""), agent("2.b", state.StatusIdle, ""))
	m, _ = update(t, m, peekStartMsg{seq: m.peek.seq})
	oldSeq := m.peek.seq
	m, _ = update(t, m, key("down"))
	// The answer for 1.a arrives after the selection moved to 2.b.
	m, _ = update(t, m, peekMsg{id: "1.a", seq: oldSeq, lines: []string{"old screen"}})
	if m.peek.id != "" || m.peek.lines != nil {
		t.Errorf("stale peek shown: %q %v", m.peek.id, m.peek.lines)
	}
	if strings.Contains(m.View(), "old screen") {
		t.Error("view shows the previous session's screen")
	}
	m, _ = update(t, m, peekMsg{id: "2.b", seq: m.peek.seq, lines: []string{"new screen"}})
	if !strings.Contains(m.View(), "new screen") {
		t.Error("view does not show the current peek")
	}
}

// A slow read of a session that is no longer selected must not stop the live view of the
// selected session.
func TestSlowOldPeekDoesNotFreezeTheView(t *testing.T) {
	setup(t)
	infos := []sessions.Info{agent("1.a", state.StatusIdle, ""), agent("2.b", state.StatusIdle, "")}
	m := loaded(t, "", infos...)
	m, _ = update(t, m, peekStartMsg{seq: m.peek.seq}) // the read of 1.a never comes back
	m, _ = update(t, m, key("down"))
	m, _ = update(t, m, peekStartMsg{seq: m.peek.seq})
	m, _ = update(t, m, peekMsg{id: "2.b", seq: m.peek.seq, lines: []string{"first"}})
	seq := m.peek.seq
	m, cmd := update(t, m, sessionsMsg{infos: infos})
	if cmd == nil || m.peek.seq == seq {
		t.Fatal("the refresh started no new read of the selected session")
	}
	// While that read runs, the next refresh starts no second one.
	seq = m.peek.seq
	m, _ = update(t, m, sessionsMsg{infos: infos})
	if m.peek.seq != seq {
		t.Error("a second read started while one was running")
	}
}

func TestPeekReadsTheAgentWindow(t *testing.T) {
	f := setup(t)
	var gotWindow = -1
	f.hardcopy = func(hostName, id string, window int) ([]string, error) {
		gotWindow = window
		return nil, nil
	}
	m := loaded(t, "", agent("1.a", state.StatusIdle, ""))
	cmd := m.startPeek()
	cmd()
	if gotWindow != 1 {
		t.Errorf("hardcopy window = %d, want 1", gotWindow)
	}
}

func TestFilterModeCapturesKeys(t *testing.T) {
	setup(t)
	m := loaded(t, "", agent("1.api", state.StatusIdle, ""), agent("2.web", state.StatusIdle, ""), plain("3.qa"))
	m, _ = update(t, m, key("/"))
	if m.mode != modeFilter {
		t.Fatal("not in filter mode")
	}
	// q and a are text here, not quit and the agents switch.
	m = typeText(t, m, "qa")
	if m.agentsOnly || m.mode != modeFilter {
		t.Fatalf("keys leaked into the list: agentsOnly=%v mode=%v", m.agentsOnly, m.mode)
	}
	if len(m.visible) != 1 || m.visible[0].ID != "3.qa" {
		t.Errorf("visible = %v", m.visible)
	}
	m, _ = update(t, m, key("enter"))
	if m.mode != modeList || m.filter != "qa" {
		t.Errorf("after enter: mode=%v filter=%q", m.mode, m.filter)
	}
	m, _ = update(t, m, key("esc"))
	if m.filter != "" || len(m.visible) != 3 {
		t.Errorf("esc did not clear the filter: %q %d", m.filter, len(m.visible))
	}
}

func TestAgentsOnly(t *testing.T) {
	setup(t)
	m := loaded(t, "", plain("1.shell"), agent("2.a", state.StatusIdle, ""))
	m, _ = update(t, m, key("a"))
	if len(m.visible) != 1 || m.selected != "2.a" {
		t.Errorf("visible = %v, selected = %q", m.visible, m.selected)
	}
}

func TestSendKeepsTargetAndCapturesKeys(t *testing.T) {
	f := setup(t)
	m := loaded(t, "", agent("1.a", state.StatusWaiting, ""), agent("2.b", state.StatusIdle, ""))
	m, _ = update(t, m, key("s"))
	if m.mode != modeSend {
		t.Fatal("not in send mode")
	}
	m = typeText(t, m, "yes q")
	// A refresh re-sorts the list while typing; the text still goes to 1.a.
	m, _ = update(t, m, sessionsMsg{infos: []sessions.Info{
		agent("2.b", state.StatusWaiting, ""), agent("1.a", state.StatusWorking, ""),
	}})
	m, cmd := update(t, m, key("enter"))
	if m.mode != modeList || cmd == nil {
		t.Fatal("enter did not send")
	}
	msg := cmd()
	if len(f.sent) != 1 || f.sent[0] != "1.a:yes q" {
		t.Errorf("sent = %v", f.sent)
	}
	m, _ = update(t, m, msg)
	if !strings.Contains(m.status, "Sent to 1.a") {
		t.Errorf("status = %q", m.status)
	}
}

func TestSendEscSendsNothing(t *testing.T) {
	f := setup(t)
	m := loaded(t, "", agent("1.a", state.StatusWaiting, ""))
	m, _ = update(t, m, key("s"))
	m = typeText(t, m, "no")
	m, cmd := update(t, m, key("esc"))
	if cmd != nil || m.mode != modeList || len(f.sent) != 0 {
		t.Errorf("esc: cmd=%v mode=%v sent=%v", cmd, m.mode, f.sent)
	}
}

func TestSendError(t *testing.T) {
	setup(t)
	m := loaded(t, "", agent("1.a", state.StatusIdle, ""))
	m, _ = update(t, m, sentMsg{id: "1.a", err: errors.New("boom")})
	if !m.statusErr || !strings.Contains(m.status, "boom") {
		t.Errorf("status = %q", m.status)
	}
}

func TestSendRefusedByAnOpenDialog(t *testing.T) {
	f := setup(t)
	f.stuff = func(string, string, int, string, bool) error { return host.ErrDialogOpen }
	m := loaded(t, "", agent("1.a", state.StatusWorking, ""))
	m, _ = update(t, m, key("s"))
	m = typeText(t, m, "1 then more")
	m, cmd := update(t, m, key("enter"))
	msg := cmd().(sentMsg)
	if !errors.Is(msg.err, host.ErrDialogOpen) || len(f.sent) != 0 {
		t.Fatalf("err %v, sent %v", msg.err, f.sent)
	}
	m, _ = update(t, m, msg)
	if !m.statusErr || !strings.Contains(m.status, "shows a dialog") {
		t.Errorf("status = %q", m.status)
	}
	// The text is offered again, once.
	m, _ = update(t, m, key("s"))
	if got := m.input.Value(); got != "1 then more" {
		t.Errorf("input = %q, want the text that was not sent", got)
	}
	m, _ = update(t, m, key("esc"))
	m, _ = update(t, m, key("s"))
	if got := m.input.Value(); got != "" {
		t.Errorf("input = %q the second time", got)
	}
}

func TestAttachRefusesOwnAndDeadSessions(t *testing.T) {
	setup(t)
	dead := plain("2.dead")
	dead.State = screen.StateDead
	m := loaded(t, "1.self", plain("1.self"), dead, plain("3.ok"))
	for _, id := range []string{"1.self", "2.dead"} {
		for m.selected != id {
			m, _ = update(t, m, key("down"))
		}
		var cmd tea.Cmd
		m, cmd = update(t, m, key("enter"))
		if cmd != nil || !m.statusErr {
			t.Errorf("attach to %s was not refused: status %q", id, m.status)
		}
	}
	m, _ = update(t, m, key("down"))
	if _, cmd := update(t, m, key("enter")); cmd == nil {
		t.Error("attach to 3.ok was refused")
	}
	m, _ = update(t, m, key("g"))
	if cmd := m.startPeek(); cmd != nil {
		t.Error("the overview reads its own screen")
	}
	if !strings.Contains(m.View(), "1.self (here)") {
		t.Error("own session is not marked")
	}
}

func TestQuitOnlyInListMode(t *testing.T) {
	setup(t)
	m := loaded(t, "", agent("1.a", state.StatusIdle, ""))
	if _, cmd := update(t, m, key("q")); !isQuit(cmd) {
		t.Error("q does not quit in the list")
	}
	m, _ = update(t, m, key("s"))
	if _, cmd := update(t, m, key("q")); isQuit(cmd) {
		t.Error("q quits while typing")
	}
}

func TestViewFitsTheTerminal(t *testing.T) {
	setup(t)
	infos := []sessions.Info{agent("1.waiting-agent", state.StatusWaiting, strings.Repeat("long message ", 20))}
	for i := 0; i < 30; i++ {
		infos = append(infos, plain("1000"+string(rune('a'+i%26))+".shell"))
	}
	m := loaded(t, "", infos...)
	m, _ = update(t, m, peekMsg{id: m.selected, seq: m.peek.seq, lines: []string{strings.Repeat("界", 80), "\x1b[31mred"}})
	for _, size := range [][2]int{{100, 20}, {40, 10}, {20, 5}} {
		m, _ = update(t, m, tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		lines := strings.Split(strings.TrimSuffix(m.View(), "\n"), "\n")
		if len(lines) != size[1] {
			t.Errorf("%dx%d: %d lines, want the full height", size[0], size[1], len(lines))
		}
		for _, l := range lines {
			if w := ansi.StringWidth(l); w > size[0] {
				t.Errorf("%dx%d: line is %d wide: %q", size[0], size[1], w, l)
			}
		}
	}
	m, _ = update(t, m, tea.WindowSizeMsg{Width: 100, Height: 20})
	v := m.View()
	if !strings.Contains(v, "1 waiting") || strings.Contains(v, "\x1b[31mred") {
		t.Errorf("view:\n%s", v)
	}
}

func TestSessionColumnIsOneWiderThanItsWidestEntry(t *testing.T) {
	setup(t)
	long := "4711." + strings.Repeat("a-very-long-session-name-", 2) + "end"
	m := loaded(t, "", plain(long), plain("12.x"))
	m, _ = update(t, m, tea.WindowSizeMsg{Width: 160, Height: 20})
	if got, want := m.sessionWidth(), len(long)+1; got != want {
		t.Errorf("session column is %d wide, want %d", got, want)
	}
	if !strings.Contains(m.View(), long+" ") {
		t.Errorf("the long identifier is not shown in full with a space after it:\n%s", m.View())
	}

	m = loaded(t, "", plain("12.x"))
	m, _ = update(t, m, tea.WindowSizeMsg{Width: 160, Height: 20})
	if got, want := m.sessionWidth(), len("SESSION")+1; got != want {
		t.Errorf("with short identifiers the column is %d wide, want %d", got, want)
	}

	// A window too narrow for all columns cuts the column instead of pushing the others out.
	m = loaded(t, "", plain(long))
	m, _ = update(t, m, tea.WindowSizeMsg{Width: 50, Height: 20})
	if got, want := m.sessionWidth(), 50-colMarker-colStatus-colAge-colScreen-4*gap; got != want {
		t.Errorf("in a narrow window the column is %d wide, want %d", got, want)
	}
}

func TestScrollKeepsCursorVisible(t *testing.T) {
	setup(t)
	var infos []sessions.Info
	for i := 0; i < 40; i++ {
		infos = append(infos, plain(string(rune('A'+i))+".s"))
	}
	m := loaded(t, "", infos...)
	for i := 0; i < 30; i++ {
		m, _ = update(t, m, key("down"))
	}
	if !strings.Contains(m.View(), "› "+m.selected) {
		t.Errorf("selected row %s is not visible", m.selected)
	}
}

func TestListError(t *testing.T) {
	setup(t)
	m, _ := update(t, New(""), sessionsMsg{err: screen.ErrNotInstalled})
	if !strings.Contains(m.View(), screen.ErrNotInstalled.Error()) {
		t.Error("error not shown")
	}
}

func TestKeysArrivingTogetherAreHandledOneByOne(t *testing.T) {
	setup(t)
	m := loaded(t, "", plain("1.a"), plain("2.b"), plain("3.c"), plain("4.dab"))
	m, _ = update(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("jj")})
	if m.selected != "3.c" {
		t.Errorf("after jj: selected = %q, want 3.c", m.selected)
	}
	m, _ = update(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("/ab")})
	if m.mode != modeFilter || m.filter != "ab" {
		t.Errorf("after /ab: mode = %v, filter = %q", m.mode, m.filter)
	}
	// A paste in the list is not a series of commands.
	m, _ = update(t, m, key("esc"))
	m, cmd := update(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("qq"), Paste: true})
	if isQuit(cmd) || m.mode != modeList {
		t.Error("a paste was taken as commands")
	}
}

func TestSessionViewScrolls(t *testing.T) {
	setup(t)
	m := loaded(t, "", agent("1.a", state.StatusIdle, ""), agent("2.b", state.StatusIdle, ""))
	var lines []string
	for i := 1; i <= 100; i++ {
		lines = append(lines, fmt.Sprintf("line %03d", i))
	}
	m, _ = update(t, m, peekMsg{id: "1.a", seq: m.peek.seq, lines: lines})
	if v := m.View(); !strings.Contains(v, "line 100") || strings.Contains(v, "line 050") {
		t.Fatalf("view does not end at the bottom:\n%s", v)
	}

	m, _ = update(t, m, tea.KeyMsg{Type: tea.KeyPgUp})
	page := m.peekPage()
	if m.peek.scroll != page {
		t.Fatalf("peekScroll = %d, want %d", m.peek.scroll, page)
	}
	last := fmt.Sprintf("line %03d", 100-page)
	if v := m.View(); !strings.Contains(v, last) || strings.Contains(v, "line 100") ||
		!strings.Contains(v, "lines up, paused") {
		t.Errorf("scrolled view should end at %s:\n%s", last, v)
	}

	// While scrolled, new screens do not move the view.
	m, _ = update(t, m, peekMsg{id: "1.a", seq: m.peek.seq, lines: []string{"fresh screen line"}})
	if strings.Contains(m.View(), "fresh screen line") {
		t.Error("a new screen replaced the scrolled view")
	}

	// Scrolling stops at the top.
	for i := 0; i < 20; i++ {
		m, _ = update(t, m, tea.KeyMsg{Type: tea.KeyPgUp})
	}
	if v := m.View(); !strings.Contains(v, "line 001") || m.peek.scroll != 100-m.peekBody() {
		t.Errorf("peekScroll = %d at the top:\n%s", m.peek.scroll, v)
	}

	// esc returns to the live view and reads the screen again.
	m, cmd := update(t, m, key("esc"))
	if m.peek.scroll != 0 || cmd == nil {
		t.Errorf("esc: peekScroll = %d, cmd = %v", m.peek.scroll, cmd)
	}

	// Another session starts at the bottom.
	m, _ = update(t, m, tea.KeyMsg{Type: tea.KeyPgUp})
	m, _ = update(t, m, key("down"))
	if m.peek.scroll != 0 {
		t.Errorf("peekScroll = %d after changing the session", m.peek.scroll)
	}
}

func TestShortScreenDoesNotScroll(t *testing.T) {
	setup(t)
	m := loaded(t, "", agent("1.a", state.StatusIdle, ""))
	m, _ = update(t, m, peekMsg{id: "1.a", seq: m.peek.seq, lines: []string{"only line"}})
	m, _ = update(t, m, tea.KeyMsg{Type: tea.KeyPgUp})
	if m.peek.scroll != 0 {
		t.Errorf("peekScroll = %d for a screen that fits", m.peek.scroll)
	}
}

func TestSessionViewShowsUsageLimits(t *testing.T) {
	setup(t)
	ts := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	orig := now
	t.Cleanup(func() { now = orig })
	now = func() time.Time { return ts }

	a := agent("1.a", state.StatusIdle, "")
	a.Agent.Limits = []state.Limit{
		{Window: "5h", UsedPercent: 42.7, ResetsAt: ts.Add(time.Hour)},
		{Window: "7d", UsedPercent: 91},
		{Window: "1d", UsedPercent: 99, ResetsAt: ts.Add(-time.Minute)},
	}
	m := loaded(t, "", a)
	title := ""
	for _, l := range strings.Split(m.View(), "\n") {
		if strings.Contains(ansi.Strip(l), "window 1") {
			title = l
		}
	}
	plainTitle := ansi.Strip(title)
	if !strings.Contains(plainTitle, "· 5h ██▏   42% · 7d ████▌ 91% ") || strings.Contains(plainTitle, "1d") {
		t.Errorf("title = %q", plainTitle)
	}
	if got := limitsText(a.Agent.Limits[1:2]); got != styleDim.Render("· ")+styleLimitCritical.Render("7d ████▌ 91%")+styleDim.Render(" ") {
		t.Errorf("critical limit = %q", got)
	}
	if got := limitsText([]state.Limit{{Window: "5h", UsedPercent: 85}}); !strings.Contains(got, styleLimitWarning.Render("5h ████▎ 85%")) {
		t.Errorf("warning limit = %q", got)
	}
}

func TestTabJumpsToWaitingAgents(t *testing.T) {
	setup(t)
	m := loaded(t, "",
		agent("1.a", state.StatusWaiting, "q?"), agent("2.b", state.StatusWaiting, "q?"),
		agent("3.c", state.StatusWorking, ""), agent("4.d", state.StatusIdle, ""), plain("5.e"))
	tab := tea.KeyMsg{Type: tea.KeyTab}
	back := tea.KeyMsg{Type: tea.KeyShiftTab}
	for i, want := range []string{"2.b", "1.a", "2.b"} {
		m, _ = update(t, m, tab)
		if m.selected != want {
			t.Fatalf("tab %d: selected %q, want %q", i+1, m.selected, want)
		}
	}
	m, _ = update(t, m, key("down"))
	m, _ = update(t, m, key("down"))
	m, _ = update(t, m, tab)
	if m.selected != "1.a" {
		t.Errorf("tab from 4.d wraps to %q, want 1.a", m.selected)
	}
	m, _ = update(t, m, back)
	if m.selected != "2.b" {
		t.Errorf("shift+tab from 1.a selects %q, want 2.b", m.selected)
	}
	if v := ansi.Strip(m.View()); !strings.Contains(v, "2 waiting (tab)") {
		t.Errorf("title does not mention tab:\n%s", v)
	}

	m = loaded(t, "", agent("3.c", state.StatusWorking, ""), plain("5.e"))
	m, _ = update(t, m, tab)
	if m.selected != "3.c" || m.status != "No agent is waiting." {
		t.Errorf("without waiting agents: selected %q, status %q", m.selected, m.status)
	}
}

func TestBellRingsWhenAnAgentStartsWaiting(t *testing.T) {
	setup(t)
	rings := 0
	orig := ringBell
	t.Cleanup(func() { ringBell = orig })
	ringBell = func() { rings++ }
	// run runs a command and the commands of a batch; with the fakes, all of them return soon.
	var run func(cmd tea.Cmd)
	run = func(cmd tea.Cmd) {
		if cmd == nil {
			return
		}
		if batch, ok := cmd().(tea.BatchMsg); ok {
			for _, c := range batch {
				run(c)
			}
		}
	}
	refresh := func(m Model, infos ...sessions.Info) Model {
		m, cmd := update(t, m, sessionsMsg{infos: infos})
		run(cmd)
		return m
	}

	m, _ := update(t, New(""), tea.WindowSizeMsg{Width: 100, Height: 20})
	m.notify = config.Notify{Bell: true}
	m = refresh(m, agent("1.a", state.StatusWaiting, "q?"), agent("2.b", state.StatusWorking, ""))
	if rings != 0 {
		t.Fatalf("the first list rang %d times", rings)
	}
	m = refresh(m, agent("1.a", state.StatusWaiting, "q?"), agent("2.b", state.StatusWaiting, "q?"))
	if rings != 1 {
		t.Fatalf("starting to wait rang %d times", rings)
	}
	m = refresh(m, agent("1.a", state.StatusWaiting, "q?"), agent("2.b", state.StatusWaiting, "q?"))
	if rings != 1 {
		t.Fatalf("still waiting rang again: %d", rings)
	}

	// Done only counts when the agent reported it.
	idle := agent("2.b", state.StatusIdle, "")
	m = refresh(m, agent("1.a", state.StatusWaiting, "q?"), idle)
	if rings != 1 {
		t.Fatalf("an unreported idle screen rang: %d", rings)
	}
	m = refresh(m, agent("1.a", state.StatusWaiting, "q?"), agent("2.b", state.StatusWorking, ""))
	idle.Agent.Event = "Stop"
	m = refresh(m, agent("1.a", state.StatusWaiting, "q?"), idle)
	if rings != 2 {
		t.Fatalf("a finished turn rang %d times in all", rings)
	}

	// Without bell, or with only done wanted, waiting does not ring.
	m.notify = config.Notify{Bell: true, On: []string{"done"}}
	m = refresh(m, agent("1.a", state.StatusWaiting, "q?"), agent("2.b", state.StatusWorking, ""))
	m = refresh(m, agent("1.a", state.StatusWaiting, "q?"), agent("2.b", state.StatusWaiting, "q?"))
	m.notify = config.Notify{}
	m = refresh(m, agent("1.a", state.StatusWorking, ""), agent("2.b", state.StatusWorking, ""))
	refresh(m, agent("1.a", state.StatusWaiting, "q?"), agent("2.b", state.StatusWaiting, "q?"))
	if rings != 2 {
		t.Errorf("rang %d times in all, want 2", rings)
	}
}

func TestStartAgentFromTheOverview(t *testing.T) {
	f := setup(t)
	var started []string
	f.start = func(hostName, dir, command string, size host.Size) (screen.Session, error) {
		started = append(started, fmt.Sprintf("%s|%s|%s|%dx%d", hostName, dir, command, size.Cols, size.Rows))
		if dir == "/missing" {
			return screen.Session{}, errors.New("stat /missing: no such file or directory")
		}
		return screen.Session{ID: "99.api", Name: "api"}, nil
	}
	remote := agent("5.web", state.StatusIdle, "")
	remote.Host = "box"
	remote.Agent.Cwd = "/srv/src/web"
	m, _ := update(t, New("", "box"), tea.WindowSizeMsg{Width: 100, Height: 20})
	m.start.command = "agent --resume"
	m, _ = update(t, m, sessionsMsg{host: "box", infos: []sessions.Info{remote}})
	// Only a session the user actually moved to lends its host to n; select it first.
	m, _ = update(t, m, key("down"))

	m, _ = update(t, m, key("n"))
	if m.mode != modeStart || m.input.Value() != "/srv/src/" || m.start.host != "box" {
		t.Fatalf("mode %v, input %q, host %q", m.mode, m.input.Value(), m.start.host)
	}
	if v := ansi.Strip(m.View()); !strings.Contains(v, "New agent on box: /srv/src/") {
		t.Errorf("footer:\n%s", v)
	}
	m = typeText(t, m, "api")
	m, _ = update(t, m, key("enter"))
	if m.mode != modeStartCommand || m.input.Value() != "agent --resume" {
		t.Fatalf("after the directory: mode %v, input %q", m.mode, m.input.Value())
	}
	if v := ansi.Strip(m.View()); !strings.Contains(v, "Command: agent --resume") {
		t.Errorf("footer:\n%s", v)
	}
	m, cmd := update(t, m, key("enter"))
	if m.mode != modeList || cmd == nil {
		t.Fatalf("enter: mode %v, cmd %v", m.mode, cmd)
	}
	m, _ = update(t, m, cmd())
	if len(started) != 1 || started[0] != "box|/srv/src/api|env "+host.NoMouseEnv+"=1 agent --resume|100x20" || m.status != "Started box:99.api in /srv/src/api." {
		t.Fatalf("started %v, status %q", started, m.status)
	}
	// The new session is selected as soon as it is listed.
	fresh := agent("99.api", state.StatusUnknown, "")
	fresh.Host = "box"
	m, _ = update(t, m, sessionsMsg{host: "box", infos: []sessions.Info{remote, fresh}})
	if m.selected != "box:99.api" {
		t.Errorf("selected %q after the new session appeared", m.selected)
	}

	// Errors go to the status line; esc starts nothing.
	m, _ = update(t, m, key("n"))
	m.input.SetValue("/missing")
	m, _ = update(t, m, key("enter"))
	m, cmd = update(t, m, key("enter"))
	m, _ = update(t, m, cmd())
	if !m.statusErr || !strings.Contains(m.status, "no such file") {
		t.Errorf("status %q", m.status)
	}
	m, _ = update(t, m, key("n"))
	m, cmd = update(t, m, key("esc"))
	if m.mode != modeList || cmd != nil || len(started) != 2 {
		t.Errorf("esc: mode %v, started %v", m.mode, started)
	}
}

// TestStartDefaultsToLocalWithoutExplicitSelection: a remote session the list merely put the
// cursor on, such as every local session being gone after a restart with only restored remote
// ones left (see Restoring After a Restart), must not lend its host to n or N. Moving to it on
// purpose does.
func TestStartDefaultsToLocalWithoutExplicitSelection(t *testing.T) {
	setup(t)
	remote := agent("5.web", state.StatusIdle, "")
	remote.Host = "box"
	remote.Agent.Cwd = "/srv/src/web"
	m, _ := update(t, New("", "box"), tea.WindowSizeMsg{Width: 100, Height: 20})
	m, _ = update(t, m, sessionsMsg{host: "box", infos: []sessions.Info{remote}})
	if m.selected != "box:5.web" {
		t.Fatalf("selected = %q, want the only session to be picked up automatically", m.selected)
	}

	m, _ = update(t, m, key("n"))
	if m.start.host != "" {
		t.Errorf("host = %q, want local: nothing was explicitly selected", m.start.host)
	}
	m, _ = update(t, m, key("esc"))

	m, _ = update(t, m, key("down"))
	m, _ = update(t, m, key("n"))
	if m.start.host != "box" {
		t.Errorf("host = %q, want box after moving to it on purpose", m.start.host)
	}
}

// TestSelectedByUserClearsWhenTheSessionDisappears: once the session moved to on purpose is gone
// -- here it ends -- the cursor's new position, picked by the list and not by the user, must not
// still count as explicit; a later n or N must go local again rather than keep the old host.
func TestSelectedByUserClearsWhenTheSessionDisappears(t *testing.T) {
	setup(t)
	remote := agent("5.web", state.StatusIdle, "")
	remote.Host = "box"
	local := agent("6.shell", state.StatusIdle, "")
	m, _ := update(t, New("", "box"), tea.WindowSizeMsg{Width: 100, Height: 20})
	m, _ = update(t, m, sessionsMsg{host: "", infos: []sessions.Info{local}})
	m, _ = update(t, m, sessionsMsg{host: "box", infos: []sessions.Info{remote}})
	m, _ = update(t, m, key("down")) // moves to the other session on purpose
	if !m.selectedByUser || m.selected != "box:5.web" {
		t.Fatalf("selectedByUser %v, selected %q after moving with down", m.selectedByUser, m.selected)
	}

	m, _ = update(t, m, sessionsMsg{host: "box", infos: nil})
	if m.selectedByUser {
		t.Error("selectedByUser is still true after the selected session disappeared")
	}
}

// TestStartAgentWithProfiles: after the directory, up and down go through the profiles, the
// line can be edited, environment variables in front are passed with env, and esc goes back to
// the directory.
func TestStartAgentWithProfiles(t *testing.T) {
	f := setup(t)
	var started []string
	f.start = func(hostName, dir, command string, _ host.Size) (screen.Session, error) {
		started = append(started, dir+"|"+command)
		return screen.Session{ID: "9.x"}, nil
	}
	m := loaded(t, "", agent("1.a", state.StatusIdle, ""))
	m.start.dir = "/src"
	m.start.profiles = []config.Profile{
		{Command: "claude"},
		{Name: "resume proxied", Command: "claude --resume", Env: map[string]string{"ANTHROPIC_BASE_URL": "http://127.0.0.1:8787"}},
	}
	m, _ = update(t, m, key("n"))
	m = typeText(t, m, "api")
	m, _ = update(t, m, key("enter"))
	if m.input.Value() != "claude" {
		t.Fatalf("first profile: %q", m.input.Value())
	}
	m, _ = update(t, m, tea.KeyMsg{Type: tea.KeyDown})
	want := "ANTHROPIC_BASE_URL=http://127.0.0.1:8787 claude --resume"
	if m.input.Value() != want {
		t.Fatalf("second profile: %q", m.input.Value())
	}
	if v := ansi.Strip(m.View()); !strings.Contains(v, "Command 2/2 resume proxied ↑↓: "+want) {
		t.Errorf("footer:\n%s", v)
	}
	m = typeText(t, m, " --verbose")
	if v := ansi.Strip(m.View()); !strings.Contains(v, "Command 2/2 edited ↑↓: ") {
		t.Errorf("footer after editing:\n%s", v)
	}
	m, cmd := update(t, m, key("enter"))
	m, _ = update(t, m, cmd())
	if len(started) != 1 || started[0] != "/src/api|env "+host.NoMouseEnv+"=1 "+want+" --verbose" {
		t.Fatalf("started %v", started)
	}
	// The next agent starts with the profile chosen last; esc goes back to the directory.
	m, _ = update(t, m, key("n"))
	m = typeText(t, m, "web")
	m, _ = update(t, m, key("enter"))
	if m.input.Value() != want {
		t.Errorf("remembered profile: %q", m.input.Value())
	}
	m, _ = update(t, m, key("esc"))
	if m.mode != modeStart || m.input.Value() != "/src/web" {
		t.Errorf("esc: mode %v, input %q", m.mode, m.input.Value())
	}
}

// TestStartAgentChangesProxy: ctrl+p edits the base URL in the command line, keeps the rest of the
// line, and saves the URL unless the profile brings its own.
func TestStartAgentChangesProxy(t *testing.T) {
	setup(t)
	var saved []string
	var saveErr error
	orig := saveProxy
	t.Cleanup(func() { saveProxy = orig })
	saveProxy = func(p string, _ bool) error { saved = append(saved, p); return saveErr }

	open := func(m Model) Model {
		m, _ = update(t, m, key("n"))
		m = typeText(t, m, "api")
		m, _ = update(t, m, key("enter"))
		return m
	}
	ctrlP := tea.KeyMsg{Type: tea.KeyCtrlP}
	setURL := func(m Model, url string) (Model, tea.Cmd) {
		m, _ = update(t, m, ctrlP)
		m.input.SetValue(url)
		return update(t, m, key("enter"))
	}

	// Without any configuration: the default is offered, and once saved, proxied commands are too.
	m := loaded(t, "", agent("1.a", state.StatusIdle, ""))
	m.width = 160
	m.start.dir = "/src"
	m = open(m)
	m = typeText(t, m, " --verbose")
	m, _ = update(t, m, ctrlP)
	if m.mode != modeStartProxy || m.input.Value() != config.DefaultProxy {
		t.Fatalf("mode %v, input %q", m.mode, m.input.Value())
	}
	m, _ = update(t, m, key("esc"))
	if m.mode != modeStartCommand || m.input.Value() != "claude --verbose" {
		t.Fatalf("esc: mode %v, input %q", m.mode, m.input.Value())
	}
	m, _ = setURL(m, "nonsense")
	if m.mode != modeStartProxy || !strings.Contains(ansi.Strip(m.View()), "must be an http") {
		t.Fatalf("invalid URL: mode %v\n%s", m.mode, ansi.Strip(m.View()))
	}
	m, _ = update(t, m, key("esc"))
	m, cmd := setURL(m, "http://127.0.0.1:9000")
	if want := "ANTHROPIC_BASE_URL=http://127.0.0.1:9000 claude --verbose"; m.input.Value() != want {
		t.Errorf("line %q, want %q", m.input.Value(), want)
	}
	m, _ = update(t, m, cmd())
	if len(saved) != 1 || saved[0] != "http://127.0.0.1:9000" || !strings.Contains(ansi.Strip(m.View()), "proxy saved") {
		t.Errorf("saved %v\n%s", saved, ansi.Strip(m.View()))
	}
	if n := len(m.profiles()); n != 2 {
		t.Errorf("%d commands offered after saving a proxy", n)
	}

	// Configured profiles: a proxied one follows the setting, one with its own URL does not.
	m = loaded(t, "", agent("1.a", state.StatusIdle, ""))
	m.width = 160
	m.start.dir = "/src"
	m.start.profiles = []config.Profile{
		{Name: "proxied", Command: "claude", Proxied: true},
		{Name: "other", Command: "claude", Env: map[string]string{config.BaseURLEnv: "https://other.example"}},
	}
	m = open(m)
	saveErr = errors.New("disk full")
	m, cmd = setURL(m, "https://proxy.example/v1")
	m, _ = update(t, m, cmd())
	v := ansi.Strip(m.View())
	if !strings.Contains(v, "Command 1/2 proxied ↑↓: ANTHROPIC_BASE_URL=https://proxy.example/v1 claude") ||
		!strings.Contains(v, "proxy not saved: disk full") {
		t.Errorf("footer:\n%s", v)
	}
	m, _ = update(t, m, tea.KeyMsg{Type: tea.KeyDown})
	m, cmd = setURL(m, "https://once.example")
	if cmd != nil || len(saved) != 2 || m.start.proxy != "https://proxy.example/v1" {
		t.Errorf("the URL of a profile was saved: %v, %q", saved, m.start.proxy)
	}
	if m.input.Value() != "ANTHROPIC_BASE_URL=https://once.example claude" {
		t.Errorf("line %q", m.input.Value())
	}
}

// TestStartShellWithCompletion: N starts a plain shell; on this machine the dialog starts in the
// directory the overview was started in, and tab completes directories like a shell.
func TestStartShellWithCompletion(t *testing.T) {
	f := setup(t)
	home, _ := os.UserHomeDir()
	var started, completed []string
	f.shell = func(hostName, dir string, _ host.Size) (screen.Session, error) {
		started = append(started, hostName+"|"+dir)
		return screen.Session{ID: "98.api", Name: "api"}, nil
	}
	dirs := map[string][]string{
		"~/dev/sw":           {"~/dev/switchboard/", "~/dev/switchboard.wiki/"},
		"~/dev/switchboard":  {"~/dev/switchboard/", "~/dev/switchboard.wiki/"},
		"~/dev/switchboard/": {"~/dev/switchboard/cmd/"},
	}
	f.completeDir = func(hostName, prefix string) ([]string, error) {
		completed = append(completed, hostName+"|"+prefix)
		return dirs[prefix], nil
	}
	m := loaded(t, "", agent("1.a", state.StatusIdle, ""))
	m.start.dir = home + "/dev"

	m, _ = update(t, m, key("N"))
	if m.mode != modeStart || !m.start.shell || m.input.Value() != "~/dev/" || m.start.host != "" {
		t.Fatalf("mode %v, shell %v, input %q, host %q", m.mode, m.start.shell, m.input.Value(), m.start.host)
	}
	if v := ansi.Strip(m.View()); !strings.Contains(v, "New shell: ~/dev/") || !strings.Contains(v, "tab complete") {
		t.Errorf("footer:\n%s", v)
	}
	m = typeText(t, m, "sw")
	tab := func() {
		t.Helper()
		var cmd tea.Cmd
		m, cmd = update(t, m, key("tab"))
		if cmd == nil {
			t.Fatal("tab did not complete")
		}
		m, _ = update(t, m, cmd())
	}
	// The common part of all matches is filled in.
	tab()
	if m.input.Value() != "~/dev/switchboard" || len(m.start.completions) != 0 {
		t.Fatalf("after the first tab: %q, %v", m.input.Value(), m.start.completions)
	}
	// Nothing more in common: the matches are listed.
	tab()
	if m.input.Value() != "~/dev/switchboard" {
		t.Fatalf("after the second tab: %q", m.input.Value())
	}
	if v := ansi.Strip(m.View()); !strings.Contains(v, "New shell: ~/dev/switchboard  switchboard/  switchboard.wiki/") {
		t.Errorf("footer does not list the matches:\n%s", v)
	}
	m = typeText(t, m, "/")
	if len(m.start.completions) != 0 {
		t.Error("typing did not clear the listed matches")
	}
	// A single match is completed with its slash.
	tab()
	if m.input.Value() != "~/dev/switchboard/cmd/" {
		t.Fatalf("after the third tab: %q", m.input.Value())
	}
	// A result for an input that has changed since is dropped.
	m, _ = update(t, m, completedMsg{prefix: "~/x", dirs: []string{"~/xyz/"}})
	if m.input.Value() != "~/dev/switchboard/cmd/" {
		t.Errorf("a stale completion was applied: %q", m.input.Value())
	}
	m, cmd := update(t, m, key("enter"))
	m, _ = update(t, m, cmd())
	if len(started) != 1 || started[0] != "|~/dev/switchboard/cmd/" || m.status != "Started 98.api in ~/dev/switchboard/cmd/." {
		t.Errorf("started %v, status %q", started, m.status)
	}

	// n on this machine also starts in the directory of the overview, not next to the agent.
	m, _ = update(t, m, key("n"))
	if m.start.shell || m.input.Value() != "~/dev/" {
		t.Errorf("n: shell %v, input %q", m.start.shell, m.input.Value())
	}
	if v := ansi.Strip(m.View()); !strings.Contains(v, "New agent: ~/dev/") {
		t.Errorf("footer:\n%s", v)
	}
}

func TestHistoryView(t *testing.T) {
	f := setup(t)
	ts := time.Date(2026, 11, 28, 14, 0, 0, 0, time.Local)
	origNow := now
	t.Cleanup(func() { now = origNow })
	now = func() time.Time { return ts.Add(10 * time.Minute) }
	f.history = func(hostName, id string) ([]state.Event, error) {
		if id == "2.b" {
			return nil, nil
		}
		return []state.Event{
			{Time: ts, Event: "UserPromptSubmit", Status: "working"},
			{Time: ts.Add(time.Second), Event: "PreToolUse", ToolName: "Bash", Status: "working"},
			{Time: ts.Add(90 * time.Second), Event: "Stop", Status: "idle"},
		}, nil
	}
	m := loaded(t, "", agent("1.a", state.StatusIdle, ""), agent("2.b", state.StatusIdle, ""))
	if v := ansi.Strip(m.View()); !strings.Contains(v, "window 1 · h history · m messages ─") {
		t.Fatalf("title does not offer the history:\n%s", v)
	}
	m, cmd := update(t, m, key("h"))
	if !m.showHistory || cmd == nil {
		t.Fatal("h did not switch to the history")
	}
	m, _ = update(t, m, cmd())
	v := ansi.Strip(m.View())
	for _, want := range []string{"1.a · history (h: screen) ─", "14:00:00      working    1m30s  Bash", "14:01:30      idle      8m30s+"} {
		if !strings.Contains(v, want) {
			t.Errorf("history view lacks %q:\n%s", want, v)
		}
	}

	// The history follows the selection.
	m, cmd = update(t, m, key("down"))
	m, cmd = update(t, m, cmd())
	m, _ = update(t, m, cmd())
	if v := ansi.Strip(m.View()); !strings.Contains(v, "No history") {
		t.Errorf("empty history:\n%s", v)
	}

	m, cmd = update(t, m, key("h"))
	m, _ = update(t, m, cmd())
	if v := ansi.Strip(m.View()); m.showHistory || !strings.Contains(v, "screen of 2.b") {
		t.Errorf("h did not return to the screen:\n%s", v)
	}
}

func TestMessagesView(t *testing.T) {
	setup(t)
	orig := talkLines
	t.Cleanup(func() { talkLines = orig })
	talkLines = func(hostName, id string) ([]string, error) {
		return []string{"09:39:32  api → " + id + ": the orders API is ready"}, nil
	}
	m := loaded(t, "", agent("1.a", state.StatusIdle, ""))
	m, cmd := update(t, m, key("m"))
	if !m.showMessages || m.showHistory || cmd == nil {
		t.Fatal("m did not switch to the messages")
	}
	m, _ = update(t, m, cmd())
	v := ansi.Strip(m.View())
	if !strings.Contains(v, "1.a · messages (m: screen)") || !strings.Contains(v, "api → 1.a: the orders API is ready") {
		t.Errorf("messages view:\n%s", v)
	}
	m, _ = update(t, m, key("h"))
	if m.showMessages || !m.showHistory {
		t.Error("h did not leave the messages for the history")
	}
	m, _ = update(t, m, onlineMsg{paused: true})
	if !strings.Contains(ansi.Strip(m.titleLine()), "talk paused") {
		t.Errorf("title while paused: %q", ansi.Strip(m.titleLine()))
	}
}

func TestFormatTalk(t *testing.T) {
	at := time.Date(2026, 11, 29, 9, 39, 32, 0, time.Local)
	lines := formatTalk([]talk.LogEntry{
		{Time: at, Event: "message", From: talk.Party{Name: "api"}, To: talk.Party{Name: "web"}, Detail: "ready", Files: 1},
		{Time: at, Event: "wake", To: talk.Party{Name: "web"}, Detail: "1 unread"},
		{Time: at, Event: "refused", From: talk.Party{Name: "web"}, To: talk.Party{Name: "api"}, Detail: "too many hops"},
		{Time: at, Event: "pause"},
		{Time: at, Event: "queued", From: talk.Party{Name: "api"}, To: talk.Party{Host: "boxb", Name: "db"}, Detail: "migrate?"},
		{Time: at, Event: "message", From: talk.Party{Host: "boxb", Name: "db"}, To: talk.Party{Name: "api"}, Detail: "done"},
	})
	want := []string{"09:39:32  api → web: ready (1 file)", "09:39:32  web was woken (1 unread)", "09:39:32  refused web → api: too many hops",
		"09:39:32  api → boxb:db: migrate? (for the relay)", "09:39:32  boxb:db → api: done"}
	if strings.Join(lines, "|") != strings.Join(want, "|") {
		t.Errorf("lines %q", lines)
	}
	if got := formatTalk(nil); !strings.Contains(got[0], "No messages") {
		t.Errorf("empty: %q", got)
	}
}

func TestColoredScreen(t *testing.T) {
	f := setup(t)
	f.snapshot = func(_, id string, _ int) ([]string, error) {
		return []string{"\x1b[38;5;1mred " + id + "\x1b[0m plain", "\x1b[2Jevil\x07", "", ""}, nil
	}
	m := loaded(t, "", agent("1.a", state.StatusIdle, ""))
	m, cmd := update(t, m, peekStartMsg{seq: m.peek.seq})
	if cmd == nil {
		t.Fatal("no peek started")
	}
	m, _ = update(t, m, cmd())
	v := m.View()
	if !strings.Contains(v, "\x1b[38;5;1mred 1.a\x1b[0m plain") {
		t.Errorf("colors missing:\n%q", v)
	}
	if strings.Contains(v, "\x1b[2J") || strings.Contains(v, "\x07") {
		t.Errorf("a control sequence other than SGR got through:\n%q", v)
	}
	// Scrolled back, the plain scrollback shows.
	m.peek.lines = make([]string, 100)
	for i := range m.peek.lines {
		m.peek.lines[i] = fmt.Sprintf("old line %d", i)
	}
	m, _ = update(t, m, tea.KeyMsg{Type: tea.KeyPgUp})
	if v := ansi.Strip(m.View()); !strings.Contains(v, "old line") || strings.Contains(v, "red 1.a") {
		t.Errorf("scrolled view:\n%s", v)
	}

	// Without colors in the configuration, only the hardcopy is read.
	m2 := loaded(t, "", agent("1.a", state.StatusIdle, ""))
	m2.colors = false
	m2, cmd = update(t, m2, peekStartMsg{seq: m2.peek.seq})
	m2, _ = update(t, m2, cmd())
	if m2.peek.colored != nil {
		t.Error("colors read although switched off")
	}
}

func TestCleanSGR(t *testing.T) {
	in := "a\x1b[1;31mb\x1b[0m\x1b]0;x\x07c\x1b[Hd\te"
	if got := cleanSGR(in); got != "a\x1b[1;31mb\x1b[0m ]0;x c [Hd e" {
		t.Errorf("cleanSGR = %q", got)
	}
}

func TestBar(t *testing.T) {
	for in, want := range map[float64]string{
		0: "     ", 0.4: "▏    ", 2.5: "▏    ", 10: "▌    ", 20: "█    ", 42: "██   ", 43: "██▏  ",
		50: "██▌  ", 84.2: "████▏", 91: "████▌", 99: "████▉", 100: "█████", 140: "█████", -5: "     ",
	} {
		if got := bar(in); got != want || len([]rune(got)) != barWidth {
			t.Errorf("bar(%v) = %q, want %q", in, got, want)
		}
	}
}

func TestStaleLimitsShowTheirAge(t *testing.T) {
	ts := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	orig := now
	t.Cleanup(func() { now = orig })
	now = func() time.Time { return ts }
	limits := []state.Limit{{Window: "5h", UsedPercent: 42, ResetsAt: ts.Add(time.Hour)}}
	for _, c := range []struct {
		at   time.Time
		want string
	}{
		{time.Time{}, ""},
		{ts.Add(-9 * time.Minute), ""},
		{ts.Add(-25 * time.Minute), "· 25m old "},
		{ts.Add(-2 * time.Hour), "· 2h old "},
		{ts.Add(-72 * time.Hour), "· 3d old "},
	} {
		if got := ansi.Strip(limitsAge(limits, c.at)); got != c.want {
			t.Errorf("limitsAge(%v) = %q, want %q", ts.Sub(c.at), got, c.want)
		}
	}
	if got := limitsAge([]state.Limit{{Window: "5h", UsedPercent: 1, ResetsAt: ts.Add(-time.Minute)}}, ts.Add(-time.Hour)); got != "" {
		t.Errorf("age shown without an active limit: %q", got)
	}
}

func TestFooterIsARule(t *testing.T) {
	if got := ansi.Strip(footerRule("q quit", "", styleDim, 20)); got != "── q quit ──────────" {
		t.Errorf("footer = %q", got)
	}
	got := ansi.Strip(footerRule("q quit", "Back from 1.a.", styleDim, 40))
	if want := "── q quit " + strings.Repeat("─", 13) + " back from 1.a ──"; got != want {
		t.Errorf("footer with status = %q, want %q", got, want)
	}
	// Too narrow for both: the message stays, the keys are cut.
	got = ansi.Strip(footerRule("enter attach  s send  q quit", "Back from 1.a.", styleDim, 30))
	if ansi.StringWidth(got) != 30 || !strings.HasSuffix(got, " back from 1.a ──") {
		t.Errorf("narrow footer = %q", got)
	}
	for in, want := range map[string]string{
		"Back from 1.a.":       "back from 1.a",
		"Sending to 1.a …":     "sending to 1.a …",
		"SSH failed.":          "SSH failed",
		"1.a shows no dialog.": "1.a shows no dialog",
		"x":                    "x",
	} {
		if got := statusText(in); got != want {
			t.Errorf("statusText(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestRemoteUserShownWhenItDiffers: a host where switchboard runs as another user than here is
// shown as user@host; the session is still addressed as host:session.
func TestRemoteUserShownWhenItDiffers(t *testing.T) {
	setup(t)
	same := agent("5.web-claude", state.StatusIdle, "")
	same.Host = "box"
	other := agent("6.api-sh", state.StatusIdle, "")
	other.Host = "ci"
	m, _ := update(t, New("", "box", "ci"), tea.WindowSizeMsg{Width: 100, Height: 20})
	m, _ = update(t, m, sessionsMsg{host: "", user: "jens"})
	m, _ = update(t, m, sessionsMsg{host: "box", user: "jens", infos: []sessions.Info{same}})
	m, _ = update(t, m, sessionsMsg{host: "ci", user: "deploy", infos: []sessions.Info{other}})
	v := ansi.Strip(m.View())
	if !strings.Contains(v, "deploy@ci:6.api-sh") || strings.Contains(v, "jens@box") || !strings.Contains(v, "box:5.web-claude") {
		t.Errorf("view:\n%s", v)
	}
	if m.selected != "box:5.web-claude" && m.selected != "ci:6.api-sh" {
		t.Errorf("selected %q is not a host:session key", m.selected)
	}
	m.selected, m.selectedByUser = "ci:6.api-sh", true
	m.applyView()
	m, _ = update(t, m, key("N"))
	if v := ansi.Strip(m.View()); !strings.Contains(v, "New shell on deploy@ci: ~/") {
		t.Errorf("footer:\n%s", v)
	}
}

// TestPasteUploadsToARemoteSession: pasting an existing local path onto the list, with a remote
// session selected, uploads it there instead of typing the path as text.
func TestPasteUploadsToARemoteSession(t *testing.T) {
	f := setup(t)
	var gotID string
	var gotWindow int
	var gotName string
	var gotData []byte
	f.putFile = func(_, id string, window int, name string, data []byte) (string, error) {
		gotID, gotWindow, gotName, gotData = id, window, name, data
		return "/remote/" + name, nil
	}
	dir := t.TempDir()
	path := dir + "/shot.png"
	if err := os.WriteFile(path, []byte("hi"), 0o600); err != nil {
		t.Fatal(err)
	}

	remote := agent("5.web-claude", state.StatusIdle, "")
	remote.Host = "box"
	m, _ := update(t, New("", "box"), tea.WindowSizeMsg{Width: 200, Height: 20})
	m, _ = update(t, m, sessionsMsg{host: "box", infos: []sessions.Info{remote}})
	m.selected = "box:5.web-claude"
	m.applyView()

	m, cmd := update(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(path), Paste: true})
	if cmd == nil {
		t.Fatal("paste of an existing path produced no command")
	}
	msg, ok := cmd().(putFiledMsg)
	if !ok {
		t.Fatalf("paste produced %T, want putFiledMsg", cmd())
	}
	if msg.err != nil || msg.path != "/remote/shot.png" {
		t.Fatalf("putFiledMsg = %+v", msg)
	}
	if gotID != "5.web-claude" || gotWindow != 1 || gotName != "shot.png" || string(gotData) != "hi" {
		t.Errorf("PutFile got id=%q window=%d name=%q data=%q", gotID, gotWindow, gotName, gotData)
	}
	if m.mode != modeList {
		t.Errorf("mode = %v, want modeList unchanged", m.mode)
	}
}

// TestPasteRefusesAnOversizedFile: a dropped file over the upload size limit is refused with a
// reported error, not silently ignored, and PutFile is never called for it.
func TestPasteRefusesAnOversizedFile(t *testing.T) {
	f := setup(t)
	called := false
	f.putFile = func(string, string, int, string, []byte) (string, error) {
		called = true
		return "", nil
	}
	dir := t.TempDir()
	path := dir + "/big.bin"
	bf, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := bf.Truncate(talk.MaxFileSize + 1); err != nil {
		t.Fatal(err)
	}
	if err := bf.Close(); err != nil {
		t.Fatal(err)
	}

	remote := agent("5.web-claude", state.StatusIdle, "")
	remote.Host = "box"
	m, _ := update(t, New("", "box"), tea.WindowSizeMsg{Width: 200, Height: 20})
	m, _ = update(t, m, sessionsMsg{host: "box", infos: []sessions.Info{remote}})
	m.selected = "box:5.web-claude"
	m.applyView()

	m, cmd := update(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(path), Paste: true})
	if cmd == nil {
		t.Fatal("paste of an oversized path produced no command")
	}
	msg, ok := cmd().(putFiledMsg)
	if !ok {
		t.Fatalf("paste produced %T, want putFiledMsg", cmd())
	}
	if msg.err == nil {
		t.Fatal("an oversized file should be refused, not uploaded silently")
	}
	if called {
		t.Error("PutFile must not be called for a file above the size limit")
	}
	m, _ = update(t, m, msg)
	if !m.statusErr || !strings.Contains(m.status, "big.bin") {
		t.Errorf("status = %q, statusErr = %v; want an error naming the file", m.status, m.statusErr)
	}
}

// TestFooterShowsUploadHintOnlyForRemoteSessions: dropping or pasting a path only ever uploads to
// a remote session (a local one already has a path valid where it runs, see UploadPaths), so the
// footer must say so only then, and must not mention it for a local session.
func TestFooterShowsUploadHintOnlyForRemoteSessions(t *testing.T) {
	remote := agent("5.web-claude", state.StatusIdle, "")
	remote.Host = "box"
	local := agent("1.a", state.StatusIdle, "")

	m, _ := update(t, New("", "box"), tea.WindowSizeMsg{Width: 200, Height: 20})
	m, _ = update(t, m, sessionsMsg{host: "", infos: []sessions.Info{local}})
	m, _ = update(t, m, sessionsMsg{host: "box", infos: []sessions.Info{remote}})

	m.selected = "1.a"
	m.applyView()
	if f := ansi.Strip(m.footer()); strings.Contains(f, "upload") {
		t.Errorf("footer offers the upload hint for a local session: %q", f)
	}

	m.selected = "box:5.web-claude"
	m.applyView()
	if f := ansi.Strip(m.footer()); !strings.Contains(f, "drop/paste a path to upload") {
		t.Errorf("footer does not offer the upload hint for a remote session: %q", f)
	}
}

// TestToggleMouse: M switches the mouse tracking of the selected session and says so.
func TestToggleMouse(t *testing.T) {
	f := setup(t)
	var calls []string
	on := true
	f.toggleMouse = func(hostName, id string, window int) (bool, error) {
		calls = append(calls, fmt.Sprintf("%s|%s|%d", hostName, id, window))
		on = !on
		return on, nil
	}
	m := loaded(t, "", agent("1.a", state.StatusIdle, ""))
	if f := ansi.Strip(m.footer()); !strings.Contains(f, "M mouse") {
		t.Errorf("footer does not offer M: %q", f)
	}
	m, cmd := update(t, m, key("M"))
	if cmd == nil {
		t.Fatal("M did nothing")
	}
	m, _ = update(t, m, cmd())
	if len(calls) != 1 || calls[0] != "|1.a|1" || !strings.Contains(m.status, "Mouse tracking of 1.a is off") {
		t.Fatalf("calls %v, status %q", calls, m.status)
	}
	m, cmd = update(t, m, key("M"))
	m, _ = update(t, m, cmd())
	if !strings.Contains(m.status, "is on") {
		t.Errorf("status %q", m.status)
	}
}

// TestStartedSessionIsShown: a session started from the overview shows up even when "agents
// only" or the filter would hide it.
func TestStartedSessionIsShown(t *testing.T) {
	setup(t)
	m := loaded(t, "", agent("1.web", state.StatusIdle, ""))
	m.agentsOnly, m.filter = true, "web"
	m.applyView()
	m, _ = update(t, m, startedMsg{dir: "/src/api", shell: true, s: screen.Session{ID: "98.api-sh", Name: "api-sh"}})
	m, _ = update(t, m, sessionsMsg{infos: []sessions.Info{agent("1.web", state.StatusIdle, ""), plain("98.api-sh")}})
	if m.agentsOnly || m.filter != "" || m.selected != "98.api-sh" {
		t.Fatalf("agents only %v, filter %q, selected %q", m.agentsOnly, m.filter, m.selected)
	}
	if !strings.Contains(m.status, "Switched off agents only and the filter to show it.") {
		t.Errorf("status %q", m.status)
	}
	if s, ok := m.current(); !ok || s.Key() != "98.api-sh" {
		t.Errorf("current %v, %v", s.Key(), ok)
	}

	// A session that is shown anyway leaves both alone.
	m.agentsOnly, m.filter = true, "api"
	m.applyView()
	m, _ = update(t, m, startedMsg{dir: "/src/api", s: screen.Session{ID: "99.api-claude", Name: "api-claude"}})
	m, _ = update(t, m, sessionsMsg{infos: []sessions.Info{agent("1.web", state.StatusIdle, ""), plain("98.api-sh"), agent("99.api-claude", state.StatusUnknown, "")}})
	if !m.agentsOnly || m.filter != "api" || m.selected != "99.api-claude" || strings.Contains(m.status, "Switched off") {
		t.Errorf("agents only %v, filter %q, selected %q, status %q", m.agentsOnly, m.filter, m.selected, m.status)
	}
}

// TestToggleMouseHintsAtClaudeCode: switching the mouse of Claude Code off says how to keep it
// off, unless switchboard started the agent or the settings already set the variable.
func TestToggleMouseHintsAtClaudeCode(t *testing.T) {
	f := setup(t)
	oSettings := claudeSettingsNoMouse
	t.Cleanup(func() { claudeSettingsNoMouse = oSettings })
	f.toggleMouse = func(string, string, int) (bool, error) { return false, nil }
	settings := false
	claudeSettingsNoMouse = func() bool { return settings }

	byHand := agent("1.a", state.StatusIdle, "")
	byHand.Agent.Account = "claude:/h/.claude"
	ours := agent("2.b", state.StatusIdle, "")
	ours.Agent.Account = "claude:/h/.claude"
	ours.Agent.Command = "env " + host.NoMouseEnv + "=1 claude"
	other := agent("3.c", state.StatusIdle, "")
	remote := agent("4.d", state.StatusIdle, "")
	remote.Host, remote.Agent.Account = "box", "claude:/h/.claude"

	off := func(s sessions.Info) string {
		t.Helper()
		m := loaded(t, "", s)
		if s.Host != "" {
			m.reg[s.Host] = fakeHost{name: s.Host, f: f}
		}
		m.selected = s.Key()
		m.applyView()
		m, cmd := update(t, m, key("M"))
		m, _ = update(t, m, cmd())
		return m.status
	}
	const hint = "switchboard hooks install"
	if st := off(byHand); !strings.Contains(st, hint) || !strings.Contains(st, host.NoMouseEnv+"=1") {
		t.Errorf("Claude Code started by hand: %q", st)
	}
	for _, s := range []sessions.Info{ours, other} {
		if st := off(s); strings.Contains(st, hint) {
			t.Errorf("%s: %q", s.Key(), st)
		}
	}
	settings = true
	if st := off(byHand); strings.Contains(st, hint) {
		t.Errorf("local settings set the variable: %q", st)
	}
	// The settings of this machine say nothing about another one.
	if st := off(remote); !strings.Contains(st, hint) {
		t.Errorf("remote: %q", st)
	}
}

func TestListWrapsAround(t *testing.T) {
	m := loaded(t, "",
		agent("1.a", state.StatusIdle, ""),
		agent("2.b", state.StatusIdle, ""),
		agent("3.c", state.StatusIdle, ""))
	first := m.selected
	m, _ = update(t, m, tea.KeyMsg{Type: tea.KeyUp})
	if m.cursor != len(m.visible)-1 {
		t.Fatalf("up on the first row: cursor %d, want %d", m.cursor, len(m.visible)-1)
	}
	m, _ = update(t, m, key("down"))
	if m.cursor != 0 || m.selected != first {
		t.Fatalf("down on the last row: cursor %d selected %v, want 0 %v", m.cursor, m.selected, first)
	}
}

// TestStartChoosesAgentAndPlace: n offers what the host of the dialog has installed, and up and down
// choose between screen and tmux.
func TestStartChoosesAgentAndPlace(t *testing.T) {
	setup(t)
	options := host.StartOptions{In: host.InScreen, Places: []string{host.InScreen, host.InTmux}, Agents: []host.AgentStart{
		{Program: "claude", Commands: []string{"claude", "claude --resume"}},
		{Program: "codex", Commands: []string{"codex --no-daemon", "codex resume --no-daemon"}},
	}}
	lines := func(m Model) []string {
		var out []string
		for _, p := range m.profiles() {
			out = append(out, p.Line())
		}
		return out
	}
	check := func(what string, m Model, want ...string) {
		t.Helper()
		if got := lines(m); !slices.Equal(got, want) {
			t.Errorf("%s: %q", what, got)
		}
	}
	open := func(m Model, o host.StartOptions) Model {
		m, _ = update(t, m, key("n"))
		m, _ = update(t, m, startOptionsMsg{options: o})
		return m
	}
	fresh := func() Model {
		m := loaded(t, "", agent("1.a", state.StatusIdle, ""))
		m.start.dir = "/src"
		return m
	}

	m := fresh()
	check("before the host answers", m, "claude")
	m = open(m, options)
	check("nothing configured", m, "claude", "codex --no-daemon")

	// Profiles of the user come first, also with an absolute path, and hide what they cover.
	m = fresh()
	m.start.profiles = []config.Profile{{Name: "new", Command: "/home/dev/.local/bin/claude"}}
	check("own profiles", open(m, options), "/home/dev/.local/bin/claude", "codex --no-daemon")
	m.start.profiles = append(m.start.profiles, config.Profile{Command: "env X=1 codex -m o3"})
	check("own profiles for both", open(m, options), "/home/dev/.local/bin/claude", "env X=1 codex -m o3")
	m = fresh()
	m.start.command = "agent"
	check("own command", open(m, options), "agent", "claude", "codex --no-daemon")

	// Where only Codex is installed, the line that is open already changes with the answer.
	only := options
	only.Agents = options.Agents[1:]
	m = fresh()
	m, _ = update(t, m, key("n"))
	m, _ = update(t, m, key("enter"))
	m, _ = update(t, m, startOptionsMsg{options: only})
	if m.input.Value() != "codex --no-daemon" {
		t.Errorf("only Codex: %q", m.input.Value())
	}
	// But not one that was edited, and an error changes nothing.
	m = fresh()
	m, _ = update(t, m, key("n"))
	m, _ = update(t, m, key("enter"))
	m = typeText(t, m, " -v")
	m, _ = update(t, m, startOptionsMsg{options: only})
	m, _ = update(t, m, startOptionsMsg{err: errors.New("too old")})
	if m.input.Value() != "claude -v" {
		t.Errorf("edited: %q", m.input.Value())
	}
	m.View()

	// The choice is remembered by what it is, not by its place in the list.
	m = open(fresh(), options)
	m, _ = update(t, m, key("enter"))
	m, _ = update(t, m, tea.KeyMsg{Type: tea.KeyDown})
	m, _ = update(t, m, key("esc"))
	m, _ = update(t, m, key("esc"))
	m = open(m, only)
	m, _ = update(t, m, key("enter"))
	if m.input.Value() != "codex --no-daemon" || m.start.profile != 0 {
		t.Errorf("remembered %q, %d", m.input.Value(), m.start.profile)
	}

	// The place is shown in its color and changes with the arrows, where there is a choice.
	see := func(want string) {
		t.Helper()
		if v := ansi.Strip(m.View()); !strings.Contains(v, want) {
			t.Errorf("no %q in\n%s", want, v)
		}
	}
	up, down := tea.KeyMsg{Type: tea.KeyUp}, tea.KeyMsg{Type: tea.KeyDown}
	m = open(fresh(), options)
	m.width = 140
	see("New agent in tmux ↑↓: /src/")
	if strings.Contains(ansi.Strip(m.View()), "ctrl+t") {
		t.Error("the footer still names ctrl+t")
	}
	for _, k := range []tea.KeyMsg{up, down} {
		m, _ = update(t, m, k)
		see("New agent in screen ↑↓: /src/")
		m, _ = update(t, m, k)
		see("New agent in tmux ↑↓: /src/")
	}
	m, _ = update(t, m, tea.KeyMsg{Type: tea.KeyCtrlT})
	see("New agent in tmux ↑↓: /src/")
	m, _ = update(t, m, down)
	m, _ = update(t, m, key("enter"))
	see("(screen) Command 1/2 ↑↓: claude")
	m, _ = update(t, m, down) // the agent now
	see("(screen) Command 2/2 ↑↓: codex --no-daemon")
	m, _ = update(t, m, key("esc"))
	see("New agent in screen ↑↓: /src/")
	m, _ = update(t, m, key("esc"))
	m, _ = update(t, m, key("N")) // nothing was started, so nothing is remembered
	see("New shell in tmux ↑↓: /src/")

	// Without the other one installed there is no choice, and without an answer nothing to show.
	one := options
	one.Places = one.Places[:1]
	m = open(fresh(), one)
	m.width = 140
	see("New agent in screen: /src/")
	m, _ = update(t, m, down)
	see("only screen is usable there")
	see("New agent in screen: /src/")
	m = fresh()
	m.width = 140
	m, _ = update(t, m, key("n"))
	m, _ = update(t, m, down)
	see("does not say yet")
	see("New agent: /src/")
}

// TestStartResumes: ctrl+r changes the command between starting anew and resuming, for every agent
// that can, until the dialog closes.
func TestStartResumes(t *testing.T) {
	setup(t)
	options := host.StartOptions{In: host.InScreen, ProxiesCodex: true, Agents: []host.AgentStart{
		{Program: "claude", Commands: []string{"claude", "claude --resume"}},
		{Program: "codex", Commands: []string{"codex --no-daemon", "codex resume --no-daemon"}},
		{Program: "opencode", Commands: []string{"opencode"}},
	}}
	m := loaded(t, "", agent("1.a", state.StatusIdle, ""))
	m.width = 180
	m.start.dir = "/src"
	m.start.proxy = "http://127.0.0.1:8787"
	open := func() {
		m, _ = update(t, m, key("n"))
		m, _ = update(t, m, startOptionsMsg{options: options})
		m, _ = update(t, m, key("enter"))
	}
	ctrlR, down := tea.KeyMsg{Type: tea.KeyCtrlR}, key("down")
	want := func(line string, parts ...string) {
		t.Helper()
		if m.input.Value() != line {
			t.Errorf("line %q, want %q", m.input.Value(), line)
		}
		v := ansi.Strip(m.View())
		for _, p := range parts {
			if !strings.Contains(v, p) {
				t.Errorf("no %q in\n%s", p, v)
			}
		}
	}
	open()
	want("claude", "Command 1/5 ↑↓: claude", "ctrl+r resume")
	m, _ = update(t, m, ctrlR)
	want("claude --resume", "Command 1/5 ↑↓: claude --resume", "ctrl+r new")
	m, _ = update(t, m, down)
	want("ANTHROPIC_BASE_URL=http://127.0.0.1:8787 claude --resume", "2/5 claude proxied ↑↓")
	// An answer that comes late leaves it.
	m, _ = update(t, m, startOptionsMsg{options: options})
	want("ANTHROPIC_BASE_URL=http://127.0.0.1:8787 claude --resume", "2/5 claude proxied ↑↓")
	m, _ = update(t, m, down)
	want("codex resume --no-daemon", "3/5 ↑↓")
	m, _ = update(t, m, down)
	want("OPENAI_BASE_URL=http://127.0.0.1:8787/v1 codex resume --no-daemon", "4/5 codex proxied ↑↓")
	m, _ = update(t, m, ctrlR)
	want("OPENAI_BASE_URL=http://127.0.0.1:8787/v1 codex --no-daemon", "4/5 codex proxied ↑↓")
	m, _ = update(t, m, ctrlR)
	m, _ = update(t, m, down) // this one cannot
	want("opencode", "5/5 ↑↓")
	if strings.Contains(ansi.Strip(m.View()), "ctrl+r") {
		t.Errorf("ctrl+r is offered for opencode:\n%s", ansi.Strip(m.View()))
	}
	m, _ = update(t, m, ctrlR)
	want("opencode", "no known way")
	m, _ = update(t, m, down) // the others still resume
	want("claude --resume")
	// What was typed stays.
	m = typeText(t, m, " --verbose")
	m, _ = update(t, m, ctrlR)
	want("claude --verbose", "1/5 edited ↑↓")
	m, _ = update(t, m, ctrlR)
	want("claude --verbose --resume")
	// The directory and back keeps it, the next dialog does not.
	m, _ = update(t, m, key("esc"))
	m, _ = update(t, m, key("enter"))
	want("claude --resume")
	m, _ = update(t, m, key("esc"))
	m, _ = update(t, m, key("esc"))
	open()
	want("claude")

	// Commands of the user stay in the list as they are, also those that resume.
	m, _ = update(t, m, key("esc"))
	m, _ = update(t, m, key("esc"))
	m.start.profiles = []config.Profile{{Command: "claude"}, {Name: "back", Command: "claude --resume"}, {Name: "one", Command: "claude --resume 12"}}
	open()
	m, _ = update(t, m, down)
	want("claude --resume", "back ↑↓", "ctrl+r new")
	m, _ = update(t, m, ctrlR)
	want("claude")
	m, _ = update(t, m, ctrlR)
	m, _ = update(t, m, down)
	want("claude --resume 12", "one ↑↓")
	m.width = 80
	if v := m.View(); ansi.StringWidth(strings.Split(v, "\n")[len(strings.Split(v, "\n"))-1]) > 80 {
		t.Errorf("the footer is too wide:\n%s", ansi.Strip(v))
	}
}

// starter is a fakeHost that starts sessions where the caller wants them.
type starter struct {
	fakeHost
	options host.StartOptions
	started *[]string
	err     error
}

func (s starter) StartOptions() (host.StartOptions, error) { return s.options, nil }

func (s starter) StartIn(in, dir, command string, shell bool, _ host.Size) (screen.Session, error) {
	*s.started = append(*s.started, fmt.Sprintf("%s|%s|%s|%v", in, dir, command, shell))
	return screen.Session{ID: "9.x"}, s.err
}

// TestStartInTheChosenPlace: sessions start in tmux at first, and then where the last one of the host
// did, unless its configuration says where.
func TestStartInTheChosenPlace(t *testing.T) {
	f := setup(t)
	f.start = func(_, _, _ string, _ host.Size) (screen.Session, error) {
		t.Error("started without saying where")
		return screen.Session{}, nil
	}
	both := []string{host.InScreen, host.InTmux}
	m, _ := update(t, New("", "box"), tea.WindowSizeMsg{Width: 100, Height: 20})
	remote := agent("5.web", state.StatusIdle, "")
	remote.Host = "box"
	m, _ = update(t, m, sessionsMsg{host: "box", infos: []sessions.Info{remote}})
	m.start.dir = "/src"
	var started []string
	set := func(name string, o host.StartOptions, err error) {
		m.reg[name] = starter{fakeHost: fakeHost{name: name, f: f}, options: o, started: &started, err: err}
	}
	// run presses the keys and returns where the session started.
	run := func(answered bool, keys ...string) string {
		t.Helper()
		started = nil
		var cmd tea.Cmd
		for k, s := range keys {
			m, cmd = update(t, m, key(s))
			if k == 0 {
				m.start.options = nil
				if answered {
					m, _ = update(t, m, m.startOptionsCmd()())
				}
			}
		}
		m, _ = update(t, m, cmd())
		if len(started) != 1 {
			t.Fatalf("%q started %q", keys, started)
		}
		in, _, _ := strings.Cut(started[0], "|")
		return in
	}
	check := func(what, got, want string) {
		t.Helper()
		if got != want {
			t.Errorf("%s: started in %s, want %s", what, got, want)
		}
	}
	set("", host.StartOptions{In: host.InScreen, Places: both}, nil)
	set("box", host.StartOptions{In: host.InScreen, Places: both}, nil)
	check("at first", run(true, "n", "enter", "enter"), "tmux")
	check("before the host answers", run(false, "N", "enter"), "tmux")
	check("chosen", run(true, "N", "down", "enter"), "screen")
	check("the one of last time", run(true, "n", "enter", "enter"), "screen")
	check("of last time, before the host answers", run(false, "n", "enter", "enter"), "screen")
	// A start that fails is not remembered.
	set("", host.StartOptions{In: host.InScreen, Places: both}, errors.New("no"))
	check("failing", run(true, "N", "down", "enter"), "tmux")
	set("", host.StartOptions{In: host.InScreen, Places: both}, nil)
	check("after a failed start", run(true, "N", "enter"), "screen")
	// The configuration wins, and can still be left for one start.
	set("", host.StartOptions{In: host.InTmux, Fixed: true, Places: both}, nil)
	check("configured", run(true, "N", "enter"), "tmux")
	check("configured, other chosen", run(true, "N", "down", "enter"), "screen")
	check("configured, next", run(true, "N", "enter"), "tmux")
	// What is not installed any more does not count.
	set("", host.StartOptions{In: host.InScreen, Places: both[:1]}, nil)
	check("only screen", run(true, "N", "enter"), "screen")
	// Each host has its own.
	m, _ = update(t, m, key("down"))
	check("another host", run(true, "N", "enter"), "tmux")
}

// TestStartCodexThroughAProxy: once a proxy is set, Codex is offered through it as well, with the
// variable and the address of its own.
func TestStartCodexThroughAProxy(t *testing.T) {
	f := setup(t)
	var started, saved []string
	f.start = func(_, _, command string, _ host.Size) (screen.Session, error) {
		started = append(started, strings.TrimPrefix(command, "env "+host.NoMouseEnv+"=1 "))
		return screen.Session{ID: "9.x"}, nil
	}
	orig := saveProxy
	t.Cleanup(func() { saveProxy = orig })
	saveProxy = func(p string, codex bool) error { saved = append(saved, fmt.Sprint(p, " ", codex)); return nil }
	options := host.StartOptions{In: host.InScreen, Agents: []host.AgentStart{
		{Program: "claude", Commands: []string{"claude"}},
		{Program: "codex", Commands: []string{"codex --no-daemon", "codex resume --no-daemon"}},
		{Program: "aider", Commands: []string{"aider"}},
	}}
	m := loaded(t, "", agent("1.a", state.StatusIdle, ""))
	m.width = 200
	m.start.dir = "/src"
	m.start.profiles = []config.Profile{{Command: "claude"}}
	open := func() {
		m, _ = update(t, m, key("n"))
		m, _ = update(t, m, startOptionsMsg{options: options})
		m, _ = update(t, m, key("enter"))
	}
	choose := func(line string) {
		t.Helper()
		for range len(m.profiles()) {
			if m.input.Value() == line {
				return
			}
			m, _ = update(t, m, tea.KeyMsg{Type: tea.KeyDown})
		}
		t.Fatalf("%q is not offered: %+v", line, m.profiles())
	}
	enter := func() {
		var cmd tea.Cmd
		m, cmd = update(t, m, key("enter"))
		if cmd != nil {
			m, _ = update(t, m, cmd())
		}
	}
	open()
	if n := len(m.profiles()); n != 3 {
		t.Errorf("without a proxy: %+v", m.profiles())
	}
	m, _ = update(t, m, key("esc"))
	m, _ = update(t, m, key("esc"))

	m.start.proxy = "http://10.0.0.5:8787"
	open()
	choose("OPENAI_BASE_URL=http://10.0.0.5:8787/v1 codex --no-daemon")
	if v := ansi.Strip(m.View()); !strings.Contains(v, "codex proxied") {
		t.Errorf("no name for it:\n%s", v)
	}
	enter()
	if want := "SWITCHBOARD_PROXIED=1 OPENAI_BASE_URL=http://10.0.0.5:8787/v1 codex --no-daemon"; len(started) != 1 || started[0] != want {
		t.Errorf("started %q", started)
	}

	// ctrl+p on Codex shows and saves its own address, and leaves the one of the others alone.
	ctrlP := tea.KeyMsg{Type: tea.KeyCtrlP}
	open()
	choose("codex --no-daemon")
	m, _ = update(t, m, ctrlP)
	if m.input.Value() != "http://10.0.0.5:8787/v1" {
		t.Errorf("suggested %q", m.input.Value())
	}
	enter() // the address that follows from the proxy needs no setting
	if len(saved) != 0 || m.input.Value() != "OPENAI_BASE_URL=http://10.0.0.5:8787/v1 codex --no-daemon" {
		t.Errorf("saved %q, line %q", saved, m.input.Value())
	}
	m, _ = update(t, m, ctrlP)
	m.input.SetValue("https://gw.example/openai")
	enter()
	if !slices.Equal(saved, []string{"https://gw.example/openai true"}) || m.start.proxy != "http://10.0.0.5:8787" {
		t.Errorf("saved %q, proxy %q", saved, m.start.proxy)
	}
	choose("OPENAI_BASE_URL=https://gw.example/openai codex --no-daemon")

	// A host that would start it without the proxy does not start it.
	m.start.host = "box"
	m.start.options["box"] = options
	if n := len(m.profiles()); n != 3 {
		t.Errorf("an older host: %+v", m.profiles())
	}
	n := len(started)
	enter()
	if len(started) != n || !strings.Contains(m.status, "cannot send Codex through a proxy") {
		t.Errorf("started %q, status %q", started[n:], m.status)
	}
	open()

	// Nobody is told that something goes through a proxy that does not.
	choose("aider")
	m, _ = update(t, m, ctrlP)
	if v := ansi.Strip(m.View()); m.mode != modeStartCommand || !strings.Contains(v, "no known way to send aider through a proxy") {
		t.Errorf("mode %v:\n%s", m.mode, v)
	}
}
