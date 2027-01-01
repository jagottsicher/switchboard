package paneview

import (
	"errors"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestKeysOfAView(t *testing.T) {
	for _, tt := range []struct {
		in   []string // as they arrive
		want string
		left bool
	}{
		{[]string{"abc\r"}, "abc\r", false},
		{[]string{"\x02", "d", "x"}, "", true},
		{[]string{"a\x02\x02b\x02cd"}, "a\x02bd", false},
		{[]string{"\x1b"}, "\x1b", false}, // Esc alone must not wait for more
		{[]string{"x\x1b[200~a\x02d\n\x1b[201~y"}, "x<a\x02d\n>y", false},
		{[]string{"\x1b[20", "0~p\x1b[2", "01~\r"}, "<p>\r", false},
		{[]string{"\x1b[20", "~"}, "\x1b[20~", false}, // F9
	} {
		var k keys
		got := ""
		var err error
		for _, in := range tt.in {
			var out []Chunk
			out, err = k.feed([]byte(in))
			for _, c := range out {
				if c.Paste {
					c.Text = "<" + c.Text + ">"
				}
				got += c.Text
			}
			if err != nil {
				break
			}
		}
		if got != tt.want || errors.Is(err, ErrDetached) != tt.left {
			t.Errorf("%q: %q, %v; want %q", tt.in, got, err, tt.want)
		}
	}
}

func TestFrame(t *testing.T) {
	s := Shot{Lines: []string{"0", "1", "2", "3", "\x1b[31mabcdefghij"}, Cols: 10, Rows: 5, X: 9, Y: 4, Cursor: true}
	text := func(cols, rows int) string { return ansi.Strip(s.frame("bot", cols, rows)) }
	if got := text(40, 6); !strings.HasPrefix(got, "0123abcdefghij") || !strings.Contains(got, "bot · Ctrl-b d: back") {
		t.Errorf("%q", got)
	}
	// Too small: the part with the cursor, on a terminal that is not written past its edges.
	if got := text(6, 3); !strings.HasPrefix(got, "efghij") || strings.Contains(got, "0") {
		t.Errorf("small: %q", got)
	}
	s.Y, s.X = 0, 0
	if got := text(40, 3); !strings.HasPrefix(got, "01") {
		t.Errorf("cursor at the top: %q", got)
	}
}
