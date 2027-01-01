package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/jagottsicher/switchboard/internal/hook"
	"github.com/jagottsicher/switchboard/internal/host"
	"github.com/jagottsicher/switchboard/internal/mux"
	"github.com/jagottsicher/switchboard/internal/talk"
	"github.com/jagottsicher/switchboard/internal/talkmcp"
)

func newMCPCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:         "mcp",
		Annotations: byMachine,
		Short:       "Serve the tools for agents that work together (an MCP server on standard input and output)",
		Long: "Runs the MCP server through which the agents of a team see each other and exchange messages\n" +
			"and files (see switchboard team --help). The agent starts it; it identifies the agent's\n" +
			"session by its environment. switchboard mcp install sets it up for an agent.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			store, err := talkStore()
			if err != nil {
				return err
			}
			tools := &talkmcp.Tools{
				Self: mux.Claim(os.Getenv), Host: host.NewLocal(), Store: store,
				Teams: func() (*talk.Teams, error) { return loadTeams() },
			}
			srv := tools.Server(version)
			srv.Log = func(format string, args ...any) {
				fmt.Fprintf(cmd.ErrOrStderr(), "switchboard mcp: "+format+"\n", args...)
			}
			ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			return srv.Serve(ctx, cmd.InOrStdin(), cmd.OutOrStdout())
		},
	}
	cmd.AddCommand(newMCPInstallCmd(false), newMCPInstallCmd(true))
	return cmd
}

// Swappable for tests.
var binaryPath = hook.BinaryPath

// Swappable for tests.
var runAgentCLI = func(name string, args ...string) ([]byte, error) {
	path, err := exec.LookPath(name)
	if err != nil {
		return nil, fmt.Errorf("%s is not installed or not in PATH", name)
	}
	return exec.Command(path, args...).CombinedOutput()
}

// mcpAllowRule allows all tools of the switchboard server in the agent's permissions.
const mcpAllowRule = "mcp__switchboard"

func newMCPInstallCmd(remove bool) *cobra.Command {
	var agent string
	var yes, noAllow bool
	use, short := "install", "Set up switchboard mcp for an agent"
	if remove {
		use, short = "uninstall", "Remove switchboard mcp from an agent"
	}
	cmd := &cobra.Command{
		Use:   use + " [--agent claude|codex|gemini|qwen|copilot] [--yes]",
		Short: short,
		Long: "Registers switchboard mcp as an MCP server of the agent, for all its projects:\n" +
			"  claude  through its own command, claude mcp add --scope user\n" +
			"  codex   with a [mcp_servers.switchboard] section in ~/.codex/config.toml that passes\n" +
			"          STY and WINDOW, which Codex does not pass on by itself\n" +
			"  gemini  with an entry in mcpServers of ~/.gemini/settings.json\n" +
			"  qwen    with an entry in mcpServers of ~/.qwen/settings.json\n" +
			"  copilot with an entry in mcpServers of ~/.copilot/mcp-config.json that passes STY and\n" +
			"          WINDOW, which GitHub Copilot CLI does not pass on by itself\n" +
			"For claude, it also offers to allow the tools of switchboard without asking each time,\n" +
			"so that an agent woken for a message can read and answer it on its own (--no-allow skips\n" +
			"this). The wake and remind hooks come with switchboard hooks install.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			bin, err := binaryPath()
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			confirm := func(question string) bool {
				if yes {
					return true
				}
				fmt.Fprintf(out, "%s [y/N] ", question)
				answer, _ := bufio.NewReader(cmd.InOrStdin()).ReadString('\n')
				answer = strings.ToLower(strings.TrimSpace(answer))
				return answer == "y" || answer == "yes"
			}
			switch agent {
			case "claude":
				return mcpClaude(out, bin, remove, noAllow, confirm)
			case "codex":
				return mcpCodex(out, bin, remove, confirm)
			case "gemini", "qwen":
				// Both expand $VAR in their settings with the environment of the agent.
				a := hook.Gemini
				if agent == "qwen" {
					a = hook.Qwen
				}
				path, err := a.Settings()
				if err != nil {
					return err
				}
				return mcpJSON(out, path, hook.MCPServer{Command: bin, Args: []string{"mcp"},
					Env: map[string]string{"STY": "$STY", "WINDOW": "$WINDOW", "TMUX": "$TMUX", "TMUX_PANE": "$TMUX_PANE",
						"HC_TERMINAL_ID": "$HC_TERMINAL_ID", "HC_TERMINAL_SOCKET": "$HC_TERMINAL_SOCKET"}}, remove, confirm)
			case "copilot":
				d, err := hook.CopilotHome()
				if err != nil {
					return err
				}
				return mcpJSON(out, filepath.Join(d, "mcp-config.json"), hook.MCPServer{Type: "local", Command: bin,
					Args: []string{"mcp"}, Env: map[string]string{"STY": "${STY}", "WINDOW": "${WINDOW}", "TMUX": "${TMUX}", "TMUX_PANE": "${TMUX_PANE}",
						"HC_TERMINAL_ID": "${HC_TERMINAL_ID}", "HC_TERMINAL_SOCKET": "${HC_TERMINAL_SOCKET}"},
					Tools: []string{"*"}}, remove, confirm)
			}
			return fmt.Errorf("unknown agent %q (known: claude, codex, gemini, qwen, copilot)", agent)
		},
	}
	cmd.Flags().StringVar(&agent, "agent", "claude", "agent: claude, codex, gemini, qwen or copilot")
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "do not ask for confirmation")
	if !remove {
		cmd.Flags().BoolVar(&noAllow, "no-allow", false, "do not allow the tools without asking (claude)")
	}
	return cmd
}

func mcpClaude(out io.Writer, bin string, remove, noAllow bool, confirm func(string) bool) error {
	// Removing first makes a second install replace the entry instead of failing.
	runAgentCLI("claude", "mcp", "remove", "--scope", "user", "switchboard")
	if !remove {
		if b, err := runAgentCLI("claude", "mcp", "add", "--scope", "user", "switchboard", "--", bin, "mcp"); err != nil {
			return fmt.Errorf("claude mcp add: %v %s", err, strings.TrimSpace(string(b)))
		}
		fmt.Fprintf(out, "Registered switchboard mcp for claude (user scope): %s mcp\n", bin)
	} else {
		fmt.Fprintln(out, "Removed switchboard mcp from claude.")
	}
	if noAllow {
		return nil
	}
	path, err := hook.SettingsPath()
	if err != nil {
		return err
	}
	old, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	updated, changed, err := hook.MergeAllow(old, mcpAllowRule, remove)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if !changed {
		return nil
	}
	question := fmt.Sprintf("Allow the tools of switchboard without asking each time (%q in %s)?", mcpAllowRule, path)
	if remove {
		question = fmt.Sprintf("Remove %q from the allowed tools in %s?", mcpAllowRule, path)
	} else {
		fmt.Fprintln(out, "Without it, an agent woken for a message stops at a permission prompt before reading it.")
		fmt.Fprintln(out, "The tools only reach the sessions of its teams; see switchboard team --help.")
	}
	if !confirm(question) {
		fmt.Fprintln(out, "Left the permissions unchanged.")
		return nil
	}
	backup := ""
	if old != nil {
		backup = uniquePath(path + ".bak-" + time.Now().Format("20060102-150405"))
	}
	if err := hook.WriteSettings(path, updated, backup); err != nil {
		return err
	}
	fmt.Fprintf(out, "Updated %s.\n", path)
	return nil
}

func codexConfigPath() (string, error) {
	if d := os.Getenv("CODEX_HOME"); d != "" {
		return filepath.Join(d, "config.toml"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".codex", "config.toml"), nil
}

const codexSection = "[mcp_servers.switchboard]"

// codexBlock is the section for config.toml. Codex starts MCP servers with an empty environment
// apart from a few variables, so those that name the session must be passed on by name.
func codexBlock(bin string) string {
	quoted, _ := json.Marshal(bin)
	return codexSection + "\ncommand = " + string(quoted) + "\nargs = [\"mcp\"]\nenv_vars = [\"STY\", \"WINDOW\", \"TMUX\", \"TMUX_PANE\", \"HC_TERMINAL_ID\", \"HC_TERMINAL_SOCKET\"]\n"
}

// withoutCodexSection removes the switchboard section from config.toml, up to the next section.
func withoutCodexSection(text string) (string, bool) {
	lines := strings.SplitAfter(text, "\n")
	var out []string
	skipping, found := false, false
	for _, l := range lines {
		t := strings.TrimSpace(l)
		if t == codexSection {
			skipping, found = true, true
			continue
		}
		if skipping && strings.HasPrefix(t, "[") {
			skipping = false
		}
		if !skipping {
			out = append(out, l)
		}
	}
	return strings.Join(out, ""), found
}

func mcpCodex(out io.Writer, bin string, remove bool, confirm func(string) bool) error {
	path, err := codexConfigPath()
	if err != nil {
		return err
	}
	old, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	rest, found := withoutCodexSection(string(old))
	var updated string
	switch {
	case remove && !found:
		fmt.Fprintf(out, "%s has no switchboard section.\n", path)
		return nil
	case remove:
		updated = rest
		if !confirm(fmt.Sprintf("Remove %s from %s?", codexSection, path)) {
			fmt.Fprintln(out, "Nothing changed.")
			return nil
		}
	default:
		block := codexBlock(bin)
		if found && strings.Contains(string(old), block) {
			fmt.Fprintf(out, "%s is already up to date.\n", path)
			return nil
		}
		updated = strings.TrimRight(rest, "\n")
		if updated != "" {
			updated += "\n\n"
		}
		updated += block
		fmt.Fprintf(out, "This adds to %s:\n\n%s\n", path, block)
		if !confirm("Continue?") {
			fmt.Fprintln(out, "Nothing changed.")
			return nil
		}
	}
	backup := ""
	if old != nil {
		backup = uniquePath(path + ".bak-" + time.Now().Format("20060102-150405"))
	}
	if err := hook.WriteSettings(path, []byte(updated), backup); err != nil {
		return err
	}
	fmt.Fprintf(out, "Updated %s.\n", path)
	if !remove {
		fmt.Fprintln(out, "Codex asks before it runs tools of an MCP server; allow them in Codex if you want agents to answer on their own.")
	}
	return nil
}

// mcpJSON sets or removes the entry of switchboard in mcpServers of the JSON settings at path.
func mcpJSON(out io.Writer, path string, server hook.MCPServer, remove bool, confirm func(string) bool) error {
	old, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	updated, changed, err := hook.MergeMCPServer(old, "switchboard", server, remove)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if !changed {
		fmt.Fprintf(out, "%s is already up to date.\n", path)
		return nil
	}
	question := fmt.Sprintf("Add switchboard to mcpServers in %s?", path)
	if remove {
		question = fmt.Sprintf("Remove switchboard from mcpServers in %s?", path)
	}
	if !confirm(question) {
		fmt.Fprintln(out, "Nothing changed.")
		return nil
	}
	backup := ""
	if old != nil {
		backup = uniquePath(path + ".bak-" + time.Now().Format("20060102-150405"))
	}
	if err := hook.WriteSettings(path, updated, backup); err != nil {
		return err
	}
	fmt.Fprintf(out, "Updated %s.\n", path)
	return nil
}
