package talk

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/jagottsicher/switchboard/internal/screen"
)

func directory(self string, agents ...RemoteAgent) Directory {
	return Directory{Self: self, Relay: "laptop", Updated: time.Now(), Agents: agents}
}

func TestTeamsWithHosts(t *testing.T) {
	teams := &Teams{Self: "laptop", Teams: []Team{
		{Name: "x", Members: []string{"api", "boxb:web-*", "laptop:ops"}, Allow: "talk"},
	}}
	if err := teams.Validate(); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		from, to string
		want     Access
	}{
		{"1.api", "boxb:7.web-shop", Talk},
		{"boxb:7.web-shop", "1.api", Talk},
		{"3.ops", "1.api", Talk},           // laptop:ops is this machine
		{"boxc:7.web-shop", "1.api", None}, // another host
		{"boxb:8.api", "1.api", None},      // api without a host is this machine only
	}
	for _, tt := range tests {
		if got := teams.Access(tt.from, tt.to); got != tt.want {
			t.Errorf("Access(%s, %s) = %v, want %v", tt.from, tt.to, got, tt.want)
		}
	}
	if err := (&Teams{Teams: []Team{{Name: "y", Allow: "see", Members: []string{":web"}}}}).Validate(); err == nil {
		t.Error("a member with an empty host was accepted")
	}
}

func TestSendToAnotherHostGoesToTheOutbox(t *testing.T) {
	s, teams := world(t)
	if _, err := s.Send(teams, "1.api", "boxb:web", "hi", SendOptions{}); !errors.Is(err, ErrNoRelay) {
		t.Errorf("without a directory: %v", err)
	}
	s.SetDirectory(directory("laptop",
		RemoteAgent{Host: "boxb", Session: "7.web", Name: "web", Status: "idle", Access: map[string]string{"1.api": "talk", "3.db": "see"}}))
	if _, err := s.Send(teams, "3.db", "boxb:web", "hi", SendOptions{}); !errors.Is(err, ErrNotAllow) {
		t.Errorf("with see only: %v", err)
	}
	if _, err := s.Send(teams, "4.other", "boxb:web", "hi", SendOptions{}); err == nil {
		t.Error("a session outside the teams wrote to another host")
	}
	f := filepath.Join(t.TempDir(), "spec.yaml")
	os.WriteFile(f, []byte("openapi: 3.1.0"), 0o644)
	m, err := s.Send(teams, "1.api", "boxb:web", "the API is ready", SendOptions{Files: []string{f}})
	if err != nil || m.To.Addr() != "boxb:7.web" {
		t.Fatalf("Send = %+v, %v", m, err)
	}
	out, err := s.Outbox()
	if err != nil || len(out) != 1 || out[0].Message.ID != m.ID || len(out[0].Files) != 1 ||
		string(out[0].Files[0].Data) != "openapi: 3.1.0" {
		t.Fatalf("Outbox = %+v, %v", out, err)
	}
	s.AckOutbox([]string{m.ID})
	if out, _ := s.Outbox(); len(out) != 0 {
		t.Errorf("after the ack: %+v", out)
	}
	// The own name counts as this machine.
	if m, err := s.Send(teams, "1.api", "laptop:web", "local after all", SendOptions{}); err != nil || m.To.Session != "2.web" {
		t.Errorf("to the own host name: %+v, %v", m, err)
	}
	// A stale directory counts as none.
	d, _ := s.Directory()
	d.Updated = time.Now().Add(-time.Hour)
	s.SetDirectory(d)
	if _, err := s.Send(teams, "1.api", "boxb:web", "hi", SendOptions{}); !errors.Is(err, ErrNoRelay) {
		t.Errorf("with a stale directory: %v", err)
	}
}

func TestDeliverDedupesAndWakesDespiteOtherClocks(t *testing.T) {
	s, _ := world(t)
	// The other host's clock is a day behind: its IDs sort before any of this machine.
	early := "0000000000000000001-abcdef"
	o := Outgoing{Message: Message{ID: early, Time: time.Now().Add(-24 * time.Hour), Text: "from far away",
		From: Party{Host: "boxb", Session: "7.web", Name: "web"}, To: Party{Session: "2.web", Name: "web"}, Thread: early, Hop: 3},
		Files: []File{{Name: "../../evil.txt", Data: []byte("x")}}}
	ok0, _, _ := s.ClaimWake("2.web")
	m, err := s.Deliver(o)
	if err != nil || m.OrigID != early || m.ID == early || m.Hop != 3 || len(m.Files) != 1 ||
		!strings.HasPrefix(m.Files[0], s.boxDir("2.web")) || filepath.Base(m.Files[0]) != "evil.txt" {
		t.Fatalf("Deliver = %+v, %v", m, err)
	}
	if ok, nudge, _ := s.ClaimWake("2.web"); ok0 || !ok || !strings.Contains(nudge, "web") {
		t.Errorf("no wake for a message from a host with an early clock: %v %q", ok, nudge)
	}
	if _, err := s.Deliver(o); err != nil {
		t.Fatal(err)
	}
	if n, _, _ := s.Unread("2.web"); n != 1 {
		t.Errorf("delivered twice: %d unread", n)
	}
	msgs, _ := s.Messages("2.web", false, true)
	if len(msgs) != 1 || !strings.Contains(msgs[0].From.Describe(), "on host boxb") {
		t.Errorf("messages %+v", msgs)
	}
	o.Message.To.Session = "9.gone"
	if _, err := s.Deliver(o); err == nil {
		t.Error("delivered to a session that ended")
	}
}

func TestRepliesAcrossHostsCountHops(t *testing.T) {
	s, teams := world(t)
	oHops := MaxHops
	MaxHops = 2
	t.Cleanup(func() { MaxHops = oHops })
	s.SetDirectory(directory("laptop", RemoteAgent{Host: "boxb", Session: "7.web", Name: "web", Access: map[string]string{"1.api": "talk"}}))
	in, _ := s.Deliver(Outgoing{Message: Message{ID: "x1", From: Party{Host: "boxb", Session: "7.web", Name: "web"},
		To: Party{Session: "1.api"}, Text: "ping", Thread: "t1", Hop: 2}})
	if _, err := s.Send(teams, "1.api", "boxb:web", "pong", SendOptions{ReplyTo: in.ID}); !errors.Is(err, ErrTooDeep) {
		t.Errorf("the hop limit did not hold across hosts: %v", err)
	}
	in2, _ := s.Deliver(Outgoing{Message: Message{ID: "x2", From: Party{Host: "boxb", Session: "7.web", Name: "web"},
		To: Party{Session: "1.api"}, Text: "ping", Thread: "t2", Hop: 0}})
	m, err := s.Send(teams, "1.api", "boxb:web", "pong", SendOptions{ReplyTo: in2.ID})
	if err != nil || m.Thread != "t2" || m.Hop != 1 || m.ReplyTo != "x2" {
		t.Errorf("reply %+v, %v", m, err)
	}
}

func TestBounce(t *testing.T) {
	s, _ := world(t)
	s.Bounce("1.api", Message{ID: "m1", To: Party{Host: "boxb", Session: "7.web"}}, "session 7.web has ended")
	msgs, _ := s.Messages("1.api", false, true)
	if len(msgs) != 1 || !strings.Contains(msgs[0].Text, "could not be delivered: session 7.web has ended") ||
		msgs[0].From.Describe() != "switchboard itself" {
		t.Errorf("bounce %+v", msgs)
	}
}

func TestPruneKeepsTheOutbox(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	s.SetDirectory(Directory{Self: "laptop", Relay: "laptop", Updated: time.Now(), Agents: []RemoteAgent{
		{Host: "boxb", Session: "7.web", Name: "web", Access: map[string]string{"1.api": "talk"}}}})
	if _, err := s.Send(&Teams{}, "1.api", "boxb:web", "hi", SendOptions{}); err != nil {
		t.Fatal(err)
	}
	s.Prune(map[string]bool{"1.api": true}, time.Now().Add(time.Hour))
	if out, _ := s.Outbox(); len(out) != 1 {
		t.Errorf("pruning took the outbox: %d messages left", len(out))
	}
}

func TestWakingForMessagesFromOtherHosts(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	orig := ListSessions
	t.Cleanup(func() { ListSessions = orig })
	ListSessions = func() ([]screen.Session, error) { return []screen.Session{{ID: "1.api", Name: "api"}}, nil }
	// The teams of this machine would wake api for a local session named web; a session of that
	// name on another host is someone else, and only the relay's decision counts.
	local := &Teams{Teams: []Team{{Name: "x", Members: []string{"api", "web"}, Allow: "talk"}}}
	msg := Message{ID: "m1", Time: time.Now(), From: Party{Host: "boxb", Session: "7.web", Name: "web"},
		To: Party{Session: "1.api"}, Text: "hi", Thread: "m1"}
	if _, err := s.Deliver(Outgoing{Message: msg}); err != nil {
		t.Fatal(err)
	}
	if s.wakeWanted("1.api", local) {
		t.Error("woken by the teams of this machine for a sender of another host")
	}
	msg.ID, msg.Wake = "m2", true
	s.Deliver(Outgoing{Message: msg})
	if !s.wakeWanted("1.api", &Teams{}) {
		t.Error("not woken although the relay allowed it")
	}
	// The waiter looks often when the relay lets an agent of another host talk to the session.
	if s.wakesRemote("1.api") {
		t.Error("talking without a directory")
	}
	s.SetDirectory(Directory{Self: "laptop", Updated: time.Now(), Agents: []RemoteAgent{
		{Host: "boxb", Session: "7.web", Access: map[string]string{"1.api": "talk"}}}})
	if !s.wakesRemote("1.api") {
		t.Error("the directory lets boxb:web talk to api, but the waiter would look rarely")
	}
	s.SetDirectory(Directory{Self: "laptop", Updated: time.Now().Add(-time.Hour), Agents: []RemoteAgent{
		{Host: "boxb", Session: "7.web", Access: map[string]string{"1.api": "talk"}}}})
	if !s.wakesRemote("1.api") {
		t.Error("a stale directory makes the waiter look rarely, so it misses the relay coming back")
	}
}

func TestOutboxPages(t *testing.T) {
	s, teams := world(t)
	s.SetDirectory(directory("laptop",
		RemoteAgent{Host: "boxb", Session: "7.web", Name: "web", Status: "idle", Access: map[string]string{"1.api": "talk"}}))
	big := filepath.Join(t.TempDir(), "big.bin")
	os.WriteFile(big, make([]byte, 300<<10), 0o644)
	var ids []string
	for i, files := range [][]string{{big}, {big}, nil, nil} {
		m, err := s.Send(teams, "1.api", "boxb:web", fmt.Sprintf("message %d", i), SendOptions{Files: files})
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, m.ID)
	}
	// A budget for one big message: the first page has only it, and says there is more.
	page, more, err := s.OutboxPage("", 500<<10)
	if err != nil || !more || len(page) != 1 || page[0].Message.ID != ids[0] || len(page[0].Files) != 1 {
		t.Fatalf("first page: %d messages, more %v, %v", len(page), more, err)
	}
	// After the cursor: the second big one, which always fits as the first of a page, and the
	// small ones do not fit with it.
	page, more, _ = s.OutboxPage(ids[0], 300<<10)
	if !more || len(page) != 1 || page[0].Message.ID != ids[1] {
		t.Fatalf("second page: %+v, more %v", page, more)
	}
	page, more, _ = s.OutboxPage(ids[1], 500<<10)
	if more || len(page) != 2 || page[0].Message.ID != ids[2] || page[1].Message.ID != ids[3] {
		t.Fatalf("last page: %d messages, more %v", len(page), more)
	}
	// Without a budget, everything, as Outbox.
	if page, more, _ := s.OutboxPage("", 0); more || len(page) != 4 {
		t.Errorf("no budget: %d messages, more %v", len(page), more)
	}
}

// A message from another host is checked against the same limits as one sent here, before
// anything is written: the sending host may belong to someone else.
func TestDeliverRefusesWhatSendWouldRefuse(t *testing.T) {
	s, _ := world(t)
	base := Message{ID: "x1", Text: "hi", From: Party{Host: "boxb", Session: "7.web"}, To: Party{Session: "2.web"}}
	many := make([]File, MaxFiles+1)
	for i := range many {
		many[i] = File{Name: fmt.Sprint("f", i), Data: []byte("x")}
	}
	tests := map[string]Outgoing{
		"too many files": {Message: base, Files: many},
		"too much data":  {Message: base, Files: []File{{Name: "a", Data: make([]byte, MaxRemoteFiles/2+1)}, {Name: "b", Data: make([]byte, MaxRemoteFiles/2+1)}}},
		"too long text":  {Message: func() Message { m := base; m.Text = strings.Repeat("x", MaxText+1); return m }()},
		"invalid text":   {Message: func() Message { m := base; m.Text = "bad \xff"; return m }()},
		"too many hops":  {Message: func() Message { m := base; m.Hop = MaxHops + 1; return m }()},
	}
	for name, o := range tests {
		if _, err := s.Deliver(o); !errors.Is(err, ErrRefused) {
			t.Errorf("%s: %v, want ErrRefused", name, err)
		}
	}
	if n, _, _ := s.Unread("2.web"); n != 0 {
		t.Errorf("%d messages stored after refusals", n)
	}
	if _, err := os.Stat(filepath.Join(s.boxDir("2.web"), "files")); err == nil {
		t.Error("files were written for a refused message")
	}
	// Within the limits it is delivered.
	if _, err := s.Deliver(Outgoing{Message: base, Files: []File{{Name: "a", Data: []byte("x")}}}); err != nil {
		t.Errorf("a message within the limits: %v", err)
	}
}

func TestBounceNoteIsAlwaysDeliverable(t *testing.T) {
	m := Message{ID: "m1", From: Party{Session: "1.api"}, To: Party{Host: "boxb", Session: "7.web"}}
	note := BounceNote(m, "bad \xff "+strings.Repeat("reason ", 1000))
	if !utf8.ValidString(note.Message.Text) || len(note.Message.Text) > 1000 {
		t.Errorf("note text: valid %v, %d bytes", utf8.ValidString(note.Message.Text), len(note.Message.Text))
	}
}

func TestSecondRelayIsReported(t *testing.T) {
	s, _ := world(t)
	if err := s.SetDirectory(directory("box")); err != nil {
		t.Fatal(err)
	}
	other := directory("box")
	other.Relay = "desktop"
	if err := s.SetDirectory(other); !errors.Is(err, ErrRelayConflict) || !strings.Contains(err.Error(), "laptop") {
		t.Errorf("second relay: %v", err)
	}
	if d, ok := s.Directory(); !ok || d.Relay != "desktop" {
		t.Errorf("the directory of the second relay was not stored: %+v", d)
	}
	// A relay that moved: the old one stopped long enough ago.
	old := directory("box")
	old.Updated = time.Now().Add(-DirectoryStale - time.Minute)
	s.SetDirectory(old)
	if err := s.SetDirectory(other); err != nil {
		t.Errorf("after the old relay stopped: %v", err)
	}
}

func TestValidID(t *testing.T) {
	for id, want := range map[string]bool{"1796-abc": true, "": false, "..": false, ".": false, "a/b": false, `a\b`: false, ".hidden": false} {
		if validID(id) != want {
			t.Errorf("validID(%q) = %v", id, !want)
		}
	}
}
