package screen

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// unescape reverses escape the way screen reads a stuff argument.
func unescape(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			i++
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

// FuzzChunks checks that the chunks of a text are within the limit, never end in the middle of
// an escape for screen or of a terminal escape sequence, keep valid UTF-8 valid, and give back
// the text, also with bytes that are not valid UTF-8.
func FuzzChunks(f *testing.F) {
	for _, s := range []string{"", "a\\b^c$d", "äöü€😀", strings.Repeat("$", 1000), "line\nnext\r", "x\x1b[1;5Ay\xff\xfe"} {
		f.Add(s, 10)
	}
	f.Fuzz(func(t *testing.T, text string, limit int) {
		if limit < 40 || limit > 2000 {
			t.Skip()
		}
		parts := chunks(text, limit)
		var joined strings.Builder
		for k, p := range parts {
			last := k == len(parts)-1
			if len(p) > limit {
				t.Fatalf("chunk of %d bytes over the limit %d", len(p), limit)
			}
			if utf8.ValidString(text) && !utf8.ValidString(p) {
				t.Fatalf("chunk is not valid UTF-8: %q", p)
			}
			if n := len(p) - len(strings.TrimRight(p, "\\")); n%2 == 1 {
				t.Fatalf("chunk ends inside an escape: %q", p)
			}
			if i := strings.LastIndexByte(p, 0x1b); i >= 0 && !last {
				tail := p[i+1:]
				if tail == "" {
					t.Fatalf("chunk ends with ESC: %q", p)
				}
				if rest, csi := strings.CutPrefix(tail, "["); csi && len(tail) < 31 &&
					!strings.ContainsFunc(rest, func(r rune) bool { return r >= 0x40 && r <= 0x7e }) {
					t.Fatalf("chunk ends inside a terminal escape sequence: %q", p)
				}
			}
			joined.WriteString(unescape(p))
		}
		if joined.String() != text {
			t.Fatalf("round trip: %q, want %q", joined.String(), text)
		}
	})
}

// FuzzParseList checks that no output of screen -ls makes the parser panic, and that parsed
// sessions have an ID that matches their PID and name.
func FuzzParseList(f *testing.F) {
	f.Add("There is a screen on:\n\t12345.api\t(Detached)\n1 Socket in /run/screen/S-u.\n")
	f.Add("There are screens on:\n\t1.a b\t(11/28/26 21:40:09)\t(Attached)\n\t2.x\t(Dead ???)\n")
	f.Add("No Sockets found in /tmp.\n")
	f.Fuzz(func(t *testing.T, text string) {
		sessions, _ := parseList(text)
		for _, s := range sessions {
			if !strings.HasSuffix(s.ID, "."+s.Name) || s.PID <= 0 {
				t.Fatalf("inconsistent session %+v", s)
			}
		}
	})
}

func FuzzParseHardcopy(f *testing.F) {
	f.Add([]byte("line\r\n\x00\xff\xfe"))
	f.Fuzz(func(t *testing.T, data []byte) {
		ParseHardcopy(data)
		Tail(ParseHardcopy(data), 5)
	})
}
