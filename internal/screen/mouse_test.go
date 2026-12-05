package screen

import (
	"slices"
	"testing"
	"time"
)

// fakeScreen stands for screen with one window: exec runs printf only if no earlier exec is
// still unreaped, as screen does, and -Q info reports the mouse state.
type fakeScreen struct {
	mouse   bool
	busy    int // polls until the last exec is reaped
	execs   int
	dropped int
}

func (f *fakeScreen) install(t *testing.T, reapAfter int) {
	t.Helper()
	origExec, origSleep := execScreen, sleep
	execScreen = func(_ string, args ...string) ([]byte, []byte, error) {
		switch {
		case slices.Contains(args, "exec"):
			f.execs++
			if f.busy > 0 {
				f.dropped++
				return nil, nil, nil
			}
			f.busy = reapAfter
			seq := args[len(args)-1]
			f.mouse = seq == mouseOn
		case slices.Contains(args, "info"):
			if f.busy > 0 {
				f.busy--
			}
			if f.mouse {
				return []byte("(1,1)/(80,24)+100 +flow UTF-8 mouse 0(sh)\n"), nil, nil
			}
			return []byte("(1,1)/(80,24)+100 +flow UTF-8 0(sh)\n"), nil, nil
		}
		return nil, nil, nil
	}
	sleep = func(time.Duration) {}
	t.Cleanup(func() { execScreen, sleep = origExec, origSleep })
}

// A toggle right after another one is dropped by screen while the first printf is not reaped;
// it is sent again until it takes effect.
func TestToggleMouseRightAfterAnotherIsNotLost(t *testing.T) {
	f := &fakeScreen{mouse: true}
	f.install(t, mousePolls+5)
	on, err := ToggleMouse("1.a", 0)
	if err != nil || on || f.mouse {
		t.Fatalf("first toggle: %v %v, mouse %v", on, err, f.mouse)
	}
	on, err = ToggleMouse("1.a", 0)
	if err != nil || !on || !f.mouse {
		t.Fatalf("second toggle: %v %v, mouse %v", on, err, f.mouse)
	}
	if f.dropped == 0 {
		t.Error("the test did not drop an exec as screen does")
	}
}

func TestSetMouseTrackingGivesUp(t *testing.T) {
	f := &fakeScreen{}
	f.install(t, 1<<30) // never reaped: every further exec is dropped
	f.busy = 1 << 30
	if err := SetMouseTracking("1.a", 0, true); err == nil {
		t.Fatal("no error although the state never changed")
	}
	if f.execs != mouseSends {
		t.Errorf("%d execs, want %d", f.execs, mouseSends)
	}
}
