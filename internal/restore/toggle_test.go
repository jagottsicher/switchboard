package restore

import (
	"strings"
	"testing"
)

func TestToggleResume(t *testing.T) {
	// Each pair changes into the other and back.
	for _, c := range [][2]string{
		{"claude", "claude --resume"},
		{"claude --model opus --verbose", "claude --model opus --verbose --resume"},
		{"/home/dev/.local/bin/claude", "/home/dev/.local/bin/claude --resume"},
		{"ANTHROPIC_BASE_URL=http://127.0.0.1:8787 claude", "ANTHROPIC_BASE_URL=http://127.0.0.1:8787 claude --resume"},
		{`env NOTE='a resume b' claude`, `env NOTE='a resume b' claude --resume`},
		{"codex", "codex resume"},
		{"codex --no-daemon", "codex resume --no-daemon"},
		{"codex --no-daemon -m o3", "codex resume --no-daemon -m o3"},
		{"OPENAI_BASE_URL=http://10.0.0.5:8787/v1 codex --no-daemon", "OPENAI_BASE_URL=http://10.0.0.5:8787/v1 codex resume --no-daemon"},
		{"gemini", "gemini --resume"},
		{"qwen", "qwen --resume"},
		{"copilot", "copilot --resume"},
		{"aider --model sonnet main.go", "aider --model sonnet main.go --restore-chat-history"},
	} {
		if got, on, ok := ToggleResume(c[0]); got != c[1] || !on || !ok {
			t.Errorf("%q on: %q, %v, %v", c[0], got, on, ok)
		}
		if got, on, ok := ToggleResume(c[1]); got != c[0] || on || !ok {
			t.Errorf("%q off: %q, %v, %v", c[1], got, on, ok)
		}
	}
	// The option may stand anywhere.
	if got, on, ok := ToggleResume("  claude --resume --verbose "); got != "claude --verbose" || on || !ok {
		t.Errorf("in the middle: %q, %v, %v", got, on, ok)
	}
	// Everything else stays as it is.
	for _, line := range []string{"", "bash", "agent --resume", "opencode", "claude --resume 1234", "claude --resume=1234",
		"claude -c", "claude --continue", "claude -r 12", "claude 'fix it'", "claude mcp list", "claude; ls", "claude $X",
		"claude 'open", "claude -- --resume", "codex resume 1234", "codex resume --last", "codex exec x", "codex 'fix it'",
		"codex -m o3 resume", "node /usr/bin/codex", "switchboard proxied --url http://x -- claude", "NAME=1"} {
		if got, on, ok := ToggleResume(line); ok || on || got != line {
			t.Errorf("%q: %q, %v, %v", line, got, on, ok)
		}
	}
}

// FuzzToggleResume: whatever the line is, switching on and off gives the same line again.
func FuzzToggleResume(f *testing.F) {
	for _, s := range []string{"claude", "codex --no-daemon", "A='x y' claude  --model  opus", "aider a.go", "codex resume", "claude --resume --resume", "claude --resume0", "claude --name ' --resume'"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, line string) {
		out, on, ok := ToggleResume(line)
		if !ok || !on {
			return
		}
		if back, on, ok := ToggleResume(out); !ok || on || back != strings.TrimSpace(line) {
			t.Errorf("%q → %q → %q, %v, %v", line, out, back, on, ok)
		}
	})
}
