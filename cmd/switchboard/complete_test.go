package main

import (
	"bytes"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"

	"github.com/jagottsicher/switchboard/internal/answer"
	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/state"
	"github.com/jagottsicher/switchboard/internal/talk"
)

// tab completes a command line, whose last word is unfinished, and returns the values, the
// whole output and the directive.
func tab(t *testing.T, line ...string) (values []string, out, directive string) {
	t.Helper()
	root := newRootCmd()
	var stdout bytes.Buffer
	root.SetOut(&stdout)
	root.SetErr(&bytes.Buffer{})
	root.SetArgs(append([]string{"__complete"}, line...))
	if err := root.Execute(); err != nil {
		t.Fatalf("%q: %v", line, err)
	}
	for _, l := range strings.Split(strings.TrimSuffix(stdout.String(), "\n"), "\n") {
		if d, ok := strings.CutPrefix(l, ":"); ok {
			directive = d
			continue
		}
		if strings.HasPrefix(l, "_activeHelp_") {
			continue
		}
		v, _, _ := strings.Cut(l, "\t")
		values = append(values, v)
	}
	return values, stdout.String(), directive
}

// completionWorld is a machine with sessions, teams, guests, a host, a chat and messages.
func completionWorld(t *testing.T) string {
	t.Helper()
	dir := isolate(t)
	t.Setenv("HOME", dir)
	t.Setenv("STY", "")
	list := []screen.Session{
		{ID: "101.api", PID: 101, Name: "api", State: screen.StateDetached},
		{ID: "102.web", PID: 102, Name: "web", State: screen.StateDetached},
		{ID: "103.twin", PID: 103, Name: "twin", State: screen.StateDetached},
		{ID: "104.twin", PID: 104, Name: "twin", State: screen.StateDetached},
		{ID: "105.gone", PID: 105, Name: "gone", State: screen.StateDead},
	}
	origScreens, origTalk, origDialog := completeScreens, talk.ListSessions, completeDialog
	t.Cleanup(func() { completeScreens, talk.ListSessions, completeDialog = origScreens, origTalk, origDialog })
	completeScreens = func() ([]screen.Session, error) { return list, nil }
	talk.ListSessions = completeScreens
	completeDialog = func(id string, _ int) (answer.Dialog, error) {
		if id != "101.api" {
			return answer.Dialog{}, answer.ErrNoDialog
		}
		return answer.Dialog{Question: "Proceed?", Options: []string{"Yes", "Yes, and don't ask again", "No"}}, nil
	}

	write := func(name, content string) {
		t.Helper()
		p := filepath.Join(dir, name)
		os.MkdirAll(filepath.Dir(p), 0o700)
		if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("config/switchboard/config.toml", "[chat]\nname = \"jens\"\n[start]\nproxy = \"http://127.0.0.1:8787\"\n"+
		"[[host]]\nname = \"box\"\nssh = \"box.invalid\"\n[[host]]\nname = \"new\"\nssh = \"new.invalid\"\n"+
		"[[host]]\nname = \"bob\"\nssh = \"bob.invalid\"\nrelay_only = true\n")
	write("state/switchboard/hosts/box.json", `{"at":"`+time.Now().UTC().Format(time.RFC3339)+
		`","sessions":[{"id":"201.worker","status":"waiting","message":"Allow?"},{"id":"202.db"}]}`)
	write(".ssh/config", "Host alpha beta\n  User x\nHost *.example !no\nInclude more\n")
	write(".ssh/more", "Host = gamma\n")

	store, err := state.Open("")
	if err != nil {
		t.Fatal(err)
	}
	store.Update("101.api", func(r *state.Record) {
		r.Agent, r.Status, r.Message, r.Window, r.Cwd, r.Account = true, state.StatusWaiting, "Allow the\ntest?", "2", "/src/api", "claude:/x"
	})
	must(t, "team", "create", "shop", "api", "web", "box:worker")
	must(t, "team", "create", "watch", "api", "twin", "--allow", "see")
	for _, g := range []string{"anna", "tom"} {
		write(g+".pub", pubKey(t, g)+"\n")
		must(t, "guest", "add", g, filepath.Join(dir, g+".pub"))
	}
	must(t, "share", "api", "--with", "anna", "--allow", "send")
	must(t, "chat", "post", "s:101.api", "hello")
	must(t, "chat", "post", "s:99.old", "hello")
	write("plan.pdf", "x")
	must(t, "chat", "send-file", "@anna", filepath.Join(dir, "plan.pdf"))
	t.Setenv("STY", "102.web")
	must(t, "tell", "api", "Is it done?")
	t.Setenv("STY", "")
	return dir
}

func TestCompletionValues(t *testing.T) {
	completionWorld(t)
	for _, tt := range []struct {
		sty  string
		line []string
		want string // the values, separated by |
	}{
		// Commands, and sessions by name, by ID, and by a part of the name. One that waits is first.
		{"", []string{"pe"}, "peek"},
		{"", []string{"peek", ""}, "api|103.twin|104.twin|web|box:worker|box:db|new:"},
		{"", []string{"peek", "a"}, "api"},
		{"", []string{"peek", "AP"}, "api"},
		{"", []string{"peek", "e"}, "web|box:worker|new:"},
		{"", []string{"peek", "10"}, "101.api|103.twin|104.twin|102.web"},
		{"", []string{"peek", "tw"}, "103.twin|104.twin"},
		{"", []string{"peek", "box:"}, "box:worker|box:db"},
		{"", []string{"peek", "box:ork"}, "box:worker"},
		{"", []string{"peek", "box:20"}, "box:201.worker|box:202.db"},
		{"", []string{"peek", "api", ""}, "--lines|--window"},
		{"", []string{"peek", "api", "--window", ""}, "2|0"},
		{"102.web", []string{"attach", ""}, "api|103.twin|104.twin|box:worker|box:db|new:"},
		{"", []string{"answer", ""}, "api|box:worker|box:db|new:"},
		{"", []string{"answer", "w"}, "web"},

		// The choices of the dialog, also typed as several words.
		{"", []string{"answer", "api", ""}, "Yes|Yes, and don't ask again|No"},
		{"", []string{"answer", "api", "y"}, "Yes|Yes, and don't ask again"},
		{"", []string{"answer", "api", "Yes,", "and", "d"}, "don't ask again"},
		{"", []string{"answer", "api", "No", ""}, "--text|--window"},
		{"", []string{"answer", "web", ""}, ""},

		// A message goes to those a team lets the session talk to; a shell may write to all.
		{"102.web", []string{"tell", ""}, "api"},
		{"103.twin", []string{"tell", ""}, ""},
		{"", []string{"tell", ""}, "api|103.twin|104.twin|web"},
		{"", []string{"tell", "--team", ""}, "shop"},
		{"103.twin", []string{"tell", "--team", ""}, ""},
		{"", []string{"tell", "--team", "shop", ""}, ""},

		// Teams and their members, depending on each other.
		{"", []string{"team", "add", "--to", "shop", ""}, "twin|box:db|new:|bob:"},
		{"", []string{"team", "add", "web", "--to", ""}, "watch"},
		{"", []string{"team", "remove", ""}, "--from|api|web|box:worker|twin"},
		{"", []string{"team", "remove", "--from", "watch", ""}, "api|twin"},
		{"", []string{"team", "remove", "web", ""}, "--from|api|box:worker"},
		{"", []string{"team", "remove", "web", "--from", ""}, "shop"},
		{"", []string{"team", "create", "new", "api", "w"}, "web"},
		{"", []string{"team", "delete", ""}, "shop|watch"},
		{"", []string{"team", "rename", "s"}, "shop"},
		{"", []string{"team", "rename", "shop", ""}, ""},
		{"", []string{"team", "instructions", "show", ""}, "shop|watch"},
		{"", []string{"team", "create", "x", "api", "--allow", ""}, "talk|see"},

		// Guests and shares.
		{"", []string{"share", "api", "--with", ""}, "anna|tom"},
		{"", []string{"share", "api", "--with", "anna,"}, "anna,tom"},
		{"", []string{"share", "api", "--with", "anna,OM"}, "anna,tom"},
		{"", []string{"share", "api", "--with", "anna", "--with", ""}, "tom"},
		{"", []string{"share", "api", "--with=t"}, "tom"},
		{"", []string{"unshare", "--from", "anna", ""}, "api"},
		{"", []string{"unshare", "--from", "tom", ""}, ""},
		{"", []string{"unshare", "api", "--from", ""}, "anna"},
		{"", []string{"guest", "remove", "t"}, "tom"},

		// The chat, with the room of a session that has ended.
		{"", []string{"chat", "who", "@"}, "@anna|@tom"},
		{"", []string{"chat", "who", "a"}, "api"},
		{"", []string{"chat", "who", "ol"}, "s:99.old"},

		// A flag that skips a question is offered only if asked for: the only value there is goes
		// right into the line.
		{"", []string{"chat", "wipe", "api", ""}, ""},
		{"", []string{"chat", "wipe", "api", "--y"}, "--yes"},
		{"", []string{"mcp", "uninstall", "--agent", "claude", ""}, ""},
		{"", []string{"host", "install", "box", ""}, "--no-hooks"},

		// Hosts.
		{"", []string{"list", "--on", ""}, "box|new"},
		{"", []string{"list", "--on", "box,"}, "box,new"},
		{"", []string{"host", "install", ""}, "box|new|alpha|beta|gamma"},

		{"", []string{"new", "x", "-e", "ANTHROPIC_B"}, "ANTHROPIC_BASE_URL=http://127.0.0.1:8787"},
		{"", []string{"new", "x", "--dir"}, "--directory"},
		{"", []string{"notify", "--status", "w"}, "working|waiting"},
		{"", []string{"notify", "--account", ""}, "claude:/x"},
		{"", []string{"talk", "log", "--session", "api"}, "101.api"},
		{"", []string{"completion", ""}, "bash|fish|powershell|zsh"},
		{"", []string{"list", "--json", ""}, "--agents|--all|--on"},
	} {
		t.Setenv("STY", tt.sty)
		values, out, directive := tab(t, tt.line...)
		if got := strings.Join(values, "|"); got != tt.want {
			t.Errorf("STY=%q %q:\ngot  %s\nwant %s", tt.sty, tt.line, got, tt.want)
		}
		if len(values) == 0 && !strings.Contains(out, "_activeHelp_") {
			t.Errorf("%q offers nothing and says nothing", tt.line)
		}
		if directive != "36" && directive != "4" {
			t.Errorf("%q: directive %s would offer files", tt.line, directive)
		}
	}

	// Descriptions say what is going on, on one line.
	if _, out, _ := tab(t, "peek", "api"); !strings.Contains(out, "api\twaiting · Allow the test? · /src/api\n") {
		t.Errorf("description: %q", out)
	}
	// A message is answered by its ID; the text tells which it is.
	t.Setenv("STY", "101.api")
	values, out, _ := tab(t, "tell", "web", "yes", "--reply", "")
	if len(values) != 1 || !strings.Contains(out, "web: Is it done?") {
		t.Errorf("--reply: %q", out)
	}
	if values, _, _ := tab(t, "tell", "twin", "yes", "--reply", ""); len(values) != 0 {
		t.Errorf("--reply to someone else: %q", values)
	}
	if _, out, _ := tab(t, "chat", "save", "plan"); !strings.Contains(out, "plan.pdf, 1 bytes, from jens in @anna") {
		t.Errorf("chat save: %q", out)
	}
	// A host without sessions is not the same as one nothing is known about.
	if _, out, _ := tab(t, "peek", "new:"); !strings.Contains(out, "nothing is known") {
		t.Errorf("an unknown host: %q", out)
	}
	path := filepath.Join(os.Getenv("XDG_STATE_HOME"), "switchboard", "hosts", "new.json")
	os.WriteFile(path, []byte(`{"at":"`+time.Now().UTC().Format(time.RFC3339)+`","sessions":[]}`), 0o600)
	if _, out, _ := tab(t, "peek", "new:"); !strings.Contains(out, "no session runs on new") {
		t.Errorf("a host without sessions: %q", out)
	}
	// Files where files belong.
	for _, line := range [][]string{{"tell", "web", "x", "--file", ""}, {"chat", "send-file", "@anna", ""},
		{"type", "api", "./"}, {"new", "x", "--", ""}} {
		if _, _, d := tab(t, line...); d != "0" {
			t.Errorf("%q: directive %s, want files", line, d)
		}
	}
	if values, _, d := tab(t, "guest", "add", "eve", ""); d != "8" || !slices.Equal(values, []string{"pub"}) {
		t.Errorf("key file: %q %s", values, d)
	}
	if _, _, d := tab(t, "new", "x", "-C", ""); d != "16" {
		t.Errorf("-C: directive %s, want directories", d)
	}
}

// Every argument and every flag with a value has a completion. A new command or flag without one
// fails here.
func TestEverythingCompletes(t *testing.T) {
	root := newRootCmd()
	var walk func(c *cobra.Command)
	walk = func(c *cobra.Command) {
		path := commandName(c)
		if c.Runnable() && !c.HasSubCommands() && c.ValidArgsFunction == nil {
			t.Errorf("%s: no completion", path)
		}
		if c.Args != nil && c.Args(c, []string{"x"}) == nil && argFinders[path] == nil {
			t.Errorf("%s takes arguments, but argFinders does not know it", path)
		}
		// Agents call hook, and it takes whatever they give.
		if c.Args == nil && c.Runnable() && argFinders[path] == nil && c != root && path != "hook" {
			t.Errorf("%s may take arguments, but argFinders does not know it", path)
		}
		for _, name := range valueFlags(c) {
			if _, ok := c.GetFlagCompletionFunc(name); !ok && c.Flag(name).Annotations == nil {
				t.Errorf("%s --%s: no completion", path, name)
			}
		}
		for _, sub := range c.Commands() {
			walk(sub)
		}
	}
	walk(root)
}

// Completing writes nothing, not even a directory, and not the configuration file either.
func TestCompletionOnlyReads(t *testing.T) {
	everything := func(t *testing.T) {
		t.Helper()
		root := newRootCmd()
		var walk func(c *cobra.Command)
		walk = func(c *cobra.Command) {
			line := strings.Fields(commandName(c))
			tab(t, append(line, "")...)
			if !c.HasSubCommands() {
				tab(t, append(line, "api", "")...)
			}
			for _, name := range valueFlags(c) {
				tab(t, append(slices.Clone(line), "--"+name, "")...)
			}
			for _, sub := range c.Commands() {
				walk(sub)
			}
		}
		walk(root)
	}
	tree := func(dir string) map[string]string {
		out := map[string]string{}
		filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			if err == nil {
				info, _ := d.Info()
				out[p] = info.ModTime().String()
			}
			return nil
		})
		return out
	}
	t.Run("full", func(t *testing.T) {
		dir := completionWorld(t)
		t.Setenv("STY", "101.api")
		before := tree(dir)
		everything(t)
		if after := tree(dir); !maps.Equal(before, after) {
			t.Errorf("changed:\nbefore %v\nafter  %v", before, after)
		}
	})
	t.Run("empty", func(t *testing.T) {
		dir := isolate(t)
		t.Setenv("HOME", dir)
		completeScreensEmpty(t)
		everything(t)
		must(t, "completion", "bash")
		if after := tree(dir); len(after) != 1 {
			t.Errorf("created %v", after)
		}
	})
}

func TestRootNameForCompletion(t *testing.T) {
	for _, tt := range []struct {
		args []string
		want string
	}{{[]string{"/usr/bin/swb"}, "swb"}, {[]string{"swb", "list"}, "swb"}, {[]string{"swb", "__complete", ""}, "switchboard"},
		{[]string{"swb", "__completeNoDesc", ""}, "switchboard"}} {
		if got := rootName(tt.args); got != tt.want {
			t.Errorf("%q: %q, want %q", tt.args, got, tt.want)
		}
	}
}

func completeScreensEmpty(t *testing.T) {
	orig := completeScreens
	t.Cleanup(func() { completeScreens = orig })
	completeScreens = func() ([]screen.Session, error) { return nil, errors.New("no screen") }
}

// Names and texts may come from guests and other hosts.
func TestCompletionOfHostileNames(t *testing.T) {
	isolate(t)
	orig := completeScreens
	t.Cleanup(func() { completeScreens = orig })
	completeScreens = func() ([]screen.Session, error) {
		var out []screen.Session
		for i, n := range []string{"ok", "a\x1b[31m", "b\u009b2J", "--all", "_activeHelp_ x", "c\td", " blank", "$(touch x)"} {
			out = append(out, screen.Session{ID: string(rune('1'+i)) + "." + n, PID: i + 1, Name: n})
		}
		return out, nil
	}
	values, _, _ := tab(t, "peek", "")
	if want := []string{"$(touch x)", "ok"}; !slices.Equal(values, want) {
		t.Errorf("got %q, want %q", values, want)
	}
	if got := describe("a\x1b]0;x\x07b\nc\td"); got != "a ]0;x b c d" {
		t.Errorf("description %q", got)
	}
}

// A source that does not answer must not hold up the shell, and one that fails must not end it.
func TestCompletionTimesOutAndRecovers(t *testing.T) {
	orig := completionTimeout
	t.Cleanup(func() { completionTimeout = orig })
	completionTimeout = 20 * time.Millisecond
	block := make(chan struct{})
	defer close(block)
	slow := complete(func(*cobra.Command, []string, string) offer { <-block; return offer{} })
	if out, d := slow(nil, nil, ""); len(out) != 1 || d&cobra.ShellCompDirectiveNoFileComp == 0 {
		t.Errorf("slow: %q %v", out, d)
	}
	broken := complete(func(*cobra.Command, []string, string) offer { panic("boom") })
	if out, d := broken(nil, nil, ""); len(out) != 0 || d&cobra.ShellCompDirectiveNoFileComp == 0 {
		t.Errorf("broken: %q %v", out, d)
	}
}

func BenchmarkCompleteSessions(b *testing.B) {
	for b.Loop() {
		root := newRootCmd()
		root.SetOut(&bytes.Buffer{})
		root.SetErr(&bytes.Buffer{})
		root.SetArgs([]string{"__complete", "team", ""})
		root.Execute()
	}
}
