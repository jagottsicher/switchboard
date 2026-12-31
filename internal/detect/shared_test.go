package detect

import "testing"

func TestSharedServer(t *testing.T) {
	const release = "/home/dev/.codex/packages/app-server-daemon/releases/0.180.0-x86_64-unknown-linux-musl/bin/codex"
	for args, want := range map[string]bool{
		release + " app-server --listen unix:// --analytics-default-enabled": true,
		"codex app-server --listen=unix:///tmp/x":                            true,
		"node /usr/bin/codex app-server --listen unix://":                    true,
		"codex":             false,
		"codex --no-daemon": false,
		"codex app-server":  false, // over the standard streams, for the one program that started it
		release + " app-server daemon pid-update-loop":    false,
		"vim app-server --listen":                         false,
		"/bin/sh -c echo codex app-server is not running": false,
		"": false,
	} {
		if got := SharedServer(args); got != want {
			t.Errorf("SharedServer(%q) = %v", args, got)
		}
	}
}
