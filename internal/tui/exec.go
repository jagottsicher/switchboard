package tui

import (
	"io"
	"os"
	"os/exec"
)

// execCmd runs a command for tea.Exec on the terminal of the overview, except for the streams the
// command has set itself: a guest's attach brings the guest's terminal along. started, if set,
// learns the process once it runs.
type execCmd struct {
	*exec.Cmd
	started func(*os.Process)
}

func (c execCmd) Run() error {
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
