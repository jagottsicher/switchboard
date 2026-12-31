package proxied

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jagottsicher/switchboard/internal/config"
)

const testToken = "test-token-0123456789"

// writeToken sets up a token file and returns its path.
func writeToken(t *testing.T, content string, mode os.FileMode) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	path := filepath.Join(dir, "headroom", "proxy-token")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, mode); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestReadToken(t *testing.T) {
	writeToken(t, testToken+"\n", 0o600)
	if got, err := ReadToken(); err != nil || got != testToken {
		t.Errorf("ReadToken() = %q, %v", got, err)
	}
	for name, c := range map[string]struct {
		content string
		mode    os.FileMode
		want    string
	}{
		"readable by others": {testToken, 0o644, "chmod 600"},
		"empty":              {"\n", 0o600, "token alone"},
		"two lines":          {testToken + "\nmore", 0o600, "token alone"},
	} {
		writeToken(t, c.content, c.mode)
		_, err := ReadToken()
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v", name, err)
		}
		if err != nil && strings.Contains(err.Error(), testToken) {
			t.Errorf("%s: the error shows the token: %v", name, err)
		}
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if _, err := ReadToken(); err == nil || !strings.Contains(err.Error(), "needs its token") {
		t.Errorf("missing file: %v", err)
	}
}

// fakeProxy behaves like headroom on another machine: /livez is open, the rest wants the token.
func fakeProxy(t *testing.T, service string, seen *[]http.Header) *url.URL {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if seen != nil {
			*seen = append(*seen, r.Header.Clone())
		}
		if r.URL.Path == "/livez" {
			io.WriteString(w, `{"service":"`+service+`"}`)
			return
		}
		if r.Header.Get(TokenHeader) != testToken {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.URL.Path == "/stream" {
			io.WriteString(w, "first\n")
			w.(http.Flusher).Flush()
			<-r.Context().Done()
			return
		}
		b, _ := io.ReadAll(r.Body)
		io.WriteString(w, r.Method+" "+r.URL.RequestURI()+" "+r.Header.Get("Authorization")+" "+string(b))
	}))
	t.Cleanup(srv.Close)
	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func TestCheck(t *testing.T) {
	ctx := context.Background()
	if err := Check(ctx, fakeProxy(t, "headroom-proxy", nil), testToken); err != nil {
		t.Error(err)
	}
	if err := Check(ctx, fakeProxy(t, "headroom-proxy", nil), "wrong"); err == nil || !strings.Contains(err.Error(), "does not accept") {
		t.Errorf("wrong token: %v", err)
	}
	// Anything else never sees the token.
	var seen []http.Header
	if err := Check(ctx, fakeProxy(t, "other", &seen), testToken); err == nil || !strings.Contains(err.Error(), "not a headroom proxy") {
		t.Errorf("other service: %v", err)
	}
	if len(seen) != 1 || seen[0].Get(TokenHeader) != "" {
		t.Errorf("the token went to another service: %v", seen)
	}
}

func TestHandler(t *testing.T) {
	relay := httptest.NewServer(handler(fakeProxy(t, "headroom-proxy", nil), TokenHeader, testToken, "/secret"))
	defer relay.Close()
	req, _ := http.NewRequest("POST", relay.URL+"/secret/v1/messages?beta=true", strings.NewReader("body"))
	req.Header.Set("Authorization", "Bearer login")
	req.Header.Set(TokenHeader, "from the client")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if want := "POST /v1/messages?beta=true Bearer login body"; string(b) != want {
		t.Errorf("proxy got %q, want %q", b, want)
	}
	// Without the secret, the relay is of no use to other users of the machine.
	for _, p := range []string{"/v1/messages", "/", "/secre/v1/messages"} {
		resp, err := http.Get(relay.URL + p)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusNotFound {
			t.Errorf("%s: %s", p, resp.Status)
		}
	}
	// An answer arrives while the proxy still writes it.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, _ = http.NewRequestWithContext(ctx, "GET", relay.URL+"/secret/stream", nil)
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	buf := make([]byte, 6)
	if _, err := io.ReadFull(resp.Body, buf); err != nil || string(buf) != "first\n" {
		t.Errorf("stream: %q, %v", buf, err)
	}
}

func TestRun(t *testing.T) {
	writeToken(t, testToken, 0o600)
	u := fakeProxy(t, "headroom-proxy", nil)
	out := filepath.Join(t.TempDir(), "env")
	t.Setenv("OUT", out)
	t.Setenv("SWITCHBOARD_PROXIED", "1")
	code, err := Run(New(config.Start{ProxyTokenHeader: TokenHeader}, u.String()), config.BaseURLEnv, CodexProfile{}, []string{"/bin/sh", "-c", `env > "$OUT"; exit 7`})
	if err != nil || code != 7 {
		t.Fatalf("Run() = %d, %v", code, err)
	}
	b, _ := os.ReadFile(out)
	env := string(b)
	if !strings.Contains(env, "ANTHROPIC_BASE_URL=http://127.0.0.1:") || !strings.Contains(env, "HEADROOM_PROXY_URL=http://127.0.0.1:") {
		t.Error("the agent does not get the address of the relay")
	}
	if strings.Contains(env, testToken) || strings.Contains(env, "SWITCHBOARD_PROXIED") {
		t.Error("the token or the marker is in the environment of the agent")
	}
	if code, _ := Run(New(config.Start{ProxyTokenHeader: TokenHeader}, u.String()), config.BaseURLEnv, CodexProfile{}, []string{"/bin/sh", "-c", "kill -TERM $$"}); code != 143 {
		t.Errorf("killed by SIGTERM: %d", code)
	}
}
