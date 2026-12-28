package host

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/sessions"
	"github.com/jagottsicher/switchboard/internal/state"
)

func TestRememberTheListingOfAHost(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	info := func(id string, st state.Status) sessions.Info {
		return sessions.Info{Session: screen.Session{ID: id}, Status: st}
	}
	r := NewRemote("a/b", "", "")
	r.remember([]sessions.Info{info("2.web", "idle"), info("1.api", "waiting")})
	k, ok := ReadKnown("a/b")
	if !ok || len(k.Sessions) != 2 || k.Sessions[0].ID != "1.api" || k.Sessions[0].Status != "waiting" {
		t.Fatalf("%v %+v", ok, k)
	}
	path, _ := knownPath("a/b")
	written := func() time.Time {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		return info.ModTime()
	}
	old := time.Now().Add(-time.Hour)
	os.Chtimes(path, old, old)

	// The overview lists every few seconds: a mere change of status is not written each time, also
	// not by another process.
	r.remember([]sessions.Info{info("1.api", "idle"), info("2.web", "idle")})
	NewRemote("a/b", "", "").remember([]sessions.Info{info("1.api", "idle"), info("2.web", "idle")})
	if time.Since(written()) < time.Minute {
		t.Error("written again for a change of status right after the last time")
	}
	r.remember([]sessions.Info{info("1.api", "idle")})
	if k, _ := ReadKnown("a/b"); len(k.Sessions) != 1 {
		t.Errorf("a session that ended is still known: %+v", k)
	}
	if _, ok := ReadKnown("other"); ok {
		t.Error("an unknown host is known")
	}
}

// Completion uses the connection that is open, and never opens one.
func TestConnectedNeverConnects(t *testing.T) {
	dir, err := os.MkdirTemp("", "sbc") // short, for the path of the socket
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	log := filepath.Join(dir, "log")
	ssh := filepath.Join(dir, "ssh")
	os.WriteFile(ssh, []byte(`#!/bin/sh
echo "$*" >> `+log+`
if [ "$1" = -G ]; then echo "user x"; echo "controlpath `+dir+`/sock"; exit; fi
printf 'There is a screen on:\n\t7.web\t(Detached)\n1 Socket in /run/screen.\n'
exit 1
`), 0o700)
	origSSH, origDir := sshCommand, controlDirFor
	t.Cleanup(func() { sshCommand, controlDirFor = origSSH, origDir })
	sshCommand, controlDirFor = ssh, func() (string, error) { return dir, nil }
	ctx := context.Background()

	r := NewRemote("box", "", "")
	if _, err := r.Connected(ctx); !errors.Is(err, ErrNoConnection) {
		t.Errorf("without a socket: %v", err)
	}
	if _, err := r.RunningSessions(ctx); !errors.Is(err, ErrNoConnection) {
		t.Errorf("a remote that may connect was used: %v", err)
	}
	l, err := net.Listen("unix", filepath.Join(dir, "sock"))
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	c, err := r.Connected(ctx)
	if err != nil {
		t.Fatal(err)
	}
	list, err := c.RunningSessions(ctx)
	if err != nil || len(list) != 1 || list[0].ID != "7.web" {
		t.Errorf("%v %+v", err, list)
	}
	data, _ := os.ReadFile(log)
	want := "-T -o BatchMode=yes -o ConnectTimeout=1 -o ControlMaster=no -o ControlPath=" + dir +
		"/sock -o ProxyCommand=false -- box screen -ls\n"
	if got := string(data); len(got) < len(want) || got[len(got)-len(want):] != want {
		t.Errorf("ssh was called with:\n%swant at the end:\n%s", got, want)
	}
}
