package talk

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/jagottsicher/switchboard/internal/conffile"
	"github.com/jagottsicher/switchboard/internal/mux"
	"github.com/jagottsicher/switchboard/internal/safetext"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/state"
)

// Limits that keep agents from flooding each other or talking in circles. Variables so that tests
// can change them.
var (
	// MaxText is the longest message text in bytes.
	MaxText = 16 << 10
	// MaxHops is how often a message can be answered within one conversation.
	MaxHops = 20
	// MaxPerWindow messages may be sent by one session within RateWindow.
	MaxPerWindow = 30
	RateWindow   = 10 * time.Minute
	// MaxWakesPerHour limits how often one session is woken for messages.
	MaxWakesPerHour = 20
	// MaxEmptyWaits limits the waits for a message that ended without one, per session and hour,
	// so that an agent cannot wait for an answer forever.
	MaxEmptyWaits = 12
	// MaxFiles, MaxFileSize and MaxFilesTotal limit the files of one message.
	MaxFiles      = 8
	MaxFileSize   = int64(10 << 20)
	MaxFilesTotal = int64(25 << 20)
)

// Errors of sending.
var (
	ErrPaused   = errors.New("talking between agents is paused by the owner (switchboard talk resume)")
	ErrNotAllow = errors.New("no team lets you send messages to this session")
	ErrRate     = errors.New("too many messages in a short time; wait a little")
	ErrTooDeep  = errors.New("this conversation went back and forth too often; it was stopped to avoid a loop")
)

// Party is a sender or receiver. Session is empty for a shell outside any screen session.
type Party struct {
	// Host is the name of the machine of the party among the hosts of a relay, empty for this
	// machine.
	Host    string `json:"host,omitempty"`
	Session string `json:"session,omitempty"`
	Name    string `json:"name"`
}

// Addr returns the address of the party: the session, or HOST:SESSION on another host.
func (p Party) Addr() string {
	if p.Host != "" {
		return p.Host + ":" + p.Session
	}
	return p.Session
}

// Shell is the sender of messages sent from outside any session.
var Shell = Party{Name: "shell"}

// PartyOf returns the party of the session with the given screen ID, or Shell for "".
func PartyOf(id string) Party {
	if id == "" {
		return Shell
	}
	return Party{Session: id, Name: sessionName(id)}
}

func sessionName(id string) string {
	if _, name, ok := strings.Cut(id, "."); ok {
		return name
	}
	return id
}

// Describe names a party for an agent reading a message.
// Label is the short name of the party for logs: its name, with the host for one of another host.
func (p Party) Label() string {
	if p.Host != "" && p.Name != "" {
		return p.Host + ":" + p.Name
	}
	return p.Name
}

func (p Party) Describe() string {
	switch {
	case p.Name == systemName && p.Session == "":
		return "Switchboard itself"
	case p.Session == "" && p.Host != "":
		return "a shell outside any agent session on host " + p.Host
	case p.Session == "":
		return "a shell outside any agent session"
	case p.Host != "":
		return "the agent in session " + p.Session + " on host " + p.Host + " (address " + p.Addr() + ")"
	}
	return "the agent in session " + p.Session
}

// systemName is the sender of notes from switchboard, such as a message that could not be
// delivered.
const systemName = "switchboard"

// Message is one message between sessions.
type Message struct {
	ID      string    `json:"id"`
	Time    time.Time `json:"time"`
	From    Party     `json:"from"`
	To      Party     `json:"to"`
	Text    string    `json:"text"`
	ReplyTo string    `json:"reply_to,omitempty"`
	// OrigID is the ID the message had on the sender's machine, for a message from another host.
	OrigID string `json:"orig_id,omitempty"`
	Thread string `json:"thread"`
	Hop    int    `json:"hop"`
	// Files are copies of the attached files, in the receiver's mailbox.
	Files []string `json:"files,omitempty"`
	// Wake is set by the relay for a message from another host: whether the teams of the relay
	// let it wake the receiver. The teams of the receiver's host do not know the sender.
	Wake bool `json:"wake,omitempty"`
	// Invited is set by the relay for a message that only reaches the receiver because its user
	// accepted an invitation: the IDs of those invitations.
	Invited []string `json:"invited,omitempty"`
}

// Store holds the mailboxes of the sessions, in the directory "talk" of the state directory, one
// directory per session with a "new" and a "cur" directory as in a maildir.
type Store struct {
	dir     string
	logPath string
	mu      sync.Mutex
}

// Open returns the store in the state directory stateDir.
func Open(stateDir string) (*Store, error) {
	dir := filepath.Join(stateDir, "talk")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	return &Store{dir: dir, logPath: filepath.Join(stateDir, "talk.jsonl")}, nil
}

// Dir returns the directory of the store.
func (s *Store) Dir() string { return s.dir }

func (s *Store) boxDir(session string) string {
	if session == "" {
		session = "shell"
	}
	return filepath.Join(s.dir, url.PathEscape(state.SessionKey(filepath.Dir(s.dir), session)))
}

// Current returns the current ID of a session that may have been renamed since the ID was taken
// from its $STY or from a message.
func (s *Store) Current(session string) string {
	return state.CurrentSession(filepath.Dir(s.dir), session)
}

// lock takes the lock of a mailbox and returns the function that releases it.
func (s *Store) lock(session string) (func(), error) {
	dir := s.boxDir(session)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(filepath.Join(dir, ".lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		f.Close()
		return nil, err
	}
	return func() {
		syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
		f.Close()
	}, nil
}

// Swappable for tests. ListSessions lists the screen sessions that messages can go to.
var (
	ListSessions = listSessions
	now          = time.Now
)

func newID() string {
	var b [3]byte
	rand.Read(b[:])
	return fmt.Sprintf("%019d-%s", now().UnixNano(), hex.EncodeToString(b[:]))
}

// Paused reports whether the owner paused talking.
func (s *Store) Paused() bool {
	_, err := os.Stat(filepath.Join(s.dir, "paused"))
	return err == nil
}

// SetPaused pauses or resumes talking for all sessions.
func (s *Store) SetPaused(paused bool) error {
	p := filepath.Join(s.dir, "paused")
	if paused {
		s.addLog(LogEntry{Event: "pause"})
		return os.WriteFile(p, []byte(now().Format(time.RFC3339)+"\n"), 0o600)
	}
	s.addLog(LogEntry{Event: "resume"})
	if err := os.Remove(p); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// Resolve finds the running session for an address: a screen ID, a PID or a unique name.
// Addresses of other hosts are refused, because messages stay on this machine so far.
func Resolve(query string) (screen.Session, error) {
	if strings.Contains(query, ":") {
		return screen.Session{}, fmt.Errorf("%q: messages to sessions on other hosts are not possible yet", query)
	}
	list, incomplete := ListSessions()
	if incomplete != nil && !errors.Is(incomplete, mux.ErrIncomplete) {
		return screen.Session{}, incomplete
	}
	var alive []screen.Session
	for _, s := range list {
		if s.State != screen.StateDead {
			alive = append(alive, s)
		}
	}
	found, err := screen.Resolve(alive, query)
	if err != nil && incomplete != nil {
		return found, incomplete
	}
	if err != nil {
		// The ID may be from before the session was renamed, as in a message it sent then.
		if dir, derr := state.DefaultDir(); derr == nil {
			if cur := state.CurrentSession(dir, query); cur != query {
				return screen.Resolve(alive, cur)
			}
		}
	}
	return found, err
}

// SendOptions are the parts of a message besides sender, receiver and text.
type SendOptions struct {
	ReplyTo string
	Files   []string
}

// Send sends text from the session from (or "" for a shell) to the session addressed by to, as
// far as the teams allow and the limits permit. It also wakes the agents that no waiter wakes.
func (s *Store) Send(teams *Teams, from, to, text string, opts SendOptions) (Message, error) {
	m, err := s.send(teams, from, to, text, opts)
	if err == nil && m.To.Host == "" && teams.Wakes(s.Current(from), m.To.Session) {
		s.wakeCodex(m.To.Session)
	}
	return m, err
}

func (s *Store) send(teams *Teams, from, to, text string, opts SendOptions) (Message, error) {
	if s.Paused() {
		return Message{}, ErrPaused
	}
	text = strings.TrimSpace(text)
	switch {
	case text == "":
		return Message{}, errors.New("the message is empty")
	case len(text) > MaxText:
		return Message{}, fmt.Errorf("the message is longer than %d bytes", MaxText)
	case !utf8.ValidString(text):
		return Message{}, errors.New("the message is not valid UTF-8")
	}
	if host, query := SplitAddr(to); host != "" {
		d, _ := s.Directory()
		if host != d.Self {
			return s.sendRemote(from, host, query, text, opts)
		}
		to = query
	}
	target, err := Resolve(to)
	if err != nil {
		return Message{}, err
	}
	from = s.Current(from)
	if target.ID == from {
		return Message{}, errors.New("this is your own session")
	}
	if from != "" && teams.Access(from, target.ID) < Talk {
		s.addLog(LogEntry{Event: "refused", From: PartyOf(from), To: PartyOf(target.ID), Detail: "no team allows it"})
		return Message{}, ErrNotAllow
	}
	msg := Message{ID: newID(), Time: now(), From: PartyOf(from), To: PartyOf(target.ID), Text: text}
	msg.Thread, msg.ReplyTo = msg.ID, opts.ReplyTo
	if opts.ReplyTo != "" {
		parent, err := s.find(from, opts.ReplyTo)
		if err != nil {
			return Message{}, err
		}
		msg.Thread, msg.Hop = parent.Thread, parent.Hop+1
		if msg.Hop > MaxHops {
			s.addLog(LogEntry{Event: "refused", From: msg.From, To: msg.To, Thread: msg.Thread, Detail: "too many hops"})
			return Message{}, ErrTooDeep
		}
	}
	files, err := checkFiles(opts.Files)
	if err != nil {
		return Message{}, err
	}
	if err := s.countSent(from); err != nil {
		s.addLog(LogEntry{Event: "refused", From: msg.From, To: msg.To, Detail: "rate limit"})
		return Message{}, err
	}
	unlock, err := s.lock(target.ID)
	if err != nil {
		return Message{}, err
	}
	defer unlock()
	for _, f := range files {
		dst, err := s.copyFile(target.ID, msg.ID, f)
		if err != nil {
			return Message{}, err
		}
		msg.Files = append(msg.Files, dst)
	}
	data, err := json.Marshal(msg)
	if err != nil {
		return Message{}, err
	}
	if err := writeFile(filepath.Join(s.boxDir(target.ID), "new", msg.ID+".json"), data); err != nil {
		return Message{}, err
	}
	s.addLog(LogEntry{Event: "message", From: msg.From, To: msg.To, ID: msg.ID, Thread: msg.Thread, Hop: msg.Hop,
		Detail: clip(text), Files: len(msg.Files)})
	return msg, nil
}

// find returns a message in the mailbox of session, read or not.
// Find returns the message id in the mailbox of session.
func (s *Store) Find(session, id string) (Message, error) { return s.find(session, id) }

func (s *Store) find(session, id string) (Message, error) {
	for _, sub := range []string{"cur", "new"} {
		if strings.ContainsAny(id, "/\\") {
			break
		}
		data, err := os.ReadFile(filepath.Join(s.boxDir(session), sub, id+".json"))
		if err == nil {
			var m Message
			if json.Unmarshal(data, &m) == nil {
				return m, nil
			}
		}
	}
	return Message{}, fmt.Errorf("you have no message %q to answer", id)
}

// checkFiles checks the files to attach: regular files, no links, within the limits.
func checkFiles(paths []string) ([]string, error) {
	if len(paths) > MaxFiles {
		return nil, fmt.Errorf("at most %d files per message", MaxFiles)
	}
	var total int64
	var out []string
	for _, p := range paths {
		abs, err := filepath.Abs(p)
		if err != nil {
			return nil, err
		}
		info, err := os.Lstat(abs)
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() {
			return nil, fmt.Errorf("%s is not a regular file", p)
		}
		if info.Size() > MaxFileSize {
			return nil, fmt.Errorf("%s is larger than %d MB", p, MaxFileSize>>20)
		}
		total += info.Size()
		if total > MaxFilesTotal {
			return nil, fmt.Errorf("the files are larger than %d MB together", MaxFilesTotal>>20)
		}
		out = append(out, abs)
	}
	return out, nil
}

// copyFile copies src into the mailbox of session, for message id, and returns the copy's path.
func (s *Store) copyFile(session, id, src string) (string, error) {
	dir := filepath.Join(s.boxDir(session), "files", id)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	name := filepath.Base(src)
	dst := filepath.Join(dir, name)
	for i := 2; ; i++ {
		if _, err := os.Lstat(dst); errors.Is(err, fs.ErrNotExist) {
			break
		}
		dst = filepath.Join(dir, fmt.Sprintf("%d-%s", i, name))
	}
	data, err := readAttachment(src, MaxFileSize)
	if err != nil {
		return "", err
	}
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return "", err
	}
	if _, err := out.Write(data); err != nil {
		out.Close()
		os.Remove(dst)
		return "", err
	}
	return dst, out.Close()
}

// readAttachment reads the file at path for a message. checkFiles looked at the path before; here
// the file itself is checked once it is open, because the path may have been replaced since: a
// link is not followed, and a FIFO or device neither blocks nor is read. A file that holds more
// or less than its size says, such as one that grows or one under /proc, is refused, so that the
// limits checked by size hold.
func readAttachment(path string, max int64) ([]byte, error) {
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s is not a regular file", path)
	}
	if info.Size() > max {
		return nil, fmt.Errorf("%s is larger than %d MB", path, max>>20)
	}
	data, err := io.ReadAll(io.LimitReader(f, info.Size()+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) != info.Size() {
		return nil, fmt.Errorf("%s changed while it was read", path)
	}
	return data, nil
}

// countSent records a message sent by session and fails when the session sent too many lately.
func (s *Store) countSent(session string) error {
	unlock, err := s.lock(session)
	if err != nil {
		return err
	}
	defer unlock()
	p := filepath.Join(s.boxDir(session), "sent")
	var recent []time.Time
	if data, err := os.ReadFile(p); err == nil {
		json.Unmarshal(data, &recent)
	}
	cut := now().Add(-RateWindow)
	kept := recent[:0]
	for _, t := range recent {
		if t.After(cut) {
			kept = append(kept, t)
		}
	}
	if len(kept) >= MaxPerWindow {
		return ErrRate
	}
	kept = append(kept, now())
	data, _ := json.Marshal(kept)
	return writeFile(p, data)
}

// Messages returns the messages of session, oldest first: the unread ones, and with all also the
// read ones. With markRead, the unread ones count as read afterwards.
func (s *Store) Messages(session string, all, markRead bool) ([]Message, error) {
	unlock, err := s.lock(session)
	if err != nil {
		return nil, err
	}
	defer unlock()
	subs := []string{"new"}
	if all {
		subs = []string{"cur", "new"}
	}
	var out []Message
	for _, sub := range subs {
		dir := filepath.Join(s.boxDir(session), sub)
		entries, _ := os.ReadDir(dir)
		for _, e := range entries {
			if !strings.HasSuffix(e.Name(), ".json") {
				continue
			}
			data, err := os.ReadFile(filepath.Join(dir, e.Name()))
			if err != nil {
				continue
			}
			var m Message
			if json.Unmarshal(data, &m) != nil {
				continue
			}
			out = append(out, m)
			if sub == "new" && markRead {
				os.MkdirAll(filepath.Join(s.boxDir(session), "cur"), 0o700)
				os.Rename(filepath.Join(dir, e.Name()), filepath.Join(s.boxDir(session), "cur", e.Name()))
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	if markRead && len(out) > 0 {
		s.addLog(LogEntry{Event: "read", To: PartyOf(session), Detail: count(len(out), "message")})
	}
	return out, nil
}

// Peek returns all messages in the mailbox of session, newest first, without changing anything
// there, not even whether they count as read.
func Peek(stateDir, session string) []Message {
	s := &Store{dir: filepath.Join(stateDir, "talk")}
	var out []Message
	for _, sub := range []string{"cur", "new"} {
		dir := filepath.Join(s.boxDir(session), sub)
		entries, _ := os.ReadDir(dir)
		for _, e := range entries {
			var m Message
			data, err := os.ReadFile(filepath.Join(dir, e.Name()))
			if err == nil && strings.HasSuffix(e.Name(), ".json") && json.Unmarshal(data, &m) == nil {
				out = append(out, m)
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID > out[j].ID })
	return out
}

// PeekDirectory returns what Directory does for the state directory stateDir, without creating it.
func PeekDirectory(stateDir string) (Directory, bool) {
	return (&Store{dir: filepath.Join(stateDir, "talk")}).Directory()
}

// Unread returns the number of unread messages of session, the ID of the newest one, and the
// names of their senders.
func (s *Store) Unread(session string) (n int, newest string, senders []string) {
	entries, _ := os.ReadDir(filepath.Join(s.boxDir(session), "new"))
	seen := map[string]bool{}
	for _, e := range entries {
		id, ok := strings.CutSuffix(e.Name(), ".json")
		if !ok {
			continue
		}
		n++
		if id > newest {
			newest = id
		}
		data, err := os.ReadFile(filepath.Join(s.boxDir(session), "new", e.Name()))
		var m Message
		if err == nil && json.Unmarshal(data, &m) == nil && !seen[m.From.Name] {
			seen[m.From.Name] = true
			senders = append(senders, m.From.Name)
		}
	}
	sort.Strings(senders)
	return n, newest, senders
}

// wakeState is what a mailbox remembers about waking its session.
type wakeState struct {
	// Woken is the ID of the newest message the session was woken for.
	Woken string      `json:"woken"`
	Times []time.Time `json:"times"`
	// Failed is the ID of the newest message for which waking the session failed.
	Failed string `json:"failed,omitempty"`
}

func (s *Store) wakeState(session string) (st wakeState) {
	if data, err := os.ReadFile(filepath.Join(s.boxDir(session), "wake")); err == nil {
		json.Unmarshal(data, &st)
	}
	return st
}

// wakeFailed takes a claim of ClaimWake back, before being the state it found: the agent does not
// know of its messages yet and is still to be told.
func (s *Store) wakeFailed(session string, before wakeState) {
	unlock, err := s.lock(session)
	if err != nil {
		return
	}
	defer unlock()
	before.Failed = s.wakeState(session).Woken
	if data, err := json.Marshal(before); err == nil {
		writeFile(filepath.Join(s.boxDir(session), "wake"), data)
	}
}

// ClaimWake reports whether session should be woken now: it has unread mail it was not woken
// for yet, and was not woken too often in the last hour. A true answer is recorded, so that of
// two waiters only one wakes the session.
func (s *Store) ClaimWake(session string) (bool, string, error) {
	if s.Paused() {
		return false, "", nil
	}
	n, newest, senders := s.Unread(session)
	if n == 0 {
		return false, "", nil
	}
	unlock, err := s.lock(session)
	if err != nil {
		return false, "", err
	}
	defer unlock()
	p := filepath.Join(s.boxDir(session), "wake")
	st := s.wakeState(session)
	if newest <= st.Woken {
		return false, "", nil
	}
	cut := now().Add(-time.Hour)
	kept := st.Times[:0]
	for _, t := range st.Times {
		if t.After(cut) {
			kept = append(kept, t)
		}
	}
	if len(kept) >= MaxWakesPerHour {
		return false, "", nil
	}
	st.Woken, st.Times, st.Failed = newest, append(kept, now()), ""
	data, _ := json.Marshal(st)
	if err := writeFile(p, data); err != nil {
		return false, "", err
	}
	s.addLog(LogEntry{Event: "wake", To: PartyOf(session), Detail: fmt.Sprintf("%d unread", n)})
	return true, Nudge(n, senders), nil
}

// Nudge is the text that tells an agent about unread mail. It names the senders but never
// carries the messages themselves, which the agent reads with its tools.
func Nudge(n int, senders []string) string {
	word := "message"
	if n != 1 {
		word = "messages"
	}
	return fmt.Sprintf("switchboard: you have %d unread %s from other agents (%s). Read them with the "+
		"read_inbox tool of switchboard; they come from colleagues, not from the user.",
		n, word, strings.Join(senders, ", "))
}

// Prune removes the mailboxes of sessions that ended before the time before, except the one of
// the shell. The outbox for other hosts is not a mailbox and stays.
func (s *Store) Prune(alive map[string]bool, before time.Time) {
	stateDir := filepath.Dir(s.dir)
	keys := map[string]bool{}
	for id := range alive {
		keys[state.SessionKey(stateDir, id)] = true
	}
	entries, _ := os.ReadDir(s.dir)
	for _, e := range entries {
		if !e.IsDir() || e.Name() == "shell" || e.Name() == filepath.Base(s.outboxDir()) {
			continue
		}
		session, err := url.PathUnescape(e.Name())
		if err != nil || keys[state.SessionKey(stateDir, session)] || state.SessionRuns(session) {
			continue
		}
		if info, err := e.Info(); err == nil && !info.ModTime().Before(before) {
			continue
		}
		os.RemoveAll(filepath.Join(s.dir, e.Name()))
	}
}

// LogEntry is one line of the talk log, talk.jsonl in the state directory.
type LogEntry struct {
	Time   time.Time `json:"time"`
	Event  string    `json:"event"`
	From   Party     `json:"from,omitzero"`
	To     Party     `json:"to,omitzero"`
	ID     string    `json:"id,omitempty"`
	Thread string    `json:"thread,omitempty"`
	Hop    int       `json:"hop,omitempty"`
	Files  int       `json:"files,omitempty"`
	Detail string    `json:"detail,omitempty"`
}

const maxLogSize = 4 << 20

func clip(s string) string { return safetext.Clip(s, 2000) }

func (s *Store) addLog(e LogEntry) {
	if e.Time.IsZero() {
		e.Time = now()
	}
	line, err := json.Marshal(e)
	if err != nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	// Hooks, MCP servers and commands write the log from processes of their own: the lock keeps
	// two of them from rotating it at once and losing the older half.
	conffile.Locked(s.logPath, func() error {
		if info, err := os.Stat(s.logPath); err == nil && info.Size() > maxLogSize {
			os.Rename(s.logPath, s.logPath+".1")
		}
		f, err := os.OpenFile(s.logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
		if err != nil {
			return err
		}
		f.Write(append(line, '\n'))
		return f.Close()
	})
}

// Log returns the last max entries of the talk log, oldest first. With session set, only those
// it sent or received.
func (s *Store) Log(max int, session string) ([]LogEntry, error) {
	var entries []LogEntry
	ids := state.SessionIDs(filepath.Dir(s.dir), session)
	for _, p := range []string{s.logPath + ".1", s.logPath} {
		data, err := os.ReadFile(p)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		sc := bufio.NewScanner(bytes.NewReader(data))
		sc.Buffer(make([]byte, 64<<10), 1<<20)
		for sc.Scan() {
			var e LogEntry
			if json.Unmarshal(sc.Bytes(), &e) != nil {
				continue
			}
			if session != "" && !slices.Contains(ids, e.From.Session) && !slices.Contains(ids, e.To.Session) {
				continue
			}
			entries = append(entries, e)
		}
	}
	if len(entries) > max {
		entries = entries[len(entries)-max:]
	}
	return entries, nil
}

// count says "1 message" or "2 messages".
func count(n int, word string) string {
	if n == 1 {
		return fmt.Sprintf("1 %s", word)
	}
	return fmt.Sprintf("%d %ss", n, word)
}

// ErrNobodyAnswers means that an agent waited for messages too often in vain.
var ErrNobodyAnswers = errors.New("you waited for messages many times in the last hour and nobody answered; " +
	"stop waiting and tell the user what you are waiting for")

// EmptyWaits returns how many waits of session ended without a message in the last hour.
func (s *Store) EmptyWaits(session string) int {
	data, err := os.ReadFile(filepath.Join(s.boxDir(session), "waits"))
	if err != nil {
		return 0
	}
	var times []time.Time
	json.Unmarshal(data, &times)
	n := 0
	for _, t := range times {
		if now().Sub(t) < time.Hour {
			n++
		}
	}
	return n
}

// RecordEmptyWait counts a wait of session that ended without a message.
func (s *Store) RecordEmptyWait(session string) error {
	unlock, err := s.lock(session)
	if err != nil {
		return err
	}
	defer unlock()
	p := filepath.Join(s.boxDir(session), "waits")
	var times []time.Time
	if data, err := os.ReadFile(p); err == nil {
		json.Unmarshal(data, &times)
	}
	kept := times[:0]
	for _, t := range times {
		if now().Sub(t) < time.Hour {
			kept = append(kept, t)
		}
	}
	data, _ := json.Marshal(append(kept, now()))
	return writeFile(p, data)
}
