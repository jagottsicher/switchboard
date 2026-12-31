package proxied

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/jagottsicher/switchboard/internal/config"
)

// mcpURLEnv tells the MCP server of headroom, which the agent starts, where the proxy is.
const mcpURLEnv = "HEADROOM_PROXY_URL"

// Proxy is a proxy as the configuration describes it.
type Proxy struct {
	URL string // the base URL as the agent would use it
	// Header is the header for the token, and TokenFile holds it. Empty ones are those of headroom.
	Header, TokenFile string
	// Token tells that the proxy asks for a token. Without one, the agent talks to it directly.
	Token bool
}

// NoToken is the option of `switchboard proxied` for an address that is not the configured proxy, and so
// must not get its token.
const NoToken = "--no-token"

// New returns the proxy at url as s describes it.
func New(s config.Start, url string) Proxy {
	return Proxy{URL: url, Header: s.ProxyTokenHeader, TokenFile: s.ProxyTokenFile, Token: s.NeedsToken(url)}
}

func (p Proxy) header() string {
	if p.Header == "" {
		return TokenHeader
	}
	return p.Header
}

// token reads the token and makes sure that the proxy may have it.
func (p Proxy) token(target *url.URL) (string, error) {
	token, err := readToken(p.TokenFile)
	if err != nil {
		return "", err
	}
	if p.Header == "" {
		// The API of an agent may be below the address of headroom.
		root, _ := headroomRoot(target)
		return token, Check(context.Background(), root, token)
	}
	// Whatever this is, the user named its header and its address. It only has to answer.
	client := &http.Client{Transport: transport(), Timeout: checkTimeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	defer client.CloseIdleConnections()
	resp, err := client.Get(target.String())
	if err != nil {
		return "", fmt.Errorf("the proxy does not answer: %w", err)
	}
	resp.Body.Close()
	return token, nil
}

// headroomRoot splits the address of an API of headroom into that of headroom and the path below it.
func headroomRoot(u *url.URL) (root *url.URL, below string) {
	r := *u
	r.Path = strings.TrimRight(r.Path, "/")
	if p, ok := strings.CutSuffix(r.Path, "/v1"); ok {
		r.Path, below = p, "/v1"
	}
	return &r, below
}

// Ready reports whether an agent could start with p.
func (p Proxy) Ready() error {
	if !p.Token {
		return nil
	}
	target, err := url.Parse(p.URL)
	if err != nil {
		return err
	}
	_, err = p.token(target)
	return err
}

// checkTimeout bounds each request of Check.
const checkTimeout = 10 * time.Second

// transport returns the transport for requests to the proxy. Responses pass as they are, so it
// must not ask for compression on its own.
func transport() *http.Transport {
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.DisableCompression = true
	return t
}

// Check asks the proxy at target whether it is a headroom proxy, without the token, and only then
// whether it accepts the token. So a mistyped address does not get the token of the proxy.
func Check(ctx context.Context, target *url.URL, token string) error {
	client := &http.Client{Transport: transport(), Timeout: checkTimeout,
		// A redirect could lead the token elsewhere.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	defer client.CloseIdleConnections()
	get := func(path, token string) (*http.Response, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, target.JoinPath(path).String(), nil)
		if err != nil {
			return nil, err
		}
		if token != "" {
			req.Header.Set(TokenHeader, token)
		}
		return client.Do(req)
	}
	resp, err := get("livez", "")
	if err != nil {
		return fmt.Errorf("the proxy does not answer: %w", err)
	}
	var live struct {
		Service string `json:"service"`
	}
	err = json.NewDecoder(io.LimitReader(resp.Body, 1<<16)).Decode(&live)
	resp.Body.Close()
	if err != nil || live.Service != "headroom-proxy" {
		return fmt.Errorf("%s is not a headroom proxy, so it does not get the token (GET /livez: %s)",
			target.Redacted(), resp.Status)
	}
	// Cheap, and behind the token; a proxy that answers 404 here has accepted it.
	resp, err = get("v1/retrieve/stats", token)
	if err != nil {
		return fmt.Errorf("the proxy does not answer: %w", err)
	}
	resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return fmt.Errorf("the proxy at %s does not accept the token (%s)", target.Redacted(), resp.Status)
	}
	return nil
}

// handler passes requests below prefix on to target with the token in header.
func handler(target *url.URL, header, token, prefix string) http.Handler {
	quiet := log.New(io.Discard, "", 0) // the terminal belongs to the agent
	return http.StripPrefix(prefix, &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(target)
			r.Out.Header.Set(header, token)
		},
		ModifyResponse: func(r *http.Response) error {
			// Codex asks for a WebSocket first. Of all refusals, only this one lets it go on without at once.
			if r.Request.Header.Get("Upgrade") != "" && r.StatusCode >= 400 && r.StatusCode != http.StatusUnauthorized &&
				r.StatusCode != http.StatusForbidden && r.StatusCode != http.StatusTooManyRequests && r.StatusCode < 500 ||
				r.Request.Header.Get("Upgrade") != "" && r.StatusCode == http.StatusNotImplemented {
				r.StatusCode, r.Status = http.StatusUpgradeRequired, "426 Upgrade Required"
			}
			return nil
		},
		Transport:     transport(),
		FlushInterval: -1, // answers stream
		ErrorLog:      quiet,
		ErrorHandler: func(w http.ResponseWriter, _ *http.Request, err error) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadGateway)
			json.NewEncoder(w).Encode(map[string]any{"type": "error", "error": map[string]string{
				"type": "api_error", "message": "switchboard: the proxy does not answer: " + err.Error()}})
		},
	})
}

// Run runs command with its requests sent through p, and returns its exit status. The agent finds the
// address in the environment variable env, or Codex in the profile codex, if that has a name. If the
// proxy asks for a token, a relay that adds it runs as long as the command.
func Run(p Proxy, env string, codex CodexProfile, command []string) (int, error) {
	if err := config.ValidateProxy(p.URL); err != nil {
		return 1, err
	}
	base := p.URL
	environ := without(os.Environ(), config.ProxiedEnv)
	if p.Token {
		root, below, stop, err := p.relay()
		if err != nil {
			return 1, err
		}
		defer stop()
		base = root + below
		environ = append(without(environ, mcpURLEnv), mcpURLEnv+"="+root)
	}
	if codex.Name != "" {
		remove, err := codex.write(base)
		if err != nil {
			return 1, err
		}
		defer remove()
	} else {
		environ = append(without(environ, env), env+"="+base)
	}
	return run(command, environ)
}

// relay starts the relay to p and returns its address, the path below it for the agent, and what stops
// it. headroom is relayed as a whole: its MCP server needs what lies next to the API of the agent.
func (p Proxy) relay() (root, below string, stop func(), err error) {
	target, err := url.Parse(p.URL)
	if err != nil {
		return "", "", nil, err
	}
	token, err := p.token(target)
	if err != nil {
		return "", "", nil, err
	}
	if p.Header == "" {
		target, below = headroomRoot(target)
	}
	// Other users of this machine can reach the port too; without the secret they get nothing.
	secret := make([]byte, 16)
	if _, err := rand.Read(secret); err != nil {
		return "", "", nil, err
	}
	prefix := "/" + hex.EncodeToString(secret)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", "", nil, err
	}
	srv := &http.Server{Handler: handler(target, p.header(), token, prefix), ReadHeaderTimeout: 30 * time.Second,
		ErrorLog: log.New(io.Discard, "", 0)}
	go srv.Serve(ln)
	return "http://" + ln.Addr().String() + prefix, below, func() { srv.Close() }, nil
}

// run runs command with the environment environ in this terminal and returns its exit status.
func run(command, environ []string) (int, error) {
	cmd := exec.Command(command[0], command[1:]...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	cmd.Env = environ

	// Keys such as Ctrl-C reach the command itself, which shares the terminal. The relay must
	// outlive them, and passes on what is sent to it alone. Caught signals, unlike ignored ones,
	// are back to their default in the command.
	sigs := make(chan os.Signal, 8)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGQUIT, syscall.SIGTERM, syscall.SIGHUP)
	defer signal.Stop(sigs)
	if err := cmd.Start(); err != nil {
		return 127, err
	}
	go func() {
		for s := range sigs {
			if s == syscall.SIGTERM || s == syscall.SIGHUP {
				cmd.Process.Signal(s)
			}
		}
	}()
	err := cmd.Wait()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		if ws, ok := exit.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
			return 128 + int(ws.Signal()), nil
		}
		return exit.ExitCode(), nil
	}
	if err != nil {
		return 1, err
	}
	return 0, nil
}

// without returns env without the variables names.
func without(env []string, names ...string) []string {
	var out []string
next:
	for _, e := range env {
		for _, n := range names {
			if strings.HasPrefix(e, n+"=") {
				continue next
			}
		}
		out = append(out, e)
	}
	return out
}
