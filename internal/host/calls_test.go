package host

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jagottsicher/switchboard/internal/restore"
)

// TestEveryOfferedCallInEveryShell runs each command line that the overview offers, plain and changed
// as a user would, through every shell that is installed, the way a session runs it. The agents are
// scripts that npm might have installed: only this process knows where they are, and only their
// interpreter is next to them.
func TestEveryOfferedCallInEveryShell(t *testing.T) {
	realSearch(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	bin := filepath.Join(home, "agent tools", "bin")
	if err := os.MkdirAll(bin, 0o700); err != nil {
		t.Fatal(err)
	}
	write := func(name, text string) {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(text), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	write("fakenode", "#!/bin/sh\nprog=$1; shift\nprintf 'ran %s' \"${prog##*/}\"\nfor a; do printf ' <%s>' \"$a\"; done\necho \" X=$X M=$"+NoMouseEnv+"\"\n")
	for _, a := range startCommands {
		write(a.Program, "#!/usr/bin/env fakenode\n")
	}
	const system = "/usr/local/bin:/usr/bin:/bin"
	args := func(list string) string {
		out := ""
		for _, a := range strings.Fields(list) {
			out += " <" + a + ">"
		}
		return out
	}
	shells, calls := 0, 0
	for _, name := range []string{"sh", "bash", "zsh", "dash", "ksh", "fish", "tcsh"} {
		shell, err := exec.LookPath(name)
		if err != nil {
			continue
		}
		shells++
		t.Setenv("SHELL", shell)
		for _, a := range startCommands {
			if findIn(systemDirs, a.Program) != "" {
				continue // the login shell finds that one first, and it is a real one
			}
			commands := a.Commands
			if a.Program == "codex" {
				commands = append([]string{"codex " + noDaemon, "codex resume " + noDaemon}, commands...)
			}
			for _, c := range commands {
				rest := strings.TrimPrefix(c, a.Program)
				for line, want := range map[string]string{
					c:                      args(rest) + " X= M=1",
					"X=1 " + c:             args(rest) + " X=1 M=1",
					"env X='a b' " + c:     args(rest) + " X=a b M=1",
					c + " --model 'x y'":   args(rest) + " <--model> <x y> X= M=1",
					NoMouseEnv + "=0 " + c: args(rest) + " X= M=0",
				} {
					calls++
					t.Setenv("PATH", system+":"+bin)
					run, err := agentRun(AgentCommand(line), "")
					if err != nil {
						t.Fatal(err)
					}
					t.Setenv("PATH", system) // what the login shell of a session starts with
					out, err := exec.Command(run[0], run[1:]...).CombinedOutput()
					if err != nil || !strings.Contains(string(out), "ran "+a.Program+want+"\n") {
						t.Errorf("%s: %s: %v %s\nwant %s%s", name, line, err, out, a.Program, want)
					}
				}
			}
		}
	}
	if shells == 0 || calls == 0 {
		t.Fatal("nothing was run")
	}
	t.Logf("%d calls in %d shells", calls, shells)
}

// TestCallsAreNamedAndResumed checks what a session makes of each offered call: its name, the command
// that is kept, and how it starts again, once and more than once.
func TestCallsAreNamedAndResumed(t *testing.T) {
	const id = "11111111-2222-4333-8444-555555555555"
	for _, a := range startCommands {
		for _, c := range a.Commands {
			for _, front := range []string{"", "X='a b' ", "env ANTHROPIC_BASE_URL=http://127.0.0.1:8787 ", "/opt/my-tools/"} {
				kept := AgentCommand(front + c)
				if got := sessionName("/src/shop", CommandKind(kept)); got != "shop-"+a.Program {
					t.Errorf("%s: named %s", kept, got)
				}
				again := restore.Resume(kept, id)
				if !strings.Contains(again, NoMouseEnv+"=1 ") || CommandKind(again) != a.Program {
					t.Errorf("%s: resumed as %s", kept, again)
				}
				if strings.Contains(front, "a b") && !strings.Contains(again, "X='a b'") {
					t.Errorf("%s: lost its variable: %s", kept, again)
				}
				if AgentCommand(again) != again || restore.Resume(again, id) != again {
					t.Errorf("%s: changes with every restart: %s", kept, again)
				}
			}
		}
	}
}

func TestAsksToClose(t *testing.T) {
	for screen, want := range map[string]bool{
		"[switchboard] Close this session? [y/N]":               true,
		"   [switchboard] Close\n this session? [y/N]":          true,
		"› draft   [switchboard] Close this sess\nion? [y/\nN]": true,
		"[switchboard] Close this screen session? [y/N]":        true, // of an earlier version
		"Close this file?": false,
		"Overwrite? [y/N]": false,
		"":                 false,
	} {
		if got := asksToClose(strings.Split(screen, "\n")); got != want {
			t.Errorf("%q: %v", screen, got)
		}
	}
}
