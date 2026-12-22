package tui

import (
	"testing"

	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/sessions"
	"github.com/jagottsicher/switchboard/internal/talk"
)

func infosByID(ids ...string) []sessions.Info {
	out := make([]sessions.Info, len(ids))
	for i, id := range ids {
		out[i] = sessions.Info{Session: screen.Session{ID: id}}
	}
	return out
}

func keys(infos []sessions.Info) []string {
	out := make([]string, len(infos))
	for i, info := range infos {
		out[i] = info.Key()
	}
	return out
}

func equal(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// Team a is s1,s2,s3; team b is s3,s5. s3 belongs to both, so the two teams merge into one block
// that also drags in s5; s4 and s6 are in no team and keep their place.
func teamsAB() *talk.Teams {
	return &talk.Teams{Teams: []talk.Team{
		{Name: "a", Members: []string{"s1", "s2", "s3"}},
		{Name: "b", Members: []string{"s3", "s5"}},
	}}
}

func TestGroupByTeamMergesOverlappingTeams(t *testing.T) {
	in := infosByID("s3", "s2", "s1", "s4", "s5", "s6")
	got := keys(groupByTeam(in, teamsAB()))
	want := []string{"s3", "s2", "s1", "s5", "s4", "s6"}
	if !equal(got, want) {
		t.Errorf("groupByTeam() = %v, want %v", got, want)
	}
}

func TestGroupByTeamNoTeams(t *testing.T) {
	in := infosByID("s1", "s2", "s3")
	if got := keys(groupByTeam(in, nil)); !equal(got, keys(in)) {
		t.Errorf("nil teams reordered: %v", got)
	}
	if got := keys(groupByTeam(in, &talk.Teams{})); !equal(got, keys(in)) {
		t.Errorf("empty teams reordered: %v", got)
	}
}

func TestBuildLanesSpansAndBlankRow(t *testing.T) {
	in := infosByID("s3", "s2", "s1", "s5", "s4")
	lanes := buildLanes(in, teamsAB())
	if lanes.width != 2 {
		t.Fatalf("width = %d, want 2", lanes.width)
	}
	if lanes.overflowAny {
		t.Error("two teams fit in two lanes, no overflow expected")
	}
	for col, g := range lanes.lanes[4] { // s4: in no team
		if g.glyph != "" {
			t.Errorf("s4's row should be blank, lane %d has %q", col, g.glyph)
		}
	}
	if lanes.lanes[0][0].glyph != "╭" {
		t.Errorf("team a's first row = %q, want ╭", lanes.lanes[0][0].glyph)
	}
	if lanes.lanes[2][0].glyph != "╰" {
		t.Errorf("team a's last row = %q, want ╰", lanes.lanes[2][0].glyph)
	}
	if lanes.lanes[2][1].glyph != "│" {
		t.Errorf("team b passes through s1's row as %q, want │", lanes.lanes[2][1].glyph)
	}
}

func TestBuildLanesOverflowBeyondCap(t *testing.T) {
	// maxLanes+1 teams, all sharing s0, so all their spans are open at once: one of them cannot
	// get a lane of its own.
	var teams talk.Teams
	ids := []string{"s0"}
	for i := range maxLanes + 1 {
		name := string(rune('a' + i))
		end := "end" + name
		teams.Teams = append(teams.Teams, talk.Team{Name: name, Members: []string{"s0", end}})
		ids = append(ids, end)
	}
	lanes := buildLanes(infosByID(ids...), &teams)
	if lanes.width != maxLanes {
		t.Fatalf("width = %d, want %d", lanes.width, maxLanes)
	}
	if !lanes.overflowAny {
		t.Error("expected overflow with more teams than lanes")
	}
}
