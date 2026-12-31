package screen

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/jagottsicher/switchboard/internal/state"
)

// newTimeout limits how long New waits for the new session to appear in `screen -ls`.
var newTimeout = 2 * time.Second

// AttachArgs returns the arguments for attaching to session id. It always uses `screen -x`
// (share), never `-D -r` (take the session away from other clients).
func AttachArgs(id string) []string {
	return []string{"screen", "-x", id}
}

// fitScript attaches the terminal it runs on to session $1 and fits the window shown there to it.
//
// screen itself fits a window to a display that attaches only while no other display shows it.
// With one more, such as a forgotten terminal or the short-lived display of a colored preview, the
// window keeps its old size, also after that display is gone. "fit" sets the size regardless, and
// needs an attached display, so it runs beside screen -x. It is repeated because nothing tells
// when the attach is through; for a window that has the size already it does nothing. screen finds
// the display by the terminal on stdin of "screen -X", which must be the real one: with /dev/tty
// it would take the display that attached last. Once the attach has ended, so do the repeats.
const fitScript = `exec 3<&0; ` +
	`(for i in 1 2 3 4 5; do sleep 0.3; kill -0 $$ || exit; screen -S "$1" -X fit; done) <&3 >/dev/null 2>&1 & ` +
	`exec 3<&-; exec screen -x "$1"`

// FitAttachArgs is AttachArgs for a terminal that the window is fitted to, whoever else is
// attached. The others stay attached and see the window in its new size.
func FitAttachArgs(id string) []string {
	return []string{"sh", "-c", fitScript, "sh", id}
}

// WaitDetached waits until no display is attached to session id, at most for limit. It bridges
// the moment a colored preview is attached, during which screen would not fit the window to a
// display that joins.
func WaitDetached(id string, limit time.Duration) {
	deadline := time.Now().Add(limit)
	for {
		list, err := List()
		if err != nil {
			return
		}
		attached := false
		for _, s := range list {
			if s.ID == id {
				attached = s.State != StateDetached
			}
		}
		if !attached || time.Now().After(deadline) {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// AttachEnv returns the environment for the screen process when attaching. STY is removed so
// that screen also starts from inside a screen session instead of talking to the outer one.
func AttachEnv() []string {
	env := os.Environ()
	out := env[:0:0]
	for _, e := range env {
		if !strings.HasPrefix(e, "STY=") {
			out = append(out, e)
		}
	}
	return out
}

// AttachCommand builds the command for attaching, using the caller's terminal.
func AttachCommand(id string) *exec.Cmd {
	args := AttachArgs(id)
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Env = AttachEnv()
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd
}

// InsideScreen reports whether the current process runs inside a screen session itself.
func InsideScreen() bool {
	return os.Getenv("STY") != ""
}

// ValidateName checks a name for a new session. A dot separates PID and name in screen IDs,
// digits only would be confused with a PID, and whitespace makes addressing awkward.
// MaxNameLength is the longest session name screen accepts, in bytes.
const MaxNameLength = 80

func ValidateName(name string) error {
	switch {
	case name == "":
		return fmt.Errorf("the session name must not be empty")
	case strings.ContainsAny(name, ". \t\n/"):
		return fmt.Errorf("the session name %q must not contain dots, whitespace or slashes", name)
	case len(name) > MaxNameLength:
		return fmt.Errorf("the session name %q is longer than screen allows (%d bytes)", name, MaxNameLength)
	}
	if _, err := strconv.Atoi(name); err == nil {
		return fmt.Errorf("the session name %q must not consist of digits only", name)
	}
	return nil
}

// defaultHistory is the scrollback buffer size, in lines, for sessions started with New. screen's
// own default is only 100 lines, too little to scroll back through a run of any length.
const defaultHistory = 1000

// NameTakenError means that a session of that name already runs.
type NameTakenError struct {
	Name, ID string
}

func (e *NameTakenError) Error() string {
	return fmt.Sprintf("a session named %q already exists (%s)", e.Name, e.ID)
}

// lockStart takes the lock that New holds while it starts a session, and returns the function
// that releases it. Without a state directory, starts are not serialized.
var lockStart = func() func() {
	dir, err := state.DefaultDir()
	if err != nil || os.MkdirAll(dir, 0o700) != nil {
		return func() {}
	}
	unlock, err := state.LockFile(filepath.Join(dir, "start.lock"))
	if err != nil {
		return func() {}
	}
	return unlock
}

// New starts command in a new, detached session name in directory dir and returns the new
// session. A name that is already in use is rejected.
func New(name, dir string, command []string) (Session, error) {
	if err := ValidateName(name); err != nil {
		return Session{}, err
	}
	if len(command) == 0 {
		return Session{}, fmt.Errorf("no command given")
	}
	// Two starts of the same name at the same time would both find it free and then both
	// take the first new session of that name, so the check and the start go one at a time.
	defer lockStart()()
	before, err := List()
	if err != nil {
		return Session{}, err
	}
	known := map[string]bool{}
	for _, s := range before {
		if s.Name == name && s.State != StateDead {
			return Session{}, &NameTakenError{Name: name, ID: s.ID}
		}
		known[s.ID] = true
	}

	args := append([]string{"-h", strconv.Itoa(defaultHistory), "-dmS", name}, command...)
	if err := run(dir, args...); err != nil {
		return Session{}, err
	}

	deadline := time.Now().Add(newTimeout)
	for {
		sessions, err := List()
		if err == nil {
			for _, s := range sessions {
				if s.Name == name && !known[s.ID] {
					return s, nil
				}
			}
		}
		if time.Now().After(deadline) {
			return Session{}, fmt.Errorf("session %q did not appear in screen -ls after starting "+
				"(did the command exit immediately?)", name)
		}
		sleep(50 * time.Millisecond)
	}
}

// Wipe says how to remove a session that has ended but is still listed.
func (s Session) Wipe() string {
	if s.Backend == "" {
		return "is dead; screen -wipe removes it"
	}
	return "has ended; close its pane in " + s.Backend + " to remove it"
}
