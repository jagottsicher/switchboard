// Package chat stores the messages that people write to each other: the owner of a machine and
// the guests of its SSH server. Chat is for people only. It never types into a session, and
// agents do not read it.
//
// Each room is one file of JSON lines under $XDG_STATE_HOME/switchboard/chat. Writers append
// under a file lock, so that several processes (the overview, the guest server, the command
// line) can post at the same time.
package chat

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"os/user"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jagottsicher/switchboard/internal/conffile"
	"github.com/jagottsicher/switchboard/internal/safetext"
	"github.com/jagottsicher/switchboard/internal/state"
)

// Role tells who wrote a message. It is set by switchboard, never taken from what someone
// typed, so that a guest cannot pass as the owner.
type Role string

// The roles of the writers of messages.
const (
	RoleOwner Role = "owner"
	RoleGuest Role = "guest"
)

// Limits. Variables so that tests can lower them.
var (
	// MaxText is the most bytes a message may have.
	MaxText = 4096
	// MaxName is the most bytes of the name of a writer.
	MaxName = 64
	// RateLimit is how many messages one writer may post to a room per minute.
	RateLimit = 30
	// DefaultKeep is how many messages a room keeps unless the store is told otherwise; older
	// ones are removed when it grows past the limit and keepSlack.
	DefaultKeep = 1000
	// DefaultKeepFor is how long a room keeps messages unless the store is told otherwise.
	DefaultKeepFor = 30 * 24 * time.Hour
	// MaxFile is the largest file that can be shared in a room.
	MaxFile int64 = 25 << 20
)

// keepSlack lets a room grow a little past Keep before it is cut, so that not every post
// rewrites the file.
const keepSlack = 100

// Errors.
var (
	ErrRoom     = errors.New("invalid room")
	ErrEmpty    = errors.New("the message is empty")
	ErrTooLong  = errors.New("the message is too long")
	ErrTooMany  = errors.New("too many messages; wait a minute")
	ErrNoName   = errors.New("the writer has no name")
	ErrNotFound = errors.New("no such file")
)

// Msg is one message of a room.
type Msg struct {
	// ID orders the messages of a room: a later message has a greater ID.
	ID   string    `json:"id"`
	Time time.Time `json:"time"`
	From string    `json:"from"`
	Role Role      `json:"role"`
	Text string    `json:"text,omitempty"`
	// File is set for a message that shares a file.
	File *File `json:"file,omitempty"`
	// Event is set for a message that tells what happened to the room instead of carrying text,
	// such as EventReset.
	Event string `json:"event,omitempty"`
}

// EventReset marks the message that is left when the owner clears a room for everyone.
const EventReset = "reset"

// File describes a file shared in a room.
type File struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
}

// SessionRoom returns the room of the session with the key key, such as "41207.billing" or
// "pi:41207.billing".
func SessionRoom(key string) string { return "s:" + key }

// DirectRoom returns the room of two people, the same for both orders.
func DirectRoom(a, b string) string {
	if b < a {
		a, b = b, a
	}
	return "d:" + a + "+" + b
}

// Session returns the session key of a session room.
func Session(room string) (string, bool) {
	return strings.CutPrefix(room, "s:")
}

// Members returns the two people of a direct room.
func Members(room string) (a, b string, ok bool) {
	rest, ok := strings.CutPrefix(room, "d:")
	if !ok {
		return "", "", false
	}
	return strings.Cut(rest, "+")
}

// ValidRoom reports whether room is a room name: a session room or a direct room, at most
// 200 bytes of valid UTF-8 without control characters.
func ValidRoom(room string) error {
	if len(room) > 200 || !utf8.ValidString(room) || strings.IndexFunc(room, unsafeRune) >= 0 {
		return fmt.Errorf("%w %q", ErrRoom, room)
	}
	if key, ok := Session(room); ok && key != "" {
		return nil
	}
	if a, b, ok := Members(room); ok && a != "" && b != "" && !strings.Contains(b, "+") {
		return nil
	}
	return fmt.Errorf("%w %q", ErrRoom, room)
}

// unsafeRune reports runes that must not appear in names: control characters, and the
// characters that change the direction of text, which could make one name look like another.
func unsafeRune(r rune) bool {
	return unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r)
}

// CleanName returns name as it is stored and shown: one line, without characters that change
// the direction of text, trimmed and clipped.
func CleanName(name string) string {
	name = strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Bidi_Control, r) {
			return -1
		}
		return r
	}, safetext.Line(name))
	return safetext.Clip(strings.TrimSpace(name), MaxName)
}

// CleanText returns text as it is stored and shown: line breaks stay, other control
// characters and characters that change the direction of text go, and blank lines at the
// start and end are removed.
func CleanText(text string) string {
	text = strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Bidi_Control, r) {
			return -1
		}
		return r
	}, safetext.Text(text))
	return strings.Trim(text, "\n ")
}

// Store holds the rooms of one machine.
type Store struct {
	dir     string
	now     func() time.Time
	keep    int
	keepFor time.Duration
}

// Open returns the store in dir, or in the chat directory under the state directory if dir is
// empty. The directory is created when the first message is posted.
func Open(dir string) (*Store, error) {
	if dir == "" {
		base, err := state.DefaultDir()
		if err != nil {
			return nil, err
		}
		dir = filepath.Join(base, "chat")
	}
	return &Store{dir: dir, now: time.Now, keep: DefaultKeep, keepFor: DefaultKeepFor}, nil
}

// SetRetention sets how many messages a room keeps and for how long; 0 keeps the default.
// Every process that posts must set the same values, since the one that posts cuts the room.
func (s *Store) SetRetention(keep int, keepFor time.Duration) {
	s.keep, s.keepFor = DefaultKeep, DefaultKeepFor
	if keep > 0 {
		s.keep = keep
	}
	if keepFor > 0 {
		s.keepFor = keepFor
	}
}

// Dir returns the directory of the store.
func (s *Store) Dir() string { return s.dir }

func (s *Store) roomPath(room string) string {
	return filepath.Join(s.dir, url.PathEscape(room)+".jsonl")
}

func (s *Store) cursorPath(reader, room string) string {
	return filepath.Join(s.dir, "read", url.PathEscape(reader), url.PathEscape(room))
}

func (s *Store) clearPath(reader, room string) string {
	return filepath.Join(s.dir, "clear", url.PathEscape(reader), url.PathEscape(room))
}

// newID returns an ID that sorts after the IDs made before it on this machine.
func (s *Store) newID(after string) string {
	var b [3]byte
	rand.Read(b[:])
	id := fmt.Sprintf("%016x%s", s.now().UnixNano(), hex.EncodeToString(b[:]))
	if id <= after {
		// The clock went back: keep the order of the room.
		id = after[:min(len(after), 16)] + "~" + hex.EncodeToString(b[:])
		if id <= after {
			id = after + "~"
		}
	}
	return id
}

// Post adds a message from from, who has the role role, to room and returns it.
func (s *Store) Post(room, from string, role Role, text string) (Msg, error) {
	text = CleanText(text)
	switch {
	case text == "":
		return Msg{}, ErrEmpty
	case len(text) > MaxText:
		return Msg{}, fmt.Errorf("%w (%d bytes, at most %d)", ErrTooLong, len(text), MaxText)
	}
	return s.add(room, Msg{From: from, Role: role, Text: text})
}

// add stores m in room after checking it, giving it its ID and time.
func (s *Store) add(room string, m Msg) (Msg, error) {
	if err := ValidRoom(room); err != nil {
		return Msg{}, err
	}
	m.From = CleanName(m.From)
	if m.From == "" {
		return Msg{}, ErrNoName
	}
	if m.Role != RoleOwner && m.Role != RoleGuest {
		return Msg{}, fmt.Errorf("invalid role %q", m.Role)
	}
	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return Msg{}, err
	}
	path := s.roomPath(room)
	err := conffile.Locked(path, func() error {
		msgs, err := readFile(path)
		if err != nil {
			return err
		}
		now := s.now()
		recent := 0
		for _, old := range msgs {
			if old.From == m.From && old.Role == m.Role && now.Sub(old.Time) < time.Minute {
				recent++
			}
		}
		if recent >= RateLimit {
			return ErrTooMany
		}
		last := ""
		if len(msgs) > 0 {
			last = msgs[len(msgs)-1].ID
		}
		m.ID, m.Time = s.newID(last), now
		msgs = append(msgs, m)
		if kept := s.retain(msgs); len(kept) < len(msgs) {
			return writeFile(path, kept)
		}
		line, err := json.Marshal(m)
		if err != nil {
			return err
		}
		f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
		if err != nil {
			return err
		}
		_, err = f.Write(append(line, '\n'))
		return errors.Join(err, f.Close())
	})
	if err != nil {
		return Msg{}, err
	}
	return m, nil
}

// retain returns the messages a room keeps: those of the time it keeps messages for, at most as
// many as it keeps, once the room has grown past that number and keepSlack or holds old ones.
func (s *Store) retain(msgs []Msg) []Msg {
	cut := s.expired(msgs)
	if len(msgs)-cut > s.keep+keepSlack {
		cut = len(msgs) - s.keep
	}
	return msgs[cut:]
}

// expired returns how many of msgs, oldest first, are older than the room keeps messages.
func (s *Store) expired(msgs []Msg) int {
	limit := s.now().Add(-s.keepFor)
	cut := 0
	for cut < len(msgs) && msgs[cut].Time.Before(limit) {
		cut++
	}
	return cut
}

// readFile reads the messages of a room file. Lines that cannot be read are skipped: one
// damaged line must not hide the rest of the room.
func readFile(path string) ([]Msg, error) {
	f, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var msgs []Msg
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64<<10), 1<<20)
	for sc.Scan() {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 {
			continue
		}
		var m Msg
		if json.Unmarshal(line, &m) != nil || m.ID == "" {
			continue
		}
		// What is shown is cleaned again, in case the file was written by something else.
		m.From, m.Text = CleanName(m.From), CleanText(m.Text)
		if m.File != nil {
			m.File.Name = CleanName(m.File.Name)
		}
		msgs = append(msgs, m)
	}
	return msgs, sc.Err()
}

// writeFile replaces a room file with msgs.
func writeFile(path string, msgs []Msg) error {
	var buf bytes.Buffer
	for _, m := range msgs {
		line, err := json.Marshal(m)
		if err != nil {
			return err
		}
		buf.Write(append(line, '\n'))
	}
	return state.WriteAtomic(path, buf.Bytes())
}

// Read returns the last n messages of room, oldest first; all of them if n is 0 or less.
// Messages older than the room keeps them, and more than it keeps, are left out, even before a
// post removes them from the file, so that a room nobody writes in does not show them either.
func (s *Store) Read(room string, n int) ([]Msg, error) {
	return s.read(room, "", n)
}

// ReadFor returns what Read does, without the messages reader has cleared for themselves.
func (s *Store) ReadFor(reader, room string, n int) ([]Msg, error) {
	return s.read(room, s.cleared(reader, room), n)
}

func (s *Store) read(room, after string, n int) ([]Msg, error) {
	if err := ValidRoom(room); err != nil {
		return nil, err
	}
	msgs, err := readFile(s.roomPath(room))
	if err != nil {
		return nil, err
	}
	msgs = msgs[s.expired(msgs):]
	// The file may hold a few more than the room keeps, until the next post cuts it.
	if len(msgs) > s.keep {
		msgs = msgs[len(msgs)-s.keep:]
	}
	if after != "" {
		i := 0
		for i < len(msgs) && msgs[i].ID <= after {
			i++
		}
		msgs = msgs[i:]
	}
	if n > 0 && len(msgs) > n {
		msgs = msgs[len(msgs)-n:]
	}
	return msgs, nil
}

// cleared returns the ID of the last message reader cleared in room, or "".
func (s *Store) cleared(reader, room string) string {
	if reader = CleanName(reader); reader == "" || ValidRoom(room) != nil {
		return ""
	}
	data, err := os.ReadFile(s.clearPath(reader, room))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

// Clear hides the messages room holds now from reader, and only from reader: the others still
// see them. It also marks them read.
func (s *Store) Clear(reader, room string) error {
	msgs, err := s.Read(room, 1)
	if err != nil || len(msgs) == 0 {
		return err
	}
	if reader = CleanName(reader); reader == "" {
		return ErrNoName
	}
	id := msgs[0].ID
	path := s.clearPath(reader, room)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	if err := state.WriteAtomic(path, []byte(id+"\n")); err != nil {
		return err
	}
	return s.MarkRead(reader, room, id)
}

// Reset removes every message of room, and the files shared in it, for everyone. One message of
// by, the owner, is left, which says that by cleared the room, so that nobody wonders where the
// messages went. Only the owner may reset a room; callers check that.
func (s *Store) Reset(room, by string) (Msg, error) {
	if err := ValidRoom(room); err != nil {
		return Msg{}, err
	}
	m := Msg{From: CleanName(by), Role: RoleOwner, Event: EventReset}
	if m.From == "" {
		return Msg{}, ErrNoName
	}
	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return Msg{}, err
	}
	path := s.roomPath(room)
	err := conffile.Locked(path, func() error {
		msgs, err := readFile(path)
		if err != nil {
			return err
		}
		last := ""
		if len(msgs) > 0 {
			last = msgs[len(msgs)-1].ID
		}
		m.ID, m.Time = s.newID(last), s.now()
		return writeFile(path, []Msg{m})
	})
	if err != nil {
		return Msg{}, err
	}
	return m, s.PruneFiles()
}

// Rooms returns the rooms that have messages, sorted.
func (s *Store) Rooms() ([]string, error) {
	entries, err := os.ReadDir(s.dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var rooms []string
	for _, e := range entries {
		name, ok := strings.CutSuffix(e.Name(), ".jsonl")
		if !ok || !e.Type().IsRegular() {
			continue
		}
		room, err := url.PathUnescape(name)
		if err != nil || ValidRoom(room) != nil {
			continue
		}
		rooms = append(rooms, room)
	}
	sort.Strings(rooms)
	return rooms, nil
}

// MarkRead records that reader has read room up to the message with the ID id.
func (s *Store) MarkRead(reader, room, id string) error {
	if err := ValidRoom(room); err != nil {
		return err
	}
	if reader = CleanName(reader); reader == "" {
		return ErrNoName
	}
	path := s.cursorPath(reader, room)
	if old, err := os.ReadFile(path); err == nil && strings.TrimSpace(string(old)) >= id {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return state.WriteAtomic(path, []byte(id+"\n"))
}

// Unread returns for each of rooms how many messages reader has not read. Messages reader
// wrote count as read.
func (s *Store) Unread(reader string, rooms []string) (map[string]int, error) {
	reader = CleanName(reader)
	out := map[string]int{}
	var errs []error
	for _, room := range rooms {
		msgs, err := s.Read(room, 0)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		cursor := ""
		if data, err := os.ReadFile(s.cursorPath(reader, room)); err == nil {
			cursor = strings.TrimSpace(string(data))
		}
		n := 0
		for _, m := range msgs {
			if m.ID > cursor && m.From != reader {
				n++
			}
		}
		if n > 0 {
			out[room] = n
		}
	}
	return out, errors.Join(errs...)
}

// Changed returns a value that changes when a message is posted anywhere, so that a reader can
// tell cheaply whether to read again: the modification time of the newest room file.
func (s *Store) Changed() time.Time {
	var newest time.Time
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return newest
	}
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".jsonl") {
			continue
		}
		if info, err := e.Info(); err == nil && info.ModTime().After(newest) {
			newest = info.ModTime()
		}
	}
	return newest
}

// OwnerName returns the name of the owner of this machine in the chat: configured, the [chat]
// name of the configuration, if set, otherwise the login name. It is empty if there is none.
func OwnerName(configured string) string {
	// "+" separates the two people in the name of a direct room.
	clean := func(s string) string { return strings.ReplaceAll(CleanName(s), "+", "-") }
	if name := clean(configured); name != "" {
		return name
	}
	if name := clean(os.Getenv("USER")); name != "" {
		return name
	}
	if u, err := user.Current(); err == nil {
		return clean(u.Username)
	}
	return ""
}

// Readers returns who may read room: for the room of a session, owner and the guests viewers
// returns for the session; for a direct room, its two people.
func Readers(room, owner string, viewers func(session string) []string) []string {
	if key, ok := Session(room); ok {
		return append([]string{owner}, viewers(key)...)
	}
	if a, b, ok := Members(room); ok {
		return []string{a, b}
	}
	return nil
}

// SetClock makes the store take the time of new messages from now instead of the system clock;
// for tests and for the pictures of the documentation.
func (s *Store) SetClock(now func() time.Time) { s.now = now }
