package screen

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// A program in a window can switch on mouse tracking. screen keeps that per window and switches
// it on in the terminal of everyone who attaches. If the program ends or crashes without
// switching it off, every mouse movement then reaches the window as text such as "35;28;55M".
// ToggleMouse switches it from outside: screen runs printf with its output connected to the
// window, so the escape sequence goes through screen's emulator like output of the program,
// and the program itself receives nothing.

// mouseOff switches off every mouse tracking mode and the extended encodings.
const mouseOff = `\033[?1000l\033[?1002l\033[?1003l\033[?1005l\033[?1006l\033[?1015l`

// mouseOn switches on tracking of clicks and drags with the SGR encoding.
const mouseOn = `\033[?1000h\033[?1002h\033[?1006h`

// Swappable for tests.
var mouseSettle = 50 * time.Millisecond

// MouseTracking reports whether mouse tracking is on in a window.
func MouseTracking(id string, window int) (bool, error) {
	out, stderr, err := execScreen("", "-S", id, "-p", strconv.Itoa(window), "-Q", "info")
	if err != nil {
		return false, fmt.Errorf("screen -Q info: %v %s", err, strings.TrimSpace(string(stderr)+" "+string(out)))
	}
	for _, f := range strings.Fields(string(out)) {
		if f == "mouse" {
			return true, nil
		}
	}
	return false, nil
}

// SetMouseTracking switches mouse tracking in a window on or off and waits until screen shows
// the new state.
func SetMouseTracking(id string, window int, on bool) error {
	seq := mouseOff
	if on {
		seq = mouseOn
	}
	if err := run("", "-S", id, "-p", strconv.Itoa(window), "-X", "exec", "...", "printf", seq); err != nil {
		return err
	}
	// Up to 3 s: on a busy machine, screen takes a while to run the printf.
	for range 60 {
		if got, err := MouseTracking(id, window); err == nil && got == on {
			return nil
		}
		sleep(mouseSettle)
	}
	if !on {
		return fmt.Errorf("the program in window %d of %s switches mouse tracking on again by itself; "+
			"stop it there, for Claude Code by starting it with CLAUDE_CODE_DISABLE_MOUSE=1", window, id)
	}
	return fmt.Errorf("mouse tracking in window %d of %s did not change", window, id)
}

// ToggleMouse switches mouse tracking in a window off if it is on, and on if it is off, and
// returns the new state.
func ToggleMouse(id string, window int) (bool, error) {
	on, err := MouseTracking(id, window)
	if err != nil {
		return false, err
	}
	return !on, SetMouseTracking(id, window, !on)
}
