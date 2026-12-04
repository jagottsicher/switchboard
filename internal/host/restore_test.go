package host

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jagottsicher/switchboard/internal/restore"
	"github.com/jagottsicher/switchboard/internal/screen"
)

func TestRestoreName(t *testing.T) {
	for old, want := range map[string]string{
		"api-claude": "api-claude",
		"pts-0.host": "pts-0-host",
		"a b":        "a-b",
		"12345":      "",
		"...":        "",
	} {
		if got := restoreName(old); got != want {
			t.Errorf("restoreName(%q) = %q, want %q", old, got, want)
		}
	}
}

// TestLocalRestore restores what ran before a restart, as the restore file holds it after the
// boot changed: the shells first, a command typed into its shell, an agent resumed, a session
// whose name runs again left alone.
func TestLocalRestore(t *testing.T) {
	home := t.TempDir()
	repo, proxy := filepath.Join(home, "src", "api"), filepath.Join(home, "src", "proxy")
	for _, d := range []string{repo, proxy} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("HOME", home)
	stateDir := filepath.Join(home, "state")
	t.Setenv("XDG_STATE_HOME", stateDir)
	t.Setenv("SHELL", "/bin/zsh")
	if err := os.MkdirAll(filepath.Join(stateDir, "switchboard"), 0o700); err != nil {
		t.Fatal(err)
	}
	file := fmt.Sprintf(`{"boot": "a boot long ago", "live": [
		{"id": "1.api-claude", "name": "api-claude", "dir": %q, "command": "claude", "agent": true, "agent_session": "s-1"},
		{"id": "2.proxy-sh", "name": "proxy-sh", "dir": %q, "command": "headroom proxy --port 8787", "shell": true},
		{"id": "3.pts-0.host", "name": "pts-0.host", "dir": "/gone", "command": "make deploy", "shell": true, "windows": 2},
		{"id": "5.mac", "name": "mac", "dir": %q, "command": "grep a b file", "shell": true, "unquoted": true},
		{"id": "4.back", "name": "back", "dir": %q, "shell": true}]}`, repo, proxy, repo, repo)
	if err := os.WriteFile(restore.Path(filepath.Join(stateDir, "switchboard")), []byte(file), 0o600); err != nil {
		t.Fatal(err)
	}

	list := []screen.Session{{ID: "50.back", Name: "back", State: screen.StateDetached}}
	var started, stuffed []string
	oNew, oList, oStuff, oVisible, oPoll := newSession, listSessions, stuffText, readVisible, promptPoll
	t.Cleanup(func() {
		newSession, listSessions, stuffText, readVisible, promptPoll = oNew, oList, oStuff, oVisible, oPoll
	})
	promptPoll = time.Millisecond
	listSessions = func() ([]screen.Session, error) { return list, nil }
	newSession = func(name, dir string, command []string) (screen.Session, error) {
		started = append(started, name+"|"+dir+"|"+strings.Join(command, " "))
		s := screen.Session{ID: "9." + name, Name: name, State: screen.StateDetached}
		list = append(list, s)
		return s, nil
	}
	readVisible = func(string, int) ([]string, error) { return []string{"% "}, nil }
	stuffText = func(id string, window int, text string, enter bool) error {
		stuffed = append(stuffed, fmt.Sprintf("%s|%d|%s|%v", id, window, text, enter))
		return nil
	}

	l := Local{}
	pending, err := l.Restorable()
	if err != nil || len(pending) != 4 {
		t.Fatalf("Restorable() = %+v, %v", pending, err)
	}
	res, err := l.Restore(nil, Size{})
	if err != nil {
		t.Fatal(err)
	}
	agent := "env " + NoMouseEnv + "=1 claude --resume s-1"
	wantStarted := []string{
		"proxy-sh|" + proxy + "|/bin/zsh -l",
		"pts-0-host|" + home + "|/bin/zsh -l",
		"mac|" + repo + "|/bin/zsh -l",
		"api-claude|" + repo + "|/bin/zsh -lc " + keepFailureVisible(agent, "/bin/zsh"),
	}
	if !reflect.DeepEqual(started, wantStarted) {
		t.Errorf("started:\n%s\nwant:\n%s", strings.Join(started, "\n"), strings.Join(wantStarted, "\n"))
	}
	// A command whose directory is gone, or whose arguments were not known exactly, waits for
	// Enter.
	want := []string{"9.proxy-sh|0|headroom proxy --port 8787|true", "9.pts-0-host|0|make deploy|false", "9.mac|0|grep a b file|false"}
	if !reflect.DeepEqual(stuffed, want) {
		t.Errorf("typed %v, want %v", stuffed, want)
	}
	if len(res) != 4 || res[1].Warning != "only the main window of 2 was restored; /gone is gone, started in the home directory; "+
		"the command was typed without Enter; check it and press Enter" ||
		res[3].Session != "9.api-claude" || res[3].Plan.How != restore.StartAgent {
		t.Errorf("results = %+v", res)
	}
	if p, _ := l.Restorable(); len(p) != 0 {
		t.Errorf("still restorable: %+v", p)
	}
	if res, _ := l.Restore([]string{"api-claude"}, Size{}); len(res) != 1 || res[0].Error == "" {
		t.Errorf("restoring again: %+v", res)
	}
}

// TestWaitForPrompt: typing waits until the screen shows something and stops changing.
func TestWaitForPrompt(t *testing.T) {
	oVisible, oPoll := readVisible, promptPoll
	t.Cleanup(func() { readVisible, promptPoll = oVisible, oPoll })
	promptPoll = time.Millisecond
	screens := []string{"", "", "notice", "notice\n$ ", "notice\n$ ", "notice\n$ ", "notice\n$ "}
	reads := 0
	readVisible = func(string, int) ([]string, error) {
		s := screens[min(reads, len(screens)-1)]
		reads++
		return []string{s}, nil
	}
	waitForPrompt("1.x")
	if reads != 7 {
		t.Errorf("returned after %d reads, want 7", reads)
	}
}
