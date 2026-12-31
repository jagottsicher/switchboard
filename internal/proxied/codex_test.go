package proxied

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/jagottsicher/switchboard/internal/config"
)

const profileName = "switchboard-0123456789ab"

func TestCodexProfile(t *testing.T) {
	home := t.TempDir()
	os.WriteFile(filepath.Join(home, "work.config.toml"), []byte("model = \"m\"\n  openai_base_url = \"http://old\"\n[tui]\nx = 1\n"), 0o600)
	p := CodexProfile{Name: profileName, Home: home, From: "work"}
	remove, err := p.write("http://127.0.0.1:1/secret")
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(home, profileName+".config.toml")
	data, _ := os.ReadFile(file)
	_, body, _ := strings.Cut(string(data), "\n")
	if want := "openai_base_url = \"http://127.0.0.1:1/secret\"\nmodel = \"m\"\n[tui]\nx = 1\n"; body != want {
		t.Errorf("profile:\n%s", data)
	}
	if info, _ := os.Stat(file); info.Mode().Perm() != 0o600 {
		t.Errorf("others can read the secret of the relay: %v", info.Mode())
	}
	if _, err := p.write("http://x"); err == nil {
		t.Error("overwrote a file")
	}
	// One of a process that is gone goes with the next start; those that run or are of the user stay.
	stale := filepath.Join(home, "switchboard-aaaaaaaaaaaa.config.toml")
	os.WriteFile(stale, []byte("# Written by switchboard for the process 999999999, and\n"), 0o600)
	mine := filepath.Join(home, "switchboard-mine.config.toml")
	os.WriteFile(mine, []byte("# Written by switchboard for the process 999999999, and\n"), 0o600)
	p.removeStale()
	for f, want := range map[string]bool{file: true, stale: false, mine: true, filepath.Join(home, "work.config.toml"): true} {
		if _, err := os.Stat(f); (err == nil) != want {
			t.Errorf("%s is there: %v", filepath.Base(f), err == nil)
		}
	}
	if remove(); exists(file) {
		t.Error("left behind")
	}
	// Nothing was changed in the session, so the profile of the user is as it was.
	work := filepath.Join(home, "work.config.toml")
	if data, _ := os.ReadFile(work); !strings.Contains(string(data), "http://old") {
		t.Errorf("the profile of the user was changed:\n%s", data)
	}
	for name, bad := range map[string]CodexProfile{"name": {Name: "../x", Home: home}, "from": {Name: profileName, Home: home, From: "../work"},
		"no such profile": {Name: profileName, Home: home, From: "nope"}, "no home": {Name: profileName, Home: filepath.Join(home, "nope")}} {
		if _, err := bad.write("http://x"); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if n, err := NewCodexProfile(); err != nil || !codexProfile.MatchString(n) {
		t.Errorf("name %q, %v", n, err)
	}
}

func exists(f string) bool { _, err := os.Stat(f); return err == nil }

// TestRunCodex: without a token the agent talks to the proxy itself, with one to the relay, and what it
// needs is there while it runs and gone afterwards.
func TestRunCodex(t *testing.T) {
	home := t.TempDir()
	out := filepath.Join(t.TempDir(), "out")
	t.Setenv("OUT", out)
	t.Setenv("HEADROOM_PROXY_URL", "")
	file := filepath.Join(home, profileName+".config.toml")
	script := []string{"/bin/sh", "-c", `{ cat "$0"; echo "mcp=$HEADROOM_PROXY_URL"; } > "$OUT"; exit 3`, file}
	seen := func(p Proxy) string {
		t.Helper()
		if code, err := Run(p, "OPENAI_BASE_URL", CodexProfile{Name: profileName, Home: home}, script); code != 3 || err != nil {
			t.Fatalf("%d %v", code, err)
		}
		if exists(file) {
			t.Error("the profile is left behind")
		}
		b, _ := os.ReadFile(out)
		return string(b)
	}
	if got := seen(Proxy{URL: "http://127.0.0.1:8787/v1"}); !strings.Contains(got, "openai_base_url = \"http://127.0.0.1:8787/v1\"") ||
		!strings.HasSuffix(got, "mcp=\n") {
		t.Errorf("without a token:\n%s", got)
	}
	writeToken(t, testToken, 0o600)
	u := fakeProxy(t, "headroom-proxy", nil)
	got := seen(Proxy{URL: u.String() + "/v1", Token: true})
	// The MCP server of headroom finds its services next to the API.
	api := regexp.MustCompile(`openai_base_url = "(http://127\.0\.0\.1:\d+/[0-9a-f]{32})/v1"`).FindStringSubmatch(got)
	if api == nil || !strings.HasSuffix(got, "mcp="+api[1]+"\n") {
		t.Errorf("addresses:\n%s", got)
	}
	if !strings.Contains(got, "openai_base_url = \"http://127.0.0.1:") || strings.Contains(got, u.Host) || strings.Contains(got, testToken) {
		t.Errorf("with a token:\n%s", got)
	}
}

// Any proxy can ask for its token in a header of its own.
func TestTokenOfAnotherProxy(t *testing.T) {
	var got []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = append(got, r.URL.Path+" "+r.Header.Get("x-litellm-api-key")+" "+r.Header.Get(TokenHeader)+" "+r.Header.Get("Authorization"))
	}))
	defer srv.Close()
	file := filepath.Join(t.TempDir(), "key")
	os.WriteFile(file, []byte("sk-gateway\n"), 0o600)
	p := New(config.Start{ProxyTokenHeader: "x-litellm-api-key", ProxyTokenFile: file}, srv.URL+"/v1")
	if !p.Token {
		t.Fatal("on this machine, but with a header: no token")
	}
	root, below, stop, err := p.relay()
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	req, _ := http.NewRequest("POST", root+below+"/responses", nil)
	req.Header.Set("Authorization", "Bearer login")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if want := []string{"/v1   ", "/v1/responses sk-gateway  Bearer login"}; fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("the proxy got %q, want %q", got, want)
	}
	if err := New(config.Start{ProxyTokenHeader: "x", ProxyTokenFile: file + "nope"}, srv.URL).Ready(); err == nil {
		t.Error("ready without the token file")
	}
	srv.Close()
	if err := p.Ready(); err == nil {
		t.Error("ready without an answer")
	}
}

// The relay passes a WebSocket through, and tells Codex at once if the proxy has none.
func TestRelayWebSocket(t *testing.T) {
	for _, c := range []struct{ status, want int }{{101, 101}, {404, 426}, {405, 426}, {400, 426}, {501, 426}, {401, 401}, {403, 403}, {429, 429}, {500, 500}} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if c.status != 101 || r.Header.Get("Upgrade") != "websocket" || r.Header.Get("X-T") != "tok" {
				w.WriteHeader(c.status)
				return
			}
			conn, buf, _ := http.NewResponseController(w).Hijack()
			defer conn.Close()
			buf.WriteString("HTTP/1.1 101 Switching Protocols\r\nConnection: Upgrade\r\nUpgrade: websocket\r\n\r\n")
			buf.Flush()
			l, _ := buf.ReadString('\n')
			buf.WriteString("echo " + l)
			buf.Flush()
		}))
		u, _ := url.Parse(srv.URL)
		relay := httptest.NewServer(handler(u, "X-T", "tok", "/s"))
		conn, err := net.Dial("tcp", relay.Listener.Addr().String())
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprint(conn, "GET /s/responses HTTP/1.1\r\nHost: x\r\nConnection: Upgrade\r\nUpgrade: websocket\r\n\r\n")
		r := bufio.NewReader(conn)
		resp, err := http.ReadResponse(r, nil)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != c.want {
			t.Errorf("proxy says %d: relay says %d, want %d", c.status, resp.StatusCode, c.want)
		}
		if c.status == 101 {
			io.WriteString(conn, "ping\n")
			if l, _ := r.ReadString('\n'); l != "echo ping\n" {
				t.Errorf("over the socket: %q", l)
			}
		}
		conn.Close()
		relay.Close()
		srv.Close()
	}
}

// What Codex writes into its profile, such as the model the user chose, is there the next time.
func TestCodexProfileKeepsChanges(t *testing.T) {
	home := t.TempDir()
	read := func(name string) string {
		b, _ := os.ReadFile(filepath.Join(home, name+".config.toml"))
		return string(b)
	}
	session := func(name, from string, change func(string) string) {
		t.Helper()
		end, err := CodexProfile{Name: name, Home: home, From: from}.write("http://127.0.0.1:1/secret")
		if err != nil {
			t.Fatal(err)
		}
		if change != nil {
			if err := os.WriteFile(filepath.Join(home, name+".config.toml"), []byte(change(read(name))), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		end()
	}
	const a, b = "switchboard-aaaaaaaaaaaa", "switchboard-bbbbbbbbbbbb"
	session(a, "", nil)
	if exists(filepath.Join(home, DefaultCodexProfile+".config.toml")) {
		t.Error("a profile without any setting")
	}
	session(a, "", func(s string) string { return s + "model = \"m\"\n[tui]\nseen = true\n" })
	if got := read(DefaultCodexProfile); got != "model = \"m\"\n[tui]\nseen = true\n" {
		t.Errorf("kept: %q", got)
	}
	// It is there for the next session; one that changes nothing does not undo what another did.
	end, err := CodexProfile{Name: a, Home: home}.write("http://x")
	if err != nil || !strings.Contains(read(a), "seen = true") {
		t.Errorf("%v: next session:\n%s", err, read(a))
	}
	session(b, "", func(s string) string { return strings.Replace(s, "\"m\"", "\"n\"", 1) })
	end()
	if got := read(DefaultCodexProfile); !strings.Contains(got, "model = \"n\"") || strings.Contains(got, "openai_base_url") {
		t.Errorf("after two sessions: %q", got)
	}
	// Into the profile of the user, with the address that was in it.
	os.WriteFile(filepath.Join(home, "work.config.toml"), []byte("openai_base_url = \"http://old\"\nmodel = \"m\"\n"), 0o600)
	session(a, "work", func(s string) string { return strings.Replace(s, "\"m\"", "\"n\"", 1) })
	if got := read("work"); got != "openai_base_url = \"http://old\"\nmodel = \"n\"\n" {
		t.Errorf("profile of the user: %q", got)
	}
	// Codex may drop the comment, or the file may be gone.
	session(a, "", func(string) string { return "openai_base_url = \"http://127.0.0.1:1/secret\"\nmodel = \"o\"\n" })
	if got := read(DefaultCodexProfile); got != "model = \"o\"\n" {
		t.Errorf("without the comment: %q", got)
	}
	end, _ = CodexProfile{Name: a, Home: home}.write("http://x")
	os.Remove(filepath.Join(home, a+".config.toml"))
	end()
	if got := read(DefaultCodexProfile); got != "model = \"o\"\n" {
		t.Errorf("after the file was gone: %q", got)
	}
}
