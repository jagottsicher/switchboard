package talk

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/jagottsicher/switchboard/internal/state"
)

// Settings of the waiter. Variables so that tests can change them.
var (
	// WaitFor is how long a waiter waits for mail while the agent is idle. The hook that runs it
	// must allow longer than that, see hook.WakeTimeout.
	WaitFor = 14 * 24 * time.Hour
	// WaitPoll is how often the waiter looks at the mailbox.
	WaitPoll = time.Second
	getppid  = os.Getppid
)

// Waiter results.
const (
	WaitWoke  = iota // there is mail; the agent is to be woken
	WaitEnded        // nothing to do: the agent went away, another waiter took over, or time ran out
)

// Wait runs while the agent in session is idle after a turn, and returns WaitWoke with the text
// for the agent as soon as mail arrives that the agent's teams want it to be woken for. It ends
// with WaitEnded when the agent goes away (its process, the waiter's parent, ends), when a newer
// waiter of the same session starts, or after WaitFor. Of several waiters, only one wakes the
// agent for the same mail. Unless a newer waiter took over, the end is logged with its reason.
func (s *Store) Wait(session string, teams func() (*Teams, error)) (int, string) {
	own := session // what $STY says, which stays when the session is renamed
	parent := getppid()
	token := newID()
	// The lock comes first: the waiter that is replaced ends as soon as it sees the new token, and
	// somebody has to hold the lock then.
	defer s.holdWaiterLock(session)()
	if err := s.claimWaiter(session, token); err != nil {
		return WaitEnded, ""
	}
	deadline := now().Add(WaitFor)
	lastCheck := now()
	for now().Before(deadline) {
		if s.waiter(session) != token {
			return WaitEnded, ""
		}
		if getppid() != parent {
			s.LogWaiterEnd(own, "its agent ended")
			return WaitEnded, ""
		}
		// The parent of the waiter may be a shell that outlives the agent, so the session itself
		// is checked from time to time as well.
		if now().Sub(lastCheck) >= AliveCheck {
			lastCheck = now()
			if !s.sessionAlive(own) {
				s.LogWaiterEnd(own, "its session ended")
				return WaitEnded, ""
			}
		}
		session = s.Current(own)
		poll := WaitPoll
		if t, err := teams(); err == nil {
			if s.wakeWanted(session, t) {
				if ok, nudge, err := s.ClaimWake(session); err == nil && ok {
					return WaitWoke, nudge
				}
			}
			if !t.WakesAny(session) && !s.wakesRemote(session) {
				// No team wakes this session: look rarely, and only to notice a new team.
				poll = IdlePoll
			}
		}
		time.Sleep(poll)
	}
	s.LogWaiterEnd(own, "nothing happened for "+ago(now().Add(-WaitFor)))
	return WaitEnded, ""
}

// AliveCheck is how often the waiter checks that its session still exists; IdlePoll is how often
// it looks when no team wakes the session.
var (
	AliveCheck = 30 * time.Second
	IdlePoll   = 30 * time.Second
)

// sessionAlive reports whether the screen session still exists; a failure to list counts as yes.
func (s *Store) sessionAlive(session string) bool {
	list, err := ListSessions()
	if err != nil {
		return true
	}
	session = s.Current(session)
	for _, x := range list {
		if x.ID == session {
			return true
		}
	}
	// A server of tmux that does not answer for a moment has not ended its sessions.
	return state.SessionRuns(session)
}

// wakeWanted reports whether an unread message of session comes from a sender whose team wakes
// the session.
func (s *Store) wakeWanted(session string, teams *Teams) bool {
	msgs, err := s.peekNew(session)
	if err != nil {
		return false
	}
	for _, m := range msgs {
		if m.Wake || (!m.FromRelay() && teams.Wakes(s.Current(m.From.Session), session)) {
			return true
		}
	}
	return false
}

// wakesRemote reports whether the relay lets an agent of another host talk to session, so that
// the waiter has to look as often as for a team of this machine.
func (s *Store) wakesRemote(session string) bool {
	// A directory that has gone stale counts as well: when the relay comes back, its messages
	// should not wait for the slow look.
	d, _ := s.Directory()
	for _, a := range d.RemoteFor(session) {
		if a.Access[session] == "talk" {
			return true
		}
	}
	return false
}

// peekNew returns the unread messages of session without marking them read.
func (s *Store) peekNew(session string) ([]Message, error) {
	dir := filepath.Join(s.boxDir(session), "new")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, nil
	}
	var out []Message
	for _, e := range entries {
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		var m Message
		if json.Unmarshal(data, &m) == nil {
			out = append(out, m)
		}
	}
	return out, nil
}

func (s *Store) waiterPath(session string) string {
	return filepath.Join(s.boxDir(session), "waiter")
}

// claimWaiter makes token the waiter of session; a waiter that finds another token ends.
func (s *Store) claimWaiter(session, token string) error {
	unlock, err := s.lock(session)
	if err != nil {
		return err
	}
	defer unlock()
	return writeFile(s.waiterPath(session), []byte(token))
}

func (s *Store) waiter(session string) string {
	data, _ := os.ReadFile(s.waiterPath(session))
	return string(data)
}

// RemindOnce returns a reminder about unread mail for an agent at the end of its turn, once per
// new mail, for agents that cannot be woken while idle but can be told to go on.
func (s *Store) RemindOnce(session string, teams *Teams) (string, bool) {
	if !s.wakeWanted(session, teams) {
		return "", false
	}
	ok, nudge, err := s.ClaimWake(session)
	if err != nil || !ok {
		return "", false
	}
	return nudge, true
}

// RemindJSON is the hook answer that makes an agent go on with the reminder instead of stopping.
func RemindJSON(nudge string) string {
	data, _ := json.Marshal(map[string]string{"decision": "block", "reason": nudge})
	return fmt.Sprint(string(data))
}
