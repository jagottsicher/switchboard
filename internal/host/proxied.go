package host

import (
	"github.com/jagottsicher/switchboard/internal/config"
	"github.com/jagottsicher/switchboard/internal/proxied"
)

// ProxiedURL returns the base URL in a command line of an agent if that is the address of a proxy
// that asks for a token: one marked with config.ProxiedEnv, on another machine. Otherwise it
// returns "". rest is the command line without the two variables.
func ProxiedURL(line string) (url, rest string) {
	if v, _, ok := config.CutLineEnv(line, config.ProxiedEnv); !ok || v != "1" {
		return "", line
	}
	url, rest, _ = config.CutLineEnv(line, config.BaseURLEnv)
	if url == "" || config.Loopback(url) {
		return "", line
	}
	_, rest, _ = config.CutLineEnv(rest, config.ProxiedEnv)
	return url, rest
}

// ProxiedCommand returns the command that runs run with its requests relayed to the proxy at url,
// see package proxied. It fails if the token of the proxy is missing on this machine, before a
// session is started for nothing.
func ProxiedCommand(url string, run []string) ([]string, error) {
	if err := config.ValidateProxy(url); err != nil {
		return nil, err
	}
	if _, err := proxied.ReadToken(); err != nil {
		return nil, err
	}
	exe, err := executable()
	if err != nil {
		return nil, err
	}
	return append([]string{exe, "proxied", "--url", url, "--"}, run...), nil
}
