package tui

import (
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/jagottsicher/switchboard/internal/gitinfo"
	"github.com/jagottsicher/switchboard/internal/sessions"
)

var (
	styleBranch    = lipgloss.NewStyle().Foreground(lipgloss.Color("141"))
	styleAhead     = lipgloss.NewStyle().Foreground(lipgloss.Color("39"))
	styleBehind    = lipgloss.NewStyle().Foreground(lipgloss.Color("208"))
	styleStaged    = lipgloss.NewStyle().Foreground(lipgloss.Color("34"))
	styleModified  = lipgloss.NewStyle().Foreground(lipgloss.Color("214"))
	styleUnmerged  = lipgloss.NewStyle().Foreground(lipgloss.Color("1"))
	styleOverlap   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("1"))
	colGitMax      = 28
	colGitMinInfo  = 16 // the message column keeps at least this width before the git column is left out
	branchMinWidth = 6
)

// gitPart is a piece of the git cell with its style.
type gitPart struct {
	text  string
	style lipgloss.Style
}

// gitOverlap is another agent's working tree of the same repository that changed some of the
// same files.
type gitOverlap struct {
	other string   // the session as the overview shows it
	files []string // the files both changed, sorted
}

// gitParts returns the pieces of the git cell after the branch: ahead, behind, staged, modified,
// unmerged and untracked counts, and the number of files another agent changed too.
func gitParts(g *gitinfo.Info, overlap int) []gitPart {
	var parts []gitPart
	add := func(n int, sign string, style lipgloss.Style) {
		if n > 0 {
			parts = append(parts, gitPart{fmt.Sprintf("%s%d", sign, n), style})
		}
	}
	add(g.Ahead, "↑", styleAhead)
	add(g.Behind, "↓", styleBehind)
	add(g.Staged, "+", styleStaged)
	add(g.Modified, "~", styleModified)
	add(g.Unmerged, "=", styleUnmerged)
	add(g.Untracked, "?", styleDim)
	add(overlap, "!", styleOverlap)
	return parts
}

// gitHead is the branch, or @commit when HEAD is detached, with its style.
func gitHead(g *gitinfo.Info) gitPart {
	switch {
	case g.Error != "":
		return gitPart{"git?", styleDim}
	case g.Branch != "":
		return gitPart{g.Branch, styleBranch}
	case g.Commit != "":
		return gitPart{"@" + g.Commit, styleDim}
	}
	return gitPart{"(no commits)", styleDim}
}

// gitCellWidth is the width the git cell of g needs unshortened.
func gitCellWidth(g *gitinfo.Info, overlap int) int {
	if g == nil {
		return 0
	}
	w := ansi.StringWidth(gitHead(g).text)
	for _, p := range gitParts(g, overlap) {
		w += 1 + ansi.StringWidth(p.text)
	}
	return w
}

// gitCell renders the git cell of g in width cells, such as "main ↑2 ~3 !1". The branch is
// shortened first; the counts are dropped from the right only when even a short branch leaves no
// room for them.
func gitCell(g *gitinfo.Info, overlap, width int) string {
	if g == nil || width <= 0 {
		return spaces(max(width, 0))
	}
	head := gitHead(g)
	parts := gitParts(g, overlap)
	tail := func() int {
		w := 0
		for _, p := range parts {
			w += 1 + ansi.StringWidth(p.text)
		}
		return w
	}
	for len(parts) > 0 && width-tail() < min(branchMinWidth, ansi.StringWidth(head.text)) {
		parts = parts[:len(parts)-1]
	}
	room := max(width-tail(), 1)
	var b strings.Builder
	b.WriteString(head.style.Render(sessions.Shorten(head.text, room)))
	used := min(ansi.StringWidth(head.text), room)
	for _, p := range parts {
		b.WriteString(" " + p.style.Render(p.text))
		used += 1 + ansi.StringWidth(p.text)
	}
	return b.String() + spaces(max(width-used, 0))
}

// gitWidth returns the width of the git column for the visible sessions, or 0 when none is in a
// repository or the terminal leaves the message column too little room for it.
func (m Model) gitWidth(infoW int) int {
	w := 0
	for _, s := range m.visible {
		w = max(w, gitCellWidth(s.Git, len(m.overlapFiles(s))))
	}
	if w == 0 {
		return 0
	}
	w = max(min(w, colGitMax), len("GIT"))
	if infoW-w-gap < colGitMinInfo {
		return 0
	}
	return w
}

// gitTitle describes the git state of s for the title of the session view, such as
// "· feature/x → upstream/x ↑2 ~3 ". The upstream is left out when it is the branch of the
// same name on origin.
func gitTitle(g *gitinfo.Info) string {
	if g == nil {
		return ""
	}
	head := gitHead(g)
	t := styleDim.Render("· ") + head.style.Render(head.text)
	if g.Upstream != "" && g.Upstream != "origin/"+g.Branch {
		t += styleDim.Render(" → " + g.Upstream)
	}
	for _, p := range gitParts(g, 0) {
		t += " " + p.style.Render(p.text)
	}
	return t + styleDim.Render(" ")
}

// overlapTitles describe the overlaps of a session for the title of the session view, each in a
// long and a short form: "· ! Money.java, Invoice.java also changed in 2.web " and
// "· ! 2 files also changed in 2.web ".
func overlapTitles(overlaps []gitOverlap) (long, short []string) {
	for _, o := range overlaps {
		names := make([]string, 0, 2)
		for _, f := range o.files[:min(len(o.files), 2)] {
			names = append(names, path.Base(f))
		}
		list := strings.Join(names, ", ")
		if len(o.files) > 2 {
			list += fmt.Sprintf(" +%d", len(o.files)-2)
		}
		noun := "files"
		if len(o.files) == 1 {
			noun = "file"
		}
		render := func(what string) string {
			return styleDim.Render("· ") + styleOverlap.Render(fmt.Sprintf("! %s also changed in %s", what, o.other)) +
				styleDim.Render(" ")
		}
		long = append(long, render(list))
		short = append(short, render(fmt.Sprintf("%d %s", len(o.files), noun)))
	}
	return long, short
}

// shortLabel names a session by its screen name without the process ID, with its host, as the
// warnings about overlapping changes do.
func (m Model) shortLabel(s sessions.Info) string {
	name := s.Name
	if name == "" {
		_, name, _ = strings.Cut(s.ID, ".")
	}
	if name == "" {
		return m.displayKey(s)
	}
	if s.Host == "" {
		return name
	}
	return m.hostLabel(s.Host) + ":" + name
}

// overlapFiles returns the files of s that another agent changed too, each once.
func (m Model) overlapFiles(s sessions.Info) []string {
	var files []string
	for _, o := range m.overlap[s.Key()] {
		files = append(files, o.files...)
	}
	slices.Sort(files)
	return slices.Compact(files)
}

// findOverlaps finds agents that changed the same files of one repository in different working
// trees, on this machine or on others, before their changes meet in a merge. Two agents in the
// same working tree always share their changes, so they are not compared. label names a session
// as the overview shows it.
func findOverlaps(all []sessions.Info, label func(sessions.Info) string) map[string][]gitOverlap {
	type tree struct {
		s     sessions.Info
		root  string
		files map[string]bool
	}
	byRepo := map[string][]tree{}
	for _, s := range all {
		g := s.Git
		if !s.IsAgent() || g == nil || g.Error != "" || g.Repo == "" || len(g.Files) == 0 {
			continue
		}
		repo := g.Repo
		if strings.HasPrefix(repo, "/") {
			// A repository without origin is only known by its path, which is only the same
			// repository on the same machine.
			repo = s.Host + "|" + repo
		}
		files := map[string]bool{}
		for _, f := range g.Files {
			files[f] = true
		}
		byRepo[repo] = append(byRepo[repo], tree{s, s.Host + "|" + g.Root, files})
	}
	out := map[string][]gitOverlap{}
	for _, trees := range byRepo {
		for i, a := range trees {
			for j, b := range trees {
				if i == j || a.root == b.root {
					continue
				}
				var both []string
				for f := range a.files {
					if b.files[f] {
						both = append(both, f)
					}
				}
				if len(both) > 0 {
					slices.Sort(both)
					out[a.s.Key()] = append(out[a.s.Key()], gitOverlap{other: label(b.s), files: both})
				}
			}
		}
	}
	for k := range out {
		slices.SortFunc(out[k], func(x, y gitOverlap) int { return strings.Compare(x.other, y.other) })
	}
	return out
}
