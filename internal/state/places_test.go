package state

import (
	"maps"
	"os"
	"testing"
)

func TestStartPlaces(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if p := s.StartPlaces(); len(p) != 0 {
		t.Errorf("at first: %v", p)
	}
	set := func(host, in string) {
		t.Helper()
		if err := s.SetStartPlace(host, in); err != nil {
			t.Fatal(err)
		}
	}
	set("", "screen")
	set("box", "screen")
	set("box", "tmux")
	// Another overview reads the same.
	again, err := Open(s.dir)
	if err != nil {
		t.Fatal(err)
	}
	if p := again.StartPlaces(); !maps.Equal(p, map[string]string{"": "screen", "box": "tmux"}) {
		t.Errorf("remembered %v", p)
	}
	for _, damaged := range []string{"{", "null", "[1]"} {
		if err := os.WriteFile(placesPath(s.dir), []byte(damaged), 0o600); err != nil {
			t.Fatal(err)
		}
		if p := s.StartPlaces(); p == nil || len(p) != 0 {
			t.Errorf("damaged %q: %v", damaged, p)
		}
		set("", "tmux")
		if p := s.StartPlaces(); p[""] != "tmux" {
			t.Errorf("after %q: %v", damaged, p)
		}
	}
}
