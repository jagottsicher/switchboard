package tui

import (
	"errors"
	"slices"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/sessions"
	"github.com/jagottsicher/switchboard/internal/state"
	"github.com/jagottsicher/switchboard/internal/talk"
)

// teamsModel is an overview with real team files of its own, and three sessions.
func teamsModel(t *testing.T, teams ...talk.Team) Model {
	t.Helper()
	setup(t)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	orig := talk.ListSessions
	t.Cleanup(func() { talk.ListSessions = orig })
	talk.ListSessions = func() ([]screen.Session, error) { return nil, nil }
	if err := talk.EditTeams(func(x *talk.Teams) error { x.Teams = teams; return nil }); err != nil {
		t.Fatal(err)
	}
	m := New("", "box")
	m, _ = update(t, m, tea.WindowSizeMsg{Width: 140, Height: 30})
	remote := agent("4.db", state.StatusIdle, "")
	remote.Host = "box"
	m, _ = update(t, m, sessionsMsg{infos: append(infosByID("3.api-v2"), agent("1.api", state.StatusIdle, ""), agent("2.web", state.StatusWorking, ""))})
	m.byHost["box"] = append(m.byHost["box"], remote)
	return poll(t, m)
}

// poll reads the teams again, as the overview does every two seconds.
func poll(t *testing.T, m Model) Model {
	t.Helper()
	m, _ = update(t, m, m.onlineCmd()())
	m.merge()
	m.applyView()
	return m
}

// press sends keys one after the other and runs the edits they start.
func press(t *testing.T, m Model, keys ...string) Model {
	t.Helper()
	for _, k := range keys {
		var cmd tea.Cmd
		m, cmd = update(t, m, key(k))
		if cmd != nil && m.teamsPane.busy {
			m, _ = update(t, m, cmd())
		}
	}
	return m
}

func members(t *testing.T, team string) string {
	t.Helper()
	x, err := talk.CurrentTeams()
	if err != nil {
		t.Fatal(err)
	}
	if x.Find(team) == nil {
		return "no team"
	}
	return strings.Join(x.Find(team).Members, " ")
}

func shows(t *testing.T, m Model, want ...string) {
	t.Helper()
	v := ansi.Strip(m.View())
	for _, w := range want {
		if absent, ok := strings.CutPrefix(w, "!"); ok == strings.Contains(v, strings.TrimPrefix(w, "!")) {
			t.Errorf("%q in or missing from:\n%s", absent, v)
		}
	}
	if n := strings.Count(v, "\n") + 1; n != m.height {
		t.Errorf("%d lines in a terminal of %d", n, m.height)
	}
	for _, l := range strings.Split(v, "\n") {
		if ansi.StringWidth(l) > m.width {
			t.Errorf("line wider than %d: %q", m.width, l)
		}
	}
}

func TestLegendOfTeams(t *testing.T) {
	m := teamsModel(t)
	shows(t, m, "!teams (t)")
	m = teamsModel(t, talk.Team{Name: "shop", Members: []string{"api"}, Allow: "talk"},
		talk.Team{Name: "operations", Members: []string{"web"}, Allow: "see"}, talk.Team{Name: "lab", Allow: "see"})
	shows(t, m, "teams (t)  shop   operations   lab ", "t teams")
	m, _ = update(t, m, tea.WindowSizeMsg{Width: 30, Height: 30})
	shows(t, m, "teams (t)  shop  +2", "!operations")
	m, _ = update(t, m, tea.WindowSizeMsg{Width: 140, Height: legendMinHeight - 1})
	shows(t, m, "!lab") // the title of the session view still names its own team
	m, _ = update(t, m, tea.WindowSizeMsg{Width: 140, Height: legendMinHeight})
	shows(t, m, "lab")
	m.chat.open = true
	shows(t, m, "lab")
	m.chat.open = false
	m.guest = &Guest{Name: "anna"}
	if m.legendRows() != 0 {
		t.Error("a guest sees the teams")
	}
	if m = press(t, m, "t"); m.mode != modeList {
		t.Error("a guest opened the teams")
	}
}

func TestChangeMembers(t *testing.T) {
	m := teamsModel(t, talk.Team{Name: "shop", Members: []string{"api", "api-*", "offline"}, Allow: "talk"},
		talk.Team{Name: "ops", Members: []string{"web"}, Allow: "see"})
	pick := func(key string) {
		t.Helper()
		m.teamsPane.cursor = key
		if !slices.ContainsFunc(m.teamRows(), func(r teamRow) bool { return r.key == key }) {
			t.Fatalf("no row %q in %+v", key, m.teamRows())
		}
	}
	// It opens on the selected session and its team, also for a session the list hides.
	m.selected = "2.web"
	m.applyView()
	m = press(t, m, "t")
	shows(t, m, "team  ops  2/2", "› [x] 2.web", "[ ] 1.api", "in shop", "[ ] box:4.db", "space add/remove")
	m.agentsOnly = true
	m.applyView()
	m = press(t, m, "tab")
	shows(t, m, "team  shop  1/2", "[x] 1.api", "[x] 3.api-v2", "via api-*", "[x] offline", "not in the list", "matches 1 of")

	pick("2.web")
	m = press(t, m, " ")
	pick("box:4.db")
	m = press(t, m, " ")
	if got := members(t, "shop"); got != "api api-* offline web box:db" {
		t.Errorf("added: %s", got)
	}
	shows(t, m, "[x] 2.web", "[x] box:4.db", "added box:4.db to shop")
	m = press(t, m, " ")
	pick("1.api")
	m = press(t, m, " ")
	if got := members(t, "shop"); got != "api-* offline web" {
		t.Errorf("removed: %s", got)
	}

	// A session that is in the team by a pattern stays: the pattern has a row of its own.
	pick("3.api-v2")
	m = press(t, m, " ")
	if got := members(t, "shop"); got != "api-* offline web" || !m.statusErr || !strings.Contains(m.status, "through api-*") {
		t.Errorf("%s, status %q", got, m.status)
	}
	// Members without a session come back with the same key.
	for _, e := range []string{"api-*", "offline"} {
		pick("member " + e)
		m = press(t, m, " ")
		if got := members(t, "shop"); strings.Contains(got, e) {
			t.Errorf("%s not removed: %s", e, got)
		}
		shows(t, m, "[ ] "+e)
		m = press(t, m, " ")
		if got := members(t, "shop"); !strings.HasSuffix(got, e) {
			t.Errorf("%s not back: %s", e, got)
		}
	}

	// A change from elsewhere survives, and teams read before an edit do not undo it on screen.
	if err := talk.EditTeams(func(x *talk.Teams) error { x.Find("shop").Add("elsewhere"); return nil }); err != nil {
		t.Fatal(err)
	}
	stale := m.onlineCmd()()
	pick("1.api")
	m = press(t, m, " ")
	m, _ = update(t, m, stale)
	shows(t, m, "[x] 1.api", "[x] elsewhere")

	// While an edit runs, another one would work on what is about to change.
	m, _ = update(t, m, key(" "))
	if _, cmd := update(t, m, key(" ")); cmd != nil {
		t.Error("two edits at once")
	}
}

func TestRenameTeamInOverview(t *testing.T) {
	m := teamsModel(t, talk.Team{Name: "shop", Members: []string{"api"}, Allow: "talk"}, talk.Team{Name: "ops", Allow: "see"})
	color := m.teams.Colors()["shop"]
	m = press(t, m, "t", "r")
	shows(t, m, "New name of team shop: shop")
	for name, want := range map[string]string{"ops": "already a team", "Big Shop": "lower-case"} {
		m.input.SetValue(name)
		m = press(t, m, "enter")
		if m.mode != modeTeamName || m.input.Value() != name {
			t.Errorf("%s: mode %v, input %q", name, m.mode, m.input.Value())
		}
		shows(t, m, want)
	}
	m.input.SetValue("store")
	m = press(t, m, "enter")
	shows(t, m, "team  store  1/2", "renamed shop to store")
	if members(t, "store") != "api" || members(t, "shop") != "no team" || m.teams.Colors()["store"] != color {
		t.Errorf("teams %+v", m.teams)
	}

	// Meanwhile renamed elsewhere: the name typed here does not go to another team.
	m = press(t, m, "r")
	if _, err := talk.RenameTeam("store", "market"); err != nil {
		t.Fatal(err)
	}
	m = poll(t, m)
	m.input.SetValue("mine")
	m = press(t, m, "enter")
	if m.mode != modeTeamName || members(t, "market") != "api" || members(t, "mine") != "no team" {
		t.Errorf("mode %v, teams %+v", m.mode, m.teams)
	}
	m = press(t, m, "esc")
	shows(t, m, "team  market  1/2", "no team store anymore")
	m = press(t, m, "esc")
	if m.mode != modeList {
		t.Errorf("mode %v", m.mode)
	}
}

func TestTeamsPaneWithoutTeams(t *testing.T) {
	m := teamsModel(t)
	m = press(t, m, "t", " ", "r", "i", "tab", "j", "c", "d")
	shows(t, m, "n creates one", "n new", "!r rename")
	orig := loadOverviewTeams
	t.Cleanup(func() { loadOverviewTeams = orig })
	loadOverviewTeams = func() (*talk.Teams, error) { return nil, errors.New("line 3 is broken") }
	m = poll(t, m)
	shows(t, m, "cannot be read: line 3 is broken", "!creates one")

	// Keys typed ahead in one burst do not change a team that was not on the screen yet.
	loadOverviewTeams = orig
	m = teamsModel(t, talk.Team{Name: "shop", Members: []string{"api"}, Allow: "talk"})
	m, _ = update(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("t ")})
	if m.mode != modeTeams || m.teamsPane.busy || members(t, "shop") != "api" {
		t.Errorf("mode %v, members %s", m.mode, members(t, "shop"))
	}
}

func TestCreateRecolorAndDeleteTeam(t *testing.T) {
	m := teamsModel(t)
	m.selected = "1.api"
	m.applyView()
	m = press(t, m, "t", "n")
	shows(t, m, "Name of the new team:")
	m.input.SetValue("Shop")
	m = press(t, m, "enter")
	if m.mode != modeTeamName || m.input.Value() != "Shop" {
		t.Errorf("after a bad name: mode %v, input %q", m.mode, m.input.Value())
	}
	m.input.SetValue("shop")
	m = press(t, m, "enter", " ")
	if text, _ := talk.LoadInstructions("shop"); members(t, "shop") != "api" || !strings.Contains(text, "TEAM TASKS") {
		t.Errorf("members %s, instructions %q", members(t, "shop"), text)
	}
	m = press(t, m, "n")
	m.input.SetValue("shop")
	m = press(t, m, "enter")
	shows(t, m, "already a team")
	m.input.SetValue("ops")
	m = press(t, m, "enter")
	shows(t, m, "team  ops  2/2", "created team ops")

	// Every color once around, and one step back.
	before := m.teams.Colors()
	shared := false
	for range talk.ColorNames {
		m = press(t, m, "c")
		shared = shared || strings.HasSuffix(m.status, ", like shop")
	}
	if got := m.teams.Colors(); got["ops"] != before["ops"] || got["shop"] != before["shop"] || !shared {
		t.Errorf("colors %v, before %v, shared %v", got, before, shared)
	}
	m = press(t, m, "c")
	if m.teams.Colors()["ops"] == before["ops"] {
		t.Error("the color did not change")
	}
	if m = press(t, m, "C"); m.teams.Colors()["ops"] != before["ops"] {
		t.Error("C does not go back")
	}

	// Deleting needs a key of its own.
	m = press(t, m, "tab")
	m, _ = update(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("dy")})
	shows(t, m, "Delete team shop and its instructions: y deletes (other key cancels)")
	m = press(t, m, "x")
	if m.mode != modeTeams || members(t, "shop") != "api" {
		t.Errorf("mode %v, shop: %s", m.mode, members(t, "shop"))
	}
	m = press(t, m, "d", "y")
	if text, _ := talk.LoadInstructions("shop"); members(t, "shop") != "no team" || text != "" || m.statusErr {
		t.Errorf("shop: %s, instructions %q, status %q", members(t, "shop"), text, m.status)
	}
	shows(t, m, "team  ops ", "deleted team shop")
	m = press(t, m, "d", "y")
	shows(t, m, "n creates one", "!teams (t)")
}

func TestAgentsThatCannotBeWoken(t *testing.T) {
	m := teamsModel(t, talk.Team{Name: "shop", Members: []string{"api"}, Allow: "talk"})
	api := agent("1.api", state.StatusIdle, "waiting for input")
	api.Reach = &talk.Reach{Deaf: true}
	m, _ = update(t, m, sessionsMsg{infos: []sessions.Info{api}})
	m.selected = "1.api"
	m.applyView()
	shows(t, m, "waiting for input", "· cannot be woken")
	api.Reach = &talk.Reach{Deaf: true, Unread: 3}
	m, _ = update(t, m, sessionsMsg{infos: []sessions.Info{api}})
	shows(t, m, "3 unread, cannot be woken; needs a prompt", "!waiting for input")
}
