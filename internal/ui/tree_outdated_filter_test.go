package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/diff"
)

func outdatedFilterModel() model {
	files := []diff.FileEntry{
		{Path: "a/outdated.go", Status: diff.Modified, Added: 3, Deleted: 1},
		{Path: "a/open.go", Status: diff.Modified, Added: 2},
		{Path: "b/clean.go", Status: diff.Added, Added: 5},
		{Path: "c/lock.lock", Status: diff.Modified, Added: 9, LowAttention: true},
	}
	m := model{files: files, width: 100, height: 30, opts: DefaultOptions()}
	m.theme = m.opts.Theme
	m.maxChange = 20
	m.diffPath = "a/outdated.go"
	m.comments = map[string]map[string]Comment{
		"a/outdated.go": {
			"c-old":  {ID: "c-old", Path: "a/outdated.go", New: 1, Messages: []Message{{Seq: 1, Body: "old"}}},
			"c-live": {ID: "c-live", Path: "a/outdated.go", New: 2, Messages: []Message{{Seq: 1, Body: "live"}}},
		},
		"a/open.go": {
			"c-open": {ID: "c-open", Path: "a/open.go", New: 1, Messages: []Message{{Seq: 1, Body: "open"}}},
		},
		"c/lock.lock": {
			"c-lock": {ID: "c-lock", Path: "c/lock.lock", New: 1, Messages: []Message{{Seq: 1, Body: "lock"}}},
		},
	}
	m.outdatedComments = map[string]map[string]bool{
		"a/outdated.go": {"c-old": true},
		"c/lock.lock":   {"c-lock": true},
	}
	m.rebuild()
	return m
}

func TestTreeOutdatedFilterCycleAndRows(t *testing.T) {
	m := outdatedFilterModel()
	// u four times from all: unreviewed -> reviewed -> commented -> outdated.
	for i := 0; i < 3; i++ {
		m = pressKey(m, "u")
	}
	if m.revFilter != filterWithComments {
		t.Fatalf("revFilter = %v, want commented after 3 u", m.revFilter)
	}
	m = pressKey(m, "u")
	if m.revFilter != filterOutdated {
		t.Fatalf("revFilter = %v, want outdated after 4 u", m.revFilter)
	}
	if got := m.revFilter.label(); got != "outdated" {
		t.Fatalf("label = %q, want outdated", got)
	}
	if got := strings.Join(treeRowPaths(m), ","); got != "a/outdated.go" {
		t.Fatalf("outdated rows = %q, want only a/outdated.go (low-attention hidden; open-only file hidden)", got)
	}
	files, reviewed, _ := m.counts()
	if files != 1 || reviewed != 0 {
		t.Fatalf("counts with outdated filter = files:%d reviewed:%d, want 1/0", files, reviewed)
	}
	title := stripANSI(m.pageSpec().Title(m))
	if !strings.Contains(title, "1 file") || !strings.Contains(title, "outdated only") {
		t.Fatalf("title = %q, want 1 file and outdated only", title)
	}
	if hint := stripANSI(m.pageSpec().Hint(m)); !strings.Contains(hint, "filter: outdated") {
		t.Fatalf("footer hint = %q, want filter: outdated", hint)
	}
	// u goes outdated -> bookmarked -> all; U from all goes to bookmarked,
	// then outdated.
	m = pressKey(m, "u")
	if m.revFilter != filterBookmarked {
		t.Fatalf("revFilter after outdated = %v, want bookmarked", m.revFilter)
	}
	m = pressKey(m, "u")
	if m.revFilter != filterAll {
		t.Fatalf("revFilter after wrap = %v, want all", m.revFilter)
	}
	if got := len(treeRowPaths(m)); got != 3 {
		t.Fatalf("all rows = %d, want 3", got)
	}
	m = pressKey(m, "U")
	if m.revFilter != filterBookmarked {
		t.Fatalf("U from all revFilter = %v, want bookmarked", m.revFilter)
	}
	m = pressKey(m, "U")
	if m.revFilter != filterOutdated {
		t.Fatalf("U from bookmarked revFilter = %v, want outdated", m.revFilter)
	}
}

func TestTreeOutdatedFilterEmptyState(t *testing.T) {
	files := []diff.FileEntry{{Path: "a/open.go", Status: diff.Modified, Added: 2}}
	m := model{files: files, width: 100, height: 30, opts: DefaultOptions()}
	m.theme = m.opts.Theme
	m.comments = map[string]map[string]Comment{
		"a/open.go": {"c": {ID: "c", Path: "a/open.go", New: 1, Messages: []Message{{Seq: 1, Body: "open"}}}},
	}
	m.rebuild()
	m.revFilter = filterOutdated
	m.rebuild()
	if len(m.rows) != 0 {
		t.Fatalf("outdated rows = %v, want none", treeRowPaths(m))
	}
	view := stripANSI(strings.Join(m.emptyTreeLines(), "\n"))
	if !strings.Contains(view, "no outdated files") || !strings.Contains(view, "u show all files") {
		t.Fatalf("empty state = %q, want no outdated files + clear hint", view)
	}
	// With an outdated row visible and no unreviewed files, n/N names the
	// active filter instead of claiming everything is reviewed.
	m2 := outdatedFilterModel()
	m2.revFilter = filterOutdated
	m2.rebuild()
	for i := range m2.files {
		m2.files[i].Reviewed = true
	}
	m2.rebuild()
	m2 = pressKey(m2, "n")
	if !strings.Contains(m2.notice, "no unreviewed files shown") {
		t.Fatalf("notice = %q, want no unreviewed files shown hint", m2.notice)
	}
}

func TestTreeOutdatedFilterRebuildsOnCommentChanges(t *testing.T) {
	m := outdatedFilterModel()
	m.revFilter = filterOutdated
	m.rebuild()
	if got := strings.Join(treeRowPaths(m), ","); got != "a/outdated.go" {
		t.Fatalf("outdated rows = %q", got)
	}
	// Resolve/delete the only outdated comment on a/outdated.go: the file
	// leaves the filtered tree (rebuildIfCommentedFilter covers outdated).
	delete(m.outdatedComments["a/outdated.go"], "c-old")
	m.rebuildIfCommentedFilter()
	if len(treeRowPaths(m)) != 0 {
		t.Fatalf("after outdated removed rows = %v, want none", treeRowPaths(m))
	}
	// Adding an outdated comment to another file makes it appear.
	m.outdatedComments["a/open.go"] = map[string]bool{"c-open": true}
	m.rebuildIfCommentedFilter()
	if got := strings.Join(treeRowPaths(m), ","); got != "a/open.go" {
		t.Fatalf("after new outdated rows = %q, want a/open.go", got)
	}
	// Path filter and low-attention toggle combine (AND) with outdated.
	m.showAll = true
	m.rebuild()
	if got := strings.Join(treeRowPaths(m), ","); got != "a/open.go,c/lock.lock" {
		t.Fatalf("showAll outdated rows = %q", got)
	}
	m.filter = "lock"
	m.rebuild()
	if got := strings.Join(treeRowPaths(m), ","); got != "c/lock.lock" {
		t.Fatalf("filter+outdated rows = %q", got)
	}
}

func TestTreeOutdatedFilterKeymapDocs(t *testing.T) {
	_, base := newModelRepo(t)
	help := stripANSI(strings.Join(base.helpLines(), "\n"))
	usage := KeymapUsageText()
	for _, want := range []string{"commented / outdated", "at least one outdated comment"} {
		if !strings.Contains(help, want) {
			t.Fatalf("help missing %q for outdated filter:\n%s", want, help)
		}
	}
	if !strings.Contains(strings.Join(strings.Fields(usage), " "), "commented / outdated") {
		t.Fatalf("--help missing outdated filter wording: %s", usage)
	}
	if e := keymapByID["tree-review-filter"]; e == nil || !strings.Contains(e.Long, "outdated") {
		t.Fatalf("tree-review-filter entry = %+v, want outdated in Long", e)
	}
}

func TestTreeOutdatedFilterRebuildsOnReattachAndReread(t *testing.T) {
	repo, _ := newModelRepo(t)
	m := repoCommentModel(t, repo)
	m.width, m.height = 100, 30
	m.applyDiffLoaded(unifiedLines(), "")
	m.setComment(0, 2, "TWO", "fix this")
	c, _ := m.commentFor(0, 2)
	m.outdatedComments = map[string]map[string]bool{"a.txt": {c.ID: true}}
	m.rebuildDiffDisplay()
	// Filter the tree to outdated files, with a.txt visible.
	m.cur = pageTree
	m.revFilter = filterOutdated
	m.rebuild()
	if got := strings.Join(treeRowPaths(m), ","); got != "a.txt" {
		t.Fatalf("outdated tree rows = %q, want a.txt", got)
	}
	// Reattach through the real outdated-mode flow: the comment is active
	// afterwards, so a.txt must leave the outdated-filtered tree.
	m.cur = pageDiff
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	if m.reattachID != c.ID {
		t.Fatalf("reattachID = %q, want %s", m.reattachID, c.ID)
	}
	m.diffCur = 1 // new 1 (context line "one")
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if m.isOutdated("a.txt", c.ID) {
		t.Fatal("reattached comment should be active")
	}
	if got := strings.Join(treeRowPaths(m), ","); got != "" {
		t.Fatalf("outdated tree rows after reattach = %q, want none", got)
	}

	// A re-read with unchanged file presence still rebuilds an outdated
	// filter when the outdated snapshot moved (external delete/reattach of
	// the only outdated comment while another comment keeps the file present).
	_, base := newModelRepo(t)
	base.width, base.height = 100, 30
	base.revFilter = filterOutdated
	base.comments = map[string]map[string]Comment{
		"a.txt": {
			"c-old":  {ID: "c-old", Path: "a.txt", New: 1, Messages: []Message{{Seq: 1, Body: "old"}}},
			"c-live": {ID: "c-live", Path: "a.txt", New: 2, Messages: []Message{{Seq: 1, Author: "t", Body: "live"}}},
		},
	}
	base.outdatedComments = map[string]map[string]bool{"a.txt": {"c-old": true}}
	base.rebuild()
	if got := strings.Join(treeRowPaths(base), ","); got != "a.txt" {
		t.Fatalf("base outdated rows = %q, want a.txt", got)
	}
	// The file keeps a comment (presence unchanged) while its only outdated
	// comment disappears: rereadComments must still rebuild the outdated
	// filter.
	base.loadedIDs = map[string]bool{}
	base.comments = map[string]map[string]Comment{
		"a.txt": {
			"c-live": {ID: "c-live", Path: "a.txt", New: 2, Messages: []Message{{Seq: 1, Author: "t", Body: "live"}}},
		},
	}
	base.outdatedComments = map[string]map[string]bool{}
	base.rereadComments()
	if got := strings.Join(treeRowPaths(base), ","); got != "" {
		t.Fatalf("outdated rows after reread = %q, want none", got)
	}
}

func TestTreeOutdatedFilterFollowsReloadOutdatedSnapshot(t *testing.T) {
	m := outdatedFilterModel()
	m.revFilter = filterOutdated
	m.rebuild()
	if got := strings.Join(treeRowPaths(m), ","); got != "a/outdated.go" {
		t.Fatalf("outdated rows = %q", got)
	}
	// A reload's fresh snapshot moving the outdated comment to a/open.go
	// must re-prune the tree (no unrelated rebuild needed).
	m.applyReloadOutdated(map[string]map[string]bool{
		"a/open.go": {"c-open": true},
	}, "", "", 0)
	if got := strings.Join(treeRowPaths(m), ","); got != "a/open.go" {
		t.Fatalf("outdated rows after reload snapshot = %q, want a/open.go", got)
	}
}
