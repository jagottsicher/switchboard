package host

import (
	"errors"
	"fmt"

	"github.com/jagottsicher/switchboard/internal/detect"
	"github.com/jagottsicher/switchboard/internal/state"
)

// ErrDialogOpen means that the agent shows a dialog, where typed text and Enter would pick a
// choice instead of reaching the input line.
var ErrDialogOpen = errors.New("the agent shows a dialog; answer it with its choice first")

// SendPrompt types text into a window and presses Enter, like Stuff, but reads the visible screen
// first and refuses if the agent shows a dialog there. Text typed some time before it is sent
// must not confirm a dialog that opened meanwhile: Enter picks the highlighted choice, and a
// digit picks a choice at once. The check runs on the caller's side, so it also protects
// sessions on hosts with an older switchboard.
func SendPrompt(h Host, id string, window int, text string) error {
	lines, err := h.Hardcopy(id, window, false)
	if err != nil {
		return fmt.Errorf("reading the screen before sending: %w", err)
	}
	if r, ok := detect.Detect(lines); ok && r.Status == state.StatusWaiting {
		return ErrDialogOpen
	}
	return h.Stuff(id, window, text, true)
}
