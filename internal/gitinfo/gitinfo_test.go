package gitinfo

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func z(fields ...string) []byte { return []byte(strings.Join(fields, "\x00") + "\x00") }

func TestParseStatus(t *testing.T) {
	tests := []struct {
		name  string
		out   []byte
		want  Info
		files []string
	}{
		{
			name: "tracking branch with changes",
			out: z("# branch.oid 1234567890abcdef", "# branch.head main", "# branch.upstream origin/main",
				"# branch.ab +2 -1",
				"1 .M N... 100644 100644 100644 aaa bbb internal/tui/view.go",
				"1 A. N... 000000 100644 100644 000 ccc new file.go",
				"1 MM N... 100644 100644 100644 aaa bbb both.go",
				"2 R. N... 100644 100644 100644 aaa bbb R100 renamed.go", "old.go",
				"u UU N... 100644 100644 100644 100644 a b c conflict.go",
				"? notes.txt"),
			want: Info{Branch: "main", Commit: "1234567", Upstream: "origin/main", Ahead: 2, Behind: 1,
				Staged: 3, Modified: 2, Untracked: 1, Unmerged: 1},
			files: []string{"internal/tui/view.go", "new file.go", "both.go", "renamed.go", "conflict.go", "notes.txt"},
		},
		{
			name: "no upstream",
			out:  z("# branch.oid 1234567890abcdef", "# branch.head feature/x"),
			want: Info{Branch: "feature/x", Commit: "1234567"},
		},
		{
			name: "detached",
			out:  z("# branch.oid abcdef1234567890", "# branch.head (detached)"),
			want: Info{Commit: "abcdef1"},
		},
		{
			name:  "no commits yet",
			out:   z("# branch.oid (initial)", "# branch.head main", "? a.go"),
			want:  Info{Branch: "main", Untracked: 1},
			files: []string{"a.go"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got Info
			files := parseStatus(tt.out, &got)
			if got.Branch != tt.want.Branch || got.Commit != tt.want.Commit || got.Upstream != tt.want.Upstream ||
				got.Ahead != tt.want.Ahead || got.Behind != tt.want.Behind || got.Staged != tt.want.Staged ||
				got.Modified != tt.want.Modified || got.Untracked != tt.want.Untracked || got.Unmerged != tt.want.Unmerged {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
			if !slices.Equal(files, tt.files) {
				t.Errorf("files %q, want %q", files, tt.files)
			}
		})
	}
}

func TestNormalizeURL(t *testing.T) {
	same := []string{
		"git@github.com:jagottsicher/switchboard.git",
		"https://github.com/jagottsicher/switchboard",
		"https://user@GitHub.com/jagottsicher/switchboard.git/",
		"ssh://git@github.com:22/jagottsicher/switchboard.git",
		"github.com:jagottsicher/switchboard",
	}
	for _, u := range same {
		if got := NormalizeURL(u); got != "github.com/jagottsicher/switchboard" {
			t.Errorf("NormalizeURL(%q) = %q", u, got)
		}
	}
	if got := NormalizeURL("/srv/git/repo.git"); got != "/srv/git/repo.git" {
		t.Errorf("local path: %q", got)
	}
	if NormalizeURL("") != "" {
		t.Error("empty URL")
	}
}

func TestCapFiles(t *testing.T) {
	var files []string
	for i := range MaxFiles + 10 {
		files = append(files, strings.Repeat("x", i+1), "dup")
	}
	got, more := capFiles(files)
	if len(got) != MaxFiles || !more {
		t.Errorf("len %d more %v", len(got), more)
	}
}

func TestPublic(t *testing.T) {
	i := Info{Branch: "main", Files: []string{"a"}, More: true, Repo: "github.com/a/b", Modified: 1}
	p := i.Public()
	if p.Files != nil || p.More || p.Repo != "" || p.Branch != "main" || p.Modified != 1 {
		t.Errorf("%+v", p)
	}
}

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com",
		"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com", "GIT_CONFIG_GLOBAL=/dev/null")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

// TestReadRealRepository runs the real git against a clone with a local commit and changes.
func TestReadRealRepository(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	base := t.TempDir()
	origin := filepath.Join(base, "origin")
	git(t, base, "init", "-q", "-b", "main", origin)
	write(t, filepath.Join(origin, "a.go"), "a")
	git(t, origin, "add", "a.go")
	git(t, origin, "commit", "-q", "-m", "first")
	clone := filepath.Join(base, "clone")
	git(t, base, "clone", "-q", origin, clone)
	write(t, filepath.Join(clone, "b.go"), "b")
	git(t, clone, "add", "b.go")
	git(t, clone, "commit", "-q", "-m", "second")
	write(t, filepath.Join(clone, "a.go"), "changed")
	write(t, filepath.Join(clone, "c.go"), "new")
	sub := filepath.Join(clone, "sub")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}

	info, ok := Read(context.Background(), sub)
	if !ok || info.Error != "" {
		t.Fatalf("Read: %v %+v", ok, info)
	}
	if info.Branch != "main" || info.Upstream != "origin/main" || info.Ahead != 1 || info.Behind != 0 ||
		info.Modified != 1 || info.Untracked != 1 || len(info.Commit) != 7 {
		t.Errorf("%+v", info)
	}
	if info.Root != clone && !strings.HasSuffix(info.Root, "/clone") {
		t.Errorf("root %q", info.Root)
	}
	if info.Repo != filepath.Clean(origin) {
		t.Errorf("repo %q, want the origin path", info.Repo)
	}
	files := slices.Clone(info.Files)
	slices.Sort(files)
	if !slices.Equal(files, []string{"a.go", "b.go", "c.go"}) {
		t.Errorf("files %q", files)
	}
	if _, err := os.Stat(filepath.Join(clone, ".git", "index.lock")); err == nil {
		t.Error("index.lock left behind")
	}

	// A branch that was never pushed: its commits count too, but not those already on origin.
	git(t, clone, "switch", "-q", "-c", "feature/x")
	write(t, filepath.Join(clone, "d.go"), "d")
	git(t, clone, "add", "d.go")
	git(t, clone, "commit", "-q", "-m", "third")
	git(t, clone, "stash", "-q", "--include-untracked")
	info, _ = Read(context.Background(), clone)
	files = slices.Clone(info.Files)
	slices.Sort(files)
	if info.Branch != "feature/x" || info.Upstream != "" || !slices.Equal(files, []string{"b.go", "d.go"}) {
		t.Errorf("unpushed branch: %+v", info)
	}

	if _, ok := Read(context.Background(), base); ok {
		t.Error("a directory outside a repository counts as one")
	}
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestCacheReturnsOldStateWhileReading(t *testing.T) {
	calls := 0
	release := make(chan struct{})
	oldRun, oldNow := runGit, now
	defer func() { runGit, now = oldRun, oldNow }()
	clock := time.Unix(1000, 0)
	now = func() time.Time { return clock }
	runGit = func(ctx context.Context, dir string, args ...string) ([]byte, error) {
		switch args[0] {
		case "rev-parse":
			calls++
			if calls > 1 {
				<-release
			}
			return []byte("/r\n/r/.git\n"), nil
		case "status":
			if calls > 1 {
				return z("# branch.oid 1234567890", "# branch.head second"), nil
			}
			return z("# branch.oid 1234567890", "# branch.head first"), nil
		}
		return nil, exec.ErrNotFound
	}
	var c Cache
	if got := c.Lookup([]string{"/r"}); got["/r"].Branch != "first" {
		t.Fatalf("first lookup: %+v", got)
	}
	clock = clock.Add(ttl)
	// The second read blocks; the old state comes back at once.
	if got := c.Lookup([]string{"/r"}); got["/r"].Branch != "first" {
		t.Fatalf("lookup while reading: %+v", got)
	}
	close(release)
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if got := c.Lookup([]string{"/r"}); got["/r"].Branch == "second" {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("the background read never arrived")
}

func TestReadTimeout(t *testing.T) {
	oldRun := runGit
	defer func() { runGit = oldRun }()
	runGit = func(ctx context.Context, dir string, args ...string) ([]byte, error) {
		if args[0] == "rev-parse" {
			return []byte("/r\n/r/.git\n"), nil
		}
		<-ctx.Done()
		return nil, ctx.Err()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	info, ok := Read(ctx, "/r")
	if !ok || info.Error != "timeout" {
		t.Errorf("%v %+v", ok, info)
	}
}

func TestSummary(t *testing.T) {
	for _, tt := range []struct {
		in   Info
		want string
	}{
		{Info{Branch: "main", Ahead: 2, Behind: 1, Staged: 1, Modified: 3, Untracked: 2}, "main ↑2 ↓1 +1 ~3 ?2"},
		{Info{Commit: "abc1234", Unmerged: 1}, "@abc1234 =1"},
		{Info{}, "(no commits)"},
		{Info{Error: "timeout"}, "git?"},
	} {
		if got := tt.in.Summary(); got != tt.want {
			t.Errorf("%+v: %q, want %q", tt.in, got, tt.want)
		}
	}
}

// TestReadWorktree checks that worktrees of one repository without origin share their Repo, which
// git reports relative to the directory for the main working tree.
func TestReadWorktree(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	base := t.TempDir()
	main := filepath.Join(base, "main")
	git(t, base, "init", "-q", "-b", "main", main)
	git(t, main, "commit", "-q", "--allow-empty", "-m", "first")
	git(t, main, "worktree", "add", "-q", "-b", "other", filepath.Join(base, "other"))
	sub := filepath.Join(main, "sub")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	a, _ := Read(context.Background(), sub)
	b, _ := Read(context.Background(), filepath.Join(base, "other"))
	if a.Repo == "" || a.Repo != b.Repo || !filepath.IsAbs(a.Repo) || a.Root == b.Root {
		t.Errorf("main %+v, worktree %+v", a, b)
	}
}
