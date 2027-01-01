package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/jagottsicher/switchboard/internal/hook"
	"github.com/jagottsicher/switchboard/internal/mux"
	"github.com/jagottsicher/switchboard/internal/state"
	"github.com/jagottsicher/switchboard/internal/talk"
)

func newHookCmd() *cobra.Command {
	return &cobra.Command{
		Use:         "hook",
		Annotations: byMachine,
		Short:       "Handle an agent hook event (called by the agent, reads JSON on stdin)",
		Long: "Handles one agent hook event. The agent calls this command; it reads the event as\n" +
			"JSON on stdin and stores it for the session it runs in. It prints nothing but the\n" +
			"name of the session, its teams and their instructions, as JSON for the agent (see\n" +
			"switchboard team instructions --help), and always exits with status 0. Problems are logged to hook.log in the state directory.",
		DisableFlagParsing: true,
		SilenceErrors:      true,
		SilenceUsage:       true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 && (args[0] == "wake" || args[0] == "remind") {
				return exitWith(mailHook(args[0], cmd.InOrStdin(), cmd.OutOrStdout(), cmd.ErrOrStderr()))
			}
			// Read everything in any case; a large payload that is not read can stall the agent.
			data, err := io.ReadAll(cmd.InOrStdin())
			if err != nil {
				state.LogError("", "hook: "+err.Error())
				return nil
			}
			hook.Run(bytes.NewReader(data), os.Getenv)
			instructionsHook(data, len(args) > 0 && args[0] == "copilot", cmd.OutOrStdout())
			return nil
		},
	}
}

// mailHook runs the hooks for messages between agents. "wake" runs in the background after the
// agent's turn and wakes it with exit status 2 when mail arrives; "remind" runs at the end of a
// turn and makes an agent that cannot be woken go on to read its mail. Both say nothing and exit
// 0 when there is nothing to do, and never fail the agent.
func mailHook(mode string, stdin io.Reader, stdout, stderr io.Writer) (code int) {
	defer func() {
		if v := recover(); v != nil {
			state.LogError("", fmt.Sprintf("hook %s panic: %v", mode, v))
			code = 0
		}
	}()
	io.Copy(io.Discard, io.LimitReader(stdin, 1<<20))
	session := ownSession()
	if session == "" || mux.ClaimForHook(os.Getenv) == "" {
		return 0
	}
	store, err := talkStore()
	if err != nil {
		return 0
	}
	if mode == "wake" {
		// The agent stops the hook at its timeout, and may when it quits.
		stopped := make(chan os.Signal, 1)
		signal.Notify(stopped, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGINT)
		defer signal.Stop(stopped)
		done := make(chan struct{})
		defer close(done)
		go func() {
			select {
			case sig := <-stopped:
				store.LogWaiterEnd(session, "stopped by its agent ("+sig.String()+")")
				os.Exit(0)
			case <-done:
			}
		}()
		if result, nudge := store.Wait(session, loadTeams); result == talk.WaitWoke {
			recordWokenBy(session, store)
			fmt.Fprintln(stderr, nudge)
			return 2
		}
		return 0
	}
	teams, err := loadTeams()
	if err != nil {
		return 0
	}
	if nudge, ok := store.RemindOnce(session, teams); ok {
		recordWokenBy(session, store)
		fmt.Fprintln(stdout, talk.RemindJSON(nudge))
	}
	return 0
}

// recordWokenBy stores who sent the mail that woke session and when, so the overview can show it
// while the agent works through the wake, even once the UserPromptSubmit the wake triggers (via
// exit code 2 or the "remind" JSON decision) has cleared the ordinary Message field. hook.Apply
// clears it again once that UserPromptSubmit is no longer fresh, or the turn truly ends. Errors
// only go to the log, never to the agent.
func recordWokenBy(session string, mail *talk.Store) {
	_, _, senders := mail.Unread(session)
	if len(senders) == 0 {
		return
	}
	st, err := state.Open("")
	if err != nil {
		state.LogError("", "hook wake: "+err.Error())
		return
	}
	wokenBy := strings.Join(senders, ", ")
	if err := st.Annotate(session, func(rec *state.Record) bool {
		rec.WokenBy, rec.WokenAt = wokenBy, state.Now()
		return true
	}); err != nil {
		state.LogError(st.Dir(), "hook wake: "+err.Error())
	}
}

func newStatusLineCmd() *cobra.Command {
	var then string
	cmd := &cobra.Command{
		Use:         "statusline [--then COMMAND]",
		Annotations: byMachine,
		Short:       "Record the agent's usage limits (called by the agent as its status line command)",
		Long: "Runs as the agent's status line command. It reads the status line input as JSON on\n" +
			"stdin and stores the usage limits of the account for the session it runs in.\n" +
			"With --then, it runs COMMAND with the same input and prints its output; otherwise it\n" +
			"prints nothing, as the overview shows the limits. hooks install sets this up and keeps\n" +
			"an existing status line command as COMMAND.",
		Args:          cobra.NoArgs,
		SilenceErrors: true,
		SilenceUsage:  true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return exitWith(hook.RunStatusLine(cmd.InOrStdin(), cmd.OutOrStdout(), cmd.ErrOrStderr(), os.Getenv, then))
		},
	}
	cmd.Flags().StringVar(&then, "then", "", "status line command to run with the same input")
	return cmd
}

func newNotifyCmd() *cobra.Command {
	var statusFlag, session, window, account string
	var limitFlags []string
	cmd := &cobra.Command{
		Use:   "notify [--status STATUS] [--limit WINDOW=PERCENT[@RESET]]... [TEXT...]",
		Short: "Report a message and status for the current session",
		Long: "Stores a message, and optionally a status, for the session the command runs\n" +
			"in, of screen or tmux. Agents and scripts without hook support can use it to report\n" +
			"progress. STATUS is one of working, waiting, idle, exited, unknown.\n\n" +
			"--limit reports the use of a usage-limit window of the agent's account, such as\n" +
			"5h=42 or 7d=83.5@1764500000 (reset as Unix time or RFC 3339). With --account, all\n" +
			"sessions of that account show the latest reported limits.",
		Example: "  switchboard notify --status waiting \"Need a decision on the schema\"\n" +
			"  switchboard notify --status idle \"Build finished\"\n" +
			"  switchboard notify --account myagent --limit 5h=42 --limit 7d=83",
		RunE: func(cmd *cobra.Command, args []string) error {
			text := strings.Join(args, " ")
			var st state.Status
			if statusFlag != "" {
				var err error
				if st, err = state.ParseStatus(statusFlag); err != nil {
					return err
				}
			}
			limits, err := hook.ParseLimits(limitFlags)
			if err != nil {
				return err
			}
			if text == "" && st == "" && limits == nil {
				return errors.New("nothing to report: give a text, --status or --limit")
			}
			if session == "" {
				session = mux.Claim(os.Getenv)
				if window == "" {
					window = os.Getenv("WINDOW")
				}
			}
			if session == "" && mux.InSharedServer() {
				return errors.New("the background server that sessions of Codex share runs this, so the session is " +
					"not known; start Codex with --no-daemon, or use --session")
			}
			if session == "" {
				return errors.New("not running inside screen or tmux; use --session")
			}
			store, err := state.Open("")
			if err != nil {
				return err
			}
			if limits != nil {
				if err := hook.StoreLimits(store, session, window, account, limits, state.Now()); err != nil {
					return err
				}
			}
			if text == "" && st == "" {
				return nil
			}
			_, err = hook.Notify(store, session, window, st, text)
			return err
		},
	}
	cmd.Flags().StringVar(&statusFlag, "status", "", "new status of the agent")
	cmd.Flags().StringArrayVar(&limitFlags, "limit", nil, "use of a usage-limit window, WINDOW=PERCENT[@RESET] (repeatable)")
	cmd.Flags().StringVar(&account, "account", "", "account the limits belong to; sessions of one account share them")
	cmd.Flags().StringVar(&session, "session", "", "session ID (default: the session it runs in)")
	cmd.Flags().StringVar(&window, "window", "", "window of screen (default: $WINDOW)")
	return cmd
}

func newHooksCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "hooks",
		Short: "Show or install the agent hooks that report status to switchboard",
	}
	cmd.AddCommand(newHooksPrintCmd(), newHooksInstallCmd(false), newHooksInstallCmd(true))
	return cmd
}

// uniquePath returns p, or p with a numeric suffix if p already exists.
func uniquePath(p string) string {
	candidate := p
	for i := 2; ; i++ {
		if _, err := os.Lstat(candidate); errors.Is(err, os.ErrNotExist) {
			return candidate
		}
		candidate = fmt.Sprintf("%s-%d", p, i)
	}
}

func hookCommand(override string) (string, error) {
	if override != "" {
		// switchboard finds its own entries again by the program name and the argument hook;
		// any other command would be added again on every install and kept on uninstall.
		if !hook.IsSwitchboardCommand(override) {
			return "", fmt.Errorf("--command %q must run switchboard or swb with the argument hook, "+
				"such as \"/opt/tools/switchboard hook\"", override)
		}
		return override, nil
	}
	return hook.Command()
}

// aiderSnippet returns the lines for aider's configuration file. aider has no hooks; it runs a
// command when it waits for input, which reports the agent as idle.
func aiderSnippet(hookCmd string) string {
	notify := strings.TrimSuffix(hookCmd, " hook") + " notify --status idle 'waiting for input'"
	quoted, _ := json.Marshal(notify)
	return "# ~/.aider.conf.yml\nnotifications: true\nnotifications_command: " + string(quoted) + "\n"
}

func newHooksPrintCmd() *cobra.Command {
	var command, agent string
	cmd := &cobra.Command{
		Use:   "print",
		Short: "Print the hooks settings to merge into the agent's settings",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, err := hookCommand(command)
			if err != nil {
				return err
			}
			if agent == "aider" {
				_, err := fmt.Fprint(cmd.OutOrStdout(), aiderSnippet(c))
				return err
			}
			a, err := hook.AgentNamed(agent)
			if err != nil {
				return err
			}
			out, err := a.Snippet(c)
			if err != nil {
				return err
			}
			_, err = cmd.OutOrStdout().Write(out)
			return err
		},
	}
	cmd.Flags().StringVar(&command, "command", "", "hook command to use (default: absolute path of switchboard + \" hook\")")
	cmd.Flags().StringVar(&agent, "agent", "claude", "agent: claude, codex, gemini, qwen, copilot or aider")
	return cmd
}

func newHooksInstallCmd(remove bool) *cobra.Command {
	var command, settings, agent string
	var yes bool
	use, short := "install", "Add the hooks to the agent's settings.json (asks first, makes a backup)"
	if remove {
		use, short = "uninstall", "Remove the switchboard hooks from the agent's settings.json"
	}
	cmd := &cobra.Command{
		Use:   use,
		Short: short,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if agent == "aider" {
				c, err := hookCommand(command)
				if err != nil {
					return err
				}
				// Nothing failed: the lines are the answer, on stdout, and the note on stderr.
				fmt.Fprintln(cmd.ErrOrStderr(), "aider has no hooks; add these lines to its configuration file "+
					"yourself (remove them to uninstall):")
				_, err = fmt.Fprint(cmd.OutOrStdout(), aiderSnippet(c))
				return err
			}
			a, err := hook.AgentNamed(agent)
			if err != nil {
				return err
			}
			path := settings
			if path == "" {
				if path, err = a.Settings(); err != nil {
					return err
				}
			}
			var c string
			if !remove {
				if c, err = hookCommand(command); err != nil {
					return err
				}
			}
			old, err := os.ReadFile(path)
			if err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
			out, changed, err := a.Merge(old, c, remove)
			if err != nil {
				return fmt.Errorf("%s: %w", path, err)
			}
			w := cmd.OutOrStdout()
			if !changed {
				fmt.Fprintf(w, "%s is already up to date.\n", path)
				return nil
			}
			switch {
			case remove && a.StatusLine:
				fmt.Fprintf(w, "This removes all switchboard hooks and its status line command from %s.\n", path)
			case remove:
				fmt.Fprintf(w, "This removes all switchboard hooks from %s.\n", path)
			default:
				names := uniqueEvents(a)
				fmt.Fprintf(w, "This adds hooks for %d events of %s to %s:\n", len(names), a.Title, path)
				fmt.Fprintf(w, "  %s\n  command: %s\n", strings.Join(names, ", "), c)
				if a.StatusLine {
					fmt.Fprintf(w, "It also sets the status line command to %s statusline, which records\n", strings.TrimSuffix(c, " hook"))
					fmt.Fprintln(w, "the usage limits of the account; an existing status line command keeps running through it.")
				}
				if a.SetsNoMouse(old) {
					fmt.Fprintf(w, "It also sets %s=1 in the env section, so that %s does not switch on\n", hook.NoMouseEnv, a.Title)
					fmt.Fprintln(w, "mouse tracking inside screen, where every mouse movement would reach it as text.")
				}
				fmt.Fprintln(w, "Existing hooks and other settings stay unchanged; older switchboard entries are replaced.")
			}
			backup := ""
			if old != nil {
				backup = uniquePath(path + ".bak-" + time.Now().Format("20060102-150405"))
				fmt.Fprintf(w, "A backup goes to %s.\n", backup)
			}
			if !yes {
				fmt.Fprint(w, "Continue? [y/N] ")
				answer, _ := bufio.NewReader(cmd.InOrStdin()).ReadString('\n')
				answer = strings.ToLower(strings.TrimSpace(answer))
				if answer != "y" && answer != "yes" {
					fmt.Fprintln(w, "Nothing changed.")
					return nil
				}
			}
			// The agent may have changed its settings while the question was open; writing the
			// merge of the old content would throw those changes away.
			if now, err := os.ReadFile(path); (err == nil) != (old != nil) || !bytes.Equal(now, old) {
				return fmt.Errorf("%s changed in the meantime; nothing was written, run the command again", path)
			}
			if err := hook.WriteSettings(path, out, backup); err != nil {
				return err
			}
			switch {
			case a.Name == hook.Codex.Name && !remove:
				// Codex trusts the exact definition of each hook, so every change needs this.
				fmt.Fprintln(w, "Done. Codex runs new or changed hooks only once you trust them: it asks at its next start, or")
				fmt.Fprintln(w, "open /hooks in Codex. That is needed after every change, also after updating switchboard.")
				fmt.Fprintln(w)
				fmt.Fprintln(w, "The hooks report only from sessions of Codex that run with --no-daemon, as the overview starts")
				fmt.Fprintln(w, "them. To start it like that by hand as well, quit all sessions of Codex and run:")
				fmt.Fprintln(w, "  codex features disable daemon_auto_start && codex app-server daemon stop")
			default:
				fmt.Fprintf(w, "Done. Running agents usually pick up the change by themselves; otherwise restart them.\n")
			}
			return nil
		},
	}
	if !remove {
		cmd.Flags().StringVar(&command, "command", "", "hook command to use (default: absolute path of switchboard + \" hook\")")
	}
	cmd.Flags().StringVar(&settings, "settings", "", "settings file (default: the agent's user settings)")
	cmd.Flags().StringVar(&agent, "agent", "claude", "agent: claude, codex, gemini, qwen, copilot or aider")
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "do not ask for confirmation")
	return cmd
}

func uniqueEvents(a hook.Agent) []string {
	var names []string
	for _, ev := range a.Events {
		if !slices.Contains(names, ev.Name) {
			names = append(names, ev.Name)
		}
	}
	return names
}
