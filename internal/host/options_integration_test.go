//go:build integration

package host

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jagottsicher/switchboard/internal/mux"
	"github.com/jagottsicher/switchboard/internal/restore"
	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/state"
	"github.com/jagottsicher/switchboard/internal/tmux"
)

// TestStartAnyAgent starts every agent in every way the overview offers it, in screen and in tmux, and a
// shell next to them. Only the directory of an installer has the agents.
func TestStartAnyAgent(t *testing.T) {
	realSearch(t)
	sockets, err := os.MkdirTemp("/tmp", "sbo")
	if err != nil {
		t.Fatal(err)
	}
	os.Chmod(sockets, 0o700)
	home := t.TempDir()
	for k, v := range map[string]string{"SCREENDIR": sockets, "TMUX_TMPDIR": sockets, "TMUX": "", "TMUX_PANE": "", "STY": "",
		"HOME": home, "SHELL": "/bin/sh", "XDG_STATE_HOME": filepath.Join(home, "state"), "XDG_CONFIG_HOME": filepath.Join(home, "config")} {
		t.Setenv(k, v)
	}
	// Not the Codex of this machine.
	path := "/usr/bin:/bin"
	for _, name := range []string{"screen", "tmux"} {
		if p, err := exec.LookPath(name); err == nil && !strings.Contains(path, filepath.Dir(p)) {
			path += ":" + filepath.Dir(p)
		}
	}
	t.Setenv("PATH", path)
	work := filepath.Join(home, "src", "shop")
	npm := filepath.Join(home, ".npm-global", "bin")
	for _, d := range []string{work, npm} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	for _, a := range startCommands {
		script := "#!/bin/sh\ncase \"$1\" in --help) echo '  --no-daemon  Run without'; exit ;; esac\necho \"" + a.Program + " got: $*.\"\nexec cat\n"
		if err := os.WriteFile(filepath.Join(npm, a.Program), []byte(script), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	var ids []string
	t.Cleanup(func() {
		for _, id := range ids {
			if s, err := mux.Find(id); err == nil && s.Backend == "" {
				exec.Command("screen", "-S", id, "-X", "quit").Run()
			}
		}
		// The server of this test alone: its socket is in a directory of its own.
		exec.Command("tmux", "-S", filepath.Join(sockets, "tmux-"+strconv.Itoa(os.Getuid()), "default"), "kill-server").Run()
		os.RemoveAll(sockets)
	})

	o, err := (Local{}).StartOptions()
	if err != nil {
		t.Fatal(err)
	}
	if len(o.Agents) != len(startCommands) {
		t.Fatalf("offered: %+v", o.Agents)
	}
	const id = "11111111-2222-4333-8444-555555555555"
	want := map[string]string{} // ID of each session: where it runs
	names := map[string]bool{}
	start := func(in, command string, shell bool) screen.Session {
		t.Helper()
		s, err := (Local{}).StartIn(in, "~/src/shop", command, shell, Size{Cols: 100, Rows: 30})
		if err != nil {
			t.Fatalf("%q in %s: %v", command, in, err)
		}
		ids = append(ids, s.ID)
		if (s.Backend == tmux.Backend) != (in == InTmux) {
			t.Errorf("%s runs in %q, not in %s", s.ID, s.Backend, in)
		}
		if names[s.Name] {
			t.Errorf("two sessions are named %s", s.Name)
		}
		names[s.Name], want[s.ID] = true, in
		return s
	}
	type call struct{ id, in, program, command string }
	var calls []call
	for _, in := range o.Places {
		for _, a := range o.Agents {
			for _, c := range a.Commands {
				calls = append(calls, call{start(in, c, false).ID, in, a.Program, c})
			}
		}
		if s := start(in, "", true); !strings.HasPrefix(s.Name, "shop-sh") {
			t.Errorf("shell %q", s.Name)
		}
	}
	store, _ := state.Open("")
	for _, c := range calls {
		text := c.program + " got: " + strings.TrimSpace(strings.TrimPrefix(c.command, c.program)) + "."
		var lines []string
		for end := time.Now().Add(15 * time.Second); ; time.Sleep(50 * time.Millisecond) {
			lines, _ = mux.Hardcopy(c.id, 0)
			if strings.Contains(strings.Join(lines, "\n"), text) {
				break
			}
			if time.Now().After(end) {
				t.Fatalf("%s in %s: no %q in %q", c.id, c.in, text, lines)
			}
		}
		rec, ok, _ := store.Get(c.id)
		if !ok || !rec.Agent || !strings.HasSuffix(rec.Command, c.command) {
			t.Errorf("%s in %s is marked as %+v", c.id, c.in, rec)
		}
		if got := restore.Resume(rec.Command, id); CommandKind(got) != c.program {
			t.Errorf("%s: resumed as %q", c.id, got)
		}
	}

	// The list has each of them once, with its place, the agents marked as such.
	list, err := (Local{}).List()
	if err != nil {
		t.Fatal(err)
	}
	agents := 0
	for _, s := range list.Sessions {
		in, ok := want[s.ID]
		if !ok {
			t.Errorf("%s is listed twice or was never started", s.ID)
			continue
		}
		delete(want, s.ID)
		if (s.Backend == tmux.Backend) != (in == InTmux) {
			t.Errorf("%s is listed in %q, not in %s", s.ID, s.Backend, in)
		}
		if s.IsAgent() {
			agents++
		} else if !strings.HasPrefix(s.Name, "shop-sh") {
			t.Errorf("%s is not listed as an agent", s.ID)
		}
	}
	if len(want) != 0 || agents != len(calls) {
		t.Errorf("%d of %d agents listed, missing: %v", agents, len(calls), want)
	}
}
