// Package safetext makes text from other people safe to print in a terminal: text that guests,
// other hosts or agents wrote, and that switchboard shows to someone else.
package safetext

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Line returns s as one line: every control character, C0, DEL and C1 alike, becomes a space.
// Invalid UTF-8 becomes U+FFFD. C1 characters matter, because some terminals take U+009B as the
// start of an escape sequence, as they take ESC [.
func Line(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, strings.ToValidUTF8(s, "�"))
}

// Text is Line for text of several lines: line breaks stay, a tab becomes a space, and every other
// control character is removed.
func Text(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r == '\n':
			return r
		case r == '\t':
			return ' '
		case unicode.IsControl(r):
			return -1
		}
		return r
	}, strings.ToValidUTF8(strings.ReplaceAll(s, "\r\n", "\n"), "�"))
}

// Clip cuts s to at most n bytes, at the start of a character, and marks the cut with "…".
func Clip(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n] + "…"
}
