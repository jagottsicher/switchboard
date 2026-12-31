package tui

import (
	"fmt"
	"slices"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jagottsicher/switchboard/internal/host"
	"github.com/jagottsicher/switchboard/internal/sessions"
)

// Starting agents again in their sessions: x asks the host how it would start the selected agent,
// shows that, and y does it; a does it for every idle agent of the host, one after the other.

type (
	restartPlanMsg struct {
		key, host string
		plans     []host.Restart
		err       error
	}
	restartedMsg struct {
		host string
		res  host.Restart
		err  error
	}
)

// restartState is the restart that is asked for, or runs.
type restartState struct {
	host string
	// one is the plan of the selected agent, all are those of the host that nothing speaks against.
	one host.Restart
	all []host.Restart
	// queue are the agents still to come, done and left count the others.
	queue      []host.Restart
	running    bool
	done, left int
}

func onRestarter[T any](m Model, hostName string, f func(host.Restarter) (T, error)) (T, error) {
	return onHost(m.reg, hostName, func(h host.Host) (T, error) {
		if r, ok := h.(host.Restarter); ok {
			return f(r)
		}
		var zero T
		return zero, fmt.Errorf("restarting agents is not available here")
	})
}

// askRestart asks the host of s for its plans.
func (m Model) askRestart(s sessions.Info) (tea.Model, tea.Cmd) {
	switch {
	case m.restart.running:
		m.setStatus("A restart is still running.", false)
		return m, nil
	case !s.IsAgent():
		m.setStatus("No agent runs in "+s.Key()+".", false)
		return m, nil
	}
	key, hostName := s.Key(), s.Host
	m.setStatus("Looking how "+key+" was started …", false)
	return m, func() tea.Msg {
		plans, err := onRestarter(m, hostName, func(r host.Restarter) ([]host.Restart, error) { return r.RestartPlan(nil) })
		return restartPlanMsg{key: key, host: hostName, plans: plans, err: err}
	}
}

func (m Model) restartPlanned(msg restartPlanMsg) (tea.Model, tea.Cmd) {
	// The user went on to something else meanwhile.
	if m.mode != modeList || m.selected != msg.key {
		return m, nil
	}
	if msg.err != nil {
		m.setStatus("Restarting "+msg.key+": "+msg.err.Error(), true)
		return m, nil
	}
	i := slices.IndexFunc(msg.plans, func(r host.Restart) bool { return prefixKey(msg.host, r.Session) == msg.key })
	if i < 0 {
		m.setStatus("No agent runs in "+msg.key+".", false)
		return m, nil
	}
	m.setStatus("", false)
	m.restart = restartState{host: msg.host, one: msg.plans[i]}
	for _, p := range msg.plans {
		if p.Skip == "" {
			m.restart.all = append(m.restart.all, p)
		}
	}
	if p := m.restart.one; p.Skip != "" && !p.Forcible {
		m.setStatus(msg.key+" cannot be restarted: "+p.Skip+".", true)
		return m, nil
	}
	m.mode = modeRestart
	return m, nil
}

func prefixKey(hostName, id string) string {
	if hostName == "" {
		return id
	}
	return hostName + ":" + id
}

// updateRestart answers the question: y restarts the selected agent, a all, any other key cancels.
func (m Model) updateRestart(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	m.mode = modeList
	switch msg.String() {
	case "y":
		m.restart.queue = []host.Restart{m.restart.one}
	case "a":
		m.restart.queue = m.restart.all
	default:
		return m, nil
	}
	return m.restartNext()
}

func (m Model) restartNext() (tea.Model, tea.Cmd) {
	r := &m.restart
	if len(r.queue) == 0 {
		r.running = false
		if r.done+r.left > 1 {
			text := fmt.Sprintf("Restarted %d agents.", r.done)
			if r.left > 0 {
				text = fmt.Sprintf("Restarted %d agents; %d were busy by then and left alone.", r.done, r.left)
			}
			m.setStatus(text, false)
		}
		return m, m.refreshAll()
	}
	next, hostName := r.queue[0], r.host
	r.queue, r.running = r.queue[1:], true
	text := "Restarting " + prefixKey(hostName, next.Name) + " …"
	if n := len(r.queue); n > 0 {
		text += fmt.Sprintf(" (%d more to come)", n)
	}
	m.setStatus(text, false)
	// The user agreed to what spoke against it when it was shown, not to anything since.
	force := next.Skip != ""
	return m, func() tea.Msg {
		res, err := onRestarter(m, hostName, func(h host.Restarter) (host.Restart, error) { return h.Restart(next.Session, force) })
		res.Name = next.Name
		return restartedMsg{host: hostName, res: res, err: err}
	}
}

func (m Model) restarted(msg restartedMsg) (tea.Model, tea.Cmd) {
	r := &m.restart
	name := prefixKey(msg.host, msg.res.Name)
	problem := msg.res.Error
	if msg.err != nil {
		problem = msg.err.Error()
	}
	if problem != "" {
		// Whatever is wrong may be wrong for the others too.
		text := "Restarting " + name + " failed: " + problem
		if n := len(r.queue); n > 0 {
			text += fmt.Sprintf("; %d after it left as they were", n)
		}
		r.queue, r.running = nil, false
		m.setStatus(text, true)
		return m, m.refreshAll()
	}
	if msg.res.Restarted {
		r.done++
	} else {
		r.left++
	}
	if len(r.queue) == 0 && r.done+r.left == 1 {
		switch {
		case !msg.res.Restarted:
			m.setStatus(name+" was left alone: "+msg.res.Skip+".", true)
		case msg.res.Warning != "":
			m.setStatus("Restarted "+name+"; "+msg.res.Warning+".", true)
		default:
			m.setStatus("Restarted "+name+"; it continues its conversation.", false)
		}
	}
	return m.restartNext()
}

// restartFooter is the question shown while the overview waits for y or a.
func (m Model) restartFooter() string {
	p := m.restart.one
	keys := "y restarts it"
	text := "Restart " + prefixKey(m.restart.host, p.Name)
	if p.Skip != "" {
		text += styleModified.Render(" although " + p.Skip)
	}
	if n := len(m.restart.all); n > 1 || (n == 1 && p.Skip != "") {
		keys += fmt.Sprintf(", a all %d idle agents", n)
	}
	return fit(text+styleDim.Render("? "+keys+" (other key cancels)")+": "+p.Command, m.width)
}
