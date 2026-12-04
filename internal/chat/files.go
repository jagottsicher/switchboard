package chat

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

// PostFile copies the file at path into the store and posts a message in room that shares it.
// Only regular files are copied, and only up to MaxFile bytes; a link is not followed.
func (s *Store) PostFile(room, from string, role Role, path string) (Msg, error) {
	name := fileName(filepath.Base(path))
	if name == "" {
		return Msg{}, fmt.Errorf("%s: not a file name", path)
	}
	src, size, err := openRegular(path, MaxFile)
	if err != nil {
		return Msg{}, err
	}
	defer src.Close()
	// The file goes into a directory of its own first; the message names it afterwards, so
	// that a message never names a file that is not there.
	if err := os.MkdirAll(filepath.Join(s.dir, "files"), 0o700); err != nil {
		return Msg{}, err
	}
	tmp, err := os.MkdirTemp(filepath.Join(s.dir, "files"), ".new-")
	if err != nil {
		return Msg{}, err
	}
	defer os.RemoveAll(tmp)
	if err := copyExactly(filepath.Join(tmp, name), src, size); err != nil {
		return Msg{}, fmt.Errorf("%s: %w", path, err)
	}
	m, err := s.addFile(room, Msg{From: from, Role: role, File: &File{Name: name, Size: size}}, tmp)
	if err != nil {
		return Msg{}, err
	}
	// Files of messages that rooms no longer keep go now; a failure only leaves them longer.
	_ = s.PruneFiles()
	return m, nil
}

// addFile posts m and moves the directory dir with its file to the ID of the message.
func (s *Store) addFile(room string, m Msg, dir string) (Msg, error) {
	m, err := s.add(room, m)
	if err != nil {
		return Msg{}, err
	}
	if err := os.Rename(dir, s.fileDir(m.ID)); err != nil {
		return Msg{}, err
	}
	return m, nil
}

func (s *Store) fileDir(id string) string {
	return filepath.Join(s.dir, "files", fileName(id))
}

// FilePath returns the path of the file shared with the message id, and the room it was
// shared in.
func (s *Store) FilePath(id string) (path string, f File, room string, err error) {
	rooms, err := s.Rooms()
	if err != nil {
		return "", File{}, "", err
	}
	for _, room := range rooms {
		msgs, err := s.Read(room, 0)
		if err != nil {
			return "", File{}, "", err
		}
		for _, m := range msgs {
			if m.ID != id || m.File == nil {
				continue
			}
			path := filepath.Join(s.fileDir(id), fileName(m.File.Name))
			if _, err := os.Lstat(path); err != nil {
				return "", File{}, "", fmt.Errorf("%w: %s is no longer kept", ErrNotFound, m.File.Name)
			}
			return path, *m.File, room, nil
		}
	}
	return "", File{}, "", fmt.Errorf("%w with the ID %s", ErrNotFound, id)
}

// Save copies the file shared with the message id to dest. If dest is a directory, the file
// keeps its name in it. An existing file is never overwritten.
func (s *Store) Save(id, dest string) (string, error) {
	path, f, _, err := s.FilePath(id)
	if err != nil {
		return "", err
	}
	if dest == "" {
		dest = "."
	}
	if info, err := os.Stat(dest); err == nil && info.IsDir() {
		dest = filepath.Join(dest, f.Name)
	}
	src, size, err := openRegular(path, MaxFile)
	if err != nil {
		return "", err
	}
	defer src.Close()
	if err := copyExactly(dest, src, size); err != nil {
		return "", err
	}
	return dest, nil
}

// PruneFiles removes the shared files whose messages no room holds any more.
func (s *Store) PruneFiles() error {
	dir := filepath.Join(s.dir, "files")
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	rooms, err := s.Rooms()
	if err != nil {
		return err
	}
	kept := map[string]bool{}
	for _, room := range rooms {
		msgs, err := s.Read(room, 0)
		if err != nil {
			return err
		}
		for _, m := range msgs {
			if m.File != nil {
				kept[fileName(m.ID)] = true
			}
		}
	}
	var errs []error
	for _, e := range entries {
		// Directories still being filled start with a dot and belong to a post that runs.
		if strings.HasPrefix(e.Name(), ".") || kept[e.Name()] {
			continue
		}
		errs = append(errs, os.RemoveAll(filepath.Join(dir, e.Name())))
	}
	return errors.Join(errs...)
}

// fileName returns name as a safe name of a file in one directory: no path separators, no
// control characters, not "." or "..", at most 200 bytes.
func fileName(name string) string {
	name = strings.Map(func(r rune) rune {
		if r == '/' || r == '\\' || unsafeRune(r) {
			return '_'
		}
		return r
	}, CleanName(name))
	name = strings.TrimSpace(name)
	if name == "" || name == "." || name == ".." {
		return ""
	}
	for len(name) > 200 {
		name = name[:len(name)-1]
	}
	return strings.ToValidUTF8(name, "_")
}

// openRegular opens path for reading without following a link and without blocking on a FIFO,
// and checks that it is a regular file of at most max bytes.
func openRegular(path string, max int64) (*os.File, int64, error) {
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, 0, err
	}
	info, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, 0, err
	}
	if !info.Mode().IsRegular() {
		f.Close()
		return nil, 0, fmt.Errorf("%s is not a regular file", path)
	}
	if info.Size() > max {
		f.Close()
		return nil, 0, fmt.Errorf("%s has %d bytes, more than the %d that can be shared", path, info.Size(), max)
	}
	return f, info.Size(), nil
}

// copyExactly writes exactly size bytes from src to a new file at dest, mode 0600, and fails if
// src has another size by now or dest exists.
func copyExactly(dest string, src io.Reader, size int64) error {
	out, err := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	n, err := io.Copy(out, io.LimitReader(src, size+1))
	if err == nil && n != size {
		err = fmt.Errorf("the file changed while it was copied")
	}
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(dest)
	}
	return err
}
