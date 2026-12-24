package host

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/jagottsicher/switchboard/internal/restore"
)

func TestProxiedURL(t *testing.T) {
	const url = "http://192.168.1.50:8787"
	line := AgentCommand("SWITCHBOARD_PROXIED=1 ANTHROPIC_BASE_URL=" + url + " A='x y' claude --resume")
	wantRest := "env " + NoMouseEnv + "=1 A='x y' claude --resume"
	if got, rest := ProxiedURL(line); got != url || rest != wantRest {
		t.Errorf("ProxiedURL(%q) = %q, %q", line, got, rest)
	}
	// Restoring the session goes through the proxy again.
	if got, _ := ProxiedURL(restore.Resume(line, "")); got != url {
		t.Errorf("after a restart: %q", restore.Resume(line, ""))
	}
	for _, line := range []string{
		"env ANTHROPIC_BASE_URL=" + url + " claude", // not the configured proxy
		"env SWITCHBOARD_PROXIED=1 ANTHROPIC_BASE_URL=http://127.0.0.1:8787 claude",
		"claude",
	} {
		if got, rest := ProxiedURL(line); got != "" || rest != line {
			t.Errorf("ProxiedURL(%q) = %q, %q", line, got, rest)
		}
	}
}

func TestProxiedCommand(t *testing.T) {
	const url = "http://192.168.1.50:8787"
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	o := executable
	t.Cleanup(func() { executable = o })
	executable = func() (string, error) { return "/usr/bin/switchboard", nil }
	if _, err := ProxiedCommand(url, []string{"claude"}); err == nil || !strings.Contains(err.Error(), "token") {
		t.Errorf("without a token: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "headroom"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "headroom", "proxy-token"), []byte("s3cret\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := ProxiedCommand(url, []string{"claude", "-c"})
	want := []string{"/usr/bin/switchboard", "proxied", "--url", url, "--", "claude", "-c"}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("ProxiedCommand() = %q, %v", got, err)
	}
}
