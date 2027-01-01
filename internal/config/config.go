// Package config reads the configuration file of switchboard,
// $XDG_CONFIG_HOME/switchboard/config.toml (by default ~/.config/switchboard/config.toml).
//
// The file is optional. It lists the other machines whose sessions switchboard shows:
//
//	[[host]]
//	name = "agents"                     # name used in switchboard, as in agents:SESSION
//	ssh = "agents.example.org"          # host alias for ssh, e.g. "pi@192.168.1.50"; defaults to name
//	binary = "~/.local/bin/switchboard" # switchboard on that machine; defaults to switchboard
//	relay_only = false                  # true: reached only to carry messages between agents
//
// It also says how switchboard alerts you when an agent waits for you or has finished its turn:
//
//	[notify]
//	on = ["waiting", "done"]            # which changes alert; this is the default
//	delay = "10s"                       # only alert if the agent is still waiting or done then
//	bell = true                         # the overview rings the terminal bell
//	desktop = true                      # desktop notification on the machine the agent runs on
//	ntfy = "https://ntfy.sh/your-topic" # push message through ntfy
//	ntfy_token = "tk_..."               # access token for a protected ntfy topic
//	command = "my-alert"                # any command, run with sh -c
//
// And what the overview starts in a new session when you press n:
//
//	[start]
//	command = "claude --resume"         # run through the login shell; defaults to claude
//	proxy = "http://127.0.0.1:8787"     # base URL of proxied agents; this is the default
//	                                    # on another machine, it needs a token, see package proxied
//
//	[[start.profile]]                   # commands to choose from after the directory
//	name = "resume proxied"
//	command = "claude --resume"
//	proxied = true                      # sets ANTHROPIC_BASE_URL to proxy
//	env = { NAME = "value" }            # more environment variables
//
// And how the overview shows the screen of the selected session:
//
//	[overview]
//	colors = true                       # with the session's colors; this is the default
//
// And how messages between the agents of different hosts are relayed:
//
//	[talk]
//	name = "laptop"                     # this machine among the hosts; defaults to its host name
//	relay = true                        # the overview relays while it runs; this is the default
//
// And where the SSH server for guests (`switchboard serve --ssh`) listens:
//
//	[guests]
//	listen = ":2222"                    # address and port; this is the default
package config

import (
	_ "embed"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
	"github.com/jagottsicher/switchboard/internal/conffile"
)

// Host is another machine with screen sessions.
type Host struct {
	Name   string `toml:"name"`
	SSH    string `toml:"ssh"`
	Binary string `toml:"binary"`
	// RelayOnly marks a host that is reached only to carry messages between agents, usually with
	// an ssh key whose forced command is serve --stdio --relay-only. Its sessions do not show in
	// the overview or in list.
	RelayOnly bool `toml:"relay_only"`
}

// Config is the content of the configuration file.
type Config struct {
	Hosts  []Host `toml:"host"`
	Notify Notify `toml:"notify"`
	Start  Start  `toml:"start"`
	Guests Guests `toml:"guests"`
	// Overview configures the interactive overview.
	Overview Overview `toml:"overview"`
	// Talk configures the relay of messages between the agents of different hosts.
	Talk Talk `toml:"talk"`
	// Chat configures the chat between people.
	Chat Chat `toml:"chat"`
}

// Chat configures the chat between the owner of this machine and its guests.
type Chat struct {
	// Name is the name of the owner in the chat; empty means the login name.
	Name string `toml:"name"`
	// Keep is how many messages a room keeps; 0 means the default of the chat.
	Keep int `toml:"keep"`
	// KeepDays is for how many days a room keeps messages; 0 means the default of the chat.
	KeepDays int `toml:"keep_days"`
}

// maxChatKeep bounds Keep and KeepDays, so that a typo cannot make every reader load millions
// of messages.
const maxChatKeep = 100000

func (c Chat) validate() error {
	if c.Keep < 0 || c.Keep > maxChatKeep {
		return fmt.Errorf("chat: keep %d must be between 1 and %d, or 0 for the default", c.Keep, maxChatKeep)
	}
	if c.KeepDays < 0 || c.KeepDays > maxChatKeep {
		return fmt.Errorf("chat: keep_days %d must be between 1 and %d, or 0 for the default", c.KeepDays, maxChatKeep)
	}
	return nil
}

// KeepFor returns for how long a room keeps messages, or 0 for the default of the chat.
func (c Chat) KeepFor() time.Duration { return time.Duration(c.KeepDays) * 24 * time.Hour }

// Talk configures the relay of messages between hosts.
type Talk struct {
	// Name is the name of this machine among the hosts of the relay; empty means the short host
	// name.
	Name string `toml:"name"`
	// Relay makes the overview relay messages while it runs; a pointer, so that a missing value
	// means the default, true.
	Relay *bool `toml:"relay"`
}

// RelayOn reports whether the overview relays messages between hosts.
func (t Talk) RelayOn() bool { return t.Relay == nil || *t.Relay }

// Overview configures the interactive overview.
type Overview struct {
	// Colors shows the screen of the selected session with its colors; a pointer, so that a
	// missing value means the default, true.
	Colors *bool `toml:"colors"`
	// GroupByHost sorts the list by host (this machine first), then by session ID, as switchboard
	// sorted before 0.12.1, instead of by how recently a session changed. false is the default, so
	// a plain bool is enough here, unlike Colors above.
	GroupByHost bool `toml:"group_by_host"`
}

// ColorsOn reports whether screens are shown with their colors.
func (o Overview) ColorsOn() bool { return o.Colors == nil || *o.Colors }

// GroupByHostOn reports whether the list is grouped by host instead of sorted by recency. Also
// used by the list command, not only the interactive overview.
func (o Overview) GroupByHostOn() bool { return o.GroupByHost }

// DefaultGuestsListen is where the SSH server for guests listens unless configured otherwise.
const DefaultGuestsListen = ":2222"

// Guests configures the SSH server for guests.
type Guests struct {
	// Listen is the address of the server, such as ":2222" or "100.64.0.1:2222".
	Listen string `toml:"listen"`
}

// ListenAddr returns the address of the SSH server for guests.
func (g Guests) ListenAddr() string {
	if g.Listen == "" {
		return DefaultGuestsListen
	}
	return g.Listen
}

// Start says what the overview starts in a new session.
type Start struct {
	// Command runs through the login shell of the host; empty means the default command.
	Command string `toml:"command"`
	// Proxy is the base URL that proxied agents send their requests to; empty means DefaultProxy.
	Proxy string `toml:"proxy"`
	// CodexProxy is the base URL of proxied Codex; empty means Proxy with /v1, as headroom has it.
	CodexProxy string `toml:"codex_proxy"`
	// ProxyTokenHeader is the header in which the proxy wants its token; empty means that of headroom.
	// ProxyTokenFile holds the token on the machine of the agent; empty means the file of headroom.
	ProxyTokenHeader string `toml:"proxy_token_header"`
	ProxyTokenFile   string `toml:"proxy_token_file"`
	// Multiplexer is where new sessions of this machine run, "screen", "tmux" or "herdr-core". Empty means
	// for the overview the one used last, at first tmux, and for `switchboard new` the one it runs in
	// itself, else screen, or tmux where screen is not installed.
	Multiplexer string `toml:"multiplexer"`
	// Profiles are the commands to choose from when the overview starts an agent, in the order
	// they are offered. Without profiles, the overview offers Command, and for the default
	// command also that proxied if Proxy is set.
	Profiles []Profile `toml:"profile"`
}

// Profile is a way to start an agent: a command with its arguments and environment variables.
type Profile struct {
	// Name is shown in the overview; empty means the command.
	Name string `toml:"name"`
	// Command runs through the login shell of the host, like Start.Command.
	Command string `toml:"command"`
	// Proxied sets the variable of the agent for its base URL, such as ANTHROPIC_BASE_URL, to
	// Start.Proxy for the command.
	Proxied bool `toml:"proxied"`
	// Env holds environment variables for the command.
	Env map[string]string `toml:"env"`
}

// envName matches the names of environment variables that a shell can set.
var envName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// headerName matches the names of HTTP headers.
var headerName = regexp.MustCompile("^[A-Za-z0-9!#$%&'*+.^_`|~-]+$")

func (p Profile) validate() error {
	if strings.TrimSpace(p.Command) == "" {
		return fmt.Errorf("%q has no command", p.Name)
	}
	if _, ok := p.Env[p.proxyEnv()]; ok && p.Proxied {
		return fmt.Errorf("%q: use either proxied or %s in env, not both", p.Label(), p.proxyEnv())
	}
	for k, v := range p.Env {
		if !envName.MatchString(k) {
			return fmt.Errorf("%q: %q is not the name of an environment variable", p.Name, k)
		}
		if strings.ContainsAny(v, "\x00\n") {
			return fmt.Errorf("%q: the value of %s must not contain a line break", p.Name, k)
		}
	}
	return nil
}

// Label returns the name of the profile, or its command if it has none.
func (p Profile) Label() string {
	if p.Name != "" {
		return p.Name
	}
	return p.Command
}

// Line returns the profile as one command line, with its environment variables in front as
// NAME=value, sorted by name and quoted for the shell where needed:
// "ANTHROPIC_BASE_URL=http://127.0.0.1:8787 claude".
func (p Profile) Line() string {
	names := make([]string, 0, len(p.Env))
	for k := range p.Env {
		names = append(names, k)
	}
	sort.Strings(names)
	var b strings.Builder
	for _, k := range names {
		b.WriteString(k + "=" + shellQuote(p.Env[k]) + " ")
	}
	return b.String() + strings.TrimSpace(p.Command)
}

// shellQuote returns s as one word for a POSIX shell, in single quotes unless it needs none.
func shellQuote(s string) string {
	if s != "" && strings.Trim(s, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_-.,:/@%+=") == "" {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// Kinds of changes that can alert.
const (
	AlertWaiting = "waiting" // an agent started to wait for input or a permission decision
	AlertDone    = "done"    // an agent finished its turn
)

// DefaultAlertDelay is how long an agent must stay waiting or done before it alerts.
const DefaultAlertDelay = 10 * time.Second

// Notify says how switchboard alerts the user. Nothing alerts unless a channel is set.
type Notify struct {
	// On lists the kinds of changes that alert; empty means both.
	On []string `toml:"on"`
	// Delay is a duration such as "10s"; empty means DefaultAlertDelay.
	Delay string `toml:"delay"`
	// Bell makes the overview ring the terminal bell.
	Bell bool `toml:"bell"`
	// Desktop, Ntfy and Command are sent by the hooks on the machine the agent runs on.
	Desktop   bool   `toml:"desktop"`
	Ntfy      string `toml:"ntfy"`
	NtfyToken string `toml:"ntfy_token"`
	Command   string `toml:"command"`
}

// Alerts reports whether changes of the given kind alert.
func (n Notify) Alerts(kind string) bool {
	return len(n.On) == 0 || slices.Contains(n.On, kind)
}

// HookChannels reports whether the hooks have anywhere to send alerts to.
func (n Notify) HookChannels() bool {
	return n.Desktop || n.Ntfy != "" || n.Command != ""
}

// DelayDuration returns the delay before an alert.
func (n Notify) DelayDuration() time.Duration {
	d, err := time.ParseDuration(n.Delay)
	if err != nil || n.Delay == "" {
		return DefaultAlertDelay
	}
	return d
}

func (n Notify) validate() error {
	for _, k := range n.On {
		if k != AlertWaiting && k != AlertDone {
			return fmt.Errorf("notify: unknown kind %q in on (valid: waiting, done)", k)
		}
	}
	if n.Delay != "" {
		d, err := time.ParseDuration(n.Delay)
		if err != nil || d < 0 {
			return fmt.Errorf("notify: delay %q is not a duration such as \"10s\"", n.Delay)
		}
	}
	if n.Ntfy != "" {
		u, err := url.Parse(n.Ntfy)
		if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
			return fmt.Errorf("notify: ntfy must be an http or https URL such as https://ntfy.sh/topic")
		}
	}
	return nil
}

// Path returns the path of the configuration file.
func Path() (string, error) {
	dir, err := conffile.Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.toml"), nil
}

// Example is a configuration file with every setting commented out. Create writes it when there is
// no configuration file yet, and the packages install it as config.example.toml.
//
//go:embed example.toml
var Example string

// Create writes Example as the configuration file if there is none yet, so that the file and its
// directory are there to be edited. It never changes an existing file. It reports the path and
// whether it created the file.
func Create() (string, bool, error) {
	path, err := Path()
	if err != nil {
		return "", false, err
	}
	if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
		return path, false, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return path, false, err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, fs.ErrExist) {
		return path, false, nil
	}
	if err != nil {
		return path, false, err
	}
	if _, err := f.WriteString(Example); err != nil {
		f.Close()
		os.Remove(path)
		return path, false, err
	}
	return path, true, f.Close()
}

// Load reads the configuration file. A missing file is an empty configuration.
func Load() (Config, error) {
	path, err := Path()
	if err != nil {
		return Config{}, err
	}
	return load(path)
}

func load(path string) (Config, error) {
	var c Config
	meta, err := toml.DecodeFile(path, &c)
	if errors.Is(err, fs.ErrNotExist) {
		return Config{}, nil
	}
	if err != nil {
		return Config{}, fmt.Errorf("reading %s: %w", path, err)
	}
	if undecoded := meta.Undecoded(); len(undecoded) > 0 {
		return Config{}, fmt.Errorf("%s: unknown setting %s", path, undecoded[0])
	}
	seen := map[string]bool{}
	for _, h := range c.Hosts {
		switch {
		case h.Name == "":
			return Config{}, fmt.Errorf("%s: a host has no name", path)
		case strings.ContainsAny(h.Name, ": \t"):
			return Config{}, fmt.Errorf("%s: host name %q must not contain colons or spaces", path, h.Name)
		case strings.HasPrefix(h.Name, "-") || strings.HasPrefix(h.SSH, "-"):
			return Config{}, fmt.Errorf("%s: host %q must not start with a dash", path, h.Name)
		case seen[h.Name]:
			return Config{}, fmt.Errorf("%s: host %q is listed twice", path, h.Name)
		}
		seen[h.Name] = true
	}
	if err := c.Notify.validate(); err != nil {
		return Config{}, fmt.Errorf("%s: %w", path, err)
	}
	if c.Start.CodexProxy != "" {
		if err := ValidateProxy(c.Start.CodexProxy); err != nil {
			return Config{}, fmt.Errorf("%s: start: codex_proxy: %w", path, err)
		}
	}
	if h := c.Start.ProxyTokenHeader; h != "" && !headerName.MatchString(h) {
		return Config{}, fmt.Errorf("%s: start: proxy_token_header %q is not the name of a header", path, h)
	}
	if c.Start.Proxy != "" {
		if err := ValidateProxy(c.Start.Proxy); err != nil {
			return Config{}, fmt.Errorf("%s: start: %w", path, err)
		}
	}
	if m := c.Start.Multiplexer; m != "" && m != "screen" && m != "tmux" && m != "herdr-core" {
		return Config{}, fmt.Errorf("%s: start: multiplexer %q: want screen, tmux or herdr-core", path, m)
	}
	for i, p := range c.Start.Profiles {
		if err := p.validate(); err != nil {
			return Config{}, fmt.Errorf("%s: start profile %d: %w", path, i+1, err)
		}
	}
	if err := c.Chat.validate(); err != nil {
		return Config{}, fmt.Errorf("%s: %w", path, err)
	}
	if strings.ContainsAny(c.Talk.Name, ": \t/") {
		return Config{}, fmt.Errorf("%s: talk: name %q must not contain colons, spaces or slashes", path, c.Talk.Name)
	}
	if c.Guests.Listen != "" {
		if _, _, err := net.SplitHostPort(c.Guests.Listen); err != nil {
			return Config{}, fmt.Errorf("%s: guests: listen %q is not an address such as \":2222\"", path, c.Guests.Listen)
		}
	}
	return c, nil
}

// LoadNotify reads only the [notify] part of the configuration file. Hooks and alerts use it,
// so that a problem in another part, such as a setting a newer version knows, does not turn
// alerts off without anyone noticing. A syntax error or a problem in [notify] still fails.
func LoadNotify() (Notify, error) {
	path, err := Path()
	if err != nil {
		return Notify{}, err
	}
	return loadNotify(path)
}

func loadNotify(path string) (Notify, error) {
	var c struct {
		Notify Notify `toml:"notify"`
	}
	meta, err := toml.DecodeFile(path, &c)
	if errors.Is(err, fs.ErrNotExist) {
		return Notify{}, nil
	}
	if err != nil {
		return Notify{}, fmt.Errorf("reading %s: %w", path, err)
	}
	for _, k := range meta.Undecoded() {
		if len(k) > 0 && k[0] == "notify" {
			return Notify{}, fmt.Errorf("%s: unknown setting %s", path, k)
		}
	}
	if err := c.Notify.validate(); err != nil {
		return Notify{}, fmt.Errorf("%s: %w", path, err)
	}
	return c.Notify, nil
}

// Host returns the host with the given name.
func (c Config) Host(name string) (Host, bool) {
	for _, h := range c.Hosts {
		if h.Name == name {
			return h, true
		}
	}
	return Host{}, false
}
