package host

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/jagottsicher/switchboard/internal/sessions"
)

// TestObserveInBackground checks that one-off lists record the sessions before they return, while
// processes that list again and again record them in the background, one observation at a time.
func TestObserveInBackground(t *testing.T) {
	var calls atomic.Int32
	release := make(chan struct{})
	old := observeSessions
	t.Cleanup(func() { observeSessions = old })

	observeSessions = func(string, []sessions.Info) error { calls.Add(1); return nil }
	observe(t.TempDir(), nil, false, false)
	if calls.Load() != 1 {
		t.Fatalf("without ObserveInBackground, observe must record before it returns; calls = %d", calls.Load())
	}

	calls.Store(0)
	observeSessions = func(string, []sessions.Info) error { calls.Add(1); <-release; return nil }
	dir := t.TempDir()
	observe(dir, nil, false, true) // returns while the observation hangs
	waitObserved(t, func() bool { return calls.Load() == 1 })
	observe(dir, nil, false, true) // skipped: one is still running
	observe(dir, nil, false, true)
	close(release)
	waitObserved(t, func() bool { return !observeRunning() })
	if calls.Load() != 1 {
		t.Fatalf("observations while one runs must be skipped; calls = %d", calls.Load())
	}
	observe(dir, nil, false, true)
	waitObserved(t, func() bool { return calls.Load() == 2 && !observeRunning() })
}

func waitObserved(t *testing.T, ok func() bool) {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(time.Millisecond) {
		if ok() {
			return
		}
	}
	t.Fatal("timed out")
}

// TestWaitObservations: a process about to end waits for the recording that runs in the
// background, but not longer than it says.
func TestWaitObservations(t *testing.T) {
	release := make(chan struct{})
	old := observeSessions
	t.Cleanup(func() { observeSessions = old })
	observeSessions = func(string, []sessions.Info) error { <-release; return nil }

	if !WaitObservations(time.Second) {
		t.Fatal("waiting with nothing running must return at once")
	}
	observe(t.TempDir(), nil, false, true)
	if WaitObservations(20 * time.Millisecond) {
		t.Fatal("the recording still runs, yet the wait reports it finished")
	}
	go func() {
		time.Sleep(20 * time.Millisecond)
		close(release)
	}()
	if !WaitObservations(5 * time.Second) {
		t.Fatal("the recording finished, yet the wait timed out")
	}
}

func observeRunning() bool {
	observeMu.Lock()
	defer observeMu.Unlock()
	return observeDone != nil
}
