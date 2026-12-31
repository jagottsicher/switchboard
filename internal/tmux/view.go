package tmux

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/term"
)

// A guest who attaches to an agent gets no client of tmux. A client shows whole windows, so it would
// show the other panes there, a pane that is swapped in, and the lists of all sessions that the
// owner opens in the pane, from which its user could go anywhere. Instead, View draws the content of
// the one pane, which tmux knows by an ID of its own wherever it is, and types into it.

// ErrDetached says that the user of a view left it.
var ErrDetached = errors.New("detached")

// errEnded says that the program in the pane is not the one the view was opened for any more.
var errEnded = errors.New("the agent has ended")

// How often a view looks at the pane: soon after a key was pressed, and otherwise. Variables so that
// tests can change them.
var (
	viewSoon = 30 * time.Millisecond
	viewIdle = 150 * time.Millisecond
)

// viewEnd is how long a view that is told to end may take to put the terminal in order.
const viewEnd = 500 * time.Millisecond

// Shot is the content of a pane at one moment.
type shot struct {
	lines      []string
	x, y       int // the cursor
	cursor     bool
	cols, rows int
	appKeys    bool // the program wants the arrow keys as in application mode
	busy       string
}

var shotFormat = "#{pane_pid} #{cursor_x} #{cursor_y} #{cursor_flag} #{pane_width} #{pane_height} " +
	"#{keypad_cursor_flag} #{pane_dead} #{pane_in_mode} #{pane_synchronized}"

// shoot reads the pane id, in which the process pid must still run. What tmux itself shows in the
// pane, such as copy mode or a list of sessions, is not part of it.
func shoot(socket, id string, pid int) (shot, error) {
	out, err := run(socket, "", "display-message", "-p", "-t", id, shotFormat, ";", "capture-pane", "-e", "-p", "-t", id)
	if err != nil {
		return shot{}, err
	}
	head, body, _ := strings.Cut(out, "\n")
	f := strings.Fields(head)
	if len(f) != 10 || f[0] != strconv.Itoa(pid) || f[7] != "0" {
		return shot{}, errEnded
	}
	n := make([]int, len(f))
	for i := range f {
		n[i], _ = strconv.Atoi(f[i])
	}
	s := shot{x: n[1], y: n[2], cursor: n[3] == 1, cols: n[4], rows: n[5], appKeys: n[6] == 1}
	switch {
	case n[8] > 0:
		s.busy = "the owner is scrolling, keys wait"
	case n[9] == 1:
		s.busy = "synchronize-panes is on, keys wait"
	}
	for _, l := range strings.Split(strings.TrimSuffix(body, "\n"), "\n") {
		s.lines = append(s.lines, plainSGR(l))
	}
	return s, nil
}

// frame draws s on a terminal of cols×rows, with a line about the agent called label at the bottom. Of
// a larger pane, it shows the part around the cursor.
func (s shot) frame(label string, cols, rows int) string {
	height := max(rows-1, 1)
	top, left := 0, 0
	if s.rows > height {
		top = min(max(s.y-height+2, 0), s.rows-height)
	}
	if s.x >= cols {
		left = s.x - cols + 1
	}
	var b strings.Builder
	b.WriteString("\x1b[?25l")
	for i := range height {
		fmt.Fprintf(&b, "\x1b[%d;1H\x1b[0m", i+1)
		if top+i < len(s.lines) {
			b.WriteString(ansi.Cut(s.lines[top+i], left, left+cols))
		}
		b.WriteString("\x1b[0m\x1b[K")
	}
	bar := " " + label + " · Ctrl-b d: back"
	if s.busy != "" {
		bar += " · " + s.busy
	}
	fmt.Fprintf(&b, "\x1b[%d;1H\x1b[7m%s\x1b[0m\x1b[K", rows, ansi.Truncate(bar+" ", cols, ""))
	if y, x := s.y-top, s.x-left; s.cursor && y >= 0 && y < height && x >= 0 && x < cols {
		fmt.Fprintf(&b, "\x1b[%d;%dH\x1b[?25h", y+1, x+1)
	}
	return b.String()
}

const pasteStart, pasteEnd = "\x1b[200~", "\x1b[201~"

// keys turns what the user of a view typed into what goes to the pane.
type keys struct {
	prefix bool   // Ctrl-b was pressed
	paste  bool   // between pasteStart and pasteEnd
	held   []byte // the beginning of what may become a marker of a paste
}

// chunk is text for the pane, as a paste or as keys.
type chunk struct {
	text  string
	paste bool
}

// feed takes what was typed and returns what goes on. With ErrDetached, the user wants to leave.
func (k *keys) feed(in []byte) (out []chunk, err error) {
	in = append(k.held, in...)
	k.held = nil
	add := func(b byte) {
		if n := len(out); n == 0 || out[n-1].paste != k.paste {
			out = append(out, chunk{paste: k.paste})
		}
		out[len(out)-1].text += string([]byte{b})
	}
	for i := 0; i < len(in); i++ {
		marker := pasteStart
		if k.paste {
			marker = pasteEnd
		}
		rest := in[i:]
		if bytes.HasPrefix(rest, []byte(marker)) {
			k.paste = !k.paste
			i += len(marker) - 1
			continue
		}
		if len(rest) > 2 && len(rest) < len(marker) && strings.HasPrefix(marker, string(rest)) {
			k.held = bytes.Clone(rest)
			break
		}
		switch b := in[i]; {
		case k.paste:
			add(b)
		case k.prefix:
			k.prefix = false
			switch b {
			case 'd':
				return out, ErrDetached
			case 0x02:
				add(b)
			}
		case b == 0x02:
			k.prefix = true
		default:
			add(b)
		}
	}
	return out, nil
}

var arrow = regexp.MustCompile("\x1b\\[([ABCDHF])")

// send types c into the pane.
func (c chunk) send(socket, id string, appKeys bool) error {
	if c.paste {
		buffer := fmt.Sprintf("switchboard-%d-%d", os.Getpid(), buffers.Add(1))
		if _, err := run(socket, c.text, "load-buffer", "-b", buffer, "-"); err != nil {
			return err
		}
		_, err := run(socket, "", "paste-buffer", "-d", "-p", "-r", "-b", buffer, "-t", id)
		return err
	}
	text := c.text
	if appKeys {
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

// View shows the pane id of the server at socket on the terminal tty until its user presses Ctrl-b d,
// the process pid in the pane ends, or this process is told to end. label names the agent.
func View(socket, id string, pid int, label string, tty *os.File) error {
	old, err := term.MakeRaw(tty.Fd())
	if err != nil {
		return err
	}
	told := make(chan os.Signal, 1)
	signal.Notify(told, syscall.SIGHUP, syscall.SIGTERM, syscall.SIGINT)
	defer signal.Stop(told)
	stop, done := make(chan struct{}), make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-told:
		case <-done:
			return
		}
		close(stop)
		select {
		case <-done:
		case <-time.After(viewEnd):
			// When the connection of the guest breaks off, nobody reads the terminal any more, and
			// writing to it waits for ever.
			discard(tty.Fd())
			os.Exit(0)
		}
	}()
	// The signal to end goes to the whole process group. If it hits a tmux that is being asked, that
	// is the end of the view, not a failure.
	failed := func(err error) error {
		select {
		case <-stop:
			return nil
		case <-time.After(200 * time.Millisecond):
			return err
		}
	}
	resized := make(chan os.Signal, 1)
	signal.Notify(resized, syscall.SIGWINCH)
	defer signal.Stop(resized)
	// The other screen, and pastes marked as such.
	io.WriteString(tty, "\x1b[?1049h\x1b[?2004h")
	defer func() {
		io.WriteString(tty, "\x1b[?2004l\x1b[0m\x1b[?25h\x1b[?1049l")
		term.Restore(tty.Fd(), old)
	}()

	// Reading ends with this process.
	typed := make(chan []byte)
	go func() {
		defer close(typed)
		for {
			b := make([]byte, 4096)
			n, err := tty.Read(b)
			if n > 0 {
				typed <- b[:n]
			}
			if err != nil {
				return
			}
		}
	}()

	var k keys
	var shown string
	var s shot
	timer := time.NewTimer(0)
	defer timer.Stop()
	for {
		wait := viewIdle
		select {
		case <-stop:
			discard(tty.Fd())
			return nil
		case <-resized:
			shown = ""
		case in, ok := <-typed:
			if !ok {
				return nil
			}
			chunks, err := k.feed(in)
			if err != nil {
				return err
			}
			// As it is now, not as it was when it was drawn last.
			if s, err = shoot(socket, id, pid); err != nil {
				return failed(err)
			}
			for _, c := range chunks {
				if s.busy != "" {
					break
				}
				if err := c.send(socket, id, s.appKeys); err != nil {
					return failed(err)
				}
			}
			wait = viewSoon
		case <-timer.C:
			if s, err = shoot(socket, id, pid); err != nil {
				return failed(err)
			}
			cols, rows, err := term.GetSize(tty.Fd())
			if err != nil || cols < 1 || rows < 1 {
				cols, rows = 80, 24
			}
			if f := s.frame(label, cols, rows); f != shown {
				if _, err := io.WriteString(tty, f); err != nil {
					return err
				}
				shown = f
			}
		}
		timer.Reset(wait)
	}
}

// buffers numbers the paste buffers of this process: each text has one of its own, because others may
// be typing into other panes at the same time.
var buffers atomic.Int64

// ViewArgs returns the arguments with which switchboard shows the pane to a guest, see View.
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
