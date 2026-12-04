package safetext

import "testing"

func TestLine(t *testing.T) {
	for in, want := range map[string]string{
		"plain":              "plain",
		"a\x1b[31mb":         "a [31mb",
		"a\nb\tc\rd":         "a b c d",
		"x\u009b31my\u0085z": "x 31my z",
		"del\x7f":            "del ",
		"bad \xff":           "bad �",
		"ümlaut and 日本":      "ümlaut and 日本",
	} {
		if got := Line(in); got != want {
			t.Errorf("Line(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestText(t *testing.T) {
	for in, want := range map[string]string{
		"two\nlines":           "two\nlines",
		"crlf\r\nline":         "crlf\nline",
		"tab\there":            "tab here",
		"esc\x1b[2Jgone":       "esc[2Jgone",
		"c1\u009b2Jgone\u0007": "c12Jgone",
		"bad \xff":             "bad �",
	} {
		if got := Text(in); got != want {
			t.Errorf("Text(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestClipKeepsCharactersWhole(t *testing.T) {
	if got := Clip("äöü", 3); got != "ä…" {
		t.Errorf("Clip = %q", got)
	}
	if got := Clip("short", 10); got != "short" {
		t.Errorf("Clip = %q", got)
	}
	if got := Clip("日本語", 4); got != "日…" {
		t.Errorf("Clip = %q", got)
	}
}
