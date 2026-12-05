// Command switchboard is a control room for coding agents running in GNU screen sessions.
package main

import (
	"errors"
	"fmt"
	"os"
)

func main() {
	err := newRootCmd().Execute()
	var code exitCode
	if errors.As(err, &code) {
		os.Exit(int(code))
	}
	if err != nil {
		os.Exit(1)
	}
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
