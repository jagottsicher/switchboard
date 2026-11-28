package detect

import (
	"strings"
	"testing"
)

// FuzzDetect checks that no screen makes the detection panic, and that a waiting result with
// choices never offers an empty label.
func FuzzDetect(f *testing.F) {
	f.Add(" Do you want to proceed?\n ❯ 1. Yes\n   2. No\n")
	f.Add("esc to interrupt\n")
	f.Add("╭──╮\n│ > │\n╰──╯\n")
	f.Fuzz(func(t *testing.T, screen string) {
		r, ok := Detect(strings.Split(screen, "\n"))
		if !ok {
			return
		}
		for _, o := range r.Options {
			if strings.TrimSpace(o) == "" {
				t.Fatalf("empty choice in %+v", r)
			}
		}
	})
}
