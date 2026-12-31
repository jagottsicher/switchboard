package talk

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestOldColorNames(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "teams.toml")
	old := []string{"yellow", "blue", "green", "pink", "cyan", "ochre", "white", "violet", "emerald", "magenta",
		"rose", "mint", "peach", "gray", "steel", "brick"}
	var file string
	teams := &Teams{}
	for _, c := range old {
		file += "team-" + c + " = \"" + c + "\"\n"
		teams.Teams = append(teams.Teams, Team{Name: "team-" + c, Allow: "see"})
	}
	if err := os.WriteFile(colorsPath(p), []byte(file+"bad = \"plaid\"\nworse = 7\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := SaveTeams(p, &Teams{Teams: teams.Teams, colors: loadColors(p)}); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadTeams(p)
	if err != nil {
		t.Fatal(err)
	}
	used := map[string]string{}
	for team, c := range loaded.Colors() {
		if other, ok := used[c]; ok || !slices.Contains(ColorNames, c) {
			t.Errorf("%s got %q, like %q", team, c, other)
		}
		used[c] = team
	}
	if len(used) != 16 || used["blue"] != "team-blue" || used["olive"] != "team-yellow" {
		t.Errorf("colors: %v", used)
	}
}
