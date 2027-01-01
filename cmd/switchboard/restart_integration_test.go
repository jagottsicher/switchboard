//go:build integration

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const fakeConversation = "11111111-2222-4333-8444-555555555555"

// restartable builds switchboard and an agent that can be restarted, and returns a function that
// runs that switchboard, the path of the agent (a login shell resets PATH, and the real one must
// never start here), and one that reads what the agent logged.
func restartable(t *testing.T) (sb func(args ...string) (string, error), agent string, log func() []string) {
	t.Helper()
	if _, err := os.Stat("/proc/self/environ"); err != nil {
		t.Skip("without /proc, only agents started by switchboard can be restarted")
	}
	return withAgent(t)
}

// withAgent builds switchboard and an agent for a test. It returns a function that runs switchboard, the
// path of the agent, and the log of its starts.
func withAgent(t *testing.T) (sb func(args ...string) (string, error), agent string, log func() []string) {
	t.Helper()
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	if built := os.Getenv("SB_TEST_BIN"); built != "" { // on a machine without Go
		bin = built
	} else {
		buildInto(t, bin)
	}

	t.Cleanup(func() {
		// Agents that were told to end still report it, into directories that are removed next.
		for range 150 {
			if out, _ := exec.Command("pgrep", "-f", bin).Output(); len(out) == 0 {
				return
			}
			time.Sleep(100 * time.Millisecond)
		}
	})
	t.Setenv("SHELL", "/bin/sh")
	t.Setenv("CLAUDE_CONFIG_DIR", filepath.Join(dir, "agent"))
	logFile := filepath.Join(dir, "log")
	t.Setenv("FAKE_LOG", logFile)
	sb = func(args ...string) (string, error) {
		out, err := exec.Command(filepath.Join(bin, "switchboard"), args...).CombinedOutput()
		return string(out), err
	}
	log = func() []string {
		data, _ := os.ReadFile(logFile)
		return strings.Split(strings.TrimSpace(string(data)), "\n")
	}
	return sb, filepath.Join(bin, "claude"), log
}

// buildInto builds switchboard and the fake agent into the directory bin.
func buildInto(t *testing.T, bin string) {
	t.Helper()
	for name, pkg := range map[string]string{"switchboard": ".", "claude": "./testdata/fakeagent"} {
		if out, err := exec.Command("go", "build", "-o", filepath.Join(bin, name), pkg).CombinedOutput(); err != nil {
			t.Fatalf("building %s: %v %s", name, err, out)
		}
	}
}

func TestRestartInTmux(t *testing.T) {
	tmux := inTmux(t)
	sb, agent, log := restartable(t)
	work := t.TempDir()
	tmux("new-session", "-d", "-s", "0", "-n", "api", "-c", work, "-x", "100", "-y", "30", "/bin/sh")
	tmux("send-keys", "-t", "0:", "FAKE_MODE=auto FAKE_MARK=secret1 "+agent+" --model small 'the first task'", "Enter")
	waitUntil(t, "the agent runs", func() bool { return len(log()) == 1 && strings.Contains(log()[0], "small") })
	waitUntil(t, "it is listed", func() bool { out, _ := sb("list"); return strings.Contains(out, ".api") })
	before, _ := sb("list")

	for n := 2; n <= 3; n++ {
		out, err := sb("restart", "api", "--yes")
		if err != nil || !strings.Contains(out, "api restarted\n") {
			t.Fatalf("restart: %v %s", err, out)
		}
		want := "--permission-mode auto --model small --resume " + fakeConversation + "|secret1|" + work
		if l := log(); len(l) != n || l[n-1] != want {
			t.Errorf("started as %q\nwant %q", l, want)
		}
	}
	if after, _ := sb("list"); strings.Fields(after)[4] != strings.Fields(before)[4] {
		t.Errorf("another session:\n%s%s", before, after)
	}
	if screen := tmux("capture-pane", "-p", "-S", "-", "-t", "0:"); strings.Count(screen, "secret1") != 1 {
		t.Errorf("the variable was typed again:\n%s", screen)
	}
	if left, _ := filepath.Glob(filepath.Join(os.Getenv("XDG_STATE_HOME"), "switchboard", "relaunch-*")); len(left) != 0 {
		t.Errorf("left behind: %v", left)
	}
}

func TestRestartInScreen(t *testing.T) {
	inTmux(t) // for directories of its own
	if _, err := exec.LookPath("screen"); err != nil {
		t.Skip("screen is not installed")
	}
	sb, agent, log := restartable(t)
	work := t.TempDir()
	t.Cleanup(func() { sbQuit("api"); sbQuit("draft") })
	if out, err := sb("new", "api", "--in", "screen", "-C", work, "--", "env", "FAKE_MARK=x y", agent); err != nil {
		t.Fatalf("new: %v %s", err, out)
	}
	t.Setenv("FAKE_DRAFT", "half a sentence")
	if out, err := sb("new", "draft", "--in", "screen", "-C", work, "--", agent); err != nil {
		t.Fatalf("new: %v %s", err, out)
	}
	waitUntil(t, "both run", func() bool {
		out, _ := sb("list")
		return len(log()) == 2 && strings.Count(out, "idle") == 2
	})

	out, err := sb("restart", "--all", "--dry-run")
	if err != nil || !strings.Contains(out, "unsent text") || !strings.Contains(out, "--resume "+fakeConversation) || len(log()) != 2 {
		t.Fatalf("dry run: %v %s", err, out)
	}
	// Twice: the first time the session asks whether to close, then a shell runs in it.
	for n := 3; n <= 4; n++ {
		if out, err := sb("restart", "--all", "--yes"); err != nil || !strings.Contains(out, "api restarted\n") {
			t.Fatalf("restart: %v %s", err, out)
		}
		if l := log(); len(l) != n || !strings.HasSuffix(l[n-1], "--resume "+fakeConversation+"|x y|"+work) {
			t.Errorf("started as %q", l)
		}
	}
	if out, err := sb("restart", "draft", "--yes", "--force"); err != nil || !strings.Contains(out, "draft restarted\n") {
		t.Errorf("with --force: %v %s", err, out)
	}
	t.Setenv("STY", strings.Fields(strings.SplitN(mustOut(sb("list")), "\n", 3)[1])[0])
	if out, _ := sb("restart", "--all", "--dry-run"); !strings.Contains(out, "Switchboard itself runs in it") {
		t.Errorf("its own session: %s", out)
	}
}

// An agent whose conversation was sent to the background comes back in that one, not in the older
// one of its terminal, and not at all while the background still works on it.
func TestRestartAfterBackground(t *testing.T) {
	tmux := inTmux(t)
	sb, agent, log := restartable(t)
	work := t.TempDir()
	tmux("new-session", "-d", "-s", "0", "-n", "api", "-c", work, "-x", "100", "-y", "30", "/bin/sh")
	tmux("send-keys", "-t", "0:", agent, "Enter")
	waitUntil(t, "the agent runs", func() bool {
		out, _ := sb("list")
		return len(log()) == 1 && log()[0] != "" && strings.Contains(out, ".api")
	})
	const later = "99999999-2222-4333-8444-555555555555"
	dir := os.Getenv("CLAUDE_CONFIG_DIR")
	os.WriteFile(filepath.Join(dir, "projects", "x", fakeConversation+".jsonl"),
		[]byte(`{"type":"continued-in","continuedInSessionId":"`+later+`"}`+"\n"), 0o600)
	os.WriteFile(filepath.Join(dir, "projects", "x", later+".jsonl"), nil, 0o600)
	job := filepath.Join(dir, "sessions", "1.json")
	os.WriteFile(job, fmt.Appendf(nil, `{"pid":%d,"sessionId":%q,"kind":"bg"}`, os.Getpid(), later), 0o600)
	if out, _ := sb("restart", "api", "--yes", "--force"); !strings.Contains(out, "claude stop 99999999") || len(log()) != 1 {
		t.Fatalf("while the background works: %s", out)
	}
	os.Remove(job)
	out, err := sb("restart", "api", "--yes")
	if l := log(); err != nil || !strings.Contains(out, "api restarted\n") || len(l) != 2 || !strings.Contains(l[1], "--resume "+later) {
		t.Errorf("restart: %v %s\nstarted as %q", err, out, l)
	}
}

// An agent nobody has said anything to yet has no conversation that could be continued.
func TestRestartWithoutConversation(t *testing.T) {
	tmux := inTmux(t)
	sb, agent, log := restartable(t)
	t.Setenv("FAKE_UNUSED", "1")
	work := t.TempDir()
	tmux("new-session", "-d", "-s", "0", "-n", "api", "-c", work, "-x", "100", "-y", "30", "/bin/sh")
	tmux("send-keys", "-t", "0:", agent+" --model small", "Enter")
	waitUntil(t, "the agent runs", func() bool {
		out, _ := sb("list")
		return len(log()) == 1 && log()[0] != "" && strings.Contains(out, ".api")
	})
	out, err := sb("restart", "api", "--yes")
	if l := log(); err != nil || !strings.Contains(out, "api restarted\n") || len(l) != 2 || l[1] != "--model small||"+work {
		t.Errorf("restart: %v %s\nstarted as %q", err, out, l)
	}
}

func mustOut(out string, _ error) string { return out }

func sbQuit(name string) { exec.Command("screen", "-S", name, "-X", "quit").Run() }

// Somebody ends an agent and starts one again in the shell that is left. Codex reports its start only
// with the first prompt, and an agent without hooks never, so what runs decides, not the last report.
func TestStartedAgainByHand(t *testing.T) {
	for _, in := range []string{"screen", "tmux", "herdr-core"} {
		t.Run(in, func(t *testing.T) {
			if _, err := exec.LookPath(in); err != nil && in != "herdr-core" {
				t.Skip(in + " is not installed")
			}
			tmux := inTmux(t)
			endAll := func() { tmux("kill-server") }
			if in == "herdr-core" {
				hc := inHerdr(t)
				endAll = func() { hc("server", "stop") }
			}
			sb, agent, log := restartable(t)
			t.Setenv("FAKE_MODE", "auto")
			t.Cleanup(func() { sbQuit("api") })
			if out, err := sb("new", "api", "--in", in, "-C", t.TempDir(), "--", "/bin/sh"); err != nil {
				t.Fatalf("new: %v %s", err, out)
			}
			send := func(text string) {
				t.Helper()
				if out, err := sb("type", "api", "--", text); err != nil {
					t.Fatalf("type %q: %v %s", text, err, out)
				}
			}
			status := func(want string) func() bool {
				return func() bool { out, _ := sb("list"); return strings.Contains(out, want) }
			}
			send("FAKE_HOOKS=" + filepath.Join(filepath.Dir(agent), "switchboard") + " " + agent)
			waitUntil(t, "the agent", func() bool { return len(log()) == 1 && status("idle")() })
			send("/exit")
			waitUntil(t, "its end", status("exited"))

			send(agent)
			waitUntil(t, "the second agent", func() bool { return len(log()) == 2 && status("idle")() })
			if out, err := sb("restart", "--all", "-n"); err != nil || !strings.Contains(out, "api") {
				t.Errorf("restart leaves it out: %v %s", err, out)
			}
			send("/exit")
			waitUntil(t, "the end that nobody reported", status("exited"))
			if in == "screen" {
				return // the restart of a machine is played in TestScreenAndTmuxAreEqual
			}

			send(agent)
			waitUntil(t, "the third agent", func() bool { return len(log()) == 3 && status("idle")() })
			endAll()
			waitUntil(t, "the end of the server", func() bool { out, _ := sb("list"); return !strings.Contains(out, "api") })
			if out, err := sb("restore", "-n"); err != nil || !strings.Contains(out, "api") || !strings.Contains(out, "claude") {
				t.Errorf("restore leaves it out: %v %s", err, out)
			}
		})
	}
}
