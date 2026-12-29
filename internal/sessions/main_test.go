package sessions

import (
	"os"
	"testing"
)

// TestMain keeps the tests away from the user's teams, which Collect changes when a session was
// renamed.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "sessions")
	if err != nil {
		panic(err)
	}
	os.Setenv("XDG_CONFIG_HOME", dir)
	os.Setenv("XDG_STATE_HOME", dir)
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}
