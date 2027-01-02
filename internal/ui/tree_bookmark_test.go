package ui

import (
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/diff"
)

func bookmarkFilterModel() model {
	files := []diff.FileEntry{
		{Path: "a/one.go", Status: diff.Modified, Added: 3, Deleted: 1},
		{Path: "a/two.go", Status: diff.Modified, Added: 2},
		{Path: "b/three.go", Status: diff.Added, Added: 5},
		{Path: "c/lock.lock", Status: diff.Modified, Added: 9, LowAttention: true},
	}
	m := model{files: files, width: 120, height: 30, opts: DefaultOptions()}
	m.theme = m.opts.Theme
	m.maxChange = 20
	m.diffPath = "a/one.go"
	m.bookmarks = map[string]map[string]bool{
		"a/one.go":   {"n:1": true, "n:2": true},
		"b/three.go": {"o:3": true},
	}
	m.rebuild()
	return m
}

func TestTreeBookmarkToken(t *testing.T) {
	m := bookmarkFilterModel()
	zones := map[string]string{}
	for _, f := range m.files {
		if f.Path == "c/lock.lock" && !m.showAll {
			continue
		}
		zones[f.Path] = strings.Join(m.fileStatusZone(&f), " | ")
	}
	if got := stripANSI(zones["a/one.go"]); !strings.Contains(got, "b 2") {
		t.Fatalf("a/one.go token missing b 2: %q", got)
	}
	if got := stripANSI(zones["b/three.go"]); !strings.Contains(got, "b 1") {
		t.Fatalf("b/three.go token missing b 1: %q", got)
	}
	if got := stripANSI(zones["a/two.go"]); strings.Contains(got, "b ") {
		t.Fatalf("a/two.go should have no bookmark token: %q", got)
	}
	// The token renders in the tree row as well.
	view := stripANSI(m.viewTree())
	if !strings.Contains(view, "b 2") || !strings.Contains(view, "b 1") {
		t.Fatalf("tree view missing bookmark tokens:\n%s", view)
	}
	// Low-attention file with a bookmark still gets its token when shown.
	m.showAll = true
	m.bookmarks["c/lock.lock"] = map[string]bool{"n:1": true}
	m.rebuild()
	view = stripANSI(m.viewTree())
	if !strings.Contains(view, "b 1") {
		t.Fatalf("tree view missing low-attention bookmark token:\n%s", view)
	}
}

func TestTreeBookmarkedFilterCycleAndRows(t *testing.T) {
	m := bookmarkFilterModel()
	// u cycle: unreviewed -> reviewed -> commented -> outdated -> bookmarked.
	for i := 0; i < 5; i++ {
		m = pressKey(m, "u")
	}
	if m.revFilter != filterBookmarked {
		t.Fatalf("revFilter = %v, want bookmarked", m.revFilter)
	}
	if got := strings.Join(treeRowPaths(m), ","); got != "a/one.go,b/three.go" {
		t.Fatalf("bookmarked rows = %q, want a/one.go,b/three.go (low-attention hidden)", got)
	}
	if got := m.revFilter.label(); got != "bookmarked" {
		t.Fatalf("label = %q", got)
	}
	title := stripANSI(m.pageSpec().Title(m))
	if !strings.Contains(title, "bookmarked only") {
		t.Fatalf("title missing bookmarked suffix: %q", title)
	}
	if hint := stripANSI(m.pageSpec().Hint(m)); !strings.Contains(hint, "filter: bookmarked") {
		t.Fatalf("footer hint missing filter state: %q", hint)
	}
	// u wraps to all; U from all goes to bookmarked.
	m = pressKey(m, "u")
	if m.revFilter != filterAll {
		t.Fatalf("u from bookmarked revFilter = %v, want all", m.revFilter)
	}
	m = pressKey(m, "U")
	if m.revFilter != filterBookmarked {
		t.Fatalf("U from all revFilter = %v, want bookmarked", m.revFilter)
	}
	// Path filter and showAll combine (AND).
	m.showAll = true
	m.bookmarks["c/lock.lock"] = map[string]bool{"n:1": true}
	m.rebuild()
	if got := strings.Join(treeRowPaths(m), ","); got != "a/one.go,b/three.go,c/lock.lock" {
		t.Fatalf("showAll bookmarked rows = %q", got)
	}
	m.filter = "b/"
	m.rebuild()
	if got := strings.Join(treeRowPaths(m), ","); got != "b/three.go" {
		t.Fatalf("path+bookmarked rows = %q", got)
	}
}

func TestTreeBookmarkedFilterEmptyState(t *testing.T) {
	files := []diff.FileEntry{{Path: "a/one.go", Status: diff.Modified, Added: 3}}
	m := model{files: files, width: 100, height: 30, opts: DefaultOptions()}
	m.theme = m.opts.Theme
	m.rebuild()
	m.revFilter = filterBookmarked
	m.rebuild()
	if len(m.rows) != 0 {
		t.Fatalf("bookmarked rows without bookmarks = %v", treeRowPaths(m))
	}
	view := stripANSI(strings.Join(m.emptyTreeLines(), "\n"))
	if !strings.Contains(view, "no bookmarked files") || !strings.Contains(view, "u show all files") {
		t.Fatalf("empty state message missing: %q", view)
	}
}

func TestTreeBookmarkedFilterFollowsDiffToggle(t *testing.T) {
	// The fixture repo already has a.txt and b.txt; bookmark only b.txt so
	// the filter can show a.txt entering and leaving.
	m := diffModelWithLines(t, unifiedLines())
	m.bookmarks = map[string]map[string]bool{"b.txt": {"n:1": true}}
	m.revFilter = filterBookmarked
	m.rebuild()
	if got := strings.Join(treeRowPaths(m), ","); got != "b.txt" {
		t.Fatalf("bookmarked rows = %q, want b.txt", got)
	}
	// Toggle a bookmark on a.txt's added line (new line 2): a.txt enters.
	m.diffCur = 3
	m = pressDiffKey(m, "B")
	if m.notice != "bookmarked a.txt:2" {
		t.Fatalf("bookmark notice = %q", m.notice)
	}
	if got := strings.Join(treeRowPaths(m), ","); got != "a.txt,b.txt" {
		t.Fatalf("rows after adding a.txt = %q, want a.txt,b.txt", got)
	}
	// Toggling a.txt's bookmark off again removes a.txt right away.
	m = pressDiffKey(m, "B")
	if m.notice != "unbookmarked a.txt:2" {
		t.Fatalf("unbookmark notice = %q", m.notice)
	}
	if got := strings.Join(treeRowPaths(m), ","); got != "b.txt" {
		t.Fatalf("rows after removing a.txt = %q", got)
	}
}

func TestTreeBookmarkedFilterFollowsReload(t *testing.T) {
	// With an available store a reload replaces the bookmark set; the
	// bookmarked filter must rebuild rows from the new set.
	t.Setenv("DIFFWALK_HOME", t.TempDir())
	repo, _ := newModelRepo(t)
	rs := NewReviewStore(repo)
	if !rs.Available() {
		t.Fatal("ReviewStore should be available for the temp repo")
	}
	m := bookmarkFilterModel()
	m.store = rs
	m.revFilter = filterBookmarked
	m.rebuild()
	res := reloadResult{
		files: m.files, scope: m.rangeScope,
		bookmarks: map[string]map[string]bool{"a/two.go": {"n:2": true}},
	}
	m.applyReloadResult(res)
	if !treeRowsContainPath(m, "a/two.go") {
		t.Fatalf("reloaded bookmark file missing from filter: %v", treeRowPaths(m))
	}
	if treeRowsContainPath(m, "b/three.go") || treeRowsContainPath(m, "a/one.go") {
		t.Fatalf("stale bookmark files kept after store-backed reload: %v", treeRowPaths(m))
	}
}

func treeRowsContainPath(m model, path string) bool {
	for _, p := range treeRowPaths(m) {
		if p == path {
			return true
		}
	}
	return false
}
