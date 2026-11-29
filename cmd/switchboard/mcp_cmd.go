package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/jagottsicher/switchboard/internal/host"
	"github.com/jagottsicher/switchboard/internal/talk"
	"github.com/jagottsicher/switchboard/internal/talkmcp"
)

func newMCPCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "mcp",
		Short: "Serve the tools for agents that work together (an MCP server on standard input and output)",
		Long: "Runs the MCP server through which the agents of a team see each other and exchange messages\n" +
			"and files (see switchboard team --help). The agent starts it; it identifies the agent's\n" +
			"session by $STY. switchboard mcp install sets it up for an agent.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			store, err := talkStore()
			if err != nil {
				return err
			}
			tools := &talkmcp.Tools{
				Self: os.Getenv("STY"), Host: host.NewLocal(), Store: store,
				Teams: func() (*talk.Teams, error) { return loadTeams() },
			}
			srv := tools.Server(version)
			srv.Log = func(format string, args ...any) {
				fmt.Fprintf(cmd.ErrOrStderr(), "switchboard mcp: "+format+"\n", args...)
			}
			ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			return srv.Serve(ctx, cmd.InOrStdin(), cmd.OutOrStdout())
		},
	}
	return cmd
}
