package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/jagottsicher/switchboard/internal/gitinfo"
	"github.com/jagottsicher/switchboard/internal/sessions"
	"github.com/jagottsicher/switchboard/internal/state"
)

func withGit(s sessions.Info, g gitinfo.Info) sessions.Info {
	s.Git = &g
	return s
}

func TestFindOverlaps(t *testing.T) {
	repo := "github.com/a/b"
	a := withGit(agent("1.a", state.StatusWorking, ""), gitinfo.Info{Repo: repo, Root: "/src/a", Files: []string{"x.go", "y.go"}})
	b := withGit(agent("2.b", state.StatusWorking, ""), gitinfo.Info{Repo: repo, Root: "/src/b", Files: []string{"y.go", "z.go"}})
	// Same working tree as a: never compared with it.
	same := withGit(agent("3.c", state.StatusWorking, ""), gitinfo.Info{Repo: repo, Root: "/src/a", Files: []string{"x.go"}})
	// Another repository.
	other := withGit(agent("4.d", state.StatusWorking, ""), gitinfo.Info{Repo: "github.com/c/d", Root: "/src/d", Files: []string{"x.go"}})
	// A plain shell is no agent.
	shell := withGit(plain("5.e"), gitinfo.Info{Repo: repo, Root: "/src/e", Files: []string{"x.go"}})
	// The same repository on another host.
	remote := withGit(agent("6.f", state.StatusIdle, ""), gitinfo.Info{Repo: repo, Root: "/src/a", Files: []string{"x.go"}})
	remote.Host = "box"
	// Repositories without origin are only the same on the same machine.
	local1 := withGit(agent("7.g", state.StatusIdle, ""), gitinfo.Info{Repo: "/srv/r/.git", Root: "/srv/r", Files: []string{"q"}})
	local2 := withGit(agent("8.h", state.StatusIdle, ""), gitinfo.Info{Repo: "/srv/r/.git", Root: "/srv/r2", Files: []string{"q"}})
	local2.Host = "box"

	got := findOverlaps([]sessions.Info{a, b, same, other, shell, remote, local1, local2}, func(s sessions.Info) string { return s.Key() })
	check := func(key string, want ...string) {
		t.Helper()
		var have []string
		for _, o := range got[key] {
			have = append(have, o.other+":"+strings.Join(o.files, ","))
		}
		if strings.Join(have, " ") != strings.Join(want, " ") {
			t.Errorf("%s: %q, want %q", key, have, want)
		}
	}
	check("1.a", "2.b:y.go", "box:6.f:x.go")
	check("2.b", "1.a:y.go")
	check("3.c", "box:6.f:x.go")
	check("box:6.f", "1.a:x.go", "3.c:x.go")
	check("4.d")
	check("5.e")
	check("7.g")
	check("box:8.h")
}

func TestGitCell(t *testing.T) {
	g := &gitinfo.Info{Branch: "feature/git-column", Ahead: 2, Modified: 3}
	if w := gitCellWidth(g, 1); w != 27 {
		t.Errorf("width %d", w)
	}
	cell := ansi.Strip(gitCell(g, 1, 40))
	if cell != "feature/git-column ↑2 ~3 !1"+strings.Repeat(" ", 40-27) {
		t.Errorf("wide: %q", cell)
	}
	cell = ansi.Strip(gitCell(g, 1, 16))
	if ansi.StringWidth(cell) != 16 || !strings.HasSuffix(cell, " ↑2 ~3 !1") || !strings.HasPrefix(cell, "fea") {
		t.Errorf("narrow: %q", cell)
	}
	// Too narrow for the counts: the branch keeps a few characters.
	cell = ansi.Strip(gitCell(g, 1, 9))
	if ansi.StringWidth(cell) != 9 || !strings.HasPrefix(cell, "featu") {
		t.Errorf("very narrow: %q", cell)
	}
	if got := ansi.Strip(gitCell(&gitinfo.Info{Commit: "abc1234"}, 0, 10)); got != "@abc1234  " {
		t.Errorf("detached: %q", got)
	}
	if got := gitCell(nil, 0, 5); got != "     " {
		t.Errorf("no repository: %q", got)
	}
}

func TestGitColumnInOverview(t *testing.T) {
	repo := "github.com/a/b"
	m := loaded(t, "",
		withGit(agent("1.api", state.StatusWorking, ""), gitinfo.Info{Branch: "main", Upstream: "origin/main", Ahead: 1,
			Modified: 2, Repo: repo, Root: "/src/api", Files: []string{"go.mod", "x.go"}}),
		withGit(agent("2.web", state.StatusIdle, ""), gitinfo.Info{Branch: "fix", Repo: repo, Root: "/src/web", Files: []string{"x.go"}}),
		plain("3.sh"))
	m.width = 120
	v := ansi.Strip(m.View())
	for _, want := range []string{"GIT", "main ↑1 ~2 !1", "fix !1", "! x.go also changed in web"} {
		if !strings.Contains(v, want) {
			t.Errorf("missing %q in\n%s", want, v)
		}
	}
	for _, l := range strings.Split(v, "\n") {
		if ansi.StringWidth(l) > m.width {
			t.Errorf("line wider than %d: %q", m.width, l)
		}
	}

	// Narrow terminals leave the column out instead of squeezing the messages.
	m.width = 60
	if v := ansi.Strip(m.View()); strings.Contains(v, "GIT") {
		t.Errorf("git column at width 60:\n%s", v)
	}
}
