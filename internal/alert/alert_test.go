package alert

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jagottsicher/switchboard/internal/config"
	"github.com/jagottsicher/switchboard/internal/state"
)

func TestKind(t *testing.T) {
	waiting := state.Record{Status: state.StatusWaiting}
	idle := state.Record{Status: state.StatusIdle}
	for _, c := range []struct {
		prev  state.Status
		rec   state.Record
		event string
		want  string
	}{
		{state.StatusWorking, waiting, "PermissionRequest", config.AlertWaiting},
		{state.StatusUnknown, waiting, "notify", config.AlertWaiting},
		{state.StatusWaiting, waiting, "Notification", ""},
		{state.StatusWorking, idle, "Stop", config.AlertDone},
		{state.StatusWorking, idle, "AfterAgent", config.AlertDone},
		{state.StatusWorking, idle, "Interrupt", ""},
		{state.StatusWaiting, idle, "StopFailure", config.AlertDone},
		{state.StatusWorking, idle, "notify", config.AlertDone},
		{state.StatusIdle, idle, "Stop", ""},
		{state.StatusWorking, idle, "Notification", ""},
		{state.StatusUnknown, idle, "SessionStart", ""},
		{state.StatusWaiting, state.Record{Status: state.StatusWorking}, "PostToolUse", ""},
	} {
		if got := Kind(c.prev, c.rec, c.event); got != c.want {
			t.Errorf("Kind(%s -> %s, %s) = %q, want %q", c.prev, c.rec.Status, c.event, got, c.want)
		}
	}
}

func TestAlertText(t *testing.T) {
	a := Alert{Kind: config.AlertWaiting, Session: "123.api", Host: "build01", Message: "Do you want to proceed?"}
	if a.Title() != "api on build01 is waiting" || a.Body() != "Do you want to proceed?" {
		t.Errorf("waiting: %q, %q", a.Title(), a.Body())
	}
	a = Alert{Kind: config.AlertDone, Session: "123.api", Dir: "/src/api"}
	if a.Title() != "api is done" || a.Body() != "/src/api" {
		t.Errorf("done: %q, %q", a.Title(), a.Body())
	}
}

func swapSpawn(t *testing.T) *[][]string {
	t.Helper()
	var calls [][]string
	orig := spawn
	t.Cleanup(func() { spawn = orig })
	spawn = func(args []string) error { calls = append(calls, args); return nil }
	return &calls
}

func TestSchedule(t *testing.T) {
	calls := swapSpawn(t)
	since := time.Date(2026, 11, 28, 12, 0, 0, 123, time.UTC)
	rec := state.Record{Session: "1.a", Window: "2", Status: state.StatusWaiting, StatusSince: since}

	if err := Schedule(config.Notify{}, config.AlertWaiting, rec); err != nil || len(*calls) != 0 {
		t.Fatalf("without channels: %v, %v", err, *calls)
	}
	if err := Schedule(config.Notify{Desktop: true, On: []string{"done"}}, config.AlertWaiting, rec); err != nil || len(*calls) != 0 {
		t.Fatalf("kind not wanted: %v, %v", err, *calls)
	}
	if err := Schedule(config.Notify{Desktop: true}, config.AlertWaiting, rec); err != nil {
		t.Fatal(err)
	}
	want := "notifications deliver --session 1.a --window 2 --kind waiting --since 2026-11-28T12:00:00.000000123Z"
	if len(*calls) != 1 || strings.Join((*calls)[0], " ") != want {
		t.Errorf("spawned %v", *calls)
	}
}

// deliverSetup stores a waiting agent and replaces the clock, the screen and the channels.
func deliverSetup(t *testing.T, screenLines []string) (*state.Store, state.Record, *[]string) {
	t.Helper()
	s, err := state.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	rec, err := s.Update("1.api", func(r *state.Record) {
		r.Status, r.Message, r.Cwd, r.Window = state.StatusWaiting, "Permission requested: Bash", "/src/api", "0"
	})
	if err != nil {
		t.Fatal(err)
	}
	var sent []string
	oSleep, oRead, oRun, oHost, oOS := sleep, readScreen, runCmd, hostname, goos
	t.Cleanup(func() { sleep, readScreen, runCmd, hostname, goos = oSleep, oRead, oRun, oHost, oOS })
	sleep = func(time.Duration) {}
	readScreen = func(string, int) ([]string, error) {
		if screenLines == nil {
			return nil, errors.New("no screen")
		}
		return screenLines, nil
	}
	hostname = func() (string, error) { return "box", nil }
	goos = "linux"
	runCmd = func(_ time.Duration, _ []string, name string, args ...string) error {
		sent = append(sent, name+" "+strings.Join(args, " "))
		return nil
	}
	return s, rec, &sent
}

func TestDeliverSendsWhenStillWaiting(t *testing.T) {
	s, rec, sent := deliverSetup(t, nil)
	cfg := config.Notify{Desktop: true}
	if err := Deliver(s, cfg, "1.api", "0", config.AlertWaiting, rec.StatusSince); err != nil {
		t.Fatal(err)
	}
	want := "notify-send --app-name=switchboard -- api on box is waiting Permission requested: Bash"
	if len(*sent) != 1 || (*sent)[0] != want {
		t.Errorf("sent %q", *sent)
	}
}

func TestDeliverUsesTheQuestionOnScreen(t *testing.T) {
	screenLines := []string{
		" Do you want to proceed?",
		" ❯ 1. Yes",
		"   2. No",
		"",
		" Esc to cancel · Tab to amend",
	}
	s, rec, sent := deliverSetup(t, screenLines)
	if err := Deliver(s, config.Notify{Desktop: true}, "1.api", "0", config.AlertWaiting, rec.StatusSince); err != nil {
		t.Fatal(err)
	}
	if len(*sent) != 1 || !strings.HasSuffix((*sent)[0], "is waiting Do you want to proceed?") {
		t.Errorf("sent %q", *sent)
	}
}

func TestDeliverSkipsWhenTheStateMovedOn(t *testing.T) {
	s, rec, sent := deliverSetup(t, nil)
	cfg := config.Notify{Desktop: true}

	// Another episode started since.
	if err := Deliver(s, cfg, "1.api", "0", config.AlertWaiting, rec.StatusSince.Add(-time.Second)); err != nil {
		t.Fatal(err)
	}
	// Done is not what the record says.
	if err := Deliver(s, cfg, "1.api", "0", config.AlertDone, rec.StatusSince); err != nil {
		t.Fatal(err)
	}
	if len(*sent) != 0 {
		t.Errorf("sent %q", *sent)
	}

	// The screen shows the agent working again, as after Esc in the dialog.
	readScreen = func(string, int) ([]string, error) {
		return []string{"⏺ Reading files", "", "❯ ", "  esc to interrupt"}, nil
	}
	if err := Deliver(s, cfg, "1.api", "0", config.AlertWaiting, rec.StatusSince); err != nil {
		t.Fatal(err)
	}
	if len(*sent) != 0 {
		t.Errorf("sent although the screen shows work: %q", *sent)
	}
}

func TestSendToNtfy(t *testing.T) {
	var got *http.Request
	var body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got, body = r, string(b)
	}))
	defer srv.Close()
	cfg := config.Notify{Ntfy: srv.URL + "/topic", NtfyToken: "tk_secret"}
	a := Alert{Kind: config.AlertWaiting, Session: "1.api", Message: "Do you want to proceed?"}
	if errs := Errors(Send(cfg, a)); len(errs) != 0 {
		t.Fatal(errs)
	}
	if got.Method != http.MethodPost || got.URL.Path != "/topic" || body != "Do you want to proceed?" ||
		got.Header.Get("Title") != "api is waiting" || got.Header.Get("Priority") != "high" ||
		got.Header.Get("Authorization") != "Bearer tk_secret" || got.Header.Get("Tags") != "hourglass_flowing_sand" {
		t.Errorf("request %s %s %q, headers %v", got.Method, got.URL, body, got.Header)
	}

	// Non-ASCII titles are encoded.
	a = Alert{Kind: config.AlertDone, Session: "1.straße"}
	Send(cfg, a)
	if title := got.Header.Get("Title"); !strings.HasPrefix(title, "=?utf-8?b?") || got.Header.Get("Priority") != "" {
		t.Errorf("title %q, priority %q", title, got.Header.Get("Priority"))
	}

	fail := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "forbidden", http.StatusForbidden)
	}))
	defer fail.Close()
	errs := Errors(Send(config.Notify{Ntfy: fail.URL}, a))
	if len(errs) != 1 || !strings.Contains(errs[0].Error(), "ntfy: ntfy answered 403") {
		t.Errorf("errors = %v", errs)
	}
}

func TestSendRunsTheCommand(t *testing.T) {
	out := filepath.Join(t.TempDir(), "out")
	cfg := config.Notify{Command: `printf '%s|%s|%s|%s' "$SWITCHBOARD_KIND" "$SWITCHBOARD_TITLE" "$SWITCHBOARD_MESSAGE" "$SWITCHBOARD_SESSION" > ` + out}
	a := Alert{Kind: config.AlertDone, Session: "1.api", Host: "box", Message: "Finished"}
	if errs := Errors(Send(cfg, a)); len(errs) != 0 {
		t.Fatal(errs)
	}
	data, err := os.ReadFile(out)
	if err != nil || string(data) != "done|api on box is done|Finished|1.api" {
		t.Errorf("command wrote %q, %v", data, err)
	}
	errs := Errors(Send(config.Notify{Command: "echo broken >&2; exit 3"}, a))
	if len(errs) != 1 || !strings.Contains(errs[0].Error(), "broken") {
		t.Errorf("errors = %v", errs)
	}
}

func TestDesktopOnMacOS(t *testing.T) {
	_, _, sent := deliverSetup(t, nil)
	goos = "darwin"
	Send(config.Notify{Desktop: true}, Alert{Kind: config.AlertDone, Session: "1.api", Message: `say "hi"`})
	if len(*sent) != 1 || !strings.HasPrefix((*sent)[0], "osascript -e on run argv") ||
		!strings.HasSuffix((*sent)[0], `api is done say "hi"`) {
		t.Errorf("sent %q", *sent)
	}
}

// TestCommandTimeoutEndsEverything checks that the timeout of a channel also ends the processes a
// command started, so that a deliver process does not hang around.
func TestCommandTimeoutEndsEverything(t *testing.T) {
	start := time.Now()
	err := runCmd(300*time.Millisecond, nil, "sh", "-c", "sleep 30 & sleep 30")
	if err == nil {
		t.Error("the command did not time out")
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Errorf("runCmd returned after %v", d)
	}
}
