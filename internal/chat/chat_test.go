package chat

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func testStore(t *testing.T) *Store {
	t.Helper()
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestPostReadAndUnread(t *testing.T) {
	s := testStore(t)
	room := SessionRoom("36542.sb-fix two")
	if _, err := s.Post(room, "jens", RoleOwner, "hello"); err != nil {
		t.Fatal(err)
	}
	m2, err := s.Post(room, "anna", RoleGuest, "hi\nthere")
	if err != nil {
		t.Fatal(err)
	}
	msgs, err := s.Read(room, 0)
	if err != nil || len(msgs) != 2 || msgs[0].Text != "hello" || msgs[1].Text != "hi\nthere" {
		t.Fatalf("Read() = %+v, %v", msgs, err)
	}
	if msgs[0].ID >= msgs[1].ID || msgs[1].Role != RoleGuest {
		t.Errorf("order or role: %+v", msgs)
	}
	if last, _ := s.Read(room, 1); len(last) != 1 || last[0].From != "anna" {
		t.Errorf("Read(1) = %+v", last)
	}
	rooms, err := s.Rooms()
	if err != nil || len(rooms) != 1 || rooms[0] != room {
		t.Fatalf("Rooms() = %q, %v", rooms, err)
	}
	// Own messages count as read.
	if u, _ := s.Unread("jens", rooms); u[room] != 1 {
		t.Errorf("unread for jens: %v", u)
	}
	if u, _ := s.Unread("anna", rooms); u[room] != 1 {
		t.Errorf("unread for anna: %v", u)
	}
	if err := s.MarkRead("jens", room, m2.ID); err != nil {
		t.Fatal(err)
	}
	if u, _ := s.Unread("jens", rooms); len(u) != 0 {
		t.Errorf("unread after reading: %v", u)
	}
	// An older cursor does not move it back.
	s.MarkRead("jens", room, msgs[0].ID)
	if u, _ := s.Unread("jens", rooms); len(u) != 0 {
		t.Errorf("the cursor moved back: %v", u)
	}
}

func TestRooms(t *testing.T) {
	if DirectRoom("bob", "anna") != DirectRoom("anna", "bob") {
		t.Error("direct room depends on the order")
	}
	if a, b, ok := Members(DirectRoom("bob", "anna")); !ok || a != "anna" || b != "bob" {
		t.Errorf("Members() = %q %q %v", a, b, ok)
	}
	for _, room := range []string{"", "x", "s:", "d:anna", "d:+b", "d:a+b+c", "s:a\x1bb", "s:a\u202eb", "s:" + strings.Repeat("a", 300)} {
		if ValidRoom(room) == nil {
			t.Errorf("%q is valid", room)
		}
	}
	for _, room := range []string{"s:1.a", "s:pi:41207.billing", "s:36542.sb-fix two", "d:anna+jens", "s:../../etc/x"} {
		if err := ValidRoom(room); err != nil {
			t.Errorf("%q: %v", room, err)
		}
	}
	// A room name never leaves the directory of the store.
	s := testStore(t)
	if _, err := s.Post("s:../../etc/x", "jens", RoleOwner, "x"); err != nil {
		t.Fatal(err)
	}
	entries, _ := os.ReadDir(s.Dir())
	if len(entries) == 0 || filepath.Dir(s.roomPath("s:../../etc/x")) != s.Dir() {
		t.Errorf("room file outside the store: %s", s.roomPath("s:../../etc/x"))
	}
}

func TestTextAndNamesAreCleaned(t *testing.T) {
	s := testStore(t)
	room := SessionRoom("1.a")
	m, err := s.Post(room, "  an\x1b[31mna\u202e ", RoleGuest, "\n a\x1b[2Jb\u009b31mc\td\u0085e\r\nf\u2066g \n\n")
	if err != nil {
		t.Fatal(err)
	}
	if m.From != "an [31mna" || m.Text != "a[2Jb31mc de\nfg" {
		t.Errorf("cleaned %q %q", m.From, m.Text)
	}
	for _, text := range []string{"", " \n\x1b ", "\x07"} {
		if _, err := s.Post(room, "jens", RoleOwner, text); !errors.Is(err, ErrEmpty) {
			t.Errorf("%q: %v", text, err)
		}
	}
	if _, err := s.Post(room, "jens", RoleOwner, strings.Repeat("x", MaxText+1)); !errors.Is(err, ErrTooLong) {
		t.Errorf("too long: %v", err)
	}
	if _, err := s.Post(room, "\x1b", RoleOwner, "x"); !errors.Is(err, ErrNoName) {
		t.Errorf("no name: %v", err)
	}
	if _, err := s.Post(room, "jens", "admin", "x"); err == nil {
		t.Error("an unknown role was accepted")
	}
	// What someone else wrote into the file is cleaned when it is read.
	f, _ := os.OpenFile(s.roomPath(room), os.O_APPEND|os.O_WRONLY, 0o600)
	fmt.Fprintf(f, "%s\nnot json\n", `{"id":"zzzz","from":"x\u001b]0;t\u0007","role":"guest","text":"a\u001bb"}`)
	f.Close()
	msgs, err := s.Read(room, 0)
	if err != nil || len(msgs) != 2 || msgs[1].From != "x ]0;t" || msgs[1].Text != "ab" {
		t.Errorf("read back %+v %v", msgs, err)
	}
}

func TestRateLimitAndRetention(t *testing.T) {
	s := testStore(t)
	room := SessionRoom("1.a")
	oldRate := RateLimit
	RateLimit = 3
	t.Cleanup(func() { RateLimit = oldRate })
	now := time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC)
	s.now = func() time.Time { return now }
	for i := range 3 {
		if _, err := s.Post(room, "anna", RoleGuest, fmt.Sprint(i)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.Post(room, "anna", RoleGuest, "x"); !errors.Is(err, ErrTooMany) {
		t.Errorf("fourth message: %v", err)
	}
	if _, err := s.Post(room, "jens", RoleOwner, "others may write"); err != nil {
		t.Error(err)
	}
	now = now.Add(time.Minute)
	if _, err := s.Post(room, "anna", RoleGuest, "later"); err != nil {
		t.Error(err)
	}

	// Old messages go, and a long room is cut back to what it keeps.
	const Keep = 5
	s.SetRetention(Keep, 0)
	RateLimit = 1000
	now = now.Add(DefaultKeepFor + time.Hour)
	for i := range Keep + keepSlack + 1 {
		now = now.Add(time.Millisecond)
		if _, err := s.Post(room, "jens", RoleOwner, fmt.Sprint("n", i)); err != nil {
			t.Fatal(err)
		}
	}
	msgs, _ := s.Read(room, 0)
	if len(msgs) > Keep+keepSlack || msgs[len(msgs)-1].Text != fmt.Sprint("n", Keep+keepSlack) {
		t.Errorf("%d messages kept, last %q", len(msgs), msgs[len(msgs)-1].Text)
	}
	for _, m := range msgs {
		if !strings.HasPrefix(m.Text, "n") {
			t.Errorf("an old message was kept: %q", m.Text)
		}
	}
}

func TestIDsStayOrderedWhenTheClockGoesBack(t *testing.T) {
	s := testStore(t)
	room := SessionRoom("1.a")
	now := time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC)
	s.now = func() time.Time { return now }
	a, _ := s.Post(room, "jens", RoleOwner, "a")
	now = now.Add(-time.Hour)
	b, err := s.Post(room, "jens", RoleOwner, "b")
	if err != nil || b.ID <= a.ID {
		t.Errorf("IDs %q then %q, %v", a.ID, b.ID, err)
	}
	c, _ := s.Post(room, "jens", RoleOwner, "c")
	if c.ID <= b.ID {
		t.Errorf("IDs %q then %q", b.ID, c.ID)
	}
}

func TestFiles(t *testing.T) {
	s := testStore(t)
	room := SessionRoom("1.a")
	src := filepath.Join(t.TempDir(), "notes.txt")
	os.WriteFile(src, []byte("some notes"), 0o644)
	m, err := s.PostFile(room, "jens", RoleOwner, src)
	if err != nil || m.File == nil || m.File.Name != "notes.txt" || m.File.Size != 10 {
		t.Fatalf("PostFile() = %+v, %v", m, err)
	}
	dest := t.TempDir()
	saved, err := s.Save(m.ID, dest)
	if err != nil || saved != filepath.Join(dest, "notes.txt") {
		t.Fatalf("Save() = %q, %v", saved, err)
	}
	if data, _ := os.ReadFile(saved); string(data) != "some notes" {
		t.Errorf("saved %q", data)
	}
	if _, err := s.Save(m.ID, dest); err == nil {
		t.Error("an existing file was overwritten")
	}
	if _, err := s.Save("nosuchid", dest); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown ID: %v", err)
	}

	// Links, directories, FIFOs and large files are not shared.
	link := filepath.Join(t.TempDir(), "link")
	os.Symlink(src, link)
	if _, err := s.PostFile(room, "jens", RoleOwner, link); err == nil {
		t.Error("a link was followed")
	}
	if _, err := s.PostFile(room, "jens", RoleOwner, t.TempDir()); err == nil {
		t.Error("a directory was shared")
	}
	fifo := filepath.Join(t.TempDir(), "fifo")
	if exec.Command("mkfifo", fifo).Run() == nil {
		done := make(chan error, 1)
		go func() { _, err := s.PostFile(room, "jens", RoleOwner, fifo); done <- err }()
		select {
		case err := <-done:
			if err == nil {
				t.Error("a FIFO was shared")
			}
		case <-time.After(5 * time.Second):
			t.Fatal("sharing a FIFO blocks")
		}
	}
	oldMax := MaxFile
	MaxFile = 5
	t.Cleanup(func() { MaxFile = oldMax })
	if _, err := s.PostFile(room, "jens", RoleOwner, src); err == nil {
		t.Error("a file over the limit was shared")
	}
	MaxFile = oldMax

	// Files of messages that are gone are pruned.
	os.Remove(s.roomPath(room))
	os.WriteFile(src, []byte("x"), 0o644)
	if _, err := s.PostFile(SessionRoom("2.b"), "jens", RoleOwner, src); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(s.fileDir(m.ID)); err == nil {
		t.Error("the file of a removed message is still kept")
	}
	entries, _ := os.ReadDir(filepath.Join(s.Dir(), "files"))
	if len(entries) != 1 {
		t.Errorf("%d file directories", len(entries))
	}
}

func TestFileNames(t *testing.T) {
	for in, want := range map[string]string{
		"a.txt": "a.txt", "..": "", ".": "", "a/b": "a_b", `a\b`: `a_b`, "a\x1bb": "a b", "": "",
		"x\u202egnp.exe": "xgnp.exe",
	} {
		if got := fileName(in); got != want {
			t.Errorf("fileName(%q) = %q, want %q", in, got, want)
		}
	}
}

// Posts from several processes at the same time all arrive, each once.
func TestConcurrentPostsFromProcesses(t *testing.T) {
	if dir := os.Getenv("CHAT_POST_DIR"); dir != "" {
		s, _ := Open(dir)
		for i := range 20 {
			if _, err := s.Post(SessionRoom("1.a"), os.Getenv("CHAT_POST_NAME"), RoleGuest, fmt.Sprint(i)); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		}
		os.Exit(0)
	}
	s := testStore(t)
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			cmd := exec.Command(exe, "-test.run=^TestConcurrentPostsFromProcesses$")
			cmd.Env = append(os.Environ(), "CHAT_POST_DIR="+s.Dir(), fmt.Sprintf("CHAT_POST_NAME=w%d", i))
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Errorf("writer %d: %v %s", i, err, out)
			}
		}()
	}
	wg.Wait()
	msgs, err := s.Read(SessionRoom("1.a"), 0)
	if err != nil || len(msgs) != 80 {
		t.Fatalf("%d messages, %v", len(msgs), err)
	}
	seen := map[string]bool{}
	for _, m := range msgs {
		if seen[m.ID] {
			t.Errorf("ID %s twice", m.ID)
		}
		seen[m.ID] = true
	}
}

func TestOwnerNameHasNoPlus(t *testing.T) {
	if got := OwnerName("a+b"); got != "a-b" || ValidRoom(DirectRoom(got, "anna")) != nil {
		t.Errorf("OwnerName(a+b) = %q", got)
	}
}

func TestRetentionIsSetPerStoreAndHidesOldMessages(t *testing.T) {
	s := testStore(t)
	room := SessionRoom("1.a")
	now := time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC)
	s.now = func() time.Time { return now }
	s.SetRetention(0, 2*24*time.Hour)
	if s.keep != DefaultKeep || s.keepFor != 2*24*time.Hour {
		t.Fatalf("retention %d %v", s.keep, s.keepFor)
	}
	if _, err := s.Post(room, "jens", RoleOwner, "old"); err != nil {
		t.Fatal(err)
	}
	now = now.Add(24 * time.Hour)
	if _, err := s.Post(room, "jens", RoleOwner, "new"); err != nil {
		t.Fatal(err)
	}
	// Nobody posts any more: the old message is hidden when it is too old, still in the file.
	now = now.Add(36 * time.Hour)
	msgs, err := s.Read(room, 0)
	if err != nil || len(msgs) != 1 || msgs[0].Text != "new" {
		t.Errorf("read %+v %v", msgs, err)
	}
	if n, _ := s.Unread("anna", []string{room}); n[room] != 1 {
		t.Errorf("unread %v", n)
	}
	// Another store of the same directory with other values reads by its own.
	other, _ := Open(s.Dir())
	other.now = s.now
	if msgs, _ := other.Read(room, 0); len(msgs) != 2 {
		t.Errorf("default retention read %d messages", len(msgs))
	}
}

func TestClearIsForOneReader(t *testing.T) {
	s := testStore(t)
	room := SessionRoom("1.a")
	for _, text := range []string{"one", "two"} {
		if _, err := s.Post(room, "anna", RoleGuest, text); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Clear("jens", room); err != nil {
		t.Fatal(err)
	}
	if msgs, _ := s.ReadFor("jens", room, 0); len(msgs) != 0 {
		t.Errorf("jens still sees %+v", msgs)
	}
	if n, _ := s.Unread("jens", []string{room}); n[room] != 0 {
		t.Errorf("cleared messages are unread: %v", n)
	}
	if msgs, _ := s.ReadFor("anna", room, 0); len(msgs) != 2 {
		t.Errorf("anna sees %d messages", len(msgs))
	}
	s.Post(room, "anna", RoleGuest, "three")
	if msgs, _ := s.ReadFor("jens", room, 0); len(msgs) != 1 || msgs[0].Text != "three" {
		t.Errorf("after a new message jens sees %+v", msgs)
	}
	// Clearing is not a room: the room list stays as it was.
	if rooms, _ := s.Rooms(); len(rooms) != 1 {
		t.Errorf("rooms %v", rooms)
	}
	// An empty room has nothing to clear.
	if err := s.Clear("jens", SessionRoom("2.b")); err != nil {
		t.Error(err)
	}
}

func TestResetClearsForEveryone(t *testing.T) {
	s := testStore(t)
	room, other := SessionRoom("1.a"), SessionRoom("2.b")
	s.Post(room, "anna", RoleGuest, "hello")
	src := filepath.Join(t.TempDir(), "notes.txt")
	os.WriteFile(src, []byte("notes"), 0o600)
	shared, err := s.PostFile(room, "jens", RoleOwner, src)
	if err != nil {
		t.Fatal(err)
	}
	kept, err := s.PostFile(other, "jens", RoleOwner, src)
	if err != nil {
		t.Fatal(err)
	}
	s.MarkRead("anna", room, shared.ID)
	before := s.Changed()
	time.Sleep(10 * time.Millisecond)

	m, err := s.Reset(room, "jens")
	if err != nil {
		t.Fatal(err)
	}
	msgs, _ := s.Read(room, 0)
	if len(msgs) != 1 || msgs[0].Event != EventReset || msgs[0].From != "jens" || msgs[0].Role != RoleOwner || msgs[0].ID != m.ID {
		t.Fatalf("after reset %+v", msgs)
	}
	if m.ID <= shared.ID {
		t.Errorf("the reset message %q does not sort after %q", m.ID, shared.ID)
	}
	// The others learn about it as about any new message.
	if n, _ := s.Unread("anna", []string{room}); n[room] != 1 {
		t.Errorf("unread for anna %v", n)
	}
	if !s.Changed().After(before) {
		t.Error("Changed did not move")
	}
	// The file of the room is gone, the one of the other room stays.
	if _, _, _, err := s.FilePath(shared.ID); err == nil {
		t.Error("the shared file of the cleared room is still there")
	}
	if _, _, _, err := s.FilePath(kept.ID); err != nil {
		t.Errorf("the file of the other room: %v", err)
	}
	if _, err := s.Reset("bad", "jens"); err == nil {
		t.Error("reset of an invalid room")
	}
}

func TestReadShowsNoMoreThanTheRoomKeeps(t *testing.T) {
	s := testStore(t)
	room := SessionRoom("1.a")
	s.SetRetention(5, 0)
	for i := range 10 {
		if _, err := s.Post(room, "jens", RoleOwner, fmt.Sprint("m", i)); err != nil {
			t.Fatal(err)
		}
	}
	msgs, err := s.Read(room, 0)
	if err != nil || len(msgs) != 5 || msgs[0].Text != "m5" || msgs[4].Text != "m9" {
		t.Errorf("read %d messages, %+v, %v", len(msgs), msgs, err)
	}
	if n, _ := s.Unread("anna", []string{room}); n[room] != 5 {
		t.Errorf("unread %v", n)
	}
}
