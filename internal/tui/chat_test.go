package tui

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/bubbles/cursor"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"github.com/jagottsicher/switchboard/internal/chat"
	"github.com/jagottsicher/switchboard/internal/guests"
	"github.com/jagottsicher/switchboard/internal/sessions"
	"github.com/jagottsicher/switchboard/internal/state"
)

// noTicks lets the timers of the overview never fire for the rest of the test.
func noTicks(t *testing.T) {
	t.Helper()
	orig := tick
	t.Cleanup(func() { tick = orig })
	tick = func(time.Duration, func(time.Time) tea.Msg) tea.Cmd { return nil }
}

// drain runs cmd and feeds the chat messages it produces back into m, as the program would.
// Timers are left out: the ticks of the overview by noTicks, and a cursor that would blink. All
// other commands are waited for, however slow the machine is.
func drain(t *testing.T, m Model, cmd tea.Cmd) Model {
	t.Helper()
	noTicks(t)
	m.input.Cursor.SetMode(cursor.CursorStatic)
	m.chat.input.Cursor.SetMode(cursor.CursorStatic)
	queue := []tea.Cmd{cmd}
	for len(queue) > 0 {
		c := queue[0]
		queue = queue[1:]
		if c == nil {
			continue
		}
		done := make(chan tea.Msg, 1)
		go func() { done <- c() }()
		var msg tea.Msg
		select {
		case msg = <-done:
		case <-time.After(30 * time.Second):
			t.Fatal("a command did not end")
		}
		switch msg := msg.(type) {
		case tea.BatchMsg:
			queue = append(queue, msg...)
		case chatLoadedMsg, chatPostedMsg, chatDoneMsg:
			var next tea.Cmd
			m, next = update(t, m, msg)
			queue = append(queue, next)
		}
	}
	return m
}

// chatModel returns an overview of the owner jens with two sessions and the chat of a store of
// its own, and that store. The guest anna exists.
func chatModel(t *testing.T, width int) (Model, *chat.Store) {
	t.Helper()
	noTicks(t)
	setup(t)
	orig, origViewers, origAudit, origDir := chatGuestNames, chatViewers, chatAudit, chatWorkDir
	chatGuestNames = func() []string { return []string{"anna"} }
	chatViewers = func() (func(string) []string, error) {
		return func(session string) []string {
			if session == "1.a" {
				return []string{"anna", "tom"}
			}
			return nil
		}, nil
	}
	chatAudit = func(room, me string) { t.Errorf("audit of %s by %s without a test that expects it", room, me) }
	work := t.TempDir()
	chatWorkDir = func() (string, error) { return work, nil }
	t.Cleanup(func() { chatGuestNames, chatViewers, chatAudit, chatWorkDir = orig, origViewers, origAudit, origDir })
	store, err := chat.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	m := New("")
	m.SetChat(store, "jens", chat.RoleOwner, "")
	m, _ = update(t, m, tea.WindowSizeMsg{Width: width, Height: 24})
	m, _ = update(t, m, sessionsMsg{infos: []sessions.Info{agent("1.a", state.StatusIdle, ""), agent("2.b", state.StatusIdle, "")}})
	return m, store
}

func TestChatOpensPostsAndFollowsTheSelection(t *testing.T) {
	m, store := chatModel(t, 100)
	if f := footer(m); !strings.Contains(f, "c chat") {
		t.Errorf("footer without chat: %q", f)
	}
	m = drain(t, m, m.chatLoad(true))
	if f := footer(m); !strings.Contains(f, "C direct") {
		t.Errorf("footer without direct chat: %q", f)
	}
	m, cmd := update(t, m, key("c"))
	if m.mode != modeChat || !m.chat.open || !m.chat.focus {
		t.Fatalf("c: mode %v open %v focus %v", m.mode, m.chat.open, m.chat.focus)
	}
	m = drain(t, m, cmd)
	if !strings.Contains(m.View(), "No messages yet") {
		t.Errorf("empty room: %q", m.View())
	}
	for _, r := range "hello there" {
		m, _ = update(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	m, cmd = update(t, m, key("enter"))
	m = drain(t, m, cmd)
	msgs, _ := store.Read(chat.SessionRoom("1.a"), 0)
	if len(msgs) != 1 || msgs[0].Text != "hello there" || msgs[0].From != "jens" || msgs[0].Role != chat.RoleOwner {
		t.Fatalf("posted %+v", msgs)
	}
	if v := ansi.Strip(m.View()); !strings.Contains(v, "jens: hello there") || m.chat.input.Value() != "" {
		t.Errorf("after posting: %q, input %q", v, m.chat.input.Value())
	}

	// Down selects the next session while writing; the chat follows it.
	m, cmd = update(t, m, key("down"))
	m = drain(t, m, cmd)
	if m.mode != modeChat || m.selected != "2.b" || m.chat.room != chat.SessionRoom("2.b") || strings.Contains(m.View(), "hello there") {
		t.Errorf("room did not follow: mode %v selected %q room %q", m.mode, m.selected, m.chat.room)
	}
	// One esc closes the chat and gives the keys back to the list.
	m, _ = update(t, m, key("esc"))
	if m.mode != modeList || m.chat.open || m.chat.focus {
		t.Fatalf("esc: mode %v open %v focus %v", m.mode, m.chat.open, m.chat.focus)
	}
	if v := ansi.Strip(m.View()); strings.Contains(v, "esc close") || strings.Contains(v, "> ") {
		t.Errorf("the chat is still shown after esc:\n%s", v)
	}
	// q quits again.
	if _, cmd = update(t, m, key("q")); cmd == nil {
		t.Error("q does nothing after closing the chat")
	}
}

func TestChatClosesWithOneEscEverywhere(t *testing.T) {
	m, _ := chatModel(t, 100)
	// A filter and a scrolled peek must not keep the chat open.
	m.filter = "a"
	m.applyView()
	for _, k := range []string{"c", "C"} {
		var cmd tea.Cmd
		m, cmd = update(t, m, key(k))
		m = drain(t, m, cmd)
		if !m.chat.open || m.mode != modeChat {
			t.Fatalf("%s did not open the chat", k)
		}
		m, _ = update(t, m, key("esc"))
		if m.chat.open || m.mode != modeList {
			t.Fatalf("esc after %s: open %v mode %v", k, m.chat.open, m.mode)
		}
		if m.filter != "a" {
			t.Errorf("esc closing the chat also cleared the filter")
		}
	}
}

func TestChatUnreadHints(t *testing.T) {
	m, store := chatModel(t, 100)
	store.Post(chat.SessionRoom("2.b"), "anna", chat.RoleGuest, "look at this")
	store.Post(chat.SessionRoom("2.b"), "anna", chat.RoleGuest, "and this")
	store.Post(chat.DirectRoom("jens", "anna"), "anna", chat.RoleGuest, "hi")
	m, cmd := update(t, m, tickMsg{})
	m = drain(t, m, cmd)
	if title := ansi.Strip(m.titleLine()); !strings.Contains(title, "chat 3") {
		t.Errorf("title %q", title)
	}
	if row := ansi.Strip(m.listView(5)); !strings.Contains(row, "detached  +2") {
		t.Errorf("rows %q", row)
	}
	// Reading the room clears its count.
	m, _ = update(t, m, key("down"))
	m, cmd = update(t, m, key("c"))
	m = drain(t, m, cmd)
	if title := ansi.Strip(m.titleLine()); !strings.Contains(title, "chat 1") {
		t.Errorf("title after reading: %q", title)
	}
	// The direct room shows its count among the people.
	m, _ = update(t, m, key("esc"))
	m, cmd = update(t, m, key("C"))
	m = drain(t, m, cmd)
	if v := ansi.Strip(m.View()); !strings.Contains(v, "@anna") || !strings.Contains(v, "anna (guest)") && !strings.Contains(v, "anna: hi") {
		t.Errorf("direct room: %q", v)
	}
	if title := ansi.Strip(m.titleLine()); strings.Contains(title, "chat ") {
		t.Errorf("title after reading all: %q", title)
	}
}

// While the chat input has the keys, no key of the list does anything but type: a digit must
// never answer a dialog, enter never attaches, q never quits.
func TestChatInputTakesEveryKey(t *testing.T) {
	for _, guest := range []bool{false, true} {
		var m Model
		if guest {
			m, _ = guestModel(t)
			store, _ := chat.Open(t.TempDir())
			m.SetChat(store, "anna", chat.RoleGuest, "jens")
			m, _ = update(t, m, key("down")) // 2.send: a dialog that may be answered
		} else {
			m, _ = chatModel(t, 100)
			m, _ = update(t, m, sessionsMsg{infos: []sessions.Info{waiting("1.a", bashOptions...), agent("2.b", state.StatusIdle, "")}})
		}
		m, _ = update(t, m, key("c"))
		if m.mode != modeChat {
			t.Fatalf("guest %v: c did not open the chat", guest)
		}
		typed := ""
		for _, k := range []string{"1", "2", "9", "y", "t", "s", "q", "R", "M", "a", "h", "m", "/", "n", "N", "g", "G", "r", "j", "k", "c", "C", "x"} {
			next, cmd := update(t, m, key(k))
			typed += k
			if next.mode != modeChat || next.chat.input.Value() != typed {
				t.Errorf("guest %v: %q: mode %v, input %q", guest, k, next.mode, next.chat.input.Value())
			}
			if cmd != nil || next.selected != m.selected || next.chat.open != true {
				t.Errorf("guest %v: %q did more than type (cmd %v)", guest, k, cmd != nil)
			}
			m = next
		}
		// A burst of keys, as over ssh, is typed too.
		next, cmd := update(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("1q")})
		if next.mode != modeChat || next.chat.input.Value() != typed+"1q" || cmd != nil {
			t.Errorf("guest %v: burst: input %q", guest, next.chat.input.Value())
		}
		if guest {
			// tab picks a person only in direct rooms; in a session room it does nothing.
			if next, cmd := update(t, m, key("tab")); next.mode != modeChat || cmd != nil {
				t.Errorf("tab in a session room: mode %v", next.mode)
			}
		}
	}
}

func TestChatLayout(t *testing.T) {
	for _, width := range []int{160, 100} {
		m, store := chatModel(t, width)
		store.Post(chat.SessionRoom("1.a"), "anna", chat.RoleGuest, "a message that is long enough to be wrapped over more than one line in a narrow chat")
		store.Post(chat.SessionRoom("1.a"), "bob", chat.RoleGuest, "界界界 wide")
		store.Post(chat.SessionRoom("1.a"), "jens", chat.RoleOwner, "mine\nsecond line")
		m, cmd := update(t, m, key("c"))
		m = drain(t, m, cmd)
		m, _ = update(t, m, peekMsg{id: "1.a", seq: m.peek.seq, lines: []string{"screen line"}})
		view := m.View()
		lines := strings.Split(view, "\n")
		if len(lines) != 24 {
			t.Errorf("width %d: %d lines", width, len(lines))
		}
		for i, l := range lines {
			if w := ansi.StringWidth(l); w > width {
				t.Errorf("width %d: line %d is %d wide: %q", width, i, w, ansi.Strip(l))
			}
		}
		plain := ansi.Strip(view)
		split := strings.Contains(plain, "screen line") && strings.Contains(plain, "│")
		if split != (width >= chatSplitWidth) {
			t.Errorf("width %d: split %v\n%s", width, split, plain)
		}
		if !strings.Contains(plain, "second line") || !strings.Contains(plain, "bob: 界界界 wide") {
			t.Errorf("width %d: messages missing\n%s", width, plain)
		}
	}
}

func TestChatNameColorsAreStable(t *testing.T) {
	msgs := []chat.Msg{{From: "anna", Role: chat.RoleGuest}, {From: "jens", Role: chat.RoleOwner}, {From: "bob", Role: chat.RoleGuest}, {From: "anna", Role: chat.RoleGuest}}
	c := nameColors(msgs, "jens")
	if len(c) != 3 {
		t.Fatalf("%d colors", len(c))
	}
	// Every name, also the user's own, is bold and has a color of its own.
	seen := map[lipgloss.TerminalColor]string{}
	for k, style := range c {
		if !style.GetBold() {
			t.Errorf("%s is not bold", k)
		}
		if other, ok := seen[style.GetForeground()]; ok {
			t.Errorf("%s and %s got the same color", k, other)
		}
		seen[style.GetForeground()] = k
	}
	a := c["guest:anna"].GetForeground()
	if again := nameColors(msgs, "jens"); again["guest:anna"].GetForeground() != a {
		t.Error("colors change between draws")
	}
	for _, color := range namePalette {
		if color.TrueColor == "" || color.ANSI256 == "" || color.ANSI == "" {
			t.Errorf("name color %+v lacks a level", color)
		}
		for st, style := range statusStyles {
			if fg, ok := style.GetForeground().(lipgloss.Color); ok && (string(fg) == color.ANSI256 || string(fg) == color.ANSI) {
				t.Errorf("name color %+v is the color of status %s", color, st)
			}
		}
		for _, style := range []lipgloss.Style{styleError, styleGuests, styleLimitWarning} {
			if fg, ok := style.GetForeground().(lipgloss.Color); ok && (string(fg) == color.ANSI256 || string(fg) == color.ANSI) {
				t.Errorf("name color %+v is a color of the overview", color)
			}
		}
	}
}

func TestChatSurvivesTinyTerminals(t *testing.T) {
	m, store := chatModel(t, 100)
	store.Post(chat.SessionRoom("1.a"), "anna", chat.RoleGuest, "hello 界")
	m, cmd := update(t, m, key("c"))
	m = drain(t, m, cmd)
	for _, size := range [][2]int{{1, 1}, {2, 3}, {10, 4}, {40, 5}, {121, 3}, {0, 0}} {
		next, _ := update(t, m, tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		_ = next.View()
	}
}

func TestChatPostErrorKeepsTheText(t *testing.T) {
	m, _ := chatModel(t, 100)
	m, _ = update(t, m, key("c"))
	m, _ = update(t, m, chatPostedMsg{room: chat.SessionRoom("1.a"), text: "lost?", err: chat.ErrTooMany})
	if m.chat.input.Value() != "lost?" || !strings.Contains(m.status, "too many") {
		t.Errorf("input %q, status %q", m.chat.input.Value(), m.status)
	}
}

// A session that is listed after the chat was read gets its unread count without a new post.
func TestChatCountsRoomsOfNewSessions(t *testing.T) {
	m, store := chatModel(t, 100)
	store.Post(chat.SessionRoom("3.c"), "anna", chat.RoleGuest, "about c")
	m, cmd := update(t, m, tickMsg{})
	m = drain(t, m, cmd)
	if m.chatUnreadTotal() != 0 {
		t.Fatalf("unread before 3.c is listed: %v", m.chat.unread)
	}
	m, _ = update(t, m, sessionsMsg{infos: []sessions.Info{agent("1.a", state.StatusIdle, ""), agent("3.c", state.StatusIdle, "")}})
	m, cmd = update(t, m, tickMsg{})
	m = drain(t, m, cmd)
	if m.chat.unread[chat.SessionRoom("3.c")] != 1 {
		t.Errorf("unread after 3.c is listed: %v", m.chat.unread)
	}
}

// A guest chats in the rooms of shared sessions and with the owner, and loses a room as soon as
// its share is taken back.
func TestGuestChat(t *testing.T) {
	noTicks(t)
	m, _, path := guestModelWithFile(t)
	store, _ := chat.Open(t.TempDir())
	m.SetChat(store, "anna", chat.RoleGuest, "jens")
	store.Post(chat.SessionRoom("1.view"), "jens", chat.RoleOwner, "hello anna")
	store.Post(chat.SessionRoom("9.secret"), "jens", chat.RoleOwner, "not for anna")
	m, cmd := update(t, m, tickMsg{})
	m = drain(t, m, cmd)
	if m.chatUnreadTotal() != 1 {
		t.Errorf("unread %v", m.chat.unread)
	}
	m, cmd = update(t, m, key("c"))
	m = drain(t, m, cmd)
	if v := ansi.Strip(m.View()); !strings.Contains(v, "jens (owner): hello anna") {
		t.Errorf("guest view: %q", v)
	}
	for _, r := range "thanks" {
		m, _ = update(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	m, cmd = update(t, m, key("enter"))
	m = drain(t, m, cmd)
	msgs, _ := store.Read(chat.SessionRoom("1.view"), 0)
	if len(msgs) != 2 || msgs[1].From != "anna" || msgs[1].Role != chat.RoleGuest {
		t.Fatalf("posted %+v", msgs)
	}
	if entries, _ := guests.ReadLog(filepath.Dir(path), 20); !hasEvent(entries, guests.EventChat) {
		t.Errorf("no chat entry in the audit log: %+v", entries)
	}

	// C is the room with the owner.
	m, _ = update(t, m, key("esc"))
	m, cmd = update(t, m, key("C"))
	m = drain(t, m, cmd)
	if m.chatRoom() != chat.DirectRoom("anna", "jens") {
		t.Errorf("direct room %q", m.chatRoom())
	}
	m, _ = update(t, m, key("esc"))
	m, _ = update(t, m, key("esc"))

	// The share of 1.view is taken back: writing there is refused at once.
	m, _ = update(t, m, key("c"))
	err := guests.Save(path, &guests.File{Guests: []guests.Guest{{Name: "anna"}}})
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(600 * time.Millisecond) // the shares are read again at most every 500 ms
	m.chat.input.SetValue("still there?")
	m, cmd = update(t, m, key("enter"))
	m = drain(t, m, cmd)
	if msgs, _ := store.Read(chat.SessionRoom("1.view"), 0); len(msgs) != 2 || !m.statusErr {
		t.Errorf("after unsharing: %d messages, status %q", len(msgs), m.status)
	}
	// Even while the overview still has the old access from its last list, the post checks
	// the shares again.
	m, _ = update(t, m, sessionsMsg{infos: m.all, access: map[string]guests.Access{"1.view": guests.View}})
	m.setStatus("", false)
	m.chat.input.SetValue("still there?")
	m, cmd = update(t, m, key("enter"))
	m = drain(t, m, cmd)
	if msgs, _ := store.Read(chat.SessionRoom("1.view"), 0); len(msgs) != 2 || !strings.Contains(m.status, "no longer") {
		t.Errorf("with the old access: %d messages, status %q", len(msgs), m.status)
	}
}

func hasEvent(entries []guests.Entry, event string) bool {
	for _, e := range entries {
		if e.Event == event {
			return true
		}
	}
	return false
}

// Sessions of other hosts have no room here: their guests read the chat of their own machine.
func TestChatIsForSessionsOfThisMachine(t *testing.T) {
	m, _ := chatModel(t, 100)
	remote := agent("41207.billing", state.StatusIdle, "")
	remote.Host = "pi"
	m.hosts = append(m.hosts, "pi")
	m, _ = update(t, m, sessionsMsg{host: "pi", infos: []sessions.Info{remote}})
	for _, room := range m.chatSessionRooms() {
		if strings.HasPrefix(room, "s:pi:") {
			t.Errorf("room of a remote session: %q", room)
		}
	}
	for m.selected != "pi:41207.billing" {
		before := m.selected
		m, _ = update(t, m, key("down"))
		if m.selected == before {
			t.Fatalf("pi:41207.billing not in the list: %q", m.selected)
		}
	}
	m, _ = update(t, m, key("c"))
	if m.chatRoom() != "" || !strings.Contains(ansi.Strip(m.View()), "sessions of this machine") {
		t.Errorf("room %q, view %q", m.chatRoom(), ansi.Strip(m.View()))
	}
}

// Sessions that only change their order do not make the chat read everything again.
func TestChatRoomsKeyIgnoresOrder(t *testing.T) {
	m, _ := chatModel(t, 100)
	m.chatLoad(false)
	key := m.chat.roomsKey
	m, _ = update(t, m, sessionsMsg{infos: []sessions.Info{agent("2.b", state.StatusWaiting, ""), agent("1.a", state.StatusIdle, "")}})
	m.chatLoad(false)
	if m.chat.roomsKey != key {
		t.Errorf("key changed with the order: %q -> %q", key, m.chat.roomsKey)
	}
}

func TestChatShowsAResetAndHidesWhatIClearedOnly(t *testing.T) {
	m, store := chatModel(t, 100)
	room := chat.SessionRoom("1.a")
	store.Post(room, "anna", chat.RoleGuest, "old news")
	m, cmd := update(t, m, key("c"))
	m = drain(t, m, cmd)
	if !strings.Contains(ansi.Strip(m.View()), "old news") {
		t.Fatalf("not shown:\n%s", ansi.Strip(m.View()))
	}
	// Cleared by the owner elsewhere (the command line): hidden here too.
	if err := store.Clear("jens", room); err != nil {
		t.Fatal(err)
	}
	m, cmd = update(t, m, tickMsg{})
	m = drain(t, m, cmd)
	m.chat.changed = time.Time{}
	m, cmd = update(t, m, tickMsg{})
	m = drain(t, m, cmd)
	if v := ansi.Strip(m.View()); strings.Contains(v, "old news") {
		t.Errorf("a cleared message is shown:\n%s", v)
	}
	if _, err := store.Reset(room, "jens"); err != nil {
		t.Fatal(err)
	}
	m, cmd = update(t, m, tickMsg{})
	m = drain(t, m, cmd)
	if v := ansi.Strip(m.View()); !strings.Contains(v, "jens wiped the chat") || strings.Contains(v, "jens: ") {
		t.Errorf("the reset is not shown as such:\n%s", v)
	}
}

// Each terminal gets the colors it can show: true color, 256 colors, or the 16 basic ones.
func TestChatNameColorsFollowTheTerminal(t *testing.T) {
	defer lipgloss.SetColorProfile(lipgloss.ColorProfile())
	msgs := []chat.Msg{{From: "anna", Role: chat.RoleGuest}}
	for profile, want := range map[termenv.Profile]string{
		termenv.TrueColor: "38;2;247;162;162",
		termenv.ANSI256:   "38;5;217",
		termenv.ANSI:      "91",
	} {
		lipgloss.SetColorProfile(profile)
		got := nameColors(msgs, "jens")["guest:anna"].Render("anna")
		if !strings.Contains(got, want) || !strings.Contains(got, "1;") && !strings.Contains(got, "[1m") {
			t.Errorf("profile %v: %q, want %s and bold", profile, got, want)
		}
	}
	lipgloss.SetColorProfile(termenv.Ascii)
	// Without colors, as with NO_COLOR, the overview has no styles at all.
	if got := nameColors(msgs, "jens")["guest:anna"].Render("anna"); got != "anna" {
		t.Errorf("without colors: %q", got)
	}
}
