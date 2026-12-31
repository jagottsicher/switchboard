package talk

import (
	"crypto/rand"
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
	"unicode"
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

// printable reports whether s can be shown as it is: names from another host end up in lists and
// in what agents are told.
func printable(s string) bool {
	return s != "" && len(s) <= 200 && utf8.ValidString(s) && !strings.ContainsFunc(s, func(r rune) bool {
		return !unicode.IsPrint(r) || invisible(r)
	})
}

// invisible reports whether r is a character that does not show, or changes the order of others.
// An agent reads what its user cannot see.
func invisible(r rune) bool {
	return unicode.Is(unicode.Cf, r) || unicode.Is(unicode.Co, r) || unicode.Is(unicode.Variation_Selector, r) ||
		r == 0x034f || r == 0x115f || r == 0x1160 || r == 0x3164 || r == 0xffa0 || r == 0x2800
}

// plainText returns the briefing as it is sent and accepted: without the invisible characters that
// only shape emoji and letters, and refused with any other.
func plainText(text string) (string, error) {
	text, err := cleanInstructions(text)
	if err != nil {
		return "", err
	}
	text = strings.Map(func(r rune) rune {
		switch r {
		case 0xfe0e, 0xfe0f, 0x200c, 0x200d, 0xfeff, 0x00ad:
			return -1
		}
		return r
	}, text)
	for _, r := range text {
		if invisible(r) {
			return "", fmt.Errorf("the instructions contain the invisible character U+%04X", r)
		}
	}
	return strings.TrimSpace(text), nil
}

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

// InvitationSet is what the relay sends to a host: all its invitations for it.
type InvitationSet struct {
	// Relay is the name of the relay's machine, and Key a random secret that it keeps, so that no
	// other relay can take its name and change its invitations.
	Relay       string       `json:"relay"`
	Key         string       `json:"key"`
	Invitations []Invitation `json:"invitations,omitempty"`
}

// ---- The inviting side: the machine of the relay ----

// relayKey returns the secret by which other hosts recognize the relay of this machine.
func relayKey() (string, error) {
	path, err := invitePath("relay-id")
	if err != nil {
		return "", err
	}
	key := ""
	err = conffile.Edit(path, func() error {
		data, err := os.ReadFile(path)
		if key = strings.TrimSpace(string(data)); err == nil && key != "" {
			return nil
		}
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		b := make([]byte, 24)
		if _, err := rand.Read(b); err != nil {
			return err
		}
		key = hex.EncodeToString(b)
		return writeFile(path, []byte(key+"\n"))
	})
	return key, err
}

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
	if !printable(name) || strings.ContainsAny(name, "*?[]\\") || ValidMember(host+":"+name) != nil {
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

// copyInvited makes the invitations to the team old count for the team name as well. While a team
// is renamed, its invited members must not be without theirs under either name.
func copyInvited(old, name string) error {
	return editInvites(invitedFile, func(list []Invited) ([]Invited, error) {
		list = slices.DeleteFunc(list, func(i Invited) bool { return i.Team == name })
		for _, i := range slices.Clone(list) {
			if i.Team == old {
				i.Team = name
				list = append(list, i)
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
func InvitationsFor(host string) (InvitationSet, error) {
	t, err := CurrentTeams()
	if err != nil {
		return InvitationSet{}, err
	}
	key, err := relayKey()
	if err != nil {
		return InvitationSet{}, err
	}
	var out []Invitation
	err = editInvites(invitedFile, func(list []Invited) ([]Invited, error) {
		var kept []Invited
		for _, i := range list {
			team := t.Find(i.Team)
			if team == nil && slices.ContainsFunc(list, func(o Invited) bool { return o.ID == i.ID && o.Team != i.Team }) {
				kept = append(kept, i) // the team is being renamed, see copyInvited
				continue
			}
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
				if err == nil {
					briefing, err = plainText(briefing)
				}
				if err != nil {
					return nil, fmt.Errorf("team %s: %w", i.Team, err)
				}
				out = append(out, Invitation{ID: i.ID, Team: i.Team, Session: i.Session, Sent: i.Sent,
					Members: slices.Clone(team.Members),
					Terms:   Terms{Allow: team.Allow, Wake: team.Wakes() && team.Allow == "talk", Briefing: briefing}})
			}
			kept = append(kept, i)
		}
		return kept, nil
	})
	return InvitationSet{Key: key, Invitations: out}, err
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
		if n := d.Session; printable(n) && !strings.ContainsAny(n, "*?[]\\:") && ValidMember(host+":"+n) == nil {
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
				for k := range list {
					if list[k].ID == inv.ID {
						team := list[k].Team // two while the team is being renamed
						list[k] = inv
						list[k].Team = team
					}
				}
				return list, nil
			})
		}
		// A member without its invitation counts as added by the user here, with all rights of the
		// team. So the old membership goes first, and the new one comes last.
		edit := func(fn func(team *Team)) error {
			return EditTeams(func(t *Teams) error {
				if team := t.Find(inv.Team); team != nil {
					fn(team)
				}
				return nil
			})
		}
		if old.State == InviteAccepted && (inv.State != InviteAccepted || old.Member() != inv.Member()) {
			if err := edit(func(team *Team) { team.Remove(old.Member()) }); err != nil {
				return err
			}
		}
		if err := save(); err != nil {
			return err
		}
		if inv.State == InviteAccepted && (old.State != InviteAccepted || old.Member() != inv.Member()) {
			if err := edit(func(team *Team) { team.Add(inv.Member()) }); err != nil {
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

// ShellMay reports whether a shell, which is a member of no team, may write to the session to. A
// session that is only in teams because its user accepted an invitation gets only what they agreed
// to; ids are those invitations.
func (t *Teams) ShellMay(to string) (may bool, ids []string) {
	invited := false
	for _, team := range t.Teams {
		access, _, by := t.granted(team, to)
		if access == None {
			continue
		}
		if len(by) == 0 {
			return true, nil
		}
		invited = true
		if access >= Talk {
			ids = append(ids, by...)
		}
	}
	return !invited || len(ids) > 0, ids
}

// ---- The invited side ----

const invitationsFile = "invitations.json"

// Received is an invitation this machine got.
type Received struct {
	// Host is the name the relay gives its own machine, Key the hash of its secret.
	Host  string     `json:"host"`
	Key   string     `json:"key"`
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
	if !printable(i.Session) || strings.Contains(i.Session, ":") || conffile.ValidPattern(i.Session) != nil {
		return errors.New("invalid session name")
	}
	if _, err := ParseAccess(i.Terms.Allow); err != nil {
		return err
	}
	if text, err := plainText(i.Terms.Briefing); err != nil {
		return err
	} else if text != i.Terms.Briefing {
		return errors.New("the instructions are not plain text")
	}
	if len(i.Members) > 200 {
		return errors.New("too many members")
	}
	for _, m := range i.Members {
		if len(m) > 300 || !printable(m) {
			return errors.New("invalid member")
		}
	}
	return nil
}

// SyncInvitations takes the full set of invitations of the relay on host and returns what the user
// decided. allows reports whether the relay may reach a session, nil means any. fresh are the
// invitations the user has not seen yet.
func SyncInvitations(from InvitationSet, allows func(name string) bool) (out []Decision, fresh []Received, err error) {
	host, set := from.Relay, from.Invitations
	if !printable(host) || len(host) > 100 || strings.ContainsAny(host, ": /") || len(from.Key) < 16 || len(from.Key) > 200 {
		return nil, nil, fmt.Errorf("%w: invalid name of the relay", ErrRefused)
	}
	sum := sha256.Sum256([]byte(from.Key))
	key := hex.EncodeToString(sum[:])
	if len(set) > maxInvitations {
		return nil, nil, fmt.Errorf("%w: at most %d invitations", ErrRefused, maxInvitations)
	}
	err = editInvites(invitationsFile, func(list []Received) ([]Received, error) {
		out, fresh = nil, nil
		if slices.ContainsFunc(list, func(r Received) bool { return r.Host == host && r.Key != key }) {
			return nil, fmt.Errorf("%w: another relay with the name %s has invitations here", ErrRefused, host)
		}
		// Those of other relays are none of its business.
		kept := slices.DeleteFunc(slices.Clone(list), func(r Received) bool { return r.Host == host })
		for _, i := range set {
			r := Received{Host: host, Key: key, State: InviteOpen, Session: i.Session, Since: now()}
			k := slices.IndexFunc(list, func(o Received) bool { return o.Host == host && o.Offer.ID == i.ID })
			known := k >= 0
			if known {
				r = list[k]
			}
			if slices.ContainsFunc(kept, func(o Received) bool { return o.Host == host && o.Offer.ID == i.ID }) {
				continue
			}
			err := i.valid()
			switch {
			case allows != nil && !allows(r.Session), err != nil && !known:
				out = append(out, Decision{ID: i.ID, State: InviteRefused})
				continue
			case err != nil:
				// What was agreed to does not end because of a text nobody can accept.
				i = r.Offer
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

// alertEvery is how often one relay may alert the user about its invitations.
const alertEvery = time.Hour

// AlertInvited reports whether the user is to be told about an invitation of host now. The other
// side could send new ones all the time.
func (s *Store) AlertInvited(host string) bool {
	sum := sha256.Sum256([]byte(host))
	path := filepath.Join(s.dir, "invited-"+hex.EncodeToString(sum[:8]))
	if info, err := os.Stat(path); err == nil && now().Sub(info.ModTime()) < alertEvery {
		return false
	}
	return writeFile(path, nil) == nil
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
