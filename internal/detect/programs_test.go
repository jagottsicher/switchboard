package detect

import "testing"

func TestProgram(t *testing.T) {
	for args, want := range map[string]string{
		"claude --resume x": "claude", "/home/dev/.local/bin/claude": "claude", "node /usr/bin/codex --no-daemon": "codex",
		"/x/vendor/bin/codex": "codex", "bun /x/opencode": "opencode", "node server.js codex": "", "vim codex": "",
		"/bin/sh -c claude": "", "SCREEN -dmS api /bin/sh -c codex": "", "": "", "node": "",
	} {
		if got := Program(args); got != want {
			t.Errorf("Program(%q) = %q, want %q", args, got, want)
		}
	}
}

func TestNested(t *testing.T) {
	for _, c := range []struct {
		name  string
		above []string
		want  bool
	}{
		{"own session", []string{"sh -c switchboard hook", "/x/bin/codex --no-daemon", "node /usr/bin/codex --no-daemon", "-bash", "tmux"}, false},
		{"through the relay", []string{"/x/bin/codex", "node /x/codex", "bash -lc codex", "switchboard proxied --url u -- bash -lc codex", "sh -c x"}, false},
		{"asked by another", []string{"sh -c switchboard hook", "/x/bin/codex exec hi", "node /x/codex exec hi", "/bin/bash -c codex exec hi", "claude", "-bash"}, true},
		{"the other way round", []string{"claude -p hi", "sh", "/x/codex", "node /x/codex"}, true},
		{"no agent", []string{"make", "bash"}, false},
		{"nothing known", nil, false},
	} {
		if got := Nested(c.above); got != c.want {
			t.Errorf("%s: %v", c.name, got)
		}
	}
}
