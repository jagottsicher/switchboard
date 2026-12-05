package main

import (
	"bytes"
	"errors"
	"fmt"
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
