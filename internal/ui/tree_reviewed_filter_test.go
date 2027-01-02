package ui

import (
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/diff"
)

func reviewedFilterModel() model {
	files := []diff.FileEntry{
		{Path: "a/one.go", Status: diff.Modified, Added: 3, Deleted: 1, Reviewed: true},
		{Path: "a/two.go", Status: diff.Modified, Added: 2},
		{Path: "b/three.go", Status: diff.Added, Added: 5, Reviewed: true},
		{Path: "b/four.go", Status: diff.Modified, Added: 1},
		{Path: "c/lock.lock", Status: diff.Modified, Added: 9, LowAttention: true},
	}
	m := model{files: files, width: 100, height: 30, opts: DefaultOptions()}
	m.theme = m.opts.Theme
	m.maxChange = 20
	m.rebuild()
	return m
}

func TestTreeReviewedFilterCycles(t *testing.T) {
	m := reviewedFilterModel()
	if got := treeRowPaths(m); len(got) != 4 {
		t.Fatalf("all rows = %v, want 4 visible (low-attention hidden)", got)
	}
	// u -> only unreviewed.
	m = pressKey(m, "u")
	if m.revFilter != filterUnreviewed {
		t.Fatalf("revFilter = %v, want unreviewed", m.revFilter)
	}
	if got := treeRowPaths(m); strings.Join(got, ",") != "a/two.go,b/four.go" {
		t.Fatalf("unreviewed rows = %v", got)
	}
	for _, r := range m.rows {
		if r.Node.IsDir && (r.Node.Reviewed != 0 || r.Node.Files != 1) {
			t.Fatalf("dir %q count = %d/%d, want 0/1", r.Node.Path, r.Node.Reviewed, r.Node.Files)
		}
	}
	// u -> only reviewed.
	m = pressKey(m, "u")
	if m.revFilter != filterReviewed {
		t.Fatalf("revFilter = %v, want reviewed", m.revFilter)
	}
	if got := treeRowPaths(m); strings.Join(got, ",") != "a/one.go,b/three.go" {
		t.Fatalf("reviewed rows = %v", got)
	}
	// Title and footer mention the filter.
	title := stripANSI(m.pageSpec().Title(m))
	if !strings.Contains(title, "reviewed only") {
		t.Fatalf("title missing filter suffix: %q", title)
	}
	hint := stripANSI(m.pageSpec().Hint(m))
	if !strings.Contains(hint, "filter: reviewed") {
		t.Fatalf("footer hint missing filter state: %q", hint)
	}
	// u again -> commented (no comments in this fixture: no rows).
	m = pressKey(m, "u")
	if m.revFilter != filterWithComments {
		t.Fatalf("revFilter = %v, want commented", m.revFilter)
	}
	if got := treeRowPaths(m); len(got) != 0 {
		t.Fatalf("commented rows without comments = %v", got)
	}
	// u again -> outdated (no outdated comments: no rows); u again ->
	// bookmarked (no bookmarks: no rows); u again -> all.
	for _, want := range []reviewedFilter{filterOutdated, filterBookmarked, filterAll} {
		m = pressKey(m, "u")
		if m.revFilter != want {
			t.Fatalf("u revFilter = %v, want %v", m.revFilter, want)
		}
		if want != filterAll {
			if got := treeRowPaths(m); len(got) != 0 {
				t.Fatalf("%v rows without data = %v", want, got)
			}
		}
	}
	// U cycles backwards from all -> bookmarked -> outdated -> commented ->
	// reviewed -> unreviewed -> all.
	for _, want := range []reviewedFilter{filterBookmarked, filterOutdated, filterWithComments} {
		m = pressKey(m, "U")
		if m.revFilter != want {
			t.Fatalf("after U revFilter = %v, want %v", m.revFilter, want)
		}
	}
	m = pressKey(m, "U")
	if m.revFilter != filterReviewed {
		t.Fatalf("after U revFilter = %v, want reviewed", m.revFilter)
	}
	m = pressKey(m, "U")
	if m.revFilter != filterUnreviewed {
		t.Fatalf("after U revFilter = %v, want unreviewed", m.revFilter)
	}
	m = pressKey(m, "U")
	if m.revFilter != filterAll {
		t.Fatalf("after U revFilter = %v, want all", m.revFilter)
	}
	if got := treeRowPaths(m); len(got) != 4 {
		t.Fatalf("all rows after cycle = %v", got)
	}
	// U from all goes to bookmarked, then outdated.
	m = pressKey(m, "U")
	if m.revFilter != filterBookmarked {
		t.Fatalf("U from all revFilter = %v, want bookmarked", m.revFilter)
	}
	m = pressKey(m, "U")
	if m.revFilter != filterOutdated {
		t.Fatalf("U from bookmarked revFilter = %v, want outdated", m.revFilter)
	}
}

func TestTreeReviewedFilterEmptyStateAndClear(t *testing.T) {
	files := []diff.FileEntry{
		{Path: "a/one.go", Status: diff.Modified, Added: 3, Deleted: 1, Reviewed: true},
	}
	m := model{files: files, width: 100, height: 30, opts: DefaultOptions()}
	m.theme = m.opts.Theme
	m.rebuild()
	m = pressKey(m, "u") // all -> unreviewed: nothing visible
	if len(m.rows) != 0 {
		t.Fatalf("unreviewed rows = %d, want 0", len(m.rows))
	}
	view := stripANSI(strings.Join(m.emptyTreeLines(), "\n"))
	if !strings.Contains(view, "no unreviewed files") || !strings.Contains(view, "u show all files") {
		t.Fatalf("empty state message missing: %q", view)
	}
	// u again -> reviewed (one row); u again -> commented (none); u again ->
	// outdated (none); u again -> bookmarked (none); u again -> all.
	m = pressKey(m, "u")
	if len(treeRowPaths(m)) != 1 {
		t.Fatalf("reviewed rows = %v, want one", treeRowPaths(m))
	}
	m = pressKey(m, "u")
	if m.revFilter != filterWithComments || len(treeRowPaths(m)) != 0 {
		t.Fatalf("commented rows = %v filter=%v, want none", treeRowPaths(m), m.revFilter)
	}
	m = pressKey(m, "u")
	if m.revFilter != filterOutdated || len(treeRowPaths(m)) != 0 {
		t.Fatalf("outdated rows = %v filter=%v, want none", treeRowPaths(m), m.revFilter)
	}
	m = pressKey(m, "u")
	if m.revFilter != filterBookmarked || len(treeRowPaths(m)) != 0 {
		t.Fatalf("bookmarked rows = %v filter=%v, want none", treeRowPaths(m), m.revFilter)
	}
	m = pressKey(m, "u")
	if len(treeRowPaths(m)) != 1 || m.revFilter != filterAll {
		t.Fatalf("back to all: filter=%v rows=%v", m.revFilter, treeRowPaths(m))
	}
}

func TestTreeReviewedFilterCombinesWithPathAndLowAttention(t *testing.T) {
	m := reviewedFilterModel()
	m.showAll = true
	m.rebuild()
	m = pressKey(m, "u") // unreviewed
	m.filter = "b/"
	m.rebuild()
	if got := treeRowPaths(m); strings.Join(got, ",") != "b/four.go" {
		t.Fatalf("combined filter rows = %v", got)
	}
	// Low-attention file is unreviewed, so it appears under showAll+unreviewed.
	m.filter = ""
	m.rebuild()
	got := strings.Join(treeRowPaths(m), ",")
	if got != "a/two.go,b/four.go,c/lock.lock" {
		t.Fatalf("showAll unreviewed rows = %v", got)
	}
	// Reload-style rebuild keeps the filter state.
	m.rebuild()
	if m.revFilter != filterUnreviewed {
		t.Fatalf("revFilter lost on rebuild: %v", m.revFilter)
	}
}

func TestTreeReviewedFilterNonEmptyFilesHiddenByReviewedEmptyState(t *testing.T) {
	// Existing low-attention-only empty state must still win when no reviewed
	// filter is active.
	m := model{files: []diff.FileEntry{{Path: "x.lock", LowAttention: true}}, width: 80, height: 20, opts: DefaultOptions()}
	m.theme = m.opts.Theme
	m.rebuild()
	view := stripANSI(strings.Join(m.emptyTreeLines(), "\n"))
	if !strings.Contains(view, "only low-attention files changed") {
		t.Fatalf("low-attention empty state broken: %q", view)
	}
}

func TestTreeReviewedFilterSpaceTogglesAndRefilters(t *testing.T) {
	m := reviewedFilterModel()
	m = pressKey(m, "u") // unreviewed: a/two.go, b/four.go
	// first row is dir; move to first file row.
	for i, r := range m.rows {
		if !r.Node.IsDir {
			m.cursor = i
			break
		}
	}
	cur := m.currentNode()
	if cur == nil || cur.File == nil {
		t.Fatal("no file row to toggle")
	}
	toggled := cur.File.Path
	m = pressKey(m, " ")
	if strings.Contains(strings.Join(treeRowPaths(m), ","), toggled) {
		t.Fatalf("reviewed file %q still visible in unreviewed filter: %v", toggled, treeRowPaths(m))
	}
}

func TestSetTreeNodeReviewedRefiltersUnderFilter(t *testing.T) {
	m := reviewedFilterModel()
	m.revFilter = filterUnreviewed
	m.rebuild()
	if strings.Join(treeRowPaths(m), ",") != "a/two.go,b/four.go" {
		t.Fatalf("unreviewed setup rows = %v", treeRowPaths(m))
	}
	m.setTreeNodeReviewed("a/two.go", true)
	if strings.Contains(strings.Join(treeRowPaths(m), ","), "a/two.go") {
		t.Fatalf("marked file still visible: %v", treeRowPaths(m))
	}
}

func TestTreeReviewedFilterLowAttentionEmptyStateWins(t *testing.T) {
	files := []diff.FileEntry{{Path: "x.lock", Status: diff.Modified, LowAttention: true}}
	m := model{files: files, width: 80, height: 20, opts: DefaultOptions()}
	m.theme = m.opts.Theme
	m.rebuild()
	m = pressKey(m, "u") // unreviewed; low-attention hidden so no rows
	view := stripANSI(strings.Join(m.emptyTreeLines(), "\n"))
	if !strings.Contains(view, "only low-attention files changed") {
		t.Fatalf("low-attention empty state should win over reviewed filter empty: %q", view)
	}
}

func TestJumpUnreviewedNoticeUnderReviewedFilter(t *testing.T) {
	m := reviewedFilterModel()
	m = pressKey(m, "u") // unreviewed
	m = pressKey(m, "u") // reviewed
	for i, r := range m.rows {
		if !r.Node.IsDir {
			m.cursor = i
			break
		}
	}
	m = pressKey(m, "n")
	if !strings.Contains(m.notice, "no unreviewed files shown") {
		t.Fatalf("notice = %q, want documented reviewed-filter notice", m.notice)
	}
}
