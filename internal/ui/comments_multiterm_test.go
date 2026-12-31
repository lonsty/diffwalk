package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestCommentsFilterMultiTermAND(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 120, 24
	m.comments = map[string]map[string]Comment{}
	addTestComment(t, &m, "a.txt", 2, "fix renderer crash")
	addTestComment(t, &m, "b.txt", 1, "docs only")
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'C'}})
	m = nm.(model)
	// Setting the author after opening avoids the store re-read overwriting it.
	setRootAuthor(m, "a.txt", "Claude")
	setRootAuthor(m, "b.txt", "ann")
	if len(m.commentsVisible()) != 2 {
		t.Fatalf("setup rows = %d", len(m.commentsVisible()))
	}
	// Path + summary terms across the same row.
	m.commentsPage.filter = "a.txt fix"
	vis := m.commentsVisible()
	if len(vis) != 1 || vis[0].path != "a.txt" {
		t.Fatalf("a.txt fix rows = %+v", vis)
	}
	// Path term + author term hit different fields of the same row.
	m.commentsPage.filter = "a.txt CLAUDE"
	if vis := m.commentsVisible(); len(vis) != 1 || vis[0].path != "a.txt" {
		t.Fatalf("a.txt CLAUDE rows = %+v", vis)
	}
	// Reverse term order works the same.
	m.commentsPage.filter = "crash a.txt"
	if vis := m.commentsVisible(); len(vis) != 1 || vis[0].path != "a.txt" {
		t.Fatalf("crash a.txt rows = %+v", vis)
	}
	// Terms matching different rows yield no result.
	m.commentsPage.filter = "a.txt docs"
	if vis := m.commentsVisible(); len(vis) != 0 {
		t.Fatalf("a.txt docs rows = %+v, want none", vis)
	}
	// Whitespace-only query behaves like no filter.
	m.commentsPage.filter = "   "
	if vis := m.commentsVisible(); len(vis) != 2 {
		t.Fatalf("blank filter rows = %d, want 2", len(vis))
	}
	// Multiple blank-separated repeated terms collapse.
	m.commentsPage.filter = "fix fix"
	if vis := m.commentsVisible(); len(vis) != 1 {
		t.Fatalf("fix fix rows = %+v", vis)
	}
}

// setRootAuthor updates the root author of the single comment on path.
func setRootAuthor(m model, path, author string) {
	for id, c := range m.comments[path] {
		c.Author = author
		if len(c.Messages) > 0 {
			c.Messages[0].Author = author
		}
		m.comments[path][id] = c
	}
}

func TestCommentsFilterMultiTermHighlight(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 120, 24
	m.comments = map[string]map[string]Comment{}
	addTestComment(t, &m, "a.txt", 2, "fix renderer crash")
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'C'}})
	m = nm.(model)
	row := m.commentsVisible()[0]
	plain := stripANSI(m.renderCommentRow(row, false, false, 120))
	m.commentsPage.filter = "a.txt renderer"
	got := m.renderCommentRow(row, false, false, 120)
	if stripANSI(got) != plain {
		t.Fatalf("filter changed row text:\n%q\n%q", stripANSI(got), plain)
	}
	if vw(got) != vw(plain) {
		t.Fatalf("filter changed row width: %d vs %d", vw(got), vw(plain))
	}
	hl := matchHighlightSeq(m)
	// Both terms are emphasized: the path label (a.txt) and the summary
	// fragment (renderer) each carry the highlight sequence.
	if !strings.Contains(got, hl+"a.txt") {
		t.Fatalf("path term not highlighted: %q", got)
	}
	if !strings.Contains(got, "renderer") || !strings.Contains(got, hl) {
		t.Fatalf("summary term highlight missing: %q", got)
	}
	// A single-word query keeps working.
	m.commentsPage.filter = "renderer"
	one := m.renderCommentRow(row, false, false, 120)
	if !strings.Contains(one, hl) || stripANSI(one) != plain {
		t.Fatalf("single-term highlight wrong: %q", one)
	}
}

func TestCommentsFilterMultiTermEmptyStateAndStateFilter(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 120, 24
	m.comments = map[string]map[string]Comment{}
	addTestComment(t, &m, "a.txt", 2, "fix renderer crash")
	addTestComment(t, &m, "b.txt", 1, "docs only")
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'C'}})
	m = nm.(model)
	m.commentsPage.filter = "a.txt docs"
	view := stripANSI(m.View())
	if !strings.Contains(view, `no comments match "a.txt docs"`) {
		t.Fatalf("empty state should show the raw query:\n%s", view)
	}
	// State filter ANDs with the multi-term query: the open row matches,
	// resolving it leaves no visible row under the open filter.
	m.commentsPage.filter = "a.txt fix"
	m.commentsPage.stateFilter = commentsFilterOpen
	if vis := m.commentsVisible(); len(vis) != 1 {
		t.Fatalf("open+multi-term rows = %+v", vis)
	}
	rm, _ := m.commentsResolve("x")
	mm := rm.(model)
	if vis := mm.commentsVisible(); len(vis) != 0 {
		t.Fatalf("after resolve open+multi-term rows = %+v", vis)
	}
}

func TestBlankFilterTreatedAsInactive(t *testing.T) {
	m := testModel(3)
	m.filter = "   "
	m.rebuild()
	if len(treeRowPaths(m)) != 3 {
		t.Fatalf("blank tree filter rows = %v", treeRowPaths(m))
	}
	if treeFilterActive(m) {
		t.Fatal("blank tree filter must be inactive")
	}
	// The Esc ladder on the tree treats a blank filter as clear: first Esc
	// returns to repository list / quits rather than burning a clear step.
	m.fromPicker = false
	nm, cmd, ok := m.backStep("esc")
	if !ok || cmd == nil {
		t.Fatalf("backStep ok=%v cmd=%v", ok, cmd)
	}
	if got := nm.(model); got.filter != "   " || got.filterMode {
		t.Fatalf("back changed blank filter: %q mode=%v", got.filter, got.filterMode)
	}
	// Badge shows plain "filter" while typing a blank query, not "filter   ".
	m.filterMode = true
	if b := m.pageSpec().Badge(m); b != "filter" {
		t.Fatalf("blank filter badge = %q", b)
	}
	// A whitespace-only filter plus a review-state filter that hides all
	// files shows the review-state message, not "no files match".
	mm := testModel(2)
	for i := range mm.files {
		mm.files[i].Reviewed = true
	}
	mm.revFilter = filterUnreviewed
	mm.filter = "   "
	mm.rebuild()
	if len(mm.rows) != 0 {
		t.Fatalf("setup rows = %d", len(mm.rows))
	}
	view := stripANSI(mm.View())
	if strings.Contains(view, "no files match") || !strings.Contains(view, "no unreviewed files") {
		t.Fatalf("blank filter hijacked empty state:\n%s", view)
	}
}

func TestCommentsBlankFilterEscLadderAndRawQueryEcho(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 120, 24
	m.comments = map[string]map[string]Comment{}
	addTestComment(t, &m, "a.txt", 2, "hello renderer")
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'C'}})
	m = nm.(model)
	// Blank query + active state filter: Esc clears the state filter first
	// instead of spending a step on the blank query.
	m.commentsPage.filter = "   "
	m.commentsPage.stateFilter = commentsFilterResolved
	m.commentsPage.cursor = 0
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.cur != pageComments || m.commentsStateFiltered() {
		t.Fatalf("first esc should clear state filter: cur=%v state=%v", m.cur, m.commentsPage.stateFilter.label())
	}
	// The no-match message echoes the raw query text (trimmed only to test
	// emptiness), with the typed leading/trailing spaces preserved.
	m.commentsPage.filter = " zzz "
	view := stripANSI(m.View())
	if !strings.Contains(view, `no comments match " zzz "`) {
		t.Fatalf("raw query not echoed:\n%s", view)
	}
	// Badge also shows the raw query.
	if b := m.pageSpec().Badge(m); b != "filter  zzz " {
		t.Fatalf("badge = %q", b)
	}
}

func TestCommentsFilterUnknownPlaceholderNotHighlighted(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 120, 24
	m.comments = map[string]map[string]Comment{}
	addTestComment(t, &m, "a.txt", 2, "unknown detail")
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'C'}})
	m = nm.(model)
	// Clear both the author field and the root author so RootAuthor() is "".
	for id, c := range m.comments["a.txt"] {
		c.Author = ""
		c.Messages[0].Author = ""
		m.comments["a.txt"][id] = c
	}
	row := m.commentsVisible()[0]
	m.commentsPage.filter = "unknown"
	got := m.renderCommentRow(row, false, false, 120)
	hl := matchHighlightSeq(m)
	// The real summary word is highlighted; the synthetic "unknown: " author
	// placeholder must stay plain.
	if !strings.Contains(got, hl+"unknown") {
		t.Fatalf("summary match missing highlight: %q", got)
	}
	if strings.Contains(got, hl+"unknown:") || strings.Contains(got, hl+"unknown ") {
		t.Fatalf("placeholder author highlighted: %q", got)
	}
}
