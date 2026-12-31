package state

import (
	"os"
	"strconv"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	// The tests use IDs such as 1.api, whose processes may well run on this machine.
	SessionRuns = func(string) bool { return false }
	os.Exit(m.Run())
}

var realSessionRuns = SessionRuns

// Another version of switchboard may know sessions that this one does not list.
func TestPruneKeepsWhatStillRuns(t *testing.T) {
	SessionRuns = realSessionRuns
	t.Cleanup(func() { SessionRuns = func(string) bool { return false } })
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	mine := strconv.Itoa(os.Getpid()) + ".mine"
	for _, id := range []string{mine, "999999999.gone"} {
		if _, err := s.Update(id, func(r *Record) { r.Agent = true }); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Prune(map[string]bool{}, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	recs, _ := s.All()
	if _, ok := recs[mine]; !ok || len(recs) != 1 {
		t.Errorf("after Prune: %v", recs)
	}
}
