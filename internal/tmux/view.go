package tmux

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/jagottsicher/switchboard/internal/paneview"
)

// viewed is the pane id of the server at socket in which the process pid runs, as a guest sees it. tmux
// knows a pane by this ID wherever it is.
type viewed struct {
	socket, id string
	pid        int
}

// Viewed returns the pane id of the server at socket for a view of the process pid in it.
func Viewed(socket, id string, pid int) paneview.Source { return viewed{socket, id, pid} }

var shotFormat = "#{pane_pid} #{cursor_x} #{cursor_y} #{cursor_flag} #{pane_width} #{pane_height} " +
	"#{keypad_cursor_flag} #{pane_dead} #{pane_in_mode} #{pane_synchronized}"

// Shoot reads the pane. What tmux itself shows in the
// pane, such as copy mode or a list of sessions, is not part of it.
func (v viewed) Shoot() (paneview.Shot, error) {
	out, err := run(v.socket, "", "display-message", "-p", "-t", v.id, shotFormat, ";", "capture-pane", "-e", "-p", "-t", v.id)
	if err != nil {
		return paneview.Shot{}, err
	}
	head, body, _ := strings.Cut(out, "\n")
	f := strings.Fields(head)
	if len(f) != 10 || f[0] != strconv.Itoa(v.pid) || f[7] != "0" {
		return paneview.Shot{}, paneview.ErrEnded
	}
	n := make([]int, len(f))
	for i := range f {
		n[i], _ = strconv.Atoi(f[i])
	}
	s := paneview.Shot{X: n[1], Y: n[2], Cursor: n[3] == 1, Cols: n[4], Rows: n[5], AppKeys: n[6] == 1}
	switch {
	case n[8] > 0:
		s.Busy = "the owner is scrolling, keys wait"
	case n[9] == 1:
		s.Busy = "synchronize-panes is on, keys wait"
	}
	for _, l := range strings.Split(strings.TrimSuffix(body, "\n"), "\n") {
		s.Lines = append(s.Lines, plainSGR(l))
	}
	return s, nil
}

var arrow = regexp.MustCompile("\x1b\\[([ABCDHF])")

// Send types c into the pane.
func (v viewed) Send(c paneview.Chunk, s paneview.Shot) error {
	socket, id := v.socket, v.id
	if c.Paste {
		buffer := fmt.Sprintf("switchboard-%d-%d", os.Getpid(), buffers.Add(1))
		if _, err := run(socket, c.Text, "load-buffer", "-b", buffer, "-"); err != nil {
			return err
		}
		_, err := run(socket, "", "paste-buffer", "-d", "-p", "-r", "-b", buffer, "-t", id)
		return err
	}
	text := c.Text
	if s.AppKeys {
		text = arrow.ReplaceAllString(text, "\x1bO$1")
	}
	for len(text) > 0 {
		n := min(len(text), 500)
		// Keys for what the owner has open in the pane are dropped.
		if err := pressKeys(socket, id, "-H"+hexKeys(text[:n])); err != nil && !errors.Is(err, ErrTaken) {
			return err
		}
		text = text[n:]
	}
	return nil
}

// buffers numbers the paste buffers of this process: each text has one of its own, because others may
// be typing into other panes at the same time.
var buffers atomic.Int64

// ViewArgs returns the arguments with which switchboard shows the pane to a guest, see package paneview.
func (p Pane) ViewArgs() []string {
	return []string{"pane-view", p.Socket, p.ID, strconv.Itoa(p.PID), p.Name()}
}

var (
	// osc matches the sequences with which tmux marks links, up to their end.
	osc = regexp.MustCompile("\x1b\\][^\x07\x1b]*(?:\x07|\x1b\\\\)")
	// lineDrawing maps the letters of the alternate character set to what they draw.
	lineDrawing = strings.NewReplacer("j", "┘", "k", "┐", "l", "┌", "m", "└", "n", "┼", "q", "─", "t", "├", "u", "┤",
		"v", "┴", "w", "┬", "x", "│", "a", "▒", "`", "◆", "~", "·", "f", "°", "g", "±", "o", "⎺", "s", "⎽", "0", "█",
		"y", "≤", "z", "≥", "{", "π", "|", "≠", "}", "£", "h", "␤", "i", "␋", "p", "⎻", "r", "⎼")
)

// plainSGR leaves only text and colors of a line that tmux captured: links lose their address, and
// lines that a program drew with the alternate character set become the characters they look like.
func plainSGR(line string) string {
	line = osc.ReplaceAllString(line, "")
	if !strings.Contains(line, "\x0e") {
		return line
	}
	var b strings.Builder
	for i, part := range strings.Split(line, "\x0e") {
		if i == 0 {
			b.WriteString(part)
			continue
		}
		drawn, rest, _ := strings.Cut(part, "\x0f")
		// Not the letters of the color sequences in between.
		for len(drawn) > 0 {
			at := strings.Index(drawn, "\x1b[")
			if at < 0 {
				at = len(drawn)
			}
			b.WriteString(lineDrawing.Replace(drawn[:at]))
			drawn = drawn[at:]
			if end := strings.IndexByte(drawn, 'm'); end >= 0 {
				b.WriteString(drawn[:end+1])
				drawn = drawn[end+1:]
			} else {
				break
			}
		}
		b.WriteString(rest)
	}
	return b.String()
}
