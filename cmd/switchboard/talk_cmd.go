package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/jagottsicher/switchboard/internal/state"
	"github.com/jagottsicher/switchboard/internal/talk"
)

const teamLong = `Teams let the agents in the sessions of this machine work together. Members of a team
see each other through the tools of switchboard mcp: their status, their screens and their
history. With --allow talk (the default), they also send each other messages and files, and an
idle member is woken when a message arrives, unless the team has --no-wake.

Members are screen session names without the PID, or patterns such as 'api-*', so a team also
covers sessions started later under those names. Nothing is shared without a team.

Teams guard against mistakes and loops: messages are limited and logged, and
switchboard talk pause stops all of it. They do not isolate agents from each other, which run as
the same user and could pretend to be another session.`

func newTeamCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "team",
		Short: "Manage the teams of agents that see each other and talk",
		Long:  teamLong,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return listTeams(cmd.OutOrStdout())
		},
	}
	cmd.AddCommand(newTeamAddCmd(), newTeamRemoveCmd(), &cobra.Command{
		Use:   "list",
		Short: "Show the teams and their members",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return listTeams(cmd.OutOrStdout())
		},
	})
	return cmd
}

func editTeams(fn func(t *talk.Teams) error) error {
	p, err := talk.TeamsPath()
	if err != nil {
		return err
	}
	t, err := talk.LoadTeams(p)
	if err != nil {
		return err
	}
	if err := fn(t); err != nil {
		return err
	}
	return talk.SaveTeams(p, t)
}

func newTeamAddCmd() *cobra.Command {
	var allow string
	var noWake bool
	cmd := &cobra.Command{
		Use:   "add TEAM SESSION... [--allow see|talk] [--no-wake]",
		Short: "Create a team or add members to it",
		Example: "  switchboard team add shop api-gateway web-shop\n" +
			"  switchboard team add watchers 'api-*' monitor --allow see",
		Args: cobra.MinimumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			name, members := args[0], args[1:]
			if err := talk.ValidTeamName(name); err != nil {
				return err
			}
			if _, err := talk.ParseAccess(allow); err != nil {
				return err
			}
			for _, m := range members {
				if err := talk.ValidMember(m); err != nil {
					return err
				}
			}
			err := editTeams(func(t *talk.Teams) error {
				i := slices.IndexFunc(t.Teams, func(x talk.Team) bool { return x.Name == name })
				if i < 0 {
					t.Teams = append(t.Teams, talk.Team{Name: name, Allow: allow})
					i = len(t.Teams) - 1
				}
				if cmd.Flags().Changed("allow") {
					t.Teams[i].Allow = allow
				}
				if cmd.Flags().Changed("no-wake") {
					wake := !noWake
					t.Teams[i].Wake = &wake
				}
				for _, m := range members {
					if !slices.Contains(t.Teams[i].Members, m) {
						t.Teams[i].Members = append(t.Teams[i].Members, m)
					}
				}
				return nil
			})
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Team %s: %s\n", name, strings.Join(members, ", "))
			fmt.Fprintln(cmd.OutOrStdout(), "The agents use it through switchboard mcp; see switchboard mcp install --help.")
			return nil
		},
	}
	cmd.Flags().StringVar(&allow, "allow", "talk", "see (status, screen, history) or talk (also messages)")
	cmd.Flags().BoolVar(&noWake, "no-wake", false, "do not wake idle members when a message arrives")
	return cmd
}

func newTeamRemoveCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "remove TEAM [SESSION...]",
		Short: "Remove members from a team, or the whole team",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name, members := args[0], args[1:]
			err := editTeams(func(t *talk.Teams) error {
				i := slices.IndexFunc(t.Teams, func(x talk.Team) bool { return x.Name == name })
				if i < 0 {
					return fmt.Errorf("there is no team %q", name)
				}
				if len(members) == 0 {
					t.Teams = slices.Delete(t.Teams, i, i+1)
					return nil
				}
				before := len(t.Teams[i].Members)
				t.Teams[i].Members = slices.DeleteFunc(t.Teams[i].Members, func(m string) bool { return slices.Contains(members, m) })
				if len(t.Teams[i].Members) == before {
					return fmt.Errorf("team %q has none of these members", name)
				}
				return nil
			})
			if err != nil {
				return err
			}
			if len(members) == 0 {
				fmt.Fprintf(cmd.OutOrStdout(), "Removed team %s.\n", name)
			} else {
				fmt.Fprintf(cmd.OutOrStdout(), "Removed %s from team %s.\n", strings.Join(members, ", "), name)
			}
			return nil
		},
	}
}

func listTeams(out io.Writer) error {
	p, err := talk.TeamsPath()
	if err != nil {
		return err
	}
	t, err := talk.LoadTeams(p)
	if err != nil {
		return err
	}
	if store, err := talkStore(); err == nil && store.Paused() {
		fmt.Fprintln(out, "Talking is paused (switchboard talk resume).")
	}
	if len(t.Teams) == 0 {
		fmt.Fprintln(out, "No teams yet. Create one with: switchboard team add TEAM SESSION...")
		return nil
	}
	tw := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "TEAM\tALLOW\tWAKE\tMEMBERS")
	for _, team := range t.Teams {
		wake := "yes"
		if !team.Wakes() || team.Allow != "talk" {
			wake = "no"
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", team.Name, team.Allow, wake, strings.Join(team.Members, ", "))
	}
	return tw.Flush()
}

func talkStore() (*talk.Store, error) {
	dir, err := state.DefaultDir()
	if err != nil {
		return nil, err
	}
	return talk.Open(dir)
}

func loadTeams() (*talk.Teams, error) {
	p, err := talk.TeamsPath()
	if err != nil {
		return nil, err
	}
	return talk.LoadTeams(p)
}

func newTalkCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "talk",
		Short: "Send and read messages between agents, show the log, pause and resume",
		Long: "Messages between the agents of the teams (see switchboard team --help). Agents use\n" +
			"the tools of switchboard mcp; these commands do the same from a shell, for tests and\n" +
			"for scripts. Run inside a screen session, they act as that session; outside of one,\n" +
			"messages come from \"a shell outside any agent session\".",
	}
	cmd.AddCommand(newTalkSendCmd(), newTalkInboxCmd(), newTalkLogCmd(),
		&cobra.Command{
			Use:   "pause",
			Short: "Stop all messages between agents and all waking, until resume",
			Args:  cobra.NoArgs,
			RunE: func(cmd *cobra.Command, _ []string) error {
				s, err := talkStore()
				if err != nil {
					return err
				}
				if err := s.SetPaused(true); err != nil {
					return err
				}
				fmt.Fprintln(cmd.OutOrStdout(), "Talking between agents is paused.")
				return nil
			},
		},
		&cobra.Command{
			Use:   "resume",
			Short: "Allow messages between agents again",
			Args:  cobra.NoArgs,
			RunE: func(cmd *cobra.Command, _ []string) error {
				s, err := talkStore()
				if err != nil {
					return err
				}
				if err := s.SetPaused(false); err != nil {
					return err
				}
				fmt.Fprintln(cmd.OutOrStdout(), "Talking between agents is allowed again.")
				return nil
			},
		})
	return cmd
}

func newTalkSendCmd() *cobra.Command {
	var files []string
	var reply string
	cmd := &cobra.Command{
		Use:     "send SESSION TEXT... [--file FILE]... [--reply ID]",
		Short:   "Send a message to the agent in SESSION",
		Example: "  switchboard talk send web-shop \"The orders API is ready on port 8080.\" --file api.yaml",
		Args:    cobra.MinimumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := talkStore()
			if err != nil {
				return err
			}
			teams, err := loadTeams()
			if err != nil {
				return err
			}
			m, err := s.Send(teams, os.Getenv("STY"), args[0], strings.Join(args[1:], " "),
				talk.SendOptions{ReplyTo: reply, Files: files})
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Sent %s to %s.\n", m.ID, m.To.Session)
			return nil
		},
	}
	cmd.Flags().StringArrayVar(&files, "file", nil, "attach a file (repeatable)")
	cmd.Flags().StringVar(&reply, "reply", "", "answer the message with this ID")
	return cmd
}

func newTalkInboxCmd() *cobra.Command {
	var all, keep bool
	cmd := &cobra.Command{
		Use:   "inbox [--all] [--keep]",
		Short: "Show the messages of this session (run inside its screen session)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			session := os.Getenv("STY")
			if session == "" {
				return errors.New("not running inside screen ($STY is not set)")
			}
			s, err := talkStore()
			if err != nil {
				return err
			}
			msgs, err := s.Messages(session, all, !keep)
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			if len(msgs) == 0 {
				fmt.Fprintln(out, "No new messages.")
				return nil
			}
			for _, m := range msgs {
				fmt.Fprintf(out, "%s  %s from %s\n", m.Time.Local().Format("15:04:05"), m.ID, m.From.Describe())
				fmt.Fprintln(out, indent(m.Text))
				for _, f := range m.Files {
					fmt.Fprintf(out, "    file: %s\n", f)
				}
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&all, "all", false, "also show messages that were read")
	cmd.Flags().BoolVar(&keep, "keep", false, "leave new messages unread")
	return cmd
}

func indent(s string) string {
	return "    " + strings.ReplaceAll(s, "\n", "\n    ")
}

func newTalkLogCmd() *cobra.Command {
	var n int
	var session string
	cmd := &cobra.Command{
		Use:   "log [-n 50] [--session SESSION]",
		Short: "Show the messages, refusals, wakes and pauses of all agents",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := talkStore()
			if err != nil {
				return err
			}
			entries, err := s.Log(n, session)
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			if len(entries) == 0 {
				fmt.Fprintln(out, "Nothing recorded yet.")
				return nil
			}
			tw := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
			for _, e := range entries {
				fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\n", e.Time.Local().Format("2006-01-02 15:04:05"), e.Event,
					dash(e.From.Name), dash(e.To.Name), oneLine(e.Detail))
			}
			return tw.Flush()
		},
	}
	cmd.Flags().IntVarP(&n, "lines", "n", 50, "number of entries")
	cmd.Flags().StringVar(&session, "session", "", "only what this session sent or received (screen ID)")
	return cmd
}
