// Package screen wraps all calls to GNU screen: listing sessions, reading screen contents
// (hardcopy), typing text (stuff), attaching (screen -x) and starting new sessions.
//
// The parser for `screen -ls` is derived from internal/multiplex/screen.go in the project
// breakthrough (Apache-2.0, same author). Unlike the original, lines are split at tabs because
// screen session names may contain spaces.
package screen

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jagottsicher/switchboard/internal/state"
)

// State is the state of a session as reported by `screen -ls`.
type State string

// Possible session states.
const (
	StateAttached State = "attached"
	StateDetached State = "detached"
	StateDead     State = "dead"
	StateUnknown  State = "unknown"
)

// Session describes a screen session.
type Session struct {
	// ID is the full identifier "<pid>.<name>" as printed by screen. Every call to screen uses
	// this ID, because screen resolves bare names loosely.
	ID    string `json:"id"`
	PID   int    `json:"pid"`
	Name  string `json:"name"`
	State State  `json:"state"`
	// Multi is set when the session runs in multiuser mode.
	Multi bool `json:"multi,omitempty"`
	// Backend names what the session runs in, if it is not screen, such as "tmux".
	Backend string `json:"backend,omitempty"`
	// Where is the place of a tmux pane now, as SESSION:WINDOW.PANE. It is only shown: the numbers
	// change when windows are moved or closed, so it names nothing for good. For a terminal of
	// herdr-core, it is its address, which stays.
	Where string `json:"where,omitempty"`
	// Server is the PID of the tmux server of the pane, or of what holds the terminal of herdr-core,
	// Group the name of its tmux session, and Socket the path at which the server is reached.
	Server int    `json:"-"`
	Group  string `json:"-"`
	Socket string `json:"-"`
	// Reported is what the program itself tells what the session runs in, if that takes such reports.
	Reported *Reported `json:"reported,omitempty"`
	// Keep is set for a terminal of herdr-core that it opens again by itself after its program was lost.
	Keep bool `json:"-"`
}

// Reported is the status a program reports about itself, as the Program Status Protocol has it: State
// is idle, working, done, blocked or error, and Kind what it is blocked by.
type Reported struct {
	App     string `json:"app,omitempty"`
	State   string `json:"state"`
	Kind    string `json:"kind,omitempty"`
	Message string `json:"message,omitempty"`
}

// Place says where the session runs and whether somebody is attached to it, for lists: "detached" for
// screen, "tmux work:2.1 detached" for a pane.
func (s Session) Place() string {
	place := string(s.State)
	if s.Backend == "herdr-core" && s.State == StateDetached {
		place = "" // it does not tell whether somebody is attached
	}
	if s.Backend != "" {
		place = strings.Join(strings.Fields(s.Backend+" "+s.Where+" "+place), " ")
	}
	return place
}

// ErrNotInstalled reports that the screen binary was not found.
var ErrNotInstalled = errors.New("screen is not installed or not in PATH")

// screenTimeout bounds every call to screen that is not an attach. A screen server handles one
// thing at a time, and one that is stuck makes every client that talks to it wait forever, also
// `screen -ls`, which asks every session. Variable so that tests can shorten it.
var screenTimeout = 10 * time.Second

var versionNumber = regexp.MustCompile(`(\d+)\.(\d+)`)

// Usable reports whether a screen is installed that is new enough: version 4.1 brought the queries
// that switchboard needs.
func Usable() bool {
	out, _, err := execScreen("", "-v") // exits with an error status in some versions
	if errors.Is(err, ErrNotInstalled) {
		return false
	}
	m := versionNumber.FindSubmatch(out)
	if m == nil {
		return true
	}
	major, _ := strconv.Atoi(string(m[1]))
	minor, _ := strconv.Atoi(string(m[2]))
	return major > 4 || (major == 4 && minor >= 1)
}

// ErrNoAnswer reports that screen did not finish within screenTimeout.
var ErrNoAnswer = errors.New("screen did not answer; a screen session may be stuck")

// execScreen runs screen with args in directory dir and stops it after screenTimeout. It is a
// package variable so that unit tests can run without screen.
//
// Once in a while, screen never answers a query (-Q) although the session is well, when a display
// attaches or detaches at the same moment. Queries change nothing, so they are asked again after a
// fifth of the time instead of waiting for all of it.
var execScreen = func(dir string, args ...string) (stdout, stderr []byte, err error) {
	limits := []time.Duration{screenTimeout}
	if slices.Contains(args, "-Q") {
		limits = []time.Duration{screenTimeout / 5, screenTimeout / 5, screenTimeout - 2*(screenTimeout/5)}
	}
	for _, limit := range limits {
		if stdout, stderr, err = execOnce(dir, limit, args); !errors.Is(err, ErrNoAnswer) {
			return stdout, stderr, err
		}
	}
	return stdout, stderr, fmt.Errorf("%w (screen %s ran longer than %s)", ErrNoAnswer, strings.Join(args, " "), screenTimeout)
}

// execOnce runs screen once and returns ErrNoAnswer if it took longer than limit.
func execOnce(dir string, limit time.Duration, args []string) (stdout, stderr []byte, err error) {
	path, err := exec.LookPath("screen")
	if err != nil {
		return nil, nil, ErrNotInstalled
	}
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Dir = dir
	cmd.Env = state.ServerEnv() // a session outlives the terminal it is started in
	if abs, err := filepath.Abs(dir); dir != "" && err == nil {
		cmd.Env = append(cmd.Env, "PWD="+abs) // exec sets it only for an environment it is not given
	}
	cmd.WaitDelay = time.Second
	var out, errOut bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	err = cmd.Run()
	if ctx.Err() != nil {
		err = ErrNoAnswer
	}
	return out.Bytes(), errOut.Bytes(), err
}

// run executes screen and turns a failure into an error that includes screen's output.
func run(dir string, args ...string) error {
	stdout, stderr, err := execScreen(dir, args...)
	if err == nil {
		return nil
	}
	if errors.Is(err, ErrNotInstalled) || errors.Is(err, ErrNoAnswer) {
		return err
	}
	msg := strings.TrimSpace(string(stderr) + " " + string(stdout))
	if msg == "" {
		return fmt.Errorf("screen %s: %w", strings.Join(args, " "), err)
	}
	return fmt.Errorf("screen %s: %s", strings.Join(args, " "), msg)
}

// List returns all screen sessions of the current user.
//
// `screen -ls` often exits with a non-zero code even on success, so only its output counts. If the
// output contains neither a session nor "No Sockets found", something went wrong (for example a
// missing socket directory or one with the wrong mode), and the message is returned as an error
// instead of pretending there are no sessions.
func List() ([]Session, error) {
	stdout, stderr, err := execScreen("", "-ls")
	if errors.Is(err, ErrNotInstalled) {
		return nil, err
	}
	var exitErr *exec.ExitError
	if err != nil && !errors.As(err, &exitErr) {
		return nil, fmt.Errorf("screen -ls: %w", err)
	}
	sessions, ok := parseList(string(stdout))
	if !ok {
		msg := strings.TrimSpace(string(stdout) + "\n" + string(stderr))
		return nil, fmt.Errorf("unexpected output from screen -ls: %s", msg)
	}
	alive := make(map[string]bool, len(sessions))
	for _, s := range sessions {
		alive[s.ID] = true
	}
	forgetGone(alive)
	return sessions, nil
}

// parseList parses the output of `screen -ls`. ok is false if the output contains neither
// sessions nor the message "No Sockets found". The sockets of running queries are left out.
func parseList(text string) (sessions []Session, ok bool) {
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.HasPrefix(line, "No Sockets found") {
			ok = true
			continue
		}
		if s, found := parseLine(line); found {
			sessions = append(sessions, s)
			ok = true
		} else if isForeignEntry(line) {
			ok = true
		}
	}
	return withoutQuerySockets(sessions), ok
}

// ParseList parses the output of `screen -ls`, for instance of another host. ok is false if it is
// no list of sessions.
func ParseList(text string) (sessions []Session, ok bool) { return parseList(text) }

// isForeignEntry recognizes a line such as "\tstate\t(Remote or dead)": screen on macOS lists
// every entry of its socket directory that is not a socket this way, without a PID. Such an
// entry is no session, but the output is still a valid list.
func isForeignEntry(line string) bool {
	if !strings.HasPrefix(line, "\t") {
		return false
	}
	fields := strings.Split(strings.TrimPrefix(line, "\t"), "\t")
	last := strings.ToLower(strings.TrimSpace(fields[len(fields)-1]))
	return len(fields) >= 2 && fields[0] != "" && last == "(remote or dead)"
}

// withoutQuerySockets removes the sockets that `screen -Q` creates for the answer. While a query
// runs, screen lists its socket like a session, as "<pid>.<name>-queryA" next to the session
// "<pid>.<name>" itself. Sending that socket commands as if it were a session fills it up, so that
// the session can no longer deliver its answer and stops responding to anyone.
func withoutQuerySockets(sessions []Session) []Session {
	ids := make(map[string]bool, len(sessions))
	for _, s := range sessions {
		ids[s.ID] = true
	}
	out := sessions[:0]
	for _, s := range sessions {
		if isQuerySocket(s.ID, ids) {
			continue
		}
		out = append(out, s)
	}
	return out
}

// isQuerySocket reports whether id is the query socket of another session in ids.
func isQuerySocket(id string, ids map[string]bool) bool {
	i := strings.LastIndex(id, "-query")
	if i < 0 || len(id) != i+len("-query")+1 {
		return false
	}
	if c := id[len(id)-1]; c < 'A' || c > 'Z' {
		return false
	}
	return ids[id[:i]]
}

// parseLine recognizes a session line such as "\t12345.name\t(11/27/26 10:00:00)\t(Detached)".
// The timestamp column is optional and ignored; the last parenthesized field holds the state.
func parseLine(line string) (Session, bool) {
	if !strings.HasPrefix(line, "\t") {
		return Session{}, false
	}
	fields := strings.Split(strings.TrimPrefix(line, "\t"), "\t")
	if len(fields) < 2 {
		return Session{}, false
	}
	id := fields[0]
	pidStr, name, found := strings.Cut(id, ".")
	if !found || name == "" {
		return Session{}, false
	}
	pid, err := strconv.Atoi(pidStr)
	if err != nil || pid <= 0 || strings.Trim(pidStr, "0123456789") != "" {
		return Session{}, false
	}
	last := strings.TrimSpace(fields[len(fields)-1])
	if !strings.HasPrefix(last, "(") || !strings.HasSuffix(last, ")") {
		return Session{}, false
	}
	status := strings.ToLower(strings.Trim(last, "()"))
	s := Session{ID: id, PID: pid, Name: name, State: StateUnknown}
	switch {
	case strings.Contains(status, "dead"):
		s.State = StateDead
	case strings.Contains(status, "detached"):
		s.State = StateDetached
	case strings.Contains(status, "attached"):
		s.State = StateAttached
	}
	s.Multi = strings.Contains(status, "multi")
	return s, true
}

// Resolve finds the session for query: first by full ID, then by PID, then by unique name.
func Resolve(sessions []Session, query string) (Session, error) {
	for _, s := range sessions {
		if s.ID == query {
			return s, nil
		}
	}
	if pid, err := strconv.Atoi(query); err == nil {
		for _, s := range sessions {
			if s.PID == pid {
				return s, nil
			}
		}
	}
	var matches []Session
	for _, s := range sessions {
		if s.Name == query {
			matches = append(matches, s)
		}
	}
	switch len(matches) {
	case 1:
		return matches[0], nil
	case 0:
		return Session{}, fmt.Errorf("no session %q found", query)
	default:
		ids := make([]string, len(matches))
		for i, s := range matches {
			ids[i] = s.ID
		}
		return Session{}, fmt.Errorf("name %q is ambiguous, please use the full ID: %s",
			query, strings.Join(ids, ", "))
	}
}

// Find lists the sessions and resolves query.
func Find(query string) (Session, error) {
	sessions, err := List()
	if err != nil {
		return Session{}, err
	}
	return Resolve(sessions, query)
}
