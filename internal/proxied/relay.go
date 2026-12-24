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

// handler passes requests below prefix on to target with the token.
func handler(target *url.URL, token, prefix string) http.Handler {
	quiet := log.New(io.Discard, "", 0) // the terminal belongs to the agent
	return http.StripPrefix(prefix, &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(target)
			r.Out.Header.Set(TokenHeader, token)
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

// Run checks the proxy at rawURL, starts the relay to it and runs command with its base URL set to
// the relay. It returns the exit status of command.
func Run(rawURL string, command []string) (int, error) {
	if err := config.ValidateProxy(rawURL); err != nil {
		return 1, err
	}
	target, err := url.Parse(rawURL)
	if err != nil {
		return 1, err
	}
	token, err := ReadToken()
	if err != nil {
		return 1, err
	}
	if err := Check(context.Background(), target, token); err != nil {
		return 1, err
	}
	// Other users of this machine can reach the port too; without the secret they get nothing.
	secret := make([]byte, 16)
	if _, err := rand.Read(secret); err != nil {
		return 1, err
	}
	prefix := "/" + hex.EncodeToString(secret)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 1, err
	}
	srv := &http.Server{Handler: handler(target, token, prefix), ReadHeaderTimeout: 30 * time.Second,
		ErrorLog: log.New(io.Discard, "", 0)}
	defer srv.Close()
	go srv.Serve(ln)

	base := "http://" + ln.Addr().String() + prefix
	cmd := exec.Command(command[0], command[1:]...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	cmd.Env = append(without(os.Environ(), config.BaseURLEnv, mcpURLEnv, config.ProxiedEnv),
		config.BaseURLEnv+"="+base, mcpURLEnv+"="+base)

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
	err = cmd.Wait()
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
