package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const testKey = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIJpz2NLKKE3k6WCqMfUZxrbr0b6g/DooPCbQE0VLn293"

func TestRelayKeyLine(t *testing.T) {
	line, key, err := relayKeyLine([]byte(`no-pty,command="sh" `+testKey+" anna relay\n"), "/opt/my tools/switchboard",
		[]string{"api", "web-*"})
	if err != nil {
		t.Fatal(err)
	}
	want := `restrict,command="'/opt/my tools/switchboard' serve --stdio --relay-only --sessions 'api,web-*'" ` +
		testKey + " anna relay"
	if line != want || key != testKey {
		t.Errorf("line\n %s\nwant\n %s", line, want)
	}
	if _, _, err := relayKeyLine([]byte("not a key"), "/x", nil); err == nil {
		t.Error("garbage accepted")
	}
	line, _, _ = relayKeyLine([]byte(testKey), "/usr/bin/switchboard", nil)
	if line != `restrict,command="/usr/bin/switchboard serve --stdio --relay-only" `+testKey {
		t.Errorf("plain: %s", line)
	}
}

func TestRelayKeyAdd(t *testing.T) {
	dir := isolate(t)
	t.Setenv("HOME", dir)
	orig := binaryPath
	binaryPath = func() (string, error) { return "/usr/bin/switchboard", nil }
	t.Cleanup(func() { binaryPath = orig })
	pub := filepath.Join(dir, "k.pub")
	os.WriteFile(pub, []byte(testKey+" relay\n"), 0o600)
	auth := filepath.Join(dir, ".ssh", "authorized_keys")

	if _, err := run(t, "n\n", "talk", "relay-key", pub, "--add"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(auth); err == nil {
		t.Fatal("added without a yes")
	}
	if out, err := run(t, "", "talk", "relay-key", pub, "--add", "--yes"); err != nil || !strings.Contains(out, "Added") {
		t.Fatalf("%v %s", err, out)
	}
	data, _ := os.ReadFile(auth)
	info, _ := os.Stat(auth)
	dirInfo, _ := os.Stat(filepath.Dir(auth))
	if strings.Count(string(data), testKey) != 1 || info.Mode().Perm() != 0o600 || dirInfo.Mode().Perm() != 0o700 {
		t.Errorf("%s %v %v", data, info.Mode(), dirInfo.Mode())
	}
	if out, err := run(t, "", "talk", "relay-key", pub, "--add", "--yes"); err != nil || !strings.Contains(out, "already has this line") {
		t.Errorf("again: %v %s", err, out)
	}
	// Other settings for the same relay key: change the line, the key is fine.
	if _, err := run(t, "", "talk", "relay-key", pub, "--sessions", "api", "--add", "--yes"); err == nil ||
		!strings.Contains(err.Error(), "already has this key for the relay") {
		t.Errorf("other --sessions: %v", err)
	}
	// The same key unrestricted in front would void the restriction.
	os.WriteFile(auth, []byte(testKey+" laptop\n"), 0o600)
	if _, err := run(t, "", "talk", "relay-key", pub, "--add", "--yes"); err == nil || !strings.Contains(err.Error(), "new key") {
		t.Errorf("unrestricted key: %v", err)
	}
}

func TestServeRelayOnlyFlags(t *testing.T) {
	isolate(t)
	for _, args := range [][]string{
		{"serve", "--relay-only"},
		{"serve", "--ssh", "--relay-only"},
		{"serve", "--stdio", "--sessions", "api"},
		{"serve", "--stdio", "--relay-only", "--sessions", "host:api"},
	} {
		if got := status(t, args...); got != exitUsage {
			t.Errorf("%v: exit %d", args, got)
		}
	}
}

func TestRelayOnlyHostsAreNotListed(t *testing.T) {
	dir := isolate(t)
	os.MkdirAll(filepath.Join(dir, "config", "switchboard"), 0o700)
	os.WriteFile(filepath.Join(dir, "config", "switchboard", "config.toml"),
		[]byte("[[host]]\nname = \"bob\"\nrelay_only = true\n"), 0o600)
	if _, err := run(t, "", "list", "--host", "bob"); err == nil || !strings.Contains(err.Error(), "relay_only") {
		t.Errorf("list --host bob: %v", err)
	}
	hosts, err := listHosts(nil, true)
	if err != nil || len(hosts) != 1 {
		t.Errorf("--all: %d hosts, %v", len(hosts), err)
	}
	if _, err := run(t, "", "peek", "bob:api"); err == nil || !strings.Contains(err.Error(), "relay_only") {
		t.Errorf("peek bob:api: %v", err)
	}
	if _, err := run(t, "", "hosts", "install", "bob", "--yes"); err == nil || !strings.Contains(err.Error(), "relay_only") {
		t.Errorf("hosts install bob: %v", err)
	}
}
