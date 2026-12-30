// Package teamcolor picks a color for each team of switchboard team, so that the same color means
// the same team both in the lanes of the overview and behind its name in switchboard team's
// listing.
package teamcolor

import (
	"slices"

	"github.com/charmbracelet/lipgloss"

	"github.com/jagottsicher/switchboard/internal/talk"
)

// palette are the colors of the teams. The first seven, one per hue plus the neutral one, nobody
// should mix up, not even in a lane one character wide or with a red-green color deficiency. Teams
// get them first. The other nine lie between them, as far apart as sixteen colors can be while
// each still has a name of its own; with a color deficiency, some of them look alike. None is the
// orange or red that the overview uses for what needs attention. TestPaletteIsDistinct measures
// all of this.
//
// Each pair reads clearly on a dark terminal, with the Dark value, and on a light one, with the
// Light value; lipgloss tells the two cases apart on its own. A light background leaves no
// readable yellow, so purple takes its place there. All values are in the 256-color palette of
// xterm, so that terminals without true color show exactly these and do not merge two of them.
//
// The order is that of talk.ColorNames, under which the colors of the teams are stored.
var palette = []lipgloss.AdaptiveColor{
	{Light: "#870087", Dark: "#FFFF00"}, // purple, yellow
	{Light: "#0000FF", Dark: "#5F87FF"}, // blue
	{Light: "#005F00", Dark: "#5FD700"}, // green
	{Light: "#FF00AF", Dark: "#D75FAF"}, // pink
	{Light: "#0087FF", Dark: "#00D7FF"}, // azure, cyan
	{Light: "#AF8700", Dark: "#AF8700"}, // ochre
	{Light: "#000000", Dark: "#FFFFFF"}, // black, white

	{Light: "#875FD7", Dark: "#D787FF"}, // violet
	{Light: "#008787", Dark: "#00AF5F"}, // teal, emerald
	{Light: "#D75FD7", Dark: "#D700D7"}, // magenta
	{Light: "#AF5F5F", Dark: "#FFAFD7"}, // dusky rose, rose
	{Light: "#00005F", Dark: "#87FFD7"}, // navy, mint
	{Light: "#875F00", Dark: "#FFD7AF"}, // brown, peach
	{Light: "#4E4E4E", Dark: "#808080"}, // gray
	{Light: "#5F5F87", Dark: "#87AFAF"}, // steel
	{Light: "#5F0000", Dark: "#D78787"}, // maroon, brick
}

// badgeText is the foreground for a name painted on its team color: white on the deep Light
// variant, black on the bright Dark variant, whichever lipgloss resolves as the background.
var badgeText = lipgloss.AdaptiveColor{Light: "#FFFFFF", Dark: "#000000"}

// Colors maps every team of t to its color, see talk.Teams.Colors. It covers every team, not only
// the ones currently shown, so that filtering or scrolling never recolors a team on screen.
func Colors(t *talk.Teams) map[string]lipgloss.AdaptiveColor {
	if t == nil {
		return nil
	}
	colors := make(map[string]lipgloss.AdaptiveColor, len(t.Teams))
	for name, c := range t.Colors() {
		colors[name] = palette[slices.Index(talk.ColorNames, c)]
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
