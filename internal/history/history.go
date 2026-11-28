// Package history turns the event log of a session into what happened: one entry per stretch of
// time the agent spent working, waiting or idle, with how long it took, the tools it used and
// what it asked or reported.
package history

import (
	"fmt"
	"strings"
	"time"

	"github.com/jagottsicher/switchboard/internal/state"
)

// Entry is a stretch of time in one status.
type Entry struct {
	Status state.Status
	Start  time.Time
	// End is the start of the next entry; zero for the current one.
	End time.Time
	// Tools counts the tool calls while working, in the order of first use.
	Tools []Tool
	// Message is what the agent asked or reported in this stretch, if anything.
	Message string
}

// Tool is a tool and how often it was called.
type Tool struct {
	Name  string
	Count int
}

// Build groups events into entries. Consecutive events with the same status belong to one entry.
func Build(events []state.Event) []Entry {
	var out []Entry
	for _, e := range events {
		st := state.Status(e.Status)
		if st == "" {
			continue
		}
		if len(out) == 0 || out[len(out)-1].Status != st {
			if len(out) > 0 {
				out[len(out)-1].End = e.Time
			}
			out = append(out, Entry{Status: st, Start: e.Time})
		}
		cur := &out[len(out)-1]
		if e.Event == "PreToolUse" && e.ToolName != "" {
			cur.addTool(e.ToolName)
		}
		// The reminder that an agent is idle says nothing new.
		switch {
		case e.Message != "" && e.NotificationType != "idle_prompt":
			cur.Message = e.Message
		case e.Event == "PermissionRequest" && e.ToolName != "" && cur.Message == "":
			cur.Message = "Permission requested: " + e.ToolName
		}
	}
	return out
}

func (e *Entry) addTool(name string) {
	for i := range e.Tools {
		if e.Tools[i].Name == name {
			e.Tools[i].Count++
			return
		}
	}
	e.Tools = append(e.Tools, Tool{Name: name, Count: 1})
}

// Duration returns how long the entry lasted, up to now for the current one.
func (e Entry) Duration(now time.Time) time.Duration {
	end := e.End
	if end.IsZero() {
		end = now
	}
	return max(end.Sub(e.Start), 0)
}

// Detail is the text of an entry after its status and duration: the message, or the tools used.
func (e Entry) Detail() string {
	if e.Message != "" {
		return e.Message
	}
	parts := make([]string, len(e.Tools))
	for i, t := range e.Tools {
		parts[i] = t.Name
		if t.Count > 1 {
			parts[i] += fmt.Sprintf(" ×%d", t.Count)
		}
	}
	return strings.Join(parts, ", ")
}

// FormatDuration writes d compactly: 45s, 3m10s, 2h05m, 3d4h.
func FormatDuration(d time.Duration) string {
	d = d.Round(time.Second)
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%ds", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%dm%02ds", int(d.Minutes()), int(d.Seconds())%60)
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh%02dm", int(d.Hours()), int(d.Minutes())%60)
	}
	return fmt.Sprintf("%dd%dh", int(d.Hours())/24, int(d.Hours())%24)
}

// Lines formats entries as lines of text, oldest first: start time, status, duration and detail.
// The start time has a date when it is not on the day of now.
func Lines(entries []Entry, now time.Time) []string {
	lines := make([]string, len(entries))
	for i, e := range entries {
		start := e.Start.In(now.Location())
		when := start.Format("15:04:05")
		if y, m, d := start.Date(); y != now.Year() || m != now.Month() || d != now.Day() {
			when = start.Format("Jan 02 15:04")
		}
		dur := FormatDuration(e.Duration(now))
		if e.End.IsZero() {
			dur += "+"
		}
		lines[i] = strings.TrimRight(fmt.Sprintf("%-12s  %-7s  %7s  %s", when, e.Status, dur, e.Detail()), " ")
	}
	return lines
}
