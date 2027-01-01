package sessions

import (
	"testing"
	"time"

	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/state"
)

// TestStartedAgain: what runs in a session takes back the end that its last agent reported.
func TestStartedAgain(t *testing.T) {
	ended := func(id string, ago time.Duration) Info {
		return Info{Session: screen.Session{ID: id}, Agent: &state.Record{Agent: true, Status: state.StatusExited,
			StatusSince: now().Add(-ago), UpdatedAt: now().Add(-ago), Event: "SessionEnd", Message: "Session ended: logout",
			AgentSession: "old", Account: "codex:/home/u/.codex", Limits: []state.Limit{{Window: "5h"}}, Cwd: "/w"}}
	}
	dead := ended("4.dead", time.Minute)
	dead.State = screen.StateDead
	working := ended("5.working", time.Minute)
	working.Agent.Status = state.StatusWorking
	infos := []Info{ended("1.codex", time.Minute), ended("2.shell", time.Minute), ended("3.ending", time.Second), dead, working,
		ended("6.claude", time.Minute), {Session: screen.Session{ID: "7.plain"}}}
	stored := infos[0].Agent
	var asked []string
	startedAgain(infos, func(list []Info) map[string]string {
		for _, i := range list {
			asked = append(asked, i.ID)
		}
		return map[string]string{"1.codex": "codex", "6.claude": "claude"}
	})
	if len(asked) != 3 || asked[0] != "1.codex" || asked[1] != "2.shell" || asked[2] != "6.claude" {
		t.Errorf("asked for %v", asked)
	}
	for n, want := range []state.Status{state.StatusUnknown, state.StatusExited, state.StatusExited, state.StatusExited, state.StatusWorking, state.StatusUnknown} {
		if got := infos[n].Agent.Status; got != want {
			t.Errorf("%s is %s, want %s", infos[n].ID, got, want)
		}
	}
	if r := infos[0].Agent; r.AgentSession != "" || r.Message != "" || r.Event != "" || r.Cwd != "/w" || r.Account == "" || r.Limits == nil {
		t.Errorf("Codex after Codex: %+v", r)
	}
	if r := infos[5].Agent; r.Account != "" || r.Limits != nil {
		t.Errorf("keeps the account of another agent: %+v", r)
	}
	if stored.Status != state.StatusExited || stored.AgentSession != "old" {
		t.Errorf("the record itself changed: %+v", stored)
	}
	// Nobody to ask about: the processes are not read.
	startedAgain([]Info{working}, func([]Info) map[string]string { t.Error("asked for nothing"); return nil })
}
