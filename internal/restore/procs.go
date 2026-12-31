package restore

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jagottsicher/switchboard/internal/sessions"
)

// proc is one process from the process list.
type proc struct {
	PID, PPID int
	Stat      string
	Args      string
}

// Swappable for tests.
var (
	// runPS lists all processes. -A and the = forms are POSIX; stat and args exist in procps and
	// in the ps of macOS and the BSDs.
	runPS = func() ([]byte, error) {
		return output(exec.Command("ps", "-A", "-o", "pid=,ppid=,stat=,args="))
	}
	readFile = os.ReadFile
	readLink = os.Readlink
	// runStart1 prints when process 1 started. The time zone and the locale are fixed, so that
	// the hooks, the overview and a serve process over ssh, which may differ in both, agree.
	runStart1 = func() ([]byte, error) {
		cmd := exec.Command("ps", "-o", "lstart=", "-p", "1")
		cmd.Env = append(os.Environ(), "TZ=UTC0", "LC_ALL=C")
		return output(cmd)
	}
	runLsof = func(pid int) ([]byte, error) {
		return output(exec.Command("lsof", "-a", "-p", strconv.Itoa(pid), "-d", "cwd", "-Fn"))
	}
	// procTimeout is how long ps or lsof may take. Both can hang, on a process stuck in the
	// kernel or on a network file system that does not answer, and they run while sessions are
	// listed.
	procTimeout = 5 * time.Second
)

// output runs cmd like cmd.Output, but stops it after procTimeout.
func output(cmd *exec.Cmd) ([]byte, error) {
	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		return stdout.Bytes(), err
	case <-time.After(procTimeout):
		cmd.Process.Kill()
		<-done
		return nil, fmt.Errorf("%s did not answer within %s", filepath.Base(cmd.Path), procTimeout)
	}
}

func listProcs() ([]proc, error) {
	out, err := runPS()
	if err != nil {
		return nil, fmt.Errorf("ps: %w", err)
	}
	return parsePS(out), nil
}

// psLine matches a line of ps: PID, PPID, STAT and the arguments with their own spacing.
var psLine = regexp.MustCompile(`^\s*(\d+)\s+(\d+)\s+(\S+)\s+(.*)$`)

// parsePS parses the output of runPS.
func parsePS(out []byte) []proc {
	var procs []proc
	for _, l := range strings.Split(string(out), "\n") {
		m := psLine.FindStringSubmatch(strings.TrimRight(l, "\r"))
		if m == nil {
			continue
		}
		pid, _ := strconv.Atoi(m[1])
		ppid, _ := strconv.Atoi(m[2])
		procs = append(procs, proc{PID: pid, PPID: ppid, Stat: m[3], Args: strings.TrimSpace(m[4])})
	}
	return procs
}

// shells are the programs that count as an interactive shell in a window.
var shells = map[string]bool{"sh": true, "bash": true, "zsh": true, "fish": true, "ksh": true, "mksh": true,
	"dash": true, "ash": true, "csh": true, "tcsh": true, "nu": true, "elvish": true, "xonsh": true}

// program returns the name of the program of a command line: "/usr/bin/zsh -l" and "-zsh" give
// "zsh".
func program(args string) string {
	f := strings.Fields(args)
	if len(f) == 0 {
		return ""
	}
	return strings.TrimPrefix(filepath.Base(f[0]), "-")
}

// isShell reports whether p is an interactive shell, not one that only runs a command with -c.
func isShell(p proc) bool {
	if !shells[program(p.Args)] {
		return false
	}
	for _, a := range strings.Fields(p.Args)[1:] {
		if a == "-c" || (strings.HasPrefix(a, "-") && !strings.HasPrefix(a, "--") && strings.Contains(a, "c")) {
			return false
		}
	}
	return true
}

// children returns the children of pid, oldest first.
func children(procs []proc, pid int) []proc {
	var out []proc
	for _, p := range procs {
		if p.PPID == pid {
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].PID < out[j].PID })
	return out
}

// screenPID returns the PID of the screen process of a session from its ID "<pid>.<name>".
func screenPID(id string) int {
	p, _, _ := strings.Cut(id, ".")
	n, _ := strconv.Atoi(p)
	return n
}

// entryFor returns what runs in the main window of session i. Each window of a screen session is
// a child of the screen process. The main window is the first, or the first that runs an agent
// when the session is known to run one. Without the process list, scan is false and only the
// agent's record can help.
func entryFor(i sessions.Info, procs []proc, scan bool) Entry {
	e := Entry{ID: i.ID, Name: i.Name}
	if !scan {
		return e
	}
	wins := windows(procs, i.ID, i.Backend != "")
	e.Windows = len(wins)
	if len(wins) == 0 {
		return e
	}
	main := wins[0]
	if i.IsAgent() {
		for _, w := range wins {
			if c, _ := command(procs, w); startsAgent(c.Args) {
				main = w
				break
			}
		}
	}
	c, interactive := command(procs, main)
	e.Shell = interactive
	if c.PID != 0 {
		var exact bool
		e.Command, exact = commandLine(c)
		e.Unquoted = !exact
		e.PID = c.PID
		e.Dir = cwd(c.PID)
		if i.IsAgent() {
			e.AgentSession = conversationOf(procs, c)
			e.Path = Getenv(environ(c.PID), "PATH")
		}
	}
	if e.Dir == "" {
		e.Dir = cwd(main.PID)
	}
	return e
}

// command returns the process that runs the command of window w, and whether it runs in an
// interactive shell. In an interactive shell, that is the job in its foreground, or none. A shell
// that only runs a command, as `sh -c 'claude'` or a login shell switchboard started an agent
// with, stands for its child, followed through further such shells; one without a child has
// finished its command and counts as an interactive shell with nothing running. Anything else is
// the command itself.
func command(procs []proc, w proc) (proc, bool) {
	switch {
	case isShell(w):
		return foreground(procs, w.PID), true
	case shells[program(w.Args)]:
		// A shell that runs a command, possibly through another one, as in the session that
		// switchboard starts: /bin/sh -c 'script' sh zsh -lc agent. Without a child, the
		// command has ended and the wrapper waits for an answer before it starts a shell.
		c := children(procs, w.PID)
		if len(c) == 0 {
			return proc{}, true
		}
		return command(procs, c[0])
	}
	return w, false
}

// agentPrograms are the agents switchboard knows by the name of their program.
var agentPrograms = map[string]bool{"claude": true, "codex": true, "gemini": true, "aider": true,
	"qwen": true, "copilot": true, "opencode": true}

// Knows reports whether switchboard knows program as an agent.
func Knows(program string) bool { return agentPrograms[program] }

// foreground returns the child of shell that runs in the foreground, or the zero proc.
func foreground(procs []proc, shell int) proc {
	for _, c := range children(procs, shell) {
		if strings.Contains(c.Stat, "+") {
			return c
		}
	}
	return proc{}
}

// commandLine returns the command line of p for a shell: from /proc, where the arguments are
// exact, quoted where needed. Without /proc, it is the line ps shows, whose arguments are joined
// with spaces and not quoted, and exact is false.
func commandLine(p proc) (line string, exact bool) {
	data, err := readFile(fmt.Sprintf("/proc/%d/cmdline", p.PID))
	if err != nil || len(data) == 0 {
		return p.Args, false
	}
	return Join(strings.Split(strings.TrimRight(string(data), "\x00"), "\x00")), true
}

// Join makes a command line for a POSIX shell from args, quoting only where needed.
func Join(args []string) string {
	out := make([]string, len(args))
	for k, a := range args {
		if name, value, ok := strings.Cut(a, "="); ok && k > 0 && assignment(a) {
			// NAME='a b' and not 'NAME=a b', which nothing would take for a variable any more.
			out[k] = name + "=" + quoteValue(value)
			continue
		}
		out[k] = quote(a)
	}
	return strings.Join(out, " ")
}

func quoteValue(s string) string {
	if s == "" {
		return ""
	}
	return quote(s)
}

// quote quotes s for a POSIX shell if it holds anything but plain characters.
func quote(s string) string {
	if s != "" && strings.Trim(s, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-_./:=,+@%~") == "" {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// cwd returns the working directory of pid: from /proc where there is one, otherwise from lsof.
func cwd(pid int) string {
	if d, err := readLink(fmt.Sprintf("/proc/%d/cwd", pid)); err == nil {
		return d
	}
	out, err := runLsof(pid)
	if err != nil {
		return ""
	}
	for _, l := range strings.Split(string(out), "\n") {
		if d, ok := strings.CutPrefix(l, "n"); ok && strings.HasPrefix(d, "/") {
			return d
		}
	}
	return ""
}

// bootKey identifies the current start of the machine: the boot ID of the kernel together with
// the start time of process 1. The start time also changes when only the system around the
// kernel restarted, as with `wsl --terminate`. Where there is no /proc, ps tells when process 1
// started. An empty key means it is not known.
func bootKey() string {
	var parts []string
	if b, err := readFile("/proc/sys/kernel/random/boot_id"); err == nil {
		parts = append(parts, strings.TrimSpace(string(b)))
	}
	if b, err := readFile("/proc/1/stat"); err == nil {
		// The start time is the 22nd field; the second, the name, may contain spaces and ends
		// with the last ")".
		s := string(b)
		if k := strings.LastIndexByte(s, ')'); k >= 0 {
			if f := strings.Fields(s[k+1:]); len(f) > 19 {
				parts = append(parts, f[19])
			}
		}
	}
	if len(parts) == 0 {
		if out, err := runStart1(); err == nil {
			parts = append(parts, strings.TrimSpace(string(out)))
		}
	}
	return strings.Join(parts, "/")
}
