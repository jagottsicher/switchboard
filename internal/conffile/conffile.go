// Package conffile holds what the files of switchboard that decide about access have in common:
// where they live, when they count as safe, and how they name sessions.
package conffile

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"syscall"
)

// Dir returns $XDG_CONFIG_HOME/switchboard, or ~/.config/switchboard.
func Dir() (string, error) {
	dir := os.Getenv("XDG_CONFIG_HOME")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(home, ".config")
	}
	return filepath.Join(dir, "switchboard"), nil
}

// WritableByOthers reports whether users other than the owner may write to a file. Write access
// for the group counts only if it is not the user's own group, as distributions give every user a
// group of its own and often a umask that lets that group write.
func WritableByOthers(info fs.FileInfo) bool {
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

// OwnedByUser reports whether the file belongs to the effective user.
func OwnedByUser(info fs.FileInfo) bool {
	st, ok := info.Sys().(*syscall.Stat_t)
	return !ok || int(st.Uid) == os.Geteuid()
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

// SessionName returns the name part of a screen session ID "PID.NAME".
func SessionName(id string) string {
	if pid, name, ok := strings.Cut(id, "."); ok && pid != "" && strings.Trim(pid, "0123456789") == "" {
		return name
	}
	return id
}

// Matches reports whether the session with the given ID is named by pattern: its name matches
// the pattern, or the pattern is the whole ID.
func Matches(pattern, id string) bool {
	ok, _ := path.Match(pattern, SessionName(id))
	return ok || pattern == id
}

// Edit runs fn, which loads, changes and saves the file at path, while it holds a lock next to the
// file, so that two edits at the same time, for instance share and unshare, do not lose one of
// them. Without the lock, both read the old file, and the later save wins.
func Edit(path string, fn func() error) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return Locked(path, fn)
}

// Locked runs fn while it holds the lock next to the file at path, as Edit does, but without
// creating the directory: a directory that is missing is an error.
func Locked(path string, fn func() error) error {
	f, err := os.OpenFile(path+".lock", os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		return err
	}
	defer syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
	return fn()
}
