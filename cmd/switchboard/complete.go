package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/jagottsicher/switchboard/internal/completion"
	"github.com/jagottsicher/switchboard/internal/mux"
	"github.com/jagottsicher/switchboard/internal/safetext"
	"github.com/jagottsicher/switchboard/internal/state"
)

// Completion of the command line. The scripts of internal/completion call switchboard __complete
// on every Tab, and cobra calls the functions registered here. They only read: a Tab writes
// nothing, starts no connection to another host and types into no session. registerCompletions
// names what goes where, complete_values.go finds the values.

// completionTimeout bounds how long a Tab may take. Swappable for tests.
var completionTimeout = 1500 * time.Millisecond

// choice is a value offered for a word.
type choice struct {
	value, text string
	// also is another spelling of the value that finds it, such as the bare name of a session that
	// must be given with its PID because another one has the same name.
	also string
	// flag marks a flag; nothing else may start with a dash.
	flag bool
}

// offer is what completes a word.
type offer struct {
	choices []choice
	// hint is shown when there is nothing to choose from, for instance for a text to write.
	hint string
	// files lets the shell complete files as well, if there are no choices.
	files bool
	// extension lets the shell complete directories and files that end in it.
	extension string
}

func hint(format string, args ...any) offer { return offer{hint: fmt.Sprintf(format, args...)} }

// finder returns what may stand at a place of the command line. args are the arguments before
// it, word is what is typed of it.
type finder func(cmd *cobra.Command, args []string, word string) offer

// rawWords are the words of the command line being completed, as the shell sent them. cobra does
// not tell where a "--" stood.
var rawWords []string

// isCompletion reports whether cmd only serves completion. Such a command must not create the
// configuration file: shells call it on every Tab and in their startup files.
func isCompletion(cmd *cobra.Command) bool {
	for c := cmd; c != nil; c = c.Parent() {
		if c.Name() == cobra.ShellCompRequestCmd || c.Name() == "completion" {
			return true
		}
	}
	return false
}

// complete turns find into a function for cobra.
func complete(find finder) cobra.CompletionFunc {
	return func(cmd *cobra.Command, args []string, word string) ([]cobra.Completion, cobra.ShellCompDirective) {
		done := make(chan offer, 1)
		go func() {
			var o offer
			defer func() {
				if recover() != nil {
					o = offer{}
				}
				done <- o
			}()
			o = find(cmd, args, word)
		}()
		var o offer
		select {
		case o = <-done:
		case <-time.After(completionTimeout):
			o = hint("no answer in time")
		}
		if o.extension != "" {
			return []cobra.Completion{o.extension}, cobra.ShellCompDirectiveFilterFileExt
		}
		var out []cobra.Completion
		for _, c := range matching(o.choices, word) {
			out = append(out, cobra.CompletionWithDesc(c.value, describe(c.text)))
		}
		directive := cobra.ShellCompDirectiveNoFileComp | cobra.ShellCompDirectiveKeepOrder
		if len(out) == 0 {
			if o.hint != "" {
				out = cobra.AppendActiveHelp(nil, safetext.Line(o.hint))
			}
			if o.files {
				directive = cobra.ShellCompDirectiveDefault
			}
		}
		return out, directive
	}
}

// maxText is how much of a description is sent; shells cut it to the width of the terminal.
const maxText = 200

func describe(text string) string {
	return strings.Join(strings.Fields(safetext.Clip(safetext.Line(text), maxText)), " ")
}

// usable reports whether value can stand on a command line as it is. Names may come from other
// people and other hosts: one with a control character could do things to the terminal, one with a
// dash in front would become a flag, and shells cannot carry blanks around it.
func usable(value string) bool {
	return value != "" && value == safetext.Line(value) && value == strings.TrimSpace(value) &&
		!strings.HasPrefix(value, "_activeHelp_")
}

// matching returns the choices that complete word, each value once: those that start with it, or
// else those that contain it, regardless of case, so that a part of a name is enough. What stands
// before the last colon or comma, a host or the names of a list so far, must be the same.
func matching(choices []choice, word string) []choice {
	seen := map[string]bool{}
	var start, inside []choice
	lower := strings.ToLower(word)
	i := strings.LastIndexAny(word, ":,") + 1
	kept, part := word[:i], lower[len(strings.ToLower(word[:i])):]
	for _, c := range choices {
		if !usable(c.value) || !c.flag && strings.HasPrefix(c.value, "-") || seen[c.value] {
			continue
		}
		switch {
		case strings.HasPrefix(c.value, word), c.also != "" && strings.HasPrefix(c.also, word):
			start = append(start, c)
		case strings.Contains(strings.ToLower(c.value), lower),
			i > 0 && strings.HasPrefix(c.value, kept) && strings.Contains(strings.ToLower(c.value[i:]), part):
			inside = append(inside, c)
		default:
			continue
		}
		seen[c.value] = true
	}
	if len(start) > 0 {
		return start
	}
	return inside
}

// without leaves out the choices whose value was given already.
func without(choices []choice, given ...string) []choice {
	return slices.DeleteFunc(choices, func(c choice) bool { return slices.Contains(given, c.value) })
}

// list completes a flag that takes several names separated by commas: the names before the last
// comma stay in front of each value and are not offered again.
func list(find finder) finder {
	return func(cmd *cobra.Command, args []string, word string) offer {
		i := strings.LastIndex(word, ",") + 1
		o := find(cmd, args, word[i:])
		if i == 0 {
			return o
		}
		o.choices = without(o.choices, strings.Split(word[:i-1], ",")...)
		for j := range o.choices {
			o.choices[j].value = word[:i] + o.choices[j].value
			o.choices[j].also = ""
		}
		return o
	}
}

// fixed offers values given as "value\tdescription".
func fixed(values ...string) finder {
	return func(*cobra.Command, []string, string) offer {
		var o offer
		for _, v := range values {
			value, text, _ := strings.Cut(v, "\t")
			o.choices = append(o.choices, choice{value: value, text: text})
		}
		return o
	}
}

// say offers nothing to choose, but says what is expected.
func say(text string) finder {
	return func(*cobra.Command, []string, string) offer { return offer{hint: text} }
}

// files lets the shell complete files.
func files(*cobra.Command, []string, string) offer { return offer{files: true} }

// words offers each argument what its finder finds; the last finder is used for all further ones.
// A nil finder means that no argument is left to give: then the flags of the command are offered.
func words(finders ...finder) finder {
	return func(cmd *cobra.Command, args []string, word string) offer {
		f := finders[min(len(args), len(finders)-1)]
		if f == nil {
			return remainingFlags(cmd)
		}
		return f(cmd, args, word)
	}
}

// unasked are flags that skip a question or a safeguard. They are not offered unless a dash is
// typed: the only value there is goes into the line on Tab, and nobody asked for these.
var unasked = []string{"yes", "force", "forget"}

// remainingFlags offers the flags of cmd that can still be given.
func remainingFlags(cmd *cobra.Command) offer {
	var o offer
	cmd.Flags().VisitAll(func(f *pflag.Flag) {
		if f.Hidden || f.Changed && !takesSeveral(f) || f.Name == "help" || slices.Contains(unasked, f.Name) {
			return
		}
		o.choices = append(o.choices, choice{value: "--" + f.Name, text: f.Usage, flag: true})
	})
	if len(o.choices) == 0 {
		o.hint = "nothing more to give; press Enter"
	}
	return o
}

func takesSeveral(f *pflag.Flag) bool {
	_, ok := f.Value.(pflag.SliceValue)
	return ok
}

// pathOr offers files once word looks like a path, and find before that.
func pathOr(find finder) finder {
	return func(cmd *cobra.Command, args []string, word string) offer {
		if strings.Contains(word, "/") || strings.HasPrefix(word, "~") || strings.HasPrefix(word, ".") {
			return offer{files: true}
		}
		return find(cmd, args, word)
	}
}

// flagValue returns the value of a flag given before the cursor.
func flagValue(cmd *cobra.Command, name string) string {
	if f := cmd.Flags().Lookup(name); f != nil && f.Changed {
		return f.Value.String()
	}
	return ""
}

// flagValues returns the values of a flag that takes several. cobra parses the flags twice when it
// completes, so each may be there twice.
func flagValues(cmd *cobra.Command, name string) []string {
	f := cmd.Flags().Lookup(name)
	if f == nil || !f.Changed {
		return nil
	}
	if s, ok := f.Value.(pflag.SliceValue); ok {
		return s.GetSlice()
	}
	return nil
}

// commandName is the command line that leads to cmd, without the name of the program.
func commandName(cmd *cobra.Command) string {
	_, name, _ := strings.Cut(cmd.CommandPath(), " ")
	return name
}

// valueFlags returns the names of the flags of cmd that take a value.
func valueFlags(cmd *cobra.Command) []string {
	var names []string
	cmd.LocalFlags().VisitAll(func(f *pflag.Flag) {
		if f.NoOptDefVal == "" {
			names = append(names, f.Name)
		}
	})
	return names
}

func newCompletionCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "completion",
		Short: "Print the script that completes commands, sessions, teams and more with Tab",
		Long: "Prints the script that lets your shell complete the command line with Tab: commands and\n" +
			"flags, and the sessions, teams, guests, hosts, chat rooms and dialog choices there are at\n" +
			"that moment. It serves both names of the program, switchboard and swb.\n\n" +
			"The packages and Homebrew install the scripts. Otherwise, add one line to the startup file\n" +
			"of your shell and open a new terminal:\n\n" +
			"  bash  ~/.bashrc                   eval \"$(switchboard completion bash)\"\n" +
			"  zsh   ~/.zshrc, after compinit    eval \"$(switchboard completion zsh)\"\n" +
			"  fish  ~/.config/fish/config.fish  switchboard completion fish | source\n\n" +
			"PowerShell: switchboard completion powershell | Out-String | Invoke-Expression",
	}
	for _, shell := range completion.Shells {
		var plain bool
		sub := &cobra.Command{
			Use:   shell,
			Short: "Print the completion script for " + shell,
			Args:  cobra.NoArgs,
			RunE: func(cmd *cobra.Command, _ []string) error {
				s, err := completion.Script(shell, !plain)
				if err != nil {
					return err
				}
				_, err = fmt.Fprint(cmd.OutOrStdout(), s)
				return err
			},
		}
		sub.Flags().BoolVar(&plain, "no-descriptions", false, "offer the values without descriptions")
		cmd.AddCommand(sub)
	}
	return cmd
}

// afterDash reports whether the word being completed stands behind a "--".
func afterDash() bool {
	return len(rawWords) > 1 && slices.Contains(rawWords[:len(rawWords)-1], "--")
}

// ownSession is the screen session this process runs in, or "", by its last known name: a session
// that was renamed keeps the old one in $STY.
func ownSession() string {
	sty := mux.Own(os.Getenv)
	if dir, err := state.DefaultDir(); err == nil && sty != "" {
		return state.CurrentSession(dir, sty)
	}
	return sty
}
