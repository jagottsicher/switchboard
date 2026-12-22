package teamcolor

import (
	"testing"

	"github.com/jagottsicher/switchboard/internal/talk"
)

func TestColorsStableAndDistinct(t *testing.T) {
	t1 := &talk.Teams{Teams: []talk.Team{{Name: "shop"}, {Name: "ops"}, {Name: "watchers"}}}
	colors := Colors(t1)
	if len(colors) != 3 {
		t.Fatalf("got %d colors, want 3", len(colors))
	}
	if colors["shop"] == colors["ops"] || colors["shop"] == colors["watchers"] || colors["ops"] == colors["watchers"] {
		t.Error("distinct teams got the same color")
	}

	// Adding a team must not change the colors already handed out.
	t2 := &talk.Teams{Teams: []talk.Team{{Name: "shop"}, {Name: "ops"}, {Name: "watchers"}, {Name: "release"}}}
	colors2 := Colors(t2)
	for _, name := range []string{"shop", "ops", "watchers"} {
		if colors2[name] != colors[name] {
			t.Errorf("%s changed color after a team was added", name)
		}
	}

	if Colors(nil) != nil {
		t.Error("Colors(nil) should be nil")
	}
}

func TestColorsBeyondPalette(t *testing.T) {
	// More teams than the palette has: every team still gets a color, even if some repeat.
	var teams []talk.Team
	for i := 0; i < len(palette)*3; i++ {
		teams = append(teams, talk.Team{Name: string(rune('a' + i))})
	}
	colors := Colors(&talk.Teams{Teams: teams})
	if len(colors) != len(teams) {
		t.Fatalf("got %d colors, want %d", len(colors), len(teams))
	}
}
