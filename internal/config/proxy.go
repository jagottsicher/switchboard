package config

import (
	"fmt"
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

// baseURLAssignment matches the assignment of the base URL among the environment variables in
// front of a command line. The value is a shell word: quoted as a whole, or without quotes.
var baseURLAssignment = regexp.MustCompile(
	`^((?:env\s+)?(?:[A-Za-z_][A-Za-z0-9_]*=(?:'[^']*'|"[^"]*"|[^\s'"\\]|\\.)*\s+)*?` + BaseURLEnv + `=)('[^']*'|"[^"]*"|\S*)`)

// LineBaseURL returns the base URL that a command line sets in front of its command, or "".
func LineBaseURL(line string) string {
	m := baseURLAssignment.FindStringSubmatch(strings.TrimSpace(line))
	if m == nil {
		return ""
	}
	return strings.Trim(m[2], `'"`)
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
