package tmux

import "testing"

func TestPlainSGR(t *testing.T) {
	for in, want := range map[string]string{
		"\x1b[31mred\x1b[39m plain":                                 "\x1b[31mred\x1b[39m plain",
		"see \x1b]8;;http://x.example\x1b\\link\x1b]8;;\x1b\\ here": "see link here",
		"\x0elqk\x0f box lqk":                                       "┌─┐ box lqk",
		"\x0ex\x1b[31mq\x1b[39m\x0f|":                               "│\x1b[31m─\x1b[39m|",
	} {
		if got := plainSGR(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}
