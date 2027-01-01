package detect

import (
	"regexp"
	"slices"
	"strings"

	"github.com/jagottsicher/switchboard/internal/state"
)

// Codex shows an input line that starts with "›" at the left edge, and below it a line with the
// model and the working directory. While it works, a line above says "esc to interrupt". A dialog
// replaces the input line and ends with "Press enter to confirm or esc to cancel", or with "Press
// enter to continue" for the questions at its start.
//
// A hardcopy of screen 4.09 turns "›" into ":" and "•" into a quotation mark.

const codexName = "codex"

// IsCodex reports whether r comes from the detector of Codex.
func (r Result) IsCodex() bool { return r.Agent == codexName }

var (
	codexInput  = regexp.MustCompile(`^[›:] (.*)$`)
	codexFooter = regexp.MustCompile(`^  \S.* · [~/]`)
	codexBusy   = regexp.MustCompile(`^\S .*\((?:\d+[hms] ?)+.{1,3} ?esc to interrupt\)`)
	// codexSamples are the suggestions an empty input line shows.
	codexSamples = []string{"Ask Codex to do anything", "Explain this codebase", "Summarize recent commits",
		"Implement {feature}", "Find and fix a bug in @filename", "Write tests for @filename",
		"Improve documentation in @filename", "Run /review on my current changes", "Use /skills to list available skills"}
)

// codexConfirm is the last line of its permission dialog.
const codexConfirm = "Press enter to confirm or esc to cancel"

// codexOffer is the last line where it offers another model. The dot is one of the characters that a
// hardcopy of screen 4.09 keeps.
const codexOffer = "enter/esc confirm · ^c quit"

func codex(lines []string) (Result, bool) {
	tail := bottom(lines, 24)
	if len(tail) < 2 {
		return Result{}, false
	}
	last := tail[len(tail)-1]
	switch strings.TrimSpace(last) {
	case codexConfirm:
		question, options := codexDialog(tail[:len(tail)-1])
		return Result{Agent: codexName, Status: state.StatusWaiting, Question: question, Options: options}, true
	case codexOffer:
		// The offer of another model at the start.
		question, options := dialog(tail[:len(tail)-1])
		for _, l := range tail {
			if l = strings.TrimSpace(l); strings.HasPrefix(l, "Meet ") {
				question = l
			}
		}
		if len(options) < 2 {
			return Result{}, false
		}
		return Result{Agent: codexName, Status: state.StatusWaiting, Question: question, Options: options}, true
	case "enter confirm · esc skip":
		// Whether to trust new hooks. Like the trust in a directory, it is left without choices, so that
		// it is answered by hand.
		for _, l := range tail {
			if strings.TrimSpace(l) == "Hooks need review" {
				return Result{Agent: codexName, Status: state.StatusWaiting, Question: "Hooks need review"}, true
			}
		}
		return Result{}, false
	case "Press enter to continue":
		// Whether to trust the directory, or to update. Other programs ask like this as well.
		text := strings.Join(tail, "\n")
		_, options := codexDialog(tail[:len(tail)-1])
		switch {
		case strings.Contains(text, "Do you trust the contents of this directory?"):
			// Left without choices, so that it is answered by hand.
			return Result{Agent: codexName, Status: state.StatusWaiting,
				Question: "Do you trust the contents of this directory?"}, true
		case strings.Contains(text, "github.com/openai/codex") && len(options) > 0:
			return Result{Agent: codexName, Status: state.StatusWaiting, Question: "Update Codex?", Options: options}, true
		}
		return Result{}, false
	}
	// Since version 0.180, the title of the conversation follows in the footer, which takes further lines
	// in a narrow terminal, a line with hints stands below it, and rules around the input.
	foot := len(tail) - 1
	for !codexFooter.MatchString(tail[foot]) {
		if !strings.HasPrefix(tail[foot], "  ") || foot == 0 || foot < len(tail)-5 {
			return Result{}, false
		}
		foot--
	}
	// A draft may take several lines; those after the first are indented.
	for i := foot - 1; i >= 0 && i >= foot-8; i-- {
		if isRule(tail[i]) {
			continue
		}
		m := codexInput.FindStringSubmatch(tail[i])
		if m == nil {
			if !strings.HasPrefix(tail[i], "  ") {
				return Result{}, false
			}
			continue
		}
		above := tail[:i]
		if i > 0 && isRule(tail[i-1]) {
			above = tail[:i-1]
		}
		if slices.ContainsFunc(above[max(len(above)-4, 0):], codexBusy.MatchString) {
			return Result{Agent: codexName, Status: state.StatusWorking}, true
		}
		draft := strings.TrimSpace(m[1])
		if slices.Contains(codexSamples, draft) {
			draft = ""
		}
		return Result{Agent: codexName, Status: state.StatusIdle, Draft: draft}, true
	}
	return Result{}, false
}

// isRule reports whether l is a horizontal line. A hardcopy of screen 4.09 has one other character in
// its place, over the whole width.
func isRule(l string) bool {
	r := []rune(strings.TrimSpace(l))
	return len(r) >= 20 && !strings.HasPrefix(l, " ") && strings.Count(string(r), string(r[0])) == len(r)
}

// codexDialog reads the question and the choices of a dialog. The command that Codex asks for
// stands between the two and is what the user has to know, so it becomes part of the question.
func codexDialog(lines []string) (question string, options []string) {
	question, options = dialog(lines)
	command := ""
	for i := len(lines) - 1; i >= 0; i-- {
		l := strings.TrimSpace(lines[i])
		if c, ok := strings.CutPrefix(l, "$ "); ok && command == "" {
			command = c
		}
		if strings.HasPrefix(l, "Would you like to ") {
			question = l
			break
		}
	}
	if command != "" {
		question = strings.TrimSpace(question + " " + command)
	}
	return question, options
}
