package screen

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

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
