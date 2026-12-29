package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/jagottsicher/switchboard/internal/talk"
)

func TestTeamRename(t *testing.T) {
	isolate(t)
	t.Setenv("STY", "1.api")
	must(t, "team", "create", "shop", "api", "web-*", "--no-wake")
	must(t, "team", "create", "watchers", "monitor", "--allow", "see")
	must(t, "team", "instructions", "set", "shop", "Work together.")
	ask(t, event("SessionStart", "a", ""))
	want, err := loadTeams()
	if err != nil {
		t.Fatal(err)
	}

	if out := must(t, "team", "rename", "shop", "store"); !strings.Contains(out, "Renamed team shop to store.") ||
		!strings.Contains(out, "instructions moved along") {
		t.Errorf("output: %q", out)
	}
	if out := must(t, "team", "rename", "watchers", "guards"); strings.Contains(out, "instructions") {
		t.Errorf("a team without instructions: %q", out)
	}
	colors := want.Colors()
	want.Teams[0].Name, want.Teams[1].Name = "store", "guards"
	got1, err := loadTeams()
	if err != nil || !reflect.DeepEqual(got1.Teams, want.Teams) {
		t.Errorf("teams: %+v, %v; want %+v", got1, err, want)
	}
	if c := got1.Colors(); c["store"] != colors["shop"] || c["guards"] != colors["watchers"] {
		t.Errorf("colors: %v, before the rename %v", c, colors)
	}
	for team, text := range map[string]string{"shop": "", "store": "Work together.", "watchers": "", "guards": ""} {
		if got, err := talk.LoadInstructions(team); err != nil || got != text {
			t.Errorf("instructions of %s: %q, %v", team, got, err)
		}
	}

	got := ask(t, event("UserPromptSubmit", "a", ""))
	for _, w := range []string{"Work together.", `"store"`, `"shop" no longer apply`} {
		if !strings.Contains(got, w) {
			t.Errorf("next prompt lacks %q: %q", w, got)
		}
	}
	got = ask(t, event("UserPromptSubmit", "a", ""))
	if !strings.Contains(got, `"store", given earlier`) || strings.Contains(got, "shop") {
		t.Errorf("prompt after that: %q", got)
	}
}

func TestTeamRenameRefusals(t *testing.T) {
	isolate(t)
	must(t, "team", "create", "shop", "api")
	must(t, "team", "create", "ops", "api")
	must(t, "team", "create", "plain", "api", "--allow", "see")
	teams, _ := talk.TeamsPath()
	leftover, _ := talk.InstructionsPath("leftover")
	if err := os.WriteFile(leftover, []byte("Old text.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	snapshot := func() map[string]string {
		files := map[string]string{}
		paths, _ := filepath.Glob(filepath.Join(filepath.Dir(leftover), "*.md"))
		for _, p := range append(paths, teams) {
			data, err := os.ReadFile(p)
			if err != nil {
				t.Fatal(err)
			}
			files[p] = string(data)
		}
		return files
	}
	before := snapshot()
	for _, c := range []struct{ old, name, want string }{
		{"nope", "store", "no team"},
		{"shop", "ops", "already a team"},
		{"shop", "shop", "already called"},
		{"shop", "../Store", "team name"},
		{"shop", "leftover", leftover},
		{"plain", "leftover", leftover},
	} {
		if _, err := run(t, "", "team", "rename", c.old, c.name); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("rename %s %s: %v, want %q", c.old, c.name, err, c.want)
		}
	}
	if after := snapshot(); !reflect.DeepEqual(after, before) {
		t.Errorf("a refused rename changed files: %v, before %v", after, before)
	}
}
