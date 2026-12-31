package talk

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/jagottsicher/switchboard/internal/state"
)

// Codex has no hook that could wake it, but takes messages for a session from outside: codex queue
// starts a turn in an idle one. So it is woken by whoever delivers the message, not by a waiter of
// its own. What is queued counts as input of the user there. It is therefore only ever a fixed
// text that names the senders, never what they wrote.

const codexAccount = "codex:"

// codexQueueTimeout bounds a call of codex queue.
const codexQueueTimeout = 15 * time.Second

// ErrCannotQueue says that Codex cannot be woken with codex queue here.
var ErrCannotQueue = errors.New("codex queue is not available")

// codexQueue queues text for the Codex session thread, whose files are in home. That it succeeds
// does not mean that anybody reads the text: Codex also takes it for a session that is closed.
// Swappable for tests.
var codexQueue = func(home, thread, text string) error {
	bin, err := exec.LookPath("codex")
	if err != nil {
		return ErrCannotQueue
	}
	ctx, cancel := context.WithTimeout(context.Background(), codexQueueTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, "queue", "--thread", thread, "--message", text)
	cmd.Env = append(os.Environ(), "CODEX_HOME="+home)
	cmd.Dir = home // not the directory of the sender, which may bring its own settings
	cmd.WaitDelay = time.Second
	if out, err := cmd.CombinedOutput(); err != nil {
		text := strings.TrimSpace(string(out))
		return fmt.Errorf("codex queue: %w: %s", err, clip(text[:min(len(text), 300)]))
	}
	return nil
}

// RunsCodex reports whether rec belongs to a Codex session.
func RunsCodex(rec state.Record) bool { return strings.HasPrefix(rec.Account, codexAccount) }

// codexListens reports whether the Codex session of rec takes a queued message at once: it has
// told its ID, which it does with the first prompt, and its last turn was not interrupted, after
// which Codex holds queued messages back until the user goes on.
func codexListens(rec state.Record) bool {
	return RunsCodex(rec) && rec.AgentSession != "" && rec.Status != state.StatusExited && rec.Event != "Interrupt"
}

// plainName matches names that are safe to show an agent as part of what the user says.
var plainName = regexp.MustCompile(`^[\pL\pN][\pL\pN._-]{0,63}$`)

// wakeCodex wakes the Codex agent in session for its unread messages, if it runs one that is idle.
// While it works, the hook at the end of its turn tells it. Problems are logged: the message is
// delivered either way.
func (s *Store) wakeCodex(session string) {
	records, err := state.Open(filepath.Dir(s.dir))
	if err != nil {
		return
	}
	rec, ok, err := records.Get(session)
	if err != nil || !ok || rec.Status != state.StatusIdle || !codexListens(rec) {
		return
	}
	before := s.wakeState(session)
	n, _, senders := s.Unread(session)
	if n > 1 && len(before.Times) > 0 && now().Sub(before.Times[len(before.Times)-1]) < time.Minute {
		// It was just woken for the message before, and reads this one along with it.
		return
	}
	ok, _, err = s.ClaimWake(session)
	if err != nil || !ok {
		return
	}
	var names []string
	for _, name := range senders {
		if plainName.MatchString(name) {
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		names = []string{"a colleague"}
	}
	if err := codexQueue(strings.TrimPrefix(rec.Account, codexAccount), rec.AgentSession, Nudge(n, names)); err != nil {
		s.wakeFailed(session, before)
		s.addLog(LogEntry{Event: "waiter", To: PartyOf(session), Detail: "waking failed: " + clip(err.Error())})
	}
}
