package state

import (
	"errors"
	"slices"
	"testing"
	"time"
)

// fakeProcesses replaces the start of every process, by PID, until the test ends.
func fakeProcesses(t *testing.T, start map[string]string) {
	t.Helper()
	orig := processStart
	t.Cleanup(func() { processStart = orig })
	processStart = func(pid string) string { return start[pid] }
}

// syncIDs records ids as the running sessions and returns the renames that were followed.
func syncIDs(t *testing.T, dir string, ids ...string) []Rename {
	t.Helper()
	var got []Rename
	err := SyncSessions(dir, ids, func() ([]string, error) { return ids, nil },
		func(r []Rename, _ []string) error { got = r; return nil })
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestSessionKeepsItsFilesWhenRenamed(t *testing.T) {
	fakeProcesses(t, map[string]string{"1": "a", "2": "b"})
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if r := syncIDs(t, s.Dir(), "1.api", "2.web"); len(r) != 0 {
		t.Errorf("new sessions count as renamed: %v", r)
	}
	s.Update("1.api", func(r *Record) { r.Message = "hello" })
	if r := syncIDs(t, s.Dir(), "1.gateway", "2.web"); !slices.Equal(r, []Rename{{"1.api", "1.gateway"}}) {
		t.Errorf("renames %v", r)
	}
	if r := syncIDs(t, s.Dir(), "1.gateway", "2.web"); len(r) != 0 {
		t.Errorf("followed twice: %v", r)
	}
	// A hook goes on reporting under the old ID.
	rec, err := s.Update("1.api", func(r *Record) { r.Status = StatusWorking })
	if err != nil || rec.Session != "1.gateway" || rec.Message != "hello" {
		t.Errorf("record %+v, %v", rec, err)
	}
	s.SetActivity("1.gateway", Activity{Hash: "x"})
	s.MarkUsed("1.gateway", time.Now())
	// Neither a listing from after nor one from before the rename removes the files.
	for _, id := range []string{"1.gateway", "1.api"} {
		if err := s.Prune(map[string]bool{id: true, "2.web": true}, time.Time{}); err != nil {
			t.Fatal(err)
		}
	}
	all, err := s.All()
	if got := all["1.gateway"]; err != nil || len(all) != 1 || got.Status != StatusWorking {
		t.Errorf("all %v, %v", all, err)
	}
	// Once more, and back to the first name.
	syncIDs(t, s.Dir(), "1.third", "2.web")
	if got := SessionIDs(s.Dir(), "1.api"); !slices.Equal(got, []string{"1.api", "1.gateway", "1.third"}) {
		t.Errorf("IDs %v", got)
	}
	syncIDs(t, s.Dir(), "1.api", "2.web")
	if got := s.Current("1.gateway"); got != "1.api" {
		t.Errorf("current %q", got)
	}
	if rec, ok, _ := s.Get("1.api"); !ok || rec.Message != "hello" {
		t.Errorf("record after renaming back: %+v", rec)
	}
}

// TestPIDUsedAgain: a new session with the PID of one that ended is not that one renamed.
func TestPIDUsedAgain(t *testing.T) {
	start := map[string]string{"1": "a"}
	fakeProcesses(t, start)
	dir := t.TempDir()
	syncIDs(t, dir, "1.api")
	syncIDs(t, dir, "1.gateway")
	start["1"] = "b"
	// Even before the next listing, and under any name.
	for _, id := range []string{"1.api", "1.other"} {
		if got := CurrentSession(dir, id); got != id {
			t.Errorf("%s counts as %s", id, got)
		}
	}
	if r := syncIDs(t, dir, "1.gateway"); len(r) != 0 || SessionKey(dir, "1.gateway") != "1.gateway" {
		t.Errorf("renames %v, key %q", r, SessionKey(dir, "1.gateway"))
	}
	delete(start, "1")
	syncIDs(t, dir)
	if n := readNames(dir); len(n) != 0 {
		t.Errorf("an ended session stayed: %v", n)
	}
}

// TestSessionRenamedBeforeItWasSeen: $STY of its processes has a name nobody ever listed.
func TestSessionRenamedBeforeItWasSeen(t *testing.T) {
	fakeProcesses(t, map[string]string{"1": "a"})
	dir := t.TempDir()
	syncIDs(t, dir, "1.gateway")
	if got := CurrentSession(dir, "1.api"); got != "1.gateway" {
		t.Errorf("current %q", got)
	}
}

func TestSyncSessionsRetriesAndRelists(t *testing.T) {
	fakeProcesses(t, map[string]string{"1": "a"})
	dir := t.TempDir()
	syncIDs(t, dir, "1.api")
	fail := errors.New("teams.toml is damaged")
	now := func() ([]string, error) { return []string{"1.gateway"}, nil }
	err := SyncSessions(dir, []string{"1.gateway"}, now, func([]Rename, []string) error { return fail })
	if !errors.Is(err, fail) || CurrentSession(dir, "1.api") != "1.gateway" {
		t.Errorf("%v, current %q", err, CurrentSession(dir, "1.api"))
	}
	if r := syncIDs(t, dir, "1.gateway"); !slices.Equal(r, []Rename{{"1.api", "1.gateway"}}) {
		t.Errorf("not tried again: %v", r)
	}
	// A listing from before the rename, recorded after it, changes nothing.
	err = SyncSessions(dir, []string{"1.api"}, now, func(r []Rename, _ []string) error { return fail })
	if err != nil || CurrentSession(dir, "1.api") != "1.gateway" {
		t.Errorf("old listing: %v, current %q", err, CurrentSession(dir, "1.api"))
	}
}

func TestProcessStart(t *testing.T) {
	if a, b := processStart("1"), processStart("1"); a == "" || a != b {
		t.Errorf("start of process 1: %q, %q", a, b)
	}
	if s := psStart("1"); s == "" {
		t.Error("ps does not tell the start of process 1")
	}
	if s := processStart("999999999"); s != "" {
		t.Errorf("start of no process: %q", s)
	}
}
