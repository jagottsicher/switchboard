package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jagottsicher/switchboard/internal/alert"
	"github.com/jagottsicher/switchboard/internal/config"
	"github.com/jagottsicher/switchboard/internal/guests"
	"github.com/jagottsicher/switchboard/internal/host"
	"github.com/jagottsicher/switchboard/internal/sessions"
	"github.com/jagottsicher/switchboard/internal/state"
)

// registry holds the hosts of an overview by name; "" is this machine.
type registry map[string]host.Host

// newRegistry returns the registry of a new overview: this machine, with self as the session
// switchboard runs in. newFromConfig adds the configured hosts; a guest's overview replaces it
// with the guest's view of this machine. hosts are the names of the other hosts. Swappable for
// tests.
var newRegistry = func(self string, hosts []string) registry {
	return registry{"": host.Local{Self: self}}
}

func (r registry) lookup(name string) (host.Host, error) {
	if h, ok := r[name]; ok {
		return h, nil
	}
	return nil, fmt.Errorf("unknown host %q", name)
}

// onHost looks up the host name in reg and calls f with it. It runs inside the commands of the model,
// never inside Update.
func onHost[T any](reg registry, name string, f func(host.Host) (T, error)) (T, error) {
	h, err := reg.lookup(name)
	if err != nil {
		var zero T
		return zero, err
	}
	return f(h)
}

// doOnHost is onHost for calls that return nothing but an error.
func doOnHost(reg registry, name string, f func(host.Host) error) error {
	_, err := onHost(reg, name, func(h host.Host) (struct{}, error) { return struct{}{}, f(h) })
	return err
}

// markUsedCmd tells hostName that session was just attached to and worked in by hand, so Sort
// can show it as the one last worked on; a problem is dropped silently, since this is
// bookkeeping, not something to show as an error to the user.
func markUsedCmd(reg registry, hostName, session string) tea.Cmd {
	return func() tea.Msg {
		doOnHost(reg, hostName, func(h host.Host) error { return h.MarkUsed(session) })
		return nil
	}
}

// refreshAll starts reading the hosts whose list is not being read already.
func (m *Model) refreshAll() tea.Cmd {
	var cmds []tea.Cmd
	for _, h := range m.hosts {
		if !m.refreshing[h] {
			m.refreshing[h] = true
			cmds = append(cmds, m.refreshCmd(h))
		}
	}
	return tea.Batch(cmds...)
}

// merge rebuilds the list of all sessions from the lists of the hosts.
func (m *Model) merge() {
	m.all = m.all[:0:0]
	for _, h := range m.hosts {
		m.all = append(m.all, m.byHost[h]...)
	}
	sessions.Sort(m.all, m.groupByHost)
	if !m.groupByHost {
		// Team members become contiguous, as an exception to the age order within their rank;
		// group_by_host keeps its own order instead and only gets the lanes, not the regrouping.
		m.all = groupByTeam(m.all, m.teams)
	}
	m.overlap = findOverlaps(m.all, m.shortLabel)
}

// alerts reports whether an agent in the new list of a host started to wait or finished its turn
// since the old list, as far as n wants to hear about it. A finished turn only counts when the
// agent reported it, so that a screen that briefly looks idle does not ring.
func alerts(old, new []sessions.Info, n config.Notify) bool {
	before := map[string]state.Status{}
	for _, s := range old {
		before[s.Key()] = s.Status
	}
	for _, s := range new {
		prev, ok := before[s.Key()]
		if !ok || !s.IsAgent() {
			continue
		}
		if s.Status == state.StatusWaiting && prev != state.StatusWaiting && n.Alerts(config.AlertWaiting) {
			return true
		}
		reported := s.Agent != nil && alert.TurnEnded(s.Agent.Event)
		if s.Status == state.StatusIdle && (prev == state.StatusWorking || prev == state.StatusWaiting) && reported &&
			n.Alerts(config.AlertDone) {
			return true
		}
	}
	return false
}

// isSelf reports whether s is the session the overview runs in.
func (m Model) isSelf(s sessions.Info) bool {
	return m.self != "" && s.Host == "" && state.SameSession(s.ID, m.self)
}

func (m Model) refreshCmd(hostName string) tea.Cmd {
	reg := m.reg
	return func() tea.Msg {
		list, err := onHost(reg, hostName, host.Host.List)
		infos := list.Sessions
		msg := sessionsMsg{host: hostName, infos: infos, warn: list.Warn, err: err}
		if h, lookupErr := reg.lookup(hostName); lookupErr == nil {
			if g, ok := h.(*guests.Host); ok {
				msg.access = make(map[string]guests.Access, len(infos))
				for _, info := range infos {
					msg.access[info.ID] = g.Access(info.ID)
				}
			}
			if u, ok := h.(interface{ User() string }); ok {
				msg.user = u.User()
			}
		}
		return msg
	}
}
