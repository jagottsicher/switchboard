package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/crypto/ssh"

	"github.com/jagottsicher/switchboard/internal/guests"
)

func pubKey(t *testing.T, comment string) string {
	t.Helper()
	pub, _, _ := ed25519.GenerateKey(rand.Reader)
	k, _ := ssh.NewPublicKey(pub)
	return strings.TrimSpace(string(ssh.MarshalAuthorizedKey(k))) + " " + comment
}

// run executes the root command with args and returns its output.
func run(t *testing.T, stdin string, args ...string) (string, error) {
	t.Helper()
	cmd := newRootCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetIn(strings.NewReader(stdin))
	cmd.SetArgs(args)
	err := cmd.Execute()
	return out.String(), err
}

func isolate(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, "config"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(dir, "state"))
	t.Setenv("SCREENDIR", filepath.Join(dir, "screens"))
	t.Setenv("TMUX_TMPDIR", filepath.Join(dir, "screens"))
	t.Setenv("TMUX", "")
	// No herdr-core of the user.
	t.Setenv("XDG_RUNTIME_DIR", filepath.Join(dir, "run"))
	for _, v := range []string{"HC_TERMINAL_ID", "HC_TERMINAL_SOCKET", "HC_SOCKET", "HC_SESSION"} {
		t.Setenv(v, "")
	}
	return dir
}

func TestGuestsAndShares(t *testing.T) {
	dir := isolate(t)
	keyFile := filepath.Join(dir, "anna.pub")
	anna := pubKey(t, "anna@laptop")
	os.WriteFile(keyFile, []byte("# anna's laptop\n"+anna+"\n"), 0o644)

	if out, err := run(t, "", "guest", "add", "anna", keyFile); err != nil || !strings.Contains(out, "Added 1 key to guest anna") {
		t.Fatalf("add: %v %q", err, out)
	}
	if out, err := run(t, "", "guest", "add", "anna", keyFile); err != nil || !strings.Contains(out, "Added 0 keys") {
		t.Errorf("adding the same key again: %v %q", err, out)
	}
	if _, err := run(t, anna+"\n", "guest", "add", "tom", "-"); err == nil || !strings.Contains(err.Error(), "already belongs to anna") {
		t.Errorf("a key of anna for tom: %v", err)
	}
	if _, err := run(t, pubKey(t, "tom")+"\n", "guest", "add", "tom", "-"); err != nil {
		t.Fatal(err)
	}
	if _, err := run(t, "", "guest", "add", "Bad Name", keyFile); err == nil {
		t.Error("bad name accepted")
	}
	if _, err := run(t, "not a key\n", "guest", "add", "eve", "-"); err == nil {
		t.Error("garbage accepted as a key")
	}

	if out, err := run(t, "", "share", "api-*", "--with", "anna, tom", "--allow", "send"); err != nil || !strings.Contains(out, "Shared api-* with anna, tom to send") {
		t.Fatalf("share: %v %q", err, out)
	}
	if _, err := run(t, "", "share", "api-*", "--with", "anna", "--allow", "attach"); err != nil {
		t.Fatal(err)
	}
	if _, err := run(t, "", "share", "web", "--with", "ghost"); err == nil || !strings.Contains(err.Error(), "no guest") {
		t.Errorf("share with an unknown guest: %v", err)
	}
	if _, err := run(t, "", "share", "web", "--with", "anna", "--allow", "root"); err == nil {
		t.Error("unknown access accepted")
	}

	path, _ := guests.Path()
	f, err := guests.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if f.Access("anna", "1.api-x", "") != guests.Attach || f.Access("tom", "1.api-x", "") != guests.Send || len(f.Shares) != 2 {
		t.Errorf("shares %+v", f.Shares)
	}

	out, err := run(t, "", "guest")
	if err != nil || !strings.Contains(out, "not running") || !strings.Contains(out, "api-* attach") || !strings.Contains(out, "Address: :2222") {
		t.Errorf("list: %v\n%s", err, out)
	}

	if out, err := run(t, "", "unshare", "api-*", "--from", "tom"); err != nil || !strings.Contains(out, "Took back 1 share") {
		t.Errorf("unshare: %v %q", err, out)
	}
	if _, err := run(t, "", "unshare", "api-*", "--from", "tom"); err == nil {
		t.Error("taking back a share that does not exist succeeded")
	}
	if out, err := run(t, "", "guest", "remove", "anna"); err != nil || !strings.Contains(out, "Removed guest anna") {
		t.Errorf("remove: %v %q", err, out)
	}
	f, _ = guests.Load(path)
	if len(f.Guests) != 1 || len(f.Shares) != 0 {
		t.Errorf("after removing anna: %+v", f)
	}
	if _, err := run(t, "", "guest", "remove", "anna"); err == nil {
		t.Error("removing a missing guest succeeded")
	}
}

func TestGuestsAddFromGitHub(t *testing.T) {
	isolate(t)
	key := pubKey(t, "")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/tom-codes.keys" {
			http.NotFound(w, r)
			return
		}
		fmt.Fprintln(w, key)
	}))
	defer srv.Close()
	orig := githubKeysURL
	githubKeysURL = srv.URL + "/%s.keys"
	t.Cleanup(func() { githubKeysURL = orig })
	if out, err := run(t, "", "guest", "add", "tom", "--github", "tom-codes"); err != nil || !strings.Contains(out, "Added 1 key") {
		t.Fatalf("add --github: %v %q", err, out)
	}
	if _, err := run(t, "", "guest", "add", "x", "--github", "nobody"); err == nil {
		t.Error("missing GitHub user succeeded")
	}
	if _, err := run(t, "", "guest", "add", "x", "--github", "../etc"); err == nil {
		t.Error("bad GitHub user name accepted")
	}
}

func TestGuestsLog(t *testing.T) {
	isolate(t)
	if out, err := run(t, "", "guest", "log"); err != nil || !strings.Contains(out, "Nothing recorded") {
		t.Errorf("empty log: %v %q", err, out)
	}
	dir := filepath.Join(os.Getenv("XDG_STATE_HOME"), "switchboard")
	os.MkdirAll(dir, 0o700)
	guests.OpenLog(dir).Add(guests.Entry{Event: guests.EventSend, Guest: "anna", Session: "api", Detail: "line one\nline two"})
	out, err := run(t, "", "guest", "log")
	if err != nil || !strings.Contains(out, "anna  send  api  line one line two") {
		t.Errorf("log: %v %q", err, out)
	}
}

func TestServeNeedsAMode(t *testing.T) {
	isolate(t)
	if _, err := run(t, "", "serve"); err == nil || !strings.Contains(err.Error(), "--stdio or --ssh") {
		t.Errorf("serve: %v", err)
	}
	if _, err := run(t, "", "serve", "--stdio", "--ssh"); err == nil {
		t.Error("serve with both modes succeeded")
	}
}

// Guest text and client versions are printed to the owner's terminal: no control character may
// get through, C1 ones included, which some terminals take as the start of a sequence.
func TestOneLineRemovesAllControls(t *testing.T) {
	in := "a\x1b[31mb\nc\td\x7fe\u009b31mf\u0085g\u200bh"
	got := oneLine(in)
	for _, r := range got {
		if r < 0x20 || r == 0x7f || (r >= 0x80 && r < 0xa0) {
			t.Errorf("oneLine(%q) = %q keeps control %U", in, got, r)
		}
	}
	if !strings.Contains(got, "a [31mb c d e 31mf g") {
		t.Errorf("oneLine(%q) = %q", in, got)
	}
}
