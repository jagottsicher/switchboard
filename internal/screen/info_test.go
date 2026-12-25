package screen

import (
	"testing"
	"time"
)

func TestInfoIsAskedAgainAfterAnEmptyAnswer(t *testing.T) {
	origExec, origPause := execScreen, infoPause
	t.Cleanup(func() { execScreen, infoPause = origExec, origPause })
	infoPause = time.Millisecond
	calls, empty := 0, 2
	execScreen = func(string, ...string) ([]byte, []byte, error) {
		calls++
		if calls <= empty {
			return nil, nil, nil
		}
		return []byte("(1,2)/(80,24)+1000 +(+)flow UTF-8 mouse 0(sh)"), nil, nil
	}
	if cols, rows, err := WindowSize("1.a", 0); err != nil || cols != 80 || rows != 24 || calls != 3 {
		t.Errorf("WindowSize = %dx%d, %v after %d calls", cols, rows, err, calls)
	}
	calls = 0
	if on, err := MouseTracking("1.a", 0); err != nil || !on {
		t.Errorf("MouseTracking = %v, %v", on, err)
	}
	calls, empty = 0, 100
	if _, _, err := WindowSize("1.a", 0); err == nil || calls != infoTries {
		t.Errorf("no answer at all: %v after %d calls", err, calls)
	}
}
