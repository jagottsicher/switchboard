//go:build integration

package main

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/jagottsicher/switchboard/internal/host"
	"github.com/jagottsicher/switchboard/internal/mux"
	"github.com/jagottsicher/switchboard/internal/talk"
)

// inTmux gives the test a tmux server and a screen directory of its own, and returns a function
// that calls that tmux.
func inTmux(t *testing.T) func(args ...string) string {
	t.Helper()
	if _, err := exec.LookPath("tmux"); err != nil {
		t.Skip("tmux not installed")
	}
	isolate(t)
	// The path of a socket is limited to about 100 characters.
	dir, err := os.MkdirTemp("/tmp", "sbt")
	if err != nil {
		t.Fatal(err)
	}
	os.Mkdir(filepath.Join(dir, "s"), 0o700)
	t.Setenv("TMUX_TMPDIR", dir)
	t.Setenv("SCREENDIR", filepath.Join(dir, "s"))
	for _, v := range []string{"STY", "WINDOW", "TMUX", "TMUX_PANE"} {
		t.Setenv(v, "")
	}
	call := func(args ...string) string {
		out, _ := exec.Command("tmux", args...).CombinedOutput()
		return strings.TrimSpace(string(out))
	}
	t.Cleanup(func() { call("kill-server"); os.RemoveAll(dir) })
	return call
}

func TestTmuxSessions(t *testing.T) {
	tmux := inTmux(t)
	dir := t.TempDir()
	got := filepath.Join(dir, "got")

	// Started by switchboard, listed, read and typed into like a screen session.
	id := strings.TrimSpace(must(t, "new", "api", "--in", "tmux", "-C", dir, "--", "sh", "-c", "echo ready; cat > "+got))
	if !strings.HasSuffix(id, ".api") {
		t.Fatalf("new: %q", id)
	}
	if out := must(t, "list"); !strings.Contains(out, id) || !strings.Contains(out, "tmux api:0.0 detached") {
		t.Errorf("list: %s", out)
	}
	waitUntil(t, "output", func() bool { return strings.Contains(must(t, "peek", "api"), "ready") })
	text := `a\b^c $HOME ; "q" äö #{pane_id};`
	must(t, "type", "api", text)
	must(t, "type", "api", "--", "-x")
	waitUntil(t, "typed text", func() bool { b, _ := os.ReadFile(got); return string(b) == text+"\n-x\n" })
	if _, err := run(t, "", "new", "api", "--in", "tmux", "--", "true"); err == nil {
		t.Error("two sessions with one name")
	}

	// Where the text would not reach only the agent, nothing is typed.
	pane := tmux("list-panes", "-a", "-F", "#{pane_id}")
	tmux("copy-mode", "-t", pane)
	if _, err := run(t, "", "type", "--force", "api", "lost"); err == nil || !strings.Contains(err.Error(), "copy mode") {
		t.Errorf("typing in copy mode: %v", err)
	}
	tmux("send-keys", "-t", pane, "-X", "cancel")
	tmux("split-window", "-t", pane, "cat")
	tmux("set-option", "-w", "-t", pane, "synchronize-panes", "on")
	if _, err := run(t, "", "type", "--force", "api", "everywhere"); err == nil || !strings.Contains(err.Error(), "synchronize-panes") {
		t.Errorf("typing into synchronized panes: %v", err)
	}
	tmux("set-option", "-w", "-t", pane, "synchronize-panes", "off")
	// The pane beside it runs no agent and stays out of the list.
	if out := must(t, "list"); strings.Count(out, "tmux") != 1 {
		t.Errorf("list with a plain pane: %s", out)
	}

	// A renamed window and a moved pane stay the same member of a team, as with screen.
	must(t, "team", "create", "shop", "api", "web")
	tmux("rename-window", "-t", pane, "gateway")
	must(t, "list")
	tmux("break-pane", "-d", "-s", pane, "-n", "gateway")
	if out := must(t, "team", "list"); !strings.Contains(out, "gateway, web") {
		t.Errorf("team: %s", out)
	}
	must(t, "type", "gateway", "by the new name")
	waitUntil(t, "text by the new name", func() bool { b, _ := os.ReadFile(got); return strings.HasSuffix(string(b), "by the new name\n") })
	tmux("kill-pane", "-t", pane)
	if out := must(t, "list"); strings.Contains(out, "gateway") {
		t.Errorf("list after the end: %s", out)
	}
}

// The hook of an agent that nobody started with switchboard makes its pane known.
func TestTmuxHooksAndMessages(t *testing.T) {
	tmux := inTmux(t)
	tmux("new-session", "-d", "-s", "0", "-c", t.TempDir(), "cat")
	tmux("rename-window", "-t", "0:", "shop.front: end")
	if out := must(t, "list"); strings.Contains(out, "tmux") {
		t.Errorf("a plain pane is listed: %s", out)
	}
	f := strings.Fields(tmux("list-panes", "-a", "-F", "#{socket_path} #{pane_id} #{pane_pid}"))
	t.Setenv("TMUX", f[0]+",1,0")
	t.Setenv("TMUX_PANE", f[1])
	ask(t, event("UserPromptSubmit", "a", ""))
	id := f[2] + ".shop-front-end"
	if got := mux.Own(os.Getenv); got != id {
		t.Fatalf("own session %q, want %q", got, id)
	}
	if out := must(t, "list"); !strings.Contains(out, id) || !strings.Contains(out, "working") {
		t.Errorf("list: %s", out)
	}

	// One in tmux, one in screen, in one team.
	if _, err := exec.LookPath("screen"); err != nil {
		t.Skip("screen not installed")
	}
	t.Setenv("TMUX", "")
	t.Setenv("TMUX_PANE", "")
	other := strings.TrimSpace(must(t, "new", "api", "--in", "screen", "--", "sleep", "60"))
	t.Cleanup(func() { exec.Command("screen", "-S", other, "-X", "quit").Run() })
	must(t, "team", "create", "mixed", "api", "shop-front-end")
	t.Setenv("STY", other)
	must(t, "tell", id, "hello tmux")
	t.Setenv("STY", "")
	t.Setenv("TMUX", f[0]+",1,0")
	t.Setenv("TMUX_PANE", f[1])
	if out := must(t, "talk", "inbox"); !strings.Contains(out, "hello tmux") {
		t.Errorf("inbox: %s", out)
	}
	must(t, "tell", "api", "hello screen")
	if store, err := talkStore(); err != nil {
		t.Fatal(err)
	} else if n, _, _ := store.Unread(other); n != 1 {
		t.Errorf("%d messages for the screen session", n)
	}
	if got := ask(t, event("SessionStart", "a", "")); !strings.Contains(got, `session "shop-front-end"`) || !strings.Contains(got, `"mixed"`) {
		t.Errorf("the agent is told %q", got)
	}
}

// Attaching must not disturb those who look at the same tmux session.
func TestTmuxAttachKeepsOthers(t *testing.T) {
	tmux := inTmux(t)
	id := strings.TrimSpace(must(t, "new", "one", "--in", "tmux", "--", "cat"))
	tmux("new-window", "-t", "one:", "-n", "two", "cat")
	client := func(cols string, args ...string) *exec.Cmd {
		t.Helper()
		// script gives the client a terminal.
		cmd := exec.Command("script", "-qec", "stty cols "+cols+" rows 30; "+strings.Join(args, " "), "/dev/null")
		if _, err := exec.LookPath("script"); err != nil || exec.Command("script", "-qec", "true", "/dev/null").Run() != nil {
			t.Skip("no script command of util-linux")
		}
		cmd.Env = append(os.Environ(), "TERM=xterm-256color")
		in, _ := cmd.StdinPipe()
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { in.Close(); cmd.Process.Kill(); cmd.Wait() })
		return cmd
	}
	client("120", "tmux", "attach", "-t", "one:two")
	waitUntil(t, "the first client", func() bool { return strings.Contains(tmux("list-clients", "-F", "#{window_name}"), "two") })
	attach := mux.AttachCmd(id)
	var quoted []string
	for _, a := range attach.Args {
		quoted = append(quoted, "'"+strings.ReplaceAll(a, "'", `'\''`)+"'")
	}
	client("70", quoted...)
	waitUntil(t, "the second client", func() bool { return strings.Count(tmux("list-clients"), "\n") == 1 })
	views := tmux("list-clients", "-F", "#{window_name} #{window_width}")
	if !strings.Contains(views, "two 120") || !strings.Contains(views, "one 70") {
		t.Errorf("clients: %s", views)
	}
	if out := must(t, "list"); strings.Count(out, id) != 1 || !strings.Contains(out, "tmux one:0.0 attached") {
		t.Errorf("list: %s", out)
	}
	detached := false
	clients := tmux("list-clients", "-F", "#{client_tty} #{window_name}")
	for _, c := range strings.Split(clients, "\n") {
		if tty, ok := strings.CutSuffix(c, " one"); ok {
			detached = true
			if out := tmux("detach-client", "-t", tty); out != "" {
				t.Errorf("detaching %s: %s", tty, out)
			}
		}
	}
	if !detached {
		t.Fatalf("no client to detach: %s", clients)
	}
	t.Cleanup(func() {
		if t.Failed() { // It hung twice in CI, and never elsewhere.
			ps, _ := exec.Command("sh", "-c", "ps -eo pid,ppid,stat,args | grep -E '[s]witchboard-view|[t]mux.*attach|[s]cript -q' | cut -c1-160").Output()
			t.Logf("sessions:\n%s\nclients:\n%s\nprocesses:\n%s", tmux("list-sessions"),
				tmux("list-clients", "-F", "#{client_tty} #{session_name} #{window_name} #{client_flags}"), ps)
		}
	})
	waitUntil(t, "the view to go", func() bool { return tmux("list-sessions", "-F", "#{session_name}") == "one" })
}

// What the user runs in a pane is no agent, and does not become one by calling switchboard.
func TestTmuxCommandsDoNotMarkTheirPane(t *testing.T) {
	tmux := inTmux(t)
	tmux("new-session", "-d", "-s", "0", "cat")
	f := strings.Fields(tmux("list-panes", "-a", "-F", "#{socket_path} #{pane_id}"))
	t.Setenv("TMUX", f[0]+",1,0")
	t.Setenv("TMUX_PANE", f[1])
	must(t, "team", "list")
	run(t, "", "talk", "inbox")
	if out := must(t, "list"); strings.Contains(out, "tmux") {
		t.Errorf("the pane of the user is listed: %s", out)
	}
	if ownSession() != "" {
		t.Errorf("own session %q", ownSession())
	}
	must(t, "notify", "from an agent")
	if out := must(t, "list"); !strings.Contains(out, "from an agent") {
		t.Errorf("an agent that reports is not listed: %s", out)
	}
}

// Over ssh and in cron there is often no UTF-8 locale, and on macOS /tmp is a link.
func TestTmuxPlainLocaleAndLinkedSocket(t *testing.T) {
	tmux := inTmux(t)
	real := os.Getenv("TMUX_TMPDIR")
	link := real + "-link"
	if err := os.Symlink(real, link); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Remove(link) })
	for _, v := range []string{"LANG", "LC_CTYPE", "LC_ALL"} {
		t.Setenv(v, "C")
	}
	id := strings.TrimSpace(must(t, "new", "grün", "--in", "tmux", "--", "sh", "-c", "echo bereit für dich; cat"))
	// Inside, tmux names the socket by its real path; the user came by the link.
	t.Setenv("TMUX", tmux("display-message", "-p", "#{socket_path}")+",1,0")
	t.Setenv("TMUX_TMPDIR", link)
	if out := must(t, "list"); strings.Count(out, id) != 1 || !strings.HasSuffix(id, ".grün") {
		t.Errorf("list of %s: %s", id, out)
	}
	waitUntil(t, "umlauts on the screen", func() bool { return strings.Contains(must(t, "peek", "grün"), "bereit für dich") })
}

// Two agents side by side in one window can be told apart, and stay so.
func TestTmuxAgentsInOneWindow(t *testing.T) {
	tmux := inTmux(t)
	tmux("new-session", "-d", "-s", "0", "cat")
	tmux("rename-window", "-t", "0:", "shop")
	tmux("split-window", "-t", "0:", "cat")
	panes := strings.Split(tmux("list-panes", "-a", "-F", "#{socket_path} #{pane_id}"), "\n")
	for i, p := range panes {
		f := strings.Fields(p)
		t.Setenv("TMUX", f[0]+",1,0")
		t.Setenv("TMUX_PANE", f[1])
		ask(t, event("UserPromptSubmit", string(rune('a'+i)), ""))
	}
	t.Setenv("TMUX", "")
	t.Setenv("TMUX_PANE", "")
	if out := must(t, "list"); !strings.Contains(out, ".shop ") || !strings.Contains(out, ".shop-2 ") {
		t.Fatalf("list: %s", out)
	}
	must(t, "team", "create", "pair", "shop-2")
	must(t, "tell", "shop-2", "only for the second")
	tmux("rename-window", "-t", "0:", "store")
	if out := must(t, "team", "list"); !strings.Contains(out, "store-2") || strings.Contains(out, "store,") {
		t.Errorf("team after a rename: %s", out)
	}
	if _, err := run(t, "", "new", "store", "--in", "tmux", "--", "cat"); err == nil {
		t.Error("the name of a pane was given away")
	}
	if _, err := exec.LookPath("screen"); err == nil {
		if out, err := run(t, "", "new", "store", "--in", "screen", "--", "sleep", "5"); err == nil {
			t.Errorf("screen and tmux with one name: %s", out)
		}
	}
}

// Moving a pane into the window of another agent and back must not change the teams of either.
func TestTmuxMovedPaneKeepsItsTeams(t *testing.T) {
	tmux := inTmux(t)
	for _, n := range []string{"bot", "mate"} {
		must(t, "new", n, "--in", "tmux", "--", "cat")
	}
	must(t, "team", "create", "one", "bot")
	must(t, "team", "create", "two", "mate")
	pane := tmux("list-panes", "-t", "bot:", "-F", "#{pane_id}")
	check := func(what, bot string) {
		t.Helper()
		if out := must(t, "list"); !strings.Contains(out, "."+bot+" ") || !strings.Contains(out, ".mate ") {
			t.Errorf("%s: list: %s", what, out)
		}
		teams, err := loadTeams()
		if err != nil {
			t.Fatal(err)
		}
		if a, b := teams.Teams[0].Members, teams.Teams[1].Members; strings.Join(a, " ") != bot || strings.Join(b, " ") != "mate" {
			t.Errorf("%s: teams %v and %v", what, a, b)
		}
	}
	tmux("join-pane", "-d", "-s", pane, "-t", "mate:")
	check("joined", "bot")
	tmux("break-pane", "-d", "-s", pane, "-n", "bot")
	check("broken out", "bot")
	tmux("rename-window", "-t", pane, "renamed")
	check("renamed", "renamed")
}

// A server that hangs is no server without agents.
func TestTmuxThatHangs(t *testing.T) {
	tmux := inTmux(t)
	id := strings.TrimSpace(must(t, "new", "bot", "--in", "tmux", "--", "cat"))
	must(t, "team", "create", "shop", "bot", "other")
	must(t, "tell", "bot", "keep this")
	pid, _ := strconv.Atoi(tmux("display-message", "-p", "#{pid}"))
	syscall.Kill(pid, syscall.SIGSTOP)
	t.Cleanup(func() { syscall.Kill(pid, syscall.SIGCONT) })
	start := time.Now()
	list, err := host.NewLocal().List()
	if err != nil || !list.Incomplete || list.Warn == nil || !strings.Contains(list.Warn.Error(), "tmux did not answer") {
		t.Errorf("list: %+v, %v", list, err)
	}
	if _, err := talk.Resolve("bot"); err == nil || !strings.Contains(err.Error(), "did not answer") {
		t.Errorf("resolve: %v", err)
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Errorf("it took %s", d)
	}
	syscall.Kill(pid, syscall.SIGCONT)
	store, err := talkStore()
	if err != nil {
		t.Fatal(err)
	}
	if n, _, _ := store.Unread(id); n != 1 {
		t.Errorf("%d messages left", n)
	}
}

// Two texts at the same time go to one agent each.
func TestTmuxTypesInParallel(t *testing.T) {
	inTmux(t)
	dir := t.TempDir()
	ids := map[string]string{}
	for _, n := range []string{"a", "b"} {
		ids[n] = strings.TrimSpace(must(t, "new", n, "--in", "tmux", "-C", dir, "--", "sh", "-c", "cat > "+n))
	}
	done := make(chan error)
	for n, id := range ids {
		go func() {
			var err error
			for range 15 {
				err = errors.Join(err, mux.Stuff(id, 0, n, true))
			}
			done <- err
		}()
	}
	for range ids {
		if err := <-done; err != nil {
			t.Error(err)
		}
	}
	for n := range ids {
		waitUntil(t, "all lines of "+n, func() bool {
			got, _ := os.ReadFile(filepath.Join(dir, n))
			return string(got) == strings.Repeat(n+"\n", 15)
		})
	}
}

// A new agent gets the environment of whoever starts it, as in screen, and not that of the server.
// Secrets in it do not show up in the arguments of a process.
func TestTmuxEnvironment(t *testing.T) {
	tmux := inTmux(t)
	sb, _, _ := restartable(t)
	tmux("new-session", "-d", "-s", "first", "cat")
	t.Setenv("SB_TEST_TOKEN", "s3cret")
	if out, err := sb("new", "bot", "--in", "tmux", "--", "sh", "-c", "echo got $SB_TEST_TOKEN in $TMUX_PANE; cat"); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	waitUntil(t, "the variable", func() bool { out, _ := sb("peek", "bot"); return strings.Contains(out, "got s3cret in %") })
	if out, _ := exec.Command("ps", "-eo", "args").Output(); strings.Contains(string(out), "s3cret") {
		t.Error("the secret is in the arguments of a process")
	}
	if left, _ := filepath.Glob(filepath.Join(os.Getenv("XDG_STATE_HOME"), "switchboard", "relaunch-*")); len(left) != 0 {
		t.Errorf("left behind: %v", left)
	}
}

// A guest attached to an agent in tmux sees its pane and nothing else, whatever keys they press and
// whatever the owner does around it, and does not disturb the owner.
func TestTmuxGuestIsConfined(t *testing.T) {
	tmux := inTmux(t)
	if exec.Command("script", "-qec", "true", "/dev/null").Run() != nil {
		t.Skip("no script command of util-linux")
	}
	_, agent, _ := restartable(t)
	bin := filepath.Join(filepath.Dir(agent), "switchboard")
	dir := t.TempDir()
	id := strings.TrimSpace(must(t, "new", "bot", "--in", "tmux", "-C", dir, "--", "sh", "-c", "echo hello guest; cat -v > got"))
	tmux("new-session", "-d", "-s", "private", "-n", "secret", "echo TOPSECRET; cat")
	tmux("bind-key", "-n", "F5", "switch-client", "-t", "private")
	client := func(cols string, args []string) (*exec.Cmd, io.WriteCloser, func() string) {
		t.Helper()
		var quoted []string
		for _, a := range args {
			quoted = append(quoted, "'"+strings.ReplaceAll(a, "'", `'\''`)+"'")
		}
		log := filepath.Join(t.TempDir(), "log")
		cmd := exec.Command("script", "-qfec", "stty cols "+cols+" rows 20; "+strings.Join(quoted, " "), log)
		cmd.Env = append(os.Environ(), "TERM=xterm-256color")
		in, _ := cmd.StdinPipe()
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { in.Close(); cmd.Process.Kill(); cmd.Wait() })
		return cmd, in, func() string { b, _ := os.ReadFile(log); return string(b) }
	}
	clients := func() string { return tmux("list-clients", "-F", "#{session_name} #{window_width}") }
	client("120", []string{"tmux", "attach", "-t", "bot"})
	waitUntil(t, "the owner", func() bool { return clients() == "bot 120" })
	attach := func() (*exec.Cmd, io.WriteCloser, func() string) {
		args, err := mux.ViewArgs(id)
		if err != nil {
			t.Fatal(err)
		}
		return client("60", append([]string{bin}, args...))
	}
	guest, in, saw := attach()
	waitUntil(t, "the screen of the agent", func() bool { return strings.Contains(saw(), "hello guest") })

	pane := tmux("list-panes", "-t", "bot:", "-F", "#{pane_id}")
	got := func() string { b, _ := os.ReadFile(filepath.Join(dir, "got")); return string(b) }
	in.Write([]byte("one\x02:\x02s\x02c\x02w\x02x\r")) // Ctrl-b takes the next key, and it does nothing
	waitUntil(t, "typed text", func() bool { return got() == "one\n" })
	in.Write([]byte("\x1b[15~\x01:\x02\x02\r"))
	waitUntil(t, "special keys", func() bool { return got() == "one\n^[[15~^A:^B\n" })
	in.Write([]byte("\x1b[200~a\nb\x1b[201~\r"))
	waitUntil(t, "a paste", func() bool { return strings.HasSuffix(got(), "a\nb\n") })

	// What the owner opens in the pane is none of the guest's business, and keys do not act on it.
	before := got()
	tmux("set-buffer", "of the owner")
	for _, mode := range [][]string{{"choose-tree", "-s"}, {"choose-buffer"}, {"copy-mode"}} {
		tmux(append(mode, "-t", pane)...)
		time.Sleep(300 * time.Millisecond)
		in.Write([]byte("k\r:q\x1b[A\r"))
		time.Sleep(300 * time.Millisecond)
		if c := clients(); c != "bot 120" {
			t.Fatalf("%v: a key of the guest moved a client: %s", mode, c)
		}
		if tmux("display-message", "-p", "-t", pane, "#{pane_in_mode}") != "1" {
			t.Errorf("%v: a key of the guest ended it", mode)
		}
		tmux("send-keys", "-t", pane, "-X", "cancel")
		tmux("send-keys", "-t", pane, "q")
		waitUntil(t, "the end of "+mode[0], func() bool { return tmux("display-message", "-p", "-t", pane, "#{pane_in_mode}") == "0" })
	}
	// Whatever happens to its window, the view stays with the pane.
	tmux("split-window", "-d", "-t", pane, "echo TOPSECRET; cat")
	time.Sleep(300 * time.Millisecond)
	tmux("swap-pane", "-d", "-s", pane, "-t", "private:secret")
	time.Sleep(300 * time.Millisecond)
	in.Write([]byte("still here\r"))
	waitUntil(t, "text after the swap", func() bool { return strings.HasSuffix(got(), "still here\n") && got() != before })
	if out := saw(); strings.Contains(out, "TOPSECRET") || strings.Contains(out, "private") || strings.Contains(out, "secret") {
		t.Errorf("the guest saw more than the agent: %q", out)
	}
	if c := clients(); c != "bot 120" {
		t.Errorf("clients: %s", c)
	}

	in.Write([]byte("\x02d"))
	if err := guest.Wait(); err != nil {
		t.Errorf("leaving: %v", err)
	}
	guest, _, _ = attach()
	time.Sleep(300 * time.Millisecond)
	tmux("kill-pane", "-t", pane)
	guest.Wait() // it ends with the agent
}

// The agent runs with a $TMUX_TMPDIR that the overview does not have.
func TestTmuxServerElsewhere(t *testing.T) {
	tmux := inTmux(t)
	tmux("new-session", "-d", "-s", "0", "-n", "api", "cat")
	f := strings.Fields(tmux("list-panes", "-a", "-F", "#{socket_path} #{pane_id}"))
	t.Setenv("TMUX", f[0]+",1,0")
	t.Setenv("TMUX_PANE", f[1])
	ask(t, event("SessionStart", "a", ""))
	t.Setenv("TMUX", "")
	t.Setenv("TMUX_PANE", "")
	t.Setenv("TMUX_TMPDIR", t.TempDir())
	if out := must(t, "list"); !strings.Contains(out, ".api ") {
		t.Errorf("list: %s", out)
	}
}

// From inside the same tmux, the client switches, and the key that is named leads back.
func TestTmuxSwitchNamesTheWayBack(t *testing.T) {
	tmux := inTmux(t)
	if exec.Command("script", "-qec", "true", "/dev/null").Run() != nil {
		t.Skip("no script command of util-linux")
	}
	tmux("new-session", "-d", "-s", "main", "-n", "over", "cat")
	tmux("set-option", "-g", "prefix", "C-a")
	client := exec.Command("script", "-qec", "tmux attach -t main", "/dev/null")
	client.Env = append(os.Environ(), "TERM=xterm-256color")
	in, _ := client.StdinPipe()
	if err := client.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { in.Close(); client.Process.Kill(); client.Wait() })
	where := func() string { return tmux("list-clients", "-F", "#{pane_id}") }
	over := tmux("list-panes", "-t", "main:over", "-F", "#{pane_id}")
	waitUntil(t, "the client", func() bool { return where() == over })
	socket := tmux("display-message", "-p", "#{socket_path}")
	far := strings.TrimSpace(must(t, "new", "far", "--in", "tmux", "--", "cat"))
	mark := func(pane string) string {
		t.Setenv("TMUX", socket+",1,0")
		t.Setenv("TMUX_PANE", pane)
		defer t.Setenv("TMUX", "")
		return mux.Claim(os.Getenv)
	}
	window := mark(tmux("new-window", "-d", "-P", "-F", "#{pane_id}", "-t", "main:", "-n", "near", "cat"))
	pane := mark(tmux("split-window", "-d", "-P", "-F", "#{pane_id}", "-t", "main:over", "cat"))
	for _, tt := range []struct{ id, key string }{{far, "L"}, {window, "l"}, {pane, ";"}} {
		t.Setenv("TMUX", socket+",1,0")
		t.Setenv("TMUX_PANE", over)
		cmd := mux.AttachCmd(tt.id)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v %s", tt.id, err, out)
		}
		if where() == over {
			t.Errorf("%s: the client did not switch", tt.id)
		}
		if log := tmux("show-messages"); !strings.Contains(log, "C-a "+tt.key+" leads back to switchboard") {
			t.Errorf("%s: not told %q in %s", tt.id, tt.key, log)
		}
		in.Write([]byte("\x01" + tt.key))
		waitUntil(t, "the way back with "+tt.key, func() bool { return where() == over })
	}
}

// The place of a pane is shown as it is now, whatever happens to its window, and the agent stays
// the same one all the while.
func TestTmuxPlaceFollowsThePane(t *testing.T) {
	tmux := inTmux(t)
	id := strings.TrimSpace(must(t, "new", "bot", "--in", "tmux", "--", "cat"))
	must(t, "team", "create", "shop", "bot", "mate")
	tmux("new-session", "-d", "-s", "work", "-n", "code", "cat")
	tmux("new-window", "-d", "-t", "work:", "-n", "logs", "cat")
	pane := tmux("list-panes", "-t", "bot:", "-F", "#{pane_id}")
	for _, step := range []struct {
		do   []string
		want string
	}{
		{nil, "bot:0.0"},
		{[]string{"rename-session", "-t", "bot", "agents"}, "agents:0.0"},
		{[]string{"join-pane", "-d", "-s", pane, "-t", "work:code"}, "work:0.1"},
		{[]string{"swap-pane", "-d", "-s", pane, "-t", "work:code.0"}, "work:0.0"},
		{[]string{"break-pane", "-d", "-s", pane, "-t", "work:"}, "work:2.0"},
		{[]string{"kill-window", "-t", "work:logs"}, "work:2.0"},
		{[]string{"move-window", "-r", "-t", "work:"}, "work:1.0"},
		{[]string{"set-option", "-g", "pane-base-index", "1"}, "work:1.1"},
	} {
		if step.do != nil {
			if out := tmux(step.do...); out != "" {
				t.Fatalf("%v: %s", step.do, out)
			}
		}
		if out := must(t, "list"); !strings.Contains(out, id+" ") || !strings.Contains(out, "tmux "+step.want+" ") {
			t.Errorf("%v: want %s at %s in %s", step.do, id, step.want, out)
		}
		if out := must(t, "team", "list"); !strings.Contains(out, "bot, mate") {
			t.Errorf("%v: team: %s", step.do, out)
		}
	}
	tmux("kill-pane", "-t", pane)
	if _, err := mux.Visible(id, 0); err == nil || !strings.Contains(err.Error(), "has closed") {
		t.Errorf("reading a closed pane: %v", err)
	}
}

// Respawned with the line it was started with, the pane runs its command again.
func TestTmuxRespawn(t *testing.T) {
	tmux := inTmux(t)
	sb, _, _ := restartable(t)
	if out, err := sb("new", "bot", "--in", "tmux", "--", "sh", "-c", "echo hello; cat"); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	shows := func() bool { out, _ := sb("peek", "bot"); return strings.Contains(out, "hello") }
	waitUntil(t, "the first start", shows)
	tmux("respawn-pane", "-k", "-t", "bot:")
	waitUntil(t, "the second start", shows)
}

// When the tmux server ends, by itself or with the machine, its agents can be started again where
// they were. What was closed or ended on purpose stays gone.
func TestTmuxRestore(t *testing.T) {
	for name, end := range map[string]func(tmux func(...string) string, server int){
		"kill-server": func(tmux func(...string) string, _ int) { tmux("kill-server") },
		"killed":      func(_ func(...string) string, server int) { syscall.Kill(server, syscall.SIGKILL) },
		// The agents get SIGTERM first and report their end while tmux still runs.
		"shutdown": func(tmux func(...string) string, server int) {
			for _, pid := range strings.Fields(tmux("list-panes", "-a", "-F", "#{pane_pid}")) {
				n, _ := strconv.Atoi(pid)
				out, _ := exec.Command("pgrep", "-P", pid).Output()
				for _, child := range strings.Fields(string(out)) {
					c, _ := strconv.Atoi(child)
					syscall.Kill(c, syscall.SIGTERM)
				}
				syscall.Kill(n, syscall.SIGTERM)
			}
			time.Sleep(500 * time.Millisecond)
			syscall.Kill(server, syscall.SIGTERM)
		},
	} {
		t.Run(name, func(t *testing.T) {
			tmux := inTmux(t)
			sb, agent, log := restartable(t)
			t.Setenv("FAKE_HOOKS", filepath.Join(filepath.Dir(agent), "switchboard"))
			work := t.TempDir()
			tmux("new-session", "-d", "-s", "work", "-n", "api", "-c", work, "/bin/sh")
			tmux("send-keys", "-t", "work:api", "FAKE_MODE=auto "+agent+" --model small", "Enter")
			for _, n := range []string{"bot", "closed", "ended"} {
				if out, err := sb("new", n, "--in", "tmux", "-C", work, "--", agent); err != nil {
					t.Fatalf("%v %s", err, out)
				}
			}
			waitUntil(t, "all agents", func() bool { out, _ := sb("list"); return len(log()) == 4 && strings.Count(out, "idle") == 4 })
			tmux("kill-pane", "-t", "closed:")
			tmux("send-keys", "-t", "ended:", "/exit", "Enter")
			waitUntil(t, "the end of one", func() bool { out, _ := sb("list"); return strings.Contains(out, "exited") })
			if out, _ := sb("restore", "-n"); !strings.Contains(out, "Nothing to restore") {
				t.Errorf("while they run: %s", out)
			}
			pid, _ := strconv.Atoi(tmux("display-message", "-p", "#{pid}"))
			end(tmux, pid)
			waitUntil(t, "the end of the server", func() bool { return syscall.Kill(pid, 0) != nil })
			out, err := sb("restore", "-n")
			if err != nil || !strings.Contains(out, "api") || !strings.Contains(out, "bot") || strings.Contains(out, "closed") || strings.Contains(out, "ended") {
				t.Fatalf("restorable: %v %s", err, out)
			}
			if out, err := sb("restore"); err != nil {
				t.Fatalf("restore: %v %s", err, out)
			}
			waitUntil(t, "both agents again", func() bool { return len(log()) == 6 })
			if out, _ := sb("list"); !strings.Contains(out, ".api ") || !strings.Contains(out, "tmux work:0.0") || !strings.Contains(out, "tmux bot:0.0") {
				t.Errorf("list: %s", out)
			}
			for _, l := range log()[4:] {
				if !strings.Contains(l, "--resume "+fakeConversation) || !strings.HasSuffix(l, "|"+work) {
					t.Errorf("started as %q", l)
				}
			}
			if out, _ := sb("restore", "-n"); !strings.Contains(out, "Nothing to restore") {
				t.Errorf("afterwards: %s", out)
			}
		})
	}
}

// The view goes as well when the connection of its client is lost, and tmux keeps running however
// quickly clients come and go.
func TestTmuxViewsGoWithTheirClients(t *testing.T) {
	tmux := inTmux(t)
	if exec.Command("script", "-qec", "true", "/dev/null").Run() != nil {
		t.Skip("no script command of util-linux")
	}
	id := strings.TrimSpace(must(t, "new", "one", "--in", "tmux", "--", "cat"))
	server := tmux("display-message", "-p", "#{pid}")
	args := mux.AttachCmd(id).Args
	var quoted []string
	for _, a := range args {
		quoted = append(quoted, "'"+strings.ReplaceAll(a, "'", `'\''`)+"'")
	}
	for n := range 12 {
		cmd := exec.Command("script", "-qec", strings.Join(quoted, " "), "/dev/null")
		cmd.Env = append(os.Environ(), "TERM=xterm-256color")
		in, _ := cmd.StdinPipe()
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		tty := ""
		waitUntil(t, "a client", func() bool { tty = tmux("list-clients", "-F", "#{client_tty}"); return tty != "" })
		if n%2 == 0 {
			tmux("detach-client", "-t", tty)
		} else {
			cmd.Process.Kill() // the terminal is gone, as when ssh breaks off
		}
		waitUntil(t, "the view to go", func() bool { return tmux("list-sessions", "-F", "#{session_name}") == "one" })
		in.Close()
		cmd.Wait()
	}
	if now := tmux("display-message", "-p", "#{pid}"); now != server {
		t.Errorf("another tmux server: %s, before %s", now, server)
	}
}
