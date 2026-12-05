package guests

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/jagottsicher/switchboard/internal/conffile"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Kinds of entries in the audit log.
const (
	EventConnect    = "connect"    // a guest connected
	EventDisconnect = "disconnect" // a guest left
	EventRejected   = "rejected"   // a connection offered no key of a guest
	EventRefused    = "refused"    // a guest asked for something the server does not offer
	EventDenied     = "denied"     // a guest tried something the shares do not allow
	EventRevoked    = "revoked"    // a guest lost access while connected
	EventSend       = "send"       // a guest typed text into a session
	EventAnswer     = "answer"     // a guest answered a dialog
	EventAttach     = "attach"     // a guest attached to a session
	EventDetach     = "detach"     // a guest detached from a session
	EventChat       = "chat"       // a guest wrote in the chat
	EventChatReset  = "chat-reset" // the owner cleared a chat room for everyone
	EventServer     = "server"     // the server started or stopped
)

// Entry is one line of the audit log.
type Entry struct {
	Time    time.Time `json:"time"`
	Event   string    `json:"event"`
	Guest   string    `json:"guest,omitempty"`
	Key     string    `json:"key,omitempty"`  // SHA256 fingerprint of the key used
	Addr    string    `json:"addr,omitempty"` // remote address of the connection
	Session string    `json:"session,omitempty"`
	Detail  string    `json:"detail,omitempty"`
}

// maxLogSize is the size from which the audit log is rotated to guests.jsonl.1.
const maxLogSize = 4 << 20

// Log is the audit log, guests.jsonl in the state directory.
type Log struct {
	path string
	mu   sync.Mutex
	// OnError, if set, learns about entries that could not be written, so that the server can
	// report them to its operator.
	OnError func(error)
}

// LogPath returns the path of the audit log in the state directory dir.
func LogPath(dir string) string { return filepath.Join(dir, "guests.jsonl") }

// OpenLog returns the audit log in the state directory dir.
func OpenLog(dir string) *Log { return &Log{path: LogPath(dir)} }

// Add appends an entry. The time is set if it is zero.
func (l *Log) Add(e Entry) error {
	err := l.add(e)
	if err != nil && l.OnError != nil {
		l.OnError(fmt.Errorf("writing the guest log: %w", err))
	}
	return err
}

func (l *Log) add(e Entry) error {
	if e.Time.IsZero() {
		e.Time = time.Now()
	}
	line, err := json.Marshal(e)
	if err != nil {
		return err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	// The guest server and the commands write the log from processes of their own: the lock
	// keeps two of them from rotating it at once and losing the older half.
	return conffile.Locked(l.path, func() error {
		if info, err := os.Stat(l.path); err == nil && info.Size() > maxLogSize {
			os.Rename(l.path, l.path+".1")
		}
		f, err := os.OpenFile(l.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
		if err != nil {
			return err
		}
		_, err = f.Write(append(line, '\n'))
		if cerr := f.Close(); err == nil {
			err = cerr
		}
		return err
	})
}

// ReadLog returns the last max entries of the audit log in the state directory dir, oldest
// first, reading the rotated log as well when needed. Lines that cannot be read are skipped.
func ReadLog(dir string, max int) ([]Entry, error) {
	var entries []Entry
	for _, p := range []string{LogPath(dir), LogPath(dir) + ".1"} {
		data, err := os.ReadFile(p)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		var part []Entry
		sc := bufio.NewScanner(bytes.NewReader(data))
		sc.Buffer(make([]byte, 64<<10), 1<<20)
		for sc.Scan() {
			var e Entry
			if json.Unmarshal(sc.Bytes(), &e) == nil {
				part = append(part, e)
			}
		}
		entries = append(part, entries...)
		if len(entries) >= max {
			break
		}
	}
	if len(entries) > max {
		entries = entries[len(entries)-max:]
	}
	return entries, nil
}
