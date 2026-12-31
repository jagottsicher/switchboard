// Package tui is the interactive overview of switchboard: a list of all screen sessions with
// the status of their agents, a live view of the selected session, sending text, answering
// dialogs, and attaching with screen -x.
package tui

import (
	"os"
	"sync/atomic"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jagottsicher/switchboard/internal/chat"
	"github.com/jagottsicher/switchboard/internal/config"
	"github.com/jagottsicher/switchboard/internal/host"
	"github.com/jagottsicher/switchboard/internal/mux"
	"github.com/jagottsicher/switchboard/internal/relay"
	"github.com/jagottsicher/switchboard/internal/state"
	"github.com/jagottsicher/switchboard/internal/talk"
)

// loadConfig is swappable for tests.
var loadConfig = config.Load

// saveProxy is swappable for tests.
var saveProxy = config.SetStartProxy

// Run starts the overview on the terminal with this machine and the configured hosts, and
// returns when the user quits.
func Run() error {
	m, hosts := newFromConfig(mux.Own(os.Getenv))
	for _, h := range append(hosts, m.relayOnlyHosts...) {
		defer h.Close()
	}
	_, err := tea.NewProgram(m, tea.WithAltScreen()).Run()
	return err
}

// ownerChat offers the owner the chat of this machine as configured in cfg: under its name, or
// the login name if it has none, and with its retention. Without a state directory, there is no
// chat.
func (m *Model) ownerChat(cfg config.Chat) {
	if store, err := chat.Open(""); err == nil {
		store.SetRetention(cfg.Keep, cfg.KeepFor())
		m.SetChat(store, chat.OwnerName(cfg.Name), chat.RoleOwner, "")
	}
}

// observeInBackground lets this machine record its sessions for restore in the background, as the
// overview lists them again and again, see host.Local.ObserveInBackground.
func (m *Model) observeInBackground() {
	if l, ok := m.reg[""].(host.Local); ok {
		l.ObserveInBackground = true
		m.reg[""] = l
	}
}

// newFromConfig returns the model for this machine and the configured hosts and registers the
// hosts. A configuration that cannot be read leaves only this machine, with the error in the
// status line, so a typo in the file never keeps the overview from starting.
func newFromConfig(self string) (Model, []host.Host) {
	cfg, err := loadConfig()
	if err != nil {
		m := New(self)
		m.observeInBackground()
		m.ownerChat(config.Chat{})
		m.setStatus(err.Error(), true)
		return m, nil
	}
	hosts := host.FromConfig(cfg)
	var names []string
	for _, h := range hosts {
		names = append(names, h.Name())
	}
	m := New(self, names...)
	m.observeInBackground()
	for _, h := range hosts {
		m.reg[h.Name()] = h
	}
	m.ownerChat(cfg.Chat)
	m.notify = cfg.Notify
	m.start.command = cfg.Start.Command
	m.start.profiles = cfg.Start.Profiles
	m.start.proxy, m.start.codexProxy, m.start.tokenHeader = cfg.Start.Proxy, cfg.Start.CodexProxy, cfg.Start.ProxyTokenHeader
	if wd, err := os.Getwd(); err == nil {
		m.start.dir = wd
	}
	m.colors = cfg.Overview.ColorsOn()
	m.groupByHost = cfg.Overview.GroupByHostOn()
	// Relay-only hosts take part in the relay but are not shown.
	relayOnly := host.RelayOnlyFromConfig(cfg)
	if cfg.Talk.RelayOn() && len(hosts)+len(relayOnly) > 0 {
		if dir, err := state.DefaultDir(); err == nil {
			if store, err := talk.Open(dir); err == nil {
				var named []relay.NamedHost
				for _, h := range append(append([]host.Host{}, hosts...), relayOnly...) {
					named = append(named, relay.NamedHost{Name: h.Name(), Host: h})
				}
				m.relayOnlyHosts = relayOnly
				m.relay = relay.New(relay.Name(cfg.Talk.Name), relay.Local{Machine: m.reg[""], Store: store}, named,
					func() (*talk.Teams, error) {
						p, err := talk.TeamsPath()
						if err != nil {
							return nil, err
						}
						return talk.LoadTeams(p)
					})
				m.relayStore = store
				m.relayBusy = &atomic.Bool{}
			}
		}
	}
	return m, hosts
}
