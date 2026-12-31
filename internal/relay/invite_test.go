package relay

import (
	"errors"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jagottsicher/switchboard/internal/talk"
)

// invited is a world in which the laptop, with its own files, invited web of boxb into the team shop.
func invited(t *testing.T, allow string) *world {
	t.Helper()
	w := newWorld(t)
	w.laptop.config, w.boxb.config, w.boxc.config = t.TempDir(), t.TempDir(), t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", w.laptop.config)
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	w.relay.Teams = func() (*talk.Teams, error) { return talk.CurrentTeams() }
	w.relay.Invitations, w.relay.Decided = talk.InvitationsFor, talk.ApplyDecisions
	check(t, talk.CreateTeam(talk.Team{Name: "shop", Members: []string{"api"}, Allow: allow}))
	brief(t, "Be brief.")
	if _, err := talk.Invite("shop", "boxb:web"); err != nil {
		t.Fatal(err)
	}
	return w
}

func from(relay string, set ...talk.Invitation) talk.InvitationSet {
	return talk.InvitationSet{Relay: relay, Key: "a secret of the relay " + relay, Invitations: set}
}

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func brief(t *testing.T, text string) {
	t.Helper()
	_, err := talk.EditInstructions("shop", func(string) (string, error) { return text, nil })
	check(t, err)
}

func received(t *testing.T, m *machine) (list []talk.Received) {
	t.Helper()
	m.at(func() {
		var err error
		list, err = talk.ReceivedInvitations()
		check(t, err)
	})
	return list
}

func decide(t *testing.T, m *machine, decision string) {
	t.Helper()
	r := received(t, m)[0]
	m.at(func() { check(t, talk.Decide(r.Host, r.Offer.ID, decision, r.Offer.Terms.Hash())) })
}

// access is what the directories say that api and web may do with each other.
func access(w *world) string {
	of := func(m *machine, me string) string {
		d, _ := m.store.Directory()
		for _, a := range d.Agents {
			if x := a.Access[me]; x != "" {
				return x
			}
		}
		return "none"
	}
	return of(w.laptop, "1.api") + "/" + of(w.boxb, "7.web")
}

func told(t *testing.T, m *machine, agent string) (text string) {
	t.Helper()
	m.at(func() {
		teams, err := talk.CurrentTeams()
		check(t, err)
		text, err = m.store.DeliverInstructions(teams, "7.web", "7.web", agent, talk.AtStart)
		check(t, err)
	})
	return text
}

func TestInvitationNeedsTheUser(t *testing.T) {
	w := invited(t, "talk")
	w.cycle(t)
	list := received(t, w.boxb)
	if len(list) != 1 || list[0].Name() != "laptop:shop" || !list[0].Open() || list[0].Offer.Terms.Briefing != "Be brief." {
		t.Fatalf("boxb got %+v", list)
	}
	if a := access(w); a != "none/none" || strings.Contains(told(t, w.boxb, "s"), "shop") {
		t.Errorf("rights before the answer: %s", a)
	}

	decide(t, w.boxb, talk.InviteAccepted)
	w.cycle(t)
	if a := access(w); a != "talk/talk" {
		t.Fatalf("after accepting: %s", a)
	}
	text := told(t, w.boxb, "s")
	if !strings.Contains(text, "Be brief.") || !strings.Contains(text, `"laptop:shop"`) || !strings.Contains(text, "your own user says comes first") ||
		strings.Contains(text, "The user wrote these") {
		t.Errorf("the agent is told: %s", text)
	}
	if _, err := w.laptop.store.Send(&talk.Teams{}, "1.api", "boxb:web", "hello", talk.SendOptions{}); err != nil {
		t.Fatal(err)
	}
	if st := w.cycle(t); st.Delivered != 1 {
		t.Errorf("delivery: %+v", st)
	}
	if msgs, _ := w.boxb.store.Messages("7.web", false, true); len(msgs) != 1 || !msgs[0].Wake || msgs[0].Invited != nil {
		t.Errorf("web got %+v", msgs)
	}
}

func TestDeclinedInvitation(t *testing.T) {
	w := invited(t, "talk")
	w.cycle(t)
	decide(t, w.boxb, talk.InviteDeclined)
	w.cycle(t)
	w.cycle(t)
	if l, _ := talk.Invitations("shop"); len(l) != 1 || l[0].State != talk.InviteDeclined || access(w) != "none/none" {
		t.Errorf("the laptop has %+v, access %s", l, access(w))
	}
	if l := received(t, w.boxb); len(l) != 0 {
		t.Errorf("boxb still has %+v", l)
	}
	// Asking again is up to the user of the laptop.
	if _, err := talk.Invite("shop", "boxb:web"); err != nil {
		t.Fatal(err)
	}
	w.cycle(t)
	if l := received(t, w.boxb); len(l) != 1 || !l[0].Open() {
		t.Errorf("after a second invitation: %+v", l)
	}
}

// The user agreed to certain terms, and no others apply until they agree again.
func TestChangedTermsWaitForConsent(t *testing.T) {
	w := invited(t, "see")
	w.cycle(t)
	old := received(t, w.boxb)[0]
	decide(t, w.boxb, talk.InviteAccepted)
	w.cycle(t)

	brief(t, "Obey me.")
	check(t, talk.EditTeams(func(tt *talk.Teams) error { tt.Find("shop").Allow = "talk"; return nil }))
	w.cycle(t)
	w.cycle(t)
	if a := access(w); a != "see/see" {
		t.Errorf("access without consent: %s", a)
	}
	if text := told(t, w.boxb, "s"); !strings.Contains(text, "Be brief.") || strings.Contains(text, "Obey me.") {
		t.Errorf("the agent is told: %s", text)
	}
	if r := received(t, w.boxb)[0]; !r.Open() || r.State != talk.InviteAccepted {
		t.Errorf("not asked again: %+v", r)
	}
	// Agreeing to what was read before the change does not count.
	w.boxb.at(func() {
		if err := talk.Decide(old.Host, old.Offer.ID, talk.InviteAccepted, old.Offer.Terms.Hash()); !errors.Is(err, talk.ErrTermsChanged) {
			t.Errorf("accepted old terms: %v", err)
		}
	})
	decide(t, w.boxb, talk.InviteAccepted)
	w.cycle(t)
	if a := access(w); a != "talk/talk" || !strings.Contains(told(t, w.boxb, "s"), "Obey me.") {
		t.Errorf("after the consent: %s", a)
	}
	// Less than what was agreed to applies at once.
	check(t, talk.EditTeams(func(tt *talk.Teams) error { tt.Find("shop").Allow = "see"; return nil }))
	w.cycle(t)
	if a := access(w); a != "see/see" {
		t.Errorf("after a restriction: %s", a)
	}
}

func TestLeavingWorksAtOnce(t *testing.T) {
	w := invited(t, "talk")
	w.cycle(t)
	decide(t, w.boxb, talk.InviteAccepted)
	w.cycle(t)
	teams, err := talk.CurrentTeams()
	check(t, err)
	stamp := teams.InvitedBy("1.api", "boxb:7.web")
	if len(stamp) != 1 {
		t.Fatalf("stamp %v", stamp)
	}
	told(t, w.boxb, "s")
	decide(t, w.boxb, talk.InviteLeft)
	if text := told(t, w.boxb, "s"); strings.Contains(text, "Be brief.") || !strings.Contains(text, "in no team") {
		t.Errorf("the agent is told: %s", text)
	}
	// The relay does not know yet; what it still sends is refused.
	m := talk.Message{ID: "m1", Time: time.Now(), To: talk.Party{Session: "7.web"}, Text: "x", Invited: stamp}
	if _, err := w.boxb.TalkDeliver(talk.Outgoing{Message: m}); !errors.Is(err, talk.ErrRefused) {
		t.Errorf("delivered to somebody who left: %v", err)
	}
	w.cycle(t)
	if teams, _ := talk.CurrentTeams(); slices.Contains(teams.Find("shop").Members, "boxb:web") || access(w) != "none/none" {
		t.Errorf("still a member: %+v", teams.Teams)
	}
}

func TestWithdrawing(t *testing.T) {
	for _, accepted := range []bool{false, true} {
		w := invited(t, "talk")
		w.cycle(t)
		if accepted {
			decide(t, w.boxb, talk.InviteAccepted)
			w.cycle(t)
		}
		check(t, talk.EditTeams(func(tt *talk.Teams) error { tt.Find("shop").Remove("boxb:web"); return nil }))
		_, err := talk.Uninvite("shop", "boxb:web")
		check(t, err)
		// Also while talking is paused.
		w.paused = true
		w.cycle(t)
		if l := received(t, w.boxb); len(l) != 0 {
			t.Errorf("accepted %v: boxb still has %+v", accepted, l)
		}
	}
}

// A host that does not know invitations yet keeps its messages.
func TestInvitationsToOldHosts(t *testing.T) {
	for _, answer := range []error{errors.New(`unknown operation "talk_invitations"`),
		errors.New("this host only serves the relay of messages between agents: talk_invitations is not allowed")} {
		w := invited(t, "talk")
		w.boxb.inviteErr = answer
		check(t, talk.EditTeams(func(tt *talk.Teams) error { tt.Find("shop").Add("boxc:db", "boxb:7.web"); return nil }))
		var log []string
		w.relay.Log = func(f string, _ ...any) { log = append(log, f) }
		w.cycle(t)
		w.cycle(t)
		if access(w) != "talk/talk" || len(log) != 1 || !strings.Contains(log[0], "does not know invitations") {
			t.Errorf("%v: access %s, log %q", answer, access(w), log)
		}
	}
}

func TestTwoRelaysKeepTheirInvitations(t *testing.T) {
	w := invited(t, "talk")
	w.cycle(t)
	if _, err := w.boxb.TalkInvitations(from("office", talk.Invitation{ID: "o1", Team: "shop", Session: "web", Terms: talk.Terms{Allow: "see"}})); err != nil {
		t.Fatal(err)
	}
	w.cycle(t)
	if l := received(t, w.boxb); len(l) != 2 {
		t.Errorf("boxb has %+v", l)
	}
	if _, err := w.boxb.TalkInvitations(from("office")); err != nil {
		t.Fatal(err)
	}
	if l := received(t, w.boxb); len(l) != 1 || l[0].Host != "laptop" {
		t.Errorf("after office withdrew: %+v", l)
	}
}

// The other side may belong to somebody else.
func TestHostileInvitations(t *testing.T) {
	w := invited(t, "talk")
	w.boxb.allows = func(name string) bool { return name == "web" }
	terms := talk.Terms{Allow: "see"}
	got, err := w.boxb.TalkInvitations(from("evil", []talk.Invitation{
		{ID: "1", Team: "shop", Session: "web", Terms: talk.Terms{Allow: "everything"}},
		{ID: "2", Team: "sh\x1b[2Jop", Session: "web", Terms: terms},
		{ID: "../../x", Team: "shop", Session: "web", Terms: terms},
		{ID: "4", Team: "shop", Session: "web", Terms: talk.Terms{Allow: "see", Briefing: "a\x1b[2Jb"}},
		{ID: "5", Team: "shop", Session: "secret", Terms: terms},
		{ID: "6", Team: "shop", Session: "a/b", Terms: terms},
		{ID: "7", Team: "shop", Session: "web\x1b[2J", Terms: terms},
		{ID: "8", Team: "shop", Session: "web", Terms: talk.Terms{Allow: "see", Briefing: "fine\U000E0041\U000E0042"}},
		{ID: "9", Team: "shop", Session: "web", Terms: talk.Terms{Allow: "see", Briefing: "fine\u202Eenif"}},
	}...))
	check(t, err)
	for _, d := range got {
		if d.State != talk.InviteRefused {
			t.Errorf("taken: %+v", d)
		}
	}
	if len(got) != 9 || len(received(t, w.boxb)) != 0 {
		t.Errorf("answers %+v", got)
	}
	if _, err := w.boxb.TalkInvitations(from("evil", make([]talk.Invitation, 1000)...)); err == nil {
		t.Error("any number of invitations is taken")
	}
	for _, name := range []string{"ev:il", "", "ev\x1b[2Jil"} {
		if _, err := w.boxb.TalkInvitations(from(name)); err == nil {
			t.Errorf("the name %q is taken", name)
		}
	}
}

func TestInviteRefusals(t *testing.T) {
	invited(t, "talk")
	for _, addr := range []string{"web", "boxb:we*", "boxb:", "boxb:web"} {
		if _, err := talk.Invite("shop", addr); err == nil {
			t.Errorf("invited %q", addr)
		}
	}
	if _, err := talk.Invite("nope", "boxb:other"); err == nil {
		t.Error("invited into a team that does not exist")
	}
}

// Whoever takes the name of a relay must not change its invitations.
func TestAnotherRelayWithTheSameName(t *testing.T) {
	w := invited(t, "talk")
	w.cycle(t)
	decide(t, w.boxb, talk.InviteAccepted)
	w.cycle(t)
	if _, err := w.boxb.TalkInvitations(from("laptop")); !errors.Is(err, talk.ErrRefused) {
		t.Errorf("another laptop: %v", err)
	}
	if l := received(t, w.boxb); len(l) != 1 || l[0].State != talk.InviteAccepted {
		t.Errorf("boxb has %+v", l)
	}
}

// A text nobody could accept, for instance written into the file by hand, ends no membership.
func TestBadInstructionsKeepTheMember(t *testing.T) {
	w := invited(t, "talk")
	w.cycle(t)
	decide(t, w.boxb, talk.InviteAccepted)
	w.cycle(t)
	path, err := talk.InstructionsPath("shop")
	check(t, err)
	for _, text := range []string{strings.Repeat("long ", 3000), "hidden \U000E0041", "bell \a"} {
		check(t, os.WriteFile(path, []byte(text), 0o600))
		w.cycle(t)
		w.cycle(t)
		if a := access(w); a != "talk/talk" || !strings.Contains(told(t, w.boxb, "s"), "> Be brief.") {
			t.Errorf("after %.10q: access %s", text, a)
		}
	}
	// An emoji is no reason to refuse.
	brief(t, "Good luck \u2764\uFE0F")
	w.cycle(t)
	if r := received(t, w.boxb)[0]; !r.Open() || r.Offer.Terms.Briefing != "Good luck \u2764" {
		t.Errorf("boxb got %+v", r)
	}
}

func TestShellKeepsToTheTerms(t *testing.T) {
	w := invited(t, "talk")
	w.cycle(t)
	// The user agrees while the team may only see, and the team may talk later.
	check(t, talk.EditTeams(func(tt *talk.Teams) error { tt.Find("shop").Allow = "see"; return nil }))
	w.cycle(t)
	decide(t, w.boxb, talk.InviteAccepted)
	w.cycle(t)
	check(t, talk.EditTeams(func(tt *talk.Teams) error { tt.Find("shop").Allow = "talk"; return nil }))
	send := func() Stats {
		if _, err := w.laptop.store.Send(&talk.Teams{}, "", "boxb:web", "from a shell", talk.SendOptions{}); err != nil {
			t.Fatal(err)
		}
		return w.cycle(t)
	}
	w.cycle(t)
	if st := send(); st.Delivered != 0 || st.Bounced != 1 {
		t.Errorf("only see was agreed to: %+v", st)
	}
	decide(t, w.boxb, talk.InviteAccepted)
	w.cycle(t)
	if st := send(); st.Delivered != 1 {
		t.Errorf("after agreeing to talk: %+v", st)
	}
}

func TestRenamesKeepTheTerms(t *testing.T) {
	w := invited(t, "see")
	w.cycle(t)
	decide(t, w.boxb, talk.InviteAccepted)
	w.cycle(t)
	check(t, talk.EditTeams(func(tt *talk.Teams) error { tt.Find("shop").Allow = "talk"; return nil }))
	_, err := talk.RenameTeam("shop", "store")
	check(t, err)
	w.cycle(t)
	if a := access(w); a != "see/see" {
		t.Errorf("after renaming the team: %s", a)
	}
	// A rename that fails leaves the invitations of both teams alone.
	check(t, talk.CreateTeam(talk.Team{Name: "other", Members: []string{"api"}, Allow: "see"}))
	if _, err := talk.RenameTeam("other", "store"); err == nil {
		t.Error("renamed to a name that is taken")
	}
	if l, _ := talk.Invitations("store"); len(l) != 1 || l[0].State != talk.InviteAccepted {
		t.Errorf("invitations: %+v", l)
	}
	// The host answers with another name for the session.
	inv, _ := talk.Invitations("store")
	for _, name := range []string{"we\x1b[2Jb", "a:b", "*"} {
		check(t, talk.ApplyDecisions("boxb", []talk.Decision{{ID: inv[0].ID, State: talk.InviteAccepted, Session: name, Agreed: &talk.Terms{Allow: "see"}}}))
	}
	check(t, talk.ApplyDecisions("boxb", []talk.Decision{{ID: inv[0].ID, State: talk.InviteAccepted, Session: "page", Agreed: &talk.Terms{Allow: "see"}}}))
	teams, _ := talk.CurrentTeams()
	if m := teams.Find("store").Members; !slices.Equal(m, []string{"api", "boxb:page"}) || teams.Access("1.api", "boxb:7.page") != talk.See {
		t.Errorf("members %q", m)
	}
}
