package main

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/jagottsicher/switchboard/internal/answer"
	"github.com/jagottsicher/switchboard/internal/chat"
	"github.com/jagottsicher/switchboard/internal/conffile"
	"github.com/jagottsicher/switchboard/internal/config"
	"github.com/jagottsicher/switchboard/internal/guests"
	"github.com/jagottsicher/switchboard/internal/host"
	"github.com/jagottsicher/switchboard/internal/mux"
	"github.com/jagottsicher/switchboard/internal/restore"
	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/sessions"
	"github.com/jagottsicher/switchboard/internal/state"
	"github.com/jagottsicher/switchboard/internal/talk"
)

// Swappable for tests.
var (
	completeScreens = mux.List
	completeDialog  = func(id string, window int) (answer.Dialog, error) { return answer.Read(id, window) }
)

// place is a session as completion offers it.
type place struct {
	host, id, name string
	twice          bool // another session of the host has the same name
	status         state.Status
	text           string
	window         string
}

// stateDir returns the state directory if there is one; completion must not create it.
func stateDir() (string, bool) {
	dir, err := state.DefaultDir()
	if err != nil {
		return "", false
	}
	_, err = os.Stat(dir)
	return dir, err == nil
}

// join puts the parts of a description together that are not empty.
func join(parts ...string) string {
	return strings.Join(slices.DeleteFunc(parts, func(s string) bool { return s == "" }), " · ")
}

// localPlaces returns the sessions of this machine that run, those that need attention first.
// switchboard list reads the screen of each, which takes too long here; the status is the one
// last reported.
func localPlaces() []place {
	list, err := completeScreens()
	if err != nil {
		return nil
	}
	var store *state.Store
	if dir, ok := stateDir(); ok {
		if _, err := os.Stat(filepath.Join(dir, "sessions")); err == nil {
			store, _ = state.Open(dir)
		}
	}
	var out []place
	for _, s := range list {
		if s.State == screen.StateDead {
			continue
		}
		p := place{id: s.ID, name: s.Name, text: string(s.State)}
		if store != nil {
			if rec, ok, _ := store.Get(s.ID); ok {
				p.status, p.window = rec.Status, rec.Window
				p.text = join(string(rec.Status), sessions.Shorten(rec.Message, 60), rec.Cwd)
			}
		}
		if s.ID == ownSession() {
			p.text = join("this session", p.text)
		}
		out = append(out, p)
	}
	return arrange(out)
}

// arrange marks names that occur twice and sorts by how much a session needs attention.
func arrange(places []place) []place {
	count := map[string]int{}
	for _, p := range places {
		count[p.name]++
	}
	order := []state.Status{state.StatusWaiting, state.StatusIdle, state.StatusWorking}
	rank := func(p place) int {
		if i := slices.Index(order, p.status); i >= 0 {
			return i
		}
		return len(order)
	}
	for i := range places {
		places[i].twice = count[places[i].name] > 1
	}
	sort.SliceStable(places, func(i, j int) bool {
		if a, b := rank(places[i]), rank(places[j]); a != b {
			return a < b
		}
		return places[i].name < places[j].name
	})
	return places
}

// knownRecent is how old the last listing of a host may be to be taken as it is.
const knownRecent = 10 * time.Second

// remotePlaces returns the sessions of a host of the configuration: those it was last seen with,
// or, if that was a while ago and a connection to it is open, those that run now. ok is false if
// nothing is known.
func remotePlaces(hc config.Host, ask bool) (places []place, ok bool) {
	known, ok := host.ReadKnown(hc.Name)
	age := time.Since(known.At)
	byID := map[string]host.KnownSession{}
	for _, s := range known.Sessions {
		byID[s.ID] = s
	}
	ids, stale := make([]string, 0, len(known.Sessions)), ""
	for _, s := range known.Sessions {
		ids = append(ids, s.ID)
	}
	if ok && age > time.Minute {
		stale = "seen " + sessions.Age(known.At) + " ago"
	}
	if ask && !hc.RelayOnly && (!ok || age > knownRecent) {
		ctx, cancel := context.WithTimeout(context.Background(), completionTimeout*2/3)
		defer cancel()
		if r, err := host.NewRemote(hc.Name, hc.SSH, hc.Binary).Connected(ctx); err == nil {
			if list, err := r.RunningSessions(ctx); err == nil {
				ids, stale, ok = ids[:0], "", true
				for _, s := range list {
					if s.State != screen.StateDead {
						ids = append(ids, s.ID)
					}
				}
			}
		}
	}
	for _, id := range ids {
		_, name, _ := strings.Cut(id, ".")
		s := byID[id]
		places = append(places, place{host: hc.Name, id: id, name: name, status: s.Status,
			text: join(string(s.Status), sessions.Shorten(s.Message, 60), stale)})
	}
	return arrange(places), ok
}

func configHosts(relayOnly bool) []config.Host {
	cfg, err := config.Load()
	if err != nil {
		return nil
	}
	return slices.DeleteFunc(cfg.Hosts, func(h config.Host) bool { return h.RelayOnly && !relayOnly })
}

// spelled returns p as it is typed: by its name, or by its full ID if word starts with a digit of
// it or the name is not enough.
func (p place) spelled(word string) choice {
	prefix := ""
	if p.host != "" {
		prefix = p.host + ":"
	}
	c := choice{value: prefix + p.name, text: p.text}
	full := prefix + p.id
	switch {
	case p.twice:
		c.value, c.also = full, prefix+p.name
		c.text = join(p.text, "one of several of this name")
	case len(word) > len(prefix) && strings.HasPrefix(full, word) && !strings.HasPrefix(c.value, word):
		c.value = full
	}
	return c
}

// sessionChoices offers the sessions of this machine that keep lets through, and those of the
// configured hosts. A host whose sessions are not known is offered by its name.
func sessionChoices(word string, keep func(place) bool) offer {
	hostName, _, atHost := strings.Cut(word, ":")
	hosts := configHosts(false)
	atHost = atHost && slices.ContainsFunc(hosts, func(h config.Host) bool { return h.Name == hostName })
	var o offer
	if !atHost {
		for _, p := range localPlaces() {
			if keep == nil || keep(p) {
				o.choices = append(o.choices, p.spelled(word))
			}
		}
		o.hint = "no session matches; switchboard list shows what runs"
	}
	for _, h := range hosts {
		if atHost && h.Name != hostName {
			continue
		}
		places, ok := remotePlaces(h, atHost)
		if !ok || len(places) == 0 {
			if atHost && ok {
				return hint("no session runs on %s", h.Name)
			}
			if atHost {
				return hint("nothing is known about the sessions of %s yet; switchboard list --on %s asks it", h.Name, h.Name)
			}
			o.choices = append(o.choices, choice{value: h.Name + ":", text: "sessions on this host"})
			continue
		}
		for _, p := range places {
			o.choices = append(o.choices, p.spelled(word))
		}
	}
	return o
}

func anySession(_ *cobra.Command, _ []string, word string) offer { return sessionChoices(word, nil) }

// otherSession leaves out the session the shell runs in, which cannot be attached to itself.
func otherSession(_ *cobra.Command, _ []string, word string) offer {
	return sessionChoices(word, func(p place) bool { return p.id != ownSession() })
}

// waitingSession offers the sessions whose agents wait, or all if none is known to.
func waitingSession(_ *cobra.Command, _ []string, word string) offer {
	o := sessionChoices(word, func(p place) bool { return p.status == state.StatusWaiting })
	if slices.ContainsFunc(o.choices, func(c choice) bool { return strings.HasPrefix(c.value, word) }) {
		return o
	}
	return sessionChoices(word, nil)
}

// located finds the session that query names, without asking a host that has no open connection.
func located(query string) (place, *host.Remote, bool) {
	var r *host.Remote
	places := []place(nil)
	hostName, rest, ok := strings.Cut(query, ":")
	i := -1
	hosts := configHosts(false)
	if ok {
		i = slices.IndexFunc(hosts, func(h config.Host) bool { return h.Name == hostName })
	}
	if i >= 0 {
		ctx, cancel := context.WithTimeout(context.Background(), completionTimeout/3)
		defer cancel()
		var err error
		if r, err = host.NewRemote(hosts[i].Name, hosts[i].SSH, hosts[i].Binary).Connected(ctx); err != nil {
			return place{}, nil, false
		}
		places, _ = remotePlaces(hosts[i], false)
		query = rest
	} else {
		places = localPlaces()
	}
	for _, p := range places {
		pid, _, _ := strings.Cut(p.id, ".")
		if query == p.id || query == pid || query == p.name && !p.twice {
			return p, r, true
		}
	}
	return place{}, nil, false
}

// dialogChoice offers the choices of the dialog that the session shows now. A choice may be typed
// without quotes, as several words; then what is left of it is offered.
func dialogChoice(cmd *cobra.Command, args []string, word string) offer {
	p, r, ok := located(args[0])
	if !ok {
		return hint("the exact text of a choice; switchboard answer %s lists them", args[0])
	}
	window, _ := strconv.Atoi(p.window)
	if w := flagValue(cmd, "window"); w != "" {
		window, _ = strconv.Atoi(w)
	}
	var d answer.Dialog
	var err error
	if r != nil {
		var s screen.Session
		if s, window, err = r.Find(p.id); err == nil {
			d, err = r.ReadDialog(s.ID, window)
		}
	} else {
		d, err = completeDialog(p.id, window)
	}
	if err != nil {
		return hint("%s: %v", args[0], err)
	}
	given := strings.Join(args[1:], " ")
	if slices.ContainsFunc(d.Options, func(o string) bool { return strings.EqualFold(o, given) }) {
		return remainingFlags(cmd)
	}
	var o offer
	for _, label := range d.Options {
		if given != "" {
			if len(label) <= len(given) || !strings.EqualFold(label[:len(given)+1], given+" ") {
				continue
			}
			label = label[len(given)+1:]
		}
		o.choices = append(o.choices, choice{value: label, text: d.Question})
	}
	o.hint = "no choice of the dialog starts like this"
	return o
}

func screenWindow(_ *cobra.Command, args []string, _ string) offer {
	o := offer{choices: []choice{{value: "0", text: "the first window"}}}
	if len(args) > 0 {
		if p, _, ok := located(args[0]); ok && p.window != "" && p.window != "0" {
			o.choices = append([]choice{{value: p.window, text: "the window the agent reported"}}, o.choices...)
		}
	}
	return o
}

// fullSessionID offers screen IDs of this machine, for flags that take nothing else.
func fullSessionID(*cobra.Command, []string, string) offer {
	var o offer
	for _, p := range localPlaces() {
		o.choices = append(o.choices, choice{value: p.id, text: p.text, also: p.name})
	}
	return o
}

// sessionPattern offers the names of the sessions of this machine, without their PIDs: teams and
// shares are about names, so that they cover a session that is started again.
func sessionPattern(*cobra.Command, []string, string) offer {
	o := offer{hint: "a session name, or a pattern such as 'api-*' in quotes"}
	for _, p := range localPlaces() {
		o.choices = append(o.choices, choice{value: p.name, text: p.text})
	}
	return o
}

func newSession(cmd *cobra.Command, args []string, word string) offer {
	if afterDash() {
		return offer{files: true}
	}
	if len(args) > 0 {
		o := remainingFlags(cmd)
		o.hint = ""
		o.choices = append([]choice{{value: "--", text: "then the command to run", flag: true}}, o.choices...)
		return o
	}
	o := hint("a name for the new session")
	// The directory is what sessions are mostly named after.
	dir := flagValue(cmd, "directory")
	if dir == "" {
		dir, _ = os.Getwd()
	}
	name := filepath.Base(dir)
	taken := slices.ContainsFunc(localPlaces(), func(p place) bool { return p.name == name })
	if !taken && screen.ValidateName(name) == nil {
		o.choices = []choice{{value: name, text: "the name of the directory"}}
	}
	return o
}

// environment offers variables for -e: the proxy of the configuration and the ones of the shell.
func environment(_ *cobra.Command, _ []string, word string) offer {
	o := hint("NAME=VALUE")
	if cfg, err := config.Load(); err == nil && cfg.Start.Proxy != "" {
		o.choices = append(o.choices, choice{value: config.BaseURLEnv + "=" + cfg.Start.Proxy, text: "the proxy of the configuration"})
	}
	if strings.Contains(word, "=") {
		return o
	}
	var names []string
	for _, v := range os.Environ() {
		name, _, ok := strings.Cut(v, "=")
		if ok && envAssignment.MatchString(name+"=") && (name != config.BaseURLEnv || len(o.choices) == 0) {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	for _, n := range names {
		o.choices = append(o.choices, choice{value: n + "="})
	}
	return o
}

func restorable(cmd *cobra.Command, args []string, _ string) offer {
	if cmd.Flags().Changed("on") || cmd.Flags().Changed("all") {
		return hint("the name of a session; switchboard restore -n with the same flags lists them")
	}
	dir, ok := stateDir()
	running, err := completeScreens()
	if !ok || err != nil {
		return hint("nothing to restore")
	}
	var o offer
	for _, e := range restore.Waiting(dir, running) {
		o.choices = append(o.choices, choice{value: e.Name, text: join(e.Dir, e.Command)})
	}
	o.choices = without(o.choices, args...)
	if len(o.choices) == 0 {
		return remainingFlags(cmd)
	}
	return o
}

func knownAccount(*cobra.Command, []string, string) offer {
	o := hint("the account the limits belong to")
	dir, ok := stateDir()
	if !ok {
		return o
	}
	entries, _ := os.ReadDir(filepath.Join(dir, "sessions"))
	if len(entries) == 0 {
		return o
	}
	store, err := state.Open(dir)
	if err != nil {
		return o
	}
	records, _ := store.All()
	for _, rec := range records {
		o.choices = append(o.choices, choice{value: rec.Account})
	}
	sort.Slice(o.choices, func(i, j int) bool { return o.choices[i].value < o.choices[j].value })
	return o
}

// Hosts.

func configuredHost(cmd *cobra.Command, _ []string, _ string) offer {
	o := hint("no hosts in the configuration; switchboard host install HOST adds one")
	for _, h := range configHosts(false) {
		text := "ssh " + h.SSH
		if k, ok := host.ReadKnown(h.Name); ok {
			text = join(text, fmt.Sprintf("%d %s, seen %s ago", len(k.Sessions),
				plural(len(k.Sessions), "session", "sessions"), sessions.Age(k.At)))
		}
		o.choices = append(o.choices, choice{value: h.Name, text: text})
	}
	o.choices = without(o.choices, flagValues(cmd, "on")...)
	return o
}

func hostToInstall(*cobra.Command, []string, string) offer {
	o := hint("a host of the configuration or of ~/.ssh/config")
	for _, h := range configHosts(false) {
		o.choices = append(o.choices, choice{value: h.Name, text: "in the configuration"})
	}
	if home, err := os.UserHomeDir(); err == nil {
		for _, alias := range sshAliases(filepath.Join(home, ".ssh"), "config", 0) {
			o.choices = append(o.choices, choice{value: alias, text: "from ~/.ssh/config"})
		}
	}
	return o
}

// sshAliases returns the hosts named in the ssh configuration file name, and in those it includes.
func sshAliases(dir, name string, depth int) []string {
	if strings.HasPrefix(name, "~/") {
		name = filepath.Join(filepath.Dir(dir), name[2:])
	} else if !filepath.IsAbs(name) {
		name = filepath.Join(dir, name)
	}
	f, err := os.Open(name)
	if err != nil {
		return nil
	}
	defer f.Close()
	var out []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fields := strings.Fields(strings.Replace(sc.Text(), "=", " ", 1))
		if len(fields) < 2 {
			continue
		}
		switch strings.ToLower(fields[0]) {
		case "host":
			for _, alias := range fields[1:] {
				if !strings.ContainsAny(alias, "*?!\"") {
					out = append(out, alias)
				}
			}
		case "include":
			for _, pattern := range fields[1:] {
				if depth >= 3 {
					break
				}
				if strings.HasPrefix(pattern, "~/") {
					pattern = filepath.Join(filepath.Dir(dir), pattern[2:])
				} else if !filepath.IsAbs(pattern) {
					pattern = filepath.Join(dir, pattern)
				}
				paths, _ := filepath.Glob(pattern)
				for _, p := range paths {
					out = append(out, sshAliases(dir, p, depth+1)...)
				}
			}
		}
	}
	return out
}

func listenAddress(*cobra.Command, []string, string) offer {
	o := offer{choices: []choice{{value: ":2222", text: "all addresses of this machine"},
		{value: "127.0.0.1:2222", text: "this machine only"}}}
	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		if ip, ok := a.(*net.IPNet); ok && !ip.IP.IsLoopback() && !ip.IP.IsLinkLocalUnicast() {
			o.choices = append(o.choices, choice{value: net.JoinHostPort(ip.IP.String(), "2222")})
		}
	}
	return o
}

// Teams.

// teamsHere returns the teams, with the name of this machine among the hosts of the relay.
func teamsHere() *talk.Teams {
	t, err := loadTeams()
	if err != nil {
		return &talk.Teams{}
	}
	if dir, ok := stateDir(); ok {
		if d, _ := talk.PeekDirectory(dir); d.Self != "" {
			t.Self = d.Self
			return t
		}
	}
	if cfg, err := config.Load(); err == nil {
		t.Self = relayName(cfg)
	}
	return t
}

func teamChoices(keep func(*talk.Teams, talk.Team) bool, none string) offer {
	o := hint("%s", none)
	teams := teamsHere()
	for _, t := range teams.Teams {
		if keep == nil || keep(teams, t) {
			o.choices = append(o.choices, choice{value: t.Name, text: t.Allow + ": " + strings.Join(t.Members, ", ")})
		}
	}
	return o
}

func anyTeam(*cobra.Command, []string, string) offer {
	return teamChoices(nil, "no teams yet; switchboard team create makes one")
}

// talkingTeam offers the teams a message can go to from here.
func talkingTeam(*cobra.Command, []string, string) offer {
	return teamChoices(func(teams *talk.Teams, t talk.Team) bool {
		return t.Allow == "talk" && (ownSession() == "" || teams.Has(t.Name, ownSession()))
	}, "no team lets this session send messages")
}

// teamToJoin leaves out the teams that have all the sessions already.
func teamToJoin(_ *cobra.Command, args []string, _ string) offer {
	return teamChoices(func(_ *talk.Teams, t talk.Team) bool {
		return len(args) == 0 || slices.ContainsFunc(args, func(a string) bool { return !slices.Contains(t.Members, a) })
	}, "no team to add to; switchboard team create makes one")
}

// teamToLeave offers the teams that have one of the sessions.
func teamToLeave(_ *cobra.Command, args []string, _ string) offer {
	return teamChoices(func(_ *talk.Teams, t talk.Team) bool {
		return len(args) == 0 || slices.ContainsFunc(args, func(a string) bool { return slices.Contains(t.Members, a) })
	}, "no team has this member")
}

// newMember offers sessions by name, those of other hosts as HOST:NAME, that were not named yet
// and are not in the team of --to.
func newMember(cmd *cobra.Command, args []string, word string) offer {
	given := args
	if cmd.Name() == "create" {
		given = args[1:]
	} else if to := flagValue(cmd, "to"); to != "" {
		for _, t := range teamsHere().Teams {
			if t.Name == to {
				given = append(slices.Clone(args), t.Members...)
			}
		}
	}
	o := sessionPattern(cmd, args, word)
	o.hint = "a session name, a pattern such as 'api-*' in quotes, or HOST:NAME"
	for _, h := range configHosts(true) {
		places, _ := remotePlaces(h, strings.HasPrefix(word, h.Name+":"))
		if len(places) == 0 {
			o.choices = append(o.choices, choice{value: h.Name + ":", text: "sessions on this host"})
		}
		for _, p := range places {
			o.choices = append(o.choices, choice{value: h.Name + ":" + p.name, text: p.text})
		}
	}
	o.choices = without(o.choices, given...)
	return o
}

// memberToRemove offers the members of the team of --from as the team lists them, or, before
// --from is given, those of all teams.
func memberToRemove(cmd *cobra.Command, args []string, _ string) offer {
	from := flagValue(cmd, "from")
	o := hint("no such member")
	in := map[string][]string{}
	var members []string
	for _, t := range teamsHere().Teams {
		if from != "" && t.Name != from {
			continue
		}
		// What is removed at once must be in the same team.
		if slices.ContainsFunc(args, func(a string) bool { return !slices.Contains(t.Members, a) }) {
			continue
		}
		for _, m := range t.Members {
			if in[m] == nil {
				members = append(members, m)
			}
			in[m] = append(in[m], t.Name)
		}
	}
	for _, m := range members {
		o.choices = append(o.choices, choice{value: m, text: "in " + strings.Join(in[m], ", ")})
	}
	o.choices = without(o.choices, args...)
	return o
}

// receiver offers the sessions a message can go to: from a session those that a team lets it
// talk to, from a shell outside any session all. Those of other hosts come from the relay, which
// carries the message.
func receiver(cmd *cobra.Command, _ []string, word string) offer {
	self := ownSession()
	teams := teamsHere()
	o := hint("no team lets this session send messages; see switchboard team --help")
	for _, p := range localPlaces() {
		if p.id != self && (self == "" || teams.Access(self, p.id) >= talk.Talk) {
			o.choices = append(o.choices, p.spelled(word))
		}
	}
	if self == "" {
		o.hint = "no session matches"
	}
	dir, ok := stateDir()
	if !ok {
		return o
	}
	d, fresh := talk.PeekDirectory(dir)
	if !fresh {
		return o
	}
	var far []place
	for _, a := range d.Agents {
		if self != "" && a.Access[self] != "talk" {
			continue
		}
		far = append(far, place{host: a.Host, id: a.Session, name: a.Name,
			text: join(a.Status, sessions.Shorten(a.Message, 60), a.Dir)})
	}
	for i, p := range far {
		far[i].twice = slices.ContainsFunc(far, func(q place) bool { return q.host == p.host && q.name == p.name && q.id != p.id })
		o.choices = append(o.choices, far[i].spelled(word))
	}
	return o
}

// messageToAnswer offers the messages of this session, newest first, and once the receiver is
// given, only those that came from there.
func messageToAnswer(_ *cobra.Command, args []string, _ string) offer {
	o := hint("this session has no message to answer")
	dir, ok := stateDir()
	if !ok {
		return o
	}
	for _, m := range talk.Peek(dir, ownSession()) {
		if len(args) > 0 {
			hostName, query := talk.SplitAddr(args[0])
			pid, _, _ := strings.Cut(m.From.Session, ".")
			if m.From.Host != hostName || !slices.Contains([]string{m.From.Session, m.From.Name, pid}, query) {
				continue
			}
		}
		o.choices = append(o.choices, choice{value: m.ID, text: fmt.Sprintf("%s %s: %s",
			m.Time.Local().Format("15:04"), m.From.Label(), sessions.Shorten(m.Text, 60))})
	}
	return o
}

// Guests.

func guestFile() *guests.File {
	p, err := guests.Path()
	if err != nil {
		return &guests.File{}
	}
	f, err := guests.Load(p)
	if err != nil {
		return &guests.File{}
	}
	return f
}

func guestChoices(keep func(name string) (text string, ok bool)) offer {
	o := hint("no guest fits; switchboard guest add adds one")
	for _, g := range guestFile().Guests {
		if text, ok := keep(g.Name); ok {
			o.choices = append(o.choices, choice{value: g.Name, text: text})
		}
	}
	return o
}

func anyGuest(*cobra.Command, []string, string) offer {
	f := guestFile()
	return guestChoices(func(name string) (string, bool) {
		var shares []string
		for _, s := range f.Shares {
			if s.Guest == name {
				shares = append(shares, s.Session+" "+s.Allow)
			}
		}
		if len(shares) == 0 {
			return "nothing shared", true
		}
		return strings.Join(shares, ", "), true
	})
}

func guestToAdd(cmd *cobra.Command, args []string, word string) offer {
	o := anyGuest(cmd, args, word)
	for i := range o.choices {
		o.choices[i].text = "add another key"
	}
	o.hint = "a name for the guest"
	return o
}

// access returns what guest may do with what is shared as pattern, or "".
func access(f *guests.File, pattern, guest string) string {
	for _, s := range f.Shares {
		if s.Session == pattern && s.Guest == guest {
			return s.Allow
		}
	}
	return ""
}

func guestToShareWith(cmd *cobra.Command, args []string, _ string) offer {
	f := guestFile()
	o := guestChoices(func(name string) (string, bool) {
		if len(args) > 0 {
			if a := access(f, args[0], name); a != "" {
				return "has it already: " + a, true
			}
		}
		return "", true
	})
	o.choices = without(o.choices, flagValues(cmd, "with")...)
	return o
}

func guestWithShare(cmd *cobra.Command, args []string, _ string) offer {
	f := guestFile()
	o := guestChoices(func(name string) (string, bool) {
		if len(args) == 0 {
			return "", slices.ContainsFunc(f.Shares, func(s guests.Share) bool { return s.Guest == name })
		}
		a := access(f, args[0], name)
		return a, a != ""
	})
	o.hint = "it is shared with nobody else"
	o.choices = without(o.choices, flagValues(cmd, "from")...)
	return o
}

func sessionToShare(cmd *cobra.Command, args []string, word string) offer {
	o := sessionPattern(cmd, args, word)
	f := guestFile()
	for _, s := range f.Shares {
		o.choices = append(o.choices, choice{value: s.Session, text: "shared already"})
	}
	return o
}

func sharedSession(cmd *cobra.Command, _ []string, _ string) offer {
	f, from := guestFile(), flagValues(cmd, "from")
	with := map[string][]string{}
	var patterns []string
	for _, s := range f.Shares {
		if len(from) > 0 && !slices.Contains(from, s.Guest) {
			continue
		}
		if with[s.Session] == nil {
			patterns = append(patterns, s.Session)
		}
		with[s.Session] = append(with[s.Session], s.Guest+" "+s.Allow)
	}
	o := hint("nothing is shared")
	for _, p := range patterns {
		o.choices = append(o.choices, choice{value: p, text: strings.Join(with[p], ", ")})
	}
	return o
}

func publicKey(*cobra.Command, []string, string) offer { return offer{extension: "pub"} }

// Chat.

func chatHere() (*chat.Store, string, bool) {
	cfg, err := config.Load()
	if err != nil {
		return nil, "", false
	}
	store, err := chat.Open("")
	if err != nil {
		return nil, "", false
	}
	store.SetRetention(cfg.Chat.Keep, cfg.Chat.KeepFor())
	me, err := ownerName(cfg)
	return store, me, err == nil
}

// chatRoomName offers the rooms with messages, unread ones first, then the direct rooms with the
// guests and the rooms of the sessions that run.
func chatRoomName(*cobra.Command, []string, string) offer {
	o := hint("a session, or @NAME for the direct room with a guest")
	store, me, ok := chatHere()
	if !ok {
		return o
	}
	places := localPlaces()
	rooms, _ := store.Rooms()
	unread, _ := store.Unread(me, rooms)
	sort.SliceStable(rooms, func(i, j int) bool { return unread[rooms[i]] > unread[rooms[j]] })
	for _, room := range rooms {
		c := choice{value: room, text: "read"}
		if n := unread[room]; n > 0 {
			c.text = fmt.Sprintf("%d unread", n)
		}
		if key, ok := chat.Session(room); ok {
			// The room of a session that has ended is found by its own name only.
			c.also = conffile.SessionName(key)
			for _, p := range places {
				if p.id == key {
					s := p.spelled("")
					c.value, c.also = s.value, s.also
				}
			}
			if c.value == room {
				c.text = join(c.text, "the session has ended")
			}
		} else if label := roomLabel(room, me); strings.HasPrefix(label, "@") && !strings.Contains(label, " ") {
			c.value = label
		}
		o.choices = append(o.choices, c)
	}
	for _, g := range guestFile().Guests {
		o.choices = append(o.choices, choice{value: "@" + g.Name, text: "direct room with this guest"})
	}
	for _, p := range places {
		o.choices = append(o.choices, p.spelled(""))
	}
	return o
}

// chatFile offers the files shared in the chat, newest first. A file is found by its name as well.
func chatFile(*cobra.Command, []string, string) offer {
	o := hint("no file was shared in the chat")
	store, me, ok := chatHere()
	if !ok {
		return o
	}
	rooms, _ := store.Rooms()
	for _, room := range rooms {
		msgs, _ := store.ReadFor(me, room, 0)
		for _, m := range msgs {
			if m.File != nil {
				o.choices = append(o.choices, choice{value: m.ID, also: m.File.Name,
					text: fmt.Sprintf("%s, %s, from %s in %s", m.File.Name, sizeText(m.File.Size), m.From, roomLabel(room, me))})
			}
		}
	}
	sort.Slice(o.choices, func(i, j int) bool { return o.choices[i].value > o.choices[j].value })
	return o
}

// joinedTeam offers the teams of other hosts that agents of this machine joined.
func joinedTeam(*cobra.Command, []string, string) offer {
	list, _ := talk.ReceivedInvitations()
	var out []choice
	for _, r := range list {
		if r.State == talk.InviteAccepted {
			out = append(out, choice{value: r.Name(), text: r.Session})
		}
	}
	if len(out) == 0 {
		return hint("no agent of this machine is in a team of another host")
	}
	return offer{choices: out}
}
