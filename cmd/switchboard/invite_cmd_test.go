package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jagottsicher/switchboard/internal/talk"
)

func offer1(briefing string) []talk.Invitation {
	return []talk.Invitation{{ID: "i1", Team: "shop", Session: "api", Members: []string{"web"},
		Terms: talk.Terms{Allow: "talk", Wake: true, Briefing: briefing}}}
}

func sync(t *testing.T, briefing string) talk.Decision {
	t.Helper()
	d, _, err := talk.SyncInvitations(talk.InvitationSet{Relay: "bob", Key: "a secret of the relay", Invitations: offer1(briefing)}, nil)
	if err != nil || len(d) != 1 {
		t.Fatalf("%+v, %v", d, err)
	}
	return d[0]
}

func TestReviewInvitations(t *testing.T) {
	isolate(t)
	sync(t, "")
	// In a test there is no terminal, as for an agent.
	if out, err := run(t, "accept\n", "team", "review"); err == nil || sync(t, "").State != talk.InviteOpen {
		t.Fatalf("accepted without a terminal: %v %s", err, out)
	}
	orig := onlyUser
	t.Cleanup(func() { onlyUser = orig })
	onlyUser = func() error { return nil }

	out, err := run(t, "\n", "team", "review")
	if err != nil || !strings.Contains(out, `invited to the team "shop" on the host "bob"`) || !strings.Contains(out, "There are none yet") ||
		!strings.Contains(out, "uses your quota") || sync(t, "").State != talk.InviteOpen {
		t.Errorf("deciding later: %v %s", err, out)
	}
	if _, err := run(t, "accept\n", "team", "review"); err != nil || sync(t, "").State != talk.InviteAccepted {
		t.Errorf("accepting: %v", err)
	}
	if d := sync(t, "Test first."); d.State != talk.InviteAccepted || d.Agreed == nil {
		t.Errorf("after a change: %+v", d)
	}
	if out := must(t, "team", "invitations"); !strings.Contains(out, "bob:shop  api  member; the terms changed") {
		t.Errorf("list: %s", out)
	}
	if out, _ := run(t, "\n", "team", "review"); !strings.Contains(out, "  | Test first.") || !strings.Contains(out, "What you accepted before applies") {
		t.Errorf("new terms: %s", out)
	}
	must(t, "team", "leave", "bob:shop")
	if d := sync(t, "Test first."); d.State != talk.InviteLeft {
		t.Errorf("after leaving: %+v", d)
	}
	if out, _ := run(t, "accept\n", "team", "review"); !strings.Contains(out, "No invitation waits") {
		t.Errorf("after leaving: %s", out)
	}
}

func TestInviteFromTheCommandLine(t *testing.T) {
	isolate(t)
	dir := filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "switchboard")
	os.MkdirAll(dir, 0o700)
	os.WriteFile(filepath.Join(dir, "config.toml"), []byte("[[host]]\nname = \"bob\"\nrelay_only = true\n[[host]]\nname = \"own\"\n"), 0o600)
	must(t, "team", "create", "shop", "web")
	if _, err := run(t, "", "team", "add", "bob:api", "--to", "shop"); err == nil || !strings.Contains(err.Error(), "team invite bob:api --to shop") {
		t.Errorf("added somebody else's agent: %v", err)
	}
	must(t, "team", "add", "own:api", "--to", "shop")
	if _, err := run(t, "", "team", "invite", "eve:api", "--to", "shop"); err == nil {
		t.Error("invited from an unknown host")
	}
	must(t, "team", "invite", "bob:api", "--to", "shop")
	must(t, "team", "rename", "shop", "store")
	if out := must(t, "team", "list"); !strings.Contains(out, "bob:api to store: invited") || strings.Contains(out, "web, own:api, bob") {
		t.Errorf("list: %s", out)
	}
	must(t, "team", "remove", "bob:api", "--from", "store")
	if out := must(t, "team", "list"); strings.Contains(out, "bob:api") {
		t.Errorf("after withdrawing: %s", out)
	}
}
