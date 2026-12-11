package host

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/jagottsicher/switchboard/internal/pathfind"
	"github.com/jagottsicher/switchboard/internal/talk"
)

// writeUploadedFile writes data as name into dir and returns the path it ended up at. name is
// untrusted: it is reduced to its base name, and a name that still looks unusable becomes
// "upload". An existing file is never overwritten; a numeric suffix is added before the
// extension instead, and a create that loses a race against another writer is retried with the
// next suffix.
func writeUploadedFile(dir, name string, data []byte) (string, error) {
	name = filepath.Base(name)
	if name == "" || name == "." || name == ".." || strings.ContainsAny(name, `/\`) {
		name = "upload"
	}
	ext := filepath.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	if stem == "" {
		stem, ext = name, ""
	}
	for i := 0; ; i++ {
		candidate := name
		if i > 0 {
			candidate = fmt.Sprintf("%s-%d%s", stem, i+1, ext)
		}
		path := filepath.Join(dir, candidate)
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		_, writeErr := f.Write(data)
		closeErr := f.Close()
		if writeErr != nil {
			os.Remove(path)
			return "", writeErr
		}
		if closeErr != nil {
			return "", closeErr
		}
		return path, nil
	}
}

// ReadUploadCandidate reads path for upload, refusing anything larger than talk.MaxFileSize. A
// file that size or larger would, base64-encoded, overflow the protocol's line limit (see
// maxLine in proto.go) and break the whole connection to the host, not just this one upload, so
// every caller that reads a path found by pathfind.Scan must go through this, never call
// os.ReadFile on it directly.
func ReadUploadCandidate(path string) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if info.Size() > talk.MaxFileSize {
		return nil, fmt.Errorf("%s is larger than %d MB, not uploaded", path, talk.MaxFileSize>>20)
	}
	return os.ReadFile(path)
}

// UploadPaths finds every local file that text names (dropped, pasted, or typed, in any of the
// forms pathfind.Scan recognises), uploads each into the working directory of the session id on
// host h, and replaces its occurrence in text with the path it was written to there. It is a
// no-op, returning text unchanged, for a Local host: a locally valid path needs no rewriting.
//
// Callers must only use this for text the owner is sending, never for a guest's: it reads local
// files on the machine switchboard's client runs on and uploads them on the owner's behalf, so
// doing this for a guest's text would let the guest read the owner's files by naming them.
func UploadPaths(h Host, id string, window int, text string) (rewritten string, notes []string, err error) {
	if h.Name() == "" {
		// A Local host already has a path that is valid where it runs.
		return text, nil, nil
	}
	found := pathfind.Scan(text)
	rewritten = text
	for _, f := range found {
		data, readErr := ReadUploadCandidate(f.Resolved)
		if readErr != nil {
			if os.IsNotExist(readErr) {
				continue // it existed when Scan checked and is gone again; leave the text as it is
			}
			return text, notes, readErr
		}
		path, putErr := h.PutFile(id, window, filepath.Base(f.Resolved), data)
		if putErr != nil {
			return text, notes, fmt.Errorf("uploading %s: %w", filepath.Base(f.Resolved), putErr)
		}
		rewritten = strings.Replace(rewritten, f.Match, path, 1)
		notes = append(notes, fmt.Sprintf("uploaded %s → %s", filepath.Base(f.Resolved), path))
	}
	return rewritten, notes, nil
}
