package mux

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

// What the shared server of Codex runs has the environment of one session and may belong to another.
func TestOwnDoesNotTrustTheSharedServer(t *testing.T) {
	o := ancestors
	t.Cleanup(func() { ancestors = o })
	env := func(k string) string { return map[string]string{"STY": "77.api"}[k] }
	above := []string{"/bin/sh -c switchboard hook", "codex --no-daemon", "-bash", "SCREEN -S api"}
	ancestors = func() []string { return above }
	if got := Own(env); got != "77.api" {
		t.Errorf("own server: %q", got)
	}
	above[1] = "/x/codex app-server --listen unix://"
	if Own(env) != "" || Claim(env) != "" {
		t.Error("the environment of the shared server is trusted")
	}
	// An agent that another one started has the environment of its session.
	above = []string{"/x/codex exec hi", "bash -c codex", "claude", "-bash"}
	ancestors = func() []string { return above }
	if Own(env) != "77.api" || Claim(env) != "77.api" || ClaimForHook(env) != "" {
		t.Errorf("below another agent: %q %q %q", Own(env), Claim(env), ClaimForHook(env))
	}
	above = above[2:]
	if ClaimForHook(env) != "77.api" {
		t.Error("the agent of the session is not heard")
	}
	// Outside of both, nobody looks at the processes.
	ancestors = func() []string { t.Error("asked for processes"); return nil }
	Own(func(string) string { return "" })
}

func TestAncestors(t *testing.T) {
	if len(ancestors()) == 0 {
		t.Error("no process above this one")
	}
}

// With more than one around, the closest counts. If one of them does not answer and no other is found
// above this process, nobody knows.
func TestInnermost(t *testing.T) {
	o := parent
	t.Cleanup(func() { parent = o })
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	vars := map[string]string{"STY": "77.api", "HC_TERMINAL_ID": "t1", "HC_TERMINAL_SOCKET": "/nowhere/default.sock"}
	env := func(k string) string { return vars[k] }
	parent = func(int) int { return 77 }
	if a, ok := innermost(env); !ok || a.id != "77.api" {
		t.Errorf("screen is above: %+v, %v", a, ok)
	}
	parent = func(int) int { return 1 }
	if a, ok := innermost(env); ok {
		t.Errorf("herdr-core does not answer: %+v", a)
	}
	delete(vars, "HC_TERMINAL_ID")
	if a, ok := innermost(env); !ok || a.id != "77.api" {
		t.Errorf("only screen: %+v, %v", a, ok)
	}
}

func TestMissing(t *testing.T) {
	no := errors.New("no")
	for _, tt := range []struct {
		err  error
		want string
	}{{asIncomplete(nil, nil), ""}, {asIncomplete(no, nil), "tmux"}, {fmt.Errorf("x: %w", asIncomplete(no, no)), "tmux herdr-core"}, {no, ""}} {
		if got := strings.Join(Missing(tt.err), " "); got != tt.want || errors.Is(tt.err, ErrIncomplete) != (tt.want != "") {
			t.Errorf("%v: %q", tt.err, got)
		}
	}
}
