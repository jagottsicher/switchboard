package talk

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/jagottsicher/switchboard/internal/conffile"
	"github.com/jagottsicher/switchboard/internal/mux"
	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/state"
	"github.com/jagottsicher/switchboard/internal/tmux"
)

// listSessions lists the sessions, and lets the teams follow those that were renamed. With
// mux.ErrIncomplete, it returns those it knows.
func listSessions() ([]screen.Session, error) {
	tmux.Tidy()
	list, incomplete := mux.List()
	if incomplete != nil && !errors.Is(incomplete, mux.ErrIncomplete) {
		return nil, incomplete
	}
	if dir, err := state.DefaultDir(); err == nil {
		if err := FollowRenames(dir, list, mux.List); err != nil {
			state.LogError(dir, err.Error())
		}
	}
	return list, incomplete
}

// FollowRenames records the sessions in list, which relist just returned, in the state directory
// dir. A session that has a new name since the last time stays a member of its teams.
func FollowRenames(dir string, list []screen.Session, relist func() ([]screen.Session, error)) error {
	ids := func(list []screen.Session) []string {
		var out []string
		for _, s := range list {
			if s.State != screen.StateDead {
				out = append(out, s.ID)
			}
		}
		return out
	}
	err := state.SyncSessions(dir, ids(list), func() ([]string, error) {
		list, err := relist()
		if errors.Is(err, mux.ErrIncomplete) {
			err = nil // what is missing is forgotten only when its process is gone
		}
		return ids(list), err
	}, func(renames []state.Rename, running []string) error { return followRenames(dir, renames, running) })
	if err != nil {
		return fmt.Errorf("following renamed sessions: %w", err)
	}
	return nil
}

// followRenames changes teams.toml for the renamed sessions and logs the renames.
func followRenames(dir string, renames []state.Rename, running []string) error {
	s, err := Open(dir)
	if err != nil {
		return err
	}
	p, err := TeamsPath()
	if err != nil {
		return err
	}
	if _, err := os.Stat(p); err == nil {
		err := conffile.Edit(p, func() error {
			t, err := LoadTeams(p)
			if err != nil {
				return err
			}
			d, _ := s.Directory()
			t.Self = d.Self
			changed := false
			for _, r := range renames {
				if t.rename(r.Old, r.New, running) {
					changed = true
				}
			}
			if !changed {
				return nil
			}
			return SaveTeams(p, t)
		})
		if err != nil {
			return err
		}
	}
	for _, r := range renames {
		if err := renameInvited(r.Old, r.New, running); err != nil {
			return err
		}
		s.addLog(LogEntry{Event: "renamed", From: PartyOf(r.Old), To: PartyOf(r.New)})
	}
	return nil
}

// globEscaper makes a pattern that matches exactly the name it is given.
var globEscaper = strings.NewReplacer(`\`, `\\`, `*`, `\*`, `?`, `\?`, `[`, `\[`)

// rename keeps the session old, which is now called new, in its teams, and reports whether that
// changed them. A member that names the session gets the new name. A pattern stays, as it is meant
// for other sessions too; the new name joins it where no pattern covers it.
func (t *Teams) rename(old, new string, running []string) (changed bool) {
	oldName, newName := conffile.SessionName(old), conffile.SessionName(new)
	member := globEscaper.Replace(newName)
	if strings.Contains(newName, ":") || ValidMember(member) != nil {
		return false // teams cannot name such a session
	}
	// Another session may have the old name as well, and is a member by it.
	shared := slices.ContainsFunc(running, func(id string) bool {
		return id != new && conffile.SessionName(id) == oldName
	})
	for i := range t.Teams {
		team := &t.Teams[i]
		if !t.member(*team, old) {
			continue
		}
		at := len(team.Members)
		var kept []string
		for _, m := range team.Members {
			host, p := SplitAddr(m)
			byID := p == old
			byName := (p == oldName || p == globEscaper.Replace(oldName)) && !shared
			if (host == "" || host == t.Self) && (byID || byName) {
				at = min(at, len(kept))
				changed = true
				continue
			}
			kept = append(kept, m)
		}
		team.Members = kept
		if !t.member(*team, new) {
			team.Members = slices.Insert(kept, min(at, len(kept)), member)
			changed = true
		}
	}
	return changed
}
