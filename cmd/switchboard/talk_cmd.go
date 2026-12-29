package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"slices"
	"strings"
	"syscall"
	"text/tabwriter"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/spf13/cobra"

	"github.com/jagottsicher/switchboard/internal/conffile"
	"github.com/jagottsicher/switchboard/internal/config"
	"github.com/jagottsicher/switchboard/internal/host"
	"github.com/jagottsicher/switchboard/internal/relay"
	"github.com/jagottsicher/switchboard/internal/state"
	"github.com/jagottsicher/switchboard/internal/talk"
	"github.com/jagottsicher/switchboard/internal/teamcolor"
)

const teamLong = `Teams let the agents in the sessions of this machine work together. Members of a team
see each other through the tools of switchboard mcp: their status, their screens and their
history. With --allow talk (the default), they also send each other messages and files, and an
idle member is woken when a message arrives, unless the team has --no-wake.

Members are screen session names without the PID, or patterns such as 'api-*', so a team also
covers sessions started later under those names. Nothing is shared without a team.

A new team that may talk starts with default instructions on how its members work together; see
switchboard team instructions --help.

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
	cmd.AddCommand(newTeamCreateCmd(), newTeamAddCmd(), newTeamRemoveCmd(), newTeamRenameCmd(), newTeamDeleteCmd(),
		newTeamInstructionsCmd(), &cobra.Command{
			Use:   "list",
			Short: "Show the teams and their members",
			Args:  cobra.NoArgs,
			RunE: func(cmd *cobra.Command, _ []string) error {
				return listTeams(cmd.OutOrStdout())
			},
		})
	return cmd
}

// editTeams loads teams.toml, lets fn change it, and saves it, under the lock of the file.
func editTeams(fn func(t *talk.Teams) error) error {
	p, err := talk.TeamsPath()
	if err != nil {
		return err
	}
	// Before the change, so that members renamed since are found under their new names, and those
	// running now are known when they are renamed later.
	noteSessions()
	return conffile.Edit(p, func() error {
		t, err := talk.LoadTeams(p)
		if err != nil {
			return err
		}
		if err := fn(t); err != nil {
			return err
		}
		return talk.SaveTeams(p, t)
	})
}

// noteSessions lets the teams follow the sessions that were renamed. Without screen, there are none.
func noteSessions() { _, _ = talk.ListSessions() }

// teamIndex returns the index of the team name in t, or -1.
func teamIndex(t *talk.Teams, name string) int {
	return slices.IndexFunc(t.Teams, func(x talk.Team) bool { return x.Name == name })
}

// addMembers adds the members that team does not have yet.
func addMembers(team *talk.Team, members []string) {
	for _, m := range members {
		if !slices.Contains(team.Members, m) {
			team.Members = append(team.Members, m)
		}
	}
}

func validMembers(members []string) error {
	for _, m := range members {
		if err := talk.ValidMember(m); err != nil {
			return err
		}
	}
	return nil
}

func newTeamCreateCmd() *cobra.Command {
	var allow string
	var noWake bool
	cmd := &cobra.Command{
		Use:   "create TEAM SESSION... [--allow see|talk] [--no-wake]",
		Short: "Create a team with its first members",
		Long: "Creates a team. It fails if the team exists; switchboard team add adds members to one.\n" +
			"A team that may talk starts with default instructions on how its members work together.",
		Example: "  switchboard team create shop api-gateway web-shop\n" +
			"  switchboard team create watchers 'api-*' monitor --allow see",
		Args: cobra.MinimumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			name, members := args[0], args[1:]
			if err := talk.ValidTeamName(name); err != nil {
				return err
			}
			if _, err := talk.ParseAccess(allow); err != nil {
				return err
			}
			if err := validMembers(members); err != nil {
				return err
			}
			err := editTeams(func(t *talk.Teams) error {
				if teamIndex(t, name) >= 0 {
					return fmt.Errorf("there is already a team %q; add members with: switchboard team add SESSION... --to %s", name, name)
				}
				team := talk.Team{Name: name, Allow: allow}
				if cmd.Flags().Changed("no-wake") {
					wake := !noWake
					team.Wake = &wake
				}
				addMembers(&team, members)
				t.Teams = append(t.Teams, team)
				return nil
			})
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "Created team %s: %s\n", name, strings.Join(members, ", "))
			fmt.Fprintln(out, "The agents use it through switchboard mcp; see switchboard mcp install --help.")
			// The default instructions are about messages, so a team that only sees gets none.
			if allow != "talk" {
				return nil
			}
			return addDefaultInstructions(out, name)
		},
	}
	cmd.Flags().StringVar(&allow, "allow", "talk", "see (status, screen, history) or talk (also messages)")
	cmd.Flags().BoolVar(&noWake, "no-wake", false, "do not wake idle members when a message arrives")
	return cmd
}

func newTeamAddCmd() *cobra.Command {
	var to, allow string
	var noWake bool
	cmd := &cobra.Command{
		Use:   "add SESSION... --to TEAM [--allow see|talk] [--no-wake]",
		Short: "Add members to a team",
		Long: "Adds members to a team that exists; switchboard team create makes a new one. --allow and\n" +
			"--no-wake change the settings of the whole team, which stay as they are without them. To\n" +
			"change only the settings, name a session that is a member already.",
		Example: "  switchboard team add billing 'web-*' --to shop\n" +
			"  switchboard team add api-gateway --to shop --allow see",
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, members []string) error {
			if _, err := namesOf("to", []string{to}); err != nil {
				return err
			}
			if cmd.Flags().Changed("allow") {
				if _, err := talk.ParseAccess(allow); err != nil {
					return err
				}
			}
			if err := validMembers(members); err != nil {
				return err
			}
			err := editTeams(func(t *talk.Teams) error {
				i := teamIndex(t, to)
				if i < 0 {
					return fmt.Errorf("there is no team %q; switchboard team create makes a new one", to)
				}
				if cmd.Flags().Changed("allow") {
					t.Teams[i].Allow = allow
				}
				if cmd.Flags().Changed("no-wake") {
					wake := !noWake
					t.Teams[i].Wake = &wake
				}
				addMembers(&t.Teams[i], members)
				return nil
			})
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Added %s to team %s.\n", strings.Join(members, ", "), to)
			return nil
		},
	}
	cmd.Flags().StringVar(&to, "to", "", "the team to add them to (required)")
	cmd.Flags().StringVar(&allow, "allow", "", "change what the team may do: see (status, screen, history) or talk (also messages)")
	cmd.Flags().BoolVar(&noWake, "no-wake", false, "no longer wake idle members of the team when a message arrives")
	cmd.MarkFlagRequired("to")
	return cmd
}

// newTeamRenameCmd renames a team.
func newTeamRenameCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "rename TEAM NEW-NAME",
		Short:   "Rename a team, keeping its members, settings and instructions",
		Long:    "Renames a team. Its members, settings, instructions and color stay the same.",
		Example: "  switchboard team rename shop store",
		Args:    cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			instructed, err := talk.RenameTeam(args[0], args[1])
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "Renamed team %s to %s.\n", args[0], args[1])
			if instructed {
				fmt.Fprintln(out, "Its instructions moved along; running agents get them under the new name with their next prompt.")
			}
			return nil
		},
	}
}

func newTeamRemoveCmd() *cobra.Command {
	var from string
	cmd := &cobra.Command{
		Use:   "remove SESSION... --from TEAM",
		Short: "Remove members from a team",
		Long: "Removes members from a team, written exactly as switchboard team list shows them. The team\n" +
			"stays, even without members; switchboard team delete removes it.",
		Example: "  switchboard team remove web-shop --from shop",
		Args:    cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, members []string) error {
			if _, err := namesOf("from", []string{from}); err != nil {
				return err
			}
			err := editTeams(func(t *talk.Teams) error {
				i := teamIndex(t, from)
				if i < 0 {
					return fmt.Errorf("there is no team %q", from)
				}
				before := len(t.Teams[i].Members)
				t.Teams[i].Members = slices.DeleteFunc(t.Teams[i].Members, func(m string) bool { return slices.Contains(members, m) })
				if len(t.Teams[i].Members) == before {
					return fmt.Errorf("team %q has none of these members", from)
				}
				return nil
			})
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Removed %s from team %s.\n", strings.Join(members, ", "), from)
			return nil
		},
	}
	cmd.Flags().StringVar(&from, "from", "", "the team to remove them from (required)")
	cmd.MarkFlagRequired("from")
	return cmd
}

func newTeamDeleteCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "delete TEAM",
		Short:   "Delete a team and its instructions",
		Long:    "Deletes a team and its instructions. The sessions of its members keep running.",
		Example: "  switchboard team delete shop",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			err := editTeams(func(t *talk.Teams) error {
				i := teamIndex(t, name)
				if i < 0 {
					return fmt.Errorf("there is no team %q", name)
				}
				t.Teams = slices.Delete(t.Teams, i, i+1)
				return nil
			})
			if err != nil {
				return err
			}
			if err := removeInstructions(name); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Deleted team %s.\n", name)
			return nil
		},
	}
}

// padRight fills s with spaces up to width display columns. Unlike text/tabwriter, which counts
// raw bytes, it is safe for a cell listTeams has already colored: ansi.StringWidth looks past the
// escape codes to the text itself.
func padRight(s string, width int) string {
	if w := ansi.StringWidth(s); w < width {
		return s + strings.Repeat(" ", width-w)
	}
	return s
}

func listTeams(out io.Writer) error {
	noteSessions()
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
		fmt.Fprintln(out, "No teams yet. Create one with: switchboard team create TEAM SESSION...")
		return nil
	}
	// Columns are padded by hand, not with text/tabwriter: its width count is in raw bytes, which
	// the escape codes of a colored TEAM cell would throw off, and then every column after it.
	const allowWidth, wakeWidth = 5, 4 // len("ALLOW"), len("WAKE"); both wider than their values
	nameWidth := len("TEAM")
	for _, team := range t.Teams {
		nameWidth = max(nameWidth, ansi.StringWidth(team.Name))
	}
	colors := teamcolor.Colors(t)
	fmt.Fprintf(out, "%s  %s  %s  MEMBERS\n", padRight("TEAM", nameWidth), padRight("ALLOW", allowWidth),
		padRight("WAKE", wakeWidth))
	for _, team := range t.Teams {
		wake := "yes"
		if !team.Wakes() || team.Allow != "talk" {
			wake = "no"
		}
		name := teamcolor.Badge(colors[team.Name], padRight(team.Name, nameWidth))
		fmt.Fprintf(out, "%s  %s  %s  %s\n", name, padRight(team.Allow, allowWidth), padRight(wake, wakeWidth),
			strings.Join(team.Members, ", "))
	}
	return nil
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
		Short: "Read the messages between agents, show the log, pause and resume",
		Long: "Messages between the agents of the teams (see switchboard team --help). Agents use\n" +
			"the tools of switchboard mcp; these commands do the same from a shell, for tests and\n" +
			"for scripts, and switchboard tell sends a message. inbox acts as the screen session\n" +
			"it runs in.",
	}
	cmd.AddCommand(newTalkInboxCmd(), newTalkLogCmd(), newTalkRelayCmd(), newTalkRelayKeyCmd(),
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

func newTalkInboxCmd() *cobra.Command {
	var all, keep bool
	cmd := &cobra.Command{
		Use:   "inbox [--all] [--keep]",
		Short: "Show the messages of this session (run inside its screen session)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			session := ownSession()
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
					dash(e.From.Label()), dash(e.To.Label()), oneLine(e.Detail))
			}
			return tw.Flush()
		},
	}
	cmd.Flags().IntVarP(&n, "lines", "n", 50, "number of entries")
	cmd.Flags().StringVar(&session, "session", "", "only what this session sent or received (screen ID)")
	return cmd
}

// relayName returns the name of this machine among the hosts of the relay.
func relayName(cfg config.Config) string { return relay.Name(cfg.Talk.Name) }

// newRelay builds the relay of this machine from the configuration.
func newRelay(cfg config.Config, hosts []host.Host) (*relay.Relay, *talk.Store, error) {
	store, err := talkStore()
	if err != nil {
		return nil, nil, err
	}
	var named []relay.NamedHost
	for _, h := range hosts {
		named = append(named, relay.NamedHost{Name: h.Name(), Host: h})
	}
	r := relay.New(relayName(cfg), relay.Local{Machine: host.NewLocal(), Store: store}, named, loadTeams)
	return r, store, nil
}

func newTalkRelayCmd() *cobra.Command {
	var interval time.Duration
	var once bool
	cmd := &cobra.Command{
		Use:   "relay [--interval 3s] [--once]",
		Short: "Carry messages between the agents of different hosts (run where all hosts are reachable)",
		Long: "Relays messages between the agents of this machine and of the hosts in the configuration,\n" +
			"until it is stopped. It fetches the outbox of every host, checks the teams of this machine,\n" +
			"delivers each message into the receiver's mailbox, and tells every host which agents of other\n" +
			"hosts its agents may see and talk to. The overview does the same while it runs; this command\n" +
			"keeps it going without the overview, for instance as a service. Teams across hosts name\n" +
			"sessions of other hosts as HOST:SESSION, with the host names of the configuration; this\n" +
			"machine is named by [talk] name, or its host name.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if interval < time.Second && !once {
				// Shorter rounds would only keep the hosts busy, and 0 would never pause.
				return fmt.Errorf("--interval %s: it must be at least 1s", interval)
			}
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			hosts := append(host.FromConfig(cfg), host.RelayOnlyFromConfig(cfg)...)
			defer closeAll(hosts)
			r, store, err := newRelay(cfg, hosts)
			if err != nil {
				return err
			}
			unlock, ok := store.TryRelayLock()
			if !ok {
				return errors.New("another relay runs on this machine already (the overview or switchboard talk relay)")
			}
			defer unlock()
			logger := log.New(cmd.ErrOrStderr(), "", log.LstdFlags)
			r.Log = logger.Printf
			ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			names := []string{}
			for _, h := range r.Hosts {
				names = append(names, h.Name)
			}
			logger.Printf("relaying between %s", strings.Join(names, ", "))
			for {
				st, err := r.Cycle()
				switch {
				case err != nil:
					logger.Printf("relay: %v", err)
				case st.Delivered+st.Bounced > 0:
					logger.Printf("delivered %d, returned %d, waiting %d", st.Delivered, st.Bounced, st.Waiting)
				}
				if once {
					return err
				}
				select {
				case <-ctx.Done():
					return nil
				case <-time.After(interval):
				}
			}
		},
	}
	cmd.Flags().DurationVar(&interval, "interval", 3*time.Second, "pause between rounds")
	cmd.Flags().BoolVar(&once, "once", false, "relay once and end")
	return cmd
}
