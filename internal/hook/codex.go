package hook

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/jagottsicher/switchboard/internal/state"
)

// Codex has no status line command, but it writes the usage limits of the account into its
// session log ("rollout") after every response: a line of the form
//
//	{"timestamp":"…","type":"event_msg","payload":{"type":"token_count","rate_limits":{
//	  "primary":{"used_percent":12.0,"window_minutes":300,"resets_at":1764000000},
//	  "secondary":{"used_percent":40.0,"window_minutes":10080,"resets_at":1764500000}}}}
//
// Older versions give resets_in_seconds instead of resets_at. The hook payload names the log in
// transcript_path, so the hook reads its end and stores the latest limits, without asking the
// agent or its API for anything.

// codexTail is how much of the end of a Codex session log is searched for the latest limits.
const codexTail = 256 << 10

type codexLine struct {
	Timestamp string `json:"timestamp"`
	Type      string `json:"type"`
	Payload   struct {
		Type       string `json:"type"`
		RateLimits *struct {
			// LimitID is "codex" for the limits of the account; newer versions also record
			// limits of single models under their own ID.
			LimitID   string       `json:"limit_id"`
			Primary   *codexWindow `json:"primary"`
			Secondary *codexWindow `json:"secondary"`
		} `json:"rate_limits"`
	} `json:"payload"`
}

type codexWindow struct {
	UsedPercent   *float64 `json:"used_percent"`
	WindowMinutes int      `json:"window_minutes"`
	ResetsAt      float64  `json:"resets_at"`
	// ResetsInSeconds is how older versions gave the reset.
	ResetsInSeconds float64 `json:"resets_in_seconds"`
}

// isCodexLog reports whether path looks like a Codex session log.
func isCodexLog(path string) bool {
	base := filepath.Base(path)
	return strings.HasPrefix(base, "rollout-") && strings.HasSuffix(base, ".jsonl")
}

// codexLimits returns the latest usage limits in the Codex session log at path and when Codex
// recorded them, or nil if the end of the log has none.
func codexLimits(path string) ([]state.Limit, time.Time, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, time.Time{}, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, time.Time{}, err
	}
	off := max(info.Size()-codexTail, 0)
	data, err := io.ReadAll(io.NewSectionReader(f, off, info.Size()-off))
	if err != nil {
		return nil, time.Time{}, err
	}
	lines := bytes.Split(data, []byte("\n"))
	for i := len(lines) - 1; i >= 0; i-- {
		if !bytes.Contains(lines[i], []byte(`"rate_limits"`)) {
			continue
		}
		var l codexLine
		if json.Unmarshal(lines[i], &l) != nil || l.Payload.RateLimits == nil {
			continue
		}
		if id := l.Payload.RateLimits.LimitID; id != "" && id != "codex" {
			continue
		}
		at, _ := time.Parse(time.RFC3339Nano, l.Timestamp)
		var limits []state.Limit
		for _, w := range []*codexWindow{l.Payload.RateLimits.Primary, l.Payload.RateLimits.Secondary} {
			if w == nil || w.UsedPercent == nil {
				continue
			}
			lim := state.Limit{Window: windowName(w.WindowMinutes), UsedPercent: *w.UsedPercent}
			switch {
			case w.ResetsAt > 0:
				lim.ResetsAt = time.Unix(int64(w.ResetsAt), 0)
			case w.ResetsInSeconds > 0 && !at.IsZero():
				lim.ResetsAt = at.Add(time.Duration(w.ResetsInSeconds) * time.Second).Truncate(time.Second)
			}
			limits = append(limits, lim)
		}
		if limits != nil {
			return limits, at, nil
		}
	}
	return nil, time.Time{}, nil
}

// windowName names a limit window of the given length, such as "5h" for 300 minutes or "7d" for
// 10080.
func windowName(minutes int) string {
	switch {
	case minutes <= 0:
		return "?"
	case minutes%(24*60) == 0:
		return fmt.Sprintf("%dd", minutes/(24*60))
	case minutes%60 == 0:
		return fmt.Sprintf("%dh", minutes/60)
	}
	return fmt.Sprintf("%dm", minutes)
}

// CodexAccount names the Codex account of the agent by its home directory, $CODEX_HOME or
// ~/.codex.
func CodexAccount(getenv func(string) string) string {
	return "codex:" + state.ConfigDir(getenv("CODEX_HOME"), ".codex")
}

// transcriptAccount returns the Claude Code account a transcript belongs to: Claude Code keeps
// transcripts in <config dir>/projects/<project>/<session>.jsonl. It is empty for other paths.
func transcriptAccount(path string) string {
	sep := string(filepath.Separator)
	clean := filepath.Clean(path)
	i := strings.LastIndex(clean, sep+"projects"+sep)
	if path == "" || i <= 0 || isCodexLog(path) || !strings.HasSuffix(path, ".jsonl") {
		return ""
	}
	return state.ClaudeAccount(clean[:i])
}

// storeCodexLimits stores the latest limits from the Codex session log at path, if it is one.
func storeCodexLimits(store *state.Store, sty, window, path string, getenv func(string) string) error {
	if path == "" || !isCodexLog(path) {
		return nil
	}
	limits, at, err := codexLimits(path)
	if err != nil || limits == nil {
		return err
	}
	if at.IsZero() {
		at = state.Now()
	}
	return StoreLimits(store, sty, window, CodexAccount(getenv), limits, at)
}
