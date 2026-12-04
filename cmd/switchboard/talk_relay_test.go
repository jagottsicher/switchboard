package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTalkRelayOnce(t *testing.T) {
	dir := isolate(t)
	os.MkdirAll(filepath.Join(dir, "screens"), 0o700)
	os.MkdirAll(filepath.Join(dir, "config", "switchboard"), 0o700)
	os.WriteFile(filepath.Join(dir, "config", "switchboard", "config.toml"), []byte("[talk]\nname = \"laptop\"\n"), 0o600)
	out, err := run(t, "", "talk", "relay", "--once")
	if err != nil || !strings.Contains(out, "relaying between laptop") {
		t.Fatalf("relay --once: %v %q", err, out)
	}

	// A second relay on the same machine is refused while one runs.
	store, err := talkStore()
	if err != nil {
		t.Fatal(err)
	}
	unlock, ok := store.TryRelayLock()
	if !ok {
		t.Fatal("the relay lock was not free")
	}
	defer unlock()
	if _, err := run(t, "", "talk", "relay", "--once"); err == nil || !strings.Contains(err.Error(), "another relay") {
		t.Errorf("second relay: %v", err)
	}
}

func TestTalkNameIsValidated(t *testing.T) {
	dir := isolate(t)
	os.MkdirAll(filepath.Join(dir, "config", "switchboard"), 0o700)
	os.WriteFile(filepath.Join(dir, "config", "switchboard", "config.toml"), []byte("[talk]\nname = \"a:b\"\n"), 0o600)
	if _, err := run(t, "", "talk", "relay", "--once"); err == nil {
		t.Error("a name with a colon was accepted")
	}
}

func TestRelayRefusesATooShortInterval(t *testing.T) {
	isolate(t)
	for _, iv := range []string{"0", "-1s", "500ms"} {
		if _, err := run(t, "", "talk", "relay", "--interval", iv); err == nil || !strings.Contains(err.Error(), "at least 1s") {
			t.Errorf("--interval %s: %v, want a refusal", iv, err)
		}
	}
	// One round does not pause, so the interval does not matter.
	if _, err := run(t, "", "talk", "relay", "--once", "--interval", "0"); err != nil {
		t.Errorf("--once --interval 0: %v", err)
	}
}
