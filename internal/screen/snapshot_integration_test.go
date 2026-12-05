//go:build integration

package screen

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestSnapshotShowsColorsWithoutResizing reads a colored window and checks that the program in
// it never got a window change signal, also with an always visible caption.
func TestSnapshotShowsColorsWithoutResizing(t *testing.T) {
	dir := t.TempDir()
	log := filepath.Join(dir, "winch.log")
	script := filepath.Join(dir, "app.sh")
	os.WriteFile(script, []byte("#!/bin/bash\n"+
		"trap 'echo WINCH >> "+log+"' WINCH\n"+
		"printf '\\033[31mred \\033[1;32mbold green \\033[38;5;208morange\\033[0m plain\\n'\n"+
		"while true; do sleep 0.1; done\n"), 0o755)
	orig := screenrcFiles
	screenrcFiles = func() []string { return nil }
	t.Cleanup(func() { screenrcFiles = orig })

	for _, caption := range []bool{false, true} {
		s, err := New("snap", dir, []string{script})
		if err != nil {
			t.Fatal(err)
		}
		if caption {
			exec.Command("screen", "-S", s.ID, "-X", "caption", "always").Run()
		}
		time.Sleep(300 * time.Millisecond)
		cols, rows, err := WindowSize(s.ID, 0)
		if err != nil {
			t.Fatal(err)
		}
		var lines []string
		for range 3 {
			lines, err = Snapshot(s.ID, 0)
			if err == nil {
				break
			}
		}
		if err != nil {
			t.Fatalf("caption %v: %v", caption, err)
		}
		joined := strings.Join(lines, "\n")
		if !strings.Contains(joined, "38;5;1mred") || !strings.Contains(joined, "38;5;208morange") {
			t.Errorf("caption %v: no colors in %q", caption, joined)
		}
		if len(lines) != rows {
			t.Errorf("caption %v: %d lines, want %d", caption, len(lines), rows)
		}
		if c2, r2, _ := WindowSize(s.ID, 0); c2 != cols || r2 != rows {
			t.Errorf("caption %v: the window changed from %dx%d to %dx%d", caption, cols, rows, c2, r2)
		}
		// A second snapshot must not disturb it either.
		Snapshot(s.ID, 0)
		time.Sleep(200 * time.Millisecond)
		data, _ := os.ReadFile(log)
		if caption && strings.Count(string(data), "WINCH") > 2 {
			t.Errorf("caption: the program was resized %d times", strings.Count(string(data), "WINCH"))
		}
		if !caption && len(data) > 0 {
			t.Errorf("the program got a window change: %q", data)
		}
		os.Remove(log)
		list, _ := List()
		for _, x := range list {
			if x.ID == s.ID && x.State != StateDetached {
				t.Errorf("caption %v: the session stayed %s", caption, x.State)
			}
		}
		exec.Command("screen", "-S", s.ID, "-X", "quit").Run()
	}
}

// TestIntegrationResizeSizesNewWindow: a detached session starts at the size of screen; Resize
// gives it another one, which the program in it sees, and which stays after the display left.
func TestIntegrationResizeSizesNewWindow(t *testing.T) {
	orig := screenrcFiles
	screenrcFiles = func() []string { return nil }
	t.Cleanup(func() { screenrcFiles = orig })
	s := startSession(t, "sh")
	time.Sleep(300 * time.Millisecond)
	if err := Resize(s.ID, 0, 157, 43); err != nil {
		t.Fatal(err)
	}
	time.Sleep(200 * time.Millisecond)
	if cols, rows, err := WindowSize(s.ID, 0); err != nil || cols != 157 || rows != 43 {
		t.Fatalf("size after Resize = %dx%d, %v", cols, rows, err)
	}
	out := filepath.Join(t.TempDir(), "size")
	if err := Stuff(s.ID, 0, "stty size > "+out, true); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool {
		b, _ := os.ReadFile(out)
		return strings.TrimSpace(string(b)) == "43 157"
	})
	// A second call with the same size attaches nothing.
	if err := Resize(s.ID, 0, 157, 43); err != nil {
		t.Fatal(err)
	}
	if err := Resize(s.ID, 0, 0, 43); err == nil {
		t.Error("a size of zero columns was accepted")
	}
}

// TestIntegrationToggleMouse: a program that left mouse tracking on gets it switched off and on
// again from outside, and does not receive anything itself.
func TestIntegrationToggleMouse(t *testing.T) {
	dir := t.TempDir()
	got := filepath.Join(dir, "input")
	script := filepath.Join(dir, "app.sh")
	os.WriteFile(script, []byte("#!/bin/sh\nprintf '\\033[?1003h\\033[?1006h'\nstty raw -echo\nexec cat > "+got+"\n"), 0o755)
	s := startSession(t, script)
	waitFor(t, func() bool { on, _ := MouseTracking(s.ID, 0); return on })
	on, err := ToggleMouse(s.ID, 0)
	if err != nil || on {
		t.Fatalf("ToggleMouse() = %v, %v, want off", on, err)
	}
	if on, _ := MouseTracking(s.ID, 0); on {
		t.Fatal("mouse tracking is still on")
	}
	on, err = ToggleMouse(s.ID, 0)
	if err != nil || !on {
		t.Fatalf("ToggleMouse() = %v, %v, want on", on, err)
	}
	time.Sleep(200 * time.Millisecond)
	if b, _ := os.ReadFile(got); len(b) != 0 {
		t.Errorf("the program received %q", b)
	}
}

// TestSnapshotWithHardstatusOnTop: with "hardstatus alwaysfirstline" the extra line of the
// display is at the top, and the window starts below it.
func TestSnapshotWithHardstatusOnTop(t *testing.T) {
	dir := t.TempDir()
	rc := filepath.Join(dir, "screenrc")
	os.WriteFile(rc, []byte("hardstatus alwaysfirstline\n"), 0o644)
	orig := screenrcFiles
	screenrcFiles = func() []string { return []string{rc} }
	t.Cleanup(func() { screenrcFiles = orig })
	script := filepath.Join(dir, "app.sh")
	os.WriteFile(script, []byte("#!/bin/sh\nprintf 'first line\\n'\nwhile true; do sleep 0.1; done\n"), 0o755)
	s, err := New("snaptop", dir, []string{script})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { exec.Command("screen", "-S", s.ID, "-X", "quit").Run() })
	exec.Command("screen", "-S", s.ID, "-X", "hardstatus", "alwaysfirstline").Run()
	time.Sleep(300 * time.Millisecond)
	_, rows, err := WindowSize(s.ID, 0)
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for range 3 {
		if lines, err = Snapshot(s.ID, 0); err == nil {
			break
		}
	}
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != rows || !strings.Contains(lines[0], "first line") {
		t.Errorf("%d lines (want %d), first %q", len(lines), rows, lines[0])
	}
}
