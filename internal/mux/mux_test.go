package mux

import (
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
	// Outside of both, nobody looks at the processes.
	ancestors = func() []string { t.Error("asked for processes"); return nil }
	Own(func(string) string { return "" })
}

func TestAncestors(t *testing.T) {
	if len(ancestors()) == 0 {
		t.Error("no process above this one")
	}
}
