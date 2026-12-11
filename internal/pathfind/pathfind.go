// Package pathfind finds local files that a piece of text names, so that they can be uploaded to
// a remote session. Terminal emulators turn a drag-and-drop or a clipboard paste of a file into
// plain text typed or pasted into whatever reads standard input next: an escaped POSIX path
// (GNOME Terminal, Konsole, iTerm2, Terminal.app, …), or, on Windows, the quoted form its "copy as
// path" puts on the clipboard, or the same path typed into a chat message by hand. Only Windows
// paths are not valid on the machine switchboard itself runs on; under WSL they are translated
// with wslpath. Everything else — including where the quoting differs between terminals — is
// already text by the time it reaches this package, so no other platform-specific code is needed.
package pathfind

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// Found is one existing local file that text named.
type Found struct {
	// Match is the exact substring of the original text that named the file, including its
	// quotes if it had any, so that callers can replace it.
	Match string
	// Resolved is the file's absolute path on this machine, after any translation.
	Resolved string
}

// Scan finds every existing, regular local file that text names: a POSIX path, quoted or not, as
// a terminal's drop or paste produces it; a Windows path, quoted (as Windows puts it on the
// clipboard for "copy as path") or typed without quotes, where the path itself may contain
// spaces. The same stretch of text is matched at most once, in that order of preference. Nothing
// matches a path that merely looks plausible: it must exist, and be a regular file, when Scan
// runs.
func Scan(text string) []Found {
	claimed := make([]bool, len(text))
	overlaps := func(start, end int) bool {
		for i := start; i < end; i++ {
			if claimed[i] {
				return true
			}
		}
		return false
	}
	claim := func(start, end int) {
		for i := start; i < end; i++ {
			claimed[i] = true
		}
	}

	var found []Found

	for _, m := range windowsQuotedRe.FindAllStringSubmatchIndex(text, -1) {
		start, end := m[0], m[1]
		if overlaps(start, end) {
			continue
		}
		inner := text[m[2]:m[3]]
		if resolved, ok := existingFile(translateWindows(inner)); ok {
			found = append(found, Found{Match: text[start:end], Resolved: resolved})
			claim(start, end)
		}
	}

	for _, loc := range windowsAnchorRe.FindAllStringIndex(text, -1) {
		start := loc[0]
		if claimed[start] {
			continue
		}
		if n, resolved, ok := growWindowsPath(text[start:]); ok {
			end := start + n
			if !overlaps(start, end) {
				found = append(found, Found{Match: text[start:end], Resolved: resolved})
				claim(start, end)
			}
		}
	}

	for _, t := range words(text) {
		if overlaps(t.start, t.end) {
			continue
		}
		value := t.value
		switch {
		case value == "~" || strings.HasPrefix(value, "~/"):
			home, err := os.UserHomeDir()
			if err != nil {
				continue
			}
			value = home + strings.TrimPrefix(value, "~")
		case strings.HasPrefix(value, "/"):
			// already absolute
		default:
			continue
		}
		if resolved, ok := existingFile(value); ok {
			found = append(found, Found{Match: text[t.start:t.end], Resolved: resolved})
			claim(t.start, t.end)
		}
	}

	return found
}

// existingFile reports whether path, once made absolute, names an existing regular file, and
// returns that absolute path. An empty path (for instance because translateWindows could not
// translate one) never matches.
func existingFile(path string) (string, bool) {
	if path == "" {
		return "", false
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", false
	}
	fi, err := os.Stat(abs)
	if err != nil || !fi.Mode().IsRegular() {
		return "", false
	}
	return abs, true
}

// windowsQuotedRe matches a Windows path inside double quotes, the form Windows puts on the
// clipboard for "copy as path": a drive letter and colon, or a UNC share, up to the closing quote.
var windowsQuotedRe = regexp.MustCompile(`"([A-Za-z]:\\[^"\r\n]*|\\\\[^"\r\n]*)"`)

// windowsAnchorRe matches the start of an unquoted Windows path: a drive letter and colon, or the
// start of a UNC share.
var windowsAnchorRe = regexp.MustCompile(`[A-Za-z]:\\|\\\\[^\\\s]+\\`)

// growWindowsPath finds the longest prefix of s, extended one whitespace-separated field at a
// time and never crossing a line break, that names an existing file once translated. It is for
// an unquoted Windows path typed or pasted into running text, where the path itself may contain
// spaces (an OneDrive path with a space-dash-space in it, for instance) and so cannot be found by
// looking at a single field alone.
func growWindowsPath(s string) (length int, resolved string, ok bool) {
	if i := strings.IndexAny(s, "\n\r"); i >= 0 {
		s = s[:i]
	}
	var bestEnd int
	var bestResolved string
	end := 0
	for {
		for end < len(s) && s[end] != ' ' && s[end] != '\t' {
			end++
		}
		if end > 0 {
			if p, matched := existingFile(translateWindows(s[:end])); matched {
				bestEnd, bestResolved = end, p
			}
		}
		if end >= len(s) {
			break
		}
		end++ // past one separating space, into the next field
	}
	if bestEnd == 0 {
		return 0, "", false
	}
	return bestEnd, bestResolved, true
}

// Swappable for tests.
var (
	isWSL   = func() bool { return os.Getenv("WSL_DISTRO_NAME") != "" }
	wslpath = runWslpath
)

func runWslpath(p string) (string, error) {
	out, err := exec.Command("wslpath", "-u", p).Output()
	return strings.TrimRight(string(out), "\n"), err
}

// translateWindows turns a Windows-style path into a local one, under WSL; it returns "" if that
// is not possible, so that the caller's existence check simply fails instead of acting on a path
// that cannot mean anything on this machine. Only WSL needs this: switchboard is not built for
// Windows (see .goreleaser.yaml), so a Windows-shaped path reaching switchboard's own process
// always came from the Windows side of a WSL install, over its clipboard or drag-and-drop bridge.
func translateWindows(p string) string {
	if !isWSL() {
		return ""
	}
	out, err := wslpath(p)
	if err != nil {
		return ""
	}
	return out
}

// token is one shell-style word of text, with its byte range in the original.
type token struct {
	start, end int
	value      string
}

// words splits text into shell-style words: single quotes are literal, double quotes keep
// backslash's special meaning only before $, `, ", \ and a line break, and outside quotes
// backslash escapes the next byte. Runs of plain whitespace separate words. It is deliberately
// only as correct as a real POSIX shell would be for the one thing this package needs: telling
// apart an escaped space inside a path from one that ends it.
func words(text string) []token {
	var out []token
	var buf strings.Builder
	start := -1
	inSingle, inDouble := false, false
	flush := func(end int) {
		if start >= 0 {
			out = append(out, token{start: start, end: end, value: buf.String()})
			buf.Reset()
			start = -1
		}
	}
	i := 0
	for i < len(text) {
		c := text[i]
		switch {
		case inSingle:
			if c == '\'' {
				inSingle = false
				i++
				continue
			}
			buf.WriteByte(c)
			i++
		case inDouble:
			if c == '"' {
				inDouble = false
				i++
				continue
			}
			if c == '\\' && i+1 < len(text) && strings.IndexByte("$`\"\\\n", text[i+1]) >= 0 {
				buf.WriteByte(text[i+1])
				i += 2
				continue
			}
			buf.WriteByte(c)
			i++
		case c == '\'':
			if start < 0 {
				start = i
			}
			inSingle = true
			i++
		case c == '"':
			if start < 0 {
				start = i
			}
			inDouble = true
			i++
		case c == '\\' && i+1 < len(text):
			if start < 0 {
				start = i
			}
			buf.WriteByte(text[i+1])
			i += 2
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			flush(i)
			i++
		default:
			if start < 0 {
				start = i
			}
			buf.WriteByte(c)
			i++
		}
	}
	flush(len(text))
	return out
}
