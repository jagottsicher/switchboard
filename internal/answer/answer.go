// Package answer picks a choice in the dialog an agent shows, such as a permission prompt or a
// question with numbered choices.
//
// The agent acts on the digit of a choice at once, without confirmation, and the numbers differ
// between dialogs: "No" is choice 3 when creating a file but choice 4 for a shell command, where
// 3 switches the agent to auto mode. So choices are always named by their label, and a choice is
// only sent if the screen still shows the dialog it was read from. Whether that is the dialog the
// user looked at depends on the caller: the overview reads it before asking for confirmation, the
// answer command right before sending.
package answer

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/jagottsicher/switchboard/internal/detect"
	"github.com/jagottsicher/switchboard/internal/mux"
	"github.com/jagottsicher/switchboard/internal/state"
)

// Swappable for tests.
var (
	readScreen = mux.Visible
	stuff      = mux.Stuff
)

// maxChoice is the highest choice that can be picked with a single digit.
const maxChoice = 9

var (
	// ErrNoDialog means that the screen shows no agent waiting in a dialog.
	ErrNoDialog = errors.New("no dialog is open")
	// ErrNoChoices means that a dialog is open but its choices could not be read, as with the
	// trust dialog, which has no numbers.
	ErrNoChoices = errors.New("the choices of the dialog cannot be read; attach to answer it")
	// ErrChanged means that the screen no longer shows the dialog the choice was made for.
	ErrChanged = errors.New("the dialog has changed; nothing was sent")
)

// Dialog is a dialog as the screen shows it.
type Dialog struct {
	Question string   `json:"question,omitempty"`
	Options  []string `json:"options"`
	Clipped  bool     `json:"clipped,omitempty"` // there may be more, see detect.Result
	// Fingerprint identifies the screen the dialog was read from. A waiting dialog does not
	// change, so the same fingerprint means the same dialog, even if two dialogs ask the same
	// question with the same choices.
	Fingerprint string `json:"fingerprint"`
}

// Choices lists the choices with their numbers, for messages.
func (d Dialog) Choices() string {
	parts := make([]string, len(d.Options))
	for i, o := range d.Options {
		parts[i] = fmt.Sprintf("%d %s", i+1, o)
	}
	return strings.Join(parts, ", ")
}

// Read reads the dialog that the session shows in window.
func Read(id string, window int) (Dialog, error) {
	lines, err := readScreen(id, window)
	if err != nil {
		return Dialog{}, err
	}
	r, ok := detect.Detect(lines)
	if !ok || r.Status != state.StatusWaiting {
		return Dialog{}, ErrNoDialog
	}
	if len(r.Options) == 0 {
		return Dialog{}, ErrNoChoices
	}
	return Dialog{Question: r.Question, Options: r.Options, Clipped: r.Clipped, Fingerprint: fingerprint(lines)}, nil
}

func fingerprint(lines []string) string {
	sum := sha256.Sum256([]byte(strings.Join(lines, "\n")))
	return hex.EncodeToString(sum[:])
}

// Match returns the number of the choice with the given label. Labels are compared without
// regard to case, and only whole labels count: "Yes" never picks "Yes, and switch to auto
// mode".
func Match(d Dialog, label string) (int, error) {
	label = strings.TrimSpace(label)
	n := 0
	for i, o := range d.Options {
		if strings.EqualFold(o, label) {
			if n != 0 {
				return 0, fmt.Errorf("%q names more than one choice: %s", label, d.Choices())
			}
			n = i + 1
		}
	}
	if n == 0 {
		if d.Clipped {
			return 0, fmt.Errorf("the dialog shows no choice %q, but its window is too low to show all; it shows: %s", label, d.Choices())
		}
		return 0, fmt.Errorf("the dialog has no choice %q; it offers: %s", label, d.Choices())
	}
	if n > maxChoice {
		return 0, fmt.Errorf("choice %d (%s) cannot be picked with one key; attach to answer", n, label)
	}
	return n, nil
}

// Send picks choice n, labeled label, in the dialog that was read with the given fingerprint.
// It reads the screen again first and sends nothing unless it still shows that dialog with
// that label at number n. Only the digit is sent, without Enter: the agent acts on it at once.
func Send(id string, window int, n int, label, fingerprint string) error {
	d, err := Read(id, window)
	if errors.Is(err, ErrNoDialog) || errors.Is(err, ErrNoChoices) {
		return ErrChanged
	}
	if err != nil {
		return err
	}
	if d.Fingerprint != fingerprint || n < 1 || n > len(d.Options) || n > maxChoice || d.Options[n-1] != label {
		return ErrChanged
	}
	return stuff(id, window, strconv.Itoa(n), false)
}

// Swappable for tests.
var (
	pollEvery = 150 * time.Millisecond
	pollFor   = 5 * time.Second
	sleep     = time.Sleep
)

// ErrTextNotSent means that the agent did not get ready for the text in time, or that the screen
// did not show the text as typed, so nothing was submitted.
var ErrTextNotSent = errors.New("the text was not sent")

// IsTextChoice reports whether picking label opens a text field inside the dialog, as "Type
// something." does in a question. Other choices close the dialog.
func IsTextChoice(label string) bool {
	label = strings.TrimSpace(label)
	return strings.EqualFold(label, "Type something.") || strings.EqualFold(label, "Type something else")
}

// SendText picks choice n like Send and then types text as the answer, never while a dialog
// could take it as a choice:
//
//   - For a text choice (see IsTextChoice), the dialog stays open with a text field at choice n.
//     The text is only typed once the screen shows the same question with the selection on
//     choice n, and Enter only follows once it shows the text in place of the label.
//   - For any other choice, such as "No" in a permission dialog, the dialog closes. The text is
//     typed with Enter once the agent shows its empty input line, as a new prompt that tells it
//     what to do instead.
//
// Text must be a single line. If the agent is not ready in time, nothing more is sent.
func SendText(id string, window, n int, label, fingerprint, text string) error {
	text = strings.TrimSpace(text)
	if text == "" {
		return Send(id, window, n, label, fingerprint)
	}
	if strings.ContainsAny(text, "\r\n") {
		return errors.New("the text must be a single line")
	}
	d, err := Read(id, window)
	if errors.Is(err, ErrNoDialog) || errors.Is(err, ErrNoChoices) {
		return ErrChanged
	}
	if err != nil {
		return err
	}
	if err := Send(id, window, n, label, fingerprint); err != nil {
		return err
	}
	if IsTextChoice(label) {
		return typeIntoChoice(id, window, n, d.Question, label, text)
	}
	// The text goes into an empty input line only: typed after an unsent draft, it would be sent
	// together with it as one prompt.
	draft := ""
	if err := waitFor(id, window, func(_ []string, r detect.Result, ok bool) bool {
		if ok && r.Status == state.StatusIdle {
			draft = r.Draft
			return r.Draft == ""
		}
		return false
	}); err != nil {
		if draft != "" {
			return fmt.Errorf("%w: %q was chosen, but the input line holds unsent text, so the text "+
				"was not typed; attach to check", ErrTextNotSent, label)
		}
		return fmt.Errorf("%w: %q was chosen, but the agent did not show its input line", ErrTextNotSent, label)
	}
	return stuff(id, window, text, true)
}

// selectedLine matches the choice that has the selection marker, "❯" or "o" in a hardcopy of
// screen 4.09.
var selectedLine = regexp.MustCompile(`^\s*[o❯>]\s+(\d+)\.\s`)

// selected returns the number of the choice with the selection marker, or 0.
func selected(lines []string) int {
	for i := len(lines) - 1; i >= 0; i-- {
		if m := selectedLine.FindStringSubmatch(lines[i]); m != nil {
			n, _ := strconv.Atoi(m[1])
			return n
		}
	}
	return 0
}

// typeIntoChoice types text into the text field of choice n of the dialog asking question and
// submits it once the screen shows it there. A long text wraps, so then the choice shows its
// beginning.
func typeIntoChoice(id string, window, n int, question, label, text string) error {
	if err := waitFor(id, window, func(lines []string, r detect.Result, ok bool) bool {
		return ok && r.Status == state.StatusWaiting && r.Question == question && len(r.Options) >= n &&
			r.Options[n-1] == label && selected(lines) == n
	}); err != nil {
		return fmt.Errorf("%w: the dialog did not open the text field", ErrTextNotSent)
	}
	if err := stuff(id, window, text, false); err != nil {
		return err
	}
	if err := waitFor(id, window, func(lines []string, r detect.Result, ok bool) bool {
		if !ok || r.Status != state.StatusWaiting || r.Question != question || len(r.Options) < n ||
			selected(lines) != n {
			return false
		}
		got := r.Options[n-1]
		return got == text || (len(got) >= 20 && strings.HasPrefix(text, got))
	}); err != nil {
		return fmt.Errorf("%w: the dialog does not show the text as typed; it was not submitted, "+
			"attach to check it", ErrTextNotSent)
	}
	return stuff(id, window, "", true)
}

// waitFor reads the screen until ready accepts what it shows, for at most pollFor.
func waitFor(id string, window int, ready func([]string, detect.Result, bool) bool) error {
	deadline := time.Now().Add(pollFor)
	for {
		lines, err := readScreen(id, window)
		if err == nil {
			r, ok := detect.Detect(lines)
			if ready(lines, r, ok) {
				return nil
			}
		}
		if time.Now().After(deadline) {
			return errors.New("timed out")
		}
		sleep(pollEvery)
	}
}
