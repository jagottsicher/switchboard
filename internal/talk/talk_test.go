package talk

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/state"
)

func ptr(b bool) *bool { return &b }

// world fakes the screen sessions 1.api, 2.web, 3.db and 4.other.
func world(t *testing.T) (*Store, *Teams) {
	t.Helper()
	oRuns := state.SessionRuns
	t.Cleanup(func() { state.SessionRuns = oRuns })
	state.SessionRuns = func(string) bool { return false } // 1.api may be a process of this machine
	orig := ListSessions
	t.Cleanup(func() { ListSessions = orig })
	ListSessions = func() ([]screen.Session, error) {
		return []screen.Session{
			{ID: "1.api", PID: 1, Name: "api"}, {ID: "2.web", PID: 2, Name: "web"},
			{ID: "3.db", PID: 3, Name: "db"}, {ID: "4.other", PID: 4, Name: "other"},
			{ID: "5.gone", PID: 5, Name: "gone", State: screen.StateDead},
		}, nil
	}
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	teams := &Teams{Teams: []Team{
		{Name: "shop", Members: []string{"api", "web"}, Allow: "talk"},
		{Name: "ops", Members: []string{"api", "db"}, Allow: "see", Wake: ptr(false)},
	}}
	if err := teams.Validate(); err != nil {
		t.Fatal(err)
	}
	return s, teams
}

func TestTeamAccess(t *testing.T) {
	_, teams := world(t)
	tests := []struct {
		from, to string
		want     Access
		wakes    bool
	}{
		{"1.api", "2.web", Talk, true},
		{"2.web", "1.api", Talk, true},
		{"1.api", "3.db", See, false},
		{"2.web", "3.db", None, false},
		{"4.other", "1.api", None, false},
	}
	for _, tt := range tests {
		if got := teams.Access(tt.from, tt.to); got != tt.want {
			t.Errorf("Access(%s, %s) = %v, want %v", tt.from, tt.to, got, tt.want)
		}
		if got := teams.Wakes(tt.from, tt.to); got != tt.wakes {
			t.Errorf("Wakes(%s, %s) = %v, want %v", tt.from, tt.to, got, tt.wakes)
		}
	}
	if !teams.Wakes("", "1.api") || teams.Member("4.other") || !teams.Member("3.db") {
		t.Error("shell wakes or membership wrong")
	}
	bad := []Teams{
		{Teams: []Team{{Name: "Bad Name", Allow: "talk"}}},
		{Teams: []Team{{Name: "a", Allow: "shout"}}},
		{Teams: []Team{{Name: "a", Allow: "see", Members: []string{"[x"}}}},
		{Teams: []Team{{Name: "a", Allow: "see"}, {Name: "a", Allow: "see"}}},
	}
	for _, b := range bad {
		if err := b.Validate(); err == nil {
			t.Errorf("accepted %+v", b)
		}
	}
}

func TestTeamNames(t *testing.T) {
	_, teams := world(t)
	tests := []struct {
		id   string
		want []string
	}{
		{"1.api", []string{"ops", "shop"}},
		{"2.web", []string{"shop"}},
		{"3.db", []string{"ops"}},
		{"4.other", nil},
	}
	for _, tt := range tests {
		got := teams.Names(tt.id)
		if strings.Join(got, ",") != strings.Join(tt.want, ",") {
			t.Errorf("Names(%s) = %v, want %v", tt.id, got, tt.want)
		}
	}
}

func TestSaveAndLoadTeams(t *testing.T) {
	path := filepath.Join(t.TempDir(), "teams.toml")
	_, teams := world(t)
	if err := SaveTeams(path, teams); err != nil {
		t.Fatal(err)
	}
	got, err := LoadTeams(path)
	if err != nil || len(got.Teams) != 2 || got.Teams[1].Wakes() || !got.Teams[0].Wakes() {
		t.Fatalf("LoadTeams = %+v, %v", got, err)
	}
	os.Chmod(path, 0o666)
	if _, err := LoadTeams(path); err == nil {
		t.Error("a file others may write was accepted")
	}
	if got, err := LoadTeams(filepath.Join(t.TempDir(), "none.toml")); err != nil || len(got.Teams) != 0 {
		t.Errorf("missing file: %v", err)
	}
}

func TestSendAndRead(t *testing.T) {
	s, teams := world(t)
	m, err := s.Send(teams, "1.api", "web", "  the API is ready  ", SendOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if m.To.Session != "2.web" || m.Text != "the API is ready" || m.Hop != 0 || m.Thread != m.ID {
		t.Errorf("message %+v", m)
	}
	if n, newest, senders := s.Unread("2.web"); n != 1 || newest != m.ID || strings.Join(senders, ",") != "api" {
		t.Errorf("Unread = %d %q %v", n, newest, senders)
	}
	msgs, err := s.Messages("2.web", false, true)
	if err != nil || len(msgs) != 1 || msgs[0].ID != m.ID {
		t.Fatalf("Messages = %v, %v", msgs, err)
	}
	if n, _, _ := s.Unread("2.web"); n != 0 {
		t.Error("read message still unread")
	}
	if all, _ := s.Messages("2.web", true, false); len(all) != 1 {
		t.Errorf("all messages: %v", all)
	}

	reply, err := s.Send(teams, "2.web", "api", "thanks, starting", SendOptions{ReplyTo: m.ID})
	if err != nil || reply.Thread != m.Thread || reply.Hop != 1 {
		t.Errorf("reply %+v, %v", reply, err)
	}
	if _, err := s.Send(teams, "2.web", "api", "x", SendOptions{ReplyTo: "nope"}); err == nil {
		t.Error("answered a message that does not exist")
	}

	entries, _ := s.Log(10, "2.web")
	var events []string
	for _, e := range entries {
		events = append(events, e.Event)
	}
	if strings.Join(events, " ") != "message read message" {
		t.Errorf("log: %v", events)
	}
}

func TestSendRefusals(t *testing.T) {
	s, teams := world(t)
	tests := []struct {
		name, from, to, text string
		want                 string
	}{
		{"no team", "2.web", "db", "hi", "no team"},
		{"see only", "1.api", "db", "hi", "no team"},
		{"empty", "1.api", "web", "  ", "empty"},
		{"too long", "1.api", "web", strings.Repeat("x", MaxText+1), "longer"},
		{"self", "1.api", "api", "hi", "own session"},
		{"dead", "1.api", "gone", "hi", "no screen session"},
		{"other host", "1.api", "box:web", "hi", "other hosts"},
		{"unknown", "1.api", "nobody", "hi", "no screen session"},
	}
	for _, tt := range tests {
		if _, err := s.Send(teams, tt.from, tt.to, tt.text, SendOptions{}); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: %v", tt.name, err)
		}
	}
	// A shell outside any session may write to anybody, and is named as such.
	m, err := s.Send(teams, "", "other", "hello", SendOptions{})
	if err != nil || m.From != Shell || !strings.Contains(m.From.Describe(), "shell") {
		t.Errorf("from the shell: %+v, %v", m, err)
	}
}

func TestLimits(t *testing.T) {
	s, teams := world(t)
	oHops, oRate := MaxHops, MaxPerWindow
	t.Cleanup(func() { MaxHops, MaxPerWindow = oHops, oRate })
	MaxHops, MaxPerWindow = 3, 100

	m, _ := s.Send(teams, "1.api", "web", "ping", SendOptions{})
	from, to := "2.web", "api"
	var err error
	for i := 0; i < 10 && err == nil; i++ {
		m, err = s.Send(teams, from, to, "pong", SendOptions{ReplyTo: m.ID})
		from, to = map[string]string{"2.web": "1.api", "1.api": "2.web"}[from], map[string]string{"api": "web", "web": "api"}[to]
	}
	if !errors.Is(err, ErrTooDeep) {
		t.Errorf("ping-pong was not stopped: %v", err)
	}

	MaxPerWindow = 2
	s2, _ := Open(t.TempDir())
	for i := range 3 {
		_, err = s2.Send(teams, "1.api", "web", "spam", SendOptions{})
		if i < 2 && err != nil {
			t.Fatal(err)
		}
	}
	if !errors.Is(err, ErrRate) {
		t.Errorf("rate limit: %v", err)
	}

	s.SetPaused(true)
	if _, err := s.Send(teams, "1.api", "web", "hi", SendOptions{}); !errors.Is(err, ErrPaused) {
		t.Errorf("while paused: %v", err)
	}
	if ok, _, _ := s.ClaimWake("2.web"); ok {
		t.Error("woke while paused")
	}
	s.SetPaused(false)
	if s.Paused() {
		t.Error("still paused")
	}
}

func TestFiles(t *testing.T) {
	s, teams := world(t)
	dir := t.TempDir()
	a := filepath.Join(dir, "schema.sql")
	os.WriteFile(a, []byte("create table x"), 0o644)
	m, err := s.Send(teams, "1.api", "web", "see the schema", SendOptions{Files: []string{a, a}})
	if err != nil || len(m.Files) != 2 || m.Files[0] == m.Files[1] {
		t.Fatalf("message %+v, %v", m, err)
	}
	if data, _ := os.ReadFile(m.Files[0]); string(data) != "create table x" {
		t.Errorf("copy holds %q", data)
	}
	link := filepath.Join(dir, "link")
	os.Symlink(a, link)
	if _, err := s.Send(teams, "1.api", "web", "x", SendOptions{Files: []string{link}}); err == nil {
		t.Error("a symlink was attached")
	}
	if _, err := s.Send(teams, "1.api", "web", "x", SendOptions{Files: []string{dir}}); err == nil {
		t.Error("a directory was attached")
	}
	oSize := MaxFileSize
	MaxFileSize = 4
	t.Cleanup(func() { MaxFileSize = oSize })
	if _, err := s.Send(teams, "1.api", "web", "x", SendOptions{Files: []string{a}}); err == nil {
		t.Error("a file over the limit was attached")
	}
}

func TestClaimWakeOnceAndLimited(t *testing.T) {
	s, teams := world(t)
	if ok, _, _ := s.ClaimWake("2.web"); ok {
		t.Error("woke without mail")
	}
	s.Send(teams, "1.api", "web", "one", SendOptions{})
	ok, nudge, err := s.ClaimWake("2.web")
	if err != nil || !ok || !strings.Contains(nudge, "1 unread message from other agents (api)") || strings.Contains(nudge, "one") {
		t.Fatalf("ClaimWake = %v %q %v", ok, nudge, err)
	}
	if ok, _, _ := s.ClaimWake("2.web"); ok {
		t.Error("woke twice for the same mail")
	}
	s.Send(teams, "1.api", "web", "two", SendOptions{})
	if ok, _, _ := s.ClaimWake("2.web"); !ok {
		t.Error("no wake for new mail")
	}

	oWakes := MaxWakesPerHour
	MaxWakesPerHour = 2
	t.Cleanup(func() { MaxWakesPerHour = oWakes })
	s.Send(teams, "1.api", "web", "three", SendOptions{})
	if ok, _, _ := s.ClaimWake("2.web"); ok {
		t.Error("woke more often than the hourly limit allows")
	}
}

func TestPrune(t *testing.T) {
	s, teams := world(t)
	s.Send(teams, "1.api", "web", "hi", SendOptions{})
	s.Send(teams, "", "other", "hi", SendOptions{})
	s.Prune(map[string]bool{"2.web": true}, time.Now().Add(time.Hour))
	if n, _, _ := s.Unread("2.web"); n != 1 {
		t.Error("the mailbox of a running session was removed")
	}
	if _, err := os.Stat(s.boxDir("4.other")); !os.IsNotExist(err) {
		t.Error("the mailbox of an ended session was kept")
	}
	if _, err := os.Stat(s.boxDir("")); err != nil {
		t.Error("the shell's mailbox was removed")
	}
}

func quickWaits(t *testing.T) {
	t.Helper()
	oFor, oPoll, oPPID, oIdle := WaitFor, WaitPoll, getppid, IdlePoll
	t.Cleanup(func() { WaitFor, WaitPoll, getppid, IdlePoll = oFor, oPoll, oPPID, oIdle })
	WaitFor, WaitPoll, IdlePoll = 3*time.Second, 5*time.Millisecond, 5*time.Millisecond
}

func TestWaitWakesForMail(t *testing.T) {
	s, teams := world(t)
	quickWaits(t)
	get := func() (*Teams, error) { return teams, nil }
	done := make(chan string, 1)
	go func() {
		result, nudge := s.Wait("2.web", get)
		if result != WaitWoke {
			nudge = "ended"
		}
		done <- nudge
	}()
	time.Sleep(30 * time.Millisecond)
	s.Send(teams, "1.api", "web", "the API is ready", SendOptions{})
	select {
	case nudge := <-done:
		if !strings.Contains(nudge, "1 unread message") || strings.Contains(nudge, "the API is ready") {
			t.Errorf("nudge %q", nudge)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("the waiter did not wake")
	}
}

func TestWaitEnds(t *testing.T) {
	s, teams := world(t)
	quickWaits(t)
	get := func() (*Teams, error) { return teams, nil }

	// A newer waiter takes over.
	first := make(chan int, 1)
	go func() { r, _ := s.Wait("2.web", get); first <- r }()
	time.Sleep(30 * time.Millisecond)
	second := make(chan int, 1)
	go func() { r, _ := s.Wait("2.web", get); second <- r }()
	select {
	case r := <-first:
		if r != WaitEnded {
			t.Errorf("the old waiter returned %d", r)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("the old waiter did not end")
	}
	s.claimWaiter("2.web", "test") // ends the second one too
	<-second

	// The agent went away.
	ppid := 100
	var mu sync.Mutex
	getppid = func() int { mu.Lock(); defer mu.Unlock(); return ppid }
	gone := make(chan int, 1)
	go func() { r, _ := s.Wait("1.api", get); gone <- r }()
	time.Sleep(30 * time.Millisecond)
	mu.Lock()
	ppid = 1
	mu.Unlock()
	select {
	case r := <-gone:
		if r != WaitEnded {
			t.Errorf("returned %d", r)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("the waiter outlived its agent")
	}

	// A team without wake does not wake.
	quiet := &Teams{Teams: []Team{{Name: "q", Members: []string{"api", "web"}, Allow: "talk", Wake: ptr(false)}}}
	s.Send(quiet, "1.api", "web", "no hurry", SendOptions{})
	WaitFor = 100 * time.Millisecond
	getppid = os.Getppid
	if r, _ := s.Wait("2.web", func() (*Teams, error) { return quiet, nil }); r != WaitEnded {
		t.Error("woke for a team without wake")
	}
}

func TestRemindOnce(t *testing.T) {
	s, teams := world(t)
	if _, ok := s.RemindOnce("2.web", teams); ok {
		t.Error("reminded without mail")
	}
	s.Send(teams, "1.api", "web", "hello", SendOptions{})
	nudge, ok := s.RemindOnce("2.web", teams)
	if !ok || !strings.Contains(RemindJSON(nudge), `"decision":"block"`) {
		t.Errorf("RemindOnce = %q, %v", nudge, ok)
	}
	if _, ok := s.RemindOnce("2.web", teams); ok {
		t.Error("reminded twice for the same mail")
	}
}

func TestWaitEndsWhenTheSessionIsGone(t *testing.T) {
	s, teams := world(t)
	quickWaits(t)
	oCheck := AliveCheck
	AliveCheck = 10 * time.Millisecond
	t.Cleanup(func() { AliveCheck = oCheck })
	done := make(chan int, 1)
	// 9.gone is not among the sessions of the world.
	go func() { r, _ := s.Wait("9.gone", func() (*Teams, error) { return teams, nil }); done <- r }()
	select {
	case r := <-done:
		if r != WaitEnded {
			t.Errorf("returned %d", r)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("the waiter outlived its session")
	}
}

func TestEmptyWaits(t *testing.T) {
	s, _ := world(t)
	for range 3 {
		s.RecordEmptyWait("1.api")
	}
	if n := s.EmptyWaits("1.api"); n != 3 {
		t.Errorf("EmptyWaits = %d", n)
	}
	if n := s.EmptyWaits("2.web"); n != 0 {
		t.Errorf("EmptyWaits of another session = %d", n)
	}
}

// openAttachment is tested directly for what checkFiles cannot see: the path may be swapped for
// a FIFO or a link after the check, and a file may hold more than its size says.
func TestAttachmentsAreReadSafely(t *testing.T) {
	dir := t.TempDir()
	plain := filepath.Join(dir, "plain.txt")
	os.WriteFile(plain, []byte("hello"), 0o600)
	if data, err := readAttachment(plain, MaxFileSize); err != nil || string(data) != "hello" {
		t.Errorf("plain file: %q, %v", data, err)
	}
	fifo := filepath.Join(dir, "fifo")
	if err := syscall.Mkfifo(fifo, 0o600); err == nil {
		done := make(chan error, 1)
		go func() { _, err := readAttachment(fifo, MaxFileSize); done <- err }()
		select {
		case err := <-done:
			if err == nil {
				t.Error("a FIFO was attached")
			}
		case <-time.After(5 * time.Second):
			t.Fatal("reading a FIFO blocks")
		}
	}
	link := filepath.Join(dir, "link")
	os.Symlink(plain, link)
	if _, err := readAttachment(link, MaxFileSize); err == nil {
		t.Error("a link was followed")
	}
	if _, err := readAttachment(plain, 3); err == nil {
		t.Error("a file over the limit was read")
	}
	// Files under /proc say they are empty and are not.
	if _, err := os.Stat("/proc/self/status"); err == nil {
		if _, err := readAttachment("/proc/self/status", MaxFileSize); err == nil {
			t.Error("a file holding more than its size was read")
		}
	}
}
