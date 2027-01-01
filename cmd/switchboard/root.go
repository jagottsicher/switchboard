package main

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/charmbracelet/x/term"
	"github.com/spf13/cobra"

	"github.com/jagottsicher/switchboard/internal/config"
	"github.com/jagottsicher/switchboard/internal/tui"
)

const (
	longName  = "switchboard"
	shortName = "swb"
)

// progName returns the name to show in help and usage: shortName when the binary is called
// through a link or copy named swb, otherwise longName.
func progName(arg0 string) string {
	if filepath.Base(arg0) == shortName {
		return shortName
	}
	return longName
}

// rootName returns the name of the root command for the command line args. Completion always has
// the long one: cobra reads the settings a script passes on from variables named after it.
func rootName(args []string) string {
	if len(args) > 1 && strings.HasPrefix(args[1], cobra.ShellCompRequestCmd) {
		return longName
	}
	return progName(args[0])
}

// runTUI starts the interactive overview. Swappable for tests.
var runTUI = tui.Run

// createConfig writes the example configuration file if there is none. Swappable for tests.
var createConfig = config.Create

// isTerminal reports whether f is a terminal. Swappable for tests.
var isTerminal = func(f *os.File) bool {
	return term.IsTerminal(f.Fd())
}

// terminalSize returns the size of the terminal on standard output, or false if there is none.
// Swappable for tests.
var terminalSize = func() (cols, rows int, ok bool) {
	if !isTerminal(os.Stdout) {
		return 0, 0, false
	}
	cols, rows, err := term.GetSize(os.Stdout.Fd())
	return cols, rows, err == nil && cols > 0 && rows > 0
}

// machineCommand marks, as an annotation, a command that agents, hooks or ssh call rather than
// people. It does not create the configuration file: that would appear on agent hosts without
// anyone asking, and hooks run on every tool call.
const machineCommand = "machine"

// byMachine are the annotations of such a command.
var byMachine = map[string]string{machineCommand: "true"}

// newRootCmd builds the root command with all subcommands. Without a subcommand, it starts the
// interactive overview.
func newRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:   rootName(os.Args),
		Short: "Control room for coding agents running in tmux, GNU screen and herdr-core",
		Long: "Switchboard shows the status of agents in tmux, GNU screen and herdr-core, here and on other\n" +
			"machines, sends them input, answers their dialogs and attaches when needed.\n\n" +
			"Without a command, it starts the interactive overview.\n" +
			"swb is the short name: link or copy the binary as swb to use it.",
		Version:      versionInfo(),
		SilenceUsage: true,
		// Every command creates the configuration file with commented examples first, so that
		// there is one to edit even if the first command run is not the overview; it continues
		// without one if that fails.
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			if isCompletion(cmd) {
				rawWords = slices.Clone(args)
				return nil
			}
			// serve --stdio is called by a switchboard on another machine over ssh.
			stdio := cmd.Flags().Lookup("stdio")
			if cmd.Annotations[machineCommand] == "" && (stdio == nil || stdio.Value.String() != "true") {
				_, _, _ = createConfig()
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, _ []string) error {
			if !isTerminal(os.Stdin) || !isTerminal(os.Stdout) {
				return errors.New("the interactive overview needs a terminal " +
					"(use ssh -t for remote hosts); for scripts, use a command such as list")
			}
			return runTUI()
		},
	}
	root.SetVersionTemplate("{{.Name}} {{.Version}}\n")
	root.AddCommand(newListCmd(), newPeekCmd(), newTypeCmd(), newTellCmd(), newAnswerCmd(), newAttachCmd(), newNewCmd(), newHistoryCmd(),
		newHookCmd(), newStatusLineCmd(), newNotifyCmd(), newNotificationsCmd(), newHooksCmd(), newHostCmd(), newServeCmd(),
		newGuestCmd(), newShareCmd(), newUnshareCmd(), newTeamCmd(), newTalkCmd(), newMCPCmd(), newRestoreCmd(), newRestartCmd(), newRelaunchCmd(), newPaneViewCmd(), newChatCmd(), newProxiedCmd(), newCompletionCmd())
	registerCompletions(root)
	refuseUnknownSubcommands(root)
	markUsageErrors(root)
	return root
}
