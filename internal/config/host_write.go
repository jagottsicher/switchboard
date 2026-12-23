package config

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// kvLine matches a key = "value" line, the only kind of line host entries use.
var kvLine = regexp.MustCompile(`^\s*([A-Za-z_][A-Za-z0-9_]*)\s*=\s*(".*")\s*$`)

// parseKV reads a key = "value" line. ok is false for anything else, such as a comment, a table
// header or a line whose value is not a quoted string.
func parseKV(line string) (key, value string, ok bool) {
	m := kvLine.FindStringSubmatch(line)
	if m == nil {
		return "", "", false
	}
	v, err := strconv.Unquote(m[2])
	if err != nil {
		return "", "", false
	}
	return m[1], v, true
}

// isHostHeader reports whether line is a [[host]] table header, ignoring surrounding whitespace.
func isHostHeader(line string) bool {
	return strings.TrimSpace(line) == "[[host]]"
}

// isTableHeader reports whether line starts a table, which ends the block before it.
func isTableHeader(line string) bool {
	return strings.HasPrefix(strings.TrimSpace(line), "[")
}

// setHostBinaryText sets binary for the host named name in content, the text of the
// configuration file: it replaces the binary line of its existing [[host]] block, adds one if
// the block has none, or appends a new block with name (and ssh, unless it is the same as name,
// which is the default) if there is no block for that host yet. It edits the text itself, so
// that comments and formatting elsewhere are left as they are.
func setHostBinaryText(content, name, ssh, binary string) string {
	var lines []string
	if strings.TrimSpace(content) != "" {
		lines = strings.Split(strings.TrimRight(content, "\n"), "\n")
	}
	binaryLine := "binary = " + strconv.Quote(binary)

	var out []string
	found := false
	for i := 0; i < len(lines); {
		line := lines[i]
		if !isHostHeader(line) {
			out = append(out, line)
			i++
			continue
		}
		start := i
		i++
		for i < len(lines) && !isTableHeader(lines[i]) {
			i++
		}
		block := lines[start:i]
		target, nameAt := false, -1
		for idx, l := range block[1:] {
			if k, v, ok := parseKV(l); ok && k == "name" {
				nameAt = idx + 1
				if v == name {
					target = true
				}
			}
		}
		if !target {
			out = append(out, block...)
			continue
		}
		found = true
		blockStart := len(out)
		replaced := false
		for _, l := range block {
			if k, _, ok := parseKV(l); ok && k == "binary" {
				out = append(out, binaryLine)
				replaced = true
				continue
			}
			out = append(out, l)
		}
		if !replaced {
			// Right after the name line, so it reads like a block that was written this way; if
			// there is none, right after the header.
			at := blockStart + max(nameAt, 0) + 1
			rest := append([]string{binaryLine}, out[at:]...)
			out = append(out[:at], rest...)
		}
	}
	if !found {
		if len(out) > 0 && strings.TrimSpace(out[len(out)-1]) != "" {
			out = append(out, "")
		}
		out = append(out, "[[host]]", "name = "+strconv.Quote(name))
		if ssh != "" && ssh != name {
			out = append(out, "ssh = "+strconv.Quote(ssh))
		}
		out = append(out, binaryLine)
	}
	if len(out) == 0 {
		return ""
	}
	return strings.Join(out, "\n") + "\n"
}

// SetHostBinary sets binary as the path of switchboard for the host named name in the
// configuration file, creating a [[host]] block for it if there is none yet (with ssh, unless it
// is the same as name). It is meant for `hosts install`, once that has already put the binary
// there: it edits the file as text to keep its comments and formatting, writes it atomically, and
// returns an error instead of writing anything that would not load back.
func SetHostBinary(name, ssh, binary string) (string, error) {
	return edit(func(content string) string { return setHostBinaryText(content, name, ssh, binary) }, nil)
}

// edit replaces the text of the configuration file with what change makes of it, atomically, and
// returns the path of the file. It writes nothing if the new text does not load, or if check, which
// may be nil, returns an error for it.
func edit(change func(content string) string, check func(Config) error) (string, error) {
	path, err := Path()
	if err != nil {
		return "", err
	}
	old, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	updated := change(string(old))
	// A configuration kept elsewhere and linked here, as dotfile managers do, stays a link: the
	// file it points to is written.
	target := path
	if real, err := filepath.EvalSymlinks(path); err == nil {
		target = real
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		return "", err
	}
	// A temporary file of its own, so that two installations at once do not write into the same
	// one.
	tmp, err := os.CreateTemp(filepath.Dir(target), ".config-*.toml")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(updated); err != nil {
		tmp.Close()
		return "", err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return "", err
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}
	c, err := load(tmp.Name())
	if err != nil {
		return "", err
	}
	if check != nil {
		if err := check(c); err != nil {
			return "", err
		}
	}
	if err := os.Rename(tmp.Name(), target); err != nil {
		return "", err
	}
	return path, nil
}
