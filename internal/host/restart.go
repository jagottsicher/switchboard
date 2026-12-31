package host

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/jagottsicher/switchboard/internal/detect"
	"github.com/jagottsicher/switchboard/internal/mux"
	"github.com/jagottsicher/switchboard/internal/proxied"
	"github.com/jagottsicher/switchboard/internal/restore"
	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/sessions"
	"github.com/jagottsicher/switchboard/internal/state"
	"github.com/jagottsicher/switchboard/internal/tmux"
)

// Restart is how an agent is started again in its own session, or how that went.
type Restart struct {
	Session string `json:"session"`
	Name    string `json:"name"`
	Dir     string `json:"dir,omitempty"`
	// Command is the command line, with secrets left out.
	Command string `json:"command,omitempty"`
	// Skip is why the agent is left alone. Forcible tells that it can be started again anyway,
	// at the price that Skip names.
	Skip      string `json:"skip,omitempty"`
	Forcible  bool   `json:"forcible,omitempty"`
	Restarted bool   `json:"restarted,omitempty"`
	Warning   string `json:"warning,omitempty"`
	Error     string `json:"error,omitempty"`
}

// Restarter is a host that can start its agents again. Local and Remote are; the host a guest
// sees is not.
type Restarter interface {
	// RestartPlan tells for the sessions with the given IDs, or for all with an agent, how they
	// would be started again. Nothing is changed.
	RestartPlan(ids []string) ([]Restart, error)
	// Restart ends the agent of session id and starts it again in the same session, with the
	// arguments, the environment and the directory it had, in the conversation it is in. With
	// force, also one whose plan is Forcible.
	Restart(id string, force bool) (Restart, error)
}

var (
	_ Restarter = Local{}
	_ Restarter = (*Remote)(nil)
)

// Swappable for tests.
var (
	inspect    = restore.Inspect
	shellIdle  = restore.Idle
	isAncestor = func(pid int) bool { return restore.Within(os.Getpid(), pid) }
	terminate  = func(pid int) error { return syscall.Kill(pid, syscall.SIGTERM) }
	canType    = mux.Free
	proxyReady = checkProxy
	suggested  = func(id string, window int) bool {
		lines, err := mux.Snapshot(id, window)
		return err == nil && detect.Suggested(lines)
	}
	// How long an agent may take to end, the shell to come back, and the agent to start.
	endWait      = 20 * time.Second
	startWait    = 40 * time.Second
	restartPoll  = 200 * time.Millisecond
	restartCheck = 90 * time.Second // the longest Restart takes, for a client that waits for it
)

// step is a restart as it is carried out.
type step struct {
	Restart
	info     sessions.Info
	run      restore.Running
	relaunch restore.Relaunch
	window   int
	// resumes is the conversation the agent must be in afterwards.
	resumes string
}

func (l Local) RestartPlan(ids []string) ([]Restart, error) {
	list, err := l.List()
	if err != nil {
		return nil, err
	}
	var out []Restart
	for _, s := range list.Sessions {
		if len(ids) == 0 && (!s.IsAgent() || s.State == screen.StateDead || s.Status == state.StatusExited) {
			continue
		}
		if len(ids) == 0 || slices.Contains(ids, s.ID) {
			out = append(out, l.plan(s).Restart)
		}
	}
	return out, nil
}

// plan works out how the agent of s is started again, and what speaks against it.
func (l Local) plan(s sessions.Info) step {
	st := step{Restart: Restart{Session: s.ID, Name: s.Name}, info: s, window: s.Window()}
	never := func(format string, args ...any) step {
		st.Skip, st.Forcible = fmt.Sprintf(format, args...), false
		return st
	}
	if s.State == screen.StateDead {
		return never("the session is dead")
	}
	run, err := inspect(s.ID, s.Backend == tmux.Backend, st.window)
	if err != nil {
		return never("%v", err)
	}
	st.run = run
	if run.Window >= 0 {
		st.window = run.Window
	}
	if state.SameSession(s.ID, l.Self) || isAncestor(run.PID) {
		return never("switchboard itself runs in it; restart this agent from another terminal")
	}
	if !run.InShell && !run.Asks {
		return never("it was started without a shell, so the session would close with it")
	}
	if run.Moved != "" {
		// Not even with force: the agent would come back with the conversation as it was before.
		return never("its conversation goes on in the background; end that with claude stop %s, then restart it "+
			"to continue here", run.Moved)
	}
	id := run.Conversation
	if id == "" && s.Agent != nil {
		id = s.Agent.AgentSession
	}
	if id == "" && run.Program == "codex" {
		return never("its conversation is not known, so it could not be continued: either nothing was said in it yet, " +
			"or it is in the background server that sessions of Codex share, unless they start with " + noDaemon)
	}
	if id == "" {
		return never("its conversation is not known, so it could not be continued")
	}
	if st.resumes = id; run.Unused {
		st.resumes = "" // it gets a new one
	}

	mode := ""
	if s.Detected != nil {
		mode = s.Detected.Mode
	}
	r := restore.Relaunch{Session: s.ID, Env: run.Env, Dir: run.Dir}
	if a := s.Agent; a != nil && a.Command != "" && (run.Asks || a.CommandPID == run.PID) {
		// switchboard started it, and knows the command with its variables.
		r.Command = restore.LineWithMode(restore.Resume(AgentCommand(a.Command), id), mode)
		if !strings.Contains(r.Command, id) {
			return never("%s cannot continue a conversation", run.Program)
		}
		if run.Unused {
			r.Command = restore.LineWithoutConversation(r.Command, id)
		}
		if r.Args, err = agentRun(r.Command, restore.Getenv(run.Env, "PATH")); err != nil {
			return never("%v", err)
		}
		st.Command = restore.ShownLine(r.Command)
	} else {
		if run.Args == nil {
			return never("this system does not tell how it was started by hand")
		}
		var ok bool
		if r.Args, ok = restore.ResumeArgs(run.Args, id); !ok {
			return never("%s cannot continue a conversation", run.Program)
		}
		if run.Unused {
			r.Args = restore.WithoutConversation(r.Args, id)
		}
		r.Args = restore.WithMode(r.Args, mode)
		st.Command = restore.Shown(r.Args)
		if v := restore.ShownEnv(run.Env); v != "" {
			st.Command = v + " " + st.Command
		}
	}
	st.relaunch, st.Dir = r, r.Dir
	if !isDir(r.Dir) {
		return never("its directory %s is gone", r.Dir)
	}
	if _, err := r.Program(r.Environ(os.Environ())); err != nil {
		return never("%v", err)
	}
	if err := canType(s.ID); err != nil {
		return never("%v", err)
	}

	switch d := s.Detected; {
	case s.Status == state.StatusWorking:
		st.Skip = "it is working"
	case s.Status == state.StatusWaiting:
		st.Skip = "it is waiting for an answer"
	case run.Background != "":
		st.Skip = "it runs " + run.Background + ", which would end with it"
	case d != nil && d.Draft != "" && !suggested(s.ID, st.window):
		st.Skip = "there is unsent text in its input line"
	case d == nil || d.Status != state.StatusIdle:
		st.Skip = "its screen does not show an empty input line"
	}
	st.Forcible = st.Skip != ""
	return st
}

// checkProxy checks the proxy that args reach through `switchboard proxied`, so that no agent is
// ended that could not start again.
func checkProxy(args []string) error {
	k := slices.Index(args, "--url")
	if k < 2 || args[k-1] != "proxied" || k+1 >= len(args) {
		return nil
	}
	u, err := url.Parse(args[k+1])
	if err != nil {
		return err
	}
	token, err := proxied.ReadToken()
	if err != nil {
		return err
	}
	return proxied.Check(context.Background(), u, token)
}

func (l Local) Restart(id string, force bool) (Restart, error) {
	dir, err := storeDir()
	if err != nil {
		return Restart{}, err
	}
	// One at a time, and not together with a restore.
	unlock, err := restore.RunLock(dir)
	if err != nil {
		return Restart{}, err
	}
	defer unlock()
	list, err := l.List()
	if err != nil {
		return Restart{}, err
	}
	i := slices.IndexFunc(list.Sessions, func(s sessions.Info) bool { return s.ID == id })
	if i < 0 {
		return Restart{}, fmt.Errorf("no session %s", id)
	}
	st := l.plan(list.Sessions[i])
	if st.Skip != "" && (!force || !st.Forcible) {
		return st.Restart, nil
	}
	st.Skip, st.Forcible = "", false
	if err := proxyReady(st.relaunch.Args); err != nil {
		st.Skip = err.Error()
		return st.Restart, nil
	}
	if err := st.carryOut(dir); err != nil {
		st.Error = err.Error()
	}
	return st.Restart, nil
}

// poll calls done until it reports true, for at most d.
func poll(d time.Duration, done func() bool) bool {
	for end := time.Now().Add(d); ; time.Sleep(restartPoll) {
		if done() {
			return true
		}
		if time.Now().After(end) {
			return false
		}
	}
}

// asksToClose reports whether a screen shows the question of AskOnExit, which may be broken across
// lines anywhere.
func asksToClose(lines []string) bool {
	text := strings.Join(strings.Fields(strings.Join(lines, "")), "")
	return strings.Contains(text, "Closethis") && strings.Contains(text, "[y/N]")
}

func (st *step) carryOut(dir string) error {
	inTmux := st.info.Backend == tmux.Backend
	idle := func() bool {
		ok, err := shellIdle(st.Session, inTmux, st.run.PID)
		return ok && err == nil
	}
	path, err := st.relaunch.Write(dir)
	if err != nil {
		return err
	}
	defer os.Remove(path)

	if err := terminate(st.run.AgentPID); err != nil {
		return fmt.Errorf("ending the agent: %w; nothing was changed", err)
	}
	if st.run.Asks {
		asks := func() bool {
			lines, err := readVisible(st.Session, st.window)
			return err == nil && asksToClose(lines)
		}
		if !poll(endWait, asks) {
			return errors.New("the agent did not end in time; have a look at the session")
		}
		// Only Enter: the session stays, with a shell.
		if err := stuffText(st.Session, st.window, "", true); err != nil {
			return fmt.Errorf("the agent has ended, but the session does not take input: %w", err)
		}
	}
	if !poll(endWait, idle) {
		return errors.New("the agent did not end in time; have a look at the session")
	}
	waitForPrompt(st.Session)
	exe, err := executable()
	if err != nil {
		return err
	}
	// The space keeps the line out of the history of most shells.
	if err := stuffText(st.Session, st.window, " "+restore.Join([]string{exe, "relaunch", path}), true); err != nil {
		return fmt.Errorf("the agent has ended, but was not started again: %w", err)
	}

	// It counts as started again once it is in its conversation.
	seen, quiet := false, 0
	ok := poll(startWait, func() bool {
		run, err := inspect(st.Session, inTmux, st.window)
		if err != nil {
			if _, serr := os.Stat(path); serr != nil && idle() {
				quiet++ // the file was read, and yet the shell waits: the agent ended at once
			}
			return quiet > 3
		}
		seen, quiet = true, 0
		if run.Conversation != "" {
			return st.resumes == "" || run.Conversation == st.resumes
		}
		if st.run.Conversation != "" && run.Program == "claude" {
			return false
		}
		lines, err := readVisible(st.Session, st.window)
		if err != nil {
			return false
		}
		_, shown := detect.Detect(lines)
		return shown
	})
	switch {
	case quiet > 3:
		return errors.New("the agent ended again right after its start; its session shows why")
	case !seen:
		return errors.New("the agent did not start; have a look at the session")
	case !ok:
		st.Warning = "it runs, but did not show yet that it continued its conversation; have a look"
	}
	st.Restarted = true
	return nil
}

// RunRelaunch replaces this process with what the file at path says. It returns only if that
// fails.
func RunRelaunch(path string) error {
	r, err := restore.ReadRelaunch(path)
	if err != nil {
		return err
	}
	env := r.Environ(os.Environ())
	program, err := r.Program(env)
	if err != nil {
		return err
	}
	if r.Dir != "" {
		if err := os.Chdir(r.Dir); err != nil {
			return err
		}
		env = append(slices.DeleteFunc(env, func(e string) bool { return strings.HasPrefix(e, "PWD=") }),
			"PWD="+filepath.Clean(r.Dir))
	}
	if err := r.Record(os.Getpid()); err != nil {
		state.LogError("", "relaunch: "+err.Error())
	}
	return fmt.Errorf("%s: %w", program, syscall.Exec(program, r.Args, env))
}
