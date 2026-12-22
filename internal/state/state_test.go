package state

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func fixedNow(t *testing.T, ts time.Time) {
	t.Helper()
	orig := Now
	t.Cleanup(func() { Now = orig })
	Now = func() time.Time { return ts }
}

func TestUpdateCreatesAndReadsBack(t *testing.T) {
	ts := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	fixedNow(t, ts)
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, ok, err := s.Get("1.x"); ok || err != nil {
		t.Fatalf("Get on an empty store = %v, %v", ok, err)
	}
	rec, err := s.Update("12.name with space", func(r *Record) {
		r.Status = StatusWorking
		r.Agent = true
	})
	if err != nil {
		t.Fatal(err)
	}
	if rec.Session != "12.name with space" || !rec.UpdatedAt.Equal(ts) {
		t.Errorf("Update() = %+v", rec)
	}
	got, ok, err := s.Get("12.name with space")
	if err != nil || !ok || got.Status != StatusWorking || !got.Agent {
		t.Errorf("Get() = %+v, %v, %v", got, ok, err)
	}
	all, err := s.All()
	if err != nil || len(all) != 1 {
		t.Errorf("All() = %v, %v", all, err)
	}
}

func TestStoreDirectoriesArePrivate(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "st")
	if _, err := Open(dir); err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{dir, filepath.Join(dir, "sessions"), filepath.Join(dir, "events")} {
		info, err := os.Stat(d)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o700 {
			t.Errorf("%s has mode %v, want 0700", d, info.Mode().Perm())
		}
	}
}

func TestConcurrentUpdatesDoNotLoseWrites(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	const n = 50
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := s.Update("1.x", func(r *Record) { r.Message += "x" })
			if err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	rec, _, _ := s.Get("1.x")
	if len(rec.Message) != n {
		t.Errorf("message has %d characters, want %d (lost updates)", len(rec.Message), n)
	}
}

func TestDamagedRecordIsReplaced(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(s.recordPath("1.x"), []byte("{broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Update("1.x", func(r *Record) { r.Status = StatusIdle }); err != nil {
		t.Fatal(err)
	}
	rec, ok, err := s.Get("1.x")
	if err != nil || !ok || rec.Status != StatusIdle {
		t.Errorf("Get() = %+v, %v, %v", rec, ok, err)
	}
}

func TestPruneRemovesOnlyGoneSessions(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"1.alive", "2.gone"} {
		if _, err := s.Update(id, func(*Record) {}); err != nil {
			t.Fatal(err)
		}
		if err := s.AppendEvent(id, map[string]string{"event": "x"}); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Prune(map[string]bool{"1.alive": true}, time.Time{}); err != nil {
		t.Fatal(err)
	}
	all, _ := s.All()
	if _, ok := all["1.alive"]; !ok || len(all) != 1 {
		t.Errorf("after Prune: %v", all)
	}
	if _, err := os.Stat(s.eventsPath("2.gone")); !os.IsNotExist(err) {
		t.Errorf("event log of the gone session still exists: %v", err)
	}
}

func TestActivityRoundtrip(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, ok, err := s.GetActivity("1.x"); ok || err != nil {
		t.Fatalf("GetActivity on an empty store = %v, %v", ok, err)
	}
	at := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	if err := s.SetActivity("1.x", Activity{Hash: "abc", At: at}); err != nil {
		t.Fatal(err)
	}
	act, ok, err := s.GetActivity("1.x")
	if err != nil || !ok || act.Hash != "abc" || !act.At.Equal(at) {
		t.Errorf("GetActivity() = %+v, %v, %v", act, ok, err)
	}
}

func TestMarkUsedRoundtrip(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, ok, err := s.GetUsed("1.x"); ok || err != nil {
		t.Fatalf("GetUsed on an empty store = %v, %v", ok, err)
	}
	at := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	if err := s.MarkUsed("1.x", at); err != nil {
		t.Fatal(err)
	}
	u, ok, err := s.GetUsed("1.x")
	if err != nil || !ok || u.Attached || !u.At.Equal(at) {
		t.Errorf("GetUsed() = %+v, %v, %v", u, ok, err)
	}
}

// TestMarkUsedKeepsAttached: MarkUsed only ever updates the timestamp, never the Attached flag,
// so it cannot contradict what a concurrent listing's NoteAttached believes about the session's
// real attached state.
func TestMarkUsedKeepsAttached(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.NoteAttached("1.x", true, time.Now()); err != nil {
		t.Fatal(err)
	}
	later := time.Now().Add(time.Minute)
	if err := s.MarkUsed("1.x", later); err != nil {
		t.Fatal(err)
	}
	u, ok, err := s.GetUsed("1.x")
	if err != nil || !ok || !u.Attached || !u.At.Equal(later) {
		t.Errorf("GetUsed() = %+v, %v, %v, want Attached true, At %v", u, ok, err, later)
	}
}

func TestNoteAttachedStampsOnlyOnDetach(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t1 := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	if at, err := s.NoteAttached("1.x", true, t1); err != nil || !at.IsZero() {
		t.Fatalf("NoteAttached(attached) = %v, %v, want zero time", at, err)
	}
	u, _, _ := s.GetUsed("1.x")
	if !u.Attached {
		t.Fatalf("Attached not recorded: %+v", u)
	}
	t2 := t1.Add(5 * time.Minute)
	if at, err := s.NoteAttached("1.x", true, t2); err != nil || !at.IsZero() {
		t.Fatalf("NoteAttached(still attached) = %v, %v, want zero time unchanged", at, err)
	}
	t3 := t2.Add(5 * time.Minute)
	at, err := s.NoteAttached("1.x", false, t3)
	if err != nil || !at.Equal(t3) {
		t.Fatalf("NoteAttached(detached) = %v, %v, want %v", at, err, t3)
	}
	t4 := t3.Add(5 * time.Minute)
	if at, err := s.NoteAttached("1.x", false, t4); err != nil || !at.Equal(t3) {
		t.Fatalf("NoteAttached(still detached) = %v, %v, want unchanged %v", at, err, t3)
	}
}

// TestMarkUsedSurvivesTheNextListing: a listing that sees no change in the attached state must
// not overwrite the timestamp MarkUsed (or an earlier NoteAttached) already recorded.
func TestMarkUsedSurvivesTheNextListing(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	at := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	if err := s.MarkUsed("1.x", at); err != nil {
		t.Fatal(err)
	}
	if got, err := s.NoteAttached("1.x", false, at.Add(time.Minute)); err != nil || !got.Equal(at) {
		t.Fatalf("NoteAttached after MarkUsed = %v, %v, want unchanged %v", got, err, at)
	}
}

func TestPruneRemovesUsedOfAGoneSessionWithoutARecord(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := s.MarkUsed("2.gone", time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := s.Prune(map[string]bool{}, time.Time{}); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := s.GetUsed("2.gone"); ok {
		t.Error("Used of the gone session was not pruned")
	}
}

func TestPruneKeepsUsedNewerThanTheListing(t *testing.T) {
	listed := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := s.MarkUsed("1.new", listed.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if err := s.Prune(map[string]bool{}, listed); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := s.GetUsed("1.new"); !ok {
		t.Error("Used written after the listing started was pruned")
	}
}

func TestPruneRemovesActivityOfAGoneSessionWithoutARecord(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	// A plain session switchboard never saw a hook or notify call for has activity but no record.
	if err := s.SetActivity("2.gone", Activity{Hash: "x", At: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if err := s.Prune(map[string]bool{}, time.Time{}); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := s.GetActivity("2.gone"); ok {
		t.Error("activity of the gone session was not pruned")
	}
}

func TestPruneKeepsActivityNewerThanTheListing(t *testing.T) {
	listed := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetActivity("1.new", Activity{Hash: "x", At: listed.Add(time.Second)}); err != nil {
		t.Fatal(err)
	}
	if err := s.Prune(map[string]bool{}, listed); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := s.GetActivity("1.new"); !ok {
		t.Error("activity written after the listing started was pruned")
	}
}

func TestAppendEventRotates(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	big := strings.Repeat("x", maxEventsSize+1)
	if err := os.WriteFile(s.eventsPath("1.x"), []byte(big), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := s.AppendEvent("1.x", map[string]string{"event": "y"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(s.eventsPath("1.x") + ".1"); err != nil {
		t.Errorf("no rotated log: %v", err)
	}
	data, _ := os.ReadFile(s.eventsPath("1.x"))
	if string(data) != "{\"event\":\"y\"}\n" {
		t.Errorf("new log = %q", data)
	}
}

func TestParseStatus(t *testing.T) {
	if st, err := ParseStatus("waiting"); err != nil || st != StatusWaiting {
		t.Errorf("ParseStatus(waiting) = %v, %v", st, err)
	}
	if _, err := ParseStatus("busy"); err == nil {
		t.Error("ParseStatus(busy) should fail")
	}
}

func TestPruneKeepsRecordsNewerThanTheListing(t *testing.T) {
	listed := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	fixedNow(t, listed.Add(-time.Second))
	if _, err := s.Update("1.old", func(*Record) {}); err != nil {
		t.Fatal(err)
	}
	// The file times follow the real clock; put them where the fixed one is.
	os.Chtimes(s.recordPath("1.old"), listed.Add(-time.Second), listed.Add(-time.Second))
	fixedNow(t, listed.Add(time.Second))
	if _, err := s.Update("2.new", func(*Record) {}); err != nil {
		t.Fatal(err)
	}
	if err := s.Prune(map[string]bool{}, listed); err != nil {
		t.Fatal(err)
	}
	all, _ := s.All()
	if _, ok := all["2.new"]; !ok || len(all) != 1 {
		t.Errorf("after Prune: %v", all)
	}
}

func TestAnnotateKeepsTheStatusTime(t *testing.T) {
	ts := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	fixedNow(t, ts)
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Update("1.a", func(r *Record) { r.Status = StatusWorking }); err != nil {
		t.Fatal(err)
	}
	fixedNow(t, ts.Add(time.Minute))
	limits := []Limit{{Window: "5h", UsedPercent: 42.5, ResetsAt: ts.Add(time.Hour)}}
	if err := s.Annotate("1.a", func(r *Record) bool { r.Limits = limits; return true }); err != nil {
		t.Fatal(err)
	}
	rec, _, _ := s.Get("1.a")
	if !rec.UpdatedAt.Equal(ts) || rec.Status != StatusWorking || !SameLimits(rec.Limits, limits) {
		t.Errorf("record = %+v", rec)
	}

	// Nothing is written when fn reports no change.
	path := s.recordPath("1.a")
	before, _ := os.Stat(path)
	time.Sleep(10 * time.Millisecond)
	if err := s.Annotate("1.a", func(r *Record) bool { return false }); err != nil {
		t.Fatal(err)
	}
	if after, _ := os.Stat(path); !after.ModTime().Equal(before.ModTime()) {
		t.Error("record was written without a change")
	}

	// A new record gets no status time.
	if err := s.Annotate("2.b", func(r *Record) bool { r.Agent = true; return true }); err != nil {
		t.Fatal(err)
	}
	if rec, ok, _ := s.Get("2.b"); !ok || !rec.UpdatedAt.IsZero() || rec.Status != StatusUnknown {
		t.Errorf("new record = %+v, %v", rec, ok)
	}
}

func TestLimitHelpers(t *testing.T) {
	now := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	limits := []Limit{
		{Window: "5h", UsedPercent: 79.9, ResetsAt: now.Add(-time.Second)},
		{Window: "7d", UsedPercent: 90, ResetsAt: now.Add(time.Hour)},
		{Window: "x", UsedPercent: 1},
	}
	active := ActiveLimits(limits, now)
	if len(active) != 2 || active[0].Window != "7d" || active[1].Window != "x" {
		t.Errorf("ActiveLimits() = %+v", active)
	}
	if limits[0].Percent() != 79 || limits[1].Percent() != 90 {
		t.Errorf("Percent() = %d, %d", limits[0].Percent(), limits[1].Percent())
	}
	same := []Limit{limits[0], limits[1], limits[2]}
	same[1].ResetsAt = same[1].ResetsAt.In(time.FixedZone("x", 3600))
	if !SameLimits(limits, same) || SameLimits(limits, limits[:2]) {
		t.Error("SameLimits() is wrong")
	}
}

func TestStatusSinceFollowsChanges(t *testing.T) {
	ts := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	fixedNow(t, ts)
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	set := func(at time.Time, st Status) Record {
		t.Helper()
		fixedNow(t, at)
		rec, err := s.Update("1.a", func(r *Record) { r.Status = st })
		if err != nil {
			t.Fatal(err)
		}
		return rec
	}
	if rec := set(ts, StatusWorking); !rec.StatusSince.Equal(ts) {
		t.Errorf("first status: since %v", rec.StatusSince)
	}
	if rec := set(ts.Add(time.Minute), StatusWorking); !rec.StatusSince.Equal(ts) {
		t.Errorf("same status moved since to %v", rec.StatusSince)
	}
	if rec := set(ts.Add(2*time.Minute), StatusWaiting); !rec.StatusSince.Equal(ts.Add(2 * time.Minute)) {
		t.Errorf("new status: since %v", rec.StatusSince)
	}
}

func TestEventsReadsTheTailAcrossRotation(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ts := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	path := s.eventsPath("1.a")
	// An older log in the format of earlier versions, with a damaged line.
	old := `{"time":"2026-11-28T11:59:00.000Z","event":"SessionStart","status":"idle"}` + "\n" + "not json\n"
	if err := os.WriteFile(path+".1", []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	for i, ev := range []string{"UserPromptSubmit", "PreToolUse", "Stop"} {
		if err := s.AppendEvent("1.a", Event{Time: ts.Add(time.Duration(i) * time.Second), Event: ev, Status: "working"}); err != nil {
			t.Fatal(err)
		}
	}
	events, err := s.Events("1.a", 10)
	if err != nil || len(events) != 4 || events[0].Event != "SessionStart" || events[3].Event != "Stop" ||
		!events[0].Time.Equal(ts.Add(-time.Minute)) {
		t.Fatalf("Events() = %+v, %v", events, err)
	}
	if events, _ := s.Events("1.a", 2); len(events) != 2 || events[0].Event != "PreToolUse" {
		t.Errorf("Events(2) = %+v", events)
	}
	if events, err := s.Events("2.none", 5); err != nil || len(events) != 0 {
		t.Errorf("no log: %v, %v", events, err)
	}
}

// TestPruneKeepsRecordsWrittenByAnnotate: Annotate does not set UpdatedAt, so a record it created
// after the listing must be kept by its file time.
func TestPruneKeepsRecordsWrittenByAnnotate(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	listed := time.Now().Add(-time.Second)
	if err := s.Annotate("3.fresh", func(r *Record) bool { r.Agent = true; return true }); err != nil {
		t.Fatal(err)
	}
	if err := s.Prune(map[string]bool{}, listed); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := s.Get("3.fresh"); !ok {
		t.Error("a record written after the listing was pruned")
	}
}

// TestConcurrentRotationKeepsTheLog lets many hooks append to a log that is due for rotation at
// the same time: the rotated log must survive with its content.
func TestConcurrentRotationKeepsTheLog(t *testing.T) {
	for round := range 60 {
		s, err := Open(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		big := bytes.Repeat([]byte("{\"event\":\"x\",\"status\":\"working\"}\n"), maxEventsSize/30+10)
		os.WriteFile(s.eventsPath("1.a"), big, 0o600)
		var wg sync.WaitGroup
		start := make(chan struct{})
		for range 16 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				s.AppendEvent("1.a", Event{Event: "Stop", Status: "idle"})
			}()
		}
		close(start)
		wg.Wait()
		rotated, _ := os.ReadFile(s.eventsPath("1.a") + ".1")
		if len(rotated) < len(big) {
			t.Fatalf("round %d: the rotated log has %d bytes, want at least %d", round, len(rotated), len(big))
		}
	}
}

func TestAllSharesTheLatestLimitsOfAnAccount(t *testing.T) {
	ts := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	fixedNow(t, ts)
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	old := []Limit{{Window: "5h", UsedPercent: 10}}
	fresh := []Limit{{Window: "5h", UsedPercent: 55}}
	for _, r := range []struct {
		session, account string
		limits           []Limit
		at               time.Time
	}{
		{"1.idle", "claude:/h/.claude", old, ts.Add(-3 * time.Hour)},
		{"2.busy", "claude:/h/.claude", fresh, ts},
		{"3.other", "claude:/other", old, ts.Add(-3 * time.Hour)},
		{"4.legacy", "", old, time.Time{}},
	} {
		if err := s.Annotate(r.session, func(rec *Record) bool {
			rec.Account, rec.Limits, rec.LimitsAt = r.account, r.limits, r.at
			return true
		}); err != nil {
			t.Fatal(err)
		}
		if err := s.SetAccountLimits(r.account, r.limits, r.at); err != nil {
			t.Fatal(err)
		}
	}
	// An older report must not replace the newer one.
	if err := s.SetAccountLimits("claude:/h/.claude", old, ts.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	recs, err := s.All()
	if err != nil {
		t.Fatal(err)
	}
	if got := recs["1.idle"]; !SameLimits(got.Limits, fresh) || !got.LimitsAt.Equal(ts) {
		t.Errorf("idle session of the account = %+v", got)
	}
	if got := recs["3.other"]; !SameLimits(got.Limits, old) {
		t.Errorf("other account = %+v", got)
	}
	if got := recs["4.legacy"]; !SameLimits(got.Limits, old) {
		t.Errorf("record without account = %+v", got)
	}
	if raw, _, _ := s.Get("1.idle"); !SameLimits(raw.Limits, old) {
		t.Errorf("Get changed the stored record: %+v", raw)
	}
}

func TestLimitsDue(t *testing.T) {
	ts := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	a := []Limit{{Window: "5h", UsedPercent: 10}}
	b := []Limit{{Window: "5h", UsedPercent: 11}}
	if LimitsDue(a, ts, a, ts.Add(30*time.Second)) {
		t.Error("unchanged limits written again within a minute")
	}
	if !LimitsDue(a, ts, a, ts.Add(time.Minute)) || !LimitsDue(a, ts, b, ts) {
		t.Error("due limits not written")
	}
}

func TestAllGivesRecordsWithoutAccountTheDefaultAccount(t *testing.T) {
	ts := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	fixedNow(t, ts)
	t.Setenv("HOME", t.TempDir())
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	fresh := []Limit{{Window: "5h", UsedPercent: 100}}
	// A record written before accounts were kept, with limits but no account.
	if err := s.Annotate("1.old", func(rec *Record) bool {
		rec.Limits = []Limit{{Window: "7d", UsedPercent: 15}}
		return true
	}); err != nil {
		t.Fatal(err)
	}
	if err := s.Annotate("2.none", func(rec *Record) bool { rec.Agent = true; return true }); err != nil {
		t.Fatal(err)
	}
	if err := s.SetAccountLimits(ClaudeAccount(""), fresh, ts); err != nil {
		t.Fatal(err)
	}
	recs, err := s.All()
	if err != nil {
		t.Fatal(err)
	}
	if got := recs["1.old"]; !SameLimits(got.Limits, fresh) || !got.LimitsAt.Equal(ts) {
		t.Errorf("old record = %+v", got)
	}
	if got := recs["2.none"]; got.Limits != nil {
		t.Errorf("record without limits got some: %+v", got)
	}
}
