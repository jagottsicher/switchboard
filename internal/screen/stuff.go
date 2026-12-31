package screen

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jagottsicher/switchboard/internal/state"
)

// maxChunk is the maximum length of an escaped stuff argument in bytes. Measured with screen 4.09:
// 700 bytes arrive, from about 760 bytes on screen silently drops the argument.
const maxChunk = 512

// enterDelay is the pause before the final Enter. Terminal UIs that treat fast input as a paste
// would otherwise take an immediately following Enter as a line break in the text instead of a
// submit. Variable so that tests can change it.
var enterDelay = 200 * time.Millisecond

// EnterPause waits as long as there has to be between a text and Enter.
func EnterPause() { sleep(enterDelay) }

// sleep is swappable so that unit tests do not wait.
var sleep = time.Sleep

// LockSend takes the lock that lets one sender at a time type into session id, across all
// processes of the user: the overview, the command line, the guest server and answers. Without it,
// two texts sent at once arrive as one line, followed by an empty Enter. If the lock cannot be
// taken, the text is sent anyway, as before there was a lock.
func LockSend(id string) func() {
	dir, err := state.DefaultDir()
	if err != nil {
		return func() {}
	}
	dir = filepath.Join(dir, "send")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return func() {}
	}
	unlock, err := state.LockFile(filepath.Join(dir, url.PathEscape(id)+".lock"))
	if err != nil {
		return func() {}
	}
	return unlock
}

// Stuff types text into window window of session id. With enter, a carriage return (\r) follows
// after a short pause. Long text is sent in several parts. One sender at a time types into a
// session, see LockSend.
func Stuff(id string, window int, text string, enter bool) error {
	defer LockSend(id)()
	win := strconv.Itoa(window)
	// screen accepts stuff for a window that does not exist and drops the text without an error,
	// so the window is checked first. Only that answer stops the text; a screen that cannot
	// answer the question at all still gets it.
	if err := run("", "-S", id, "-p", win, "-Q", "number"); err != nil &&
		strings.Contains(err.Error(), "Could not find pre-select window") {
		return fmt.Errorf("%s has no window %d; nothing was typed", id, window)
	}
	for _, chunk := range chunks(text, maxChunk) {
		if err := run("", "-S", id, "-p", win, "-X", "stuff", chunk); err != nil {
			return err
		}
	}
	if enter {
		if text != "" {
			sleep(enterDelay)
		}
		return run("", "-S", id, "-p", win, "-X", "stuff", "\r")
	}
	return nil
}

// escapeRune escapes the characters that screen interprets in stuff arguments: backslash
// (escape sequences), caret (control characters such as ^M) and dollar (variable expansion).
// All other characters, including control characters and newlines, arrive unchanged.
func escapeRune(r rune) string {
	switch r {
	case '\\', '^', '$':
		return `\` + string(r)
	}
	return string(r)
}

// units splits text into the pieces that must stay together in one stuff argument, each escaped:
// a character, a terminal escape sequence such as ESC [ A (split, the agent would see a lone Esc,
// which interrupts it), or a byte that is not valid UTF-8, which is passed on unchanged.
func units(text string) []string {
	var out []string
	for i := 0; i < len(text); {
		if text[i] == 0x1b {
			j := i + 1
			if j < len(text) && text[j] == '[' {
				j++
				for j < len(text) && j-i < 32 && !(text[j] >= 0x40 && text[j] <= 0x7e) {
					j++
				}
				if j < len(text) && j-i < 32 {
					j++
				}
			} else if j < len(text) {
				_, size := utf8.DecodeRuneInString(text[j:])
				j += size
			}
			out = append(out, escape(text[i+1:j], "\x1b"))
			i = j
			continue
		}
		r, size := utf8.DecodeRuneInString(text[i:])
		if r == utf8.RuneError && size == 1 {
			out = append(out, text[i:i+1])
		} else {
			out = append(out, escapeRune(r))
		}
		i += size
	}
	return out
}

// escape escapes text for stuff, after prefix, which is taken as it is.
func escape(text, prefix string) string {
	var b strings.Builder
	b.WriteString(prefix)
	for i := 0; i < len(text); {
		r, size := utf8.DecodeRuneInString(text[i:])
		if r == utf8.RuneError && size == 1 {
			b.WriteByte(text[i])
		} else {
			b.WriteString(escapeRune(r))
		}
		i += size
	}
	return b.String()
}

// chunks escapes text and splits it into parts of at most limit bytes. It splits only between
// the units of the text, never inside a UTF-8 sequence, an escape for screen or a terminal
// escape sequence.
func chunks(text string, limit int) []string {
	var out []string
	var b strings.Builder
	for _, u := range units(text) {
		if b.Len()+len(u) > limit && b.Len() > 0 {
			out = append(out, b.String())
			b.Reset()
		}
		b.WriteString(u)
	}
	if b.Len() > 0 {
		out = append(out, b.String())
	}
	return out
}
