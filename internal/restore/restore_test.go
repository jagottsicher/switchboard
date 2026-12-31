package restore

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/sessions"
	"github.com/jagottsicher/switchboard/internal/state"
)

// procsLinux is the output of `ps -A -o pid=,ppid=,stat=,args=` with procps, cut down to the
// processes of a few screen sessions: a shell running a proxy in its foreground, an agent run
// directly by screen with a tool shell of its own, a login shell that runs an agent the way
// switchboard used to start one, the same through the script that asks before the session closes,
// and that script asking after its agent ended.
const procsLinux = `    1     0 Ss   /sbin/init
 2831     1 Ss   SCREEN -S proxy
 2834  2831 Ss   /usr/bin/zsh -l
 3168  2834 Sl+  /usr/bin/python3 -E /home/u/.local/bin/headroom proxy --port 8787
 3312     1 Ss   SCREEN -S work
 3314  3312 Ssl+ claude --resume
 9001  3314 Ss   /usr/bin/zsh -c source snapshot.sh && eval 'go test ./...'
 4000     1 Ss   SCREEN -dmS api-claude
 4001  4000 Ss   /bin/bash -lc CLAUDE_CODE_DISABLE_MOUSE=1 claude
 4002  4001 Sl   claude
 5000     1 Ss   SCREEN -S idle
 5001  5000 Ss+  -zsh
 6000     1 Ss   SCREEN -S multi
 6001  6000 Ss   bash
 6002  6000 Ss   bash
 6003  6002 Sl+  codex
 7100     1 Ss   SCREEN -dmS web-claude
 7101  7100 Ss   /bin/sh -c "$@" st=$? sh /usr/bin/zsh -lc env X=1 claude
 7102  7101 S    /usr/bin/zsh -lc env X=1 claude
 7103  7102 Sl   claude
 7200     1 Ss   SCREEN -dmS done-claude
 7201  7200 Ss+  /bin/sh -c "$@" st=$? sh /usr/bin/zsh -lc claude
`

// procsMac is the same kind of list from the ps of macOS, which pads differently and shows the
// state with more letters.
const procsMac = `  412     1 Ss   SCREEN -S work
  413   412 Ss   -zsh
  590   413 S+   vim notes.txt
`

func fakeProcs(t *testing.T, out string, cwds map[int]string) {
	t.Helper()
	oPS, oRead, oLink, oLsof := runPS, readFile, readLink, runLsof
	t.Cleanup(func() { runPS, readFile, readLink, runLsof = oPS, oRead, oLink, oLsof })
	runPS = func() ([]byte, error) { return []byte(out), nil }
	readFile = func(string) ([]byte, error) { return nil, fs.ErrNotExist }
	readLink = func(p string) (string, error) {
		var pid int
		if _, err := fmt.Sscanf(p, "/proc/%d/cwd", &pid); err == nil {
			if d, ok := cwds[pid]; ok {
				return d, nil
			}
		}
		return "", fs.ErrNotExist
	}
	runLsof = func(int) ([]byte, error) { return nil, errors.New("no lsof") }
}

func info(id string, rec *state.Record) sessions.Info {
	pid, name, _ := strings.Cut(id, ".")
	var n int
	fmt.Sscan(pid, &n)
	return sessions.Info{Session: screen.Session{ID: id, PID: n, Name: name, State: screen.StateDetached}, Agent: rec}
}

func TestParsePS(t *testing.T) {
	procs := parsePS([]byte(procsLinux))
	if len(procs) != 22 {
		t.Fatalf("got %d processes, want 22", len(procs))
	}
	if p := procs[3]; p != (proc{PID: 3168, PPID: 2834, Stat: "Sl+", Args: "/usr/bin/python3 -E /home/u/.local/bin/headroom proxy --port 8787"}) {
		t.Errorf("procs[3] = %+v", p)
	}
	mac := parsePS([]byte(procsMac))
	if len(mac) != 3 || mac[2] != (proc{PID: 590, PPID: 413, Stat: "S+", Args: "vim notes.txt"}) {
		t.Errorf("macOS: %+v", mac)
	}
}

func TestEntryFor(t *testing.T) {
	fakeProcs(t, procsLinux+procsMac, map[int]string{3168: "/src/proxy", 2834: "/src", 3314: "/src/work",
		4002: "/src/api", 7103: "/src/web", 7201: "/src/done", 5001: "/home/u", 6003: "/src/multi", 590: "/notes"})
	procs, err := listProcs()
	if err != nil {
		t.Fatal(err)
	}
	agent := &state.Record{Agent: true}
	for _, c := range []struct {
		id   string
		rec  *state.Record
		want Entry
	}{
		{"2831.proxy", nil, Entry{Dir: "/src/proxy", Shell: true, Unquoted: true, Windows: 1,
			Command: "/usr/bin/python3 -E /home/u/.local/bin/headroom proxy --port 8787"}},
		// The agent's own tool shell is not what runs in the window.
		{"3312.work", nil, Entry{Dir: "/src/work", Command: "claude --resume", Unquoted: true, Windows: 1}},
		// A shell that only runs a command stands for its child.
		{"4000.api-claude", agent, Entry{Dir: "/src/api", Command: "claude", Unquoted: true, Windows: 1}},
		// Also through several of them.
		{"7100.web-claude", agent, Entry{Dir: "/src/web", Command: "claude", Unquoted: true, Windows: 1}},
		// Once the agent ended, the window only waits for the answer and then holds a shell.
		{"7200.done-claude", agent, Entry{Dir: "/src/done", Shell: true, Windows: 1}},
		{"5000.idle", nil, Entry{Dir: "/home/u", Shell: true, Windows: 1}},
		// Of several windows, an agent's session restores the one with the agent.
		{"6000.multi", agent, Entry{Dir: "/src/multi", Shell: true, Command: "codex", Unquoted: true, Windows: 2}},
		{"6000.multi", nil, Entry{Shell: true, Windows: 2}},
		{"412.work", nil, Entry{Dir: "/notes", Shell: true, Command: "vim notes.txt", Unquoted: true, Windows: 1}},
		{"7000.gone", nil, Entry{}},
	} {
		got := entryFor(info(c.id, c.rec), procs, true)
		c.want.ID, c.want.Name, c.want.PID = got.ID, got.Name, got.PID
		if (got.PID != 0) != (got.Command != "") {
			t.Errorf("%s: command %q of process %d", c.id, got.Command, got.PID)
		}
		if got != c.want {
			t.Errorf("%s: got %+v, want %+v", c.id, got, c.want)
		}
	}
}

func TestCommandLineFromProc(t *testing.T) {
	o := readFile
	t.Cleanup(func() { readFile = o })
	readFile = func(string) ([]byte, error) { return []byte("zsh\x00-c\x00echo 'hi' there\x00"), nil }
	if got, exact := commandLine(proc{PID: 1, Args: "ignored"}); got != `zsh -c 'echo '\''hi'\'' there'` || !exact {
		t.Errorf("commandLine() = %s, %v", got, exact)
	}
	readFile = func(string) ([]byte, error) { return nil, fs.ErrNotExist }
	if got, exact := commandLine(proc{PID: 1, Args: "grep a b file"}); got != "grep a b file" || exact {
		t.Errorf("commandLine() from ps = %s, %v", got, exact)
	}
	if got := Join([]string{"env", "A=b c", "claude"}); got != "env A='b c' claude" {
		t.Errorf("Join() = %s", got)
	}
}

func TestCwdFromLsof(t *testing.T) {
	fakeProcs(t, "", nil)
	runLsof = func(pid int) ([]byte, error) { return []byte("p42\nfcwd\nn/Users/u/src\n"), nil }
	if got := cwd(42); got != "/Users/u/src" {
		t.Errorf("cwd() = %q", got)
	}
}

func TestBootKey(t *testing.T) {
	o := readFile
	t.Cleanup(func() { readFile = o })
	readFile = func(p string) ([]byte, error) {
		switch p {
		case "/proc/sys/kernel/random/boot_id":
			return []byte("abc-123\n"), nil
		case "/proc/1/stat":
			// The name may contain spaces and parentheses; the start time is the 22nd field.
			return []byte("1 (my (init) x) S 0 1 1 0 -1 4194560 1 2 3 4 5 6 7 8 20 0 1 0 140 1000 2\n"), nil
		}
		return nil, fs.ErrNotExist
	}
	if got := bootKey(); got != "abc-123/140" {
		t.Errorf("bootKey() = %q", got)
	}
}

// lifecycle sets up a state directory, a boot key that the test changes, and the process list.
func lifecycle(t *testing.T) (dir string, boot *string) {
	t.Helper()
	dir = t.TempDir()
	b := "boot-1"
	oBoot, oNow := currentBoot, now
	t.Cleanup(func() { currentBoot, now = oBoot, oNow })
	currentBoot = func() string { return b }
	clock := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
	now = func() time.Time { clock = clock.Add(time.Second); return clock }
	fakeProcs(t, procsLinux, map[int]string{3168: "/src/proxy", 3314: "/src/work"})
	return dir, &b
}

func names(es []Entry) []string {
	var out []string
	for _, e := range es {
		out = append(out, e.Name)
	}
	return out
}

func running(ids ...string) []screen.Session {
	var out []screen.Session
	for _, id := range ids {
		out = append(out, info(id, nil).Session)
	}
	return out
}

func TestLifecycle(t *testing.T) {
	dir, boot := lifecycle(t)
	agent := &state.Record{Agent: true, Status: state.StatusIdle, AgentSession: "s-1", Cwd: "/src/work"}
	if err := Observe(dir, []sessions.Info{info("2831.proxy", nil), info("3312.work", agent)}); err != nil {
		t.Fatal(err)
	}
	if p, _ := Pending(dir, running("2831.proxy", "3312.work")); len(p) != 0 {
		t.Fatalf("pending before any restart: %v", names(p))
	}
	// Ended while the machine kept running: forgotten.
	if err := Observe(dir, []sessions.Info{info("3312.work", agent)}); err != nil {
		t.Fatal(err)
	}
	// The machine restarts: nothing runs, and the work session is pending.
	*boot = "boot-2"
	if err := Observe(dir, nil); err != nil {
		t.Fatal(err)
	}
	p, err := Pending(dir, nil)
	if err != nil || !reflect.DeepEqual(names(p), []string{"work"}) {
		t.Fatalf("pending after the restart = %v, %v", names(p), err)
	}
	if e := p[0]; !e.Agent || e.AgentSession != "s-1" || e.Dir != "/src/work" || e.Command != "claude --resume" {
		t.Errorf("pending entry = %+v", e)
	}
	// Later listings keep it, also after a second restart.
	Observe(dir, []sessions.Info{info("100.other", nil)})
	*boot = "boot-3"
	Observe(dir, nil)
	if p, _ := Pending(dir, nil); !reflect.DeepEqual(names(p), []string{"work", "other"}) {
		t.Errorf("pending after a second restart = %v", names(p))
	}
	// A session of the same name that runs again is back.
	if p, _ := Pending(dir, running("200.work")); !reflect.DeepEqual(names(p), []string{"other"}) {
		t.Errorf("pending with work running = %v", names(p))
	}
	// Forget takes the old ID as well.
	if err := Forget(dir, []string{"100.other"}); err != nil {
		t.Fatal(err)
	}
	if p, _ := Pending(dir, nil); len(p) != 0 {
		t.Errorf("pending after forgetting by ID = %v", names(p))
	}
}

// TestDefaultNamesDoNotComeBack: the next screen on the same terminal gets the same default name
// without being the same session.
func TestDefaultNamesDoNotComeBack(t *testing.T) {
	dir, boot := lifecycle(t)
	Observe(dir, []sessions.Info{info("300.pts-0.box", nil), info("301.api", nil)})
	*boot = "boot-2"
	p, _ := Pending(dir, running("400.pts-0.box", "401.api"))
	if !reflect.DeepEqual(names(p), []string{"pts-0.box"}) {
		t.Errorf("pending = %v", names(p))
	}
	if err := Forget(dir, nil); err != nil {
		t.Fatal(err)
	}
	if p, _ := Pending(dir, nil); len(p) != 0 {
		t.Errorf("pending after Forget = %v", names(p))
	}
}

// TestFilePerMachine: machines that share their state directory keep their own sessions.
func TestFilePerMachine(t *testing.T) {
	dir, _ := lifecycle(t)
	o := hostName
	t.Cleanup(func() { hostName = o })
	hostName = func() string { return "a" }
	Observe(dir, []sessions.Info{info("2831.proxy", nil)})
	hostName = func() string { return "b/c" }
	Observe(dir, nil)
	if filepath.Base(path(dir, inScreen)) != "restore-b-c.json" {
		t.Errorf("path = %s", path(dir, inScreen))
	}
	hostName = func() string { return "a" }
	if f := read(dir, inScreen); len(f.Live) != 1 {
		t.Errorf("machine a lost its sessions: %+v", f)
	}
}

func TestObserveScansOnlyWhenNeeded(t *testing.T) {
	dir, _ := lifecycle(t)
	scans := 0
	runPS = func() ([]byte, error) { scans++; return []byte(procsLinux), nil }
	one := []sessions.Info{info("2831.proxy", nil)}
	Observe(dir, one)
	Observe(dir, one)
	if scans != 1 {
		t.Errorf("scans for an unchanged list = %d, want 1", scans)
	}
	Observe(dir, append(one, info("3312.work", nil)))
	if scans != 2 {
		t.Errorf("scans after a new session = %d, want 2", scans)
	}
	o := rescan
	t.Cleanup(func() { rescan = o })
	rescan = 0
	Observe(dir, one)
	if scans != 3 {
		t.Errorf("scans after rescan = %d, want 3", scans)
	}
	// A failing ps keeps what is known.
	runPS = func() ([]byte, error) { return nil, errors.New("no ps") }
	if err := Observe(dir, one); err != nil {
		t.Fatal(err)
	}
	f, _ := update(dir, inScreen, func(*file) {})
	if len(f.Live) != 1 || f.Live[0].Command == "" {
		t.Errorf("live after a failing ps = %+v", f.Live)
	}
}

func TestAgentRecordWins(t *testing.T) {
	dir, boot := lifecycle(t)
	rec := &state.Record{Agent: true, Status: state.StatusWorking, Cwd: "/src/api2",
		Command: "env CLAUDE_CODE_DISABLE_MOUSE=1 ANTHROPIC_BASE_URL=http://127.0.0.1:8787 claude"}
	exited := &state.Record{Agent: true, Status: state.StatusExited, AgentSession: "old"}
	Observe(dir, []sessions.Info{info("4000.api-claude", rec), info("5000.idle", exited)})
	// The hook of the agent reports its session later.
	if err := Touch(dir, "4000.api-claude", state.Record{Agent: true, Status: state.StatusIdle, AgentSession: "s-9", Cwd: "/src/api2"}); err != nil {
		t.Fatal(err)
	}
	*boot = "boot-2"
	p, _ := Pending(dir, nil)
	if len(p) != 2 {
		t.Fatalf("pending = %+v", p)
	}
	if e := p[0]; !e.Agent || e.Command != rec.Command || e.Shell || e.AgentSession != "s-9" || e.Dir != "/src/api2" {
		t.Errorf("agent entry = %+v", e)
	}
	if e := p[1]; e.Agent || e.AgentSession != "" {
		t.Errorf("an agent that exited is restored as a shell: %+v", e)
	}
}

func TestTouchWithoutFile(t *testing.T) {
	dir := t.TempDir()
	if err := Touch(dir, "1.x", state.Record{}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path(dir, inScreen)); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Touch created the file: %v", err)
	}
}

func TestDamagedFileStartsOver(t *testing.T) {
	dir, _ := lifecycle(t)
	os.WriteFile(path(dir, inScreen), []byte("{not json"), 0o600)
	if err := Observe(dir, []sessions.Info{info("2831.proxy", nil)}); err != nil {
		t.Fatal(err)
	}
	f, _ := update(dir, inScreen, func(*file) {})
	if len(f.Live) != 1 {
		t.Errorf("live = %+v", f.Live)
	}
}

// Hooks fire on every tool call. A Touch that changes nothing must not take the lock or work out
// the boot, which runs ps where there is no /proc.
func TestTouchThatChangesNothingStaysCheap(t *testing.T) {
	dir, _ := lifecycle(t)
	rec := state.Record{Agent: true, Status: state.StatusWorking, AgentSession: "s-1", Cwd: "/src/api"}
	Observe(dir, []sessions.Info{info("4000.api-claude", &rec)})
	if err := Touch(dir, "4000.api-claude", rec); err != nil {
		t.Fatal(err)
	}
	boots := 0
	orig := currentBoot
	currentBoot = func() string { boots++; return orig() }
	for _, r := range []state.Record{rec, {Agent: true, Status: state.StatusIdle, AgentSession: "s-1", Cwd: "/src/api"}} {
		if err := Touch(dir, "4000.api-claude", r); err != nil {
			t.Fatal(err)
		}
	}
	if err := Touch(dir, "9.other", rec); err != nil {
		t.Fatal(err)
	}
	if boots != 0 {
		t.Errorf("the boot was worked out %d times for touches that change nothing", boots)
	}
	// A change still goes through.
	rec.AgentSession = "s-2"
	if err := Touch(dir, "4000.api-claude", rec); err != nil || boots != 1 {
		t.Fatalf("Touch with a change: %v, boots %d", err, boots)
	}
	f, _ := update(dir, inScreen, func(*file) {})
	if len(f.Live) != 1 || f.Live[0].AgentSession != "s-2" {
		t.Errorf("live = %+v", f.Live)
	}
}

func TestHangingPSIsStopped(t *testing.T) {
	bin := t.TempDir()
	sleep, err := exec.LookPath("sleep")
	if err != nil {
		t.Skip("no sleep")
	}
	os.WriteFile(filepath.Join(bin, "ps"), []byte("#!/bin/sh\nexec "+sleep+" 30\n"), 0o755)
	t.Setenv("PATH", bin)
	orig := procTimeout
	t.Cleanup(func() { procTimeout = orig })
	procTimeout = 200 * time.Millisecond
	start := time.Now()
	if _, err := runPS(); err == nil || !strings.Contains(err.Error(), "did not answer") {
		t.Errorf("runPS() = %v", err)
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Errorf("runPS() took %s", d)
	}
}
