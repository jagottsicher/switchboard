package vterm

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func screenOf(cols, rows int, out string) *Screen {
	s := New(cols, rows)
	s.Write([]byte(out))
	return s
}

func plain(s *Screen) string {
	var b []string
	for _, l := range s.Lines() {
		b = append(b, ansi.Strip(l))
	}
	return strings.Join(b, "|")
}

func TestTextAndCursor(t *testing.T) {
	s := screenOf(10, 3, "hello\r\nworld\x1b[1;8Hx\x1b[3;2Hy")
	if got := plain(s); got != "hello  x|world| y" {
		t.Errorf("%q", got)
	}
	s = screenOf(5, 2, "abcdefg")
	if got := plain(s); got != "abcde|fg" {
		t.Errorf("wrap: %q", got)
	}
	s = screenOf(5, 2, "abc\x1b[2D\x1b[KZ")
	if got := plain(s); got != "aZ|" {
		t.Errorf("erase line: %q", got)
	}
}

func TestColors(t *testing.T) {
	s := screenOf(40, 1, "\x1b[31mred \x1b[1m\x1b[32mbold green \x1b[38;5;208morange\x1b[C\x1b[0mplain")
	line := s.Lines()[0]
	for _, want := range []string{"\x1b[38;5;1mred ", "\x1b[1;38;5;2mbold green ", "\x1b[1;38;5;208morange", "\x1b[0m plain"} {
		if !strings.Contains(line, want) {
			t.Errorf("line %q lacks %q", line, want)
		}
	}
	if ansi.Strip(line) != "red bold green orange plain" {
		t.Errorf("text %q", ansi.Strip(line))
	}
	rgb := screenOf(10, 1, "\x1b[48;2;1;2;3mX\x1b[49mY").Lines()[0]
	if !strings.Contains(rgb, "\x1b[48;2;1;2;3mX\x1b[0mY") {
		t.Errorf("rgb %q", rgb)
	}
}

func TestScrollingAndRegions(t *testing.T) {
	s := screenOf(3, 3, "a\r\nb\r\nc\r\nd")
	if got := plain(s); got != "b|c|d" {
		t.Errorf("scroll: %q", got)
	}
	// A scroll region keeps the first line in place.
	s = screenOf(3, 3, "top\x1b[2;3r\x1b[2;1Hb\r\nc\r\nd")
	if got := plain(s); got != "top|c|d" {
		t.Errorf("region: %q", got)
	}
	s = screenOf(3, 3, "a\r\nb\r\nc\x1b[1;1H\x1b[L")
	if got := plain(s); got != "|a|b" {
		t.Errorf("insert line: %q", got)
	}
	s = screenOf(3, 3, "a\r\nb\r\nc\x1b[1;1H\x1b[M")
	if got := plain(s); got != "b|c|" {
		t.Errorf("delete line: %q", got)
	}
	s = screenOf(5, 1, "abcde\x1b[1;2H\x1b[2P")
	if got := plain(s); got != "ade" {
		t.Errorf("delete chars: %q", got)
	}
	s = screenOf(5, 1, "abc\x1b[1;2H\x1b[2@")
	if got := plain(s); got != "a  bc" {
		t.Errorf("insert chars: %q", got)
	}
}

func TestWideCharsLineDrawingAndJunk(t *testing.T) {
	s := screenOf(6, 1, "日本x")
	if got := plain(s); got != "日本x" {
		t.Errorf("wide: %q", got)
	}
	s = screenOf(5, 1, "\x1b(0lqqk\x1b(B")
	if got := plain(s); got != "┌──┐" {
		t.Errorf("line drawing: %q", got)
	}
	s = screenOf(10, 1, "\x1b]0;title\x07ok\x1bP1$r\x1b\\!\x1b[?1049h\x1b[!p\x1b[22;0;0t")
	if got := plain(s); got != "" && !strings.HasPrefix(got, "ok") {
		t.Errorf("junk: %q", got)
	}
	s = screenOf(10, 1, "\x1b]0;title\x07ok")
	if got := plain(s); got != "ok" {
		t.Errorf("OSC: %q", got)
	}
}

// TestRealRedraw is what screen 4.09 sent when a display attached to a session.
func TestRealRedraw(t *testing.T) {
	out := "\x1b[!p\x1b[?3;4l\x1b[4l\x1b>\x1b[?1049h\x1b[22;0;0t\x1b[4l\x1b[?1h\x1b=\x1b[0m\x1b(B\x1b[1;24r" +
		"\x1b[H\x1b[2J\x1b[H\x1b[2Jbash-5.2$ /tmp/colors.sh\r\n\x1b[31mred \x1b[1m\x1b[32mbold green " +
		"\x1b[38;5;208morange\x1b[C\x1b[0mplain\r\nbash-5.2$\x1b[?2004h "
	s := screenOf(80, 24, out)
	lines := s.Lines()
	if ansi.Strip(lines[0]) != "bash-5.2$ /tmp/colors.sh" || ansi.Strip(lines[1]) != "red bold green orange plain" ||
		!strings.Contains(lines[1], "38;5;1m") || lines[3] != "" {
		t.Errorf("lines %q", lines[:4])
	}
}

func FuzzWrite(f *testing.F) {
	f.Add([]byte("\x1b[31mhi\x1b[2;3r\x1b[L\x1b[999;999H\x1b[50P\x1b[50@\x1b(0q"), 10, 3)
	f.Fuzz(func(t *testing.T, data []byte, cols, rows int) {
		if cols < 1 || cols > 300 || rows < 1 || rows > 100 {
			t.Skip()
		}
		s := New(cols, rows)
		s.Write(data)
		if len(s.Lines()) != rows {
			t.Fatal("wrong number of lines")
		}
		for _, l := range s.Lines() {
			if ansi.StringWidth(l) > cols {
				t.Fatalf("line wider than the screen: %q", l)
			}
		}
	})
}

func TestEscapeVariantsAreIgnored(t *testing.T) {
	cases := map[string]string{
		"escape with intermediate": "a\x1b%Gb\x1b#8c\x1b Fd",
		"CSI with > prefix":        "a\x1b[>4;1mb",
		"CSI with = prefix":        "a\x1b[=1cb",
		"CSI with intermediate":    "a\x1b[2 qb\x1b[!pc",
		"private SGR query":        "a\x1b[?4mb",
	}
	want := map[string]string{
		"escape with intermediate": "abcd",
		"CSI with > prefix":        "ab",
		"CSI with = prefix":        "ab",
		"CSI with intermediate":    "abc",
		"private SGR query":        "ab",
	}
	for name, in := range cases {
		s := screenOf(10, 1, in)
		if got := plain(s); got != want[name] {
			t.Errorf("%s: %q", name, got)
		}
		if strings.Contains(s.Lines()[0], "\x1b[4m") || strings.Contains(s.Lines()[0], ";4") {
			t.Errorf("%s: underline set: %q", name, s.Lines()[0])
		}
	}
}

func TestLineFeedEndsPendingWrap(t *testing.T) {
	// The line is full; LF moves down one line, and the next character must not wrap again.
	s := screenOf(3, 3, "abc\nd")
	if got := plain(s); got != "abc|  d|" {
		t.Errorf("%q", got)
	}
}

func TestRepeatAfterFullLine(t *testing.T) {
	s := screenOf(3, 2, "abc\x1b[2b")
	if got := plain(s); got != "abc|cc" {
		t.Errorf("%q", got)
	}
}

func TestColonColors(t *testing.T) {
	s := screenOf(5, 1, "\x1b[38:5:196ma\x1b[48:2::1:2:3mb\x1b[0;38:2:4:5:6mc")
	line := s.Lines()[0]
	for _, want := range []string{"38;5;196", "48;2;1;2;3", "38;2;4;5;6"} {
		if !strings.Contains(line, want) {
			t.Errorf("missing %s in %q", want, line)
		}
	}
}
