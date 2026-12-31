// Package proxied runs an agent whose requests go to a headroom proxy on another machine. Such a
// proxy asks for a token in a header of its own, which neither the MCP server of headroom nor
// every agent can send. So the agent talks to a relay on the loopback interface that runs only
// as long as the agent does and adds the token to each request. The token itself never shows up
// in a command line, in the environment of the agent or in the files of switchboard.
package proxied

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/jagottsicher/switchboard/internal/conffile"
)

// TokenHeader is the header that carries the token. headroom takes it off a request before it
// passes the request on.
const TokenHeader = "X-Headroom-Proxy-Token"

// TokenPath returns the path of the file with the token: $XDG_CONFIG_HOME/headroom/proxy-token,
// by default ~/.config/headroom/proxy-token.
func TokenPath() (string, error) {
	dir, err := conffile.Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(dir), "headroom", "proxy-token"), nil
}

// expand returns the path of the token file, with the home directory for a leading "~/".
func expand(path string) (string, error) {
	if path == "" {
		return TokenPath()
	}
	if rest, ok := strings.CutPrefix(path, "~/"); ok {
		home, err := os.UserHomeDir()
		return filepath.Join(home, rest), err
	}
	return path, nil
}

// ReadToken reads the token of headroom. It refuses a file that other users can read.
func ReadToken() (string, error) { return readToken("") }

// ReadToken returns the token of p.
func (p Proxy) ReadToken() (string, error) { return readToken(p.TokenFile) }

// readToken is ReadToken for the file path, or the one of headroom if path is empty.
func readToken(path string) (string, error) {
	path, err := expand(path)
	if err != nil {
		return "", err
	}
	f, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return "", fmt.Errorf("a proxy on another machine needs its token: put it into %s on this machine, with mode 0600", path)
	}
	if err != nil {
		return "", err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return "", err
	}
	switch {
	case !info.Mode().IsRegular():
		return "", fmt.Errorf("%s is not a regular file", path)
	case !conffile.OwnedByUser(info):
		return "", fmt.Errorf("%s belongs to another user", path)
	case info.Mode().Perm()&0o077 != 0:
		return "", fmt.Errorf("other users can read %s: run chmod 600 on it", path)
	case info.Size() > 4096:
		return "", fmt.Errorf("%s is too long for a token", path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	token := strings.TrimSpace(string(data))
	if token == "" || strings.ContainsFunc(token, func(r rune) bool { return r <= ' ' || r > '~' }) {
		// Without the content: it may be a token that was only pasted wrong.
		return "", fmt.Errorf("%s must hold the token alone, on one line", path)
	}
	return token, nil
}
