//go:build integration

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jagottsicher/switchboard/internal/mux"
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
	if out := must(t, "list"); !strings.Contains(out, id) || !strings.Contains(out, "tmux detached") {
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
	if out := must(t, "list"); strings.Count(out, id) != 1 || !strings.Contains(out, "tmux attached") {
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
			ps, _ := exec.Command("ps", "-eo", "pid,ppid,stat,args").Output()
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
