// Package gitinfo reads the git state of the working directories of sessions: the branch, how far
// it is ahead of or behind its upstream, what is changed, and which files a session touched, so
// that the overview can warn when two agents change the same files in different clones.
//
// It never fetches and never takes the index lock (GIT_OPTIONAL_LOCKS=0), so that it does not get
// in the way of the agents' own git commands. Ahead and behind compare with the upstream branch
// as it was last fetched.
package gitinfo

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Info is the git state of one working tree.
type Info struct {
	// Branch is the checked-out branch, empty when HEAD is detached.
	Branch string `json:"branch,omitempty"`
	// Commit is the abbreviated commit of HEAD, empty in a repository without commits.
	Commit string `json:"commit,omitempty"`
	// Upstream is the branch the checked-out branch tracks, such as origin/main.
	Upstream string `json:"upstream,omitempty"`
	// Ahead and Behind count the commits HEAD and the upstream have that the other lacks.
	Ahead  int `json:"ahead,omitempty"`
	Behind int `json:"behind,omitempty"`
	// Staged, Modified, Untracked and Unmerged count the changed paths of the working tree.
	Staged    int `json:"staged,omitempty"`
	Modified  int `json:"modified,omitempty"`
	Untracked int `json:"untracked,omitempty"`
	Unmerged  int `json:"unmerged,omitempty"`
	// Repo identifies the repository across clones and hosts: its origin URL in a normalized
	// form, or the path of its git directory when it has no origin.
	Repo string `json:"repo,omitempty"`
	// Root is the top directory of the working tree.
	Root string `json:"root,omitempty"`
	// Files are the paths, relative to Root, that are not pushed: changed in the working tree or
	// in commits that no remote branch has. At most MaxFiles; More tells that
	// there were more.
	Files []string `json:"files,omitempty"`
	More  bool     `json:"more,omitempty"`
	// Error is set when git could not be read in time; the rest is then empty.
	Error string `json:"error,omitempty"`
}

// Dirty reports whether the working tree has changes.
func (i Info) Dirty() bool {
	return i.Staged+i.Modified+i.Untracked+i.Unmerged > 0
}

// Summary is the git state in a few characters, such as "main ↑2 ↓1 +1 ~3 ?2": the branch (or
// @commit when HEAD is detached), commits ahead of and behind the upstream, and staged, modified,
// unmerged and untracked paths.
func (i Info) Summary() string {
	if i.Error != "" {
		return "git?"
	}
	parts := []string{i.Branch}
	switch {
	case i.Branch != "":
	case i.Commit != "":
		parts[0] = "@" + i.Commit
	default:
		parts[0] = "(no commits)"
	}
	for _, c := range []struct {
		n    int
		sign string
	}{{i.Ahead, "↑"}, {i.Behind, "↓"}, {i.Staged, "+"}, {i.Modified, "~"}, {i.Unmerged, "="}, {i.Untracked, "?"}} {
		if c.n > 0 {
			parts = append(parts, c.sign+strconv.Itoa(c.n))
		}
	}
	return strings.Join(parts, " ")
}

// Public returns i without what only the owner of the machine should see: the changed files and
// the origin URL, which may carry the name of a private repository.
func (i Info) Public() Info {
	i.Files, i.More, i.Repo = nil, false, ""
	return i
}

// MaxFiles caps Files, since the list of sessions is sent to remote overviews on every change.
const MaxFiles = 200

const (
	// timeout bounds all git commands for one directory together.
	timeout = 2 * time.Second
	// ttl is how long a result is used before it is read again. An older one is still returned
	// while the new one is read in the background, so that a slow repository never holds up the
	// list.
	ttl = 10 * time.Second
	// parallel limits how many directories are read at the same time.
	parallel = 4
)

// Swappable for tests.
var (
	runGit = func(ctx context.Context, dir string, args ...string) ([]byte, error) {
		cmd := exec.CommandContext(ctx, "git", append([]string{"-C", dir}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_OPTIONAL_LOCKS=0", "GIT_TERMINAL_PROMPT=0", "LC_ALL=C")
		var out bytes.Buffer
		cmd.Stdout = &out
		err := cmd.Run()
		return out.Bytes(), err
	}
	now = time.Now
)

// errNotRepo tells that a directory is not inside a git working tree.
var errNotRepo = errors.New("not a git repository")

// Read reads the git state of dir. It returns false when dir is not inside a working tree.
func Read(ctx context.Context, dir string) (Info, bool) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	info, err := read(ctx, dir)
	if errors.Is(err, errNotRepo) {
		return Info{}, false
	}
	if err != nil {
		if ctx.Err() != nil {
			return Info{Error: "timeout"}, true
		}
		return Info{Error: firstLine(err.Error())}, true
	}
	return info, true
}

func read(ctx context.Context, dir string) (Info, error) {
	// Without --path-format=absolute, which needs git 2.31, the common dir may come relative to
	// dir.
	out, err := runGit(ctx, dir, "rev-parse", "--show-toplevel", "--git-common-dir")
	if err != nil {
		if ctx.Err() != nil {
			return Info{}, ctx.Err()
		}
		return Info{}, errNotRepo
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) < 2 || lines[0] == "" {
		// A bare repository or the inside of a git directory has no working tree.
		return Info{}, errNotRepo
	}
	common := lines[1]
	if !filepath.IsAbs(common) {
		common = filepath.Join(dir, common)
	}
	// The relative form keeps symbolic links of dir that git resolves in the absolute one, such
	// as /var and /private/var on macOS.
	if real, err := filepath.EvalSymlinks(common); err == nil {
		common = real
	}
	info := Info{Root: lines[0], Repo: filepath.Clean(common)}
	out, err = runGit(ctx, info.Root, "status", "--porcelain=v2", "--branch", "-z", "--untracked-files=normal")
	if err != nil {
		return Info{}, err
	}
	files := parseStatus(out, &info)
	origin := false
	if url, err := runGit(ctx, info.Root, "config", "--get", "remote.origin.url"); err == nil {
		if u := NormalizeURL(strings.TrimSpace(string(url))); u != "" {
			info.Repo, origin = u, true
		}
	}
	// The files of commits that no remote branch has yet, whether the branch tracks one or not:
	// feature branches are often never pushed. Without a remote, every commit would count.
	if origin {
		if out, err := runGit(ctx, info.Root, "log", "--format=", "--name-only", "-z", "HEAD", "--not", "--remotes"); err == nil {
			files = append(files, splitZ(out)...)
		}
	}
	info.Files, info.More = capFiles(files)
	return info, nil
}

// parseStatus fills the branch and the counts of info from the output of
// git status --porcelain=v2 --branch -z and returns the changed paths.
func parseStatus(out []byte, info *Info) []string {
	var files []string
	fields := splitZ(out)
	for i := 0; i < len(fields); i++ {
		f := fields[i]
		switch {
		case strings.HasPrefix(f, "# branch.oid "):
			if oid := strings.TrimPrefix(f, "# branch.oid "); oid != "(initial)" {
				info.Commit = oid[:min(len(oid), 7)]
			}
		case strings.HasPrefix(f, "# branch.head "):
			if head := strings.TrimPrefix(f, "# branch.head "); head != "(detached)" {
				info.Branch = head
			}
		case strings.HasPrefix(f, "# branch.upstream "):
			info.Upstream = strings.TrimPrefix(f, "# branch.upstream ")
		case strings.HasPrefix(f, "# branch.ab "):
			for _, n := range strings.Fields(strings.TrimPrefix(f, "# branch.ab ")) {
				v, _ := strconv.Atoi(n[1:])
				if n[0] == '+' {
					info.Ahead = v
				} else {
					info.Behind = v
				}
			}
		case strings.HasPrefix(f, "1 "), strings.HasPrefix(f, "2 "):
			// 1 XY sub mH mI mW hH hI path, or 2 … X-score path, followed by the original
			// path as a field of its own.
			parts := strings.SplitN(f, " ", 9)
			if f[0] == '2' {
				parts = strings.SplitN(f, " ", 10)
				i++ // the original path
			}
			if len(parts) < 9 || len(parts[1]) != 2 {
				continue
			}
			if parts[1][0] != '.' {
				info.Staged++
			}
			if parts[1][1] != '.' {
				info.Modified++
			}
			files = append(files, parts[len(parts)-1])
		case strings.HasPrefix(f, "u "):
			info.Unmerged++
			if parts := strings.SplitN(f, " ", 11); len(parts) == 11 {
				files = append(files, parts[10])
			}
		case strings.HasPrefix(f, "? "):
			info.Untracked++
			files = append(files, f[2:])
		}
	}
	return files
}

func splitZ(out []byte) []string {
	var fields []string
	for _, f := range strings.Split(string(out), "\x00") {
		if f != "" {
			fields = append(fields, f)
		}
	}
	return fields
}

// capFiles sorts out duplicates and keeps at most MaxFiles paths.
func capFiles(files []string) ([]string, bool) {
	seen := map[string]bool{}
	var out []string
	for _, f := range files {
		if !seen[f] {
			seen[f] = true
			out = append(out, f)
		}
	}
	if len(out) > MaxFiles {
		return out[:MaxFiles], true
	}
	return out, false
}

// NormalizeURL turns the forms of one remote URL into the same string: scheme, user and port are
// dropped, a trailing .git and slash too, and the host is lowercased, so that
// git@github.com:a/b.git and https://github.com/a/b are the same repository.
func NormalizeURL(u string) string {
	u = strings.TrimSpace(u)
	if u == "" {
		return ""
	}
	if i := strings.Index(u, "://"); i >= 0 {
		u = u[i+3:]
	} else if i := strings.Index(u, ":"); i >= 0 && !strings.Contains(u[:i], "/") {
		// scp-like: [user@]host:path
		u = u[:i] + "/" + u[i+1:]
	} else {
		// A local path.
		return filepath.Clean(u)
	}
	if i := strings.Index(u, "@"); i >= 0 && i < strings.Index(u+"/", "/") {
		u = u[i+1:]
	}
	host, rest, _ := strings.Cut(u, "/")
	if h, _, ok := strings.Cut(host, ":"); ok {
		host = h
	}
	rest = strings.TrimSuffix(strings.TrimSuffix(rest, "/"), ".git")
	return strings.ToLower(host) + "/" + rest
}

func firstLine(s string) string {
	s, _, _ = strings.Cut(strings.TrimSpace(s), "\n")
	return s
}

// Cache reads directories at most every ttl and returns the last result while a new one is read.
type Cache struct {
	mu      sync.Mutex
	entries map[string]*entry
}

type entry struct {
	info    Info
	repo    bool
	at      time.Time
	reading bool
}

// Lookup returns the git state of each directory in dirs that is inside a working tree. A
// directory read for the first time is read before Lookup returns, all of them in parallel and
// within the timeout; one that was read before returns its last state and is read again in the
// background when that is older than the ttl.
func (c *Cache) Lookup(dirs []string) map[string]Info {
	c.mu.Lock()
	if c.entries == nil {
		c.entries = map[string]*entry{}
	}
	var first, again []string
	seen := map[string]bool{}
	for _, d := range dirs {
		if d == "" || seen[d] {
			continue
		}
		seen[d] = true
		e, ok := c.entries[d]
		switch {
		case !ok:
			c.entries[d] = &entry{reading: true}
			first = append(first, d)
		case !e.reading && now().Sub(e.at) >= ttl:
			e.reading = true
			again = append(again, d)
		}
	}
	c.mu.Unlock()

	if len(again) > 0 {
		go c.readAll(again)
	}
	c.readAll(first)

	c.mu.Lock()
	defer c.mu.Unlock()
	out := map[string]Info{}
	for d := range seen {
		if e := c.entries[d]; e != nil && e.repo {
			out[d] = e.info
		}
	}
	// Directories no session uses any more are forgotten.
	for d, e := range c.entries {
		if !seen[d] && !e.reading && now().Sub(e.at) >= 10*ttl {
			delete(c.entries, d)
		}
	}
	return out
}

func (c *Cache) readAll(dirs []string) {
	sem := make(chan struct{}, parallel)
	var wg sync.WaitGroup
	for _, d := range dirs {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			info, repo := Read(context.Background(), d)
			c.mu.Lock()
			c.entries[d] = &entry{info: info, repo: repo, at: now()}
			c.mu.Unlock()
		}()
	}
	wg.Wait()
}
