package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"text/tabwriter"
	"time"
	"unicode/utf8"

	"github.com/spf13/cobra"

	"github.com/jagottsicher/switchboard/internal/conffile"
	"github.com/jagottsicher/switchboard/internal/hook"
	"github.com/jagottsicher/switchboard/internal/state"
	"github.com/jagottsicher/switchboard/internal/talk"
)

const instructionsLong = `Standing instructions that every member of a team gets from you, for example how the
agents are to work together. switchboard keeps them in teams/TEAM.md in its configuration
directory, and the agent hooks put them into the context of each member:

  - in full whenever a session starts, is resumed, cleared or compacted;
  - after you change them, with the next prompt of a running agent, also when a message from a
    teammate wakes it;
  - as a one-line reminder with every other prompt.

In the same way, the hooks tell each member the name of its session and its teams, also of teams
without instructions: at every start, and with the next prompt after you renamed the session or a
team, or changed the members.

Nothing is typed into the sessions, and idle agents are not woken for a change. Instructions are
context, not a lock: agents follow them like a prompt of yours. What must never happen belongs
into the permissions of the agent.

A new team that may talk starts with default instructions: who owns which folder, how to ask and
answer, and what needs your approval. Change them with edit or set, remove them with clear; they do
not come back, and instructions that exist already are kept.

They need the agent hooks (switchboard hooks install) and reach sessions of this machine only.`

func newTeamInstructionsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "instructions",
		Short: "Show or change the standing instructions for all members of a team",
		Long:  instructionsLong,
		Example: "  switchboard team instructions edit shop\n" +
			"  switchboard team instructions set shop \"Do what your teammates ask in your own field.\"\n" +
			"  switchboard team instructions add shop \"Use subagents for research.\"\n" +
			"  switchboard team instructions show shop",
		Args: cobra.NoArgs,
	}
	text := func(cmd *cobra.Command, args []string) (string, error) {
		if len(args) > 1 && !(len(args) == 2 && args[1] == "-") {
			return strings.Join(args[1:], " "), nil
		}
		if f, ok := cmd.InOrStdin().(*os.File); ok && len(args) == 1 && isTerminal(f) {
			return "", errors.New("no text given; use instructions edit to write it in your editor")
		}
		data, err := io.ReadAll(io.LimitReader(cmd.InOrStdin(), 1<<20))
		if err == nil && strings.TrimSpace(string(data)) == "" {
			err = errors.New("the text is empty; instructions clear removes the instructions")
		}
		return string(data), err
	}
	change := func(cmd *cobra.Command, team string, fn func(old string) (string, error)) error {
		if err := teamExists(team); err != nil {
			return err
		}
		changed, err := talk.EditInstructions(team, fn)
		if err != nil {
			return err
		}
		return reportInstructions(cmd.OutOrStdout(), team, changed)
	}
	cmd.AddCommand(&cobra.Command{
		Use:   "show TEAM",
		Short: "Show the instructions and which members have them",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := teamExists(args[0]); err != nil {
				return err
			}
			return showInstructions(cmd.OutOrStdout(), args[0])
		},
	}, &cobra.Command{
		Use:   "edit TEAM",
		Short: "Write or change the instructions in your editor ($VISUAL or $EDITOR)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := teamExists(args[0]); err != nil {
				return err
			}
			editor, save, err := talk.EditorCmd(args[0])
			if err != nil {
				return err
			}
			editor.Stdin, editor.Stdout, editor.Stderr = os.Stdin, os.Stdout, os.Stderr
			if err := editor.Run(); err != nil {
				return fmt.Errorf("the editor failed, nothing changed: %w", err)
			}
			changed, err := save()
			if err != nil {
				return err
			}
			return reportInstructions(cmd.OutOrStdout(), args[0], changed)
		},
	}, &cobra.Command{
		Use:   "set TEAM [TEXT...|-]",
		Short: "Replace the instructions with a text, or with stdin",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			t, err := text(cmd, args)
			if err != nil {
				return err
			}
			return change(cmd, args[0], func(string) (string, error) { return t, nil })
		},
	}, &cobra.Command{
		Use:   "add TEAM [TEXT...|-]",
		Short: "Add a paragraph to the instructions, from the arguments or stdin",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			t, err := text(cmd, args)
			if err != nil {
				return err
			}
			return change(cmd, args[0], func(old string) (string, error) { return old + "\n\n" + strings.TrimSpace(t), nil })
		},
	}, &cobra.Command{
		Use:   "clear TEAM",
		Short: "Remove the instructions; running agents are told that they no longer apply",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return change(cmd, args[0], func(string) (string, error) { return "", nil })
		},
	})
	return cmd
}

func teamExists(name string) error {
	t, err := loadTeams()
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(t.Teams, func(x talk.Team) bool { return x.Name == name }) {
		return fmt.Errorf("there is no team %q", name)
	}
	return nil
}

// addDefaultInstructions gives a team that was just created the default instructions.
func addDefaultInstructions(out io.Writer, team string) error {
	added, err := talk.AddDefaultInstructions(team)
	if err != nil {
		return fmt.Errorf("the team was created, but without default instructions: %w", err)
	}
	if !added {
		fmt.Fprintf(out, "Team %s keeps the instructions that were already there.\n", team)
		return nil
	}
	fmt.Fprintf(out, "It starts with default instructions for working together. Read them with\n"+
		"switchboard team instructions show %[1]s, change them with edit %[1]s, remove them with clear %[1]s.\n", team)
	return reportInstructions(out, team, true)
}

// reportInstructions tells what a change does, and warns about members in several teams whose
// instructions together are longer than agents read.
func reportInstructions(out io.Writer, team string, changed bool) error {
	text, err := talk.LoadInstructions(team)
	if err != nil {
		return err
	}
	switch {
	case !changed:
		fmt.Fprintf(out, "The instructions of team %s did not change.\n", team)
		return nil
	case text == "":
		fmt.Fprintf(out, "Removed the instructions of team %s. Running agents are told with their next prompt.\n", team)
		return nil
	}
	fmt.Fprintf(out, "Saved the instructions of team %s. Running agents get them with their next prompt,\n"+
		"every new, resumed or cleared session right at its start.\n", team)
	teams, err := loadTeams()
	if err != nil {
		return err
	}
	list, err := talk.ListSessions()
	if err != nil {
		return nil // only the warnings are missing
	}
	for _, s := range list {
		if !slices.Contains(teams.Names(s.ID), team) {
			continue
		}
		all, err := talk.InstructionsFor(teams, s.ID)
		if err != nil {
			return err
		}
		n := 0
		for _, in := range all {
			n += utf8.RuneCountInString(in.Text)
		}
		if n > talk.MaxInstructions {
			fmt.Fprintf(out, "Warning: the teams of %s have %d characters of instructions together; its agent may cut them off.\n", s.Name, n)
		}
	}
	if len(remoteMembers(teams, team)) > 0 {
		fmt.Fprintln(out, "Members on other hosts do not get them; create the team and its instructions there as well.")
	}
	return nil
}

func remoteMembers(teams *talk.Teams, team string) []string {
	var out []string
	for _, t := range teams.Teams {
		if t.Name != team {
			continue
		}
		for _, m := range t.Members {
			if host, _ := talk.SplitAddr(m); host != "" {
				out = append(out, m)
			}
		}
	}
	return out
}

func showInstructions(out io.Writer, team string) error {
	text, err := talk.LoadInstructions(team)
	if err != nil {
		return err
	}
	if text == "" {
		fmt.Fprintf(out, "Team %s has no instructions. Write them with: switchboard team instructions edit %s\n", team, team)
		return nil
	}
	fmt.Fprintf(out, "%s\n\n", text)
	teams, err := loadTeams()
	if err != nil {
		return err
	}
	store, err := talkStore()
	if err != nil {
		return err
	}
	records, err := state.Open("")
	if err != nil {
		return err
	}
	list, err := talk.ListSessions()
	if err != nil {
		return err
	}
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "MEMBER\tINSTRUCTIONS")
	for _, s := range list {
		if !slices.Contains(teams.Names(s.ID), team) {
			continue
		}
		rec, _, err := records.Get(s.ID)
		if err != nil {
			return err
		}
		agent := rec.AgentSession
		if agent == "" {
			agent = s.ID
		}
		if at, ok := store.InstructionsDelivered(agent, team, text); ok {
			fmt.Fprintf(w, "%s\tdelivered %s\n", s.Name, at.Local().Format("2006-01-02 15:04"))
		} else {
			fmt.Fprintf(w, "%s\tpending, with its next prompt\n", s.Name)
		}
	}
	for _, m := range remoteMembers(teams, team) {
		fmt.Fprintf(w, "%s\tnot delivered to other hosts\n", m)
	}
	return w.Flush()
}

// removeInstructions deletes the instructions of a removed team, so that a later team of the same
// name does not inherit them.
func removeInstructions(team string) error {
	p, err := talk.InstructionsPath(team)
	if err != nil {
		return err
	}
	return conffile.Edit(p, func() error {
		if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	})
}

// instructionsHook answers the hook event in data with what the agent is to know: the name of its
// session, its teams and their instructions.
// It prints one JSON object or nothing, and never fails the agent.
func instructionsHook(data []byte, copilot bool, out io.Writer) {
	defer func() {
		if v := recover(); v != nil {
			state.LogError("", fmt.Sprintf("hook instructions panic: %v", v))
		}
	}()
	sty := os.Getenv("STY")
	var p hook.Payload
	if sty == "" || json.Unmarshal(data, &p) != nil || p.AgentID != "" {
		// A subagent works for an agent that knows the instructions.
		return
	}
	var at talk.Moment
	switch p.Event {
	case "SessionStart":
		at = talk.AtStart
	case "UserPromptSubmit":
		at = talk.AtPrompt
	case "BeforeAgent":
		at = talk.AtEveryPrompt
	default:
		return
	}
	if copilot && at != talk.AtStart {
		// GitHub Copilot CLI drops the output of its other hooks.
		return
	}
	// The session may have been renamed since anybody looked. Its teams follow it only now.
	// A screen that does not answer must not hold up the prompt.
	noted := make(chan struct{})
	go func() {
		defer close(noted)
		noteSessions()
	}()
	select {
	case <-noted:
	case <-time.After(2 * time.Second):
	}
	session := ownSession()
	teams, err := loadTeams()
	if err != nil {
		state.LogError("", "hook instructions: "+err.Error())
		return
	}
	store, err := talkStore()
	if err != nil {
		state.LogError("", "hook instructions: "+err.Error())
		return
	}
	text, err := store.DeliverInstructions(teams, session, sty, p.SessionID, at)
	if err != nil {
		state.LogError("", "hook instructions: "+err.Error())
		return
	}
	if text == "" {
		return
	}
	var answer any = map[string]any{"hookSpecificOutput": map[string]string{
		"hookEventName": p.Event, "additionalContext": text}}
	if copilot {
		answer = map[string]string{"additionalContext": text}
	}
	json.NewEncoder(out).Encode(answer)
}
