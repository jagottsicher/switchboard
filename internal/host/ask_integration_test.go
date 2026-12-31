//go:build integration

package host

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestAskOnExitAgainstRealScreen starts agents the way the overview does, under zsh and bash, lets
// them end and answers the question whether to close the session: y closes it, Enter and Ctrl-C
// keep a working shell, and a failure shows its status first.
func TestAskOnExitAgainstRealScreen(t *testing.T) {
	if _, err := exec.LookPath("screen"); err != nil {
		t.Skip("screen not installed")
	}
	screens, err := os.MkdirTemp("/tmp", "sba")
	if err != nil {
		t.Fatal(err)
	}
	os.Chmod(screens, 0o700)
	dir := t.TempDir()
	t.Setenv("SCREENDIR", screens)
	t.Setenv("TMUX_TMPDIR", screens)
	t.Setenv("TMUX", "")
	t.Setenv("STY", "")
	t.Setenv("XDG_STATE_HOME", filepath.Join(dir, "state"))
	t.Cleanup(func() { os.RemoveAll(screens) })

	for _, shell := range []string{"zsh", "bash"} {
		path, err := exec.LookPath(shell)
		if err != nil {
			t.Logf("%s not installed", shell)
			continue
		}
		t.Run(shell, func(t *testing.T) {
			t.Setenv("SHELL", path)
			// zsh asks new users to set up a configuration file; an empty one skips that.
			t.Setenv("ZDOTDIR", dir)
			os.WriteFile(filepath.Join(dir, ".zshrc"), nil, 0o600)
			// Ubuntu sets up the completion for every zsh. That takes a while the first time, and it
			// asks about directories others may write to, as on the machines of GitHub; either
			// swallows what is typed below.
			os.WriteFile(filepath.Join(dir, ".zshenv"), []byte("skip_global_compinit=1\n"), 0o600)
			for _, c := range []struct {
				name, command, answer string
				kept                  bool
				show                  string
			}{
				{"yes", "true", "y\r", false, ""},
				{"enter", "true", "\r", true, ""},
				{"interrupt", "true", "\003", true, ""},
				// As Codex ends: in the middle of its picture, with the terminal still raw.
				{"killed", `sh -c "stty raw -echo; clear; printf 'old picture\r\nstill here\033[1;4H'; kill -TERM \$\$"`, "y\r", false,
					"The command exited with status 143."},
				{"killed-kept", `sh -c "stty raw -echo; kill -TERM \$\$"`, "\r", true, "The command exited with status 143."},
				{"failure", "sh -c 'exit 3'", "n\r", true, "The command exited with status 3."},
			} {
				s, err := startAgentNamed(shell+"-"+c.name, place{}, dir, c.command, "", Size{})
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { exec.Command("screen", "-S", s.ID, "-X", "quit").Run() })
				// screen writes the hardcopy after the command returns, so a single read may come
				// too early; everything that must show is checked in one wait.
				waitFor(t, c.name+": the question and "+c.show, func() bool {
					text := screenText(s.ID)
					return strings.Contains(text, "Close this session? [y/N]") && strings.Contains(text, c.show)
				})
				if err := exec.Command("screen", "-S", s.ID, "-p", "0", "-X", "stuff", c.answer).Run(); err != nil {
					t.Fatal(err)
				}
				if !c.kept {
					waitFor(t, c.name+": the session ends", func() bool { return !alive(s.ID) })
					continue
				}
				// The kept shell must run commands. The prompt of a long path may wrap, so the
				// output is compared without whitespace.
				time.Sleep(300 * time.Millisecond)
				exec.Command("screen", "-S", s.ID, "-p", "0", "-X", "stuff", "echo kept$((40+2))\r").Run()
				waitFor(t, c.name+": the kept shell answers", func() bool {
					return strings.Contains(strings.Join(strings.Fields(screenText(s.ID)), ""), "kept42")
				})
			}
		})
	}
}

func screenText(id string) string {
	f := filepath.Join(os.Getenv("SCREENDIR"), "hardcopy")
	defer os.Remove(f)
	if exec.Command("screen", "-S", id, "-p", "0", "-X", "hardcopy", f).Run() != nil {
		return ""
	}
	data, _ := os.ReadFile(f)
	return string(data)
}

func alive(id string) bool {
	out, _ := exec.Command("screen", "-ls").CombinedOutput()
	return strings.Contains(string(out), id)
}

func waitFor(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(8 * time.Second); !ok(); time.Sleep(100 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("timed out waiting for %s", what)
		}
	}
}
