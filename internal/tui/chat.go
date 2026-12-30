package tui

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/cursor"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/jagottsicher/switchboard/internal/chat"
	"github.com/jagottsicher/switchboard/internal/guests"
	"github.com/jagottsicher/switchboard/internal/sessions"
)

// The chat between people is closed at first; the title and the rows of the sessions show
// how many messages are unread. c opens the room of the selected session beside the view of
// its screen, or in its place on a narrow terminal; C opens the rooms of two people.

// chatSplitWidth is the width from which the chat is shown beside the view of the session
// instead of in its place.
const chatSplitWidth = 120

// chatLoadMessages is how many messages of a room the overview reads.
const chatLoadMessages = 300

// namePalette colors the names of the writers of a room: muted, light colors for terminals with
// true color, the nearest of 256 colors, and the light basic colors for terminals with 16. The
// orange, green and blue of the statuses are left out, so that a name never looks like one. The
// set is the one breakthrough gives the authors of commits.
var namePalette = []lipgloss.CompleteColor{
	{TrueColor: "#f7a2a2", ANSI256: "217", ANSI: "9"},  // rose
	{TrueColor: "#bfbf0f", ANSI256: "142", ANSI: "11"}, // olive yellow
	{TrueColor: "#10cdcd", ANSI256: "44", ANSI: "14"},  // teal
	{TrueColor: "#cfa8f7", ANSI256: "183", ANSI: "13"}, // purple
	{TrueColor: "#85bdf5", ANSI256: "111", ANSI: "12"}, // light blue
	{TrueColor: "#f79dca", ANSI256: "218", ANSI: "13"}, // pink
	{TrueColor: "#11d472", ANSI256: "42", ANSI: "14"},  // green teal
	{TrueColor: "#b2b2f8", ANSI256: "147", ANSI: "12"}, // blue purple
}

// chatGuestNames returns the names of the guests of this machine, the people the owner can
// chat with directly. Swappable for tests.
var chatGuestNames = func() []string {
	path, err := guests.Path()
	if err != nil {
		return nil
	}
	f, err := guests.Load(path)
	if err != nil {
		return nil
	}
	var names []string
	for _, g := range f.Guests {
		names = append(names, g.Name)
	}
	return names
}

// chatPane is the state of the chat in the overview.
type chatPane struct {
	store *chat.Store
	me    string
	role  chat.Role
	// owner is the name of the owner, for a guest, who chats directly with the owner only.
	owner string

	open   bool
	focus  bool // the input has the keys
	direct bool // the rooms of two people instead of the room of the session
	peer   string
	people []string

	input  textinput.Model
	room   string // the room msgs belong to
	msgs   []chat.Msg
	scroll int // messages scrolled up
	// notice is what a command shows below the messages, until the next message or room.
	notice []string
	// confirmWipe is the room a first /wipe asked about; a second one wipes it.
	confirmWipe string

	unread  map[string]int
	changed time.Time // of the store, when it was last read
	seq     int       // number of the latest read
	// roomsKey stands for the rooms of the sessions of the latest read.
	roomsKey string
	applied  int // number of the latest read that was applied
}

func newChatInput() textinput.Model {
	in := textinput.New()
	in.Prompt = ""
	in.CharLimit = chat.MaxText
	// A static cursor, so that typing returns no blink commands.
	in.Cursor.SetMode(cursor.CursorStatic)
	return in
}

// SetChat makes the overview offer the chat of store, with me as the name of its user, who has
// the role role. For a guest, owner is the name of the owner of the machine.
func (m *Model) SetChat(store *chat.Store, me string, role chat.Role, owner string) {
	m.chat.store, m.chat.me, m.chat.role, m.chat.owner = store, me, role, owner
}

func (m Model) chatOn() bool { return m.chat.store != nil && m.chat.me != "" }

// chatRoom returns the room the chat shows now.
func (m Model) chatRoom() string {
	if m.chat.direct {
		if m.chat.peer == "" {
			return ""
		}
		return chat.DirectRoom(m.chat.me, m.chat.peer)
	}
	s, ok := m.current()
	if !ok || !m.chatSession(s) {
		return ""
	}
	return chat.SessionRoom(s.Key())
}

// chatSession reports whether s has a room the user may use: a session of this machine, which
// a guest must be allowed to see. The chat of another host is read by the guests of that host,
// so a room for its session here would reach nobody.
func (m Model) chatSession(s sessions.Info) bool {
	if s.Host != "" {
		return false
	}
	return m.guest == nil || m.access(s) >= guests.View
}

// chatAllowed returns the check whether the user may read and write a room now. For a guest it
// asks the shares again, which reads files, so it is only called in commands.
func (m Model) chatAllowed() func(room string) bool {
	if m.guest == nil {
		return func(string) bool { return true }
	}
	h, me, owner := m.guest.Host, m.chat.me, m.chat.owner
	return func(room string) bool {
		if key, ok := chat.Session(room); ok {
			return h.Access(key) >= guests.View
		}
		return owner != "" && room == chat.DirectRoom(me, owner)
	}
}

// chatSessionRooms returns the rooms of the sessions the user may see.
func (m Model) chatSessionRooms() []string {
	var rooms []string
	for _, s := range m.all {
		if m.chatSession(s) {
			rooms = append(rooms, chat.SessionRoom(s.Key()))
		}
	}
	// Sorted, so that sessions that only change their order give the same rooms.
	slices.Sort(rooms)
	return rooms
}

type (
	chatLoadedMsg struct {
		seq     int
		room    string
		msgs    []chat.Msg
		unread  map[string]int
		people  []string
		changed time.Time
		skipped bool
		err     error
	}
	chatPostedMsg struct {
		room, text string
		err        error
	}
)

// chatLoad reads the chat in the background: the messages of the room shown, which then count
// as read, the unread counts and the people to chat with. Unless force is set, it reads only
// when something was posted since the last read.
func (m *Model) chatLoad(force bool) tea.Cmd {
	if !m.chatOn() {
		return nil
	}
	m.chat.seq++
	seq, store, me, role, owner := m.chat.seq, m.chat.store, m.chat.me, m.chat.role, m.chat.owner
	last := m.chat.changed
	room := ""
	if m.chat.open {
		room = m.chatRoom()
	}
	rooms := m.chatSessionRooms()
	allowed := m.chatAllowed()
	// Sessions that came or went have rooms whose counts were not read yet.
	if key := strings.Join(rooms, "\n"); key != m.chat.roomsKey {
		m.chat.roomsKey, force = key, true
	}
	var online []string
	for _, p := range m.online {
		online = append(online, p.Guest)
	}
	return func() tea.Msg {
		changed := store.Changed()
		if !force && changed.Equal(last) {
			return chatLoadedMsg{seq: seq, skipped: true}
		}
		res := chatLoadedMsg{seq: seq, room: room, changed: changed}
		var people []string
		if role == chat.RoleGuest {
			if owner != "" {
				people = []string{owner}
				rooms = append(rooms, chat.DirectRoom(me, owner))
			}
		} else {
			people = append(chatGuestNames(), online...)
			all, err := store.Rooms()
			res.err = err
			for _, r := range all {
				if a, b, ok := chat.Members(r); ok && (a == me || b == me) {
					rooms = append(rooms, r)
					people = append(people, map[bool]string{true: b, false: a}[a == me])
				}
			}
		}
		slices.Sort(people)
		res.people = slices.DeleteFunc(slices.Compact(people), func(p string) bool { return p == "" || p == me })
		if room != "" && !allowed(room) {
			// The share was taken back since the list was read.
			res.room, room = "", ""
		}
		if room != "" {
			msgs, err := store.ReadFor(me, room, chatLoadMessages)
			if err != nil {
				res.err = err
			} else {
				res.msgs = msgs
				if len(msgs) > 0 {
					store.MarkRead(me, room, msgs[len(msgs)-1].ID)
				}
			}
		}
		unread, err := store.Unread(me, rooms)
		res.unread = unread
		if res.err == nil {
			res.err = err
		}
		return res
	}
}

// chatLoaded applies what chatLoad read.
func (m *Model) chatLoaded(msg chatLoadedMsg) {
	if msg.skipped || msg.seq <= m.chat.applied {
		return
	}
	m.chat.applied, m.chat.changed = msg.seq, msg.changed
	m.chat.unread, m.chat.people = msg.unread, msg.people
	if m.chat.direct && m.chat.peer == "" && len(msg.people) > 0 {
		m.chat.peer = msg.people[0]
	}
	if msg.room != "" && msg.room == m.chatRoom() {
		m.chat.room, m.chat.msgs = msg.room, msg.msgs
	}
	if msg.err != nil {
		m.setStatus("Chat: "+msg.err.Error(), true)
	}
}

// chatOpen opens the chat with the input focused: the room of the session, or with direct the
// rooms of two people.
func (m *Model) chatOpen(direct bool) tea.Cmd {
	if !m.chatOn() {
		return nil
	}
	if direct && len(m.chat.people) == 0 && m.chat.peer == "" {
		if m.guest != nil {
			m.setStatus("There is nobody to chat with directly.", true)
		} else {
			m.setStatus("No guests to chat with yet; add one with switchboard guest add.", true)
		}
		return nil
	}
	if !m.chat.open || m.chat.direct != direct {
		m.chat.msgs, m.chat.room, m.chat.scroll = nil, "", 0
	}
	m.chat.open, m.chat.direct, m.chat.focus = true, direct, true
	if direct && m.chat.peer == "" {
		m.chat.peer = m.chat.people[0]
	}
	m.mode = modeChat
	return tea.Batch(m.chat.input.Focus(), m.chatLoad(true))
}

// chatClose closes the chat; what was typed stays for the next time.
func (m *Model) chatClose() {
	m.chat.open, m.chat.focus = false, false
	m.chat.notice, m.chat.confirmWipe = nil, ""
	m.chat.input.Blur()
	if m.mode == modeChat {
		m.mode = modeList
	}
}

// chatRoomChanged reads the room of the newly selected session if the chat shows it.
func (m *Model) chatRoomChanged() tea.Cmd {
	if !m.chat.open || m.chat.direct {
		return nil
	}
	m.chat.msgs, m.chat.room, m.chat.scroll = nil, "", 0
	m.chat.notice, m.chat.confirmWipe = nil, ""
	return m.chatLoad(true)
}

// updateChat handles the keys while the chat input is focused. Every key that is not one of
// the few below goes to the input, so that typing can never answer a dialog, attach or quit.
// esc closes the chat at once; up and down select another session, whose room the chat follows.
func (m Model) updateChat(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyEsc:
		m.chatClose()
		return m, nil
	case tea.KeyUp, tea.KeyDown:
		return m.updateList(msg)
	case tea.KeyEnter:
		text := strings.TrimSpace(m.chat.input.Value())
		if text == "" {
			return m, nil
		}
		if strings.HasPrefix(text, "/") && !strings.HasPrefix(text, "//") {
			return m.chatRun(text)
		}
		// "//" sends a line that starts with "/".
		if strings.HasPrefix(text, "//") {
			text = text[1:]
		}
		m.chat.notice, m.chat.confirmWipe = nil, ""
		room := m.chatRoom()
		if room == "" {
			m.setStatus("There is no room to write to.", true)
			return m, nil
		}
		m.chat.input.Reset()
		m.chat.scroll = 0
		store, me, role, allowed := m.chat.store, m.chat.me, m.chat.role, m.chatAllowed()
		var audit func(room, text string)
		if m.guest != nil {
			audit = m.guest.Host.Chatted
		}
		return m, func() tea.Msg {
			if !allowed(room) {
				return chatPostedMsg{room: room, text: text, err: errors.New("you may no longer write in this room")}
			}
			_, err := store.Post(room, me, role, text)
			if err == nil && audit != nil {
				audit(room, text)
			}
			return chatPostedMsg{room: room, text: text, err: err}
		}
	case tea.KeyPgUp:
		m.chat.scroll = min(m.chat.scroll+5, max(len(m.chat.msgs)-1, 0))
		return m, nil
	case tea.KeyPgDown:
		m.chat.scroll = max(m.chat.scroll-5, 0)
		return m, nil
	case tea.KeyTab, tea.KeyShiftTab:
		if v := m.chat.input.Value(); msg.Type == tea.KeyTab && strings.HasPrefix(v, "/") && !strings.Contains(v, " ") {
			m.chatComplete()
			return m, nil
		}
		if m.chat.direct && len(m.chat.people) > 1 {
			i := slices.Index(m.chat.people, m.chat.peer)
			step := 1
			if msg.Type == tea.KeyShiftTab {
				step = len(m.chat.people) - 1
			}
			m.chat.peer = m.chat.people[(i+step+len(m.chat.people))%len(m.chat.people)]
			m.chat.msgs, m.chat.room, m.chat.scroll = nil, "", 0
			m.chat.notice, m.chat.confirmWipe = nil, ""
			return m, m.chatLoad(true)
		}
		return m, nil
	}
	var cmd tea.Cmd
	m.chat.input, cmd = m.chat.input.Update(msg)
	return m, cmd
}

// chatPosted handles the end of a post.
func (m *Model) chatPosted(msg chatPostedMsg) tea.Cmd {
	if msg.err != nil {
		m.setStatus("Not sent: "+msg.err.Error(), true)
		if m.chat.input.Value() == "" {
			m.chat.input.SetValue(msg.text)
			m.chat.input.CursorEnd()
		}
		return nil
	}
	return m.chatLoad(true)
}

// chatUnreadTotal returns the number of unread messages in all rooms.
func (m Model) chatUnreadTotal() int {
	n := 0
	for _, c := range m.chat.unread {
		n += c
	}
	return n
}

// chatTitle returns the hint of the title line, such as "chat 3", or "" if nothing is unread.
func (m Model) chatTitle() string {
	if n := m.chatUnreadTotal(); n > 0 {
		return styleKey.Render(fmt.Sprintf("chat %d", n)) + styleDim.Render(" (c)")
	}
	return ""
}

// lowerView draws the lower part of the overview: the view of the selected session, and the
// chat beside it or in its place when it is open. The teams pane takes the place of both.
func (m Model) lowerView(rows int) string {
	if m.mode == modeTeams || m.mode == modeTeamName || m.mode == modeTeamDelete {
		return m.teamsView(rows)
	}
	if !m.chat.open || rows <= 0 {
		return m.peekView(rows)
	}
	var b strings.Builder
	if m.width >= chatSplitWidth {
		cw := max(40, m.width*45/100)
		lw := m.width - cw - 1
		left := m
		left.width = lw
		peek := strings.Split(strings.TrimSuffix(left.peekView(rows), "\n"), "\n")
		lines := m.chatLines(rows, cw)
		for i := range rows {
			l := ""
			if i < len(peek) {
				l = peek[i]
			}
			sep := styleDim.Render("│")
			if i == 0 {
				sep = styleDim.Render("┬")
			}
			b.WriteString(pad(l, lw) + sep + lines[i] + "\n")
		}
		return b.String()
	}
	for _, l := range m.chatLines(rows, m.width) {
		b.WriteString(l + "\n")
	}
	return b.String()
}

// chatLines draws the chat as exactly rows lines of the given width: a title, the messages and
// the input line.
func (m Model) chatLines(rows, width int) []string {
	out := make([]string, rows)
	if rows <= 0 || width <= 0 {
		return out
	}
	room := m.chatRoom()
	title := styleDim.Render("── chat ")
	if m.chat.direct {
		var parts []string
		for _, p := range m.chat.people {
			label := "@" + p
			if p == m.chat.peer {
				label = styleSelected.Render(label)
			} else {
				label = styleDim.Render(label)
			}
			if n := m.chat.unread[chat.DirectRoom(m.chat.me, p)]; n > 0 && p != m.chat.peer {
				label += styleKey.Render(fmt.Sprintf(" +%d", n))
			}
			parts = append(parts, label)
		}
		title += strings.Join(parts, styleDim.Render(" · ")) + " "
	} else if s, ok := m.current(); ok {
		title += styleDim.Render("· "+m.displayKey(s)) + " "
	}
	out[0] = ansi.Truncate(title+styleDim.Render(strings.Repeat("─", max(width, 0))), width, "")
	if rows == 1 {
		return out
	}
	body := rows - 2
	var lines []string
	switch {
	case room == "" && !m.chat.direct:
		lines = []string{styleDim.Render("Chat is for the sessions of this machine that you may see.")}
	case room == "":
		lines = []string{styleDim.Render("Pick a person with tab.")}
	case m.chat.room != room:
		lines = []string{styleDim.Render("Reading the chat …")}
	case len(m.chat.msgs) == 0:
		lines = []string{styleDim.Render("No messages yet. Chat is for people; agents do not read it.")}
	default:
		msgs := m.chat.msgs[:len(m.chat.msgs)-min(m.chat.scroll, len(m.chat.msgs)-1)]
		colors := nameColors(m.chat.msgs, m.chat.me)
		for _, msg := range msgs {
			lines = append(lines, m.chatMessage(msg, colors, width)...)
		}
	}
	// Notices are wrapped, not cut, so that a path someone must find is shown whole.
	for _, l := range m.chat.notice {
		for _, w := range strings.Split(ansi.Hardwrap(l, width, true), "\n") {
			lines = append(lines, fit(styleDim.Render(w), width))
		}
	}
	if len(lines) > body {
		lines = lines[len(lines)-body:]
	}
	// The newest message is right above the input line, as in other chats.
	for i, l := range lines {
		out[1+body-len(lines)+i] = l
	}
	// The input line.
	switch {
	case m.chat.focus:
		prompt := "> "
		in := m.chat.input
		in.Width = max(width-len(prompt)-1, 1)
		out[rows-1] = fit(prompt+in.View(), width)
	case m.chat.scroll > 0:
		out[rows-1] = fit(styleDim.Render(fmt.Sprintf("%d messages up · pgdn back", m.chat.scroll)), width)
	default:
		out[rows-1] = fit(styleDim.Render("c write · esc close"), width)
	}
	return out
}

// nameColors assigns the colors of namePalette to the writers of msgs in the order of their
// first message, so that the people of one room get different colors as far as there are
// colors. Every name is bold as well, the user's own too, so that names stand out from the text.
func nameColors(msgs []chat.Msg, me string) map[string]lipgloss.Style {
	colors := map[string]lipgloss.Style{}
	for _, m := range msgs {
		k := string(m.Role) + ":" + m.From
		if _, ok := colors[k]; ok {
			continue
		}
		colors[k] = lipgloss.NewStyle().Bold(true).Foreground(namePalette[len(colors)%len(namePalette)])
	}
	return colors
}

// chatMessage draws one message, wrapped to width: the time, the name of the writer and the
// text; further lines are indented. The owner is marked for guests, so that no guest can pass
// as the owner.
func (m Model) chatMessage(msg chat.Msg, colors map[string]lipgloss.Style, width int) []string {
	name := msg.From
	style, ok := colors[string(msg.Role)+":"+msg.From]
	if !ok {
		style = styleSelected
	}
	head := style.Render(name)
	if msg.Role == chat.RoleOwner && m.chat.role == chat.RoleGuest {
		head += styleDim.Render(" (owner)")
	}
	text := msg.Text
	if msg.File != nil {
		file := fmt.Sprintf("file: %s (%s)", msg.File.Name, sizeText(msg.File.Size))
		if m.chatIsOwner() {
			file += " · /save " + msg.File.Name
		}
		text = styleDim.Render(file)
	}
	const indent = 6
	stamp := styleDim.Render(msg.Time.Local().Format("15:04")) + " "
	if msg.Event == chat.EventReset {
		return []string{fit(stamp+styleDim.Render(msg.From+" wiped the chat"), width)}
	}
	room := max(width-indent, 4)
	var out []string
	for i, para := range strings.Split(text, "\n") {
		content := para
		if i == 0 {
			content = head + ": " + para
		}
		for j, l := range strings.Split(ansi.Wrap(content, room, ""), "\n") {
			prefix := spaces(indent)
			if i == 0 && j == 0 {
				prefix = stamp
			}
			out = append(out, fit(prefix+l, width))
		}
	}
	return out
}

// sizeText returns a size in bytes for people.
func sizeText(n int64) string {
	switch {
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.1f KB", float64(n)/(1<<10))
	}
	return fmt.Sprintf("%d bytes", n)
}

// chatFooter returns the keys of the footer while the chat input is focused.
func (m Model) chatFooter() string {
	keys := [][2]string{{"esc", "close"}, {"enter", "send"}, {"/help", "commands"}, {"pgup/pgdn", "scroll"}}
	if !m.chat.direct {
		keys = append(keys, [2]string{"↑↓", "session"})
	}
	if m.chat.direct && len(m.chat.people) > 1 {
		keys = append(keys, [2]string{"tab", "person"})
	}
	var parts []string
	for _, k := range keys {
		parts = append(parts, styleKey.Render(k[0])+" "+styleDim.Render(k[1]))
	}
	style := styleDim
	if m.statusErr {
		style = styleError
	}
	return footerRule(strings.Join(parts, "  "), m.status, style, m.width)
}
