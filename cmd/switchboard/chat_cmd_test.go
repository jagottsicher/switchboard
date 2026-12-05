package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestChatCommands(t *testing.T) {
	dir := isolate(t)
	os.MkdirAll(filepath.Join(dir, "config", "switchboard"), 0o700)
	os.WriteFile(filepath.Join(dir, "config", "switchboard", "config.toml"), []byte("[chat]\nname = \"jens\"\n"), 0o600)

	if out, err := run(t, "", "chat"); err != nil || !strings.Contains(out, "No chat messages yet") {
		t.Fatalf("chat: %v %q", err, out)
	}
	if _, err := run(t, "", "chat", "post", "@anna", "hello", "anna"); err != nil {
		t.Fatal(err)
	}
	if _, err := run(t, "first line\nsecond line\n", "chat", "post", "s:41207.billing", "-"); err != nil {
		t.Fatal(err)
	}
	out, err := run(t, "", "chat")
	if err != nil || !strings.Contains(out, "@anna") || !strings.Contains(out, "41207.billing") || strings.Contains(out, "unread") {
		t.Errorf("rooms: %v %q", err, out)
	}
	out, err = run(t, "", "chat", "s:41207.billing")
	if err != nil || !strings.Contains(out, "jens: first line\n") || !strings.Contains(out, "\n            second line\n") {
		t.Errorf("room: %v %q", err, out)
	}
	if _, err := run(t, "", "chat", "post", "@jens", "to myself"); err == nil {
		t.Error("a room with oneself was accepted")
	}
	if _, err := run(t, "", "chat", "post", "nosuchsession", "x"); err == nil {
		t.Error("a missing session was accepted")
	}

	src := filepath.Join(dir, "report.txt")
	os.WriteFile(src, []byte("report"), 0o644)
	out, err = run(t, "", "chat", "send-file", "@anna", src)
	if err != nil || !strings.Contains(out, "Shared report.txt in @anna as ") {
		t.Fatalf("send-file: %v %q", err, out)
	}
	id := strings.TrimSuffix(strings.TrimSpace(out[strings.LastIndex(out, " ")+1:]), ".")
	out, _ = run(t, "", "chat", "@anna")
	if !strings.Contains(out, "file: report.txt (6 bytes), save with: switchboard chat save "+id) {
		t.Errorf("file message: %q", out)
	}
	dest := t.TempDir()
	if out, err := run(t, "", "chat", "save", id, dest); err != nil || !strings.Contains(out, "Saved") {
		t.Fatalf("save: %v %q", err, out)
	}
	if data, _ := os.ReadFile(filepath.Join(dest, "report.txt")); string(data) != "report" {
		t.Errorf("saved %q", data)
	}
}

// A guest cannot get the owner's name, under which the guest could write in the chat.
func TestGuestCannotHaveTheOwnersName(t *testing.T) {
	dir := isolate(t)
	os.MkdirAll(filepath.Join(dir, "config", "switchboard"), 0o700)
	os.WriteFile(filepath.Join(dir, "config", "switchboard", "config.toml"), []byte("[chat]\nname = \"jens\"\n"), 0o600)
	keyFile := filepath.Join(dir, "k.pub")
	os.WriteFile(keyFile, []byte(pubKey(t, "x")+"\n"), 0o644)
	if _, err := run(t, "", "guests", "add", "jens", keyFile); err == nil || !strings.Contains(err.Error(), "own name in the chat") {
		t.Errorf("guests add jens: %v", err)
	}
	if _, err := run(t, "", "guests", "add", "anna", keyFile); err != nil {
		t.Errorf("guests add anna: %v", err)
	}
}
