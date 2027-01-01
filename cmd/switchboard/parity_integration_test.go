//go:build integration

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// differs lists the steps of TestScreenAndTmuxAreEqual whose result differs, with the reason. Without
// a reason, there is no difference: what switchboard does with an agent must not depend on where the
// agent runs. The table in the README ("What is different") says the same to the user.
var differs = map[string]string{
	"place": "a pane has a place among windows, which a session of screen does not have",
}

// anyOrder are the steps whose lines have no fixed order: what changed last comes first, and two agents
// that start together become idle in either order.
var anyOrder = map[string]bool{"list": true, "list after a rename": true, "restorable": true, "restore": true,
	"restored as": true, "list after the restore": true}

// TestScreenAndTmuxAreEqual takes the same steps with agents in screen, in tmux and in herdr-core.
func TestScreenAndTmuxAreEqual(t *testing.T) {
	if _, err := exec.LookPath("screen"); err != nil {
		t.Skip("screen is not installed")
	}
	results := map[string]map[string]string{}
	var order []string
	for _, in := range []string{"screen", "tmux", "herdr-core"} {
		t.Run(in, func(t *testing.T) {
			got := map[string]string{}
			results[in] = got
			names := steps(t, in, func(step, result string) { got[step] = result })
			if len(names) > len(order) {
				order = names
			}
		})
	}
	if inHerdr := results["herdr-core"]; len(inHerdr) > 0 { // it is not installed everywhere
		for _, step := range order {
			// herdr-core does not tell whether somebody is attached.
			a, b := strings.ReplaceAll(results["tmux"][step], " detached", ""), inHerdr[step]
			if a != b && step != "place" {
				t.Errorf("%s differs\ntmux:       %s\nherdr-core: %s", step, a, b)
			}
		}
	}
	for _, step := range order {
		a, b := results["screen"][step], results["tmux"][step]
		if reason, ok := differs[step]; ok {
			if a == b {
				t.Errorf("%s: no longer different (%s); remove it from the list and the README", step, reason)
			}
			continue
		}
		if a != b {
			t.Errorf("%s differs\nscreen: %s\ntmux:   %s", step, a, b)
		}
	}
}

// steps runs everything a user does with an agent, in screen or in tmux, and passes on what came of
// each step, without what must differ, such as PIDs and times.
func steps(t *testing.T, in string, result func(step, result string)) (names []string) {
	tmux := inTmux(t)
	var hc func(args ...string) string
	if in == "herdr-core" {
		hc = inHerdr(t)
	}
	sb, agent, log := restartable(t)
	t.Setenv("FAKE_HOOKS", filepath.Join(filepath.Dir(agent), "switchboard"))
	t.Setenv("FAKE_MODE", "auto")
	work := t.TempDir()
	pids := regexp.MustCompile(`\b\d{3,}\.`)
	spaces := regexp.MustCompile(` +`)
	ends := regexp.MustCompile(`(?m) +$`) // a line that comes last would have none
	step := func(name string, out string, err error) string {
		t.Helper()
		names = append(names, name)
		clean := pids.ReplaceAllString(strings.ReplaceAll(strings.ReplaceAll(out, work, "WORK"), filepath.Dir(agent), "BIN"), "PID.")
		clean = regexp.MustCompile(`\d+-[0-9a-f]{6}\b`).ReplaceAllString(clean, "MESSAGE")
		clean = regexp.MustCompile(`tmux [\w-]+:\d+\.\d+ |herdr-core t\w+ `).ReplaceAllString(clean, "")
		clean = regexp.MustCompile(`\b\d+s\b|\d\d:\d\d:\d\d`).ReplaceAllString(clean, "TIME")
		clean = ends.ReplaceAllString(spaces.ReplaceAllString(clean, " "), "")
		if anyOrder[name] { // sorted without the PIDs, which differ from run to run
			clean = sorted(clean)
		}
		result(name, fmt.Sprintf("%s [%v]", strings.TrimSpace(clean), err))
		return out
	}
	run := func(name string, args ...string) string {
		t.Helper()
		out, err := sb(args...)
		return step(name, out, err)
	}
	quit := func(n string) {
		if in == "tmux" {
			tmux("kill-session", "-t", "="+n)
			return
		}
		if in == "herdr-core" {
			hc("kill", n)
			return
		}
		sbQuit(n)
	}
	// What still runs would write into the directories of the test while they are removed.
	t.Cleanup(func() {
		for _, n := range []string{"api", "web", "echo", "gateway"} {
			sbQuit(n)
		}
		if in == "tmux" {
			tmux("kill-server") // the one of this test: TMUX_TMPDIR is still set
		}
		for range 50 {
			if exec.Command("pgrep", "-f", filepath.Dir(agent)).Run() != nil {
				return
			}
			time.Sleep(100 * time.Millisecond)
		}
	})

	run("start", "new", "api", "--in", in, "-C", work, "--", agent)
	// This one is found only through a $PATH that no login shell sets.
	t.Setenv("PATH", filepath.Dir(agent)+":"+os.Getenv("PATH"))
	run("start another", "new", "web", "--in", in, "-C", work, "--", filepath.Base(agent), "--resume", "77777777-2222-4333-8444-555555555555")
	run("start a program", "new", "echo", "--in", in, "-C", work, "--", "sh", "-c", "echo ready; cat -v > typed")
	waitUntil(t, "the agents", func() bool { out, _ := sb("list"); return len(log()) == 2 && strings.Count(out, "idle") == 2 })
	waitUntil(t, "the program", func() bool { out, _ := sb("peek", "echo"); return strings.Contains(out, "ready") })
	run("name taken", "new", "api", "--in", in, "--", "cat")
	list := run("list", "list")
	place := ""
	for _, l := range strings.Split(list, "\n") {
		if strings.Contains(l, ".api ") {
			place = strings.Join(strings.Fields(l)[1:3], " ")
		}
	}
	step("place", place, nil)
	// Only the line without symbols: a hardcopy of screen 4 garbles those, which tmux does not.
	screen, err := sb("peek", "api")
	last := strings.Split(strings.TrimSpace(screen), "\n")
	step("peek", last[len(last)-1], err)
	run("history", "history", "api")

	for _, text := range []string{"plain", `a\b^c $HOME "q" 'x' #{pane_id} ;`, "ä ö ü € 😀", "two\nlines", strings.Repeat("long ", 400), "-x"} {
		if out, err := sb("type", "echo", "--", text); err != nil {
			t.Fatalf("type %q: %v %s", text, err, out)
		}
	}
	typed := func() string { b, _ := os.ReadFile(filepath.Join(work, "typed")); return string(b) }
	waitUntil(t, "all that was typed", func() bool { return strings.HasSuffix(typed(), "-x\n") })
	step("typed", typed(), nil)

	run("team", "team", "create", "shop", "api", "web")
	run("tell", "tell", "web", "hello")
	run("tell with a file", "tell", "web", "see this", "--file", filepath.Join(work, "typed"))
	key := "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIOMqqnkVzrm0SdG6UOoqKLsabgH5C9okWi0dh2l9GKJl anna"
	os.WriteFile(filepath.Join(work, "anna.pub"), []byte(key+"\n"), 0o600)
	run("guest", "guest", "add", "anna", filepath.Join(work, "anna.pub"))
	run("share", "share", "api", "--with", "anna", "--allow", "attach")
	run("unshare", "unshare", "api", "--from", "anna")

	if in == "tmux" {
		tmux("rename-window", "-t", "api:", "gateway")
	} else if in == "herdr-core" {
		hc("label", "api", "switchboard.name=gateway")
	} else if out, err := exec.Command("screen", "-S", "api", "-X", "sessionname", "gateway").CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	waitUntil(t, "the new name", func() bool { out, _ := sb("list"); return strings.Contains(out, ".gateway ") })
	run("list after a rename", "list")
	run("teams after a rename", "team", "list")
	run("restart", "restart", "gateway", "--yes")
	waitUntil(t, "the agent again", func() bool { return len(log()) == 3 })
	step("restarted as", log()[2], nil)

	// The end of everything at once, as when the machine goes down.
	waitUntil(t, "all idle", func() bool { out, _ := sb("list"); return strings.Count(out, "idle") == 2 })
	quit("echo")
	waitUntil(t, "the end of the program", func() bool { out, _ := sb("list"); return !strings.Contains(out, ".echo ") })
	if in == "tmux" {
		tmux("kill-server")
	} else if in == "herdr-core" {
		hc("server", "stop")
	} else {
		out, _ := exec.Command("screen", "-ls").Output()
		// Only the IDs at the start of the lines: the list also holds times, and 00:15 is no process but,
		// as 0, the whole group of this test.
		for _, m := range regexp.MustCompile(`(?m)^\s+(\d{2,})\.`).FindAllStringSubmatch(string(out), -1) {
			if pid, _ := strconv.Atoi(m[1]); pid > 1 {
				syscall.Kill(pid, syscall.SIGKILL)
			}
		}
		time.Sleep(300 * time.Millisecond)
		// The directory of the sockets is empty after a restart of the machine.
		sockets, _ := filepath.Glob(filepath.Join(os.Getenv("SCREENDIR"), "*"))
		for _, s := range sockets {
			os.Remove(s)
		}
		rebooted(t)
	}
	time.Sleep(500 * time.Millisecond)
	out, err := sb("restore", "-n")
	step("restorable", out, err)
	out, err = sb("restore")
	step("restore", out, err)
	waitUntil(t, "the agents after the restore", func() bool { return len(log()) == 5 })
	step("restored as", strings.Join(log()[3:], "\n"), nil)
	waitUntil(t, "both idle", func() bool { out, _ := sb("list"); return strings.Count(out, "idle") == 2 })
	out, err = sb("list")
	step("list after the restore", out, err)
	run("teams after the restore", "team", "list")
	return names
}

// rebooted lets the restore file say that the machine has restarted since.
func rebooted(t *testing.T) {
	t.Helper()
	files, _ := filepath.Glob(filepath.Join(os.Getenv("XDG_STATE_HOME"), "switchboard", "restore-*.json"))
	if len(files) != 1 {
		t.Fatalf("restore files: %v", files)
	}
	data, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatal(err)
	}
	data = regexp.MustCompile(`"boot": "[^"]*"`).ReplaceAll(data, []byte(`"boot": "before"`))
	if err := os.WriteFile(files[0], data, 0o600); err != nil {
		t.Fatal(err)
	}
}

func sorted(text string) string {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	slices.Sort(lines)
	return strings.Join(lines, "\n")
}
