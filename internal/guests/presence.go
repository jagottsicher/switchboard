package guests

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"
)

// The SSH server runs as a process of its own. It tells the overview and `switchboard guests`
// who is connected through small files in the directory "guests" of the state directory: one
// for the server and one for each guest session. Each file carries the PID of the server and a
// heartbeat, so files left behind by a server that died are ignored and removed.

// Presence is a connected guest session.
type Presence struct {
	PID       int       `json:"pid"`
	Guest     string    `json:"guest"`
	Addr      string    `json:"addr"`
	Since     time.Time `json:"since"`
	Session   string    `json:"session,omitempty"` // the session the guest looks at
	Attached  bool      `json:"attached,omitempty"`
	Heartbeat time.Time `json:"heartbeat"`
}

// Server describes the running SSH server.
type Server struct {
	PID         int       `json:"pid"`
	Listen      string    `json:"listen"`
	Fingerprint string    `json:"fingerprint"` // of the host key
	Since       time.Time `json:"since"`
	Heartbeat   time.Time `json:"heartbeat"`
}

// HeartbeatEvery is how often the server refreshes its files; Stale is when a file counts as
// left behind.
const (
	HeartbeatEvery = 10 * time.Second
	Stale          = 3 * HeartbeatEvery
)

func presenceDir(stateDir string) string { return filepath.Join(stateDir, "guests") }

// alive reports whether a process with the given PID exists. Swappable for tests.
var alive = func(pid int) bool {
	err := syscall.Kill(pid, 0)
	return err == nil || errors.Is(err, syscall.EPERM)
}

func writeJSON(path string, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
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

// PresenceFile returns the file for guest session n of the server process pid.
func PresenceFile(stateDir string, pid, n int) string {
	return filepath.Join(presenceDir(stateDir), fmt.Sprintf("conn-%d-%d.json", pid, n))
}

// WritePresence writes p to path, setting the heartbeat to now.
func WritePresence(path string, p Presence) error {
	p.Heartbeat = time.Now()
	return writeJSON(path, p)
}

func serverFile(stateDir string) string { return filepath.Join(presenceDir(stateDir), "server.json") }

// WriteServer records the running server, setting the heartbeat to now.
func WriteServer(stateDir string, s Server) error {
	s.Heartbeat = time.Now()
	return writeJSON(serverFile(stateDir), s)
}

// RemoveServer removes the record of the server process pid, and the files of its guests.
func RemoveServer(stateDir string, pid int) {
	if s, ok := RunningServer(stateDir); ok && s.PID == pid {
		os.Remove(serverFile(stateDir))
	}
	matches, _ := filepath.Glob(filepath.Join(presenceDir(stateDir), fmt.Sprintf("conn-%d-*.json", pid)))
	for _, m := range matches {
		os.Remove(m)
	}
}

func fresh(pid int, heartbeat, now time.Time) bool {
	return pid > 0 && alive(pid) && now.Sub(heartbeat) < Stale
}

// RunningServer returns the running SSH server, if there is one.
func RunningServer(stateDir string) (Server, bool) {
	var s Server
	data, err := os.ReadFile(serverFile(stateDir))
	if err != nil || json.Unmarshal(data, &s) != nil || !fresh(s.PID, s.Heartbeat, time.Now()) {
		return Server{}, false
	}
	return s, true
}

// Online returns the connected guest sessions, sorted by guest and start, and removes files left
// behind by servers that are gone.
func Online(stateDir string) []Presence {
	matches, _ := filepath.Glob(filepath.Join(presenceDir(stateDir), "conn-*.json"))
	now := time.Now()
	var out []Presence
	for _, m := range matches {
		var p Presence
		data, err := os.ReadFile(m)
		if err != nil {
			continue
		}
		if json.Unmarshal(data, &p) != nil || !fresh(p.PID, p.Heartbeat, now) {
			if p.PID == 0 || !alive(p.PID) || now.Sub(p.Heartbeat) > 2*Stale {
				os.Remove(m)
			}
			continue
		}
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Guest != out[j].Guest {
			return out[i].Guest < out[j].Guest
		}
		return out[i].Since.Before(out[j].Since)
	})
	return out
}

// Summary describes the connected guests in a few words for the title of the overview, such as
// "anna (payments-api), tom attached to web". Several sessions of one guest are shown once.
func Summary(online []Presence) string {
	seen := map[string]bool{}
	var parts []string
	for _, p := range online {
		text := p.Guest
		switch {
		case p.Attached && p.Session != "":
			text += " attached to " + p.Session
		case p.Session != "":
			text += " (" + p.Session + ")"
		}
		if seen[text] {
			continue
		}
		seen[text] = true
		parts = append(parts, text)
	}
	return strings.Join(parts, ", ")
}
