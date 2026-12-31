package restore

import (
	"os"
	"strconv"
	"strings"
	"testing"
)

const conversationID = "11111111-2222-4333-8444-555555555555"

// calls are ways people start their agents, without what is in front of the program.
var calls = map[string][]string{
	"claude": {"", "--resume", "--continue", "-r " + conversationID, "--resume=" + conversationID, "--model opus",
		"--permission-mode plan --verbose", "--worktree feature-x", "'fix the bug'", "--model opus 'fix the bug'",
		"--append-system-prompt 'say -r twice'", "--dangerously-skip-permissions 'go on'"},
	"codex": {"", "--no-daemon", "resume", "resume --last", "resume --no-daemon", "resume " + conversationID,
		"--no-daemon resume " + conversationID, "fork " + conversationID, "-m o3 -s read-only", "--profile work resume --all",
		"-C /src/api --no-daemon", "--cd=/src/api", "'fix the bug'", "--no-daemon 'fix the bug'", "--yolo --worktree",
		"-c model_reasoning_effort=high", "--search -a never 'look it up'", "--add-dir /src/lib"},
	"gemini":   {"", "--resume", "--resume latest", "-r 5", "-m pro"},
	"qwen":     {"", "--resume", "--continue", "-m qwen3"},
	"copilot":  {"", "--resume", "--resume=old", "--continue", "--model x"},
	"opencode": {"", "--continue", "--session old", "--model x"},
	"aider":    {"", "--restore-chat-history", "--model sonnet"},
}

// fronts are what may stand in front of the program.
var fronts = []string{"", "env X=1 ", "env A='x y' ANTHROPIC_BASE_URL=http://127.0.0.1:8787 ", "/opt/bin/", "~/bin/",
	"node /usr/lib/node_modules/bin/", "/usr/bin/switchboard proxied --url http://10.0.0.1:8787 -- "}

// TestResumeEveryCall resumes every call behind everything that may stand in front of it.
func TestResumeEveryCall(t *testing.T) {
	how := map[string]string{"claude": "--resume " + conversationID, "qwen": "--resume " + conversationID,
		"copilot": "--resume=" + conversationID, "codex": "resume " + conversationID, "gemini": "--resume " + conversationID,
		"opencode": "--session " + conversationID, "aider": "--restore-chat-history"}
	n := 0
	for program, list := range calls {
		for _, args := range list {
			for _, front := range fronts {
				n++
				line := strings.TrimSpace(front + program + " " + args)
				got := Resume(line, conversationID)
				if !strings.HasPrefix(got, front+program+" ") {
					t.Errorf("%s: what stands in front changed: %s", line, got)
				}
				if strings.Count(got, how[program]) != 1 || strings.Count(got, "resume")+strings.Count(got, "fork ") > 1 && program == "codex" {
					t.Errorf("%s: %s", line, got)
				}
				if strings.Contains(got, "the bug") || strings.Contains(got, "go on") || strings.Contains(got, "look it up") {
					t.Errorf("%s: the first task is given again: %s", line, got)
				}
				// Every restart does it again, and must not add anything.
				if again := Resume(got, conversationID); again != got {
					t.Errorf("%s: resumed twice: %s\nwas %s", line, again, got)
				}
				if !startsAgent(got) {
					t.Errorf("%s: no agent any more: %s", line, got)
				}
			}
		}
	}
	t.Logf("%d calls", n)
	// Options with their values stay.
	for line, keep := range map[string]string{
		"codex -m o3 -s read-only": "-m o3 -s read-only", "codex --profile work resume --all": "--profile work",
		"codex -c model_reasoning_effort=high": "-c model_reasoning_effort=high", "codex --add-dir /src/lib": "--add-dir /src/lib",
		"codex --no-daemon 'fix it'": "--no-daemon", "claude --worktree feature-x": "--worktree feature-x",
		"claude --append-system-prompt 'say -r twice'": "--append-system-prompt 'say -r twice'",
	} {
		if got := Resume(line, conversationID); !strings.Contains(got, keep) {
			t.Errorf("%s lost %s: %s", line, keep, got)
		}
	}
}

func FuzzResume(f *testing.F) {
	for program, list := range calls {
		for _, args := range list {
			f.Add(program + " " + args)
		}
	}
	f.Fuzz(func(t *testing.T, line string) {
		once := Resume(line, conversationID)
		if again := Resume(once, conversationID); again != once {
			t.Errorf("%q: %q, then %q", line, once, again)
		}
	})
}

// What the background server of Codex holds open may be the conversation of another session.
func TestConversationOfCodex(t *testing.T) {
	const other = "99999999-2222-4333-8444-555555555555"
	oLink := readLink
	t.Cleanup(func() { readLink = oLink })
	open := map[int]string{}
	readLink = func(p string) (string, error) {
		for pid, id := range open {
			if strings.HasPrefix(p, "/proc/"+strconv.Itoa(pid)+"/fd/") {
				return "/home/dev/.codex/sessions/2026/12/31/rollout-2026-12-31T23-43-59-" + id + ".jsonl", nil
			}
		}
		return "", os.ErrNotExist
	}
	// Processes that exist, so that they have a list of open files.
	if _, err := os.Stat("/proc/self/fd"); err != nil {
		t.Skip("needs /proc")
	}
	self, parent := os.Getpid(), os.Getppid()
	agent := proc{PID: self, Args: "/x/bin/codex"}
	server := proc{PID: parent, PPID: self, Args: "/x/bin/codex app-server --listen unix:// --managed-daemon"}
	open[parent] = other
	if got := conversation([]proc{agent, server}, agent, "codex"); got != "" {
		t.Errorf("took the conversation of another session: %s", got)
	}
	// One of its own is, in the process itself or in one that works for it alone.
	server.Args = "/x/bin/codex app-server"
	if got := conversation([]proc{agent, server}, agent, "codex"); got != other {
		t.Errorf("own server: %q", got)
	}
	open[self] = conversationID
	if got := conversation([]proc{agent, server}, agent, "codex"); got != conversationID {
		t.Errorf("own process: %q", got)
	}
	if got := below([]proc{agent, {PID: 2, PPID: self, Args: "/x/codex app-server --listen unix://"}, {PID: 3, PPID: 2, Args: "sh -c /shell-snapshots/x"}}, self); len(got) != 0 {
		t.Errorf("below: %v", got)
	}
}
