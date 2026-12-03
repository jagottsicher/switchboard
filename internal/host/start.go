package host

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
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
	s, dir, err := startSession(dir, func(shell string) []string {
		if b := filepath.Base(shell); b == "csh" || b == "tcsh" {
			// csh and tcsh accept -l only as their only option.
			return []string{shell, "-c", command}
		}
		return []string{shell, "-lc", command}
	})
	if err != nil {
		return s, err
	}
	if err := MarkAgent(s.ID, dir); err != nil {
		state.LogError("", "marking "+s.ID+" as an agent: "+err.Error())
	}
	return s, nil
}

// startShell starts an interactive login shell in a new detached session in dir on this machine,
// without an agent. The session is named like the sessions of startAgent.
func startShell(dir string) (screen.Session, error) {
	s, _, err := startSession(dir, func(shell string) []string { return []string{shell, "-l"} })
	return s, err
}

// startSession starts the command that args returns for the user's login shell in a new detached
// session in dir, named after the directory. It also returns dir with the home directory expanded.
func startSession(dir string, args func(shell string) []string) (screen.Session, string, error) {
	dir, err := expandHome(strings.TrimSpace(dir))
	if err != nil {
		return screen.Session{}, "", err
	}
	if dir == "" {
		return screen.Session{}, "", fmt.Errorf("no directory given")
	}
	info, err := os.Stat(dir)
	if err != nil {
		return screen.Session{}, "", err
	}
	if !info.IsDir() {
		return screen.Session{}, "", fmt.Errorf("%s is not a directory", dir)
	}
	list, err := listSessions()
	if err != nil {
		return screen.Session{}, "", err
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
	s, err := newSession(name, dir, args(shell))
	return s, dir, err
}

// completeDir returns the directories that complete prefix, the way a shell completes a path
// that only takes directories: each one is prefix up to its last slash, followed by the name of
// the directory and a slash. Hidden directories are only offered when the name typed so far
// starts with a dot. A leading "~" stands for the home directory and is kept in the results;
// a relative prefix is relative to the working directory.
func completeDir(prefix string) ([]string, error) {
	if prefix == "~" {
		return []string{"~/"}, nil
	}
	head, base := "", prefix
	if i := strings.LastIndex(prefix, "/"); i >= 0 {
		head, base = prefix[:i+1], prefix[i+1:]
	}
	dir := head
	if dir == "" {
		dir = "."
	}
	dir, err := expandHome(dir)
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range entries {
		name := e.Name()
		if !strings.HasPrefix(name, base) || (strings.HasPrefix(name, ".") && !strings.HasPrefix(base, ".")) {
			continue
		}
		isDir := e.IsDir()
		if !isDir && e.Type()&fs.ModeSymlink != 0 {
			if info, err := os.Stat(filepath.Join(dir, name)); err == nil {
				isDir = info.IsDir()
			}
		}
		if isDir {
			out = append(out, name)
		}
	}
	// Sorted by name, so that "api" comes before "api.old" as in a shell.
	sort.Strings(out)
	for i, name := range out {
		out[i] = head + name + "/"
	}
	return out, nil
}
