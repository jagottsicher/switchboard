package detect

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/state"
)

// The fixtures are hardcopies taken with screen 4.09 from Claude Code 2.1, cut to the bottom
// lines. They go through the same decoding as real hardcopies. The utf8-* files are the same
// screens as a screen version that writes correct UTF-8 would produce them.
func fixture(t *testing.T, name string) []string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name+".txt"))
	if err != nil {
		t.Fatal(err)
	}
	return screen.ParseHardcopy(data)
}

var v21358 = []string{"Yes", "Yes, and always allow access to /tmp from this project",
	"Yes, and switch to auto mode · auto mode handles these prompts for you", "No"}

func TestClaudeCodeFixtures(t *testing.T) {
	tests := []struct {
		name     string
		status   state.Status
		question string
		options  []string
	}{
		{"idle", state.StatusIdle, "", nil},
		{"idle-draft", state.StatusIdle, "", nil},
		{"working", state.StatusWorking, "", nil},
		{"working-tokens", state.StatusWorking, "", nil},
		{"permission", state.StatusWaiting, "Do you want to create sb-detect-probe.txt?",
			[]string{"Yes", "Yes, and switch to accept edits (auto-approve file edits and common file", "No"}},
		{"question", state.StatusWaiting, "Which do you prefer: tea or coffee?",
			[]string{"Tea", "Coffee", "Type something.", "Chat about this"}},
		{"trust", state.StatusWaiting, "", nil},
		{"denied", state.StatusIdle, "", nil},
		{"interrupted", state.StatusIdle, "", nil},
		{"question-declined", state.StatusIdle, "", nil},
		{"permission-narrow", state.StatusWaiting, "Do you want to create sb-detect-probe.txt?",
			[]string{"Yes", "Yes, and switch to accept edits", "No"}},
		{"permission-bash", state.StatusWaiting, "Do you want to proceed?",
			[]string{"Yes", "Yes, and always allow access to", "Yes, and switch to auto mode · auto mode handles these prompts for you", "No"}},
		{"menu-config", state.StatusUnknown, "", nil},
		{"menu-permissions", state.StatusUnknown, "", nil},
		{"utf8-idle", state.StatusIdle, "", nil},
		{"utf8-working", state.StatusWorking, "", nil},
		{"utf8-permission", state.StatusWaiting, "Do you want to create sb-detect-probe.txt?",
			[]string{"Yes", "Yes, and switch to accept edits (auto-approve file edits and common file", "No"}},
		// Version 2.1.358, which writes the hints in lower case and lets a dialog scroll in a low window.
		{"v21358-idle", state.StatusIdle, "", nil},
		{"v21358-menu", state.StatusUnknown, "", nil},
		{"v21358-permission", state.StatusWaiting, "Do you want to proceed?", v21358},
		{"v21358-permission-low", state.StatusWaiting, "Do you want to proceed?", v21358},
		{"v21358-permission-lowest", state.StatusWaiting, "Do you want to proceed?", v21358[:1]},
		{"v21358-question", state.StatusWaiting, "Which color do you like better?", []string{"Red", "Blue", "Type something else"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := Detect(fixture(t, tt.name))
			if low := strings.Contains(tt.name, "-low"); ok && got.Clipped != low {
				t.Errorf("clipped: %v", got.Clipped)
			}
			if !ok {
				t.Fatal("not recognized")
			}
			if got.Status != tt.status || got.Question != tt.question || !reflect.DeepEqual(got.Options, tt.options) {
				t.Errorf("Detect() = %+v, want %s %q %q", got, tt.status, tt.question, tt.options)
			}
			if got.Agent != "claude-code" {
				t.Errorf("agent = %q", got.Agent)
			}
		})
	}
}

func TestOtherScreensAreNotRecognized(t *testing.T) {
	screens := map[string]string{
		"empty":       "",
		"shell":       "user@host:~/src$ ls\nfoo bar\nuser@host:~/src$ ",
		"fancy shell": "~/src on main\n❯ git status\nnothing to commit\n❯ ",
		"log line":    "12:00 press esc to interrupt the job\n12:01 done\n$ ",
		"menu":        "Pick one:\n1. a\n2. b\nEsc to cancel",
		"transcript":  "o Count from 1 to 3\n1\n2\n3\n$ ",
	}
	for name, text := range screens {
		if got, ok := Detect(strings.Split(text, "\n")); ok {
			t.Errorf("%s: recognized as %+v", name, got)
		}
	}
}

// The first or last choice that a low window shows has an arrow, which a hardcopy of screen 4.09 turns
// into a control character.
func TestChoicesWithArrows(t *testing.T) {
	for _, down := range []string{"↓", "\u0093"} {
		got, ok := Detect([]string{" Do you want to proceed?", " ❯ 1. Yes", "   2. Always", " " + down + " 3. Auto", " ↑ 1 more line",
			" tab to amend · esc to cancel"})
		if !ok || !got.Clipped || !reflect.DeepEqual(got.Options, []string{"Yes", "Always", "Auto"}) {
			t.Errorf("%q: %+v, %v", down, got, ok)
		}
	}
}

func TestDialogIgnoresListsAboveIt(t *testing.T) {
	lines := []string{
		"Plan:",
		"1. Write the parser",
		"2. Add tests",
		"Do you want to proceed?",
		"❯ 1. Yes",
		"  2. No",
		"Esc to cancel",
	}
	got, ok := Detect(lines)
	if !ok || got.Status != state.StatusWaiting || got.Question != "Do you want to proceed?" ||
		!reflect.DeepEqual(got.Options, []string{"Yes", "No"}) {
		t.Errorf("Detect() = %+v, %v", got, ok)
	}
}

// Agent output shown secondhand, by peek in a shell or in the preview of the overview, must not
// make that session an agent.
func TestSecondhandAgentScreensAreNotRecognized(t *testing.T) {
	for _, name := range []string{"idle", "working", "utf8-working", "permission"} {
		for follow, line := range map[string]string{
			"shell prompt":  "user@host:~$ ",
			"overview help": "enter attach  s send  / filter  a agents  r refresh  q quit  (back: Ctrl-a a d)",
			"overview msg":  "Sent to 123.agent.",
		} {
			lines := append(fixture(t, name), "", line)
			if got, ok := Detect(lines); ok {
				t.Errorf("%s followed by %s: recognized as %+v", name, follow, got)
			}
		}
	}
}

func TestDialogJoinsWrappedQuestions(t *testing.T) {
	tests := []struct {
		name  string
		lines []string
		want  string
	}{
		{"wrapped", []string{" ────", " Do you want to", " create x.txt?", " ❯ 1. Yes", "   2. No"}, "Do you want to create x.txt?"},
		{"stops at a sentence", []string{" Done.", " Do you want to", " create x.txt?", " ❯ 1. Yes", "   2. No"}, "Do you want to create x.txt?"},
		{"stops at other indentation", []string{"  Bash command", " Do you want to proceed?", " ❯ 1. Yes", "   2. No"}, "Do you want to proceed?"},
		{"stops at control characters", []string{" \x10 Drink", " Tea or coffee?", " ❯ 1. Tea", "   2. Coffee"}, "Tea or coffee?"},
		{"at most three lines", []string{" a", " b", " c", " d", " e?", " ❯ 1. Yes", "   2. No"}, "b c d e?"},
		{"capitalized continuation is cut", []string{" Do you want to create", " Figurenbibel_v1.txt?", " ❯ 1. Yes", "   2. No"}, "Figurenbibel_v1.txt?"},
		{"new sentence", []string{" Bash command", " touch x.txt", " Do you want to proceed?", " ❯ 1. Yes", "   2. No"}, "Do you want to proceed?"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, _ := dialog(tt.lines); got != tt.want {
				t.Errorf("question = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestPermissionWithUnreadableChoicesIsWaiting(t *testing.T) {
	lines := []string{
		" Do you want to",
		" create x.txt?",
		" ❯ 1. Yes",
		"   2. Yes, and",
		"      switch to",
		"      accept edits",
		"      (auto-approve",
		"      file edits)",
		"   3. No",
		"",
		" Esc to cancel · Tab to amend",
	}
	got, ok := Detect(lines)
	if !ok || got.Status != state.StatusWaiting {
		t.Errorf("Detect() = %+v, %v, want waiting", got, ok)
	}
}

func TestDraftInTheInputLine(t *testing.T) {
	tests := map[string]string{
		"idle":              "",
		"utf8-idle":         "",
		"denied":            "",
		"interrupted":       "",
		"question-declined": "",
		"idle-draft":        "Create a file named sb-detect-probe.txt that contains the word hi.",
	}
	for file, want := range tests {
		r, ok := Detect(fixture(t, file))
		if !ok || r.Status != state.StatusIdle || r.Draft != want {
			t.Errorf("%s: %+v, %v; want draft %q", file, r, ok, want)
		}
	}
}

// insertAboveBox puts line into the transcript, right above the top border of the input box.
func insertAboveBox(t *testing.T, lines []string, line string) []string {
	t.Helper()
	for i := len(lines) - 1; i >= 0; i-- {
		if isInputLine(lines[i]) {
			out := append([]string{}, lines[:i-1]...)
			out = append(out, line)
			return append(out, lines[i-1:]...)
		}
	}
	t.Fatal("no input line")
	return nil
}

// The agent may well talk about "esc to interrupt": that text in its transcript does not make
// an idle agent a working one.
func TestTranscriptTextAboutEscIsNotWork(t *testing.T) {
	for _, name := range []string{"idle", "idle-draft", "utf8-idle"} {
		for _, text := range []string{
			"⏺ To stop me, press esc to interrupt it.",
			"  You can always press esc to interrupt",
		} {
			lines := insertAboveBox(t, fixture(t, name), text)
			if got, ok := Detect(lines); !ok || got.Status != state.StatusIdle {
				t.Errorf("%s with %q: %+v, want idle", name, text, got)
			}
		}
	}
}

// Older versions of the agent show "esc to interrupt" in the spinner line above the input box,
// not below it: that still means work.
func TestSpinnerAboveTheBoxIsWork(t *testing.T) {
	for _, spinner := range []string{
		"✻ Cogitating… (12s · ↑ 1.2k tokens · esc to interrupt)",
		"* Thinking… (3s · esc to interrupt)",
	} {
		lines := insertAboveBox(t, fixture(t, "idle"), spinner)
		if got, ok := Detect(lines); !ok || got.Status != state.StatusWorking {
			t.Errorf("spinner %q: %+v, want working", spinner, got)
		}
	}
}

// The codex-* fixtures are hardcopies taken with screen 5.0 from Codex 0.155.
func TestCodexFixtures(t *testing.T) {
	update := []string{"Update now (runs `npm install -g @openai/codex`)", "Skip", "Skip until next version"}
	permission := []string{"Yes, proceed (y)", "Yes, and don't ask again for commands that start with `touch d.txt`",
		"No, and tell Codex what to do differently (esc)"}
	for _, tt := range []struct {
		name     string
		status   state.Status
		question string
		options  []string
	}{
		{"idle", state.StatusIdle, "", nil},
		{"interrupted", state.StatusIdle, "", nil},
		{"working", state.StatusWorking, "", nil},
		{"permission", state.StatusWaiting, "Would you like to run the following command? touch d.txt", permission},
		{"update", state.StatusWaiting, "Update Codex?", update},
	} {
		lines := fixture(t, "codex-"+tt.name)
		// As screen 4.09 writes it: the low byte of each character.
		var old []byte
		for _, l := range lines {
			for _, r := range l {
				old = append(old, byte(r))
			}
			old = append(old, '\n')
		}
		for version, lines := range map[string][]string{"5.0": lines, "4.09": screen.ParseHardcopy(old)} {
			got, ok := Detect(lines)
			if !ok || !got.IsCodex() || got.IsClaudeCode() || got.Status != tt.status || got.Question != tt.question ||
				!slices.Equal(got.Options, tt.options) || got.Draft != "" {
				t.Errorf("%s, screen %s: %v %+v", tt.name, version, ok, got)
			}
		}
	}

	footer := "  gpt-5.6 medium · ~/src/api"
	for name, tt := range map[string]struct {
		lines []string
		want  Result
		ok    bool
	}{
		"draft":        {[]string{"• Done", "› run the", "  tests", footer}, Result{Agent: codexName, Status: state.StatusIdle, Draft: "run the"}, true},
		"quoted busy":  {[]string{"• It says (3s • esc to interrupt)", "a", "b", "c", "d", "› x", footer}, Result{Agent: codexName, Status: state.StatusIdle, Draft: "x"}, true},
		"trust":        {[]string{"  Do you trust the contents of this directory? Working with", "› 1. Yes, continue", "  2. No, quit", "  Press enter to continue"}, Result{Agent: codexName, Status: state.StatusWaiting, Question: "Do you trust the contents of this directory?"}, true},
		"an installer": {[]string{"  Pick one", "  1. This", "  2. That", "  Press enter to continue"}, Result{}, false},
		"shown by cat": {[]string{"› hello", footer, "$ "}, Result{}, false},
	} {
		if got, ok := Detect(tt.lines); ok != tt.ok || !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s: %v %+v", name, ok, got)
		}
	}
}

func TestModeAndSuggestion(t *testing.T) {
	r, _ := Detect([]string{"────", "❯\u00a0plan mode on", "────", "  ⏵⏵ auto mode on (shift+tab to cycle)"})
	if r.Mode != "auto" {
		t.Errorf("mode %q", r.Mode)
	}
	for line, want := range map[string]bool{
		"❯\u00a0\x1b[0m\x1b[2mcommit this\x1b[0m":            true,
		"❯\u00a0\x1b[2mcommit this\x1b[0m":                   true,
		"❯\u00a0commit this":                                 false,
		"❯\u00a0\x1b[38;5;2mcommit this\x1b[0m":              false,
		"❯\u00a0typed \x1b[2mand completed\x1b[0m":           false,
		"❯\u00a0\x1b[0m\x1b[2mfaint\x1b[0m and typed\x1b[0m": false,
	} {
		if got := Suggested([]string{"❯\u00a0\x1b[2mold\x1b[0m", line, "  footer"}); got != want {
			t.Errorf("Suggested(%q) = %v", line, got)
		}
	}
}

// The codex180-* fixtures are screens of Codex 0.180, which added a line below the footer.
func TestCodex180Fixtures(t *testing.T) {
	permission := []string{"Yes, proceed (y)", "Yes, and don't ask again for commands that start with `touch /tmp/switchboard-demo` (p)",
		"No, and tell Codex what to do differently (esc)"}
	const question = "Would you like to run the following command?"
	for name, want := range map[string]Result{
		"idle":           {Status: state.StatusIdle},
		"recap":          {Status: state.StatusIdle},
		"draft":          {Status: state.StatusIdle, Draft: "a draft text"},
		"working":        {Status: state.StatusWorking},
		"declined":       {Status: state.StatusIdle},
		"interrupted":    {Status: state.StatusIdle},
		"narrow":         {Status: state.StatusIdle},
		"hooks":          {Status: state.StatusWaiting, Question: "Hooks need review"},
		"offer":          {Status: state.StatusWaiting, Question: "Meet GPT-6 Luna", Options: []string{"Try new model", "Use existing model"}},
		"permission":     {Status: state.StatusWaiting, Question: question + " touch /tmp/switchboard-demo", Options: permission},
		"permission-low": {Status: state.StatusWaiting, Question: question, Options: permission},
	} {
		want.Agent = codexName
		lines := fixture(t, "codex180-"+name)
		var old []byte // as screen 4.09 writes it
		for _, l := range lines {
			for _, r := range l {
				old = append(old, byte(r))
			}
			old = append(old, '\n')
		}
		for version, lines := range map[string][]string{"5.0": lines, "4.09": screen.ParseHardcopy(old)} {
			if got, ok := Detect(lines); !ok || !reflect.DeepEqual(got, want) {
				t.Errorf("%s, screen %s: %v %+v\nwant %+v", name, version, ok, got, want)
			}
		}
		if got, ok := Detect(append(lines, "user@host:~$ ")); ok {
			t.Errorf("%s shown in a shell: %+v", name, got)
		}
	}
	if got, ok := Detect(fixture(t, "codex180-menu")); ok && got.Status == state.StatusIdle {
		t.Errorf("a menu counts as idle: %+v", got)
	}
}
