package teamcolor

import (
	"math"
	"slices"
	"strconv"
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

type vec [3]float64

func (m matrix) mul(v vec) (out vec) {
	for i, row := range m {
		for j, x := range row {
			out[i] += x * v[j]
		}
	}
	return out
}

type matrix [3]vec

// The simulations of full red and green blindness by Machado et al. (2009), for linear RGB.
var visions = map[string]matrix{
	"normal":       {{1, 0, 0}, {0, 1, 0}, {0, 0, 1}},
	"protanopia":   {{0.152286, 1.052583, -0.204868}, {0.114503, 0.786281, 0.099216}, {-0.003882, -0.048116, 1.051998}},
	"deuteranopia": {{0.367322, 0.860646, -0.227968}, {0.280085, 0.672501, 0.047413}, {-0.01182, 0.04294, 0.968881}},
}

// oklab converts a color such as "#5F87FF", as seen with the given vision, to OKLab, in which the
// distance between two colors is about how different they look.
func oklab(t *testing.T, hex string, vision matrix) vec {
	t.Helper()
	n, err := strconv.ParseUint(hex[1:], 16, 32)
	if err != nil || len(hex) != 7 {
		t.Fatalf("color %q", hex)
	}
	var rgb vec
	for i := range rgb {
		c := float64(n>>(16-8*i)&0xff) / 255
		if c <= 0.04045 {
			rgb[i] = c / 12.92
		} else {
			rgb[i] = math.Pow((c+0.055)/1.055, 2.4)
		}
	}
	rgb = vision.mul(rgb)
	for i := range rgb {
		rgb[i] = min(1, max(0, rgb[i]))
	}
	lms := matrix{{0.4122214708, 0.5363325363, 0.0514459929}, {0.2119034982, 0.6806995451, 0.1073969566}, {0.0883024619, 0.2817188376, 0.6299787005}}.mul(rgb)
	for i := range lms {
		lms[i] = math.Cbrt(lms[i])
	}
	return matrix{{0.2104542553, 0.7936177850, -0.0040720468}, {1.9779984951, -2.4285922050, 0.4505937099}, {0.0259040371, 0.7827717662, -0.8086757660}}.mul(lms)
}

func distance(t *testing.T, a, b string, vision matrix) float64 {
	t.Helper()
	x, y := oklab(t, a, vision), oklab(t, b, vision)
	return math.Hypot(math.Hypot(x[0]-y[0], x[1]-y[1]), x[2]-y[2])
}

func TestPaletteIsDistinct(t *testing.T) {
	if len(palette) != 16 || len(palette) != len(talk.ColorNames) {
		t.Fatalf("%d colors with %d names", len(palette), len(talk.ColorNames))
	}
	for name, vision := range visions {
		// The violet and the indigo that were once mixed up were 0.05 apart, and 0.01 with
		// protanopia or deuteranopia.
		first, all := 0.20, 0.099
		if name != "normal" {
			first, all = 0.11, 0.04
		}
		for i, a := range palette {
			for _, b := range palette[:i] {
				want := all
				if i < 7 {
					want = first
				}
				for _, pair := range [][2]string{{a.Light, b.Light}, {a.Dark, b.Dark}} {
					if d := distance(t, pair[0], pair[1], vision); d < want {
						t.Errorf("%s: %s and %s are only %.3f apart, want %.3f", name, pair[0], pair[1], d, want)
					}
				}
			}
		}
	}
	for _, c := range palette {
		for _, hex := range []string{c.Light, c.Dark} {
			for _, alert := range []string{"#FF8700", "#FF0000", "#CD0000"} {
				if d := distance(t, hex, alert, visions["normal"]); d < 0.099 {
					t.Errorf("%s is only %.3f from the alert color %s", hex, d, alert)
				}
			}
		}
	}
}

func TestFirstColorsAreGivenFirst(t *testing.T) {
	var teams []talk.Team
	for i := range len(palette) {
		teams = append(teams, talk.Team{Name: "team-" + strconv.Itoa(i)})
		used := map[string]bool{}
		for _, c := range (&talk.Teams{Teams: teams}).Colors() {
			used[c] = true
			if n := slices.Index(talk.ColorNames, c); len(teams) <= 7 && n >= 7 {
				t.Errorf("%d teams, and one is %s", len(teams), c)
			}
		}
		if len(used) != len(teams) {
			t.Errorf("%d teams share %d colors", len(teams), len(used))
		}
	}
}
