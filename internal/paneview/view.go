// Package paneview shows one agent to a guest who attaches to it, and nothing else of the owner.
//
// A guest gets no client of tmux. A client shows whole windows, so it would show the other panes there,
// a pane that is swapped in, and the lists of all sessions that the owner opens in the pane, from which
// its user could go anywhere. Nor may a guest reach the socket of herdr-core, which knows no rights:
// whoever does can read and use all terminals. Instead, View draws the content of the one pane and types
// into it.
package paneview

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/term"
)

// ErrDetached says that the user of a view left it.
var ErrDetached = errors.New("detached")

// ErrEnded says that the program in the pane is not the one the view was opened for any more.
var ErrEnded = errors.New("the agent has ended")

// How often a view looks at the pane: soon after a key was pressed, and otherwise. Variables so that
// tests can change them.
var (
	viewSoon = 30 * time.Millisecond
	viewIdle = 150 * time.Millisecond
)

// viewEnd is how long a view that is told to end may take to put the terminal in order.
const viewEnd = 500 * time.Millisecond

// Shot is the content of a pane at one moment.
type Shot struct {
	Lines      []string // with colors as SGR sequences, and nothing else
	X, Y       int      // the cursor
	Cursor     bool
	Cols, Rows int
	AppKeys    bool   // the program wants the arrow keys as in application mode
	Busy       string // why it takes no keys now
}

// Chunk is text for a pane, as a paste or as keys.
type Chunk struct {
	Text  string
	Paste bool
}

// Source is the pane that a view shows.
type Source interface {
	// Shoot reads the pane. It returns ErrEnded when the program the view was opened for is gone.
	Shoot() (Shot, error)
	// Send types c into the pane, which looks like s.
	Send(c Chunk, s Shot) error
}

// frame draws s on a terminal of cols×rows, with a line about the agent called label at the bottom. Of
// a larger pane, it shows the part around the cursor.
func (s Shot) frame(label string, cols, rows int) string {
	height := max(rows-1, 1)
	top, left := 0, 0
	if s.Rows > height {
		top = min(max(s.Y-height+2, 0), s.Rows-height)
	}
	if s.X >= cols {
		left = s.X - cols + 1
	}
	var b strings.Builder
	b.WriteString("\x1b[?25l")
	for i := range height {
		fmt.Fprintf(&b, "\x1b[%d;1H\x1b[0m", i+1)
		if top+i < len(s.Lines) {
			b.WriteString(ansi.Cut(s.Lines[top+i], left, left+cols))
		}
		b.WriteString("\x1b[0m\x1b[K")
	}
	bar := " " + label + " · Ctrl-b d: back"
	if s.Busy != "" {
		bar += " · " + s.Busy
	}
	fmt.Fprintf(&b, "\x1b[%d;1H\x1b[7m%s\x1b[0m\x1b[K", rows, ansi.Truncate(bar+" ", cols, ""))
	if y, x := s.Y-top, s.X-left; s.Cursor && y >= 0 && y < height && x >= 0 && x < cols {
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

// feed takes what was typed and returns what goes on. With ErrDetached, the user wants to leave.
func (k *keys) feed(in []byte) (out []Chunk, err error) {
	in = append(k.held, in...)
	k.held = nil
	add := func(b byte) {
		if n := len(out); n == 0 || out[n-1].Paste != k.paste {
			out = append(out, Chunk{Paste: k.paste})
		}
		out[len(out)-1].Text += string([]byte{b})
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

// View shows the pane of src on the terminal tty until its user presses Ctrl-b d, the program in the
// pane ends, or this process is told to end. label names the agent.
func View(src Source, label string, tty *os.File) error {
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
	// The signal to end goes to the whole process group. If it hits a command that is being asked,
	// that is the end of the view, not a failure.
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
	var s Shot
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
			if s, err = src.Shoot(); err != nil {
				return failed(err)
			}
			for _, c := range chunks {
				if s.Busy != "" {
					break
				}
				if err := src.Send(c, s); err != nil {
					return failed(err)
				}
			}
			wait = viewSoon
		case <-timer.C:
			if s, err = src.Shoot(); err != nil {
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
