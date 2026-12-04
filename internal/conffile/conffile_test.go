package conffile

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
)

// TestMain lets the test binary act as a second process that edits the same file.
func TestMain(m *testing.M) {
	if p := os.Getenv("CONFFILE_ADD"); p != "" {
		if err := addLine(p, os.Getenv("CONFFILE_LINE")); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// addLine appends line to the file at path through Edit, slowly, so that edits overlap.
func addLine(path, line string) error {
	return Edit(path, func() error {
		data, _ := os.ReadFile(path)
		for range 1000 {
			strconv.Itoa(len(data)) // widen the window between reading and writing
		}
		return os.WriteFile(path, append(data, line+"\n"...), 0o600)
	})
}

func TestEditKeepsEveryChange(t *testing.T) {
	path := filepath.Join(t.TempDir(), "guests.toml")
	var wg sync.WaitGroup
	const n = 20
	for i := range n {
		wg.Go(func() {
			cmd := exec.Command(os.Args[0], "-test.run=^$")
			cmd.Env = append(os.Environ(), "CONFFILE_ADD="+path, "CONFFILE_LINE="+strconv.Itoa(i))
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Errorf("edit %d: %v %s", i, err, out)
			}
		})
	}
	wg.Wait()
	data, _ := os.ReadFile(path)
	if got := len(strings.Fields(string(data))); got != n {
		t.Errorf("%d of %d changes kept", got, n)
	}
}

func TestEditReturnsTheError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "teams.toml")
	want := fmt.Errorf("no such team")
	if err := Edit(path, func() error { return want }); err != want {
		t.Errorf("Edit() = %v", err)
	}
}

func TestSessionNameAndMatches(t *testing.T) {
	if SessionName("123.api") != "api" || SessionName("api") != "api" || SessionName("x.api") != "x.api" {
		t.Error("SessionName")
	}
	if !Matches("api-*", "1.api-x") || Matches("api", "1.web") || !Matches("1.web", "1.web") {
		t.Error("Matches")
	}
	if ValidPattern("") == nil || ValidPattern("a/b") == nil || ValidPattern("[") == nil || ValidPattern("api-*") != nil {
		t.Error("ValidPattern")
	}
}
