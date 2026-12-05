//go:build demo

package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/jagottsicher/switchboard/internal/chat"
	"github.com/jagottsicher/switchboard/internal/guests"
)

// TestDemoChat renders docs/images/chat-demo.svg: the owner dev and the guests anna and bob,
// all connected, talk in the room of a session while its agent works. With DEMO_GIF=FILE, it
// also writes the frames as cells to FILE, from which scripts/chat-demo-gif.sh makes the GIF.
func TestDemoChat(t *testing.T) {
	demoSetup(t, animCols, animRows)
	onlineGuests = func() []guests.Presence {
		return []guests.Presence{{Guest: "anna", Session: "payment-gateway"}, {Guest: "bob", Session: "payment-gateway"}}
	}
	origViewers := chatViewers
	chatViewers = func() (func(string) []string, error) {
		return func(string) []string { return []string{"anna", "bob"} }, nil
	}
	t.Cleanup(func() { chatViewers = origViewers })
	m := demoModel(t, animCols, animRows)
	store := m.chat.store
	var frames []frame
	snap := func(d time.Duration) { frames = append(frames, frame{m.View(), d}) }
	press := func(msg tea.KeyMsg, d time.Duration) {
		var cmd tea.Cmd
		m, cmd = update(t, m, msg)
		settleDemo(t, &m, cmd)
		snap(d)
	}
	key := func(k string) tea.KeyMsg {
		switch k {
		case "enter":
			return tea.KeyMsg{Type: tea.KeyEnter}
		case "esc":
			return tea.KeyMsg{Type: tea.KeyEsc}
		case "down":
			return tea.KeyMsg{Type: tea.KeyDown}
		case "up":
			return tea.KeyMsg{Type: tea.KeyUp}
		}
		return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
	}
	typing := func(text string, last time.Duration) {
		words := strings.SplitAfter(text, " ")
		for i := 0; i < len(words); i += 2 {
			for _, r := range strings.Join(words[i:min(i+2, len(words))], "") {
				var cmd tea.Cmd
				m, cmd = update(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
				settleDemo(t, &m, cmd)
			}
			snap(220 * time.Millisecond)
		}
		frames[len(frames)-1].dur = last
	}
	goTo := func(want string, d time.Duration) {
		for range len(m.visible) {
			if s, _ := m.current(); s.Key() == want {
				break
			}
			idx := -1
			for i, v := range m.visible {
				if v.Key() == want {
					idx = i
				}
			}
			if idx < 0 {
				t.Fatalf("%s is not in the list", want)
			}
			if idx > m.cursor {
				press(key("down"), 120*time.Millisecond)
			} else {
				press(key("up"), 120*time.Millisecond)
			}
		}
		if s, _ := m.current(); s.Key() != want {
			t.Fatalf("selected %s, want %s", s.Key(), want)
		}
		frames[len(frames)-1].dur = d
	}
	// says lets a guest write in the room, as the guest server would, and the overview read it.
	says := func(who, text string, d time.Duration) {
		room := m.chatRoom()
		if _, err := store.Post(room, who, chat.RoleGuest, text); err != nil {
			t.Fatal(err)
		}
		settleDemo(t, &m, m.chatLoad(true))
		snap(d)
	}

	settleDemo(t, &m, m.refreshAll())
	settleDemo(t, &m, m.onlineCmd())
	settleDemo(t, &m, m.chatLoad(false))
	settleDemo(t, &m, m.startPeek())
	snap(3 * time.Second)

	// A look at a shell and at an agent at work in a feature branch.
	goTo("40011.notes", 2500*time.Millisecond)
	goTo("52310.payment-gateway", 3*time.Second)

	// The chat of the session opens beside its screen.
	press(key("c"), 2*time.Second)
	typing("Whose agent keeps writing to my feature branch? Hold your horses a bit. :)", 800*time.Millisecond)
	press(key("enter"), 2500*time.Millisecond)
	says("bob", "Not my fault your agents are so slow. ;)", 3*time.Second)
	says("anna", "Whoever commits last has to merge!", 3500*time.Millisecond)
	typing("/who", 600*time.Millisecond)
	press(key("enter"), 4*time.Second)
	typing("Deal. And the slowest agent buys the coffee.", 800*time.Millisecond)
	press(key("enter"), 3*time.Second)
	says("bob", "Mine is still compiling. Black, no sugar.", 4*time.Second)
	typing("/exit", 600*time.Millisecond)
	press(key("enter"), 3*time.Second)

	for i, f := range frames {
		v := ansi.Strip(f.view)
		for _, bad := range []string{" failed: ", "unknown host", "Reading the screen", "Reading the chat", "Chat:",
			"Not sent", "Unknown command", "Only the owner", "cannot be read"} {
			if strings.Contains(v, bad) {
				t.Fatalf("frame %d shows %q:\n%s", i, bad, v)
			}
		}
	}
	svg := renderSVG(frames, "switchboard chat demo", animCols, animRows)
	path := filepath.Join("..", "..", "docs", "images", "chat-demo.svg")
	if err := os.WriteFile(path, []byte(svg), 0o644); err != nil {
		t.Fatal(err)
	}
	if out := os.Getenv("DEMO_GIF"); out != "" {
		if err := writeCells(out, frames, animCols, animRows); err != nil {
			t.Fatal(err)
		}
	}
	t.Logf("wrote %s: %d frames, %d bytes", path, len(frames), len(svg))
}
