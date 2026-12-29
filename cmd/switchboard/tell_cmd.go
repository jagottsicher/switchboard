package main

import (
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/jagottsicher/switchboard/internal/config"
	"github.com/jagottsicher/switchboard/internal/talk"
)

func newTellCmd() *cobra.Command {
	var files []string
	var reply, team string
	cmd := &cobra.Command{
		Use:   "tell {SESSION TEXT... | --team TEAM TEXT} [--file FILE]... [--reply ID]",
		Short: "Send a message to the agent in a session, or to a whole team",
		Long: "Sends a message to the inbox of the agent in SESSION, which reads it with its tools;\n" +
			"nothing is typed into the session (switchboard type does that). An idle agent is woken\n" +
			"if its team allows it. SESSION may be HOST:SESSION for an agent on another host.\n\n" +
			"With --team, every running member of the team gets the message, except the sender. TEXT\n" +
			"is a single argument then, so quote it. The team must allow its members to talk.\n\n" +
			"Run inside a screen session, the message comes from that session, which must share a\n" +
			"team with the receiver; outside of one, it comes from \"a shell outside any agent\n" +
			"session\" and may go to any session. If only some members of a team can be reached, the\n" +
			"exit status is 4.",
		Example: "  switchboard tell web-shop \"The orders API is ready on port 8080.\" --file api.yaml\n" +
			"  switchboard tell --team shop \"The staging database is down until noon.\"",
		Args: func(cmd *cobra.Command, args []string) error {
			if !cmd.Flags().Changed("team") {
				return cobra.MinimumNArgs(2)(cmd, args)
			}
			if len(args) != 1 {
				return fmt.Errorf("--team takes the text as one argument and no session, received %d arguments; quote the text", len(args))
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			if cmd.Flags().Changed("team") {
				if _, err := namesOf("team", []string{team}); err != nil {
					return err
				}
			}
			s, err := talkStore()
			if err != nil {
				return err
			}
			noteSessions()
			teams, err := loadTeams()
			if err != nil {
				return err
			}
			if cmd.Flags().Changed("team") {
				return tellTeam(cmd, s, teams, team, args[0], files)
			}
			m, err := s.Send(teams, ownSession(), args[0], strings.Join(args[1:], " "),
				talk.SendOptions{ReplyTo: reply, Files: files})
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Sent %s to %s.\n", m.ID, m.To.Session)
			return nil
		},
	}
	cmd.Flags().StringVar(&team, "team", "", "send to all running members of this team")
	cmd.Flags().StringArrayVar(&files, "file", nil, "attach a file (repeatable)")
	cmd.Flags().StringVar(&reply, "reply", "", "answer the message with this ID")
	cmd.MarkFlagsMutuallyExclusive("team", "reply")
	return cmd
}

// tellTeam sends text to every running member of the team name except the sender, one message
// each, so that the limits, the pause and the log apply to every one of them.
func tellTeam(cmd *cobra.Command, s *talk.Store, teams *talk.Teams, name, text string, files []string) error {
	// Members may name this machine like any other host of the relay.
	if d, _ := s.Directory(); d.Self != "" {
		teams.Self = d.Self
	} else {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		teams.Self = relayName(cfg)
	}
	from := ownSession()
	to, unknown, err := s.TeamReceivers(teams, name, from)
	if err != nil {
		return err
	}
	sent := 0
	var failed []error
	for _, addr := range to {
		m, err := s.Send(teams, from, addr, text, talk.SendOptions{Files: files})
		if err != nil {
			failed = append(failed, fmt.Errorf("%s: %w", addr, err))
			continue
		}
		sent++
		fmt.Fprintf(cmd.OutOrStdout(), "Sent %s to %s.\n", m.ID, m.To.Addr())
	}
	for _, m := range unknown {
		failed = append(failed, fmt.Errorf("%s: %w", m, talk.ErrNoRelay))
	}
	if len(failed) == 0 {
		return nil
	}
	for _, err := range failed {
		fmt.Fprintln(cmd.ErrOrStderr(), "Not sent to", err)
	}
	if sent == 0 {
		return errors.New("the message was sent to nobody, see above")
	}
	return partial(fmt.Sprintf("the message did not reach the whole team %s, see above", name))
}
