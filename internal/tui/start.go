package tui

import (
	"strings"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jagottsicher/switchboard/internal/config"
	"github.com/jagottsicher/switchboard/internal/host"
	"github.com/jagottsicher/switchboard/internal/screen"
)

// updateStart reads the directory for a new agent or shell. It starts on the host of the session
// that was selected when n or N was pressed. Tab completes the directory on that host. For an
// agent, enter leads to the command, see updateStartCommand.
func (m Model) updateStart(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	m.start.completions = nil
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
			m.start.profile = min(m.start.profile, len(profiles)-1)
			m.start.dirValue = dir
			m.mode = modeStartCommand
			m.input.SetValue(profiles[m.start.profile].Line())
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

// profiles returns the commands that the overview offers for a new agent: the configured
// profiles, or the configured command, and for the default command also its --resume variant, and
// both of them proxied once a proxy is configured.
func (m Model) profiles() []config.Profile {
	proxy := config.Start{Proxy: m.start.proxy}.ProxyURL()
	if len(m.start.profiles) > 0 {
		out := make([]config.Profile, len(m.start.profiles))
		for i, p := range m.start.profiles {
			out[i] = p.WithProxy(proxy)
		}
		return out
	}
	command := strings.TrimSpace(m.start.command)
	if command == "" {
		command = host.DefaultStartCommand
	}
	out := []config.Profile{{Command: command}}
	if command == host.DefaultStartCommand {
		out = append(out, config.Profile{Command: command + " --resume"})
		if m.start.proxy != "" {
			out = append(out,
				config.Profile{Name: "new proxied", Command: command, Proxied: true}.WithProxy(proxy),
				config.Profile{Name: "resume proxied", Command: command + " --resume", Proxied: true}.WithProxy(proxy))
		}
	}
	return out
}

// updateStartCommand reads the command line for a new agent. Up and down go through the
// profiles; the line can be edited, and NAME=value in front sets environment variables. Ctrl+p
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
	case "ctrl+p":
		m.start.line = m.input.Value()
		proxy := config.LineBaseURL(m.start.line)
		if proxy == "" {
			proxy = config.Start{Proxy: m.start.proxy}.ProxyURL()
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
		m.input.SetValue(profiles[m.start.profile].Line())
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
		// The host the agent runs on needs to know that this is the proxy, for its token.
		line = config.Start{Proxy: m.start.proxy}.MarkProxied(line)
		return m, m.startCmd(m.start.dirValue, host.AgentCommand(line))
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

// proxySavedMsg is the result of saving the proxy in the configuration file.
type proxySavedMsg struct{ err error }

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
		if p := m.profiles()[m.start.profile]; !p.Proxied && p.Env[config.BaseURLEnv] != "" {
			m.start.note = "proxy set for this start only"
			return m, nil
		}
		m.start.proxy = proxy
		save := saveProxy
		return m, func() tea.Msg { return proxySavedMsg{err: save(proxy)} }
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
	reg, hostName, shell := m.reg, m.start.host, m.start.shell
	// The new window gets the size of this terminal, so that it fills it when attached and shows
	// in full in the overview right away.
	size := host.Size{Cols: m.width, Rows: m.height}
	m.setStatus("Starting "+what+" in "+dir+" …", false)
	return func() tea.Msg {
		var s screen.Session
		var err error
		if shell {
			s, err = onHost(reg, hostName, func(h host.Host) (screen.Session, error) { return h.StartShell(dir, size) })
		} else {
			s, err = onHost(reg, hostName, func(h host.Host) (screen.Session, error) { return h.Start(dir, command, size) })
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
