//go:build integration

package paneview

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/creack/pty"
)

// A view ends when it is told to, also if nobody reads its terminal any more, as after the connection
// of a guest broke off.
func TestViewEndsWithABlockedTerminal(t *testing.T) {
	if _, err := exec.LookPath("tmux"); err != nil {
		t.Skip("tmux is not installed")
	}
	dir, err := os.MkdirTemp("/tmp", "sbv")
	if err != nil {
		t.Fatal(err)
	}
	// A server of its own, always named by its socket.
	socket := filepath.Join(dir, "s")
	tmux := func(args ...string) string {
		out, _ := exec.Command("tmux", append([]string{"-S", socket, "-f", "/dev/null"}, args...)...).CombinedOutput()
		return strings.TrimSpace(string(out))
	}
	// What changes all the time fills the buffer of the terminal. The pane ends by itself, and the
	// server with it.
	tmux("new-session", "-d", "-x", "200", "-y", "50",
		"end=$(($(date +%s)+12)); i=0; while [ $(date +%s) -lt $end ]; do i=$((i+1)); printf '%0200d\n' $i; done")
	t.Cleanup(func() { os.RemoveAll(dir) })
	f := strings.Fields(tmux("list-panes", "-F", "#{pane_id} #{pane_pid}"))
	if len(f) != 2 {
		t.Fatalf("panes: %q", f)
	}
	bin := os.Getenv("SB_TEST_BIN")
	if bin == "" {
		bin = t.TempDir()
		if out, err := exec.Command("go", "build", "-o", filepath.Join(bin, "switchboard"), "../../cmd/switchboard").CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, out)
		}
	}
	cmd := exec.Command(filepath.Join(bin, "switchboard"), "pane-view", socket, f[0], f[1], "bot")
	ptmx, err := pty.StartWithSize(cmd, &pty.Winsize{Cols: 200, Rows: 50})
	if err != nil {
		t.Fatal(err)
	}
	defer ptmx.Close()
	ended := make(chan struct{})
	go func() { cmd.Wait(); close(ended) }()
	select {
	case <-ended:
		b := make([]byte, 4096)
		n, _ := ptmx.Read(b)
		t.Fatalf("the view ended by itself: %q", b[:n])
	case <-time.After(3 * time.Second): // and nobody reads ptmx
	}
	cmd.Process.Signal(syscall.SIGHUP)
	select {
	case <-ended:
	case <-time.After(3 * time.Second):
		cmd.Process.Kill()
		t.Fatal("the view goes on")
	}
}
