package answer

import (
	"errors"
	"strings"
	"testing"
	"time"
)

// Screens as a live agent showed them: a question, the question after picking "Type something.",
// which moves the selection to a text field, the field with typed text, and the empty input
// line after a denied permission.
var (
	question = []string{
		" ☐ Drink",
		"",
		"Do you prefer tea or coffee?",
		"",
		"❯ 1. Coffee",
		"     You prefer coffee.",
		"  2. Tea",
		"     You prefer tea.",
		"  3. Type something.",
		"  4. Chat about this",
		"",
		"Enter to select · ↑/↓ to navigate · Esc to cancel",
	}
	fieldOpen = replace(question, map[int]string{4: "  1. Coffee", 8: "❯ 3. Type something."})
	typed     = replace(question, map[int]string{4: "  1. Coffee", 8: "❯ 3. green tea, 2 cups"})
	idle      = []string{"⏺ Rejected write to probe.txt", "", "❯ ", "  ? for shortcuts"}
)

func replace(lines []string, with map[int]string) []string {
	out := append([]string(nil), lines...)
	for i, l := range with {
		out[i] = l
	}
	return out
}

func quickPolls(t *testing.T) {
	t.Helper()
	oEvery, oFor, oSleep := pollEvery, pollFor, sleep
	t.Cleanup(func() { pollEvery, pollFor, sleep = oEvery, oFor, oSleep })
	pollEvery, pollFor, sleep = time.Millisecond, 30*time.Millisecond, func(time.Duration) {}
}

func readFP(t *testing.T, lines []string) string {
	t.Helper()
	fake(t, lines)
	d, err := Read("1.a", 0)
	if err != nil {
		t.Fatal(err)
	}
	return d.Fingerprint
}

func TestSendTextIntoTheTextChoice(t *testing.T) {
	quickPolls(t)
	fp := readFP(t, question)
	got := fake(t, question, question, fieldOpen, typed)
	if err := SendText("1.a", 0, 3, "Type something.", fp, " green tea, 2 cups "); err != nil {
		t.Fatal(err)
	}
	want := []sent{{"1.a", "3", 0, false}, {"1.a", "green tea, 2 cups", 0, false}, {"1.a", "", 0, true}}
	if len(*got) != 3 || (*got)[0] != want[0] || (*got)[1] != want[1] || (*got)[2] != want[2] {
		t.Errorf("sent %+v", *got)
	}
}

func TestSendTextDoesNotSubmitWhatTheScreenDoesNotShow(t *testing.T) {
	quickPolls(t)
	fp := readFP(t, question)
	got := fake(t, question, question, fieldOpen)
	err := SendText("1.a", 0, 3, "Type something.", fp, "green tea")
	if !errors.Is(err, ErrTextNotSent) || len(*got) != 2 || (*got)[1].enter {
		t.Errorf("err %v, sent %+v", err, *got)
	}
}

func TestSendTextNeverTypesIntoAnotherDialog(t *testing.T) {
	quickPolls(t)
	fp := readFP(t, question)
	// After the digit, a permission dialog shows up instead of the text field.
	got := fake(t, question, question, bashDialog)
	err := SendText("1.a", 0, 3, "Type something.", fp, "1 cup")
	if !errors.Is(err, ErrTextNotSent) || len(*got) != 1 || (*got)[0].text != "3" {
		t.Errorf("err %v, sent %+v", err, *got)
	}
	// The selection stays elsewhere, as when the digit did not arrive.
	got = fake(t, question, question, question)
	err = SendText("1.a", 0, 3, "Type something.", fp, "1 cup")
	if !errors.Is(err, ErrTextNotSent) || len(*got) != 1 {
		t.Errorf("err %v, sent %+v", err, *got)
	}
}

func TestSendTextAfterNo(t *testing.T) {
	quickPolls(t)
	fp := readFP(t, bashDialog)
	got := fake(t, bashDialog, bashDialog, bashDialog, idle)
	if err := SendText("1.a", 0, 4, "No", fp, "Do not touch files; explain first."); err != nil {
		t.Fatal(err)
	}
	if len(*got) != 2 || (*got)[0].text != "4" || (*got)[0].enter ||
		(*got)[1].text != "Do not touch files; explain first." || !(*got)[1].enter {
		t.Errorf("sent %+v", *got)
	}

	// Without the input line, the text is not typed.
	got = fake(t, bashDialog, bashDialog, bashDialog)
	if err := SendText("1.a", 0, 4, "No", fp, "explain first"); !errors.Is(err, ErrTextNotSent) || len(*got) != 1 {
		t.Errorf("err %v, sent %+v", err, *got)
	}
}

func TestSendTextChecks(t *testing.T) {
	quickPolls(t)
	fp := readFP(t, bashDialog)
	got := fake(t, bashDialog)
	if err := SendText("1.a", 0, 4, "No", fp, "two\nlines"); err == nil || len(*got) != 0 {
		t.Errorf("multi-line text: err %v, sent %+v", err, *got)
	}
	// Without text, it is a plain choice.
	got = fake(t, bashDialog)
	if err := SendText("1.a", 0, 4, "No", fp, "  "); err != nil || len(*got) != 1 || (*got)[0].text != "4" {
		t.Errorf("empty text: err %v, sent %+v", err, *got)
	}
	// A changed dialog sends nothing.
	got = fake(t, question)
	if err := SendText("1.a", 0, 4, "No", fp, "x"); !errors.Is(err, ErrChanged) || len(*got) != 0 {
		t.Errorf("changed dialog: err %v, sent %+v", err, *got)
	}
}

// TestSendTextAcceptsAWrappedChoice: a long answer wraps in the text field, so the screen shows
// only its beginning. typeIntoChoice must still submit it, but only if that beginning is really a
// prefix of what was typed, not just some other line that happens to be long enough.
func TestSendTextAcceptsAWrappedChoice(t *testing.T) {
	quickPolls(t)
	long := "this is a very long line of text that will certainly wrap on the screen"
	fp := readFP(t, question)

	wrapped := replace(question, map[int]string{4: "  1. Coffee", 8: "❯ 3. " + long[:30]})
	got := fake(t, question, question, fieldOpen, wrapped)
	if err := SendText("1.a", 0, 3, "Type something.", fp, long); err != nil {
		t.Fatal(err)
	}
	want := []sent{{"1.a", "3", 0, false}, {"1.a", long, 0, false}, {"1.a", "", 0, true}}
	if len(*got) != 3 || (*got)[0] != want[0] || (*got)[1] != want[1] || (*got)[2] != want[2] {
		t.Errorf("sent %+v", *got)
	}

	other := strings.Repeat("z", 25)
	wrongWrap := replace(question, map[int]string{4: "  1. Coffee", 8: "❯ 3. " + other})
	got = fake(t, question, question, fieldOpen, wrongWrap)
	if err := SendText("1.a", 0, 3, "Type something.", fp, long); !errors.Is(err, ErrTextNotSent) || len(*got) != 2 {
		t.Errorf("err %v, sent %+v", err, *got)
	}
}

// TestSendTextNeverJoinsADraft: text the user left unsent in the input line must not be sent
// together with the answer text, while the suggestion of an empty input line does not count.
func TestSendTextNeverJoinsADraft(t *testing.T) {
	quickPolls(t)
	fp := readFP(t, bashDialog)
	draft := []string{"⏺ Rejected write to probe.txt", "", "❯ half a prompt I did not send", "  ? for shortcuts"}
	got := fake(t, bashDialog, bashDialog, bashDialog, draft)
	err := SendText("1.a", 0, 4, "No", fp, "explain first")
	if !errors.Is(err, ErrTextNotSent) || len(*got) != 1 || (*got)[0].text != "4" {
		t.Errorf("err %v, sent %+v", err, *got)
	}
	if err == nil || !strings.Contains(err.Error(), "unsent text") {
		t.Errorf("the error does not say why: %v", err)
	}

	suggestion := []string{"⏺ Rejected write to probe.txt", "", "❯ Try \"how do I log an error?\"", "  ? for shortcuts"}
	got = fake(t, bashDialog, bashDialog, bashDialog, suggestion)
	if err := SendText("1.a", 0, 4, "No", fp, "explain first"); err != nil || len(*got) != 2 {
		t.Errorf("with the suggestion: err %v, sent %+v", err, *got)
	}
}
