package host

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/sessions"
	"github.com/jagottsicher/switchboard/internal/state"
)

// Completing a command line must be quick and must not connect to another host. So every listing
// of a host is remembered, which the overview and the relay make every few seconds anyway, and an
// ssh connection that is open already can be used to ask again.

// KnownSession is a session of another host as it was last listed.
type KnownSession struct {
	ID      string       `json:"id"`
	Status  state.Status `json:"status,omitempty"`
	Message string       `json:"message,omitempty"`
}

// Known is the last listing of a host.
type Known struct {
	At       time.Time      `json:"at"`
	Sessions []KnownSession `json:"sessions"`
}

// A listing is written again at once if sessions came or went, after knownStatus if only a status
// changed, and after knownFresh in any case, so that an overview left open does not write a file
// every few seconds.
const (
	knownStatus = 10 * time.Second
	knownFresh  = time.Minute
)

func knownPath(host string) (string, error) {
	dir, err := state.DefaultDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "hosts", url.PathEscape(host)+".json"), nil
}

// ReadKnown returns the last listing of the host with the given name, or false if there is none.
func ReadKnown(host string) (Known, bool) {
	var k Known
	path, err := knownPath(host)
	if err != nil {
		return k, false
	}
	data, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(data, &k) != nil {
		return Known{}, false
	}
	return k, true
}

// remember stores infos as the last listing of the host r. Failing to is no reason to fail the
// listing.
func (r *Remote) remember(infos []sessions.Info) {
	k := Known{At: time.Now(), Sessions: make([]KnownSession, len(infos))}
	for i, s := range infos {
		k.Sessions[i] = KnownSession{ID: s.ID, Status: s.Status, Message: sessions.Shorten(s.Message, 100)}
	}
	slices.SortFunc(k.Sessions, func(a, b KnownSession) int { return strings.Compare(a.ID, b.ID) })
	r.mu.Lock()
	old := r.known
	r.mu.Unlock()
	if old.At.IsZero() {
		old, _ = ReadKnown(r.name)
	}
	age := k.At.Sub(old.At)
	sameIDs := slices.EqualFunc(old.Sessions, k.Sessions, func(a, b KnownSession) bool { return a.ID == b.ID })
	if sameIDs && age >= 0 && (age < knownStatus || age < knownFresh && slices.Equal(old.Sessions, k.Sessions)) {
		return
	}
	path, err := knownPath(r.name)
	if err != nil {
		return
	}
	data, err := json.Marshal(k)
	if err != nil || os.MkdirAll(filepath.Dir(path), 0o700) != nil || state.WriteAtomic(path, data) != nil {
		return
	}
	r.mu.Lock()
	r.known = k
	r.mu.Unlock()
}

// ErrNoConnection means that no ssh connection to the host is open.
var ErrNoConnection = errors.New("no open connection")

// Connected returns a Remote for the same host that only uses the ssh connection that is open
// already, and never opens one, or ErrNoConnection.
func (r *Remote) Connected(ctx context.Context) (*Remote, error) {
	dir, err := controlDirFor()
	if err != nil {
		return nil, err
	}
	// ssh resolves the path of the socket with the configuration of the user. It must be resolved
	// before ProxyCommand is overridden below, as %C depends on the jump host.
	out, err := exec.CommandContext(ctx, sshCommand, "-G", "-o", "ControlPath="+filepath.Join(dir, r.controlName()),
		"--", r.alias).Output()
	if err != nil {
		return nil, err
	}
	for _, line := range strings.Split(string(out), "\n") {
		path, ok := strings.CutPrefix(line, "controlpath ")
		if !ok {
			continue
		}
		if info, err := os.Stat(path); err != nil || info.Mode()&os.ModeSocket == 0 {
			return nil, ErrNoConnection
		}
		c := NewRemote(r.name, r.alias, r.binary)
		c.relayOnly, c.socket = r.relayOnly, path
		return c, nil
	}
	return nil, ErrNoConnection
}

// RunningSessions returns the screen sessions that run on the host now. It asks screen itself,
// which is much quicker than List, as no screens are read. Only for a Remote of Connected.
func (r *Remote) RunningSessions(ctx context.Context) ([]screen.Session, error) {
	if r.socket == "" || r.relayOnly {
		return nil, ErrNoConnection
	}
	cmd := exec.CommandContext(ctx, sshCommand, append(r.sshArgs(false), "screen", "-ls")...)
	cmd.WaitDelay = 100 * time.Millisecond
	// screen -ls often ends with an error although it worked; only its output counts.
	out, _ := cmd.Output()
	list, ok := screen.ParseList(string(out))
	if !ok {
		return nil, ErrNoConnection
	}
	return list, nil
}
