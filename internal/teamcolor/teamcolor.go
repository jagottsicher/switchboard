// Package teamcolor picks a color for each team of switchboard team, so that the same color means
// the same team both in the lanes of the overview and behind its name in switchboard team's
// listing.
package teamcolor

import (
	"slices"

	"github.com/charmbracelet/lipgloss"

	"github.com/jagottsicher/switchboard/internal/talk"
)

// palette are the colors of the teams, the same on dark and on light terminals. They are always
// used as a background: white text on them has a contrast of at least 4.5, which leaves no room
// for light colors such as yellow, and a filled cell shows them well where a thin line in the same
// color would vanish on a dark terminal.
//
// All of them have a name of their own and are as far apart as that allows. The first six are the
// easiest to tell apart, also with a red-green color deficiency, with which some of the others look
// alike; teams get them first. None is close to the orange or red that the overview uses for what
// needs attention. TestPaletteIsDistinct measures all of this. The values are in the 256-color
// palette of xterm, so that terminals without true color show exactly these and do not merge two
// of them.
//
// The order is that of talk.ColorNames, under which the colors of the teams are stored.
var palette = []lipgloss.Color{
	"#5F00FF", // indigo
	"#AF5F00", // rust
	"#00875F", // emerald
	"#D700AF", // pink
	"#875FD7", // violet
	"#4E4E4E", // graphite

	"#005FFF", // blue
	"#008700", // green
	"#AF005F", // ruby
	"#005F87", // petrol
	"#5F5F00", // olive
	"#AF00D7", // magenta
	"#AF5F5F", // brick
	"#5F5FAF", // slate
	"#8700AF", // purple
	"#875F87", // mauve
}

// text is the color of everything that is written or drawn on a team color.
const text = lipgloss.Color("#FFFFFF")

// Colors maps every team of t to its color, see talk.Teams.Colors. It covers every team, not only
// the ones currently shown, so that filtering or scrolling never recolors a team on screen.
func Colors(t *talk.Teams) map[string]lipgloss.Color {
	if t == nil {
		return nil
	}
	colors := make(map[string]lipgloss.Color, len(t.Teams))
	for name, c := range t.Colors() {
		colors[name] = palette[slices.Index(talk.ColorNames, c)]
	}
	return colors
}

// Lane renders a box-drawing glyph for a team's lane as a cell filled with color c.
func Lane(c lipgloss.Color, glyph string) string {
	return lipgloss.NewStyle().Background(c).Foreground(text).Render(glyph)
}

// Badge renders name on a background of color c, for switchboard team's listing.
func Badge(c lipgloss.Color, name string) string {
	return lipgloss.NewStyle().Background(c).Foreground(text).Bold(true).Render(name)
}
