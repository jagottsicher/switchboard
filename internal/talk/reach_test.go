package talk

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestReach(t *testing.T) {
	s, teams := world(t)
	quickWaits(t)
	WaitFor = time.Minute
	get := func() (*Teams, error) { return teams, nil }
	lastLog := func() LogEntry {
		t.Helper()
		log, err := s.Log(1, "")
		if err != nil || len(log) == 0 {
			t.Fatalf("log: %v, %v", log, err)
		}
		return log[0]
	}

	if r := s.Reach("2.web", teams, nil, false); !r.Deaf || r.String() != "" {
		t.Errorf("without a waiter: %+v %q", r, r)
	}
	if r := s.Reach("2.web", &Teams{}, nil, false); r != (Reach{}) {
		t.Errorf("outside all teams: %+v", r)
	}

	// Waiters of older versions take no lock: until they end, nobody knows.
	s.claimWaiter("2.web", "old")
	if s.Reach("2.web", teams, nil, false).Deaf {
		t.Error("deaf although an old waiter may run")
	}
	past := time.Now().Add(-oldWaitFor - time.Minute)
	os.Chtimes(s.waiterPath("2.web"), past, past)
	if !s.Reach("2.web", teams, nil, false).Deaf {
		t.Error("an old waiter counts beyond its time")
	}

	start := func() (done chan int) {
		done = make(chan int, 1)
		go func() { r, _ := s.Wait("2.web", get); done <- r }()
		for range 200 {
			if !s.noWaiter("2.web") {
				return done
			}
			time.Sleep(5 * time.Millisecond)
		}
		t.Fatal("the waiter does not count")
		return nil
	}
	first := start()
	// A newer one takes over: somebody waits all the time, and the log stays quiet.
	second := start()
	<-first
	if s.Reach("2.web", teams, nil, false).Deaf {
		t.Error("deaf although the second waiter runs")
	}
	if log, _ := s.Log(1, ""); len(log) != 0 {
		t.Errorf("a waiter that was replaced is logged: %+v", log)
	}

	s.Send(teams, "1.api", "web", "hello", SendOptions{})
	if r := <-second; r != WaitWoke {
		t.Fatalf("the waiter returned %d", r)
	}
	// The agent gets some time to read, then the wake counts as ignored.
	if r := s.Reach("2.web", teams, nil, false); r != (Reach{Unread: 1}) {
		t.Errorf("just woken: %+v", r)
	}
	oNow := now
	t.Cleanup(func() { now = oNow })
	now = func() time.Time { return oNow().Add(3 * time.Hour) }
	r := s.Reach("2.web", teams, nil, false)
	if !r.Deaf || r.IgnoredSince.IsZero() || r.String() != "1 unread, woken 3h ago without reading; needs a prompt" {
		t.Errorf("woken without reading: %+v %q", r, r)
	}
	now = func() time.Time { return oNow().Add(30 * time.Second) }
	if r := s.Reach("2.web", teams, nil, false); r != (Reach{Unread: 1}) {
		t.Errorf("woken 30 seconds ago: %+v", r)
	}
	s.Send(teams, "1.api", "web", "still there?", SendOptions{})
	if r := s.Reach("2.web", teams, nil, false); r.String() != "2 unread, cannot be woken; needs a prompt" {
		t.Errorf("new mail for a deaf agent: %q", r)
	}
	now = oNow
	s.Messages("2.web", false, true)

	WaitFor = 30 * time.Millisecond
	s.Wait("2.web", get)
	if e := lastLog(); e.Event != "waiter" || e.To.Name != "web" || !strings.HasPrefix(e.Detail, "nothing happened for") {
		t.Errorf("log: %+v", e)
	}
	WaitFor = time.Minute
	getppid = func() func() int { n := 0; return func() int { n++; return n } }()
	s.Wait("2.web", get)
	if e := lastLog(); e.Detail != "its agent ended" {
		t.Errorf("log: %+v", e)
	}
}
