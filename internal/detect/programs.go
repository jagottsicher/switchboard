package detect

import (
	"path/filepath"
	"strings"
)

// Programs are the agents switchboard knows by the name of their program.
var Programs = map[string]bool{"claude": true, "codex": true, "gemini": true, "aider": true,
	"qwen": true, "copilot": true, "opencode": true}

// Program returns the agent that a process with the command line args is, or "". Agents that npm
// installed are scripts that node runs.
func Program(args string) string {
	for k, f := range strings.Fields(args) {
		name := filepath.Base(f)
		if Programs[name] {
			return name
		}
		if k > 0 || (name != "node" && name != "bun") {
			break
		}
	}
	return ""
}

// Nested reports whether an agent runs below another one, given the command lines of the processes
// above something that it started, as when one agent asks another with `codex exec`. Both have the
// environment of the same session, which is that of the outer one.
func Nested(above []string) bool {
	inner := ""
	for _, a := range above {
		switch p := Program(a); {
		case p == "":
		case inner == "":
			inner = p
		case p != inner:
			return true
		}
	}
	return false
}
