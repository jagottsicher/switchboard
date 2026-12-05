package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/jagottsicher/switchboard/internal/chat"
	"github.com/jagottsicher/switchboard/internal/guests"
)

// typeLine types text into the chat input and presses enter.
func typeLine(t *testing.T, m Model, text string) Model {
	t.Helper()
	m.chat.input.SetValue(text)
	m, cmd := update(t, m, key("enter"))
	return drain(t, m, cmd)
}

// flatChat returns the view as one line of words, so that wrapped text can be found.
func flatChat(m Model) string {
	return strings.Join(strings.Fields(strings.ReplaceAll(ansi.Strip(m.View()), "│", " ")), " ")
}

func openChat(t *testing.T, m Model) Model {
	t.Helper()
	m, cmd := update(t, m, key("c"))
	return drain(t, m, cmd)
}

func TestChatHelpUnknownAndSlashes(t *testing.T) {
	m, store := chatModel(t, 120)
	m = openChat(t, m)
	room := chat.SessionRoom("1.a")

	m = typeLine(t, m, "/help")
	v := ansi.Strip(m.View())
	for _, want := range []string{"/help", "/clear", "/who", "/reset", "/file PATH", "/save [NAME]", "//TEXT"} {
		if !strings.Contains(v, want) {
			t.Errorf("/help does not show %q:\n%s", want, v)
		}
	}
	if msgs, _ := store.Read(room, 0); len(msgs) != 0 {
		t.Errorf("/help was posted: %+v", msgs)
	}

	m = typeLine(t, m, "/hlep me")
	if !m.statusErr || !strings.Contains(m.status, "Unknown command /hlep") || m.chat.input.Value() != "/hlep me" {
		t.Errorf("unknown command: status %q, input %q", m.status, m.chat.input.Value())
	}
	if msgs, _ := store.Read(room, 0); len(msgs) != 0 {
		t.Errorf("an unknown command was posted: %+v", msgs)
	}

	m = typeLine(t, m, "//etc/hosts is the file")
	if msgs, _ := store.Read(room, 0); len(msgs) != 1 || msgs[0].Text != "/etc/hosts is the file" {
		t.Errorf("// posted %+v", msgs)
	}
	if len(m.chat.notice) != 0 {
		t.Errorf("a message did not end the notice: %q", m.chat.notice)
	}
}

func TestChatClearAndWho(t *testing.T) {
	m, store := chatModel(t, 120)
	room := chat.SessionRoom("1.a")
	store.Post(room, "anna", chat.RoleGuest, "old news")
	m = openChat(t, m)
	m.online = []guests.Presence{{Guest: "tom"}}

	m = typeLine(t, m, "/who")
	v := ansi.Strip(m.View())
	for _, want := range []string{"May read this room:", "jens (owner, you)", "anna", "tom (online)"} {
		if !strings.Contains(v, want) {
			t.Errorf("/who does not show %q:\n%s", want, v)
		}
	}

	m = typeLine(t, m, "/clear")
	v = ansi.Strip(m.View())
	if strings.Contains(v, "old news") || !strings.Contains(v, "Cleared for you") {
		t.Errorf("after /clear:\n%s", v)
	}
	if msgs, _ := store.ReadFor("anna", room, 0); len(msgs) != 1 {
		t.Errorf("/clear removed the message for anna too: %+v", msgs)
	}
}

func TestChatResetAsksFirst(t *testing.T) {
	m, store := chatModel(t, 120)
	room := chat.SessionRoom("1.a")
	store.Post(room, "anna", chat.RoleGuest, "keep me")
	var audited []string
	chatAudit = func(room, me string) { audited = append(audited, room+" "+me) }
	m = openChat(t, m)

	m = typeLine(t, m, "/reset")
	if msgs, _ := store.Read(room, 0); len(msgs) != 1 || !strings.Contains(ansi.Strip(m.View()), "/reset again") {
		t.Fatalf("the first /reset cleared or did not ask: %+v", msgs)
	}
	// Anything else in between keeps the room.
	m = typeLine(t, m, "/who")
	m = typeLine(t, m, "/reset")
	if msgs, _ := store.Read(room, 0); len(msgs) != 1 {
		t.Fatalf("/reset after another command cleared: %+v", msgs)
	}
	m = typeLine(t, m, "/reset")
	msgs, _ := store.Read(room, 0)
	if len(msgs) != 1 || msgs[0].Event != chat.EventReset {
		t.Fatalf("after the second /reset: %+v", msgs)
	}
	if v := ansi.Strip(m.View()); !strings.Contains(v, "jens cleared the chat") || strings.Contains(v, "keep me") {
		t.Errorf("view after reset:\n%s", v)
	}
	if len(audited) != 1 || audited[0] != room+" jens" {
		t.Errorf("audit %q", audited)
	}
}

func TestChatFileAndSave(t *testing.T) {
	m, store := chatModel(t, 120)
	room := chat.SessionRoom("1.a")
	work, _ := chatWorkDir()
	os.WriteFile(filepath.Join(work, "notes.txt"), []byte("notes"), 0o600)
	m = openChat(t, m)

	m = typeLine(t, m, "/file notes.txt")
	msgs, _ := store.Read(room, 0)
	if len(msgs) != 1 || msgs[0].File == nil || msgs[0].File.Name != "notes.txt" {
		t.Fatalf("/file posted %+v (status %q)", msgs, m.status)
	}
	if v := flatChat(m); !strings.Contains(v, "/save notes.txt") {
		t.Errorf("the file message does not say how to save it:\n%s", v)
	}

	os.Remove(filepath.Join(work, "notes.txt"))
	m = typeLine(t, m, "/save notes.txt")
	if data, err := os.ReadFile(filepath.Join(work, "notes.txt")); err != nil || string(data) != "notes" {
		t.Errorf("/save wrote %q, %v (status %q)", data, err, m.status)
	}
	if v := strings.ReplaceAll(flatChat(m), " ", ""); !strings.Contains(v, "Saved"+filepath.Join(work, "notes.txt")) {
		t.Errorf("/save does not report the path:\n%s", v)
	}
	// An existing file is never overwritten.
	m = typeLine(t, m, "/save")
	if !m.statusErr {
		t.Errorf("/save over an existing file: status %q", m.status)
	}
	m = typeLine(t, m, "/save other.txt")
	if !m.statusErr || !strings.Contains(m.status, "No file") {
		t.Errorf("/save of a missing file: status %q", m.status)
	}
	m = typeLine(t, m, "/file")
	if !m.statusErr {
		t.Errorf("/file without a path: status %q", m.status)
	}
}

func TestChatCompletesCommands(t *testing.T) {
	m, _ := chatModel(t, 120)
	m = openChat(t, m)
	for in, want := range map[string]string{"/re": "/reset", "/fi": "/file ", "/H": "/help"} {
		m.chat.input.SetValue(in)
		m, _ = update(t, m, tea.KeyMsg{Type: tea.KeyTab})
		if got := m.chat.input.Value(); got != want {
			t.Errorf("tab after %q gives %q, want %q", in, got, want)
		}
	}
	m.chat.input.SetValue("/")
	m, _ = update(t, m, tea.KeyMsg{Type: tea.KeyTab})
	if !strings.Contains(strings.Join(m.chat.notice, " "), "/save") {
		t.Errorf("tab after / lists %q", m.chat.notice)
	}
}

// A guest's overview runs as the owner's user: the guest must not name paths or clear a room
// for everyone.
func TestGuestCannotUseOwnerCommands(t *testing.T) {
	m, _, path := guestModelWithFile(t)
	store, _ := chat.Open(t.TempDir())
	m.SetChat(store, "anna", chat.RoleGuest, "jens")
	work := t.TempDir()
	origDir, origAudit := chatWorkDir, chatAudit
	chatWorkDir = func() (string, error) { return work, nil }
	chatAudit = func(room, me string) { t.Errorf("audit of a reset by %s", me) }
	t.Cleanup(func() { chatWorkDir, chatAudit = origDir, origAudit })
	_ = path
	room := chat.SessionRoom("1.view")
	store.Post(room, "jens", chat.RoleOwner, "stay")
	src := filepath.Join(work, "secret.txt")
	os.WriteFile(src, []byte("secret"), 0o600)
	shared, err := store.PostFile(room, "jens", chat.RoleOwner, src)
	if err != nil {
		t.Fatal(err)
	}
	os.Remove(src)
	m, cmd := update(t, m, key("c"))
	m = drain(t, m, cmd)
	if m.chatRoom() != room {
		t.Fatalf("room %q", m.chatRoom())
	}

	for _, line := range []string{"/reset", "/reset", "/file /etc/passwd", "/file " + src, "/save", "/save secret.txt"} {
		m = typeLine(t, m, line)
		if !m.statusErr || !strings.Contains(m.status, "Only the owner") {
			t.Errorf("%s: status %q", line, m.status)
		}
	}
	msgs, _ := store.Read(room, 0)
	if len(msgs) != 2 || msgs[0].Text != "stay" || msgs[1].ID != shared.ID {
		t.Errorf("the room changed: %+v", msgs)
	}
	if entries, _ := os.ReadDir(work); len(entries) != 0 {
		t.Errorf("files were written: %v", entries)
	}
	m = typeLine(t, m, "/help")
	v := ansi.Strip(m.View())
	if strings.Contains(v, "/reset") || strings.Contains(v, "/file") || strings.Contains(v, "/save") || !strings.Contains(v, "/clear") {
		t.Errorf("/help of a guest:\n%s", v)
	}
	if strings.Contains(v, "· /save") {
		t.Errorf("a guest is told to /save:\n%s", v)
	}
}

func TestChatExitClosesLikeEsc(t *testing.T) {
	m, store := chatModel(t, 120)
	m = openChat(t, m)
	m = typeLine(t, m, "/exit")
	if m.chat.open || m.mode != modeList || m.chat.input.Value() != "" {
		t.Errorf("after /exit: open %v mode %v input %q", m.chat.open, m.mode, m.chat.input.Value())
	}
	if msgs, _ := store.Read(chat.SessionRoom("1.a"), 0); len(msgs) != 0 {
		t.Errorf("/exit was posted: %+v", msgs)
	}
	// Also where there is no room, and for a guest.
	m.chat.direct = true
	m, cmd := update(t, m, key("C"))
	m = drain(t, m, cmd)
	m.chat.peer = ""
	m = typeLine(t, m, "/EXIT")
	if m.chat.open {
		t.Error("/EXIT without a room did not close the chat")
	}
}
