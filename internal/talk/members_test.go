package talk

import (
	"slices"
	"strings"
	"testing"

	"github.com/jagottsicher/switchboard/internal/screen"
)

func TestEntries(t *testing.T) {
	team := Team{Name: "shop", Members: []string{"api", "7.api", "api-*", `we\[b`, "box:api", "here:db", "x*"}}
	teams := &Teams{Teams: []Team{team}, Self: "here"}
	for addr, want := range map[string]string{
		"7.api":     "api,7.api|",
		"8.api":     "api|", // another session of the same name
		"1.api-v2":  "|api-*",
		"2.we[b":    `we\[b|`,
		"box:3.api": "box:api|",
		"off:3.api": "|",
		"4.db":      "here:db|",
		"here:4.db": "here:db|",
		"5.x*":      "|x*", // the member is a pattern, although it reads like the name
	} {
		own, patterns := teams.Entries(team, addr)
		if got := strings.Join(own, ",") + "|" + strings.Join(patterns, ","); got != want {
			t.Errorf("%s: %s, want %s", addr, got, want)
		}
	}
	for _, x := range [][3]string{{"", "1.api", "api"}, {"box", "2.web", "box:web"}, {"", "3.we[b*", `we\[b\*`}, {"", "4.a:b", ""}} {
		if got, err := MemberFor(x[0], x[1]); (err == nil) != (x[2] != "") || (err == nil && got != x[2]) {
			t.Errorf("MemberFor(%s, %s) = %q, %v", x[0], x[1], got, err)
		}
	}
}

func TestEditTeams(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	orig := ListSessions
	t.Cleanup(func() { ListSessions = orig })
	ListSessions = func() ([]screen.Session, error) { return nil, nil }
	edit := func(fn func(team *Team)) *Team {
		t.Helper()
		if err := EditTeams(func(t *Teams) error { fn(t.Find("shop")); return nil }); err != nil {
			t.Fatal(err)
		}
		now, err := CurrentTeams()
		if err != nil {
			t.Fatal(err)
		}
		return now.Find("shop")
	}
	if err := EditTeams(func(t *Teams) error {
		t.Teams = append(t.Teams, Team{Name: "shop", Allow: "talk"})
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if got := edit(func(x *Team) { x.Add("api", "web", "api") }); !slices.Equal(got.Members, []string{"api", "web"}) {
		t.Errorf("added: %v", got.Members)
	}
	// A team keeps existing without its last member.
	if got := edit(func(x *Team) {
		if x.Remove("ap") || !x.Remove("api", "web") {
			t.Error("Remove reports the wrong result")
		}
	}); got == nil || len(got.Members) != 0 {
		t.Errorf("emptied: %+v", got)
	}
}
