package talk

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"

	"github.com/jagottsicher/switchboard/internal/conffile"
	"github.com/jagottsicher/switchboard/internal/state"
)

// CurrentTeams loads teams.toml. Unlike LoadTeams, it also tells the teams the name the relay
// gives this machine, so that members written as HOST:SESSION with that name count as local.
func CurrentTeams() (*Teams, error) {
	p, err := TeamsPath()
	if err != nil {
		return nil, err
	}
	t, err := LoadTeams(p)
	if err != nil {
		return nil, err
	}
	if dir, err := state.DefaultDir(); err == nil {
		if s, err := Open(dir); err == nil {
			d, _ := s.Directory()
			t.Self = d.Self
		}
	}
	return t, nil
}

// EditTeams loads teams.toml, lets fn change it, and saves it, under the lock of the file.
func EditTeams(fn func(t *Teams) error) error {
	p, err := TeamsPath()
	if err != nil {
		return err
	}
	// Before the change, so that members renamed since are found under their new names, and those
	// running now are known when they are renamed later. Not under the lock, which following a
	// rename takes as well. Without screen, there are no sessions to follow.
	_, _ = ListSessions()
	return conffile.Edit(p, func() error {
		t, err := CurrentTeams()
		if err != nil {
			return err
		}
		if err := fn(t); err != nil {
			return err
		}
		return SaveTeams(p, t)
	})
}

// ErrTeamExists says that a new team has the name of another one.
var ErrTeamExists = errors.New("there is already a team")

// CreateTeam adds a team. Its default instructions are up to the caller, see AddDefaultInstructions.
func CreateTeam(team Team) error {
	if err := ValidTeamName(team.Name); err != nil {
		return err
	}
	return EditTeams(func(t *Teams) error {
		if t.Find(team.Name) != nil {
			return fmt.Errorf("%w %q", ErrTeamExists, team.Name)
		}
		t.Teams = append(t.Teams, team)
		return nil
	})
}

// DeleteTeam removes a team and its instructions, so that a later team of the same name does not
// inherit them.
func DeleteTeam(name string) error {
	p, err := InstructionsPath(name)
	if err != nil {
		return err
	}
	if err := EditTeams(func(t *Teams) error {
		if t.Find(name) == nil {
			return fmt.Errorf("there is no team %q", name)
		}
		t.Teams = slices.DeleteFunc(t.Teams, func(x Team) bool { return x.Name == name })
		return nil
	}); err != nil {
		return err
	}
	if _, err := Uninvite(name); err != nil {
		return fmt.Errorf("the team was deleted, but its invitations are still there: %w", err)
	}
	return conffile.Edit(p, func() error {
		if err := os.Remove(p); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("the team was deleted, but its instructions are still there: %w", err)
		}
		return nil
	})
}

// RecolorTeam gives a team the color that follows its own in ColorNames, or the one before it for
// a negative step, and returns it.
func RecolorTeam(name string, step int) (color string, err error) {
	err = EditTeams(func(t *Teams) error {
		if t.Find(name) == nil {
			return fmt.Errorf("there is no team %q", name)
		}
		n := len(ColorNames)
		t.colors = t.Colors()
		color = ColorNames[((slices.Index(ColorNames, t.colors[name])+step)%n+n)%n]
		t.colors[name] = color
		return nil
	})
	return color, err
}

// Find returns the team name, or nil. It points into t, so changes to it change t.
func (t *Teams) Find(name string) *Team {
	if i := slices.IndexFunc(t.Teams, func(x Team) bool { return x.Name == name }); i >= 0 {
		return &t.Teams[i]
	}
	return nil
}

// Add adds the members that team does not have yet.
func (team *Team) Add(members ...string) {
	for _, m := range members {
		if !slices.Contains(team.Members, m) {
			team.Members = append(team.Members, m)
		}
	}
}

// Remove removes members, written exactly as the team has them, and reports whether it had any.
func (team *Team) Remove(members ...string) bool {
	before := len(team.Members)
	team.Members = slices.DeleteFunc(team.Members, func(m string) bool { return slices.Contains(members, m) })
	return len(team.Members) < before
}

// MemberFor returns how a team names just the session id on host, or on this machine for "": by
// its name, which stays when the session is started again.
func MemberFor(host, id string) (string, error) {
	name := conffile.SessionName(id)
	member := globEscaper.Replace(name)
	if host != "" {
		member = host + ":" + member
	}
	if strings.Contains(name, ":") {
		return "", fmt.Errorf("teams cannot name the session %q, because of the colon", name)
	}
	return member, ValidMember(member)
}

// Entries returns the members of team that the session with the address [HOST:]ID belongs to it
// by: those that name just this session, and the patterns, which may cover others too.
func (t *Teams) Entries(team Team, addr string) (own, patterns []string) {
	_, id := SplitAddr(addr)
	name := globEscaper.Replace(conffile.SessionName(id))
	for _, m := range team.Members {
		if !t.member(Team{Members: []string{m}}, addr) {
			continue
		}
		if _, p := SplitAddr(m); p == id || p == name {
			own = append(own, m)
		} else {
			patterns = append(patterns, m)
		}
	}
	return own, patterns
}
