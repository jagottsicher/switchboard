package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"regexp"
	"slices"
	"sort"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"
	"golang.org/x/crypto/ssh"

	"github.com/jagottsicher/switchboard/internal/chat"
	"github.com/jagottsicher/switchboard/internal/conffile"
	"github.com/jagottsicher/switchboard/internal/config"
	"github.com/jagottsicher/switchboard/internal/guests"
	"github.com/jagottsicher/switchboard/internal/guestserver"
	"github.com/jagottsicher/switchboard/internal/mux"
	"github.com/jagottsicher/switchboard/internal/safetext"
	"github.com/jagottsicher/switchboard/internal/state"
)

const guestsLong = `Guests reach the sessions you share with them through the SSH server of switchboard
(switchboard serve --ssh). A guest is known by a public key; the user name and the address
a guest connects from do not matter, so guests may come directly, through a VPN, a port
forwarding or a jump host. They get no shell: they see the overview with the shared sessions.

A share gives a guest access to sessions by name or pattern:
  view    see the session in the overview, its screen and its history
  send    also send text and answer dialogs
  attach  also attach to it with screen -x

Changes apply at once, also to guests who are connected. Everything guests do is recorded in
an audit log (switchboard guest log).

Mind that send and attach let a guest run commands as you: an agent runs what it is told to,
and screen can open a shell. Share them only with people you would let use your account.`

func newGuestCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "guest",
		Short: "Manage the guests of the SSH server and show who is connected",
		Long:  guestsLong,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return listGuests(cmd.OutOrStdout())
		},
	}
	cmd.AddCommand(newGuestAddCmd(), newGuestRemoveCmd(), newGuestListCmd(), newGuestLogCmd())
	return cmd
}

// editGuests loads guests.toml, lets fn change it, and saves it, under the lock of the file.
func editGuests(fn func(f *guests.File) error) error {
	p, err := guests.Path()
	if err != nil {
		return err
	}
	return conffile.Edit(p, func() error {
		f, err := guests.Load(p)
		if err != nil {
			return err
		}
		if err := fn(f); err != nil {
			return err
		}
		return guests.Save(p, f)
	})
}

// Swappable for tests.
var (
	githubKeysURL = "https://github.com/%s.keys"
	keysClient    = &http.Client{Timeout: 15 * time.Second}
)

var githubUser = regexp.MustCompile(`^[A-Za-z0-9](?:[A-Za-z0-9-]{0,38})$`)

// readKeys reads public keys in the format of authorized_keys, skipping empty lines and comments.
func readKeys(r io.Reader) ([]string, error) {
	var keys []string
	sc := bufio.NewScanner(io.LimitReader(r, 1<<20))
	sc.Buffer(make([]byte, 64<<10), 64<<10)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, _, err := guests.ParseKey(line)
		if err != nil {
			return nil, err
		}
		keys = append(keys, key)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if len(keys) == 0 {
		return nil, errors.New("no public key found")
	}
	return keys, nil
}

func newGuestAddCmd() *cobra.Command {
	var github string
	cmd := &cobra.Command{
		Use:   "add NAME [KEYFILE|-]",
		Short: "Add a guest, or more keys to a guest",
		Long: "Adds the public keys in KEYFILE (for instance anna.pub, or - for standard input) to the\n" +
			"guest NAME, creating the guest if needed. With --github, the keys come from\n" +
			"https://github.com/USER.keys instead. Lines in the format of authorized_keys are\n" +
			"accepted, without options.",
		Example: "  switchboard guest add anna anna_ed25519.pub\n" +
			"  switchboard guest add tom --github tom-codes\n" +
			"  ssh-add -L | switchboard guest add me-laptop -",
		Args: cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			if err := guests.ValidName(name); err != nil {
				return err
			}
			// In the chat, a guest must not have the owner's name.
			if _, owner, err := chatStore(); err == nil && chat.CleanName(name) == owner {
				return fmt.Errorf("%q is your own name in the chat; give the guest another name", name)
			}
			var keys []string
			var err error
			switch {
			case github != "" && len(args) == 2:
				return errors.New("give either a key file or --github")
			case github != "":
				keys, err = fetchGitHubKeys(github)
			case len(args) == 2 && args[1] == "-":
				keys, err = readKeys(cmd.InOrStdin())
			case len(args) == 2:
				var f *os.File
				if f, err = os.Open(args[1]); err != nil {
					return err
				}
				defer f.Close()
				keys, err = readKeys(f)
			default:
				return errors.New("give a key file, - for standard input, or --github USER")
			}
			if err != nil {
				return err
			}
			added := 0
			err = editGuests(func(f *guests.File) error {
				i := slices.IndexFunc(f.Guests, func(g guests.Guest) bool { return g.Name == name })
				if i < 0 {
					f.Guests = append(f.Guests, guests.Guest{Name: name})
					i = len(f.Guests) - 1
				}
				for _, k := range keys {
					_, fp, _ := guests.ParseKey(k)
					if owner, ok := f.GuestForKey(fp); ok {
						if owner != name {
							return fmt.Errorf("the key %s already belongs to %s", fp, owner)
						}
						continue
					}
					f.Guests[i].Keys = append(f.Guests[i].Keys, k)
					added++
				}
				return nil
			})
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "Added %d %s to guest %s.\n", added, plural(added, "key", "keys"), name)
			fmt.Fprintf(out, "Share sessions with: switchboard share SESSION --with %s --allow view|send|attach\n", name)
			return nil
		},
	}
	cmd.Flags().StringVar(&github, "github", "", "take the public keys of this GitHub user")
	return cmd
}

func fetchGitHubKeys(user string) ([]string, error) {
	if !githubUser.MatchString(user) {
		return nil, fmt.Errorf("%q is not a GitHub user name", user)
	}
	resp, err := keysClient.Get(fmt.Sprintf(githubKeysURL, user))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetching the keys of %s: %s", user, resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	keys, err := readKeys(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("GitHub user %s: %w", user, err)
	}
	return keys, nil
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

func newGuestRemoveCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "remove NAME",
		Short: "Remove a guest and the guest's shares; a connected guest is disconnected",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			err := editGuests(func(f *guests.File) error {
				i := slices.IndexFunc(f.Guests, func(g guests.Guest) bool { return g.Name == name })
				if i < 0 {
					return fmt.Errorf("there is no guest %q", name)
				}
				f.Guests = slices.Delete(f.Guests, i, i+1)
				f.Shares = slices.DeleteFunc(f.Shares, func(s guests.Share) bool { return s.Guest == name })
				return nil
			})
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Removed guest %s.\n", name)
			return nil
		},
	}
}

func newGuestListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "Show the server, the guests, their shares and who is connected",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return listGuests(cmd.OutOrStdout())
		},
	}
}

func listGuests(out io.Writer) error {
	p, err := guests.Path()
	if err != nil {
		return err
	}
	f, err := guests.Load(p)
	if err != nil {
		return err
	}
	stateDir, err := state.DefaultDir()
	if err != nil {
		return err
	}
	if s, ok := guests.RunningServer(stateDir); ok {
		fmt.Fprintf(out, "Server: running on %s (PID %d), host key %s\n", s.Listen, s.PID, s.Fingerprint)
	} else {
		line := "Server: not running; start it with switchboard serve --ssh"
		if kp, err := hostKeyPath(); err == nil {
			if _, err := os.Stat(kp); err == nil {
				if signer, err := guestserver.LoadHostKey(kp); err == nil {
					line += fmt.Sprintf(" (host key %s)", fingerprintOf(signer))
				}
			}
		}
		fmt.Fprintln(out, line)
	}
	if cfg, err := config.Load(); err == nil {
		fmt.Fprintf(out, "Address: %s\n", cfg.Guests.ListenAddr())
	}
	fmt.Fprintln(out)
	if len(f.Guests) == 0 {
		fmt.Fprintln(out, "No guests yet. Add one with: switchboard guest add NAME KEYFILE")
		return nil
	}
	online := guests.Online(stateDir)
	tw := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "GUEST\tKEYS\tSHARES\tCONNECTED")
	for _, g := range f.Guests {
		var shares []string
		for _, s := range f.Shares {
			if s.Guest == g.Name {
				shares = append(shares, s.Session+" "+s.Allow)
			}
		}
		var conns []string
		for _, o := range online {
			if o.Guest != g.Name {
				continue
			}
			c := "since " + o.Since.Format("15:04") + " from " + o.Addr
			if o.Session != "" {
				verb := "on"
				if o.Attached {
					verb = "attached to"
				}
				c += ", " + verb + " " + o.Session
			}
			conns = append(conns, c)
		}
		sharesText := strings.Join(shares, ", ")
		if sharesText == "" {
			sharesText = "-"
		}
		connText := strings.Join(conns, "; ")
		if connText == "" {
			connText = "-"
		}
		fmt.Fprintf(tw, "%s\t%d\t%s\t%s\n", g.Name, len(g.Keys), sharesText, connText)
	}
	return tw.Flush()
}

func newGuestLogCmd() *cobra.Command {
	var n int
	cmd := &cobra.Command{
		Use:   "log [-n 50]",
		Short: "Show what guests did: connections, texts sent, answers, attaches, refusals",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			stateDir, err := state.DefaultDir()
			if err != nil {
				return err
			}
			entries, err := guests.ReadLog(stateDir, n)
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
				who := e.Guest
				if who == "" {
					who = "-"
				}
				detail := e.Detail
				if e.Addr != "" && (e.Event == guests.EventConnect || e.Event == guests.EventRejected) {
					detail = strings.TrimSpace("from " + e.Addr + ", " + detail)
				}
				fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\n", e.Time.Local().Format("2006-01-02 15:04:05"),
					who, e.Event, dash(e.Session), oneLine(detail))
			}
			return tw.Flush()
		},
	}
	cmd.Flags().IntVarP(&n, "lines", "n", 50, "number of entries")
	return cmd
}

func dash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

// oneLine keeps a logged text on one line of the terminal.
func oneLine(s string) string { return safetext.Line(s) }

func newShareCmd() *cobra.Command {
	var allow string
	var with []string
	cmd := &cobra.Command{
		Use:   "share SESSION --with GUEST [--allow view|send|attach]",
		Short: "Share sessions with guests of the SSH server",
		Long: "Gives the guests access to the screen sessions named SESSION. SESSION is the name of\n" +
			"a session without its PID, or a pattern such as \"api-*\" (quote it for the shell), so\n" +
			"the share also covers sessions started later under that name. Sharing again changes\n" +
			"the access.\n\n" +
			"  view    see the session in the overview, its screen and its history\n" +
			"  send    also send text and answer dialogs\n" +
			"  attach  also attach to it with screen -x\n\n" +
			"send and attach let a guest run commands as you; see switchboard guest --help.",
		Example: "  switchboard share payments-api --with anna --allow send\n" +
			"  switchboard share 'api-*' --with anna,tom",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			pattern := args[0]
			names, err := namesOf("with", with)
			if err != nil {
				return err
			}
			if err := guests.ValidPattern(pattern); err != nil {
				return err
			}
			if _, err := guests.ParseAccess(allow); err != nil {
				return err
			}
			matches, inTmux := matchingSessions(pattern)
			if len(matches) == 0 && len(inTmux) > 0 {
				return fmt.Errorf("%s runs in tmux, and only screen sessions can be shared with guests so far", strings.Join(inTmux, ", "))
			}
			err = editGuests(func(f *guests.File) error {
				for _, name := range names {
					if _, ok := f.Guest(name); !ok {
						return fmt.Errorf("there is no guest %q; add one with switchboard guest add", name)
					}
					i := slices.IndexFunc(f.Shares, func(s guests.Share) bool { return s.Session == pattern && s.Guest == name })
					if i >= 0 {
						f.Shares[i].Allow = allow
					} else {
						f.Shares = append(f.Shares, guests.Share{Session: pattern, Guest: name, Allow: allow})
					}
				}
				return nil
			})
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "Shared %s with %s to %s.\n", pattern, strings.Join(names, ", "), allow)
			if len(inTmux) > 0 {
				fmt.Fprintf(out, "Not shared, because guests cannot see tmux so far: %s\n", strings.Join(inTmux, ", "))
			}
			if len(matches) > 0 {
				fmt.Fprintf(out, "Running now: %s\n", strings.Join(matches, ", "))
			} else {
				fmt.Fprintln(out, "No running session matches yet.")
			}
			return nil
		},
	}
	cmd.Flags().StringSliceVar(&with, "with", nil, "the guest to share with (required, repeatable, or separated by commas)")
	cmd.Flags().StringVar(&allow, "allow", "view", "view, send or attach")
	cmd.MarkFlagRequired("with")
	return cmd
}

// matchingSessions returns the IDs of the running sessions that a share of pattern names: those of
// screen, which it covers, and those of tmux, which it does not.
func matchingSessions(pattern string) (inScreen, inTmux []string) {
	list, _ := mux.List()
	for _, s := range list {
		if ok, _ := path.Match(pattern, s.Name); !ok && s.ID != pattern {
			continue
		}
		if s.Backend == "" {
			inScreen = append(inScreen, s.ID)
		} else {
			inTmux = append(inTmux, s.ID)
		}
	}
	sort.Strings(inScreen)
	sort.Strings(inTmux)
	return inScreen, inTmux
}

func newUnshareCmd() *cobra.Command {
	var from []string
	var all bool
	cmd := &cobra.Command{
		Use:   "unshare SESSION {--from GUEST | --all}",
		Short: "Take back shares, from the given guests or from all",
		Long: "Removes the shares of SESSION, exactly as it was shared, for the guests given with --from\n" +
			"or, with --all, for every guest. Connected guests lose access at once; an attached guest\n" +
			"is detached.",
		Example: "  switchboard unshare payments-api --from anna\n" +
			"  switchboard unshare 'api-*' --all",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			pattern := args[0]
			var names []string
			if !all {
				var err error
				if names, err = namesOf("from", from); err != nil {
					return err
				}
			}
			removed := 0
			err := editGuests(func(f *guests.File) error {
				before := len(f.Shares)
				f.Shares = slices.DeleteFunc(f.Shares, func(s guests.Share) bool {
					return s.Session == pattern && (all || slices.Contains(names, s.Guest))
				})
				removed = before - len(f.Shares)
				if removed == 0 {
					return fmt.Errorf("nothing to take back: no share of %q matches; see switchboard guest list", pattern)
				}
				return nil
			})
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Took back %d %s of %s.\n", removed, plural(removed, "share", "shares"), pattern)
			return nil
		},
	}
	cmd.Flags().StringSliceVar(&from, "from", nil, "the guest to take the share back from (repeatable, or separated by commas)")
	cmd.Flags().BoolVar(&all, "all", false, "take the shares of SESSION back from every guest")
	cmd.MarkFlagsOneRequired("from", "all")
	cmd.MarkFlagsMutuallyExclusive("from", "all")
	return cmd
}

func fingerprintOf(signer interface{ PublicKey() ssh.PublicKey }) string {
	return ssh.FingerprintSHA256(signer.PublicKey())
}
