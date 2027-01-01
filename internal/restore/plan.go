package restore

import (
	"slices"
	"strings"

	"github.com/jagottsicher/switchboard/internal/detect"
)

// How a session is started again.
const (
	// StartShell starts an interactive login shell and types Command into it, if there is one.
	StartShell = "shell"
	// StartAgent starts Command as an agent, as the overview starts one.
	StartAgent = "agent"
)

// Plan is how an entry is started again.
type Plan struct {
	How     string `json:"how"`
	Dir     string `json:"dir,omitempty"`
	Command string `json:"command,omitempty"`
}

// Result tells how restoring one session went.
type Result struct {
	Name string `json:"name"`
	// Session is the ID of the new session.
	Session string `json:"session,omitempty"`
	Plan    Plan   `json:"plan"`
	Warning string `json:"warning,omitempty"`
	Error   string `json:"error,omitempty"`
}

// Select returns the entries of pending named by keys, each the name or the old ID of a session,
// or all if keys is empty, in the order to restore them: sessions without an agent first, so that
// a proxy or server the agents use runs before them. Keys that match nothing get a Result with an
// error in out.
func Select(pending []Entry, keys []string, out *[]Result) []Entry {
	matches := func(e Entry, k string) bool { return e.Name == k || e.ID == k }
	for _, k := range keys {
		if !slices.ContainsFunc(pending, func(e Entry) bool { return matches(e, k) }) {
			*out = append(*out, Result{Name: k, Error: "no such session to restore"})
		}
	}
	var todo []Entry
	for _, e := range pending {
		if len(keys) == 0 || slices.ContainsFunc(keys, func(k string) bool { return matches(e, k) }) {
			todo = append(todo, e)
		}
	}
	slices.SortStableFunc(todo, func(a, b Entry) int {
		switch {
		case a.Agent == b.Agent:
			return 0
		case b.Agent:
			return -1
		}
		return 1
	})
	return todo
}

// PlanFor returns how e is started again. An agent resumes its conversation: Claude Code with
// --resume and its session ID, or --continue without one, and so do Qwen Code and GitHub Copilot
// CLI; Codex with `codex resume`, and Gemini CLI and opencode with the ID they reported. Other agents
// get their command as it was. Anything else gets a shell, in which its command runs again.
func PlanFor(e Entry) Plan {
	if e.Agent && e.Command != "" {
		return Plan{How: StartAgent, Dir: e.Dir, Command: Resume(e.Command, latest(e))}
	}
	return Plan{How: StartShell, Dir: e.Dir, Command: e.Command}
}

// Resume rewrites the command line of an agent so that it continues the conversation id, or the
// latest one if id is empty. Options that chose a conversation are replaced, and a prompt given as
// an argument is left out, so that the resumed agent does not get its first task again. Commands
// of other programs, and command lines with more than one command or with expansions, stay as
// they are.
func Resume(command, id string) string {
	f, ok := splitWords(command)
	if !ok {
		return command
	}
	args, ok := ResumeArgs(f, id)
	if !ok {
		return command
	}
	return Join(args)
}

// ResumeArgs is Resume for the words of a command line. It reports false if they do not start an
// agent that can continue a conversation.
func ResumeArgs(f []string, id string) ([]string, bool) {
	p := agentIndex(f)
	if p < 0 {
		return f, false
	}
	head, args := f[:p+1], f[p+1:]
	switch program(f[p]) {
	case "claude", "qwen":
		args = dropPrompt(drop(args, map[string]bool{"-r": true, "--resume": true, "--session-id": true},
			map[string]bool{"-c": true, "--continue": true, "--fork-session": true}), nil)
		if id != "" {
			args = append(args, "--resume", id)
		} else {
			args = append(args, "--continue")
		}
	case "copilot":
		args = dropPrompt(drop(args, map[string]bool{"--resume": true}, map[string]bool{"--continue": true}), nil)
		if id != "" {
			args = append(args, "--resume="+id)
		} else {
			args = append(args, "--continue")
		}
	case "gemini", "opencode":
		option := map[string]string{"gemini": "--resume", "opencode": "--session"}[program(f[p])]
		if id == "" {
			return f, false // without an ID they may fail when there is no conversation yet
		}
		args = append(dropPrompt(drop(args, map[string]bool{"-r": true, "-s": option == "--session", option: true},
			map[string]bool{"--continue": true, "-c": option == "--session"}), nil), option, id)
	case "aider":
		if !slices.Contains(args, "--restore-chat-history") {
			args = append(slices.Clone(args), "--restore-chat-history")
		}
	case "codex":
		// Options may stand before the subcommand. The conversation it resumed or forked goes with the
		// prompt below.
		if k := subcommand(args); k >= 0 && (args[k] == "resume" || args[k] == "fork") {
			args = slices.Delete(slices.Clone(args), k, k+1)
		}
		// -C names the directory, so that Codex does not ask whether to resume in the one
		// it was started in.
		args = append(dropPrompt(drop(args, map[string]bool{"-C": true, "--cd": true},
			// Resuming must not make another worktree.
			map[string]bool{"--last": true, "--worktree": true}), codexFlagsAlone), "-C", ".")
		if id != "" {
			args = append([]string{"resume", id}, args...)
		} else {
			args = append([]string{"resume", "--last"}, args...)
		}
	default:
		return f, false
	}
	return append(slices.Clone(head), args...), true
}

// WithoutConversation removes from the words of a command line what ResumeArgs added for Claude Code,
// to start it in a new conversation.
func WithoutConversation(f []string, id string) []string {
	if n := len(f); n > 2 && f[n-2] == "--resume" && f[n-1] == id {
		return f[:n-2]
	}
	return f
}

// WithMode lets the words of a command line start Claude Code in the permission mode it was in:
// a resumed conversation starts in the default one otherwise. It never grants more than that mode.
func WithMode(f []string, mode string) []string {
	p := agentIndex(f)
	if mode == "" || p < 0 || program(f[p]) != "claude" {
		return f
	}
	args := drop(f[p+1:], map[string]bool{"--permission-mode": true}, nil)
	if mode != "bypassPermissions" {
		for k, a := range args {
			if a == "--dangerously-skip-permissions" {
				args[k] = "--allow-dangerously-skip-permissions" // still offered, but not on
			}
		}
	}
	return append(append(slices.Clone(f[:p+1]), "--permission-mode", mode), args...)
}

// LineWithMode is WithMode for a command line.
func LineWithMode(line, mode string) string {
	if f, ok := splitWords(line); ok && mode != "" {
		return Join(WithMode(f, mode))
	}
	return line
}

// LineWithoutConversation is WithoutConversation for a command line.
func LineWithoutConversation(line, id string) string {
	if f, ok := splitWords(line); ok {
		return Join(WithoutConversation(f, id))
	}
	return line
}

// flagsAlone are options of the agents that take no value, so that a word after them is a prompt.
var flagsAlone = map[string]bool{"--dangerously-skip-permissions": true, "--allow-dangerously-skip-permissions": true,
	"--verbose": true, "--ide": true, "--chrome": true, "--no-chrome": true, "--strict-mcp-config": true,
	"--dangerously-bypass-approvals-and-sandbox": true, "--yolo": true, "--full-auto": true, "--oss": true,
	"--search": true, "--no-alt-screen": true}

// codexFlagsAlone are those of Codex, some of which take a value for another agent.
var codexFlagsAlone = map[string]bool{"--no-daemon": true, "--approve-for-me": true, "--strict-config": true,
	"--dangerously-bypass-hook-trust": true, "--worktree": true, "--last": true, "--all": true,
	"--include-non-interactive": true}

// subcommand returns the index of the first of the args of Codex that is neither an option nor the value of one,
// or -1.
func subcommand(args []string) int {
	for k, a := range args {
		if a == "--" {
			break
		}
		if !isOption(a) && (k == 0 || !takesValue(args[k-1], codexFlagsAlone)) {
			return k
		}
	}
	return -1
}

// takesValue reports whether the word after a is its value. alone are options that take none, besides
// flagsAlone.
func takesValue(a string, alone map[string]bool) bool {
	return isOption(a) && !strings.Contains(a, "=") && !flagsAlone[a] && !alone[a]
}

func isOption(a string) bool { return len(a) > 1 && a[0] == '-' }

// dropPrompt removes the arguments that are not options and do not follow an option as its value:
// the prompt an agent was started with. Everything after "--" is a prompt.
func dropPrompt(args []string, alone map[string]bool) []string {
	var out []string
	for k, a := range args {
		if a == "--" {
			break
		}
		prev := ""
		if k > 0 {
			prev = args[k-1]
		}
		if !isOption(a) && !takesValue(prev, alone) {
			continue
		}
		out = append(out, a)
	}
	return out
}

// splitWords splits a command line into its words as a POSIX shell does, with single and double
// quotes and backslashes. It reports false for a line it cannot take apart safely: an unclosed
// quote, or anything a shell would do more with than run one command, such as ;, |, & or $.
func splitWords(line string) ([]string, bool) {
	var words []string
	var cur strings.Builder
	inWord := false
	rs := []rune(line)
	for k := 0; k < len(rs); k++ {
		r := rs[k]
		switch {
		case r == ' ' || r == '\t' || r == '\n':
			if inWord {
				words, inWord = append(words, cur.String()), false
				cur.Reset()
			}
			continue
		case r == '\'':
			end := slices.Index(rs[k+1:], '\'')
			if end < 0 {
				return nil, false
			}
			cur.WriteString(string(rs[k+1 : k+1+end]))
			k += end + 1
		case r == '"':
			k++
			for ; k < len(rs) && rs[k] != '"'; k++ {
				switch {
				case rs[k] == '$' || rs[k] == '`':
					return nil, false
				case rs[k] == '\\' && k+1 < len(rs) && strings.ContainsRune("\\\"$`", rs[k+1]):
					k++
				}
				cur.WriteRune(rs[k])
			}
			if k >= len(rs) {
				return nil, false
			}
		case r == '\\':
			if k+1 >= len(rs) {
				return nil, false
			}
			k++
			cur.WriteRune(rs[k])
		case strings.ContainsRune(";&|<>()$`*?[]{}#", r):
			return nil, false
		default:
			cur.WriteRune(r)
		}
		inWord = true
	}
	if inWord {
		words = append(words, cur.String())
	}
	return words, true
}

// programIndex returns the index of the program in the words of a command line, after env, exec
// and variable assignments, or -1.
func programIndex(f []string) int {
	return slices.IndexFunc(f, func(w string) bool {
		return w != "env" && w != "exec" && !assignment(w)
	})
}

// agentIndex returns the index of the agent among the words of a command line, or -1: behind env,
// behind `switchboard proxied --url URL --`, and behind the interpreter that runs its script, as
// npm installs Codex.
func agentIndex(f []string) int {
	p := programIndex(f)
	if p < 0 {
		return -1
	}
	switch name := program(f[p]); {
	case detect.Programs[name]:
		return p
	case (name == "node" || name == "bun") && p+1 < len(f) && detect.Programs[program(f[p+1])]:
		return p + 1
	case (name == "switchboard" || name == "swb") && p+1 < len(f) && f[p+1] == "proxied":
		if k := slices.Index(f, "--"); k > p {
			if q := agentIndex(f[k+1:]); q >= 0 {
				return k + 1 + q
			}
		}
	}
	return -1
}

// startsAgent reports whether a command line starts an agent.
func startsAgent(command string) bool {
	f, ok := splitWords(command)
	if !ok {
		f = strings.Fields(command)
	}
	return agentIndex(f) >= 0
}

// drop removes the options in withValue together with a value that follows them, and the
// options in alone. "--opt=value" counts as the option.
func drop(args []string, withValue, alone map[string]bool) []string {
	var out []string
	for k := 0; k < len(args); k++ {
		name, _, hasValue := strings.Cut(args[k], "=")
		switch {
		case alone[args[k]]:
		case withValue[name] && hasValue:
		case withValue[args[k]]:
			if k+1 < len(args) && !strings.HasPrefix(args[k+1], "-") {
				k++
			}
		default:
			out = append(out, args[k])
		}
	}
	return out
}

// assignment reports whether w sets an environment variable: NAME=value.
func assignment(w string) bool {
	name, _, ok := strings.Cut(w, "=")
	if !ok || name == "" {
		return false
	}
	for k, r := range name {
		if !(r == '_' || r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || k > 0 && r >= '0' && r <= '9') {
			return false
		}
	}
	return true
}

// isUUID reports whether s has the form of a UUID, as the session IDs of the agents do.
func isUUID(s string) bool {
	if len(s) != 36 {
		return false
	}
	for k, r := range s {
		switch k {
		case 8, 13, 18, 23:
			if r != '-' {
				return false
			}
		default:
			if !strings.ContainsRune("0123456789abcdefABCDEF", r) {
				return false
			}
		}
	}
	return true
}
