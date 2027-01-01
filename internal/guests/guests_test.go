package guests

import (
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"

	"github.com/jagottsicher/switchboard/internal/answer"
	"github.com/jagottsicher/switchboard/internal/gitinfo"
	"github.com/jagottsicher/switchboard/internal/host"
	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/sessions"
	"github.com/jagottsicher/switchboard/internal/state"
)

// newKey returns a new public key in the format of authorized_keys and its fingerprint.
func newKey(t *testing.T, comment string) (string, string) {
	t.Helper()
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	k, err := ssh.NewPublicKey(pub)
	if err != nil {
		t.Fatal(err)
	}
	line := strings.TrimSpace(string(ssh.MarshalAuthorizedKey(k))) + " " + comment
	return line, ssh.FingerprintSHA256(k)
}

func TestParseKey(t *testing.T) {
	line, fp := newKey(t, "anna@laptop")
	got, gotFP, err := ParseKey("  " + line + "  ")
	if err != nil || got != line || gotFP != fp {
		t.Errorf("ParseKey = %q, %q, %v", got, gotFP, err)
	}
	if _, _, err := ParseKey(`command="ls" ` + line); err == nil || !strings.Contains(err.Error(), "options") {
		t.Errorf("key with options: %v", err)
	}
	if _, _, err := ParseKey("ssh-ed25519 notbase64"); err == nil {
		t.Error("broken key accepted")
	}
}

func TestValidate(t *testing.T) {
	k1, fp1 := newKey(t, "a")
	k2, _ := newKey(t, "b")
	tests := []struct {
		name string
		f    File
		want string
	}{
		{"ok", File{Guests: []Guest{{Name: "anna", Keys: []string{k1}}}, Shares: []Share{{Session: "api-*", Guest: "anna", Allow: "send"}}}, ""},
		{"bad name", File{Guests: []Guest{{Name: "Anna Smith"}}}, "guest name"},
		{"twice", File{Guests: []Guest{{Name: "anna"}, {Name: "anna"}}}, "twice"},
		{"shared key", File{Guests: []Guest{{Name: "anna", Keys: []string{k1}}, {Name: "tom", Keys: []string{k1}}}}, "both"},
		{"bad key", File{Guests: []Guest{{Name: "anna", Keys: []string{"nope"}}}}, "not a public key"},
		{"unknown guest", File{Guests: []Guest{{Name: "anna", Keys: []string{k2}}}, Shares: []Share{{Session: "x", Guest: "tom", Allow: "view"}}}, "unknown guest"},
		{"bad access", File{Guests: []Guest{{Name: "anna"}}, Shares: []Share{{Session: "x", Guest: "anna", Allow: "root"}}}, "unknown access"},
		{"bad pattern", File{Guests: []Guest{{Name: "anna"}}, Shares: []Share{{Session: "[x", Guest: "anna", Allow: "view"}}}, "pattern"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.f.Validate()
			if (err == nil) != (tt.want == "") || (err != nil && !strings.Contains(err.Error(), tt.want)) {
				t.Errorf("Validate() = %v, want %q", err, tt.want)
			}
		})
	}
	f := tests[0].f
	f.Validate()
	if g, ok := f.GuestForKey(fp1); !ok || g != "anna" {
		t.Errorf("GuestForKey = %q, %v", g, ok)
	}
}

func TestAccess(t *testing.T) {
	f := File{
		Guests: []Guest{{Name: "anna"}, {Name: "tom"}},
		Shares: []Share{
			{Session: "api-*", Guest: "anna", Allow: "view"},
			{Session: "api-payments", Guest: "anna", Allow: "attach"},
			{Session: "web", Guest: "tom", Allow: "send"},
			{Session: "123.exact", Guest: "tom", Allow: "view"},
		},
	}
	if err := f.Validate(); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		guest, id string
		want      Access
	}{
		{"anna", "1.api-users", View},
		{"anna", "2.api-payments", Attach},
		{"anna", "3.web", None},
		{"tom", "4.web", Send},
		{"tom", "5.webshop", None},
		{"tom", "123.exact", View},
		{"tom", "124.exact", None},
		{"nobody", "1.api-users", None},
	}
	for _, tt := range tests {
		if got := f.Access(tt.guest, tt.id, ""); got != tt.want {
			t.Errorf("Access(%s, %s) = %v, want %v", tt.guest, tt.id, got, tt.want)
		}
	}
}

func TestViewers(t *testing.T) {
	f := File{
		Guests: []Guest{{Name: "anna"}, {Name: "tom"}, {Name: "zoe"}},
		Shares: []Share{
			{Session: "api-*", Guest: "anna", Allow: "view"},
			{Session: "api-users", Guest: "tom", Allow: "send"},
		},
	}
	if got := f.Viewers("1.api-users", ""); !slices.Equal(got, []string{"anna", "tom"}) {
		t.Errorf("Viewers(api-users) = %v", got)
	}
	if got := f.Viewers("2.web", ""); len(got) != 0 {
		t.Errorf("Viewers(web) = %v", got)
	}
}

func TestSessionName(t *testing.T) {
	for in, want := range map[string]string{"123.api": "api", "1.a.b": "a.b", "api": "api", "x.y": "x.y"} {
		if got := SessionName(in); got != want {
			t.Errorf("SessionName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSaveLoadAndPermissions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "guests.toml")
	k, _ := newKey(t, "anna")
	f := &File{Guests: []Guest{{Name: "anna", Keys: []string{k}}}, Shares: []Share{{Session: "api", Guest: "anna", Allow: "send"}}}
	if err := Save(path, f); err != nil {
		t.Fatal(err)
	}
	info, _ := os.Stat(path)
	if info.Mode().Perm() != 0o600 {
		t.Errorf("mode %v", info.Mode().Perm())
	}
	got, err := Load(path)
	if err != nil || len(got.Guests) != 1 || got.Access("anna", "1.api", "") != Send {
		t.Fatalf("Load = %+v, %v", got, err)
	}
	os.Chmod(path, 0o666)
	if _, err := Load(path); !errors.Is(err, ErrUnsafe) {
		t.Errorf("group-writable file: %v", err)
	}
	if f, err := Load(filepath.Join(t.TempDir(), "missing.toml")); err != nil || len(f.Guests) != 0 {
		t.Errorf("missing file: %v", err)
	}
	if err := Save(path, &File{Shares: []Share{{Session: "x", Guest: "ghost", Allow: "view"}}}); err == nil {
		t.Error("Save accepted an invalid file")
	}
}

func TestWatcherFollowsChangesAndFailsClosed(t *testing.T) {
	orig := checkEvery
	checkEvery = 0
	t.Cleanup(func() { checkEvery = orig })
	path := filepath.Join(t.TempDir(), "guests.toml")
	k, fp := newKey(t, "anna")
	Save(path, &File{Guests: []Guest{{Name: "anna", Keys: []string{k}}}})
	w := NewWatcher(path)
	if f, err := w.Current(); err != nil || len(f.Guests) != 1 {
		t.Fatalf("Current = %v", err)
	}
	time.Sleep(10 * time.Millisecond)
	os.WriteFile(path, []byte("[[guest]]\nname = 'Bad Name'\n"), 0o600)
	if _, err := w.Current(); err == nil {
		t.Fatal("broken file accepted")
	}
	time.Sleep(10 * time.Millisecond)
	Save(path, &File{})
	f, err := w.Current()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := f.GuestForKey(fp); ok {
		t.Error("removed guest still known")
	}
}

func TestLog(t *testing.T) {
	dir := t.TempDir()
	l := OpenLog(dir)
	for i := range 3 {
		l.Add(Entry{Event: EventSend, Guest: "anna", Detail: strings.Repeat("x", i)})
	}
	entries, err := ReadLog(dir, 2)
	if err != nil || len(entries) != 2 || entries[1].Detail != "xx" || entries[0].Time.IsZero() {
		t.Errorf("ReadLog = %+v, %v", entries, err)
	}
	info, _ := os.Stat(LogPath(dir))
	if info.Mode().Perm() != 0o600 {
		t.Errorf("log mode %v", info.Mode().Perm())
	}
}

func TestPresence(t *testing.T) {
	dir := t.TempDir()
	orig := alive
	t.Cleanup(func() { alive = orig })
	alive = func(pid int) bool { return pid == 10 }
	WritePresence(PresenceFile(dir, 10, 1), Presence{PID: 10, Guest: "tom", Session: "web", Since: time.Now()})
	WritePresence(PresenceFile(dir, 10, 2), Presence{PID: 10, Guest: "anna", Session: "api", Attached: true, Since: time.Now()})
	WritePresence(PresenceFile(dir, 10, 3), Presence{PID: 10, Guest: "anna", Session: "api", Attached: true, Since: time.Now()})
	WritePresence(PresenceFile(dir, 99, 1), Presence{PID: 99, Guest: "ghost", Since: time.Now()})
	online := Online(dir)
	if len(online) != 3 || online[0].Guest != "anna" {
		t.Fatalf("Online = %+v", online)
	}
	if got := Summary(online); got != "anna attached to api, tom (web)" {
		t.Errorf("Summary = %q", got)
	}
	if _, err := os.Stat(PresenceFile(dir, 99, 1)); !os.IsNotExist(err) {
		t.Error("file of a dead server was kept")
	}
	WriteServer(dir, Server{PID: 10, Listen: ":2222"})
	if s, ok := RunningServer(dir); !ok || s.Listen != ":2222" {
		t.Errorf("RunningServer = %+v, %v", s, ok)
	}
	RemoveServer(dir, 10)
	if _, ok := RunningServer(dir); ok || len(Online(dir)) != 0 {
		t.Error("RemoveServer left files")
	}
}

// inner is a fake machine with three sessions.
type inner struct {
	typed []string
}

var innerSessions = []sessions.Info{
	{Session: screen.Session{ID: "1.api", Name: "api"}},
	{Session: screen.Session{ID: "2.web", Name: "web"}},
	{Session: screen.Session{ID: "3.secret", Name: "secret"}},
}

func (*inner) Name() string                                { return "" }
func (*inner) Snapshot(id string, _ int) ([]string, error) { return []string{"colored " + id}, nil }
func (*inner) List() (sessions.Listing, error) {
	return sessions.Listing{Sessions: innerSessions, Warn: errors.New("pruning failed")}, nil
}
func (*inner) Find(string) (screen.Session, int, error) { return screen.Session{}, 0, nil }
func (*inner) Hardcopy(id string, _ int, _ bool) ([]string, error) {
	return []string{"screen of " + id}, nil
}
func (i *inner) Stuff(id string, _ int, text string, _ bool) error {
	i.typed = append(i.typed, id+":"+text)
	return nil
}
func (*inner) ReadDialog(string, int) (answer.Dialog, error) { return answer.Dialog{}, nil }
func (i *inner) SendChoice(id string, _, n int, label, _ string) error {
	i.typed = append(i.typed, id+":"+label)
	return nil
}
func (i *inner) SendText(id string, _, n int, label, _, text string) error {
	i.typed = append(i.typed, id+":"+text)
	return nil
}
func (*inner) Start(string, string, host.Size) (screen.Session, error) {
	return screen.Session{ID: "9.new"}, nil
}
func (*inner) ToggleMouse(string, int) (bool, error) { return false, nil }
func (*inner) StartShell(string, host.Size) (screen.Session, error) {
	return screen.Session{ID: "9.sh"}, nil
}
func (*inner) CompleteDir(string) ([]string, error)                { return nil, nil }
func (*inner) PutFile(string, int, string, []byte) (string, error) { return "/inner/upload", nil }
func (*inner) History(string) ([]state.Event, error)               { return nil, nil }
func (*inner) AttachCmd(string) *exec.Cmd                          { return exec.Command("true") }
func (*inner) MarkUsed(string) error                               { return nil }
func (*inner) Close() error                                        { return nil }

func guestHost(t *testing.T, shares ...Share) (*Host, *inner, string, string) {
	t.Helper()
	orig := checkEvery
	checkEvery = 0
	t.Cleanup(func() { checkEvery = orig })
	dir := t.TempDir()
	path := filepath.Join(dir, "guests.toml")
	k, fp := newKey(t, "anna")
	if err := Save(path, &File{Guests: []Guest{{Name: "anna", Keys: []string{k}}}, Shares: shares}); err != nil {
		t.Fatal(err)
	}
	in := &inner{}
	return NewHost(in, NewWatcher(path), OpenLog(dir), "anna", fp, "10.0.0.5:4711"), in, path, dir
}

func TestHostShowsOnlySharedSessions(t *testing.T) {
	h, _, _, _ := guestHost(t, Share{Session: "api", Guest: "anna", Allow: "view"}, Share{Session: "web", Guest: "anna", Allow: "send"})
	list, err := h.List()
	infos, warn := list.Sessions, list.Warn
	if err != nil || warn != nil || len(infos) != 2 || infos[0].ID != "1.api" || infos[1].ID != "2.web" {
		t.Fatalf("List = %v, %v, %v", infos, warn, err)
	}
	if _, _, err := h.Find("secret"); err == nil {
		t.Error("Find reached an unshared session")
	}
	if s, _, err := h.Find("web"); err != nil || s.ID != "2.web" {
		t.Errorf("Find(web) = %v, %v", s, err)
	}
	if _, err := h.Hardcopy("3.secret", 0, true); !errors.Is(err, ErrNotShared) {
		t.Errorf("Hardcopy of an unshared session: %v", err)
	}
	if _, err := h.Hardcopy("9.api", 0, true); !errors.Is(err, ErrNotShared) {
		t.Errorf("Hardcopy of a made-up ID with a shared name: %v", err)
	}
	if lines, err := h.Hardcopy("1.api", 0, true); err != nil || lines[0] != "screen of 1.api" {
		t.Errorf("Hardcopy = %v, %v", lines, err)
	}
}

// TestHostRedactsWokenByMessage: "Woken by ..." names another session, which this guest's share
// may not even mention, so List must strip it like it already strips private git details.
func TestHostRedactsWokenByMessage(t *testing.T) {
	h, _, _, _ := guestHost(t, Share{Session: "api", Guest: "anna", Allow: "view"})
	orig := innerSessions[0].Message
	innerSessions[0].Message = sessions.WokenByPrefix + "web"
	t.Cleanup(func() { innerSessions[0].Message = orig })
	list, err := h.List()
	if err != nil || len(list.Sessions) != 1 || list.Sessions[0].ID != "1.api" {
		t.Fatalf("List = %+v, %v", list, err)
	}
	if list.Sessions[0].Message != "" {
		t.Errorf("message = %q, want redacted", list.Sessions[0].Message)
	}
}

// TestHostMarkUsedIsANoOp: "last used" shows what the owner worked on by hand, not a guest, so
// MarkUsed never even checks a share; it must not fail on a session not shared at all.
func TestHostMarkUsedIsANoOp(t *testing.T) {
	h, _, _, _ := guestHost(t, Share{Session: "api", Guest: "anna", Allow: "view"})
	if err := h.MarkUsed("3.secret"); err != nil {
		t.Errorf("MarkUsed on an unshared session = %v, want nil (no-op)", err)
	}
}

func TestHostEnforcesAccess(t *testing.T) {
	h, in, _, dir := guestHost(t, Share{Session: "api", Guest: "anna", Allow: "view"}, Share{Session: "web", Guest: "anna", Allow: "send"})
	if err := h.Stuff("1.api", 0, "rm -rf ~", true); !errors.Is(err, ErrNotAllowed) {
		t.Errorf("Stuff with view access: %v", err)
	}
	if err := h.SendChoice("1.api", 0, 1, "Yes", "fp"); !errors.Is(err, ErrNotAllowed) {
		t.Errorf("SendChoice with view access: %v", err)
	}
	if err := h.Stuff("2.web", 0, "run the tests", true); err != nil {
		t.Errorf("Stuff with send access: %v", err)
	}
	if err := h.SendText("2.web", 0, 3, "Type something.", "fp", "green tea"); err != nil {
		t.Errorf("SendText with send access: %v", err)
	}
	if err := h.AttachCmd("2.web").Start(); !errors.Is(err, ErrNotAllowed) {
		t.Errorf("attach with send access: %v", err)
	}
	if _, err := h.Start("~/", "", host.Size{}); !errors.Is(err, ErrNotAllowed) {
		t.Errorf("Start: %v", err)
	}
	if _, err := h.StartShell("~/", host.Size{}); !errors.Is(err, ErrNotAllowed) {
		t.Errorf("StartShell: %v", err)
	}
	if _, err := h.CompleteDir("~/"); !errors.Is(err, ErrNotAllowed) {
		t.Errorf("CompleteDir: %v", err)
	}
	if _, err := h.PutFile("2.web", 0, "a.png", []byte("x")); !errors.Is(err, ErrNotAllowed) {
		t.Errorf("PutFile with send access: %v, want ErrNotAllowed even with send access", err)
	}
	if strings.Join(in.typed, ",") != "2.web:run the tests,2.web:green tea" {
		t.Errorf("typed %q", in.typed)
	}
	entries, _ := ReadLog(dir, 20)
	var events []string
	for _, e := range entries {
		if e.Guest != "anna" || e.Addr != "10.0.0.5:4711" {
			t.Errorf("entry without guest or address: %+v", e)
		}
		events = append(events, e.Event+" "+e.Session+" "+e.Detail)
	}
	want := "denied api send,denied api send,send web run the tests,answer web 3. Type something.: green tea,denied web attach,denied  start,denied  start,denied web put_file"
	if got := strings.Join(events, ","); got != want {
		t.Errorf("log\n got %s\nwant %s", got, want)
	}
}

func TestHostFollowsChanges(t *testing.T) {
	h, _, path, _ := guestHost(t, Share{Session: "*", Guest: "anna", Allow: "send"})
	if err := h.Stuff("1.api", 0, "x", true); err != nil {
		t.Fatal(err)
	}
	f, _ := Load(path)
	f.Shares = nil
	time.Sleep(10 * time.Millisecond)
	Save(path, f)
	if err := h.Stuff("1.api", 0, "x", true); !errors.Is(err, ErrNotShared) {
		t.Errorf("after the share was taken back: %v", err)
	}
	if list, _ := h.List(); len(list.Sessions) != 0 {
		t.Errorf("List after unsharing = %v", list.Sessions)
	}
	if err := h.Enforce(); err != nil {
		t.Errorf("Enforce without shares: %v", err)
	}
	f.Guests = nil
	time.Sleep(10 * time.Millisecond)
	Save(path, f)
	if err := h.Enforce(); !errors.Is(err, ErrGone) {
		t.Errorf("Enforce after the guest was removed: %v", err)
	}
	if _, err := h.List(); !errors.Is(err, ErrGone) {
		t.Errorf("List after the guest was removed: %v", err)
	}
}

func TestParseAccess(t *testing.T) {
	for _, s := range []string{"view", "send", "attach"} {
		a, err := ParseAccess(s)
		if err != nil || a.String() != s {
			t.Errorf("ParseAccess(%q) = %v, %v", s, a, err)
		}
	}
	if _, err := ParseAccess("none"); err == nil {
		t.Error("none accepted as a share")
	}
}

// TestWatcherSeesEveryChange covers a rewrite with the same size and modification time, and a
// file that becomes safe through chmod alone.
func TestWatcherSeesEveryChange(t *testing.T) {
	path := filepath.Join(t.TempDir(), "guests.toml")
	k, _ := newKey(t, "anna")
	Save(path, &File{Guests: []Guest{{Name: "anna", Keys: []string{k}}}, Shares: []Share{{Session: "api", Guest: "anna", Allow: "send"}}})
	info, _ := os.Stat(path)
	orig := checkEvery
	checkEvery = 0
	t.Cleanup(func() { checkEvery = orig })
	w := NewWatcher(path)
	if f, _ := w.Current(); f.Access("anna", "1.api", "") != Send {
		t.Fatal("not loaded")
	}
	f, _ := Load(path)
	f.Shares[0].Allow = "view"
	Save(path, f)
	os.Chtimes(path, info.ModTime(), info.ModTime())
	if after, _ := os.Stat(path); after.Size() != info.Size() {
		t.Fatalf("the test needs the same size: %d and %d", after.Size(), info.Size())
	}
	if f, err := w.Current(); err != nil || f.Access("anna", "1.api", "") != View {
		t.Errorf("a same-size rewrite with the old time was missed: %v", err)
	}

	os.Chmod(path, 0o666)
	if _, err := w.Current(); !errors.Is(err, ErrUnsafe) {
		t.Fatalf("writable file: %v", err)
	}
	os.Chmod(path, 0o600)
	if f, err := w.Current(); err != nil || f.Access("anna", "1.api", "") != View {
		t.Errorf("chmod go-w did not make the file usable again: %v", err)
	}
}

func TestLoadRefusesAWritableDirectory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "conf")
	path := filepath.Join(dir, "guests.toml")
	Save(path, &File{})
	os.Chmod(dir, 0o777)
	t.Cleanup(func() { os.Chmod(dir, 0o700) })
	if _, err := Load(path); err == nil || !strings.Contains(err.Error(), "directory") {
		t.Errorf("Load in a world-writable directory: %v", err)
	}
}

func TestLogReportsWriteErrors(t *testing.T) {
	dir := t.TempDir()
	l := OpenLog(filepath.Join(dir, "missing", "dir"))
	var reported error
	l.OnError = func(err error) { reported = err }
	if err := l.Add(Entry{Event: EventSend}); err == nil || reported == nil {
		t.Errorf("Add = %v, reported %v", err, reported)
	}
}

func TestDeniedIsLogged(t *testing.T) {
	h, _, _, dir := guestHost(t, Share{Session: "api", Guest: "anna", Allow: "view"})
	h.Denied("1.api", Send)
	h.Hardcopy("3.secret", 0, false)
	entries, _ := ReadLog(dir, 10)
	var got []string
	for _, e := range entries {
		got = append(got, e.Event+" "+e.Session+" "+e.Detail)
	}
	if strings.Join(got, ",") != "denied api send,denied secret view" {
		t.Errorf("log: %q", got)
	}
}

// TestLoadAcceptsTheUsersOwnGroup: with a group of its own per user and umask 0002, files and
// directories are group-writable; that group is the user alone.
func TestLoadAcceptsTheUsersOwnGroup(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "conf")
	path := filepath.Join(dir, "guests.toml")
	Save(path, &File{})
	info, _ := os.Stat(dir)
	if st, ok := info.Sys().(*syscall.Stat_t); !ok || int(st.Gid) != os.Getegid() {
		t.Skip("the temporary directory does not belong to the user's group")
	}
	os.Chmod(dir, 0o775)
	os.Chmod(path, 0o664)
	t.Cleanup(func() { os.Chmod(dir, 0o700) })
	if _, err := Load(path); err != nil {
		t.Errorf("Load with write access for the user's own group: %v", err)
	}
}

func TestGuestsSeeNoChangedFiles(t *testing.T) {
	orig := innerSessions
	t.Cleanup(func() { innerSessions = orig })
	innerSessions = []sessions.Info{{
		Session: screen.Session{ID: "1.api", Name: "api"},
		Git:     &gitinfo.Info{Branch: "main", Modified: 2, Repo: "github.com/a/private", Files: []string{"secret.go"}},
	}}
	h, _, _, _ := guestHost(t, Share{Session: "api", Guest: "anna", Allow: "view"})
	list, err := h.List()
	infos := list.Sessions
	if err != nil || len(infos) != 1 || infos[0].Git == nil {
		t.Fatalf("List = %v, %v", infos, err)
	}
	if g := infos[0].Git; g.Branch != "main" || g.Modified != 2 || g.Files != nil || g.Repo != "" {
		t.Errorf("guest sees %+v", g)
	}
	if orig := innerSessions[0].Git; len(orig.Files) != 1 {
		t.Error("the owner's list was changed")
	}
}

// A share from before switchboard knew tmux does not cover agents there, not even by a pattern. A new
// one does, and is kept in two entries that an older version reads without covering more.
func TestSharesAndTmux(t *testing.T) {
	old := innerSessions
	t.Cleanup(func() { innerSessions = old })
	innerSessions = []sessions.Info{
		{Session: screen.Session{ID: "1.api", Name: "api"}},
		{Session: screen.Session{ID: "4.api-x", Name: "api-x", Backend: "tmux", Where: "private:1.0"}},
	}
	see := func(h *Host) string {
		list, err := h.List()
		if err != nil {
			t.Fatal(err)
		}
		var ids []string
		for _, s := range list.Sessions {
			ids = append(ids, s.ID)
			if s.Where != "" {
				t.Error("a guest learns the name of the owner's tmux session")
			}
		}
		return strings.Join(ids, " ")
	}
	h, _, _, _ := guestHost(t, Share{Session: "api*", Guest: "anna", Allow: "attach"})
	if got := see(h); got != "1.api" {
		t.Errorf("an old share shows %q", got)
	}
	if h.Access("4.api-x") != None || h.Access("9.api-gone") != None {
		t.Error("an old share gives access to tmux, or to a session of which nothing is known")
	}
	h, _, path, _ := guestHost(t, Share{Session: "api*", Guest: "anna", Allow: "send", Tmux: true})
	if got := see(h); got != "1.api 4.api-x" || h.Access("4.api-x") != Send || h.Access("9.api-gone") != Send {
		t.Errorf("a new share shows %q", got)
	}
	data, _ := os.ReadFile(path)
	if n := strings.Count(string(data), "[[share]]"); n != 2 || !strings.Contains(string(data), `"tmux:api*"`) {
		t.Errorf("the file:\n%s", data)
	}
	if f, err := Load(path); err != nil || len(f.Shares) != 1 || !f.Shares[0].Tmux {
		t.Errorf("read again: %+v, %v", f, err)
	}
	h, _, _, _ = guestHost(t, Share{Session: "tmux:api*", Guest: "anna", Allow: "view"})
	if got := see(h); got != "4.api-x" {
		t.Errorf("a share for tmux alone shows %q", got)
	}
	// The same again for herdr-core, which came later still.
	innerSessions = append(innerSessions, sessions.Info{Session: screen.Session{ID: "5.api-h", Name: "api-h", Backend: "herdr-core"}})
	h, _, _, _ = guestHost(t, Share{Session: "api*", Guest: "anna", Allow: "send", Tmux: true})
	if got := see(h); got != "1.api 4.api-x" || h.Access("5.api-h") != None {
		t.Errorf("a share from before shows %q", got)
	}
	h, _, path, _ = guestHost(t, Share{Session: "api*", Guest: "anna", Allow: "send", Tmux: true, Herdr: true})
	if got := see(h); got != "1.api 4.api-x 5.api-h" {
		t.Errorf("a new share shows %q", got)
	}
	if f, err := Load(path); err != nil || len(f.Shares) != 1 || !f.Shares[0].Tmux || !f.Shares[0].Herdr {
		t.Errorf("read again: %+v, %v", f, err)
	}
}

// The two entries of a share may have been changed apart from each other, by hand or by an older
// version. The commands still mean both.
func TestSharesChangedApart(t *testing.T) {
	apart := func() *File {
		return &File{Guests: []Guest{{Name: "anna"}, {Name: "tom"}}, Shares: fold([]Share{
			{Session: "api", Guest: "anna", Allow: "view"},
			{Session: "tmux:api", Guest: "anna", Allow: "attach"},
			{Session: "tmux:api", Guest: "tom", Allow: "attach"},
		})}
	}
	f := apart()
	f.Grant("api", "anna", "send")
	if a, b := f.Access("anna", "1.api", ""), f.Access("anna", "1.api", "tmux"); a != Send || b != Send || len(f.Shares) != 2 {
		t.Errorf("after a new share: %v in screen, %v in tmux, %+v", a, b, f.Shares)
	}
	f = apart()
	f.Shares = slices.DeleteFunc(f.Shares, func(s Share) bool { return s.Guest == "anna" && s.Names("api") })
	if f.Access("anna", "1.api", "") != None || f.Access("anna", "1.api", "tmux") != None || f.Access("tom", "1.api", "tmux") != Attach {
		t.Errorf("after taking it back: %+v", f.Shares)
	}
	if (Share{Session: "api"}).Names("tmux:api") {
		t.Error("the share for tmux alone also names the one for screen")
	}
}
