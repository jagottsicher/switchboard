package detect

import (
	"path/filepath"
	"slices"
	"strings"
)

// SharedServer reports whether a command line is that of the background server that all sessions of
// Codex share since version 0.157, unless they are started with --no-daemon. It runs below the session
// that started it and keeps the environment of that one, but what it runs, such as hooks, and what it
// holds open, such as the files of conversations, may belong to any other session as well.
func SharedServer(args string) bool {
	f := strings.Fields(args)
	k := slices.Index(f, "app-server")
	return k > 0 && filepath.Base(f[k-1]) == "codex" && slices.ContainsFunc(f[k:], func(a string) bool {
		return a == "--listen" || strings.HasPrefix(a, "--listen=")
	})
}
