// Package sessions combines the screen sessions with what switchboard knows about their agents.
// The list command and the TUI both use it.
package sessions

import (
	"errors"
	"fmt"
	"hash/fnv"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jagottsicher/switchboard/internal/detect"
	"github.com/jagottsicher/switchboard/internal/gitinfo"
	"github.com/jagottsicher/switchboard/internal/mux"
	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/state"
	"github.com/jagottsicher/switchboard/internal/talk"
)

// Info is a screen session together with what switchboard knows about its agent: the stored
// record from hooks and notify, and what the screen shows. Status and Message are the result of
// both.
type Info struct {
	screen.Session
	// Host is the configured name of the machine the session runs on, empty for this machine.
	Host     string         `json:"host,omitempty"`
	Agent    *state.Record  `json:"agent,omitempty"`
	Detected *detect.Result `json:"detected,omitempty"`
	Status   state.Status   `json:"status,omitempty"`
	Message  string         `json:"message,omitempty"`
	// Reach tells whether messages of teammates get to the agent while it is idle.
	Reach *talk.Reach `json:"reach,omitempty"`
	// Git is the git state of the session's working directory, when that is in a repository.
	Git *gitinfo.Info `json:"git,omitempty"`
	// Active is when the session's screen was last seen to change, used to order sessions of the
	// same Rank (see Sort). It comes from the generic activity file (state.Store.GetActivity), not
	// from Agent, so it is available for a plain session too, not only for one with a record.
	Active time.Time `json:"active,omitzero"`
	// UsedAt is when the session was last attached to by hand and then detached from again, or
	// explicitly reported as just worked on (state.Store.Used), whether or not it runs an agent.
	// Sort uses it to pull the one last worked on above ordinary working or idle sessions.
	UsedAt time.Time `json:"used_at,omitzero"`
}

// IsAgent reports whether the session is known to run an agent.
func (i Info) IsAgent() bool {
	return (i.Agent != nil && i.Agent.Agent) || i.Detected != nil
}

// RunsCodex reports whether the agent is known to be Codex.
func (i Info) RunsCodex() bool {
	return (i.Detected != nil && i.Detected.IsCodex()) || (i.Agent != nil && talk.RunsCodex(*i.Agent))
}

// CanWake reports whether the agent is of a kind that can be woken while it is idle.
func (i Info) CanWake() bool { return i.RunsClaudeCode() || i.RunsCodex() }

// RunsClaudeCode reports whether the agent is known to be Claude Code.
func (i Info) RunsClaudeCode() bool {
	return (i.Detected != nil && i.Detected.IsClaudeCode()) ||
		(i.Agent != nil && strings.HasPrefix(i.Agent.Account, "claude:"))
}

// AddReach finds out which idle agents cannot be woken for the messages of their teams.
func AddReach(infos []Info, store *talk.Store, teams *talk.Teams) {
	for i := range infos {
		s := &infos[i]
		// Right after a turn, its waiter is still starting.
		if s.Status != state.StatusIdle || !s.CanWake() || (s.Agent != nil && now().Sub(s.Agent.UpdatedAt) < hookGrace) {
			continue
		}
		if r := store.Reach(s.ID, teams, s.Agent, s.RunsCodex()); r != (talk.Reach{}) {
			s.Reach = &r
		}
	}
}

// Window returns the screen window the agent reported, or 0.
func (i Info) Window() int {
	if i.Agent != nil {
		if w, err := strconv.Atoi(i.Agent.Window); err == nil {
			return w
		}
	}
	return 0
}

// Swappable for tests.
var (
	listScreens = mux.List
	readScreen  = mux.Visible
	discover    = mux.Discover
	now         = time.Now
)

const (
	// hookGrace is how long a hook event takes precedence over the screen. The screen lags
	// behind: right after a prompt was submitted, it may still show the idle input line.
	hookGrace = 5 * time.Second
	// parallelReads limits how many screens are read at the same time.
	parallelReads = 4
)

// Options control Collect.
type Options struct {
	// Prune removes the records of sessions that no longer exist.
	Prune bool
	// Detect reads the visible screen of each session and recognizes agents on it.
	Detect bool
	// Self is the session switchboard runs in ($STY), if any. Its screen is not read: it may
	// show another agent's screen.
	Self string
	// Running returns the name of the agent that runs in each of the given sessions now, by ID, and
	// leaves out those without one. It is asked only for sessions whose agent reported its end, or
	// whose program reports its status to what the session runs in.
	Running func([]Info) map[string]string
}

// Listing is the result of listing the sessions of a host.
type Listing struct {
	// Sessions are sorted so that sessions needing attention come first.
	Sessions []Info
	// Warn is a problem that leaves Sessions valid, such as failing to clean up old state.
	Warn error
	// Incomplete tells that sessions may be missing because a tmux server hangs or herdr-core does not
	// answer, and Missing which of them it is.
	Incomplete bool
	Missing    []string
}

// Collect lists the screen sessions together with their stored state, sorted so that sessions
// needing attention come first. A problem with pruning is returned in Listing.Warn while the
// list itself is still valid.
func Collect(store *state.Store, opts Options) (Listing, error) {
	listed := now()
	if opts.Detect {
		discover()
	}
	list, err := listScreens()
	incomplete, missing := errors.Is(err, mux.ErrIncomplete), mux.Missing(err)
	if err != nil && !incomplete {
		return Listing{}, err
	}
	// Before anything is looked up by ID: a renamed session has a new one.
	warn := talk.FollowRenames(store.Dir(), list, listScreens)
	if incomplete {
		warn = errors.Join(fmt.Errorf("%w; its agents are missing from the list", err), warn)
	}
	records, err := store.All()
	if err != nil {
		return Listing{}, err
	}
	alive := map[string]bool{}
	infos := make([]Info, 0, len(list))
	for _, s := range list {
		alive[s.ID] = true
		info := Info{Session: s}
		if rec, ok := records[s.ID]; ok {
			info.Agent = &rec
		}
		infos = append(infos, info)
	}
	var programs map[string]string
	if opts.Running != nil {
		programs = startedAgain(infos, opts.Running)
	}
	var reads []screenRead
	if opts.Detect {
		reads = detectAll(infos, opts.Self)
	}
	for i := range infos {
		var d *detect.Result
		if reads != nil {
			d = reads[i].detected
		}
		if opts.Detect {
			d = reported(infos[i], d, programs)
		}
		resolve(&infos[i], d)
	}
	if reads != nil {
		recordActivity(store, infos, reads, listed)
	}
	recordUsed(store, infos, opts.Self, listed)
	// Pruning only follows a successful screen -ls, so a broken screen setup never wipes state.
	// Records written after the listing started belong to sessions that may be too new for it.
	if opts.Prune && !incomplete {
		if err := store.Prune(alive, listed); err != nil {
			warn = errors.Join(warn, fmt.Errorf("cleaning up old state: %w", err))
		}
	}
	Sort(infos, false)
	return Listing{Sessions: infos, Warn: warn, Incomplete: incomplete, Missing: missing}, nil
}

// startedAgain takes back the end that an agent reported if one runs in its session now. Hooks alone
// do not tell: Codex reports its start only with the first prompt, and an agent without hooks never.
// This changes infos only, not the stored records, so that the end counts again once the new agent is
// gone, which may go unreported as well. It returns the agents that running told.
func startedAgain(infos []Info, running func([]Info) map[string]string) map[string]string {
	var ask []Info
	for _, i := range infos {
		// An agent reports its end shortly before it is gone.
		if i.State != screen.StateDead && i.Agent != nil && i.Agent.Status == state.StatusExited && now().Sub(i.Agent.UpdatedAt) > hookGrace || i.Reported != nil {
			ask = append(ask, i)
		}
	}
	if len(ask) == 0 {
		return nil
	}
	programs := running(ask)
	for i := range infos {
		program, ok := programs[infos[i].ID]
		if a := infos[i].Agent; !ok || a == nil || a.Status != state.StatusExited || now().Sub(a.UpdatedAt) <= hookGrace {
			continue
		}
		rec := *infos[i].Agent
		// The screen tells the status. What the last agent said about itself no longer holds, above all
		// its conversation: messages for it would reach nobody.
		rec.Agent, rec.Status, rec.StatusSince = true, state.StatusUnknown, time.Time{}
		rec.Event, rec.Message, rec.MessageAt, rec.AgentSession = "", "", time.Time{}, ""
		if !strings.HasPrefix(rec.Account, program+":") {
			rec.Account, rec.Limits, rec.LimitsAt = "", nil, time.Time{}
		}
		infos[i].Agent = &rec
	}
	return programs
}

// reported returns what the program in the session tells about itself, in the place of d, what its
// screen shows: the screen can be misread. What is asked in a dialog, only the screen tells. A report
// that an agent left behind when it ended does not count; programs holds the agents that run.
func reported(i Info, d *detect.Result, programs map[string]string) *detect.Result {
	r := i.Reported
	if r == nil || programs[i.ID] == "" && detect.Apps[r.App] {
		return d
	}
	out := detect.Result{Agent: r.App}
	if d != nil {
		out = *d
	}
	switch r.State {
	case "working":
		out.Status = state.StatusWorking
	case "blocked":
		out.Status = state.StatusWaiting
		if d == nil || d.Status != state.StatusWaiting {
			out.Question, out.Options = r.Message, nil
		}
	case "idle", "done", "error":
		out.Status = state.StatusIdle
	default:
		return d
	}
	if out.Status != state.StatusWaiting {
		out.Question, out.Options, out.Clipped = "", nil, false
	}
	return &out
}

// screenRead is what reading one session's screen found: the agent detection, if any, and the
// hash of the screen content for the generic activity signal (see recordActivity). ok is false
// when the screen could not be read, in which case neither field means anything.
type screenRead struct {
	detected *detect.Result
	hash     string
	ok       bool
}

// detectAll reads the visible screen of every live session, runs the detector on it and hashes
// its content. Read errors only mean that nothing is detected and no activity recorded for that
// session.
func detectAll(infos []Info, self string) []screenRead {
	out := make([]screenRead, len(infos))
	sem := make(chan struct{}, parallelReads)
	var wg sync.WaitGroup
	for i, info := range infos {
		if info.State == screen.StateDead || state.SameSession(info.ID, self) {
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			lines, err := readScreen(info.ID, info.Window())
			if err != nil {
				return
			}
			out[i] = screenRead{hash: hashLines(lines), ok: true}
			if r, ok := detect.Detect(lines); ok {
				out[i].detected = &r
			}
		}()
	}
	wg.Wait()
	return out
}

// hashLines hashes the visible screen, only to notice when it changes; not a cryptographic hash.
func hashLines(lines []string) string {
	h := fnv.New64a()
	for _, l := range lines {
		h.Write([]byte(l))
		h.Write([]byte{'\n'})
	}
	return strconv.FormatUint(h.Sum64(), 16)
}

// recordActivity stamps infos[i].Active for every successfully read session, from the stored
// activity file if its hash still matches the screen, or else from listed, the time this Collect
// run started: every session that changed in the same run gets the same timestamp, rather than
// each its own fraction of a second apart, so that sessions whose screen changes on every poll
// (top, tail -f, a streaming agent) tie against each other in Sort instead of swapping places. A
// write failure is not fatal: the session just sorts as if it had not changed this time.
//
// A read that failed this time, such as a session skipped as dead or self, or a screen that could
// not be read, still gets the stamp of the last successful read, so a passing hiccup does not
// drop a session to the bottom of its group; it is just not updated.
func recordActivity(store *state.Store, infos []Info, reads []screenRead, listed time.Time) {
	for i := range infos {
		r := reads[i]
		id := infos[i].ID
		prev, found, err := store.GetActivity(id)
		if !r.ok {
			if err == nil && found {
				infos[i].Active = prev.At
			}
			continue
		}
		if err == nil && found && prev.Hash == r.hash {
			infos[i].Active = prev.At
			continue
		}
		if err := store.SetActivity(id, state.Activity{Hash: r.hash, At: listed}); err != nil {
			continue
		}
		infos[i].Active = listed
	}
}

// recordUsed updates the Used record of every session except self for the attached state this
// listing just saw, and stamps infos[i].UsedAt from it, so that Sort can pull the one last
// worked on by hand above ordinary working or idle sessions, whether or not it runs an agent.
// Problems only mean UsedAt stays at its previous value for that session this time.
func recordUsed(store *state.Store, infos []Info, self string, listed time.Time) {
	for i := range infos {
		// A dead session is gone, not cleanly detached from; counting that as a detach would
		// send it straight to the top of the list. A session switchboard's own colored peek
		// just captured, or recently did, may still look attached for reasons that have
		// nothing to do with anyone attaching by hand; see screen.CapturedRecently.
		if state.SameSession(infos[i].ID, self) || infos[i].State == screen.StateDead || screen.CapturedRecently(infos[i].ID) {
			continue
		}
		at, err := store.NoteAttached(infos[i].ID, infos[i].State == screen.StateAttached, listed)
		if err != nil {
			continue
		}
		infos[i].UsedAt = at
	}
}

// resolve sets Status, Message and Detected of info from the stored record and what the screen
// shows. A dead session is exited, and so is an agent that reported its end, unless one was
// started again since (see startedAgain). A recent hook
// event wins, because the screen lags behind it. Otherwise a recognized screen wins, which
// covers changes that send no hook event, such as an interrupt with Esc or a denied permission.
// Without either, the record decides.
//
// An open menu of the agent is detected as unknown. It only replaces a stale record, so that a
// status left behind by an interrupt does not stay on screen; on its own, it does not mark a
// session as an agent.
//
// While the agent waits, the question of its dialog is the message, because it says more than
// the hook messages and stays the same while hook events arrive.
func resolve(info *Info, d *detect.Result) {
	rec := info.Agent
	if d != nil && d.Status == state.StatusUnknown && (rec == nil || !rec.Agent) {
		d = nil
	}
	info.Detected = d
	switch {
	case info.State == screen.StateDead:
		info.Status = state.StatusExited
		if rec != nil {
			info.Message = rec.Message
		}
	case rec != nil && rec.Status == state.StatusExited:
		info.Status = state.StatusExited
		info.Message = rec.Message
	case d != nil && (rec == nil || rec.Status == "" || now().Sub(rec.UpdatedAt) > hookGrace):
		info.Status = d.Status
		info.Message = ""
		switch {
		case d.Status == state.StatusWaiting && d.Question != "":
			info.Message = d.Question
		case rec != nil && rec.Status == d.Status:
			info.Message = rec.Message
		}
	case rec != nil:
		info.Status = rec.Status
		info.Message = rec.Message
		if rec.Status == state.StatusWaiting && d != nil && d.Status == state.StatusWaiting && d.Question != "" {
			info.Message = d.Question
		}
	}
	// While a wake is still being worked through and nothing more specific has arrived (no hook
	// message, no detected question), name who sent the mail that woke it, so that teammates
	// triggering each other's work does not look like it happened on its own.
	if info.Message == "" && info.Status == state.StatusWorking && rec != nil && rec.WokenBy != "" {
		info.Message = WokenByPrefix + rec.WokenBy
	}
}

// WokenByPrefix starts the message resolve sets while an agent still works through a wake a
// teammate caused (see above). It names a session that may not be shared with a guest looking
// at this one, so guests.Host.List redacts any message with this prefix.
const WokenByPrefix = "Woken by "

// Sort orders sessions by Rank, then, within the same Rank, by how recently they changed, most
// recent first. groupByHost instead sorts by host (this machine first) and ID there, as
// switchboard did before 0.12.1; the config setting overview.group_by_host offers it to whoever
// preferred that order.
//
// Without groupByHost, the one session most recently attached to by hand and detached from
// again (UsedAt, see state.Store.NoteAttached and MarkUsed) sorts directly below a waiting
// agent, above an ordinary working or idle one, so that attaching to a plain shell or to an
// agent paused to work on something else by hand brings it back within reach. A session used
// that way at some earlier point, but no longer the most recent one, settles among idle agents
// instead of piling up at the very top forever or sinking to the bottom with one nobody ever
// attached to.
func Sort(infos []Info, groupByHost bool) {
	mostUsedKey := ""
	if !groupByHost {
		mostUsedKey = mostRecentlyUsed(infos)
	}
	sort.SliceStable(infos, func(i, j int) bool {
		ri, rj := sortClass(infos[i], mostUsedKey, groupByHost), sortClass(infos[j], mostUsedKey, groupByHost)
		if ri != rj {
			return ri < rj
		}
		if !groupByHost {
			bi, bj := activityBucket(infos[i]), activityBucket(infos[j])
			if bi != bj {
				return bi > bj
			}
		}
		if infos[i].Host != infos[j].Host {
			return infos[i].Host < infos[j].Host
		}
		return infos[i].ID < infos[j].ID
	})
}

// mostRecentlyUsed returns the Key of the session with the latest nonzero UsedAt among infos, or
// "" if none was ever attached to by hand. Key, not ID, because the same screen session ID can
// exist on two different hosts. Ties, such as several sessions detached within the same listing
// and so sharing the exact timestamp it was stamped with, break on Key for a deterministic order.
func mostRecentlyUsed(infos []Info) string {
	var key string
	var latest time.Time
	for _, s := range infos {
		if s.UsedAt.IsZero() {
			continue
		}
		switch {
		case s.UsedAt.After(latest):
			key, latest = s.Key(), s.UsedAt
		case s.UsedAt.Equal(latest) && s.Key() < key:
			key = s.Key()
		}
	}
	return key
}

// sortClass is the primary order Sort compares: Rank, scaled by ten to leave room for the two
// recency-based exceptions below it. groupByHost keeps the plain, unscaled Rank, exactly as
// before UsedAt existed.
func sortClass(s Info, mostUsedKey string, groupByHost bool) int {
	if groupByHost {
		return Rank(s)
	}
	r := Rank(s) * 10
	switch {
	case mostUsedKey != "" && s.Key() == mostUsedKey && r > 0:
		// Never above a session waiting for the user right now.
		return 5
	case !s.UsedAt.IsZero() && r > 20:
		return 20 // sorts together with idle agents, by activityBucket below
	}
	return r
}

// activityBucketSize coarsens the timestamps Sort compares, so that two sessions which both
// change on every poll (top, tail -f, a streaming agent) tie instead of swapping places between
// one poll and the next.
const activityBucketSize = 10 * time.Second

// activityBucket is when s last changed, coarsened to activityBucketSize. An agent with a status
// report uses StatusSince, the moment its current status began -- in particular when an idle
// agent finished its turn -- rather than Active, which keeps changing while it works and would
// otherwise reorder idle agents again about a minute later, when the hook-driven idle_prompt
// notification arrives. A plain session, or an agent known only from its screen, has no
// StatusSince and falls back to Active. UsedAt counts too, and wins if it is the more recent of
// the two, so that attaching to an agent session by hand can also move it within its class.
func activityBucket(s Info) int64 {
	var t time.Time
	switch {
	case s.Agent != nil:
		t = s.Active
		if !s.Agent.StatusSince.IsZero() {
			t = s.Agent.StatusSince
		}
		if s.UsedAt.After(t) {
			t = s.UsedAt
		}
	case !s.UsedAt.IsZero():
		// A plain shell's Active keeps changing while something noisy runs in it, such as
		// `tail -f` or a dev server; only UsedAt, not that churn, decides where it settles.
		t = s.UsedAt
	default:
		t = s.Active
	}
	if t.IsZero() {
		return 0
	}
	return t.Unix() / int64(activityBucketSize/time.Second)
}

// Key identifies a session across hosts: "host:ID", or the ID alone on this machine.
func (i Info) Key() string {
	if i.Host == "" {
		return i.ID
	}
	return i.Host + ":" + i.ID
}

// Rank orders sessions: waiting agents first, then working, idle, other agents, and plain
// screen sessions last.
func Rank(s Info) int {
	if !s.IsAgent() {
		return 9
	}
	switch s.Status {
	case state.StatusWaiting:
		return 0
	case state.StatusWorking:
		return 1
	case state.StatusIdle:
		return 2
	case state.StatusUnknown:
		return 3
	}
	return 4
}

// Age formats the time since t compactly, e.g. "45s", "12m", "3h", "2d".
func Age(t time.Time) string {
	if t.IsZero() {
		return "-"
	}
	d := now().Sub(t)
	if d < 0 {
		d = 0
	}
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%ds", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 48*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	}
	return fmt.Sprintf("%dd", int(d.Hours()/24))
}

// Shorten cuts s to at most n characters and keeps it on one line.
func Shorten(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	if n <= 1 {
		return string(r[:n])
	}
	return string(r[:n-1]) + "…"
}
