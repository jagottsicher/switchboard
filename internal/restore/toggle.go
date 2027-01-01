package restore

import (
	"slices"
	"strings"

	"github.com/jagottsicher/switchboard/internal/config"
)

// resumeOptions make an agent offer its earlier conversations, or go on with the one of its directory.
var resumeOptions = map[string]string{
	"claude": "--resume", "qwen": "--resume", "gemini": "--resume", "copilot": "--resume",
	"aider": "--restore-chat-history",
}

// ToggleResume changes the command line of an agent between starting anew and resuming an earlier
// conversation, and leaves everything else in it as it is typed. on tells which of both out does. It
// reports false for other programs, for a line that names one conversation or continues the latest,
// and for one it cannot take apart safely.
func ToggleResume(line string) (out string, on, ok bool) {
	line = strings.TrimSpace(line)
	f, ok := splitWords(line)
	if !ok {
		return line, false, false
	}
	p := agentIndex(f)
	// Behind an interpreter or switchboard proxied, the program of the line is another one.
	if p < 0 || p != programIndex(f) || config.ProgramWord(line) != f[p] || slices.Contains(f[p+1:], "--") {
		return line, false, false
	}
	args := f[p+1:]
	end := config.ProgramStart(line) + len(f[p])
	head, tail := line[:end], line[end:]
	var want []string // the words that out must have
	if program(f[p]) == "codex" {
		switch k := subcommand(args); {
		case k < 0:
			out, on = head+" resume"+tail, true
			want = slices.Insert(slices.Clone(f), p+1, "resume")
		case k == 0 && args[0] == "resume" && subcommand(args[1:]) < 0 && !slices.ContainsFunc(args, ofResume):
			want = slices.Delete(slices.Clone(f), p+1, p+2)
			out = head + without(tail, "resume", want[p+1:])
		default: // a prompt, another subcommand, or one conversation
			return line, false, false
		}
	} else {
		option := resumeOptions[program(f[p])]
		k := slices.Index(args, option)
		switch {
		case option == "":
			return line, false, false
		case k >= 0:
			if option == "--resume" && k+1 < len(args) && !isOption(args[k+1]) {
				return line, false, false // it names the conversation
			}
			want = slices.Delete(slices.Clone(f), p+1+k, p+2+k)
			out = head + without(tail, option, want[p+1:])
		case option == "--resume" && (slices.ContainsFunc(args, continues) || subcommand(args) >= 0):
			return line, false, false
		default:
			out, on = line+" "+option, true
			want = append(slices.Clone(f), option)
		}
	}
	// The text was changed, not the words: what came out must be what was meant.
	if got, ok := splitWords(out); !ok || !slices.Equal(got, want) {
		return line, false, false
	}
	return out, on, true
}

// without removes word and the space before it from the text of some arguments, where that leaves the
// words want. It may stand in the text more than once, in quotes or as the start of another word.
func without(text, word string, want []string) string {
	for from := 0; ; {
		k := strings.Index(text[from:], word)
		if k < 0 {
			return text
		}
		k += from
		out := strings.TrimRight(text[:k], " \t") + text[k+len(word):]
		if got, ok := splitWords(out); ok && slices.Equal(got, want) {
			return out
		}
		from = k + len(word)
	}
}

// ofResume reports whether an option belongs to `codex resume` only.
func ofResume(a string) bool {
	return a == "--last" || a == "--all" || a == "--include-non-interactive"
}

// continues reports whether an option already chooses a conversation.
func continues(a string) bool {
	return slices.Contains([]string{"-c", "--continue", "-r", "--session-id"}, a) ||
		strings.HasPrefix(a, "--resume=") || strings.HasPrefix(a, "--session-id=")
}
