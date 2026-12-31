package main

import (
	"errors"
	"fmt"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/jagottsicher/switchboard/internal/host"
	"github.com/jagottsicher/switchboard/internal/restore"
)

func newRestoreCmd() *cobra.Command {
	var dryRun, forget, all bool
	var hostNames []string
	cmd := &cobra.Command{
		Use:   "restore [NAME...]",
		Short: "Start the sessions again that ran before the machine restarted",
		Long: "Starts the sessions again that ran before the machine or tmux restarted, or only those\n" +
			"named. Each gets its old name and directory. An agent resumes its conversation:\n" +
			"Claude Code with --resume and its session ID, Codex with `codex resume`. Any other\n" +
			"session gets a login shell, into which the command that ran in it is typed again.\n" +
			"Sessions without an agent come first. Only the main window of a session is restored.\n\n" +
			"switchboard remembers the sessions whenever it lists them, and agents keep their entry\n" +
			"current through their hooks. --dry-run shows what would be started; --forget forgets\n" +
			"the sessions instead. --on and --all work as with list.",
		RunE: func(cmd *cobra.Command, names []string) error {
			hosts, err := flagHosts(cmd, hostNames, all)
			if err != nil {
				return err
			}
			defer closeAll(hosts)
			out, errOut := cmd.OutOrStdout(), cmd.ErrOrStderr()
			var size host.Size
			if cols, rows, ok := terminalSize(); ok {
				size = host.Size{Cols: cols, Rows: rows}
			}
			tw := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
			failed := false
			found := false
			done := false // something was started, shown or forgotten
			for _, h := range hosts {
				r, ok := h.(host.Restorer)
				if !ok {
					continue
				}
				prefix := ""
				if h.Name() != "" {
					prefix = h.Name() + ":"
				}
				switch {
				case forget:
					if err := r.Forget(names); err != nil {
						fmt.Fprintf(errOut, "%s%v\n", prefix, err)
						failed = true
					} else {
						done = true
					}
				case dryRun:
					pending, err := r.Restorable()
					if err != nil {
						fmt.Fprintf(errOut, "%s%v\n", prefix, err)
						failed = true
						continue
					}
					var res []restore.Result
					for _, e := range restore.Select(pending, names, &res) {
						found, done = true, true
						p := restore.PlanFor(e)
						fmt.Fprintf(tw, "%s%s\t%s\t%s\t%s\n", prefix, e.Name, p.How, p.Dir, p.Command)
					}
					for _, x := range res {
						fmt.Fprintf(errOut, "%s%s: %s\n", prefix, x.Name, x.Error)
						failed = true
					}
				default:
					res, err := r.Restore(names, size)
					for _, x := range res {
						found = true
						switch {
						case x.Error != "":
							fmt.Fprintf(errOut, "%s%s: %s\n", prefix, x.Name, x.Error)
							failed = true
						default:
							done = true
							fmt.Fprintf(tw, "%s%s\t%s\t%s\n", prefix, x.Session, x.Plan.How, x.Plan.Command)
						}
						if x.Warning != "" {
							fmt.Fprintf(errOut, "warning: %s%s: %s\n", prefix, x.Name, x.Warning)
						}
					}
					if err != nil {
						fmt.Fprintf(errOut, "%s%v\n", prefix, err)
						failed = true
					}
				}
			}
			if err := tw.Flush(); err != nil {
				return err
			}
			if !found && !forget && !failed {
				fmt.Fprintln(out, "Nothing to restore.")
			}
			switch {
			case failed && done:
				return partial("not everything could be done, see above")
			case failed:
				return errors.New("nothing could be done, see above")
			}
			return nil
		},
	}
	cmd.Flags().BoolVarP(&dryRun, "dry-run", "n", false, "show what would be started, start nothing")
	cmd.Flags().BoolVar(&forget, "forget", false, "forget the sessions instead of starting them")
	cmd.Flags().StringSliceVar(&hostNames, "on", nil, "restore on this configured host (repeatable)")
	cmd.Flags().BoolVar(&all, "all", false, "restore on this machine and all configured hosts")
	cmd.MarkFlagsMutuallyExclusive("dry-run", "forget")
	return cmd
}
