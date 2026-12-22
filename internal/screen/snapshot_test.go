package screen

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// TestCapturedRecentlyCoversCaptureAndCooldown: guardCapture, which capture calls, must keep
// CapturedRecently true for as long as a capture could still be attached, and for a cooldown
// after it ends, since screen may take a moment to notice the display left; but not forever.
func TestCapturedRecentlyCoversCaptureAndCooldown(t *testing.T) {
	origTimeout, origWindow := snapshotTimeout, captureGuardWindow
	snapshotTimeout, captureGuardWindow = 0, 30*time.Millisecond
	t.Cleanup(func() { snapshotTimeout, captureGuardWindow = origTimeout, origWindow })

	if CapturedRecently("1.x") {
		t.Fatal("guarded before any capture started")
	}
	end := guardCapture("1.x")
	if !CapturedRecently("1.x") {
		t.Fatal("not guarded during the capture")
	}
	end()
	if !CapturedRecently("1.x") {
		t.Fatal("not guarded right after the capture ended")
	}
	time.Sleep(60 * time.Millisecond)
	if CapturedRecently("1.x") {
		t.Fatal("still guarded after the cooldown window passed")
	}
	if CapturedRecently("2.other") {
		t.Fatal("a different session was guarded")
	}
}

func TestCaptureNamesTheSessionRightAfterX(t *testing.T) {
	args := captureArgs("440805.kohaerenz", 2)
	i := slices.Index(args, "-x")
	if i < 0 || i+1 >= len(args) || args[i+1] != "440805.kohaerenz" {
		t.Errorf("the session does not follow -x: %q", args)
	}
	if !slices.Contains(args, "-p") || args[slices.Index(args, "-p")+1] != "2" {
		t.Errorf("no window: %q", args)
	}
}

// A screen that does not attach prints its list of sessions and ends; that is no window.
func TestCaptureRejectsAScreenThatDidNotAttach(t *testing.T) {
	bin := t.TempDir()
	script := "#!/bin/sh\nprintf 'There are several suitable screens on:\\r\\n\\t1.a\\t(Detached)\\r\\n'\nexit 1\n"
	if err := os.WriteFile(filepath.Join(bin, "screen"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	out, err := capture("1.a", 0, 80, 24)
	if err == nil || !strings.Contains(err.Error(), "There are several suitable screens") {
		t.Errorf("got %q, %v", out, err)
	}
}

func withScreenrc(t *testing.T, content string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "screenrc")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	old := screenrcFiles
	screenrcFiles = func() []string { return []string{path} }
	t.Cleanup(func() { screenrcFiles = old })
}

func TestScreenrcRowsCountsAnAlwaysVisibleCaptionAndHardstatusLine(t *testing.T) {
	cases := []struct {
		name    string
		content string
		want    int
	}{
		{"none", "", 0},
		{"caption always", "caption always\n", 1},
		{"caption splitonly does not reserve a line", "caption splitonly\n", 0},
		{"hardstatus alwayslastline", "hardstatus alwayslastline\n", 1},
		{"hardstatus alwaysfirstline", "hardstatus alwaysfirstline\n", 1},
		{"hardstatus lastline does not reserve a line", "hardstatus lastline\n", 0},
		{"hardstatus off", "hardstatus off\n", 0},
		{"both together", "caption always\nhardstatus alwayslastline\n", 2},
		{"comments and short lines are ignored", "# caption always\ncaption\ncaption always\n", 1},
		{"a later setting overrides an earlier one", "caption always\ncaption splitonly\n", 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			withScreenrc(t, c.content)
			if got := screenrcRows(); got != c.want {
				t.Errorf("screenrcRows() = %d, want %d", got, c.want)
			}
		})
	}
}

func TestScreenrcRowsIgnoresAMissingFile(t *testing.T) {
	old := screenrcFiles
	screenrcFiles = func() []string { return []string{filepath.Join(t.TempDir(), "does-not-exist")} }
	t.Cleanup(func() { screenrcFiles = old })
	if got := screenrcRows(); got != 0 {
		t.Errorf("screenrcRows() = %d, want 0", got)
	}
}

func TestScreenrcTopFindsAHardstatusLineOnTop(t *testing.T) {
	for content, want := range map[string]int{
		"":                             0,
		"hardstatus alwaysfirstline\n": 1,
		"hardstatus alwayslastline\n":  0,
		"caption always\nhardstatus alwaysfirstline\n": 1,
		"hardstatus alwaysfirstline\nhardstatus off\n": 0,
	} {
		withScreenrc(t, content)
		if got := screenrcTop(); got != want {
			t.Errorf("%q: screenrcTop() = %d, want %d", content, got, want)
		}
	}
}
