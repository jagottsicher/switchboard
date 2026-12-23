package tui

import (
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/jagottsicher/switchboard/internal/answer"
	"github.com/jagottsicher/switchboard/internal/config"
	"github.com/jagottsicher/switchboard/internal/host"
	"github.com/jagottsicher/switchboard/internal/relay"
	"github.com/jagottsicher/switchboard/internal/sessions"
	"github.com/jagottsicher/switchboard/internal/state"
	"github.com/jagottsicher/switchboard/internal/talk"
)

func on(hostName string, s sessions.Info) sessions.Info {
	s.Host = hostName
	return s
}

func twoHosts(t *testing.T, self string) Model {
	t.Helper()
	m, _ := update(t, New(self, "box"), tea.WindowSizeMsg{Width: 100, Height: 20})
	m, _ = update(t, m, sessionsMsg{infos: []sessions.Info{agent("1.here", state.StatusIdle, "")}})
	m, _ = update(t, m, sessionsMsg{host: "box", infos: []sessions.Info{
		on("box", waiting("1.here", bashOptions...)),
	}})
	return m
}

func TestSessionsOfAllHostsAreMerged(t *testing.T) {
	setup(t)
	m := twoHosts(t, "1.here")
	if len(m.visible) != 2 || m.visible[0].Key() != "box:1.here" || m.visible[1].Key() != "1.here" {
		t.Fatalf("visible = %v, %v", m.visible[0].Key(), m.visible[1].Key())
	}
	view := ansi.Strip(m.View())
	if !strings.Contains(view, "box:1.here") || !strings.Contains(view, "1.here (here)") {
		t.Errorf("view:\n%s", view)
	}
	// The remote session has the same ID as the overview's own session, but it is not it.
	if m.isSelf(m.visible[0]) || !m.isSelf(m.visible[1]) {
		t.Error("self is not limited to this machine")
	}
}

func TestCallsGoToTheSessionsHost(t *testing.T) {
	f := setup(t)
	var calls []string
	f.hardcopy = func(hostName, id string, window int) ([]string, error) {
		calls = append(calls, "peek "+hostName+":"+id)
		return nil, nil
	}
	f.stuff = func(hostName, id string, window int, text string, enter bool) error {
		calls = append(calls, "send "+hostName+":"+id+" "+text)
		return nil
	}
	f.readDialog = func(hostName, id string, window int) (answer.Dialog, error) {
		calls = append(calls, "read "+hostName+":"+id)
		return answer.Dialog{Options: bashOptions, Fingerprint: "fp"}, nil
	}
	f.sendChoice = func(hostName, id string, window, n int, label, fp string) error {
		calls = append(calls, "choose "+hostName+":"+id+" "+label)
		return nil
	}
	m := twoHosts(t, "")
	m, _ = update(t, m, key("g"))
	if m.selected != "box:1.here" {
		t.Fatalf("selected = %q", m.selected)
	}
	m, cmd := update(t, m, peekStartMsg{seq: m.peek.seq})
	m, _ = update(t, m, cmd())
	m, _ = update(t, m, key("s"))
	m = typeText(t, m, "hi")
	m, cmd = update(t, m, key("enter"))
	cmd()
	m, cmd = update(t, m, key("4"))
	m, _ = update(t, m, cmd())
	_, cmd = update(t, m, key("y"))
	cmd()
	// Sending reads the screen first, so that a dialog that opened meanwhile is not answered.
	want := []string{"peek box:1.here", "peek box:1.here", "send box:1.here hi", "read box:1.here", "choose box:1.here No"}
	if strings.Join(calls, "|") != strings.Join(want, "|") {
		t.Errorf("calls = %q", calls)
	}
}

func TestOfflineHost(t *testing.T) {
	setup(t)
	m := twoHosts(t, "")
	offline := errors.New("box: host is offline: connection refused")
	m, _ = update(t, m, sessionsMsg{host: "box", err: offline})
	if len(m.visible) != 1 || m.visible[0].Key() != "1.here" {
		t.Errorf("sessions of the offline host are still listed")
	}
	if !strings.Contains(ansi.Strip(m.titleLine()), "box offline") || !strings.Contains(m.status, "connection refused") {
		t.Errorf("title %q, status %q", ansi.Strip(m.titleLine()), m.status)
	}
	if m.listErr != nil {
		t.Error("an offline host counts as a local error")
	}
	m, _ = update(t, m, sessionsMsg{host: "box", infos: []sessions.Info{on("box", agent("2.x", state.StatusIdle, ""))}})
	if strings.Contains(ansi.Strip(m.titleLine()), "offline") || len(m.visible) != 2 {
		t.Error("host did not come back")
	}
}

func TestRefreshSkipsHostsStillReading(t *testing.T) {
	f := setup(t)
	var asked []string
	f.list = func(hostName string) (sessions.Listing, error) {
		asked = append(asked, hostName)
		return sessions.Listing{}, nil
	}
	m := New("", "box", "lab")
	m.refreshing["box"] = true
	collectMsgs(m.refreshAll())
	if strings.Join(asked, ",") != ",lab" && strings.Join(asked, ",") != "lab," {
		t.Errorf("asked %q, want this machine and lab", asked)
	}
}

func TestBrokenConfigKeepsTheLocalOverview(t *testing.T) {
	orig := loadConfig
	t.Cleanup(func() { loadConfig = orig })
	loadConfig = func() (config.Config, error) {
		return config.Config{}, errors.New("config.toml: unknown setting host.binery")
	}
	m, hosts := newFromConfig("")
	if len(hosts) != 0 || len(m.hosts) != 1 || m.hosts[0] != "" {
		t.Errorf("hosts = %v, model hosts = %q", hosts, m.hosts)
	}
	if !m.statusErr || !strings.Contains(m.status, "binery") {
		t.Errorf("status = %q", m.status)
	}
}

// TestSavedProxyIsOffered: the proxy in the configuration file reaches the proxied profiles.
func TestSavedProxyIsOffered(t *testing.T) {
	orig := loadConfig
	t.Cleanup(func() { loadConfig = orig })
	loadConfig = func() (config.Config, error) {
		return config.Config{Start: config.Start{
			Proxy:    "http://127.0.0.1:9999",
			Profiles: []config.Profile{{Name: "new proxied", Command: "claude", Proxied: true}},
		}}, nil
	}
	m, _ := newFromConfig("")
	if got, want := m.profiles()[0].Line(), "ANTHROPIC_BASE_URL=http://127.0.0.1:9999 claude"; got != want {
		t.Errorf("line = %q, want %q", got, want)
	}
}

func TestRelayOnlyHostsOnlyRelay(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	orig := loadConfig
	t.Cleanup(func() { loadConfig = orig })
	loadConfig = func() (config.Config, error) {
		return config.Config{Hosts: []config.Host{{Name: "bob", RelayOnly: true}}}, nil
	}
	m, hosts := newFromConfig("")
	if len(hosts) != 0 || len(m.hosts) != 1 || m.reg["bob"] != nil {
		t.Errorf("shown hosts %v, model hosts %q", hosts, m.hosts)
	}
	if m.relay == nil {
		t.Fatal("no relay with only a relay-only host")
	}
	var names []string
	for _, h := range m.relay.Hosts {
		names = append(names, h.Name)
	}
	if len(names) != 2 || names[1] != "bob" {
		t.Errorf("relay hosts %q", names)
	}
	for _, h := range m.relayOnlyHosts {
		h.Close()
	}
}

func TestConfiguredHostsAreRegistered(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	orig := loadConfig
	t.Cleanup(func() {
		loadConfig = orig
	})
	loadConfig = func() (config.Config, error) {
		return config.Config{Hosts: []config.Host{{Name: "box"}}}, nil
	}
	m, hosts := newFromConfig("")
	if len(hosts) != 1 || strings.Join(m.hosts, ",") != ",box" {
		t.Fatalf("hosts = %v, model hosts = %q", hosts, m.hosts)
	}
	if h, err := m.reg.lookup("box"); err != nil || h.Name() != "box" {
		t.Errorf("lookup(box) = %v, %v", h, err)
	}
}

// TestOverviewObservesInBackground: the overview lists again and again, so this machine records
// its sessions for restore in the background, with or without a readable configuration, and the
// relay uses the same host.
func TestOverviewObservesInBackground(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	orig := loadConfig
	t.Cleanup(func() { loadConfig = orig })
	for _, cfgErr := range []error{nil, errors.New("config.toml: broken")} {
		loadConfig = func() (config.Config, error) {
			return config.Config{Hosts: []config.Host{{Name: "bob", RelayOnly: true}}}, cfgErr
		}
		m, _ := newFromConfig("7.self")
		l, ok := m.reg[""].(host.Local)
		if !ok || !l.ObserveInBackground || l.Self != "7.self" {
			t.Errorf("config error %v: this machine is %#v", cfgErr, m.reg[""])
		}
		if m.relay != nil {
			if rl, ok := m.relay.Hosts[0].Endpoint.(relay.Local); !ok || rl.Machine != m.reg[""] {
				t.Errorf("the relay does not use the overview's host: %#v", m.relay.Hosts[0].Endpoint)
			}
		}
		for _, h := range m.relayOnlyHosts {
			h.Close()
		}
	}
}

func TestOverviewRelaysWithHosts(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	orig, origRun := loadConfig, runRelay
	t.Cleanup(func() {
		loadConfig, runRelay = orig, origRun
	})
	loadConfig = func() (config.Config, error) {
		return config.Config{Hosts: []config.Host{{Name: "box"}}}, nil
	}
	runs := make(chan struct{}, 4)
	release := make(chan struct{})
	runRelay = func(*relay.Relay, *talk.Store) { runs <- struct{}{}; <-release }
	m, _ := newFromConfig("")
	if m.relay == nil || len(m.relay.Hosts) != 2 || m.relay.Hosts[1].Name != "box" {
		t.Fatalf("relay %+v", m.relay)
	}
	cmd := m.relayCmd()
	if cmd == nil {
		t.Fatal("no relay cycle")
	}
	go cmd()
	<-runs
	if m.relayCmd() != nil {
		t.Error("a second cycle started while one runs")
	}
	close(release)

	off := false
	loadConfig = func() (config.Config, error) {
		return config.Config{Hosts: []config.Host{{Name: "box"}}, Talk: config.Talk{Relay: &off}}, nil
	}
	if m, _ := newFromConfig(""); m.relay != nil {
		t.Error("relay = false still relays")
	}
}
