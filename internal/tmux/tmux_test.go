package tmux

import (
	"errors"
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
	for _, tt := range []struct {
		p    Pane
		want string
	}{
		{Pane{WindowName: "shop", Mark: "x"}, "shop"},
		{Pane{WindowName: "claude", AutoName: true, Mark: "api"}, "api"},
		{Pane{WindowName: "zsh", Dir: "/src/web.shop"}, "web-shop"}, // automatic-rename is off for all windows
		{Pane{WindowName: "a: b/c.d"}, "a-b-c-d"},
		{Pane{WindowName: "42"}, "tmux-42"},
		{Pane{WindowName: "日本 語", Suffix: "-3"}, "日本-語-3"},
		{Pane{Dir: "/"}, "tmux"},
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
	want := []string{"load-buffer a;-", "paste-buffer -d -r", "send-keys -H 1b 5b 41", "send-keys -H 03",
		"load-buffer b\nc-", "paste-buffer -d -r -p", "pause", "send-keys Enter"}
	if !slices.Equal(calls, want) {
		t.Errorf("%q\nwant %q", calls, want)
	}
	for _, p := range []Pane{{Copying: true}, {Synchronized: true}, {Dead: true}} {
		calls = nil
		if err := p.Type("x", true, func() {}); !errors.Is(err, ErrTaken) || len(calls) != 0 {
			t.Errorf("%+v: %v, %q", p, err, calls)
		}
	}
}
