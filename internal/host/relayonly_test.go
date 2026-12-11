package host

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jagottsicher/switchboard/internal/gitinfo"
	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/sessions"
	"github.com/jagottsicher/switchboard/internal/state"
	"github.com/jagottsicher/switchboard/internal/talk"
)

// allOps are all operations of the protocol.
var allOps = []string{opList, opFind, opHardcopy, opSnapshot, opTalkOutbox, opTalkAck, opTalkDeliver, opTalkDirectory,
	opStuff, opReadDialog, opSendChoice, opStart, opHistory, opSendText, opStartShell, opCompleteDir, opToggleMouse,
	opRestorable, opRestore, opRestoreForget, opPutFile, "made_up_later"}

func TestRelayOnlyAllowsOnlyTheRelay(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	allowed := []string{opList, opTalkOutbox, opTalkAck, opTalkDeliver, opTalkDirectory}
	for i, op := range allOps {
		resp := handleRelayOnly(fakeHost{log: filepath.Join(t.TempDir(), "log")}, request{ID: i, Op: op}, ServeOptions{RelayOnly: true})
		refused := resp.Code == "relay_only"
		if refused == slices.Contains(allowed, op) {
			t.Errorf("%s: refused %v (%q)", op, refused, resp.Error)
		}
		if resp.ID != i {
			t.Errorf("%s: id %d", op, resp.ID)
		}
	}
}

func TestRelayListShowsOnlyWhatTheRelayNeeds(t *testing.T) {
	agent := fakeInfo
	agent.Agent = &state.Record{Agent: true, Status: state.StatusWaiting, Cwd: "/src/api", Message: "Proceed?",
		Limits: []state.Limit{{Window: "5h", UsedPercent: 50}}}
	agent.Git = &gitinfo.Info{Branch: "main", Files: []string{"secret.go"}, Repo: "github.com/a/private"}
	shell := sessions.Info{Session: screen.Session{ID: "7.shell", Name: "shell"}}
	other := fakeInfo
	other.ID, other.Name = "9.private", "private"

	got := relayList([]sessions.Info{agent, shell, other}, ServeOptions{RelayOnly: true, Sessions: []string{"agent"}})
	if len(got) != 1 {
		t.Fatalf("got %d sessions: %+v", len(got), got)
	}
	g := got[0]
	if g.ID != "42.agent" || g.Name != "agent" || g.Status != state.StatusWaiting || g.Message != "Proceed?" ||
		g.Agent == nil || g.Agent.Cwd != "/src/api" || !g.IsAgent() {
		t.Errorf("missing what the relay needs: %+v", g)
	}
	if g.Git != nil || g.Detected != nil || g.Agent.Limits != nil || g.Agent.Message != "" || g.Agent.Window != "" {
		data, _ := json.Marshal(g)
		t.Errorf("more than the relay needs: %s", data)
	}
	if got := relayList([]sessions.Info{agent, shell, other}, ServeOptions{RelayOnly: true}); len(got) != 2 {
		t.Errorf("without --sessions: %d agents, want 2", len(got))
	}
}

func TestRelayOnlyDeliversOnlyToAllowedSessions(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	o := ServeOptions{RelayOnly: true, Sessions: []string{"api*"}}
	msg := talk.Outgoing{Message: talk.Message{ID: "m1", To: talk.Party{Session: "9.private"}, Text: "hi"}}
	resp := handleRelayOnly(fakeHost{}, request{Op: opTalkDeliver, Outgoing: &msg}, o)
	if resp.Code != "refused" {
		t.Errorf("delivery to a session outside --sessions: %+v", resp)
	}
}

func TestRelayOnlyOutboxKeepsOtherSessionsBack(t *testing.T) {
	stateDir := filepath.Join(t.TempDir(), "switchboard")
	t.Setenv("XDG_STATE_HOME", filepath.Dir(stateDir))
	store, err := talk.Open(stateDir)
	if err != nil {
		t.Fatal(err)
	}
	box := filepath.Join(store.Dir(), "outbox")
	os.MkdirAll(box, 0o700)
	at := time.Now()
	for i, from := range []string{"9.private", "", "9.private", "3.api", "9.private"} {
		m := talk.Message{ID: fmt.Sprintf("m%d", i), Time: at, From: talk.Party{Session: from},
			To: talk.Party{Host: "laptop", Session: "1.x"}, Text: strings.Repeat("x", 100)}
		data, _ := json.Marshal(m)
		os.WriteFile(filepath.Join(box, m.ID+".json"), data, 0o600)
	}
	o := ServeOptions{RelayOnly: true, Sessions: []string{"api"}}
	// Pages of one message each: the relay still gets to the message of api behind the others.
	resp := handleRelayOnly(fakeHost{}, request{Op: opTalkOutbox, MaxBytes: 1}, o)
	if resp.Error != "" || len(resp.Outbox) != 1 || resp.Outbox[0].Message.ID != "m3" {
		t.Fatalf("first page: %+v", resp)
	}
	resp = handleRelayOnly(fakeHost{}, request{Op: opTalkOutbox, MaxBytes: 1, After: "m3"}, o)
	if resp.Error != "" || len(resp.Outbox) != 0 || resp.More {
		t.Errorf("after m3: %+v", resp)
	}
	// The relay may only acknowledge what it was shown, and never the outbox itself.
	handleRelayOnly(fakeHost{}, request{Op: opTalkAck, IDs: []string{"m0", "m1", "m3", "..", "."}}, o)
	var left []string
	entries, _ := os.ReadDir(box)
	for _, e := range entries {
		left = append(left, e.Name())
	}
	if strings.Join(left, " ") != "m0.json m1.json m2.json m4.json" {
		t.Errorf("left in the outbox: %q", left)
	}
}

func TestValidSessionPatterns(t *testing.T) {
	if err := ValidSessionPatterns([]string{"api", "web-*", "12.x"}); err != nil {
		t.Error(err)
	}
	for _, bad := range []string{"host:api", ""} {
		if ValidSessionPatterns([]string{bad}) == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

// A relay-only server, as sshd runs it for a key with a forced command, whatever the client
// asked for.
func TestRemoteAgainstAForcedRelayCommand(t *testing.T) {
	fakeSSH(t, "forced-relay")
	t.Setenv("XDG_STATE_HOME", t.TempDir())

	r := NewRelayRemote("box", "", self(t))
	defer r.Close()
	list, err := r.List()
	infos, warn := list.Sessions, list.Warn
	if err != nil || warn != nil || len(infos) != 1 || infos[0].Detected != nil || infos[0].Host != "box" {
		t.Fatalf("List = %+v, %v, %v", infos, warn, err)
	}
	if !r.RelayOnly() || r.ServerMode() != ModeRelayOnly {
		t.Errorf("mode %q", r.ServerMode())
	}
	if err := r.Stuff("42.agent", 1, "rm -rf ~", true); !errors.Is(err, ErrRelayOnly) {
		t.Errorf("Stuff: %v, want ErrRelayOnly", err)
	}
	if _, err := r.Hardcopy("42.agent", 1, false); !errors.Is(err, ErrRelayOnly) {
		t.Errorf("Hardcopy: %v", err)
	}
	if _, err := r.Start("/", "sh", Size{}); !errors.Is(err, ErrRelayOnly) {
		t.Errorf("Start: %v", err)
	}
	if _, more, err := r.TalkOutboxPage("", 1<<20); err != nil || more {
		t.Errorf("TalkOutboxPage: %v %v", more, err)
	}

	// A host configured for full access whose key turns out to be relay-only says so.
	full := NewRemote("box", "", self(t))
	defer full.Close()
	if list, err := full.List(); err != nil || list.Warn == nil || !strings.Contains(list.Warn.Error(), "relay_only = true") {
		t.Errorf("mismatch: %v, %v", warn, err)
	}
	if !IsRelayOnly(full) {
		t.Error("IsRelayOnly after the hello")
	}
}

func TestRelayRemoteAgainstAnOldServer(t *testing.T) {
	fakeSSH(t, "old-relay")
	r := NewRelayRemote("box", "", self(t))
	defer r.Close()
	if _, err := r.List(); err == nil || !strings.Contains(err.Error(), "too old for relay_only") {
		t.Errorf("List: %v", err)
	}
}

func TestRelayRemoteAsksForRelayOnly(t *testing.T) {
	log := fakeSSH(t, "args")
	r := NewRelayRemote("box", "box-relay", self(t))
	defer r.Close()
	r.List()
	args := strings.Join(r.sshArgs(false), " ")
	if !strings.Contains(args, "ControlPath=") || !strings.Contains(args, "/r-%C") {
		t.Errorf("ssh args %s", args)
	}
	got, _ := os.ReadFile(log)
	if !strings.Contains(string(got), "serve --stdio --relay-only") {
		t.Errorf("server started with %q", got)
	}
	if strings.Contains(strings.Join(NewRemote("box", "", "x").sshArgs(false), " "), "r-%C") {
		t.Error("a full host uses the relay's control socket")
	}
}
