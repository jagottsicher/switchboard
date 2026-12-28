// Command switchboard is a control room for coding agents running in GNU screen sessions.
package main

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/jagottsicher/switchboard/internal/host"
)

// Exit statuses of the commands, as the README lists them.
const (
	exitError   = 1 // something failed
	exitUsage   = 2 // wrong arguments or flags
	exitOffline = 3 // a host could not be reached
	exitPartial = 4 // part of the work was done, the rest failed; the messages name it
)

func main() {
	cmd, err := newRootCmd().ExecuteC()
	os.Exit(exitStatus(cmd, err))
}

// exitStatus is the exit status for the error err of the command cmd. Commands that agents call,
// such as hook, keep their own statuses, since status 2 means something to an agent.
func exitStatus(cmd *cobra.Command, err error) int {
	var code exitCode
	var usage usageError
	var part partialError
	switch {
	case err == nil:
		return 0
	case errors.As(err, &code):
		return int(code)
	case cmd != nil && cmd.Annotations[machineCommand] != "":
		return exitError
	case errors.As(err, &usage), cobraUsage(err):
		return exitUsage
	case errors.Is(err, host.ErrOffline):
		return exitOffline
	case errors.As(err, &part):
		return exitPartial
	}
	return exitError
}

// cobraUsage reports whether err is one of the usage errors cobra returns without a hook to
// mark them: an unknown command, a missing required flag or flags that exclude each other.
func cobraUsage(err error) bool {
	msg := err.Error()
	for _, prefix := range []string{"unknown command ", "required flag(s) ", "if any flags in the group ",
		"at least one of the flags in the group "} {
		if strings.HasPrefix(msg, prefix) {
			return true
		}
	}
	return false
}

// usageError wraps an error about the arguments or flags of a command.
type usageError struct{ error }

func (e usageError) Unwrap() error { return e.error }

// partialError tells that a command did part of its work; the rest failed, as it printed.
type partialError struct{ error }

func (e partialError) Unwrap() error { return e.error }

// partial returns a partialError with the message msg.
func partial(msg string) error { return partialError{errors.New(msg)} }

// markUsageErrors makes the errors of argument and flag checks of root and all its subcommands
// usageErrors.
func markUsageErrors(root *cobra.Command) {
	root.SetFlagErrorFunc(func(_ *cobra.Command, err error) error { return usageError{err} })
	var walk func(c *cobra.Command)
	walk = func(c *cobra.Command) {
		if args := c.Args; args != nil {
			c.Args = func(cmd *cobra.Command, a []string) error {
				if err := args(cmd, a); err != nil {
					return usageError{err}
				}
				return nil
			}
		}
		for _, sub := range c.Commands() {
			walk(sub)
		}
	}
	walk(root)
}

// refuseUnknownSubcommands makes the commands that only group others fail for a subcommand they do
// not have. Cobra would print their help and succeed, so that a script with a typo in it, or with a
// command of an older version, would do nothing without anyone noticing.
func refuseUnknownSubcommands(root *cobra.Command) {
	for _, c := range root.Commands() {
		if c.HasSubCommands() && !c.Runnable() {
			c.Args = cobra.NoArgs
			c.RunE = func(cmd *cobra.Command, _ []string) error { return cmd.Help() }
		}
		refuseUnknownSubcommands(c)
	}
}

// namesOf returns the names given with a flag that takes several, without spaces around them. An
// empty name is a usage error: it usually comes from an unset variable in a script, and must not
// be taken for the flag not being there.
func namesOf(flag string, values []string) ([]string, error) {
	names := make([]string, len(values))
	for i, v := range values {
		names[i] = strings.TrimSpace(v)
	}
	if len(names) == 0 || slices.Contains(names, "") {
		return nil, usageError{fmt.Errorf("--%s needs a name, but an empty one was given", flag)}
	}
	return names, nil
}

// exitCode is returned by commands that must end with a particular exit status, such as the
// hooks, for which status 2 means something to the agent. Such commands print nothing for it.
type exitCode int

func (c exitCode) Error() string { return fmt.Sprintf("exit status %d", int(c)) }

// exitWith returns nil for status 0 and the exitCode otherwise.
func exitWith(code int) error {
	if code == 0 {
		return nil
	}
	return exitCode(code)
}
