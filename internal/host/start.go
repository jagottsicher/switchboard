package host

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/jagottsicher/switchboard/internal/config"
	"github.com/jagottsicher/switchboard/internal/hook"
	"github.com/jagottsicher/switchboard/internal/mux"
	"github.com/jagottsicher/switchboard/internal/restore"
	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/state"
	"github.com/jagottsicher/switchboard/internal/tmux"
)

// Swappable for tests.
var (
	newSession   = screen.New
	listSessions = mux.List
	resizeWindow = mux.Resize
	startInTmux  = tmuxWanted
)

// DefaultStartCommand is what the overview starts in a new session unless the configuration says
// otherwise.
const DefaultStartCommand = "claude"

// tmuxWanted reports whether new sessions of this machine start in tmux, see config.Start.
func tmuxWanted() bool {
	cfg, err := config.Load()
	if err != nil {
		return mux.UseTmux("")
	}
	return mux.UseTmux(cfg.Start.Multiplexer)
}

// StartsInTmux reports whether new sessions of this machine start in tmux.
func StartsInTmux() bool { return startInTmux() }

// MarkAgent marks a new session as an agent in the state store, so that it is listed as one
// before it reports anything, and keeps the command it was started with, so that it can be
// started again after a restart. It merges with a record that the agent's first hook may already
// have written.
func MarkAgent(id, dir, command string) error {
	store, err := state.Open("")
	if err != nil {
		return err
	}
	_, err = store.Update(id, func(r *state.Record) {
		r.Agent = true
		if r.Window == "" {
			r.Window = "0"
		}
		if r.Cwd == "" {
			r.Cwd = dir
		}
		r.Command, r.CommandPID = command, 0
	})
	return err
}

// expandHome replaces a leading "~" or "~/" with the home directory of this machine.
func expandHome(dir string) (string, error) {
	if dir != "~" && !strings.HasPrefix(dir, "~/") {
		return dir, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, strings.TrimPrefix(dir, "~")), nil
}

// assignment matches a word that sets an environment variable for a command: NAME=value.
var assignment = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*=`)

// WithEnv makes a command line that starts with environment variables, as in
// "ANTHROPIC_BASE_URL=http://127.0.0.1:8787 claude", work in every login shell: it puts env in
// front, which sets them for the command in csh and tcsh as well. Other lines stay as they are.
func WithEnv(line string) string {
	line = strings.TrimSpace(line)
	if first, _, _ := strings.Cut(line, " "); assignment.MatchString(first) {
		return "env " + line
	}
	return line
}

// NoMouseEnv switches off the mouse support of Claude Code, see hook.NoMouseEnv.
const NoMouseEnv = hook.NoMouseEnv

// AgentCommand returns the command line for a new agent: line with NoMouseEnv=1 in front, unless
// line sets it already, and with env in front of the variables, see WithEnv.
func AgentCommand(line string) string {
	line = strings.TrimSpace(line)
	if line == "" {
		line = DefaultStartCommand
	}
	if !strings.Contains(" "+line, " "+NoMouseEnv+"=") {
		line = strings.TrimPrefix(line, "env ")
		line = NoMouseEnv + "=1 " + line
	}
	return WithEnv(line)
}

// maxKind is the longest kind, in bytes, that a session name gets.
const maxKind = 16

// cleanName replaces dots, whitespace and other characters that screen IDs do not take well with
// dashes and trims dashes at both ends.
func cleanName(s string) string {
	s = strings.Map(func(r rune) rune {
		switch {
		case r == '.' || r == '/' || r <= ' ' || r == ':' || r == '@':
			return '-'
		}
		return r
	}, s)
	return strings.Trim(s, "-")
}

// cut shortens s to at most n bytes at a character boundary and trims dashes at its end.
func cut(s string, n int) string {
	for len(s) > n {
		_, size := utf8.DecodeLastRuneInString(s)
		s = s[:len(s)-size]
	}
	return strings.TrimRight(s, "-")
}

// CommandKind returns the name of the program that command starts, for the name of its session:
// "claude --resume" gives "claude", "/opt/bin/aider" gives "aider". Leading variable
// assignments and env or exec are skipped.
func CommandKind(command string) string {
	if f := programWord(command); f != "" {
		if k := cut(cleanName(filepath.Base(f)), maxKind); k != "" {
			return k
		}
	}
	return "agent"
}

// beforeProgram matches what may stand in front of the program in a command line: env, exec and
// variables, whose values may be quoted.
var beforeProgram = regexp.MustCompile(`^(?:\s+|env\s+|exec\s+|[A-Za-z_][A-Za-z0-9_]*=(?:'[^']*'|"[^"]*"|[^\s'"\\]|\\.)*(?:\s+|$))*`)

// programWord returns the word of a command line that names the program, or "".
func programWord(command string) string {
	f := strings.Fields(command[len(beforeProgram.FindString(command)):])
	if len(f) == 0 {
		return ""
	}
	return f[0]
}

// sessionName names a session after the last element of dir and what runs in it, kind:
// "~/src/billing.api" with "claude" gives "billing-api-claude". The name leaves room for a
// number that tells sessions of the same name apart.
func sessionName(dir, kind string) string {
	kind = cut(cleanName(kind), maxKind)
	if kind == "" {
		kind = "agent"
	}
	// screen allows at most MaxNameLength bytes; room is left for the kind and "-99".
	base := cut(cleanName(filepath.Base(filepath.Clean(dir))), screen.MaxNameLength-len(kind)-5)
	if base == "" {
		return kind
	}
	return base + "-" + kind
}

// AskOnExit returns the command line that runs run in a new screen session and, once it ends,
// asks whether to close the session. Without that, screen ends a session the moment its one
// process exits, so quitting an agent also loses the terminal, and a command that fails at once
// (common when its PATH entry lives in a file only an interactive shell reads, such as .bashrc)
// vanishes without a trace. The answer y closes the session; anything else, also Ctrl-C, keeps
// it open with an interactive login shell. The script runs in /bin/sh, so it works whatever the
// user's shell is: zsh, for example, does not allow assigning to $status, and fish and csh use
// another syntax altogether. Before asking, it reports the session as exited, so that the
// overview does not wait for an agent that is gone.
func AskOnExit(run []string, shell string) []string {
	script := `"$@"` + "\n" +
		`st=$?` + "\n" +
		// An agent that a signal ended may leave the terminal as it was: keys unprocessed, so that Enter
		// answers nothing below, the cursor in the middle of its last picture, mouse and paste reports on.
		`if [ "$st" -gt 128 ]; then stty sane 2>/dev/null; printf '\033[?1000l\033[?1002l\033[?1003l\033[?1006l\033[?1004l\033[?2004l\033[?25h\033[0m\033[J\n'; fi` + "\n" +
		`if [ "$st" -ne 0 ]; then printf '\n[switchboard] The command exited with status %s.\n' "$st"; fi` + "\n"
	if exe, err := executable(); err == nil {
		if b := filepath.Base(exe); b == "switchboard" || b == "swb" {
			script += restore.Join([]string{exe, "notify", "--status", "exited", "The agent has exited."}) +
				" >/dev/null 2>&1 </dev/null || true\n"
		}
	}
	// Ctrl-C keeps the session from within the trap: some sh, such as bash on macOS, continue
	// read after a trap instead of ending it.
	script += `keep() { trap - INT; exec ` + restore.Join([]string{shell}) + ` -l; }` + "\n" +
		`trap 'echo; keep' INT` + "\n" +
		`printf '\n[switchboard] Close this session? [y/N] '` + "\n" +
		`answer=` + "\n" +
		`read -r answer` + "\n" +
		`case "$answer" in [yY]*) exit 0 ;; esac` + "\n" +
		`keep`
	return append([]string{"/bin/sh", "-c", script, "sh"}, run...)
}

// UserShell returns the login shell of the user, or /bin/sh if $SHELL is not set.
func UserShell() string {
	if shell := os.Getenv("SHELL"); shell != "" {
		return shell
	}
	return "/bin/sh"
}

// startAgent starts command through the login shell in a new detached session in dir on this
// machine and marks the session as an agent. The session is named after the directory and the
// program that command starts; a name that is in use gets a number: api-claude, api-claude-2.
func startAgent(dir, command string, size Size) (screen.Session, error) {
	return startAgentNamed("", place{}, dir, command, "", size)
}

// startAgentNamed is startAgent with the name base for the session and with path, see agentRun; an
// empty base names it
// after the directory and the program.
func startAgentNamed(base string, at place, dir, command, path string, size Size) (screen.Session, error) {
	command = AgentCommand(command)
	run, err := agentRun(command, path)
	if err != nil {
		return screen.Session{}, err
	}
	s, dir, err := startSession(dir, base, at, CommandKind(command), size, func(shell string) []string {
		return AskOnExit(run, shell)
	})
	if err != nil {
		return s, err
	}
	if err := MarkAgent(s.ID, dir, command); err != nil {
		state.LogError("", "marking "+s.ID+" as an agent: "+err.Error())
	}
	return s, nil
}

// agentRun returns what runs the command line of an agent: the login shell, behind the relay to its
// proxy if it uses one that asks for a token.
//
// path is the $PATH the agent ran with before, if it did. The login shell sets one of its own, which
// may lack what only an interactive shell adds, such as the directory of nvm.
func agentRun(command, path string) ([]string, error) {
	shell := UserShell()
	proxy, line := ProxiedURL(command)
	if dirs := extraPath(line); path == "" && len(dirs) > 0 {
		// Last, so that the login shell decides which one it is if it knows the program itself.
		line = `env PATH="$PATH":` + restore.Join([]string{strings.Join(dirs, ":")}) + " " + strings.TrimPrefix(line, "env ")
	}
	if path != "" {
		line = "env " + restore.Join([]string{"PATH=" + path}) + " " + strings.TrimPrefix(line, "env ")
	}
	run := []string{shell, "-lc", line}
	if b := filepath.Base(shell); b == "csh" || b == "tcsh" {
		// csh and tcsh accept -l only as their only option.
		run[1] = "-c"
	}
	if proxy != "" {
		return ProxiedCommand(proxy, run)
	}
	return run, nil
}

// startShell starts an interactive login shell in a new detached session in dir on this machine,
// without an agent. The session is named after the directory and "sh": api-sh, api-sh-2.
func startShell(dir string, size Size) (screen.Session, error) {
	return startShellNamed("", place{}, dir, size)
}

// startShellNamed is startShell with the name base for the session; an empty base names it
// after the directory.
func startShellNamed(base string, at place, dir string, size Size) (screen.Session, error) {
	s, _, err := startSession(dir, base, at, "sh", size, func(shell string) []string { return []string{shell, "-l"} })
	return s, err
}

// place is where a session that is started again by its old name ran, in screen or in tmux, or where
// the caller wants a new one.
type place struct {
	in        string // InScreen or InTmux for a new session; empty leaves it to the configuration
	tmux      bool
	tmuxPlace tmux.Place
}

// NewInTmux starts command in a new session of tmux with the environment of this process, as a new
// session of screen has it. A server of tmux that runs already gives its own to what it starts, so
// the command gets it through a file: in the arguments, everybody could read its secrets.
func NewInTmux(name string, at tmux.Place, dir string, command []string, cols, rows int) (screen.Session, error) {
	exe, err := executable()
	if b := filepath.Base(exe); err != nil || (b != "switchboard" && b != "swb") {
		return mux.New(true, name, at, dir, command, cols, rows)
	}
	stateDir, err := storeDir()
	if err != nil {
		return screen.Session{}, err
	}
	path, err := restore.Relaunch{Args: command, Env: os.Environ()}.Write(stateDir)
	if err != nil {
		return screen.Session{}, err
	}
	// respawn-pane runs the same line again when the file is gone; the command then gets the
	// environment of the server.
	s, err := mux.New(true, name, at, dir, append([]string{"/bin/sh", "-c",
		`if [ -f "$1" ]; then exec "$0" relaunch "$1"; fi; shift; exec "$@"`, exe, path}, command...), cols, rows)
	if err != nil {
		os.Remove(path)
	}
	return s, err
}

// startSession starts the command that args returns for the user's login shell in a new detached
// session in dir, named base, or after the directory and kind if base is empty, with a number if
// that name is taken. It gives the window its size unless size is zero. It also returns dir with
// the home directory expanded.
func startSession(dir, base string, at place, kind string, size Size, args func(shell string) []string) (screen.Session, string, error) {
	dir, err := expandHome(strings.TrimSpace(dir))
	if err != nil {
		return screen.Session{}, "", err
	}
	if dir == "" {
		return screen.Session{}, "", fmt.Errorf("no directory given")
	}
	info, err := os.Stat(dir)
	if err != nil {
		return screen.Session{}, "", err
	}
	if !info.IsDir() {
		return screen.Session{}, "", fmt.Errorf("%s is not a directory", dir)
	}
	inTmux := at.tmux
	if base == "" {
		switch at.in {
		case InScreen:
			inTmux = false
		case InTmux:
			inTmux = true
		default:
			inTmux = startInTmux()
		}
	}
	list, err := listSessions()
	if err != nil && !errors.Is(err, mux.ErrIncomplete) {
		return screen.Session{}, "", err
	}
	taken := map[string]bool{}
	for _, s := range list {
		if s.State != screen.StateDead {
			taken[s.Name] = true
		}
	}
	if base == "" {
		base = sessionName(dir, kind)
	}
	// The login shell sets up PATH as in a terminal; over ssh, switchboard itself runs with a
	// minimal one.
	var s screen.Session
	for range 100 {
		name := base
		for i := 2; taken[name]; i++ {
			name = fmt.Sprintf("%s-%d", base, i)
		}
		if inTmux {
			s, err = NewInTmux(name, at.tmuxPlace, dir, args(UserShell()), size.Cols, size.Rows)
		} else {
			s, err = newSession(name, dir, args(UserShell()))
		}
		// Another start took the name since the list was read: take the next one.
		var takenErr *screen.NameTakenError
		if !errors.As(err, &takenErr) {
			break
		}
		taken[name] = true
	}
	if err == nil && size.Cols > 0 && size.Rows > 0 {
		// A session that keeps 80×24 looks shrunk in the overview and redraws when it is
		// attached. A failure here leaves a working session, so it is only logged.
		if rerr := resizeWindow(s.ID, 0, size.Cols, size.Rows); rerr != nil {
			state.LogError("", fmt.Sprintf("resizing %s to %dx%d: %v", s.ID, size.Cols, size.Rows, rerr))
		}
	}
	return s, dir, err
}

// completeDir returns the directories that complete prefix, the way a shell completes a path
// that only takes directories: each one is prefix up to its last slash, followed by the name of
// the directory and a slash. Hidden directories are only offered when the name typed so far
// starts with a dot. A leading "~" stands for the home directory and is kept in the results;
// a relative prefix is relative to the working directory.
func completeDir(prefix string) ([]string, error) {
	if prefix == "~" {
		return []string{"~/"}, nil
	}
	head, base := "", prefix
	if i := strings.LastIndex(prefix, "/"); i >= 0 {
		head, base = prefix[:i+1], prefix[i+1:]
	}
	dir := head
	if dir == "" {
		dir = "."
	}
	dir, err := expandHome(dir)
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range entries {
		name := e.Name()
		if !strings.HasPrefix(name, base) || (strings.HasPrefix(name, ".") && !strings.HasPrefix(base, ".")) {
			continue
		}
		isDir := e.IsDir()
		if !isDir && e.Type()&fs.ModeSymlink != 0 {
			if info, err := os.Stat(filepath.Join(dir, name)); err == nil {
				isDir = info.IsDir()
			}
		}
		if isDir {
			out = append(out, name)
		}
	}
	// Sorted by name, so that "api" comes before "api.old" as in a shell.
	sort.Strings(out)
	for i, name := range out {
		out[i] = head + name + "/"
	}
	return out, nil
}
