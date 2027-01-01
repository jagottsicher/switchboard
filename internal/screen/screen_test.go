package screen

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func fixture(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestParseList(t *testing.T) {
	tests := []struct {
		file string
		want []Session
	}{
		{"ls-4.09-detached.txt", []Session{
			{ID: "36545.sb-fix-dead", PID: 36545, Name: "sb-fix-dead", State: StateDetached},
			{ID: "36542.sb-fix two", PID: 36542, Name: "sb-fix two", State: StateDetached},
			{ID: "36539.sb-fix-one", PID: 36539, Name: "sb-fix-one", State: StateDetached},
		}},
		{"ls-4.09-dead.txt", []Session{
			{ID: "36542.sb-fix two", PID: 36542, Name: "sb-fix two", State: StateDetached},
			{ID: "36539.sb-fix-one", PID: 36539, Name: "sb-fix-one", State: StateDetached},
			{ID: "36545.sb-fix-dead", PID: 36545, Name: "sb-fix-dead", State: StateDead},
		}},
		{"ls-4.09-attached.txt", []Session{
			{ID: "36593.sb-fix-att", PID: 36593, Name: "sb-fix-att", State: StateAttached},
		}},
		{"ls-4.09-none.txt", nil},
		// macOS lists any entry of the socket directory that is not a socket, here a directory
		// named "state", as "(Remote or dead)" without a PID. From a CI log of 2026-12-04.
		{"ls-macos-foreign-entry.txt", nil},
		{"ls-macos-foreign-entry-mixed.txt", []Session{
			{ID: "4242.agent", PID: 4242, Name: "agent", State: StateDetached},
		}},
		{"ls-5.0.2-de.txt", []Session{
			{ID: "3343442.bt-test-2", PID: 3343442, Name: "bt-test-2", State: StateDetached},
			{ID: "3343440.bt-test-1", PID: 3343440, Name: "bt-test-1", State: StateDetached},
			{ID: "10065.breakthrough", PID: 10065, Name: "breakthrough", State: StateAttached},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.file, func(t *testing.T) {
			got, ok := parseList(fixture(t, tt.file))
			if !ok {
				t.Fatal("parseList reports unrecognized output")
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("parseList() =\n%+v\nwant\n%+v", got, tt.want)
			}
		})
	}
}

func TestParseLineVariants(t *testing.T) {
	tests := []struct {
		line string
		want Session
	}{
		{"\t12345.mysession\t(Detached)", Session{ID: "12345.mysession", PID: 12345, Name: "mysession", State: StateDetached}},
		{"\t12.a.b\t(Multi, attached)", Session{ID: "12.a.b", PID: 12, Name: "a.b", State: StateAttached, Multi: true}},
		{"\t12.x\t(Multi, detached)", Session{ID: "12.x", PID: 12, Name: "x", State: StateDetached, Multi: true}},
		{"\t12.x\t(Remote or dead)", Session{ID: "12.x", PID: 12, Name: "x", State: StateDead}},
		{"\t12.x\t(Something new)", Session{ID: "12.x", PID: 12, Name: "x", State: StateUnknown}},
	}
	for _, tt := range tests {
		got, ok := parseLine(tt.line)
		if !ok || got != tt.want {
			t.Errorf("parseLine(%q) = %+v, %v; want %+v", tt.line, got, ok, tt.want)
		}
	}
	for _, line := range []string{"", "There are screens on:", "\tnopid\t(Detached)", "\t12.x", "\tabc.x\t(Detached)"} {
		if _, ok := parseLine(line); ok {
			t.Errorf("parseLine(%q) wrongly recognizes a session", line)
		}
	}
}

func TestParseListRejectsUnknownOutput(t *testing.T) {
	for _, text := range []string{"", "Directory '/run/screen' must have mode 777.\n", "There are screens on:\r\n1 Socket in /x.\r\n"} {
		if _, ok := parseList(text); ok {
			t.Errorf("parseList(%q) should be unrecognized", text)
		}
	}
}

func stubScreen(t *testing.T, fn func(dir string, args ...string) ([]byte, []byte, error)) {
	t.Helper()
	orig := execScreen
	t.Cleanup(func() { execScreen = orig })
	execScreen = fn
	// Stuff keeps its send locks in the state directory, which must not be the user's.
	t.Setenv("XDG_STATE_HOME", t.TempDir())
}

func TestListIgnoresExitCode(t *testing.T) {
	text := fixture(t, "ls-4.09-none.txt")
	stubScreen(t, func(string, ...string) ([]byte, []byte, error) {
		return []byte(text), nil, &exec.ExitError{}
	})
	got, err := List()
	if err != nil || got != nil {
		t.Errorf("List() = %v, %v; want nil, nil", got, err)
	}
}

func TestListReportsBrokenSocketDir(t *testing.T) {
	stubScreen(t, func(string, ...string) ([]byte, []byte, error) {
		return []byte("Directory '/run/screen' must have mode 777.\n"), nil, &exec.ExitError{}
	})
	_, err := List()
	if err == nil || !strings.Contains(err.Error(), "mode 777") {
		t.Errorf("List() error = %v, want screen's message", err)
	}
}

func TestListNotInstalled(t *testing.T) {
	stubScreen(t, func(string, ...string) ([]byte, []byte, error) { return nil, nil, ErrNotInstalled })
	if _, err := List(); !errors.Is(err, ErrNotInstalled) {
		t.Errorf("List() error = %v, want ErrNotInstalled", err)
	}
}

func TestResolve(t *testing.T) {
	sessions := []Session{
		{ID: "100.alpha", PID: 100, Name: "alpha"},
		{ID: "200.beta", PID: 200, Name: "beta"},
		{ID: "300.beta", PID: 300, Name: "beta"},
		{ID: "400.200", PID: 400, Name: "200"},
	}
	tests := []struct {
		query, wantID, wantErr string
	}{
		{"100.alpha", "100.alpha", ""},
		{"alpha", "100.alpha", ""},
		{"100", "100.alpha", ""},
		{"300.beta", "300.beta", ""},
		{"200", "200.beta", ""}, // The PID takes precedence over a name made of digits.
		{"beta", "", "ambiguous"},
		{"gamma", "", "no session"},
	}
	for _, tt := range tests {
		got, err := Resolve(sessions, tt.query)
		if tt.wantErr != "" {
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("Resolve(%q) error = %v, want %q", tt.query, err, tt.wantErr)
			}
			continue
		}
		if err != nil || got.ID != tt.wantID {
			t.Errorf("Resolve(%q) = %v, %v; want %s", tt.query, got.ID, err, tt.wantID)
		}
	}
}

// While `screen -Q` runs, screen lists the socket for its answer like a session. Commands sent to
// it as if it were a session jam the session it belongs to, so it is no session.
func TestParseListLeavesOutQuerySockets(t *testing.T) {
	got, ok := parseList(fixture(t, "ls-4.09-query.txt"))
	want := []Session{
		{ID: "774299.t", PID: 774299, Name: "t", State: StateDetached},
		{ID: "774301.my-queryA", PID: 774301, Name: "my-queryA", State: StateDetached},
	}
	if !ok || !reflect.DeepEqual(got, want) {
		t.Errorf("parseList() = %+v, %v; want %+v", got, ok, want)
	}
}

// Screen loses a query now and then; the second one gets the answer. A command that changes something
// is never sent twice.
func TestLostQueryIsAskedAgain(t *testing.T) {
	bin := t.TempDir()
	script := "#!/bin/sh\necho x >>" + bin + "/calls\n[ $(wc -l <" + bin + "/calls) -gt 1 ] || exec sleep 30\necho '(1,1)/(80,24)+1024 +flow UTF-8 0(sh)'\n"
	if err := os.WriteFile(filepath.Join(bin, "screen"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	old := screenTimeout
	screenTimeout = 3 * time.Second
	t.Cleanup(func() { screenTimeout = old })

	if c, r, err := WindowSize("1.a", 0); err != nil || c != 80 || r != 24 {
		t.Errorf("WindowSize() = %d, %d, %v", c, r, err)
	}
	os.Remove(filepath.Join(bin, "calls"))
	if _, _, err := execScreen("", "-S", "1.a", "-X", "stuff", "x"); !errors.Is(err, ErrNoAnswer) {
		t.Errorf("a command without an answer: %v", err)
	}
	if calls, _ := os.ReadFile(filepath.Join(bin, "calls")); string(calls) != "x\n" {
		t.Errorf("the command was sent %d times", len(calls)/2)
	}
}

// A stuck screen server makes its clients wait forever; switchboard gives up on them.
func TestScreenThatDoesNotAnswer(t *testing.T) {
	bin := t.TempDir()
	sleep, err := exec.LookPath("sleep")
	if err != nil {
		t.Skip("no sleep")
	}
	if err := os.WriteFile(filepath.Join(bin, "screen"), []byte("#!/bin/sh\nexec "+sleep+" 30\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	old := screenTimeout
	screenTimeout = 200 * time.Millisecond
	t.Cleanup(func() { screenTimeout = old })

	start := time.Now()
	if _, err := List(); !errors.Is(err, ErrNoAnswer) {
		t.Errorf("List() error = %v", err)
	}
	if err := Stuff("1.a", 0, "x", false); !errors.Is(err, ErrNoAnswer) {
		t.Errorf("Stuff() error = %v", err)
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Errorf("took %s", d)
	}
}

// screen creates the hardcopy file before it writes it, and may write a large one in parts. An
// empty or half-written file must not be taken for the screen. The sizes the polls see are
// played back, so that the test does not depend on timing.
func TestWaitForFileWaitsForTheWholeHardcopy(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hardcopy")
	os.WriteFile(path, []byte("first half\nsecond half\n"), 0o600)
	orig, origPoll := fileSize, hardcopyPoll
	t.Cleanup(func() { fileSize, hardcopyPoll = orig, origPoll })
	hardcopyPoll = time.Millisecond
	for name, tt := range map[string]struct {
		sizes  []int64
		stable int
		polls  int
	}{
		// Empty for a while: an empty file is never the screen.
		"empty first": {[]int64{0, 0, 0, 0, 0, 0, 24}, 2, 8},
		// A pause in the middle of writing that lasts two polls.
		"in parts": {[]int64{0, 11, 11, 11, 24}, 5, 9},
	} {
		polls := 0
		fileSize = func(string) (int64, error) {
			polls++
			if polls <= len(tt.sizes) {
				return tt.sizes[polls-1], nil
			}
			return tt.sizes[len(tt.sizes)-1], nil
		}
		data, err := waitForFile(path, tt.stable)
		if err != nil || string(data) != "first half\nsecond half\n" || polls != tt.polls {
			t.Errorf("%s: waitForFile() = %q, %v after %d polls, want the whole file after %d", name, data, err, polls, tt.polls)
		}
	}
}
