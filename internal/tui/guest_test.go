package tui

import (
	"crypto/ed25519"
	"crypto/rand"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"golang.org/x/crypto/ssh"

	"github.com/jagottsicher/switchboard/internal/guests"
	"github.com/jagottsicher/switchboard/internal/sessions"
	"github.com/jagottsicher/switchboard/internal/state"
)

// guestModel returns the overview of the guest anna, who may view 1.view, send to 2.send and
// attach to 3.attach, with these sessions listed.
func guestModel(t *testing.T) (Model, *[]string) {
	t.Helper()
	m, reports, _ := guestModelWithFile(t)
	return m, reports
}

// guestModelWithFile is guestModel that also returns the path of guests.toml.
func guestModelWithFile(t *testing.T) (Model, *[]string, string) {
	t.Helper()
	f := setup(t)
	pub, _, _ := ed25519.GenerateKey(rand.Reader)
	k, _ := ssh.NewPublicKey(pub)
	line := strings.TrimSpace(string(ssh.MarshalAuthorizedKey(k)))
	dir := t.TempDir()
	path := filepath.Join(dir, "guests.toml")
	err := guests.Save(path, &guests.File{
		Guests: []guests.Guest{{Name: "anna", Keys: []string{line}}},
		Shares: []guests.Share{
			{Session: "view", Guest: "anna", Allow: "view", Tmux: true},
			{Session: "send", Guest: "anna", Allow: "send", Tmux: true},
			{Session: "attach", Guest: "anna", Allow: "attach", Tmux: true},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	h := guests.NewHost(fakeHost{f: f}, guests.NewWatcher(path), guests.OpenLog(dir), "anna", ssh.FingerprintSHA256(k), "10.0.0.5:1")
	var reports []string
	m := NewGuest(Guest{Name: "anna", Server: "box", Host: h, Report: func(session string, attached bool) {
		if attached {
			session += " attached"
		}
		reports = append(reports, session)
	}})
	m, _ = update(t, m, tea.WindowSizeMsg{Width: 100, Height: 20})
	view := waiting("1.view", bashOptions...)
	view.Name = "view"
	send := waiting("2.send", bashOptions...)
	send.Name = "send"
	att := agent("3.attach", state.StatusIdle, "")
	att.Name = "attach"
	m, _ = update(t, m, sessionsMsg{infos: []sessions.Info{view, send, att}})
	return m, &reports, path
}

func TestGuestOverviewOffersOnlyWhatIsShared(t *testing.T) {
	m, reports := guestModel(t)
	if title := ansi.Strip(m.titleLine()); !strings.Contains(title, "guest anna on box") {
		t.Errorf("title %q", title)
	}
	if len(*reports) == 0 || (*reports)[0] != "1.view" {
		t.Errorf("reports %q", *reports)
	}
	// view: no answer, send or attach keys, and no new agents for guests.
	f := footer(m)
	for _, k := range []string{"answer", "s send", "enter attach", "n/N new", "Ctrl-a d"} {
		if strings.Contains(f, k) {
			t.Errorf("view footer offers %q: %q", k, f)
		}
	}
	for _, k := range []string{"s", "4", "enter"} {
		next, cmd := update(t, m, key(k))
		if next.mode != modeList || cmd != nil || !strings.Contains(next.status, "to view only") {
			t.Errorf("%s with view access: mode %v, status %q", k, next.mode, next.status)
		}
	}
	next, _ := update(t, m, key("n"))
	if !strings.Contains(next.status, "Guests cannot start sessions") {
		t.Errorf("n: status %q", next.status)
	}

	// send: answer and send, but no attach.
	m, _ = update(t, m, key("down"))
	f = footer(m)
	if !strings.Contains(f, "1-4 answer") || !strings.Contains(f, "s send") || strings.Contains(f, "enter attach") {
		t.Errorf("send footer %q", f)
	}
	if next, _ := update(t, m, key("s")); next.mode != modeSend {
		t.Errorf("s with send access: mode %v, status %q", next.mode, next.status)
	}
	if next, _ := update(t, m, key("enter")); !strings.Contains(next.status, "to send only") {
		t.Errorf("enter with send access: status %q", next.status)
	}

	// attach: all of it.
	m, _ = update(t, m, key("down"))
	if f := footer(m); !strings.Contains(f, "enter attach") || !strings.Contains(f, "(back: Ctrl-a d)") {
		t.Errorf("attach footer %q", f)
	}
	next, cmd := update(t, m, key("enter"))
	if cmd == nil || next.status != "" {
		t.Errorf("enter with attach access: status %q", next.status)
	}
	if last := (*reports)[len(*reports)-1]; last != "3.attach attached" {
		t.Errorf("attach not reported: %q", *reports)
	}
}

func TestOwnerSeesConnectedGuests(t *testing.T) {
	setup(t)
	m := loaded(t, "", agent("1.a", state.StatusIdle, ""))
	m, _ = update(t, m, onlineMsg{guests: []guests.Presence{{Guest: "anna", Session: "api"}, {Guest: "tom", Session: "web", Attached: true}}})
	if title := ansi.Strip(m.titleLine()); !strings.Contains(title, "guests: anna (api), tom attached to web") {
		t.Errorf("title %q", title)
	}
	if f := footer(m); !strings.Contains(f, "n/N new") || !strings.Contains(f, "enter attach") {
		t.Errorf("owner footer %q", f)
	}
}

// Drawing the overview of a guest uses the access read with the list instead of reading
// guests.toml again.
func TestGuestOverviewUsesAccessFromTheList(t *testing.T) {
	m, _ := guestModel(t)
	infos := append([]sessions.Info(nil), m.all...)
	m, _ = update(t, m, sessionsMsg{infos: infos, access: map[string]guests.Access{"1.view": guests.Attach}})
	if m.selected != "1.view" {
		t.Fatalf("selected %q", m.selected)
	}
	if f := footer(m); !strings.Contains(f, "enter attach") {
		t.Errorf("footer ignores the access from the list: %q", f)
	}
}
