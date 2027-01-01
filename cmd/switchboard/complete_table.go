package main

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

// argFinders says what completes the arguments of each command. TestEverythingCompletes makes
// sure that no command is missing.
var argFinders = map[string]finder{
	"peek":    words(anySession, nil),
	"type":    words(anySession, pathOr(say("the text to type, \"-\" to read it from stdin, or a file to upload"))),
	"answer":  words(waitingSession, dialogChoice),
	"attach":  words(otherSession, nil),
	"history": words(anySession, nil),
	"new":     newSession,
	"restore": restorable,
	"restart": otherSession,
	"notify":  say("the message to report"),

	"tell": func(cmd *cobra.Command, args []string, word string) offer {
		if len(args) == 0 && !cmd.Flags().Changed("team") {
			return receiver(cmd, args, word)
		}
		if len(args) == 1 && cmd.Flags().Changed("team") {
			return remainingFlags(cmd)
		}
		return hint("the message, in quotes")
	},

	"team create": words(say("a name for the new team: lower-case letters, digits, dots, dashes or underscores"), newMember),
	"team add":    newMember,
	"team remove": memberToRemove,
	"team rename": words(anyTeam, say("the new name of the team"), nil),
	"team delete": words(anyTeam, nil),
	"team invite": func(*cobra.Command, []string, string) offer { return hint("the agent to invite, as HOST:SESSION") },
	"team leave":  words(joinedTeam, nil),

	"team instructions show":  words(anyTeam, nil),
	"team instructions edit":  words(anyTeam, nil),
	"team instructions set":   words(anyTeam, say("the instructions, or \"-\" to read them from stdin")),
	"team instructions add":   words(anyTeam, say("the paragraph to add, or \"-\" to read it from stdin")),
	"team instructions clear": words(anyTeam, nil),

	"talk relay-key": words(publicKey, nil),

	"guest add":    words(guestToAdd, publicKey, nil),
	"guest remove": words(anyGuest, nil),
	"share":        words(sessionToShare, nil),
	"unshare":      words(sharedSession, nil),

	"chat":           words(chatRoomName, nil),
	"chat post":      words(chatRoomName, say("the message, or \"-\" to read it from stdin")),
	"chat send-file": words(chatRoomName, files, nil),
	"chat save":      words(chatFile, files, nil),
	"chat hide":      words(chatRoomName, nil),
	"chat wipe":      words(chatRoomName, nil),
	"chat who":       words(chatRoomName, nil),

	"host install": words(hostToInstall, nil),

	"proxied":   files,
	"relaunch":  words(files, nil),
	"pane-view": words(nil, nil, nil, nil),
}

var (
	accessOfTeams = fixed("talk\tmembers also send each other messages and files",
		"see\tmembers see each other's status, screen and history")
	accessOfGuests = fixed("view\tsee the session, its screen and its history",
		"send\talso send text and answer dialogs", "attach\talso attach")
	agentsWithHooks = fixed("claude\tClaude Code", "codex\tCodex", "gemini\tGemini CLI", "qwen\tQwen Code",
		"copilot\tGitHub Copilot CLI", "aider\taider")
	agentsWithMCP = fixed("claude\tClaude Code", "codex\tCodex", "gemini\tGemini CLI", "qwen\tQwen Code",
		"copilot\tGitHub Copilot CLI")
	entries = fixed("20", "50", "100", "200")
)

// flagFinders says what completes the value of each flag, as "command --flag", or "--flag" for all
// commands without an entry of their own.
var flagFinders = map[string]finder{
	"--window":   screenWindow,
	"--on":       list(configuredHost),
	"--lines":    entries,
	"--agent":    agentsWithHooks,
	"--settings": files,
	"--command":  say("the hook command; it must run switchboard or swb with the argument hook"),
	"--session":  fullSessionID,

	"peek --lines":    fixed("0\tall, including the scrollback", "20", "40\tthe default", "100", "500"),
	"history --lines": fixed("0\tall", "20\tthe default", "50", "100"),
	"chat --lines":    fixed("0\tall", "20", "50\tthe default", "100"),

	"answer --text": say("the text that goes with the choice"),
	"new --env":     environment,
	"new --in":      fixed("screen\tGNU screen", "tmux\ttmux", "herdr-core\therdr-core"),

	"notify --status": fixed("working\tthe agent is busy", "waiting\tit needs input or a decision",
		"idle\tit finished its turn", "exited\tit has ended", "unknown\tnothing is known"),
	"notify --limit": func(_ *cobra.Command, _ []string, word string) offer {
		if strings.Contains(word, "=") {
			return hint("the used percentage, optionally with @ and the time of the reset: 5h=42 or 7d=83@1764500000")
		}
		return offer{choices: []choice{{value: "5h=", text: "the five-hour window"}, {value: "7d=", text: "the weekly window"}}}
	},
	"notify --account": knownAccount,

	"tell --team":  talkingTeam,
	"tell --file":  files,
	"tell --reply": messageToAnswer,

	"team create --allow": accessOfTeams,
	"team add --allow":    accessOfTeams,
	"team add --to":       teamToJoin,
	"team remove --from":  teamToLeave,

	"talk relay --interval":     fixed("3s\tthe default", "5s", "10s", "30s", "1m"),
	"talk relay-key --sessions": list(sessionPattern),

	"guest add --github": say("the name of a GitHub user, whose public keys are taken"),
	"share --with":       list(guestToShareWith),
	"share --allow":      accessOfGuests,
	"unshare --from":     list(guestWithShare),

	"mcp install --agent":   agentsWithMCP,
	"mcp uninstall --agent": agentsWithMCP,

	"serve --listen":   listenAddress,
	"serve --sessions": list(sessionPattern),

	"statusline --then":             say("the status line command to run with the same input"),
	"notifications deliver --kind":  fixed("waiting", "done"),
	"notifications deliver --since": say("the time of the status change"),
	"proxied --url":                 say("the base URL of the proxy"),
	"proxied --env":                 say("the environment variable for the base URL"),
	"proxied --codex":               say("the profile of Codex to write"),
	"proxied --codex-home":          say("the directory of the configuration of Codex"),
	"proxied --codex-from":          say("the profile of Codex to start from"),
}

// registerCompletions gives every command below root its completion. It panics on an entry for a
// command or flag that does not exist, which every test that builds the root command would notice.
func registerCompletions(root *cobra.Command) {
	// Without this, shells offer files wherever nothing else is known.
	root.CompletionOptions.SetDefaultShellCompDirective(cobra.ShellCompDirectiveNoFileComp)
	args, flags := map[string]bool{}, map[string]bool{}
	var walk func(c *cobra.Command)
	walk = func(c *cobra.Command) {
		path := commandName(c)
		if f := argFinders[path]; f != nil {
			c.ValidArgsFunction = complete(f)
			args[path] = true
		} else if !c.HasSubCommands() {
			// Without arguments to give, the flags are what is left.
			c.ValidArgsFunction = complete(words(nil))
		}
		for _, name := range valueFlags(c) {
			key := path + " --" + name
			f := flagFinders[key]
			if f == nil {
				key = "--" + name
				f = flagFinders[key]
			}
			if f == nil {
				continue
			}
			if err := c.RegisterFlagCompletionFunc(name, complete(f)); err != nil {
				panic(err)
			}
			flags[key] = true
		}
		for _, sub := range c.Commands() {
			walk(sub)
		}
	}
	walk(root)
	for key := range argFinders {
		if !args[key] {
			panic(fmt.Sprintf("completion for a command that does not exist: %q", key))
		}
	}
	for key := range flagFinders {
		if !flags[key] {
			panic(fmt.Sprintf("completion for a flag that does not exist: %q", key))
		}
	}
	if err := findCommand(root, "new").MarkFlagDirname("directory"); err != nil {
		panic(err)
	}
}

func findCommand(root *cobra.Command, name string) *cobra.Command {
	for _, c := range root.Commands() {
		if c.Name() == name {
			return c
		}
	}
	return nil
}
