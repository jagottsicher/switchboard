package main

import (
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/jagottsicher/switchboard/internal/config"
	"github.com/jagottsicher/switchboard/internal/proxied"
)

// newProxiedCmd is the command a session runs when its agent uses a proxy that asks for a token, and
// for Codex behind any proxy.
func newProxiedCmd() *cobra.Command {
	var url, env string
	var noToken bool
	var codex proxied.CodexProfile
	cmd := &cobra.Command{
		Use:           "proxied --url URL -- COMMAND [ARGS...]",
		Short:         "Run an agent through a proxy",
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
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			p := proxied.New(cfg.Start, url)
			p.Token = p.Token && !noToken
			code, err := proxied.Run(p, env, codex, args)
			if err != nil {
				fmt.Fprintln(cmd.ErrOrStderr(), "[switchboard]", err)
			}
			return exitWith(code)
		},
	}
	cmd.Flags().StringVar(&url, "url", "", "base URL of the proxy")
	cmd.Flags().BoolVar(&noToken, strings.TrimPrefix(proxied.NoToken, "--"), false, "the address is not the configured proxy, so it gets no token")
	cmd.Flags().StringVar(&env, "env", config.BaseURLEnv, "environment variable of the agent for the base URL")
	cmd.Flags().StringVar(&codex.Name, "codex", "", "write the base URL into this profile of Codex instead")
	cmd.Flags().StringVar(&codex.Home, "codex-home", "", "directory of the configuration of Codex")
	cmd.Flags().StringVar(&codex.From, "codex-from", "", "profile of Codex to start from")
	return cmd
}
