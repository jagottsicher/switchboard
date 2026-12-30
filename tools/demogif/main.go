// Command demogif turns the frames of a demo of the overview, written as cells by the demo test
// (DEMO_GIF=FILE), into an animated GIF. It is a module of its own, so that its font packages do
// not become dependencies of switchboard. scripts/chat-demo-gif.sh runs it.
//
// Every character takes one cell. Box-drawing lines and block elements are drawn as lines and
// rectangles, so that they join across cells, and so are the few symbols of agent screens that
// common fonts lack (⏺ ⏵ ⎿); everything else comes from the first font that has a glyph for it. A rune that no font has is an error, so that the GIF never shows a box instead.
package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"log"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

// The size of a cell and the margins, in pixels.
const (
	cellW    = 9
	cellH    = 18
	margin   = 16
	fontSize = 14
	baseline = 13 // from the top of a cell
	faint    = 0.55
)

type run struct {
	X     int    `json:"x"`
	Text  string `json:"text"`
	FG    string `json:"fg"`
	BG    string `json:"bg"`
	Bold  bool   `json:"bold"`
	Faint bool   `json:"faint"`
}

type input struct {
	Cols   int    `json:"cols"`
	Rows   int    `json:"rows"`
	BG     string `json:"bg"`
	FG     string `json:"fg"`
	Frames []struct {
		MS   int     `json:"ms"`
		Rows [][]run `json:"rows"`
	} `json:"frames"`
}

func main() {
	in := flag.String("in", "", "the cells written by the demo test")
	out := flag.String("out", "", "the GIF to write")
	fonts := flag.String("fonts", "/usr/share/fonts/truetype", "directory with DejaVu and Noto fonts")
	flag.Parse()
	if *in == "" || *out == "" {
		log.Fatal("usage: demogif -in cells.json -out demo.gif")
	}
	if err := run_(*in, *out, *fonts); err != nil {
		log.Fatal(err)
	}
}

func run_(inPath, outPath, fontDir string) error {
	data, err := os.ReadFile(inPath)
	if err != nil {
		return err
	}
	var in input
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	regular, err := loadFonts(fontDir, "dejavu/DejaVuSansMono.ttf", "noto/NotoSansMono-Regular.ttf", "dejavu/DejaVuSans.ttf")
	if err != nil {
		return err
	}
	bold, err := loadFonts(fontDir, "dejavu/DejaVuSansMono-Bold.ttf", "noto/NotoSansMono-Bold.ttf", "dejavu/DejaVuSans-Bold.ttf")
	if err != nil {
		return err
	}
	bold = append(bold, regular...)

	// Every rune must have a glyph, and every color a place in the palette.
	bg := parseHex(in.BG)
	colorSet := map[inkOn]bool{}
	var missing []string
	seen := map[rune]bool{}
	for _, f := range in.Frames {
		for _, row := range f.Rows {
			for _, r := range row {
				colorSet[runColor(r, in)] = true
				for _, c := range r.Text {
					if seen[c] || c == ' ' || drawn(c) {
						continue
					}
					seen[c] = true
					if find(regular, c) == nil {
						missing = append(missing, fmt.Sprintf("%q U+%04X", c, c))
					}
				}
			}
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("no font has a glyph for %s", strings.Join(missing, ", "))
	}
	colors := make([]inkOn, 0, len(colorSet))
	for c := range colorSet {
		colors = append(colors, c)
	}
	num := func(c color.RGBA) int { return int(c.R)<<16 | int(c.G)<<8 | int(c.B) }
	slices.SortFunc(colors, func(a, b inkOn) int {
		return cmp.Or(cmp.Compare(num(a.bg), num(b.bg)), cmp.Compare(num(a.ink), num(b.ink)))
	})
	levels := 0
	for _, l := range []int{4, 3, 2} {
		if 1+len(colors)*(l+1) <= 256 {
			levels = l
			break
		}
	}
	if levels == 0 {
		return fmt.Errorf("%d colors do not fit into a GIF palette", len(colors))
	}
	pal := color.Palette{bg}
	index := map[inkOn]int{} // of the background, which the levels of the ink follow
	for _, c := range colors {
		index[c] = len(pal)
		for k := 0; k <= levels; k++ {
			pal = append(pal, blend(c.bg, c.ink, float64(k)/float64(levels)))
		}
	}

	w, h := margin*2+cellW*in.Cols, margin*2+cellH*in.Rows
	r := &renderer{regular: regular, bold: bold, masks: map[glyphKey]*image.Alpha{}}
	anim := &gif.GIF{LoopCount: 0, Config: image.Config{ColorModel: pal, Width: w, Height: h}}
	var prev *image.Paletted
	for _, f := range in.Frames {
		img := image.NewPaletted(image.Rect(0, 0, w, h), pal)
		for y, row := range f.Rows {
			for _, rn := range row {
				base := index[runColor(rn, in)]
				x := rn.X
				for _, c := range rn.Text {
					if rn.BG != "" {
						fillCell(img, margin+x*cellW, margin+y*cellH, uint8(base))
					}
					if c != ' ' {
						r.cell(img, margin+x*cellW, margin+y*cellH, c, rn.Bold, base, levels)
					}
					x++
				}
			}
		}
		delay := max((f.MS+5)/10, 2)
		if prev == nil {
			anim.Image = append(anim.Image, img)
			anim.Delay = append(anim.Delay, delay)
			anim.Disposal = append(anim.Disposal, gif.DisposalNone)
			prev = img
			continue
		}
		box := changed(prev, img)
		if box.Empty() {
			anim.Delay[len(anim.Delay)-1] += delay
			continue
		}
		anim.Image = append(anim.Image, img.SubImage(box).(*image.Paletted))
		anim.Delay = append(anim.Delay, delay)
		anim.Disposal = append(anim.Disposal, gif.DisposalNone)
		prev = img
	}
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return err
	}
	file, err := os.Create(outPath)
	if err != nil {
		return err
	}
	if err := gif.EncodeAll(file, anim); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}

// inkOn is the color of a text and the one behind it.
type inkOn struct{ ink, bg color.RGBA }

// runColor returns the colors a run is drawn in: its own or the default ones, faded if faint.
func runColor(r run, in input) inkOn {
	c, bg := parseHex(in.FG), parseHex(in.BG)
	if r.BG != "" {
		bg = parseHex(r.BG)
	}
	if r.FG != "" {
		c = parseHex(r.FG)
	}
	if r.Faint {
		c = blend(bg, c, faint)
	}
	return inkOn{c, bg}
}

// fillCell gives the cell at x, y a background.
func fillCell(img *image.Paletted, x, y int, c uint8) {
	for py := range cellH {
		for px := range cellW {
			img.Pix[(y+py)*img.Stride+x+px] = c
		}
	}
}

func parseHex(s string) color.RGBA {
	v, _ := strconv.ParseUint(strings.TrimPrefix(s, "#"), 16, 32)
	return color.RGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 255}
}

// blend returns the color a of the way from bg to fg.
func blend(bg, fg color.RGBA, a float64) color.RGBA {
	mix := func(b, f uint8) uint8 { return uint8(float64(b) + (float64(f)-float64(b))*a + 0.5) }
	return color.RGBA{mix(bg.R, fg.R), mix(bg.G, fg.G), mix(bg.B, fg.B), 255}
}

// changed returns the smallest rectangle that holds every pixel in which a and b differ.
func changed(a, b *image.Paletted) image.Rectangle {
	box := image.Rectangle{}
	bounds := b.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		ra := a.Pix[y*a.Stride : y*a.Stride+bounds.Dx()]
		rb := b.Pix[y*b.Stride : y*b.Stride+bounds.Dx()]
		for x := range rb {
			if ra[x] != rb[x] {
				box = box.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return box
}

type face struct {
	font *sfnt.Font
	face font.Face
}

func loadFonts(dir string, names ...string) ([]face, error) {
	var out []face
	for _, n := range names {
		data, err := os.ReadFile(filepath.Join(dir, n))
		if err != nil {
			continue
		}
		f, err := opentype.Parse(data)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", n, err)
		}
		fc, err := opentype.NewFace(f, &opentype.FaceOptions{Size: fontSize, DPI: 72, Hinting: font.HintingFull})
		if err != nil {
			return nil, err
		}
		out = append(out, face{f, fc})
	}
	if len(out) == 0 {
		return nil, errors.New("none of the fonts " + strings.Join(names, ", ") + " is in " + dir)
	}
	return out, nil
}

// find returns the first face with a glyph for c.
func find(faces []face, c rune) font.Face {
	var buf sfnt.Buffer
	for _, f := range faces {
		if i, err := f.font.GlyphIndex(&buf, c); err == nil && i != 0 {
			return f.face
		}
	}
	return nil
}

// drawn reports runes that are drawn as lines and rectangles instead of glyphs.
func drawn(c rune) bool {
	switch c {
	case '─', '│', '┬', '┴', '├', '┤', '┼', '┌', '┐', '└', '┘', '⏺', '⏵', '⎿':
		return true
	}
	return c >= 0x2588 && c <= 0x258F
}

type glyphKey struct {
	r    rune
	bold bool
}

type renderer struct {
	regular, bold []face
	masks         map[glyphKey]*image.Alpha
}

// mask returns the coverage of c in one cell.
func (r *renderer) mask(c rune, bold bool) *image.Alpha {
	k := glyphKey{c, bold}
	if m, ok := r.masks[k]; ok {
		return m
	}
	m := image.NewAlpha(image.Rect(0, 0, cellW, cellH))
	if drawn(c) {
		drawBox(m, c)
	} else {
		faces := r.regular
		if bold {
			faces = r.bold
		}
		if f := find(faces, c); f != nil {
			adv, _ := f.GlyphAdvance(c)
			off := (fixed.I(cellW) - adv) / 2
			d := font.Drawer{Dst: m, Src: image.Opaque, Face: f, Dot: fixed.Point26_6{X: off, Y: fixed.I(baseline)}}
			d.DrawString(string(c))
		}
	}
	r.masks[k] = m
	return m
}

// cell draws c into the cell at x, y in the color whose levels start at base.
func (r *renderer) cell(img *image.Paletted, x, y int, c rune, bold bool, base, levels int) {
	m := r.mask(c, bold)
	for py := 0; py < cellH; py++ {
		for px := 0; px < cellW; px++ {
			a := int(m.Pix[py*m.Stride+px])
			if a == 0 {
				continue
			}
			k := (a*levels + 127) / 255
			if k == 0 {
				continue
			}
			img.Pix[(y+py)*img.Stride+x+px] = uint8(base + k)
		}
	}
}

// drawBox draws a box-drawing line or a block element into a cell.
func drawBox(m *image.Alpha, c rune) {
	fill := func(x0, y0, x1, y1 int) {
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				m.Pix[y*m.Stride+x] = 255
			}
		}
	}
	cx, cy := cellW/2, cellH/2
	left := func() { fill(0, cy, cx+1, cy+1) }
	right := func() { fill(cx, cy, cellW, cy+1) }
	up := func() { fill(cx, 0, cx+1, cy+1) }
	down := func() { fill(cx, cy, cx+1, cellH) }
	switch c {
	case '─':
		left()
		right()
	case '│':
		up()
		down()
	case '┬':
		left()
		right()
		down()
	case '┴':
		left()
		right()
		up()
	case '├':
		up()
		down()
		right()
	case '┤':
		up()
		down()
		left()
	case '┼':
		left()
		right()
		up()
		down()
	case '┌':
		right()
		down()
	case '┐':
		left()
		down()
	case '└':
		right()
		up()
	case '┘':
		left()
		up()
	case '⏺': // a filled circle
		for y := range cellH {
			for x := range cellW {
				dx, dy := float64(x)+0.5-float64(cellW)/2, float64(y)+0.5-float64(baseline-4)
				d := math.Sqrt(dx*dx+dy*dy) - 3.6
				switch {
				case d <= -0.5:
					m.Pix[y*m.Stride+x] = 255
				case d < 0.5:
					m.Pix[y*m.Stride+x] = uint8(255 * (0.5 - d))
				}
			}
		}
	case '⏵': // a triangle pointing right
		top, bottom := baseline-9, baseline
		for y := top; y < bottom; y++ {
			half := float64(bottom-top) / 2
			w := (half - math.Abs(float64(y)+0.5-float64(top)-half)) * 1.2
			fill(2, y, min(2+int(w+0.5), cellW), y+1)
		}
	case '⎿': // a corner at the bottom left, under the line above
		fill(2, 0, 3, baseline-3)
		fill(2, baseline-4, cellW, baseline-3)
	default: // the left blocks from █ (full) to ▏ (one eighth)
		eighths := 8 - int(c-0x2588)
		fill(0, 0, (cellW*eighths+4)/8, cellH)
	}
}
