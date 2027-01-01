package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/jagottsicher/switchboard/internal/herdr"
	"github.com/jagottsicher/switchboard/internal/host"
	"github.com/jagottsicher/switchboard/internal/paneview"
	"github.com/jagottsicher/switchboard/internal/tmux"
)

func newRestartCmd() *cobra.Command {
	var dryRun, all, yes, force bool
	var hostNames []string
	cmd := &cobra.Command{
		Use:   "restart [SESSION...]",
		Short: "Restart agents in their sessions, each in its conversation",
		Long: "Ends agents and starts them again in the same session or pane, for example after an\n" +
			"update of the agent or of switchboard. Each agent gets the arguments, the environment\n" +
			"variables, the proxy and the directory it had, and continues the conversation it is in,\n" +
			"also if it was started by hand. Teams, messages and the name of the session stay.\n\n" +
			"Name the sessions as [HOST:]SESSION, or take every agent of this machine with --all, or\n" +
			"of a configured host with --on. switchboard shows what it will do and asks first.\n\n" +
			"Agents that work, wait for an answer, run something in the background or have unsent\n" +
			"text in their input line are left alone; --force restarts them too. An agent whose\n" +
			"conversation could not be continued is always left alone, and so is the one switchboard\n" +
			"is called from. Agents are restarted one after the other; after a failure, the rest is\n" +
			"left as it is.",
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 && !all && len(hostNames) == 0 {
				return errors.New("name the sessions, or use --all for every agent of this machine")
			}
			if len(args) > 0 && (all || len(hostNames) > 0) {
				return errors.New("name the sessions, or use --all or --on, not both")
			}
			type job struct {
				host   host.Host
				prefix string
				plan   host.Restart
			}
			var jobs []job
			add := func(h host.Host, ids []string) error {
				r, ok := h.(host.Restarter)
				if !ok {
					return errors.New("restarting agents is not available here")
				}
				plans, err := r.RestartPlan(ids)
				if err != nil {
					return err
				}
				prefix := ""
				if h.Name() != "" {
					prefix = h.Name() + ":"
				}
				for _, p := range plans {
					if !slices.ContainsFunc(jobs, func(j job) bool { return j.prefix == prefix && j.plan.Session == p.Session }) {
						jobs = append(jobs, job{h, prefix, p})
					}
				}
				return nil
			}
			var hosts []host.Host
			defer func() { closeAll(hosts) }()
			if len(args) > 0 {
				for _, a := range args {
					h, s, _, err := target(cmd, a, 0)
					if err != nil {
						return err
					}
					hosts = append(hosts, h)
					if err := add(h, []string{s.ID}); err != nil {
						return err
					}
				}
			} else {
				var err error
				if hosts, err = flagHosts(cmd, hostNames, false); err != nil {
					return err
				}
				if all && len(hostNames) > 0 {
					hosts = append([]host.Host{host.NewLocal()}, hosts...)
				}
				for _, h := range hosts {
					if err := add(h, nil); err != nil {
						return err
					}
				}
			}

			out := cmd.OutOrStdout()
			tw := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
			var todo []job
			skipped, forcible := 0, 0
			for _, j := range jobs {
				if j.plan.Skip != "" && (!force || !j.plan.Forcible) {
					skipped++
					if j.plan.Forcible {
						forcible++
					}
					fmt.Fprintf(tw, "%s%s\tleft alone\t%s\n", j.prefix, j.plan.Name, j.plan.Skip)
					continue
				}
				todo = append(todo, j)
				note := ""
				if j.plan.Skip != "" {
					note = " (although " + j.plan.Skip + ")"
				}
				fmt.Fprintf(tw, "%s%s\trestart%s\t%s\n", j.prefix, j.plan.Name, note, j.plan.Command)
			}
			tw.Flush()
			if forcible > 0 {
				fmt.Fprintln(out, "\nWait until they are done, or restart them too with --force.")
			}
			if len(todo) == 0 {
				if len(jobs) == 0 {
					fmt.Fprintln(out, "No agent runs here.")
					return nil
				}
				if dryRun {
					return nil
				}
				return errors.New("nothing was restarted, see above")
			}
			if dryRun {
				return nil
			}
			if !yes {
				if !isTerminal(os.Stdin) {
					return errors.New("nothing was restarted: without a terminal to ask on, pass --yes")
				}
				fmt.Fprintf(out, "\nRestart %s? [y/N] ", plural(len(todo), "agent", "agents"))
				answer, _ := bufio.NewReader(cmd.InOrStdin()).ReadString('\n')
				if a := strings.ToLower(strings.TrimSpace(answer)); a != "y" && a != "yes" {
					fmt.Fprintln(out, "Nothing was restarted.")
					return nil
				}
			}
			var problems []string
			for k, j := range todo {
				name := j.prefix + j.plan.Name
				res, err := j.host.(host.Restarter).Restart(j.plan.Session, force)
				if err == nil && res.Error != "" {
					err = errors.New(res.Error)
				}
				switch {
				case err != nil:
					if left := len(todo) - k - 1; left > 0 {
						return fmt.Errorf("%s: %w; %s after it left as they were", name, err, plural(left, "agent", "agents"))
					}
					return fmt.Errorf("%s: %w", name, err)
				case !res.Restarted:
					problems = append(problems, name)
					fmt.Fprintf(out, "%s left alone: %s\n", name, res.Skip)
				case res.Warning != "":
					fmt.Fprintf(out, "%s restarted; %s\n", name, res.Warning)
				default:
					fmt.Fprintf(out, "%s restarted\n", name)
				}
			}
			if len(problems) > 0 {
				return fmt.Errorf("not restarted: %s", strings.Join(problems, ", "))
			}
			return nil
		},
	}
	cmd.Flags().BoolVarP(&dryRun, "dry-run", "n", false, "show what would be done, restart nothing")
	cmd.Flags().BoolVar(&all, "all", false, "restart every agent of this machine")
	cmd.Flags().StringSliceVar(&hostNames, "on", nil, "restart every agent of this configured host (repeatable)")
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "do not ask")
	cmd.Flags().BoolVar(&force, "force", false, "also agents that work, wait or have unsent text")
	return cmd
}

// newRelaunchCmd is the command that restart runs in the shell of a session.
func newRelaunchCmd() *cobra.Command {
	return &cobra.Command{
		Use:           "relaunch FILE",
		Short:         "Start an agent again as a file of switchboard restart says",
		Hidden:        true,
		SilenceErrors: true,
		SilenceUsage:  true,
		Annotations:   byMachine,
		Args:          cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			err := host.RunRelaunch(args[0])
			fmt.Fprintln(cmd.ErrOrStderr(), "[switchboard]", err)
			return exitWith(127)
		},
	}
}

// newPaneViewCmd is the command that shows an agent in tmux or herdr-core to a guest who attaches.
func newPaneViewCmd() *cobra.Command {
	return &cobra.Command{
		Use:           "pane-view SOCKET PANE PID NAME",
		Short:         "Show one pane of tmux or terminal of herdr-core and type into it (used for guests)",
		Hidden:        true,
		SilenceErrors: true,
		SilenceUsage:  true,
		Annotations:   byMachine,
		Args:          cobra.ExactArgs(4),
		RunE: func(cmd *cobra.Command, args []string) error {
			pid, err := strconv.Atoi(args[2])
			if err != nil {
				return err
			}
			src := herdr.Viewed(args[0], args[1], pid)
			if strings.HasPrefix(args[1], "%") {
				src = tmux.Viewed(args[0], args[1], pid)
			}
			if err := paneview.View(src, args[3], os.Stdin); err != nil && !errors.Is(err, paneview.ErrDetached) {
				fmt.Fprintln(cmd.ErrOrStderr(), "[switchboard]", err)
				return exitWith(1)
			}
			return nil
		},
	}
}
