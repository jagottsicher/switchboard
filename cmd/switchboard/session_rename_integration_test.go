//go:build integration

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jagottsicher/switchboard/internal/hook"
	"github.com/jagottsicher/switchboard/internal/host"
	"github.com/jagottsicher/switchboard/internal/talk"
	"github.com/jagottsicher/switchboard/internal/talkmcp"
)

// TestRenamedSession renames real screen sessions of a team. Their processes keep the old name in
// $STY, and all they do must still count for the session.
func TestRenamedSession(t *testing.T) {
	if _, err := exec.LookPath("screen"); err != nil {
		t.Skip("screen not installed")
	}
	isolate(t)
	screens, err := os.MkdirTemp("/tmp", "sbr")
	if err != nil {
		t.Fatal(err)
	}
	os.Chmod(screens, 0o700)
	t.Setenv("SCREENDIR", screens)
	t.Setenv("TMUX_TMPDIR", screens)
	t.Setenv("TMUX", "")
	t.Setenv("STY", "")
	pids := map[string]string{}
	ids := map[string]string{}
	t.Cleanup(func() {
		for _, pid := range pids {
			exec.Command("screen", "-S", pid, "-X", "quit").Run()
		}
		os.RemoveAll(screens)
	})
	for _, n := range []string{"api", "web"} {
		ids[n] = strings.TrimSpace(must(t, "new", n, "--", "sleep", "600"))
		pids[n], _, _ = strings.Cut(ids[n], ".")
	}
	rename := func(n, name string) string {
		t.Helper()
		if out, err := exec.Command("screen", "-S", pids[n], "-X", "sessionname", name).CombinedOutput(); err != nil {
			t.Fatalf("sessionname: %v %s", err, out)
		}
		for end := time.Now().Add(10 * time.Second); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
			if out, _ := exec.Command("screen", "-ls").Output(); strings.Contains(string(out), pids[n]+"."+name) {
				return pids[n] + "." + name
			}
		}
		t.Fatalf("%s did not get the name %s", ids[n], name)
		return ""
	}
	as := func(n string) { t.Setenv("STY", ids[n]) }

	must(t, "team", "create", "shop", "api", "web")

	// The agent learns of a rename with its next prompt, although nothing else looked meanwhile.
	as("api")
	told := func(want ...string) {
		t.Helper()
		got := ask(t, event("UserPromptSubmit", "agent", ""))
		for _, w := range want {
			if absent, ok := strings.CutPrefix(w, "!"); ok == strings.Contains(got, strings.TrimPrefix(w, "!")) {
				t.Errorf("%q in or missing from %q", absent, got)
			}
		}
	}
	told(`session "api"`, `the team "shop"`, "!outdated")
	renamed := rename("api", "backend")
	told(`session "backend" (ID `+renamed+`)`, `the team "shop"`, `"api" is outdated`, "$STY still says "+ids["api"])
	told("!backend")
	rename("api", "core")
	told(`session "core"`, `"backend" and "api" are outdated`)
	rename("api", "api")
	told(`session "api"`, `"core" is outdated`, "!$STY")
	attachment := filepath.Join(t.TempDir(), "api.yaml")
	os.WriteFile(attachment, []byte("openapi: 3.1.0"), 0o644)
	as("api")
	must(t, "tell", "web", "Before the rename.", "--file", attachment)

	// The first thing after the rename is a command of the agent itself: no overview ran.
	web := rename("web", "shopfront")
	must(t, "tell", "shopfront", "By the new name.")
	must(t, "tell", ids["web"], "By the old ID.")
	if out := must(t, "team", "list"); !strings.Contains(out, "api, shopfront") {
		t.Errorf("team: %s", out)
	}

	as("web")
	hook.Run(strings.NewReader(`{"hook_event_name":"UserPromptSubmit","session_id":"a"}`), os.Getenv)
	must(t, "notify", "still here")
	if out := must(t, "list"); !strings.Contains(out, web) || strings.Contains(out, ids["web"]) ||
		!strings.Contains(out, "working") || !strings.Contains(out, "still here") {
		t.Errorf("list: %s", out)
	}
	out := must(t, "talk", "inbox")
	for _, want := range []string{"Before the rename.", "By the new name.", "By the old ID."} {
		if !strings.Contains(out, want) {
			t.Errorf("inbox lacks %q:\n%s", want, out)
		}
	}
	if _, path, ok := strings.Cut(out, "file: "); !ok {
		t.Errorf("no file: %s", out)
	} else if path, _, _ = strings.Cut(path, "\n"); path != "" {
		if data, err := os.ReadFile(path); err != nil || string(data) != "openapi: 3.1.0" {
			t.Errorf("the file: %q, %v", data, err)
		}
	}
	must(t, "tell", "api", "An answer.")

	// Two more renames while the waiter of an idle agent runs; it was started with the old $STY.
	oFor, oPoll, oIdle, oAlive := talk.WaitFor, talk.WaitPoll, talk.IdlePoll, talk.AliveCheck
	t.Cleanup(func() { talk.WaitFor, talk.WaitPoll, talk.IdlePoll, talk.AliveCheck = oFor, oPoll, oIdle, oAlive })
	talk.WaitFor, talk.WaitPoll, talk.IdlePoll, talk.AliveCheck =
		20*time.Second, 20*time.Millisecond, 20*time.Millisecond, 50*time.Millisecond
	var nudge bytes.Buffer
	code := make(chan int, 1)
	go func() { code <- mailHook("wake", strings.NewReader(""), io.Discard, &nudge) }()
	time.Sleep(200 * time.Millisecond)
	rename("web", "third")
	time.Sleep(300 * time.Millisecond)
	rename("web", "web") // back to the first name
	time.Sleep(300 * time.Millisecond)
	select {
	case c := <-code:
		t.Fatalf("the waiter ended with %d", c)
	default:
	}
	store, err := talkStore()
	if err != nil {
		t.Fatal(err)
	}
	teams, err := loadTeams()
	if err != nil {
		t.Fatal(err)
	}
	if !teams.Has("shop", ids["web"]) || teams.Has("shop", web) || len(teams.Teams[0].Members) != 2 {
		t.Errorf("teams: %+v", teams)
	}
	if _, err := store.Send(teams, ids["api"], "web", "Wake up.", talk.SendOptions{}); err != nil {
		t.Fatal(err)
	}
	if c := <-code; c != 2 || !strings.Contains(nudge.String(), "1 unread") {
		t.Errorf("waiter: %d %q", c, nudge.String())
	}

	// The sender is renamed while its message waits: the message still wakes the receiver, whose
	// agent answers to the ID the message names.
	msg, err := store.Send(teams, ids["api"], "web", "And again.", talk.SendOptions{})
	if err != nil {
		t.Fatal(err)
	}
	api := rename("api", "gateway")
	must(t, "team", "list")
	nudge.Reset()
	if c := mailHook("wake", strings.NewReader(""), io.Discard, &nudge); c != 2 {
		t.Errorf("waiter for a renamed sender: %d %q", c, nudge.String())
	}
	tools := &talkmcp.Tools{Self: ids["web"], Host: host.NewLocal(), Store: store, Teams: loadTeams}
	call := func(name, args string) (string, error) {
		for _, tool := range tools.Server("test").Tools {
			if tool.Name == name {
				res, err := tool.Handler(context.Background(), json.RawMessage(args))
				return res.Text, err
			}
		}
		return "", errors.New("no such tool")
	}
	for _, args := range []string{
		`{"to":"` + ids["api"] + `","text":"To the old ID.","reply_to":"` + msg.ID + `"}`,
		`{"to":"gateway","text":"To the new name."}`,
	} {
		if out, err := call("send_message", args); err != nil || !strings.Contains(out, api) {
			t.Errorf("send_message %s: %q, %v", args, out, err)
		}
	}
	if out, err := call("list_agents", `{}`); err != nil || !strings.Contains(out, "in session "+ids["web"]) ||
		!strings.Contains(out, "Your teams: shop.") || !strings.Contains(out, api) {
		t.Errorf("list_agents: %q, %v", out, err)
	}

	// A rename while a colleague waits for the agent is not its end.
	must(t, "notify", "--session", api, "--status", "working", "busy")
	done := make(chan string, 1)
	tools.Poll = 50 * time.Millisecond
	go func() {
		out, err := call("wait_for_agent", `{"session":"gateway","timeout_seconds":20}`)
		done <- fmt.Sprint(out, err)
	}()
	time.Sleep(300 * time.Millisecond)
	rename("api", "api")
	time.Sleep(300 * time.Millisecond)
	must(t, "notify", "--session", ids["api"], "--status", "idle", "finished")
	if out := <-done; !strings.Contains(out, "is idle now") {
		t.Errorf("wait_for_agent: %s", out)
	}
}
