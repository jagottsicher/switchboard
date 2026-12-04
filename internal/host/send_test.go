package host

import (
	"errors"
	"os"
	"strings"
	"testing"
)

// screenHost is a host that shows fixed lines and records what is typed.
type screenHost struct {
	Host
	lines   []string
	readErr error
	typed   []string
}

func (h *screenHost) Hardcopy(id string, window int, scrollback bool) ([]string, error) {
	return h.lines, h.readErr
}

func (h *screenHost) Stuff(id string, window int, text string, enter bool) error {
	if enter {
		text += "⏎"
	}
	h.typed = append(h.typed, text)
	return nil
}

func fixture(t *testing.T, name string) []string {
	t.Helper()
	data, err := os.ReadFile("../detect/testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimRight(string(data), "\n"), "\n")
}

func TestSendPromptRefusesAnOpenDialog(t *testing.T) {
	for _, name := range []string{"permission.txt", "permission-bash.txt", "question.txt", "trust.txt"} {
		h := &screenHost{lines: fixture(t, name)}
		if err := SendPrompt(h, "1.api", 0, "1 do it"); !errors.Is(err, ErrDialogOpen) {
			t.Errorf("%s: %v, want ErrDialogOpen", name, err)
		}
		if len(h.typed) != 0 {
			t.Errorf("%s: typed %q into an open dialog", name, h.typed)
		}
	}
}

func TestSendPromptTypesIntoTheInputLine(t *testing.T) {
	for _, name := range []string{"idle.txt", "idle-draft.txt", "working.txt"} {
		h := &screenHost{lines: fixture(t, name)}
		if err := SendPrompt(h, "1.api", 0, "go on"); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		if len(h.typed) != 1 || h.typed[0] != "go on⏎" {
			t.Errorf("%s: typed %q", name, h.typed)
		}
	}
	// Not an agent at all: a shell takes the text.
	h := &screenHost{lines: []string{"$ ls", "a b c", "$"}}
	if err := SendPrompt(h, "2.sh", 0, "make"); err != nil || len(h.typed) != 1 {
		t.Errorf("shell: %v, typed %q", err, h.typed)
	}
}

func TestSendPromptDoesNotTypeBlind(t *testing.T) {
	h := &screenHost{readErr: errors.New("no such window")}
	if err := SendPrompt(h, "1.api", 3, "hi"); err == nil || len(h.typed) != 0 {
		t.Errorf("err %v, typed %q", err, h.typed)
	}
}
