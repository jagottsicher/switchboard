package tui

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/jagottsicher/switchboard/internal/conffile"
	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/sessions"
	"github.com/jagottsicher/switchboard/internal/talk"
	"github.com/jagottsicher/switchboard/internal/teamcolor"
)

// The teams pane, opened with t, shows the members of one team in the lower part of the overview
// and changes them. Teams are also created, renamed, recolored and deleted there; what members may
// do and whether they are woken is set with switchboard team.

// legendMinHeight is the height of the terminal from which the legend of the teams is shown; in a
// lower one, its line is worth more to the list.
const legendMinHeight = 12

// teamsPane is the state of the teams pane.
type teamsPane struct {
	team   string // name of the team shown; an index would point elsewhere once the file changes
	cursor string // key of the row, see teamRow
	// removed are the members taken out since the pane was opened that have no session to stand
	// for them, by team. They stay as rows, so that the same key brings them back.
	removed map[string][]string
	busy    bool // an edit runs; the next one has to see its result
	naming  bool // the name typed is that of a new team, not a new name for this one
}

// teamRow is a row of the teams pane: a session, or a member of the team that is a pattern or
// names no session in the list.
type teamRow struct {
	key      string
	label    string
	note     string
	session  sessions.Info // empty for a row that is only a member
	member   string        // the member as written, for a row without a session
	in       bool
	own      []string // the members that name just this session
	patterns []string // the patterns that cover it
}

// teamsEditedMsg is the result of an edit of the teams.
type teamsEditedMsg struct {
	teams    *talk.Teams
	teamsErr error
	err      error  // the edit failed
	done     string // what it did, for the footer
	team     string // the team to show from now on
	renamed  string // the old name, if it was renamed
	named    bool   // the edit was a name typed in modeTeamName
}

// setTeams takes over teams that were just read.
func (m *Model) setTeams(t *talk.Teams, err error) {
	m.teams, m.teamsErr = t, err
	m.clampOffset() // the legend may have come or gone
}

// teamAddr is the address of s as teams use it.
func teamAddr(s sessions.Info) string {
	if s.Host != "" {
		return s.Host + ":" + s.ID
	}
	return s.ID
}

// teamBadges renders the names of teams on their colors.
func (m Model) teamBadges(names []string) string {
	colors := teamcolor.Colors(m.teams)
	badges := make([]string, len(names))
	for i, n := range names {
		badges[i] = teamcolor.Badge(colors[n], " "+n+" ")
	}
	return strings.Join(badges, " ")
}

// legendRows is the number of lines the legend of the teams takes.
func (m Model) legendRows() int {
	if m.guest != nil || m.teams == nil || len(m.teams.Teams) == 0 || m.height < legendMinHeight {
		return 0
	}
	return 1
}

// legend names all teams in the colors of their lanes. Teams that do not fit are counted.
func (m Model) legend() string {
	line := styleDim.Render("teams (t)")
	for i, team := range m.teams.Teams {
		badge := " " + m.teamBadges([]string{team.Name})
		rest := len(m.teams.Teams) - i
		more := styleDim.Render(fmt.Sprintf(" +%d", rest))
		room := m.width - ansi.StringWidth(line)
		if rest > 1 {
			room -= ansi.StringWidth(more)
		}
		if ansi.StringWidth(badge) > room {
			line += more
			break
		}
		line += badge
	}
	return fit(line, m.width)
}

// openTeams opens the teams pane on the team of the selected session, with the cursor on it.
func (m Model) openTeams() Model {
	if m.guest != nil {
		return m
	}
	m.mode = modeTeams
	m.teamsPane = teamsPane{removed: map[string][]string{}, busy: m.teamsPane.busy}
	m.setStatus("", false)
	if s, ok := m.current(); ok {
		m.teamsPane.cursor = s.Key()
		if names := m.teamsOf(s); len(names) > 0 {
			m.teamsPane.team = names[0]
		}
	}
	m.settleTeam()
	return m
}

// settleTeam makes the pane show a team that exists. While a new name is typed, the team stays:
// the name must not go to another team.
func (m *Model) settleTeam() {
	if m.mode != modeTeams || m.teams == nil || m.teams.Find(m.teamsPane.team) != nil {
		return
	}
	if m.teamsPane.team != "" {
		m.setStatus("There is no team "+m.teamsPane.team+" anymore.", true)
	}
	m.teamsPane.team = ""
	if len(m.teams.Teams) > 0 {
		m.teamsPane.team = m.teams.Teams[0].Name
	}
}

// paneTeam is the team the pane shows, or nil.
func (m Model) paneTeam() *talk.Team {
	if m.teams == nil {
		return nil
	}
	return m.teams.Find(m.teamsPane.team)
}

// teamRows are the rows of the pane: all sessions by name, whatever the list is filtered to, and
// then the members that are patterns or have no session in the list.
func (m Model) teamRows() []teamRow {
	team := m.paneTeam()
	if team == nil {
		return nil
	}
	var rows []teamRow
	named := map[string]bool{}
	covers := map[string]int{}
	for _, s := range m.all {
		if s.State == screen.StateDead {
			continue
		}
		own, patterns := m.teams.Entries(*team, teamAddr(s))
		for _, e := range own {
			named[e] = true
		}
		for _, p := range patterns {
			covers[p]++
		}
		r := teamRow{key: s.Key(), label: m.sessionLabel(s), session: s, in: len(own)+len(patterns) > 0, own: own, patterns: patterns}
		if len(patterns) > 0 {
			r.note = "via " + strings.Join(patterns, ", ")
		} else if others := slices.DeleteFunc(m.teamsOf(s), func(n string) bool { return n == team.Name }); !r.in && len(others) > 0 {
			r.note = "in " + strings.Join(others, ", ")
		}
		rows = append(rows, r)
	}
	slices.SortStableFunc(rows, func(a, b teamRow) int {
		return cmp.Or(cmp.Compare(a.session.Host, b.session.Host),
			cmp.Compare(conffile.SessionName(a.session.ID), conffile.SessionName(b.session.ID)),
			cmp.Compare(a.session.ID, b.session.ID))
	})
	entry := func(e string, in bool) {
		note := "not in the list of sessions"
		if n := covers[e]; n > 0 {
			note = fmt.Sprintf("pattern, matches %d of the sessions above", n)
		} else if strings.ContainsAny(e, "*?[") {
			note = "pattern"
		}
		rows = append(rows, teamRow{key: "member " + e, label: e, note: note, member: e, in: in})
	}
	for _, e := range team.Members {
		if !named[e] {
			entry(e, true)
		}
	}
	for _, e := range m.teamsPane.removed[team.Name] {
		if !named[e] && !slices.Contains(team.Members, e) {
			entry(e, false)
		}
	}
	return rows
}

func (m Model) teamCursor(rows []teamRow) int {
	return max(slices.IndexFunc(rows, func(r teamRow) bool { return r.key == m.teamsPane.cursor }), 0)
}

func (m Model) updateTeams(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	rows := m.teamRows()
	at := m.teamCursor(rows)
	move := func(to int) {
		if len(rows) > 0 {
			m.teamsPane.cursor = rows[min(max(to, 0), len(rows)-1)].key
		}
	}
	_, page := m.layout()
	page = max(page-2, 1)
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "esc", "q", "t":
		m.mode = modeList
		m.setStatus("", false)
	case "up", "k":
		move(at - 1)
	case "down", "j":
		move(at + 1)
	case "pgup":
		move(at - page)
	case "pgdown":
		move(at + page)
	case "home", "g":
		move(0)
	case "end", "G":
		move(len(rows) - 1)
	case "right", "l", "tab":
		m.switchTeam(1)
	case "left", "h", "shift+tab":
		m.switchTeam(-1)
	case " ":
		if len(rows) > 0 && !m.teamsPane.busy {
			m.teamsPane.cursor = rows[at].key
			return m.toggleMember(rows[at])
		}
	case "r":
		if m.paneTeam() != nil && !m.teamsPane.busy {
			return m.typeTeamName(m.teamsPane.team)
		}
	case "n":
		if m.teamsErr == nil && !m.teamsPane.busy {
			return m.typeTeamName("")
		}
	case "d":
		if m.paneTeam() != nil && !m.teamsPane.busy {
			m.mode = modeTeamDelete
			m.setStatus("", false)
		}
	case "c", "C":
		if m.paneTeam() != nil && !m.teamsPane.busy {
			step := 1
			if msg.String() == "C" {
				step = -1
			}
			return m.recolorTeam(step)
		}
	case "i":
		if m.paneTeam() != nil {
			return m, editTeamCmd(m.teamsPane.team, false)
		}
	}
	return m, nil
}

// typeTeamName asks for a new name of the team old, or for the name of a new team if old is "".
func (m Model) typeTeamName(old string) (tea.Model, tea.Cmd) {
	m.mode = modeTeamName
	m.teamsPane.naming = old == ""
	m.setStatus("", false)
	m.input.SetValue(old)
	m.input.CursorEnd()
	cmd := m.input.Focus()
	return m, cmd
}

// recolorTeam gives the team the next color and says which teams have the same one.
func (m Model) recolorTeam(step int) (tea.Model, tea.Cmd) {
	name := m.teamsPane.team
	return m.changeTeams(teamsEditedMsg{team: name}, func(result *teamsEditedMsg) error {
		color, err := talk.RecolorTeam(name, step)
		if err != nil {
			return err
		}
		result.done = "Color of " + name + ": " + color
		teams, err := loadOverviewTeams()
		if err != nil {
			return err
		}
		var same []string
		for n, c := range teams.Colors() {
			if c == color && n != name {
				same = append(same, n)
			}
		}
		if slices.Sort(same); len(same) > 0 {
			result.done += ", like " + strings.Join(same, ", ")
		}
		return nil
	})
}

// updateTeamDelete deletes the team on y; any other key keeps it.
func (m Model) updateTeamDelete(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	m.mode = modeTeams
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "y":
		name := m.teamsPane.team
		if m.teamsPane.busy {
			return m, nil
		}
		return m.changeTeams(teamsEditedMsg{done: "Deleted team " + name + "."},
			func(*teamsEditedMsg) error { return talk.DeleteTeam(name) })
	}
	m.settleTeam()
	return m, nil
}

func (m *Model) switchTeam(step int) {
	if m.teams == nil || len(m.teams.Teams) == 0 {
		return
	}
	n := len(m.teams.Teams)
	i := slices.IndexFunc(m.teams.Teams, func(t talk.Team) bool { return t.Name == m.teamsPane.team })
	m.teamsPane.team = m.teams.Teams[(i+step+n)%n].Name
	m.setStatus("", false)
}

// toggleMember adds what row stands for to the team, or removes it.
func (m Model) toggleMember(row teamRow) (tea.Model, tea.Cmd) {
	name := m.teamsPane.team
	if row.member != "" {
		if row.in {
			if !slices.Contains(m.teamsPane.removed[name], row.member) {
				m.teamsPane.removed[name] = append(m.teamsPane.removed[name], row.member)
			}
			return m.editMembers(name, "Removed "+row.member+" from "+name+".", func(t *talk.Team) { t.Remove(row.member) })
		}
		return m.editMembers(name, "Added "+row.member+" to "+name+".", func(t *talk.Team) { t.Add(row.member) })
	}
	switch {
	case len(row.own) > 0:
		done := "Removed " + row.label + " from " + name + "."
		if len(row.patterns) > 0 {
			done = fmt.Sprintf("%s stays in %s through %s; remove that row to take it out.", row.label, name, strings.Join(row.patterns, ", "))
		}
		return m.editMembers(name, done, func(t *talk.Team) { t.Remove(row.own...) })
	case row.in:
		m.setStatus(fmt.Sprintf("%s is in %s through %s, which may cover other sessions too; remove that row instead.",
			row.label, name, strings.Join(row.patterns, ", ")), true)
		return m, nil
	}
	member, err := talk.MemberFor(row.session.Host, row.session.ID)
	if err != nil {
		m.setStatus(err.Error(), true)
		return m, nil
	}
	return m.editMembers(name, "Added "+row.label+" to "+name+".", func(t *talk.Team) { t.Add(member) })
}

// editMembers lets fn change the members of a team in the file, not in the teams shown here,
// which may be older.
func (m Model) editMembers(name, done string, fn func(t *talk.Team)) (tea.Model, tea.Cmd) {
	return m.changeTeams(teamsEditedMsg{done: done, team: name}, func(*teamsEditedMsg) error {
		return talk.EditTeams(func(t *talk.Teams) error {
			team := t.Find(name)
			if team == nil {
				return fmt.Errorf("there is no team %q anymore", name)
			}
			fn(team)
			return nil
		})
	})
}

// changeTeams runs an edit of the teams, and reads them again. The edit may complete the result.
func (m Model) changeTeams(result teamsEditedMsg, edit func(result *teamsEditedMsg) error) (tea.Model, tea.Cmd) {
	m.teamsPane.busy = true
	return m, func() tea.Msg {
		result.err = edit(&result)
		result.teams, result.teamsErr = loadOverviewTeams()
		return result
	}
}

func (m Model) teamsEdited(msg teamsEditedMsg) Model {
	m.teamsPane.busy = false
	m.teamsSeq++ // teams read before now may lack the edit
	if msg.err == nil {
		if msg.renamed != "" {
			m.teamsPane.removed[msg.team] = m.teamsPane.removed[msg.renamed]
			delete(m.teamsPane.removed, msg.renamed)
		}
		switch {
		case msg.team == "":
			m.teamsPane.team = "" // deleted; another one takes its place
		case msg.named:
			m.teamsPane.team = msg.team
			if m.mode == modeTeamName {
				m.mode = modeTeams
			}
		}
		m.setStatus(msg.done, false)
	} else {
		m.setStatus(msg.err.Error(), true)
	}
	m.setTeams(msg.teams, msg.teamsErr)
	if msg.err != nil && m.mode == modeTeams && m.paneTeam() == nil {
		m.teamsPane.team = "" // the error says more than that the team is gone
	}
	m.settleTeam()
	// The list keeps the members of a team together.
	m.merge()
	m.applyView()
	m.clampOffset()
	return m
}

func (m Model) updateTeamName(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.mode = modeTeams
		m.setStatus("", false)
		m.settleTeam()
		return m, nil
	case "enter":
		if m.teamsPane.busy {
			return m, nil
		}
		old, name := m.teamsPane.team, strings.TrimSpace(m.input.Value())
		if m.teamsPane.naming {
			return m.changeTeams(teamsEditedMsg{done: "Created team " + name + "; space adds members.", team: name, named: true},
				func(result *teamsEditedMsg) error {
					if err := talk.CreateTeam(talk.Team{Name: name, Allow: "talk"}); err != nil {
						return err
					}
					if _, err := talk.AddDefaultInstructions(name); err != nil {
						result.done = "Created team " + name + ", but without default instructions: " + err.Error()
					}
					return nil
				})
		}
		if name == old {
			m.mode = modeTeams
			m.setStatus("", false)
			return m, nil
		}
		return m.changeTeams(teamsEditedMsg{done: "Renamed " + old + " to " + name + ".", team: name, renamed: old, named: true},
			func(*teamsEditedMsg) error { _, err := talk.RenameTeam(old, name); return err })
	}
	m.setStatus("", false) // the message about the last try
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

// teamsView draws the teams pane as exactly rows lines.
func (m Model) teamsView(rows int) string {
	if rows <= 0 {
		return ""
	}
	out := make([]string, rows)
	title := styleDim.Render("── team ")
	team := m.paneTeam()
	list := m.teamRows()
	switch {
	case m.teamsErr != nil:
		out = m.teamsNote(out, styleError, "The teams cannot be read: "+m.teamsErr.Error())
	case team == nil:
		out = m.teamsNote(out, styleDim, "There are no teams yet; n creates one.")
	default:
		title += m.teamBadges([]string{team.Name})
		if n := len(m.teams.Teams); n > 1 {
			i := slices.IndexFunc(m.teams.Teams, func(t talk.Team) bool { return t.Name == team.Name })
			title += styleDim.Render(fmt.Sprintf(" %d/%d", i+1, n))
		}
		in := 0
		for _, r := range list {
			if r.in && r.member == "" {
				in++
			}
		}
		access := "members see each other"
		if team.Allow == "talk" {
			access = "members see each other and talk"
		}
		title += styleDim.Render(fmt.Sprintf(" · %d of %d sessions · %s ", in, len(m.all), access))
		m.drawTeamRows(out[1:], list)
	}
	out[0] = ansi.Truncate(title+styleDim.Render(strings.Repeat("─", max(m.width, 0))), max(m.width, 0), "")
	return strings.Join(out, "\n") + "\n"
}

func (m Model) teamsNote(out []string, style lipgloss.Style, text string) []string {
	if len(out) > 1 {
		out[1] = style.Render(fit(clean(text), m.width))
	}
	return out
}

func (m Model) drawTeamRows(out []string, rows []teamRow) {
	labels := 0
	for _, r := range rows {
		labels = max(labels, ansi.StringWidth(r.label))
	}
	at := m.teamCursor(rows)
	first := max(min(at-len(out)/2, len(rows)-len(out)), 0)
	for i := range out {
		if first+i >= len(rows) {
			return
		}
		r := rows[first+i]
		marker, box, label := "  ", "[ ] ", pad(r.label, labels)
		if r.in {
			box = "[x] "
		}
		if first+i == at {
			marker, label = "› ", styleSelected.Render(label)
		}
		status := ""
		if r.member == "" && r.session.Status != "" {
			status = string(r.session.Status)
		}
		style, ok := statusStyles[r.session.Status]
		if !ok {
			style = styleDim
		}
		out[i] = fit(marker+box+label+"  "+style.Render(pad(status, colStatus))+"  "+styleDim.Render(r.note), m.width)
	}
}

func (m Model) teamsFooter() string {
	if m.mode == modeTeamDelete {
		return fit("Delete team "+m.teamsPane.team+" and its instructions"+
			styleDim.Render(": y deletes (other key cancels)"), m.width)
	}
	if m.mode == modeTeamName {
		prefix := "New name of team " + m.teamsPane.team + ": "
		hint := styleDim.Render("  enter rename · esc cancel")
		if m.teamsPane.naming {
			prefix, hint = "Name of the new team: ", styleDim.Render("  enter create · esc cancel")
		}
		if m.status != "" {
			hint = "  " + styleError.Render(fit(statusText(m.status), max(m.width-ansi.StringWidth(prefix+m.input.Value())-3, m.width/2, 1)))
		}
		m.input.Width = max(m.width-ansi.StringWidth(prefix)-ansi.StringWidth(hint)-1, 1)
		return fit(prefix+m.input.View()+hint, m.width)
	}
	keys := [][2]string{{"n", "new"}}
	if m.paneTeam() != nil {
		keys = [][2]string{{"space", "add/remove"}, {"n", "new"}, {"r", "rename"}, {"c", "color"}, {"d", "delete"}, {"i", "instructions"}}
		if len(m.teams.Teams) > 1 {
			keys = append([][2]string{{"←→", "team"}}, keys...)
		}
	}
	keys = append(keys, [2]string{"esc", "close"})
	var parts []string
	for _, k := range keys {
		parts = append(parts, styleKey.Render(k[0])+" "+styleDim.Render(k[1]))
	}
	style := styleDim
	if m.statusErr {
		style = styleError
	}
	return footerRule(strings.Join(parts, "  "), m.status, style, m.width)
}
