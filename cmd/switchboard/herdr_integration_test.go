//go:build integration

package main

import (
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/jagottsicher/switchboard/internal/mux"
)

// inHerdr gives the test a herdr-core of its own, and returns its command. The program comes from
// $SB_TEST_HERDR_CORE, which the CI sets to a pinned version, or from $PATH. Call it after inTmux.
func inHerdr(t *testing.T) func(args ...string) string {
	t.Helper()
	path := os.Getenv("SB_TEST_HERDR_CORE")
	if path == "" {
		if os.Getenv("CI") != "" {
			t.Fatal("$SB_TEST_HERDR_CORE is not set")
		}
		var err error
		if path, err = exec.LookPath("herdr-core"); err != nil {
			t.Skip("herdr-core is not installed")
		}
	}
	// The path of a socket is limited to about 100 characters.
	dir, err := os.MkdirTemp("/tmp", "sbh")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(path, filepath.Join(dir, "herdr-core")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_RUNTIME_DIR", filepath.Join(dir, "r"))
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	call := func(args ...string) string {
		out, _ := exec.Command(filepath.Join(dir, "herdr-core"), args...).Output()
		return string(out)
	}
	t.Cleanup(func() {
		call("server", "stop")
		os.RemoveAll(dir)
	})
	return call
}

// terminalIn is what these tests read of a terminal of herdr-core.
type terminalIn struct {
	PID  int `json:"pid"`
	Cols int `json:"cols"`
}

func terminalOf(t *testing.T, hc func(args ...string) string, name string) (out terminalIn) {
	t.Helper()
	if err := json.Unmarshal([]byte(hc("get", name)), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// An agent that somebody started by hand in herdr-core, without hooks.
func TestHerdrAgentByHand(t *testing.T) {
	tmux := inTmux(t)
	hc := inHerdr(t)
	sb, agent, log := restartable(t)
	work := t.TempDir()

	// Looking does not start a core.
	if out, err := sb("list"); err != nil {
		t.Fatalf("list without a core: %v %s", err, out)
	}
	if s, _ := filepath.Glob(filepath.Join(os.Getenv("XDG_RUNTIME_DIR"), "herdr-core", "*")); len(s) != 0 {
		t.Fatalf("a list started herdr-core: %v", s)
	}

	hc("run", "--bg", "--name", "api", "--cwd", work, "--", "/bin/sh", "-i")
	hc("run", "--bg", "--name", "other", "--cwd", work, "--", "/bin/sh", "-i")
	lists := func(want ...string) func() bool {
		return func() bool {
			out, _ := sb("list")
			for _, w := range want {
				if !strings.Contains(out, w) {
					return false
				}
			}
			return !strings.Contains(out, ".other") // a shell is no agent
		}
	}
	hc("send", "api", "FAKE_STATUS=idle "+agent)
	waitUntil(t, "the agent", lists(".api", "idle", "herdr-core t1"))
	// What the agent tells herdr-core counts, not the input line that the screen shows all the time.
	hc("send", "api", "/status blocked")
	waitUntil(t, "a question", lists("waiting"))
	if out, err := sb("type", "api", "--", "/status working"); err != nil {
		t.Errorf("typing into a dialog: %v %s", err, out)
	}
	waitUntil(t, "work", lists("working"))

	// A terminal that shows the agent is not another agent.
	tmux("new-session", "-d", "-s", "look", "-x", "90", "-y", "30", "herdr-core attach api")
	waitUntil(t, "the client", func() bool { return terminalOf(t, hc, "api").Cols == 90 })
	waitUntil(t, "its screen", func() bool { return strings.Contains(tmux("capture-pane", "-p", "-t", "look:"), "❯") })
	if out, _ := sb("list"); strings.Count(out, "\n") != 2 {
		t.Errorf("listed twice:\n%s", out)
	}
	tmux("kill-server")

	// A foreign $STY must not take what an agent here reports while the core does not answer.
	socket := filepath.Join(os.Getenv("XDG_RUNTIME_DIR"), "herdr-core", "default.sock")
	hook := func() {
		cmd := exec.Command(filepath.Join(filepath.Dir(agent), "switchboard"), "hook")
		cmd.Env = append(os.Environ(), "STY=99999.foreign", "HC_TERMINAL_ID=t1", "HC_TERMINAL_SOCKET="+socket)
		cmd.Stdin = strings.NewReader(`{"hook_event_name":"SessionStart","session_id":"x"}`)
		cmd.Run()
	}

	// A core that crashed is back after some seconds. Until then, its agents have not ended.
	var status struct {
		PID int `json:"pid"`
	}
	json.Unmarshal([]byte(hc("server", "status")), &status)
	syscall.Kill(status.PID, syscall.SIGKILL)
	hook()
	if f, _ := filepath.Glob(filepath.Join(os.Getenv("XDG_STATE_HOME"), "switchboard", "sessions", "*foreign*")); len(f) != 0 {
		t.Errorf("reported for another session: %v", f)
	}
	if out, _ := sb("list"); !strings.Contains(out, "missing from the list") {
		t.Errorf("while the core is gone:\n%s", out)
	}
	if out, _ := sb("restore", "-n"); strings.Contains(out, "api") {
		t.Errorf("an agent that runs on is to be restored: %s", out)
	}
	waitUntil(t, "the core again", lists(".api", "working"))
	if len(log()) != 1 {
		t.Errorf("started again: %q", log())
	}
}

// herdr-core brings a terminal back that the user wants to keep, but this agent not.
func TestHerdrKeptTerminal(t *testing.T) {
	inTmux(t)
	hc := inHerdr(t)
	sb, agent, log := restartable(t)
	t.Setenv("FAKE_HOOKS", filepath.Join(filepath.Dir(agent), "switchboard"))
	hc("run", "--bg", "--keep", "--name", "api", "--cwd", t.TempDir(), "--", "/bin/sh", "-i")
	env := ""
	for _, v := range []string{"FAKE_HOOKS", "FAKE_LOG", "CLAUDE_CONFIG_DIR", "XDG_STATE_HOME", "XDG_CONFIG_HOME", "PATH"} {
		env += v + "='" + os.Getenv(v) + "' "
	}
	hc("send", "api", env+agent)
	waitUntil(t, "the agent", func() bool { out, _ := sb("list"); return len(log()) == 1 && strings.Contains(out, "idle") })
	hc("server", "stop")
	hc("server", "start")
	waitUntil(t, "the terminal", func() bool { return terminalOf(t, hc, "api").PID > 0 })
	if out, _ := sb("restore", "-n"); !strings.Contains(out, "api") {
		t.Fatalf("the agent is not to be restored: %s", out)
	}
	if out, err := sb("restore"); err != nil {
		t.Fatalf("restore: %v %s", err, out)
	}
	waitUntil(t, "the agent again", func() bool { return len(log()) == 2 })
	if l := log()[1]; !strings.Contains(l, "--resume "+fakeConversation) {
		t.Errorf("started as %q", l)
	}
	if out, _ := sb("list"); !strings.Contains(out, "herdr-core t1 ") || strings.Count(out, "\n") != 2 {
		t.Errorf("not in its terminal:\n%s", out)
	}
}

// A guest sees and uses one terminal and has no way to another.
func TestHerdrGuestView(t *testing.T) {
	inTmux(t)
	hc := inHerdr(t)
	if exec.Command("script", "-qec", "true", "/dev/null").Run() != nil {
		t.Skip("no script command of util-linux")
	}
	_, agent, _ := restartable(t)
	dir := t.TempDir()
	id := strings.TrimSpace(must(t, "new", "bot", "--in", "herdr-core", "-C", dir, "--", "sh", "-c", "stty -isig; echo hello guest; cat -v > got"))
	hc("run", "--bg", "--name", "private", "--", "sh", "-c", "echo TOPSECRET; cat")
	args, err := mux.ViewArgs(id)
	if err != nil {
		t.Fatal(err)
	}
	var log string
	view := func() (*exec.Cmd, io.WriteCloser) {
		log = filepath.Join(t.TempDir(), "log")
		cmd := exec.Command("script", "-qfec", "stty cols 60 rows 20; "+filepath.Join(filepath.Dir(agent), "switchboard")+" "+strings.Join(args, " "), log)
		cmd.Env = append(os.Environ(), "TERM=xterm-256color")
		in, _ := cmd.StdinPipe()
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { in.Close(); cmd.Process.Kill(); cmd.Wait() })
		waitUntil(t, "the screen of the agent", func() bool { b, _ := os.ReadFile(log); return strings.Contains(string(b), "hello guest") })
		return cmd, in
	}
	guest, in := view()
	got := func() string { b, _ := os.ReadFile(filepath.Join(dir, "got")); return string(b) }
	in.Write([]byte("one\x1c\x02c\r")) // neither the key of herdr-core nor one of tmux leads out
	waitUntil(t, "typed text", func() bool { return got() == "one^\\\n" })
	in.Write([]byte("\x02d"))
	if err := guest.Wait(); err != nil {
		t.Errorf("leaving: %v", err)
	}
	if b, _ := os.ReadFile(log); strings.Contains(string(b), "TOPSECRET") || strings.Contains(string(b), "private") {
		t.Errorf("the guest saw more than the agent: %q", b)
	}
	guest, _ = view()
	hc("kill", "bot")
	ended := make(chan struct{})
	go func() { guest.Wait(); close(ended) }()
	select {
	case <-ended:
	case <-time.After(5 * time.Second):
		b, _ := os.ReadFile(log)
		t.Errorf("the view outlives the agent: %s\n%q", hc("get", "bot"), b[max(len(b)-400, 0):])
	}
}

// What switchboard starts first also starts herdr-core. Other terminals must not get the environment of
// that moment.
func TestHerdrCoreGetsACleanEnvironment(t *testing.T) {
	inTmux(t)
	hc := inHerdr(t)
	sb, _, _ := restartable(t)
	t.Setenv("STY", "99999.foreign")
	t.Setenv("FAKE_MARK", "a secret")
	got := filepath.Join(t.TempDir(), "env")
	if out, err := sb("new", "api", "--in", "herdr-core", "--", "sh", "-c", "env > "+got+".own; cat"); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	hc("run", "--", "sh", "-c", "env > "+got)
	var own []byte
	waitUntil(t, "the environment", func() bool { own, _ = os.ReadFile(got + ".own"); return strings.HasSuffix(string(own), "\n") })
	other, err := os.ReadFile(got)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(own), "FAKE_MARK=a secret") || strings.Contains(string(own), "STY=") || !strings.Contains(string(own), "HC_TERMINAL_ID=t1") {
		t.Errorf("the session itself: %s", own)
	}
	if strings.Contains(string(other), "FAKE_MARK") || strings.Contains(string(other), "STY=") {
		t.Errorf("another terminal: %s", other)
	}
}
