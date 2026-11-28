package hook

import (
	"os"
	"strings"
	"testing"

	"github.com/jagottsicher/switchboard/internal/state"
)

// scheduled records the alerts that the tests would have started.
var scheduled []string

// TestMain keeps the tests from reading the user's configuration and starting alerts.
func TestMain(m *testing.M) {
	scheduleAlert = func(kind string, rec state.Record) error {
		scheduled = append(scheduled, kind+" "+rec.Session+" "+string(rec.Status))
		return nil
	}
	os.Exit(m.Run())
}

func TestHookEventsScheduleAlerts(t *testing.T) {
	scheduled = nil
	s := openStore(t)
	vars := env(map[string]string{"STY": "42.agent", "WINDOW": "0"})
	for _, ev := range []string{
		`{"hook_event_name":"UserPromptSubmit"}`,
		`{"hook_event_name":"PermissionRequest","tool_name":"Bash"}`,
		`{"hook_event_name":"Notification","notification_type":"permission_prompt","message":"needs permission"}`,
		`{"hook_event_name":"PostToolUse"}`,
		`{"hook_event_name":"Stop"}`,
		`{"hook_event_name":"Notification","notification_type":"idle_prompt","message":"waiting for input"}`,
	} {
		if err := Handle(s, strings.NewReader(ev), vars); err != nil {
			t.Fatal(err)
		}
	}
	want := "waiting 42.agent waiting|done 42.agent idle"
	if got := strings.Join(scheduled, "|"); got != want {
		t.Errorf("scheduled %q, want %q", got, want)
	}

	scheduled = nil
	if _, err := Notify(s, "42.agent", "0", state.StatusWaiting, "Need a decision"); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(scheduled, "|"); got != "waiting 42.agent waiting" {
		t.Errorf("notify scheduled %q", got)
	}
}
