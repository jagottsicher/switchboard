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
	observe(t.TempDir(), nil, false)
	if calls.Load() != 1 {
		t.Fatalf("without ObserveInBackground, observe must record before it returns; calls = %d", calls.Load())
	}

	calls.Store(0)
	observeSessions = func(string, []sessions.Info) error { calls.Add(1); <-release; return nil }
	dir := t.TempDir()
	observe(dir, nil, true) // returns while the observation hangs
	waitObserved(t, func() bool { return calls.Load() == 1 })
	observe(dir, nil, true) // skipped: one is still running
	observe(dir, nil, true)
	close(release)
	waitObserved(t, func() bool { return !observing.Load() })
	if calls.Load() != 1 {
		t.Fatalf("observations while one runs must be skipped; calls = %d", calls.Load())
	}
	observe(dir, nil, true)
	waitObserved(t, func() bool { return calls.Load() == 2 && !observing.Load() })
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
