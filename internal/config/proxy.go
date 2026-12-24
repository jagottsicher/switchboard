package config

import (
	"fmt"
	"net"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

// DefaultProxy is the base URL of proxied agents unless configured otherwise.
const DefaultProxy = "http://127.0.0.1:8787"

// BaseURLEnv is the environment variable that tells Claude Code where to send its requests.
const BaseURLEnv = "ANTHROPIC_BASE_URL"

// ProxyURL returns the base URL of proxied agents.
func (s Start) ProxyURL() string {
	if s.Proxy == "" {
		return DefaultProxy
	}
	return s.Proxy
}

// ValidateProxy reports whether s can be the base URL of proxied agents.
func ValidateProxy(s string) error {
	u, err := url.Parse(s)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" ||
		strings.ContainsFunc(s, func(r rune) bool { return r <= ' ' || r > '~' || strings.ContainsRune("'\"\\", r) }) {
		return fmt.Errorf("the proxy must be an http or https URL such as %s", DefaultProxy)
	}
	return nil
}

// WithProxy returns p with proxy as its base URL if p is proxied, and p itself otherwise.
func (p Profile) WithProxy(proxy string) Profile {
	if !p.Proxied {
		return p
	}
	env := map[string]string{BaseURLEnv: proxy}
	for k, v := range p.Env {
		env[k] = v
	}
	p.Env = env
	return p
}

// ProxiedEnv marks, with the value 1, a command line whose base URL is the configured proxy, as
// opposed to a service with credentials of its own. On another machine, the proxy asks for a token,
// which must not go to any other address.
const ProxiedEnv = "SWITCHBOARD_PROXIED"

// lineAssignment matches the assignment of name among the environment variables in front of a
// command line. The value is a shell word: quoted as a whole, or without quotes.
func lineAssignment(name string) *regexp.Regexp {
	return regexp.MustCompile(
		`^((?:env\s+)?(?:[A-Za-z_][A-Za-z0-9_]*=(?:'[^']*'|"[^"]*"|[^\s'"\\]|\\.)*\s+)*?` + name + `=)('[^']*'|"[^"]*"|\S*)`)
}

var baseURLAssignment = lineAssignment(BaseURLEnv)

// CutLineEnv returns the value that a command line gives the environment variable name in front
// of its command, and the line without it. ok is false if it does not set the variable there.
func CutLineEnv(line, name string) (value, rest string, ok bool) {
	line = strings.TrimSpace(line)
	m := lineAssignment(name).FindStringSubmatchIndex(line)
	if m == nil {
		return "", line, false
	}
	value = strings.Trim(line[m[4]:m[5]], `'"`)
	return value, line[:m[3]-len(name)-1] + strings.TrimLeft(line[m[5]:], " \t"), true
}

// LineBaseURL returns the base URL that a command line sets in front of its command, or "".
func LineBaseURL(line string) string {
	value, _, _ := CutLineEnv(line, BaseURLEnv)
	return value
}

// Loopback reports whether the base URL rawURL points to the machine it is used on.
func Loopback(rawURL string) bool {
	u, err := url.Parse(rawURL)
	if err != nil {
		return false
	}
	host := strings.ToLower(u.Hostname())
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// IsProxy reports whether url is the address of the proxy.
func (s Start) IsProxy(url string) bool {
	return strings.TrimRight(url, "/") == strings.TrimRight(s.ProxyURL(), "/")
}

// MarkProxied puts ProxiedEnv in front of a command line whose base URL is the proxy of s on
// another machine, and returns other lines as they are.
func (s Start) MarkProxied(line string) string {
	if url := LineBaseURL(line); !s.IsProxy(url) || Loopback(url) {
		return line
	}
	if _, _, ok := CutLineEnv(line, ProxiedEnv); ok {
		return line
	}
	return ProxiedEnv + "=1 " + strings.TrimPrefix(strings.TrimSpace(line), "env ")
}

// SetLineBaseURL returns a command line with its base URL set to proxy, and everything else in it
// left as it is.
func SetLineBaseURL(line, proxy string) string {
	line = strings.TrimSpace(line)
	if m := baseURLAssignment.FindStringSubmatchIndex(line); m != nil {
		return line[:m[3]] + shellQuote(proxy) + line[m[5]:]
	}
	assignment := BaseURLEnv + "=" + shellQuote(proxy) + " "
	if rest, ok := strings.CutPrefix(line, "env "); ok {
		return "env " + assignment + rest
	}
	return assignment + line
}

var (
	startHeader        = regexp.MustCompile(`^\s*\[\s*start\s*\]\s*(#.*)?$`)
	startProfileHeader = regexp.MustCompile(`^\s*\[\[\s*start\s*\.\s*profile\s*\]\]\s*(#.*)?$`)
	proxyLine          = regexp.MustCompile(`^(\s*proxy\s*=\s*)(?:"[^"]*"|'[^']*')(.*)$`)
)

// setStartProxyText sets proxy in the [start] table of content, the text of the configuration
// file, and adds the line or the table if it is missing. Comments and formatting stay.
func setStartProxyText(content, proxy string) string {
	var lines []string
	if strings.TrimSpace(content) != "" {
		lines = strings.Split(strings.TrimRight(content, "\n"), "\n")
	}
	insert := func(at int, add ...string) string {
		out := append([]string{}, lines[:at]...)
		out = append(append(out, add...), lines[at:]...)
		return strings.Join(out, "\n") + "\n"
	}
	line := "proxy = " + strconv.Quote(proxy)
	for i, l := range lines {
		if !startHeader.MatchString(l) {
			continue
		}
		for j := i + 1; j < len(lines) && !isTableHeader(lines[j]); j++ {
			if m := proxyLine.FindStringSubmatch(lines[j]); m != nil {
				lines[j] = m[1] + strconv.Quote(proxy) + m[2]
				return insert(0)
			}
		}
		return insert(i+1, line)
	}
	for i, l := range lines {
		if !startProfileHeader.MatchString(l) {
			continue
		}
		// Above the comment that belongs to the first profile.
		for i > 0 && strings.HasPrefix(strings.TrimSpace(lines[i-1]), "#") {
			i--
		}
		return insert(i, "[start]", line, "")
	}
	if len(lines) > 0 {
		return insert(len(lines), "", "[start]", line)
	}
	return insert(0, "[start]", line)
}

// SetStartProxy saves proxy as the base URL of proxied agents in the configuration file. Like
// SetHostBinary, it keeps comments and formatting, and writes nothing that would not load back.
func SetStartProxy(proxy string) error {
	if err := ValidateProxy(proxy); err != nil {
		return err
	}
	_, err := edit(func(content string) string { return setStartProxyText(content, proxy) },
		func(c Config) error {
			if c.Start.Proxy != proxy {
				path, _ := Path()
				return fmt.Errorf("cannot set proxy in %s, please edit it by hand", path)
			}
			return nil
		})
	return err
}
