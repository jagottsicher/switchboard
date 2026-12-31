package host

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jagottsicher/switchboard/internal/answer"
	"github.com/jagottsicher/switchboard/internal/detect"
	"github.com/jagottsicher/switchboard/internal/restore"
	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/sessions"
	"github.com/jagottsicher/switchboard/internal/state"
	"github.com/jagottsicher/switchboard/internal/talk"
)

// The test binary doubles as the switchboard on the remote side: the fake ssh below runs it with
// SB_HELPER set, and TestMain then serves a fake host instead of running the tests.
func TestMain(m *testing.M) {
	switch os.Getenv("SB_HELPER") {
	case "serve":
		Serve(os.Stdin, os.Stdout, fakeHost{log: os.Getenv("SB_LOG")}, "test")
		os.Exit(0)
	case "starter":
		Serve(os.Stdin, os.Stdout, starterHost{}, "test")
		os.Exit(0)
	case "forced-relay":
		// sshd runs the forced command of the key, whatever the client asked for.
		ServeWith(os.Stdin, os.Stdout, fakeHost{log: os.Getenv("SB_LOG")}, "test", ServeOptions{RelayOnly: true})
		os.Exit(0)
	case "args":
		// Records the command line the client asked for, then serves.
		os.WriteFile(os.Getenv("SB_LOG"), []byte(strings.Join(os.Args[1:], " ")), 0o600)
		Serve(os.Stdin, os.Stdout, fakeHost{}, "test")
		os.Exit(0)
	case "old-relay":
		fmt.Fprintln(os.Stderr, "Error: unknown flag: --relay-only")
		os.Exit(1)
	case "old":
		fmt.Fprintln(os.Stderr, `Error: unknown command "serve" for "switchboard"`)
		os.Exit(1)
	case "cli":
		// The switchboard that Install copied, run on the "remote" side.
		if len(os.Args) > 1 {
			fmt.Println("switchboard test " + strings.Join(os.Args[1:], " "))
			os.Exit(0)
		}
	case "oldops":
		// A server of protocol 1 from before an operation was added.
		fmt.Println(`{"switchboard":"switchboard","protocol":1,"version":"0.1.1"}`)
		sc := bufio.NewScanner(os.Stdin)
		for sc.Scan() {
			var req struct {
				ID int    `json:"id"`
				Op string `json:"op"`
			}
			json.Unmarshal(sc.Bytes(), &req)
			out, _ := json.Marshal(map[string]any{"id": req.ID, "error": fmt.Sprintf("unknown operation %q", req.Op)})
			fmt.Println(string(out))
		}
		os.Exit(0)
	case "huge":
		// A server whose answer is longer than the client accepts.
		fmt.Printf(`{"switchboard":"switchboard","protocol":%d,"version":"test"}`+"\n", ProtocolVersion)
		bufio.NewReader(os.Stdin).ReadString('\n')
		fmt.Println(`{"id":1,"lines":["` + strings.Repeat("x", 2<<20) + `"]}`)
		io.Copy(io.Discard, os.Stdin)
		os.Exit(0)
	case "silent":
		// A server that says hello and then never answers.
		fmt.Printf(`{"switchboard":"switchboard","protocol":%d,"version":"test"}`+"\n", ProtocolVersion)
		io.Copy(io.Discard, os.Stdin)
		os.Exit(0)
	case "proto99":
		fmt.Println(`{"switchboard":"switchboard","protocol":99,"version":"9.9"}`)
		time.Sleep(time.Second)
		os.Exit(0)
	}
	// Listings are remembered in the state directory, which must not be the one of the user.
	dir, err := os.MkdirTemp("", "sbhost")
	if err != nil {
		panic(err)
	}
	os.Setenv("XDG_STATE_HOME", dir)
	// What is installed on this machine must not decide how a test ends.
	realFindIn = findIn
	findIn = func([]string, string) string { return "" }
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

var updated = time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)

var fakeInfo = sessions.Info{
	Session:  screen.Session{ID: "42.agent", PID: 42, Name: "agent", State: screen.StateDetached},
	Agent:    &state.Record{Session: "42.agent", Window: "1", Agent: true, Status: state.StatusWaiting, UpdatedAt: updated},
	Detected: &detect.Result{Agent: "claude-code", Status: state.StatusWaiting, Question: "Proceed?", Options: []string{"Yes", "No"}},
	Status:   state.StatusWaiting,
	Message:  "Proceed?",
}

// fakeHost answers with fixed data and appends what is typed to the file log.
type fakeHost struct{ log string }

func (fakeHost) Name() string { return "" }
func (fakeHost) Snapshot(id string, _ int) ([]string, error) {
	return []string{"\x1b[38;5;1mcolored " + id + "\x1b[0m"}, nil
}
func (fakeHost) List() (sessions.Listing, error) {
	return sessions.Listing{Sessions: []sessions.Info{fakeInfo}, Warn: errors.New("cleanup failed")}, nil
}
func (fakeHost) Find(q string) (screen.Session, int, error) {
	if q != "agent" {
		return screen.Session{}, 0, fmt.Errorf("no session %q found", q)
	}
	return fakeInfo.Session, 1, nil
}
func (fakeHost) Hardcopy(id string, window int, scrollback bool) ([]string, error) {
	return []string{fmt.Sprintf("%s %d %v", id, window, scrollback)}, nil
}
func (h fakeHost) Stuff(id string, window int, text string, enter bool) error {
	f, err := os.OpenFile(h.log, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = fmt.Fprintf(f, "%s|%d|%s|%v\n", id, window, text, enter)
	return err
}
func (fakeHost) ReadDialog(id string, window int) (answer.Dialog, error) {
	if id == "1.idle" {
		return answer.Dialog{}, answer.ErrNoDialog
	}
	return answer.Dialog{Question: "Proceed?", Options: []string{"Yes", "No"}, Fingerprint: "fp"}, nil
}
func (fakeHost) SendChoice(id string, window, n int, label, fp string) error {
	if fp != "fp" {
		return answer.ErrChanged
	}
	return nil
}
func (fakeHost) SendText(id string, window, n int, label, fp, text string) error {
	if text == "late" {
		return fmt.Errorf("%w: the agent did not show its input line", answer.ErrTextNotSent)
	}
	return nil
}
func (fakeHost) Start(dir, command string, size Size) (screen.Session, error) {
	if dir == "/missing" {
		return screen.Session{}, errors.New("stat /missing: no such file or directory")
	}
	return screen.Session{ID: "77." + command, PID: 77, Name: command, State: screen.StateDetached}, nil
}
func (fakeHost) ToggleMouse(id string, window int) (bool, error) { return window == 1, nil }
func (h fakeHost) MarkUsed(id string) error {
	f, err := os.OpenFile(h.log, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = fmt.Fprintf(f, "used|%s\n", id)
	return err
}
func (fakeHost) StartShell(dir string, size Size) (screen.Session, error) {
	return screen.Session{ID: fmt.Sprintf("78.shell-%dx%d", size.Cols, size.Rows), PID: 78, Name: "shell", State: screen.StateDetached}, nil
}
func (fakeHost) CompleteDir(prefix string) ([]string, error) {
	return []string{prefix + "a/", prefix + "b/"}, nil
}
func (fakeHost) PutFile(id string, _ int, name string, _ []byte) (string, error) {
	return "/fake/" + id + "/" + name, nil
}
func (fakeHost) History(id string) ([]state.Event, error) {
	return []state.Event{{Time: updated, Event: "Stop", Status: "idle"}}, nil
}
func (fakeHost) Restorable() ([]restore.Entry, error) {
	return []restore.Entry{{ID: "1.api-claude", Name: "api-claude", Agent: true, Command: "claude"}, {ID: "2.proxy-sh", Name: "proxy-sh", Shell: true}}, nil
}
func (fakeHost) Restore(names []string, size Size) ([]restore.Result, error) {
	var out []restore.Result
	for _, n := range names {
		_, name, _ := strings.Cut(n, ".")
		out = append(out, restore.Result{Name: name, Session: "9." + name, Warning: fmt.Sprintf("%dx%d", size.Cols, size.Rows)})
	}
	return out, nil
}
func (h fakeHost) Forget(names []string) error {
	return h.Stuff("forget", 0, strings.Join(names, ","), false)
}
func (fakeHost) AttachCmd(string) *exec.Cmd { return nil }
func (fakeHost) Close() error               { return nil }

// fakeSSH installs an ssh that drops its options and the host and runs the command with sh,
// like ssh does on the remote side. The host "down" fails like an unreachable machine, and
// "chatty" prints a greeting first, like a noisy login shell.
func fakeSSH(t *testing.T, helper string) string {
	t.Helper()
	dir := t.TempDir()
	script := `#!/bin/sh
echo call >> "$SB_LOG.ssh"
while [ $# -gt 0 ]; do
  case "$1" in
    -o) shift 2 ;;
    -T|-t) shift ;;
    --) shift; break ;;
    *) break ;;
  esac
done
host=$1; shift
case "$host" in
  down) echo "ssh: connect to host down port 22: Connection refused" >&2; exit 255 ;;
  chatty) echo "Welcome to chatty" ;;
  trunc) case "$*" in *"cat >"*) head -c 20 | sh -c "$*"; exit $? ;; esac ;;
esac
exec sh -c "$*"
`
	path := filepath.Join(dir, "ssh")
	if err := os.WriteFile(path, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	orig := sshCommand
	t.Cleanup(func() { sshCommand = orig })
	sshCommand = path
	t.Setenv("SB_HELPER", helper)
	log := filepath.Join(dir, "typed")
	t.Setenv("SB_LOG", log)
	return log
}

func self(t *testing.T) string {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return exe
}

func TestRemoteRoundTrip(t *testing.T) {
	log := fakeSSH(t, "serve")
	r := NewRemote("box", "", self(t))
	defer r.Close()

	list, err := r.List()

	infos, warn := list.Sessions, list.Warn
	if err != nil {
		t.Fatal(err)
	}
	want := fakeInfo
	want.Host = "box"
	if len(infos) != 1 || !reflect.DeepEqual(infos[0], want) {
		got, _ := json.Marshal(infos)
		t.Errorf("List() = %s", got)
	}
	if warn == nil || warn.Error() != "cleanup failed" {
		t.Errorf("warn = %v", warn)
	}

	s, window, err := r.Find("agent")
	if err != nil || s.ID != "42.agent" || window != 1 {
		t.Errorf("Find() = %+v, %d, %v", s, window, err)
	}
	if _, _, err := r.Find("nope"); err == nil || !strings.Contains(err.Error(), `"nope"`) {
		t.Errorf("Find(nope) err = %v", err)
	}

	lines, err := r.Hardcopy("42.agent", 1, true)
	if err != nil || !reflect.DeepEqual(lines, []string{"42.agent 1 true"}) {
		t.Errorf("Hardcopy() = %q, %v", lines, err)
	}

	text := `a\b ^c $HOME 'q' "d" äöü`
	if err := r.Stuff("42.agent", 1, text, true); err != nil {
		t.Fatal(err)
	}
	typed, _ := os.ReadFile(log)
	if string(typed) != "42.agent|1|"+text+"|true\n" {
		t.Errorf("typed %q", typed)
	}

	d, err := r.ReadDialog("42.agent", 1)
	if err != nil || d.Fingerprint != "fp" || len(d.Options) != 2 {
		t.Errorf("ReadDialog() = %+v, %v", d, err)
	}
	if _, err := r.ReadDialog("1.idle", 0); !errors.Is(err, answer.ErrNoDialog) {
		t.Errorf("ReadDialog(idle) err = %v, want ErrNoDialog", err)
	}
	if err := r.SendChoice("42.agent", 1, 2, "No", "fp"); err != nil {
		t.Error(err)
	}
	if err := r.SendChoice("42.agent", 1, 2, "No", "old"); !errors.Is(err, answer.ErrChanged) {
		t.Errorf("SendChoice(old) err = %v, want ErrChanged", err)
	}
}

func TestRemoteReconnectsAfterClose(t *testing.T) {
	fakeSSH(t, "serve")
	r := NewRemote("box", "", self(t))
	defer r.Close()
	if _, err := r.List(); err != nil {
		t.Fatal(err)
	}
	r.Close()
	if _, err := r.List(); err != nil {
		t.Fatalf("after Close: %v", err)
	}
}

func TestRemoteConnectionErrors(t *testing.T) {
	tests := []struct {
		name, helper, alias, binary string
		offline                     bool
		want                        string
	}{
		{"unreachable", "serve", "down", "", true, "Connection refused"},
		{"binary missing", "serve", "box", "/nonexistent/switchboard", false, "set binary"},
		{"too old", "old", "box", "", false, "too old"},
		{"other protocol", "proto99", "box", "", false, "protocol 99"},
		{"chatty login", "serve", "chatty", "", false, "Welcome to chatty"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fakeSSH(t, tt.helper)
			binary := tt.binary
			if binary == "" {
				binary = self(t)
			}
			r := NewRemote("box", tt.alias, binary)
			defer r.Close()
			_, err := r.List()
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("err = %v, want %q", err, tt.want)
			}
			if errors.Is(err, ErrOffline) != tt.offline {
				t.Errorf("offline = %v, want %v", errors.Is(err, ErrOffline), tt.offline)
			}
		})
	}
}

func TestRemoteBinaryAndAttach(t *testing.T) {
	if got := remoteBinary("~/.local/bin/switch board"); got != `"$HOME"/'.local/bin/switch board'` {
		t.Errorf("remoteBinary = %s", got)
	}
	if got := remoteBinary("it's"); got != `'it'\''s'` {
		t.Errorf("remoteBinary = %s", got)
	}
	orig := controlDirFor
	t.Cleanup(func() { controlDirFor = orig })
	controlDirFor = func() (string, error) { return "/run/sb", nil }
	r := NewRemote("box", "-oProxyCommand=evil", "")
	args := r.AttachCmd("42.my agent").Args[1:]
	joined := strings.Join(args, " ")
	if !strings.HasPrefix(joined, "-t ") || strings.Contains(joined, "BatchMode") ||
		!strings.Contains(joined, "ControlPath=/run/sb/%C") ||
		!strings.HasSuffix(joined, "exec screen -x \"$1\"' 'sh' '42.my agent'") ||
		!strings.Contains(joined, "-- -oProxyCommand=evil 'sh' '-c' ") {
		t.Errorf("attach args = %q", args)
	}
	args = r.sshArgs(false)
	if args[0] != "-T" || !strings.Contains(strings.Join(args, " "), "BatchMode=yes") || args[len(args)-2] != "--" {
		t.Errorf("request args = %q", args)
	}
}

func TestRemoteBacksOffAfterFailure(t *testing.T) {
	log := fakeSSH(t, "serve")
	r := NewRemote("box", "down", self(t))
	defer r.Close()
	_, err1 := r.List()
	_, err2 := r.List()
	if !errors.Is(err1, ErrOffline) || err2 != err1 {
		t.Errorf("errors = %v, %v", err1, err2)
	}
	calls, _ := os.ReadFile(log + ".ssh")
	if n := strings.Count(string(calls), "call"); n != 1 {
		t.Errorf("ssh started %d times, want 1", n)
	}
	r.Close()
	r.List()
	calls, _ = os.ReadFile(log + ".ssh")
	if n := strings.Count(string(calls), "call"); n != 2 {
		t.Errorf("after Close, ssh started %d times in total, want 2", n)
	}
}

func TestRemoteStart(t *testing.T) {
	fakeSSH(t, "serve")
	r := NewRemote("box", "", self(t))
	defer r.Close()
	s, err := r.Start("~/src/api", "agent", Size{})
	if err != nil || s.ID != "77.agent" {
		t.Fatalf("Start() = %+v, %v", s, err)
	}
	if _, err := r.Start("/missing", "agent", Size{}); err == nil || !strings.Contains(err.Error(), "no such file") {
		t.Errorf("missing directory: %v", err)
	}
}

func TestRemoteToggleMouse(t *testing.T) {
	fakeSSH(t, "serve")
	r := NewRemote("box", "", self(t))
	defer r.Close()
	for window, want := range map[int]bool{0: false, 1: true} {
		if on, err := r.ToggleMouse("42.agent", window); err != nil || on != want {
			t.Errorf("ToggleMouse(window %d) = %v, %v, want %v", window, on, err, want)
		}
	}
}

func TestRemoteMarkUsed(t *testing.T) {
	log := fakeSSH(t, "serve")
	r := NewRemote("box", "", self(t))
	defer r.Close()
	if err := r.MarkUsed("42.agent"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(log)
	if err != nil || string(data) != "used|42.agent\n" {
		t.Errorf("log = %q, %v, want %q", data, err, "used|42.agent\n")
	}
}

func TestRemoteReportsItsUser(t *testing.T) {
	fakeSSH(t, "serve")
	r := NewRemote("box", "", self(t))
	defer r.Close()
	if u := r.User(); u != "" {
		t.Errorf("User() before connecting = %q", u)
	}
	if _, err := r.List(); err != nil {
		t.Fatal(err)
	}
	if u := r.User(); u == "" || u != CurrentUser() {
		t.Errorf("User() = %q, want %q", u, CurrentUser())
	}
}

func TestRemoteStartShellAndCompleteDir(t *testing.T) {
	fakeSSH(t, "serve")
	r := NewRemote("box", "", self(t))
	defer r.Close()
	if s, err := r.StartShell("~/src/api", Size{Cols: 200, Rows: 50}); err != nil || s.ID != "78.shell-200x50" {
		t.Fatalf("StartShell() = %+v, %v", s, err)
	}
	if got, err := r.CompleteDir("~/src/"); err != nil || strings.Join(got, " ") != "~/src/a/ ~/src/b/" {
		t.Errorf("CompleteDir() = %q, %v", got, err)
	}
}

func TestRemotePutFile(t *testing.T) {
	fakeSSH(t, "serve")
	r := NewRemote("box", "", self(t))
	defer r.Close()
	path, err := r.PutFile("42.agent", 1, "shot.png", []byte("hello"))
	if err != nil {
		t.Fatal(err)
	}
	if path != "/fake/42.agent/shot.png" {
		t.Fatalf("PutFile() = %q", path)
	}
}

func TestRemoteSendText(t *testing.T) {
	fakeSSH(t, "serve")
	r := NewRemote("box", "", self(t))
	defer r.Close()
	if err := r.SendText("42.agent", 1, 2, "No", "fp", "explain first"); err != nil {
		t.Fatal(err)
	}
	if err := r.SendText("42.agent", 1, 2, "No", "fp", "late"); !errors.Is(err, answer.ErrTextNotSent) {
		t.Errorf("SendText() = %v, want ErrTextNotSent", err)
	}
}

func TestRemoteHistory(t *testing.T) {
	fakeSSH(t, "serve")
	r := NewRemote("box", "", self(t))
	defer r.Close()
	events, err := r.History("42.agent")
	if err != nil || len(events) != 1 || events[0].Event != "Stop" || !events[0].Time.Equal(updated) {
		t.Fatalf("History() = %+v, %v", events, err)
	}
}

func TestRemoteWithoutTheOperation(t *testing.T) {
	fakeSSH(t, "oldops")
	r := NewRemote("box", "", self(t))
	defer r.Close()
	if _, err := r.Start("~/src/api", "agent", Size{}); err == nil ||
		err.Error() != "box: the switchboard there is too old for this; update it" {
		t.Errorf("Start() on an old server: %v", err)
	}
	if _, err := r.History("42.agent"); err == nil || !strings.Contains(err.Error(), "too old") {
		t.Errorf("History() on an old server: %v", err)
	}
	// The relay recognises an old host by this error.
	if _, err := r.TalkOutbox(); !errors.Is(err, talk.ErrTooOld) {
		t.Errorf("TalkOutbox() on an old server: %v, want talk.ErrTooOld", err)
	}
}

// TestRemoteNoAnswerIsNotOffline: a request that times out may still be carried out on the host,
// so the error must not claim that the host is offline.
func TestRemoteNoAnswerIsNotOffline(t *testing.T) {
	fakeSSH(t, "silent")
	orig := callTimeout
	callTimeout = 200 * time.Millisecond
	t.Cleanup(func() { callTimeout = orig })
	r := NewRemote("box", "", self(t))
	defer r.Close()
	err := r.Stuff("1.a", 0, "hello", true)
	if !errors.Is(err, ErrNoAnswer) || errors.Is(err, ErrOffline) || !strings.Contains(err.Error(), "may still have been carried out") {
		t.Errorf("Stuff = %v", err)
	}
}

func TestRemoteSnapshot(t *testing.T) {
	fakeSSH(t, "serve")
	r := NewRemote("box", "", self(t))
	defer r.Close()
	lines, err := r.Snapshot("1.api", 0)
	if err != nil || len(lines) != 1 || lines[0] != "\x1b[38;5;1mcolored 1.api\x1b[0m" {
		t.Errorf("Snapshot = %q, %v", lines, err)
	}
}

func TestRemoteTalkOperations(t *testing.T) {
	fakeSSH(t, "serve")
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	screens := t.TempDir()
	os.Chmod(screens, 0o700)
	t.Setenv("SCREENDIR", screens)
	t.Setenv("TMUX_TMPDIR", screens)
	t.Setenv("TMUX", "")
	r := NewRemote("box", "", self(t))
	defer r.Close()
	d := talk.Directory{Self: "box", Relay: "laptop", Updated: time.Now(),
		Agents: []talk.RemoteAgent{{Host: "laptop", Session: "1.api", Name: "api", Access: map[string]string{"7.web": "talk"}}}}
	if err := r.TalkDirectory(d); err != nil {
		t.Fatal(err)
	}
	if out, err := r.TalkOutbox(); err != nil || len(out) != 0 {
		t.Errorf("TalkOutbox = %v, %v", out, err)
	}
	if err := r.TalkAck([]string{"nothing"}); err != nil {
		t.Errorf("TalkAck: %v", err)
	}
	_, err := r.TalkDeliver(talk.Outgoing{Message: talk.Message{ID: "m1", Text: "hi", To: talk.Party{Session: "7.web"}}})
	if err == nil || !strings.Contains(err.Error(), "has ended") {
		t.Errorf("TalkDeliver to a session that does not run: %v", err)
	}
}

// TestRemoteRestore: the client restores one session per request, those without an agent first.
func TestRemoteRestore(t *testing.T) {
	log := fakeSSH(t, "serve")
	r := NewRemote("box", "", self(t))
	defer r.Close()
	p, err := r.Restorable()
	if err != nil || len(p) != 2 || p[0].Name != "api-claude" || !p[0].Agent {
		t.Fatalf("Restorable() = %+v, %v", p, err)
	}
	res, err := r.Restore(nil, Size{Cols: 120, Rows: 40})
	if err != nil {
		t.Fatal(err)
	}
	if len(res) != 2 || res[0].Session != "9.proxy-sh" || res[1].Session != "9.api-claude" || res[0].Warning != "120x40" {
		t.Errorf("Restore() = %+v", res)
	}
	if res, _ := r.Restore([]string{"nope"}, Size{}); len(res) != 1 || res[0].Error == "" {
		t.Errorf("Restore(nope) = %+v", res)
	}
	if err := r.Forget([]string{"a", "b"}); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(log); !strings.Contains(string(data), "forget|0|a,b|false") {
		t.Errorf("log = %q", data)
	}
}

func TestRemoteRestoreOnAnOldServer(t *testing.T) {
	fakeSSH(t, "oldops")
	r := NewRemote("box", "", self(t))
	defer r.Close()
	if _, err := r.Restorable(); err == nil || !strings.Contains(err.Error(), "too old") {
		t.Errorf("Restorable() on an old server: %v", err)
	}
}

func TestRemoteSaysWhenAnAnswerIsTooLong(t *testing.T) {
	fakeSSH(t, "huge")
	orig := maxLine
	t.Cleanup(func() { maxLine = orig })
	maxLine = 1 << 20
	r := NewRemote("box", "", self(t))
	defer r.Close()
	if _, err := r.Hardcopy("1.api", 0, true); err == nil || !strings.Contains(err.Error(), "longer than 1 MB") {
		t.Errorf("Hardcopy() = %v, want the reason", err)
	}
}

func TestRemoteOutboxPages(t *testing.T) {
	fakeSSH(t, "serve")
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	screens := t.TempDir()
	os.Chmod(screens, 0o700)
	t.Setenv("SCREENDIR", screens)
	t.Setenv("TMUX_TMPDIR", screens)
	t.Setenv("TMUX", "")
	orig := talk.ListSessions
	t.Cleanup(func() { talk.ListSessions = orig })
	talk.ListSessions = func() ([]screen.Session, error) {
		return []screen.Session{{ID: "7.web", Name: "web"}}, nil
	}
	dir, _ := state.DefaultDir()
	store, err := talk.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	store.SetDirectory(talk.Directory{Self: "box", Relay: "laptop", Updated: time.Now(),
		Agents: []talk.RemoteAgent{{Host: "laptop", Session: "1.api", Name: "api", Access: map[string]string{"7.web": "talk"}}}})
	big := filepath.Join(t.TempDir(), "big.bin")
	os.WriteFile(big, make([]byte, 300<<10), 0o600)
	for i := range 3 {
		if _, err := store.Send(&talk.Teams{}, "7.web", "laptop:api", fmt.Sprint("m", i), talk.SendOptions{Files: []string{big}}); err != nil {
			t.Fatal(err)
		}
	}
	r := NewRemote("box", "", self(t))
	defer r.Close()
	page, more, err := r.TalkOutboxPage("", 500<<10)
	if err != nil || !more || len(page) != 1 || len(page[0].Files) != 1 || len(page[0].Files[0].Data) != 300<<10 {
		t.Fatalf("first page: %d, more %v, %v", len(page), more, err)
	}
	var all []string
	for after := ""; ; {
		page, more, err := r.TalkOutboxPage(after, 500<<10)
		if err != nil {
			t.Fatal(err)
		}
		for _, o := range page {
			all = append(all, o.Message.Text)
			after = o.Message.ID
		}
		if !more {
			break
		}
	}
	if strings.Join(all, ",") != "m0,m1,m2" {
		t.Errorf("paged through %q", all)
	}
	// Without a budget the whole outbox comes at once, as from an older relay.
	if out, err := r.TalkOutbox(); err != nil || len(out) != 3 {
		t.Errorf("TalkOutbox() = %d, %v", len(out), err)
	}
}

func TestRemoteTalkErrorsKeepTheirMeaning(t *testing.T) {
	fakeSSH(t, "serve")
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	r := NewRemote("box", "", self(t))
	defer r.Close()
	o := talk.Outgoing{Message: talk.Message{ID: "m1", Text: "hi", Hop: talk.MaxHops + 1, To: talk.Party{Session: "7.web"}}}
	if _, err := r.TalkDeliver(o); !errors.Is(err, talk.ErrRefused) {
		t.Errorf("TalkDeliver with too many hops: %v, want talk.ErrRefused", err)
	}
	d := talk.Directory{Self: "box", Relay: "laptop", Updated: time.Now()}
	if err := r.TalkDirectory(d); err != nil {
		t.Fatal(err)
	}
	d.Relay = "desktop"
	if err := r.TalkDirectory(d); !errors.Is(err, talk.ErrRelayConflict) {
		t.Errorf("TalkDirectory of a second relay: %v, want talk.ErrRelayConflict", err)
	}
}
