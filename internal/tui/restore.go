package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jagottsicher/switchboard/internal/host"
	"github.com/jagottsicher/switchboard/internal/restore"
)

// Restoring the sessions that ran before a host restarted: the overview asks each host once,
// after its first listing, and offers R while there is something to restore.

type (
	restorableMsg struct {
		host    string
		entries []restore.Entry
	}
	restoredMsg struct {
		results map[string][]restore.Result
		forgot  bool
		err     error
	}
)

// Swappable for tests.
var (
	restorableOf = func(reg registry, hostName string) ([]restore.Entry, error) {
		r, err := restorer(reg, hostName)
		if err != nil {
			return nil, err
		}
		return r.Restorable()
	}
	restoreOn = func(reg registry, hostName string, size host.Size) ([]restore.Result, error) {
		r, err := restorer(reg, hostName)
		if err != nil {
			return nil, err
		}
		return r.Restore(nil, size)
	}
	forgetOn = func(reg registry, hostName string) error {
		r, err := restorer(reg, hostName)
		if err != nil {
			return err
		}
		return r.Forget(nil)
	}
)

func restorer(reg registry, hostName string) (host.Restorer, error) {
	h, err := reg.lookup(hostName)
	if err != nil {
		return nil, err
	}
	r, ok := h.(host.Restorer)
	if !ok {
		return nil, fmt.Errorf("restoring is not available here")
	}
	return r, nil
}

// restorableCmd asks a host what it can restore. Errors, as from a host whose switchboard is too
// old, only mean that there is nothing to offer.
func (m Model) restorableCmd(hostName string) tea.Cmd {
	if m.guest != nil {
		return nil
	}
	reg := m.reg
	return func() tea.Msg {
		entries, _ := restorableOf(reg, hostName)
		return restorableMsg{host: hostName, entries: entries}
	}
}

// restorableCount returns how many sessions the hosts can restore.
func (m Model) restorableCount() int {
	n := 0
	for _, e := range m.restorable {
		n += len(e)
	}
	return n
}

// restorableNames lists the sessions to restore as the overview shows them.
func (m Model) restorableNames() []string {
	var names []string
	for _, h := range m.hosts {
		for _, e := range m.restorable[h] {
			if h == "" {
				names = append(names, e.Name)
			} else {
				names = append(names, h+":"+e.Name)
			}
		}
	}
	return names
}

// updateRestore answers the question whether to restore: y restores, f forgets, any other key
// cancels.
func (m Model) updateRestore(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	m.mode = modeList
	key := msg.String()
	if key != "y" && key != "f" {
		return m, nil
	}
	reg, size, forget := m.reg, host.Size{Cols: m.width, Rows: m.height}, key == "f"
	var hosts []string
	for _, h := range m.hosts {
		if len(m.restorable[h]) > 0 {
			hosts = append(hosts, h)
		}
	}
	m.restoring = true
	if forget {
		m.setStatus("Forgetting the sessions from before the restart …", false)
	} else {
		m.setStatus("Restoring the sessions from before the restart …", false)
	}
	return m, func() tea.Msg {
		out := restoredMsg{results: map[string][]restore.Result{}, forgot: forget}
		var errs []string
		for _, h := range hosts {
			var err error
			if forget {
				err = forgetOn(reg, h)
			} else {
				out.results[h], err = restoreOn(reg, h, size)
			}
			if err != nil {
				errs = append(errs, prefixHost(h, err.Error()))
			}
		}
		if len(errs) > 0 {
			out.err = fmt.Errorf("%s", strings.Join(errs, "; "))
		}
		return out
	}
}

func prefixHost(h, s string) string {
	if h == "" {
		return s
	}
	return h + ": " + s
}

// restored reports how restoring went and asks the hosts again.
func (m Model) restored(msg restoredMsg) (tea.Model, tea.Cmd) {
	m.restoring = false
	done := 0
	var problems []string
	for _, h := range m.hosts {
		for _, r := range msg.results[h] {
			if r.Error != "" {
				problems = append(problems, prefixHost(h, r.Name+": "+r.Error))
				continue
			}
			done++
			if r.Warning != "" {
				problems = append(problems, prefixHost(h, r.Name+": "+r.Warning))
			}
		}
	}
	if msg.err != nil {
		problems = append(problems, msg.err.Error())
	}
	switch {
	case msg.forgot && msg.err == nil:
		m.setStatus("Forgot the sessions from before the restart.", false)
	case msg.forgot:
		m.setStatus("Forgetting failed: "+msg.err.Error(), true)
	case len(problems) > 0:
		m.setStatus(fmt.Sprintf("Restored %d sessions; %s", done, strings.Join(problems, "; ")), true)
	default:
		m.setStatus(fmt.Sprintf("Restored %d sessions.", done), false)
	}
	cmds := []tea.Cmd{m.refreshAll()}
	for _, h := range m.hosts {
		if len(m.restorable[h]) > 0 {
			cmds = append(cmds, m.restorableCmd(h))
		}
	}
	return m, tea.Batch(cmds...)
}

// restoreFooter is the question shown while the overview waits for y or f.
func (m Model) restoreFooter() string {
	n := m.restorableCount()
	what := "1 session"
	if n != 1 {
		what = fmt.Sprintf("%d sessions", n)
	}
	return fit(fmt.Sprintf("Restore %s from before the restart", what)+
		styleDim.Render(": y restores, f forgets them (other key cancels)")+
		": "+strings.Join(m.restorableNames(), ", "), m.width)
}
