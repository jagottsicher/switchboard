// Package relay carries messages between the agents of different hosts. It runs on the machine
// that reaches all hosts over ssh, usually where the overview runs: it fetches the outbox of each
// host, checks the teams of this machine, delivers each message into the receiver's mailbox on
// its host, and only then removes it from the outbox. It also tells every host which agents of
// the other hosts its agents may see and talk to, with their status.
//
// The relay names the hosts as the configuration does, and this machine by its own name. The
// host of a sender is stamped by the relay from the host it fetched the message from, so it is
// never a claim of the sender.
package relay

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/jagottsicher/switchboard/internal/sessions"
	"github.com/jagottsicher/switchboard/internal/talk"
)

// Endpoint is a host as the relay uses it.
type Endpoint interface {
	List() (sessions.Listing, error)
	// TalkOutboxPage returns the messages after the ID after, as many as fit into maxBytes, see
	// talk.Store.OutboxPage.
	TalkOutboxPage(after string, maxBytes int64) (out []talk.Outgoing, more bool, err error)
	TalkAck(ids []string) error
	TalkDeliver(o talk.Outgoing) (talk.Message, error)
	TalkDirectory(d talk.Directory) error
	// TalkInvitations hands over all invitations of the relay's machine for the host, and returns
	// what its user decided.
	TalkInvitations(set talk.InvitationSet) ([]talk.Decision, error)
}

// Host is an endpoint with the name the relay knows it by.
type Host struct {
	Name string
	Endpoint
}

// PageBytes is how much of an outbox the relay fetches at once, about. Larger outboxes come in
// several pages, so that one response never grows too large for the connection.
var PageBytes = int64(4 << 20)

// GiveUpAfter is how long a message waits for a host that cannot be reached before it comes back
// to its sender.
var GiveUpAfter = 24 * time.Hour

// Relay carries messages between Hosts. The first host is this machine.
type Relay struct {
	Hosts []Host
	// Teams returns the teams of this machine, which decide between hosts.
	Teams func() (*talk.Teams, error)
	// Paused reports whether talking is paused on this machine, which stops forwarding.
	Paused func() bool
	Now    func() time.Time
	// Log, if set, receives what the relay could not do.
	Log func(format string, args ...any)

	// old holds the hosts whose switchboard cannot talk across hosts yet, with when that was
	// noticed; they are asked again after RecheckOld.
	old map[string]time.Time
	// conflicts holds, per host, the last report that another relay serves it too, so that it
	// is logged once and not on every cycle.
	conflicts map[string]string

	// Invitations returns the invitations of this machine for a host, and Decided takes over the
	// answers. Without them, the relay leaves invitations alone.
	Invitations func(host string) (talk.InvitationSet, error)
	Decided     func(host string, decisions []talk.Decision) error
	// invited counts the invitations each host was last sent; uninvitable holds the hosts whose
	// switchboard does not know invitations yet, as old does.
	invited     map[string]int
	uninvitable map[string]time.Time
}

// RecheckOld is how long the relay leaves alone a host whose switchboard is too old to talk
// across hosts, before it tries again.
var RecheckOld = 10 * time.Minute

// noInvitations reports whether err says that the host does not know invitations yet. An older
// server that only serves the relay refuses them like everything else it does not know.
func noInvitations(err error) bool {
	return tooOld(err) || (err != nil && strings.Contains(err.Error(), "only serves the relay"))
}

// syncInvitations exchanges the invitations of this machine with h. It asks a host that has none
// only once, in case the last ones were withdrawn while no relay ran.
func (r *Relay) syncInvitations(h Host) {
	if r.Invitations == nil {
		return
	}
	if at, old := r.uninvitable[h.Name]; old && r.now().Sub(at) < RecheckOld {
		return
	}
	set, err := r.Invitations(h.Name)
	if err != nil {
		// Sending nothing would withdraw them all.
		r.logf("%s: reading the invitations: %v", h.Name, err)
		return
	}
	sent, asked := r.invited[h.Name]
	if len(set.Invitations) == 0 && asked && sent == 0 {
		return
	}
	set.Relay = r.Hosts[0].Name
	decisions, err := h.TalkInvitations(set)
	if r.invited == nil {
		r.invited, r.uninvitable = map[string]int{}, map[string]time.Time{}
	}
	switch {
	case noInvitations(err):
		if _, known := r.uninvitable[h.Name]; !known && len(set.Invitations) > 0 {
			r.logf("%s: its Switchboard does not know invitations to teams yet; update it there", h.Name)
		}
		r.uninvitable[h.Name] = r.now()
	case err != nil:
		r.logf("%s: exchanging the invitations: %v", h.Name, err)
	default:
		delete(r.uninvitable, h.Name)
		r.invited[h.Name] = len(set.Invitations)
		if err := r.Decided(h.Name, decisions); err != nil {
			r.logf("%s: taking over the answers to invitations: %v", h.Name, err)
		}
	}
}

// tooOld reports whether err comes from a switchboard that does not know an operation of the
// relay: either as host.Remote reports it, or as the server error itself.
func tooOld(err error) bool {
	return err != nil && (errors.Is(err, talk.ErrTooOld) || strings.Contains(err.Error(), "unknown operation"))
}

// isOld reports whether host h was found too old a short while ago.
func (r *Relay) isOld(h string) bool {
	at, ok := r.old[h]
	return ok && r.now().Sub(at) < RecheckOld
}

// markOld remembers that host h is too old and says so once.
func (r *Relay) markOld(h string) {
	if r.old == nil {
		r.old = map[string]time.Time{}
	}
	if _, known := r.old[h]; !known {
		r.logf("%s: its Switchboard cannot talk across hosts; update it there", h)
	}
	r.old[h] = r.now()
}

func (r *Relay) logf(format string, args ...any) {
	if r.Log != nil {
		r.Log(format, args...)
	}
}

func (r *Relay) now() time.Time {
	if r.Now != nil {
		return r.Now()
	}
	return time.Now()
}

// Stats tells what a cycle did.
type Stats struct {
	Delivered, Bounced, Waiting int
	Offline                     []string
}

// addr is the address of a session of host h as the teams of the relay see it: a plain session
// for this machine, HOST:SESSION for others.
func (r *Relay) addr(h Host, session string) string {
	if h.Name == r.Hosts[0].Name {
		return session
	}
	return h.Name + ":" + session
}

// Cycle fetches and delivers what is waiting, and sends every host its directory.
func (r *Relay) Cycle() (Stats, error) {
	var st Stats
	if len(r.Hosts) == 0 {
		return st, nil
	}
	lists := map[string][]sessions.Info{}
	for _, h := range r.Hosts {
		list, err := h.List()
		infos := list.Sessions
		if err != nil {
			st.Offline = append(st.Offline, h.Name)
			continue
		}
		lists[h.Name] = infos
	}
	// First, so that a team somebody just left is left for this round already. While talking is
	// paused as well: an invitation must be possible to withdraw at any time.
	for _, h := range r.Hosts[1:] {
		if _, ok := lists[h.Name]; ok {
			r.syncInvitations(h)
		}
	}
	teams, err := r.Teams()
	if err != nil {
		return st, err
	}
	teams.Self = r.Hosts[0].Name
	r.sendDirectories(teams, lists)
	if r.Paused != nil && r.Paused() {
		return st, nil
	}
	for _, from := range r.Hosts {
		if _, ok := lists[from.Name]; !ok || r.isOld(from.Name) {
			continue
		}
		r.relayFrom(teams, lists, from, &st)
	}
	return st, nil
}

// relayFrom forwards the outbox of host from, page by page. The cursor moves past every message
// of a page, delivered or not, so that messages that wait do not hold up those behind them.
func (r *Relay) relayFrom(teams *talk.Teams, lists map[string][]sessions.Info, from Host, st *Stats) {
	for after := ""; ; {
		out, more, err := from.TalkOutboxPage(after, PageBytes)
		if tooOld(err) {
			r.markOld(from.Name)
			return
		}
		if err != nil {
			r.logf("%s: reading the outbox: %v", from.Name, err)
			return
		}
		var done []string
		for _, o := range out {
			switch r.forward(teams, lists, from, o) {
			case delivered:
				st.Delivered++
				done = append(done, o.Message.ID)
			case bounced:
				st.Bounced++
				done = append(done, o.Message.ID)
			case waiting:
				st.Waiting++
			}
		}
		if len(done) > 0 {
			if err := from.TalkAck(done); err != nil {
				// The receivers drop what they get twice, so the next cycle may deliver again.
				r.logf("%s: acknowledging %d messages: %v", from.Name, len(done), err)
			}
		}
		if !more || len(out) == 0 {
			return
		}
		after = out[len(out)-1].Message.ID
	}
}

type outcome int

const (
	delivered outcome = iota
	bounced
	waiting
)

func (r *Relay) host(name string) (Host, bool) {
	for _, h := range r.Hosts {
		if h.Name == name {
			return h, true
		}
	}
	return Host{}, false
}

// forward delivers one message from the outbox of host from.
func (r *Relay) forward(teams *talk.Teams, lists map[string][]sessions.Info, from Host, o talk.Outgoing) outcome {
	m := o.Message
	// The relay knows where the message came from; the sender does not get to say.
	m.From.Host = from.Name
	bounce := func(reason string) outcome {
		note := talk.BounceNote(o.Message, reason)
		if m.From.Session != "" {
			if _, err := from.TalkDeliver(note); err != nil {
				r.logf("%s: telling %s that a message could not be delivered: %v", from.Name, m.From.Session, err)
				if !strings.Contains(err.Error(), "has ended") && !errors.Is(err, talk.ErrRefused) {
					// The sender may be waiting for an answer: keep the message until it is told.
					return waiting
				}
			}
		}
		r.logf("%s: message %s to %s not delivered: %s", from.Name, m.ID, m.To.Addr(), reason)
		return bounced
	}
	to, ok := r.host(m.To.Host)
	if !ok {
		return bounce(fmt.Sprintf("the relay knows no host %q", m.To.Host))
	}
	if r.isOld(to.Name) {
		return bounce(fmt.Sprintf("host %s runs a Switchboard that cannot talk across hosts yet; it has to be updated there", to.Name))
	}
	infos, online := lists[to.Name]
	if !online {
		if r.now().Sub(m.Time) > GiveUpAfter {
			return bounce(fmt.Sprintf("host %s could not be reached for %s", to.Name, GiveUpAfter))
		}
		return waiting
	}
	alive := false
	for _, s := range infos {
		if s.ID == m.To.Session {
			alive = true
		}
	}
	if !alive {
		return bounce(fmt.Sprintf("session %s has ended", m.To.Session))
	}
	// Only the teams of the relay know both sides, so they decide about talking and waking.
	target := r.addr(to, m.To.Session)
	switch {
	case m.From.Session != "":
		if teams.Access(r.addr(from, m.From.Session), target) < talk.Talk {
			return bounce("no team lets these sessions talk")
		}
		m.Wake = teams.Wakes(r.addr(from, m.From.Session), target)
		m.Invited = teams.InvitedBy(r.addr(from, m.From.Session), target)
	case from.Name == r.Hosts[0].Name:
		// A shell here may write to any session, but not beyond what an invited user agreed to.
		may, by := teams.ShellMay(target)
		if !may {
			return bounce("the user there did not agree to messages")
		}
		m.Wake, m.Invited = teams.Wakes("", target), by
	default:
		// A shell on another host, which may belong to someone else, may write only where one of
		// the sessions of its host may, and wakes only where one of them would.
		allowed, stamped := false, true
		m.Wake = false
		for _, s := range lists[from.Name] {
			sender := r.addr(from, s.ID)
			if teams.Access(sender, target) >= talk.Talk {
				if by := teams.InvitedBy(sender, target); len(by) == 0 {
					stamped = false
				} else {
					m.Invited = append(m.Invited, by...)
				}
				allowed = true
				m.Wake = m.Wake || teams.Wakes(sender, target)
			}
		}
		if !allowed {
			return bounce("no team lets a session of host " + from.Name + " talk to " + target)
		}
		if !stamped {
			m.Invited = nil // a team that did not invite it allows it as well
		}
	}
	o.Message = m
	if _, err := to.TalkDeliver(o); err != nil {
		if tooOld(err) {
			r.markOld(to.Name)
			return bounce(fmt.Sprintf("host %s runs a Switchboard that cannot talk across hosts yet; it has to be updated there", to.Name))
		}
		if strings.Contains(err.Error(), "has ended") || errors.Is(err, talk.ErrRefused) {
			return bounce(err.Error())
		}
		r.logf("%s: delivering %s: %v", to.Name, m.ID, err)
		if r.now().Sub(m.Time) > GiveUpAfter {
			return bounce(fmt.Sprintf("host %s did not take it for %s: %v", to.Name, GiveUpAfter, err))
		}
		return waiting
	}
	return delivered
}

// sendDirectories tells every host which agents of the other hosts its agents may see and talk
// to.
func (r *Relay) sendDirectories(teams *talk.Teams, lists map[string][]sessions.Info) {
	now := r.now()
	for _, h := range r.Hosts {
		mine, ok := lists[h.Name]
		if !ok || r.isOld(h.Name) {
			continue
		}
		d := talk.Directory{Self: h.Name, Relay: r.Hosts[0].Name, Updated: now}
		for _, other := range r.Hosts {
			if other.Name == h.Name || r.isOld(other.Name) {
				continue
			}
			for _, s := range lists[other.Name] {
				a := talk.RemoteAgent{Deaf: s.Reach != nil && s.Reach.Deaf,
					Host: other.Name, Session: s.ID, Name: s.Name, Status: string(s.Status),
					Message: s.Message, Seen: now, Access: map[string]string{}}
				if s.Agent != nil {
					a.Dir = s.Agent.Cwd
				}
				for _, me := range mine {
					if acc := teams.Access(r.addr(h, me.ID), r.addr(other, s.ID)); acc >= talk.See {
						a.Access[me.ID] = acc.String()
					}
				}
				if len(a.Access) > 0 {
					d.Agents = append(d.Agents, a)
				}
			}
		}
		switch err := h.TalkDirectory(d); {
		case tooOld(err):
			r.markOld(h.Name)
		case errors.Is(err, talk.ErrRelayConflict):
			// The directory was taken; say once that two relays decide about this host.
			delete(r.old, h.Name)
			if r.conflicts == nil {
				r.conflicts = map[string]string{}
			}
			if _, known := r.conflicts[h.Name]; !known {
				r.logf("%s: %v; run only one relay for a host, or the two may decide differently", h.Name, err)
			}
			r.conflicts[h.Name] = err.Error()
		case err != nil:
			r.logf("%s: sending the directory: %v", h.Name, err)
		default:
			delete(r.old, h.Name)
			delete(r.conflicts, h.Name)
		}
	}
}

// Local is this machine as an endpoint of the relay.
type Local struct {
	Machine interface {
		List() (sessions.Listing, error)
	}
	Store *talk.Store
}

func (l Local) List() (sessions.Listing, error) { return l.Machine.List() }
func (l Local) TalkOutboxPage(after string, maxBytes int64) ([]talk.Outgoing, bool, error) {
	return l.Store.OutboxPage(after, maxBytes)
}
func (l Local) TalkAck(ids []string) error                                  { l.Store.AckOutbox(ids); return nil }
func (l Local) TalkDeliver(o talk.Outgoing) (talk.Message, error)           { return l.Store.Deliver(o) }
func (l Local) TalkInvitations(talk.InvitationSet) ([]talk.Decision, error) { return nil, nil }
func (l Local) TalkDirectory(d talk.Directory) error                        { return l.Store.SetDirectory(d) }

// New returns the relay for this machine, named name, with the given other hosts, which must
// carry the operations of a relay, as host.Remote does.
func New(name string, local Local, hosts []NamedHost, teams func() (*talk.Teams, error)) *Relay {
	r := &Relay{Teams: teams, Paused: local.Store.Paused, Invitations: talk.InvitationsFor, Decided: talk.ApplyDecisions}
	r.Hosts = append(r.Hosts, Host{Name: name, Endpoint: local})
	for _, h := range hosts {
		if e, ok := h.Host.(Endpoint); ok && h.Name != name {
			r.Hosts = append(r.Hosts, Host{Name: h.Name, Endpoint: e})
		}
	}
	return r
}

// NamedHost is a host of the configuration.
type NamedHost struct {
	Name string
	Host any
}

// Name returns the name of this machine among the hosts of the relay: configured, or the short
// host name.
func Name(configured string) string {
	if configured != "" {
		return configured
	}
	name, _ := os.Hostname()
	name, _, _ = strings.Cut(name, ".")
	if name == "" {
		name = "local"
	}
	return name
}
