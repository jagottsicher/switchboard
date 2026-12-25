package tui

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/jagottsicher/switchboard/internal/state"
)

func TestWrapLine(t *testing.T) {
	for _, c := range []struct {
		in    string
		width int
		want  []string
	}{
		{"short", 10, []string{"short"}},
		{"", 10, []string{""}},
		{"abcdefghij", 4, []string{"abcd", "efgh", "ij"}},
		{"ab  cdef", 4, []string{"ab  ", "cdef"}},
		{"padded      ", 8, []string{"padded"}},
		{"äöüäöü", 6, []string{"äöüäöü"}},
		{"日本語", 5, []string{"日本", "語"}},
		{"──────────", 4, []string{"────"}},
		{"╭────────╮", 4, []string{"╭───"}},
		{"abc", 0, []string{""}},
	} {
		if got := wrapLine(c.in, c.width); !reflect.DeepEqual(got, c.want) {
			t.Errorf("wrapLine(%q, %d) = %q, want %q", c.in, c.width, got, c.want)
		}
	}
}

func TestWrapColored(t *testing.T) {
	// Every row carries the colors that were set before it, and none that were reset.
	got := wrapColored("\x1b[31mabcdef\x1b[0mgh\x1b[44m      ", 3)
	if len(got) != 3 {
		t.Fatalf("rows = %q", got)
	}
	for i, want := range []string{"abc", "def", "gh"} {
		if ansi.Strip(got[i]) != want || !strings.HasSuffix(got[i], "\x1b[0m") {
			t.Errorf("row %d = %q, want %q", i, got[i], want)
		}
	}
	if !strings.HasPrefix(got[1], "\x1b[31m") || strings.HasPrefix(got[2], "\x1b[31m") {
		t.Errorf("colors not carried over: %q", got)
	}
	if got := wrapColored("\x1b[2m────────\x1b[0m", 3); len(got) != 1 || ansi.Strip(got[0]) != "───" {
		t.Errorf("rule = %q", got)
	}
}

// TestWideScreenIsWrapped: the text of a session wider than the overview is shown completely,
// follows the bottom, and can be scrolled up to its first row.
func TestWideScreenIsWrapped(t *testing.T) {
	setup(t)
	m := loaded(t, "", agent("1.a", state.StatusIdle, ""))
	var lines []string
	for i := 1; i <= 50; i++ {
		lines = append(lines, fmt.Sprintf("start %02d %s end %02d", i, strings.Repeat("x", m.width), i))
	}
	m, _ = update(t, m, peekMsg{id: "1.a", seq: m.peek.seq, lines: lines})
	if v := m.View(); !strings.Contains(v, "end 50") || strings.Count(v, "\n") >= m.height {
		t.Errorf("the end of the wide lines is missing, or the view is too high:\n%s", v)
	}
	for range 100 {
		m, _ = update(t, m, tea.KeyMsg{Type: tea.KeyPgUp})
	}
	if v := m.View(); !strings.Contains(v, "start 01") {
		t.Errorf("the first row cannot be reached:\n%s", v)
	}
	// In a wider terminal the lines need fewer rows; the view stays filled.
	m, _ = update(t, m, tea.WindowSizeMsg{Width: 3 * m.width, Height: m.height})
	if v := m.View(); !strings.Contains(v, "start 01") {
		t.Errorf("the view is empty after widening:\n%s", v)
	}
	// The colored screen is wrapped as well.
	m.peek.scroll, m.width = 0, 40
	m.peek.colored = []string{"\x1b[31m" + strings.Repeat("y", 60) + "tail"}
	if v := ansi.Strip(m.View()); !strings.Contains(v, "tail") {
		t.Errorf("the colored line is cut:\n%s", v)
	}
}
