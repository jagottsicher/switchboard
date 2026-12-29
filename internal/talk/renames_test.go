package talk

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestTeamsFollowRename(t *testing.T) {
	for _, tt := range []struct {
		name, old, new string
		members, want  []string
		running        []string
	}{
		{"by name", "1.api", "1.gateway", []string{"db", "api", "web"}, []string{"db", "gateway", "web"}, nil},
		{"by ID", "1.api", "1.gateway", []string{"1.api"}, []string{"gateway"}, nil},
		{"with this host", "1.api", "1.gateway", []string{"here:api", "there:api"}, []string{"gateway", "there:api"}, nil},
		{"not a member", "1.api", "1.gateway", []string{"web", "there:api"}, []string{"web", "there:api"}, nil},
		{"pattern stays", "1.api-1", "1.gateway", []string{"api-*", "web"}, []string{"api-*", "web", "gateway"}, nil},
		{"pattern still covers it", "1.api-1", "1.api-2", []string{"api-*"}, []string{"api-*"}, nil},
		{"covered by a pattern now", "1.web", "1.api-2", []string{"api-*", "web"}, []string{"api-*"}, nil},
		{"member already", "1.api", "1.gateway", []string{"api", "gateway"}, []string{"gateway"}, nil},
		{"another one has the old name", "1.api", "1.gateway", []string{"api", "web"}, []string{"api", "web", "gateway"}, []string{"2.api"}},
		{"special characters", "1.api", "1.a[b]*", []string{"api"}, []string{`a\[b]\*`}, nil},
		{"and back", "1.a[b]*", "1.api", []string{`a\[b]\*`}, []string{"api"}, nil},
		{"a name teams cannot use", "1.api", "1.a:b", []string{"api"}, []string{"api"}, nil},
	} {
		teams := &Teams{Self: "here", Teams: []Team{{Name: "shop", Allow: "talk", Members: slices.Clone(tt.members)}}}
		changed := teams.rename(tt.old, tt.new, append(tt.running, tt.new))
		if got := teams.Teams[0].Members; !slices.Equal(got, tt.want) || changed == slices.Equal(tt.members, tt.want) {
			t.Errorf("%s: %q, changed %v; want %q", tt.name, got, changed, tt.want)
		}
		if err := teams.Validate(); err != nil {
			t.Errorf("%s: %v", tt.name, err)
		}
	}
}

func TestTeamColorsStay(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	path, err := TeamsPath()
	if err != nil {
		t.Fatal(err)
	}
	var teams Teams
	for _, n := range []string{"shop", "ops", "watchers", "release"} {
		teams.Teams = append(teams.Teams, Team{Name: n, Allow: "talk"})
	}
	if err := SaveTeams(path, &teams); err != nil {
		t.Fatal(err)
	}
	// As written by a version that did not store colors.
	os.Remove(colorsPath(path))
	load := func() *Teams {
		t.Helper()
		got, err := LoadTeams(path)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	before := load().Colors()
	name := "shop"
	for _, next := range []string{"a-store", "z.store", "shop", "store"} {
		if _, err := RenameTeam(name, next); err != nil {
			t.Fatal(err)
		}
		name = next
		after := load().Colors()
		if after[name] != before["shop"] || after["ops"] != before["ops"] || after["watchers"] != before["watchers"] ||
			after["release"] != before["release"] || len(after) != 4 {
			t.Errorf("renamed to %s: %v, before %v", name, after, before)
		}
	}
	// A new team takes a free color, and one that goes leaves the others alone.
	l := load()
	l.Teams = append(slices.Delete(l.Teams, 0, 1), Team{Name: "shop", Allow: "see"}, Team{Name: "new", Allow: "see"})
	if err := SaveTeams(path, l); err != nil {
		t.Fatal(err)
	}
	after := load().Colors()
	seen := map[string]bool{}
	for team, c := range after {
		if seen[c] {
			t.Errorf("two teams are %s: %v", c, after)
		}
		seen[c] = true
		if b, ok := before[team]; ok && team != "shop" && b != c {
			t.Errorf("%s changed from %s to %s", team, b, c)
		}
	}
	// What the user writes counts; what is wrong there does not stop the teams.
	os.WriteFile(filepath.Join(filepath.Dir(path), "team-colors.toml"), []byte("ops = \"blue\"\nnew = \"plaid\"\nshop = 7\n"), 0o600)
	if c := load().Colors(); c["ops"] != "blue" || c["new"] == "blue" || len(c) != 5 {
		t.Errorf("edited: %v", c)
	}
	os.WriteFile(colorsPath(path), []byte("= broken"), 0o600)
	if c := load().Colors(); len(c) != 5 {
		t.Errorf("damaged: %v", c)
	}
}
