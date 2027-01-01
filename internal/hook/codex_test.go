package hook

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jagottsicher/switchboard/internal/state"
)

// codexLog has the shape of the end of a Codex session log, cut to the fields switchboard uses.
// The last limits belong to a single model and are not those of the account.
const codexLog = `{"timestamp":"2026-12-02T10:00:00.000Z","type":"event_msg","payload":{"type":"token_count","info":null,"rate_limits":{"primary":{"used_percent":5.0,"window_minutes":300,"resets_at":1899000000},"secondary":{"used_percent":20.0,"window_minutes":10080,"resets_at":1899500000}}}}
{"timestamp":"2026-12-02T11:00:00.000Z","type":"event_msg","payload":{"type":"token_count","info":{},"rate_limits":{"primary":{"used_percent":12.5,"window_minutes":300,"resets_in_seconds":600},"secondary":{"used_percent":40.0,"window_minutes":10080,"resets_at":1899500000}}}}
{"timestamp":"2026-12-02T11:00:00.500Z","type":"event_msg","payload":{"type":"token_count","rate_limits":{"limit_id":"gpt-x","primary":{"used_percent":99.0,"window_minutes":300,"resets_at":1899000000}}}}
{"timestamp":"2026-12-02T11:00:01.000Z","type":"response_item","payload":{"type":"message","role":"assistant"}}
`

func writeCodexLog(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "rollout-2026-12-02T10-00-00-abc.jsonl")
	if err := os.WriteFile(path, []byte(codexLog), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestCodexLimits(t *testing.T) {
	limits, at, err := codexLimits(writeCodexLog(t))
	if err != nil {
		t.Fatal(err)
	}
	wantAt := time.Date(2026, 12, 2, 11, 0, 0, 0, time.UTC)
	want := []state.Limit{
		{Window: "5h", UsedPercent: 12.5, ResetsAt: wantAt.Add(10 * time.Minute)},
		{Window: "7d", UsedPercent: 40, ResetsAt: time.Unix(1899500000, 0)},
	}
	if !at.Equal(wantAt) || !state.SameLimits(limits, want) {
		t.Errorf("codexLimits = %+v at %v", limits, at)
	}
}

func TestWindowName(t *testing.T) {
	for minutes, want := range map[int]string{300: "5h", 10080: "7d", 1440: "1d", 90: "90m", 0: "?"} {
		if got := windowName(minutes); got != want {
			t.Errorf("windowName(%d) = %q, want %q", minutes, got, want)
		}
	}
}

func TestHookStoresCodexLimits(t *testing.T) {
	store := openStore(t)
	path := writeCodexLog(t)
	payload := `{"hook_event_name":"Stop","session_id":"s","transcript_path":` + strconvQuote(path) + `}`
	if err := Handle(store, strings.NewReader(payload), env(map[string]string{"STY": "1.codex", "CODEX_HOME": "/x/.codex"})); err != nil {
		t.Fatal(err)
	}
	rec, _, _ := store.Get("1.codex")
	if rec.Account != "codex:/x/.codex" || len(rec.Limits) != 2 || rec.Limits[0].UsedPercent != 12.5 {
		t.Errorf("record = %+v", rec)
	}
	if acc, ok, _ := store.AccountLimits("codex:/x/.codex"); !ok || len(acc.Limits) != 2 {
		t.Errorf("account limits = %+v, %v", acc, ok)
	}

	// A transcript of another agent is not read as a Codex log.
	if err := Handle(store, strings.NewReader(`{"hook_event_name":"Stop","transcript_path":"/tmp/abc.jsonl"}`), env(map[string]string{"STY": "2.claude"})); err != nil {
		t.Fatal(err)
	}
	if rec, _, _ := store.Get("2.claude"); rec.Account != "" || rec.Limits != nil {
		t.Errorf("record = %+v", rec)
	}
}

func strconvQuote(s string) string { return `"` + strings.ReplaceAll(s, `\`, `\\`) + `"` }

func TestParseLimits(t *testing.T) {
	got, err := ParseLimits([]string{"5h=42", "7d=83.5@1899500000", "1d=1@2026-12-03T00:00:00Z"})
	if err != nil {
		t.Fatal(err)
	}
	want := []state.Limit{
		{Window: "5h", UsedPercent: 42},
		{Window: "7d", UsedPercent: 83.5, ResetsAt: time.Unix(1899500000, 0)},
		{Window: "1d", UsedPercent: 1, ResetsAt: time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC)},
	}
	if !state.SameLimits(got, want) {
		t.Errorf("ParseLimits = %+v", got)
	}
	for _, bad := range []string{"5h", "=4", "5h=x", "5h=-1", "5h=4@soon"} {
		if _, err := ParseLimits([]string{bad}); err == nil {
			t.Errorf("ParseLimits(%q) did not fail", bad)
		}
	}
}

func TestTranscriptAccount(t *testing.T) {
	for path, want := range map[string]string{
		"/home/u/.claude/projects/-home-u-projects-x/abc.jsonl": "claude:/home/u/.claude",
		"/srv/cfg/projects/p/abc.jsonl":                         "claude:/srv/cfg",
		"/home/u/.codex/sessions/2026/12/02/rollout-x.jsonl":    "",
		"/tmp/abc.jsonl": "",
		"":               "",
	} {
		if got := transcriptAccount(path); got != want {
			t.Errorf("transcriptAccount(%q) = %q, want %q", path, got, want)
		}
	}
}

func TestHookSetsTheAccountFromTheTranscript(t *testing.T) {
	store := openStore(t)
	payload := `{"hook_event_name":"Stop","transcript_path":"/home/u/.claude/projects/p/s.jsonl"}`
	if err := Handle(store, strings.NewReader(payload), env(map[string]string{"STY": "1.a"})); err != nil {
		t.Fatal(err)
	}
	if rec, _, _ := store.Get("1.a"); rec.Account != "claude:/home/u/.claude" {
		t.Errorf("account = %q", rec.Account)
	}
	// Codex ran in this session before.
	store.Update("1.b", func(rec *state.Record) { rec.Account = "codex:/home/u/.codex" })
	if err := Handle(store, strings.NewReader(payload), env(map[string]string{"STY": "1.b"})); err != nil {
		t.Fatal(err)
	}
	if rec, _, _ := store.Get("1.b"); rec.Account != "claude:/home/u/.claude" {
		t.Errorf("account after Codex = %q", rec.Account)
	}
}
