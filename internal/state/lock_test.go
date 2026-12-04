package state

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

// A lock file removed by its holder must not leave two holders: one waiting on the old file and
// one on the new file.
func TestLockFileSurvivesRemovalByHolder(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x.lock")
	unlock, err := lockFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	inside := 0
	maxInside := 0
	var wg sync.WaitGroup
	hold := func() {
		wg.Add(1)
		go func() {
			defer wg.Done()
			u, err := lockFile(path)
			if err != nil {
				t.Error(err)
				return
			}
			mu.Lock()
			inside++
			maxInside = max(maxInside, inside)
			mu.Unlock()
			time.Sleep(100 * time.Millisecond)
			mu.Lock()
			inside--
			mu.Unlock()
			u()
		}()
	}
	hold()
	time.Sleep(50 * time.Millisecond) // the first waits on the old file now
	os.Remove(path)
	unlock()
	time.Sleep(10 * time.Millisecond)
	hold() // the second opens the new file
	wg.Wait()
	if maxInside > 1 {
		t.Errorf("%d holders at the same time", maxInside)
	}
}

// Updating keeps a record that cannot be read for now and only starts over on a damaged one.
func TestUpdateKeepsUnreadableRecord(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads every file")
	}
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Update("1.a", func(r *Record) { r.Status = StatusWaiting; r.Message = "keep" }); err != nil {
		t.Fatal(err)
	}
	os.Chmod(s.recordPath("1.a"), 0)
	if _, err := s.Update("1.a", func(r *Record) { r.Status = StatusWorking }); err == nil {
		t.Error("an unreadable record was overwritten")
	}
	os.Chmod(s.recordPath("1.a"), 0o600)
	if rec, _, _ := s.Get("1.a"); rec.Message != "keep" {
		t.Errorf("record lost: %+v", rec)
	}
	os.WriteFile(s.recordPath("1.a"), []byte("{broken"), 0o600)
	if rec, err := s.Update("1.a", func(r *Record) { r.Status = StatusIdle }); err != nil || rec.Status != StatusIdle {
		t.Errorf("damaged record: %v %+v", err, rec)
	}
}

// Prune removes the send locks of sessions that ended and keeps the others.
func TestPruneRemovesSendLocks(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(s.dir, "send")
	os.MkdirAll(dir, 0o700)
	for _, n := range []string{"1.gone.lock", "2.alive.lock", "3.new%20one.lock"} {
		os.WriteFile(filepath.Join(dir, n), nil, 0o600)
	}
	old := time.Now().Add(-time.Hour)
	os.Chtimes(filepath.Join(dir, "1.gone.lock"), old, old)
	os.Chtimes(filepath.Join(dir, "2.alive.lock"), old, old)
	if err := s.Prune(map[string]bool{"2.alive": true}, time.Now().Add(-time.Minute)); err != nil {
		t.Fatal(err)
	}
	for n, want := range map[string]bool{"1.gone.lock": false, "2.alive.lock": true, "3.new%20one.lock": true} {
		_, err := os.Stat(filepath.Join(dir, n))
		if got := err == nil; got != want {
			t.Errorf("%s exists = %v, want %v", n, got, want)
		}
	}
}
