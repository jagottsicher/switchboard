package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/jagottsicher/switchboard/internal/config"
	"github.com/jagottsicher/switchboard/internal/host"
	"github.com/jagottsicher/switchboard/internal/mux"
	"github.com/jagottsicher/switchboard/internal/restore"
	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/sessions"
	"github.com/jagottsicher/switchboard/internal/state"
)

func newListCmd() *cobra.Command {
	var asJSON, agentsOnly, all bool
	var hostNames []string
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List the sessions with the status of their agents",
		Long: "Lists the sessions of this machine with the status of their agents. With\n" +
			"--on, it lists the sessions of configured hosts instead; with --all, those of this\n" +
			"machine and all configured hosts. Sessions of other hosts are shown as HOST:SESSION.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			hosts, err := flagHosts(cmd, hostNames, all)
			if err != nil {
				return err
			}
			defer closeAll(hosts)
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			infos, problems := host.ListAll(hosts, cfg.Overview.GroupByHostOn())
			failed := 0
			for _, p := range problems {
				if p.Warn {
					fmt.Fprintln(cmd.ErrOrStderr(), "warning:", p.Err)
					continue
				}
				if len(hosts) == 1 {
					return p.Err
				}
				failed++
				fmt.Fprintln(cmd.ErrOrStderr(), "warning:", p.Err)
			}
			// When no host could be listed, an empty list would hide that; when only some
			// failed, the others are still worth printing, and the warnings name the rest.
			if failed == len(hosts) {
				if allOffline(problems) {
					return fmt.Errorf("none of the %d hosts could be listed (%w)", len(hosts), host.ErrOffline)
				}
				return fmt.Errorf("none of the %d hosts could be listed", len(hosts))
			}
			if agentsOnly {
				filtered := infos[:0]
				for _, s := range infos {
					if s.IsAgent() {
						filtered = append(filtered, s)
					}
				}
				infos = filtered
			}
			out := cmd.OutOrStdout()
			if asJSON {
				if infos == nil {
					infos = []sessions.Info{}
				}
				enc := json.NewEncoder(out)
				enc.SetIndent("", "  ")
				if err := enc.Encode(infos); err != nil {
					return err
				}
				return partialList(failed)
			}
			if len(infos) == 0 {
				fmt.Fprintln(out, "No sessions found.")
				return partialList(failed)
			}
			tw := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
			fmt.Fprintln(tw, "SESSION\tSCREEN\tSTATUS\tAGE\tGIT\tMESSAGE")
			for _, s := range infos {
				screenState := string(s.State)
				if s.Multi {
					screenState += "/multi"
				}
				if s.Backend != "" {
					screenState = s.Backend + " " + screenState
				}
				status, since := "-", "-"
				if s.Status != "" {
					status = string(s.Status)
				}
				if s.Agent != nil {
					since = sessions.Age(s.Agent.UpdatedAt)
				}
				git := "-"
				if s.Git != nil {
					git = s.Git.Summary()
				}
				msg := sessions.Shorten(s.Message, 60)
				fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\n", s.Key(), screenState, status, since, git, msg)
			}
			if err := tw.Flush(); err != nil {
				return err
			}
			return partialList(failed)
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "print JSON")
	cmd.Flags().BoolVarP(&agentsOnly, "agents", "a", false, "show only sessions with agents")
	cmd.Flags().StringSliceVar(&hostNames, "on", nil, "list the sessions on this configured host (repeatable)")
	cmd.Flags().BoolVar(&all, "all", false, "list the sessions of this machine and all configured hosts")
	return cmd
}

// partialList is the error of a list that left out failed hosts, or nil when none failed.
func partialList(failed int) error {
	if failed == 0 {
		return nil
	}
	noun := "hosts"
	if failed == 1 {
		noun = "host"
	}
	return partial(fmt.Sprintf("%d %s could not be listed, see the warnings above", failed, noun))
}

// allOffline reports whether every failure in problems is a host that could not be reached.
func allOffline(problems []host.Problem) bool {
	for _, p := range problems {
		if !p.Warn && !errors.Is(p.Err, host.ErrOffline) {
			return false
		}
	}
	return true
}

// flagHosts is listHosts for the flags --on and --all of cmd. It refuses an --on without a name,
// which must not mean this machine.
func flagHosts(cmd *cobra.Command, names []string, all bool) ([]host.Host, error) {
	if cmd.Flags().Changed("on") {
		var err error
		if names, err = namesOf("on", names); err != nil {
			return nil, err
		}
	}
	return listHosts(names, all)
}

// listHosts returns the hosts that list shows: this machine, the named hosts, or all.
func listHosts(names []string, all bool) ([]host.Host, error) {
	if len(names) == 0 && !all {
		return []host.Host{host.NewLocal()}, nil
	}
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}
	if all {
		return append([]host.Host{host.NewLocal()}, host.FromConfig(cfg)...), nil
	}
	var hosts []host.Host
	for _, n := range names {
		h, ok := cfg.Host(n)
		if !ok {
			return nil, unknownHost(n)
		}
		if h.RelayOnly {
			return nil, relayOnlyHost(n)
		}
		hosts = append(hosts, host.NewRemote(h.Name, h.SSH, h.Binary))
	}
	return hosts, nil
}

// relayOnlyHost is the error for using the sessions of a relay-only host.
func relayOnlyHost(name string) error {
	return fmt.Errorf("host %q is relay_only: it is reached only to carry messages between agents, "+
		"so its sessions cannot be listed or used from here", name)
}

func unknownHost(name string) error {
	path, _ := config.Path()
	return fmt.Errorf("no host %q in %s", name, path)
}

func closeAll(hosts []host.Host) {
	for _, h := range hosts {
		h.Close()
	}
}

// target resolves "[HOST:]SESSION" to its host, the session and the window: the --window flag
// if given, otherwise the window an agent reported, otherwise window 0. A prefix that is not a
// configured host belongs to the session name. The caller closes the host.
func target(cmd *cobra.Command, query string, flagWindow int) (host.Host, screen.Session, int, error) {
	var h host.Host = host.NewLocal()
	if name, rest, ok := strings.Cut(query, ":"); ok && name != "" {
		cfg, err := config.Load()
		if err != nil {
			return nil, screen.Session{}, 0, err
		}
		if hc, ok := cfg.Host(name); ok {
			if hc.RelayOnly {
				return nil, screen.Session{}, 0, relayOnlyHost(name)
			}
			h, query = host.NewRemote(hc.Name, hc.SSH, hc.Binary), rest
		}
	}
	s, window, err := h.Find(query)
	if err != nil {
		h.Close()
		return nil, s, 0, err
	}
	if cmd.Flags().Changed("window") {
		window = flagWindow
	}
	return h, s, window, nil
}

func newPeekCmd() *cobra.Command {
	var lines, window int
	cmd := &cobra.Command{
		Use:   "peek SESSION",
		Short: "Show the last screen lines of a session without attaching",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			h, s, window, err := target(cmd, args[0], window)
			if err != nil {
				return err
			}
			defer h.Close()
			content, err := h.Hardcopy(s.ID, window, true)
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			for _, l := range screen.Tail(content, lines) {
				fmt.Fprintln(out, l)
			}
			return nil
		},
	}
	cmd.Flags().IntVarP(&lines, "lines", "n", 40, "number of lines (0 = all, including scrollback)")
	cmd.Flags().IntVarP(&window, "window", "w", 0, "screen window")
	return cmd
}

func newTypeCmd() *cobra.Command {
	var noEnter, force, noUpload bool
	var window int
	cmd := &cobra.Command{
		Use:   "type SESSION [TEXT...]",
		Short: "Type text into a session and submit it with Enter",
		Long: "Types TEXT into the session and then presses Enter. Multiple words are joined\n" +
			"with spaces. With TEXT \"-\", the text is read from standard input.\n" +
			"Without TEXT, only Enter is pressed. To write to the inbox of an agent instead, use\n" +
			"switchboard tell.\n\n" +
			"Text with Enter is refused while the agent shows a dialog, because Enter or a digit\n" +
			"would pick one of its choices; answer it with switchboard answer, or use --force.\n\n" +
			"A path in TEXT that names an existing local file is uploaded to the session's\n" +
			"working directory on a remote host, and the path in TEXT is replaced with the\n" +
			"uploaded one, before anything is typed. This also catches a path that happens to be\n" +
			"valid on the remote host too, for instance the same repository checked out at the\n" +
			"same absolute path on both machines: the remote copy is then what the upload points\n" +
			"at, not the one already there. Use --no-upload to type TEXT exactly as given.",
		Example: "  switchboard type api-gateway \"run the tests again\"\n" +
			"  git diff | switchboard type api-gateway -",
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			text := strings.Join(args[1:], " ")
			if len(args) == 2 && args[1] == "-" {
				data, err := io.ReadAll(cmd.InOrStdin())
				if err != nil {
					return err
				}
				text = strings.TrimRight(string(data), "\r\n")
			}
			if text == "" && noEnter {
				return errors.New("nothing to type: no text and --no-enter")
			}
			h, s, window, err := target(cmd, args[0], window)
			if err != nil {
				return err
			}
			defer h.Close()
			if text != "" && !noUpload {
				var notes []string
				text, notes, err = host.UploadPaths(h, s.ID, window, text)
				if err != nil {
					return err
				}
				for _, n := range notes {
					fmt.Fprintln(cmd.ErrOrStderr(), n)
				}
			}
			if text != "" && !noEnter && !force {
				err := host.SendPrompt(h, s.ID, window, text)
				if errors.Is(err, host.ErrDialogOpen) {
					return fmt.Errorf("nothing typed into %s: %w (switchboard answer %s LABEL), or use --force", s.ID, err, args[0])
				}
				return err
			}
			return h.Stuff(s.ID, window, text, !noEnter)
		},
	}
	cmd.Flags().BoolVar(&noEnter, "no-enter", false, "do not press Enter after the text")
	cmd.Flags().BoolVar(&force, "force", false, "type even while the agent shows a dialog")
	cmd.Flags().BoolVar(&noUpload, "no-upload", false, "type the text as given, without uploading any local path found in it")
	cmd.Flags().IntVarP(&window, "window", "w", 0, "screen window")
	return cmd
}

// execAttach replaces the running process with the attach command: screen, or ssh for a session
// on another host. Swappable for tests.
var execAttach = func(args, env []string) error {
	path, err := exec.LookPath(args[0])
	if err != nil {
		if args[0] == "screen" {
			return mux.ErrNoneInstalled
		}
		return fmt.Errorf("%s not found in PATH", args[0])
	}
	if env == nil {
		env = os.Environ()
	}
	return syscall.Exec(path, args, env)
}

func newAttachCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "attach SESSION",
		Short: "Attach to a session (detach again with Ctrl-a d, in tmux with Ctrl-b d)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			h, s, _, err := target(cmd, args[0], 0)
			if err != nil {
				return err
			}
			// This command replaces itself with screen or ssh below and never returns, so
			// there is no "back from attach" moment to report it from, unlike the TUI's own
			// attach; the overview would otherwise never learn that this session was used.
			if err := h.MarkUsed(s.ID); err != nil {
				state.LogError("", "attach: mark used: "+err.Error())
			}
			h.Close()
			if screen.InsideScreen() && s.Backend == "" {
				fmt.Fprintln(cmd.ErrOrStderr(), "Note: switchboard itself runs inside screen. "+
					"Ctrl-a goes to the outer screen; reach the inner session with Ctrl-a a.")
			}
			attach := h.AttachCmd(s.ID)
			return execAttach(attach.Args, attach.Env)
		},
	}
}

// envAssignment matches NAME=VALUE for -e.
var envAssignment = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*=`)

// resizeNew gives a new session its size. Swappable for tests.
var resizeNew = mux.Resize

// proxiedRun returns the command that runs args with the environment variables vars through the
// configured proxy, if vars set its address as the base URL and it is on another machine.
// Otherwise it returns nothing.
func proxiedRun(vars, args []string) ([]string, error) {
	base := ""
	rest := []string{"env"}
	for _, v := range vars {
		if u, ok := strings.CutPrefix(v, config.BaseURLEnv+"="); ok {
			base = u
			continue
		}
		rest = append(rest, v)
	}
	if base == "" || config.Loopback(base) {
		return nil, nil
	}
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}
	if !cfg.Start.IsProxy(base) {
		return nil, nil
	}
	return host.ProxiedCommand(base, append(rest, args...))
}

func newNewCmd() *cobra.Command {
	var dir, in string
	var env []string
	cmd := &cobra.Command{
		Use:   "new NAME [-C DIR] [-e NAME=VALUE]... [--in screen|tmux] -- COMMAND [ARGS...]",
		Short: "Start a command in a new, detached session of screen or tmux",
		Long: "Start a command in a new, detached session and mark it as an agent. It runs in screen,\n" +
			"or in tmux with --in tmux, with multiplexer = \"tmux\" under [start] in the configuration, or\n" +
			"where only tmux is installed.\n" +
			"Run from a terminal, the new window gets the size of that terminal.",
		Example: "  switchboard new api -C ~/src/api -- agent --resume\n" +
			"  switchboard new api -e ANTHROPIC_BASE_URL=http://127.0.0.1:8787 -- agent\n" +
			"  switchboard new build -- make watch",
		Args: func(cmd *cobra.Command, args []string) error {
			dash := cmd.ArgsLenAtDash()
			if dash != 1 || len(args) < 2 {
				return errors.New("usage: switchboard new NAME [-C DIR] [-e NAME=VALUE]... -- COMMAND [ARGS...]")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dir != "" {
				// The directory is stored for the agent, so it must not depend on where new ran.
				abs, err := filepath.Abs(dir)
				if err != nil {
					return err
				}
				dir = abs
				info, err := os.Stat(dir)
				if err != nil {
					return err
				}
				if !info.IsDir() {
					return fmt.Errorf("%s is not a directory", dir)
				}
			}
			// env sets the variables for the command alone, whatever the command is. Like the
			// overview, it switches off the mouse support of the agent unless -e says otherwise.
			vars := []string{host.NoMouseEnv + "=1"}
			for _, e := range env {
				if !envAssignment.MatchString(e) {
					return fmt.Errorf("-e %q: want NAME=VALUE", e)
				}
				if strings.HasPrefix(e, host.NoMouseEnv+"=") {
					vars = vars[:0]
				}
			}
			vars = append(vars, env...)
			command := append(append([]string{"env"}, vars...), args[1:]...)
			run, err := proxiedRun(vars, args[1:])
			if err != nil {
				return err
			}
			if len(run) == 0 {
				run = command
			} else {
				// So that restore starts it through the proxy again. Both variables come before
				// any that needs quotes, where host.ProxiedURL finds them.
				isBase := func(v string) bool { return strings.HasPrefix(v, config.BaseURLEnv+"=") }
				base := vars[slices.IndexFunc(vars, isBase)]
				command = append([]string{"env", config.ProxiedEnv + "=1", base}, slices.DeleteFunc(vars, isBase)...)
				command = append(command, args[1:]...)
			}
			// When the command ends, the session asks whether to close and otherwise keeps a
			// shell, like a session the overview starts.
			inTmux := host.StartsInTmux()
			if in != "" {
				if in != "screen" && in != "tmux" {
					return fmt.Errorf("--in %q: want screen or tmux", in)
				}
				inTmux = in == "tmux"
			}
			cols, rows, sized := terminalSize()
			run = host.AskOnExit(run, host.UserShell())
			start := func() (screen.Session, error) { return mux.New(false, args[0], dir, run, cols, rows) }
			if inTmux {
				start = func() (screen.Session, error) { return host.NewInTmux(args[0], dir, run, cols, rows) }
			}
			s, err := start()
			if err != nil {
				return err
			}
			// Like the overview, give the new window the size of this terminal, if there is one.
			if sized {
				if err := resizeNew(s.ID, 0, cols, rows); err != nil {
					fmt.Fprintln(cmd.ErrOrStderr(), "warning: could not resize the new session:", err)
				}
			}
			fmt.Fprintln(cmd.OutOrStdout(), s.ID)
			// Mark the session as an agent, so that it is listed as one before it reports.
			err = host.MarkAgent(s.ID, dir, restore.Join(command))
			if err != nil {
				fmt.Fprintln(cmd.ErrOrStderr(), "warning: could not mark the session as an agent:", err)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&in, "in", "", "where the session runs: screen or tmux")
	cmd.Flags().StringVarP(&dir, "directory", "C", "", "working directory of the command")
	cmd.Flags().StringArrayVarP(&env, "env", "e", nil, "environment variable NAME=VALUE for the command; repeatable")
	return cmd
}
