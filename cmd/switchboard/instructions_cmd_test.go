package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/talk"
)

// ask runs the hook for an event and returns the context it gives the agent.
func ask(t *testing.T, payload string, args ...string) string {
	t.Helper()
	out, err := run(t, payload, append([]string{"hook"}, args...)...)
	if err != nil {
		t.Fatal(err)
	}
	if out == "" {
		return ""
	}
	var p struct {
		Event string `json:"hook_event_name"`
	}
	var got struct {
		Context string `json:"additionalContext"`
		Output  struct {
			Event   string `json:"hookEventName"`
			Context string `json:"additionalContext"`
		} `json:"hookSpecificOutput"`
	}
	json.Unmarshal([]byte(payload), &p)
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("not one JSON object: %v\n%s", err, out)
	}
	if len(args) > 0 {
		if got.Output.Context != "" {
			t.Errorf("answer in the wrong format: %s", out)
		}
		return got.Context
	}
	if got.Output.Event != p.Event || got.Context != "" {
		t.Errorf("answer to %s: %s", p.Event, out)
	}
	return got.Output.Context
}

func event(name, session, extra string) string {
	return `{"hook_event_name":"` + name + `","session_id":"` + session + `"` + extra + `}`
}

func must(t *testing.T, args ...string) string {
	t.Helper()
	out, err := run(t, "", args...)
	if err != nil {
		t.Fatalf("%v: %v", args, err)
	}
	return out
}

func TestTeamInstructionsReachTheAgents(t *testing.T) {
	isolate(t)
	t.Setenv("STY", "1.api")
	orig := talk.ListSessions
	t.Cleanup(func() { talk.ListSessions = orig })
	talk.ListSessions = func() ([]screen.Session, error) {
		return []screen.Session{{ID: "1.api", Name: "api"}, {ID: "2.web", Name: "web"}, {ID: "3.other", Name: "other"}}, nil
	}
	expect := func(what, got string, want ...string) {
		t.Helper()
		if len(want) == 0 && got != "" {
			t.Errorf("%s: want nothing, got %q", what, got)
		}
		for _, w := range want {
			if absent, ok := strings.CutPrefix(w, "!"); ok == strings.Contains(got, strings.TrimPrefix(w, "!")) {
				t.Errorf("%s: %q in or missing from %q", what, absent, got)
			}
		}
	}

	if _, err := run(t, "", "team", "instructions", "set", "shop", "x"); err == nil {
		t.Error("instructions for a team that does not exist")
	}
	must(t, "team", "create", "shop", "api", "web", "box:db")
	must(t, "team", "instructions", "clear", "shop")
	// Without instructions, a member still learns its name and its teams.
	expect("no instructions", ask(t, event("SessionStart", "a", "")), `session "api" (ID 1.api)`, `the team "shop"`, "!outdated", "!$STY")
	expect("no instructions", ask(t, event("UserPromptSubmit", "a", "")))

	out := must(t, "team", "instructions", "set", "shop", "Work", "together.")
	expect("set", out, "Saved", "other hosts")
	// Nothing in the middle of a turn, where agents take it for a manipulated tool result. A
	// subagent does not use them up.
	expect("tool", ask(t, event("PostToolUse", "a", "")))
	expect("subagent", ask(t, event("UserPromptSubmit", "a", `,"agent_id":"sub"`)))
	// A running agent gets them with its next prompt, and then a reminder.
	expect("prompt", ask(t, event("UserPromptSubmit", "a", "")), "Work together.", `"shop"`, "The user wrote")
	expect("next prompt", ask(t, event("UserPromptSubmit", "a", "")), "still apply", "!Work together.")
	expect("other events", ask(t, event("PreToolUse", "a", ""))+ask(t, event("Stop", "a", "")))
	// Every start gives everything, whatever the agent knew.
	for _, source := range []string{"startup", "resume", "clear", "compact"} {
		expect(source, ask(t, event("SessionStart", "a", `,"source":"`+source+`"`)), "Work together.")
	}
	// Another agent in the same screen session is on its own.
	expect("second agent", ask(t, event("UserPromptSubmit", "b", "")), "Work together.")
	expect("show", must(t, "team", "instructions", "show", "shop"), "Work together.", "delivered", "pending", "box:db", "!other  ")

	must(t, "team", "instructions", "add", "shop", "Use subagents.")
	expect("added", ask(t, event("UserPromptSubmit", "a", "")), "Work together.\n\nUse subagents.", "replace")
	expect("unchanged", must(t, "team", "instructions", "set", "shop", "Work together.\n\nUse subagents."), "did not change")

	// Two teams: only what changed comes again.
	must(t, "team", "create", "ops", "api")
	must(t, "team", "instructions", "set", "ops", "Ask before deploying.")
	expect("second team", ask(t, event("UserPromptSubmit", "a", "")), "Ask before deploying.", "!Use subagents.", `"shop", given earlier`)

	// Gemini CLI forgets the context of a hook after the turn; Copilot has its own format.
	for range 2 {
		expect("gemini", ask(t, event("BeforeAgent", "g", "")), "Use subagents.")
	}
	expect("copilot prompt", ask(t, event("UserPromptSubmit", "c", ""), "copilot"))
	expect("copilot start", ask(t, event("SessionStart", "c", ""), "copilot"), "Use subagents.")

	must(t, "team", "instructions", "clear", "ops")
	expect("cleared", ask(t, event("UserPromptSubmit", "a", "")), `"ops" no longer apply`, "!Ask before")
	// Removing the team removes its instructions: a new one of that name does not inherit them.
	must(t, "team", "delete", "shop")
	expect("removed", ask(t, event("UserPromptSubmit", "a", "")), `"shop" no longer apply`)
	must(t, "team", "create", "shop", "api")
	must(t, "team", "instructions", "clear", "shop")
	expect("new team", ask(t, event("SessionStart", "a", "")), `teams "ops" and "shop"`, "!Old rule", "!user wrote")

	// An agent resumed in another screen session still has the old text in its conversation.
	must(t, "team", "instructions", "set", "shop", "Old rule.")
	expect("before", ask(t, event("SessionStart", "r", "")), "Old rule.")
	t.Setenv("STY", "9.elsewhere")
	expect("resumed outside the team", ask(t, event("SessionStart", "r", `,"source":"resume"`)), `"shop" no longer apply`)
	expect("told once", ask(t, event("UserPromptSubmit", "r", "")))
	t.Setenv("STY", "1.api")

	// Unreadable teams must not look like withdrawn instructions, nor fail the agent.
	must(t, "team", "instructions", "set", "shop", "Back.")
	ask(t, event("SessionStart", "a", ""))
	p, _ := talk.TeamsPath()
	os.WriteFile(p, []byte("not toml ["), 0o600)
	expect("broken teams", ask(t, event("UserPromptSubmit", "a", "")))
}

// TestAgentsKnowTheirSessionAndTeams changes the teams of a running agent. Renames of the session
// itself need processes and are part of TestRenamedSession.
func TestAgentsKnowTheirSessionAndTeams(t *testing.T) {
	isolate(t)
	t.Setenv("STY", "1.api")
	orig := talk.ListSessions
	t.Cleanup(func() { talk.ListSessions = orig })
	talk.ListSessions = func() ([]screen.Session, error) { return []screen.Session{{ID: "1.api", Name: "api"}}, nil }
	prompt := func(what string, want ...string) {
		t.Helper()
		got := ask(t, event("UserPromptSubmit", "a", ""))
		if len(want) == 0 && got != "" {
			t.Errorf("%s: want nothing, got %q", what, got)
		}
		for _, w := range want {
			if !strings.Contains(got, w) {
				t.Errorf("%s: %q missing from %q", what, w, got)
			}
		}
	}
	if got := ask(t, event("SessionStart", "a", "")); got != "" {
		t.Errorf("a session without a team was told %q", got)
	}
	prompt("no team")

	must(t, "team", "create", "watchers", "api", "--allow", "see")
	prompt("joined", `the team "watchers"`)
	prompt("told once")
	must(t, "team", "rename", "watchers", "lookout")
	prompt("team renamed", `the team "lookout"`, `before, it was in "watchers"`)
	prompt("told once")
	must(t, "team", "create", "ops", "api", "--allow", "see")
	prompt("second team", `the teams "lookout" and "ops"`)
	must(t, "team", "delete", "ops")
	must(t, "team", "delete", "lookout")
	prompt("left", "in no team at the moment", `before, it was in "lookout" and "ops"`)
	prompt("told once")

	// An agent that got instructions from an older version was never told its name.
	must(t, "team", "create", "shop", "api")
	must(t, "team", "instructions", "set", "shop", "Rule.")
	ask(t, event("SessionStart", "a", ""))
	files, _ := filepath.Glob(filepath.Join(os.Getenv("XDG_STATE_HOME"), "switchboard", "instructions", "a.json"))
	if len(files) != 1 {
		t.Fatalf("records: %v", files)
	}
	var rec map[string]any
	data, _ := os.ReadFile(files[0])
	json.Unmarshal(data, &rec)
	delete(rec, "session")
	delete(rec, "member_of")
	data, _ = json.Marshal(rec)
	os.WriteFile(files[0], data, 0o600)
	prompt("old record", `session "api"`, `the team "shop"`, "still apply")
	if got := ask(t, event("UserPromptSubmit", "a", "")); strings.Contains(got, "1.api") {
		t.Errorf("told twice: %q", got)
	}
}

func TestTeamInstructionsInput(t *testing.T) {
	dir := isolate(t)
	must(t, "team", "create", "shop", "api")
	if _, err := run(t, "from stdin\n", "team", "instructions", "set", "shop", "-"); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{"empty": " ", "long": strings.Repeat("ä", talk.MaxInstructions+1), "control": "a\x1b[2J"} {
		if _, err := run(t, text, "team", "instructions", "set", "shop"); err == nil {
			t.Errorf("%s text accepted", name)
		}
	}
	if got, _ := talk.LoadInstructions("shop"); got != "from stdin" {
		t.Errorf("instructions %q", got)
	}

	// The editor works on a copy; a change made meanwhile is not overwritten.
	editor := filepath.Join(dir, "ed it.sh")
	os.WriteFile(editor, []byte("#!/bin/sh\necho edited >> \"$2\"\n"), 0o700)
	t.Setenv("VISUAL", "'"+editor+"' --wait")
	must(t, "team", "instructions", "edit", "shop")
	if got, _ := talk.LoadInstructions("shop"); got != "from stdin\nedited" {
		t.Errorf("after the editor: %q", got)
	}
	t.Setenv("TMPDIR", dir)
	cmd, save, err := talk.EditorCmd("shop")
	if err != nil || cmd.Run() != nil {
		t.Fatal(err)
	}
	must(t, "team", "instructions", "set", "shop", "meanwhile")
	if _, err := save(); err == nil || !strings.Contains(err.Error(), "still in "+dir) {
		t.Errorf("save after another change: %v", err)
	}
	p, _ := talk.InstructionsPath("shop")
	os.Chmod(p, 0o666)
	if _, err := talk.LoadInstructions("shop"); err == nil {
		t.Error("instructions that others may write were read")
	}
}

func TestNewTeamGetsDefaultInstructions(t *testing.T) {
	isolate(t)
	t.Setenv("STY", "1.api")
	orig := talk.ListSessions
	t.Cleanup(func() { talk.ListSessions = orig })
	talk.ListSessions = func() ([]screen.Session, error) { return nil, nil }
	load := func(team string) string {
		t.Helper()
		text, err := talk.LoadInstructions(team)
		if err != nil {
			t.Fatal(err)
		}
		return text
	}

	out := must(t, "team", "create", "shop", "api", "box:db")
	for _, want := range []string{"default instructions", "show shop", "clear shop", "other hosts"} {
		if !strings.Contains(out, want) {
			t.Errorf("%q missing from %q", want, out)
		}
	}
	text := load("shop")
	if !strings.Contains(text, "TEAM TASKS") || 2*len(text) > talk.MaxInstructions {
		t.Errorf("default instructions of %d bytes: %q", len(text), text)
	}
	if got := ask(t, event("SessionStart", "a", "")); !strings.Contains(got, text) {
		t.Errorf("the agent got %q", got)
	}

	// Another member neither resets changed instructions nor brings removed ones back.
	must(t, "team", "instructions", "set", "shop", "Mine.")
	must(t, "team", "add", "web", "--to", "shop")
	if got := load("shop"); got != "Mine." {
		t.Errorf("changed instructions became %q", got)
	}
	must(t, "team", "instructions", "clear", "shop")
	must(t, "team", "add", "db", "--to", "shop")
	if got := load("shop"); got != "" {
		t.Errorf("removed instructions came back: %q", got)
	}

	// The defaults are about messages; a team that only sees has no use for them.
	must(t, "team", "create", "watchers", "api", "--allow", "see")
	if got := load("watchers"); got != "" {
		t.Errorf("a team that only sees got %q", got)
	}

	// A file written before the team was created is the user's.
	p, _ := talk.InstructionsPath("early")
	if err := os.WriteFile(p, []byte("Written first.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if out := must(t, "team", "create", "early", "api"); !strings.Contains(out, "already there") {
		t.Errorf("output %q", out)
	}
	if got := load("early"); got != "Written first." {
		t.Errorf("existing instructions became %q", got)
	}
}
