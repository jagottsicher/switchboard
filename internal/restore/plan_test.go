package restore

import (
	"reflect"
	"testing"
)

func TestResume(t *testing.T) {
	const id = "0f3c9a2e-1b2c-4d5e-8f90-123456789abc"
	for _, c := range []struct{ command, id, want string }{
		{"claude", id, "claude --resume " + id},
		{"claude", "", "claude --continue"},
		{"claude --resume", id, "claude --resume " + id},
		{"claude -r old --model opus", id, "claude --model opus --resume " + id},
		{"claude --resume=old -c", id, "claude --resume " + id},
		{"claude --session-id abc --continue", "", "claude --continue"},
		{"env CLAUDE_CODE_DISABLE_MOUSE=1 ANTHROPIC_BASE_URL=http://127.0.0.1:8787 claude", id,
			"env CLAUDE_CODE_DISABLE_MOUSE=1 ANTHROPIC_BASE_URL=http://127.0.0.1:8787 claude --resume " + id},
		{"/opt/bin/claude", id, "/opt/bin/claude --resume " + id},
		{"codex", id, "codex resume " + id + " -C ."},
		{"codex", "", "codex resume --last -C ."},
		{"codex resume --last -C /old -m o3 -C .", id, "codex resume " + id + " -m o3 -C ."},
		{"codex resume --last -m o3", id, "codex resume " + id + " -m o3 -C ."},
		{"codex resume " + id + " -m o3", "", "codex resume --last -m o3 -C ."},
		{"qwen -m qwen3", id, "qwen -m qwen3 --resume " + id},
		{"qwen --continue", "", "qwen --continue"},
		{"copilot --resume=old --model x", id, "copilot --model x --resume=" + id},
		{"copilot", "", "copilot --continue"},
		// The prompt an agent was started with is not given again.
		{"claude 'delete the old migrations'", id, "claude --resume " + id},
		{"claude --model opus fix -- more", id, "claude --model opus --resume " + id},
		{"codex 'fix the bug'", id, "codex resume " + id + " -C ."},
		{"codex --no-daemon", id, "codex resume " + id + " --no-daemon -C ."},
		{"codex --no-daemon 'fix the bug'", id, "codex resume " + id + " --no-daemon -C ."},
		{"codex resume --no-daemon", id, "codex resume " + id + " --no-daemon -C ."},
		{"codex --no-daemon -m o3 resume " + id, id, "codex resume " + id + " --no-daemon -m o3 -C ."},
		{"codex -p fast fork " + id + " --no-daemon", id, "codex resume " + id + " -p fast --no-daemon -C ."},
		{"codex -m resume --yolo", id, "codex resume " + id + " -m resume --yolo -C ."},
		{"claude --worktree feature-x --verbose", id, "claude --worktree feature-x --verbose --resume " + id},
		{"codex --worktree --no-daemon", id, "codex resume " + id + " --no-daemon -C ."},
		// Quoted arguments stay whole and quoted.
		{"env X=1 claude --append-system-prompt 'never use -r here'", id,
			"env X=1 claude --append-system-prompt 'never use -r here' --resume " + id},
		{`claude --append-system-prompt "a  b"`, "", "claude --append-system-prompt 'a  b' --continue"},
		{"~/bin/claude", id, "~/bin/claude --resume " + id},
		// More than one command, expansions and unclosed quotes are left alone.
		{"claude; echo done", id, "claude; echo done"},
		{"claude --model $MODEL", id, "claude --model $MODEL"},
		{"claude 'open", id, "claude 'open"},
		{"aider --model x", id, "aider --model x --restore-chat-history"},
		{"aider --restore-chat-history", "", "aider --restore-chat-history"},
		{"gemini", "", "gemini"},
		{"gemini --resume", "", "gemini --resume"},
		{"gemini --resume 5 -m pro", id, "gemini -m pro --resume " + id},
		{"gemini -r latest 'explain'", id, "gemini --resume " + id},
		{"opencode", "", "opencode"},
		{"opencode -s old --model x", id, "opencode --model x --session " + id},
		{"opencode --continue", id, "opencode --session " + id},
		{"", id, ""},
	} {
		if got := Resume(c.command, c.id); got != c.want {
			t.Errorf("Resume(%q, %q) = %q, want %q", c.command, c.id, got, c.want)
		}
	}
}

func TestPlanFor(t *testing.T) {
	for _, c := range []struct {
		e    Entry
		want Plan
	}{
		{Entry{Dir: "/a", Agent: true, Command: "claude", AgentSession: "s"}, Plan{How: StartAgent, Dir: "/a", Command: "claude --resume s"}},
		{Entry{Dir: "/a", Shell: true, Command: "headroom proxy"}, Plan{How: StartShell, Dir: "/a", Command: "headroom proxy"}},
		{Entry{Dir: "/a", Shell: true}, Plan{How: StartShell, Dir: "/a"}},
		// An agent whose command is not known gets a shell.
		{Entry{Dir: "/a", Agent: true}, Plan{How: StartShell, Dir: "/a"}},
	} {
		if got := PlanFor(c.e); got != c.want {
			t.Errorf("PlanFor(%+v) = %+v, want %+v", c.e, got, c.want)
		}
	}
}

func TestSelect(t *testing.T) {
	pending := []Entry{{Name: "a", Agent: true}, {Name: "proxy"}, {Name: "b", Agent: true}, {Name: "sh"}}
	var res []Result
	if got := names(Select(pending, nil, &res)); !reflect.DeepEqual(got, []string{"proxy", "sh", "a", "b"}) || res != nil {
		t.Errorf("Select(all) = %v, %v", got, res)
	}
	pending[2].ID = "7.b"
	got := names(Select(pending, []string{"7.b", "nope", "proxy"}, &res))
	if !reflect.DeepEqual(got, []string{"proxy", "b"}) || len(res) != 1 || res[0].Name != "nope" || res[0].Error == "" {
		t.Errorf("Select(named) = %v, %+v", got, res)
	}
}

// Two agents in one directory must each get their own conversation back, also when nothing newer is
// known than the command they were started with.
func TestPlanKeepsTheConversationOfTheCommand(t *testing.T) {
	const a, b = "0199aaaa-1111-7111-8111-111111111111", "0199bbbb-1111-7111-8111-111111111111"
	for command, want := range map[string]string{
		"codex resume " + a + " -a never":     "codex resume " + a + " -a never -C .",
		"env X=1 codex resume --last":         "env X=1 codex resume --last -C .",
		"codex --no-daemon -m o3 resume " + a: "codex resume " + a + " --no-daemon -m o3 -C .",
		"codex 'why does resume " + a + "?'":  "codex resume --last -C .",
		"claude --model small --resume " + a:  "claude --model small --resume " + a,
		"claude -r " + a:                      "claude --resume " + a,
		"copilot --resume=" + a:               "copilot --resume=" + a,
		"claude 'what is " + a + " about?'":   "claude --continue",
	} {
		if got := PlanFor(Entry{Agent: true, Command: command}).Command; got != want {
			t.Errorf("%s: %s, want %s", command, got, want)
		}
	}
	if got := PlanFor(Entry{Agent: true, Command: "codex resume " + a, AgentSession: b}).Command; got != "codex resume "+b+" -C ." {
		t.Errorf("what is known is newer: %s", got)
	}
}
