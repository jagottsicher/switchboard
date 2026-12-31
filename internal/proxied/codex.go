package proxied

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
)

// Codex takes the address of its service only from its configuration. A session gets one of its own
// through a profile: a file next to the configuration, which --profile lays on top of it. The provider
// stays the one of OpenAI, so the conversations stay together with those from before, and the address,
// which holds the secret of the relay, appears in no command line.
//
// Codex writes what the user changes in a session, such as the model, into the profile it runs with.
// That goes back to the profile that the user chose, or to one that all these sessions start from.

// CodexProfile is such a file.
type CodexProfile struct {
	Name string // as given to --profile
	Home string // the directory of the configuration of Codex
	From string // the profile that the user chose; empty for DefaultCodexProfile
}

// DefaultCodexProfile keeps what the user changed in sessions behind a proxy.
const DefaultCodexProfile = "switchboard"

// codexProfile matches the names of the files that this package writes.
var codexProfile = regexp.MustCompile(`^switchboard-[0-9a-f]{12}$`)

// NewCodexProfile returns a name for the profile of a new session.
func NewCodexProfile() (string, error) {
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return "switchboard-" + hex.EncodeToString(b), nil
}

const profileSuffix = ".config.toml"

// codexBaseURL matches the line that this package replaces.
var codexBaseURL = regexp.MustCompile(`(?m)^[ \t]*openai_base_url[ \t]*=.*\n?`)

// saveCodexProfile replaces the content of file, which other sessions may read at any moment.
func saveCodexProfile(file, content string) error {
	if real, err := filepath.EvalSymlinks(file); err == nil {
		file = real
	}
	tmp, err := os.CreateTemp(filepath.Dir(file), ".switchboard-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.WriteString(content)
	if err := errors.Join(err, tmp.Close()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), file)
}

// write creates the file with url as the address and returns a function that removes it and keeps what
// Codex changed in it.
func (p CodexProfile) write(url string) (remove func(), err error) {
	if !codexProfile.MatchString(p.Name) || strings.ContainsAny(p.From, `/\`) {
		return nil, fmt.Errorf("invalid profile %q", p.Name)
	}
	p.removeStale()
	name := p.From
	if name == "" {
		name = DefaultCodexProfile
	}
	source := filepath.Join(p.Home, name+profileSuffix)
	data, err := os.ReadFile(source)
	if err != nil && (p.From != "" || !errors.Is(err, fs.ErrNotExist)) {
		return nil, fmt.Errorf("the profile %s of Codex: %w", name, err)
	}
	before := string(data)
	address := codexBaseURL.FindString(before) // which the user may have set for other sessions
	settings := codexBaseURL.ReplaceAllString(before, "")
	// Top-level keys must come before the first table.
	head := fmt.Sprintf("# Written by switchboard for the process %d, and removed when it ends.\nopenai_base_url = %q\n",
		os.Getpid(), url)
	file := filepath.Join(p.Home, p.Name+profileSuffix)
	f, err := os.OpenFile(file, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("%s does not exist: start Codex once without a proxy to log in", p.Home)
	}
	if err != nil {
		return nil, err
	}
	_, err = f.WriteString(head + settings)
	if err := errors.Join(err, f.Close()); err != nil {
		os.Remove(file)
		return nil, err
	}
	return func() {
		data, err := os.ReadFile(file)
		os.Remove(file)
		if err != nil {
			return
		}
		changed := codexBaseURL.ReplaceAllString(string(data), "")
		if strings.HasPrefix(changed, "# Written by switchboard") {
			_, changed, _ = strings.Cut(changed, "\n")
		}
		// A session that changed nothing must not undo what another one did in the meantime.
		if strings.TrimSpace(changed) != strings.TrimSpace(settings) {
			_ = saveCodexProfile(source, address+strings.TrimLeft(changed, "\n"))
		}
	}, nil
}

var writtenFor = regexp.MustCompile(`^# Written by switchboard for the process (\d+),`)

// removeStale removes the files of processes that ended without doing so, as when the machine stopped.
func (p CodexProfile) removeStale() {
	files, _ := filepath.Glob(filepath.Join(p.Home, "switchboard-*"+profileSuffix))
	for _, f := range files {
		if !codexProfile.MatchString(strings.TrimSuffix(filepath.Base(f), profileSuffix)) {
			continue
		}
		data, err := os.ReadFile(f)
		m := writtenFor.FindSubmatch(data)
		if err != nil || m == nil {
			continue
		}
		if pid, _ := strconv.Atoi(string(m[1])); pid > 1 && errors.Is(syscall.Kill(pid, 0), syscall.ESRCH) {
			os.Remove(f)
		}
	}
}
