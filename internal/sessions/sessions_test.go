package sessions

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/jagottsicher/switchboard/internal/detect"
	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/state"
)

func fakeScreens(t *testing.T, list []screen.Session, err error) {
	t.Helper()
	orig := listScreens
	t.Cleanup(func() { listScreens = orig })
	listScreens = func() ([]screen.Session, error) { return list, err }
}

func TestCollectMergesSortsAndPrunes(t *testing.T) {
	store, err := state.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	set := func(id string, st state.Status) {
		if _, err := store.Update(id, func(r *state.Record) { r.Agent, r.Status = true, st }); err != nil {
			t.Fatal(err)
		}
	}
	set("1.idle", state.StatusIdle)
	set("2.waiting", state.StatusWaiting)
	set("3.gone", state.StatusWorking)
	set("4.dead", state.StatusWorking)
	fakeScreens(t, []screen.Session{
		{ID: "1.idle"}, {ID: "2.waiting"}, {ID: "0.plain"}, {ID: "4.dead", State: screen.StateDead},
	}, nil)
	// Listing after the records were written, so the gone one is old enough to prune.
	origNow := now
	t.Cleanup(func() { now = origNow })
	now = func() time.Time { return time.Now().Add(time.Second) }

	list, err := Collect(store, Options{Prune: true})

	infos, warn := list.Sessions, list.Warn
	if err != nil || warn != nil {
		t.Fatal(err, warn)
	}
	var got []string
	for _, i := range infos {
		got = append(got, i.ID+"="+string(i.Status))
	}
	want := []string{"2.waiting=waiting", "1.idle=idle", "4.dead=exited", "0.plain="}
	if len(got) != len(want) {
		t.Fatalf("Collect() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Collect() = %v, want %v", got, want)
		}
	}
	if _, ok, _ := store.Get("3.gone"); ok {
		t.Error("record of the gone session was not pruned")
	}
}

func TestCollectWithoutPruneKeepsRecords(t *testing.T) {
	store, _ := state.Open(t.TempDir())
	if _, err := store.Update("3.gone", func(*state.Record) {}); err != nil {
		t.Fatal(err)
	}
	fakeScreens(t, nil, nil)
	if _, err := Collect(store, Options{}); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := store.Get("3.gone"); !ok {
		t.Error("record removed without prune")
	}
}

func TestCollectKeepsStateWhenScreenFails(t *testing.T) {
	store, _ := state.Open(t.TempDir())
	if _, err := store.Update("1.x", func(*state.Record) {}); err != nil {
		t.Fatal(err)
	}
	fakeScreens(t, nil, errors.New("boom"))
	if _, err := Collect(store, Options{Prune: true}); err == nil {
		t.Fatal("no error")
	}
	if _, ok, _ := store.Get("1.x"); !ok {
		t.Error("record removed although screen -ls failed")
	}
}

func TestWindow(t *testing.T) {
	if w := (Info{}).Window(); w != 0 {
		t.Errorf("Window() without agent = %d", w)
	}
	if w := (Info{Agent: &state.Record{Window: "3"}}).Window(); w != 3 {
		t.Errorf("Window() = %d, want 3", w)
	}
}

func TestShortenAndAge(t *testing.T) {
	if got := Shorten("a  b\nc", 10); got != "a b c" {
		t.Errorf("Shorten() = %q", got)
	}
	if got := Shorten("äöüäöü", 4); got != "äöü…" {
		t.Errorf("Shorten() = %q", got)
	}
	origNow := now
	t.Cleanup(func() { now = origNow })
	base := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	now = func() time.Time { return base }
	for d, want := range map[time.Duration]string{
		5 * time.Second: "5s", 3 * time.Minute: "3m", 5 * time.Hour: "5h", 72 * time.Hour: "3d",
	} {
		if got := Age(base.Add(-d)); got != want {
			t.Errorf("Age(-%v) = %q, want %q", d, got, want)
		}
	}
	if Age(time.Time{}) != "-" {
		t.Error("Age(zero) should be -")
	}
}

func TestResolve(t *testing.T) {
	base := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	origNow := now
	t.Cleanup(func() { now = origNow })
	now = func() time.Time { return base }
	rec := func(st state.Status, age time.Duration, msg string) *state.Record {
		return &state.Record{Agent: true, Status: st, UpdatedAt: base.Add(-age), Message: msg}
	}
	det := func(st state.Status, q string) *detect.Result {
		return &detect.Result{Agent: "claude-code", Status: st, Question: q}
	}
	tests := []struct {
		name    string
		dead    bool
		rec     *state.Record
		det     *detect.Result
		status  state.Status
		message string
	}{
		{"esc after working", false, rec(state.StatusWorking, 30*time.Second, ""), det(state.StatusIdle, ""), state.StatusIdle, ""},
		{"denied permission", false, rec(state.StatusWaiting, 30*time.Second, "Permission requested: Bash"), det(state.StatusIdle, ""), state.StatusIdle, ""},
		{"fresh prompt, screen lags", false, rec(state.StatusWorking, time.Second, ""), det(state.StatusIdle, ""), state.StatusWorking, ""},
		{"no hooks, waiting", false, nil, det(state.StatusWaiting, "Do you want to proceed?"), state.StatusWaiting, "Do you want to proceed?"},
		{"waiting shows the question", false, rec(state.StatusWaiting, 10*time.Second, "Permission requested: Bash"), det(state.StatusWaiting, "Do you want to create x?"), state.StatusWaiting, "Do you want to create x?"},
		{"same status keeps the hook message", false, rec(state.StatusIdle, time.Minute, "waiting for input"), det(state.StatusIdle, ""), state.StatusIdle, "waiting for input"},
		{"long thinking stays working", false, rec(state.StatusWorking, time.Minute, ""), det(state.StatusWorking, ""), state.StatusWorking, ""},
		{"nothing detected keeps the record", false, rec(state.StatusWaiting, time.Hour, "Need a decision"), nil, state.StatusWaiting, "Need a decision"},
		{"marked agent without hook", false, &state.Record{Agent: true}, det(state.StatusIdle, ""), state.StatusIdle, ""},
		{"reported end wins", false, rec(state.StatusExited, time.Minute, "Session ended: prompt_input_exit"), det(state.StatusIdle, ""), state.StatusExited, "Session ended: prompt_input_exit"},
		{"dead wins", true, rec(state.StatusWorking, time.Hour, "x"), det(state.StatusIdle, ""), state.StatusExited, "x"},
		{"fresh dialog shows the question", false, rec(state.StatusWaiting, time.Second, "Permission requested: Write"), det(state.StatusWaiting, "Do you want to create x?"), state.StatusWaiting, "Do you want to create x?"},
		{"fresh dialog without question keeps the hook message", false, rec(state.StatusWaiting, time.Second, "Permission requested: Write"), det(state.StatusWaiting, ""), state.StatusWaiting, "Permission requested: Write"},
		{"menu replaces a stale record", false, rec(state.StatusWaiting, 30*time.Second, "stale"), det(state.StatusUnknown, ""), state.StatusUnknown, ""},
		{"menu during a fresh run", false, rec(state.StatusWorking, time.Second, ""), det(state.StatusUnknown, ""), state.StatusWorking, ""},
		{"menu alone is no agent", false, nil, det(state.StatusUnknown, ""), "", ""},
		{"menu on a session that is no agent", false, &state.Record{Status: state.StatusIdle, UpdatedAt: base.Add(-time.Minute)}, det(state.StatusUnknown, ""), state.StatusIdle, ""},
		{"plain session", false, nil, nil, "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info := Info{Session: screen.Session{ID: "1.x"}, Agent: tt.rec}
			if tt.dead {
				info.State = screen.StateDead
			}
			resolve(&info, tt.det)
			if info.Status != tt.status || info.Message != tt.message {
				t.Errorf("resolve() = %s %q, want %s %q", info.Status, info.Message, tt.status, tt.message)
			}
			if tt.det != nil && tt.det.Status == state.StatusUnknown && (tt.rec == nil || !tt.rec.Agent) && info.IsAgent() {
				t.Error("a menu alone marked the session as an agent")
			}
		})
	}
}

// TestResolveShowsWokenBy: while a teammate's wake is still being worked through and nothing
// more specific has arrived, the overview names who sent it, so collaboration inside a team does
// not look like it happened on its own.
func TestResolveShowsWokenBy(t *testing.T) {
	tests := []struct {
		name    string
		rec     *state.Record
		message string
	}{
		{"shown while working with no other message", &state.Record{Agent: true, Status: state.StatusWorking, WokenBy: "api-gateway"}, "Woken by api-gateway"},
		{"a real message wins", &state.Record{Agent: true, Status: state.StatusWorking, WokenBy: "api-gateway", Message: "Permission requested: Bash"}, "Permission requested: Bash"},
		{"not shown once idle again", &state.Record{Agent: true, Status: state.StatusIdle, WokenBy: "api-gateway"}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info := Info{Session: screen.Session{ID: "1.x"}, Agent: tt.rec}
			resolve(&info, nil)
			if info.Message != tt.message {
				t.Errorf("message = %q, want %q", info.Message, tt.message)
			}
		})
	}
}

// TestCollectStampsUsedAtOnDetachAcrossTwoPolls: Collect only learns that a session was
// attached to by hand once it later sees it detached again (NoteAttached); self and dead
// sessions must never be stamped, however their attached state looks.
func TestCollectStampsUsedAtOnDetachAcrossTwoPolls(t *testing.T) {
	store, err := state.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	fakeScreens(t, []screen.Session{
		{ID: "1.shell", State: screen.StateAttached},
		{ID: "9.self", State: screen.StateAttached},
		{ID: "5.dead", State: screen.StateDead},
	}, nil)
	list, err := Collect(store, Options{Self: "9.self"})
	if err != nil {
		t.Fatal(err)
	}
	for _, i := range list.Sessions {
		if !i.UsedAt.IsZero() {
			t.Fatalf("%s: UsedAt set while still attached: %+v", i.ID, i)
		}
	}
	fakeScreens(t, []screen.Session{
		{ID: "1.shell", State: screen.StateDetached},
		{ID: "9.self", State: screen.StateDetached},
		{ID: "5.dead", State: screen.StateDead},
	}, nil)
	list, err = Collect(store, Options{Self: "9.self"})
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]Info{}
	for _, i := range list.Sessions {
		byID[i.ID] = i
	}
	if byID["1.shell"].UsedAt.IsZero() {
		t.Error("1.shell: UsedAt not stamped after detaching")
	}
	if !byID["9.self"].UsedAt.IsZero() {
		t.Error("9.self: UsedAt stamped, but self must never be")
	}
	if !byID["5.dead"].UsedAt.IsZero() {
		t.Error("5.dead: UsedAt stamped, but a dead session must never be")
	}
}

func TestCollectDetectsAgentsOnScreen(t *testing.T) {
	store, _ := state.Open(t.TempDir())
	fakeScreens(t, []screen.Session{{ID: "1.agent"}, {ID: "2.shell"}, {ID: "3.dead", State: screen.StateDead}, {ID: "4.self"}}, nil)
	orig := readScreen
	t.Cleanup(func() { readScreen = orig })
	var read []string
	var mu sync.Mutex
	readScreen = func(id string, window int) ([]string, error) {
		mu.Lock()
		read = append(read, id)
		mu.Unlock()
		if id == "1.agent" {
			return []string{"Do you want to proceed?", "❯ 1. Yes", "  2. No", "Esc to cancel"}, nil
		}
		return []string{"$ "}, nil
	}
	list, err := Collect(store, Options{Detect: true, Self: "4.self"})
	infos := list.Sessions
	if err != nil {
		t.Fatal(err)
	}
	if infos[0].ID != "1.agent" || infos[0].Status != state.StatusWaiting || !infos[0].IsAgent() ||
		infos[0].Message != "Do you want to proceed?" {
		t.Errorf("first = %+v", infos[0])
	}
	for _, i := range infos[1:] {
		if i.IsAgent() {
			t.Errorf("%s taken for an agent", i.ID)
		}
	}
	for _, id := range read {
		if id == "3.dead" || id == "4.self" {
			t.Errorf("the screen of %s was read", id)
		}
	}
}

func TestCollectStampsActivityOnFirstSightChangeAndRepeat(t *testing.T) {
	store, err := state.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	fakeScreens(t, []screen.Session{{ID: "1.plain"}}, nil)
	origReadScreen := readScreen
	t.Cleanup(func() { readScreen = origReadScreen })
	content := "first"
	readScreen = func(string, int) ([]string, error) { return []string{content}, nil }
	origNow := now
	t.Cleanup(func() { now = origNow })

	t1 := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	now = func() time.Time { return t1 }
	list, err := Collect(store, Options{Detect: true})
	if err != nil {
		t.Fatal(err)
	}
	if !list.Sessions[0].Active.Equal(t1) {
		t.Fatalf("first sight: Active = %v, want %v", list.Sessions[0].Active, t1)
	}

	t2 := t1.Add(10 * time.Second)
	now = func() time.Time { return t2 }
	if list, err = Collect(store, Options{Detect: true}); err != nil {
		t.Fatal(err)
	}
	if !list.Sessions[0].Active.Equal(t1) {
		t.Fatalf("unchanged content: Active = %v, want still %v", list.Sessions[0].Active, t1)
	}

	content = "second"
	t3 := t2.Add(10 * time.Second)
	now = func() time.Time { return t3 }
	if list, err = Collect(store, Options{Detect: true}); err != nil {
		t.Fatal(err)
	}
	if !list.Sessions[0].Active.Equal(t3) {
		t.Fatalf("changed content: Active = %v, want %v", list.Sessions[0].Active, t3)
	}
}

func TestCollectKeepsOldActivityStampWhenScreenReadFails(t *testing.T) {
	store, err := state.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	fakeScreens(t, []screen.Session{{ID: "1.plain"}}, nil)
	origReadScreen := readScreen
	t.Cleanup(func() { readScreen = origReadScreen })
	failing := false
	readScreen = func(string, int) ([]string, error) {
		if failing {
			return nil, errors.New("boom")
		}
		return []string{"x"}, nil
	}
	origNow := now
	t.Cleanup(func() { now = origNow })

	t1 := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	now = func() time.Time { return t1 }
	list, err := Collect(store, Options{Detect: true})
	if err != nil {
		t.Fatal(err)
	}
	if !list.Sessions[0].Active.Equal(t1) {
		t.Fatalf("first sight: Active = %v, want %v", list.Sessions[0].Active, t1)
	}

	failing = true
	now = func() time.Time { return t1.Add(time.Minute) }
	if list, err = Collect(store, Options{Detect: true}); err != nil {
		t.Fatal(err)
	}
	if !list.Sessions[0].Active.Equal(t1) {
		t.Fatalf("after a failed read: Active = %v, want the old stamp %v", list.Sessions[0].Active, t1)
	}
}

func TestSortGroupByHostMatchesOldOrder(t *testing.T) {
	infos := []Info{
		{Session: screen.Session{ID: "2.b"}, Host: "zeta"},
		{Session: screen.Session{ID: "1.a"}, Host: ""},
		{Session: screen.Session{ID: "3.c"}, Host: "alpha"},
	}
	Sort(infos, true)
	want := []string{"1.a", "3.c", "2.b"} // "" < "alpha" < "zeta"
	for i, w := range want {
		if infos[i].ID != w {
			t.Fatalf("Sort(groupByHost=true) = %v, want order %v", ids(infos), want)
		}
	}
}

func TestSortOrdersByRecencyAcrossHostsIgnoringHost(t *testing.T) {
	base := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	infos := []Info{
		{Session: screen.Session{ID: "1.old"}, Host: "", Active: base},
		{Session: screen.Session{ID: "2.new"}, Host: "zeta", Active: base.Add(time.Hour)},
		{Session: screen.Session{ID: "3.mid"}, Host: "alpha", Active: base.Add(time.Minute)},
	}
	Sort(infos, false)
	want := []string{"2.new", "3.mid", "1.old"}
	for i, w := range want {
		if infos[i].ID != w {
			t.Fatalf("Sort(groupByHost=false) = %v, want order %v", ids(infos), want)
		}
	}
}

func TestSortIdleAgentUsesStatusSinceNotActive(t *testing.T) {
	base := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	infos := []Info{
		{
			Session: screen.Session{ID: "1.justIdle"},
			Status:  state.StatusIdle,
			Agent:   &state.Record{Agent: true, Status: state.StatusIdle, StatusSince: base.Add(time.Hour)},
			Active:  base, // the screen has not changed since well before it went idle
		},
		{
			Session: screen.Session{ID: "2.idleAWhileAgo"},
			Status:  state.StatusIdle,
			Agent:   &state.Record{Agent: true, Status: state.StatusIdle, StatusSince: base},
			Active:  base.Add(2 * time.Hour), // merely redrawn recently, not a real change of status
		},
	}
	Sort(infos, false)
	if infos[0].ID != "1.justIdle" {
		t.Fatalf("Sort() = %v, want the more recently idle agent first by StatusSince, not Active", ids(infos))
	}
}

func TestSortCoarsensActivityIntoBuckets(t *testing.T) {
	base := time.Unix(1700000000, 0).UTC() // a bucket boundary (divisible by activityBucketSize)
	infos := []Info{
		{Session: screen.Session{ID: "2.b"}, Active: base.Add(7 * time.Second)}, // more recent, later ID
		{Session: screen.Session{ID: "1.a"}, Active: base.Add(3 * time.Second)}, // less recent, earlier ID
	}
	Sort(infos, false)
	if infos[0].ID != "1.a" {
		t.Fatalf("Sort() = %v, want the close timestamps to tie and fall back to ID order", ids(infos))
	}
}

// TestSortMostRecentlyUsedBeatsWorkingButNotWaiting: attaching to a plain shell by hand, or to
// an agent paused to work on something else, brings it back above ordinary working or idle
// sessions, but never above one waiting for the user right now.
func TestSortMostRecentlyUsedBeatsWorkingButNotWaiting(t *testing.T) {
	base := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	infos := []Info{
		{Session: screen.Session{ID: "1.working"}, Status: state.StatusWorking, Agent: &state.Record{Agent: true, Status: state.StatusWorking, StatusSince: base}},
		{Session: screen.Session{ID: "2.waiting"}, Status: state.StatusWaiting, Agent: &state.Record{Agent: true, Status: state.StatusWaiting, StatusSince: base}},
		{Session: screen.Session{ID: "3.shell"}, UsedAt: base.Add(time.Minute)},
	}
	Sort(infos, false)
	want := []string{"2.waiting", "3.shell", "1.working"}
	for i, w := range want {
		if infos[i].ID != w {
			t.Fatalf("Sort() = %v, want %v", ids(infos), want)
		}
	}
}

// TestSortStaleUsedShellDoesNotOutrankARecentIdleAgent: a shell used some time ago, but not the
// most recent one anymore, settles among idle agents by UsedAt, not by Active, which a noisy
// program such as `tail -f` keeps refreshing regardless of when anyone last attached.
func TestSortStaleUsedShellDoesNotOutrankARecentIdleAgent(t *testing.T) {
	base := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	infos := []Info{
		// The most recently used session, so this one alone gets the top slot.
		{Session: screen.Session{ID: "1.mostRecent"}, UsedAt: base.Add(time.Hour)},
		// Used long ago, but its Active keeps being refreshed by something noisy running in it.
		{Session: screen.Session{ID: "2.staleShell"}, UsedAt: base, Active: base.Add(59 * time.Minute)},
		{Session: screen.Session{ID: "3.idleAgent"}, Status: state.StatusIdle, Agent: &state.Record{Agent: true, Status: state.StatusIdle, StatusSince: base.Add(30 * time.Minute)}},
	}
	Sort(infos, false)
	want := []string{"1.mostRecent", "3.idleAgent", "2.staleShell"}
	for i, w := range want {
		if infos[i].ID != w {
			t.Fatalf("Sort() = %v, want %v (stale UsedAt must not outrank a more recently idle agent)", ids(infos), want)
		}
	}
}

// TestSortExitedAgentWithUsedAtRisesToIdleClass: a session that was attached to by hand at some
// point and has since exited no longer piles up at the bottom with one nobody ever touched.
func TestSortExitedAgentWithUsedAtRisesToIdleClass(t *testing.T) {
	base := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	infos := []Info{
		{Session: screen.Session{ID: "1.idle"}, Status: state.StatusIdle, Agent: &state.Record{Agent: true, Status: state.StatusIdle, StatusSince: base}},
		{Session: screen.Session{ID: "2.exitedUsed"}, Status: state.StatusExited, Agent: &state.Record{Agent: true, Status: state.StatusExited}, UsedAt: base.Add(-time.Minute)},
		{Session: screen.Session{ID: "3.exitedUntouched"}, Status: state.StatusExited, Agent: &state.Record{Agent: true, Status: state.StatusExited}},
	}
	Sort(infos, false)
	if infos[2].ID != "3.exitedUntouched" {
		t.Fatalf("Sort() = %v, want the exited session nobody attached to last", ids(infos))
	}
	if infos[0].ID != "2.exitedUsed" && infos[1].ID != "2.exitedUsed" {
		t.Fatalf("Sort() = %v, want the exited-but-used session among the idle class, not at the bottom", ids(infos))
	}
}

// TestSortMostRecentlyUsedTieBreaksAcrossHostsByKey: the same screen session ID can exist on two
// different hosts; mostRecentlyUsed must not confuse them, and a tie in UsedAt (several sessions
// detached within the same listing) must still resolve deterministically.
func TestSortMostRecentlyUsedTieBreaksAcrossHostsByKey(t *testing.T) {
	at := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	infos := []Info{
		{Session: screen.Session{ID: "1.x"}, Host: "zeta", Status: state.StatusWorking, Agent: &state.Record{Agent: true, Status: state.StatusWorking}, UsedAt: at},
		{Session: screen.Session{ID: "1.x"}, Host: "", Status: state.StatusWorking, Agent: &state.Record{Agent: true, Status: state.StatusWorking}, UsedAt: at},
	}
	Sort(infos, false)
	// Key "" < "zeta:1.x", so the local one wins the tie and sorts first.
	if infos[0].Host != "" || infos[0].ID != "1.x" {
		t.Fatalf("Sort() did not break the UsedAt tie deterministically by Key: %+v", infos)
	}
}

// TestSortGroupByHostIgnoresUsedAt: groupByHost keeps the plain Rank order switchboard used
// before UsedAt existed; recency, including UsedAt, must not reorder it.
func TestSortGroupByHostIgnoresUsedAt(t *testing.T) {
	infos := []Info{
		{Session: screen.Session{ID: "2.b"}, Host: "zeta"},
		{Session: screen.Session{ID: "1.a"}, Host: "", UsedAt: time.Now()},
		{Session: screen.Session{ID: "3.c"}, Host: "alpha"},
	}
	Sort(infos, true)
	want := []string{"1.a", "3.c", "2.b"}
	for i, w := range want {
		if infos[i].ID != w {
			t.Fatalf("Sort(groupByHost=true) = %v, want order %v unaffected by UsedAt", ids(infos), want)
		}
	}
}

func ids(infos []Info) []string {
	out := make([]string, len(infos))
	for i, s := range infos {
		out[i] = s.ID
	}
	return out
}
