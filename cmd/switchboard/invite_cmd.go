package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/jagottsicher/switchboard/internal/config"
	"github.com/jagottsicher/switchboard/internal/restore"
	"github.com/jagottsicher/switchboard/internal/safetext"
	"github.com/jagottsicher/switchboard/internal/talk"
)

func newTeamInviteCmd() *cobra.Command {
	var to string
	cmd := &cobra.Command{
		Use:   "invite HOST:SESSION... --to TEAM",
		Short: "Invite an agent on another host into a team",
		Long: "Invites agents of other hosts, whose users decide: they read what the team may do and its\n" +
			"instructions, and accept or decline. Until then, the invitation gives no rights. When the\n" +
			"instructions change, or the team may do more, the user there is asked again, and what they\n" +
			"accepted before applies until then.\n\n" +
			"Invite from the machine of the relay, which decides about teams between hosts. The relay\n" +
			"carries the invitation: the overview while it is open, or switchboard talk relay. Switchboard\n" +
			"team list shows the answer, switchboard team remove withdraws an invitation or ends the\n" +
			"membership. An unanswered invitation expires after 14 days.",
		Example: "  switchboard team invite bob:api --to shop",
		Args:    cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			for _, a := range args {
				host, _ := talk.SplitAddr(a)
				if _, ok := cfg.Host(host); host != "" && !ok {
					return fmt.Errorf("%w; invite from the machine whose relay reaches that host", unknownHost(host))
				}
			}
			out := cmd.OutOrStdout()
			for _, a := range args {
				i, err := talk.Invite(to, a)
				if err != nil {
					return err
				}
				fmt.Fprintf(out, "Invited %s:%s to team %s.\n", i.Host, i.Session, to)
			}
			if text, err := talk.LoadInstructions(to); err == nil && text == "" {
				fmt.Fprintf(out, "The team has no instructions yet. If you add some, the users are asked again: switchboard team instructions edit %s\n", to)
			}
			fmt.Fprintln(out, "The relay delivers it: the overview while it is open, or switchboard talk relay.")
			return nil
		},
	}
	cmd.Flags().StringVar(&to, "to", "", "the team to invite them to (required)")
	cmd.MarkFlagRequired("to")
	return cmd
}

// onlyUser refuses what only the user may decide to agents, and to anything without a terminal. An
// agent that is set on it can get around this, as it can do whatever its user can; it keeps one
// from accepting an invitation because a message asks it to.
var onlyUser = func() error {
	if !isTerminal(os.Stdin) || !isTerminal(os.Stdout) {
		return errors.New("only you decide about invitations: run this in a terminal")
	}
	if restore.BelowAgent(os.Getpid()) {
		return errors.New("only the user decides about invitations, not an agent; run this in a terminal of your own")
	}
	return nil
}

func newTeamInvitationsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "invitations",
		Short: "Show the invitations that other hosts sent to agents of this machine",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			list, err := talk.ReceivedInvitations()
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			if len(list) == 0 {
				fmt.Fprintln(out, "No invitations.")
				return nil
			}
			open := 0
			for _, r := range list {
				what := map[string]string{talk.InviteOpen: "invited, not answered yet", talk.InviteAccepted: "member",
					talk.InviteDeclined: "declined", talk.InviteLeft: "left"}[r.State]
				if r.Open() {
					open++
					if r.State == talk.InviteAccepted {
						what = "member; the terms changed, not answered yet"
					}
				}
				fmt.Fprintf(out, "%s  %s  %s\n", safetext.Line(r.Name()), safetext.Line(r.Session), what)
			}
			if open > 0 {
				fmt.Fprintln(out, "\nRead and answer them with: switchboard team review")
			}
			return nil
		},
	}
}

// showInvitation prints everything the user agrees to.
func showInvitation(out io.Writer, r talk.Received) {
	o := r.Offer
	line := safetext.Line
	renewed := r.State == talk.InviteAccepted
	if renewed {
		fmt.Fprintf(out, "\nThe terms of the team %q on the host %q changed for your agent %s.\n", line(o.Team), line(r.Host), line(r.Session))
		fmt.Fprintln(out, "What you accepted before applies until you accept the new terms.")
	} else {
		fmt.Fprintf(out, "\nYour agent %s is invited to the team %q on the host %q.\n", line(r.Session), line(o.Team), line(r.Host))
	}
	if !talk.SessionByName(r.Session) {
		fmt.Fprintln(out, "No session of this name runs here at the moment.")
	}
	fmt.Fprintln(out, "(The host gives itself this name. If you do not know who sends this, decline.)")
	members := make([]string, len(o.Members))
	for i, m := range o.Members {
		members[i] = line(m)
	}
	fmt.Fprintf(out, "Members now: %s. The other side can add more at any time.\n", dash(strings.Join(members, ", ")))
	fmt.Fprintln(out, "\nRights of the team:")
	fmt.Fprintln(out, "- Its members see the status, the current message and the directory of your agent, but not its screen.")
	if o.Terms.Allow == "talk" {
		fmt.Fprintln(out, "- They send it messages and files, and your agent can send them some.")
		if o.Terms.Wake {
			fmt.Fprintln(out, "- A message wakes your agent when it is idle, which uses your quota.")
		} else {
			fmt.Fprintln(out, "- Messages do not wake your agent.")
		}
	} else {
		fmt.Fprintln(out, "- They cannot send it messages.")
	}
	fmt.Fprintln(out, "\nDuties of your agent, the instructions of the team:")
	if o.Terms.Briefing == "" {
		fmt.Fprintln(out, "  There are none yet. If some follow, you are asked again before your agent gets them.")
	} else {
		for _, l := range strings.Split(safetext.Text(o.Terms.Briefing), "\n") {
			fmt.Fprintln(out, "  | "+l)
		}
		fmt.Fprintln(out, "  (End of the instructions. Your agent gets them as those of the other user; yours come first.)")
	}
}

func newTeamReviewCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "review",
		Short: "Read the open invitations of other hosts, and accept or decline them",
		Long: "Shows each invitation to an agent of this machine that waits for an answer: who invites, what\n" +
			"the team may do, and its instructions. You accept, decline, or leave it for later. The same\n" +
			"goes for a team your agent is in whose terms changed. Only you can answer, not an agent.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := onlyUser(); err != nil {
				return err
			}
			out, in := cmd.OutOrStdout(), bufio.NewReader(cmd.InOrStdin())
			later := map[string]bool{}
			for shown := 0; ; shown++ {
				list, err := talk.ReceivedInvitations()
				if err != nil {
					return err
				}
				k := slices.IndexFunc(list, func(r talk.Received) bool { return r.Open() && !later[r.Host+r.Offer.ID] })
				if k < 0 {
					if shown == 0 {
						fmt.Fprintln(out, "No invitation waits for an answer.")
					}
					return nil
				}
				r := list[k]
				showInvitation(out, r)
				keep := "decline"
				if r.State == talk.InviteAccepted {
					keep = "leave the team"
				}
				fmt.Fprintf(out, "\nType accept, or %s, or press Enter to decide later: ", keep)
				answer, err := in.ReadString('\n')
				if err != nil {
					fmt.Fprintln(out)
					return nil
				}
				decision := ""
				switch strings.ToLower(strings.TrimSpace(answer)) {
				case "accept":
					decision = talk.InviteAccepted
				case "decline":
					decision = talk.InviteDeclined
				case "leave", "leave the team":
					decision = talk.InviteLeft
				default:
					later[r.Host+r.Offer.ID] = true
					fmt.Fprintln(out, "Nothing decided.")
					continue
				}
				if r.State == talk.InviteAccepted && decision == talk.InviteDeclined {
					decision = talk.InviteLeft
				}
				err = talk.Decide(r.Host, r.Offer.ID, decision, r.Offer.Terms.Hash())
				if errors.Is(err, talk.ErrTermsChanged) {
					fmt.Fprintln(out, "The invitation changed while you were reading it. Here is the new one:")
					continue
				}
				if err != nil {
					return err
				}
				switch decision {
				case talk.InviteAccepted:
					fmt.Fprintf(out, "Accepted. %s joins %s as soon as the relay there asks; leave with: switchboard team leave %s\n",
						safetext.Line(r.Session), safetext.Line(r.Name()), safetext.Line(r.Name()))
				case talk.InviteDeclined:
					fmt.Fprintln(out, "Declined.")
				default:
					fmt.Fprintf(out, "%s left %s.\n", safetext.Line(r.Session), safetext.Line(r.Name()))
				}
			}
		},
	}
}

func newTeamLeaveCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "leave HOST:TEAM [SESSION]",
		Short: "Leave a team of another host",
		Long: "Takes your agent out of a team of another host it was invited to. That works at once, also\n" +
			"while the other host cannot be reached. With several of your agents in the team, name the one\n" +
			"that leaves.",
		Args: cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			list, err := talk.ReceivedInvitations()
			if err != nil {
				return err
			}
			list = slices.DeleteFunc(list, func(r talk.Received) bool {
				return r.State != talk.InviteAccepted || r.Name() != args[0] || (len(args) > 1 && r.Session != args[1])
			})
			switch len(list) {
			case 0:
				return fmt.Errorf("no agent of this machine is in a team %s; see switchboard team invitations", args[0])
			case 1:
			default:
				return fmt.Errorf("several agents of this machine are in %s; name the one that leaves", args[0])
			}
			r := list[0]
			if err := talk.Decide(r.Host, r.Offer.ID, talk.InviteLeft, ""); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s left %s.\n", r.Session, r.Name())
			return nil
		},
	}
}

// refuseUnasked refuses members on hosts that only serve the relay: they belong to somebody else,
// who is to be asked.
func refuseUnasked(members []string, team string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	for _, m := range members {
		host, session := talk.SplitAddr(m)
		if h, ok := cfg.Host(host); host != "" && ok && h.RelayOnly {
			return fmt.Errorf("the host %s only serves the relay, so its user decides: switchboard team invite %s:%s --to %s",
				host, host, session, team)
		}
	}
	return nil
}

// printInvitations lists the invitations of this machine that are no memberships.
func printInvitations(out io.Writer) {
	list, err := talk.Invitations("")
	if err != nil {
		fmt.Fprintln(out, "Invitations: "+err.Error())
		return
	}
	first := true
	for _, i := range list {
		what := map[string]string{talk.InviteOpen: "invited " + i.Sent.Local().Format("2006-01-02") + ", no answer yet",
			talk.InviteDeclined: "declined", talk.InviteLeft: "left the team",
			talk.InviteRefused: "the relay may not reach this session there"}[i.State]
		if what == "" {
			continue
		}
		if first {
			fmt.Fprintln(out, "\nInvitations:")
			first = false
		}
		fmt.Fprintf(out, "%s:%s to %s: %s\n", i.Host, safetext.Line(i.Session), i.Team, what)
	}
}
