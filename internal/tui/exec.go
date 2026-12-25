package tui

import (
	"fmt"
	"io"
	"os"
	"os/exec"

	"github.com/charmbracelet/x/ansi"
	terminal "github.com/charmbracelet/x/term"
)

// execCmd runs a command for tea.Exec on the terminal of the overview, except for the streams the
// command has set itself: a guest's attach brings the guest's terminal along. started, if set,
// learns the process once it runs. session, if set, is the ID of the session the command attaches
// to; gone tells whether it has ended.
type execCmd struct {
	*exec.Cmd
	started func(*os.Process)
	session string
	gone    func() bool
}

// Run runs the command. After a detach, screen returns to the normal screen of the terminal, the
// one with the shell, and writes "[detached from ID]" there. The overview covers that at once, and
// all of these lines would show up together when it ends. So Run erases the line. After an error,
// everything stays.
func (c execCmd) Run() error {
	err := c.run()
	if err == nil && c.session != "" {
		c.eraseDetached()
	}
	return err
}

// eraseDetached erases what screen wrote last on the terminal. It goes up by the number of lines
// that took and never more, because the output of the shell is above. Restoring a saved cursor
// instead would not do: xterm and screen itself then go to the first line of the terminal.
func (c execCmd) eraseDetached() {
	f, ok := c.Stdout.(interface{ Fd() uintptr })
	if !ok {
		return
	}
	// The terminal may have been resized during the attach.
	width, _, err := terminal.GetSize(f.Fd())
	if err != nil || width <= 0 {
		return
	}
	lines := messageLines("[detached from "+c.session+"]", width)
	// The end of the session has a message of its own, which may take fewer lines.
	if end := messageLines("[screen is terminating]", width); lines != end && c.gone != nil && c.gone() {
		lines = end
	}
	fmt.Fprintf(c.Stdout, "\r\x1b[%dA\x1b[J", lines)
}

// messageLines returns how many lines msg takes at least in a terminal of the given width. screen
// may write every byte of a character that is not ASCII as one of its own, of which the terminal
// does not show those from 0x80 to 0x9f.
func messageLines(msg string, width int) int {
	single := 0
	for i := range len(msg) {
		if msg[i] < 0x80 || msg[i] >= 0xa0 {
			single++
		}
	}
	cells := min(single, ansi.StringWidth(msg))
	return max((cells+width-1)/width, 1)
}

func (c execCmd) run() error {
	if err := c.Start(); err != nil {
		return err
	}
	if c.started != nil {
		c.started(c.Process)
	}
	return c.Wait()
}

func (c execCmd) SetStdin(r io.Reader) {
	if c.Stdin == nil {
		c.Stdin = r
	}
}

func (c execCmd) SetStdout(w io.Writer) {
	if c.Stdout == nil {
		c.Stdout = w
	}
}

func (c execCmd) SetStderr(w io.Writer) {
	if c.Stderr == nil {
		c.Stderr = w
	}
}
