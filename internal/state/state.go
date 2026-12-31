// Package state stores what switchboard knows about agents in screen sessions: their status, the
// last message and where they run. Each screen session has one JSON file that hooks and the
// notify command update and that list and the TUI read. There is no daemon; files are the only
// shared state.
package state

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// Status is the status of an agent.
type Status string

// Possible agent statuses.
const (
	StatusUnknown Status = "unknown"
	StatusWorking Status = "working"
	StatusWaiting Status = "waiting" // needs input or a permission decision
	StatusIdle    Status = "idle"    // finished its turn
	StatusExited  Status = "exited"
)

// ParseStatus checks s against the known statuses.
func ParseStatus(s string) (Status, error) {
	switch st := Status(s); st {
	case StatusUnknown, StatusWorking, StatusWaiting, StatusIdle, StatusExited:
		return st, nil
	}
	return "", fmt.Errorf("unknown status %q (valid: working, waiting, idle, exited, unknown)", s)
}

// Record is the stored state of one screen session.
type Record struct {
	// Session is the screen session ID "<pid>.<name>", as in $STY.
	Session string `json:"session"`
	// Window is the screen window the agent runs in, as in $WINDOW.
	Window string `json:"window,omitempty"`
	// Agent marks sessions that run an agent: started via `switchboard new` or reported by a hook.
	Agent bool `json:"agent"`
	// Source names what last reported the status, e.g. "hook" or "notify".
	Source string `json:"source,omitempty"`
	Status Status `json:"status"`
	// StatusSince is when Status last changed to its current value.
	StatusSince time.Time `json:"status_since,omitzero"`
	// Event is the name of the last hook event.
	Event string `json:"event,omitempty"`
	// Message is the last message from the agent, with its time.
	Message   string    `json:"message,omitempty"`
	MessageAt time.Time `json:"message_at,omitzero"`
	// WokenBy names the teammate whose message woke the agent, for as long as it is still
	// working through that wake. Unlike Message, it survives the UserPromptSubmit that the wake
	// itself triggers: hook.Apply only clears it there once WokenAt is no longer fresh, because
	// the synchronous Stop hook and the asynchronous wake hook of the same turn race, and either
	// may write last.
	WokenBy string `json:"woken_by,omitempty"`
	// WokenAt is when WokenBy was last set.
	WokenAt time.Time `json:"woken_at,omitzero"`
	// AgentSession is the agent's own session ID from the hook payload.
	AgentSession string `json:"agent_session,omitempty"`
	Cwd          string `json:"cwd,omitempty"`
	// Command is the command line switchboard started the agent with, with its environment
	// variables, so that it can be started again after the machine restarted.
	Command string `json:"command,omitempty"`
	// CommandPID is the process of Command when it was started again in the shell of its session,
	// see package restore. It is zero for a command that a session was started with.
	CommandPID int `json:"command_pid,omitempty"`
	// Limits is the use of the usage limits of the agent's account. All returns the latest report
	// of any session of the same account here, not only this session's own.
	Limits []Limit `json:"limits,omitempty"`
	// LimitsAt is when Limits were reported; zero for records written before it was kept.
	LimitsAt time.Time `json:"limits_at,omitzero"`
	// Account names the agent account the limits belong to, such as "claude:/home/u/.claude".
	// Sessions of the same account share their limits.
	Account string `json:"account,omitempty"`
	// UpdatedAt is the time of the last status report. Reports of usage limits do not change it.
	UpdatedAt time.Time `json:"updated_at"`
}

// Limit is the use of one usage-limit window of an agent's account, such as the five-hour or the
// weekly window.
type Limit struct {
	// Window names the window as it is shown, for example "5h" or "7d".
	Window      string  `json:"window"`
	UsedPercent float64 `json:"used_percent"`
	// ResetsAt is when the window starts over; zero if it is not known.
	ResetsAt time.Time `json:"resets_at,omitzero"`
}

// Thresholds from which the use of a limit is shown as a warning and as critical, in percent.
const (
	LimitWarning  = 80
	LimitCritical = 90
)

// Percent returns the used share as a whole number, rounded down, so that the number shown and
// the thresholds agree: 79.6 is shown as 79 and is not a warning yet.
func (l Limit) Percent() int {
	return int(math.Floor(l.UsedPercent))
}

// ActiveLimits returns the limits whose window has not been reset by now. After a reset, the
// stored use no longer applies.
func ActiveLimits(limits []Limit, now time.Time) []Limit {
	var out []Limit
	for _, l := range limits {
		if l.ResetsAt.IsZero() || l.ResetsAt.After(now) {
			out = append(out, l)
		}
	}
	return out
}

// SameLimits reports whether a and b hold the same limits.
func SameLimits(a, b []Limit) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Window != b[i].Window || a[i].UsedPercent != b[i].UsedPercent || !a[i].ResetsAt.Equal(b[i].ResetsAt) {
			return false
		}
	}
	return true
}

// Now returns the current time. Swappable for tests.
var Now = time.Now

// Store is the directory with all records.
type Store struct {
	dir string
}

// DefaultDir returns $XDG_STATE_HOME/switchboard, or ~/.local/state/switchboard.
func DefaultDir() (string, error) {
	if d := os.Getenv("XDG_STATE_HOME"); d != "" {
		return filepath.Join(d, "switchboard"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "state", "switchboard"), nil
}

// Open opens the store in dir and creates the directories with mode 0700. An empty dir means
// DefaultDir.
func Open(dir string) (*Store, error) {
	if dir == "" {
		var err error
		if dir, err = DefaultDir(); err != nil {
			return nil, err
		}
	}
	for _, d := range []string{
		dir, filepath.Join(dir, "sessions"), filepath.Join(dir, "events"), filepath.Join(dir, "accounts"),
		filepath.Join(dir, "activity"), filepath.Join(dir, "used"),
	} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			return nil, err
		}
	}
	return &Store{dir: dir}, nil
}

// Dir returns the store directory.
func (s *Store) Dir() string { return s.dir }

// fileName turns a session ID into a safe file name. Session names may contain spaces.
func fileName(session string) string {
	return url.PathEscape(session)
}

// file returns the name of the files about session, which stay the same when it is renamed.
func (s *Store) file(session string) string { return fileName(SessionKey(s.dir, session)) }

// Current returns the current ID of a session, see CurrentSession.
func (s *Store) Current(session string) string { return CurrentSession(s.dir, session) }

func (s *Store) recordPath(session string) string {
	return filepath.Join(s.dir, "sessions", s.file(session)+".json")
}

func (s *Store) lockPath(session string) string {
	return filepath.Join(s.dir, "sessions", s.file(session)+".lock")
}

func (s *Store) eventsPath(session string) string {
	return filepath.Join(s.dir, "events", s.file(session)+".jsonl")
}

func (s *Store) activityPath(session string) string {
	return filepath.Join(s.dir, "activity", s.file(session)+".json")
}

func (s *Store) usedPath(session string) string {
	return filepath.Join(s.dir, "used", s.file(session)+".json")
}

// Get returns the record of session. ok is false if there is none.
func (s *Store) Get(session string) (rec Record, ok bool, err error) {
	data, err := os.ReadFile(s.recordPath(session))
	if errors.Is(err, fs.ErrNotExist) {
		return Record{}, false, nil
	}
	if err != nil {
		return Record{}, false, err
	}
	if err := json.Unmarshal(data, &rec); err != nil {
		return Record{}, false, fmt.Errorf("%s: %w", s.recordPath(session), err)
	}
	return rec, true, nil
}

// Update reads the record of session, applies fn and writes it back atomically. A file lock
// serializes concurrent updates, for example from hooks that fire in quick succession.
func (s *Store) Update(session string, fn func(*Record)) (Record, error) {
	return s.update(session, func(r *Record) bool { fn(r); return true }, true)
}

// Annotate changes the record of session like Update, but it does not count as a status report:
// UpdatedAt stays as it is. fn reports whether it changed anything; if not, nothing is written.
func (s *Store) Annotate(session string, fn func(*Record) bool) error {
	_, err := s.update(session, fn, false)
	return err
}

// Activity is the generic "the screen changed" signal for a session, kept apart from Record so
// that recording it can never affect a session's reported status: unlike Record, it is written
// for every screen switchboard reads, not only for sessions a hook or notify knows about, and a
// plain screen session must stay without a Record (Info.Agent nil) so that IsAgent and Rank treat
// it as a non-agent.
type Activity struct {
	// Hash identifies the screen content last seen, only to notice a change; empty if never
	// computed.
	Hash string `json:"hash,omitempty"`
	// At is when the content was last seen to change.
	At time.Time `json:"at,omitzero"`
}

// GetActivity returns the activity record of session. ok is false if there is none.
func (s *Store) GetActivity(session string) (act Activity, ok bool, err error) {
	data, err := os.ReadFile(s.activityPath(session))
	if errors.Is(err, fs.ErrNotExist) {
		return Activity{}, false, nil
	}
	if err != nil {
		return Activity{}, false, err
	}
	if err := json.Unmarshal(data, &act); err != nil {
		return Activity{}, false, fmt.Errorf("%s: %w", s.activityPath(session), err)
	}
	return act, true, nil
}

// SetActivity writes the activity record of session. No lock is taken: only listings write this,
// each with its own idea of the current hash, so the worst a race can do is leave the hash of a
// moment ago, which only means the session's place in the sort briefly lags, never a wrong status.
func (s *Store) SetActivity(session string, act Activity) error {
	data, err := json.Marshal(act)
	if err != nil {
		return err
	}
	return writeAtomic(s.activityPath(session), data)
}

// Used is what switchboard remembers about a session being attached by hand, so that the
// overview can show which one was last worked on, whether or not it runs an agent.
type Used struct {
	// Attached is whether the session was last seen attached, only to notice the moment it goes
	// back to detached; not shown anywhere by itself.
	Attached bool `json:"attached,omitempty"`
	// At is when the session was last seen to go from attached to detached, or explicitly
	// reported as just attached to and detached from, see MarkUsed.
	At time.Time `json:"at,omitzero"`
}

// GetUsed returns the Used record of session. ok is false if there is none.
func (s *Store) GetUsed(session string) (u Used, ok bool, err error) {
	data, err := os.ReadFile(s.usedPath(session))
	if errors.Is(err, fs.ErrNotExist) {
		return Used{}, false, nil
	}
	if err != nil {
		return Used{}, false, err
	}
	if err := json.Unmarshal(data, &u); err != nil {
		return Used{}, false, fmt.Errorf("%s: %w", s.usedPath(session), err)
	}
	return u, true, nil
}

// MarkUsed records that session was just attached to and worked in by hand: the TUI calls it on
// returning from its own attach, and the attach command calls it right before it replaces
// itself with screen or ssh, since it never returns to report that it ended. Attached is carried
// over unchanged, so this never contradicts what a concurrent listing's NoteAttached believes
// about the session's actual attached state.
func (s *Store) MarkUsed(session string, at time.Time) error {
	unlock, err := s.lock(session)
	if err != nil {
		return err
	}
	defer unlock()
	cur, _, err := s.GetUsed(session)
	if err != nil {
		return err
	}
	data, err := json.Marshal(Used{Attached: cur.Attached, At: at})
	if err != nil {
		return err
	}
	return writeAtomic(s.usedPath(session), data)
}

// NoteAttached updates the Used record of session for the attached state a listing just saw,
// and returns the resulting UsedAt: unchanged unless the session just went from attached to
// detached, which counts as MarkUsed would. The common case, no change from last time, is
// decided from an unlocked read, so a poll does not take a lock for every session every time;
// only a real change is confirmed again under the lock, which serializes it against another
// listing of the same session, such as a second overview or a guest server polling the same
// host.
func (s *Store) NoteAttached(session string, attached bool, at time.Time) (usedAt time.Time, err error) {
	cur, _, err := s.GetUsed(session)
	if err != nil {
		return time.Time{}, err
	}
	if cur.Attached == attached {
		return cur.At, nil
	}
	unlock, err := s.lock(session)
	if err != nil {
		return time.Time{}, err
	}
	defer unlock()
	cur, _, err = s.GetUsed(session)
	if err != nil {
		return time.Time{}, err
	}
	if cur.Attached == attached {
		return cur.At, nil
	}
	next := Used{Attached: attached, At: cur.At}
	if cur.Attached && !attached {
		next.At = at
	}
	data, err := json.Marshal(next)
	if err != nil {
		return time.Time{}, err
	}
	if err := writeAtomic(s.usedPath(session), data); err != nil {
		return time.Time{}, err
	}
	return next.At, nil
}

// lock takes the lock of a session, which hook processes running at the same time share, and
// returns the function that releases it.
func (s *Store) lock(session string) (func(), error) {
	return lockFile(s.lockPath(session))
}

// lockFile takes an exclusive lock on the file at path and returns the function that releases it.
//
// A lock file may be removed by its holder, as prune does for sessions that ended. Whoever
// waited on the removed file then holds a lock nobody else can see, so the lock counts only
// when the file is still the one at path; otherwise it is taken again on the new file.
func lockFile(path string) (func(), error) {
	for attempt := 0; ; attempt++ {
		f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
		if err != nil {
			return nil, err
		}
		if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
			f.Close()
			return nil, err
		}
		held, herr := f.Stat()
		now, nerr := os.Stat(path)
		if herr == nil && nerr == nil && os.SameFile(held, now) || attempt >= 100 {
			return func() {
				syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
				f.Close()
			}, nil
		}
		syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
		f.Close()
	}
}

func (s *Store) update(session string, fn func(*Record) bool, report bool) (Record, error) {
	unlock, err := s.lock(session)
	if err != nil {
		return Record{}, err
	}
	defer unlock()

	rec, ok, err := s.Get(session)
	if err != nil {
		// A damaged file must not block updates forever; start over. Any other error, such as
		// a file that cannot be read now, must not wipe the record.
		var syntax *json.SyntaxError
		var typ *json.UnmarshalTypeError
		if !errors.As(err, &syntax) && !errors.As(err, &typ) {
			return Record{}, err
		}
		ok = false
	}
	if !ok {
		rec = Record{Session: session, Status: StatusUnknown}
	}
	prev := rec.Status
	if !fn(&rec) {
		return rec, nil
	}
	rec.Session = s.Current(session)
	if report {
		rec.UpdatedAt = Now()
		if rec.Status != prev || rec.StatusSince.IsZero() {
			rec.StatusSince = rec.UpdatedAt
		}
	}
	data, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return Record{}, err
	}
	return rec, writeAtomic(s.recordPath(session), append(data, '\n'))
}

// prune removes the files of a session that has ended, unless its record was written at or after
// before: a session that started after the list of sessions was taken may already have
// written it, also through Annotate, which does not set UpdatedAt.
func (s *Store) prune(session string, before time.Time) error {
	unlock, err := s.lock(session)
	if err != nil {
		return err
	}
	defer unlock()
	// A session with no record still has an activity or a Used file (see SetActivity, MarkUsed);
	// any one of them written at or after before means a session that may have started after
	// the listing that is pruning was taken, so none of the files are removed.
	if !before.IsZero() {
		for _, p := range []string{s.recordPath(session), s.activityPath(session), s.usedPath(session)} {
			if info, err := os.Stat(p); err == nil && !info.ModTime().Before(before) {
				return nil
			}
		}
	}
	var errs []error
	for _, p := range []string{
		s.recordPath(session), s.lockPath(session), s.eventsPath(session), s.eventsPath(session) + ".1",
		s.activityPath(session), s.usedPath(session),
	} {
		if err := os.Remove(p); err != nil && !errors.Is(err, fs.ErrNotExist) {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// LockFile takes an exclusive lock on the file at path, creating it, and returns the function
// that releases it.
func LockFile(path string) (func(), error) { return lockFile(path) }

// WriteAtomic writes data to path through a temporary file, so that readers never see half of it.
func WriteAtomic(path string, data []byte) error { return writeAtomic(path, data) }

// writeAtomic writes data to a temporary file in the same directory and renames it.
func writeAtomic(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// Event is one line of the event log of a session: a hook event or a notify call, with the
// status it led to. It deliberately leaves out tool input and output, which may contain secrets.
type Event struct {
	Time             time.Time `json:"time"`
	Event            string    `json:"event"`
	Window           string    `json:"window,omitempty"`
	ToolName         string    `json:"tool_name,omitempty"`
	NotificationType string    `json:"notification_type,omitempty"`
	Message          string    `json:"message,omitempty"`
	Status           string    `json:"status"`
}

// maxEventsSize is the size from which the event log of a session is rotated.
const maxEventsSize = 1 << 20

// AppendEvent appends one JSON line to the event log of session. The log is kept for debugging;
// when it grows beyond maxEventsSize, it is renamed to *.jsonl.1 and started anew.
func (s *Store) AppendEvent(session string, event any) error {
	// Hooks of one agent can run at the same time. Without the lock, two of them could both
	// rotate the log, and the second rename would replace the rotated log with a nearly empty one.
	unlock, err := s.lock(session)
	if err != nil {
		return err
	}
	defer unlock()
	path := s.eventsPath(session)
	if info, err := os.Stat(path); err == nil && info.Size() > maxEventsSize {
		os.Rename(path, path+".1")
	}
	line, err := json.Marshal(event)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(append(line, '\n'))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}

// Events returns the last max events of session, oldest first, reading the rotated log as well
// when the current one has fewer. Lines that cannot be read are skipped.
func (s *Store) Events(session string, max int) ([]Event, error) {
	var events []Event
	for _, path := range []string{s.eventsPath(session), s.eventsPath(session) + ".1"} {
		data, err := os.ReadFile(path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		var batch []Event
		for _, line := range strings.Split(string(data), "\n") {
			var e Event
			if line == "" || json.Unmarshal([]byte(line), &e) != nil {
				continue
			}
			batch = append(batch, e)
		}
		events = append(batch, events...)
		if len(events) >= max {
			break
		}
	}
	if len(events) > max {
		events = events[len(events)-max:]
	}
	return events, nil
}

// All returns all records, keyed by session ID. Unreadable files are skipped.
func (s *Store) All() (map[string]Record, error) {
	entries, err := os.ReadDir(filepath.Join(s.dir, "sessions"))
	if err != nil {
		return nil, err
	}
	out := map[string]Record{}
	for _, e := range entries {
		name, ok := strings.CutSuffix(e.Name(), ".json")
		if !ok || strings.HasPrefix(name, ".") {
			continue
		}
		session, err := url.PathUnescape(name)
		if err != nil {
			continue
		}
		rec, found, err := s.Get(session)
		if err != nil || !found {
			continue
		}
		out[s.Current(session)] = rec
	}
	accounts := map[string]AccountLimits{}
	for session, rec := range out {
		account := rec.Account
		if account == "" && len(rec.Limits) > 0 {
			// Records written before accounts were kept got their limits only from the status
			// line of Claude Code, which almost always uses its default configuration directory.
			account = ClaudeAccount("")
		}
		if account == "" {
			continue
		}
		acc, seen := accounts[account]
		if !seen {
			acc, _, _ = s.AccountLimits(account)
			accounts[account] = acc
		}
		if acc.At.After(rec.LimitsAt) && len(acc.Limits) > 0 {
			rec.Limits, rec.LimitsAt = acc.Limits, acc.At
			out[session] = rec
		}
	}
	return out, nil
}

// ClaudeAccount names the Claude Code account with the configuration directory dir; an empty dir
// means the default, ~/.claude.
func ClaudeAccount(dir string) string {
	return "claude:" + ConfigDir(dir, ".claude")
}

// ConfigDir returns dir, or ~/name if dir is empty, as a clean path.
func ConfigDir(dir, name string) string {
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "~/" + name
		}
		dir = filepath.Join(home, name)
	}
	return filepath.Clean(dir)
}

// AccountLimits are the latest usage limits reported for one agent account.
type AccountLimits struct {
	Account string    `json:"account"`
	Limits  []Limit   `json:"limits"`
	At      time.Time `json:"at"`
}

// limitsRefresh is how old a stored report of unchanged limits may get before it is written
// again, so that the time of the report stays current without a write on every status line.
const limitsRefresh = time.Minute

// LimitsDue reports whether limits reported now need to be written over the stored ones from at.
func LimitsDue(stored []Limit, at time.Time, limits []Limit, now time.Time) bool {
	return !SameLimits(stored, limits) || now.Sub(at) >= limitsRefresh
}

func (s *Store) accountPath(account string) string {
	return filepath.Join(s.dir, "accounts", fileName(account)+".json")
}

// AccountLimits returns the latest limits stored for account.
func (s *Store) AccountLimits(account string) (AccountLimits, bool, error) {
	data, err := os.ReadFile(s.accountPath(account))
	if errors.Is(err, fs.ErrNotExist) {
		return AccountLimits{}, false, nil
	}
	if err != nil {
		return AccountLimits{}, false, err
	}
	var acc AccountLimits
	if err := json.Unmarshal(data, &acc); err != nil {
		return AccountLimits{}, false, fmt.Errorf("%s: %w", s.accountPath(account), err)
	}
	return acc, true, nil
}

// SetAccountLimits stores limits reported at at for account, unless a later report is stored
// already or the stored one is the same and recent enough.
func (s *Store) SetAccountLimits(account string, limits []Limit, at time.Time) error {
	if account == "" || len(limits) == 0 {
		return nil
	}
	if err := os.MkdirAll(filepath.Join(s.dir, "accounts"), 0o700); err != nil {
		return err
	}
	unlock, err := lockFile(strings.TrimSuffix(s.accountPath(account), ".json") + ".lock")
	if err != nil {
		return err
	}
	defer unlock()
	if old, ok, _ := s.AccountLimits(account); ok && (old.At.After(at) || !LimitsDue(old.Limits, old.At, limits, at)) {
		return nil
	}
	data, err := json.MarshalIndent(AccountLimits{Account: account, Limits: limits, At: at}, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(s.accountPath(account), append(data, '\n'))
}

// Prune removes records, locks and event logs of sessions that are not in alive. Call it only
// with the result of a successful `screen -ls`. Records updated at or after before are kept: a
// session started after that listing may already have reported. A zero before prunes all
// records of sessions that are not alive.
func (s *Store) Prune(alive map[string]bool, before time.Time) error {
	keys := map[string]bool{}
	for id := range alive {
		keys[SessionKey(s.dir, id)] = true
	}
	recs, err := s.All()
	if err != nil {
		return err
	}
	// A plain screen session has an activity file (see SetActivity) but never a record, so it
	// is pruned from here too, not only from the sessions a record exists for. The same goes
	// for a Used file (see MarkUsed), which a session can have without either of the other two.
	activity, err := s.activitySessions()
	if err != nil {
		return err
	}
	used, err := s.usedSessions()
	if err != nil {
		return err
	}
	var errs []error
	for session := range activity {
		if _, ok := recs[session]; !ok {
			recs[session] = Record{}
		}
	}
	for session := range used {
		if _, ok := recs[session]; !ok {
			recs[session] = Record{}
		}
	}
	for session, rec := range recs {
		if keys[SessionKey(s.dir, session)] || (!before.IsZero() && !rec.UpdatedAt.Before(before)) || SessionRuns(session) {
			continue
		}
		if err := s.prune(session, before); err != nil {
			errs = append(errs, err)
		}
	}
	errs = append(errs, s.pruneSendLocks(alive, before))
	return errors.Join(errs...)
}

// activitySessions returns the sessions that have an activity file, by the same name-escaping as
// the sessions directory.
func (s *Store) activitySessions() (map[string]bool, error) {
	entries, err := os.ReadDir(filepath.Join(s.dir, "activity"))
	if err != nil {
		return nil, err
	}
	out := map[string]bool{}
	for _, e := range entries {
		name, ok := strings.CutSuffix(e.Name(), ".json")
		if !ok || strings.HasPrefix(name, ".") {
			continue
		}
		if session, err := url.PathUnescape(name); err == nil {
			out[session] = true
		}
	}
	return out, nil
}

// usedSessions returns the sessions that have a Used file, by the same name-escaping as the
// sessions directory.
func (s *Store) usedSessions() (map[string]bool, error) {
	entries, err := os.ReadDir(filepath.Join(s.dir, "used"))
	if err != nil {
		return nil, err
	}
	out := map[string]bool{}
	for _, e := range entries {
		name, ok := strings.CutSuffix(e.Name(), ".json")
		if !ok || strings.HasPrefix(name, ".") {
			continue
		}
		if session, err := url.PathUnescape(name); err == nil {
			out[session] = true
		}
	}
	return out, nil
}

// pruneSendLocks removes the send locks (see screen.Stuff) of sessions that are not in alive.
// Locks created at or after before are kept, like records in Prune. A lock is removed only
// while it is held, so that no sender is typing into the session at that moment.
func (s *Store) pruneSendLocks(alive map[string]bool, before time.Time) error {
	dir := filepath.Join(s.dir, "send")
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return err
	}
	var errs []error
	for _, e := range entries {
		name, ok := strings.CutSuffix(e.Name(), ".lock")
		if !ok || !e.Type().IsRegular() {
			continue
		}
		session, err := url.PathUnescape(name)
		if err != nil || alive[session] {
			continue
		}
		path := filepath.Join(dir, e.Name())
		if info, err := e.Info(); err != nil || (!before.IsZero() && !info.ModTime().Before(before)) {
			continue
		}
		unlock, err := lockFile(path)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			errs = append(errs, err)
		}
		unlock()
	}
	return errors.Join(errs...)
}

// LogError appends a line to hook.log in the store directory. Hooks must never write to stdout,
// so this is where their problems go.
func LogError(dir string, msg string) {
	if dir == "" {
		var err error
		if dir, err = DefaultDir(); err != nil {
			return
		}
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return
	}
	f, err := os.OpenFile(filepath.Join(dir, "hook.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "%s %s\n", time.Now().Format(time.RFC3339), msg)
}
