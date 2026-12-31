package talk

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/jagottsicher/switchboard/internal/screen"
)

// Messages to sessions on other hosts go through a relay: switchboard on the machine that reaches
// all hosts over ssh, usually where the overview runs. A message to HOST:SESSION waits in the
// outbox of the sender's machine until the relay fetches it, delivers it into the receiver's
// mailbox on the other host, and acknowledges it, which removes it from the outbox. The relay
// also tells every host which sessions on other hosts its sessions may see and talk to: the
// directory.

// MaxRemoteFiles is how many bytes of files one message to another host may carry; they travel
// inline through the ssh connection of the relay.
var MaxRemoteFiles = int64(8 << 20)

// RemoteAgent is a session on another host in the directory.
type RemoteAgent struct {
	Host    string    `json:"host"`
	Session string    `json:"session"`
	Name    string    `json:"name"`
	Status  string    `json:"status,omitempty"`
	Message string    `json:"message,omitempty"`
	Dir     string    `json:"dir,omitempty"`
	Deaf    bool      `json:"deaf,omitempty"` // see Reach.Deaf
	Seen    time.Time `json:"seen"`           // when the relay saw this status
	// Access tells, per session of this machine, what it may do with this agent: "see" or "talk".
	Access map[string]string `json:"access"`
}

// Addr returns HOST:SESSION.
func (a RemoteAgent) Addr() string { return a.Host + ":" + a.Session }

// Directory is what the relay last told this machine.
type Directory struct {
	// Self is the name of this machine among the hosts of the relay.
	Self    string        `json:"self"`
	Relay   string        `json:"relay"` // the name of the relay's machine
	Updated time.Time     `json:"updated"`
	Agents  []RemoteAgent `json:"agents"`
}

// DirectoryStale is the age from which the directory no longer counts, because no relay runs.
var DirectoryStale = 2 * time.Minute

func (s *Store) directoryPath() string { return filepath.Join(s.dir, "directory.json") }

// SetDirectory stores the directory the relay sent.
func (s *Store) SetDirectory(d Directory) error {
	data, err := json.Marshal(d)
	if err != nil {
		return err
	}
	old, fresh := s.Directory()
	if err := writeFile(s.directoryPath(), data); err != nil {
		return err
	}
	// Two relays that serve the same host may decide differently about the same message, and
	// keep replacing each other's directory.
	if fresh && old.Relay != "" && old.Relay != d.Relay {
		return fmt.Errorf("%w: %s sent its directory %s ago", ErrRelayConflict, old.Relay,
			now().Sub(old.Updated).Round(time.Second))
	}
	return nil
}

// Directory returns the directory the relay last sent, and whether there is a current one.
func (s *Store) Directory() (Directory, bool) {
	var d Directory
	data, err := os.ReadFile(s.directoryPath())
	if err != nil || json.Unmarshal(data, &d) != nil {
		return Directory{}, false
	}
	return d, now().Sub(d.Updated) < DirectoryStale
}

// RemoteFor returns the agents on other hosts that session may see, with the access.
func (d Directory) RemoteFor(session string) []RemoteAgent {
	var out []RemoteAgent
	for _, a := range d.Agents {
		if acc := a.Access[session]; acc == "see" || acc == "talk" {
			out = append(out, a)
		}
	}
	return out
}

// FindRemote finds an agent of the directory for session by HOST:QUERY, where QUERY is a session
// ID, a PID or a unique name.
func (d Directory) FindRemote(session, host, query string) (RemoteAgent, error) {
	var matches []RemoteAgent
	for _, a := range d.RemoteFor(session) {
		if a.Host != host {
			continue
		}
		pid, _, _ := strings.Cut(a.Session, ".")
		if a.Session == query || a.Name == query || pid == query {
			matches = append(matches, a)
		}
	}
	switch len(matches) {
	case 0:
		return RemoteAgent{}, fmt.Errorf("no agent %s:%s in your teams; see list_agents", host, query)
	case 1:
		return matches[0], nil
	}
	return RemoteAgent{}, fmt.Errorf("%s:%s names several sessions; use the full session ID", host, query)
}

// ErrRefused means that a message from another host breaks a limit, so that it will never be
// taken. The relay returns it to its sender at once instead of trying again.
var ErrRefused = errors.New("refused")

// ErrRelayConflict means that another relay sent this machine its directory a short while ago.
// The new directory is stored all the same, so that a relay can move to another machine.
var ErrRelayConflict = errors.New("another relay serves this host too")

// ErrTooOld means that the switchboard on another host does not know an operation yet, because
// it is older than this one.
var ErrTooOld = errors.New("the switchboard there is too old for this; update it")

// ErrNoRelay means that no relay has told this machine about other hosts lately.
var ErrNoRelay = errors.New("no relay has told this machine about other hosts lately; messages to other " +
	"hosts need switchboard talk relay, or the overview, running on the machine that reaches all hosts")

// sendRemote puts a message to HOST:QUERY into the outbox, for the relay.
func (s *Store) sendRemote(from, host, query, text string, opts SendOptions) (Message, error) {
	d, ok := s.Directory()
	if !ok {
		return Message{}, ErrNoRelay
	}
	target, err := d.FindRemote(from, host, query)
	if err != nil && from != "" {
		return Message{}, err
	}
	if from == "" && err != nil {
		// A shell outside any session may write to any agent the relay knows.
		for _, a := range d.Agents {
			if a.Host == host && (a.Session == query || a.Name == query) {
				target, err = a, nil
			}
		}
		if err != nil {
			return Message{}, err
		}
	}
	if from != "" && target.Access[from] != "talk" {
		s.addLog(LogEntry{Event: "refused", From: PartyOf(from), To: Party{Host: host, Session: target.Session,
			Name: target.Name}, Detail: "no team allows it"})
		return Message{}, ErrNotAllow
	}
	msg := Message{ID: newID(), Time: now(), From: PartyOf(from), Text: text,
		To: Party{Host: host, Session: target.Session, Name: target.Name}}
	msg.Thread = msg.ID
	if opts.ReplyTo != "" {
		parent, err := s.find(from, opts.ReplyTo)
		if err != nil {
			return Message{}, err
		}
		msg.Thread, msg.Hop = parent.Thread, parent.Hop+1
		msg.ReplyTo = parent.OrigID
		if msg.ReplyTo == "" {
			msg.ReplyTo = parent.ID
		}
		if msg.Hop > MaxHops {
			s.addLog(LogEntry{Event: "refused", From: msg.From, To: msg.To, Thread: msg.Thread, Detail: "too many hops"})
			return Message{}, ErrTooDeep
		}
	}
	files, err := checkFiles(opts.Files)
	if err != nil {
		return Message{}, err
	}
	var total int64
	for _, f := range files {
		if info, err := os.Stat(f); err == nil {
			total += info.Size()
		}
	}
	if total > MaxRemoteFiles {
		return Message{}, fmt.Errorf("files to other hosts may have %d MB together", MaxRemoteFiles>>20)
	}
	if err := s.countSent(from); err != nil {
		return Message{}, err
	}
	box := s.outboxDir()
	for _, f := range files {
		dst, err := s.copyInto(filepath.Join(box, "files", msg.ID), f)
		if err != nil {
			return Message{}, err
		}
		msg.Files = append(msg.Files, dst)
	}
	data, err := json.Marshal(msg)
	if err != nil {
		return Message{}, err
	}
	if err := writeFile(filepath.Join(box, msg.ID+".json"), data); err != nil {
		return Message{}, err
	}
	s.addLog(LogEntry{Event: "queued", From: msg.From, To: msg.To, ID: msg.ID, Thread: msg.Thread, Hop: msg.Hop,
		Detail: clip(text), Files: len(msg.Files)})
	return msg, nil
}

func (s *Store) outboxDir() string { return filepath.Join(s.dir, "outbox") }

// File is an attached file on its way to another host.
type File struct {
	Name string `json:"name"`
	Data []byte `json:"data"`
}

// Outgoing is a message in the outbox, with its files.
type Outgoing struct {
	Message Message `json:"message"`
	Files   []File  `json:"files,omitempty"`
}

// Outbox returns the messages waiting for the relay, oldest first.
func (s *Store) Outbox() ([]Outgoing, error) {
	out, _, err := s.OutboxPage("", 0)
	return out, err
}

// encodedSize is about how many bytes n bytes of a file take in a protocol line: base64, and a
// little JSON around it.
func encodedSize(n int64) int64 { return (n+2)/3*4 + 64 }

// OutboxPage returns the messages waiting for the relay whose ID sorts after after, oldest first,
// as many as fit into maxBytes in the protocol, but always at least one. more reports that messages
// were left out for lack of room. A maxBytes of 0 or less means no limit. Paging keeps a few large
// messages, for instance for a host that is offline, from making the response too large to carry,
// and from holding up the messages behind them.
func (s *Store) OutboxPage(after string, maxBytes int64) (out []Outgoing, more bool, err error) {
	entries, err := os.ReadDir(s.outboxDir())
	if errors.Is(err, fs.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	// The names are the message IDs, which sort by time.
	var names []string
	for _, e := range entries {
		id, ok := strings.CutSuffix(e.Name(), ".json")
		if ok && id > after {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	var used int64
	for _, name := range names {
		data, err := os.ReadFile(filepath.Join(s.outboxDir(), name))
		if err != nil {
			continue
		}
		var o Outgoing
		if json.Unmarshal(data, &o.Message) != nil {
			continue
		}
		size := int64(len(data))
		for _, f := range o.Message.Files {
			if info, err := os.Stat(f); err == nil {
				size += encodedSize(info.Size())
			}
		}
		if maxBytes > 0 && len(out) > 0 && used+size > maxBytes {
			return out, true, nil
		}
		used += size
		for _, f := range o.Message.Files {
			if b, err := os.ReadFile(f); err == nil {
				o.Files = append(o.Files, File{Name: filepath.Base(f), Data: b})
			}
		}
		out = append(out, o)
	}
	return out, false, nil
}

// validID reports whether id can be a message ID, and so a file name in the outbox: not empty, no
// path separators, and not starting with a dot, which would make ".." the outbox itself.
func validID(id string) bool {
	return id != "" && !strings.ContainsAny(id, "/\\") && !strings.HasPrefix(id, ".")
}

// OutboxSender returns the session that queued the message id in the outbox, "" for a shell, and
// false if there is no such message.
func (s *Store) OutboxSender(id string) (string, bool) {
	if !validID(id) {
		return "", false
	}
	data, err := os.ReadFile(filepath.Join(s.outboxDir(), id+".json"))
	if err != nil {
		return "", false
	}
	var m Message
	if json.Unmarshal(data, &m) != nil {
		return "", false
	}
	return m.From.Session, true
}

// AckOutbox removes the messages with the given IDs from the outbox.
func (s *Store) AckOutbox(ids []string) {
	for _, id := range ids {
		if !validID(id) {
			continue
		}
		os.Remove(filepath.Join(s.outboxDir(), id+".json"))
		os.RemoveAll(filepath.Join(s.outboxDir(), "files", id))
	}
}

// seenLimit is how many original IDs a mailbox remembers to drop messages delivered twice.
const seenLimit = 1000

// Deliver puts a message from another host into the mailbox of the session it is for. The message
// gets an ID of this machine, so that the clock of the other host cannot keep it from waking the
// session, and a message delivered twice is dropped. It returns the message as stored.
func (s *Store) Deliver(o Outgoing) (Message, error) {
	m, err := s.deliver(o)
	if err == nil && m.Wake {
		s.wakeCodex(m.To.Session)
	}
	return m, err
}

func (s *Store) deliver(o Outgoing) (Message, error) {
	m := o.Message
	if m.To.Session == "" {
		return Message{}, errors.New("the message has no receiver")
	}
	if err := checkIncoming(o); err != nil {
		return Message{}, err
	}
	list, err := ListSessions()
	if err != nil {
		// Not knowing is no reason to give up: the relay tries again.
		return Message{}, fmt.Errorf("listing the sessions: %w", err)
	}
	// It may have been renamed since the message was addressed.
	m.To.Session = s.Current(m.To.Session)
	found := false
	for _, x := range list {
		if x.ID == m.To.Session && x.State != screen.StateDead {
			found = true
		}
	}
	if !found {
		return Message{}, fmt.Errorf("session %s has ended", m.To.Session)
	}
	if err := checkInvited(m); err != nil {
		return Message{}, err
	}
	m.Invited = nil
	orig := m.OrigID
	if orig == "" {
		orig = m.ID
	}
	unlock, err := s.lock(m.To.Session)
	if err != nil {
		return Message{}, err
	}
	defer unlock()
	seenPath := filepath.Join(s.boxDir(m.To.Session), "seen")
	var seen []string
	if data, err := os.ReadFile(seenPath); err == nil {
		json.Unmarshal(data, &seen)
	}
	for _, id := range seen {
		if id == orig {
			return m, nil
		}
	}
	m.OrigID, m.ID = orig, newID()
	m.To.Host = ""
	m.Files = nil
	for _, f := range o.Files {
		name := filepath.Base(f.Name)
		if name == "." || name == ".." || name == "/" || name == "" {
			continue
		}
		if int64(len(f.Data)) > MaxFileSize {
			return Message{}, fmt.Errorf("file %s is too large", name)
		}
		dst, err := s.writeInto(filepath.Join(s.boxDir(m.To.Session), "files", m.ID), name, f.Data)
		if err != nil {
			return Message{}, err
		}
		m.Files = append(m.Files, dst)
	}
	data, err := json.Marshal(m)
	if err != nil {
		return Message{}, err
	}
	if err := writeFile(filepath.Join(s.boxDir(m.To.Session), "new", m.ID+".json"), data); err != nil {
		return Message{}, err
	}
	seen = append(seen, orig)
	if len(seen) > seenLimit {
		seen = seen[len(seen)-seenLimit:]
	}
	if b, err := json.Marshal(seen); err == nil {
		writeFile(seenPath, b)
	}
	s.addLog(LogEntry{Event: "message", From: m.From, To: m.To, ID: m.ID, Thread: m.Thread, Hop: m.Hop,
		Detail: clip(m.Text), Files: len(m.Files)})
	return m, nil
}

// Bounce tells session, or the shell for "", that a message could not be delivered.
func (s *Store) Bounce(session string, m Message, reason string) {
	note := Message{ID: newID(), Time: now(), From: Party{Name: systemName}, To: PartyOf(session),
		Text: fmt.Sprintf("Your message %s to %s could not be delivered: %s.", m.ID, m.To.Addr(), reason)}
	note.Thread = note.ID
	data, err := json.Marshal(note)
	if err != nil {
		return
	}
	unlock, err := s.lock(session)
	if err != nil {
		return
	}
	defer unlock()
	writeFile(filepath.Join(s.boxDir(session), "new", note.ID+".json"), data)
	s.addLog(LogEntry{Event: "bounced", From: m.From, To: m.To, ID: m.ID, Detail: reason})
}

// copyInto copies src into dir and returns the path of the copy.
func (s *Store) copyInto(dir, src string) (string, error) {
	data, err := readAttachment(src, MaxFileSize)
	if err != nil {
		return "", err
	}
	return s.writeInto(dir, filepath.Base(src), data)
}

// writeInto writes data as a new file name in dir, adding a number if the name is taken.
func (s *Store) writeInto(dir, name string, data []byte) (string, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	dst := filepath.Join(dir, name)
	for i := 2; ; i++ {
		if _, err := os.Lstat(dst); errors.Is(err, fs.ErrNotExist) {
			break
		}
		dst = filepath.Join(dir, strconv.Itoa(i)+"-"+name)
	}
	return dst, os.WriteFile(dst, data, 0o600)
}

// BounceNote is the note for the sender of a message that could not be delivered, to be
// delivered on the sender's machine.
func BounceNote(m Message, reason string) Outgoing {
	// The reason may come from another host: the note must keep the limits of Deliver itself.
	reason = strings.ToValidUTF8(reason, "?")
	if len(reason) > 500 {
		cut := 500
		for cut > 0 && !utf8.RuneStart(reason[cut]) {
			cut--
		}
		reason = reason[:cut] + "…"
	}
	note := Message{ID: newID(), Time: now(), From: Party{Name: systemName}, To: Party{Session: m.From.Session},
		Text: fmt.Sprintf("Your message %s to %s could not be delivered: %s.", m.ID, m.To.Addr(), reason)}
	note.Thread = note.ID
	// A message bounced twice, because its acknowledgement got lost, gets one note: Deliver drops
	// the second by this ID.
	note.OrigID = "bounce:" + m.ID
	// The sender may be waiting for an answer that will not come.
	note.Wake = true
	return Outgoing{Message: note}
}

// checkIncoming checks a message from another host against the limits a message sent on this
// machine has to keep. The sending host may belong to someone else.
func checkIncoming(o Outgoing) error {
	m := o.Message
	var total int64
	for _, f := range o.Files {
		total += int64(len(f.Data))
	}
	switch {
	case len(o.Files) > MaxFiles:
		return fmt.Errorf("%w: %d files, at most %d may come with a message", ErrRefused, len(o.Files), MaxFiles)
	case total > MaxRemoteFiles:
		return fmt.Errorf("%w: files of %d bytes, at most %d may come from another host", ErrRefused, total, MaxRemoteFiles)
	case len(m.Text) > MaxText:
		return fmt.Errorf("%w: a text of %d bytes, at most %d are allowed", ErrRefused, len(m.Text), MaxText)
	case !utf8.ValidString(m.Text):
		return fmt.Errorf("%w: the text is not valid UTF-8", ErrRefused)
	case m.Hop > MaxHops:
		return fmt.Errorf("%w: %d hops, at most %d are allowed", ErrRefused, m.Hop, MaxHops)
	}
	return nil
}

// TryRelayLock takes the lock that lets one relay run on this machine, without waiting. It
// returns false if another relay holds it.
func (s *Store) TryRelayLock() (func(), bool) {
	f, err := os.OpenFile(filepath.Join(s.dir, "relay.lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, false
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		return nil, false
	}
	return func() {
		syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
		f.Close()
	}, true
}

// FromRelay reports whether the message came through the relay: from another host, or a note of
// the relay. Its Wake decides about waking then.
func (m Message) FromRelay() bool { return m.From.Host != "" || m.OrigID != "" }
