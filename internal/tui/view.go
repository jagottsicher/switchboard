package tui

import (
	"fmt"
	"math"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/jagottsicher/switchboard/internal/answer"
	"github.com/jagottsicher/switchboard/internal/chat"
	"github.com/jagottsicher/switchboard/internal/guests"
	"github.com/jagottsicher/switchboard/internal/herdr"
	"github.com/jagottsicher/switchboard/internal/restore"
	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/sessions"
	"github.com/jagottsicher/switchboard/internal/state"
	"github.com/jagottsicher/switchboard/internal/tmux"
)

var (
	styleTitle    = lipgloss.NewStyle().Bold(true)
	styleHeader   = lipgloss.NewStyle().Faint(true)
	styleDim      = lipgloss.NewStyle().Faint(true)
	styleSelected = lipgloss.NewStyle().Bold(true)
	styleError    = lipgloss.NewStyle().Foreground(lipgloss.Color("1"))
	styleKey      = lipgloss.NewStyle().Bold(true)
	// styleChoice marks what up and down change in a dialog.
	styleChoice = lipgloss.NewStyle().Foreground(lipgloss.Color("39"))
	styleGuests = lipgloss.NewStyle().Foreground(lipgloss.Color("39"))

	styleLimitWarning  = lipgloss.NewStyle().Foreground(lipgloss.Color("208"))
	styleLimitCritical = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("1"))

	statusStyles = map[state.Status]lipgloss.Style{
		state.StatusWaiting: lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("208")),
		state.StatusWorking: lipgloss.NewStyle().Foreground(lipgloss.Color("39")),
		state.StatusIdle:    lipgloss.NewStyle().Foreground(lipgloss.Color("34")),
		state.StatusExited:  lipgloss.NewStyle().Faint(true),
		state.StatusUnknown: lipgloss.NewStyle().Faint(true),
	}
)

// Fixed widths of the list columns, without the two-space gaps.
const (
	colMarker = 2
	colStatus = 7
	colAge    = 4
	colScreen = 8
	gap       = 2
)

// layout returns the number of list rows and of lines for the view of the selected session,
// which include its title line. The title and the column header above and the footer below take
// one line each, and so does the legend of the teams, so that the overview fills the terminal to
// the last line.
func (m Model) layout() (listRows, peekRows int) {
	avail := max(m.height-3-m.legendRows(), 2)
	n := max(len(m.visible), 1)
	limit := max(3, avail*2/5)
	listRows = min(n, limit, avail-1)
	return listRows, avail - listRows
}

func (m Model) listHeight() int {
	l, _ := m.layout()
	return l
}

// clampOffset scrolls the list so that the cursor is visible.
func (m *Model) clampOffset() {
	rows := m.listHeight()
	if m.cursor < m.offset {
		m.offset = m.cursor
	}
	if m.cursor >= m.offset+rows {
		m.offset = m.cursor - rows + 1
	}
	m.offset = max(0, min(m.offset, len(m.visible)-rows))
}

func (m Model) View() string {
	listRows, peekRows := m.layout()
	var b strings.Builder
	b.WriteString(m.titleLine())
	b.WriteByte('\n')
	if m.legendRows() > 0 {
		b.WriteString(m.legend())
		b.WriteByte('\n')
	}
	b.WriteString(m.listView(listRows))
	b.WriteString(m.lowerView(peekRows))
	b.WriteString(m.footer())
	return b.String()
}

func (m Model) titleLine() string {
	parts := []string{styleTitle.Render("switchboard")}
	if m.guest != nil {
		where := "guest " + m.guest.Name
		if m.guest.Server != "" {
			where += " on " + m.guest.Server
		}
		parts = append(parts, where)
	}
	waiting := 0
	for _, s := range m.all {
		if s.IsAgent() && s.Status == state.StatusWaiting {
			waiting++
		}
	}
	parts = append(parts, fmt.Sprintf("%d sessions", len(m.all)))
	if waiting > 0 {
		parts = append(parts, statusStyles[state.StatusWaiting].Render(fmt.Sprintf("%d waiting", waiting))+styleDim.Render(" (tab)"))
	}
	if m.agentsOnly {
		parts = append(parts, "agents only")
	}
	if m.filter != "" && m.mode != modeFilter {
		parts = append(parts, "filter: "+m.filter)
	}
	for _, h := range m.hosts {
		if h != "" && m.hostErr[h] != nil {
			parts = append(parts, styleError.Render(h+" offline"))
		}
	}
	if m.talkPaused {
		parts = append(parts, styleLimitWarning.Render("talk paused"))
	}
	if hint := m.chatTitle(); hint != "" {
		parts = append(parts, hint)
	}
	if summary := guests.Summary(m.online); summary != "" {
		parts = append(parts, styleGuests.Render("guests: "+summary))
	}
	return fit(strings.Join(parts, styleDim.Render(" · ")), m.width)
}

// sessionWidth is the width of the SESSION column: one more than its widest entry, so that every
// identifier is shown in full and followed by a space. Only a window too narrow for the other
// columns cuts it.
func (m Model) sessionWidth() int {
	w := len("SESSION")
	for _, s := range m.visible {
		w = max(w, ansi.StringWidth(m.sessionLabel(s)))
	}
	w++
	if m.width > 0 {
		w = min(w, max(m.width-colMarker-colStatus-colAge-m.screenWidth()-4*gap, len("SESSION")+1))
	}
	return w
}

// maxPlace is the widest the SCREEN column gets for the places of tmux panes; the title of the session
// view has them in full.
const maxPlace = 26

// screenWidth is the width of the SCREEN column, which also names the place in tmux where an agent
// runs. In a narrow window it only names tmux.
func (m Model) screenWidth() int {
	w := colScreen
	for _, s := range m.visible {
		w = max(w, min(ansi.StringWidth(m.place(s)), maxPlace))
	}
	return w
}

// place is what the SCREEN column says about s.
func (m Model) place(s sessions.Info) string {
	if s.Backend != "" && m.width < 110 {
		s.Where = ""
	}
	return s.Place()
}

func (m Model) sessionLabel(s sessions.Info) string {
	if m.isSelf(s) {
		return s.ID + " (here)"
	}
	return m.displayKey(s)
}

// hostLabel returns the name of a host as the overview shows it: user@host when switchboard runs
// there as another user than on this machine, so that it is clear whose sessions they are.
func (m Model) hostLabel(h string) string {
	if h == "" {
		return ""
	}
	if u := m.hostUser[h]; u != "" && u != m.hostUser[""] {
		return u + "@" + h
	}
	return h
}

// displayKey is the key of s with the host as hostLabel shows it. It is only for showing;
// sessions are still addressed as host:session.
func (m Model) displayKey(s sessions.Info) string {
	if s.Host == "" {
		return s.Key()
	}
	return m.hostLabel(s.Host) + ":" + s.ID
}

func (m Model) listView(rows int) string {
	var b strings.Builder
	lanes := buildLanes(m.visible, m.teams)
	lw := lanes.columns()
	lanePrefix, laneBudget := "", 0
	if lw > 0 {
		lanePrefix, laneBudget = strings.Repeat(" ", lw)+spaces(gap), lw+gap
	}
	sw := m.sessionWidth()
	infoW := max(m.width-laneBudget-colMarker-sw-colStatus-colAge-m.screenWidth()-4*gap, 0)
	gw := m.gitWidth(infoW)
	gitHeader := ""
	if gw > 0 {
		infoW -= gw + gap
		gitHeader = pad("GIT", gw) + spaces(gap)
	}
	header := lanePrefix + strings.Repeat(" ", colMarker) + pad("SESSION", sw) + spaces(gap) + pad("STATUS", colStatus) +
		spaces(gap) + pad("AGE", colAge) + spaces(gap) + pad("SCREEN", m.screenWidth()) + spaces(gap) + gitHeader +
		"MESSAGE / DIRECTORY"
	b.WriteString(styleHeader.Render(fit(header, m.width)))
	b.WriteByte('\n')

	lines := 0
	switch {
	case !m.loaded:
		b.WriteString(styleDim.Render("  Reading the sessions …") + "\n")
		lines++
	case m.listErr != nil:
		b.WriteString(styleError.Render(fit("  "+m.listErr.Error(), m.width)) + "\n")
		lines++
	case len(m.visible) == 0:
		msg := "  No sessions found."
		switch {
		case len(m.all) > 0:
			msg = "  No session matches."
		case m.guest != nil:
			msg = "  No session is shared with you at the moment."
		}
		b.WriteString(styleDim.Render(msg) + "\n")
		lines++
	}
	for i := m.offset; i < len(m.visible) && lines < rows; i++ {
		b.WriteString(m.row(m.visible[i], i == m.cursor, lanes.cell(i), sw, gw, infoW))
		b.WriteByte('\n')
		lines++
	}
	for ; lines < rows; lines++ {
		b.WriteByte('\n')
	}
	return b.String()
}

func (m Model) row(s sessions.Info, selected bool, laneCell string, sw, gw, infoW int) string {
	marker := "  "
	if selected {
		marker = "› "
	}
	status, since, info := "-", "-", ""
	statusStyle := styleDim
	if s.Status != "" {
		status = string(s.Status)
		if st, ok := statusStyles[s.Status]; ok && (s.IsAgent() || s.Status == state.StatusExited) {
			statusStyle = st
		}
	}
	infoStyle := lipgloss.NewStyle()
	info = s.Message
	if s.Agent != nil {
		since = sessions.Age(s.Agent.UpdatedAt)
		if info == "" && s.Agent.Cwd != "" {
			info, infoStyle = homeShort(s.Agent.Cwd), styleDim
		}
	}
	if s.Reach != nil && s.Reach.String() != "" {
		info, infoStyle = s.Reach.String(), styleLimitWarning
	}
	if n := m.chat.unread[chat.SessionRoom(s.Key())]; n > 0 {
		info = strings.TrimSpace(fmt.Sprintf("+%d %s", n, info))
	}
	scr := string(s.State)
	if s.Multi {
		scr = "multi"
	}
	if s.Backend != "" {
		scr = m.place(s)
	}
	gitCol := ""
	if gw > 0 {
		gitCol = gitCell(s.Git, len(m.overlapFiles(s)), gw) + spaces(gap)
	}
	name := pad(m.sessionLabel(s), sw)
	if selected {
		name = styleSelected.Render(name)
	}
	return fit(laneCell+marker+name+spaces(gap)+statusStyle.Render(pad(status, colStatus))+spaces(gap)+
		pad(since, colAge)+spaces(gap)+styleDim.Render(pad(scr, m.screenWidth()))+spaces(gap)+gitCol+
		infoStyle.Render(fit(sessions.Shorten(info, max(infoW, 1)), infoW)), m.width)
}

// limitsText shows the usage limits of an agent's account for the title of the session view, such
// as "· 5h 42% · 7d 83% ", with warnings in orange and critical values in red. Windows that have
// been reset since the agent reported them are left out.
func limitsText(limits []state.Limit) string {
	var b strings.Builder
	for _, l := range state.ActiveLimits(limits, now()) {
		style := styleDim
		switch p := l.Percent(); {
		case p >= state.LimitCritical:
			style = styleLimitCritical
		case p >= state.LimitWarning:
			style = styleLimitWarning
		}
		b.WriteString(styleDim.Render("· ") + style.Render(fmt.Sprintf("%s %s %d%%", l.Window, bar(l.UsedPercent), l.Percent())) +
			styleDim.Render(" "))
	}
	return b.String()
}

// limitsStale is the age from which the usage limits are marked as old. The agent learns them
// only from its own requests, so they get old while no session of the account works.
const limitsStale = 10 * time.Minute

// limitsAge shows how old the usage limits are, such as "· 2h old ", once they are older than
// limitsStale; otherwise, and when no limit is shown or the time is unknown, it is empty.
func limitsAge(limits []state.Limit, at time.Time) string {
	if at.IsZero() || len(state.ActiveLimits(limits, now())) == 0 {
		return ""
	}
	d := now().Sub(at)
	if d < limitsStale {
		return ""
	}
	var age string
	switch {
	case d < time.Hour:
		age = fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 48*time.Hour:
		age = fmt.Sprintf("%dh", int(d.Hours()))
	default:
		age = fmt.Sprintf("%dd", int(d.Hours()/24))
	}
	return styleDim.Render("· " + age + " old ")
}

// barWidth is the width of a usage bar; each of its cells stands for 100/barWidth percent.
const barWidth = 5

// eighths are the blocks for a part of a cell, from one eighth to seven eighths.
var eighths = []rune{'▏', '▎', '▍', '▌', '▋', '▊', '▉'}

// bar draws percent as a bar of block elements, barWidth cells wide: a full block for each 20 %,
// and a partial block for the rest, rounded down to an eighth of a cell, so that the bar never
// shows more than is used. Any use above zero shows at least the smallest block.
func bar(percent float64) string {
	steps := int(math.Floor(min(max(percent, 0), 100) / 100 * barWidth * 8))
	if steps == 0 && percent > 0 {
		steps = 1
	}
	var b strings.Builder
	b.WriteString(strings.Repeat("█", steps/8))
	if rest := steps % 8; rest > 0 {
		b.WriteRune(eighths[rest-1])
	}
	cells := steps/8 + min(steps%8, 1)
	b.WriteString(strings.Repeat(" ", barWidth-cells))
	return b.String()
}

func (m Model) peekView(rows int) string {
	if rows <= 0 {
		return ""
	}
	var b strings.Builder
	s, ok := m.current()
	// One row more than shown tells whether there is something to scroll to.
	textRows := m.peekRows(m.peek.scroll + rows)
	// A wider terminal may have left fewer rows than the view was scrolled up.
	scroll := min(m.peek.scroll, max(len(textRows)-(rows-1), 0))
	title := styleDim.Render("── ")
	if ok && m.showHistory {
		title += styleDim.Render(m.displayKey(s) + " · history (h: screen) ")
	} else if ok && m.showMessages {
		title += styleDim.Render(m.displayKey(s) + " · messages (m: screen) ")
	} else if ok {
		if s.Backend != "" {
			title += styleDim.Render(m.displayKey(s) + " · " + strings.TrimSpace(s.Backend+" "+s.Where) + " ")
		} else {
			title += styleDim.Render(fmt.Sprintf("%s · window %d ", m.displayKey(s), s.Window()))
		}
		if s.Agent != nil {
			title += limitsText(s.Agent.Limits) + limitsAge(s.Agent.Limits, s.Agent.LimitsAt)
		}
		if t := "· cannot be woken "; s.Reach != nil && s.Reach.Deaf && ansi.StringWidth(title)+ansi.StringWidth(t)+3 <= m.width {
			title += styleLimitWarning.Render(t)
		}
		if t := m.teamBadges(m.teamsOf(s)); t != "" && ansi.StringWidth(title)+ansi.StringWidth(t)+6 <= m.width {
			title += styleDim.Render("· ") + t + " "
		}
		// Agents changing the same files come next, in the long form if it fits, then the
		// branch, which the list shows too.
		long, short := overlapTitles(m.overlap[s.Key()])
		for i := range long {
			for _, t := range []string{long[i], short[i]} {
				if ansi.StringWidth(title)+ansi.StringWidth(t)+3 <= m.width {
					title += t
					break
				}
			}
		}
		if t := gitTitle(s.Git); ansi.StringWidth(title)+ansi.StringWidth(t)+3 <= m.width {
			title += t
		}
	}
	if ok {
		// Hints that do not fit are left out whole, instead of being cut in the middle.
		var hints []string
		switch {
		case m.peek.id != s.Key():
		case scroll > 0:
			hints = append(hints, fmt.Sprintf("· %d lines up, paused (pgdn, esc: live) ", scroll))
		case len(textRows) > rows-1:
			hints = append(hints, "· pgup scroll ")
		}
		if !m.showHistory && !m.showMessages {
			hints = append(hints, "· h history ")
			if m.guest == nil {
				hints = append(hints, "· m messages ")
			}
		}
		for _, h := range hints {
			if ansi.StringWidth(title)+ansi.StringWidth(h)+3 <= m.width {
				title += styleDim.Render(h)
			}
		}
	}
	title += styleDim.Render(strings.Repeat("─", max(m.width, 0)))
	b.WriteString(ansi.Truncate(title, max(m.width, 0), ""))
	b.WriteByte('\n')
	body := rows - 1
	var lines []string
	switch {
	case !ok:
	case m.isSelf(s):
		lines = []string{styleDim.Render("This is the session the overview runs in.")}
	case m.peek.id != s.Key() && m.showHistory:
		lines = []string{styleDim.Render("Reading the history …")}
	case m.peek.id != s.Key() && m.showMessages:
		lines = []string{styleDim.Render("Reading the messages …")}
	case m.peek.id != s.Key():
		lines = []string{styleDim.Render("Reading the screen …")}
	case m.peek.err != nil:
		lines = []string{styleError.Render(fit(m.peek.err.Error(), m.width))}
	case m.peek.scroll == 0 && m.peek.colored != nil && !m.showHistory && !m.showMessages:
		colored := m.peek.colored
		for len(colored) > 0 && ansi.Strip(colored[len(colored)-1]) == "" {
			colored = colored[:len(colored)-1]
		}
		for _, l := range screen.Tail(colored, body) {
			lines = append(lines, wrapColored(cleanSGR(l), m.width)...)
		}
		lines = screen.Tail(lines, body)
	default:
		lines = screen.Tail(textRows[:len(textRows)-scroll], body)
	}
	for i := 0; i < body; i++ {
		if i < len(lines) {
			b.WriteString(lines[i])
		}
		b.WriteByte('\n')
	}
	return b.String()
}

// footerRule draws the footer as a line across the width, like the title of the session view:
// the keys on the left and, if there is one, the status message on the right, in style:
// "── enter attach  q quit ──────── back from 1.a ──". The message wins over the keys when the
// line is too narrow for both.
func footerRule(keys, msg string, style lipgloss.Style, width int) string {
	if width <= 0 {
		return ""
	}
	right := ""
	if msg != "" {
		right = " " + style.Render(fit(statusText(msg), max(width-6, 1))) + styleDim.Render(" ──")
	}
	left := styleDim.Render("── ")
	if room := width - ansi.StringWidth(right) - 4; room > 0 && keys != "" {
		left += fit(keys, room) + " "
	}
	fill := max(width-ansi.StringWidth(left)-ansi.StringWidth(right), 0)
	return fit(left+styleDim.Render(strings.Repeat("─", fill))+right, width)
}

// statusText writes a status message the way the footer shows it: starting in lowercase, unless
// it starts with an abbreviation, and without a final period. "…" at the end stays.
func statusText(msg string) string {
	msg = strings.TrimSuffix(strings.TrimSpace(msg), ".")
	r := []rune(msg)
	if len(r) > 1 && unicode.IsUpper(r[0]) && !unicode.IsUpper(r[1]) {
		r[0] = unicode.ToLower(r[0])
	}
	return string(r)
}

func (m Model) footer() string {
	switch m.mode {
	case modeChat:
		return m.chatFooter()
	case modeFilter:
		m.input.Width = max(m.width-12, 1)
		return "Filter: " + m.input.View()
	case modeSend:
		prefix := "Send to " + m.sendTarget.Key() + ": "
		hint := styleDim.Render("  enter send · esc cancel")
		m.input.Width = max(m.width-ansi.StringWidth(prefix)-ansi.StringWidth(hint)-1, 1)
		return fit(prefix+m.input.View()+hint, m.width)
	case modeStart:
		prefix := "New agent"
		if m.start.shell {
			prefix = "New shell"
		}
		if m.start.host != "" {
			prefix += " on " + m.hostLabel(m.start.host)
		}
		if p := m.startPlace(); p != "" {
			if len(m.start.options[m.start.host].Places) > 1 {
				p = styleChoice.Render(p + " ↑↓")
			}
			prefix += " in " + p
		}
		prefix += ": "
		if len(m.start.completions) > 0 {
			// Like a shell, list the names of the directories that the input could become. The input is
			// as wide as its text; the cursor takes one more cell.
			names := make([]string, len(m.start.completions))
			for i, d := range m.start.completions {
				names[i] = path.Base(d) + "/"
			}
			value := m.input.Value()
			m.input.Width = max(min(ansi.StringWidth(value), m.width-ansi.StringWidth(prefix)-1), 1)
			return fit(prefix+m.input.View()+styleDim.Render(" "+strings.Join(names, "  ")), m.width)
		}
		hint := "tab complete · enter next · esc cancel"
		if m.start.shell {
			hint = "tab complete · enter start · esc cancel"
		}
		return m.startInput(prefix, hint)
	case modeStartCommand:
		// "(tmux) Command 2/4 claude proxied ↑↓: ANTHROPIC_BASE_URL=… claude   enter start · ctrl+r resume · …"
		profiles := m.profiles()
		label := "edited"
		if p := profiles[m.start.profile]; m.input.Value() == m.offered(p) {
			label = p.Label()
		}
		prefix := "Command"
		if len(profiles) > 1 {
			choice := fmt.Sprintf("%d/%d", m.start.profile+1, len(profiles))
			if label != profiles[m.start.profile].Line() { // it is in the line already
				choice += " " + label
			}
			prefix += " " + styleChoice.Render(choice+" ↑↓")
		}
		prefix += ": "
		if p := m.startPlace(); p != "" {
			prefix = styleDim.Render("("+p+")") + " " + prefix
		}
		hint := "ctrl+p proxy"
		if _, on, ok := restore.ToggleResume(m.input.Value()); ok && on {
			hint = "ctrl+r resume · " + hint
		} else if ok {
			hint = "ctrl+r new · " + hint
		}
		if m.width >= 110 { // else leave the room to the command
			hint = "enter start · " + hint + " · esc back"
		}
		return m.startInput(prefix, hint)
	case modeStartProxy:
		return m.startInput("Proxy URL: ", "enter use and save · esc back")
	case modeAnswer:
		if !m.answering.ready {
			return fit("Reading the dialog of "+m.answering.target.Key()+" …", m.width)
		}
		label := m.answering.dialog.Options[m.answering.n-1]
		hint := " with y, t adds text (other key cancels)"
		if answer.IsTextChoice(label) {
			hint = ": y types the text (other key cancels)"
		}
		// The label comes last, so that a narrow terminal cuts its tail and not the key hint.
		return fit("Answer "+m.answering.target.Key()+styleDim.Render(hint)+
			fmt.Sprintf(": %d %q", m.answering.n, label), m.width)
	case modeAnswerText:
		label := m.answering.dialog.Options[m.answering.n-1]
		prefix := fmt.Sprintf("Text for %d %q to %s: ", m.answering.n, label, m.answering.target.Key())
		hint := styleDim.Render("  enter send · esc cancel")
		m.input.Width = max(m.width-ansi.StringWidth(prefix)-ansi.StringWidth(hint)-1, 1)
		return fit(prefix+m.input.View()+hint, m.width)
	case modeRestore:
		return m.restoreFooter()
	case modeRestart:
		return m.restartFooter()
	case modeTeam:
		return m.teamFooter()
	case modeTeams, modeTeamName, modeTeamDelete:
		return m.teamsFooter()
	}
	access := guests.Attach
	s, ok := m.current()
	if ok {
		access = m.access(s)
	} else if m.guest != nil {
		access = guests.None
	}
	var keys [][2]string
	if n := m.restorableCount(); n > 0 && m.guest == nil {
		// First, so that it is seen: after a restart, this is what to do.
		keys = append(keys, [2]string{"R", fmt.Sprintf("restore %d", n)})
	}
	if m.invitations > 0 && m.guest == nil {
		keys = append(keys, [2]string{"I", fmt.Sprintf("team invitation %d", m.invitations)})
	}
	if ok && access >= guests.Send {
		if n := min(len(choices(s)), 9); n > 0 {
			keys = append(keys, [2]string{fmt.Sprintf("1-%d", n), "answer"})
		}
	}
	if access >= guests.Attach {
		keys = append(keys, [2]string{"enter", "attach"})
	}
	if access >= guests.Send {
		keys = append(keys, [2]string{"s", "send"})
	}
	if m.guest == nil {
		keys = append(keys, [2]string{"n/N", "new"})
	}
	keys = append(keys, [2]string{"/", "filter"}, [2]string{"a", "agents"})
	if access >= guests.Send && s.Backend == "" {
		keys = append(keys, [2]string{"M", "mouse"})
	}
	if ok && m.guest == nil && len(m.teamsOf(s)) > 0 {
		keys = append(keys, [2]string{"i", "instruct team"})
	}
	if m.guest == nil {
		keys = append(keys, [2]string{"t", "teams"})
	}
	if m.chatOn() {
		keys = append(keys, [2]string{"c", "chat"})
		if len(m.chat.people) > 0 {
			keys = append(keys, [2]string{"C", "direct"})
		}
	}
	if ok && m.guest == nil && s.IsAgent() {
		keys = append(keys, [2]string{"x", "restart"})
	}
	keys = append(keys, [2]string{"q", "quit"})
	var parts []string
	for _, k := range keys {
		parts = append(parts, styleKey.Render(k[0])+" "+styleDim.Render(k[1]))
	}
	help := strings.Join(parts, "  ")
	switch {
	case access < guests.Attach:
	case s.Backend == tmux.Backend && s.Host == "" && m.guest == nil && os.Getenv("TMUX") != "":
		// tmux switches to the pane instead of attaching to it from inside itself.
		help += styleDim.Render("  (back: tmux shows the key)")
	case s.Backend == herdr.Backend && m.guest == nil:
		help += styleDim.Render("  (back: Ctrl-\\)")
	case s.Backend != "":
		help += styleDim.Render("  (back: Ctrl-b d)")
	case m.self != "" && os.Getenv("STY") != "":
		help += styleDim.Render("  (back: Ctrl-a a d)")
	default:
		help += styleDim.Render("  (back: Ctrl-a d)")
	}
	// A dropped or pasted local path is only ever uploaded for a remote session, and only for
	// the owner, see pasteUploadCmd and UploadPaths.
	if ok && s.Host != "" && m.guest == nil && access >= guests.Send {
		help += styleDim.Render("  (drop/paste a path to upload)")
	}
	style := styleDim
	if m.statusErr {
		style = styleError
	}
	return footerRule(help, m.status, style, m.width)
}

// startInput renders the input of the n dialog between prefix and its key hints, or the note that
// takes their place.
func (m Model) startInput(prefix, hint string) string {
	if m.start.note != "" {
		hint = m.start.note
	}
	// A long note must not push the input out of the line.
	hint = styleDim.Render("  " + fit(hint, max(m.width/2, 1)))
	m.input.Width = max(m.width-ansi.StringWidth(prefix)-ansi.StringWidth(hint)-1, 1)
	return fit(prefix+m.input.View()+hint, m.width)
}

// fit cuts s, which may contain styles, to the given display width.
func fit(s string, width int) string {
	if width <= 0 {
		return ""
	}
	if ansi.StringWidth(s) <= width {
		return s
	}
	return ansi.Truncate(s, width, "…")
}

// pad cuts or fills s to exactly width display columns.
func pad(s string, width int) string {
	s = fit(s, width)
	return s + spaces(width-ansi.StringWidth(s))
}

func spaces(n int) string {
	return strings.Repeat(" ", max(n, 0))
}

// clean replaces control characters, which would disturb the terminal, with spaces.
func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f || (r >= 0x80 && r < 0xa0) {
			return ' '
		}
		return r
	}, s)
}

func homeShort(dir string) string {
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		if dir == home {
			return "~"
		}
		if rest, ok := strings.CutPrefix(dir, home+"/"); ok {
			return "~/" + rest
		}
	}
	return dir
}

// sgrSeq matches an SGR sequence, the only escape sequence a colored screen line may keep.
var sgrSeq = regexp.MustCompile(`^\x1b\[[0-9;]*m`)

// cleanSGR keeps the SGR sequences of a colored line and replaces every other control character
// with a space, so that a line can set colors but never move the cursor.
func cleanSGR(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		if s[i] == 0x1b {
			if m := sgrSeq.FindString(s[i:]); m != "" {
				b.WriteString(m)
				i += len(m)
				continue
			}
			b.WriteByte(' ')
			i++
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		if r < 0x20 || r == 0x7f || (r >= 0x80 && r < 0xa0) {
			r = ' '
		}
		b.WriteRune(r)
		i += size
	}
	return b.String()
}

// peekRows returns the last n rows of the text of the selected session, or all if there are
// fewer. Lines wider than the view, from a session with a wider window, are wrapped. Only as many
// lines as needed are, because the scrollback can be long and the view is drawn often.
func (m Model) peekRows(n int) []string {
	var wrapped [][]string // from the last line up
	count := 0
	for i := len(m.peek.lines) - 1; i >= 0 && count < n; i-- {
		w := wrapLine(clean(m.peek.lines[i]), m.width)
		wrapped = append(wrapped, w)
		count += len(w)
	}
	slices.Reverse(wrapped)
	rows := slices.Concat(wrapped...)
	return rows[max(len(rows)-n, 0):]
}

// wrapLine breaks a line without styles into rows of the given width.
func wrapLine(s string, width int) []string {
	if len(s) <= width {
		return []string{s}
	}
	s = strings.TrimRight(s, " ")
	if ansi.StringWidth(s) <= width || isRule(s) {
		return []string{ansi.Truncate(s, max(width, 0), "")}
	}
	if width <= 0 {
		return []string{""}
	}
	return strings.Split(ansi.Hardwrap(s, width, true), "\n")
}

// isRule reports whether a line only draws a horizontal rule or the edge of a box. Wrapped, it
// would fill several rows and say nothing more.
func isRule(s string) bool {
	return strings.Trim(s, " -=_─━═╌╍┄┅┈┉╭╮╰╯┌┐└┘├┤┬┴┼╔╗╚╝╠╣▀▄▔▁") == ""
}

// anySGR matches the SGR sequences in a line that went through cleanSGR.
var anySGR = regexp.MustCompile(`\x1b\[[0-9;]*m`)

// wrapColored breaks a colored line into rows of the given width. Every row sets the colors it
// starts with and resets them at its end, because the terminal may redraw it alone.
func wrapColored(s string, width int) []string {
	text := strings.TrimRight(ansi.Strip(s), " ")
	if width <= 0 || ansi.StringWidth(text) <= width || isRule(text) {
		return []string{fitColored(s, width)}
	}
	// The blanks at the end, which a colored background may have, would fill rows of their own.
	s = ansi.Truncate(s, ansi.StringWidth(text), "")
	rows := strings.Split(ansi.Hardwrap(s, width, true), "\n")
	colors := ""
	for i, row := range rows {
		rows[i] = colors + row + "\x1b[0m"
		for _, seq := range anySGR.FindAllString(row, -1) {
			if seq == "\x1b[m" || seq == "\x1b[0m" {
				colors = ""
			} else {
				colors += seq
			}
		}
	}
	return rows
}

// fitColored cuts a colored line to the width and resets the colors at its end.
func fitColored(s string, width int) string {
	return ansi.Truncate(s, max(width, 0), "") + "\x1b[0m"
}
