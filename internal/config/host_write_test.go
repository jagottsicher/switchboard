package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSetHostBinaryText(t *testing.T) {
	for name, c := range map[string]struct {
		content, host, ssh, binary, want string
	}{
		"no file yet": {
			content: "",
			host:    "pi", ssh: "pi", binary: "~/.local/bin/switchboard",
			want: "[[host]]\nname = \"pi\"\nbinary = \"~/.local/bin/switchboard\"\n",
		},
		"ssh differs from the name": {
			content: "",
			host:    "pi", ssh: "jens@192.168.1.50", binary: "~/.local/bin/switchboard",
			want: "[[host]]\nname = \"pi\"\nssh = \"jens@192.168.1.50\"\nbinary = \"~/.local/bin/switchboard\"\n",
		},
		"appended after other settings, with a blank line first": {
			content: "[notify]\nbell = true\n",
			host:    "pi", ssh: "pi", binary: "~/.local/bin/switchboard",
			want: "[notify]\nbell = true\n\n[[host]]\nname = \"pi\"\nbinary = \"~/.local/bin/switchboard\"\n",
		},
		"existing block without a binary line gets one after the header": {
			content: "[[host]]\nname = \"pi\"\nssh = \"pi.lan\"\n",
			host:    "pi", ssh: "pi.lan", binary: "~/.local/bin/switchboard",
			want: "[[host]]\nname = \"pi\"\nbinary = \"~/.local/bin/switchboard\"\nssh = \"pi.lan\"\n",
		},
		"existing binary line is replaced in place": {
			content: "# a comment that must survive\n[[host]]\nname = \"pi\"\nbinary = \"switchboard\"\nssh = \"pi.lan\"\n",
			host:    "pi", ssh: "pi.lan", binary: "~/.local/bin/switchboard",
			want: "# a comment that must survive\n[[host]]\nname = \"pi\"\nbinary = \"~/.local/bin/switchboard\"\nssh = \"pi.lan\"\n",
		},
		"only the matching block of several is touched": {
			content: "[[host]]\nname = \"a\"\nbinary = \"old\"\n\n[[host]]\nname = \"pi\"\nssh = \"pi.lan\"\n",
			host:    "pi", ssh: "pi.lan", binary: "~/.local/bin/switchboard",
			want: "[[host]]\nname = \"a\"\nbinary = \"old\"\n\n[[host]]\nname = \"pi\"\nbinary = \"~/.local/bin/switchboard\"\nssh = \"pi.lan\"\n",
		},
		"no block matches the host, a new one is appended": {
			content: "[[host]]\nname = \"a\"\nbinary = \"old\"\n",
			host:    "pi", ssh: "pi", binary: "~/.local/bin/switchboard",
			want: "[[host]]\nname = \"a\"\nbinary = \"old\"\n\n[[host]]\nname = \"pi\"\nbinary = \"~/.local/bin/switchboard\"\n",
		},
	} {
		t.Run(name, func(t *testing.T) {
			if got := setHostBinaryText(c.content, c.host, c.ssh, c.binary); got != c.want {
				t.Errorf("setHostBinaryText() = %q, want %q", got, c.want)
			}
		})
	}
}

func TestSetHostBinary(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")

	path, err := SetHostBinary("pi", "pi", "~/.local/bin/switchboard")
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(home, ".config", "switchboard", "config.toml"); path != want {
		t.Errorf("path = %q, want %q", path, want)
	}
	cfg, err := load(path)
	if err != nil {
		t.Fatal(err)
	}
	if h, ok := cfg.Host("pi"); !ok || h.Binary != "~/.local/bin/switchboard" {
		t.Errorf("host = %+v, ok %v", h, ok)
	}

	// A second call for another host keeps the first one and adds the second.
	if _, err := SetHostBinary("build", "ci.example.org", "/usr/bin/switchboard"); err != nil {
		t.Fatal(err)
	}
	cfg, err = load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Hosts) != 2 {
		t.Errorf("hosts = %+v", cfg.Hosts)
	}
	if h, ok := cfg.Host("pi"); !ok || h.Binary != "~/.local/bin/switchboard" {
		t.Errorf("pi was lost: %+v, ok %v", h, ok)
	}
}

// TestSetHostBinaryRejectsAnInvalidName: a name load would reject, such as one with a colon,
// must not be written either, so nothing is left half-done.
func TestSetHostBinaryRejectsAnInvalidName(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")
	if _, err := SetHostBinary("a: b", "a", "switchboard"); err == nil {
		t.Error("an invalid host name was accepted")
	}
	path := filepath.Join(home, ".config", "switchboard", "config.toml")
	cfg, err := load(path)
	if err != nil || len(cfg.Hosts) != 0 {
		t.Errorf("something was written despite the error: %+v, %v", cfg, err)
	}
}

// A configuration that is a link, as with a dotfile manager, stays a link, and the file it points
// to gets the change. No temporary file is left behind.
func TestSetHostBinaryKeepsALink(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")
	dotfiles := filepath.Join(home, "dotfiles")
	os.MkdirAll(dotfiles, 0o700)
	real := filepath.Join(dotfiles, "switchboard.toml")
	os.WriteFile(real, []byte("# mine\n"), 0o600)
	dir := filepath.Join(home, ".config", "switchboard")
	os.MkdirAll(dir, 0o700)
	link := filepath.Join(dir, "config.toml")
	if err := os.Symlink(real, link); err != nil {
		t.Fatal(err)
	}
	if _, err := SetHostBinary("pi", "pi", "/usr/bin/switchboard"); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Lstat(link); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("the link was replaced: %v", err)
	}
	data, _ := os.ReadFile(real)
	if !strings.Contains(string(data), "# mine") || !strings.Contains(string(data), "/usr/bin/switchboard") {
		t.Errorf("linked file = %q", data)
	}
	for _, d := range []string{dir, dotfiles} {
		entries, _ := os.ReadDir(d)
		for _, e := range entries {
			if strings.HasPrefix(e.Name(), ".config-") || strings.HasSuffix(e.Name(), ".new") {
				t.Errorf("temporary file %s left in %s", e.Name(), d)
			}
		}
	}
}
