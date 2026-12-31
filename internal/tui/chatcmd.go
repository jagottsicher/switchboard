package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jagottsicher/switchboard/internal/chat"
	"github.com/jagottsicher/switchboard/internal/guests"
	"github.com/jagottsicher/switchboard/internal/mux"
	"github.com/jagottsicher/switchboard/internal/state"
)

// A line typed into the chat that starts with "/" is a command and is never sent; "//" sends
// the line with one "/" less. Commands that reach beyond the chat (files, wiping a room for
// everyone) are for the owner only: the overview of a guest runs as the owner's user, so a
// guest must never name a path or remove what others wrote.

// chatCommand is one command of the chat.
type chatCommand struct {
	name, args, help string
	owner            bool // for the owner only
}

var chatCommands = []chatCommand{
	{name: "help", help: "show these commands"},
	{name: "hide", help: "hide the messages from you; the others still see them"},
	{name: "who", help: "list who may read this room"},
	{name: "exit", help: "close the chat, as esc does"},
	{name: "wipe", help: "remove the messages and files of the room for everyone", owner: true},
	{name: "file", args: "PATH", help: "share a file", owner: true},
	{name: "save", args: "[NAME]", help: "save a shared file, the newest without NAME, in this directory", owner: true},
}

// chatViewers returns the guests who may see a session, read from the guests file. Swappable
// for tests.
var chatViewers = func() (func(session string) []string, error) {
	path, err := guests.Path()
	if err != nil {
		return nil, err
	}
	f, err := guests.Load(path)
	if err != nil {
		return nil, err
	}
	return func(session string) []string { return f.Viewers(session, mux.BackendOf(session)) }, nil
}

// chatAudit records in the guest log that the owner me wiped room for everyone. Swappable
// for tests.
var chatAudit = func(room, me string) {
	if dir, err := state.DefaultDir(); err == nil {
		guests.OpenLog(dir).Add(guests.Entry{Event: guests.EventChatReset, Session: room, Detail: "by " + me})
	}
}

// chatWorkDir returns the directory relative paths of /file and /save are taken from.
// Swappable for tests.
var chatWorkDir = os.Getwd

// chatDoneMsg ends a command of the chat that ran in the background.
type chatDoneMsg struct {
	room   string
	notice []string
	err    error
}

// chatIsOwner reports whether the user of the overview is the owner of the machine.
func (m Model) chatIsOwner() bool { return m.guest == nil && m.chat.role == chat.RoleOwner }

// chatAllowedCommands returns the commands the user may use.
func (m Model) chatAllowedCommands() []chatCommand {
	var out []chatCommand
	for _, c := range chatCommands {
		if !c.owner || m.chatIsOwner() {
			out = append(out, c)
		}
	}
	return out
}

// chatRun runs the command line line, which starts with "/". What the input holds stays there
// when the command is unknown or refused, so that a typo can be fixed.
func (m Model) chatRun(line string) (tea.Model, tea.Cmd) {
	name, arg, _ := strings.Cut(strings.TrimPrefix(line, "/"), " ")
	name, arg = strings.ToLower(name), strings.TrimSpace(arg)
	i := slices.IndexFunc(chatCommands, func(c chatCommand) bool { return c.name == name })
	if i < 0 {
		m.setStatus(fmt.Sprintf("Unknown command /%s; /help lists the commands.", name), true)
		return m, nil
	}
	c := chatCommands[i]
	if c.owner && !m.chatIsOwner() {
		m.setStatus(fmt.Sprintf("Only the owner of this machine can use /%s.", name), true)
		return m, nil
	}
	if name == "exit" {
		m.chat.input.Reset()
		m.setStatus("", false)
		m.chatClose()
		return m, nil
	}
	room := m.chatRoom()
	if room == "" && name != "help" {
		m.setStatus("There is no room here.", true)
		return m, nil
	}
	if name != "wipe" {
		m.chat.confirmWipe = ""
	}
	done := func(m Model, cmd tea.Cmd) (tea.Model, tea.Cmd) {
		m.chat.input.Reset()
		m.setStatus("", false)
		return m, cmd
	}
	store, me := m.chat.store, m.chat.me
	switch name {
	case "help":
		var lines []string
		for _, c := range m.chatAllowedCommands() {
			lines = append(lines, fmt.Sprintf("/%-13s %s", strings.TrimSpace(c.name+" "+c.args), c.help))
		}
		lines = append(lines, fmt.Sprintf("/%-13s %s", "/TEXT", "send TEXT starting with /"))
		m.chat.notice = lines
		return done(m, nil)
	case "hide":
		return done(m, func() tea.Msg {
			return chatDoneMsg{room: room, err: store.Clear(me, room),
				notice: []string{"Hidden from you; the others still see the messages."}}
		})
	case "who":
		online := map[string]bool{}
		for _, p := range m.online {
			online[p.Guest] = true
		}
		owner := me
		if !m.chatIsOwner() {
			owner = m.chat.owner
		}
		return done(m, func() tea.Msg {
			viewers, err := chatViewers()
			if err != nil {
				return chatDoneMsg{room: room, err: err}
			}
			lines := []string{"May read this room:"}
			for _, p := range chat.Readers(room, owner, viewers) {
				var marks []string
				if p == owner {
					marks = append(marks, "owner")
				}
				if p == me {
					marks = append(marks, "you")
				} else if online[p] {
					marks = append(marks, "online")
				}
				if len(marks) > 0 {
					p += " (" + strings.Join(marks, ", ") + ")"
				}
				lines = append(lines, "  "+p)
			}
			return chatDoneMsg{room: room, notice: lines}
		})
	case "wipe":
		if m.chat.confirmWipe != room {
			m.chat.confirmWipe = room
			m.chat.notice = []string{"This removes the messages and files of the room for everyone.",
				"Enter /wipe again to do it; anything else keeps the room."}
			return done(m, nil)
		}
		m.chat.confirmWipe = ""
		return done(m, func() tea.Msg {
			if _, err := store.Reset(room, me); err != nil {
				return chatDoneMsg{room: room, err: err}
			}
			chatAudit(room, me)
			return chatDoneMsg{room: room}
		})
	case "file":
		if arg == "" {
			m.setStatus("Name the file: /file PATH", true)
			return m, nil
		}
		return done(m, func() tea.Msg {
			path, err := chatPath(arg)
			if err != nil {
				return chatDoneMsg{room: room, err: err}
			}
			msg, err := store.PostFile(room, me, chat.RoleOwner, path)
			if err != nil {
				return chatDoneMsg{room: room, err: err}
			}
			store.MarkRead(me, room, msg.ID)
			return chatDoneMsg{room: room, notice: []string{"Shared " + msg.File.Name + "."}}
		})
	case "save":
		id, ok := chatFindFile(m.chat.msgs, arg)
		if !ok || m.chat.room != room {
			if arg == "" {
				m.setStatus("No file was shared in this room.", true)
			} else {
				m.setStatus(fmt.Sprintf("No file %q in this room.", arg), true)
			}
			return m, nil
		}
		return done(m, func() tea.Msg {
			dir, err := chatWorkDir()
			if err != nil {
				return chatDoneMsg{room: room, err: err}
			}
			path, err := store.Save(id, dir)
			if err != nil {
				return chatDoneMsg{room: room, err: err}
			}
			return chatDoneMsg{room: room, notice: []string{"Saved " + path + "."}}
		})
	}
	return m, nil
}

// chatPath returns the path typed for /file as an absolute path: "~" is the home directory,
// and a relative path is taken from the directory of the overview.
func chatPath(arg string) (string, error) {
	if arg == "~" || strings.HasPrefix(arg, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		arg = filepath.Join(home, strings.TrimPrefix(arg, "~"))
	}
	if !filepath.IsAbs(arg) {
		dir, err := chatWorkDir()
		if err != nil {
			return "", err
		}
		arg = filepath.Join(dir, arg)
	}
	return arg, nil
}

// chatFindFile returns the ID of the newest file of msgs whose name or ID is sel, or of the
// newest file if sel is empty.
func chatFindFile(msgs []chat.Msg, sel string) (string, bool) {
	for i := len(msgs) - 1; i >= 0; i-- {
		m := msgs[i]
		if m.File != nil && (sel == "" || m.File.Name == sel || m.ID == sel) {
			return m.ID, true
		}
	}
	return "", false
}

// chatDone applies the end of a command.
func (m *Model) chatDone(msg chatDoneMsg) tea.Cmd {
	if msg.err != nil {
		m.setStatus("Chat: "+msg.err.Error(), true)
		return nil
	}
	if msg.room == m.chatRoom() {
		m.chat.notice = msg.notice
	}
	// Hiding writes no room file, so a reload must not wait for one to change.
	return m.chatLoad(true)
}

// chatComplete completes the name of a command in the input; with several matches, it lists
// them.
func (m *Model) chatComplete() {
	prefix := strings.TrimPrefix(m.chat.input.Value(), "/")
	var names []string
	for _, c := range m.chatAllowedCommands() {
		if strings.HasPrefix(c.name, strings.ToLower(prefix)) {
			names = append(names, c.name)
		}
	}
	switch len(names) {
	case 0:
		m.setStatus(fmt.Sprintf("No command starts with /%s; /help lists them.", prefix), true)
	case 1:
		value := "/" + names[0]
		if c := chatCommands[slices.IndexFunc(chatCommands, func(c chatCommand) bool { return c.name == names[0] })]; c.args != "" {
			value += " "
		}
		m.chat.input.SetValue(value)
		m.chat.input.CursorEnd()
	default:
		m.chat.notice = []string{"/" + strings.Join(names, "  /")}
	}
}
