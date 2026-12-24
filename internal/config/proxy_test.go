package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestValidateProxy(t *testing.T) {
	for _, s := range []string{DefaultProxy, "https://api.deepseek.com/anthropic", "http://[::1]:80/?a=b&c=d"} {
		if err := ValidateProxy(s); err != nil {
			t.Errorf("%q: %v", s, err)
		}
	}
	for _, s := range []string{"", "127.0.0.1:8787", "ftp://x", "http://", "http://:80", "http://x/a b", "http://x/'", "http://x/\n"} {
		if ValidateProxy(s) == nil {
			t.Errorf("accepted %q", s)
		}
	}
}

func TestSetLineBaseURL(t *testing.T) {
	for _, c := range []struct{ line, proxy, old, want string }{
		{"claude --resume", "http://p", "", "ANTHROPIC_BASE_URL=http://p claude --resume"},
		{"env A=1 claude", "http://p", "", "env ANTHROPIC_BASE_URL=http://p A=1 claude"},
		{"ANTHROPIC_BASE_URL=http://o claude -v", "http://p", "http://o", "ANTHROPIC_BASE_URL=http://p claude -v"},
		{"A='x y' ANTHROPIC_BASE_URL='http://o?a&b' claude", "http://p?c&d", "http://o?a&b",
			"A='x y' ANTHROPIC_BASE_URL='http://p?c&d' claude"},
		{`N='it'\''s' ANTHROPIC_BASE_URL=http://o claude`, "http://p", "http://o", `N='it'\''s' ANTHROPIC_BASE_URL=http://p claude`},
		// Not in front of the command, so it is an argument.
		{"claude -p ANTHROPIC_BASE_URL=x", "http://p", "", "ANTHROPIC_BASE_URL=http://p claude -p ANTHROPIC_BASE_URL=x"},
	} {
		if got := LineBaseURL(c.line); got != c.old {
			t.Errorf("LineBaseURL(%q) = %q, want %q", c.line, got, c.old)
		}
		if got := SetLineBaseURL(c.line, c.proxy); got != c.want {
			t.Errorf("SetLineBaseURL(%q) = %q, want %q", c.line, got, c.want)
		}
	}
}

func TestSetStartProxy(t *testing.T) {
	const set = "proxy = \"http://p:1\""
	for name, c := range map[string]struct{ content, want string }{
		"no file yet": {"", "[start]\n" + set + "\n"},
		"replaced, with its comment": {
			"[start] # s\ncommand = \"claude\"\nproxy = \"http://old\"  # mine\n\n[talk]\nname = \"a\"\n",
			"[start] # s\ncommand = \"claude\"\n" + set + "  # mine\n\n[talk]\nname = \"a\"\n"},
		"added to the table": {"[start]\ncommand = \"claude\"\n", "[start]\n" + set + "\ncommand = \"claude\"\n"},
		"only profiles": {
			"[talk]\nname = \"a\"\n\n# first\n[[start.profile]]\ncommand = \"claude\"\nproxied = true\n",
			"[talk]\nname = \"a\"\n\n[start]\n" + set + "\n\n# first\n[[start.profile]]\ncommand = \"claude\"\nproxied = true\n"},
		"everything commented out": {Example, Example + "\n[start]\n" + set + "\n"},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("XDG_CONFIG_HOME", dir)
			path := filepath.Join(dir, "switchboard", "config.toml")
			if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(c.content), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := SetStartProxy("http://p:1"); err != nil {
				t.Fatal(err)
			}
			got, _ := os.ReadFile(path)
			if string(got) != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
	// What cannot be edited as text stays as it is.
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	path := filepath.Join(dir, "switchboard", "config.toml")
	os.MkdirAll(filepath.Dir(path), 0o700)
	const inline = "start = { command = \"claude\" }\n"
	os.WriteFile(path, []byte(inline), 0o600)
	if SetStartProxy("http://p:1") == nil {
		t.Error("an inline table was edited")
	}
	if got, _ := os.ReadFile(path); string(got) != inline {
		t.Errorf("changed to %q", got)
	}
}

func TestMarkProxied(t *testing.T) {
	s := Start{Proxy: "http://192.168.1.50:8787"}
	const base = "ANTHROPIC_BASE_URL=http://192.168.1.50:8787"
	for line, want := range map[string]string{
		base + " claude":                        ProxiedEnv + "=1 " + base + " claude",
		"env A=1 " + base + "/ claude":          ProxiedEnv + "=1 A=1 " + base + "/ claude",
		ProxiedEnv + "=1 " + base + " claude":   ProxiedEnv + "=1 " + base + " claude",
		"ANTHROPIC_BASE_URL=https://x.y claude": "ANTHROPIC_BASE_URL=https://x.y claude",
		"claude":                                "claude",
	} {
		if got := s.MarkProxied(line); got != want {
			t.Errorf("MarkProxied(%q) = %q, want %q", line, got, want)
		}
	}
	if line := "ANTHROPIC_BASE_URL=" + DefaultProxy + " claude"; (Start{}).MarkProxied(line) != line {
		t.Error("a proxy on this machine was marked")
	}
}

func TestLoopback(t *testing.T) {
	for url, want := range map[string]bool{
		DefaultProxy: true, "http://localhost:1": true, "http://127.9.9.9": true, "http://[::1]:80": true,
		"http://192.168.1.50:8787": false, "http://0.0.0.0:1": false, "http://localhost.example.org": false,
		"http://127.0.0.1.example.org": false, "http://127.0.0.1@example.org": false,
	} {
		if Loopback(url) != want {
			t.Errorf("Loopback(%q) = %v", url, !want)
		}
	}
}
