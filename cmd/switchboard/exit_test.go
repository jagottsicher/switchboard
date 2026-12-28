package main

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/jagottsicher/switchboard/internal/host"
)

// status runs switchboard with args and returns the exit status main would use.
func status(t *testing.T, args ...string) int {
	t.Helper()
	root := newRootCmd()
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetIn(strings.NewReader("{}"))
	root.SetArgs(args)
	cmd, err := root.ExecuteC()
	return exitStatus(cmd, err)
}

func TestUsageErrorsExitWithTwo(t *testing.T) {
	isolate(t)
	for _, args := range [][]string{
		{"list", "extra"},
		{"list", "--no-such-flag"},
		{"no-such-command"},
		{"peek"},
		{"restore", "--dry-run", "--forget"},
		{"hooks", "install", "--bogus"},
	} {
		if got := status(t, args...); got != exitUsage {
			t.Errorf("%v: exit %d, want %d", args, got, exitUsage)
		}
	}
}

// snapshot returns the content of every file under dir.
func snapshot(t *testing.T, dir string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := os.ReadFile(p)
		files[p] = string(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// Command lines of versions before 0.19, and ones with an empty name, as from an unset variable,
// must fail and change nothing. Doing something else, or nothing with status 0, would go unnoticed
// in a script.
func TestOldAndIncompleteCommandsFail(t *testing.T) {
	dir := isolate(t)
	t.Setenv("STY", "")
	keyFile := filepath.Join(dir, "anna.pub")
	os.WriteFile(keyFile, []byte(pubKey(t, "anna")+"\n"), 0o600)
	room := "s:41207.r"
	must(t, "team", "create", "shop", "api", "web")
	must(t, "guest", "add", "anna", keyFile)
	must(t, "share", "api", "--with", "anna")
	must(t, "chat", "post", room, "hello")

	before := snapshot(t, dir)
	for _, args := range [][]string{
		// Old forms.
		{"send", "api", "x"},
		{"talk", "send", "api", "x"},
		{"talk", "send", "api", "x", "--file", keyFile},
		{"team", "add", "shop", "api"},
		{"team", "add", "new", "api", "--allow", "see"},
		{"team", "remove", "shop"},
		{"team", "remove", "shop", "api"},
		{"share", "api", "anna"},
		{"share", "api", "anna", "--allow", "attach"},
		{"unshare", "api"},
		{"unshare", "api", "anna"},
		{"guests"},
		{"guests", "list"},
		{"guests", "remove", "anna"},
		{"hosts", "check"},
		{"hosts", "install", "x"},
		{"list", "--host", "x"},
		{"restore", "--host", "x"},
		{"chat", "clear", room},
		{"chat", "reset", room},
		{"chat", "reset", room, "--yes"},
		// Unknown subcommands of commands that only group others.
		{"talk", "nonsense"},
		{"completion", "nonsense"},
		{"host", "nonsense"},
		{"hooks", "nonsense"},
		{"notifications", "nonsense"},
		{"team", "instructions", "nonsense"},
		// Missing and empty names.
		{"share", "api"},
		{"share", "api", "--with", ""},
		{"unshare", "api", "--from", ""},
		{"unshare", "api", "--from", "anna,"},
		{"unshare", "api", "--all=false"},
		{"unshare", "api", "--from", "anna", "--all"},
		{"list", "--on", ""},
		{"restore", "--on", "", "--forget"},
		{"team", "delete"},
		{"team", "delete", "shop", "api"},
		{"tell", "api"},
		{"tell", "--team", "shop"},
		{"tell", "api", "x", "--team", "shop"},
		{"tell", "--team", "", "api", "x"},
		{"tell", "--team", "", "x"},
		{"team", "add", "db", "--to", ""},
		{"team", "remove", "api", "--from", ""},
		{"tell", "--team", "shop", "x", "--reply", "1"},
	} {
		if got := status(t, args...); got != exitUsage {
			t.Errorf("%q: exit %d, want %d", args, got, exitUsage)
		}
		if after := snapshot(t, dir); !maps.Equal(before, after) {
			t.Fatalf("%q changed files:\nbefore %v\nafter %v", args, before, after)
		}
	}
	// A group command alone still shows its help.
	if got := status(t, "talk"); got != 0 {
		t.Errorf("talk: exit %d", got)
	}
}

func TestAgentCommandsKeepTheirStatus(t *testing.T) {
	isolate(t)
	t.Setenv("STY", "")
	// hook never fails and parses no flags; status 2 would block the agent.
	if got := status(t, "hook", "--bogus"); got != 0 {
		t.Errorf("hook: exit %d", got)
	}
	// A wrong flag of the status line command is no usage error for the agent either.
	if got := status(t, "statusline", "--bogus"); got != exitError {
		t.Errorf("statusline: exit %d, want %d", got, exitError)
	}
}

func TestExitStatus(t *testing.T) {
	plain := &cobra.Command{}
	agentCmd := &cobra.Command{Annotations: byMachine}
	for _, tt := range []struct {
		cmd  *cobra.Command
		err  error
		want int
	}{
		{plain, nil, 0},
		{plain, errors.New("boom"), exitError},
		{plain, usageError{errors.New("bad flag")}, exitUsage},
		{plain, fmt.Errorf("box: %w: no answer", host.ErrOffline), exitOffline},
		{plain, partial("1 host could not be listed"), exitPartial},
		{plain, exitCode(7), 7},
		{agentCmd, usageError{errors.New("bad flag")}, exitError},
		{agentCmd, exitCode(2), 2},
		{nil, errors.New(`unknown command "x" for "switchboard"`), exitUsage},
	} {
		if got := exitStatus(tt.cmd, tt.err); got != tt.want {
			t.Errorf("%v: %d, want %d", tt.err, got, tt.want)
		}
	}
}

func TestPartialList(t *testing.T) {
	if partialList(0) != nil {
		t.Error("no failed host")
	}
	err := partialList(2)
	var p partialError
	if !errors.As(err, &p) || !strings.Contains(err.Error(), "2 hosts") {
		t.Errorf("%v", err)
	}
	if !allOffline([]host.Problem{{Err: host.ErrOffline}, {Err: errors.New("warn"), Warn: true}}) ||
		allOffline([]host.Problem{{Err: errors.New("version")}}) {
		t.Error("allOffline")
	}
}
