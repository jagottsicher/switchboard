package talk

import (
	"bytes"
	"hash/fnv"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"
)

// ColorNames are the colors a team can have. Package teamcolor has the colors themselves, in the
// same order. The first ones are the easiest to tell apart, see firstColors.
var ColorNames = []string{"indigo", "rust", "emerald", "pink", "violet", "graphite",
	"blue", "green", "ruby", "petrol", "olive", "magenta", "brick", "slate", "purple", "mauve"}

// firstColors is how many of ColorNames are given to teams first, as long as there are any left.
const firstColors = 6

// oldColors are the names of colors before version 0.21.5, which differed between dark and light
// terminals, and what became of them. No two became the same.
var oldColors = map[string]string{"yellow": "olive", "cyan": "petrol", "ochre": "rust", "white": "indigo",
	"rose": "ruby", "mint": "purple", "peach": "mauve", "gray": "graphite", "steel": "slate"}

var colorsHeader = "# The color of each team in the overview:\n" +
	"# " + strings.Join(ColorNames[:firstColors], ", ") + ",\n" +
	"# " + strings.Join(ColorNames[firstColors:], ", ") + ".\n" +
	"# Switchboard keeps this list, so that a team is recognized by its color; you may change it.\n\n"

// colorsPath is the file with the colors of the teams in the file teamsPath. They have a file of
// their own because LoadTeams refuses settings it does not know, also in the older versions of
// switchboard that may still run in the sessions of the agents.
func colorsPath(teamsPath string) string {
	return filepath.Join(filepath.Dir(teamsPath), "team-colors.toml")
}

// loadColors reads the colors stored for teams. What is missing or damaged is assigned anew: a
// color is no reason to refuse the teams.
func loadColors(teamsPath string) map[string]string {
	var raw map[string]any
	if _, err := toml.DecodeFile(colorsPath(teamsPath), &raw); err != nil {
		return nil
	}
	colors := map[string]string{}
	for team, v := range raw {
		c, _ := v.(string)
		if now, ok := oldColors[c]; ok {
			c = now
		}
		if slices.Contains(ColorNames, c) {
			colors[team] = c
		}
	}
	return colors
}

// Colors returns the color of every team, one of ColorNames. Teams keep the color they have; the
// others, sorted by name, take the one their name hashes to, or the next free one, first among
// firstColors and then among the rest. With more teams than colors, some share one.
func (t *Teams) Colors() map[string]string {
	colors := make(map[string]string, len(t.Teams))
	taken := map[string]bool{}
	var names []string
	for _, team := range t.Teams {
		if c, ok := t.colors[team.Name]; ok {
			colors[team.Name], taken[c] = c, true
		} else {
			names = append(names, team.Name)
		}
	}
	slices.Sort(names)
	for _, name := range names {
		c := freeColor(name, taken)
		colors[name], taken[c] = c, true
	}
	return colors
}

func freeColor(team string, taken map[string]bool) string {
	h := fnv.New32a()
	h.Write([]byte(team))
	for _, group := range [][]string{ColorNames[:firstColors], ColorNames[firstColors:]} {
		n := len(group)
		start := int(h.Sum32() % uint32(n))
		for i := range n {
			if c := group[(start+i)%n]; !taken[c] {
				return c
			}
		}
	}
	return ColorNames[h.Sum32()%uint32(len(ColorNames))]
}

// saveColors stores the colors of all teams next to the file teamsPath.
func (t *Teams) saveColors(teamsPath string) error {
	colors := t.Colors()
	if maps.Equal(colors, loadColors(teamsPath)) {
		return nil
	}
	var buf bytes.Buffer
	buf.WriteString(colorsHeader)
	if err := toml.NewEncoder(&buf).Encode(colors); err != nil {
		return err
	}
	return writeFile(colorsPath(teamsPath), buf.Bytes())
}
