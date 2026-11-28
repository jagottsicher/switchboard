package main

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/jagottsicher/switchboard/internal/history"
)

func newHistoryCmd() *cobra.Command {
	var lines int
	cmd := &cobra.Command{
		Use:   "history SESSION [-n 20]",
		Short: "Show what an agent did: when it worked, waited and was idle",
		Long: "Shows the history of an agent from the events its hooks reported: one line for each\n" +
			"stretch of time it was working, waiting or idle, with the start, how long it lasted\n" +
			"(\"+\" while it lasts), and the tools it used or what it asked. Changes that send no hook\n" +
			"event, such as an interrupt with Esc, are not in it.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			h, s, _, err := target(cmd, args[0], 0)
			if err != nil {
				return err
			}
			defer h.Close()
			events, err := h.History(s.ID)
			if err != nil {
				return fmt.Errorf("%s: %w", s.ID, err)
			}
			entries := history.Build(events)
			if len(entries) == 0 {
				return fmt.Errorf("%s has no history; it has not reported through hooks or notify", s.ID)
			}
			out := history.Lines(entries, time.Now())
			if lines > 0 && len(out) > lines {
				out = out[len(out)-lines:]
			}
			for _, l := range out {
				fmt.Fprintln(cmd.OutOrStdout(), l)
			}
			return nil
		},
	}
	cmd.Flags().IntVarP(&lines, "lines", "n", 20, "number of entries to show; 0 shows all")
	return cmd
}
