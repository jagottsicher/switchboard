//go:build integration

package completion_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/creack/pty"

	"github.com/jagottsicher/switchboard/internal/completion"
)

// These tests type into real shells, because the scripts depend on how each shell takes a line
// apart and puts a value back. A stand-in for switchboard answers completion with the real program
// and otherwise writes down the arguments it was started with, which is what counts in the end.

const fakeScreen = `#!/bin/sh
printf 'There are screens on:\n'
for s in 101.api '102.my api' '103.my app' 104.twin 105.twin 106.web-gateway "107.it's" 108.Kohärenz; do
	printf '\t%s\t(Detached)\n' "$s"
done
printf '8 Sockets in /run/screen.\n'
`

const standIn = `#!/bin/sh
case $1 in
__complete*|completion) exec "$SB_REAL" "$@" ;;
esac
printf '%s\n' "$@" > "$SB_OUT.tmp" && mv "$SB_OUT.tmp" "$SB_OUT"
`

// world is a home directory with a team, guests, a host and files.
func world(t *testing.T) (dir string, env []string) {
	t.Helper()
	dir = t.TempDir()
	write := func(name, content string, mode os.FileMode) {
		t.Helper()
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), mode); err != nil {
			t.Fatal(err)
		}
	}
	write("bin/screen", fakeScreen, 0o700)
	write("bin/switchboard", standIn, 0o700)
	write("bin/sbtestcommand", "#!/bin/sh\n", 0o700)
	if err := os.Symlink("switchboard", filepath.Join(dir, "bin", "swb")); err != nil {
		t.Fatal(err)
	}
	write("config/switchboard/config.toml", "[[host]]\nname = \"box\"\nssh = \"box.invalid\"\n", 0o600)
	write("config/switchboard/teams.toml", "[[team]]\nname = \"shop\"\nmembers = [\"web-*\"]\nallow = \"talk\"\n", 0o600)
	const key = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAI"
	write("config/switchboard/guests.toml", "[[guest]]\nname = \"anna\"\nkeys = [\""+key+
		"OMqqnkVzrm0SdG6UOoqKLsabgH5C9okWi0dh2l9GKJl\"]\n[[guest]]\nname = \"tom\"\nkeys = [\""+key+
		"HUWc0PSYCgbAUcQn5hPX5Ypn7DZE1XqHDyTqjCPTRUm\"]\n", 0o600)
	write("state/switchboard/hosts/box.json", `{"at":"2099-01-01T00:00:00Z","sessions":[{"id":"201.worker","status":"waiting"}]}`, 0o600)
	write("work/key.pub", "", 0o600)
	write("work/key.txt", "", 0o600)
	if err := os.MkdirAll(filepath.Join(dir, "work", "zq$(touch MARK)"), 0o700); err != nil {
		t.Fatal(err)
	}
	env = []string{"HOME=" + dir, "ZDOTDIR=" + dir, "TERM=xterm", "LANG=C.UTF-8", "SB_REAL=" + program(t), "SB_OUT=" + filepath.Join(dir, "out"),
		"PATH=" + filepath.Join(dir, "bin") + ":/usr/local/bin:/usr/bin:/bin:/opt/homebrew/bin",
		"XDG_CONFIG_HOME=" + filepath.Join(dir, "config"), "XDG_STATE_HOME=" + filepath.Join(dir, "state"),
		"XDG_RUNTIME_DIR=" + filepath.Join(dir, "run"), "XDG_DATA_HOME=" + filepath.Join(dir, "data"),
		"XDG_CACHE_HOME=" + filepath.Join(dir, "cache")}
	return dir, env
}

var program = func() func(t *testing.T) string {
	var once sync.Once
	var path string
	var out []byte
	var err error
	return func(t *testing.T) string {
		t.Helper()
		once.Do(func() {
			// In a container without Go, to test another version of a shell.
			if path = os.Getenv("SB_PROGRAM"); path != "" {
				return
			}
			var dir string
			if dir, err = os.MkdirTemp("", "sbcomplete"); err != nil {
				return
			}
			path = filepath.Join(dir, "switchboard")
			out, err = exec.Command("go", "build", "-o", path, "../../cmd/switchboard").CombinedOutput()
		})
		if err != nil {
			t.Fatalf("building switchboard: %v\n%s", err, out)
		}
		return path
	}
}()

func TestMain(m *testing.M) {
	code := m.Run()
	dirs, _ := filepath.Glob(filepath.Join(os.TempDir(), "sbcomplete*", "switchboard"))
	for _, d := range dirs {
		os.RemoveAll(filepath.Dir(d))
	}
	os.Exit(code)
}

// terminal is a shell on a pseudo terminal.
type terminal struct {
	t    *testing.T
	f    *os.File
	mu   sync.Mutex
	seen bytes.Buffer
	last time.Time
}

func open(t *testing.T, dir string, env []string, args ...string) *terminal {
	t.Helper()
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Env, cmd.Dir = env, filepath.Join(dir, "work")
	f, err := pty.StartWithSize(cmd, &pty.Winsize{Rows: 40, Cols: 120})
	if err != nil {
		t.Fatal(err)
	}
	term := &terminal{t: t, f: f, last: time.Now()}
	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := f.Read(buf)
			if err != nil {
				return
			}
			term.mu.Lock()
			term.seen.Write(buf[:n])
			term.last = time.Now()
			term.mu.Unlock()
			// fish asks the terminal what it is and waits for the answer.
			if bytes.Contains(buf[:n], []byte("\x1b[0c")) || bytes.Contains(buf[:n], []byte("\x1b[c")) {
				f.WriteString("\x1b[?62c")
			}
		}
	}()
	t.Cleanup(func() {
		cmd.Process.Kill()
		cmd.Wait()
		f.Close()
	})
	return term
}

// settle waits for the shell to answer what was typed when it had printed seen bytes, and then
// until it has printed nothing for a while.
func (s *terminal) settle(seen int) {
	start := time.Now()
	for ; time.Since(start) < 10*time.Second; time.Sleep(20 * time.Millisecond) {
		s.mu.Lock()
		answered, quiet := s.seen.Len() > seen, time.Since(s.last)
		s.mu.Unlock()
		if answered && quiet > 300*time.Millisecond || !answered && time.Since(start) > time.Second {
			return
		}
	}
}

// load gets the shell ready. What is typed while a shell still starts may be lost, so it is typed
// again until the shell has run it.
func (s *terminal) load(line string) {
	s.t.Helper()
	for range 5 {
		s.settle(0)
		s.enter(line + "; echo rea''dy\r")
		for end := time.Now().Add(3 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
			if strings.Contains(s.output(), "ready") {
				s.settle(0)
				return
			}
		}
	}
	s.t.Fatalf("the shell did not get ready:\n%q", s.output())
}

func (s *terminal) output() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.seen.String()
}

// enter types keys, waiting for the shell after every Tab.
func (s *terminal) enter(keys string) {
	s.t.Helper()
	for _, part := range strings.SplitAfter(keys, "\t") {
		seen := len(s.output())
		if _, err := s.f.WriteString(part); err != nil {
			s.t.Fatal(err)
		}
		s.settle(seen)
	}
}

type shell struct {
	name string
	args []string
	load string
}

func shells(t *testing.T) []shell {
	bash := "bash"
	if b := os.Getenv("SB_BASH"); b != "" { // another version to test
		bash = b
	}
	var out []shell
	for _, s := range []shell{
		{"bash", []string{bash, "--noprofile", "--norc", "-i"}, `eval "$(switchboard completion bash)"`},
		{"zsh", []string{"zsh", "-f", "-i"}, `eval "$(switchboard completion zsh)"`},
		{"fish", []string{"fish", "--no-config", "-i"}, `switchboard completion fish | source`},
	} {
		if os.Getenv("SB_INSTALLED") != "" { // the files of a package, which the shells must find
			s.load = map[string]string{"bash": ". /usr/share/bash-completion/bash_completion",
				"zsh": "autoload -Uz compinit; compinit -u", "fish": "true"}[s.name]
			// Without its configuration, fish does not look at the files of packages.
			s.args = slices.DeleteFunc(s.args, func(a string) bool { return a == "--no-config" })
		}
		if _, err := exec.LookPath(s.args[0]); err != nil {
			t.Logf("%s is not installed", s.name)
			continue
		}
		out = append(out, s)
	}
	return out
}

func TestShellsComplete(t *testing.T) {
	type testCase struct {
		name, keys string
		want       []string
		not        string // shells this does not apply to
	}
	tests := []testCase{
		{"name", "switchboard peek ap\t", []string{"peek", "api"}, ""},
		{"command", "switchboard pee\tap\t", []string{"peek", "api"}, ""},
		{"second name of the program", "swb peek ap\t", []string{"peek", "api"}, ""},
		{"after a variable", "A=1 switchboard peek ap\t", []string{"peek", "api"}, ""},
		{"after another command", "true; switchboard peek ap\t", []string{"peek", "api"}, ""},
		{"PID", "switchboard peek 101\t", []string{"peek", "101.api"}, ""},
		{"middle of a name", "switchboard peek gate\t", []string{"peek", "web-gateway"}, ""},
		{"umlaut", "switchboard peek Ko\t", []string{"peek", "Kohärenz"}, ""},
		{"umlaut typed", "switchboard peek Kohä\t", []string{"peek", "Kohärenz"}, ""},
		{"umlaut in open quote", "switchboard peek \"Kohä\t", []string{"peek", "Kohärenz"}, ""},
		{"middle of a name on a host", "switchboard peek box:ork\t", []string{"peek", "box:worker"}, ""},
		{"blank", "switchboard peek my\ti\t", []string{"peek", "my api"}, "fish"},
		{"blank in open quote", "switchboard peek \"my api\t", []string{"peek", "my api"}, ""},
		{"blank in open single quote", "switchboard peek 'my app\t", []string{"peek", "my app"}, ""},
		{"apostrophe", "switchboard peek it\t", []string{"peek", "it's"}, ""},
		{"apostrophe in open quote", "switchboard peek \"it\t", []string{"peek", "it's"}, ""},
		{"apostrophe in open single quote", "switchboard peek 'it\t", []string{"peek", "it's"}, "fish"},
		{"same name twice changes nothing", "switchboard peek twi\t", []string{"peek", "twi"}, "fish"},
		{"host", "switchboard peek box:w\t", []string{"peek", "box:worker"}, ""},
		{"host and PID", "switchboard peek box:20\t", []string{"peek", "box:201.worker"}, ""},
		{"host in open quote", "switchboard peek \"box:w\t", []string{"peek", "box:worker"}, ""},
		{"flag", "switchboard team add api --t\tsh\t", []string{"team", "add", "api", "--to", "shop"}, ""},
		{"flag with =", "switchboard team add api --to=s\t", []string{"team", "add", "api", "--to=shop"}, ""},
		{"second of a list", "switchboard share api --with anna,t\t", []string{"share", "api", "--with", "anna,tom"}, ""},
		{"@", "switchboard chat @an\t", []string{"chat", "@anna"}, ""},
		{"earlier word with a blank", "switchboard share \"my api\" --with to\t", []string{"share", "my api", "--with", "tom"}, ""},
		{"file with an extension", "switchboard guest add tom k\t", []string{"guest", "add", "tom", "key.pub"}, ""},
		{"command of a new session", "switchboard new x -- sbtestc\t", []string{"new", "x", "--", "sbtestcommand"}, ""},
		{"directory", "switchboard new x -C z\t\x05 -- true", []string{"new", "x", "-C", "zq$(touch MARK)", "--", "true"}, "zsh fish"},
	}
	for _, s := range shells(t) {
		if s.name == "bash" && exec.Command(s.args[0], "-c", "((BASH_VERSINFO[0] * 100 + BASH_VERSINFO[1] >= 404))").Run() != nil {
			// Older versions do not look for a completion behind a variable.
			tests = slices.DeleteFunc(slices.Clone(tests), func(c testCase) bool { return c.name == "after a variable" })
		}
		for _, tt := range tests {
			t.Run(s.name+"/"+tt.name, func(t *testing.T) {
				if strings.Contains(tt.not, s.name) {
					t.Skip("does not apply")
				}
				t.Parallel()
				dir, env := world(t)
				term := open(t, dir, env, s.args...)
				term.load(s.load)
				term.enter(tt.keys)
				term.enter("\r")
				var got []string
				for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
					if data, err := os.ReadFile(filepath.Join(dir, "out")); err == nil {
						got = strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
						break
					}
				}
				for i := range got {
					got[i] = strings.TrimSuffix(got[i], "/")
				}
				if !slices.Equal(got, tt.want) {
					t.Errorf("typed %q, got %q, want %q; the terminal shows:\n%q", tt.keys, got, tt.want, term.output())
				}
				if _, err := os.Stat(filepath.Join(dir, "work", "MARK")); err == nil {
					t.Error("the name of a directory was run")
				}
			})
		}
	}
}

// A Tab must not run what stands in $(...) on the line.
func TestTabRunsNothing(t *testing.T) {
	for _, s := range shells(t) {
		if s.name == "fish" {
			continue // fish expands words by itself
		}
		t.Run(s.name, func(t *testing.T) {
			t.Parallel()
			dir, env := world(t)
			term := open(t, dir, env, s.args...)
			term.load(s.load)
			term.enter("switchboard share $(touch MARK) `touch MARK` --with a\t\t")
			if _, err := os.Stat(filepath.Join(dir, "work", "MARK")); err == nil {
				t.Errorf("Tab ran a command on the line:\n%q", term.output())
			}
		})
	}
}

// The list shows the descriptions, and a hint when there is nothing to choose, which must not get
// into the line.
func TestListAndHint(t *testing.T) {
	for _, s := range shells(t) {
		t.Run(s.name, func(t *testing.T) {
			t.Parallel()
			dir, env := world(t)
			term := open(t, dir, env, s.args...)
			term.load(s.load)
			term.enter("switchboard share api --allow \t\t")
			if out := term.output(); !strings.Contains(out, "answer dialogs") {
				t.Errorf("no descriptions:\n%q", out)
			}
			term.enter("\x03")
			if s.name == "fish" {
				return // fish cannot show hints
			}
			term.enter("switchboard team create \t\t")
			if out := term.output(); !strings.Contains(out, "a name for the new team") {
				t.Errorf("no hint:\n%q", out)
			}
			term.enter("x\r")
			data, _ := os.ReadFile(filepath.Join(dir, "out"))
			if string(data) != "team\ncreate\nx\n" {
				t.Errorf("the hint got into the line: %q", data)
			}
		})
	}
}

func TestScripts(t *testing.T) {
	for _, shell := range completion.Shells {
		with, err := completion.Script(shell, true)
		if err != nil || !strings.Contains(with, "__complete ") || !strings.Contains(with, "swb") {
			t.Errorf("%s: %v\n%.300s", shell, err, with)
		}
		without, err := completion.Script(shell, false)
		if err != nil || !strings.Contains(without, "__completeNoDesc ") {
			t.Errorf("%s without descriptions: %v", shell, err)
		}
	}
	if _, err := completion.Script("tcsh", true); err == nil {
		t.Error("a script for an unknown shell")
	}
}
