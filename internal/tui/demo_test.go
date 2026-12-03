//go:build demo

// The animated demo in the README is rendered from the real view of the overview, driven through
// a scripted session with fake hosts. Regenerate it with
//
//	go test -tags demo ./internal/tui -run TestDemo -count=1
//
// which writes docs/images/demo.svg.
package tui

import (
	"crypto/ed25519"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
	"golang.org/x/crypto/ssh"

	"github.com/jagottsicher/switchboard/internal/answer"
	"github.com/jagottsicher/switchboard/internal/config"
	"github.com/jagottsicher/switchboard/internal/detect"
	"github.com/jagottsicher/switchboard/internal/guests"
	"github.com/jagottsicher/switchboard/internal/host"
	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/sessions"
	"github.com/jagottsicher/switchboard/internal/state"
)

// The animation and the screenshots in the README are this many characters wide and high.
const (
	demoCols = 120
	demoRows = 34
)

// demoWorld is what the fake hosts report.
type demoWorld struct {
	infos   map[string][]sessions.Info // by host
	screens map[string][]string        // by session key
	history map[string][]state.Event   // by session key
}

type frame struct {
	view string
	dur  time.Duration
}

// demoSetup fills the fake hosts with a Java and Go developer's sessions and returns what they
// report, so that the test can change it while it runs.
func demoSetup(t *testing.T) *demoWorld {
	setup(t)
	lipgloss.SetColorProfile(termenv.ANSI256)
	t.Cleanup(func() { lipgloss.SetColorProfile(termenv.Ascii) })

	home, _ := os.UserHomeDir()
	ts := time.Now()
	w := demoWorld{infos: map[string][]sessions.Info{}, screens: map[string][]string{}, history: map[string][]state.Event{}}
	mk := func(host, id string, st state.Status, msg, dir string, age time.Duration) sessions.Info {
		return sessions.Info{
			Session: screen.Session{ID: id, State: screen.StateDetached},
			Host:    host,
			Agent:   &state.Record{Agent: true, Status: st, Message: msg, Cwd: home + dir, Window: "0", UpdatedAt: ts.Add(-age)},
			Status:  st, Message: msg,
		}
	}
	attached := func(i sessions.Info) sessions.Info { i.State = screen.StateAttached; return i }
	billingOptions := []string{"Yes", "Yes, and don't ask again for ./mvnw commands in ~/src/billing-api", "No"}
	billing := mk("", "41207.billing-api", state.StatusWaiting, "Do you want to proceed?", "/src/billing-api", 4*time.Second)
	billing.Detected = &detect.Result{Status: state.StatusWaiting, Question: "Do you want to proceed?", Options: billingOptions}
	billing.Agent.Limits = []state.Limit{{Window: "5h", UsedPercent: 84.2, ResetsAt: ts.Add(2 * time.Hour)}, {Window: "7d", UsedPercent: 61.5, ResetsAt: ts.Add(72 * time.Hour)}}
	inventory := mk("agents", "8812.inventory-svc", state.StatusWaiting, "Do you want to create ReorderPolicy.java?", "/src/inventory-svc", 52*time.Second)
	inventory.Detected = &detect.Result{Status: state.StatusWaiting, Question: "Do you want to create ReorderPolicy.java?", Options: []string{"Yes", "No"}}
	w.infos[""] = []sessions.Info{
		billing,
		mk("", "52310.payment-gateway", state.StatusWorking, "", "/src/payment-gateway", 12*time.Second),
		mk("", "52977.k8s-operator", state.StatusWorking, "", "/src/k8s-operator", 31*time.Second),
		mk("", "53001.grpc-gateway", state.StatusIdle, "", "/src/grpc-gateway", 3*time.Minute),
		attached(mk("", "49876.spring-batch", state.StatusIdle, "", "/src/spring-batch", 17*time.Minute)),
		{Session: screen.Session{ID: "40011.notes", State: screen.StateDetached}},
	}
	w.infos["agents"] = []sessions.Info{
		inventory,
		mk("agents", "9120.legacy-erp", state.StatusWorking, "", "/work/legacy-erp", 8*time.Second),
	}
	w.screens["41207.billing-api"] = []string{
		"❯ Round each line item before summing the invoice total, and add a test for it.",
		"",
		"⏺ Read(src/main/java/billing/InvoiceCalculator.java)",
		"  ⎿  Read 142 lines",
		"",
		"⏺ Update(src/main/java/billing/InvoiceCalculator.java)",
		"  ⎿  Updated src/main/java/billing/InvoiceCalculator.java with 3 additions and 2 removals",
		"",
		"⏺ Update(src/test/java/billing/InvoiceCalculatorTest.java)",
		"  ⎿  Updated src/test/java/billing/InvoiceCalculatorTest.java with 18 additions",
		"",
		"⏺ Bash(./mvnw -q test -pl billing-core)",
		"  ⎿  Tests run: 214, Failures: 0, Errors: 0, Skipped: 2",
		"",
		"⏺ Line items are rounded before they are summed now, and the new test passes.",
		"",
		" Bash command",
		"",
		"   ./mvnw -q verify -pl billing-core",
		"   Build and test the billing module",
		"",
		" Do you want to proceed?",
		" ❯ 1. Yes",
		"   2. Yes, and don't ask again for ./mvnw commands in ~/src/billing-api",
		"   3. No",
	}
	w.screens["agents:8812.inventory-svc"] = []string{
		"⏺ Write(src/main/java/shop/stock/ReorderPolicy.java)",
		"",
		" Create file",
		" src/main/java/shop/stock/ReorderPolicy.java",
		"   1 package shop.stock;",
		"   2 ",
		"   3 public record ReorderPolicy(int minimum, int batch) {}",
		"",
		" Do you want to create ReorderPolicy.java?",
		" ❯ 1. Yes",
		"   2. No",
	}
	at := func(s int) time.Time { return ts.Add(time.Duration(s-1500) * time.Second) }
	w.history["41207.billing-api"] = []state.Event{
		{Time: at(0), Event: "UserPromptSubmit", Status: "working"},
		{Time: at(5), Event: "PreToolUse", ToolName: "Read", Status: "working"},
		{Time: at(9), Event: "PreToolUse", ToolName: "Grep", Status: "working"},
		{Time: at(40), Event: "PreToolUse", ToolName: "Edit", Status: "working"},
		{Time: at(61), Event: "PreToolUse", ToolName: "Edit", Status: "working"},
		{Time: at(95), Event: "PermissionRequest", ToolName: "Bash", Status: "waiting"},
		{Time: at(107), Event: "PostToolUse", Status: "working"},
		{Time: at(108), Event: "PreToolUse", ToolName: "Bash", Status: "working"},
		{Time: at(240), Event: "Stop", Status: "idle"},
		{Time: at(1310), Event: "UserPromptSubmit", Status: "working"},
		{Time: at(1311), Event: "PreToolUse", ToolName: "Read", Status: "working"},
		{Time: at(1330), Event: "PreToolUse", ToolName: "Edit", Status: "working"},
		{Time: at(1380), Event: "PreToolUse", ToolName: "Bash", Status: "working"},
		{Time: at(1496), Event: "PermissionRequest", ToolName: "Bash", Status: "waiting"},
		{Time: at(1501), Event: "PostToolUse", Status: "working"},
	}

	// The fake hosts.
	collect = func(_ registry, h string) ([]sessions.Info, error, error) { return w.infos[h], nil, nil }
	key := func(h, id string) string {
		if h == "" {
			return id
		}
		return h + ":" + id
	}
	hardcopy = func(_ registry, h, id string, _ int) ([]string, error) { return w.screens[key(h, id)], nil }
	// The colored screen, as the hidden display of the real overview reads it.
	snapshot = func(_ registry, h, id string, _ int) ([]string, error) {
		return colorize(w.screens[key(h, id)]), nil
	}
	historyOf = func(_ registry, h, id string) ([]state.Event, error) { return w.history[key(h, id)], nil }
	readDialog = func(_ registry, h, id string, _ int) (answer.Dialog, error) {
		return answer.Dialog{Question: "Do you want to proceed?", Options: billingOptions, Fingerprint: "fp"}, nil
	}
	sendText = func(_ registry, h, id string, _, n int, label, _, text string) error {
		b := mk("", "41207.billing-api", state.StatusWorking, "", "/src/billing-api", time.Second)
		b.Agent.Limits = billing.Agent.Limits
		w.infos[""][0] = b
		w.screens["41207.billing-api"] = []string{
			"   ./mvnw -q verify -pl billing-core",
			"   Build and test the billing module",
			"  ⎿  Rejected",
			"",
			"❯ " + text,
			"",
			"⏺ Understood, only the unit tests then.",
			"",
			"⏺ Bash(./mvnw -q test -pl billing-core)",
			"  ⎿  Running…",
			"",
			"✻ Testing… (esc to interrupt)",
		}
		return nil
	}
	startAgent = func(_ registry, h, dir, command string, _ host.Size) (screen.Session, error) {
		s := mk("", "53120.invoice-service", state.StatusUnknown, "", "/src/invoice-service", 0)
		w.infos[""] = append(w.infos[""], s)
		w.screens["53120.invoice-service"] = []string{"", "  Welcome back!", "", "❯ "}
		return s.Session, nil
	}

	return &w
}

func TestDemo(t *testing.T) {
	demoSetup(t)
	m, _ := update(t, New("", "agents"), tea.WindowSizeMsg{Width: demoCols, Height: demoRows})
	m.startCommand = "agent"
	m.startProfiles = []config.Profile{
		{Command: "agent"},
		{Name: "via proxy", Command: "agent --resume", Env: map[string]string{"AGENT_BASE_URL": "http://127.0.0.1:8787"}},
	}
	var frames []frame
	var settle func(tea.Cmd)
	settle = func(cmd tea.Cmd) {
		if cmd == nil {
			return
		}
		switch msg := cmd().(type) {
		case nil, tea.QuitMsg:
		case tea.BatchMsg:
			for _, c := range msg {
				settle(c)
			}
		default:
			var next tea.Cmd
			m, next = update(t, m, msg)
			settle(next)
		}
	}
	snap := func(d time.Duration) { frames = append(frames, frame{m.View(), d}) }
	press := func(k tea.KeyMsg, d time.Duration) {
		var cmd tea.Cmd
		m, cmd = update(t, m, k)
		settle(cmd)
		snap(d)
	}
	typing := func(text string, d time.Duration) {
		for _, part := range strings.SplitAfter(text, " ") {
			m = typeText(t, m, part)
			snap(d)
		}
	}
	settle(m.refreshAll())
	snap(3500 * time.Millisecond)
	press(tea.KeyMsg{Type: tea.KeyTab}, 2500*time.Millisecond)
	press(tea.KeyMsg{Type: tea.KeyShiftTab}, 1200*time.Millisecond)
	press(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("3")}, 2000*time.Millisecond)
	press(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("t")}, 800*time.Millisecond)
	typing("run only the unit tests", 300*time.Millisecond)
	frames[len(frames)-1].dur = time.Second
	press(tea.KeyMsg{Type: tea.KeyEnter}, 3000*time.Millisecond)
	press(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("h")}, 3500*time.Millisecond)
	press(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("h")}, 600*time.Millisecond)
	press(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("n")}, 900*time.Millisecond)
	typing("invoice-service", 900*time.Millisecond)
	press(tea.KeyMsg{Type: tea.KeyEnter}, 1500*time.Millisecond)
	press(tea.KeyMsg{Type: tea.KeyDown}, 2500*time.Millisecond)
	press(tea.KeyMsg{Type: tea.KeyEnter}, 3500*time.Millisecond)

	svg := renderSVG(frames, "switchboard overview demo")
	path := filepath.Join("..", "..", "docs", "images", "demo.svg")
	if err := os.WriteFile(path, []byte(svg), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("wrote %s: %d frames, %d bytes", path, len(frames), len(svg))
}

// cell is one character of the terminal with its style.
type cell struct {
	r     rune
	fg    string
	bold  bool
	faint bool
}

// parseANSI turns the lines of a view with SGR escape sequences into cells.
func parseANSI(view string) [][]cell {
	var out [][]cell
	for _, line := range strings.Split(view, "\n") {
		var row []cell
		var cur cell
		rs := []rune(line)
		for i := 0; i < len(rs); i++ {
			if rs[i] == 0x1b && i+1 < len(rs) && rs[i+1] == '[' {
				j := i + 2
				for j < len(rs) && (rs[j] < 0x40 || rs[j] > 0x7e) {
					j++
				}
				if j < len(rs) && rs[j] == 'm' {
					applySGR(&cur, string(rs[i+2:j]))
				}
				i = j
				continue
			}
			c := cur
			c.r = rs[i]
			row = append(row, c)
		}
		out = append(out, row)
	}
	return out
}

func applySGR(c *cell, params string) {
	ps := strings.Split(params, ";")
	for i := 0; i < len(ps); i++ {
		switch n, _ := strconv.Atoi(ps[i]); {
		case n == 0:
			*c = cell{}
		case n == 1:
			c.bold = true
		case n == 2:
			c.faint = true
		case n == 22:
			c.bold, c.faint = false, false
		case n == 39:
			c.fg = ""
		case n >= 30 && n <= 37:
			c.fg = xterm(n - 30)
		case n >= 90 && n <= 97:
			c.fg = xterm(n - 90 + 8)
		case n == 38 && i+4 < len(ps) && ps[i+1] == "2":
			r, _ := strconv.Atoi(ps[i+2])
			g, _ := strconv.Atoi(ps[i+3])
			bl, _ := strconv.Atoi(ps[i+4])
			c.fg = fmt.Sprintf("#%02x%02x%02x", r, g, bl)
			i += 4
		case n == 38 && i+2 < len(ps) && ps[i+1] == "5":
			k, _ := strconv.Atoi(ps[i+2])
			c.fg = xterm(k)
			i += 2
		}
	}
}

// xterm returns the color of the 256-color palette as the dark theme of the demo shows it.
func xterm(n int) string {
	base := []string{"#1e1e1e", "#f14c4c", "#23d18b", "#e5e510", "#3b8eea", "#d670d6", "#29b8db", "#e5e5e5",
		"#666666", "#f14c4c", "#23d18b", "#f5f543", "#3b8eea", "#d670d6", "#29b8db", "#ffffff"}
	switch {
	case n < 16:
		return base[n]
	case n < 232:
		n -= 16
		level := func(v int) int {
			if v == 0 {
				return 0
			}
			return 55 + v*40
		}
		return fmt.Sprintf("#%02x%02x%02x", level(n/36), level(n/6%6), level(n%6))
	}
	g := 8 + (n-232)*10
	return fmt.Sprintf("#%02x%02x%02x", g, g, g)
}

func xmlEscape(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(s)
}

// renderSVG writes the frames as an SVG that shows them one after another in a loop; a single
// frame is a still picture.
func renderSVG(frames []frame, title string) string {
	const (
		cw, lh   = 8.4, 18.0
		pad, top = 16.0, 22.0
	)
	width := pad*2 + cw*demoCols
	height := top + lh*demoRows + pad
	var total time.Duration
	for _, f := range frames {
		total += f.dur
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%.0f" height="%.0f" viewBox="0 0 %.0f %.0f">`+"\n", width, height, width, height)
	fmt.Fprintf(&b, "<title>%s</title>\n<style>\n", xmlEscape(title))
	b.WriteString(`text{font-family:ui-monospace,SFMono-Regular,Menlo,Consolas,"DejaVu Sans Mono","Liberation Mono",monospace;font-size:14px;white-space:pre;fill:#d4d4d4}` + "\n")
	b.WriteString(`.b{font-weight:bold}.f{fill-opacity:.55}` + "\n")
	fmt.Fprintf(&b, `.fr{opacity:0;animation-duration:%.1fs;animation-iteration-count:infinite;animation-timing-function:steps(1,end)}`+"\n", total.Seconds())
	var start time.Duration
	for i, f := range frames {
		if len(frames) == 1 {
			break
		}
		a := float64(start) / float64(total) * 100
		e := float64(start+f.dur) / float64(total) * 100
		if i == 0 {
			fmt.Fprintf(&b, "#f%d{animation-name:k%d}@keyframes k%d{0%%{opacity:1}%.3f%%{opacity:0}100%%{opacity:0}}\n", i, i, i, e)
		} else {
			fmt.Fprintf(&b, "#f%d{animation-name:k%d}@keyframes k%d{0%%{opacity:0}%.3f%%{opacity:1}%.3f%%{opacity:0}100%%{opacity:0}}\n", i, i, i, a, e)
		}
		start += f.dur
	}
	b.WriteString("</style>\n")
	fmt.Fprintf(&b, `<rect width="%.0f" height="%.0f" rx="8" fill="#1e1e1e"/>`+"\n", width, height)
	for i, f := range frames {
		if len(frames) == 1 {
			b.WriteString("<g>\n")
		} else {
			fmt.Fprintf(&b, `<g class="fr" id="f%d">`+"\n", i)
		}
		for y, row := range parseANSI(f.view) {
			if len(row) == 0 {
				continue
			}
			fmt.Fprintf(&b, `<text y="%.0f">`, top+lh*float64(y)+lh*0.5)
			// Every word goes to its column, so that the layout does not depend on the width of
			// the font or on how the viewer treats spaces.
			for x := 0; x < len(row); {
				if row[x].r == ' ' {
					x++
					continue
				}
				j := x
				for j < len(row) && row[j].r != ' ' && row[j].fg == row[x].fg && row[j].bold == row[x].bold &&
					row[j].faint == row[x].faint {
					j++
				}
				var word strings.Builder
				for _, c := range row[x:j] {
					word.WriteRune(c.r)
				}
				attrs := []string{fmt.Sprintf(`x="%.1f"`, pad+cw*float64(x))}
				if row[x].fg != "" {
					attrs = append(attrs, fmt.Sprintf(`fill="%s"`, row[x].fg))
				}
				var class []string
				if row[x].bold {
					class = append(class, "b")
				}
				if row[x].faint {
					class = append(class, "f")
				}
				if len(class) > 0 {
					attrs = append(attrs, fmt.Sprintf(`class="%s"`, strings.Join(class, " ")))
				}
				fmt.Fprintf(&b, `<tspan %s>%s</tspan>`, strings.Join(attrs, " "), xmlEscape(word.String()))
				x = j
			}
			b.WriteString("</text>\n")
		}
		b.WriteString("</g>\n")
	}
	b.WriteString("</svg>\n")
	return b.String()
}

// Colors of the agent's screen in the demo, as 256-color SGR sequences.
const (
	sgrReset  = "\x1b[0m"
	sgrDim    = "\x1b[2m"
	sgrBold   = "\x1b[1m"
	sgrDone   = "\x1b[38;5;78m"    // the bullet of a finished tool call
	sgrAccent = "\x1b[1;38;5;174m" // the header of a permission dialog
	sgrChoice = "\x1b[38;5;111m"   // the selected choice
	sgrBusy   = "\x1b[38;5;209m"   // the spinner line while the agent works
	sgrUser   = "\x1b[38;5;246m"   // the prompt mark before what the user typed
)

// colorize adds the colors that a coding agent's terminal shows to the plain lines of a demo
// screen, the way the hidden display of the overview reads them from screen.
func colorize(lines []string) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		t := strings.TrimLeft(l, " ")
		indent := l[:len(l)-len(t)]
		switch {
		case strings.HasPrefix(t, "⏺ ") && strings.Contains(t, "("):
			name, rest, _ := strings.Cut(strings.TrimPrefix(t, "⏺ "), "(")
			out[i] = indent + sgrDone + "⏺" + sgrReset + " " + sgrBold + name + sgrReset + "(" + rest
		case strings.HasPrefix(t, "⏺ "):
			out[i] = indent + "⏺" + " " + strings.TrimPrefix(t, "⏺ ")
		case strings.HasPrefix(t, "⎿"):
			out[i] = indent + sgrDim + t + sgrReset
		case t == "Bash command" || t == "Create file":
			out[i] = indent + sgrAccent + t + sgrReset
		case strings.HasPrefix(t, "Do you want to"):
			out[i] = indent + sgrBold + t + sgrReset
		case strings.HasPrefix(t, "❯ 1."):
			out[i] = indent + sgrChoice + t + sgrReset
		case strings.HasPrefix(t, "❯ "):
			out[i] = indent + sgrUser + "❯" + sgrReset + " " + strings.TrimPrefix(t, "❯ ")
		case strings.HasPrefix(t, "✻ "):
			out[i] = indent + sgrBusy + t + sgrReset
		case strings.HasPrefix(t, "Build and ") || strings.HasPrefix(t, "Run the ") ||
			(len(t) > 2 && t[0] >= '0' && t[0] <= '9' && t[1] == ' '):
			// The description of a command and the line numbers of a file are dim.
			if t[0] >= '0' && t[0] <= '9' {
				out[i] = indent + sgrDim + t[:1] + sgrReset + t[1:]
			} else {
				out[i] = indent + sgrDim + t + sgrReset
			}
		default:
			out[i] = l
		}
	}
	return out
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
		svg := renderSVG([]frame{{m.View(), time.Second}}, title)
		path := filepath.Join("..", "..", "docs", "images", name)
		if err := os.WriteFile(path, []byte(svg), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Logf("wrote %s", path)
	}

	t.Run("overview", func(t *testing.T) {
		demoSetup(t)
		m, _ := update(t, New("", "agents"), tea.WindowSizeMsg{Width: demoCols, Height: demoRows})
		settleDemo(t, &m, m.refreshAll())
		m, _ = update(t, m, onlineMsg{guests: []guests.Presence{{Guest: "anna", Session: "payment-gateway"}}})
		settleDemo(t, &m, m.startPeek())
		write("overview.svg", "The switchboard overview", m)
	})

	t.Run("guest", func(t *testing.T) {
		w := demoSetup(t)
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
		w.screens["52310.payments-api"] = []string{
			"❯ Reject refunds with a negative amount and cover it with a test.",
			"",
			"⏺ Read(internal/refund/handler.go)",
			"  ⎿  Read 96 lines",
			"",
			"⏺ Update(internal/refund/handler.go)",
			"  ⎿  Updated internal/refund/handler.go with 4 additions",
			"",
			"⏺ Update(internal/refund/handler_test.go)",
			"  ⎿  Updated internal/refund/handler_test.go with 21 additions",
			"",
			"⏺ The refund handler now rejects negative amounts. Running the tests.",
			"",
			" Bash command",
			"",
			"   go test ./internal/refund/...",
			"   Run the refund tests",
			"",
			" Do you want to proceed?",
			" ❯ 1. Yes",
			"   2. Yes, and don't ask again for go test commands in ~/src/payments-api",
			"   3. No",
		}
		// A fixed key, so that the picture does not change from run to run.
		pub := ed25519.NewKeyFromSeed(make([]byte, ed25519.SeedSize)).Public().(ed25519.PublicKey)
		key, _ := ssh.NewPublicKey(pub)
		dir := t.TempDir()
		path := filepath.Join(dir, "guests.toml")
		if err := guests.Save(path, &guests.File{
			Guests: []guests.Guest{{Name: "anna", Keys: []string{strings.TrimSpace(string(ssh.MarshalAuthorizedKey(key)))}}},
			Shares: []guests.Share{{Session: "payments-api", Guest: "anna", Allow: "send"}},
		}); err != nil {
			t.Fatal(err)
		}
		h := guests.NewHost(nil, guests.NewWatcher(path), guests.OpenLog(dir), "anna", ssh.FingerprintSHA256(key), "10.0.0.5:1")
		m := NewGuest(Guest{Name: "anna", Server: "build-box", Host: h, Report: func(string, bool) {}})
		m, _ = update(t, m, tea.WindowSizeMsg{Width: demoCols, Height: demoRows})
		settleDemo(t, &m, m.refreshAll())
		settleDemo(t, &m, m.startPeek())
		write("guest.svg", "The overview of a guest", m)
	})
}
