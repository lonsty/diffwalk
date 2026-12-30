package ui

import (
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/diff"
)

func commentedFilterModel() model {
	files := []diff.FileEntry{
		{Path: "a/one.go", Status: diff.Modified, Added: 3, Deleted: 1, Reviewed: true},
		{Path: "a/two.go", Status: diff.Modified, Added: 2},
		{Path: "b/three.go", Status: diff.Added, Added: 5},
		{Path: "c/lock.lock", Status: diff.Modified, Added: 9, LowAttention: true},
	}
	m := model{files: files, width: 100, height: 30, opts: DefaultOptions()}
	m.theme = m.opts.Theme
	m.maxChange = 20
	m.diffPath = "a/two.go"
	m.comments = map[string]map[string]Comment{
		"a/one.go": {
			"c-open": {ID: "c-open", Path: "a/one.go", New: 1, Messages: []Message{{Seq: 1, Body: "open"}}},
			"c-res":  {ID: "c-res", Path: "a/one.go", New: 2, Resolved: true, Messages: []Message{{Seq: 1, Body: "done"}}},
		},
		"c/lock.lock": {
			"c-lock": {ID: "c-lock", Path: "c/lock.lock", New: 1, Messages: []Message{{Seq: 1, Body: "lock note"}}},
		},
	}
	m.outdatedComments = map[string]map[string]bool{
		"a/one.go": {"c-open": true},
	}
	m.rebuild()
	return m
}

func TestTreeCommentedFilter(t *testing.T) {
	m := commentedFilterModel()
	// Cycle to commented with two U presses from all (outdated is the new
	// step before commented in the backwards order).
	m = pressKey(m, "U")
	if m.revFilter != filterOutdated {
		t.Fatalf("revFilter = %v, want outdated", m.revFilter)
	}
	m = pressKey(m, "U")
	if m.revFilter != filterWithComments {
		t.Fatalf("revFilter = %v, want commented", m.revFilter)
	}
	if got := strings.Join(treeRowPaths(m), ","); got != "a/one.go" {
		t.Fatalf("commented rows = %q, want only a/one.go (low-attention hidden, resolved/outdated keep the file)", got)
	}
	// Label, title and footer hint name the filter.
	if got := m.revFilter.label(); got != "commented" {
		t.Fatalf("label = %q", got)
	}
	title := stripANSI(m.pageSpec().Title(m))
	if !strings.Contains(title, "commented only") {
		t.Fatalf("title missing commented suffix: %q", title)
	}
	if hint := stripANSI(m.pageSpec().Hint(m)); !strings.Contains(hint, "filter: commented") {
		t.Fatalf("footer hint missing filter state: %q", hint)
	}
	// Low-attention toggle combines (AND).
	m.showAll = true
	m.rebuild()
	if got := strings.Join(treeRowPaths(m), ","); got != "a/one.go,c/lock.lock" {
		t.Fatalf("showAll commented rows = %q", got)
	}
	// Path filter combines (AND).
	m.filter = "c/"
	m.rebuild()
	if got := strings.Join(treeRowPaths(m), ","); got != "c/lock.lock" {
		t.Fatalf("path+commented rows = %q", got)
	}
	m.filter = "zzz"
	m.rebuild()
	if len(treeRowPaths(m)) != 0 {
		t.Fatalf("no-match rows = %v", treeRowPaths(m))
	}
	// u continues commented -> outdated -> all.
	m.filter = ""
	m.rebuild()
	m = pressKey(m, "u")
	if m.revFilter != filterOutdated {
		t.Fatalf("u from commented revFilter = %v, want outdated", m.revFilter)
	}
	m = pressKey(m, "u")
	if m.revFilter != filterAll {
		t.Fatalf("u from outdated revFilter = %v, want all", m.revFilter)
	}
}

func TestTreeCommentedFilterEmptyState(t *testing.T) {
	files := []diff.FileEntry{
		{Path: "a/one.go", Status: diff.Modified, Added: 3, Deleted: 1},
	}
	m := model{files: files, width: 100, height: 30, opts: DefaultOptions()}
	m.theme = m.opts.Theme
	m.rebuild()
	m.revFilter = filterWithComments
	m.rebuild()
	if len(m.rows) != 0 {
		t.Fatalf("commented rows = %v, want none", treeRowPaths(m))
	}
	view := stripANSI(strings.Join(m.emptyTreeLines(), "\n"))
	for _, want := range []string{"no commented files", "the tree shows only files with comments", "u show all files"} {
		if !strings.Contains(view, want) {
			t.Fatalf("empty state missing %q: %q", want, view)
		}
	}
	// The rendered view carries the empty state and does not panic.
	out := stripANSI(m.viewTree())
	if !strings.Contains(out, "no commented files") {
		t.Fatalf("viewTree missing empty state:\n%s", out)
	}
}

func TestTreeCommentedFilterRefreshesOnCommentChanges(t *testing.T) {
	m := commentedFilterModel()
	m.revFilter = filterWithComments
	m.showAll = true
	m.rebuild()
	if got := strings.Join(treeRowPaths(m), ","); got != "a/one.go,c/lock.lock" {
		t.Fatalf("setup rows = %q", got)
	}
	// Adding a comment to a previously comment-less file (b/three.go) makes
	// it appear in the filtered rows.
	m.diffPath = "b/three.go"
	m.applyCreate(0, 1, "x", "new comment")
	if got := strings.Join(treeRowPaths(m), ","); got != "a/one.go,b/three.go,c/lock.lock" {
		t.Fatalf("rows after create = %q", got)
	}
	// Deleting the last comment of a file removes it from the rows.
	var created Comment
	for _, c := range m.comments["b/three.go"] {
		created = c
	}
	m.applyDelete(created)
	if got := strings.Join(treeRowPaths(m), ","); got != "a/one.go,c/lock.lock" {
		t.Fatalf("rows after delete = %q", got)
	}
	// rereadComments (external write path) also re-prunes when the filter is
	// active: deleting the only comment on c/lock.lock removes its row.
	m.comments = map[string]map[string]Comment{
		"a/one.go": m.comments["a/one.go"],
	}
	m.rebuildIfCommentedFilter()
	if got := strings.Join(treeRowPaths(m), ","); got != "a/one.go" {
		t.Fatalf("rows after reread-style refresh = %q", got)
	}
}

func TestTreeCommentedFilterNonEmptyKeepsOtherStatesUnchanged(t *testing.T) {
	m := commentedFilterModel()
	// filterAll still shows every non-low-attention file regardless of
	// comments.
	if got := strings.Join(treeRowPaths(m), ","); got != "a/one.go,a/two.go,b/three.go" {
		t.Fatalf("all rows = %q", got)
	}
}

func TestTreeCommentedFilterCountsAndNotices(t *testing.T) {
	m := commentedFilterModel()
	m.revFilter = filterWithComments
	m.rebuild()
	// Title counts cover only the rows the commented filter shows (a/one.go).
	files, reviewed, _ := m.counts()
	if files != 1 || reviewed != 1 {
		t.Fatalf("counts under commented = files %d reviewed %d, want 1/1", files, reviewed)
	}
	if title := stripANSI(m.pageSpec().Title(m)); !strings.Contains(title, "1 file") || !strings.Contains(title, "commented only") {
		t.Fatalf("title counts wrong: %q", title)
	}
	// n/N with every visible commented file reviewed points at the filter
	// rather than claiming the whole range is reviewed.
	m = pressKey(m, "n")
	if notice := m.notice; !strings.Contains(notice, "no unreviewed files shown") {
		t.Fatalf("n notice = %q, want filter hint", notice)
	}
	// Deleting the last comment through the outdated-mode delete path
	// removes the row from the commented tree.
	m2 := commentedFilterModel()
	m2.revFilter = filterWithComments
	m2.rebuild()
	if got := strings.Join(treeRowPaths(m2), ","); got != "a/one.go" {
		t.Fatalf("setup rows = %q", got)
	}
	m2.deleteCommentByID("a/one.go", "c-res")
	if got := strings.Join(treeRowPaths(m2), ","); got != "a/one.go" {
		// c-open still exists, so a/one.go stays.
		t.Fatalf("rows after one delete = %q", got)
	}
	m2.deleteCommentByID("a/one.go", "c-open")
	if got := strings.Join(treeRowPaths(m2), ","); got != "" {
		t.Fatalf("rows after last delete = %q, want none", got)
	}
}
