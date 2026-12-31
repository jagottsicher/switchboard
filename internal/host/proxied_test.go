package host

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/jagottsicher/switchboard/internal/config"
	"github.com/jagottsicher/switchboard/internal/restore"
)

func TestProxiedURL(t *testing.T) {
	const url = "http://192.168.1.50:8787"
	line := AgentCommand("SWITCHBOARD_PROXIED=1 ANTHROPIC_BASE_URL=" + url + " A='x y' claude --resume")
	wantRest := "env " + NoMouseEnv + "=1 A='x y' claude --resume"
	if got, rest, token := ProxiedURL(line); got != url || rest != wantRest || !token {
		t.Errorf("ProxiedURL(%q) = %q, %q", line, got, rest)
	}
	// Restoring the session goes through the proxy again.
	if got, _, _ := ProxiedURL(restore.Resume(line, "")); got != url {
		t.Errorf("after a restart: %q", restore.Resume(line, ""))
	}
	for _, line := range []string{
		"env ANTHROPIC_BASE_URL=" + url + " claude", // not the configured proxy
		"env SWITCHBOARD_PROXIED=1 ANTHROPIC_BASE_URL=http://127.0.0.1:8787 claude",
		"claude",
		"env SWITCHBOARD_PROXIED=1 ANTHROPIC_BASE_URL=" + url + " codex", // not what Codex uses
		"env OPENAI_BASE_URL=" + url + " aider",
		"env OPENAI_BASE_URL=" + url + " qwen", // reads it itself
	} {
		if got, rest, _ := ProxiedURL(line); got != "" || rest != line {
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
	if _, err := proxiedCommand(url, true, nil, []string{"claude"}); err == nil || !strings.Contains(err.Error(), "token") {
		t.Errorf("without a token: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "headroom"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "headroom", "proxy-token"), []byte("s3cret\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := proxiedCommand(url, true, []string{"--env", "X"}, []string{"claude", "-c"})
	want := []string{"/usr/bin/switchboard", "proxied", "--url", url, "--env", "X", "--", "claude", "-c"}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("proxiedCommand() = %q, %v", got, err)
	}
}

// Codex does not read the variable, so switchboard brings its requests to any address.
func TestCodexThroughAProxy(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "none"))
	t.Setenv("CODEX_HOME", "")
	t.Setenv("SHELL", "/bin/sh")
	o, oFind := executable, findIn
	t.Cleanup(func() { executable, findIn = o, oFind })
	executable = func() (string, error) { return "/usr/bin/switchboard", nil }
	other := filepath.Join(home, "other")
	os.MkdirAll(other, 0o700)
	os.WriteFile(filepath.Join(other, "work.config.toml"), nil, 0o600)
	name := regexp.MustCompile("switchboard-[0-9a-f]{12}")
	const url = "http://127.0.0.1:8787/v1"
	for line, want := range map[string]string{
		"OPENAI_BASE_URL=" + url + " codex --no-daemon": "--codex NAME --codex-home " + home + "/.codex -- /bin/sh -lc " +
			"codex --profile NAME --no-daemon",
		"env A='x y' OPENAI_BASE_URL=" + url + " codex resume --no-daemon": "--codex NAME --codex-home " + home + "/.codex -- /bin/sh -lc " +
			"env A='x y' codex --profile NAME resume --no-daemon",
		"CODEX_HOME=" + other + " OPENAI_BASE_URL=" + url + " /x/codex --profile work -m o3": "--codex NAME --codex-home " + other +
			" --codex-from work -- /bin/sh -lc CODEX_HOME=" + other + " /x/codex --profile NAME -m o3",
		"CODEX_HOME=" + other + " OPENAI_BASE_URL=" + url + " codex -pwork": "--codex NAME --codex-home " + other +
			" --codex-from work -- /bin/sh -lc CODEX_HOME=" + other + " codex --profile NAME",
		// The name of the program also stands in front of it.
		"CODEX_HOME=" + home + "/.codex-work OPENAI_BASE_URL=" + url + " codex resume": "--codex NAME --codex-home " + home +
			"/.codex-work -- /bin/sh -lc CODEX_HOME=" + home + "/.codex-work codex --profile NAME resume",
		// Not a profile, so it belongs to the prompt.
		"OPENAI_BASE_URL=" + url + " codex 'explain mkdir -p here'": "--codex NAME --codex-home " + home + "/.codex -- /bin/sh -lc " +
			"codex --profile NAME 'explain mkdir -p here'",
	} {
		run, err := agentRun(line, "")
		if err != nil {
			t.Fatal(err)
		}
		names := name.FindAllString(strings.Join(run, " "), -1)
		if len(names) != 2 || names[0] != names[1] {
			t.Errorf("%s: profiles %v", line, names)
		}
		got := name.ReplaceAllString(strings.Join(run, " "), "NAME")
		if want = "/usr/bin/switchboard proxied --url " + url + " --no-token " + want; got != want {
			t.Errorf("%s:\n got %s\nwant %s", line, got, want)
		}
	}
	// What is kept to start it again has the address, and neither a profile nor a relay.
	kept := AgentCommand("OPENAI_BASE_URL=" + url + " codex --no-daemon")
	const id = "11111111-2222-4333-8444-555555555555"
	if got, _, _ := ProxiedURL(restore.Resume(kept, id)); got != url {
		t.Errorf("after a restart: %s", restore.Resume(kept, id))
	}
	// A Codex that shares its server would send the requests of all of them there.
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "codex"), []byte("#!/bin/sh\necho '  --no-daemon'\n"), 0o700)
	findIn = func([]string, string) string { return dir }
	run, err := agentRun("OPENAI_BASE_URL="+url+" codex resume", "")
	if err != nil || !strings.Contains(run[len(run)-1], " --no-daemon resume") {
		t.Errorf("%v %q", err, run)
	}
}

// Only the configured proxy gets the token, whatever a command line says.
func TestTokenOnlyForTheProxy(t *testing.T) {
	const proxy, other = "https://gw.example/v1", "https://other.example/v1"
	o, oExe := startConfig, executable
	t.Cleanup(func() { startConfig, executable = o, oExe })
	executable = func() (string, error) { return "/usr/bin/switchboard", nil }
	file := filepath.Join(t.TempDir(), "key")
	s := config.Start{CodexProxy: proxy, ProxyTokenHeader: "x-key", ProxyTokenFile: file}
	startConfig = func() config.Start { return s }
	for url, token := range map[string]bool{proxy: true, other: false, "http://127.0.0.1:1/v1": false} {
		line := AgentCommand(s.MarkProxied("OPENAI_BASE_URL=" + url + " codex"))
		if _, _, got := ProxiedURL(line); got != token {
			t.Errorf("%s: token %v", line, got)
		}
		// Without the file, only the one that needs it does not start.
		os.Remove(file)
		run, err := agentRun(line, "")
		if (err != nil) != token {
			t.Errorf("%s without a token file: %v", url, err)
		}
		if err == nil && !slices.Contains(run, "--no-token") {
			t.Errorf("%s: %q", url, run)
		}
		os.WriteFile(file, []byte("sk\n"), 0o600)
		if run, err = agentRun(line, ""); err != nil || slices.Contains(run, "--no-token") == token {
			t.Errorf("%s with a token file: %v %q", url, err, run)
		}
	}
}
