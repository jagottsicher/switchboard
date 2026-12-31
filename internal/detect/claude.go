package detect

import (
	"regexp"
	"slices"
	"strings"

	"github.com/jagottsicher/switchboard/internal/state"
)

// Claude Code shows an input line that starts with "❯" and a no-break space, with a footer
// below it. While it works, the footer says "esc to interrupt". A dialog (permission, question,
// trust) replaces input line and footer and ends with a line that offers "Esc to cancel". A
// permission dialog also offers "Tab to amend", which identifies it even when a very narrow
// window wraps its choices beyond recognition.
//
// A hardcopy of screen 4.09 turns "❯" into "o", so the input line starts with "o" and a no-break
// space. Lines of the transcript start with "❯" or "o" and a normal space, and shell prompts
// use normal spaces as well, so the no-break space is what identifies the input line.
//
// The agent's screen must also end with one of its own lines: the input line, an indented
// footer line, or the line offering "Esc to cancel". Agent output shown secondhand, by peek in
// a shell or in the preview of the overview, is followed by a prompt or a help line at the left
// edge and is not taken for an agent.
//
// Menus such as /config, /model or /permissions replace the input line as well and end with an
// indented line offering "Esc to cancel", "Esc to close" or "Esc to go back". They can be opened
// while the agent works, so they say nothing about its state and are reported as unknown.

const claudeCodeName = "claude-code"

// IsClaudeCode reports whether r comes from the detector of Claude Code.
func (r Result) IsClaudeCode() bool { return r.Agent == claudeCodeName }

func isInputLine(l string) bool {
	l = strings.TrimLeft(l, " ")
	return strings.HasPrefix(l, "o\u00a0") || strings.HasPrefix(l, "❯\u00a0")
}

// spinner matches the status line of older versions above the input box, such as
// "✻ Cogitating… (12s · ↑ 1.2k tokens · esc to interrupt)".
var spinner = regexp.MustCompile(`\(.*esc to interrupt\)\s*$`)

// working reports whether the footer shows that the agent works: "esc to interrupt" in the hint
// line below the input line, or in a spinner line above it. Anywhere else it is text of the
// transcript, which may well talk about pressing esc.
func working(footer []string) bool {
	below := false
	for _, l := range footer {
		switch {
		case isInputLine(l):
			below = true
		case below && strings.Contains(l, "esc to interrupt"):
			return true
		case spinner.MatchString(l):
			return true
		}
	}
	return false
}

// moreLines matches the line that tells that a dialog does not fit into the window.
var moreLines = regexp.MustCompile(`^\s*\S\s+\d+ more lines?\s*$`)

// placeholder matches the suggestion an empty input line shows, such as `Try "how do I log an
// error?"`. A hardcopy has no colors, so it looks like typed text otherwise.
var placeholder = regexp.MustCompile(`^Try ".*"$`)

// draft returns the text that stands in the input line, or "" for an empty one.
func draft(l string) string {
	l = strings.TrimLeft(l, " ")
	_, rest, _ := strings.Cut(l, "\u00a0")
	rest = strings.TrimSpace(strings.Trim(rest, "\u00a0"))
	if placeholder.MatchString(rest) {
		return ""
	}
	return rest
}

// faint matches a line that is all in faint text after the input marker.
var faint = regexp.MustCompile("^\u00a0(?:\x1b\\[0?m)*\x1b\\[(?:0;)?2(?:;[0-9;]*)?m[^\x1b]*(?:\x1b\\[[0-9;]*m)*\\s*$")

// Suggested reports whether the text in the input line is only a suggestion of the agent, which
// it shows in faint text. lines are the visible lines with their colors as SGR sequences.
func Suggested(lines []string) bool {
	for i := len(lines) - 1; i >= 0; i-- {
		if k := strings.Index(lines[i], "❯\u00a0"); k >= 0 {
			return faint.MatchString(lines[i][k+len("❯"):])
		}
	}
	return false
}

// modes are the names of the permission modes below the input line, and as an option.
var modes = []struct{ shown, option string }{{"auto mode on", "auto"}, {"accept edits on", "acceptEdits"},
	{"plan mode on", "plan"}, {"bypass permissions on", "bypassPermissions"}, {"manual mode on", "manual"},
	{"don't ask on", "dontAsk"}}

// mode returns the permission mode that the hint line below the input line shows, or "".
func mode(footer []string) string {
	below := false
	for _, l := range footer {
		if isInputLine(l) {
			below = true
			continue
		}
		for _, m := range modes {
			if k := strings.Index(l, m.shown); below && k >= 0 && k < 12 {
				return m.option
			}
		}
	}
	return ""
}

func claudeCode(lines []string) (Result, bool) {
	tail := bottom(lines, 20)
	if len(tail) == 0 {
		return Result{}, false
	}
	footer := tail[max(len(tail)-6, 0):]
	input := false
	inputLine := ""
	for _, l := range footer {
		if isInputLine(l) {
			input, inputLine = true, l
		}
	}
	last := tail[len(tail)-1]
	if strings.TrimSpace(last) == codexConfirm {
		return Result{}, false
	}
	help := strings.ToLower(last) // versions differ in the case of these hints
	if !isInputLine(last) && !strings.HasPrefix(last, " ") && !strings.Contains(help, "esc to cancel") {
		return Result{}, false
	}

	if input && working(footer) {
		return Result{Agent: claudeCodeName, Status: state.StatusWorking}, true
	}
	if strings.Contains(help, "esc to cancel") {
		question, options := dialog(tail[:len(tail)-1])
		if (question != "" && len(options) >= 2) ||
			strings.Contains(help, "enter to confirm") || strings.Contains(help, "enter to select") ||
			strings.Contains(help, "tab to amend") {
			return Result{Agent: claudeCodeName, Status: state.StatusWaiting, Question: question, Options: options,
				Clipped: slices.ContainsFunc(footer, moreLines.MatchString)}, true
		}
	}
	if input {
		return Result{Agent: claudeCodeName, Status: state.StatusIdle, Draft: draft(inputLine), Mode: mode(footer)}, true
	}
	if isMenuLine(last) {
		return Result{Agent: claudeCodeName, Status: state.StatusUnknown}, true
	}
	return Result{}, false
}

// isMenuLine reports whether l is the help line at the bottom of one of the agent's menus.
func isMenuLine(l string) bool {
	if !strings.HasPrefix(l, " ") {
		return false
	}
	l = strings.ToLower(l)
	for _, s := range []string{"esc to cancel", "esc to close", "esc to go back"} {
		if strings.Contains(l, s) {
			return true
		}
	}
	return false
}
