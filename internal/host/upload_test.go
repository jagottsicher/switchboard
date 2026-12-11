package host

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/jagottsicher/switchboard/internal/state"
	"github.com/jagottsicher/switchboard/internal/talk"
)

func TestWriteUploadedFileCollision(t *testing.T) {
	dir := t.TempDir()
	p1, err := writeUploadedFile(dir, "photo.jpg", []byte("a"))
	if err != nil {
		t.Fatal(err)
	}
	if p1 != filepath.Join(dir, "photo.jpg") {
		t.Fatalf("first write = %q", p1)
	}
	p2, err := writeUploadedFile(dir, "photo.jpg", []byte("b"))
	if err != nil {
		t.Fatal(err)
	}
	if p2 != filepath.Join(dir, "photo-2.jpg") {
		t.Fatalf("second write = %q, want a suffixed name", p2)
	}
	if got, err := os.ReadFile(p1); err != nil || string(got) != "a" {
		t.Fatalf("first file changed: %q, %v", got, err)
	}
	if got, err := os.ReadFile(p2); err != nil || string(got) != "b" {
		t.Fatalf("second file wrong: %q, %v", got, err)
	}
}

func TestWriteUploadedFileSanitizesName(t *testing.T) {
	dir := t.TempDir()
	path, err := writeUploadedFile(dir, "../../etc/passwd", []byte("x"))
	if err != nil {
		t.Fatal(err)
	}
	if path != filepath.Join(dir, "passwd") {
		t.Fatalf("path = %q, want it confined to dir", path)
	}
}

func TestLocalPutFileUsesSessionCwd(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
	store, err := state.Open("")
	if err != nil {
		t.Fatal(err)
	}
	cwd := filepath.Join(home, "project")
	if err := os.MkdirAll(cwd, 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Update("1.agent", func(r *state.Record) { r.Cwd = cwd }); err != nil {
		t.Fatal(err)
	}
	path, err := Local{}.PutFile("1.agent", 0, "a.png", []byte("x"))
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Dir(path) != cwd {
		t.Fatalf("path = %q, want it in %q", path, cwd)
	}
}

func TestLocalPutFileFallsBackToHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
	path, err := Local{}.PutFile("no-such-session", 0, "a.png", []byte("x"))
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Dir(path) != home {
		t.Fatalf("path = %q, want it in the home directory %q", path, home)
	}
}

func TestLocalPutFileFallsBackWhenCwdIsGone(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
	store, err := state.Open("")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Update("1.agent", func(r *state.Record) { r.Cwd = filepath.Join(home, "gone") }); err != nil {
		t.Fatal(err)
	}
	path, err := Local{}.PutFile("1.agent", 0, "a.png", []byte("x"))
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Dir(path) != home {
		t.Fatalf("path = %q, want the home fallback since the recorded cwd is gone", path)
	}
}

// uploadFakeHost is a minimal Host for testing UploadPaths: only Name and PutFile are exercised,
// so everything else is the embedded nil Host, which panics if a test calls it by mistake.
type uploadFakeHost struct {
	Host
	name string

	gotName string
	gotData []byte
	path    string
	err     error
}

func (h *uploadFakeHost) Name() string { return h.name }
func (h *uploadFakeHost) PutFile(_ string, _ int, name string, data []byte) (string, error) {
	h.gotName, h.gotData = name, data
	return h.path, h.err
}

func TestUploadPathsSkipsLocalHost(t *testing.T) {
	h := &uploadFakeHost{name: ""}
	text := "nothing to see here"
	rewritten, notes, err := UploadPaths(h, "1.agent", 0, text)
	if err != nil || rewritten != text || notes != nil {
		t.Fatalf("UploadPaths(local) = %q, %v, %v", rewritten, notes, err)
	}
	if h.gotName != "" {
		t.Fatalf("PutFile should not have been called for a local host")
	}
}

func TestUploadPathsRewritesTextForRemoteHost(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "shot.png")
	if err := os.WriteFile(path, []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	h := &uploadFakeHost{name: "A", path: "/home/jens/project/shot.png"}
	text := "here is the image " + path
	rewritten, notes, err := UploadPaths(h, "1.agent", 0, text)
	if err != nil {
		t.Fatal(err)
	}
	if h.gotName != "shot.png" || string(h.gotData) != "hello" {
		t.Fatalf("PutFile got name=%q data=%q", h.gotName, h.gotData)
	}
	if want := "here is the image /home/jens/project/shot.png"; rewritten != want {
		t.Fatalf("rewritten = %q, want %q", rewritten, want)
	}
	if len(notes) != 1 {
		t.Fatalf("notes = %v, want one confirmation", notes)
	}
}

func TestUploadPathsRefusesFilesAboveTheLimit(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "big.bin")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Truncate(talk.MaxFileSize + 1); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	h := &uploadFakeHost{name: "A"}
	_, _, err = UploadPaths(h, "1.agent", 0, "big file: "+path)
	if err == nil {
		t.Fatal("UploadPaths should refuse a file above the limit")
	}
	if h.gotName != "" {
		t.Fatalf("PutFile should not have been called for an oversized file")
	}
}

func TestUploadPathsLeavesTextUnchangedWithoutAMatch(t *testing.T) {
	h := &uploadFakeHost{name: "A"}
	text := "no path here at all"
	rewritten, notes, err := UploadPaths(h, "1.agent", 0, text)
	if err != nil || rewritten != text || notes != nil {
		t.Fatalf("UploadPaths(no match) = %q, %v, %v", rewritten, notes, err)
	}
}
