//go:build demo

package tui

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type frame struct {
	view string
	dur  time.Duration
}

// cell is one character of the terminal with its style.
type cell struct {
	r     rune
	fg    string
	bg    string
	bold  bool
	faint bool
}

// parseANSI turns the lines of a view with SGR escape sequences into cells.
func parseANSI(view string) [][]cell {
	var out [][]cell
	for _, line := range strings.Split(view, "\n") {
		var row []cell
		var cur cell
		rs := []rune(line)
		for i := 0; i < len(rs); i++ {
			if rs[i] == 0x1b && i+1 < len(rs) && rs[i+1] == '[' {
				j := i + 2
				for j < len(rs) && (rs[j] < 0x40 || rs[j] > 0x7e) {
					j++
				}
				if j < len(rs) && rs[j] == 'm' {
					applySGR(&cur, string(rs[i+2:j]))
				}
				i = j
				continue
			}
			c := cur
			c.r = rs[i]
			row = append(row, c)
		}
		out = append(out, row)
	}
	return out
}

func applySGR(c *cell, params string) {
	ps := strings.Split(params, ";")
	for i := 0; i < len(ps); i++ {
		switch n, _ := strconv.Atoi(ps[i]); {
		case n == 0:
			*c = cell{}
		case n == 1:
			c.bold = true
		case n == 2:
			c.faint = true
		case n == 22:
			c.bold, c.faint = false, false
		case n == 39:
			c.fg = ""
		case n == 49:
			c.bg = ""
		case n >= 40 && n <= 47:
			c.bg = xterm(n - 40)
		case n >= 100 && n <= 107:
			c.bg = xterm(n - 100 + 8)
		case n == 48 && i+2 < len(ps) && ps[i+1] == "5":
			k, _ := strconv.Atoi(ps[i+2])
			c.bg = xterm(k)
			i += 2
		case n >= 30 && n <= 37:
			c.fg = xterm(n - 30)
		case n >= 90 && n <= 97:
			c.fg = xterm(n - 90 + 8)
		case n == 38 && i+4 < len(ps) && ps[i+1] == "2":
			r, _ := strconv.Atoi(ps[i+2])
			g, _ := strconv.Atoi(ps[i+3])
			bl, _ := strconv.Atoi(ps[i+4])
			c.fg = fmt.Sprintf("#%02x%02x%02x", r, g, bl)
			i += 4
		case n == 38 && i+2 < len(ps) && ps[i+1] == "5":
			k, _ := strconv.Atoi(ps[i+2])
			c.fg = xterm(k)
			i += 2
		}
	}
}

// xterm returns the color of the 256-color palette as the dark theme of the demo shows it.
func xterm(n int) string {
	base := []string{"#1e1e1e", "#f14c4c", "#23d18b", "#e5e510", "#3b8eea", "#d670d6", "#29b8db", "#e5e5e5",
		"#666666", "#f14c4c", "#23d18b", "#f5f543", "#3b8eea", "#d670d6", "#29b8db", "#ffffff"}
	switch {
	case n < 16:
		return base[n]
	case n < 232:
		n -= 16
		level := func(v int) int {
			if v == 0 {
				return 0
			}
			return 55 + v*40
		}
		return fmt.Sprintf("#%02x%02x%02x", level(n/36), level(n/6%6), level(n%6))
	}
	g := 8 + (n-232)*10
	return fmt.Sprintf("#%02x%02x%02x", g, g, g)
}

func xmlEscape(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(s)
}

// renderSVG writes the frames of a cols×rows terminal as an SVG that shows them one after
// another in a loop; a single frame is a still picture. Every distinct row is defined once and
// the frames refer to it, so that an animation of many similar frames stays small.
func renderSVG(frames []frame, title string, cols, rows int) string {
	const (
		cw, lh   = 8.4, 18.0
		pad, top = 16.0, 22.0
	)
	width := pad*2 + cw*float64(cols)
	height := top + lh*float64(rows) + pad
	var total time.Duration
	for _, f := range frames {
		total += f.dur
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" width="%.0f" height="%.0f" viewBox="0 0 %.0f %.0f">`+"\n", width, height, width, height)
	fmt.Fprintf(&b, "<title>%s</title>\n<style>\n", xmlEscape(title))
	b.WriteString(`text{font-family:ui-monospace,SFMono-Regular,Menlo,Consolas,"DejaVu Sans Mono","Liberation Mono",monospace;font-size:14px;white-space:pre;fill:#d4d4d4}` + "\n")
	b.WriteString(`.b{font-weight:bold}.f{fill-opacity:.55}` + "\n")
	if len(frames) > 1 {
		fmt.Fprintf(&b, `.fr{opacity:0;animation-duration:%.1fs;animation-iteration-count:infinite;animation-timing-function:steps(1,end)}`+"\n", total.Seconds())
		var start time.Duration
		for i, f := range frames {
			a := float64(start) / float64(total) * 100
			e := float64(start+f.dur) / float64(total) * 100
			if i == 0 {
				fmt.Fprintf(&b, "#f%d{animation-name:k%d}@keyframes k%d{0%%{opacity:1}%.3f%%{opacity:0}100%%{opacity:0}}\n", i, i, i, e)
			} else {
				fmt.Fprintf(&b, "#f%d{animation-name:k%d}@keyframes k%d{0%%{opacity:0}%.3f%%{opacity:1}%.3f%%{opacity:0}100%%{opacity:0}}\n", i, i, i, a, e)
			}
			start += f.dur
		}
	}
	b.WriteString("</style>\n")

	// The rows, each defined once.
	ids := map[string]int{}
	var defs strings.Builder
	framesRows := make([][]int, len(frames))
	for i, f := range frames {
		for y, row := range parseANSI(f.view) {
			if y >= rows {
				break
			}
			body := rowSVG(row, pad, cw)
			if body == "" {
				framesRows[i] = append(framesRows[i], -1)
				continue
			}
			id, ok := ids[body]
			if !ok {
				id = len(ids)
				ids[body] = id
				if i := strings.LastIndex(body, "/>"); i >= 0 {
					// Text cannot hold the backgrounds, which come first.
					fmt.Fprintf(&defs, `<g id="r%d">%s<text>%s</text></g>`+"\n", id, body[:i+2], body[i+2:])
				} else {
					fmt.Fprintf(&defs, `<text id="r%d">%s</text>`+"\n", id, body)
				}
			}
			framesRows[i] = append(framesRows[i], id)
		}
	}
	b.WriteString("<defs>\n" + defs.String() + "</defs>\n")
	fmt.Fprintf(&b, `<rect width="%.0f" height="%.0f" rx="8" fill="#1e1e1e"/>`+"\n", width, height)
	for i := range frames {
		if len(frames) == 1 {
			b.WriteString("<g>\n")
		} else {
			fmt.Fprintf(&b, `<g class="fr" id="f%d">`+"\n", i)
		}
		for y, id := range framesRows[i] {
			if id < 0 {
				continue
			}
			fmt.Fprintf(&b, `<use href="#r%d" xlink:href="#r%d" y="%.0f"/>`+"\n", id, id, top+lh*float64(y)+lh*0.5)
		}
		b.WriteString("</g>\n")
	}
	b.WriteString("</svg>\n")
	return b.String()
}

// rowSVG writes the words of a row as tspans at their columns and widths, so that the layout
// does not depend on the width of the font or on how the viewer treats spaces. An empty row
// gives "". The backgrounds come first, as rectangles from above the text to below it.
func rowSVG(row []cell, pad, cw float64) string {
	var b strings.Builder
	for x := 0; x < len(row); {
		j := x + 1
		for j < len(row) && row[j].bg == row[x].bg {
			j++
		}
		if row[x].bg != "" {
			fmt.Fprintf(&b, `<rect x="%.1f" y="-13" width="%.1f" height="17" fill="%s"/>`, pad+cw*float64(x), cw*float64(j-x), row[x].bg)
		}
		x = j
	}
	for x := 0; x < len(row); {
		if row[x].r == ' ' {
			x++
			continue
		}
		j := x
		for j < len(row) && row[j].r != ' ' && row[j].fg == row[x].fg && row[j].bold == row[x].bold &&
			row[j].faint == row[x].faint {
			j++
		}
		var word strings.Builder
		for _, c := range row[x:j] {
			word.WriteRune(c.r)
		}
		// textLength fits the word to its cells, so that a font narrower or wider than
		// 0.6em (Consolas on Windows, for example) leaves no gaps and causes no overlaps.
		attrs := []string{
			fmt.Sprintf(`x="%.1f"`, pad+cw*float64(x)),
			fmt.Sprintf(`textLength="%.1f" lengthAdjust="spacingAndGlyphs"`, cw*float64(j-x)),
		}
		if row[x].fg != "" {
			attrs = append(attrs, fmt.Sprintf(`fill="%s"`, row[x].fg))
		}
		var class []string
		if row[x].bold {
			class = append(class, "b")
		}
		if row[x].faint {
			class = append(class, "f")
		}
		if len(class) > 0 {
			attrs = append(attrs, fmt.Sprintf(`class="%s"`, strings.Join(class, " ")))
		}
		fmt.Fprintf(&b, `<tspan %s>%s</tspan>`, strings.Join(attrs, " "), xmlEscape(word.String()))
		x = j
	}
	return b.String()
}

// Colors of an agent's screen in the demo, as 256-color SGR sequences.
const (
	sgrReset  = "\x1b[0m"
	sgrDim    = "\x1b[2m"
	sgrBold   = "\x1b[1m"
	sgrDone   = "\x1b[38;5;78m"    // the bullet of a finished tool call
	sgrAccent = "\x1b[1;38;5;174m" // the header of a permission dialog
	sgrChoice = "\x1b[38;5;111m"   // the selected choice
	sgrBusy   = "\x1b[38;5;209m"   // the spinner line while the agent works
	sgrUser   = "\x1b[38;5;246m"   // the prompt mark and what the user typed
	sgrRule   = "\x1b[38;5;240m"   // the rules around the input line
	sgrMode   = "\x1b[38;5;177m"   // the edit mode in the status line
	sgrAdd    = "\x1b[38;5;114m"   // added lines of a diff, passing tests
	sgrDel    = "\x1b[38;5;174m"   // removed lines of a diff, failures
	sgrKey    = "\x1b[38;5;75m"    // keywords in code
	sgrStr    = "\x1b[38;5;180m"   // strings in code
	sgrNum    = "\x1b[38;5;151m"   // numbers in tables
	sgrBranch = "\x1b[38;5;140m"   // the git branch in the status line
)

var (
	toolCall  = regexp.MustCompile(`^⏺ [A-Za-z]+\(`)
	diffLine  = regexp.MustCompile(`^(\s+)(\d+) ([+-]) (.*)$`)
	codeLine  = regexp.MustCompile(`^(\s+)(\d+) (.*)$`)
	keywords  = regexp.MustCompile(`\b(package|import|public|private|final|record|class|interface|return|new|if|else|for|func|type|struct|const|var|def|from|export|async|await|int|long|static|throws|nil|null|true|false|self|in|range)\b`)
	quoted    = regexp.MustCompile(`"[^"]*"`)
	goodWords = regexp.MustCompile(`\b(PASS|ok|passed|Failures: 0|0 errors|BUILD SUCCESSFUL|Successfully|✓)`)
	badWords  = regexp.MustCompile(`\b(FAIL|FAILED|panic|Error|error)\b`)
	numbers   = regexp.MustCompile(`\b\d+(\.\d+)?%?`)
)

// code colors the keywords and strings of a line of code.
func code(s string) string {
	s = quoted.ReplaceAllStringFunc(s, func(q string) string { return sgrStr + q + sgrReset })
	return keywords.ReplaceAllStringFunc(s, func(k string) string { return sgrKey + k + sgrReset })
}

// result colors the output of a tool call: passing tests green, failures red, tables of numbers.
func result(s string) string {
	switch {
	case badWords.MatchString(s) && !strings.Contains(s, "Failures: 0") && !strings.Contains(s, "0 errors"):
		return sgrDel + s + sgrReset
	case goodWords.MatchString(s):
		return sgrAdd + s + sgrReset
	case strings.HasPrefix(strings.TrimSpace(s), "☒"):
		return sgrAdd + s + sgrReset
	case strings.HasPrefix(strings.TrimSpace(s), "◼"):
		return sgrBold + s + sgrReset
	case strings.HasPrefix(strings.TrimSpace(s), "☐"):
		return sgrDim + s + sgrReset
	case strings.HasPrefix(strings.TrimSpace(s), "epoch"):
		return numbers.ReplaceAllStringFunc(s, func(n string) string { return sgrNum + n + sgrReset })
	}
	return s
}

// colorize adds the colors that a coding agent's terminal shows to the plain lines of a demo
// screen, the way the hidden display of the overview reads them from screen. Lines that bring
// their own colors, such as those of a shell, stay as they are.
func colorize(lines []string) []string {
	out := make([]string, len(lines))
	inResult, inDialog := false, false
	for i, l := range lines {
		t := strings.TrimLeft(l, " ")
		indent := l[:len(l)-len(t)]
		if t == "" {
			inResult = false
		}
		switch {
		case strings.Contains(l, "\x1b"):
			out[i] = l
		case t != "" && strings.Trim(t, "─") == "":
			out[i] = sgrRule + l + sgrReset
		case strings.HasPrefix(t, "⏵⏵ "):
			mode, rest, _ := strings.Cut(t, " (")
			if j := strings.LastIndex(rest, "   "); j >= 0 {
				head, tail := rest[:j], strings.TrimLeft(rest[j:], " ")
				pad := rest[j : len(rest)-len(tail)]
				where, branch, _ := strings.Cut(tail, " · ")
				out[i] = indent + sgrMode + mode + sgrReset + sgrDim + " (" + head + pad + where + " · " + sgrReset + sgrBranch + branch + sgrReset
			} else {
				out[i] = indent + sgrMode + mode + sgrReset + sgrDim + " (" + rest + sgrReset
			}
		case toolCall.MatchString(t):
			name, rest, _ := strings.Cut(strings.TrimPrefix(t, "⏺ "), "(")
			out[i] = indent + sgrDone + "⏺" + sgrReset + " " + sgrBold + name + sgrReset + "(" + rest
		case strings.HasPrefix(t, "⏺ "):
			out[i] = indent + "⏺ " + strings.TrimPrefix(t, "⏺ ")
		case strings.HasPrefix(t, "⎿"):
			inResult = true
			out[i] = indent + sgrDim + "⎿" + sgrReset + result(strings.TrimPrefix(t, "⎿"))
		case inResult && diffLine.MatchString(l):
			p := diffLine.FindStringSubmatch(l)
			color := sgrAdd
			if p[3] == "-" {
				color = sgrDel
			}
			out[i] = p[1] + sgrDim + p[2] + sgrReset + " " + color + p[3] + " " + p[4] + sgrReset
		case inResult && codeLine.MatchString(l):
			p := codeLine.FindStringSubmatch(l)
			out[i] = p[1] + sgrDim + p[2] + sgrReset + " " + code(p[3])
		case inResult:
			out[i] = indent + result(t)
		case t == "Bash command" || t == "Create file" || t == "Edit file" || t == "Question":
			inDialog = true
			out[i] = indent + sgrAccent + t + sgrReset
		case inDialog && codeLine.MatchString(l):
			p := codeLine.FindStringSubmatch(l)
			out[i] = p[1] + sgrDim + p[2] + sgrReset + " " + code(p[3])
		case strings.HasPrefix(t, "Do you want to") || (inDialog && strings.HasSuffix(t, "?")):
			out[i] = indent + sgrBold + t + sgrReset
		case strings.HasPrefix(t, "❯ 1."):
			out[i] = indent + sgrChoice + t + sgrReset
		case strings.HasPrefix(t, "❯ "):
			out[i] = indent + sgrUser + "❯ " + strings.TrimPrefix(t, "❯ ") + sgrReset
		case t == "❯":
			out[i] = indent + sgrUser + t + sgrReset
		case strings.HasPrefix(t, "✻ ") || strings.HasPrefix(t, "✽ ") || strings.HasPrefix(t, "✶ "):
			head, rest, _ := strings.Cut(t, " (")
			out[i] = indent + sgrBusy + head + sgrReset + sgrDim + " (" + rest + sgrReset
		case t == "Esc to cancel" || strings.HasPrefix(t, "Build and ") || strings.HasPrefix(t, "Run the ") ||
			strings.HasPrefix(t, "Check the ") || strings.HasPrefix(t, "Show the "):
			out[i] = indent + sgrDim + t + sgrReset
		default:
			out[i] = l
		}
	}
	return out
}

// cellRun is a run of cells of one style in a row of the frames that writeCells writes.
type cellRun struct {
	X     int    `json:"x"`
	Text  string `json:"text"`
	FG    string `json:"fg,omitempty"`
	BG    string `json:"bg,omitempty"`
	Bold  bool   `json:"bold,omitempty"`
	Faint bool   `json:"faint,omitempty"`
}

type cellFrame struct {
	MS   int         `json:"ms"`
	Rows [][]cellRun `json:"rows"`
}

// writeCells writes frames as the cells of a cols×rows terminal, as JSON, for the GIF tool in
// tools/demogif, which needs no parser of escape sequences that way.
func writeCells(path string, frames []frame, cols, rows int) error {
	out := struct {
		Cols   int         `json:"cols"`
		Rows   int         `json:"rows"`
		BG     string      `json:"bg"`
		FG     string      `json:"fg"`
		Frames []cellFrame `json:"frames"`
	}{Cols: cols, Rows: rows, BG: "#1e1e1e", FG: "#d4d4d4"}
	for _, f := range frames {
		cf := cellFrame{MS: int(f.dur / time.Millisecond)}
		for y, row := range parseANSI(f.view) {
			if y >= rows {
				break
			}
			var runs []cellRun
			for x := 0; x < len(row) && x < cols; {
				j := x
				var text strings.Builder
				for j < len(row) && j < cols && row[j].fg == row[x].fg && row[j].bg == row[x].bg && row[j].bold == row[x].bold && row[j].faint == row[x].faint {
					text.WriteRune(row[j].r)
					j++
				}
				if strings.TrimSpace(text.String()) != "" || row[x].bg != "" {
					runs = append(runs, cellRun{X: x, Text: text.String(), FG: row[x].fg, BG: row[x].bg, Bold: row[x].bold, Faint: row[x].faint})
				}
				x = j
			}
			cf.Rows = append(cf.Rows, runs)
		}
		out.Frames = append(out.Frames, cf)
	}
	data, err := json.Marshal(out)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}
