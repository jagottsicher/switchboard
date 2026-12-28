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

// palette are colors that nobody should mix up, not even in a lane one character wide or with a
// red-green color deficiency; TestPaletteIsDistinct measures it. So there are only seven of them,
// one per hue plus the neutral one, and no second blue, violet or turquoise. None is close to the
// orange and red that the overview uses for what needs attention.
//
// Each pair reads clearly on a dark terminal, with the Dark value, and on a light one, with the
// Light value; lipgloss tells the two cases apart on its own. A light background leaves no
// readable yellow, so purple takes its place there. All values are in the 256-color palette of
// xterm, so that terminals without true color show exactly these and do not merge two of them.
var palette = []lipgloss.AdaptiveColor{
	{Light: "#870087", Dark: "#FFFF00"}, // purple, yellow
	{Light: "#0000FF", Dark: "#5F87FF"}, // blue
	{Light: "#005F00", Dark: "#5FD700"}, // green
	{Light: "#FF00AF", Dark: "#D75FAF"}, // pink
	{Light: "#0087FF", Dark: "#00D7FF"}, // azure, cyan
	{Light: "#AF8700", Dark: "#AF8700"}, // ochre
	{Light: "#000000", Dark: "#FFFFFF"}, // black, white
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
