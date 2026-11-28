package alert

import (
	"os"
	"os/exec"
	"testing"
	"time"
)

// TestMain lets the test binary play two parts for TestSpawnDoesNotHoldTheCallersOutput: started
// with SB_SPAWN_PARENT, it is a hook that spawns the delivery and returns; started by spawn, with
// the arguments of the delivery, it is the delivery and sleeps.
func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == "notifications" {
		time.Sleep(3 * time.Second)
		os.Exit(0)
	}
	if os.Getenv("SB_SPAWN_PARENT") != "" {
		if err := spawn([]string{"notifications", "deliver"}); err != nil {
			os.Stderr.WriteString(err.Error())
			os.Exit(1)
		}
		os.Stdout.WriteString("spawned")
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// The agent reads the output of its hook until the pipe closes. If the detached delivery kept
// the hook's output open, the agent would wait for the whole delay.
func TestSpawnDoesNotHoldTheCallersOutput(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(exe)
	cmd.Env = append(os.Environ(), "SB_SPAWN_PARENT=1")
	start := time.Now()
	out, err := cmd.Output()
	if err != nil || string(out) != "spawned" {
		t.Fatalf("parent: %q, %v", out, err)
	}
	if d := time.Since(start); d > 2*time.Second {
		t.Errorf("the caller's output stayed open for %v", d)
	}
}
