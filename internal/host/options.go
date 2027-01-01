package host

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/jagottsicher/switchboard/internal/config"
	"github.com/jagottsicher/switchboard/internal/herdr"
	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/tmux"
)

// InScreen, InTmux and InHerdr name where a new session runs.
const (
	InScreen = "screen"
	InTmux   = tmux.Backend
	InHerdr  = herdr.Backend
)

// Places are all places a session can run in.
var Places = []string{InScreen, InTmux, InHerdr}

// StartOptions is what a host offers for a new session.
type StartOptions struct {
	// In is where new sessions start unless the caller chooses, InScreen or InTmux.
	In string `json:"in"`
	// Fixed tells that the configuration file of the host says so, and not what it runs in itself.
	Fixed bool `json:"fixed,omitempty"`
	// Places are the ones installed there.
	Places []string `json:"places,omitempty"`
	// Agents are the installed agents that switchboard knows how to start.
	Agents []AgentStart `json:"agents,omitempty"`
	// ProxiesCodex tells that the host sends the requests of Codex to the address in OPENAI_BASE_URL,
	// which Codex itself ignores without a word.
	ProxiesCodex bool `json:"proxies_codex,omitempty"`
}

// Place returns where the next session of the overview runs unless the user chooses: where the
// configuration file of the host says, else where the last one ran, else in tmux, as far as it is
// installed there. It returns "" for a host that did not tell.
func (o StartOptions) Place(last string) string {
	switch {
	case o.Fixed || len(o.Places) == 0:
		return o.In
	case slices.Contains(o.Places, last):
		return last
	case slices.Contains(o.Places, InTmux):
		return InTmux
	}
	return o.Places[0]
}

// AgentStart is an agent that is installed on a host.
type AgentStart struct {
	Program string `json:"program"`
	// Commands start it: anew, and with an earlier conversation.
	Commands []string `json:"commands"`
}

// Starter is a Host that tells what it can start, and starts sessions where the caller wants them.
type Starter interface {
	StartOptions() (StartOptions, error)
	// StartIn is Start, or StartShell if shell is set, in screen or tmux.
	StartIn(in, dir, command string, shell bool, size Size) (screen.Session, error)
}

// startCommands are the agents to look for, in the order they are offered. Each resumes in its own
// way; those that offer a list of conversations are asked for it.
var startCommands = []AgentStart{
	{Program: "claude", Commands: []string{"claude", "claude --resume"}},
	{Program: "codex", Commands: []string{"codex", "codex resume"}},
	{Program: "gemini", Commands: []string{"gemini", "gemini --resume"}},
	{Program: "qwen", Commands: []string{"qwen", "qwen --resume"}},
	{Program: "copilot", Commands: []string{"copilot", "copilot --resume"}},
	{Program: "opencode", Commands: []string{"opencode"}},
	{Program: "aider", Commands: []string{"aider", "aider --restore-chat-history"}},
}

// noDaemon starts Codex without the background server that all its sessions share since version
// 0.157. That server keeps the environment of the session that started it, so the hooks and tools of
// every other session report from the wrong place.
const noDaemon = "--no-daemon"

// probeTimeout bounds each program that is asked for something here.
var probeTimeout = 3 * time.Second

// probe runs a program without a terminal and returns its output. path are the directories in which it
// finds other programs, such as its interpreter; none leaves it the $PATH of this process.
func probe(path []string, name string, args ...string) string {
	ctx, cancel := context.WithTimeout(context.Background(), probeTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	// In a session of its own, it can neither read from the terminal of the overview nor take it.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.WaitDelay = time.Second
	if len(path) > 0 {
		cmd.Env = append(os.Environ(), "PATH="+strings.Join(path, string(filepath.ListSeparator)))
	}
	out, _ := cmd.Output()
	return string(out)
}

// loginPath returns the directories of $PATH in a login shell, which starts the agents.
func loginPath() []string {
	flag := "-lc"
	shell := UserShell()
	if b := filepath.Base(shell); b == "csh" || b == "tcsh" {
		flag = "-c"
	}
	// The files of the shell may print something before.
	lines := strings.Split(strings.TrimSpace(probe(nil, shell, flag, "printenv PATH")), "\n")
	return filepath.SplitList(lines[len(lines)-1])
}

// toolDirs are directories in which installers put programs, and which often only an interactive
// shell has in its $PATH.
func toolDirs() []string {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	dirs := []string{}
	for _, d := range []string{".local/bin", "bin", ".npm-global/bin", ".bun/bin", ".volta/bin", ".local/share/pnpm",
		".opencode/bin", ".cargo/bin", "go/bin", ".asdf/shims", ".local/share/mise/shims"} {
		dirs = append(dirs, filepath.Join(home, d))
	}
	// The newest version of node last installed with nvm comes first.
	nvm, _ := filepath.Glob(filepath.Join(home, ".nvm/versions/node/*/bin"))
	slices.SortFunc(nvm, func(a, b string) int { return modTime(b).Compare(modTime(a)) })
	return append(append(dirs, nvm...), "/usr/local/bin", "/opt/homebrew/bin", "/home/linuxbrew/.linuxbrew/bin", "/snap/bin")
}

func modTime(path string) time.Time {
	info, err := os.Stat(path)
	if err != nil {
		return time.Time{}
	}
	return info.ModTime()
}

// findIn returns the first of dirs with the program name, or "". Swappable for tests.
var findIn = func(dirs []string, name string) string {
	for _, d := range dirs {
		// A relative directory means another one for the agent.
		if !filepath.IsAbs(d) {
			continue
		}
		file := filepath.Join(d, name)
		info, err := os.Stat(file)
		if err != nil || !info.Mode().IsRegular() || info.Mode()&0o111 == 0 {
			continue
		}
		// VS Code brings a copilot along that only says how to install the real one.
		if real, err := filepath.EvalSymlinks(file); err == nil && filepath.Base(filepath.Dir(real)) == "copilot-shim" {
			continue
		}
		return d
	}
	return ""
}

// offersNoDaemon reports whether the Codex at file knows the option noDaemon.
func offersNoDaemon(file string, dirs []string) bool {
	return strings.Contains(probe(append([]string{filepath.Dir(file)}, dirs...), file, "--help"), noDaemon)
}

// codexKnowsNoDaemon is offersNoDaemon for the Codex that word, a name or a path, starts.
func codexKnowsNoDaemon(word string) bool {
	dirs := slices.Concat(filepath.SplitList(os.Getenv("PATH")), toolDirs())
	if !strings.Contains(word, "/") {
		dir := findIn(dirs, word)
		if dir == "" {
			return false
		}
		word = filepath.Join(dir, word)
	}
	if home, err := expandHome(word); err == nil {
		word = home
	}
	return filepath.IsAbs(word) && offersNoDaemon(word, dirs)
}

// systemDirs are in the $PATH of every shell.
var systemDirs = []string{"/usr/bin", "/bin", "/usr/local/bin"}

// interpreter matches the first line of a script whose interpreter env looks up: programs installed
// with npm need node.
var interpreter = regexp.MustCompile(`^#!\s*/\S*/env\s+(?:-S\s+)?([A-Za-z0-9._+-]+)`)

// extraPath returns the directories of the program that command starts, and of its interpreter, that a
// login shell may not have in its $PATH: those that only this process has, and those of toolDirs.
func extraPath(command string) []string {
	name := config.ProgramWord(command)
	if name == "" || strings.ContainsAny(name, `'"$\~`) {
		return nil
	}
	dirs := append(filepath.SplitList(os.Getenv("PATH")), toolDirs()...)
	var out []string
	add := func(dir string) {
		if dir != "" && !slices.Contains(systemDirs, dir) && !slices.Contains(out, dir) {
			out = append(out, dir)
		}
	}
	file := name
	if !strings.Contains(name, "/") {
		dir := findIn(dirs, name)
		if dir == "" {
			return nil
		}
		add(dir)
		file = filepath.Join(dir, name)
	}
	if !filepath.IsAbs(file) {
		return nil
	}
	f, err := os.Open(file)
	if err != nil {
		return out
	}
	defer f.Close()
	head := make([]byte, 256)
	n, _ := f.Read(head)
	if m := interpreter.FindSubmatch(head[:n]); m != nil {
		// One next to the program belongs to it.
		add(findIn(append([]string{filepath.Dir(file)}, dirs...), string(m[1])))
	}
	return out
}

// withoutHerdr returns o without herdr-core.
func (o StartOptions) withoutHerdr() StartOptions {
	o.Places = slices.DeleteFunc(slices.Clone(o.Places), func(p string) bool { return p == InHerdr })
	if o.In == InHerdr {
		o.In, o.Fixed = InScreen, false
		if len(o.Places) > 0 {
			o.In = o.Places[0]
		}
	}
	return o
}

// startOptions looks for what this machine can start.
func startOptions() StartOptions {
	o := StartOptions{In: startPlace(), Fixed: placeConfigured(), ProxiesCodex: true}
	if screen.Usable() {
		o.Places = append(o.Places, InScreen)
	}
	if tmux.Installed() {
		o.Places = append(o.Places, InTmux)
	}
	if herdr.Installed() {
		o.Places = append(o.Places, InHerdr)
	}
	dirs := slices.Concat(filepath.SplitList(os.Getenv("PATH")), loginPath(), toolDirs())
	for _, a := range startCommands {
		dir := findIn(dirs, a.Program)
		if dir == "" {
			continue
		}
		if a.Program == "codex" && offersNoDaemon(filepath.Join(dir, a.Program), dirs) {
			a.Commands = []string{"codex " + noDaemon, "codex resume " + noDaemon}
		}
		o.Agents = append(o.Agents, a)
	}
	return o
}

// StartOptions tells what this machine can start.
func (Local) StartOptions() (StartOptions, error) { return startOptions(), nil }

// StartIn starts a session in screen, tmux or herdr-core.
func (Local) StartIn(in, dir, command string, shell bool, size Size) (screen.Session, error) {
	if !slices.Contains(Places, in) {
		return screen.Session{}, fmt.Errorf("a session runs in %s, not in %q", strings.Join(Places, " or "), in)
	}
	if in == InHerdr && !herdr.Installed() {
		return screen.Session{}, herdr.ErrNotInstalled
	}
	if in == InTmux && !tmux.Installed() {
		return screen.Session{}, tmux.ErrNotInstalled
	}
	at := place{in: in}
	if shell {
		return startShellNamed("", at, dir, size)
	}
	return startAgentNamed("", at, dir, command, "", size)
}
