package hook

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/jagottsicher/switchboard/internal/state"
)

// The agent runs its status line command whenever its status line needs to be redrawn and passes
// the state of the session as JSON on stdin. Among it are the usage limits of the account, which
// switchboard stores for the screen session. Whatever the command prints becomes the status line,
// so switchboard either runs the status line command the user had before and passes its output
// through, or prints the usage limits itself.

// statusInput holds the fields of the status line input that switchboard uses.
type statusInput struct {
	RateLimits *struct {
		FiveHour *limitWindow `json:"five_hour"`
		SevenDay *limitWindow `json:"seven_day"`
	} `json:"rate_limits"`
}

type limitWindow struct {
	UsedPercentage *float64        `json:"used_percentage"`
	ResetsAt       json.RawMessage `json:"resets_at"`
}

// resetTime reads resets_at, which the agent documents as Unix time in seconds. An ISO 8601 text
// is accepted as well.
func (w limitWindow) resetTime() time.Time {
	raw := bytes.TrimSpace(w.ResetsAt)
	if len(raw) == 0 || string(raw) == "null" {
		return time.Time{}
	}
	var text string
	if json.Unmarshal(raw, &text) == nil {
		t, err := time.Parse(time.RFC3339, text)
		if err != nil {
			return time.Time{}
		}
		return t
	}
	secs, err := strconv.ParseFloat(string(raw), 64)
	if err != nil || secs <= 0 {
		return time.Time{}
	}
	return time.Unix(int64(secs), 0)
}

// limits returns the usage limits in the input, or nil if it has none. The agent only reports
// them for subscription accounts, and only after its first response from the API.
func (in statusInput) limits() []state.Limit {
	if in.RateLimits == nil {
		return nil
	}
	var out []state.Limit
	for _, w := range []struct {
		name string
		win  *limitWindow
	}{{"5h", in.RateLimits.FiveHour}, {"7d", in.RateLimits.SevenDay}} {
		if w.win == nil || w.win.UsedPercentage == nil {
			continue
		}
		out = append(out, state.Limit{Window: w.name, UsedPercent: *w.win.UsedPercentage, ResetsAt: w.win.resetTime()})
	}
	return out
}

// HandleStatusLine stores the usage limits from one status line input for the screen session in
// $STY. It returns the limits it found. Inputs without limits leave the stored ones as they are,
// because the limits belong to the account and stay valid while a new agent session starts.
func HandleStatusLine(store *state.Store, data []byte, getenv func(string) string) ([]state.Limit, error) {
	var in statusInput
	if err := json.Unmarshal(data, &in); err != nil {
		return nil, fmt.Errorf("invalid status line input: %w", err)
	}
	limits := in.limits()
	sty := getenv("STY")
	if sty == "" || limits == nil {
		return limits, nil
	}
	return limits, StoreLimits(store, sty, getenv("WINDOW"), ClaudeAccount(getenv), limits, state.Now())
}

// ClaudeAccount names the Claude Code account of the agent by its configuration directory,
// $CLAUDE_CONFIG_DIR or ~/.claude. The status line input does not identify the account itself.
func ClaudeAccount(getenv func(string) string) string {
	return "claude:" + configDir(getenv("CLAUDE_CONFIG_DIR"), ".claude")
}

// configDir returns dir, or ~/name if dir is empty, as a clean path.
func configDir(dir, name string) string {
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "~/" + name
		}
		dir = filepath.Join(home, name)
	}
	return filepath.Clean(dir)
}

// StoreLimits stores limits that an agent reported for the screen session sty and for its
// account, so that the other sessions of the account show them as well. Limits that did not
// change are written again only now and then, to keep the time of the report current. at is
// when the agent learned the limits; a report older than the stored one is ignored.
func StoreLimits(store *state.Store, sty, window, account string, limits []state.Limit, at time.Time) error {
	err := store.Annotate(sty, func(rec *state.Record) bool {
		if at.Before(rec.LimitsAt) {
			return false
		}
		changed := !rec.Agent || rec.Account != account || (window != "" && rec.Window != window) ||
			state.LimitsDue(rec.Limits, rec.LimitsAt, limits, at)
		rec.Agent = true
		rec.Limits, rec.LimitsAt = limits, at
		if account != "" {
			rec.Account = account
		}
		if window != "" {
			rec.Window = window
		}
		return changed
	})
	return errors.Join(err, store.SetAccountLimits(account, limits, at))
}

// RunStatusLine is the entry point of `switchboard statusline`. It stores the usage limits and
// then runs then, the user's previous status line command, with the same input; without one, it
// prints nothing, so the agent's status line stays empty. Storing never makes it fail: errors go to the log in the state
// directory. The result is the exit status for the agent.
func RunStatusLine(stdin io.Reader, stdout, stderr io.Writer, getenv func(string) string, then string) int {
	data, err := io.ReadAll(stdin)
	if err != nil {
		state.LogError("", "statusline: "+err.Error())
	}
	storeLimits(data, getenv)
	if then == "" {
		// The limits are shown by the overview; the agent's own status line stays empty.
		return 0
	}
	cmd := exec.Command("sh", "-c", then)
	cmd.Stdin = bytes.NewReader(data)
	cmd.Stdout, cmd.Stderr = stdout, stderr
	if err := cmd.Run(); err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return exit.ExitCode()
		}
		fmt.Fprintln(stderr, "switchboard statusline:", err)
		return 1
	}
	return 0
}

// storeLimits stores the limits in data and returns them. It never fails.
func storeLimits(data []byte, getenv func(string) string) (limits []state.Limit) {
	defer func() {
		if v := recover(); v != nil {
			state.LogError("", fmt.Sprintf("statusline panic: %v", v))
		}
	}()
	store, err := state.Open("")
	if err != nil {
		state.LogError("", "statusline: "+err.Error())
		return nil
	}
	limits, err = HandleStatusLine(store, data, getenv)
	if err != nil {
		state.LogError(store.Dir(), "statusline: "+err.Error())
	}
	return limits
}

// ParseLimits reads limits given as WINDOW=PERCENT[@RESET], such as "5h=42" or
// "7d=83.5@1764500000". RESET is Unix time in seconds or RFC 3339.
func ParseLimits(specs []string) ([]state.Limit, error) {
	var out []state.Limit
	for _, spec := range specs {
		name, rest, ok := strings.Cut(spec, "=")
		name = strings.TrimSpace(name)
		if !ok || name == "" {
			return nil, fmt.Errorf("invalid limit %q: want WINDOW=PERCENT[@RESET]", spec)
		}
		pct, reset, _ := strings.Cut(rest, "@")
		p, err := strconv.ParseFloat(strings.TrimSpace(pct), 64)
		if err != nil || p < 0 {
			return nil, fmt.Errorf("invalid limit %q: percent must be a number from 0", spec)
		}
		l := state.Limit{Window: name, UsedPercent: p}
		if reset = strings.TrimSpace(reset); reset != "" {
			if secs, err := strconv.ParseInt(reset, 10, 64); err == nil {
				l.ResetsAt = time.Unix(secs, 0)
			} else if t, err := time.Parse(time.RFC3339, reset); err == nil {
				l.ResetsAt = t
			} else {
				return nil, fmt.Errorf("invalid limit %q: reset must be Unix time or RFC 3339", spec)
			}
		}
		out = append(out, l)
	}
	return out, nil
}
