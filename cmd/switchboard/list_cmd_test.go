package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// When no host can be listed, list fails instead of printing an empty list.
func TestListFailsWhenNoHostAnswers(t *testing.T) {
	dir := isolate(t)
	bin := filepath.Join(dir, "bin")
	os.MkdirAll(bin, 0o700)
	// An ssh that cannot connect: exit code 255 is a connection error.
	os.WriteFile(filepath.Join(bin, "ssh"), []byte("#!/bin/sh\nexit 255\n"), 0o700)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	os.MkdirAll(filepath.Join(dir, "config", "switchboard"), 0o700)
	conf := "[[host]]\nname = \"one\"\n\n[[host]]\nname = \"two\"\n"
	os.WriteFile(filepath.Join(dir, "config", "switchboard", "config.toml"), []byte(conf), 0o600)

	out, err := run(t, "", "list", "--host", "one", "--host", "two")
	if err == nil || !strings.Contains(err.Error(), "none of the 2 hosts") {
		t.Fatalf("list with two offline hosts: %v %q", err, out)
	}
	if strings.Contains(out, "No screen sessions found") {
		t.Errorf("an empty list was printed: %q", out)
	}
	if got := status(t, "list", "--host", "one", "--host", "two"); got != exitOffline {
		t.Errorf("exit %d, want %d", got, exitOffline)
	}
	// This machine still answers, so the list is printed and only part of it is missing.
	if got := status(t, "list", "--all"); got != exitPartial {
		t.Errorf("list --all with offline hosts: exit %d, want %d", got, exitPartial)
	}
}
