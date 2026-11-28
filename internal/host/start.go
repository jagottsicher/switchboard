package host

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/state"
)

// Swappable for tests.
var (
	newSession   = screen.New
	listSessions = screen.List
)

// DefaultStartCommand is what the overview starts in a new session unless the configuration says
// otherwise.
const DefaultStartCommand = "claude"

// MarkAgent marks a new session as an agent in the state store, so that it is listed as one
// before it reports anything. It merges with a record that the agent's first hook may already
// have written.
func MarkAgent(id, dir string) error {
	store, err := state.Open("")
	if err != nil {
		return err
	}
	_, err = store.Update(id, func(r *state.Record) {
		r.Agent = true
		if r.Window == "" {
			r.Window = "0"
		}
		if r.Cwd == "" {
			r.Cwd = dir
		}
	})
	return err
}

// expandHome replaces a leading "~" or "~/" with the home directory of this machine.
func expandHome(dir string) (string, error) {
	if dir != "~" && !strings.HasPrefix(dir, "~/") {
		return dir, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, strings.TrimPrefix(dir, "~")), nil
}

// sessionName turns the last element of dir into a session name: dots, whitespace and other
// characters that screen IDs do not take well become dashes.
func sessionName(dir string) string {
	base := filepath.Base(filepath.Clean(dir))
	name := strings.Map(func(r rune) rune {
		switch {
		case r == '.' || r == '/' || r <= ' ' || r == ':':
			return '-'
		}
		return r
	}, base)
	name = strings.Trim(name, "-")
	// screen allows at most MaxNameLength bytes; room is left for "agent-" and a number.
	for len(name) > screen.MaxNameLength-12 {
		_, size := utf8.DecodeLastRuneInString(name)
		name = name[:len(name)-size]
	}
	name = strings.Trim(name, "-")
	switch {
	case name == "":
		name = "agent"
	case screen.ValidateName(name) != nil:
		name = "agent-" + name
	}
	return name
}

// startAgent starts command through the login shell in a new detached session in dir on this
// machine and marks the session as an agent. The session is named after the directory; a name
// that is in use gets a number: api, api-2, api-3.
func startAgent(dir, command string) (screen.Session, error) {
	if strings.TrimSpace(command) == "" {
		command = DefaultStartCommand
	}
	dir, err := expandHome(strings.TrimSpace(dir))
	if err != nil {
		return screen.Session{}, err
	}
	if dir == "" {
		return screen.Session{}, fmt.Errorf("no directory given")
	}
	info, err := os.Stat(dir)
	if err != nil {
		return screen.Session{}, err
	}
	if !info.IsDir() {
		return screen.Session{}, fmt.Errorf("%s is not a directory", dir)
	}
	list, err := listSessions()
	if err != nil {
		return screen.Session{}, err
	}
	taken := map[string]bool{}
	for _, s := range list {
		if s.State != screen.StateDead {
			taken[s.Name] = true
		}
	}
	base := sessionName(dir)
	name := base
	for i := 2; taken[name]; i++ {
		name = fmt.Sprintf("%s-%d", base, i)
	}
	// The login shell sets up PATH as in a terminal; over ssh, switchboard itself runs with a
	// minimal one.
	shell := os.Getenv("SHELL")
	if shell == "" {
		shell = "/bin/sh"
	}
	args := []string{shell, "-lc", command}
	if b := filepath.Base(shell); b == "csh" || b == "tcsh" {
		// csh and tcsh accept -l only as their only option.
		args = []string{shell, "-c", command}
	}
	s, err := newSession(name, dir, args)
	if err != nil {
		return s, err
	}
	if err := MarkAgent(s.ID, dir); err != nil {
		state.LogError("", "marking "+s.ID+" as an agent: "+err.Error())
	}
	return s, nil
}
