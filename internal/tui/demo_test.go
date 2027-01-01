//go:build demo

// The animated demo and the still pictures in the README are rendered from the real view of the
// overview, driven through a scripted session with fake hosts. Regenerate them with
//
//	go test -tags demo ./internal/tui -run 'TestDemo|TestScreenshots' -count=1
//
// which writes docs/images/demo.svg, chat-demo.svg, overview.svg, guest.svg and chat.svg.
// scripts/chat-demo-gif.sh also makes docs/images/chat-demo.gif from the frames of the chat
// demo, for places that change SVGs on upload. With DEMO_DEBUG=1, TestDemo logs
// the selected session and the footer of every frame; with DEMO_FRAMES=DIR, it also writes every
// frame as a picture of its own into DIR, to look at one scene.
package tui

import (
	"crypto/ed25519"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/bubbles/cursor"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
	"golang.org/x/crypto/ssh"

	"github.com/jagottsicher/switchboard/internal/answer"
	"github.com/jagottsicher/switchboard/internal/chat"
	"github.com/jagottsicher/switchboard/internal/config"
	"github.com/jagottsicher/switchboard/internal/detect"
	"github.com/jagottsicher/switchboard/internal/gitinfo"
	"github.com/jagottsicher/switchboard/internal/guests"
	"github.com/jagottsicher/switchboard/internal/host"
	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/sessions"
	"github.com/jagottsicher/switchboard/internal/state"
	"github.com/jagottsicher/switchboard/internal/talk"
	"github.com/jagottsicher/switchboard/internal/tmux"
)

// The still pictures in the README are this many characters wide and high; the animation is
// as large as a full-screen terminal.
const (
	demoCols = 120
	demoRows = 34
	animCols = 236
	animRows = 57
	// On a phone the text of those would be too small to read. There the README shows the overview as it
	// is in a narrow terminal.
	phoneCols = 54
	phoneRows = 40
)

// demoNow is the time of day the overview of the demo shows in the history and the messages,
// so that the pictures do not change from run to run.
var demoNow = time.Date(2026, 12, 4, 14, 20, 0, 0, time.Local)

// hms is a time on the day of the demo.
func hms(h, m, s int) time.Time { return time.Date(2026, 12, 4, h, m, s, 0, time.Local) }

// demoWorld is what the fake hosts report.
type demoWorld struct {
	hosts   *fakes                     // answer for the hosts of the overview
	infos   map[string][]sessions.Info // by host
	screens map[string][]string        // by session key
	history map[string][]state.Event   // by session key
	dialogs map[string]answer.Dialog   // by session key
	talk    map[string][]talk.LogEntry // by session key
}

func demoKey(h, id string) string {
	if h == "" {
		return id
	}
	return h + ":" + id
}

// set replaces the session with the key of s.
func (w *demoWorld) set(s sessions.Info) {
	for i, o := range w.infos[s.Host] {
		if o.ID == s.ID {
			w.infos[s.Host][i] = s
			return
		}
	}
	w.infos[s.Host] = append(w.infos[s.Host], s)
}

func (w *demoWorld) get(h, id string) sessions.Info {
	for _, o := range w.infos[h] {
		if o.ID == id {
			return o
		}
	}
	return sessions.Info{}
}

// demoSetup fills three fake hosts with the herd of agents of a developer who works on a
// handful of services at once, for a terminal of cols×rows, and returns what the hosts report,
// so that the test can change it while it runs.
func demoSetup(t *testing.T, cols, rows int) *demoWorld {
	f := setup(t)
	lipgloss.SetColorProfile(termenv.ANSI256)
	t.Cleanup(func() { lipgloss.SetColorProfile(termenv.Ascii) })
	saved := []func(){}
	keep := func(restore func()) { saved = append(saved, restore) }
	{
		i, j, k := talkLines, onlineGuests, loadOverviewTeams
		keep(func() { talkLines, onlineGuests, loadOverviewTeams = i, j, k })
	}
	// Teams of the demo, never those of whoever draws the pictures.
	loadOverviewTeams = func() (*talk.Teams, error) {
		return &talk.Teams{Teams: []talk.Team{
			{Name: "payments", Members: []string{"billing-api", "payment-gateway", "web-frontend"}, Allow: "talk"},
			{Name: "platform", Members: []string{"k8s-operator", "grpc-gateway"}, Allow: "talk"},
		}}, nil
	}
	t.Cleanup(func() {
		for _, r := range saved {
			r()
		}
	})

	home, _ := os.UserHomeDir()
	ts := time.Now()
	w := &demoWorld{
		hosts: f,
		infos: map[string][]sessions.Info{}, screens: demoScreens(cols, rows),
		history: map[string][]state.Event{}, dialogs: map[string]answer.Dialog{}, talk: map[string][]talk.LogEntry{},
	}
	mk := func(host, id string, st state.Status, dir string, age time.Duration) sessions.Info {
		return sessions.Info{
			Session: screen.Session{ID: id, State: screen.StateDetached},
			Host:    host,
			Agent:   &state.Record{Agent: true, Status: st, Cwd: home + dir, Window: "0", UpdatedAt: ts.Add(-age)},
			Status:  st,
		}
	}
	waiting := func(i sessions.Info, question string, options ...string) sessions.Info {
		i.Message, i.Agent.Message = question, question
		i.Detected = &detect.Result{Status: state.StatusWaiting, Question: question, Options: options}
		w.dialogs[i.Key()] = answer.Dialog{Question: question, Options: options, Fingerprint: "fp-" + i.ID}
		return i
	}
	limits := func(i sessions.Info, five, week float64) sessions.Info {
		i.Agent.Limits = []state.Limit{{Window: "5h", UsedPercent: five, ResetsAt: ts.Add(2 * time.Hour)},
			{Window: "7d", UsedPercent: week, ResetsAt: ts.Add(72 * time.Hour)}}
		return i
	}

	// git gives a session the state of its working tree. billing-api and payment-gateway are two
	// clones of the same repository whose agents both changed Money.java.
	git := func(i sessions.Info, repo, branch string, ahead, behind, staged, modified, untracked int, files ...string) sessions.Info {
		i.Git = &gitinfo.Info{Branch: branch, Commit: "3f9c2e1", Upstream: "origin/" + branch, Ahead: ahead, Behind: behind,
			Staged: staged, Modified: modified, Untracked: untracked, Repo: "github.com/acme/" + repo, Root: i.Agent.Cwd, Files: files}
		return i
	}
	money := "src/main/java/com/acme/payments/Money.java"

	billing := limits(waiting(mk("", "41207.billing-api", state.StatusWaiting, "/src/billing-api", 4*time.Second),
		"Do you want to proceed?", "Yes", "Yes, and don't ask again for ./mvnw commands in ~/src/billing-api", "No"), 84.2, 61.5)
	billing = git(billing, "payments", "feature/rounding", 2, 0, 0, 3, 0, money, "src/main/java/com/acme/billing/Invoice.java")
	batch := git(mk("", "49876.spring-batch", state.StatusIdle, "/src/spring-batch", 17*time.Minute),
		"spring-batch", "perf/chunk-size", 0, 4, 0, 1, 0, "src/main/resources/application.yml")
	batch.State = screen.StateAttached
	w.infos[""] = []sessions.Info{
		billing,
		git(limits(mk("", "52310.payment-gateway", state.StatusWorking, "/src/payment-gateway", 12*time.Second), 84.2, 61.5),
			"payments", "feature/idempotency", 1, 0, 0, 2, 1, money, "src/main/java/com/acme/gateway/IdempotencyKey.java"),
		git(limits(mk("", "52977.k8s-operator", state.StatusWorking, "/src/k8s-operator", 31*time.Second), 84.2, 61.5),
			"k8s-operator", "feature/backup-retry", 0, 0, 0, 1, 0, "controllers/backup_controller.go"),
		git(limits(mk("", "53311.web-frontend", state.StatusWorking, "/src/web-frontend", 6*time.Second), 84.2, 61.5),
			"web-frontend", "feature/checkout-retry", 3, 0, 1, 2, 0, "src/checkout/retry.ts"),
		git(limits(mk("", "53001.grpc-gateway", state.StatusIdle, "/src/grpc-gateway", 50*time.Minute), 84.2, 61.5),
			"grpc-gateway", "main", 0, 0, 0, 0, 0),
		batch,
		{Session: screen.Session{ID: "40011.notes", State: screen.StateDetached}},
	}
	w.infos["agents"] = []sessions.Info{
		git(limits(waiting(mk("agents", "8812.inventory-svc", state.StatusWaiting, "/src/inventory-svc", 52*time.Second),
			"Do you want to create ReorderPolicy.java?", "Yes", "No"), 37.0, 22.4),
			"inventory-svc", "feature/reorder", 1, 0, 0, 4, 2, "src/main/java/com/acme/inventory/Stock.java"),
		git(limits(mk("agents", "9120.legacy-erp", state.StatusWorking, "/work/legacy-erp", 8*time.Second), 37.0, 22.4),
			"legacy-erp", "migrate/invoices", 5, 2, 0, 7, 0, "src/invoices/posting.cbl"),
		git(limits(mk("agents", "9177.db-migrations", state.StatusIdle, "/work/db-migrations", 9*time.Minute), 37.0, 22.4),
			"db-migrations", "main", 0, 0, 0, 0, 1, "V42__reorder_policy.sql"),
	}
	w.infos["gpu"] = []sessions.Info{
		git(waiting(mk("gpu", "3342.eval-harness", state.StatusWaiting, "/ml/eval", 95*time.Second),
			"Which metric should decide whether the new ranker is released?", "NDCG@10", "MRR", "Recall@50", "Type something."),
			"eval", "main", 0, 0, 0, 1, 0, "metrics.py"),
		git(mk("gpu", "3301.ranker-train", state.StatusWorking, "/ml/ranker", 2*time.Second),
			"ranker", "exp/listwise", 12, 0, 0, 1, 0, "train.py"),
	}

	// Some of the agents run in tmux.
	for _, list := range w.infos {
		for i := range list {
			if at, ok := map[string]string{"52310.payment-gateway": "work:1.0", "52977.k8s-operator": "work:2.0", "53311.web-frontend": "work:2.1",
				"8812.inventory-svc": "main:0.0", "3301.ranker-train": "ml:3.0"}[list[i].ID]; ok {
				list[i].Backend, list[i].Where = tmux.Backend, at
			}
		}
	}

	turn := func(start time.Time, steps ...any) []state.Event {
		evs := []state.Event{{Time: start, Event: "UserPromptSubmit", Status: "working"}}
		at := start
		for i := 0; i+1 < len(steps); i += 2 {
			at = at.Add(steps[i].(time.Duration))
			switch name := steps[i+1].(string); name {
			case "ask":
				evs = append(evs, state.Event{Time: at, Event: "PermissionRequest", ToolName: "Bash", Status: "waiting"})
			case "ok":
				evs = append(evs, state.Event{Time: at, Event: "PostToolUse", Status: "working"})
			case "stop":
				evs = append(evs, state.Event{Time: at, Event: "Stop", Status: "idle"})
			default:
				evs = append(evs, state.Event{Time: at, Event: "PreToolUse", ToolName: name, Status: "working"})
			}
		}
		return evs
	}
	sec := time.Second
	var day []state.Event
	day = append(day, turn(hms(9, 2, 10), 6*sec, "Read", 20*sec, "Grep", 95*sec, "Edit", 140*sec, "Bash", 470*sec, "stop")...)
	day = append(day, turn(hms(10, 31, 5), 9*sec, "Read", 44*sec, "Edit", 71*sec, "ask", 132*sec, "ok", 2*sec, "Bash", 378*sec, "stop")...)
	day = append(day, turn(hms(11, 50, 0), 5*sec, "Read", 38*sec, "Edit", 25*sec, "Edit", 61*sec, "Edit", 90*sec, "Bash", 753*sec, "stop")...)
	day = append(day, turn(hms(13, 20, 0), 4*sec, "Read", 27*sec, "Edit", 31*sec, "ask", 38*sec, "ok", sec, "Bash",
		34*sec, "Write", 155*sec, "Write", 142*sec, "Bash", 51*sec, "Bash", 83*sec, "stop")...)
	w.history["53001.grpc-gateway"] = day
	party := func(name string) talk.Party { return talk.Party{Session: name, Name: name} }
	conversation := []talk.LogEntry{
		{Time: hms(9, 41, 20), Event: "message", From: party("grpc-gateway"), To: party("web-frontend"),
			Detail: "The gateway answers /healthz with the status of every backend now, if the status page wants it."},
		{Time: hms(9, 42, 2), Event: "read", To: party("web-frontend"), Detail: "1 message"},
		{Time: hms(9, 44, 15), Event: "message", From: party("web-frontend"), To: party("grpc-gateway"),
			Detail: "Yes, please keep the field names backend and status; the status page shows them as they are."},
		{Time: hms(9, 44, 16), Event: "wake", To: party("grpc-gateway"), Detail: "it was idle"},
		{Time: hms(11, 12, 40), Event: "message", From: party("billing-api"), To: party("web-frontend"),
			Detail: "Invoices have a pdf_url now; it expires after 15 minutes, so fetch it right before the download."},
		{Time: hms(11, 13, 5), Event: "read", To: party("web-frontend"), Detail: "1 message"},
		{Time: hms(11, 20, 51), Event: "message", From: party("web-frontend"), To: party("billing-api"),
			Detail: "Thanks, the download button asks for a fresh pdf_url on every click now."},
		{Time: hms(14, 3, 12), Event: "message", From: party("payment-gateway"), To: party("web-frontend"),
			Detail: "POST /payments takes an Idempotency-Key header now; a repeat with the same key returns the first response."},
		{Time: hms(14, 3, 40), Event: "read", To: party("web-frontend"), Detail: "1 message"},
		{Time: hms(14, 4, 5), Event: "message", From: party("web-frontend"), To: party("payment-gateway"),
			Detail: "Does a retry with the same key and a different amount return 409 or 422?"},
		{Time: hms(14, 4, 6), Event: "wake", To: party("payment-gateway"), Detail: "it was idle"},
		{Time: hms(14, 4, 51), Event: "message", From: party("payment-gateway"), To: party("web-frontend"),
			Detail: "422 with the code idempotency_mismatch; it is in the OpenAPI spec now.", Files: 1},
		{Time: hms(14, 5, 2), Event: "read", To: party("web-frontend"), Detail: "1 message"},
	}
	w.talk["53311.web-frontend"] = conversation
	w.talk["52310.payment-gateway"] = conversation

	// The fake hosts, and the clock of the overview.
	origNow := now
	keep(func() { now = origNow })
	now = func() time.Time { return demoNow }
	f.list = func(h string) (sessions.Listing, error) {
		return sessions.Listing{Sessions: w.infos[h]}, nil
	}
	f.hardcopy = func(h, id string, _ int) ([]string, error) {
		var out []string
		for _, l := range w.screens[demoKey(h, id)] {
			out = append(out, ansi.Strip(l))
		}
		return out, nil
	}
	// The colored screen, as the hidden display of the real overview reads it.
	f.snapshot = func(h, id string, _ int) ([]string, error) {
		return colorize(w.screens[demoKey(h, id)]), nil
	}
	f.history = func(h, id string) ([]state.Event, error) { return w.history[demoKey(h, id)], nil }
	talkLines = func(h, id string) ([]string, error) { return formatTalk(w.talk[demoKey(h, id)]), nil }
	onlineGuests = func() []guests.Presence {
		return []guests.Presence{{Guest: "anna", Session: "payment-gateway"}}
	}
	f.readDialog = func(h, id string, _ int) (answer.Dialog, error) { return w.dialogs[demoKey(h, id)], nil }
	working := func(h, id string, screen []string) {
		s := w.get(h, id)
		s.Status, s.Agent.Status, s.Message, s.Agent.Message, s.Detected = state.StatusWorking, state.StatusWorking, "", "", nil
		s.Agent.UpdatedAt = time.Now()
		w.set(s)
		w.screens[demoKey(h, id)] = screen
	}
	f.sendChoice = func(h, id string, _, n int, _, _ string) error {
		if demoKey(h, id) == "agents:8812.inventory-svc" {
			working(h, id, term{cols, rows, "~/src/inventory-svc", "feature/reorder"}.busy(
				"Running the reorder tests… (12s · ↓ 2.2k tokens · esc to interrupt)",
				append(inventoryWork(),
					tool("Write", "src/main/java/shop/stock/ReorderPolicy.java", "Wrote 14 lines to src/main/java/shop/stock/ReorderPolicy.java"),
					edit("src/main/java/shop/stock/StockService.java", "Updated src/main/java/shop/stock/StockService.java with 3 additions",
						d(77, " ", "stock.reserve(sku, quantity);"),
						d(78, "+", "policies.find(sku)"),
						d(79, "+", "        .filter(p -> p.due(stock.onHand(sku)))"),
						d(80, "+", "        .ifPresent(p -> supplier.order(sku, p.batch()));")),
					tool("Bash", "./gradlew test --tests '*Reorder*'", "Running…"))...))
		}
		return nil
	}
	f.sendText = func(h, id string, _, n int, label, _, text string) error {
		switch demoKey(h, id) {
		case "gpu:3342.eval-harness":
			working(h, id, term{cols, rows, "~/ml/eval", "main"}.busy(
				"Bootstrapping confidence intervals… (22s · ↓ 1.1k tokens · esc to interrupt)",
				append(evalWork(),
					tool("AskUserQuestion", "Which metric should decide whether the new ranker is released?", "· Release gate → "+text),
					say("NDCG@10 decides, and the report shows MRR next to it with a confidence interval, so that a",
						"drop in MRR stays visible."),
					edit("eval/gate.py", "Updated eval/gate.py with 2 additions and 1 removal",
						d(33, "-", "GATE = [\"ndcg@10\", \"mrr\", \"recall@50\"]"),
						d(33, "+", "GATE = \"ndcg@10\""),
						d(34, "+", "REPORT = [\"ndcg@10\", \"mrr\"]")),
					tool("Bash", "python -m eval.gate --baseline prod --candidate listwise-0.9", "Running…"))...))
		case "41207.billing-api":
			working(h, id, term{cols, rows, "~/src/billing-api", "feature/rounding"}.busy(
				"Testing… (18s · ↓ 1.9k tokens · esc to interrupt)",
				append(billingWork(),
					tool("Bash", "./mvnw -q verify -pl billing-core", "Rejected"),
					you(text),
					say("Understood: only the unit tests, and verify stays with the CI that has the staging database."),
					tool("Bash", "./mvnw -q test -pl billing-core,billing-pdf", "Running…"))...))
		}
		return nil
	}
	f.stuff = func(h, id string, _ int, text string, _ bool) error {
		switch demoKey(h, id) {
		case "53001.grpc-gateway":
			working(h, id, term{cols, rows, "~/src/grpc-gateway", "main"}.busy(
				"Adding deadlines… (9s · ↓ 640 tokens · esc to interrupt)",
				append(grpcWork(),
					you(text),
					todos("◼ Find the streaming RPCs and how their contexts are created",
						"☐ Add a deadline per RPC, configurable in gateway.yaml",
						"☐ Test that a stream ends with DEADLINE_EXCEEDED"),
					tool("Grep", "pattern: \"returns \\\\(stream\", path: \"proto\"", "Found 4 files"))...))
		case "53120.invoice-service-agent":
			working(h, id, newAgent(cols, rows, text))
		}
		return nil
	}
	f.toggleMouse = func(string, string, int) (bool, error) { return false, nil }
	f.completeDir = func(_, prefix string) ([]string, error) {
		if strings.HasSuffix(prefix, "inv") {
			return []string{prefix + "oice-service/"}, nil
		}
		return nil, nil
	}
	f.start = func(h, dir, command string, _ host.Size) (screen.Session, error) {
		s := mk("", "53120.invoice-service-agent", state.StatusIdle, "/src/invoice-service", 0)
		s.Backend, s.Where = tmux.Backend, "invoice-service-agent:0.0"
		w.set(s)
		w.screens["53120.invoice-service-agent"] = newAgent(cols, rows, "")
		return s.Session, nil
	}
	return w
}

// demoModel is the owner's overview of the demo's hosts in a terminal of cols×rows.
func demoModel(t *testing.T, cols, rows int) Model {
	m, _ := update(t, New("", "agents", "gpu"), tea.WindowSizeMsg{Width: cols, Height: rows})
	// A cursor that does not blink, so that typing takes no time.
	m.input.Cursor.SetMode(cursor.CursorStatic)
	m.start.dir = "/home/dev/src"
	m.start.command = "agent"
	m.start.profiles = []config.Profile{
		{Name: "new", Command: "agent"},
		{Name: "resume", Command: "agent --resume"},
		{Name: "new proxied", Command: "agent", Env: map[string]string{"AGENT_BASE_URL": "http://127.0.0.1:8787"}},
	}
	// Both are installed everywhere. Nothing is remembered.
	origPlaces, origSave := startPlaces, saveStartPlace
	t.Cleanup(func() { startPlaces, saveStartPlace = origPlaces, origSave })
	startPlaces = func() map[string]string { return nil }
	saveStartPlace = func(string, string) {}
	m.start.options = map[string]host.StartOptions{}
	for _, h := range []string{"", "agents", "gpu"} {
		m.start.options[h] = host.StartOptions{In: host.InScreen, Places: []string{host.InTmux, host.InScreen}}
	}
	demoChat(t, &m)
	settleDemo(t, &m, m.onlineCmd()) // the teams, which the list is sorted by
	return m
}

// demoChat gives the owner dev a chat with the guests anna and bob, who already wrote about
// billing-api, with times that do not change from run to run.
func demoChat(t *testing.T, m *Model) {
	t.Helper()
	orig := chatGuestNames
	chatGuestNames = func() []string { return []string{"anna", "bob"} }
	t.Cleanup(func() { chatGuestNames = orig })
	store, err := chat.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	at := hms(10, 41, 0)
	store.SetClock(func() time.Time { at = at.Add(40 * time.Second); return at })
	room := chat.SessionRoom("41207.billing-api")
	store.Post(room, "anna", chat.RoleGuest, "the staging database is down until 3, so verify will fail")
	store.Post(room, "bob", chat.RoleGuest, "I am on the changelog for billing-api")
	m.SetChat(store, "dev", chat.RoleOwner, "")
	settleDemo(t, m, m.chatLoad(true))
}

func TestDemo(t *testing.T) {
	w := demoSetup(t, animCols, animRows)
	m := demoModel(t, animCols, animRows)
	var frames []frame
	snap := func(d time.Duration) { frames = append(frames, frame{m.View(), d}) }
	press := func(k string, d time.Duration) {
		var msg tea.KeyMsg
		switch k {
		case "tab":
			msg = tea.KeyMsg{Type: tea.KeyTab}
		case "enter":
			msg = tea.KeyMsg{Type: tea.KeyEnter}
		case "esc":
			msg = tea.KeyMsg{Type: tea.KeyEsc}
		case "down":
			msg = tea.KeyMsg{Type: tea.KeyDown}
		case "up":
			msg = tea.KeyMsg{Type: tea.KeyUp}
		default:
			msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
		}
		var cmd tea.Cmd
		m, cmd = update(t, m, msg)
		settleDemo(t, &m, cmd)
		snap(d)
	}
	// typing types a few words per frame, as a fast typist would.
	typing := func(text string, last time.Duration) {
		words := strings.SplitAfter(text, " ")
		for i := 0; i < len(words); i += 3 {
			for _, r := range strings.Join(words[i:min(i+3, len(words))], "") {
				var cmd tea.Cmd
				m, cmd = update(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
				settleDemo(t, &m, cmd)
			}
			snap(250 * time.Millisecond)
		}
		frames[len(frames)-1].dur = last
	}
	// goTo moves the selection to a session with the arrow keys.
	goTo := func(key string, d time.Duration) {
		for range len(m.visible) {
			s, _ := m.current()
			if s.Key() == key {
				break
			}
			idx := -1
			for i, v := range m.visible {
				if v.Key() == key {
					idx = i
				}
			}
			if idx < 0 {
				t.Fatalf("%s is not in the list", key)
			}
			if idx > m.cursor {
				press("down", 150*time.Millisecond)
			} else {
				press("up", 150*time.Millisecond)
			}
		}
		if s, _ := m.current(); s.Key() != key {
			t.Fatalf("selected %s, want %s", s.Key(), key)
		}
		frames[len(frames)-1].dur = d
	}
	// later lets time pass: the hosts report what changed and the overview reads the screen again.
	later := func(d time.Duration) {
		settleDemo(t, &m, m.refreshAll())
		settleDemo(t, &m, m.startPeek())
		snap(d)
	}

	settleDemo(t, &m, m.refreshAll())
	settleDemo(t, &m, m.onlineCmd())
	settleDemo(t, &m, m.chatLoad(false))
	settleDemo(t, &m, m.startPeek())
	snap(4 * time.Second)

	// Three agents wait. tab goes from one to the next; a digit answers the dialog.
	press("tab", 3*time.Second)
	press("1", 1500*time.Millisecond)
	press("y", 2500*time.Millisecond)
	goTo("gpu:3342.eval-harness", 3*time.Second)
	press("4", 1200*time.Millisecond)
	press("y", 700*time.Millisecond)
	typing("NDCG@10, and report MRR next to it", time.Second)
	press("enter", 2500*time.Millisecond)
	goTo("41207.billing-api", 2*time.Second)
	press("3", 1200*time.Millisecond)
	press("t", 700*time.Millisecond)
	typing("run only the unit tests, verify needs the staging database", time.Second)
	press("enter", 2500*time.Millisecond)

	// The guests wrote about this session: the chat opens beside its screen.
	press("c", 2500*time.Millisecond)
	typing("thanks anna, it runs only the unit tests now", time.Second)
	press("enter", 3*time.Second)
	press("esc", 800*time.Millisecond)
	press("esc", 1500*time.Millisecond)

	// The agents at work.
	goTo("52310.payment-gateway", 2500*time.Millisecond)
	w.screens["52310.payment-gateway"] = paymentDone(animCols, animRows)
	later(3 * time.Second)
	goTo("53311.web-frontend", 2500*time.Millisecond)
	press("m", 4500*time.Millisecond)
	press("m", 1500*time.Millisecond)

	// The history of an agent that has finished shows how its day went; then it gets its next task.
	goTo("53001.grpc-gateway", 3*time.Second)
	press("h", 3500*time.Millisecond)
	press("h", 800*time.Millisecond)
	press("s", 700*time.Millisecond)
	typing("add deadlines to the streaming RPCs and a test for the timeout", time.Second)
	press("enter", 2500*time.Millisecond)

	// Only the sessions on the GPU machine.
	press("/", 600*time.Millisecond)
	typing("gpu", 800*time.Millisecond)
	press("enter", 1200*time.Millisecond)
	goTo("gpu:3301.ranker-train", 3500*time.Millisecond)
	press("esc", 1500*time.Millisecond)

	// A remote agent and a plain shell.
	goTo("agents:9120.legacy-erp", 2500*time.Millisecond)
	press("M", 2*time.Second)
	goTo("40011.notes", 3*time.Second)

	// A new agent, started through a proxy profile, gets its first task.
	press("n", 900*time.Millisecond)
	typing("inv", 600*time.Millisecond)
	press("tab", 1200*time.Millisecond)
	press("enter", 1500*time.Millisecond)
	press("down", 900*time.Millisecond)
	press("down", 2*time.Second)
	press("enter", 2*time.Second)
	press("s", 700*time.Millisecond)
	typing("scaffold invoice-service like billing-api: Spring Boot, Maven, the same layout and CI", time.Second)
	press("enter", 3500*time.Millisecond)
	press("g", 4*time.Second)

	for i, f := range frames {
		v := ansi.Strip(f.view)
		if os.Getenv("DEMO_DEBUG") != "" {
			ls := strings.Split(v, "\n")
			sel := ""
			for _, l := range ls {
				if strings.HasPrefix(l, "›") {
					sel = l
				}
			}
			t.Logf("%3d %-60.60s | %s", i, sel, ls[len(ls)-1])
		}
		for _, bad := range []string{" failed: ", "unknown host", "Reading the screen", "Reading the history", "Reading the messages",
			"cannot be read", "No agent is waiting", "Nothing sent"} {
			if strings.Contains(v, bad) {
				t.Fatalf("frame %d shows %q:\n%s", i, bad, v)
			}
		}
	}
	svg := renderSVG(frames, "switchboard overview demo", animCols, animRows)
	path := filepath.Join("..", "..", "docs", "images", "demo.svg")
	if err := os.WriteFile(path, []byte(svg), 0o644); err != nil {
		t.Fatal(err)
	}
	if dir := os.Getenv("DEMO_FRAMES"); dir != "" {
		for i, f := range frames {
			name := filepath.Join(dir, fmt.Sprintf("frame-%03d.svg", i))
			if err := os.WriteFile(name, []byte(renderSVG([]frame{f}, "frame", animCols, animRows)), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	t.Logf("wrote %s: %d frames, %d bytes", path, len(frames), len(svg))
}

// settleDemo runs cmd and every command that follows from it on m, the way the real program
// would, but without the ticks that keep it refreshing.
func settleDemo(t *testing.T, m *Model, cmd tea.Cmd) {
	if cmd == nil {
		return
	}
	switch msg := cmd().(type) {
	case nil, tea.QuitMsg:
	case tea.BatchMsg:
		for _, c := range msg {
			settleDemo(t, m, c)
		}
	default:
		var next tea.Cmd
		*m, next = update(t, *m, msg)
		settleDemo(t, m, next)
	}
}

// TestScreenshots renders the still pictures of the README from the real view: the owner's
// overview and a guest's.
func TestScreenshots(t *testing.T) {
	write := func(name, title string, m Model) {
		t.Helper()
		svg := renderSVG([]frame{{m.View(), time.Second}}, title, demoCols, demoRows)
		path := filepath.Join("..", "..", "docs", "images", name)
		if err := os.WriteFile(path, []byte(svg), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Logf("wrote %s", path)
	}

	t.Run("overview", func(t *testing.T) {
		demoSetup(t, demoCols, demoRows)
		m := demoModel(t, demoCols, demoRows)
		settleDemo(t, &m, m.refreshAll())
		settleDemo(t, &m, m.onlineCmd())
		settleDemo(t, &m, m.chatLoad(false))
		settleDemo(t, &m, m.startPeek())
		write("overview.svg", "The switchboard overview", m)
	})

	t.Run("chat", func(t *testing.T) {
		demoSetup(t, demoCols, demoRows)
		m := demoModel(t, demoCols, demoRows)
		settleDemo(t, &m, m.refreshAll())
		settleDemo(t, &m, m.onlineCmd())
		settleDemo(t, &m, m.chatLoad(false))
		for range len(m.visible) {
			if s, _ := m.current(); s.Key() == "41207.billing-api" {
				break
			}
			m, _ = update(t, m, tea.KeyMsg{Type: tea.KeyDown})
		}
		settleDemo(t, &m, m.startPeek())
		var cmd tea.Cmd
		m, cmd = update(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("c")})
		settleDemo(t, &m, cmd)
		for _, r := range "thanks, I told it to skip verify" {
			m, _ = update(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		}
		write("chat.svg", "The chat beside the screen of a session", m)
	})

	t.Run("guest", func(t *testing.T) {
		w := demoSetup(t, demoCols, demoRows)
		home, _ := os.UserHomeDir()
		payments := sessions.Info{
			Session: screen.Session{ID: "52310.payments-api", Name: "payments-api", State: screen.StateDetached},
			Agent: &state.Record{Agent: true, Status: state.StatusWaiting, Message: "Do you want to proceed?",
				Cwd: home + "/src/payments-api", Window: "0", UpdatedAt: time.Now().Add(-6 * time.Second)},
			Status: state.StatusWaiting, Message: "Do you want to proceed?",
		}
		options := []string{"Yes", "Yes, and don't ask again for go test commands in ~/src/payments-api", "No"}
		payments.Detected = &detect.Result{Status: state.StatusWaiting, Question: "Do you want to proceed?", Options: options}
		w.infos = map[string][]sessions.Info{"": {payments}}
		w.screens["52310.payments-api"] = term{demoCols, demoRows, "~/src/payments-api", "fix/refunds"}.ask([]string{
			" Bash command",
			"",
			"   go test ./internal/refund/...",
			"   Run the refund tests",
			"",
			" Do you want to proceed?",
			" ❯ 1. Yes",
			"   2. Yes, and don't ask again for go test commands in ~/src/payments-api",
			"   3. No",
		},
			you("Reject refunds with a negative amount and cover it with a test."),
			tool("Read", "internal/refund/handler.go", "Read 96 lines"),
			edit("internal/refund/handler.go", "Updated internal/refund/handler.go with 3 additions",
				d(41, " ", "func (h *Handler) Refund(w http.ResponseWriter, r *http.Request) {"),
				d(42, "+", "	if req.Amount <= 0 {"),
				d(43, "+", "		writeProblem(w, http.StatusUnprocessableEntity, \"amount_not_positive\")"),
				d(44, "+", "		return"),
				d(45, "+", "	}")),
			edit("internal/refund/handler_test.go", "Updated internal/refund/handler_test.go with 21 additions",
				d(88, "+", "func TestRefundRejectsNegativeAmount(t *testing.T) {"),
				d(89, "+", "	res := refund(t, srv, amount(-500))"),
				d(90, "+", "	if res.StatusCode != http.StatusUnprocessableEntity {"),
				d(91, "+", "		t.Fatalf(\"status = %d, want 422\", res.StatusCode)"),
				d(92, "+", "	}"),
				d(93, "+", "}")),
			say("The refund handler now rejects negative amounts. Running the tests."),
		)
		// A fixed key, so that the picture does not change from run to run.
		pub := ed25519.NewKeyFromSeed(make([]byte, ed25519.SeedSize)).Public().(ed25519.PublicKey)
		key, _ := ssh.NewPublicKey(pub)
		dir := t.TempDir()
		path := filepath.Join(dir, "guests.toml")
		if err := guests.Save(path, &guests.File{
			Guests: []guests.Guest{{Name: "anna", Keys: []string{strings.TrimSpace(string(ssh.MarshalAuthorizedKey(key)))}}},
			Shares: []guests.Share{{Session: "payments-api", Guest: "anna", Allow: "send", Tmux: true}},
		}); err != nil {
			t.Fatal(err)
		}
		h := guests.NewHost(fakeHost{f: w.hosts}, guests.NewWatcher(path), guests.OpenLog(dir), "anna", ssh.FingerprintSHA256(key), "10.0.0.5:1")
		m := NewGuest(Guest{Name: "anna", Server: "build-box", Host: h, Report: func(string, bool) {}})
		store, err := chat.Open(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		store.SetClock(func() time.Time { return hms(10, 52, 0) })
		store.Post(chat.SessionRoom("52310.payments-api"), "dev", chat.RoleOwner, "anna, the refund tests are yours today")
		m.SetChat(store, "anna", chat.RoleGuest, "dev")
		m, _ = update(t, m, tea.WindowSizeMsg{Width: demoCols, Height: demoRows})
		settleDemo(t, &m, m.refreshAll())
		settleDemo(t, &m, m.chatLoad(false))
		settleDemo(t, &m, m.startPeek())
		write("guest.svg", "The overview of a guest", m)
	})
}

// TestPhoneDemo renders the overview and the start of the animation for phones.
func TestPhoneDemo(t *testing.T) {
	demoSetup(t, phoneCols, phoneRows)
	m := demoModel(t, phoneCols, phoneRows)
	for _, cmd := range []tea.Cmd{m.refreshAll(), m.onlineCmd(), m.chatLoad(false), m.startPeek()} {
		settleDemo(t, &m, cmd)
	}
	settleDemo(t, &m, m.startPeek())
	frames := []frame{{m.View(), 3 * time.Second}}
	press := func(msg tea.KeyMsg, d time.Duration) {
		var cmd tea.Cmd
		m, cmd = update(t, m, msg)
		settleDemo(t, &m, cmd)
		frames = append(frames, frame{m.View(), d})
	}
	key := func(k string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)} }
	still := frames[0]
	press(tea.KeyMsg{Type: tea.KeyTab}, 2500*time.Millisecond)
	press(key("1"), 1800*time.Millisecond)
	press(key("y"), 2500*time.Millisecond)
	for range len(m.visible) {
		if s, _ := m.current(); s.Key() == "53311.web-frontend" {
			break
		}
		press(tea.KeyMsg{Type: tea.KeyDown}, 250*time.Millisecond)
	}
	frames[len(frames)-1].dur = 2 * time.Second
	press(key("m"), 5*time.Second)
	for i, f := range frames {
		if v := ansi.Strip(f.view); strings.Contains(v, " failed: ") || strings.Contains(v, "Reading the screen") || strings.Contains(v, "Reading the messages") {
			t.Fatalf("frame %d:\n%s", i, v)
		}
	}
	for name, fs := range map[string][]frame{"overview-phone.svg": {still}, "demo-phone.svg": frames} {
		svg := renderSVG(fs, "The Switchboard overview in a narrow terminal", phoneCols, phoneRows)
		if err := os.WriteFile(filepath.Join("..", "..", "docs", "images", name), []byte(svg), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if os.Getenv("DEMO_DEBUG") != "" {
		for _, i := range []int{0, 1, 2, len(frames) - 1} {
			t.Logf("frame %d\n%s", i, ansi.Strip(frames[i].view))
		}
	}
}
