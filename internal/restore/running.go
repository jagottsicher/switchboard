package restore

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/jagottsicher/switchboard/internal/detect"
	"github.com/jagottsicher/switchboard/internal/sessions"
	"github.com/jagottsicher/switchboard/internal/state"
)

// Starting an agent again in its own session: Inspect finds out what runs there and how it was
// started, a Relaunch carries that to the shell of the session.

// Running is an agent as it runs in a session now.
type Running struct {
	// PID is the process the session runs: the agent, or what it was started through, such as
	// `switchboard proxied`. AgentPID is the agent itself.
	PID, AgentPID int
	// Args and Env are the arguments and the environment PID was started with, Dir the directory.
	// Without /proc, Args is nil.
	Args, Env []string
	Dir       string
	// Program is the name of the agent.
	Program string
	// Window is the window of screen it runs in, or -1 if that is not known.
	Window int
	// InShell tells that it was started in an interactive shell of the session, Asks that the
	// session asks whether to close when it ends. With neither, the session ends with the agent.
	InShell, Asks bool
	// Conversation is the ID of the conversation the agent is in, if the agent tells.
	Conversation string
	// Unused tells that nothing was said in the conversation yet. Claude Code keeps none then, so
	// there is none to continue.
	Unused bool
	// Moved is the background job of Claude Code in which the conversation goes on, if one does.
	// The agent in the terminal still has the conversation as it was before.
	Moved string
	// Background names what the agent runs in the background and would lose.
	Background string
}

// ErrNoAgent says that no agent runs in a session.
var ErrNoAgent = errors.New("no agent runs in it")

// Inspect returns the agent that runs in session id, not in screen if inPane is set. window is
// where an agent reported from; it decides if several agents run in one session.
func Inspect(id string, inPane bool, window int) (Running, error) {
	procs, err := listProcs()
	if err != nil {
		return Running{}, err
	}
	var found []Running
	for _, w := range windows(procs, id, inPane) {
		c, interactive := command(procs, w)
		if c.PID == 0 {
			continue
		}
		agent, ok := agentBelow(procs, c)
		if !ok {
			continue
		}
		r := Running{PID: c.PID, AgentPID: agent.PID, InShell: interactive, Window: -1, Dir: cwd(w.PID),
			Asks: !interactive && w.PID != c.PID && asksOnExit(w)}
		if a, exact := argsOf(c.PID); exact {
			r.Args = a
		}
		words := strings.Fields(agent.Args)
		r.Program = program(words[agentIndex(words)])
		r.Env = environ(c.PID)
		if n, err := strconv.Atoi(Getenv(environ(agent.PID), "WINDOW")); err == nil && !inPane {
			r.Window = n
		}
		r.Conversation = conversation(procs, agent, r.Program)
		if r.Program == "claude" && r.Conversation != "" {
			r.Conversation, r.Moved = continued(claudeDir(agent), r.Conversation)
		}
		r.Unused = r.Program == "claude" && r.Conversation != "" && unused(agent, r.Conversation)
		r.Background = background(procs, agent)
		found = append(found, r)
	}
	if len(found) == 0 {
		return Running{}, ErrNoAgent
	}
	for _, r := range found {
		if r.Window == window {
			return r, nil
		}
	}
	return found[0], nil
}

// Agents returns the names of the agents that run in the foreground of sessions, by the ID of the
// session. Sessions without one are left out, and all of them if the processes cannot be read.
func Agents(infos []sessions.Info) map[string]string {
	procs, err := listProcs()
	if err != nil {
		return nil
	}
	out := map[string]string{}
	for _, i := range infos {
		for _, w := range windows(procs, i.ID, i.Backend != "") {
			c, _ := command(procs, w)
			if c.PID == 0 {
				continue
			}
			if agent, ok := agentBelow(procs, c); ok {
				words := strings.Fields(agent.Args)
				out[i.ID] = program(words[agentIndex(words)])
				break
			}
		}
	}
	return out
}

// asksOnExit reports whether w is the shell script that switchboard starts a session with. ps
// breaks its lines, so it is read from /proc where that exists.
func asksOnExit(w proc) bool {
	line := w.Args
	if a, ok := argsOf(w.PID); ok {
		line = strings.Join(a, " ")
	}
	return strings.Contains(line, "Close this ") || strings.Contains(line, `st=$?`)
}

// Idle reports whether the shell of a session waits for a command: agent, the process that ran in
// it, is gone and nothing else runs in the foreground.
func Idle(id string, inPane bool, agent int) (bool, error) {
	procs, err := listProcs()
	if err != nil {
		return false, err
	}
	if slices.ContainsFunc(procs, func(p proc) bool { return p.PID == agent }) {
		return false, nil
	}
	for _, w := range windows(procs, id, inPane) {
		// The shell itself may run in another one that only started it.
		for range 5 {
			c := children(procs, w.PID)
			if isShell(w) || !shells[program(w.Args)] || len(c) == 0 {
				break
			}
			w = c[0]
		}
		if isShell(w) && foreground(procs, w.PID).PID == 0 {
			return true, nil
		}
	}
	return false, nil
}

// Within reports whether process pid runs below process above, or is it.
func Within(pid, above int) bool {
	procs, err := listProcs()
	if err != nil {
		return true // better not touch what may be the caller
	}
	parents := map[int]int{}
	for _, p := range procs {
		parents[p.PID] = p.PPID
	}
	for range 128 {
		if pid == above {
			return true
		}
		if pid <= 1 {
			return false
		}
		pid = parents[pid]
	}
	return false
}

// BelowAgent reports whether process pid was started by an agent, directly or not. If that cannot
// be found out, it says yes.
func BelowAgent(pid int) bool {
	procs, err := listProcs()
	if err != nil {
		return true
	}
	byPID := map[int]proc{}
	for _, p := range procs {
		byPID[p.PID] = p
	}
	for range 128 {
		p, ok := byPID[pid]
		if !ok || pid <= 1 {
			return false
		}
		if startsAgent(p.Args) {
			return true
		}
		pid = p.PPID
	}
	return false
}

// windows returns the processes that run in the windows of a session.
func windows(procs []proc, id string, inPane bool) []proc {
	pid := screenPID(id)
	if !inPane {
		return children(procs, pid)
	}
	for _, p := range procs {
		if p.PID == pid {
			return []proc{p}
		}
	}
	return nil
}

// agentBelow returns the agent among p and the processes it started, the closest to p first.
func agentBelow(procs []proc, p proc) (proc, bool) {
	level := []proc{p}
	for range 5 {
		var next []proc
		for _, q := range level {
			words := strings.Fields(q.Args)
			if k := agentIndex(words); k >= 0 && !slices.Contains(words[:k], "proxied") {
				return q, true
			}
			next = append(next, children(procs, q.PID)...)
		}
		level = next
	}
	return proc{}, false
}

// below returns all processes that pid started, and those they started.
func below(procs []proc, pid int) []proc {
	var out []proc
	for _, c := range children(procs, pid) {
		if detect.SharedServer(c.Args) {
			continue // it works for other sessions as well
		}
		out = append(append(out, c), below(procs, c.PID)...)
	}
	return out
}

// argsOf returns the exact arguments of a process from /proc.
func argsOf(pid int) ([]string, bool) {
	data, err := readFile(fmt.Sprintf("/proc/%d/cmdline", pid))
	if err != nil || len(data) == 0 {
		return nil, false
	}
	return strings.Split(strings.TrimSuffix(string(data), "\x00"), "\x00"), true
}

// environ returns the environment a process was started with, from /proc.
func environ(pid int) []string {
	data, err := readFile(fmt.Sprintf("/proc/%d/environ", pid))
	if err != nil {
		return nil
	}
	return strings.FieldsFunc(string(data), func(r rune) bool { return r == 0 })
}

// Getenv returns the value of name in env, or "".
func Getenv(env []string, name string) string {
	for _, e := range env {
		if v, ok := strings.CutPrefix(e, name+"="); ok {
			return v
		}
	}
	return ""
}

// rollout matches the file in which Codex keeps a conversation.
var rollout = regexp.MustCompile(`/rollout-[^/]*-([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})\.jsonl$`)

// conversation returns the conversation that agent is in now, as the agent itself keeps it for its
// process. A record of the hooks may be older, or come from an agent that this one started.
func conversation(procs []proc, agent proc, name string) string {
	switch name {
	case "claude":
		dir := claudeDir(agent)
		if dir == "" {
			return ""
		}
		var s struct {
			PID       int    `json:"pid"`
			SessionID string `json:"sessionId"`
		}
		data, err := readFile(filepath.Join(dir, "sessions", strconv.Itoa(agent.PID)+".json"))
		if err != nil || json.Unmarshal(data, &s) != nil || s.PID != agent.PID || !isUUID(s.SessionID) {
			return ""
		}
		return s.SessionID
	case "codex":
		for _, p := range append([]proc{agent}, below(procs, agent.PID)...) {
			fds := fmt.Sprintf("/proc/%d/fd", p.PID)
			entries, _ := os.ReadDir(fds)
			for _, e := range entries {
				if l, err := readLink(filepath.Join(fds, e.Name())); err == nil {
					if m := rollout.FindStringSubmatch(l); m != nil {
						return m[1]
					}
				}
			}
		}
	}
	return ""
}

// claudeDir returns the directory in which the Claude Code agent keeps its files, or "".
func claudeDir(agent proc) string {
	if dir := Getenv(environ(agent.PID), "CLAUDE_CONFIG_DIR"); dir != "" {
		return dir
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".claude")
}

// conversationOf returns the conversation of the agent that p is or runs, or "". The hooks tell it as
// well, but not every agent has them; without it, agents in one directory would all continue the
// latest conversation there.
func conversationOf(procs []proc, p proc) string {
	agent, ok := agentBelow(procs, p)
	if !ok {
		return ""
	}
	words := strings.Fields(agent.Args)
	name := program(words[agentIndex(words)])
	id := conversation(procs, agent, name)
	if name == "claude" && id != "" {
		if id, _ = continued(claudeDir(agent), id); unused(agent, id) {
			return ""
		}
	}
	return id
}

// continued follows a conversation that the user sent to the background, where it goes on under an
// ID of its own. It returns the ID under which it goes on, and the job that is still at it, if any.
func continued(dir, id string) (now, job string) {
	for range 20 { // each time it was sent to the background
		next := continuedIn(dir, id)
		if next == "" {
			break
		}
		id = next
		if runsInBackground(dir, id) {
			job, _, _ = strings.Cut(id, "-")
			return id, job
		}
	}
	return id, ""
}

// latest returns the conversation in which e goes on: the one it was seen in, or the one that this
// became in the background.
func latest(e Entry) string {
	f, ok := splitWords(e.Command)
	i := -1
	if ok {
		i = agentIndex(f)
	}
	if i < 0 {
		return e.AgentSession
	}
	id := e.AgentSession
	if id == "" {
		// Nothing newer is known than the conversation it was started in. The latest one of its
		// directory may be that of another agent.
		id = named(f[i:])
	}
	if id == "" || program(f[i]) != "claude" {
		return id
	}
	dir := os.Getenv("CLAUDE_CONFIG_DIR")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return id
		}
		dir = filepath.Join(home, ".claude")
	}
	id, _ = continued(dir, id)
	return id
}

// named returns the conversation that the command line f of an agent resumes by its ID, or "".
func named(f []string) string {
	if program(f[0]) == "codex" {
		// Options may stand before the subcommand.
		if k := subcommand(f[1:]) + 1; k > 0 && f[k] == "resume" && k+1 < len(f) && isUUID(f[k+1]) {
			return f[k+1]
		}
		return ""
	}
	for k, w := range f {
		if v, ok := strings.CutPrefix(w, "--resume="); ok && isUUID(v) {
			return v
		}
		if k > 0 && isUUID(w) && (f[k-1] == "--resume" || f[k-1] == "-r") {
			return w
		}
	}
	return ""
}

// continuedIn returns the conversation in which id goes on, or "" if it does not, or if something
// was said in id itself afterwards.
func continuedIn(dir, id string) string {
	found, _ := filepath.Glob(filepath.Join(dir, "projects", "*", id+".jsonl"))
	if len(found) != 1 {
		return ""
	}
	data, err := readFile(found[0])
	if err != nil {
		return ""
	}
	i := bytes.LastIndex(data, []byte(`{"type":"continued-in",`))
	if i < 0 || (i > 0 && data[i-1] != '\n') {
		return ""
	}
	line, rest, _ := bytes.Cut(data[i:], []byte("\n"))
	var c struct {
		In string `json:"continuedInSessionId"`
	}
	if json.Unmarshal(line, &c) != nil || !isUUID(c.In) || c.In == id {
		return ""
	}
	for l := range bytes.Lines(rest) {
		var entry struct {
			Type string `json:"type"`
			Meta bool   `json:"isMeta"`
		}
		if json.Unmarshal(l, &entry) == nil && entry.Type == "user" && !entry.Meta {
			return ""
		}
	}
	return c.In
}

// runsInBackground reports whether a background job of Claude Code is in conversation id.
func runsInBackground(dir, id string) bool {
	files, _ := filepath.Glob(filepath.Join(dir, "sessions", "*.json"))
	for _, f := range files {
		var s struct {
			PID       int    `json:"pid"`
			SessionID string `json:"sessionId"`
			Kind      string `json:"kind"`
		}
		data, err := readFile(f)
		if err == nil && json.Unmarshal(data, &s) == nil && s.SessionID == id && s.Kind == "bg" && s.PID > 0 &&
			!errors.Is(syscall.Kill(s.PID, 0), syscall.ESRCH) {
			return true
		}
	}
	return false
}

// unused reports whether agent certainly has no transcript of the conversation id.
func unused(agent proc, id string) bool {
	projects := filepath.Join(claudeDir(agent), "projects")
	if _, err := os.ReadDir(projects); err != nil {
		return false
	}
	found, err := filepath.Glob(filepath.Join(projects, "*", id+".jsonl"))
	return err == nil && len(found) == 0
}

// background names what ends with agent although it is idle: commands it left running, and
// agents that work for it in the background.
func background(procs []proc, agent proc) string {
	for _, p := range below(procs, agent.PID) {
		words := strings.Fields(p.Args)
		switch {
		case strings.Contains(p.Args, "/shell-snapshots/"):
			return "a command in the background"
		case len(words) > 1 && program(words[0]) == "claude" && (words[1] == "daemon" || strings.HasPrefix(words[1], "bg-")):
			return "agents in the background"
		}
	}
	return ""
}

// Relaunch is what the shell of a session is asked to run. It goes through a file that only the
// user can read, because the environment may hold keys: typed into the shell, they would stay on
// the screen and in its history.
type Relaunch struct {
	Session string   `json:"session"`
	Args    []string `json:"args"`
	Env     []string `json:"env,omitempty"`
	Dir     string   `json:"dir,omitempty"`
	// Command is the command line that switchboard started the agent with, if it did, kept for the
	// next restart of the machine.
	Command string `json:"command,omitempty"`
}

// ownEnv are the variables that belong to the shell a command is started in.
var ownEnv = map[string]bool{"_": true, "SHLVL": true, "PWD": true, "OLDPWD": true, "COLUMNS": true, "LINES": true,
	"TERM": true, "TERMCAP": true, "STY": true, "WINDOW": true, "TMUX": true, "TMUX_PANE": true,
	"HC_TERMINAL_ID": true, "HC_TERMINAL_SOCKET": true, "HC_SCOPE": true, "HC_SOCKET": true, "HC_SESSION": true, "OSC7577_TOKEN": true}

// Environ returns env with the variables of the earlier start.
func (r Relaunch) Environ(env []string) []string {
	out := slices.Clone(env)
	for _, e := range r.Env {
		name, _, ok := strings.Cut(e, "=")
		if !ok || ownEnv[name] {
			continue
		}
		out = slices.DeleteFunc(out, func(o string) bool { return strings.HasPrefix(o, name+"=") })
		out = append(out, e)
	}
	return out
}

// Write writes r into a new file in dir and returns its path.
func (r Relaunch) Write(dir string) (string, error) {
	data, err := json.Marshal(r)
	if err != nil {
		return "", err
	}
	f, err := os.CreateTemp(dir, "relaunch-*.json") // mode 0600
	if err != nil {
		return "", err
	}
	_, err = f.Write(data)
	if err := errors.Join(err, f.Close()); err != nil {
		os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}

// ReadRelaunch reads the file at path and removes it.
func ReadRelaunch(path string) (Relaunch, error) {
	var r Relaunch
	data, err := os.ReadFile(path)
	if err != nil {
		return r, err
	}
	if err := json.Unmarshal(data, &r); err != nil || len(r.Args) == 0 {
		return r, fmt.Errorf("%s does not say what to start", path)
	}
	return r, os.Remove(path)
}

// Program returns the path of the program that r starts, looked up in the PATH of env.
func (r Relaunch) Program(env []string) (string, error) {
	name := r.Args[0]
	executable := func(path string) bool {
		info, err := os.Stat(path)
		return err == nil && !info.IsDir() && info.Mode()&0o111 != 0
	}
	if strings.Contains(name, "/") {
		path := name
		if !filepath.IsAbs(path) {
			path = filepath.Join(r.Dir, path)
		}
		if executable(path) {
			return path, nil
		}
		return "", fmt.Errorf("%s is gone", name)
	}
	for _, dir := range filepath.SplitList(Getenv(env, "PATH")) {
		if path := filepath.Join(dir, name); filepath.IsAbs(dir) && executable(path) {
			return path, nil
		}
	}
	return "", fmt.Errorf("%s is not in the PATH", name)
}

// Record tells the state store that process pid is the agent of the session again. Its end was
// reported, and not every agent reports its start before its first turn. The command of r is kept
// with it, so that the variables switchboard gave it survive a restart of the machine.
func (r Relaunch) Record(pid int) error {
	if r.Session == "" {
		return nil
	}
	store, err := state.Open("")
	if err != nil {
		return err
	}
	_, err = store.Update(r.Session, func(rec *state.Record) {
		rec.Agent = true
		if r.Command != "" {
			rec.Command, rec.CommandPID = r.Command, pid
		}
		if rec.Status == state.StatusExited {
			rec.Status, rec.StatusSince, rec.UpdatedAt = state.StatusIdle, state.Now(), state.Now()
			rec.Event, rec.Message, rec.MessageAt = "", "", time.Time{}
		}
	})
	return err
}

// secret matches the names of variables and options whose values are not shown.
var secret = regexp.MustCompile(`(?i)key|token|secret|password|header|auth`)

// Shown returns the command line of args with secrets left out.
func Shown(args []string) string {
	out := slices.Clone(args)
	for k, a := range out {
		name, value, ok := strings.Cut(a, "=")
		switch {
		case ok && value != "" && !strings.Contains(name, " ") && secret.MatchString(name):
			out[k] = name + "=***"
		case k > 0 && strings.HasPrefix(out[k-1], "--") && !strings.Contains(out[k-1], "=") &&
			!strings.HasPrefix(a, "-") && secret.MatchString(out[k-1]):
			out[k] = "***"
		}
	}
	return Join(out)
}

// ShownLine is Shown for a command line.
func ShownLine(line string) string {
	words, ok := splitWords(line)
	if !ok {
		return "(a command line of its own)"
	}
	return Shown(words)
}

// agentEnv matches the variables that decide which account, model and proxy an agent uses.
var agentEnv = regexp.MustCompile(`^(ANTHROPIC_|OPENAI_|CODEX_HOME$|CLAUDE_CONFIG_DIR$|CLAUDE_CODE_USE_)`)

// ShownEnv returns the variables for agents in env, as they stand in front of a command. Of
// addresses it keeps the host, of everything that may be secret only the name.
func ShownEnv(env []string) string {
	var out []string
	for _, e := range env {
		name, value, _ := strings.Cut(e, "=")
		if !agentEnv.MatchString(name) {
			continue
		}
		if secret.MatchString(name) {
			value = "***"
		} else if u, err := url.Parse(value); err == nil && u.Host != "" {
			value = u.Scheme + "://" + u.Host
		}
		out = append(out, name+"="+value)
	}
	slices.Sort(out)
	return strings.Join(out, " ")
}
