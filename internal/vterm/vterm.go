// Package vterm is a small terminal emulator: it takes the output that GNU screen sends to a
// display and turns it into the lines of that display, with colors and attributes as SGR
// sequences. It understands what screen sends for TERM=xterm-256color: cursor movement, erasing,
// inserting and deleting characters and lines, scroll regions, character sets for line drawing,
// and colors in 16, 256 and 24-bit variants. Everything else is skipped.
package vterm

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"
)

// Style is the look of a cell.
type Style struct {
	FG, BG                                          Color
	Bold, Faint, Italic, Underline, Reverse, Strike bool
}

// ColorKind tells how a color is given.
type ColorKind uint8

const (
	ColorDefault ColorKind = iota
	ColorIndex             // one of the 256 palette colors
	ColorRGB               // 24-bit
)

// Color is a foreground or background color.
type Color struct {
	Kind    ColorKind
	Index   uint8
	R, G, B uint8
}

type cell struct {
	r     rune // 0 for an empty cell, -1 for the second half of a wide character
	style Style
}

// Screen is the emulated display.
type Screen struct {
	cols, rows   int
	cells        [][]cell
	x, y         int
	style        Style
	top, bottom  int // scroll region, inclusive
	savedX       int
	savedY       int
	savedStyle   Style
	wrapNext     bool
	last         rune // the last character printed, which REP repeats
	autowrap     bool
	g0Line       bool // G0 is the line drawing set
	g1Line       bool
	shifted      bool // SO: G1 is in use
	state        int
	params       []byte
	intermediate []byte
	utf8Buf      []byte
}

// New returns an empty screen of the given size.
func New(cols, rows int) *Screen {
	s := &Screen{cols: max(cols, 1), rows: max(rows, 1), autowrap: true}
	s.reset()
	return s
}

func (s *Screen) reset() {
	s.cells = make([][]cell, s.rows)
	for i := range s.cells {
		s.cells[i] = make([]cell, s.cols)
	}
	s.x, s.y, s.style = 0, 0, Style{}
	s.top, s.bottom = 0, s.rows-1
	s.wrapNext, s.autowrap = false, true
	s.g0Line, s.g1Line, s.shifted = false, false, false
}

const (
	stGround = iota
	stEsc
	stEscCharset
	stCSI
	stString // OSC, DCS, APC, PM: skipped up to BEL or ST
	stStringEsc
	stEscInter // an escape sequence with intermediate bytes, such as ESC % G: ignored
)

// Write feeds output to the screen.
func (s *Screen) Write(p []byte) (int, error) {
	for _, b := range p {
		s.feed(b)
	}
	return len(p), nil
}

func (s *Screen) feed(b byte) {
	switch s.state {
	case stEsc:
		s.escape(b)
		return
	case stEscInter:
		switch {
		case b >= 0x20 && b <= 0x2f:
		case b >= 0x30 && b <= 0x7e:
			s.state = stGround
		case b == 0x1b:
			s.control(b)
		default:
			s.state = stGround
			s.control(b)
		}
		return
	case stEscCharset:
		line := b == '0'
		if s.intermediate[0] == '(' {
			s.g0Line = line
		} else {
			s.g1Line = line
		}
		s.state = stGround
		return
	case stCSI:
		switch {
		case b >= 0x30 && b <= 0x3f:
			s.params = append(s.params, b)
		case b >= 0x20 && b <= 0x2f:
			s.intermediate = append(s.intermediate, b)
		case b >= 0x40 && b <= 0x7e:
			s.csi(b)
			s.state = stGround
		case b == 0x1b:
			s.state = stEsc
		default:
			if b < 0x20 {
				s.control(b)
			}
		}
		return
	case stString:
		switch b {
		case 0x07:
			s.state = stGround
		case 0x1b:
			s.state = stStringEsc
		}
		return
	case stStringEsc:
		if b == '\\' {
			s.state = stGround
		} else {
			s.state = stString
		}
		return
	}
	// Ground state.
	if len(s.utf8Buf) > 0 || b >= 0x80 {
		s.utf8Buf = append(s.utf8Buf, b)
		if utf8.FullRune(s.utf8Buf) {
			r, _ := utf8.DecodeRune(s.utf8Buf)
			s.utf8Buf = s.utf8Buf[:0]
			s.print(r)
		} else if len(s.utf8Buf) >= utf8.UTFMax {
			s.utf8Buf = s.utf8Buf[:0]
			s.print(utf8.RuneError)
		}
		return
	}
	if b < 0x20 || b == 0x7f {
		s.control(b)
		return
	}
	s.print(rune(b))
}

func (s *Screen) control(b byte) {
	switch b {
	case 0x1b:
		s.state, s.params, s.intermediate = stEsc, s.params[:0], s.intermediate[:0]
	case '\r':
		s.x, s.wrapNext = 0, false
	case '\n', 0x0b, 0x0c:
		s.lineFeed()
	case '\b':
		if s.x > 0 {
			s.x--
		}
		s.wrapNext = false
	case '\t':
		s.x = min((s.x/8+1)*8, s.cols-1)
	case 0x0e:
		s.shifted = true
	case 0x0f:
		s.shifted = false
	}
}

func (s *Screen) escape(b byte) {
	s.state = stGround
	switch b {
	case '[':
		s.state, s.params, s.intermediate = stCSI, s.params[:0], s.intermediate[:0]
	case ']', 'P', '_', '^', 'X':
		s.state = stString
	case '(', ')', '*', '+':
		s.intermediate = append(s.intermediate[:0], b)
		s.state = stEscCharset
	case '7':
		s.savedX, s.savedY, s.savedStyle = s.x, s.y, s.style
	case '8':
		s.x, s.y, s.style, s.wrapNext = s.savedX, s.savedY, s.savedStyle, false
	case 'D':
		s.lineFeed()
	case 'E':
		s.x = 0
		s.lineFeed()
	case 'M':
		s.wrapNext = false
		if s.y == s.top {
			s.scrollDown(1)
		} else if s.y > 0 {
			s.y--
		}
	case 'c':
		s.reset()
	default:
		if b >= 0x20 && b <= 0x2f {
			s.state = stEscInter
		}
	}
}

// lineGraphics maps the DEC line drawing set to Unicode.
var lineGraphics = map[rune]rune{
	'`': '◆', 'a': '▒', 'f': '°', 'g': '±', 'j': '┘', 'k': '┐', 'l': '┌', 'm': '└', 'n': '┼',
	'o': '⎺', 'p': '⎻', 'q': '─', 'r': '⎼', 's': '⎽', 't': '├', 'u': '┤', 'v': '┴', 'w': '┬',
	'x': '│', 'y': '≤', 'z': '≥', '{': 'π', '|': '≠', '}': '£', '~': '·',
}

func (s *Screen) print(r rune) {
	if (s.shifted && s.g1Line) || (!s.shifted && s.g0Line) {
		if g, ok := lineGraphics[r]; ok {
			r = g
		}
	}
	w := ansi.StringWidth(string(r))
	if w == 0 {
		return
	}
	if w > s.cols {
		// A wide character on a screen too narrow for it.
		r, w = '?', 1
	}
	if s.wrapNext && s.autowrap {
		s.x = 0
		s.lineFeed()
	}
	s.wrapNext = false
	if s.x+w > s.cols {
		if !s.autowrap {
			s.x = s.cols - w
		} else {
			s.x = 0
			s.lineFeed()
		}
	}
	s.last = r
	row := s.cells[s.y]
	row[s.x] = cell{r: r, style: s.style}
	if w == 2 && s.x+1 < s.cols {
		row[s.x+1] = cell{r: -1, style: s.style}
	}
	s.x += w
	if s.x >= s.cols {
		s.x = s.cols - 1
		s.wrapNext = true
	}
}

func (s *Screen) lineFeed() {
	s.wrapNext = false
	if s.y == s.bottom {
		s.scrollUp(1)
	} else if s.y < s.rows-1 {
		s.y++
	}
}

func (s *Screen) blankRow() []cell {
	row := make([]cell, s.cols)
	for i := range row {
		row[i].style.BG = s.style.BG
	}
	return row
}

func (s *Screen) scrollUp(n int) {
	for range min(n, s.bottom-s.top+1) {
		copy(s.cells[s.top:s.bottom], s.cells[s.top+1:s.bottom+1])
		s.cells[s.bottom] = s.blankRow()
	}
}

func (s *Screen) scrollDown(n int) {
	for range min(n, s.bottom-s.top+1) {
		copy(s.cells[s.top+1:s.bottom+1], s.cells[s.top:s.bottom])
		s.cells[s.top] = s.blankRow()
	}
}

// numbers parses the parameters of a CSI sequence; missing ones are 0.
func (s *Screen) numbers() []int {
	p := string(s.params)
	p = strings.TrimLeft(p, "?>=<")
	if p == "" {
		return nil
	}
	var out []int
	for _, f := range strings.Split(p, ";") {
		f, _, _ = strings.Cut(f, ":")
		n, _ := strconv.Atoi(f)
		out = append(out, n)
	}
	return out
}

func arg(ns []int, i, def int) int {
	if i < len(ns) && ns[i] > 0 {
		return ns[i]
	}
	return def
}

func (s *Screen) clamp() {
	s.x = min(max(s.x, 0), s.cols-1)
	s.y = min(max(s.y, 0), s.rows-1)
	s.wrapNext = false
}

func (s *Screen) erase(row, from, to int) {
	for i := max(from, 0); i < min(to, s.cols); i++ {
		s.cells[row][i] = cell{style: Style{BG: s.style.BG}}
	}
}

func (s *Screen) csi(final byte) {
	// Sequences with intermediate bytes or with a prefix other than "?" set things this screen
	// does not keep, such as the cursor shape or key modes; read as plain ones, they would move
	// the cursor or change the colors.
	if len(s.intermediate) > 0 || (len(s.params) > 0 && strings.IndexByte(">=<", s.params[0]) >= 0) {
		return
	}
	ns := s.numbers()
	private := len(s.params) > 0 && s.params[0] == '?'
	if private && final == 'm' {
		return
	}
	switch final {
	case 'A':
		s.y -= arg(ns, 0, 1)
		s.clamp()
	case 'B', 'e':
		s.y += arg(ns, 0, 1)
		s.clamp()
	case 'C', 'a':
		s.x += arg(ns, 0, 1)
		s.clamp()
	case 'D':
		s.x -= arg(ns, 0, 1)
		s.clamp()
	case 'E':
		s.x, s.y = 0, s.y+arg(ns, 0, 1)
		s.clamp()
	case 'F':
		s.x, s.y = 0, s.y-arg(ns, 0, 1)
		s.clamp()
	case 'G', '`':
		s.x = arg(ns, 0, 1) - 1
		s.clamp()
	case 'd':
		s.y = arg(ns, 0, 1) - 1
		s.clamp()
	case 'H', 'f':
		s.y, s.x = arg(ns, 0, 1)-1, arg(ns, 1, 1)-1
		s.clamp()
	case 'J':
		switch arg(ns, 0, 0) {
		case 0:
			s.erase(s.y, s.x, s.cols)
			for r := s.y + 1; r < s.rows; r++ {
				s.erase(r, 0, s.cols)
			}
		case 1:
			s.erase(s.y, 0, s.x+1)
			for r := 0; r < s.y; r++ {
				s.erase(r, 0, s.cols)
			}
		case 2, 3:
			for r := 0; r < s.rows; r++ {
				s.erase(r, 0, s.cols)
			}
		}
	case 'K':
		switch arg(ns, 0, 0) {
		case 0:
			s.erase(s.y, s.x, s.cols)
		case 1:
			s.erase(s.y, 0, s.x+1)
		case 2:
			s.erase(s.y, 0, s.cols)
		}
	case 'X':
		s.erase(s.y, s.x, s.x+arg(ns, 0, 1))
	case 'P':
		n := min(arg(ns, 0, 1), s.cols-s.x)
		row := s.cells[s.y]
		copy(row[s.x:], row[s.x+n:])
		s.erase(s.y, s.cols-n, s.cols)
	case '@':
		n := min(arg(ns, 0, 1), s.cols-s.x)
		row := s.cells[s.y]
		copy(row[s.x+n:], row[s.x:s.cols-n])
		s.erase(s.y, s.x, s.x+n)
	case 'L', 'M':
		if s.y < s.top || s.y > s.bottom {
			return
		}
		top := s.top
		s.top = s.y
		if final == 'L' {
			s.scrollDown(arg(ns, 0, 1))
		} else {
			s.scrollUp(arg(ns, 0, 1))
		}
		s.top = top
		s.x = 0
	case 'S':
		s.scrollUp(arg(ns, 0, 1))
	case 'T':
		if !private {
			s.scrollDown(arg(ns, 0, 1))
		}
	case 'r':
		if private {
			return
		}
		top, bottom := arg(ns, 0, 1)-1, arg(ns, 1, s.rows)-1
		if top < bottom && bottom < s.rows {
			s.top, s.bottom = top, bottom
			s.x, s.y = 0, 0
		}
	case 's':
		s.savedX, s.savedY = s.x, s.y
	case 'u':
		s.x, s.y = s.savedX, s.savedY
		s.clamp()
	case 'b':
		if prev := s.last; prev > 0 {
			for range min(arg(ns, 0, 1), 1000) {
				s.print(prev)
			}
		}
	case 'h', 'l':
		if private {
			for _, n := range ns {
				switch n {
				case 7:
					s.autowrap = final == 'h'
				case 47, 1047, 1049:
					// The alternate screen of the display: screen redraws it in full.
					if final == 'h' {
						for r := 0; r < s.rows; r++ {
							s.erase(r, 0, s.cols)
						}
					}
				}
			}
		}
	case 'm':
		s.sgr(s.sgrParams())
	}
}

// sgrParams turns the parameters of SGR into plain numbers. A color written with colons, as
// 38:5:196 or 38:2::1:2:3 (with an empty or given color space), becomes 38;5;196 or 38;2;1;2;3;
// other parameters with colons keep their first number.
func (s *Screen) sgrParams() []int {
	p := string(s.params)
	if p == "" {
		return nil
	}
	var out []int
	for _, f := range strings.Split(p, ";") {
		parts := strings.Split(f, ":")
		n := make([]int, len(parts))
		for i, x := range parts {
			n[i], _ = strconv.Atoi(x)
		}
		switch {
		case len(n) >= 3 && (n[0] == 38 || n[0] == 48) && n[1] == 5:
			out = append(out, n[0], 5, n[2])
		case len(n) >= 6 && (n[0] == 38 || n[0] == 48) && n[1] == 2:
			out = append(out, n[0], 2, n[3], n[4], n[5])
		case len(n) == 5 && (n[0] == 38 || n[0] == 48) && n[1] == 2:
			out = append(out, n[0], 2, n[2], n[3], n[4])
		case len(n) > 1 && (n[0] == 38 || n[0] == 48):
			// A color form this screen does not know: skip it, keep the rest.
		case len(n) > 1 && n[0] == 4:
			// Underline styles: 4:0 is off, all others are on.
			if n[1] == 0 {
				out = append(out, 24)
			} else {
				out = append(out, 4)
			}
		default:
			out = append(out, n[0])
		}
	}
	return out
}

func (s *Screen) sgr(ns []int) {
	if len(ns) == 0 {
		ns = []int{0}
	}
	for i := 0; i < len(ns); i++ {
		n := ns[i]
		switch {
		case n == 0:
			s.style = Style{}
		case n == 1:
			s.style.Bold = true
		case n == 2:
			s.style.Faint = true
		case n == 3:
			s.style.Italic = true
		case n == 4:
			s.style.Underline = true
		case n == 7:
			s.style.Reverse = true
		case n == 9:
			s.style.Strike = true
		case n == 22:
			s.style.Bold, s.style.Faint = false, false
		case n == 23:
			s.style.Italic = false
		case n == 24:
			s.style.Underline = false
		case n == 27:
			s.style.Reverse = false
		case n == 29:
			s.style.Strike = false
		case n >= 30 && n <= 37:
			s.style.FG = Color{Kind: ColorIndex, Index: uint8(n - 30)}
		case n >= 90 && n <= 97:
			s.style.FG = Color{Kind: ColorIndex, Index: uint8(n - 90 + 8)}
		case n == 39:
			s.style.FG = Color{}
		case n >= 40 && n <= 47:
			s.style.BG = Color{Kind: ColorIndex, Index: uint8(n - 40)}
		case n >= 100 && n <= 107:
			s.style.BG = Color{Kind: ColorIndex, Index: uint8(n - 100 + 8)}
		case n == 49:
			s.style.BG = Color{}
		case n == 38 || n == 48:
			var c Color
			switch {
			case i+2 < len(ns) && ns[i+1] == 5:
				c = Color{Kind: ColorIndex, Index: uint8(ns[i+2])}
				i += 2
			case i+4 < len(ns) && ns[i+1] == 2:
				c = Color{Kind: ColorRGB, R: uint8(ns[i+2]), G: uint8(ns[i+3]), B: uint8(ns[i+4])}
				i += 4
			default:
				return
			}
			if n == 38 {
				s.style.FG = c
			} else {
				s.style.BG = c
			}
		}
	}
}

// sgrCode returns the SGR sequence that sets style from the default.
func sgrCode(st Style) string {
	var p []string
	if st.Bold {
		p = append(p, "1")
	}
	if st.Faint {
		p = append(p, "2")
	}
	if st.Italic {
		p = append(p, "3")
	}
	if st.Underline {
		p = append(p, "4")
	}
	if st.Reverse {
		p = append(p, "7")
	}
	if st.Strike {
		p = append(p, "9")
	}
	color := func(c Color, base string) {
		switch c.Kind {
		case ColorIndex:
			p = append(p, base+";5;"+strconv.Itoa(int(c.Index)))
		case ColorRGB:
			p = append(p, base+";2;"+strconv.Itoa(int(c.R))+";"+strconv.Itoa(int(c.G))+";"+strconv.Itoa(int(c.B)))
		}
	}
	color(st.FG, "38")
	color(st.BG, "48")
	if len(p) == 0 {
		return ""
	}
	return "\x1b[" + strings.Join(p, ";") + "m"
}

// Lines returns the lines of the screen, with SGR sequences where the style changes and a reset
// at the end of a styled line. Trailing blanks without a background are left out.
func (s *Screen) Lines() []string {
	out := make([]string, s.rows)
	for y, row := range s.cells {
		end := len(row)
		for end > 0 && (row[end-1].r == 0 || row[end-1].r == ' ') && row[end-1].style.BG.Kind == ColorDefault &&
			!row[end-1].style.Reverse {
			end--
		}
		var b strings.Builder
		cur := Style{}
		wide := func(i int) bool { return i >= 0 && row[i].r > 0 && ansi.StringWidth(string(row[i].r)) == 2 }
		for i, c := range row[:end] {
			r := c.r
			switch {
			case r == -1 && wide(i-1) && row[i-1].r != 0:
				continue // the second half of the character before
			case r == -1, r == 0:
				r = ' '
			case wide(i) && (i+1 >= len(row) || row[i+1].r != -1):
				r = ' ' // half of a wide character was overwritten
			}
			if c.style != cur {
				b.WriteString("\x1b[0m")
				b.WriteString(sgrCode(c.style))
				cur = c.style
			}
			b.WriteRune(r)
		}
		if cur != (Style{}) {
			b.WriteString("\x1b[0m")
		}
		out[y] = strings.TrimPrefix(b.String(), "\x1b[0m")
	}
	return out
}

// Cursor returns where the cursor stands, counted from 0.
func (s *Screen) Cursor() (x, y int) { return min(s.x, s.cols-1), s.y }
