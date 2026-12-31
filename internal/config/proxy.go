package config

import (
	"fmt"
	"net"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"
)

// DefaultProxy is the base URL of proxied agents unless configured otherwise.
const DefaultProxy = "http://127.0.0.1:8787"

// BaseURLEnv is the environment variable that tells Claude Code where to send its requests.
const BaseURLEnv = "ANTHROPIC_BASE_URL"

// proxyEnv has the variable that sets the base URL for each agent whose requests can be sent through a
// proxy, and what a proxy for all of them, such as headroom, has below its address for that agent.
//
// Codex ignores OPENAI_BASE_URL since version 0.119. switchboard reads it all the same and passes it on
// in a way that Codex takes, see package proxied.
var proxyEnv = map[string]struct{ name, suffix string }{
	"claude": {BaseURLEnv, ""},
	"codex":  {"OPENAI_BASE_URL", "/v1"},
	"qwen":   {"OPENAI_BASE_URL", "/v1"},
	"gemini": {"GOOGLE_GEMINI_BASE_URL", ""},
}

// notProxied are the agents that choose among the services of many providers, each with an address of
// its own. Any other program, such as a script around an agent, is taken for one that starts Claude Code.
var notProxied = map[string]bool{"aider": true, "opencode": true, "copilot": true}

// beforeProgram matches what may stand in front of the program in a command line: env, exec and
// variables, whose values may be quoted.
var beforeProgram = regexp.MustCompile(`^(?:\s+|env\s+|exec\s+|[A-Za-z_][A-Za-z0-9_]*=(?:'[^']*'|"[^"]*"|[^\s'"\\]|\\.)*(?:\s+|$))*`)

// ProgramStart returns where in a command line the program stands.
func ProgramStart(command string) int { return len(beforeProgram.FindString(command)) }

// ProgramWord returns the word of a command line that names the program, or "".
func ProgramWord(command string) string {
	f := strings.Fields(command[ProgramStart(command):])
	if len(f) == 0 {
		return ""
	}
	return f[0]
}

// Program returns the name of the program that a command line starts, without its directory, or "".
func Program(line string) string { return path.Base("/" + ProgramWord(strings.TrimSpace(line))) }

// ProxyEnv returns the environment variable that sets the base URL for the agent that a command line
// starts, or "" if switchboard knows none.
func ProxyEnv(line string) string {
	program := Program(line)
	if notProxied[program] {
		return ""
	}
	if e, ok := proxyEnv[program]; ok {
		return e.name
	}
	return BaseURLEnv
}

// ProxyURLFor returns the base URL with which the agent that a command line starts uses the proxy.
func (s Start) ProxyURLFor(line string) string {
	program := Program(line)
	if program == "codex" && s.CodexProxy != "" {
		return s.CodexProxy
	}
	return strings.TrimRight(s.ProxyURL(), "/") + proxyEnv[program].suffix
}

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

// proxyEnv is ProxyEnv for a profile. Where that knows none, the user who asks for a proxy gets what
// proxied always meant.
func (p Profile) proxyEnv() string {
	if name := ProxyEnv(p.Command); name != "" {
		return name
	}
	return BaseURLEnv
}

// WithProxy returns p with the proxy of s as its base URL if p is proxied, and p itself otherwise.
func (p Profile) WithProxy(s Start) Profile {
	if !p.Proxied {
		return p
	}
	env := map[string]string{p.proxyEnv(): s.ProxyURLFor(p.Command)}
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

// LineBaseURL returns the base URL that a command line sets for its agent in front of the command, or "".
func LineBaseURL(line string) string {
	name := ProxyEnv(line)
	if name == "" {
		return ""
	}
	value, _, _ := CutLineEnv(line, name)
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

// IsProxy reports whether url is the address of the proxy for the agent that line starts.
func (s Start) IsProxy(url, line string) bool {
	return strings.TrimRight(url, "/") == strings.TrimRight(s.ProxyURLFor(line), "/")
}

// NeedsToken reports whether the proxy at url asks for a token: one on another machine does, and one on
// this machine if the configuration says in which header.
func (s Start) NeedsToken(url string) bool { return !Loopback(url) || s.ProxyTokenHeader != "" }

// MarkProxied puts ProxiedEnv in front of a command line whose base URL is the proxy of s and needs
// its token, and returns other lines as they are.
func (s Start) MarkProxied(line string) string {
	if url := LineBaseURL(line); url == "" || !s.IsProxy(url, line) || !s.NeedsToken(url) {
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
	name := ProxyEnv(line)
	if name == "" {
		return line
	}
	if m := lineAssignment(name).FindStringSubmatchIndex(line); m != nil {
		return line[:m[3]] + shellQuote(proxy) + line[m[5]:]
	}
	assignment := name + "=" + shellQuote(proxy) + " "
	if rest, ok := strings.CutPrefix(line, "env "); ok {
		return "env " + assignment + rest
	}
	return assignment + line
}

var (
	startHeader        = regexp.MustCompile(`^\s*\[\s*start\s*\]\s*(#.*)?$`)
	startProfileHeader = regexp.MustCompile(`^\s*\[\[\s*start\s*\.\s*profile\s*\]\]\s*(#.*)?$`)
)

// setStartProxyText sets key, proxy or codex_proxy, in the [start] table of content, the text of the configuration
// file, and adds the line or the table if it is missing. Comments and formatting stay.
func setStartProxyText(content, key, proxy string) string {
	proxyLine := regexp.MustCompile(`^(\s*` + key + `\s*=\s*)(?:"[^"]*"|'[^']*')(.*)$`)
	var lines []string
	if strings.TrimSpace(content) != "" {
		lines = strings.Split(strings.TrimRight(content, "\n"), "\n")
	}
	insert := func(at int, add ...string) string {
		out := append([]string{}, lines[:at]...)
		out = append(append(out, add...), lines[at:]...)
		return strings.Join(out, "\n") + "\n"
	}
	line := key + " = " + strconv.Quote(proxy)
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

// SetStartProxy saves proxy in the configuration file, as the base URL of Codex or as that of all
// proxied agents. Like SetHostBinary, it keeps comments and formatting, and writes nothing that would
// not load back.
func SetStartProxy(proxy string, codex bool) error {
	if err := ValidateProxy(proxy); err != nil {
		return err
	}
	key := "proxy"
	if codex {
		key = "codex_proxy"
	}
	_, err := edit(func(content string) string { return setStartProxyText(content, key, proxy) },
		func(c Config) error {
			saved := c.Start.Proxy
			if codex {
				saved = c.Start.CodexProxy
			}
			if saved != proxy {
				file, _ := Path()
				return fmt.Errorf("cannot set %s in %s, please edit it by hand", key, file)
			}
			return nil
		})
	return err
}
