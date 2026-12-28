package main

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/talk"
)

// fakeSessions makes 1.api, 2.web, 3.db and 4.other the running sessions, and 5.web a dead one.
func fakeSessions(t *testing.T) {
	t.Helper()
	orig := talk.ListSessions
	t.Cleanup(func() { talk.ListSessions = orig })
	talk.ListSessions = func() ([]screen.Session, error) {
		return []screen.Session{
			{ID: "1.api", PID: 1, Name: "api"}, {ID: "2.web", PID: 2, Name: "web"},
			{ID: "3.db", PID: 3, Name: "db"}, {ID: "4.other", PID: 4, Name: "other"},
			{ID: "5.web", PID: 5, Name: "web", State: screen.StateDead},
		}, nil
	}
}

func unread(t *testing.T, session string) int {
	t.Helper()
	s, err := talkStore()
	if err != nil {
		t.Fatal(err)
	}
	n, _, _ := s.Unread(session)
	return n
}

func TestTeamCreateAddRemoveDelete(t *testing.T) {
	isolate(t)
	fakeSessions(t)
	must(t, "team", "create", "shop", "api", "--no-wake")
	if _, err := run(t, "", "team", "create", "shop", "web"); err == nil || !strings.Contains(err.Error(), "already a team") {
		t.Errorf("creating a team twice: %v", err)
	}
	if _, err := run(t, "", "team", "add", "web", "--to", "shpo"); err == nil || !strings.Contains(err.Error(), "team create") {
		t.Errorf("adding to an unknown team: %v", err)
	}
	if _, err := run(t, "", "team", "add", "web", "--to", "shop", "--allow", ""); err == nil {
		t.Error("an empty --allow was accepted")
	}
	team := func() talk.Team {
		t.Helper()
		teams, err := loadTeams()
		if err != nil || len(teams.Teams) != 1 {
			t.Fatalf("%v %+v", err, teams)
		}
		return teams.Teams[0]
	}

	// Without the flags, the settings stay.
	must(t, "team", "add", "web", "db", "api", "--to", "shop")
	if got := team(); strings.Join(got.Members, " ") != "api web db" || got.Allow != "talk" || got.Wakes() {
		t.Errorf("after add: %+v", got)
	}
	must(t, "team", "add", "api", "--to", "shop", "--allow", "see")
	if got := team(); len(got.Members) != 3 || got.Allow != "see" {
		t.Errorf("after changing the access: %+v", got)
	}
	must(t, "team", "remove", "web", "db", "--from", "shop")
	if got := team(); strings.Join(got.Members, " ") != "api" {
		t.Errorf("after remove: %+v", got)
	}
	if _, err := run(t, "", "team", "remove", "web", "--from", "shop"); err == nil {
		t.Error("removing a session that is no member succeeded")
	}
	must(t, "team", "delete", "shop")
	if teams, _ := loadTeams(); len(teams.Teams) != 0 {
		t.Errorf("after delete: %+v", teams)
	}
	if text, _ := talk.LoadInstructions("shop"); text != "" {
		t.Errorf("the instructions stayed: %q", text)
	}
	if _, err := run(t, "", "team", "delete", "shop"); err == nil {
		t.Error("deleting a missing team succeeded")
	}
}

func TestTellTeam(t *testing.T) {
	isolate(t)
	fakeSessions(t)
	must(t, "team", "create", "shop", "api", "web", "a*", "d?")
	must(t, "team", "create", "watchers", "api", "web", "--allow", "see")
	must(t, "team", "create", "asleep", "api", "nobody")

	// The sender gets nothing, a member that matches twice one message, a dead session none.
	t.Setenv("STY", "1.api")
	out := must(t, "tell", "--team", "shop", "The API is ready.")
	if strings.Count(out, "Sent ") != 2 || !strings.Contains(out, "to 2.web.") || !strings.Contains(out, "to 3.db.") {
		t.Errorf("output %q", out)
	}
	for id, want := range map[string]int{"1.api": 0, "2.web": 1, "3.db": 1, "4.other": 0, "5.web": 0} {
		if got := unread(t, id); got != want {
			t.Errorf("%s has %d messages, want %d", id, got, want)
		}
	}

	for _, c := range []struct{ sty, team, want string }{
		{"1.api", "nope", "no team"},
		{"1.api", "watchers", "only see"},
		{"4.other", "shop", "not a member"},
		{"1.api", "asleep", "no other member"},
	} {
		t.Setenv("STY", c.sty)
		if _, err := run(t, "", "tell", "--team", c.team, "x"); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%+v: %v", c, err)
		}
		if got := status(t, "tell", "--team", c.team, "x"); got != exitError {
			t.Errorf("%+v: exit %d", c, got)
		}
	}

	// A shell outside screen may write to a team, as it may to any session.
	t.Setenv("STY", "")
	if out := must(t, "tell", "x", "--team", "shop"); strings.Count(out, "Sent ") != 3 {
		t.Errorf("from a shell: %q", out)
	}

	// When nothing at all is sent, it is a failure, not a partial one.
	must(t, "talk", "pause")
	if got := status(t, "tell", "--team", "shop", "x"); got != exitError {
		t.Errorf("paused: exit %d", got)
	}
	must(t, "talk", "resume")

	// The limit of messages applies to every receiver.
	orig := talk.MaxPerWindow
	t.Cleanup(func() { talk.MaxPerWindow = orig })
	talk.MaxPerWindow = 3
	t.Setenv("STY", "1.api") // sent two above
	n := unread(t, "2.web") + unread(t, "3.db")
	if got := status(t, "tell", "--team", "shop", "x"); got != exitPartial {
		t.Errorf("over the limit: exit %d", got)
	}
	if got := unread(t, "2.web") + unread(t, "3.db"); got != n+1 {
		t.Errorf("%d messages arrived, want 1", got-n)
	}
}

func TestTellTeamAcrossHosts(t *testing.T) {
	isolate(t)
	fakeSessions(t)
	t.Setenv("STY", "1.api")
	must(t, "team", "create", "shop", "api", "laptop:web", "box:db", "box:d*")
	s, err := talkStore()
	if err != nil {
		t.Fatal(err)
	}
	agent := func(session, access string) talk.RemoteAgent {
		_, name, _ := strings.Cut(session, ".")
		return talk.RemoteAgent{Host: "box", Session: session, Name: name, Access: map[string]string{"1.api": access}}
	}
	d := talk.Directory{Self: "laptop", Relay: "laptop", Updated: time.Now(),
		Agents: []talk.RemoteAgent{agent("7.db", "talk"), agent("8.stranger", "talk")}}
	if err := s.SetDirectory(d); err != nil {
		t.Fatal(err)
	}
	// laptop is this machine, and box:8.stranger is in another team.
	out := must(t, "tell", "--team", "shop", "hello")
	if strings.Count(out, "Sent ") != 2 || !strings.Contains(out, "to 2.web.") || !strings.Contains(out, "to box:7.db.") {
		t.Errorf("output %q", out)
	}
	if box, _ := s.Outbox(); len(box) != 1 || box[0].Message.To.Session != "7.db" {
		t.Errorf("outbox %+v", box)
	}

	// Without a current directory, the members on other hosts are named, not left out silently.
	d.Updated = time.Now().Add(-time.Hour)
	if err := s.SetDirectory(d); err != nil {
		t.Fatal(err)
	}
	out, err = run(t, "", "tell", "--team", "shop", "hello")
	if err == nil || !strings.Contains(out, "to 2.web.") || !strings.Contains(out, "Not sent to box:db:") {
		t.Errorf("without a relay: %v %q", err, out)
	}
	if got := status(t, "tell", "--team", "shop", "hello"); got != exitPartial {
		t.Errorf("without a relay: exit %d", got)
	}
}

func TestUnshareNeedsAGuestOrAll(t *testing.T) {
	dir := isolate(t)
	for _, name := range []string{"anna", "tom", "eve"} {
		f := dir + "/" + name + ".pub"
		os.WriteFile(f, []byte(pubKey(t, name)+"\n"), 0o600)
		must(t, "guest", "add", name, f)
	}
	must(t, "share", "api", "--with", "anna", "--with", "tom,eve")
	if out := must(t, "unshare", "api", "--from", "tom"); !strings.Contains(out, "Took back 1 share") {
		t.Errorf("unshare --from: %q", out)
	}
	if out := must(t, "unshare", "api", "--all"); !strings.Contains(out, "Took back 2 shares") {
		t.Errorf("unshare --all: %q", out)
	}
}
