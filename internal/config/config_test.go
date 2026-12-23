package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func write(t *testing.T, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoad(t *testing.T) {
	c, err := load(write(t, `
[[host]]
name = "agents"
ssh = "agents.example.org"
binary = "~/.local/bin/switchboard"

[[host]]
name = "lab"
`))
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Hosts) != 2 || c.Hosts[0] != (Host{Name: "agents", SSH: "agents.example.org", Binary: "~/.local/bin/switchboard"}) {
		t.Errorf("hosts = %+v", c.Hosts)
	}
	if h, ok := c.Host("lab"); !ok || h.SSH != "" {
		t.Errorf("Host(lab) = %+v, %v", h, ok)
	}
	if _, ok := c.Host("nope"); ok {
		t.Error("unknown host found")
	}
}

func TestLoadMissingFileIsEmpty(t *testing.T) {
	c, err := load(filepath.Join(t.TempDir(), "none.toml"))
	if err != nil || len(c.Hosts) != 0 {
		t.Errorf("load() = %+v, %v", c, err)
	}
}

func TestLoadRejectsBadHosts(t *testing.T) {
	tests := map[string]string{
		"no name":  "[[host]]\nssh = \"x\"\n",
		"colon":    "[[host]]\nname = \"a:b\"\n",
		"dash":     "[[host]]\nname = \"a\"\nssh = \"-oProxyCommand=x\"\n",
		"twice":    "[[host]]\nname = \"a\"\n[[host]]\nname = \"a\"\n",
		"typo":     "[[host]]\nname = \"a\"\nbinery = \"x\"\n",
		"bad toml": "[[host]\n",
	}
	for name, text := range tests {
		if _, err := load(write(t, text)); err == nil {
			t.Errorf("%s: accepted", name)
		} else if !strings.Contains(err.Error(), "config.toml") {
			t.Errorf("%s: error without path: %v", name, err)
		}
	}
}

func TestPathFollowsXDG(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "/cfg")
	if p, _ := Path(); p != "/cfg/switchboard/config.toml" {
		t.Errorf("Path() = %s", p)
	}
}

func TestLoadNotify(t *testing.T) {
	c, err := load(write(t, `
[start]
command = "agent --resume"

[notify]
on = ["waiting"]
delay = "3s"
bell = true
ntfy = "https://ntfy.example.org/topic"
`))
	if err != nil {
		t.Fatal(err)
	}
	if c.Start.Command != "agent --resume" {
		t.Errorf("start = %+v", c.Start)
	}
	n := c.Notify
	if !n.Alerts(AlertWaiting) || n.Alerts(AlertDone) || n.DelayDuration() != 3*time.Second || !n.Bell ||
		!n.HookChannels() {
		t.Errorf("notify = %+v", n)
	}

	var empty Notify
	if !empty.Alerts(AlertWaiting) || !empty.Alerts(AlertDone) || empty.DelayDuration() != DefaultAlertDelay ||
		empty.HookChannels() {
		t.Errorf("defaults = %+v", empty)
	}

	for _, bad := range []string{
		`on = ["finished"]`,
		`delay = "soon"`,
		`delay = "-1s"`,
		`ntfy = "ntfy.sh/topic"`,
		`ntfy = "ftp://ntfy.sh/topic"`,
	} {
		if _, err := load(write(t, "[notify]\n"+bad+"\n")); err == nil || !strings.Contains(err.Error(), "notify") {
			t.Errorf("%s: err = %v", bad, err)
		}
	}
}

func TestLoadGuests(t *testing.T) {
	c, err := load(write(t, "[guests]\nlisten = \"100.64.0.1:2222\"\n"))
	if err != nil || c.Guests.ListenAddr() != "100.64.0.1:2222" {
		t.Errorf("guests = %+v, %v", c.Guests, err)
	}
	var empty Guests
	if empty.ListenAddr() != DefaultGuestsListen {
		t.Errorf("default listen = %q", empty.ListenAddr())
	}
	if _, err := load(write(t, "[guests]\nlisten = \"2222\"\n")); err == nil || !strings.Contains(err.Error(), "listen") {
		t.Errorf("bad listen: %v", err)
	}
}

func TestLoadStartProfiles(t *testing.T) {
	c, err := load(write(t, `
[start]
command = "claude"

[[start.profile]]
name = "resume"
command = "claude --resume"

[[start.profile]]
name = "new proxied"
command = "claude"
env = { ANTHROPIC_BASE_URL = "http://127.0.0.1:8787", NOTE = "it's on" }

[[start.profile]]
command = "aider --model sonnet"
`))
	if err != nil {
		t.Fatal(err)
	}
	var lines, labels []string
	for _, p := range c.Start.Profiles {
		lines = append(lines, p.Line())
		labels = append(labels, p.Label())
	}
	want := []string{"claude --resume", `ANTHROPIC_BASE_URL=http://127.0.0.1:8787 NOTE='it'\''s on' claude`, "aider --model sonnet"}
	if strings.Join(lines, "|") != strings.Join(want, "|") {
		t.Errorf("lines = %q", lines)
	}
	if strings.Join(labels, "|") != "resume|new proxied|aider --model sonnet" {
		t.Errorf("labels = %q", labels)
	}
	for _, bad := range []string{
		"[[start.profile]]\nname = \"x\"\n",
		"[[start.profile]]\ncommand = \"claude\"\nenv = { \"1BAD\" = \"x\" }\n",
		"[start]\nproxy = \"127.0.0.1:8787\"\n",
		"[[start.profile]]\ncommand = \"claude\"\nproxied = true\nenv = { ANTHROPIC_BASE_URL = \"http://x\" }\n",
		"[[start.profile]]\ncommand = \"claude\"\nenv = { A = \"x\\ny\" }\n",
	} {
		if _, err := load(write(t, bad)); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}

func TestExampleIsEmptyAndValidWhenUncommented(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	if err := os.WriteFile(path, []byte(Example), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := load(path)
	if err != nil {
		t.Fatalf("load(example) = %v", err)
	}
	if len(c.Hosts) != 0 || len(c.Start.Profiles) != 0 || c.Start.Command != "" || c.Notify.Bell {
		t.Errorf("the example sets something: %+v", c)
	}
	// Every setting in the example is commented out; without the # it must be a valid file.
	var b strings.Builder
	for _, line := range strings.Split(Example, "\n") {
		if strings.HasPrefix(line, "#") && !strings.HasPrefix(line, "# ") && line != "#" {
			line = line[1:]
		}
		b.WriteString(line + "\n")
	}
	if err := os.WriteFile(path, []byte(b.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err = load(path)
	if err != nil {
		t.Fatalf("load(uncommented example) = %v", err)
	}
	if len(c.Hosts) != 1 || len(c.Start.Profiles) != 3 || c.Talk.Name != "laptop" || !c.Notify.Bell ||
		c.Chat.Keep != 1000 || c.Chat.KeepFor() != 30*24*time.Hour {
		t.Errorf("uncommented example = %+v", c)
	}
}

// TestExampleCoversEverySetting: the example must show every section and every key switchboard
// understands, commented out, so that someone who has never read the README still sees
// everything there is to set, and a new setting is not forgotten there.
func TestExampleCoversEverySetting(t *testing.T) {
	for _, section := range []string{
		"[[host]]", "[notify]", "[start]", "[[start.profile]]", "[overview]", "[guests]", "[talk]", "[chat]",
	} {
		if !strings.Contains(Example, "#"+section) {
			t.Errorf("the example does not show %s", section)
		}
	}
	for _, key := range []string{
		"name", "ssh", "binary", // [[host]]
		"on", "delay", "bell", "desktop", "ntfy", "ntfy_token", "command", // [notify]
		"env",               // [[start.profile]], on top of name and command, already listed above
		"colors",            // [overview]
		"listen",            // [guests]
		"relay",             // [talk], on top of name, already listed above
		"keep", "keep_days", // [chat]
	} {
		if !strings.Contains(Example, "#"+key+" = ") && !strings.Contains(Example, "#"+key+"=") {
			t.Errorf("the example does not show %q", key)
		}
	}
}

func TestCreate(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(t.TempDir(), "cfg"))
	path, created, err := Create()
	if err != nil || !created {
		t.Fatalf("Create() = %q, %v, %v", path, created, err)
	}
	b, err := os.ReadFile(path)
	if err != nil || string(b) != Example {
		t.Fatalf("file = %q, %v", b, err)
	}
	for p, want := range map[string]os.FileMode{path: 0o600, filepath.Dir(path): 0o700} {
		if fi, err := os.Stat(p); err != nil || fi.Mode().Perm() != want {
			t.Errorf("mode of %s = %v, %v; want %v", p, fi.Mode().Perm(), err, want)
		}
	}
	if err := os.WriteFile(path, []byte("[overview]\ncolors = false\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, created, err := Create(); err != nil || created {
		t.Errorf("Create() on an existing file = %v, %v", created, err)
	}
	if b, _ := os.ReadFile(path); string(b) != "[overview]\ncolors = false\n" {
		t.Errorf("Create() changed an existing file: %q", b)
	}
}

// Alerts keep working when another part of the configuration has a problem, but not when
// [notify] itself has one.
func TestLoadNotifyIgnoresOtherParts(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	os.WriteFile(path, []byte("future = 1\n\n[notify]\ndesktop = true\n\n[[host]]\nname = \"a b\"\n"), 0o600)
	if _, err := load(path); err == nil {
		t.Fatal("the full load accepted the file")
	}
	n, err := loadNotify(path)
	if err != nil || !n.Desktop {
		t.Errorf("loadNotify() = %+v, %v", n, err)
	}
	os.WriteFile(path, []byte("[notify]\ndesktopp = true\n"), 0o600)
	if _, err := loadNotify(path); err == nil || !strings.Contains(err.Error(), "notify.desktopp") {
		t.Errorf("an unknown notify setting: %v", err)
	}
	if n, err := loadNotify(filepath.Join(dir, "missing.toml")); err != nil || n.HookChannels() {
		t.Errorf("a missing file: %+v, %v", n, err)
	}
}

func TestChatRetention(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	for text, want := range map[string]string{
		"[chat]\nkeep = 50\nkeep_days = 7\n": "",
		"[chat]\nkeep = 0\n":                 "",
		"[chat]\nkeep = -1\n":                "keep -1",
		"[chat]\nkeep_days = -3\n":           "keep_days -3",
		"[chat]\nkeep = 100001\n":            "keep 100001",
	} {
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		c, err := load(path)
		switch {
		case want == "" && err != nil:
			t.Errorf("%q: %v", text, err)
		case want != "" && (err == nil || !strings.Contains(err.Error(), want)):
			t.Errorf("%q: error %v, want %q", text, err, want)
		case text == "[chat]\nkeep = 50\nkeep_days = 7\n" && (c.Chat.Keep != 50 || c.Chat.KeepFor() != 7*24*time.Hour):
			t.Errorf("read %+v", c.Chat)
		}
	}
}
