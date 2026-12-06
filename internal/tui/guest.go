package tui

import (
	"fmt"

	"github.com/jagottsicher/switchboard/internal/guests"
	"github.com/jagottsicher/switchboard/internal/sessions"
)

// Guest describes the overview of a guest of the SSH server. A guest sees only this machine, as
// Host shows it, and is offered only the keys the shares allow.
type Guest struct {
	// Name is the guest; Server is the name of this machine, for the title.
	Name, Server string
	// Host is the guest's view of this machine. It enforces the shares.
	Host *guests.Host
	// Report is called when the guest selects a session, and when the guest attaches to a
	// session or comes back from it. It must not block.
	Report func(session string, attached bool)
}

// NewGuest returns the overview for a guest of the SSH server.
func NewGuest(g Guest) Model {
	m := New("")
	m.reg = registry{"": g.Host}
	m.guest = &g
	return m
}

// access returns what the user of the overview may do with s: everything for the owner, what the
// shares allow for a guest.
func (m Model) access(s sessions.Info) guests.Access {
	if m.guest == nil {
		return guests.Attach
	}
	if a, ok := m.guestAccess[s.ID]; ok {
		return a
	}
	return m.guest.Host.Access(s.ID)
}

// allowed reports whether the user may do what need stands for with s, and otherwise puts the
// reason into the status line.
func (m *Model) allowed(s sessions.Info, need guests.Access) bool {
	got := m.access(s)
	if got >= need {
		return true
	}
	if m.guest != nil {
		// One short line in the audit log, only on a refused key: written right here, so that
		// it is complete when the overview ends.
		m.guest.Host.Denied(s.ID, need)
	}
	if got == guests.None {
		m.setStatus(s.Key()+" is no longer shared with you.", true)
	} else {
		m.setStatus(fmt.Sprintf("%s is shared with you to %s only.", s.Key(), got), true)
	}
	return false
}

// report tells the server of a guest's overview what the guest is doing.
func (m Model) report(attached bool) {
	if m.guest != nil && m.guest.Report != nil {
		m.guest.Report(m.selected, attached)
	}
}
