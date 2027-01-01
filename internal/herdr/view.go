package herdr

import (
	"strings"

	"github.com/jagottsicher/switchboard/internal/paneview"
	"github.com/jagottsicher/switchboard/internal/vterm"
)

// viewed is a terminal in which the process pid runs, as a guest sees it.
type viewed struct {
	socket, address string
	pid             int
}

// Viewed returns the terminal at address of the core at socket for a view of the process pid in it.
func Viewed(socket, address string, pid int) paneview.Source { return viewed{socket, address, pid} }

func (v viewed) terminal() (Terminal, error) {
	t, err := find(v.socket, v.address)
	if err == nil && (t.State != "live" || t.PID != v.pid) || isKind(err, "not_found") {
		return t, paneview.ErrEnded
	}
	return t, err
}

// Shoot reads the terminal.
func (v viewed) Shoot() (paneview.Shot, error) {
	t, err := v.terminal()
	if err != nil {
		return paneview.Shot{}, err
	}
	p, err := t.look(0)
	if err != nil {
		return paneview.Shot{}, err
	}
	screen := vterm.New(p.cols, p.rows)
	screen.Write(p.data)
	x, y := screen.Cursor()
	return paneview.Shot{Lines: screen.Lines(), X: x, Y: y, Cursor: !p.hidden(), Cols: p.cols, Rows: p.rows}, nil
}

// hidden reports whether the program hides the cursor.
func (p paint) hidden() bool {
	return strings.LastIndex(string(p.data), "\x1b[?25l") > strings.LastIndex(string(p.data), "\x1b[?25h")
}

// Send types c into the terminal.
func (v viewed) Send(c paneview.Chunk, _ paneview.Shot) error {
	t, err := v.terminal()
	if err != nil {
		return err
	}
	return t.raw(c.Text, c.Paste, false, nil)
}
