package host

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/jagottsicher/switchboard/internal/restore"
	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/talk"
)

var realFindIn func([]string, string) string

// realSearch lets a test look for programs.
func realSearch(t *testing.T) {
	o := findIn
	t.Cleanup(func() { findIn = o })
	findIn = realFindIn
}

// install writes an executable script as name into a new directory.
func install(t *testing.T, name, script string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "bin")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+script+"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestStartOptions(t *testing.T) {
	realSearch(t)
	t.Setenv("HOME", t.TempDir())
	t.Setenv("SHELL", "/bin/sh")
	only := func(want ...string) []AgentStart {
		var out []AgentStart
		for _, a := range startOptions().Agents {
			if slices.Contains(want, a.Program) {
				out = append(out, a)
			}
		}
		return out
	}
	system := os.Getenv("PATH")
	// Codex with and without the option, in the $PATH of this process.
	t.Setenv("PATH", install(t, "codex", `echo "  --no-daemon  Run without"`)+":/usr/bin:/bin")
	want := []AgentStart{{Program: "codex", Commands: []string{"codex --no-daemon", "codex resume --no-daemon"}}}
	if got := only("codex"); !reflect.DeepEqual(got, want) {
		t.Errorf("%+v", got)
	}
	t.Setenv("PATH", install(t, "codex", `echo "  --model"`)+":/usr/bin:/bin")
	want[0].Commands = []string{"codex", "codex resume"}
	if got := only("codex"); !reflect.DeepEqual(got, want) {
		t.Errorf("older: %+v", got)
	}
	// Its interpreter is only next to it, as with nvm.
	nvm := install(t, "fakenode", `echo "  --no-daemon"`)
	os.WriteFile(filepath.Join(nvm, "codex"), []byte("#!/usr/bin/env fakenode\n"), 0o700)
	home, _ := os.UserHomeDir()
	os.MkdirAll(filepath.Join(home, ".nvm/versions/node/v24"), 0o700)
	os.Rename(nvm, filepath.Join(home, ".nvm/versions/node/v24/bin"))
	t.Setenv("PATH", "/usr/bin:/bin")
	want[0].Commands = []string{"codex --no-daemon", "codex resume --no-daemon"}
	if got := only("codex"); !reflect.DeepEqual(got, want) {
		t.Errorf("nvm: %+v", got)
	}
	// One that only a login shell finds, and one in a directory of an installer.
	os.WriteFile(filepath.Join(home, ".profile"), []byte("echo welcome\nPATH=\"$PATH:"+install(t, "aider", "")+"\"\nexport PATH\n"), 0o600)
	npm := filepath.Join(home, ".npm-global/bin")
	os.MkdirAll(npm, 0o700)
	os.Rename(filepath.Join(install(t, "qwen", ""), "qwen"), filepath.Join(npm, "qwen"))
	// Neither a directory nor a file that cannot be run is a program.
	os.MkdirAll(filepath.Join(home, "bin/gemini"), 0o700)
	os.WriteFile(filepath.Join(home, "bin/opencode"), nil, 0o600)
	// What VS Code puts in the place of an agent is not one.
	shim := filepath.Join(home, "code/copilot-shim")
	os.MkdirAll(shim, 0o700)
	os.WriteFile(filepath.Join(shim, "copilot"), nil, 0o700)
	os.Symlink(filepath.Join(shim, "copilot"), filepath.Join(home, "bin/copilot"))
	if got := realFindIn([]string{filepath.Join(home, "bin")}, "copilot"); got != "" {
		t.Errorf("the placeholder of VS Code counts as an agent: %s", got)
	}
	var names []string
	for _, a := range only("aider", "qwen", "gemini", "opencode") {
		names = append(names, a.Program)
	}
	if !slices.Equal(names, []string{"qwen", "aider"}) {
		t.Errorf("found %v", names)
	}
	t.Setenv("PATH", system)
}

func TestExtraPath(t *testing.T) {
	realSearch(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	dir := install(t, "myagent", "")
	t.Setenv("PATH", "/usr/bin:/bin:"+dir)
	// A script that npm installed, with node next to it, elsewhere, and in a directory of nvm.
	os.WriteFile(filepath.Join(dir, "npmtool"), []byte("#!/usr/bin/env fakenode\n"), 0o700)
	nvm := filepath.Join(home, ".nvm/versions/node/v24/bin")
	os.MkdirAll(nvm, 0o700)
	os.WriteFile(filepath.Join(nvm, "fakenode"), nil, 0o700)
	os.WriteFile(filepath.Join(nvm, "other"), []byte("#!/usr/bin/env -S fakenode --x\n"), 0o700)
	for command, want := range map[string]string{
		"myagent": dir, "myagent --resume": dir, "env X=1 myagent": dir, "X='1' exec myagent": dir,
		"/opt/myagent": "", "~/bin/myagent": "", "ls": "", "nosuchagent": "", "": "", "$AGENT": "",
		"npmtool": dir + ":" + nvm, "other": nvm, dir + "/npmtool now": nvm,
	} {
		if got := strings.Join(extraPath(command), ":"); got != want {
			t.Errorf("extraPath(%q) = %q, want %q", command, got, want)
		}
	}
	// A directory in the $PATH that is not absolute is another one for the agent.
	t.Setenv("PATH", ".:/usr/bin")
	t.Chdir(dir)
	if got := extraPath("myagent"); len(got) != 0 {
		t.Errorf("relative: %q", got)
	}
}

// The login shell finds a program that only this process knew, in each shell that is installed.
func TestAgentRunFindsTheProgram(t *testing.T) {
	realSearch(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	spaced := filepath.Join(home, "my tools")
	os.Rename(install(t, "myagent", `echo "ran $X $1"`), spaced)
	path := "/usr/local/bin:/usr/bin:/bin"
	for _, name := range []string{"sh", "bash", "zsh", "fish", "tcsh"} {
		shell, err := exec.LookPath(name)
		if err != nil {
			continue
		}
		t.Setenv("SHELL", shell)
		t.Setenv("PATH", path+":"+spaced)
		run, err := agentRun("env X='a b' myagent now", "")
		if err != nil {
			t.Fatal(err)
		}
		t.Setenv("PATH", path) // what the login shell starts with
		out, err := exec.Command(run[0], run[1:]...).CombinedOutput()
		if err != nil || !strings.Contains(string(out), "ran a b now") {
			t.Errorf("%s: %v %s\n%q", name, err, out, run)
		}
	}
}

func TestStartIn(t *testing.T) {
	oNew, oList, oTmux := newSession, listSessions, startPlace
	t.Cleanup(func() { newSession, listSessions, startPlace = oNew, oList, oTmux })
	listSessions = func() ([]screen.Session, error) { return nil, nil }
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	dir := filepath.Join(t.TempDir(), "api")
	os.Mkdir(dir, 0o700)
	if _, err := (Local{}).StartIn("zellij", dir, "agent", false, Size{}); err == nil {
		t.Error("an unknown place is accepted")
	}
	// The configuration says tmux, the caller screen.
	startPlace = func() string { return InTmux }
	var names []string
	newSession = func(name, dir string, _ []string) (screen.Session, error) {
		names = append(names, name)
		return screen.Session{ID: "7." + name, Name: name}, nil
	}
	for _, shell := range []bool{false, true} {
		if _, err := (Local{}).StartIn(InScreen, dir, "agent", shell, Size{}); err != nil {
			t.Fatal(err)
		}
	}
	if !slices.Equal(names, []string{"api-agent", "api-sh"}) {
		t.Errorf("started %v in screen", names)
	}
}

// starterHost is a fakeHost that can choose.
type starterHost struct{ fakeHost }

func (starterHost) StartOptions() (StartOptions, error) {
	return StartOptions{In: InTmux, Places: []string{InScreen, InTmux}, Agents: []AgentStart{{Program: "codex", Commands: []string{"codex"}}}}, nil
}

func (starterHost) StartIn(in, dir, command string, shell bool, size Size) (screen.Session, error) {
	if in == "" {
		return screen.Session{}, errors.New("no place")
	}
	name := in + "|" + dir + "|" + command
	if shell {
		name += "|shell"
	}
	return screen.Session{ID: "5." + name}, nil
}

func TestStartOptionsOverTheProtocol(t *testing.T) {
	fakeSSH(t, "starter")
	r := NewRemote("box", "", self(t))
	defer r.Close()
	o, err := r.StartOptions()
	if want, _ := (starterHost{}).StartOptions(); err != nil || !reflect.DeepEqual(o, want) {
		t.Fatalf("%+v %v", o, err)
	}
	if s, err := r.StartIn(InScreen, "~/x", "codex", false, Size{}); err != nil || s.ID != "5.screen|~/x|codex" {
		t.Errorf("%+v %v", s, err)
	}
	if s, err := r.StartIn(InTmux, "~/x", "", true, Size{}); err != nil || s.ID != "5.tmux|~/x||shell" {
		t.Errorf("%+v %v", s, err)
	}
	// A server from before does not start it elsewhere.
	fakeSSH(t, "oldops")
	r2 := NewRemote("box", "", self(t))
	defer r2.Close()
	if _, err := r2.StartIn(InScreen, "~/x", "codex", false, Size{}); !errors.Is(err, talk.ErrTooOld) {
		t.Errorf("old server: %v", err)
	}
}

// Each agent that is offered is one that can be found again in its session.
func TestOfferedAgentsAreKnown(t *testing.T) {
	for _, a := range startCommands {
		if !restore.Knows(a.Program) {
			t.Errorf("%s is offered but not known", a.Program)
		}
		for _, c := range a.Commands {
			if CommandKind(c) != a.Program {
				t.Errorf("%q does not start %s", c, a.Program)
			}
		}
	}
}

// TestPlace: where the configuration says, else where the last session ran, else tmux.
func TestPlace(t *testing.T) {
	both := []string{InScreen, InTmux}
	for _, c := range []struct {
		o    StartOptions
		last string
		want string
	}{
		{StartOptions{}, "", ""},
		{StartOptions{}, InScreen, ""},
		{StartOptions{In: InScreen}, InTmux, InScreen}, // a host that does not say what is installed
		{StartOptions{In: InScreen, Places: both}, "", InTmux},
		{StartOptions{In: InTmux, Places: both}, InScreen, InScreen},
		{StartOptions{In: InScreen, Places: both}, "zellij", InTmux},
		{StartOptions{In: InScreen, Places: both[:1]}, InTmux, InScreen},
		{StartOptions{In: InTmux, Places: both[1:]}, InScreen, InTmux},
		{StartOptions{In: InScreen, Fixed: true, Places: both}, InTmux, InScreen},
		{StartOptions{In: InTmux, Fixed: true, Places: both}, InScreen, InTmux},
		// The screen of macOS is too old to be offered, but who sets it gets it.
		{StartOptions{In: InScreen, Fixed: true, Places: both[1:]}, "", InScreen},
	} {
		if got := c.o.Place(c.last); got != c.want {
			t.Errorf("%+v after %q: %q, want %q", c.o, c.last, got, c.want)
		}
	}
}

// TestPlaceConfigured: only a setting in the configuration file counts as one.
func TestPlaceConfigured(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	if err := os.Mkdir(filepath.Join(dir, "switchboard"), 0o700); err != nil {
		t.Fatal(err)
	}
	for content, want := range map[string]bool{
		"": false, "[start]\nproxy = \"http://127.0.0.1:8787\"\n": false,
		"[start]\nmultiplexer = \"screen\"\n": true, "[start]\nmultiplexer = \"tmux\"\n": true,
	} {
		if err := os.WriteFile(filepath.Join(dir, "switchboard", "config.toml"), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		if got := placeConfigured(); got != want {
			t.Errorf("%q: %v", content, got)
		}
	}
}

// An older client would not list a session in herdr-core, so it is not offered one.
func TestOptionsWithoutHerdr(t *testing.T) {
	o := StartOptions{In: InHerdr, Fixed: true, Places: []string{InScreen, InTmux, InHerdr}}
	if got := o.withoutHerdr(); got.In != InScreen || got.Fixed || len(got.Places) != 2 || len(o.Places) != 3 {
		t.Errorf("%+v of %+v", got, o)
	}
	o.In = InTmux
	if got := o.withoutHerdr(); got.In != InTmux || !got.Fixed {
		t.Errorf("%+v", got)
	}
}
