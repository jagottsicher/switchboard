// Package guests holds who may reach this machine's sessions through the SSH server of
// switchboard (`switchboard serve --ssh`), and what they may do there.
//
// The guests and their shares are kept in $XDG_CONFIG_HOME/switchboard/guests.toml, which the
// commands `switchboard guests` and `switchboard share` maintain:
//
//	[[guest]]
//	name = "anna"
//	keys = ["ssh-ed25519 AAAAC3Nza... anna@laptop"]
//
//	[[share]]
//	session = "payments-api"   # screen session name, or a pattern such as "api-*"
//	guest = "anna"
//	allow = "send"             # view, send or attach
//
// A guest is known by a public key alone. The user name a guest logs in with and the address
// a connection comes from play no part, so that guests may reach the server in any way: directly,
// through a VPN, a port forwarding or a jump host.
package guests

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/BurntSushi/toml"
	"golang.org/x/crypto/ssh"
)

// Access is what a guest may do with a session. Each level includes the ones before it.
type Access int

const (
	// None hides the session.
	None Access = iota
	// View shows the session in the overview with its screen and history.
	View
	// Send also allows sending text and answering dialogs.
	Send
	// Attach also allows attaching to the session with screen -x.
	Attach
)

var accessNames = []string{"none", "view", "send", "attach"}

func (a Access) String() string {
	if a < None || a > Attach {
		return fmt.Sprintf("Access(%d)", int(a))
	}
	return accessNames[a]
}

// ParseAccess parses "view", "send" or "attach".
func ParseAccess(s string) (Access, error) {
	if i := slices.Index(accessNames, s); i > 0 {
		return Access(i), nil
	}
	return None, fmt.Errorf("unknown access %q (valid: view, send, attach)", s)
}

// Guest is a person who may connect, known by public keys.
type Guest struct {
	Name string   `toml:"name"`
	Keys []string `toml:"keys"`
}

// Share gives a guest access to the sessions whose name matches Session.
type Share struct {
	Session string `toml:"session"`
	Guest   string `toml:"guest"`
	Allow   string `toml:"allow"`
}

// File is the content of guests.toml.
type File struct {
	Guests []Guest `toml:"guest"`
	Shares []Share `toml:"share"`

	keys map[string]string // fingerprint → guest name, filled by Validate
}

var validName = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,31}$`)

// ValidName reports why name cannot be a guest name, or nil.
func ValidName(name string) error {
	if !validName.MatchString(name) {
		return fmt.Errorf("guest name %q: use 1 to 32 lower-case letters, digits, dots, dashes "+
			"or underscores, starting with a letter or digit", name)
	}
	return nil
}

// ValidPattern reports why pattern cannot name sessions, or nil.
func ValidPattern(pattern string) error {
	if pattern == "" || strings.ContainsAny(pattern, "/\x00\n") {
		return fmt.Errorf("session %q: give a screen session name or a pattern such as \"api-*\"", pattern)
	}
	if _, err := path.Match(pattern, ""); err != nil {
		return fmt.Errorf("session pattern %q: %w", pattern, err)
	}
	return nil
}

// ParseKey parses one public key in the format of authorized_keys, without options. It returns
// the key in normalized form, "TYPE BASE64 COMMENT", and its fingerprint.
func ParseKey(line string) (normalized, fingerprint string, err error) {
	key, comment, options, _, err := ssh.ParseAuthorizedKey([]byte(line))
	if err != nil {
		return "", "", fmt.Errorf("not a public key: %q", shorten(line))
	}
	if len(options) > 0 {
		return "", "", fmt.Errorf("key options such as %q are not supported: %q", options[0], shorten(line))
	}
	normalized = strings.TrimSpace(string(bytes.TrimSpace(ssh.MarshalAuthorizedKey(key))) + " " + comment)
	return normalized, ssh.FingerprintSHA256(key), nil
}

func shorten(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 40 {
		return s[:40] + "…"
	}
	return s
}

// Validate checks the file and indexes the keys. Every name must be valid and unique, every
// key must parse and belong to one guest only, and every share must name a known guest.
func (f *File) Validate() error {
	f.keys = map[string]string{}
	names := map[string]bool{}
	for _, g := range f.Guests {
		if err := ValidName(g.Name); err != nil {
			return err
		}
		if names[g.Name] {
			return fmt.Errorf("guest %q is listed twice", g.Name)
		}
		names[g.Name] = true
		for _, k := range g.Keys {
			_, fp, err := ParseKey(k)
			if err != nil {
				return fmt.Errorf("guest %q: %w", g.Name, err)
			}
			if other, ok := f.keys[fp]; ok && other != g.Name {
				return fmt.Errorf("the key %s belongs to both %q and %q", fp, other, g.Name)
			}
			f.keys[fp] = g.Name
		}
	}
	for _, s := range f.Shares {
		if err := ValidPattern(s.Session); err != nil {
			return err
		}
		if !names[s.Guest] {
			return fmt.Errorf("share of %q: unknown guest %q", s.Session, s.Guest)
		}
		if _, err := ParseAccess(s.Allow); err != nil {
			return fmt.Errorf("share of %q for %q: %w", s.Session, s.Guest, err)
		}
	}
	return nil
}

// GuestForKey returns the guest who owns the key with the given SHA256 fingerprint.
func (f *File) GuestForKey(fingerprint string) (string, bool) {
	name, ok := f.keys[fingerprint]
	return name, ok
}

// Guest returns the guest with the given name.
func (f *File) Guest(name string) (Guest, bool) {
	for _, g := range f.Guests {
		if g.Name == name {
			return g, true
		}
	}
	return Guest{}, false
}

// SessionName returns the name part of a screen session ID "PID.NAME".
func SessionName(id string) string {
	if pid, name, ok := strings.Cut(id, "."); ok && pid != "" && strings.Trim(pid, "0123456789") == "" {
		return name
	}
	return id
}

// Access returns what guest may do with the session with the given screen ID. A session is
// matched by its name; the highest access of all matching shares counts.
func (f *File) Access(guest, id string) Access {
	name := SessionName(id)
	best := None
	for _, s := range f.Shares {
		if s.Guest != guest {
			continue
		}
		if ok, _ := path.Match(s.Session, name); !ok && s.Session != id {
			continue
		}
		if a, err := ParseAccess(s.Allow); err == nil && a > best {
			best = a
		}
	}
	return best
}

// Path returns the path of guests.toml.
func Path() (string, error) {
	dir := os.Getenv("XDG_CONFIG_HOME")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(home, ".config")
	}
	return filepath.Join(dir, "switchboard", "guests.toml"), nil
}

// ErrUnsafe means that others than the owner could change the file, so it is not trusted.
var ErrUnsafe = errors.New("may be changed by other users; run chmod go-w on it")

// writableByOthers reports whether users other than the owner may write to a file. Write access
// for the group counts only if it is not the user's own group, as distributions give every user a
// group of its own and often a umask that lets that group write.
func writableByOthers(info fs.FileInfo) bool {
	mode := info.Mode().Perm()
	if mode&0o002 != 0 {
		return true
	}
	if mode&0o020 == 0 {
		return false
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	return !ok || int(st.Gid) != os.Getegid()
}

// Load reads and validates the file at path. A missing file has no guests. A file that other
// users may write is refused, because it decides who gets in.
func Load(path string) (*File, error) {
	f := &File{}
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		f.Validate()
		return f, nil
	}
	if err != nil {
		return nil, err
	}
	if writableByOthers(info) {
		return nil, fmt.Errorf("%s %w", path, ErrUnsafe)
	}
	if st, ok := info.Sys().(*syscall.Stat_t); ok && int(st.Uid) != os.Geteuid() {
		return nil, fmt.Errorf("%s belongs to another user; it must belong to you", path)
	}
	if dir, err := os.Stat(filepath.Dir(path)); err == nil && writableByOthers(dir) {
		return nil, fmt.Errorf("%s: other users may write to its directory %s; run chmod go-w on it",
			path, filepath.Dir(path))
	}
	meta, err := toml.DecodeFile(path, f)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	if undecoded := meta.Undecoded(); len(undecoded) > 0 {
		return nil, fmt.Errorf("%s: unknown setting %s", path, undecoded[0])
	}
	if err := f.Validate(); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return f, nil
}

const header = "# Guests of the switchboard SSH server and what they may do.\n" +
	"# Maintained by `switchboard guests` and `switchboard share`; see `switchboard guests --help`.\n\n"

// Save validates f and writes it to path with mode 0600, replacing the file atomically.
func Save(path string, f *File) error {
	if err := f.Validate(); err != nil {
		return err
	}
	var buf bytes.Buffer
	buf.WriteString(header)
	if err := toml.NewEncoder(&buf).Encode(f); err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".guests-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(buf.Bytes()); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// Watcher returns the current content of guests.toml, reading the file again whenever it has
// changed. A change is any change of the content, the mode or the owner, so a rewrite within the
// same clock tick or a chmod is noticed too. It fails closed: while the file cannot be read,
// Current returns the error, and the server lets nobody in and refuses everything to connected
// guests. Errors are not kept, so a fixed file applies at once.
type Watcher struct {
	path string

	mu      sync.Mutex
	key     string
	checked time.Time
	file    *File
}

// NewWatcher returns a watcher for the file at path.
func NewWatcher(path string) *Watcher { return &Watcher{path: path} }

// checkEvery limits how often the file is looked at.
var checkEvery = 500 * time.Millisecond

// fileKey identifies the content, mode and owner of the file at path.
func fileKey(path string) string {
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return "missing"
	}
	if err != nil {
		return ""
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	uid := -1
	if st, ok := info.Sys().(*syscall.Stat_t); ok {
		uid = int(st.Uid)
	}
	dirMode := fs.FileMode(0)
	if dir, err := os.Stat(filepath.Dir(path)); err == nil {
		dirMode = dir.Mode().Perm()
	}
	sum := sha256.Sum256(data)
	return fmt.Sprintf("%x %o %d %o", sum, info.Mode().Perm(), uid, dirMode)
}

// Current returns the file as it is now.
func (w *Watcher) Current() (*File, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.file != nil && time.Since(w.checked) < checkEvery {
		return w.file, nil
	}
	w.checked = time.Now()
	key := fileKey(w.path)
	if w.file != nil && key != "" && key == w.key {
		return w.file, nil
	}
	f, err := Load(w.path)
	if err != nil {
		w.file, w.key = nil, ""
		return nil, err
	}
	w.file, w.key = f, key
	return f, nil
}
