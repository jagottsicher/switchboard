package history

import (
	"strings"
	"testing"
	"time"

	"github.com/jagottsicher/switchboard/internal/state"
)

func TestBuildAndLines(t *testing.T) {
	loc := time.FixedZone("test", 0)
	ts := time.Date(2026, 11, 28, 14, 2, 11, 0, loc)
	at := func(s int) time.Time { return ts.Add(time.Duration(s) * time.Second) }
	events := []state.Event{
		{Time: at(-86400), Event: "SessionStart", Status: "idle"},
		{Time: at(0), Event: "UserPromptSubmit", Status: "working"},
		{Time: at(5), Event: "PreToolUse", ToolName: "Read", Status: "working"},
		{Time: at(9), Event: "PreToolUse", ToolName: "Bash", Status: "working"},
		{Time: at(20), Event: "PreToolUse", ToolName: "Bash", Status: "working"},
		{Time: at(92), Event: "PermissionRequest", ToolName: "Bash", Message: "", Status: "waiting"},
		{Time: at(98), Event: "Notification", NotificationType: "permission_prompt", Message: "needs your permission to use Bash", Status: "waiting"},
		{Time: at(104), Event: "PostToolUse", Status: "working"},
		{Time: at(234), Event: "Stop", Status: "idle"},
		{Time: at(294), Event: "Notification", NotificationType: "idle_prompt", Message: "waiting for your input", Status: "idle"},
		{Time: at(300), Event: "PermissionRequest", ToolName: "Edit", Status: "waiting"},
	}
	entries := Build(events)
	if len(entries) != 6 || entries[5].Detail() != "Permission requested: Edit" {
		t.Fatalf("entries = %+v", entries)
	}
	if e := entries[1]; e.Status != state.StatusWorking || e.Duration(at(0)) != 92*time.Second || e.Detail() != "Read, Bash ×2" {
		t.Errorf("working entry = %+v, detail %q", e, e.Detail())
	}
	if e := entries[2]; e.Detail() != "needs your permission to use Bash" {
		t.Errorf("waiting entry detail %q", e.Detail())
	}
	entries = entries[:5]
	entries[4].End = time.Time{}
	if e := entries[4]; e.Message != "" || !e.End.IsZero() {
		t.Errorf("idle entry = %+v", e)
	}

	got := strings.Join(Lines(entries, at(600)), "\n")
	want := strings.Join([]string{
		"Nov 27 14:02  idle        1d0h",
		"14:02:11      working    1m32s  Read, Bash ×2",
		"14:03:43      waiting      12s  needs your permission to use Bash",
		"14:03:55      working    2m10s",
		"14:06:05      idle      6m06s+",
	}, "\n")
	if got != want {
		t.Errorf("lines:\n%s\nwant:\n%s", got, want)
	}
}

func TestFormatDuration(t *testing.T) {
	for d, want := range map[time.Duration]string{
		0:                             "0s",
		59 * time.Second:              "59s",
		3*time.Minute + 5*time.Second: "3m05s",
		2*time.Hour + 5*time.Minute:   "2h05m",
		50 * time.Hour:                "2d2h",
		1500 * time.Millisecond:       "2s",
	} {
		if got := FormatDuration(d); got != want {
			t.Errorf("FormatDuration(%v) = %q, want %q", d, got, want)
		}
	}
}
