package main

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/jagottsicher/switchboard/internal/proxied"
)

// newProxiedCmd is the command a session runs when its agent uses a proxy on another machine.
func newProxiedCmd() *cobra.Command {
	var url string
	cmd := &cobra.Command{
		Use:           "proxied --url URL -- COMMAND [ARGS...]",
		Short:         "Run an agent through a headroom proxy on another machine",
		Hidden:        true,
		SilenceErrors: true,
		SilenceUsage:  true,
		Annotations:   byMachine,
		Args: func(cmd *cobra.Command, args []string) error {
			if cmd.ArgsLenAtDash() != 0 || len(args) == 0 {
				return errors.New("usage: switchboard proxied --url URL -- COMMAND [ARGS...]")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			code, err := proxied.Run(url, args)
			if err != nil {
				fmt.Fprintln(cmd.ErrOrStderr(), "[switchboard]", err)
			}
			return exitWith(code)
		},
	}
	cmd.Flags().StringVar(&url, "url", "", "base URL of the proxy")
	return cmd
}
