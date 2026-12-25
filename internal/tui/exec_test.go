package tui

import (
	"bytes"
	"io"
	"os/exec"
	"strings"
	"testing"

	"github.com/creack/pty"
)

// runOnTerminal runs c on a terminal of the given width and returns what it wrote.
func runOnTerminal(t *testing.T, c execCmd, width uint16) string {
	t.Helper()
	ptmx, tty, err := pty.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer ptmx.Close()
	if err := pty.Setsize(ptmx, &pty.Winsize{Cols: width, Rows: 20}); err != nil {
		t.Fatal(err)
	}
	got := make(chan string)
	go func() {
		var b bytes.Buffer
		io.Copy(&b, ptmx) // ends with an error on Linux once the terminal is closed
		got <- b.String()
	}()
	c.SetStdout(tty)
	c.Run()
	tty.Close()
	return <-got
}

func TestExecErasesTheDetachMessage(t *testing.T) {
	const id = "12345.a-long-session-name" // 41 cells with the text around it
	ended := func() bool { return true }
	alive := func() bool { return false }
	for _, c := range []struct {
		name, script, session string
		gone                  func() bool
		width                 uint16
		want                  string
	}{
		{"one line", "printf bye", id, alive, 80, "bye\r\x1b[1A\x1b[J"},
		{"exactly full", "printf bye", id, alive, 41, "bye\r\x1b[1A\x1b[J"},
		{"wrapped", "printf bye", id, alive, 30, "bye\r\x1b[2A\x1b[J"},
		{"the session ended", "printf bye", id, ended, 30, "bye\r\x1b[1A\x1b[J"},
		{"failure", "printf broken; exit 1", id, alive, 80, "broken"},
		{"not an attach", "printf text", "", nil, 80, "text"},
	} {
		cmd := execCmd{Cmd: exec.Command("sh", "-c", c.script), session: c.session, gone: c.gone}
		if got := runOnTerminal(t, cmd, c.width); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
	// Without a terminal there is nothing to erase.
	var out bytes.Buffer
	c := execCmd{Cmd: exec.Command("true"), session: id}
	c.SetStdout(&out)
	if c.Run(); out.Len() > 0 {
		t.Errorf("wrote %q to something that is no terminal", out.String())
	}
}

func TestMessageLinesNeverTooMany(t *testing.T) {
	// "Ä" is one cell, or one visible and one invisible character.
	if n := messageLines(strings.Repeat("Ä", 10), 10); n != 1 {
		t.Errorf("messageLines = %d, want 1", n)
	}
	if n := messageLines(strings.Repeat("ä", 11), 10); n != 2 {
		t.Errorf("messageLines = %d, want 2", n)
	}
	if n := messageLines("", 10); n != 1 {
		t.Errorf("messageLines = %d for an empty message", n)
	}
}
