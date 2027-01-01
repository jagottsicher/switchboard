// Package hook turns agent hook events and notify calls into stored session state.
//
// The hook command runs on every tool call of the agent, so it must be fast and must never get
// in the way: this package never writes to stdout (for some events stdout ends up in the agent's
// context; only the command itself prints there, the instructions of the session's teams), it
// always exits 0 (exit 2 would block a tool call), it reads its whole input, and it does not call
// screen.
package hook

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/jagottsicher/switchboard/internal/alert"
	"github.com/jagottsicher/switchboard/internal/config"
	"github.com/jagottsicher/switchboard/internal/mux"
	"github.com/jagottsicher/switchboard/internal/restore"
	"github.com/jagottsicher/switchboard/internal/state"
	"github.com/jagottsicher/switchboard/internal/talk"
)

// scheduleAlert starts the alert for a status change that alerts. It reads the configuration
// only then, so that ordinary hook events stay fast. Swappable for tests.
var scheduleAlert = func(kind string, rec state.Record) error {
	notify, err := config.LoadNotify()
	if err != nil {
		return err
	}
	return alert.Schedule(notify, kind, rec)
}

// maybeAlert schedules an alert if the change from prev to rec alerts. Problems only go to the
// log: an alert must never get in the way of recording the status.
func maybeAlert(store *state.Store, prev state.Status, rec state.Record, event string) {
	kind := alert.Kind(prev, rec, event)
	if kind == "" {
		return
	}
	if err := scheduleAlert(kind, rec); err != nil {
		state.LogError(store.Dir(), "alert: "+err.Error())
	}
}

// wokenByStale is how long WokenBy is trusted to belong to the UserPromptSubmit that follows a
// wake, rather than to a wake long past: the wake hook sets it only moments before Claude Code
// fires that event for the nudge it returned.
const wokenByStale = 10 * time.Second

// Payload holds the fields of a hook event that switchboard uses. Everything else in the JSON
// input is ignored.
type Payload struct {
	Event            string          `json:"hook_event_name"`
	SessionID        string          `json:"session_id"`
	Cwd              string          `json:"cwd"`
	Message          string          `json:"message"`
	NotificationType string          `json:"notification_type"`
	ToolName         string          `json:"tool_name"`
	Error            json.RawMessage `json:"error"`
	ErrorDetails     string          `json:"error_details"`
	Reason           string          `json:"reason"`
	Source           string          `json:"source"`
	AgentID          string          `json:"agent_id"`
	TranscriptPath   string          `json:"transcript_path"`
}

// errorText returns the error field as text, whatever its JSON type is.
func (p Payload) errorText() string {
	if len(p.Error) == 0 || string(p.Error) == "null" {
		return ""
	}
	var s string
	if json.Unmarshal(p.Error, &s) == nil {
		return s
	}
	return string(p.Error)
}

// Apply updates rec according to the hook event in p. Events that switchboard does not know
// leave the status unchanged, so that for example a finishing subagent does not mark the main
// agent as idle in the middle of its turn.
//
// Claude Code, Codex, Qwen Code and GitHub Copilot CLI (with its PascalCase event names) use the
// same event names, each with a subset of them; Codex adds Interrupt, Copilot ErrorOccurred and a
// Notification of type agent_idle. Gemini CLI has its own: BeforeAgent, BeforeTool, AfterTool and
// AfterAgent, and a Notification of type ToolPermission when it asks for approval.
func Apply(rec *state.Record, p Payload) {
	now := state.Now()
	rec.Agent = true
	rec.Source = "hook"
	if p.Event != "" {
		rec.Event = p.Event
	}
	if p.SessionID != "" {
		rec.AgentSession = p.SessionID
	}
	if p.Cwd != "" {
		rec.Cwd = p.Cwd
	}
	setMessage := func(msg string) {
		rec.Message = msg
		rec.MessageAt = now
	}

	switch p.Event {
	case "SessionStart":
		if p.Source == "compact" {
			// Claude Code, Codex and Qwen Code also start the session again after compacting
			// the conversation, which can happen in the middle of a turn.
			break
		}
		// A new process in this screen session leaves no message of its own behind; whatever a
		// previous one set, such as "Session ended: ...", no longer applies.
		rec.Status = state.StatusIdle
		rec.Message, rec.MessageAt = "", now
		rec.WokenBy, rec.WokenAt = "", time.Time{}
	case "UserPromptSubmit", "BeforeAgent":
		rec.Status = state.StatusWorking
		rec.Message, rec.MessageAt = "", now
		// The wake hook sets WokenBy just before its exit makes Claude Code fire this very
		// event, so a fresh value belongs to this prompt. One typed well after a wake, or left
		// over because Stop never fired (an Esc interrupt), must not still claim "Woken by ...".
		if rec.WokenBy != "" && now.Sub(rec.WokenAt) > wokenByStale {
			rec.WokenBy, rec.WokenAt = "", time.Time{}
		}
	case "PreToolUse", "PostToolUse", "PostToolUseFailure", "BeforeTool", "AfterTool":
		// PostToolUse also ends a waiting state after a permission was granted. The message
		// that belonged to the waiting state no longer applies then.
		if rec.Status == state.StatusWaiting {
			rec.Message, rec.MessageAt = "", now
		}
		rec.Status = state.StatusWorking
	case "PermissionRequest":
		rec.Status = state.StatusWaiting
		if p.ToolName != "" {
			setMessage("Permission requested: " + p.ToolName)
		} else {
			setMessage("Permission requested")
		}
	case "Notification":
		if p.Message != "" {
			setMessage(p.Message)
		}
		switch p.NotificationType {
		case "permission_prompt", "elicitation_dialog", "elicitation_url_dialog", "ToolPermission":
			rec.Status = state.StatusWaiting
		case "idle_prompt", "agent_idle":
			rec.Status = state.StatusIdle
		}
	case "Stop", "AfterAgent", "Interrupt":
		if rec.Status == state.StatusWaiting {
			// The question is off the table, for example because the user refused.
			rec.Message, rec.MessageAt = "", now
		}
		// WokenBy is left as it is: the overview only shows it while working, and the
		// synchronous Stop hook races the asynchronous wake hook of the same turn (both start
		// when the turn ends), so clearing it here could as well undo what the wake just set.
		rec.Status = state.StatusIdle
	case "StopFailure":
		rec.Status = state.StatusIdle
		msg := strings.TrimSpace("Error: " + p.errorText() + " " + p.ErrorDetails)
		setMessage(msg)
	case "ErrorOccurred":
		if e := p.errorText(); e != "" {
			setMessage("Error: " + e)
		}
	case "SessionEnd":
		rec.Status = state.StatusExited
		rec.WokenBy, rec.WokenAt = "", time.Time{}
		// Codex gives "other" for every end, which says nothing.
		if p.Reason != "" && p.Reason != "other" {
			setMessage("Session ended: " + p.Reason)
		}
	}
}

// Handle reads one hook event from r and stores it for the screen session in $STY. Outside screen
// it does nothing. getenv is os.Getenv in production.
func Handle(store *state.Store, r io.Reader, getenv func(string) string) error {
	// Read the whole input in any case; a large payload that is not read can stall the agent.
	data, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	sty := mux.ClaimForHook(getenv)
	if sty == "" {
		return nil
	}
	sty = store.Current(sty)
	var p Payload
	if err := json.Unmarshal(data, &p); err != nil {
		return fmt.Errorf("invalid hook payload: %w", err)
	}
	window := getenv("WINDOW")
	var prev state.Status
	rec, err := store.Update(sty, func(rec *state.Record) {
		prev = rec.Status
		if window != "" {
			rec.Window = window
		}
		if isCodexLog(p.TranscriptPath) {
			rec.Account = CodexAccount(getenv)
		} else if account := transcriptAccount(p.TranscriptPath); account != "" && (rec.Account == "" || talk.RunsCodex(*rec)) {
			// So that the session shows the limits of its account before its own status
			// line reports any. After Codex in the same session, the account is another one.
			rec.Account = account
		}
		Apply(rec, p)
	})
	if err != nil {
		return err
	}
	maybeAlert(store, prev, rec, p.Event)
	// Keep what a restart needs to resume the agent current, also while no overview runs.
	if err := restore.Touch(store.Dir(), sty, rec); err != nil {
		state.LogError(store.Dir(), "hook: restore: "+err.Error())
	}
	switch p.Event {
	case "SessionStart", "UserPromptSubmit", "PostToolUse", "Stop":
		// Codex records the usage limits after each response in its session log.
		if err := storeCodexLimits(store, sty, window, p.TranscriptPath, getenv); err != nil {
			state.LogError(store.Dir(), "hook: codex limits: "+err.Error())
		}
	}
	return store.AppendEvent(sty, state.Event{
		Time:             rec.UpdatedAt,
		Event:            p.Event,
		Window:           window,
		ToolName:         p.ToolName,
		NotificationType: p.NotificationType,
		Message:          p.Message,
		Status:           string(rec.Status),
	})
}

// Run is the entry point of `switchboard hook`. It never fails: errors and panics are written to
// the log in the state directory, and the caller always exits 0.
func Run(r io.Reader, getenv func(string) string) {
	defer func() {
		if v := recover(); v != nil {
			state.LogError("", fmt.Sprintf("hook panic: %v", v))
		}
	}()
	store, err := state.Open("")
	if err != nil {
		io.Copy(io.Discard, r)
		state.LogError("", "hook: "+err.Error())
		return
	}
	if err := Handle(store, r, getenv); err != nil {
		state.LogError(store.Dir(), "hook: "+err.Error())
	}
}

// Notify stores a message, and optionally a status, for session from any agent or script.
func Notify(store *state.Store, session, window string, status state.Status, text string) (state.Record, error) {
	session = store.Current(session)
	var prev state.Status
	rec, err := store.Update(session, func(rec *state.Record) {
		prev = rec.Status
		rec.Agent = true
		rec.Source = "notify"
		rec.Event = "notify"
		if window != "" {
			rec.Window = window
		}
		if status != "" {
			rec.Status = status
		}
		if text != "" {
			rec.Message = text
			rec.MessageAt = state.Now()
		}
	})
	if err != nil {
		return rec, err
	}
	maybeAlert(store, prev, rec, "notify")
	return rec, store.AppendEvent(session, state.Event{
		Time:    rec.UpdatedAt,
		Event:   "notify",
		Window:  window,
		Message: text,
		Status:  string(rec.Status),
	})
}
