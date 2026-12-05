package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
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

func TestChatClearResetAndWho(t *testing.T) {
	dir := isolate(t)
	os.MkdirAll(filepath.Join(dir, "config", "switchboard"), 0o700)
	os.WriteFile(filepath.Join(dir, "config", "switchboard", "config.toml"), []byte("[chat]\nname = \"jens\"\n"), 0o600)
	keyFile := filepath.Join(dir, "k.pub")
	os.WriteFile(keyFile, []byte(pubKey(t, "x")+"\n"), 0o644)
	tomKey := filepath.Join(dir, "t.pub")
	os.WriteFile(tomKey, []byte(pubKey(t, "y")+"\n"), 0o644)
	for _, args := range [][]string{
		{"guests", "add", "anna", keyFile},
		{"guests", "add", "tom", tomKey},
		{"share", "billing", "anna"},
	} {
		if out, err := run(t, "", args...); err != nil {
			t.Fatalf("%v: %v %q", args, err, out)
		}
	}
	room := "s:41207.billing"
	if _, err := run(t, "", "chat", "post", room, "hello"); err != nil {
		t.Fatal(err)
	}

	out, err := run(t, "", "chat", "who", room)
	if err != nil || out != "jens (owner)\nanna\n" {
		t.Errorf("who: %v %q", err, out)
	}
	if out, _ := run(t, "", "chat", "who", "@tom"); out != "jens (owner)\ntom\n" {
		t.Errorf("who @tom: %q", out)
	}

	// clear hides the room from me only.
	if out, err := run(t, "", "chat", "clear", room); err != nil || !strings.Contains(out, "for you") {
		t.Fatalf("clear: %v %q", err, out)
	}
	if out, _ := run(t, "", "chat", room); !strings.Contains(out, "No messages") {
		t.Errorf("after clear: %q", out)
	}

	// reset asks first; anything but y keeps the room, and no answer is an error.
	if _, err := run(t, "", "chat", "reset", room); err == nil || !strings.Contains(err.Error(), "--yes") {
		t.Errorf("reset without an answer: %v", err)
	}
	if out, _ := run(t, "n\n", "chat", "reset", room); !strings.Contains(out, "Nothing was cleared") {
		t.Errorf("reset n: %q", out)
	}
	if out, err := run(t, "y\n", "chat", "reset", room); err != nil || !strings.Contains(out, "for everyone") {
		t.Fatalf("reset y: %v %q", err, out)
	}
	if out, _ := run(t, "", "chat", room); !strings.Contains(out, "jens cleared the chat.") || strings.Contains(out, "hello") {
		t.Errorf("after reset: %q", out)
	}
	if _, err := run(t, "", "chat", "reset", "--yes", "@anna"); err != nil {
		t.Error(err)
	}
	out, _ = run(t, "", "guests", "log")
	if !strings.Contains(out, "chat-reset") || !strings.Contains(out, "by jens") {
		t.Errorf("guest log: %q", out)
	}
}

func TestChatRetentionFromTheConfiguration(t *testing.T) {
	dir := isolate(t)
	cfg := filepath.Join(dir, "config", "switchboard", "config.toml")
	os.MkdirAll(filepath.Dir(cfg), 0o700)
	os.WriteFile(cfg, []byte("[chat]\nname = \"jens\"\n"), 0o600)
	// A message of three days ago, written as a post would have.
	chatDir := filepath.Join(dir, "state", "switchboard", "chat")
	os.MkdirAll(chatDir, 0o700)
	old := time.Now().Add(-72 * time.Hour).UTC().Format(time.RFC3339Nano)
	os.WriteFile(filepath.Join(chatDir, "d:anna+jens.jsonl"),
		[]byte(`{"id":"0001","time":"`+old+`","from":"anna","role":"guest","text":"three days old"}`+"\n"), 0o600)
	if out, _ := run(t, "", "chat", "@anna"); !strings.Contains(out, "three days old") {
		t.Fatalf("with the default of 30 days: %q", out)
	}
	os.WriteFile(cfg, []byte("[chat]\nname = \"jens\"\nkeep_days = 2\n"), 0o600)
	if out, _ := run(t, "", "chat", "@anna"); strings.Contains(out, "three days old") {
		t.Errorf("keep_days = 2 still shows it: %q", out)
	}
	os.WriteFile(cfg, []byte("[chat]\nkeep = -1\n"), 0o600)
	if _, err := run(t, "", "chat"); err == nil || !strings.Contains(err.Error(), "keep -1") {
		t.Errorf("a negative keep was accepted: %v", err)
	}
}
