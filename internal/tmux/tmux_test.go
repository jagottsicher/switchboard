package tmux

import (
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/jagottsicher/switchboard/internal/screen"
)

func line(over map[string]string) string {
	v := map[string]string{"pane_id": "%1", "session_id": "$0", "window_id": "@0", "pane_pid": "100", option: "api",
		"window_name": "zsh", "automatic-rename": "1", "pane_current_path": "/src/api", "session_attached": "0",
		"window_active": "1", "pane_width": "80", "pane_height": "24", "session_name": "0"}
	for k, x := range over {
		v[k] = x
	}
	f := make([]string, len(fields))
	for i, name := range fields {
		f[i] = v[name]
	}
	return strings.Join(f, "\t")
}

func TestParse(t *testing.T) {
	out := strings.Join([]string{
		line(nil),
		// The same pane in the session of somebody who attached through switchboard.
		line(map[string]string{"session_id": "$7", "session_name": viewPrefix + "42", "session_attached": "1"}),
		line(map[string]string{"pane_id": "%2", "pane_pid": "200", "pane_dead": "1", "pane_in_mode": "1", suffixOption: "-2"}),
		"garbage", "",
	}, "\n")
	panes := parse("/s", out)
	if len(panes) != 2 || panes[0].Session != "$0" || !panes[0].Attached || !panes[1].Copying {
		t.Fatalf("%+v", panes)
	}
	if s := panes[0].session(); s.ID != "100.api" || s.State != screen.StateAttached || s.Backend != Backend {
		t.Errorf("%+v", s)
	}
	if s := panes[1].session(); s.ID != "200.api-2" || s.State != screen.StateDead {
		t.Errorf("%+v", s)
	}
}

func TestNames(t *testing.T) {
	home := "/home/dev"
	t.Setenv("HOME", home)
	for _, tt := range []struct {
		p    Pane
		want string
	}{
		{Pane{WindowName: "shop"}, "shop"},
		{Pane{WindowName: "shop", Mark: "x"}, "x"}, // see TestSettle
		{Pane{WindowName: "claude", AutoName: true, Mark: "api"}, "api"},
		{Pane{WindowName: "zsh", Dir: "/src/web.shop"}, "web-shop"}, // automatic-rename is off for all windows
		{Pane{WindowName: "a: b/c.d"}, "a-b-c-d"},
		{Pane{WindowName: "42"}, "tmux-42"},
		{Pane{WindowName: "日本 語", Suffix: "-3"}, "日本-語-3"},
		{Pane{Dir: "/"}, "tmux"},
		{Pane{Dir: home, Command: "codex"}, "codex"},
		{Pane{Dir: home, Command: "bash"}, clean(filepath.Base(home))},
	} {
		if got := tt.p.Name(); got != tt.want {
			t.Errorf("%+v: %q, want %q", tt.p, got, tt.want)
		}
	}
	if n := clean(strings.Repeat("ä", 100)); len(n) > screen.MaxNameLength-10 || strings.Trim(n, "ä") != "" {
		t.Errorf("long name %q", n)
	}
}

func TestType(t *testing.T) {
	var calls []string
	orig := run
	t.Cleanup(func() { run = orig })
	run = func(_, stdin string, args ...string) (string, error) {
		calls = append(calls, strings.TrimSpace(args[0]+" "+stdin+strings.Join(slices.DeleteFunc(slices.Clone(args[1:]), func(a string) bool {
			return strings.HasPrefix(a, "switchboard-") || a == "-b" || a == "-t" || a == "%1"
		}), " ")))
		return "", nil
	}
	p := Pane{ID: "%1"}
	if err := p.Type("a;\x1b[A\x03b\nc", true, func() { calls = append(calls, "pause") }); err != nil {
		t.Fatal(err)
	}
	const press = "if-shell -F #{||:#{pane_in_mode},#{pane_synchronized}} display-message -p busy send-keys -t %1 "
	want := []string{"load-buffer a;-", "paste-buffer -d -r", press + "-H 1b 5b 41", press + "-H 03",
		"load-buffer b\nc-", "paste-buffer -d -r -p", "pause", press + "Enter"}
	if !slices.Equal(calls, want) {
		t.Errorf("%q\nwant %q", calls, want)
	}
	// Somebody opened something in the pane between the text and Enter.
	inner := run
	run = func(socket, stdin string, args ...string) (string, error) {
		if strings.HasSuffix(args[len(args)-1], "Enter") {
			return "busy\n", nil
		}
		return inner(socket, stdin, args...)
	}
	if err := p.Type("x", true, func() {}); !errors.Is(err, ErrTaken) || !strings.Contains(err.Error(), "Enter was not pressed") {
		t.Errorf("Enter into a mode: %v", err)
	}
	for _, p := range []Pane{{Copying: true}, {Synchronized: true}, {Dead: true}} {
		calls = nil
		if err := p.Type("x", true, func() {}); !errors.Is(err, ErrTaken) || len(calls) != 0 {
			t.Errorf("%+v: %v, %q", p, err, calls)
		}
	}
}

func TestSettle(t *testing.T) {
	names := OtherNames
	t.Cleanup(func() { OtherNames = names })
	OtherNames = func() []string { return []string{"elsewhere"} }
	titles := []Pane{{PID: 1, Mark: "api", Home: "@1 api", Window: "@1", WindowName: "vim notes", Titles: true}}
	if settle(titles); titles[0].Name() != "api" {
		t.Errorf("it follows the title of a program: %s", titles[0].Name())
	}
	pane := func(pid int, mark, suffix, home, window, name string) Pane {
		return Pane{PID: pid, Mark: mark, Suffix: suffix, Home: home, Window: window, WindowName: name}
	}
	for what, tt := range map[string]struct {
		in      []Pane
		want    string
		changed int
	}{
		"nothing new":              {[]Pane{pane(1, "api", "", "@1 api", "@1", "api")}, "api", 0},
		"renamed":                  {[]Pane{pane(1, "api", "", "@1 api", "@1", "web")}, "web", 1},
		"renamed, two agents":      {[]Pane{pane(1, "api", "", "@1 api", "@1", "web"), pane(2, "api", "-2", "@1 api", "@1", "web")}, "web web-2", 2},
		"moved to another agent":   {[]Pane{pane(1, "bot", "", "@1 bot", "@2", "mate"), pane(2, "mate", "", "@2 mate", "@2", "mate")}, "bot mate", 1},
		"moved to a window alone":  {[]Pane{pane(1, "bot", "", "@1 bot", "@2", "web")}, "bot", 1}, // the agent web may just have ended there
		"name of a screen session": {[]Pane{pane(1, "api", "", "@1 api", "@1", "elsewhere")}, "elsewhere-2", 1},
		"both renamed after that":  {[]Pane{pane(1, "bot", "", "@2 mate", "@2", "duo"), pane(2, "mate", "", "@2 mate", "@2", "duo")}, "duo duo-2", 2},
		"to a name that is taken":  {[]Pane{pane(1, "api", "", "@1 api", "@1", "web"), pane(2, "web", "", "@2 web", "@2", "web")}, "web-2 web", 1},
		"marked by an old version": {[]Pane{pane(1, "api", "", "", "@1", "web")}, "web", 1},
		"named by its shell":       {[]Pane{pane(1, "api", "", "@1 api", "@1", "zsh")}, "api", 1},
		"no agent":                 {[]Pane{pane(1, "", "", "", "@1", "web")}, "web", 0},
	} {
		changed := settle(tt.in)
		var names []string
		for _, p := range tt.in {
			names = append(names, p.Name())
		}
		if got := strings.Join(names, " "); got != tt.want || len(changed) != tt.changed {
			t.Errorf("%s: %q, %d changed; want %q, %d", what, got, len(changed), tt.want, tt.changed)
		}
		if again := settle(tt.in); len(again) != 0 {
			t.Errorf("%s: changed again", what)
		}
	}
}

func TestLeftViews(t *testing.T) {
	orig := running
	t.Cleanup(func() { running = orig })
	running = func(pid int) bool { return pid == 42 }
	v := func(pid, attached, pane string) string {
		return line(map[string]string{"session_name": viewPrefix + pid, "session_attached": attached, "pane_id": pane})
	}
	out := strings.Join([]string{
		v("7", "0", "%1"), line(nil), // left behind, and the pane has another session
		v("8", "1", "%1"),                    // still in use
		v("42", "0", "%1"),                   // just being attached
		v("9", "0", "%1"), v("9", "0", "%5"), // %5 would end with it
	}, "\n")
	if got := leftViews("/s", out); len(got) != 1 || got[0].session != viewPrefix+"7" {
		t.Errorf("%+v", got)
	}
}

func TestGone(t *testing.T) {
	for msg, want := range map[string]bool{
		"exit status 1: no server running on /tmp/tmux-1000/default":        true,
		"exit status 1: error connecting to /x (No such file or directory)": true,
		"exit status 1: error connecting to /x (Connection refused)":        true,
		"exit status 1: error connecting to /x (Permission denied)":         false,
		"exit status 1: protocol version mismatch":                          false,
	} {
		if got := gone(errors.New(msg)); got != want {
			t.Errorf("%s: %v", msg, got)
		}
	}
}
