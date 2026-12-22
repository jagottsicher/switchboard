package tui

import (
	"slices"
	"sort"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/jagottsicher/switchboard/internal/sessions"
	"github.com/jagottsicher/switchboard/internal/talk"
	"github.com/jagottsicher/switchboard/internal/teamcolor"
)

// maxLanes caps how many teams the overview draws a lane for at once; teams beyond that still
// mark their rows, through laneLayout.overflow, but share no lane of their own.
const maxLanes = 4

// unionFind groups the indices of a slice into connected components.
type unionFind struct{ parent []int }

func newUnionFind(n int) *unionFind {
	p := make([]int, n)
	for i := range p {
		p[i] = i
	}
	return &unionFind{parent: p}
}

func (u *unionFind) find(i int) int {
	for u.parent[i] != i {
		u.parent[i] = u.parent[u.parent[i]]
		i = u.parent[i]
	}
	return i
}

func (u *unionFind) union(a, b int) {
	if ra, rb := u.find(a), u.find(b); ra != rb {
		u.parent[ra] = rb
	}
}

// membershipOf returns, for every session in infos, the names of the teams of t it belongs to.
// Only infos itself is considered: a team member not currently in infos (filtered out, or on a
// host not listed) plays no part in grouping or in the lanes, since both only ever arrange what
// is on screen.
func membershipOf(infos []sessions.Info, t *talk.Teams) [][]string {
	m := make([][]string, len(infos))
	if t == nil {
		return m
	}
	for i, info := range infos {
		m[i] = t.Names(info.Key())
	}
	return m
}

// groupByTeam reorders infos so that sessions sharing a team become contiguous. Teams that overlap
// (a session that belongs to both) are merged into one block, since both could not otherwise stay
// contiguous. A block takes the position of its best-placed member -- infos is expected already
// sorted by sessions.Sort, so "best-placed" means earliest in that order -- and its other members
// keep their relative order, which is still that same rank-then-age order. A session in no team
// keeps its own position.
func groupByTeam(infos []sessions.Info, t *talk.Teams) []sessions.Info {
	if t == nil || len(t.Teams) == 0 || len(infos) < 2 {
		return infos
	}
	membership := membershipOf(infos, t)
	uf := newUnionFind(len(infos))
	firstOf := map[string]int{}
	for i, names := range membership {
		for _, name := range names {
			if j, ok := firstOf[name]; ok {
				uf.union(i, j)
			} else {
				firstOf[name] = i
			}
		}
	}
	anchor := map[int]int{}
	for i := range infos {
		r := uf.find(i)
		if a, ok := anchor[r]; !ok || i < a {
			anchor[r] = i
		}
	}
	order := make([]int, len(infos))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool {
		return anchor[uf.find(order[a])] < anchor[uf.find(order[b])]
	})
	out := make([]sessions.Info, len(infos))
	for i, idx := range order {
		out[i] = infos[idx]
	}
	return out
}

// laneGlyph is one colored box-drawing character, or a single dot for a team with only one
// visible member, that buildLanes places in a row's lane column.
type laneGlyph struct {
	color lipgloss.AdaptiveColor
	glyph string
}

// laneLayout is what listView draws to the left of each row. width is how many lane columns to
// reserve; lanes[row] holds exactly width cells, blank where no team claims that column on that
// row. overflow[row] is set when the row belongs to a team that did not get a lane of its own;
// overflowAny is set as soon as any row does, so listView knows whether to reserve a column for it.
type laneLayout struct {
	width       int
	lanes       [][]laneGlyph
	overflow    []bool
	overflowAny bool
}

// span is the range, in the rows passed to buildLanes, between a team's first and last visible
// member.
type span struct {
	name   string
	lo, hi int
}

// buildLanes lays out the lane columns for infos, in whatever order they are already in: it never
// reorders, it only decorates. Teams are assigned lanes greedily by their span's start, reusing a
// lane as soon as its previous team's span has ended, like tracks in a calendar view. The column
// width is the largest number of spans open at the same time, not the number of teams.
func buildLanes(infos []sessions.Info, t *talk.Teams) laneLayout {
	n := len(infos)
	result := laneLayout{overflow: make([]bool, n)}
	if t == nil || n == 0 {
		return result
	}
	membership := membershipOf(infos, t)

	var spans []*span
	index := map[string]int{}
	for i, names := range membership {
		for _, name := range names {
			if j, ok := index[name]; ok {
				spans[j].hi = i
				continue
			}
			index[name] = len(spans)
			spans = append(spans, &span{name: name, lo: i, hi: i})
		}
	}
	if len(spans) == 0 {
		return result
	}
	sort.SliceStable(spans, func(a, b int) bool { return spans[a].lo < spans[b].lo })

	laneEnd := make([]int, 0, maxLanes)
	lane := map[string]int{}
	var overflowed []*span
	for _, s := range spans {
		col := -1
		for c, end := range laneEnd {
			if end < s.lo {
				col = c
				break
			}
		}
		switch {
		case col >= 0:
			laneEnd[col] = s.hi
		case len(laneEnd) < maxLanes:
			col = len(laneEnd)
			laneEnd = append(laneEnd, s.hi)
		default:
			overflowed = append(overflowed, s)
			continue
		}
		lane[s.name] = col
	}

	result.width = len(laneEnd)
	result.lanes = make([][]laneGlyph, n)
	for i := range result.lanes {
		result.lanes[i] = make([]laneGlyph, result.width)
	}
	colors := teamcolor.Colors(t)
	for _, s := range spans {
		col, ok := lane[s.name]
		if !ok {
			continue // overflowed, handled below
		}
		color := colors[s.name]
		for i := s.lo; i <= s.hi; i++ {
			glyph := "├"
			switch {
			case s.lo == s.hi:
				glyph = "•"
			case i == s.lo:
				glyph = "╭"
			case i == s.hi:
				glyph = "╰"
			case !slices.Contains(membership[i], s.name):
				glyph = "│"
			}
			result.lanes[i][col] = laneGlyph{color: color, glyph: glyph}
		}
	}
	for _, s := range overflowed {
		result.overflowAny = true
		for i := s.lo; i <= s.hi; i++ {
			if slices.Contains(membership[i], s.name) {
				result.overflow[i] = true
			}
		}
	}
	return result
}

// cell renders the lane column for row i: width characters, one per lane, plus one more for the
// overflow mark if any row has one.
func (l laneLayout) cell(i int) string {
	if l.width == 0 && !l.overflowAny {
		return ""
	}
	var b strings.Builder
	for _, g := range l.lanes[i] {
		if g.glyph == "" {
			b.WriteByte(' ')
			continue
		}
		b.WriteString(teamcolor.Lane(g.color, g.glyph))
	}
	if l.overflowAny {
		if l.overflow[i] {
			b.WriteString(styleDim.Render("+"))
		} else {
			b.WriteByte(' ')
		}
	}
	return b.String()
}

// columns is the display width of the lane column, including the overflow mark if any row has
// one; it is what listView reserves next to the session list.
func (l laneLayout) columns() int {
	w := l.width
	if l.overflowAny {
		w++
	}
	return w
}
