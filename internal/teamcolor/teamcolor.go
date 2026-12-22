// Package teamcolor picks a color for each team of switchboard team, so that the same color means
// the same team both in the lanes of the overview and behind its name in switchboard team's
// listing.
package teamcolor

import (
	"hash/fnv"
	"slices"

	"github.com/charmbracelet/lipgloss"

	"github.com/jagottsicher/switchboard/internal/talk"
)

// palette are hand-picked hues, clear of the status colors (208, 39, 34, 1) and the git colors
// (141, 214) of the overview, so a lane is never mistaken for one of those. Each pair reads
// clearly on a dark terminal, with the Dark value, light and saturated, and on a light one, with
// the Light value, deep and saturated; lipgloss tells the two cases apart on its own.
var palette = []lipgloss.AdaptiveColor{
	{Light: "#6D28D9", Dark: "#A78BFA"}, // violet
	{Light: "#0F766E", Dark: "#2DD4BF"}, // teal
	{Light: "#BE185D", Dark: "#F472B6"}, // magenta
	{Light: "#92400E", Dark: "#FBBF24"}, // amber
	{Light: "#0369A1", Dark: "#38BDF8"}, // sky
	{Light: "#4D7C0F", Dark: "#A3E635"}, // lime
	{Light: "#3730A3", Dark: "#818CF8"}, // indigo
	{Light: "#155E75", Dark: "#22D3EE"}, // cyan
}

// badgeText is the foreground for a name painted on its team color: white on the deep Light
// variant, black on the bright Dark variant, whichever lipgloss resolves as the background.
var badgeText = lipgloss.AdaptiveColor{Light: "#FFFFFF", Dark: "#000000"}

// Colors maps every team of t to a color. It is computed over every team, not only the ones
// currently shown, so that filtering or scrolling never recolors a team already on screen: teams
// are sorted by name, each hashed into the palette, probing forward on a collision. Past the size
// of the palette, teams share colors; with the lanes capped at a handful at a time, that is only
// ever visible for teams that are never shown together.
func Colors(t *talk.Teams) map[string]lipgloss.AdaptiveColor {
	if t == nil {
		return nil
	}
	names := make([]string, 0, len(t.Teams))
	for _, team := range t.Teams {
		names = append(names, team.Name)
	}
	slices.Sort(names)
	taken := make([]bool, len(palette))
	colors := make(map[string]lipgloss.AdaptiveColor, len(names))
	for _, name := range names {
		h := fnv.New32a()
		h.Write([]byte(name))
		i := int(h.Sum32() % uint32(len(palette)))
		for j := 0; j < len(palette) && taken[i]; j++ {
			i = (i + 1) % len(palette)
		}
		taken[i] = true
		colors[name] = palette[i]
	}
	return colors
}

// Lane renders a box-drawing glyph for a team's lane in color c.
func Lane(c lipgloss.AdaptiveColor, glyph string) string {
	return lipgloss.NewStyle().Foreground(c).Render(glyph)
}

// Badge renders name on a background of color c, for switchboard team's listing.
func Badge(c lipgloss.AdaptiveColor, name string) string {
	return lipgloss.NewStyle().Background(c).Foreground(badgeText).Bold(true).Render(name)
}
