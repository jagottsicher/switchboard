package sessions

import (
	"testing"

	"github.com/jagottsicher/switchboard/internal/detect"
	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/state"
)

// TestReported: what an agent tells about itself stands in for what its screen seems to show.
func TestReported(t *testing.T) {
	idle := &detect.Result{Agent: "codex", Status: state.StatusIdle, Draft: "x"}
	asks := &detect.Result{Agent: "codex", Status: state.StatusWaiting, Question: "Run it?", Options: []string{"Yes"}}
	runs := map[string]string{"1.a": "codex"}
	for _, tt := range []struct {
		name     string
		r        *screen.Reported
		d        *detect.Result
		programs map[string]string
		status   state.Status // "" for none
		question string
	}{
		{"no report", nil, idle, runs, state.StatusIdle, ""},
		{"the screen lags", &screen.Reported{App: "codex", State: "working"}, asks, runs, state.StatusWorking, ""},
		{"the screen knows the question", &screen.Reported{App: "codex", State: "blocked", Message: "command"}, asks, runs, state.StatusWaiting, "Run it?"},
		{"only the report", &screen.Reported{App: "codex", State: "blocked", Message: "command"}, nil, runs, state.StatusWaiting, "command"},
		{"done", &screen.Reported{App: "codex", State: "done"}, nil, runs, state.StatusIdle, ""},
		{"left behind", &screen.Reported{App: "codex", State: "working"}, nil, nil, "", ""},
		{"an agent we do not know", &screen.Reported{App: "pi", State: "working"}, nil, nil, state.StatusWorking, ""},
		{"a state we do not know", &screen.Reported{App: "codex", State: "dreaming"}, idle, runs, state.StatusIdle, ""},
	} {
		got := reported(Info{Session: screen.Session{ID: "1.a", Reported: tt.r}}, tt.d, tt.programs)
		if got == nil {
			got = &detect.Result{}
		}
		if got.Status != tt.status || got.Question != tt.question {
			t.Errorf("%s: %+v", tt.name, got)
		}
	}
	if idle.Draft != "x" || asks.Question != "Run it?" {
		t.Error("the result of the screen was changed")
	}
}
