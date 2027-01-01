package state

import (
	"encoding/json"
	"errors"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// A screen session can be renamed while it runs (screen -X sessionname). Its ID, "<pid>.<name>",
// changes then, but not in $STY of the processes that run in it: their hooks and tools go on
// reporting under the ID from before. What tells that both are the same session is the PID,
// together with the start of the process, as PIDs are used again.
//
// The names file remembers the running sessions by PID. Everything stored about a session stays
// under the ID it was first seen with, its key, so that nothing has to move when it is renamed.

// sessionNames is what is known about the ID of one running session.
type sessionNames struct {
	// Key is the ID the files of the session are stored under.
	Key string `json:"key"`
	// ID is the current ID, from the latest listing.
	ID string `json:"id"`
	// Start identifies the process of the session among all that ever had its PID.
	Start string `json:"start"`
	// Followed is the ID that the teams know the session by; it differs from ID until they have
	// been changed.
	Followed string `json:"followed"`
	// Past are the IDs the session had before.
	Past []string `json:"past,omitempty"`
}

// Rename is a session that has a new ID.
type Rename struct{ Old, New string }

// namesPath is the names file of this machine: machines that share their home directory have
// PIDs of their own.
func namesPath(dir string) string {
	h, _ := os.Hostname()
	if h == "" {
		h = "local"
	}
	return filepath.Join(dir, "names-"+fileName(h)+".json")
}

func readNames(dir string) map[string]sessionNames {
	names := map[string]sessionNames{}
	if data, err := os.ReadFile(namesPath(dir)); err == nil {
		// A damaged file only costs the renames it knew; it is written anew.
		if json.Unmarshal(data, &names) != nil || names == nil {
			return map[string]sessionNames{}
		}
	}
	return names
}

// sessionPID returns the PID of a session ID "<pid>.<name>", or "".
func sessionPID(id string) string {
	pid, _, ok := strings.Cut(id, ".")
	if !ok || pid == "" || strings.Trim(pid, "0123456789") != "" {
		return ""
	}
	return pid
}

// SameSession reports whether two IDs of sessions that both run belong to the same one, whatever
// it is called.
func SameSession(a, b string) bool {
	pid := sessionPID(a)
	return a == b || (pid != "" && pid == sessionPID(b))
}

// find returns what names knows about the session with the given ID, current or from before.
func find(names map[string]sessionNames, id string) (sessionNames, bool) {
	n, ok := names[sessionPID(id)]
	if !ok {
		return n, false
	}
	// The process is only looked at when the names differ: without that, a session that got the
	// PID of an ended one has the same ID, and so the same files, anyway.
	if n.Key == id && n.ID == id {
		return n, true
	}
	return n, n.Start != "" && n.Start == processStart(sessionPID(id))
}

// SessionKey returns the ID that the files of the session with the given ID are stored under in the
// state directory dir: the first ID it was seen with.
func SessionKey(dir, id string) string {
	if n, ok := find(readNames(dir), id); ok {
		return n.Key
	}
	return id
}

// CurrentSession returns the current ID of the session that has or had the given ID, such as the
// one in $STY of a process that runs in it. An ID that is not known is returned as it is.
func CurrentSession(dir, id string) string {
	if n, ok := find(readNames(dir), id); ok {
		return n.ID
	}
	return id
}

// SessionIDs returns all IDs that the session with the given ID is known to have had.
func SessionIDs(dir, id string) []string {
	if n, ok := find(readNames(dir), id); ok {
		return append(slices.Clone(n.Past), n.ID)
	}
	return []string{id}
}

// SessionRuns reports whether the process that the ID of session names still runs and is the user's
// own, unlike most that get the same PID after a restart of the machine. The state of such
// a session is kept even when it is not listed: it may belong to something that only another
// version of switchboard lists. Swappable for tests.
var SessionRuns = func(session string) bool {
	pid, err := strconv.Atoi(sessionPID(session))
	return err == nil && pid > 0 && syscall.Kill(pid, 0) == nil
}

// SyncSessions records the IDs of the running sessions, as just listed. For sessions that have a
// new name, it calls follow, until that succeeds once. relist lists the sessions again: of two
// listings recorded at the same time, the older one must not undo the newer.
func SyncSessions(dir string, ids []string, relist func() ([]string, error), follow func(renames []Rename, running []string) error) error {
	if changed, _ := syncNames(readNames(dir), ids); !changed {
		return nil
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	path := namesPath(dir)
	unlock, err := lockFile(strings.TrimSuffix(path, ".json") + ".lock")
	if err != nil {
		return err
	}
	defer unlock()
	if ids, err = relist(); err != nil {
		return err
	}
	save := func(names map[string]sessionNames) error {
		data, err := json.MarshalIndent(names, "", "  ")
		if err != nil {
			return err
		}
		return writeAtomic(path, append(data, '\n'))
	}
	names := readNames(dir)
	changed, renames := syncNames(names, ids)
	if !changed {
		return nil
	}
	// The new IDs are in place before the teams change, and stay there if that fails.
	if err := save(names); err != nil || len(renames) == 0 {
		return err
	}
	if err := follow(renames, ids); err != nil {
		return err
	}
	for pid, n := range names {
		n.Followed = n.ID
		names[pid] = n
	}
	return save(names)
}

// syncNames brings names up to date with the IDs of the running sessions. It reports whether there
// is anything to do, and which sessions the teams know by an old ID.
func syncNames(names map[string]sessionNames, ids []string) (changed bool, renames []Rename) {
	listed := map[string]bool{}
	for _, id := range ids {
		pid := sessionPID(id)
		if pid == "" {
			continue
		}
		listed[pid] = true
		n, known := names[pid]
		if known && (n.ID != id || n.Key != id) {
			known = n.Start != "" && n.Start == processStart(pid)
		}
		switch {
		case !known:
			n = sessionNames{Key: id, ID: id, Start: processStart(pid), Followed: id}
			changed = true
		case n.ID != id:
			if !slices.Contains(n.Past, n.ID) {
				n.Past = append(n.Past, n.ID)
			}
			n.ID = id
			changed = true
		}
		if n.Followed != n.ID {
			renames = append(renames, Rename{Old: n.Followed, New: n.ID})
			changed = true
		}
		names[pid] = n
	}
	// A session that is not listed may only be out of sight, with another SCREENDIR.
	for _, pid := range slices.Collect(maps.Keys(names)) {
		if listed[pid] {
			continue
		}
		if start := processStart(pid); start == "" || start != names[pid].Start {
			delete(names, pid)
			changed = true
		}
	}
	return changed, renames
}

// processStart identifies the start of the process pid, "" if there is none. Swappable for tests.
var processStart = func(pid string) string {
	data, err := os.ReadFile("/proc/" + pid + "/stat")
	if err != nil {
		if _, perr := os.Stat("/proc/self/stat"); perr == nil && errors.Is(err, fs.ErrNotExist) {
			return ""
		}
		return psStart(pid)
	}
	boot, _ := os.ReadFile("/proc/sys/kernel/random/boot_id")
	// The start is the 22nd field, counted from the boot; the second, the name, may contain
	// spaces and ends with the last ")".
	s := string(data)
	f := strings.Fields(s[strings.LastIndexByte(s, ')')+1:])
	if len(f) < 20 {
		return ""
	}
	return strings.TrimSpace(string(boot)) + "/" + f[19]
}

// psStarts keeps what psStart found for a moment, as one hook asks several times.
var psStarts struct {
	sync.Mutex
	at    time.Time
	start map[string]string
}

// psStart is processStart where there is no /proc. The time zone and the locale are fixed, so that
// all processes of switchboard agree.
func psStart(pid string) string {
	psStarts.Lock()
	defer psStarts.Unlock()
	if psStarts.start == nil || time.Since(psStarts.at) > 10*time.Second {
		psStarts.start, psStarts.at = map[string]string{}, time.Now()
	}
	if s, ok := psStarts.start[pid]; ok {
		return s
	}
	cmd := exec.Command("ps", "-o", "lstart=", "-p", pid)
	cmd.Env = append(os.Environ(), "TZ=UTC0", "LC_ALL=C")
	out, _ := cmd.Output()
	psStarts.start[pid] = strings.TrimSpace(string(out))
	return psStarts.start[pid]
}

// ProcessStart identifies the start of a running process, also across restarts of the machine, or
// is "" if there is no such process.
func ProcessStart(pid int) string { return processStart(strconv.Itoa(pid)) }

// ParentPID returns the parent of process pid, or 0 if there is no such process.
func ParentPID(pid int) int {
	if data, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat"); err == nil {
		if f := strings.Fields(string(data[strings.LastIndexByte(string(data), ')')+1:])); len(f) > 1 {
			n, _ := strconv.Atoi(f[1])
			return n
		}
	}
	cmd := exec.Command("ps", "-o", "ppid=", "-p", strconv.Itoa(pid))
	cmd.WaitDelay = time.Second
	out, _ := cmd.Output()
	n, _ := strconv.Atoi(strings.TrimSpace(string(out)))
	return n
}

// herdrEnv are the variables that herdr-core sets in its terminals.
var herdrEnv = []string{"HC_TERMINAL_ID", "HC_TERMINAL_SOCKET", "HC_SCOPE", "HC_SOCKET", "HC_SESSION", "OSC7577_TOKEN"}

// ServerEnv returns the environment of this process for what outlives the terminal it runs in, without
// the variables of herdr-core. With them, herdr-core would end it together with the terminal when it
// loses that, the agents in it would take it for their session, and its own command would talk to the
// wrong core.
func ServerEnv() []string {
	return slices.DeleteFunc(os.Environ(), func(e string) bool {
		name, _, _ := strings.Cut(e, "=")
		return slices.Contains(herdrEnv, name)
	})
}
