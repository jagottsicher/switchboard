// Package talk lets the agents in the sessions of one machine work together: they see each other
// and exchange messages and files, within the teams the user sets up.
//
// Teams are kept in $XDG_CONFIG_HOME/switchboard/teams.toml, which `switchboard team` maintains:
//
//	[[team]]
//	name = "checkout"
//	members = ["api-*", "web-shop"]   # screen session names or patterns
//	allow = "talk"                    # see, or talk (see and send messages)
//	wake = true                       # wake idle members when a message arrives
//
// Two sessions may do together what the teams they share allow; nothing is shared without a
// team. A session is identified by $STY, which any process of the user can set, so teams guard
// against mistakes and loops, not against an agent that wants to pretend to be another one.
package talk

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/jagottsicher/switchboard/internal/conffile"
	"github.com/jagottsicher/switchboard/internal/screen"
)

// Access is what one session may do with another. Each level includes the one before.
type Access int

const (
	// None: the other session is not visible.
	None Access = iota
	// See: the other session is listed with its status, and its screen can be read.
	See
	// Talk: messages and files can be sent to it.
	Talk
)

var accessNames = []string{"none", "see", "talk"}

func (a Access) String() string {
	if a < None || a > Talk {
		return fmt.Sprintf("Access(%d)", int(a))
	}
	return accessNames[a]
}

// ParseAccess parses "see" or "talk".
func ParseAccess(s string) (Access, error) {
	if i := slices.Index(accessNames, s); i > 0 {
		return Access(i), nil
	}
	return None, fmt.Errorf("unknown access %q (valid: see, talk)", s)
}

// Team is a group of sessions that work together.
type Team struct {
	Name    string   `toml:"name"`
	Members []string `toml:"members"`
	Allow   string   `toml:"allow"`
	// Wake makes switchboard wake an idle member when a message arrives. A pointer, so that a
	// missing value means the default, true.
	Wake *bool `toml:"wake,omitempty"`
}

// Wakes reports whether idle members are woken for messages.
func (t Team) Wakes() bool { return t.Wake == nil || *t.Wake }

// Teams is the content of teams.toml.
type Teams struct {
	Teams []Team `toml:"team"`
	// Self is the name of this machine among the hosts of a relay, so that members written as
	// SELF:PATTERN count as sessions of this machine. Not stored in the file.
	Self string `toml:"-"`
	// colors holds the colors the teams had when they were loaded, see Colors.
	colors map[string]string
	// invited are the invitations of this machine, which limit what invited members may do.
	invited    []Invited
	invitedErr error
}

var validTeamName = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,31}$`)

// ValidTeamName reports why name cannot name a team, or nil.
func ValidTeamName(name string) error {
	if !validTeamName.MatchString(name) {
		return fmt.Errorf("team name %q: use 1 to 32 lower-case letters, digits, dots, dashes or "+
			"underscores, starting with a letter or digit", name)
	}
	return nil
}

// ValidMember reports why pattern cannot name members, or nil.
func ValidMember(pattern string) error {
	host, p := SplitAddr(pattern)
	if strings.Contains(pattern, ":") && (host == "" || strings.ContainsAny(host, " \t/")) {
		return fmt.Errorf("member %q: write a session on another host as HOST:SESSION", pattern)
	}
	return conffile.ValidPattern(p)
}

// Validate checks names, members and access levels.
func (t *Teams) Validate() error {
	seen := map[string]bool{}
	for _, team := range t.Teams {
		if err := ValidTeamName(team.Name); err != nil {
			return err
		}
		if seen[team.Name] {
			return fmt.Errorf("team %q is listed twice", team.Name)
		}
		seen[team.Name] = true
		if _, err := ParseAccess(team.Allow); err != nil {
			return fmt.Errorf("team %q: %w", team.Name, err)
		}
		for _, m := range team.Members {
			if err := ValidMember(m); err != nil {
				return fmt.Errorf("team %q: %w", team.Name, err)
			}
		}
	}
	return nil
}

// member reports whether the session with the given address belongs to team. An address is a
// screen session ID on this machine, or HOST:ID for a session on another host. A member without a
// host names sessions on this machine; HOST:PATTERN names sessions on that host, where the name
// of this machine itself (Self) counts as this machine.
func (t *Teams) member(team Team, addr string) bool {
	host, id := SplitAddr(addr)
	if host == t.Self {
		host = ""
	}
	for _, m := range team.Members {
		mh, pattern := SplitAddr(m)
		if mh == t.Self {
			mh = ""
		}
		if mh == host && conffile.Matches(pattern, id) {
			return true
		}
	}
	return false
}

// SplitAddr splits HOST:SESSION into the host and the session; the host of a plain session is "".
func SplitAddr(addr string) (host, session string) {
	if h, s, ok := strings.Cut(addr, ":"); ok {
		return h, s
	}
	return "", addr
}

// Access returns what session from may do with session to: the most any team allows that has
// both as members.
func (t *Teams) Access(from, to string) Access {
	best := None
	for _, team := range t.Teams {
		a, _, _ := t.granted(team, from)
		b, _, _ := t.granted(team, to)
		best = max(best, min(a, b))
	}
	return best
}

// Wakes reports whether a message from from wakes to: whether a team that lets them talk wakes.
func (t *Teams) Wakes(from, to string) bool {
	for _, team := range t.Teams {
		a, wake, _ := t.granted(team, to)
		if a < Talk || !wake {
			continue
		}
		if from == "" {
			return true
		}
		if b, _, _ := t.granted(team, from); b >= Talk {
			return true
		}
	}
	return false
}

// WakesAny reports whether any team wakes the session for messages.
func (t *Teams) WakesAny(id string) bool {
	return t.Wakes("", id)
}

// TeamReceivers returns the addresses of the running members of the team name that a message from
// the session from (or "" for a shell) to the whole team goes to: everyone but the sender, each
// once, sessions of this machine before those the relay knows on other hosts. unknown are the
// members on other hosts nothing is known about, because no relay runs. It is an error if the
// members may not talk, if from is not one of them, or if there is nobody to write to.
func (s *Store) TeamReceivers(teams *Teams, name, from string) (to, unknown []string, err error) {
	i := slices.IndexFunc(teams.Teams, func(t Team) bool { return t.Name == name })
	if i < 0 {
		return nil, nil, fmt.Errorf("there is no team %q", name)
	}
	team := teams.Teams[i]
	if a, err := ParseAccess(team.Allow); err != nil || a < Talk {
		return nil, nil, fmt.Errorf("the members of team %q may only see each other, not send messages", name)
	}
	if from != "" && !teams.member(team, from) {
		return nil, nil, fmt.Errorf("this session is not a member of team %q", name)
	}
	list, err := ListSessions()
	if err != nil {
		return nil, nil, err
	}
	for _, x := range list {
		if x.State != screen.StateDead && x.ID != from && teams.member(team, x.ID) {
			to = append(to, x.ID)
		}
	}
	d, fresh := s.Directory()
	if fresh {
		for _, a := range d.Agents {
			if a.Host != teams.Self && teams.member(team, a.Addr()) && !slices.Contains(to, a.Addr()) {
				to = append(to, a.Addr())
			}
		}
	} else {
		for _, m := range team.Members {
			if host, _ := SplitAddr(m); host != "" && host != teams.Self {
				unknown = append(unknown, m)
			}
		}
	}
	if len(to)+len(unknown) == 0 {
		return nil, nil, fmt.Errorf("no other member of team %q is running", name)
	}
	return to, unknown, nil
}

// Has reports whether the session with the given address is a member of the team name.
func (t *Teams) Has(name, addr string) bool {
	return slices.ContainsFunc(t.Teams, func(team Team) bool { return team.Name == name && t.member(team, addr) })
}

// Member reports whether the session belongs to any team.
func (t *Teams) Member(id string) bool {
	for _, team := range t.Teams {
		if t.member(team, id) {
			return true
		}
	}
	return false
}

// Names returns the names, sorted, of the teams the session with the given address belongs to.
func (t *Teams) Names(addr string) []string {
	var names []string
	for _, team := range t.Teams {
		if t.member(team, addr) {
			names = append(names, team.Name)
		}
	}
	slices.Sort(names)
	return names
}

// TeamsPath returns the path of teams.toml.
func TeamsPath() (string, error) {
	dir, err := conffile.Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "teams.toml"), nil
}

// LoadTeams reads and validates the file at path. A missing file has no teams. Like guests.toml,
// it is refused when other users may change it.
func LoadTeams(path string) (*Teams, error) {
	t := &Teams{}
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return t, nil
	}
	if err != nil {
		return nil, err
	}
	if conffile.WritableByOthers(info) {
		return nil, fmt.Errorf("%s may be changed by other users; run chmod go-w on it", path)
	}
	if !conffile.OwnedByUser(info) {
		return nil, fmt.Errorf("%s belongs to another user; it must belong to you", path)
	}
	meta, err := toml.DecodeFile(path, t)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	if undecoded := meta.Undecoded(); len(undecoded) > 0 {
		return nil, fmt.Errorf("%s: unknown setting %s", path, undecoded[0])
	}
	if err := t.Validate(); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	// All of them, so that a team that is renamed or removed does not change the others.
	t.colors = loadColors(path)
	t.colors = t.Colors()
	t.invited, t.invitedErr = loadInvited()
	return t, nil
}

const teamsHeader = "# Teams of agents that may see each other and talk, see `switchboard team --help`.\n\n"

// SaveTeams validates t and writes it to path with mode 0600, replacing the file atomically.
func SaveTeams(path string, t *Teams) error {
	if err := t.Validate(); err != nil {
		return err
	}
	var buf bytes.Buffer
	buf.WriteString(teamsHeader)
	if err := toml.NewEncoder(&buf).Encode(t); err != nil {
		return err
	}
	// The colors come first: if they cannot be saved, the teams stay as they were.
	if err := t.saveColors(path); err != nil {
		return err
	}
	return writeFile(path, buf.Bytes())
}

// writeFile writes data to path with mode 0600 through a temporary file and a rename.
func writeFile(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
