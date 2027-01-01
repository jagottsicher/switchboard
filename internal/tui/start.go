package tui

import (
	"slices"
	"strings"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jagottsicher/switchboard/internal/config"
	"github.com/jagottsicher/switchboard/internal/host"
	"github.com/jagottsicher/switchboard/internal/restore"
	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/state"
	"github.com/jagottsicher/switchboard/internal/talk"
)

// updateStart reads the directory for a new agent or shell. It starts on the host of the session
// that was selected when n or N was pressed. Tab completes the directory on that host. For an
// agent, enter leads to the command, see updateStartCommand.
func (m Model) updateStart(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	m.start.completions = nil
	m.start.note = ""
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.mode = modeList
		m.input.Blur()
		m.setStatus("Nothing started.", false)
		return m, nil
	case "tab":
		reg, hostName, prefix := m.reg, m.start.host, m.input.Value()
		return m, func() tea.Msg {
			dirs, err := onHost(reg, hostName, func(h host.Host) ([]string, error) { return h.CompleteDir(prefix) })
			return completedMsg{prefix: prefix, dirs: dirs, err: err}
		}
	case "up", "down":
		return m.nextPlace(msg.String() == "up"), nil
	case "enter":
		dir := strings.TrimSpace(m.input.Value())
		if dir == "" {
			m.mode = modeList
			m.input.Blur()
			m.setStatus("Nothing started: no directory given.", true)
			return m, nil
		}
		if !m.start.shell {
			// An agent: choose or edit its command in a second step.
			profiles := m.profiles()
			// The choice made last, if this host offers it.
			m.start.profile = max(slices.IndexFunc(profiles, func(p config.Profile) bool { return p.Line() == m.start.chosen }), 0)
			m.start.dirValue = dir
			m.mode = modeStartCommand
			m.input.SetValue(m.offered(profiles[m.start.profile]))
			m.input.CursorEnd()
			return m, nil
		}
		m.mode = modeList
		m.input.Blur()
		return m, m.startCmd(dir, "")
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

// config returns the settings of the dialog as they are in the configuration file.
func (s startState) config() config.Start {
	return config.Start{Proxy: s.proxy, CodexProxy: s.codexProxy, ProxyTokenHeader: s.tokenHeader}
}

// startOptionsMsg is what a host can start.
type startOptionsMsg struct {
	host    string
	options host.StartOptions
	err     error
}

// startOptionsCmd asks the host of the dialog what it can start. A host that does not know the
// question starts sessions as it always did.
func (m Model) startOptionsCmd() tea.Cmd {
	reg, name := m.reg, m.start.host
	return func() tea.Msg {
		o, err := onHost(reg, name, func(h host.Host) (host.StartOptions, error) {
			if s, ok := h.(host.Starter); ok {
				return s.StartOptions()
			}
			return host.StartOptions{}, talk.ErrTooOld
		})
		return startOptionsMsg{host: name, options: o, err: err}
	}
}

// startOptions keeps the answer of a host. The dialog may be open already: it goes on with the
// command line that it shows.
func (m Model) startOptions(msg startOptionsMsg) Model {
	if msg.err != nil {
		return m // the dialog works without
	}
	line, unedited := "", false
	if m.mode == modeStartCommand || m.mode == modeStartProxy {
		p := m.profiles()[m.start.profile]
		line, unedited = p.Line(), m.mode == modeStartCommand && m.input.Value() == m.offered(p)
	}
	options := map[string]host.StartOptions{msg.host: msg.options}
	for k, v := range m.start.options {
		if k != msg.host {
			options[k] = v
		}
	}
	m.start.options = options
	if msg.host != m.start.host || line == "" {
		return m
	}
	profiles := m.profiles()
	if i := slices.IndexFunc(profiles, func(p config.Profile) bool { return p.Line() == line }); i >= 0 {
		m.start.profile = i
		return m
	}
	m.start.profile = 0
	if unedited {
		m.input.SetValue(m.offered(profiles[0]))
		m.input.CursorEnd()
	}
	return m
}

// Where the last sessions were started. Swappable for tests.
var (
	startPlaces = func() map[string]string {
		if s, err := state.Open(""); err == nil {
			return s.StartPlaces()
		}
		return nil
	}
	saveStartPlace = func(hostName, in string) {
		// Not remembering it is no reason to tell that starting the session failed.
		if s, err := state.Open(""); err == nil {
			_ = s.SetStartPlace(hostName, in)
		}
	}
)

// startPlace returns where the next session of the dialog runs, or "" while that is not known.
func (m Model) startPlace() string {
	if m.start.in != "" {
		return m.start.in
	}
	return m.start.options[m.start.host].Place(m.start.last[m.start.host])
}

// offered returns the command line of a profile as the dialog shows it: once the user switched to
// resuming, every agent that can resumes.
func (m Model) offered(p config.Profile) string {
	if m.start.resume {
		if line, on, ok := restore.ToggleResume(p.Line()); ok && on {
			return line
		}
	}
	return p.Line()
}

// proxiesCodex reports whether the host of the dialog brings Codex to a proxy. An older one would
// start it without.
func (m Model) proxiesCodex() bool {
	return m.start.host == "" || m.start.options[m.start.host].ProxiesCodex
}

// nextPlace goes to the next or previous of the places that the host offers for the session of the
// dialog.
func (m Model) nextPlace(back bool) Model {
	o, ok := m.start.options[m.start.host]
	switch {
	case !ok:
		m.start.note = "this host does not say yet what it can start"
		if m.start.host != "" {
			m.start.note += "; it may need an update of Switchboard"
		}
		return m
	case len(o.Places) < 2:
		m.start.note = "only " + m.startPlace() + " is usable there"
		return m
	}
	step := 1
	if back {
		step = len(o.Places) - 1
	}
	m.start.in = o.Places[(max(slices.Index(o.Places, m.startPlace()), 0)+step)%len(o.Places)]
	return m
}

// profiles returns the commands that the overview offers for a new agent. First come the configured
// profiles, or the configured command, or the default command, and that proxied as well once a proxy is
// configured. The other agents installed on the host follow, so that each can be started without
// configuring anything. Ctrl+r makes them resume, see offered.
func (m Model) profiles() []config.Profile {
	out := m.configured()
	start := m.start.config()
	agents := m.start.options[m.start.host].Agents
	starts := func(program string) func(config.Profile) bool {
		return func(p config.Profile) bool { return host.CommandKind(p.Command) == program }
	}
	if len(m.start.profiles) == 0 && strings.TrimSpace(m.start.command) == "" && len(agents) > 0 &&
		!slices.ContainsFunc(agents, func(a host.AgentStart) bool { return a.Program == host.DefaultStartCommand }) {
		out = nil // what nobody configured is not offered where it is not installed
	}
	configured := len(out)
	for _, a := range agents {
		if slices.ContainsFunc(out[:configured], starts(a.Program)) {
			continue
		}
		if len(a.Commands) == 0 {
			continue
		}
		command := a.Commands[0] // the others resume
		out = append(out, config.Profile{Command: command})
		// Codex is the other agent that every proxy for all of them can take.
		if a.Program != "codex" || !m.proxiesCodex() || (start.Proxy == "" && start.CodexProxy == "") {
			continue
		}
		out = append(out, config.Profile{Name: "codex proxied", Command: command, Proxied: true}.WithProxy(start))
	}
	return out
}

// configured returns the part of profiles that does not depend on the host.
func (m Model) configured() []config.Profile {
	start := m.start.config()
	if len(m.start.profiles) > 0 {
		out := make([]config.Profile, len(m.start.profiles))
		for i, p := range m.start.profiles {
			out[i] = p.WithProxy(start)
		}
		return out
	}
	command := strings.TrimSpace(m.start.command)
	if command == "" {
		command = host.DefaultStartCommand
	}
	out := []config.Profile{{Command: command}}
	if command == host.DefaultStartCommand && m.start.proxy != "" {
		out = append(out, config.Profile{Name: command + " proxied", Command: command, Proxied: true}.WithProxy(start))
	}
	return out
}

// updateStartCommand reads the command line for a new agent. Up and down go through the
// profiles; the line can be edited, and NAME=value in front sets environment variables. Ctrl+r
// changes it between starting anew and resuming. Ctrl+p
// leads to the proxy, see updateStartProxy.
func (m Model) updateStartCommand(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	m.start.note = ""
	profiles := m.profiles()
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "esc":
		// Back to the directory.
		m.mode = modeStart
		m.input.SetValue(m.start.dirValue)
		m.input.CursorEnd()
		return m, nil
	case "ctrl+r":
		line, on, ok := restore.ToggleResume(m.input.Value())
		if !ok {
			m.start.note = "no known way to change this command between new and resume"
			return m, nil
		}
		m.start.resume = on
		m.input.SetValue(line)
		m.input.CursorEnd()
		return m, nil
	case "ctrl+p":
		m.start.line = m.input.Value()
		if config.ProxyEnv(m.start.line) == "" {
			m.start.note = "no known way to send " + config.Program(m.start.line) + " through a proxy; set its variables in front"
			return m, nil
		}
		proxy := config.LineBaseURL(m.start.line)
		if proxy == "" {
			proxy = m.start.config().ProxyURLFor(m.start.line)
		}
		m.mode = modeStartProxy
		m.input.SetValue(proxy)
		m.input.CursorEnd()
		return m, nil
	case "up", "down":
		step := 1
		if msg.String() == "up" {
			step = len(profiles) - 1
		}
		m.start.profile = (m.start.profile + step) % len(profiles)
		m.start.chosen = profiles[m.start.profile].Line()
		m.input.SetValue(m.offered(profiles[m.start.profile]))
		m.input.CursorEnd()
		return m, nil
	case "enter":
		line := strings.TrimSpace(m.input.Value())
		m.mode = modeList
		m.input.Blur()
		if line == "" {
			m.setStatus("Nothing started: no command given.", true)
			return m, nil
		}
		if config.Program(line) == "codex" && config.LineBaseURL(line) != "" && !m.proxiesCodex() {
			m.setStatus("Nothing started: the Switchboard on "+m.hostLabel(m.start.host)+" cannot send Codex through a proxy; update it there.", true)
			return m, nil
		}
		// The host the agent runs on needs to know that this is the proxy, for its token.
		line = m.start.config().MarkProxied(line)
		return m, m.startCmd(m.start.dirValue, host.AgentCommand(line))
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

// proxySavedMsg is the result of saving the proxy in the configuration file.
type proxySavedMsg struct {
	url string
	err error
}

// updateStartProxy reads the base URL for the agent about to start. Enter puts it into the command
// line and saves it as the proxy of all proxied agents, unless the chosen profile has a base URL of
// its own: that one belongs to the profile, so the new URL counts for this start only.
func (m Model) updateStartProxy(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	m.start.note = ""
	back := func(line string) {
		m.mode = modeStartCommand
		m.input.SetValue(line)
		m.input.CursorEnd()
	}
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "esc":
		back(m.start.line)
		return m, nil
	case "enter":
		proxy := strings.TrimSpace(m.input.Value())
		if err := config.ValidateProxy(proxy); err != nil {
			m.start.note = err.Error()
			return m, nil
		}
		back(config.SetLineBaseURL(m.start.line, proxy))
		if p := m.profiles()[m.start.profile]; !p.Proxied && p.Env[config.ProxyEnv(p.Command)] != "" {
			m.start.note = "proxy set for this start only"
			return m, nil
		}
		// Codex gets an address of its own, unless it is the one that follows from that of the others.
		codex := config.Program(m.start.line) == "codex"
		switch {
		case !codex:
			m.start.proxy = proxy
		case m.start.config().IsProxy(proxy, m.start.line):
			if m.start.proxy != "" || m.start.codexProxy != "" {
				return m, nil // nothing new
			}
			fallthrough
		default:
			m.start.codexProxy = proxy
		}
		save := saveProxy
		return m, func() tea.Msg { return proxySavedMsg{url: proxy, err: save(proxy, codex)} }
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

// startCmd starts an agent with command, or a shell if the n or N dialog was for one, in dir on
// the host of the dialog.
func (m *Model) startCmd(dir, command string) tea.Cmd {
	what := "an agent"
	if m.start.shell {
		what = "a session"
	}
	reg, hostName, shell, in, last := m.reg, m.start.host, m.start.shell, m.startPlace(), m.start.last[m.start.host]
	// The new window gets the size of this terminal, so that it fills it when attached and shows
	// in full in the overview right away.
	size := host.Size{Cols: m.width, Rows: m.height}
	m.setStatus("Starting "+what+" in "+dir+" …", false)
	return func() tea.Msg {
		s, err := onHost(reg, hostName, func(h host.Host) (screen.Session, error) {
			st, ok := h.(host.Starter)
			if ok && in == "" {
				// The user was faster than the answer of the host.
				if o, err := st.StartOptions(); err == nil {
					in = o.Place(last)
				}
			}
			switch {
			case ok && in != "":
				return st.StartIn(in, dir, command, shell, size)
			case shell:
				return h.StartShell(dir, size)
			}
			return h.Start(dir, command, size) // an older host decides itself
		})
		if err == nil && in != "" {
			saveStartPlace(hostName, in)
		}
		return startedMsg{host: hostName, dir: dir, shell: shell, s: s, err: err}
	}
}

// completed applies the directories that complete the input, as a shell does: the input grows to
// what all of them have in common, and if that adds nothing, they are listed after the input.
func (m Model) completed(msg completedMsg) Model {
	if m.mode != modeStart || m.input.Value() != msg.prefix || msg.err != nil || len(msg.dirs) == 0 {
		return m
	}
	common := msg.dirs[0]
	for _, d := range msg.dirs[1:] {
		common = commonPrefix(common, d)
	}
	if len(common) > len(msg.prefix) {
		m.input.SetValue(common)
		m.input.CursorEnd()
		return m
	}
	m.start.completions = msg.dirs
	return m
}

// commonPrefix returns the longest common prefix of a and b that ends on a whole character.
func commonPrefix(a, b string) string {
	n := 0
	for n < len(a) && n < len(b) && a[n] == b[n] {
		n++
	}
	for n > 0 && n < len(a) && !utf8.RuneStart(a[n]) {
		n--
	}
	return a[:n]
}
