package screen

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/creack/pty"

	"github.com/jagottsicher/switchboard/internal/vterm"
)

// A hardcopy of screen holds only text. To show a window with its colors, Snapshot attaches a
// display of its own for a moment, which makes screen draw the whole window for it, records what
// screen sends, and turns that into lines with an emulator.
//
// The display must have exactly the size the window has, plus the lines of an always visible
// caption or hardstatus line: screen fits a window to a display that attaches, so any other size
// would resize the agent's terminal. Snapshot reads the size before and checks it afterwards; if
// the window changed after all, it puts the size back, remembers the difference for the session
// and reports ErrResized.

// ErrResized means that a snapshot changed the size of the window, which was put back.
var ErrResized = errors.New("the window changed its size while it was read")

// maxExtraRows is the most lines a display needs beyond the window: a caption and a hardstatus
// line.
const maxExtraRows = 2

// Swappable for tests.
var (
	infoPause          = 50 * time.Millisecond
	snapshotSettle     = 80 * time.Millisecond
	snapshotTimeout    = 1500 * time.Millisecond
	captureGuardWindow = 5 * time.Second
	screenrcFiles      = func() []string {
		var files []string
		if f := os.Getenv("SCREENRC"); f != "" {
			files = append(files, f)
		} else if home, err := os.UserHomeDir(); err == nil {
			files = append(files, filepath.Join(home, ".screenrc"))
		}
		return append(files, "/etc/screenrc", "/etc/screen/screenrc", "/usr/local/etc/screenrc")
	}
)

var (
	extraMu      sync.Mutex
	extraRows    = map[string]int{} // learned lines of captions and hardstatus per session
	snapMu       sync.Map           // session → *sync.Mutex, so that one session is read once at a time
	captureGuard sync.Map           // session → time.Time until which it may still look attached because of capture
)

// CapturedRecently reports whether a colored capture of session id may still show it, or showed
// it recently enough, that an "attached" sighting of it in a screen -ls right now could be that
// capture's own display rather than someone attaching to it by hand. A caller that tracks who
// attached and detached should skip a session while this is true, see capture below.
func CapturedRecently(id string) bool {
	v, ok := captureGuard.Load(id)
	return ok && time.Now().Before(v.(time.Time))
}

// guardCapture marks id as captured from now on, and returns a function to call once the
// capture's display has detached, which extends the guard by captureGuardWindow more: screen may
// take a moment to notice the display left, and the next poll that notices should still not read
// that as a hand-attach followed by a hand-detach.
func guardCapture(id string) func() {
	captureGuard.Store(id, time.Now().Add(snapshotTimeout+captureGuardWindow))
	return func() { captureGuard.Store(id, time.Now().Add(captureGuardWindow)) }
}

var infoSize = regexp.MustCompile(`\(\s*\d+,\s*\d+\)/\(\s*(\d+),\s*(\d+)\)`)

// infoTries is how often queryInfo asks before it gives up on an empty answer.
const infoTries = 5

// queryInfo returns the answer of screen to "info" for a window. Now and then, when displays come
// and go or several queries run at once, screen reports success without any answer. The next
// query gets one, so it is asked again.
func queryInfo(id string, window int) (string, error) {
	for try := 1; ; try++ {
		out, stderr, err := execScreen("", "-S", id, "-p", strconv.Itoa(window), "-Q", "info")
		if err != nil {
			return "", fmt.Errorf("screen -Q info: %v %s", err, strings.TrimSpace(string(stderr)+" "+string(out)))
		}
		if strings.TrimSpace(string(out)) != "" {
			return string(out), nil
		}
		if try == infoTries {
			return "", errors.New("screen -Q info: no answer")
		}
		sleep(infoPause)
	}
}

// WindowSize returns the size of a window.
func WindowSize(id string, window int) (cols, rows int, err error) {
	out, err := queryInfo(id, window)
	if err != nil {
		return 0, 0, err
	}
	m := infoSize.FindStringSubmatch(out)
	if m == nil {
		return 0, 0, fmt.Errorf("screen -Q info: unexpected answer %q", strings.TrimSpace(out))
	}
	cols, _ = strconv.Atoi(m[1])
	rows, _ = strconv.Atoi(m[2])
	if cols < 1 || rows < 1 {
		return 0, 0, fmt.Errorf("screen -Q info: invalid size %dx%d", cols, rows)
	}
	return cols, rows, nil
}

// screenrcRows guesses the lines a display needs beyond the window from the screenrc files: an
// always visible caption and a hardstatus line that takes a line of its own.
func screenrcRows() int {
	rows, _ := screenrcLayout()
	return rows
}

// screenrcTop returns how many of the lines from screenrcRows are above the window: one for a
// hardstatus line that is always on the first line.
func screenrcTop() int {
	_, top := screenrcLayout()
	return top
}

// screenrcLayout returns the lines a display needs beyond the window and how many of them are
// above it.
func screenrcLayout() (rows, top int) {
	caption, hardstatus := 0, 0
	for _, path := range screenrcFiles() {
		f, err := os.Open(path)
		if err != nil {
			continue
		}
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			fields := strings.Fields(sc.Text())
			if len(fields) < 2 || strings.HasPrefix(fields[0], "#") {
				continue
			}
			switch {
			case fields[0] == "caption" && fields[1] == "always":
				caption = 1
			case fields[0] == "caption":
				caption = 0
			case fields[0] == "hardstatus" && fields[1] == "alwayslastline":
				hardstatus, top = 1, 0
			case fields[0] == "hardstatus" && fields[1] == "alwaysfirstline":
				hardstatus, top = 1, 1
			case fields[0] == "hardstatus" && (fields[1] == "lastline" || fields[1] == "firstline" ||
				fields[1] == "ignore" || fields[1] == "alwaysignore" || fields[1] == "on" || fields[1] == "off"):
				hardstatus, top = 0, 0
			}
		}
		f.Close()
	}
	return caption + hardstatus, top
}

func extraFor(id string) int {
	extraMu.Lock()
	defer extraMu.Unlock()
	if n, ok := extraRows[id]; ok {
		return n
	}
	return screenrcRows()
}

// Snapshot returns the visible lines of a window with their colors and attributes as SGR
// sequences.
func Snapshot(id string, window int) ([]string, error) {
	lock, _ := snapMu.LoadOrStore(id, &sync.Mutex{})
	lock.(*sync.Mutex).Lock()
	defer lock.(*sync.Mutex).Unlock()

	cols, rows, err := WindowSize(id, window)
	if err != nil {
		return nil, err
	}
	extra := extraFor(id)
	out, err := capture(id, window, cols, rows+extra)
	if err != nil {
		return nil, err
	}
	if c2, r2, err := WindowSize(id, window); err == nil && (c2 != cols || r2 != rows) {
		// The display left another number of lines to the window than expected: a caption or
		// hardstatus line took them, or there is none after all. Put the size back and remember
		// it. Any other change comes from somebody who attached meanwhile and must stay.
		if taken := rows + extra - r2; c2 == cols && taken >= 0 && taken <= maxExtraRows {
			extraMu.Lock()
			extraRows[id] = taken
			extraMu.Unlock()
			capture(id, window, cols, rows+taken)
		}
		return nil, ErrResized
	}
	s := vterm.New(cols, rows+extra)
	s.Write(out)
	lines := s.Lines()
	// A hardstatus line on top comes before the window; captions are always below it.
	start := min(screenrcTop(), extra, len(lines))
	return lines[start:min(start+rows, len(lines))], nil
}

// Resize gives a window the size cols×rows. A session started detached gets the 80×24 of screen,
// and keeps it until a display attaches; Resize attaches a display of the given size for a
// moment, plus the lines of a caption or hardstatus line, so that screen fits the window to it.
func Resize(id string, window, cols, rows int) error {
	if cols < 1 || rows < 1 {
		return fmt.Errorf("invalid size %dx%d", cols, rows)
	}
	lock, _ := snapMu.LoadOrStore(id, &sync.Mutex{})
	lock.(*sync.Mutex).Lock()
	defer lock.(*sync.Mutex).Unlock()
	if c, r, err := WindowSize(id, window); err == nil && c == cols && r == rows {
		return nil
	}
	_, err := capture(id, window, cols, rows+extraFor(id))
	return err
}

// captureArgs returns the arguments of screen for the display of capture. The session must follow
// -x directly: screen 5 takes it from there only, and with anything else in between it attaches to
// no session and lists them instead.
func captureArgs(id string, window int) []string {
	return []string{"-U", "-x", id, "-p", strconv.Itoa(window)}
}

// capture attaches a display of the given size to the window, records what screen draws for it,
// and detaches the display again.
func capture(id string, window, cols, rows int) ([]byte, error) {
	defer guardCapture(id)()
	path, err := exec.LookPath("screen")
	if err != nil {
		return nil, ErrNotInstalled
	}
	cmd := exec.Command(path, captureArgs(id, window)...)
	env := AttachEnv()
	for i, e := range env {
		if strings.HasPrefix(e, "TERM=") {
			env[i] = ""
		}
	}
	cmd.Env = append(env, "TERM=xterm-256color")
	ptmx, err := pty.StartWithSize(cmd, &pty.Winsize{Cols: uint16(cols), Rows: uint16(rows)})
	if err != nil {
		return nil, err
	}
	defer ptmx.Close()
	type chunk struct {
		data []byte
		err  error
	}
	chunks := make(chan chunk, 64)
	// stop ends the reader once nobody takes its chunks any more; it ends at the latest when
	// ptmx is closed.
	stop := make(chan struct{})
	defer close(stop)
	go func() {
		buf := make([]byte, 64<<10)
		for {
			n, err := ptmx.Read(buf)
			select {
			case chunks <- chunk{append([]byte(nil), buf[:n]...), err}:
			case <-stop:
				return
			}
			if err != nil {
				return
			}
		}
	}()
	var out []byte
	exited := false
	deadline := time.After(snapshotTimeout)
	settle := time.NewTimer(snapshotTimeout)
	defer settle.Stop()
read:
	for {
		select {
		case c := <-chunks:
			out = append(out, c.data...)
			if c.err != nil {
				exited = true
				break read
			}
			settle.Reset(snapshotSettle)
		case <-settle.C:
			break read
		case <-deadline:
			break read
		}
	}
	// Hanging up the display detaches it; the session keeps running.
	cmd.Process.Signal(syscall.SIGHUP)
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case <-done:
	case <-time.After(time.Second):
		cmd.Process.Kill()
		<-done
	}
	if exited {
		// An attached display stays until it is hung up. A screen that ends on its own did not
		// attach, and what it printed is a complaint, not the window.
		return nil, fmt.Errorf("screen did not attach to %s: %s", id, firstLine(out))
	}
	if len(out) == 0 {
		return nil, errors.New("screen drew nothing for the display")
	}
	return out, nil
}

// firstLine returns the first line of what screen printed that is not empty, for an error.
func firstLine(out []byte) string {
	for _, l := range strings.Split(string(out), "\n") {
		if l = strings.TrimSpace(l); l != "" {
			return l
		}
	}
	return "no output"
}

// forgetGone drops what was learned about sessions that are no longer listed, so that the
// tables do not grow with every session ever read. A session that is being read keeps its lock.
func forgetGone(alive map[string]bool) {
	extraMu.Lock()
	for id := range extraRows {
		if !alive[id] {
			delete(extraRows, id)
		}
	}
	extraMu.Unlock()
	snapMu.Range(func(key, value any) bool {
		id, mu := key.(string), value.(*sync.Mutex)
		if !alive[id] && mu.TryLock() {
			snapMu.Delete(id)
			mu.Unlock()
		}
		return true
	})
}
