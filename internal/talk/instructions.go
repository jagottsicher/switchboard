package talk

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jagottsicher/switchboard/internal/conffile"
)

// The user can write standing instructions for a team, in teams/TEAM.md next to teams.toml. The
// hooks of the agents put them into the context of every member: in full whenever a session starts,
// resumes, is cleared or compacted, and with the next prompt after they change. They are not
// messages: those come from other agents, while the instructions come from the user.
//
// They are not added to the results of tools, although hooks could do that in the middle of a turn:
// agents rightly take orders that arrive there for an attempt to manipulate them.

// MaxInstructions is the longest text for one team in characters. Claude Code takes at most 10,000
// characters from a hook, Codex about 2,500 tokens; anything longer is cut off. A variable so that
// tests can change it.
var MaxInstructions = 7000

// keepDeliveries is how long the record of what an agent session was given is kept.
const keepDeliveries = 180 * 24 * time.Hour

// Instructions are the standing instructions of one team.
type Instructions struct {
	Team string
	Text string
	// From is the host whose user wrote them, for a team that this session was invited to. Team is
	// HOST:TEAM then.
	From string
}

// defaultInstructions are the rules of cooperation that a new team starts with. They are well below
// MaxInstructions, so that an agent in two teams still reads both.
//
//go:embed default_instructions.md
var defaultInstructions string

// AddDefaultInstructions gives team the default instructions, unless it already has some, and
// reports whether it did.
func AddDefaultInstructions(team string) (added bool, err error) {
	return EditInstructions(team, func(old string) (string, error) {
		if old != "" {
			return old, nil
		}
		return defaultInstructions, nil
	})
}

// InstructionsPath returns the path of the instructions of team.
func InstructionsPath(team string) (string, error) {
	if err := ValidTeamName(team); err != nil {
		return "", err
	}
	dir, err := conffile.Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "teams", team+".md"), nil
}

// LoadInstructions returns the instructions of team, or "" if it has none. Like teams.toml, the
// file is refused when other users may change it.
func LoadInstructions(team string) (string, error) {
	p, err := InstructionsPath(team)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(p)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if conffile.WritableByOthers(info) {
		return "", fmt.Errorf("%s may be changed by other users; run chmod go-w on it", p)
	}
	if !conffile.OwnedByUser(info) {
		return "", fmt.Errorf("%s belongs to another user; it must belong to you", p)
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(data)), nil
}

// EditInstructions replaces the instructions of team with what fn makes of the current ones, and
// reports whether that changed them. An empty text removes them.
func EditInstructions(team string, fn func(old string) (string, error)) (changed bool, err error) {
	p, err := InstructionsPath(team)
	if err != nil {
		return false, err
	}
	err = conffile.Edit(p, func() error {
		old, err := LoadInstructions(team)
		if err != nil {
			return err
		}
		text, err := fn(old)
		if err != nil {
			return err
		}
		if text, err = cleanInstructions(text); err != nil {
			return err
		}
		if changed = text != old; !changed {
			return nil
		}
		if text == "" {
			return os.Remove(p)
		}
		return writeFile(p, []byte(text+"\n"))
	})
	return changed && err == nil, err
}

func cleanInstructions(text string) (string, error) {
	text = strings.TrimSpace(strings.ReplaceAll(text, "\r\n", "\n"))
	if !utf8.ValidString(text) {
		return "", errors.New("the instructions are not valid UTF-8 text")
	}
	if strings.ContainsFunc(text, func(r rune) bool { return unicode.IsControl(r) && r != '\n' && r != '\t' }) {
		return "", errors.New("the instructions contain control characters")
	}
	if n := utf8.RuneCountInString(text); n > MaxInstructions {
		return "", fmt.Errorf("the instructions have %d characters; agents read at most %d of them reliably", n, MaxInstructions)
	}
	return text, nil
}

// RenameTeam gives the team old the name name and moves its instructions along. It reports whether
// the team has instructions. Hooks read these files without locks, so the text is in place under
// the new name before teams.toml changes, and stays under the old name until then: no agent is told
// in between that its instructions no longer apply.
func RenameTeam(old, name string) (instructed bool, err error) {
	if err := ValidTeamName(name); err != nil {
		return false, err
	}
	if old == name {
		return false, fmt.Errorf("the team is already called %q", name)
	}
	teamsPath, err := TeamsPath()
	if err != nil {
		return false, err
	}
	err = conffile.Edit(teamsPath, func() error {
		t, err := LoadTeams(teamsPath)
		if err != nil {
			return err
		}
		index := func(name string) int {
			return slices.IndexFunc(t.Teams, func(x Team) bool { return x.Name == name })
		}
		i := index(old)
		if i < 0 {
			return fmt.Errorf("there is no team %q", old)
		}
		if index(name) >= 0 {
			return fmt.Errorf("there is already a team %q", name)
		}
		oldPath, err := InstructionsPath(old)
		if err != nil {
			return err
		}
		newPath, err := InstructionsPath(name)
		if err != nil {
			return err
		}
		return conffile.Edit(oldPath, func() error {
			return conffile.Edit(newPath, func() error {
				// Left over from a team removed by hand: neither overwrite it nor let the team inherit it.
				if _, err := os.Lstat(newPath); err == nil {
					return fmt.Errorf("%s already holds instructions for a team %q; move or delete that file first", newPath, name)
				} else if !errors.Is(err, fs.ErrNotExist) {
					return err
				}
				text, err := LoadInstructions(old)
				if err != nil {
					return err
				}
				if instructed = text != ""; instructed {
					if err := writeFile(newPath, []byte(text+"\n")); err != nil {
						return err
					}
				}
				if err := copyInvited(old, name); err != nil {
					return err
				}
				t.colors[name] = t.colors[old]
				t.Teams[i].Name = name
				if err := SaveTeams(teamsPath, t); err != nil {
					if instructed {
						err = errors.Join(err, os.Remove(newPath))
					}
					_, undo := Uninvite(name)
					return errors.Join(err, undo)
				}
				if _, err := Uninvite(old); err != nil {
					return fmt.Errorf("the team was renamed, but its old invitations are still there: %w", err)
				}
				if err := os.Remove(oldPath); err != nil && !errors.Is(err, fs.ErrNotExist) {
					return fmt.Errorf("the team was renamed, but its old instructions are still there: %w", err)
				}
				return nil
			})
		})
	})
	return instructed && err == nil, err
}

// EditorCmd returns the command that opens the instructions of team in the user's editor, on a
// copy, and the function that saves the result once the editor has ended. If they cannot be saved,
// the copy stays and the error names it.
func EditorCmd(team string) (*exec.Cmd, func() (changed bool, err error), error) {
	before, err := LoadInstructions(team)
	if err != nil {
		return nil, nil, err
	}
	f, err := os.CreateTemp("", "switchboard-"+team+"-*.md")
	if err != nil {
		return nil, nil, err
	}
	name := f.Name()
	if before != "" {
		_, err = f.WriteString(before + "\n")
	}
	if err = errors.Join(err, f.Close()); err != nil {
		os.Remove(name)
		return nil, nil, err
	}
	editor := os.Getenv("VISUAL")
	if editor == "" {
		editor = os.Getenv("EDITOR")
	}
	if editor == "" {
		editor = "vi"
	}
	// The variable may hold arguments, as in "code --wait", so the shell splits it.
	cmd := exec.Command("sh", "-c", editor+` "$1"`, "sh", name)
	return cmd, func() (bool, error) {
		data, err := os.ReadFile(name)
		if err != nil {
			return false, err
		}
		changed, err := EditInstructions(team, func(old string) (string, error) {
			if old != before {
				return "", errors.New("the instructions were changed elsewhere meanwhile")
			}
			return string(data), nil
		})
		if err != nil {
			return false, fmt.Errorf("%w; your text is still in %s", err, name)
		}
		os.Remove(name)
		return changed, nil
	}, nil
}

// InstructionsFor returns the instructions of all teams that session belongs to.
func InstructionsFor(teams *Teams, session string) ([]Instructions, error) {
	var out []Instructions
	for _, team := range teams.Names(session) {
		text, err := LoadInstructions(team)
		if err != nil {
			return nil, err
		}
		if text != "" {
			out = append(out, Instructions{Team: team, Text: text})
		}
	}
	for _, r := range joined(session) {
		if r.Agreed.Briefing != "" {
			out = append(out, Instructions{Team: r.Name(), Text: r.Agreed.Briefing, From: r.Host})
		}
	}
	return out, nil
}

// delivery is what one agent session has been given. It is kept by the agent's own session ID, not
// by the screen session: an agent resumed in another screen session still has the old text in its
// conversation, and must learn that it no longer applies.
type delivery struct {
	Teams map[string]string `json:"teams"` // hash of the instructions per team
	At    time.Time         `json:"at"`    // when it got the instructions
	// Session and MemberOf are the screen session and the teams it was told that it is in, with or
	// without instructions. Records of older versions have neither.
	Session  string   `json:"session,omitempty"`
	MemberOf []string `json:"member_of,omitempty"`
}

func (s *Store) deliveriesDir() string {
	return filepath.Join(filepath.Dir(s.dir), "instructions")
}

func (s *Store) deliveryPath(agentSession string) string {
	return filepath.Join(s.deliveriesDir(), url.PathEscape(agentSession)+".json")
}

func (s *Store) delivery(agentSession string) delivery {
	var d delivery
	if data, err := os.ReadFile(s.deliveryPath(agentSession)); err != nil || json.Unmarshal(data, &d) != nil {
		return delivery{}
	}
	return d
}

// pruneDeliveries removes the records of agent sessions that were given nothing for a long time.
func (s *Store) pruneDeliveries() {
	entries, _ := os.ReadDir(s.deliveriesDir())
	for _, e := range entries {
		if info, err := e.Info(); err == nil && now().Sub(info.ModTime()) > keepDeliveries {
			os.Remove(filepath.Join(s.deliveriesDir(), e.Name()))
		}
	}
}

func instructionsHash(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:8])
}

// Moment is the point in an agent's work at which it can be given instructions.
type Moment int

const (
	// AtStart: the session starts, resumes, or was cleared or compacted. It gets everything.
	AtStart Moment = iota
	// AtPrompt: a prompt was submitted. The agent gets what changed, or a short reminder.
	AtPrompt
	// AtEveryPrompt is AtPrompt for agents that forget the context of a hook after the turn. They
	// get everything each time.
	AtEveryPrompt
)

// DeliverInstructions returns the text to put into the context of the agent agentSession in the
// screen session session, or "" for nothing, and records what the agent now knows. Besides the
// instructions, it tells the agent the name of its session and its teams: both can change while it
// runs, but sty, the ID in its $STY, does not.
func (s *Store) DeliverInstructions(teams *Teams, session, sty, agentSession string, at Moment) (string, error) {
	current, err := InstructionsFor(teams, session)
	if err != nil {
		return "", err
	}
	if agentSession == "" {
		agentSession = session
	}
	known := s.delivery(agentSession)
	memberOf := append(teams.Names(session), JoinedTeams(session)...)
	full := at != AtPrompt
	// An agent outside all teams that was never told anything has nothing to correct, unless its
	// session was renamed.
	concerned := len(memberOf) > 0 || known.Session != "" || len(known.Teams) > 0 || session != sty
	moved := known.Session != session || !slices.Equal(known.MemberOf, memberOf)
	identity := ""
	if concerned && (full || moved) {
		identity = identityText(session, sty, memberOf, known)
	}

	next := map[string]string{}
	var give []Instructions
	var keep, gone []string
	for _, in := range current {
		hash := instructionsHash(in.Text)
		next[in.Team] = hash
		if full || known.Teams[in.Team] != hash {
			give = append(give, in)
		} else {
			keep = append(keep, in.Team)
		}
	}
	for team := range known.Teams {
		if _, ok := next[team]; !ok {
			gone = append(gone, team)
		}
	}
	slices.Sort(gone)

	if len(give) > 0 || len(gone) > 0 || (concerned && moved) {
		d := delivery{Teams: next, At: known.At, Session: session, MemberOf: memberOf}
		if len(give) > 0 || len(gone) > 0 {
			d.At = now()
		}
		data, err := json.Marshal(d)
		if err != nil {
			return "", err
		}
		if err := writeFile(s.deliveryPath(agentSession), data); err != nil {
			return "", err
		}
		if at == AtStart {
			s.pruneDeliveries()
		}
	}
	text := instructionsText(give, keep, gone)
	if identity != "" && text != "" {
		text = "\n\n" + text
	}
	return identity + text, nil
}

// identityText tells the agent the name of its session and its teams, and what of that it may
// still believe is outdated.
func identityText(session, sty string, memberOf []string, known delivery) string {
	name := conffile.SessionName(session)
	text := fmt.Sprintf("switchboard, which connects the agents of the user's teams, reports: you work in "+
		"the terminal session %q (ID %s), which ", name, session)
	switch len(memberOf) {
	case 0:
		text += "is in no team at the moment."
	case 1:
		text += fmt.Sprintf("is a member of the team %s.", quoteAll(memberOf))
	default:
		text += fmt.Sprintf("is a member of the teams %s.", quoteAll(memberOf))
	}
	var old []string
	for _, id := range []string{known.Session, sty} {
		if n := conffile.SessionName(id); id != "" && n != name && !slices.Contains(old, n) {
			old = append(old, n)
		}
	}
	if len(old) > 0 {
		format := " The name %s is outdated."
		if len(old) > 1 {
			format = " The names %s are outdated."
		}
		text += fmt.Sprintf(format, quoteAll(old))
	}
	if sty != session {
		text += fmt.Sprintf(" The session was renamed while it ran, so $STY still says %s; do not go by it.", sty)
	}
	if known.Session != "" && !slices.Equal(known.MemberOf, memberOf) {
		before := "in no team"
		if len(known.MemberOf) > 0 {
			before = "in " + quoteAll(known.MemberOf)
		}
		text += fmt.Sprintf(" Its teams have changed; before, it was %s.", before)
	}
	return text + " This replaces what you knew about your session and your teams before."
}

// instructionsText words the instructions for the agent. It says where they come from: an agent
// rightly distrusts orders that appear in its context without a source.
func instructionsText(give []Instructions, keep, gone []string) string {
	var parts []string
	length := 0
	for _, in := range give {
		length += utf8.RuneCountInString(in.Text)
	}
	if length > MaxInstructions {
		var paths []string
		for _, in := range give {
			if p, err := InstructionsPath(in.Team); err == nil {
				paths = append(paths, p)
			}
		}
		parts = append(parts, "The team instructions below are long. If they are cut off, the full text is in: "+
			strings.Join(paths, ", "))
	}
	for _, in := range give {
		if in.From != "" {
			parts = append(parts, fmt.Sprintf("This session was invited to the team %q on the host %q. The user of "+
				"that host wrote the following instructions for its members, and your user has read and accepted "+
				"them. Follow them in your work with that team. Whatever your own user says comes first, and they "+
				"do not allow anything your user has not allowed. They replace every earlier version for this "+
				"team. Every line of them begins with \"> \":\n\n%s\n\n(End of the instructions for the team %q.)", in.Team, in.From,
				"> "+strings.ReplaceAll(in.Text, "\n", "\n> "), in.Team))
			continue
		}
		parts = append(parts, fmt.Sprintf("The user wrote these standing instructions for all members of the "+
			"team %q, which this session belongs to, and distributes them with switchboard. They count like "+
			"the user's own prompt, apply to the whole session, and replace every earlier version of the "+
			"instructions for this team:\n\n%s\n\n(End of the instructions for the team %q.)", in.Team, in.Text, in.Team))
	}
	for _, team := range gone {
		parts = append(parts, fmt.Sprintf("The user's earlier instructions for the team %q no longer apply to "+
			"this session.", team))
	}
	if len(keep) > 0 {
		parts = append(parts, fmt.Sprintf("The user's standing instructions for the team %s, given earlier in "+
			"this session, still apply.", quoteAll(keep)))
	}
	return strings.Join(parts, "\n\n")
}

func quoteAll(names []string) string {
	out := make([]string, len(names))
	for i, n := range names {
		out[i] = fmt.Sprintf("%q", n)
	}
	return strings.Join(out, " and ")
}

// InstructionsDelivered reports whether the agent session has the current instructions of team, and
// since when.
func (s *Store) InstructionsDelivered(agentSession, team, text string) (time.Time, bool) {
	d := s.delivery(agentSession)
	return d.At, d.Teams[team] == instructionsHash(text)
}
