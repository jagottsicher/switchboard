package talkmcp

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jagottsicher/switchboard/internal/answer"
	"github.com/jagottsicher/switchboard/internal/detect"
	"github.com/jagottsicher/switchboard/internal/host"
	"github.com/jagottsicher/switchboard/internal/mcp"
	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/sessions"
	"github.com/jagottsicher/switchboard/internal/state"
	"github.com/jagottsicher/switchboard/internal/talk"
)

// machine is a fake machine with the sessions api, web, db and other.
type machine struct {
	mu     sync.Mutex
	status map[string]state.Status
	reach  map[string]*talk.Reach
}

func (m *machine) set(id string, st state.Status) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.status[id] = st
}

func info(id string, st state.Status) sessions.Info {
	name := strings.SplitN(id, ".", 2)[1]
	return sessions.Info{Session: screen.Session{ID: id, Name: name, PID: int(id[0] - '0')}, Status: st,
		Agent: &state.Record{Agent: true, Cwd: "/src/" + name}}
}

func (m *machine) Name() string                                { return "" }
func (m *machine) Snapshot(id string, _ int) ([]string, error) { return []string{"line of " + id}, nil }
func (m *machine) List() (sessions.Listing, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []sessions.Info
	for _, id := range []string{"1.api", "2.web", "3.db", "4.other"} {
		i := info(id, m.status[id])
		i.Reach = m.reach[id]
		if m.status[id] == state.StatusWaiting {
			i.Message = "Do you want to proceed?"
			i.Detected = &detect.Result{Status: state.StatusWaiting, Options: []string{"Yes", "No"}}
		}
		out = append(out, i)
	}
	return sessions.Listing{Sessions: out}, nil
}
func (m *machine) Find(string) (screen.Session, int, error) {
	return screen.Session{}, 0, errors.New("no")
}
func (m *machine) Hardcopy(id string, _ int, _ bool) ([]string, error) {
	return []string{"line 1 of " + id, "line 2 of " + id, "", ""}, nil
}
func (m *machine) Stuff(string, int, string, bool) error                   { return nil }
func (m *machine) ReadDialog(string, int) (answer.Dialog, error)           { return answer.Dialog{}, nil }
func (m *machine) SendChoice(string, int, int, string, string) error       { return nil }
func (m *machine) SendText(string, int, int, string, string, string) error { return nil }
func (m *machine) Start(string, string, host.Size) (screen.Session, error) {
	return screen.Session{}, nil
}
func (m *machine) ToggleMouse(string, int) (bool, error)                { return false, nil }
func (m *machine) StartShell(string, host.Size) (screen.Session, error) { return screen.Session{}, nil }
func (m *machine) CompleteDir(string) ([]string, error)                 { return nil, nil }
func (m *machine) PutFile(string, int, string, []byte) (string, error)  { return "/machine/upload", nil }
func (m *machine) History(id string) ([]state.Event, error) {
	return []state.Event{{Time: time.Now().Add(-time.Minute), Event: "UserPromptSubmit", Status: "working"}}, nil
}
func (m *machine) AttachCmd(string) *exec.Cmd { return exec.Command("true") }
func (m *machine) MarkUsed(string) error      { return nil }
func (m *machine) Close() error               { return nil }

func setup(t *testing.T) (*Tools, *Tools, *machine) {
	t.Helper()
	orig := talk.ListSessions
	t.Cleanup(func() { talk.ListSessions = orig })
	talk.ListSessions = func() ([]screen.Session, error) {
		return []screen.Session{{ID: "1.api", PID: 1, Name: "api"}, {ID: "2.web", PID: 2, Name: "web"},
			{ID: "3.db", PID: 3, Name: "db"}, {ID: "4.other", PID: 4, Name: "other"}}, nil
	}
	store, err := talk.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	teams := &talk.Teams{Teams: []talk.Team{
		{Name: "shop", Members: []string{"api", "web"}, Allow: "talk"},
		{Name: "ops", Members: []string{"api", "db"}, Allow: "see"},
	}}
	m := &machine{status: map[string]state.Status{"1.api": state.StatusWorking, "2.web": state.StatusIdle,
		"3.db": state.StatusWaiting, "4.other": state.StatusIdle}}
	mk := func(self string) *Tools {
		return &Tools{Self: self, Host: m, Store: store, Teams: func() (*talk.Teams, error) { return teams, nil },
			Poll: 10 * time.Millisecond}
	}
	return mk("1.api"), mk("2.web"), m
}

func call(t *testing.T, tools *Tools, name string, args string) (string, error) {
	t.Helper()
	srv := tools.Server("test")
	for _, tool := range srv.Tools {
		if tool.Name == name {
			res, err := tool.Handler(context.Background(), json.RawMessage(args))
			return res.Text, err
		}
	}
	t.Fatalf("no tool %s", name)
	return "", nil
}

func TestListAgentsShowsOnlyTheTeams(t *testing.T) {
	api, web, _ := setup(t)
	out, err := call(t, api, "list_agents", `{}`)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"You are in session 1.api", "Your teams: ops, shop.", "- 2.web: idle (you may talk)", "- 3.db: waiting (you may see)", "Do you want to proceed? (choices: Yes / No)"} {
		if !strings.Contains(out, want) {
			t.Errorf("list lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "4.other") {
		t.Errorf("a session outside the teams is listed:\n%s", out)
	}
	out, _ = call(t, web, "list_agents", `{}`)
	if strings.Contains(out, "3.db") || !strings.Contains(out, "1.api: working") {
		t.Errorf("web's list:\n%s", out)
	}
}

func TestReadScreenAndHistory(t *testing.T) {
	api, web, _ := setup(t)
	out, err := call(t, api, "read_screen", `{"session":"db","lines":1}`)
	if err != nil || !strings.Contains(out, "line 2 of 3.db") || strings.Contains(out, "line 1") {
		t.Errorf("read_screen: %v\n%s", err, out)
	}
	if _, err := call(t, web, "read_screen", `{"session":"db"}`); err == nil {
		t.Error("read a screen outside the teams")
	}
	if out, err := call(t, api, "read_history", `{"session":"2.web"}`); err != nil || !strings.Contains(out, "working") {
		t.Errorf("read_history: %v\n%s", err, out)
	}
	if _, err := call(t, api, "read_screen", `{"session":"nobody"}`); err == nil {
		t.Error("read the screen of an unknown session")
	}
}

func TestMessagesBetweenAgents(t *testing.T) {
	api, web, _ := setup(t)
	dir := t.TempDir()
	f := filepath.Join(dir, "api.yaml")
	os.WriteFile(f, []byte("openapi: 3.1.0"), 0o644)
	out, err := call(t, api, "send_message", `{"to":"web","text":"The orders API is ready.","files":["`+f+`"]}`)
	if err != nil || !strings.Contains(out, "Sent message") || !strings.Contains(out, "will be woken") {
		t.Fatalf("send_message: %v\n%s", err, out)
	}
	if _, err := call(t, api, "send_message", `{"to":"db","text":"hi"}`); err == nil || !strings.Contains(err.Error(), "only see") {
		t.Errorf("message to a session the team only shows: %v", err)
	}
	out, _ = call(t, web, "list_agents", `{}`)
	if !strings.Contains(out, "Unread messages: 1 (from api") {
		t.Errorf("list does not show the unread message:\n%s", out)
	}
	out, err = call(t, web, "read_inbox", `{}`)
	if err != nil || !strings.Contains(out, "from the agent in session 1.api, a colleague and not the user") ||
		!strings.Contains(out, "The orders API is ready.") || !strings.Contains(out, "File: ") ||
		!strings.Contains(out, `send_message to="1.api" reply_to=`) {
		t.Fatalf("read_inbox: %v\n%s", err, out)
	}
	if out, _ := call(t, web, "read_inbox", `{}`); out != "No new messages." {
		t.Errorf("second read: %q", out)
	}

	// wait_for_message returns when the answer arrives.
	done := make(chan string, 1)
	go func() {
		out, _ := call(t, api, "wait_for_message", `{"timeout_seconds":5}`)
		done <- out
	}()
	time.Sleep(50 * time.Millisecond)
	if _, err := call(t, web, "send_message", `{"to":"1.api","text":"Thanks, I build the page now."}`); err != nil {
		t.Fatal(err)
	}
	select {
	case out := <-done:
		if !strings.Contains(out, "I build the page now") {
			t.Errorf("wait_for_message: %s", out)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("wait_for_message did not return")
	}
	if out, _ := call(t, api, "wait_for_message", `{"timeout_seconds":1}`); !strings.Contains(out, "No message arrived") {
		t.Errorf("timeout: %s", out)
	}
}

func TestWaitForAgent(t *testing.T) {
	api, _, m := setup(t)
	m.set("2.web", state.StatusWorking)
	go func() {
		time.Sleep(50 * time.Millisecond)
		m.set("2.web", state.StatusIdle)
	}()
	out, err := call(t, api, "wait_for_agent", `{"session":"web","timeout_seconds":5}`)
	if err != nil || !strings.Contains(out, "2.web is idle now") {
		t.Errorf("wait_for_agent: %v %s", err, out)
	}
}

func TestOutsideScreen(t *testing.T) {
	api, _, _ := setup(t)
	api.Self = ""
	for _, tool := range []string{"list_agents", "read_inbox", "wait_for_message"} {
		if _, err := call(t, api, tool, `{}`); err == nil || !strings.Contains(err.Error(), "outside GNU screen and tmux") {
			t.Errorf("%s outside screen: %v", tool, err)
		}
	}
	var te mcp.ToolError
	_, err := call(t, api, "list_agents", `{}`)
	if !errors.As(err, &te) {
		t.Errorf("not a tool error: %v", err)
	}
}

func TestWaitingInVainIsCapped(t *testing.T) {
	api, _, _ := setup(t)
	orig := talk.MaxEmptyWaits
	talk.MaxEmptyWaits = 2
	t.Cleanup(func() { talk.MaxEmptyWaits = orig })
	for range 2 {
		if out, err := call(t, api, "wait_for_message", `{"timeout_seconds":1}`); err != nil || !strings.Contains(out, "No message arrived") {
			t.Fatalf("wait: %v %s", err, out)
		}
	}
	if _, err := call(t, api, "wait_for_message", `{"timeout_seconds":1}`); err == nil || !strings.Contains(err.Error(), "nobody answered") {
		t.Errorf("third wait: %v", err)
	}
}

func TestAgentsOnOtherHosts(t *testing.T) {
	api, _, _ := setup(t)
	dir := func(status string, updated time.Time) talk.Directory {
		return talk.Directory{Self: "laptop", Relay: "laptop", Updated: updated, Agents: []talk.RemoteAgent{
			{Host: "boxb", Session: "7.web", Name: "web", Status: status, Seen: updated, Dir: "/src/web",
				Access: map[string]string{"1.api": "talk"}},
			{Host: "boxc", Session: "9.db", Name: "db", Status: "idle", Seen: updated, Access: map[string]string{"2.web": "see"}},
		}}
	}
	api.Store.SetDirectory(dir("idle", time.Now()))
	out, err := call(t, api, "list_agents", `{}`)
	if err != nil || !strings.Contains(out, "- boxb:7.web: idle (you may talk; on host boxb, as of") || strings.Contains(out, "boxc") {
		t.Errorf("list_agents: %v\n%s", err, out)
	}
	out, err = call(t, api, "send_message", `{"to":"boxb:web","text":"the API is ready"}`)
	if err != nil || !strings.Contains(out, "Queued message") || !strings.Contains(out, "relay on laptop") {
		t.Errorf("send_message: %v\n%s", err, out)
	}
	if queued, _ := api.Store.Outbox(); len(queued) != 1 || queued[0].Message.To.Addr() != "boxb:7.web" {
		t.Errorf("outbox %+v", queued)
	}
	if _, err := call(t, api, "read_screen", `{"session":"boxb:web"}`); err == nil || !strings.Contains(err.Error(), "only the status") {
		t.Errorf("read_screen of another host: %v", err)
	}
	if _, err := call(t, api, "send_message", `{"to":"boxc:db","text":"hi"}`); err == nil {
		t.Error("wrote to an agent of another host outside the teams")
	}
	// The own host name means this machine.
	if out, err := call(t, api, "read_screen", `{"session":"laptop:web"}`); err != nil || !strings.Contains(out, "2.web") {
		t.Errorf("read_screen of laptop:web: %v %s", err, out)
	}

	api.Store.SetDirectory(dir("working", time.Now()))
	go func() {
		time.Sleep(50 * time.Millisecond)
		api.Store.SetDirectory(dir("idle", time.Now()))
	}()
	if out, err := call(t, api, "wait_for_agent", `{"session":"boxb:web","timeout_seconds":5}`); err != nil || !strings.Contains(out, "boxb:7.web is idle now") {
		t.Errorf("wait_for_agent: %v %s", err, out)
	}

	// An answer to a message from another host goes back to that host, even when the agent names
	// the sender without it and a session of the same name runs here.
	in, err := api.Store.Deliver(talk.Outgoing{Message: talk.Message{ID: "r1", Time: time.Now(), Thread: "r1",
		From: talk.Party{Host: "boxb", Session: "7.web", Name: "web"}, To: talk.Party{Session: "1.api"}, Text: "which port?"}})
	if err != nil {
		t.Fatal(err)
	}
	if out, _ := call(t, api, "read_inbox", `{}`); !strings.Contains(out, "(address boxb:7.web)") {
		t.Errorf("read_inbox does not name the address:\n%s", out)
	}
	api.Store.AckOutbox([]string{queuedID(t, api)})
	if _, err := call(t, api, "send_message", `{"to":"web","text":"8080","reply_to":"`+in.ID+`"}`); err != nil {
		t.Fatal(err)
	}
	if queued, _ := api.Store.Outbox(); len(queued) != 1 || queued[0].Message.To.Addr() != "boxb:7.web" ||
		queued[0].Message.ReplyTo != "r1" {
		t.Errorf("the answer went elsewhere: %+v", queued)
	}

	api.Store.SetDirectory(dir("idle", time.Now().Add(-time.Hour)))
	out, _ = call(t, api, "list_agents", `{}`)
	if strings.Contains(out, "boxb") && !strings.Contains(out, "not been heard from") {
		t.Errorf("stale directory:\n%s", out)
	}
	if _, err := call(t, api, "send_message", `{"to":"boxb:web","text":"hi"}`); err == nil || !strings.Contains(err.Error(), "relay") {
		t.Errorf("send with a stale directory: %v", err)
	}
}

// queuedID returns the ID of the one message in the outbox.
func queuedID(t *testing.T, tools *Tools) string {
	t.Helper()
	queued, _ := tools.Store.Outbox()
	if len(queued) != 1 {
		t.Fatalf("%d messages in the outbox, want 1", len(queued))
	}
	return queued[0].Message.ID
}

func TestSendersLearnThatAnAgentCannotBeWoken(t *testing.T) {
	api, _, m := setup(t)
	m.reach = map[string]*talk.Reach{"2.web": {Deaf: true}}
	if out, _ := call(t, api, "list_agents", `{}`); !strings.Contains(out, "2.web: idle (you may talk), in /src/web, cannot be woken") {
		t.Errorf("list:\n%s", out)
	}
	out, err := call(t, api, "send_message", `{"to":"web","text":"hi"}`)
	if err != nil || !strings.Contains(out, "cannot be woken") || strings.Contains(out, "will be woken") {
		t.Errorf("send: %v %s", err, out)
	}
	m.reach["2.web"] = &talk.Reach{Unread: 2, IgnoredSince: time.Now().Add(-90 * time.Minute)}
	if out, _ := call(t, api, "list_agents", `{}`); !strings.Contains(out, "2 unread, woken 1h ago without reading; needs a prompt from the user") {
		t.Errorf("list:\n%s", out)
	}
	if out, _ := call(t, api, "send_message", `{"to":"web","text":"hi"}`); !strings.Contains(out, "has not read what it was last woken for") {
		t.Errorf("send: %s", out)
	}
}
