package talk

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"github.com/jagottsicher/switchboard/internal/state"
)

// Reach tells whether messages get to an idle agent that is woken for them.
type Reach struct {
	// Unread is the number of messages the agent has not read.
	Unread int `json:"unread,omitempty"`
	// Deaf is set when no waiter runs that could wake the agent: it reads its messages only after
	// somebody prompts it.
	Deaf bool `json:"deaf,omitempty"`
	// IgnoredSince is when the agent was last woken, if it still has not read what it was woken for.
	IgnoredSince time.Time `json:"ignored_since,omitzero"`
}

const (
	// readGrace is the time a woken agent has to read its messages; wakeGrace is the time it takes
	// to begin its turn, during which it still counts as idle and nothing waits for it.
	readGrace = 2 * time.Minute
	wakeGrace = 10 * time.Second
	// oldWaitFor is how long the waiters of versions before 0.21.3 waited, which hold no lock.
	oldWaitFor = 23 * time.Hour
)

// String describes a problem for the overview, or is "" if there is none that matters now.
func (r Reach) String() string {
	if r.Unread == 0 {
		return ""
	}
	switch {
	case !r.IgnoredSince.IsZero():
		return fmt.Sprintf("%d unread, woken %s ago without reading; needs a prompt", r.Unread, ago(r.IgnoredSince))
	case r.Deaf:
		return fmt.Sprintf("%d unread, cannot be woken; needs a prompt", r.Unread)
	}
	return ""
}

// ago is the time since t in its largest unit, such as "3h".
func ago(t time.Time) string {
	switch d := now().Sub(t); {
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 48*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	default:
		return fmt.Sprintf("%dd", int(d.Hours()/24))
	}
}

// Reach reports on session, whose agent is idle and of a kind that can be woken; rec is its record,
// if it has one. Sessions that no team wakes have nothing to report.
func (s *Store) Reach(session string, teams *Teams, rec *state.Record, codex bool) Reach {
	if !teams.WakesAny(session) && !s.wakesRemote(session) {
		return Reach{}
	}
	n, newest, _ := s.Unread(session)
	r := Reach{Unread: n}
	st := s.wakeState(session)
	var last time.Time
	if len(st.Times) > 0 {
		last = st.Times[len(st.Times)-1]
	}
	awake := now().Sub(last)
	if n > 0 && newest <= st.Woken && !last.IsZero() {
		if awake < readGrace {
			return r
		}
		r.IgnoredSince = last
	}
	switch {
	case s.Paused():
	case codex:
		r.Deaf = rec == nil || !codexListens(*rec) || (n > 0 && st.Failed == newest)
	default:
		r.Deaf = awake >= wakeGrace && s.noWaiter(session)
	}
	return r
}

func (s *Store) waiterLockPath(session string) string {
	return filepath.Join(s.boxDir(session), "waiter.lock")
}

// holdWaiterLock takes a shared lock for as long as a waiter runs. The system releases it however
// the waiter ends, so it tells reliably whether one is there. Without it, waiting works as well.
func (s *Store) holdWaiterLock(session string) (release func()) {
	if os.MkdirAll(s.boxDir(session), 0o700) != nil {
		return func() {}
	}
	f, err := os.OpenFile(s.waiterLockPath(session), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return func() {}
	}
	syscall.Flock(int(f.Fd()), syscall.LOCK_SH)
	return func() { f.Close() }
}

// noWaiter reports whether certainly no waiter runs for session.
func (s *Store) noWaiter(session string) bool {
	f, err := os.OpenFile(s.waiterLockPath(session), os.O_RDWR, 0)
	if err != nil {
		// No waiter that takes the lock ever ran here, but one of an older version still may.
		info, err := os.Stat(s.waiterPath(session))
		return err != nil || now().Sub(info.ModTime()) > oldWaitFor
	}
	defer f.Close()
	// Someone else may be asking at the same moment, which looks like a waiter for an instant.
	for range 3 {
		if syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) == nil {
			return true
		}
		time.Sleep(time.Millisecond)
	}
	return false
}

// LogWaiterEnd records why the agent in session is no longer woken for messages.
func (s *Store) LogWaiterEnd(session, reason string) {
	s.addLog(LogEntry{Event: "waiter", To: PartyOf(s.Current(session)), Detail: reason})
}
