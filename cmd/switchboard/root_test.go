package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestRootVersion(t *testing.T) {
	cmd := newRootCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"--version"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if !strings.Contains(out.String(), version) {
		t.Errorf("output %q does not contain version %q", out.String(), version)
	}
}

func TestProgName(t *testing.T) {
	tests := map[string]string{
		"switchboard":                  "switchboard",
		"/home/u/.local/bin/swb":       "swb",
		"swb":                          "swb",
		"/tmp/go-build1/b001/exe/main": "switchboard",
		"/usr/bin/swbx":                "switchboard",
	}
	for arg0, want := range tests {
		if got := progName(arg0); got != want {
			t.Errorf("progName(%q) = %q, want %q", arg0, got, want)
		}
	}
}

func TestRootWithoutTerminalDoesNotStartTUI(t *testing.T) {
	origTUI, origTerm, origCreate := runTUI, isTerminal, createConfig
	t.Cleanup(func() { runTUI, isTerminal, createConfig = origTUI, origTerm, origCreate })
	started, created := false, false
	createConfig = func() (string, bool, error) { created = true; return "", true, nil }
	runTUI = func() error { started = true; return nil }
	isTerminal = func(*os.File) bool { return false }
	cmd := newRootCmd()
	cmd.SetArgs([]string{}) // nil would take those of the test program
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetErr(&bytes.Buffer{})
	if err := cmd.Execute(); err == nil || !strings.Contains(err.Error(), "needs a terminal") {
		t.Errorf("Execute() = %v", err)
	}
	if started {
		t.Error("without a terminal, the TUI must not start")
	}
	if !created {
		t.Error("the configuration file must still be created without a terminal")
	}
	created = false
	isTerminal = func(*os.File) bool { return true }
	if err := cmd.Execute(); err != nil || !started {
		t.Errorf("Execute() on a terminal = %v, started = %v", err, started)
	}
	if !created {
		t.Error("the overview did not create the configuration file")
	}
}

// TestRootCreatesConfigForAnySubcommand: the configuration file with commented examples must be
// there to edit even if the first command run is not the bare overview.
func TestRootCreatesConfigForAnySubcommand(t *testing.T) {
	isolate(t)
	origCreate := createConfig
	t.Cleanup(func() { createConfig = origCreate })
	created := false
	createConfig = func() (string, bool, error) { created = true; return "", true, nil }
	if _, err := run(t, "", "host", "check"); err != nil {
		t.Fatal(err)
	}
	if !created {
		t.Error("a subcommand other than the overview did not create the configuration file")
	}
}

// Commands that agents and ssh call, not people, must not create the configuration file: it would
// appear on agent hosts without anyone asking, and the hook pays for it on every tool call.
func TestMachineCommandsDoNotCreateTheConfig(t *testing.T) {
	isolate(t)
	created := 0
	orig := createConfig
	t.Cleanup(func() { createConfig = orig })
	createConfig = func() (string, bool, error) { created++; return "", false, nil }
	for _, args := range [][]string{{"hook"}, {"statusline"}, {"notifications", "deliver"}, {"mcp"}, {"serve", "--stdio"}} {
		created = 0
		run(t, "{}", args...)
		if created != 0 {
			t.Errorf("%v created the configuration", args)
		}
	}
	created = 0
	run(t, "", "list")
	if created != 1 {
		t.Errorf("list did not create the configuration")
	}
}
