package tui

import (
	"errors"
	"reflect"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// runCmd runs cmd and, recursively, every tea.Cmd a tea.BatchMsg or tea.Sequence's message
// carries, so that a test can observe the side effects of a batched or sequenced command
// without depending on the unexported message type Sequence uses.
func runCmd(cmd tea.Cmd) {
	if cmd == nil {
		return
	}
	msg := cmd()
	if msg == nil {
		return
	}
	v := reflect.ValueOf(msg)
	if v.Kind() != reflect.Slice || v.Type().Elem() != reflect.TypeFor[tea.Cmd]() {
		return
	}
	for i := 0; i < v.Len(); i++ {
		if c, ok := v.Index(i).Interface().(tea.Cmd); ok {
			runCmd(c)
		}
	}
}

func TestAttachedMsgMarksUsed(t *testing.T) {
	f := setup(t)
	var calls []string
	f.markUsed = func(hostName, id string) error {
		calls = append(calls, hostName+":"+id)
		return nil
	}
	m, _ := update(t, New("1.here", "box"), tea.WindowSizeMsg{Width: 100, Height: 20})

	_, cmd := update(t, m, attachedMsg{id: "box:1.agent", host: "box", sessionID: "1.agent"})
	runCmd(cmd)
	if len(calls) != 1 || calls[0] != "box:1.agent" {
		t.Fatalf("calls after a successful attach = %v, want one call for box:1.agent", calls)
	}

	calls = nil
	_, cmd = update(t, m, attachedMsg{id: "1.agent", sessionID: "1.agent", err: errors.New("boom")})
	runCmd(cmd)
	if len(calls) != 0 {
		t.Fatalf("calls after a failed attach = %v, want none", calls)
	}
}
