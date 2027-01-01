package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// TestCommentsOverviewVisibleCachePerFrame checks a render frame (title +
// body + tail) computes the visible set once instead of once per call, and
// that switching sort/filter or editing comments invalidates the memo.
func TestCommentsOverviewVisibleCachePerFrame(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 20
	m.cur = pageTree
	m.comments = map[string]map[string]Comment{}
	c1 := addTestComment(t, &m, "a.txt", 1, "open one")
	c2 := addTestComment(t, &m, "b.txt", 1, "open two")
	c3 := addTestComment(t, &m, "c.txt", 1, "third")
	c3.Resolved = true
	c3.ResolvedBy = "ann"
	m.comments["c.txt"][c3.ID] = c3
	_ = c2
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'C'}})
	m = nm.(model)
	cache := m.commentsRowsCache
	if cache == nil {
		t.Fatal("overview cache missing")
	}
	// A full frame: title, tail and body share one visible computation. The
	// open page (C) already populated the memo, so a frame after a data edit
	// recomputes exactly once.
	m.comments["a.txt"][c1.ID] = func() Comment { c := m.comments["a.txt"][c1.ID]; c.UpdatedAt = c.UpdatedAt.Add(1); return c }()
	before := cache.computes
	_ = m.pageSpec().Title(m)
	_ = m.pageSpec().Tail(m)
	_ = m.viewComments()
	if got := cache.computes - before; got > 1 {
		t.Fatalf("frame computed visible rows %d times, want at most 1 per key", got)
	}
	// A second frame with nothing changed computes nothing.
	before = cache.computes
	_ = m.pageSpec().Title(m)
	_ = m.viewComments()
	if got := cache.computes - before; got != 0 {
		t.Fatalf("unchanged frame recomputed %d times", got)
	}
	// Switching the sort mode invalidates.
	before = cache.computes
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'o'}})
	m = nm.(model)
	_ = m.commentsVisibleCached()
	if cache.computes <= before {
		t.Fatalf("sort change did not recompute")
	}
	// A state filter change invalidates.
	before = cache.computes
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	m = nm.(model)
	_ = m.commentsVisibleCached()
	if cache.computes <= before {
		t.Fatalf("state filter change did not recompute")
	}
	// Resolving a comment invalidates and the visible set reflects it.
	m.commentsPage.stateFilter = commentsFilterOpen
	visBefore := len(m.commentsVisibleCached())
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	m = nm.(model)
	if len(m.commentsVisibleCached()) >= visBefore {
		t.Fatalf("resolve did not shrink open filter: %d -> %d", visBefore, len(m.commentsVisibleCached()))
	}
	// Explicit invalidation (used by every mutation path) bumps the revision
	// and forces the next lookup to recompute.
	before = cache.computes
	m.invalidateCommentsCache()
	_ = m.commentsVisibleCached()
	if cache.computes <= before {
		t.Fatalf("invalidateCommentsCache did not recompute")
	}
	// The row cache and visible cache keep separate sort keys: recomputing the
	// sorted rows under a new sort never validates a stale visible slice.
	m.commentsPage.sort = commentsSortPath
	_ = m.commentsVisibleCached()
	visPath := m.commentsVisibleCached()
	m.commentsPage.sort = commentsSortReplies
	rowsReplies := m.commentRowsCached()
	visAfter := m.commentsVisibleCached()
	same := len(visPath) == len(visAfter)
	if same {
		for i := range visPath {
			if visPath[i].c.ID != visAfter[i].c.ID {
				same = false
				break
			}
		}
	}
	// Recompute a fresh uncached result to compare against.
	cache.visibleSet = false
	visWant := m.commentsVisible()
	if same {
		// Only acceptable if both orders genuinely match (e.g. equal created
		// times); assert against the uncached calculation regardless.
		same = true
		for i := range visWant {
			if visAfter[i].c.ID != visWant[i].c.ID {
				same = false
				break
			}
		}
	}
	if !same {
		t.Fatalf("visible cache stale after rows-only recompute: got %v want %v (rows %d)", visAfter, visWant, len(rowsReplies))
	}
}

// TestCommentsOverviewCacheMatchesUncached checks the cached visible rows are
// identical to the uncached computation across sort/filter combinations and
// outdated snapshots.
func TestCommentsOverviewCacheMatchesUncached(t *testing.T) {
	_, m := newModelRepo(t)
	m.comments = map[string]map[string]Comment{}
	c1 := addTestComment(t, &m, "a.txt", 2, "alpha")
	c2 := addTestComment(t, &m, "a.txt", 1, "beta")
	c3 := addTestComment(t, &m, "b.txt", 1, "gamma")
	c3.Resolved = true
	m.comments["b.txt"][c3.ID] = c3
	m.outdatedComments = map[string]map[string]bool{"a.txt": {c1.ID: true}}
	m.commentsRowsCache = &commentsVisibleCache{}
	ids := func(rows []commentRow) string {
		out := ""
		for _, r := range rows {
			out += r.path + ":" + r.c.ID + ","
		}
		return out
	}
	for _, mode := range commentsSorts {
		m.commentsPage.sort = mode
		for _, sf := range commentsStateFilters {
			m.commentsPage.stateFilter = sf
			for _, q := range []string{"", "alpha", "b.txt", "zzz"} {
				m.commentsPage.filter = q
				got := ids(m.commentsVisibleCached())
				// Force a fresh uncached computation by clearing the memo.
				m.commentsRowsCache = &commentsVisibleCache{}
				want := ids(m.commentsVisible())
				if got != want {
					t.Fatalf("mode=%v sf=%v q=%q: cached %q != uncached %q", mode, sf, q, got, want)
				}
			}
		}
	}
	_ = c2
}
