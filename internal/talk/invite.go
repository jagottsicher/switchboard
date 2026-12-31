package talk

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jagottsicher/switchboard/internal/conffile"
	"github.com/jagottsicher/switchboard/internal/screen"
)

// A team can invite an agent on another host. The user there reads what the team asks and allows,
// and accepts or declines; the agent has no say in it, and until then the invitation gives no
// rights. The machine of the relay, which decides about teams between hosts, keeps the invitations
// it sent in invited.json, the other host those it got in invitations.json, both next to
// teams.toml. They are files of their own, because older versions of switchboard refuse a
// teams.toml with settings they do not know.
//
// With every round, the relay sends each host the full set of its invitations and gets the
// decisions back. What is missing in the set was withdrawn. So a lost answer or a restart in
// between does no harm.

// Terms are what an invited user agrees to.
type Terms struct {
	Allow string `json:"allow"` // "see" or "talk"
	Wake  bool   `json:"wake"`
	// Briefing are the instructions of the team, empty if it has none yet.
	Briefing string `json:"briefing,omitempty"`
}

// Hash identifies the terms, so that nobody agrees to other ones than those they read.
func (t Terms) Hash() string {
	sum := sha256.Sum256(fmt.Appendf(nil, "%s\x00%v\x00%s", t.Allow, t.Wake, t.Briefing))
	return hex.EncodeToString(sum[:16])
}

// Invitation is what the relay sends to the host of the invited agent.
type Invitation struct {
	ID      string    `json:"id"`
	Team    string    `json:"team"`
	Session string    `json:"session"` // the name of the invited session
	Sent    time.Time `json:"sent"`
	Terms   Terms     `json:"terms"`
	// Members are the members of the team now, to show to the user.
	Members []string `json:"members,omitempty"`
}

// The states of an invitation.
const (
	InviteOpen     = "open"
	InviteAccepted = "accepted"
	InviteDeclined = "declined"
	InviteLeft     = "left"
	// InviteRefused is the answer of a host that does not let the relay reach the session.
	InviteRefused = "refused"
)

// Decision is what the host of the invited agent answers.
type Decision struct {
	ID    string `json:"id"`
	State string `json:"state"`
	// Session is the current name of the session, which may have been renamed.
	Session string `json:"session,omitempty"`
	// Agreed are the terms accepted last, without the text of the briefing.
	Agreed *Terms `json:"agreed,omitempty"`
}

const (
	// maxInvitations is how many invitations one relay may have at a host.
	maxInvitations = 50
	// InviteExpires is how long an invitation waits for an answer.
	InviteExpires = 14 * 24 * time.Hour
	// keepAnswers is how long the inviting side still shows a declined or ended invitation.
	keepAnswers = 14 * 24 * time.Hour
)

func invitePath(name string) (string, error) {
	dir, err := conffile.Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, name), nil
}

// readInvites reads one of the two files. Like teams.toml, it decides about access, so it is
// refused when other users may change it.
func readInvites(path string, v any) error {
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if conffile.WritableByOthers(info) || !conffile.OwnedByUser(info) {
		return fmt.Errorf("%s must belong to you, and only you may change it", path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("reading %s: %w", path, err)
	}
	return nil
}

func editInvites[T any](name string, fn func(list []T) ([]T, error)) error {
	path, err := invitePath(name)
	if err != nil {
		return err
	}
	return conffile.Edit(path, func() error {
		var list []T
		if err := readInvites(path, &list); err != nil {
			return err
		}
		before, _ := json.Marshal(list)
		list, err := fn(list)
		if err != nil {
			return err
		}
		if after, _ := json.Marshal(list); string(after) == string(before) || (len(list) == 0 && string(before) == "null") {
			return nil
		}
		data, err := json.MarshalIndent(list, "", "  ")
		if err != nil {
			return err
		}
		return writeFile(path, append(data, '\n'))
	})
}

// ---- The inviting side: the machine of the relay ----

const invitedFile = "invited.json"

// Invited is an invitation this machine sent.
type Invited struct {
	ID      string    `json:"id"`
	Team    string    `json:"team"`
	Host    string    `json:"host"`
	Session string    `json:"session"`
	Sent    time.Time `json:"sent"`
	State   string    `json:"state"`
	Changed time.Time `json:"changed,omitzero"` // when State last changed
	// Agreed are the terms the user there accepted last, without the briefing.
	Agreed *Terms `json:"agreed,omitempty"`
}

// Member returns how the team names the invited session.
func (i Invited) Member() string { return i.Host + ":" + globEscaper.Replace(i.Session) }

func loadInvited() ([]Invited, error) {
	path, err := invitePath(invitedFile)
	if err != nil {
		return nil, err
	}
	var list []Invited
	return list, readInvites(path, &list)
}

// Invite invites the session on another host, HOST:NAME, into team.
func Invite(team, addr string) (Invited, error) {
	host, session := SplitAddr(addr)
	name := conffile.SessionName(session)
	if host == "" {
		return Invited{}, errors.New("name the agent as HOST:SESSION; sessions of this machine are added with switchboard team add")
	}
	if name == "" || strings.ContainsAny(name, "*?[]\\") || ValidMember(host+":"+name) != nil {
		return Invited{}, fmt.Errorf("%q: an invitation is for one session, named without a pattern", addr)
	}
	t, err := CurrentTeams()
	if err != nil {
		return Invited{}, err
	}
	if host == t.Self {
		return Invited{}, errors.New("this session is on this machine; add it with switchboard team add")
	}
	found := t.Find(team)
	if found == nil {
		return Invited{}, fmt.Errorf("there is no team %q", team)
	}
	inv := Invited{ID: newID(), Team: team, Host: host, Session: name, Sent: now(), State: InviteOpen}
	if slices.Contains(found.Members, inv.Member()) {
		return Invited{}, fmt.Errorf("%s:%s is a member of team %s already", host, name, team)
	}
	return inv, editInvites(invitedFile, func(list []Invited) ([]Invited, error) {
		for _, o := range list {
			if o.Team == team && o.Member() == inv.Member() && (o.State == InviteOpen || o.State == InviteAccepted) {
				return nil, fmt.Errorf("%s:%s is invited to team %s already", host, name, team)
			}
		}
		// The new one replaces an answer to an older one.
		list = slices.DeleteFunc(list, func(o Invited) bool { return o.Team == team && o.Member() == inv.Member() })
		return append(list, inv), nil
	})
}

// Uninvite withdraws the invitations of members to team, and reports how many there were.
func Uninvite(team string, members ...string) (n int, err error) {
	err = editInvites(invitedFile, func(list []Invited) ([]Invited, error) {
		return slices.DeleteFunc(list, func(o Invited) bool {
			gone := o.Team == team && (len(members) == 0 || slices.Contains(members, o.Member()) || slices.Contains(members, o.Host+":"+o.Session))
			if gone {
				n++
			}
			return gone
		}), nil
	})
	return n, err
}

// moveInvited lets the invitations follow a renamed team.
func moveInvited(old, name string) error {
	return editInvites(invitedFile, func(list []Invited) ([]Invited, error) {
		for i := range list {
			if list[i].Team == old {
				list[i].Team = name
			}
		}
		return list, nil
	})
}

// Invitations returns what this machine sent for team, or all for "".
func Invitations(team string) ([]Invited, error) {
	list, err := loadInvited()
	return slices.DeleteFunc(list, func(i Invited) bool { return team != "" && i.Team != team }), err
}

// InvitationsFor returns the full set of invitations for host. Those that expired, and those whose
// team or membership ended here, are dropped first.
func InvitationsFor(host string) ([]Invitation, error) {
	t, err := CurrentTeams()
	if err != nil {
		return nil, err
	}
	var out []Invitation
	err = editInvites(invitedFile, func(list []Invited) ([]Invited, error) {
		var kept []Invited
		for _, i := range list {
			team := t.Find(i.Team)
			member := team != nil && slices.Contains(team.Members, i.Member())
			since := i.Changed
			switch {
			case i.Host != host:
			case i.State == InviteOpen && (team == nil || now().Sub(i.Sent) > InviteExpires):
				continue
			case i.State == InviteAccepted && !member:
				continue // removed here
			case i.State != InviteOpen && i.State != InviteAccepted:
				if now().Sub(since) > keepAnswers {
					continue
				}
			default:
				briefing, err := LoadInstructions(i.Team)
				if err != nil {
					return nil, err
				}
				out = append(out, Invitation{ID: i.ID, Team: i.Team, Session: i.Session, Sent: i.Sent,
					Members: slices.Clone(team.Members),
					Terms:   Terms{Allow: team.Allow, Wake: team.Wakes() && team.Allow == "talk", Briefing: briefing}})
			}
			kept = append(kept, i)
		}
		return kept, nil
	})
	return out, err
}

// ApplyDecisions takes over what host decided. A session becomes a member of the team when its user
// has accepted, and stops being one when they leave.
func ApplyDecisions(host string, decisions []Decision) error {
	list, err := loadInvited()
	if err != nil {
		return err
	}
	for _, d := range decisions {
		k := slices.IndexFunc(list, func(i Invited) bool { return i.ID == d.ID && i.Host == host })
		if k < 0 {
			continue
		}
		old, inv := list[k], list[k]
		if n := d.Session; n != "" && !strings.ContainsAny(n, "*?[]\\") && ValidMember(host+":"+n) == nil {
			inv.Session = n
		}
		if d.State != inv.State {
			inv.State, inv.Changed = d.State, now()
		}
		switch d.State {
		case InviteOpen:
			// Not decided yet; a host that lost its file asks its user again.
			inv.Agreed = nil
		case InviteAccepted:
			if d.Agreed == nil {
				continue
			}
			if _, err := ParseAccess(d.Agreed.Allow); err != nil {
				continue
			}
			inv.Agreed = &Terms{Allow: d.Agreed.Allow, Wake: d.Agreed.Wake}
		case InviteDeclined, InviteLeft, InviteRefused:
			inv.Agreed = nil
		default:
			continue
		}
		if invitedEqual(old, inv) {
			continue
		}
		save := func() error {
			return editInvites(invitedFile, func(list []Invited) ([]Invited, error) {
				if k := slices.IndexFunc(list, func(i Invited) bool { return i.ID == inv.ID }); k >= 0 {
					list[k] = inv
				}
				return list, nil
			})
		}
		// The limits of the terms are in place before the membership is, and as long as it is.
		if inv.State == InviteAccepted {
			if err := save(); err != nil {
				return err
			}
		}
		if old.State == InviteAccepted || inv.State == InviteAccepted {
			err := EditTeams(func(t *Teams) error {
				team := t.Find(inv.Team)
				if team == nil {
					return nil
				}
				if inv.State != InviteAccepted || old.Member() != inv.Member() {
					team.Remove(old.Member())
				}
				if inv.State == InviteAccepted {
					team.Add(inv.Member())
				}
				return nil
			})
			if err != nil {
				return err
			}
		}
		if inv.State != InviteAccepted {
			if err := save(); err != nil {
				return err
			}
		}
	}
	return nil
}

func invitedEqual(a, b Invited) bool {
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return string(x) == string(y)
}

// invitation returns the invitation by which the member m, as written in team, belongs to it, or
// nil for one the user added.
func (t *Teams) invitation(team Team, m string) *Invited {
	for k := range t.invited {
		if i := &t.invited[k]; i.State == InviteAccepted && i.Team == team.Name && i.Member() == m {
			return i
		}
	}
	return nil
}

// granted returns what team allows the session with the given address: what the team allows its
// members, and for an invited one no more than its user agreed to. ids are the invitations it is
// a member by, or empty if the user of this machine added it.
func (t *Teams) granted(team Team, addr string) (access Access, wake bool, ids []string) {
	allow, err := ParseAccess(team.Allow)
	if err != nil {
		return None, false, nil
	}
	added := false
	for _, m := range team.Members {
		if !t.member(Team{Members: []string{m}}, addr) {
			continue
		}
		i := t.invitation(team, m)
		if i == nil {
			if host, _ := SplitAddr(m); t.invitedErr != nil && host != "" && host != t.Self {
				continue // it may be an invited one, and what was agreed to is not known
			}
			access, wake, added = allow, team.Wakes(), true
			continue
		}
		if i.Agreed == nil {
			continue
		}
		agreed, _ := ParseAccess(i.Agreed.Allow)
		access = max(access, min(allow, agreed))
		wake = wake || (team.Wakes() && i.Agreed.Wake)
		ids = append(ids, i.ID)
	}
	if added {
		ids = nil
	}
	return access, wake, ids
}

// InvitedBy returns the invitations that let from talk to to, if nothing else does.
func (t *Teams) InvitedBy(from, to string) []string {
	var all []string
	for _, team := range t.Teams {
		a, _, _ := t.granted(team, from)
		b, _, ids := t.granted(team, to)
		if a < Talk || b < Talk {
			continue
		}
		if len(ids) == 0 {
			return nil
		}
		all = append(all, ids...)
	}
	return all
}

// ---- The invited side ----

const invitationsFile = "invitations.json"

// Received is an invitation this machine got.
type Received struct {
	// Host is the name the relay gives its own machine.
	Host  string     `json:"host"`
	Offer Invitation `json:"offer"`
	State string     `json:"state"`
	// Session is the name of the session here; it follows a rename.
	Session string `json:"session"`
	// Agreed are the terms the user accepted last. They apply until the user agrees to others.
	Agreed *Terms    `json:"agreed,omitempty"`
	Since  time.Time `json:"since,omitzero"` // when State last changed
}

// Name returns HOST:TEAM.
func (r Received) Name() string { return r.Host + ":" + r.Offer.Team }

// Open reports whether the invitation waits for the user: a new one, or one whose terms changed.
func (r Received) Open() bool {
	return r.State == InviteOpen || (r.State == InviteAccepted && r.Agreed != nil && r.Agreed.Hash() != r.Offer.Terms.Hash())
}

// ReceivedInvitations returns the invitations this machine got.
func ReceivedInvitations() ([]Received, error) {
	path, err := invitePath(invitationsFile)
	if err != nil {
		return nil, err
	}
	var list []Received
	return list, readInvites(path, &list)
}

// valid checks an invitation from another host, which may belong to someone else.
func (i Invitation) valid() error {
	if err := ValidTeamName(i.Team); err != nil {
		return err
	}
	if !validID(i.ID) || len(i.ID) > 100 {
		return errors.New("invalid ID")
	}
	if len(i.Session) > 200 || strings.Contains(i.Session, ":") || conffile.ValidPattern(i.Session) != nil {
		return errors.New("invalid session name")
	}
	if _, err := ParseAccess(i.Terms.Allow); err != nil {
		return err
	}
	if text, err := cleanInstructions(i.Terms.Briefing); err != nil {
		return err
	} else if text != i.Terms.Briefing {
		return errors.New("the instructions have spaces or line breaks around them")
	}
	if len(i.Members) > 200 {
		return errors.New("too many members")
	}
	for _, m := range i.Members {
		if len(m) > 300 || !utf8.ValidString(m) {
			return errors.New("invalid member")
		}
	}
	return nil
}

// SyncInvitations takes the full set of invitations of the relay on host and returns what the user
// decided. allows reports whether the relay may reach a session, nil means any. fresh are the
// invitations the user has not seen yet.
func SyncInvitations(host string, set []Invitation, allows func(name string) bool) (out []Decision, fresh []Received, err error) {
	if host == "" || len(host) > 100 || strings.ContainsAny(host, ": \t\n/") {
		return nil, nil, fmt.Errorf("%w: invalid name of the relay", ErrRefused)
	}
	if len(set) > maxInvitations {
		return nil, nil, fmt.Errorf("%w: at most %d invitations", ErrRefused, maxInvitations)
	}
	err = editInvites(invitationsFile, func(list []Received) ([]Received, error) {
		out, fresh = nil, nil
		// Those of other relays are none of its business.
		kept := slices.DeleteFunc(slices.Clone(list), func(r Received) bool { return r.Host == host })
		for _, i := range set {
			if err := i.valid(); err != nil || (allows != nil && !allows(i.Session)) {
				out = append(out, Decision{ID: i.ID, State: InviteRefused})
				continue
			}
			r := Received{Host: host, State: InviteOpen, Session: i.Session, Since: now()}
			k := slices.IndexFunc(list, func(o Received) bool { return o.Host == host && o.Offer.ID == i.ID })
			known := k >= 0
			if known {
				r = list[k]
			}
			wasOpen := known && r.Open() && r.Offer.Terms.Hash() == i.Terms.Hash()
			r.Offer = i
			if r.Open() && !wasOpen {
				fresh = append(fresh, r)
			}
			kept = append(kept, r)
			d := Decision{ID: i.ID, State: r.State, Session: r.Session}
			if r.Agreed != nil && r.State == InviteAccepted {
				d.Agreed = &Terms{Allow: r.Agreed.Allow, Wake: r.Agreed.Wake}
			}
			out = append(out, d)
		}
		return kept, nil
	})
	return out, fresh, err
}

// ErrTermsChanged says that an invitation is no longer the one the user read.
var ErrTermsChanged = errors.New("the invitation changed while you were reading it")

// Decide records what the user decided about the invitation id of host: InviteAccepted,
// InviteDeclined or InviteLeft. hash identifies the terms the user read.
func Decide(host, id, decision, hash string) error {
	return editInvites(invitationsFile, func(list []Received) ([]Received, error) {
		k := slices.IndexFunc(list, func(r Received) bool { return r.Host == host && r.Offer.ID == id })
		if k < 0 {
			return nil, errors.New("the invitation was withdrawn")
		}
		r := &list[k]
		if decision == InviteAccepted {
			if r.Offer.Terms.Hash() != hash {
				return nil, ErrTermsChanged
			}
			terms := r.Offer.Terms
			r.Agreed = &terms
		} else {
			r.Agreed = nil
		}
		r.State, r.Since = decision, now()
		return list, nil
	})
}

// joined returns the invitations by which session is a member of teams of other hosts.
func joined(session string) []Received {
	list, err := ReceivedInvitations()
	if err != nil {
		return nil
	}
	name := conffile.SessionName(session)
	return slices.DeleteFunc(list, func(r Received) bool {
		return r.State != InviteAccepted || r.Agreed == nil || r.Session != name
	})
}

// JoinedTeams returns the teams of other hosts, as HOST:TEAM, that session was invited to and its
// user accepted.
func JoinedTeams(session string) []string {
	var out []string
	for _, r := range joined(session) {
		if !slices.Contains(out, r.Name()) {
			out = append(out, r.Name())
		}
	}
	slices.Sort(out)
	return out
}

// checkInvited refuses a message that comes by invitations none of which is accepted any more. The
// relay may not know that yet.
func checkInvited(m Message) error {
	if len(m.Invited) == 0 {
		return nil
	}
	for _, r := range joined(m.To.Session) {
		if slices.Contains(m.Invited, r.Offer.ID) {
			return nil
		}
	}
	return fmt.Errorf("%w: the session is no longer in the team", ErrRefused)
}

// renameInvited lets the accepted and open invitations follow renamed sessions.
func renameInvited(oldID, newID string, running []string) error {
	old, name := conffile.SessionName(oldID), conffile.SessionName(newID)
	shared := slices.ContainsFunc(running, func(id string) bool { return id != newID && conffile.SessionName(id) == old })
	if shared || strings.Contains(name, ":") {
		return nil
	}
	path, err := invitePath(invitationsFile)
	if err != nil {
		return err
	}
	if _, err := os.Stat(path); err != nil {
		return nil
	}
	return editInvites(invitationsFile, func(list []Received) ([]Received, error) {
		for i := range list {
			if list[i].Session == old {
				list[i].Session = name
			}
		}
		return list, nil
	})
}

// SessionByName reports whether a session called name runs on this machine.
func SessionByName(name string) bool {
	list, err := ListSessions()
	return err == nil && slices.ContainsFunc(list, func(s screen.Session) bool {
		return s.Name == name && s.State != screen.StateDead
	})
}
