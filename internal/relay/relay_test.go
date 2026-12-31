package relay

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/sessions"
	"github.com/jagottsicher/switchboard/internal/talk"
)

// machine is a host of the test: a real talk store in a directory of its own, and fixed sessions.
type machine struct {
	// config is its configuration directory, for tests of invitations. inviteErr is what it answers
	// to them, and allows limits the sessions the relay reaches.
	config    string
	inviteErr error
	allows    func(string) bool
	store     *talk.Store
	sessions  []string
	offline   bool
	ackFails  int
}

func (m *machine) List() (sessions.Listing, error) {
	if m.offline {
		return sessions.Listing{}, errors.New("host is offline")
	}
	var out []sessions.Info
	for _, id := range m.sessions {
		name := strings.SplitN(id, ".", 2)[1]
		out = append(out, sessions.Info{Session: screen.Session{ID: id, Name: name}, Status: "idle"})
	}
	return sessions.Listing{Sessions: out}, nil
}
func (m *machine) TalkOutboxPage(after string, max int64) ([]talk.Outgoing, bool, error) {
	return m.store.OutboxPage(after, max)
}
func (m *machine) TalkAck(ids []string) error {
	if m.ackFails > 0 {
		m.ackFails--
		return errors.New("connection lost")
	}
	m.store.AckOutbox(ids)
	return nil
}
func (m *machine) TalkDeliver(o talk.Outgoing) (msg talk.Message, err error) {
	if m.config == "" {
		return m.store.Deliver(o)
	}
	m.at(func() { msg, err = m.store.Deliver(o) })
	return msg, err
}
func (m *machine) TalkDirectory(d talk.Directory) error { return m.store.SetDirectory(d) }

func (m *machine) TalkInvitations(relay string, set []talk.Invitation) (out []talk.Decision, err error) {
	if m.inviteErr != nil {
		return nil, m.inviteErr
	}
	m.at(func() { out, _, err = talk.SyncInvitations(relay, set, m.allows) })
	return out, err
}

// at runs f with the configuration of m.
func (m *machine) at(f func()) {
	old := os.Getenv("XDG_CONFIG_HOME")
	os.Setenv("XDG_CONFIG_HOME", m.config)
	defer os.Setenv("XDG_CONFIG_HOME", old)
	f()
}

type world struct {
	laptop, boxb, boxc *machine
	relay              *Relay
	teams              *talk.Teams
	paused             bool
}

func newWorld(t *testing.T) *world {
	t.Helper()
	mk := func(ids ...string) *machine {
		s, err := talk.Open(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		return &machine{store: s, sessions: ids}
	}
	w := &world{laptop: mk("1.api"), boxb: mk("7.web"), boxc: mk("9.db")}
	orig := talk.ListSessions
	t.Cleanup(func() { talk.ListSessions = orig })
	talk.ListSessions = func() ([]screen.Session, error) {
		var all []screen.Session
		for _, m := range []*machine{w.laptop, w.boxb, w.boxc} {
			for _, id := range m.sessions {
				all = append(all, screen.Session{ID: id, Name: strings.SplitN(id, ".", 2)[1]})
			}
		}
		return all, nil
	}
	w.teams = &talk.Teams{Teams: []talk.Team{
		{Name: "x", Members: []string{"api", "boxb:web"}, Allow: "talk"},
		{Name: "y", Members: []string{"boxb:web", "boxc:db"}, Allow: "see"},
	}}
	w.relay = &Relay{
		Hosts:  []Host{{"laptop", w.laptop}, {"boxb", w.boxb}, {"boxc", w.boxc}},
		Teams:  func() (*talk.Teams, error) { t := *w.teams; return &t, nil },
		Paused: func() bool { return w.paused },
	}
	return w
}

func (w *world) cycle(t *testing.T) Stats {
	t.Helper()
	st, err := w.relay.Cycle()
	if err != nil {
		t.Fatal(err)
	}
	return st
}

func TestDirectories(t *testing.T) {
	w := newWorld(t)
	w.cycle(t)
	d, ok := w.boxb.store.Directory()
	if !ok || d.Self != "boxb" || d.Relay != "laptop" {
		t.Fatalf("boxb directory %+v", d)
	}
	var got []string
	for _, a := range d.Agents {
		got = append(got, a.Addr()+"="+a.Access["7.web"])
	}
	if strings.Join(got, ",") != "laptop:1.api=talk,boxc:9.db=see" {
		t.Errorf("boxb sees %v", got)
	}
	if d, _ := w.laptop.store.Directory(); len(d.Agents) != 1 || d.Agents[0].Addr() != "boxb:7.web" || d.Self != "laptop" {
		t.Errorf("laptop directory %+v", d)
	}
}

func TestMessageAcrossHosts(t *testing.T) {
	w := newWorld(t)
	w.cycle(t)
	empty := &talk.Teams{}
	if _, err := w.boxb.store.Send(empty, "7.web", "laptop:api", "the page is ready", talk.SendOptions{}); err != nil {
		t.Fatal(err)
	}
	if st := w.cycle(t); st.Delivered != 1 {
		t.Fatalf("stats %+v", st)
	}
	msgs, _ := w.laptop.store.Messages("1.api", false, true)
	if len(msgs) != 1 || msgs[0].From.Host != "boxb" || msgs[0].Text != "the page is ready" || !msgs[0].Wake {
		t.Fatalf("laptop got %+v", msgs)
	}
	if out, _ := w.boxb.store.Outbox(); len(out) != 0 {
		t.Errorf("the outbox was not emptied: %d", len(out))
	}
	// The answer goes the other way, as a reply in the same conversation.
	reply, err := w.laptop.store.Send(empty, "1.api", "boxb:web", "thanks", talk.SendOptions{ReplyTo: msgs[0].ID})
	if err != nil || reply.Hop != 1 {
		t.Fatalf("reply %+v, %v", reply, err)
	}
	w.cycle(t)
	got, _ := w.boxb.store.Messages("7.web", false, true)
	if len(got) != 1 || got[0].From.Addr() != "laptop:1.api" || got[0].Thread != msgs[0].Thread {
		t.Errorf("boxb got %+v", got)
	}
}

func TestTheRelayDecides(t *testing.T) {
	w := newWorld(t)
	w.cycle(t)
	// A message that claims another host, and one the teams do not allow, put straight into the
	// outbox as an old directory or a cheating sender might.
	put := func(m *machine, msg talk.Message) {
		m.store.SetDirectory(talk.Directory{Self: "x", Updated: time.Now(), Agents: []talk.RemoteAgent{
			{Host: msg.To.Host, Session: msg.To.Session, Name: "n", Access: map[string]string{msg.From.Session: "talk"}}}})
		if _, err := m.store.Send(&talk.Teams{}, msg.From.Session, msg.To.Host+":"+msg.To.Session, msg.Text, talk.SendOptions{}); err != nil {
			t.Fatal(err)
		}
	}
	put(w.boxc, talk.Message{From: talk.Party{Session: "9.db"}, To: talk.Party{Host: "boxb", Session: "7.web"}, Text: "see only"})
	st := w.cycle(t)
	if st.Bounced != 1 || st.Delivered != 0 {
		t.Fatalf("stats %+v", st)
	}
	if n, _, _ := w.boxb.store.Unread("7.web"); n != 0 {
		t.Error("a message the teams do not allow was delivered")
	}
	notes, _ := w.boxc.store.Messages("9.db", false, true)
	if len(notes) != 1 || !strings.Contains(notes[0].Text, "no team lets these sessions talk") {
		t.Errorf("the sender was not told: %+v", notes)
	}
}

// A shell outside any session on another host may belong to someone else. It reaches only the
// sessions that a session of its host may talk to, and wakes only where one of them would, while
// a shell on the relay's own machine may still write to anyone.
func TestShellMessagesAreCheckedAgainstTheTeams(t *testing.T) {
	w := newWorld(t)
	w.laptop.sessions = append(w.laptop.sessions, "2.secret")
	w.teams.Teams = append(w.teams.Teams, talk.Team{Name: "private", Members: []string{"api", "secret"}, Allow: "talk"})
	w.cycle(t)
	// shell puts a message from a shell into the outbox of m, as a host whose owner wrote its
	// directory by hand might.
	shell := func(m *machine, host, session string) {
		t.Helper()
		m.store.SetDirectory(talk.Directory{Self: "x", Updated: time.Now(), Agents: []talk.RemoteAgent{
			{Host: host, Session: session, Name: "n", Access: map[string]string{}}}})
		if _, err := m.store.Send(&talk.Teams{}, "", host+":"+session, "do this", talk.SendOptions{}); err != nil {
			t.Fatal(err)
		}
	}
	unread := func(m *machine, session string) []talk.Message {
		t.Helper()
		msgs, _ := m.store.Messages(session, false, true)
		return msgs
	}

	shell(w.boxb, "laptop", "2.secret") // boxb:web shares no team with secret
	shell(w.boxc, "laptop", "1.api")    // boxc:db may not talk to api
	if st := w.cycle(t); st.Bounced != 2 || st.Delivered != 0 {
		t.Fatalf("stats %+v", st)
	}
	if msgs := unread(w.laptop, "2.secret"); len(msgs) != 0 {
		t.Errorf("a shell of another host reached a session outside its teams: %+v", msgs)
	}
	if msgs := unread(w.laptop, "1.api"); len(msgs) != 0 {
		t.Errorf("a shell of a host that may only see reached a session: %+v", msgs)
	}

	shell(w.boxb, "laptop", "1.api") // boxb:web may talk to api, and team x wakes it
	if st := w.cycle(t); st.Delivered != 1 {
		t.Fatalf("stats %+v", st)
	}
	if msgs := unread(w.laptop, "1.api"); len(msgs) != 1 || !msgs[0].Wake || msgs[0].From.Host != "boxb" {
		t.Errorf("a shell message the teams allow: %+v", msgs)
	}

	// Without waking in the team that allows it, the private team of the receiver must not wake it.
	w.teams.Teams[0].Wake = new(bool)
	shell(w.boxb, "laptop", "1.api")
	w.cycle(t)
	if msgs := unread(w.laptop, "1.api"); len(msgs) != 1 || msgs[0].Wake {
		t.Errorf("a shell message woke through a team its host is not in: %+v", msgs)
	}

	shell(w.laptop, "boxc", "9.db") // the relay's own machine: no team needed
	if st := w.cycle(t); st.Delivered != 1 {
		t.Fatalf("stats %+v", st)
	}
	if msgs := unread(w.boxc, "9.db"); len(msgs) != 1 {
		t.Errorf("a shell of the relay's machine was refused: %+v", msgs)
	}
}

func TestSenderHostIsStampedByTheRelay(t *testing.T) {
	w := newWorld(t)
	w.cycle(t)
	w.boxb.store.Send(&talk.Teams{}, "7.web", "laptop:api", "hi", talk.SendOptions{})
	// Rewrite the outbox entry to claim another host.
	out, _ := w.boxb.store.Outbox()
	out[0].Message.From.Host = "boxc"
	w.relay.Hosts[1].Endpoint = outboxOverride{w.boxb, out}
	w.cycle(t)
	msgs, _ := w.laptop.store.Messages("1.api", false, true)
	if len(msgs) != 1 || msgs[0].From.Host != "boxb" {
		t.Errorf("the claimed host was kept: %+v", msgs)
	}
}

// outboxOverride hands out a given outbox.
type outboxOverride struct {
	*machine
	out []talk.Outgoing
}

func (o outboxOverride) TalkOutboxPage(string, int64) ([]talk.Outgoing, bool, error) {
	return o.out, false, nil
}

func TestOfflineHostsAndRetries(t *testing.T) {
	w := newWorld(t)
	w.cycle(t)
	w.laptop.store.Send(&talk.Teams{}, "1.api", "boxb:web", "are you there?", talk.SendOptions{})
	w.boxb.offline = true
	if st := w.cycle(t); st.Waiting != 1 || len(st.Offline) != 1 {
		t.Fatalf("stats %+v", st)
	}
	if out, _ := w.laptop.store.Outbox(); len(out) != 1 {
		t.Fatal("the message left the outbox while its host was offline")
	}
	// The acknowledgement gets lost once: the message is delivered again, and dropped there.
	w.boxb.offline = false
	w.laptop.ackFails = 1
	w.cycle(t)
	w.cycle(t)
	if n, _, _ := w.boxb.store.Unread("7.web"); n != 1 {
		t.Errorf("%d unread after a lost acknowledgement, want 1", n)
	}
	if out, _ := w.laptop.store.Outbox(); len(out) != 0 {
		t.Error("the outbox was not emptied in the end")
	}
	// A host that stays away for too long: the message comes back.
	w.laptop.store.Send(&talk.Teams{}, "1.api", "boxb:web", "still there?", talk.SendOptions{})
	w.boxb.offline = true
	w.relay.Now = func() time.Time { return time.Now().Add(GiveUpAfter + time.Hour) }
	if st := w.cycle(t); st.Bounced != 1 {
		t.Errorf("stats %+v", st)
	}
	notes, _ := w.laptop.store.Messages("1.api", false, true)
	if len(notes) != 1 || !strings.Contains(notes[0].Text, "could not be reached") {
		t.Errorf("notes %+v", notes)
	}
}

func TestPausedRelayForwardsNothing(t *testing.T) {
	w := newWorld(t)
	w.cycle(t)
	w.laptop.store.Send(&talk.Teams{}, "1.api", "boxb:web", "hi", talk.SendOptions{})
	w.paused = true
	if st := w.cycle(t); st.Delivered != 0 {
		t.Errorf("forwarded while paused: %+v", st)
	}
	w.paused = false
	if st := w.cycle(t); st.Delivered != 1 {
		t.Errorf("after resuming: %+v", st)
	}
}

func TestEndedSessionBounces(t *testing.T) {
	w := newWorld(t)
	w.cycle(t)
	w.laptop.store.Send(&talk.Teams{}, "1.api", "boxb:web", "hi", talk.SendOptions{})
	w.boxb.sessions = nil
	if st := w.cycle(t); st.Bounced != 1 {
		t.Errorf("stats %+v", st)
	}
}

// fakeLocal is this machine for New.
type fakeLocal struct{}

func (fakeLocal) List() (sessions.Listing, error) { return sessions.Listing{}, nil }

func TestNew(t *testing.T) {
	store, err := talk.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	other := &machine{store: store}
	r := New("laptop", Local{Machine: fakeLocal{}, Store: store}, []NamedHost{
		{Name: "boxb", Host: other},
		{Name: "laptop", Host: other},   // this machine again under its own name
		{Name: "old", Host: struct{}{}}, // a host without the operations of a relay
	}, func() (*talk.Teams, error) { return &talk.Teams{}, nil })
	if len(r.Hosts) != 2 || r.Hosts[0].Name != "laptop" || r.Hosts[1].Name != "boxb" {
		t.Fatalf("hosts %+v", r.Hosts)
	}
	if _, err := r.Cycle(); err != nil {
		t.Fatal(err)
	}
	if d, ok := store.Directory(); !ok || d.Relay != "laptop" {
		t.Errorf("directory %+v", d)
	}
	if Name("box") != "box" || Name("") == "" || strings.Contains(Name(""), ".") {
		t.Errorf("names %q %q", Name("box"), Name(""))
	}
}

func TestTheTeamsOfTheRelayDecideAboutWaking(t *testing.T) {
	w := newWorld(t)
	w.teams.Teams[0].Wake = new(bool) // team x: talk, but without waking
	w.cycle(t)
	// A sender that claims it may wake the receiver.
	w.boxb.store.Send(&talk.Teams{}, "7.web", "laptop:api", "no hurry", talk.SendOptions{})
	out, _ := w.boxb.store.Outbox()
	out[0].Message.Wake = true
	w.relay.Hosts[1].Endpoint = outboxOverride{w.boxb, out}
	w.cycle(t)
	msgs, _ := w.laptop.store.Messages("1.api", false, true)
	if len(msgs) != 1 || msgs[0].Wake {
		t.Fatalf("a team without waking woke: %+v", msgs)
	}
	// A note about a message that could not be delivered wakes its sender.
	w.relay.Hosts[1].Endpoint = w.boxb
	w.laptop.store.Send(&talk.Teams{}, "1.api", "boxb:web", "hi", talk.SendOptions{})
	w.boxb.sessions = nil
	w.cycle(t)
	notes, _ := w.laptop.store.Messages("1.api", false, true)
	if len(notes) != 1 || !notes[0].Wake {
		t.Errorf("note %+v", notes)
	}
}

// oldMachine is a host whose switchboard knows nothing of talking across hosts.
type oldMachine struct{ *machine }

func (oldMachine) TalkOutboxPage(string, int64) ([]talk.Outgoing, bool, error) {
	return nil, false, fmt.Errorf("unknown operation %q", "talk_outbox")
}
func (oldMachine) TalkAck([]string) error { return fmt.Errorf("unknown operation %q", "talk_ack") }
func (oldMachine) TalkDeliver(talk.Outgoing) (talk.Message, error) {
	return talk.Message{}, fmt.Errorf("unknown operation %q", "talk_deliver")
}
func (oldMachine) TalkDirectory(talk.Directory) error {
	return fmt.Errorf("unknown operation %q", "talk_directory")
}

// oldRemote is the same host as host.Remote reports it: the remote end answers "unknown
// operation", and Remote turns that into its own error.
type oldRemote struct{ *machine }

// host.Remote wraps talk.ErrTooOld; TestRemoteWithoutTheOperation in internal/host checks that it does.
var errRemoteTooOld = fmt.Errorf("boxb: %w", talk.ErrTooOld)

func (oldRemote) TalkOutboxPage(string, int64) ([]talk.Outgoing, bool, error) {
	return nil, false, errRemoteTooOld
}
func (oldRemote) TalkAck([]string) error { return errRemoteTooOld }
func (oldRemote) TalkDeliver(talk.Outgoing) (talk.Message, error) {
	return talk.Message{}, errRemoteTooOld
}
func (oldRemote) TalkDirectory(talk.Directory) error { return errRemoteTooOld }

func TestHostTooOldToTalk(t *testing.T) {
	for name, old := range map[string]func(*machine) Endpoint{
		"server error":  func(m *machine) Endpoint { return oldMachine{m} },
		"remote client": func(m *machine) Endpoint { return oldRemote{m} },
	} {
		t.Run(name, func(t *testing.T) { testHostTooOldToTalk(t, old) })
	}
}

func testHostTooOldToTalk(t *testing.T, old func(*machine) Endpoint) {
	w := newWorld(t)
	w.cycle(t)
	var logged []string
	w.relay.Log = func(format string, args ...any) { logged = append(logged, fmt.Sprintf(format, args...)) }
	w.relay.Hosts[1].Endpoint = old(w.boxb)
	w.laptop.store.Send(&talk.Teams{}, "1.api", "boxb:web", "hi", talk.SendOptions{})
	if st := w.cycle(t); st.Bounced != 1 {
		t.Fatalf("stats %+v", st)
	}
	notes, _ := w.laptop.store.Messages("1.api", false, true)
	if len(notes) != 1 || !strings.Contains(notes[0].Text, "cannot talk across hosts yet") {
		t.Errorf("notes %+v", notes)
	}
	w.cycle(t)
	w.cycle(t)
	n := 0
	for _, l := range logged {
		if strings.Contains(l, "update it there") {
			n++
		}
	}
	if n != 1 {
		t.Errorf("said %d times that boxb is too old, want once: %q", n, logged)
	}
	if d, _ := w.laptop.store.Directory(); len(d.Agents) != 0 {
		t.Errorf("agents of a host that cannot be reached by messages are offered: %+v", d.Agents)
	}
	// Updated: after a while, the relay asks again, and messages flow.
	w.relay.Hosts[1].Endpoint = w.boxb
	w.relay.Now = func() time.Time { return time.Now().Add(RecheckOld + time.Minute) }
	w.cycle(t)
	w.laptop.store.Send(&talk.Teams{}, "1.api", "boxb:web", "now?", talk.SendOptions{})
	if st := w.cycle(t); st.Delivered != 1 {
		t.Errorf("after the update: %+v", st)
	}
}

// flaky is a host whose deliveries fail with err, n times (forever for n < 0).
type flaky struct {
	*machine
	err error
	n   int
}

func (f *flaky) TalkDeliver(o talk.Outgoing) (talk.Message, error) {
	if f.n != 0 {
		f.n--
		return talk.Message{}, f.err
	}
	return f.machine.TalkDeliver(o)
}

func TestLastingDeliveryErrorGivesUp(t *testing.T) {
	w := newWorld(t)
	w.cycle(t)
	w.laptop.store.Send(&talk.Teams{}, "1.api", "boxb:web", "hi", talk.SendOptions{})
	w.relay.Hosts[1].Endpoint = &flaky{machine: w.boxb, err: errors.New("no space left on device"), n: -1}
	if st := w.cycle(t); st.Waiting != 1 {
		t.Fatalf("stats %+v", st)
	}
	// The host is online but never takes the message: in the end it comes back, as for a host
	// that cannot be reached.
	w.relay.Now = func() time.Time { return time.Now().Add(GiveUpAfter + time.Hour) }
	if st := w.cycle(t); st.Bounced != 1 {
		t.Fatalf("stats %+v", st)
	}
	notes, _ := w.laptop.store.Messages("1.api", false, true)
	if len(notes) != 1 || !strings.Contains(notes[0].Text, "no space left on device") {
		t.Errorf("notes %+v", notes)
	}
	if out, _ := w.laptop.store.Outbox(); len(out) != 0 {
		t.Error("the message stayed in the outbox")
	}
}

func TestBounceNoteComesOnce(t *testing.T) {
	w := newWorld(t)
	w.cycle(t)
	w.laptop.store.Send(&talk.Teams{}, "1.api", "boxb:web", "hi", talk.SendOptions{})
	w.boxb.sessions = []string{"8.other"}
	// The acknowledgement gets lost: the next cycle bounces the message again.
	w.laptop.ackFails = 1
	w.cycle(t)
	w.cycle(t)
	notes, _ := w.laptop.store.Messages("1.api", false, true)
	if len(notes) != 1 {
		t.Errorf("%d notes about one message, want 1: %+v", len(notes), notes)
	}
}

func TestBounceWaitsForItsNote(t *testing.T) {
	w := newWorld(t)
	w.cycle(t)
	w.laptop.store.Send(&talk.Teams{}, "1.api", "boxb:web", "hi", talk.SendOptions{})
	w.boxb.sessions = []string{"8.other"}
	// The note cannot be delivered this time: the message stays, so that the sender learns of it.
	w.relay.Hosts[0].Endpoint = &flaky{machine: w.laptop, err: errors.New("connection lost"), n: 1}
	if st := w.cycle(t); st.Bounced != 0 || st.Waiting != 1 {
		t.Fatalf("stats %+v", st)
	}
	if out, _ := w.laptop.store.Outbox(); len(out) != 1 {
		t.Fatal("the message left the outbox although its sender was not told")
	}
	if st := w.cycle(t); st.Bounced != 1 {
		t.Fatalf("stats %+v", st)
	}
	notes, _ := w.laptop.store.Messages("1.api", false, true)
	if len(notes) != 1 {
		t.Errorf("notes %+v", notes)
	}
}

// Large messages for a host that is offline come first in the outbox: they must not keep a small
// one for a host that is online from being delivered in the same cycle.
func TestPagesDoNotStarveLaterMessages(t *testing.T) {
	w := newWorld(t)
	w.teams.Teams = append(w.teams.Teams, talk.Team{Name: "z", Members: []string{"api", "boxc:db"}, Allow: "talk"})
	w.cycle(t)
	orig := PageBytes
	t.Cleanup(func() { PageBytes = orig })
	PageBytes = 400 << 10
	big := filepath.Join(t.TempDir(), "big.bin")
	os.WriteFile(big, make([]byte, 300<<10), 0o600)
	for range 3 {
		if _, err := w.laptop.store.Send(&talk.Teams{}, "1.api", "boxb:web", "big", talk.SendOptions{Files: []string{big}}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := w.laptop.store.Send(&talk.Teams{}, "1.api", "boxc:db", "small", talk.SendOptions{}); err != nil {
		t.Fatal(err)
	}
	w.boxb.offline = true
	if st := w.cycle(t); st.Delivered != 1 || st.Waiting != 3 {
		t.Errorf("stats %+v, want the small one delivered and three waiting", st)
	}
	if n, _, _ := w.boxc.store.Unread("9.db"); n != 1 {
		t.Errorf("%d unread on boxc, want 1", n)
	}
	// Back online: all three arrive, page by page, in one cycle.
	w.boxb.offline = false
	if st := w.cycle(t); st.Delivered != 3 {
		t.Errorf("stats %+v after boxb came back", st)
	}
}

func TestRefusedMessageComesBackAtOnce(t *testing.T) {
	w := newWorld(t)
	w.cycle(t)
	w.laptop.store.Send(&talk.Teams{}, "1.api", "boxb:web", "hi", talk.SendOptions{})
	w.relay.Hosts[1].Endpoint = &flaky{machine: w.boxb, err: fmt.Errorf("%w: too many files", talk.ErrRefused), n: -1}
	if st := w.cycle(t); st.Bounced != 1 {
		t.Fatalf("stats %+v", st)
	}
	notes, _ := w.laptop.store.Messages("1.api", false, true)
	if len(notes) != 1 || !strings.Contains(notes[0].Text, "too many files") {
		t.Errorf("notes %+v", notes)
	}
}

// A note that the sender's host refuses for good must not keep the message in the outbox.
func TestRefusedNoteDoesNotWedgeTheOutbox(t *testing.T) {
	w := newWorld(t)
	w.cycle(t)
	w.laptop.store.Send(&talk.Teams{}, "1.api", "boxb:web", "hi", talk.SendOptions{})
	w.boxb.sessions = []string{"8.other"}
	w.relay.Hosts[0].Endpoint = &flaky{machine: w.laptop, err: fmt.Errorf("%w: no", talk.ErrRefused), n: -1}
	if st := w.cycle(t); st.Bounced != 1 {
		t.Fatalf("stats %+v", st)
	}
	if out, _ := w.laptop.store.Outbox(); len(out) != 0 {
		t.Error("the message stayed in the outbox")
	}
}

// conflicting is a host that another relay serves too.
type conflicting struct{ *machine }

func (conflicting) TalkDirectory(talk.Directory) error {
	return fmt.Errorf("%w: desktop sent its directory 2s ago", talk.ErrRelayConflict)
}

func TestSecondRelayIsLoggedOnce(t *testing.T) {
	w := newWorld(t)
	var logged []string
	w.relay.Log = func(format string, args ...any) { logged = append(logged, fmt.Sprintf(format, args...)) }
	w.relay.Hosts[1].Endpoint = conflicting{w.boxb}
	for range 3 {
		w.cycle(t)
	}
	n := 0
	for _, l := range logged {
		if strings.Contains(l, "desktop") {
			n++
		}
	}
	if n != 1 {
		t.Errorf("logged %d times, want once: %q", n, logged)
	}
	// Messages still flow.
	w.laptop.store.Send(&talk.Teams{}, "1.api", "boxb:web", "hi", talk.SendOptions{})
	if st := w.cycle(t); st.Delivered != 1 {
		t.Errorf("stats %+v", st)
	}
}
