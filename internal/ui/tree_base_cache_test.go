package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/diff"
)

// refRebuildTree builds the visible tree directly from m.files with
// diff.BuildTree, independent of the cached base skeleton.
func refRebuildTree(m model) []*diff.TreeNode {
	visible := make([]diff.FileEntry, 0, len(m.files))
	q := strings.ToLower(m.filter)
	for _, f := range m.files {
		if !m.showAll && f.LowAttention {
			continue
		}
		switch m.revFilter {
		case filterUnreviewed:
			if f.Reviewed {
				continue
			}
		case filterReviewed:
			if !f.Reviewed {
				continue
			}
		case filterWithComments:
			if len(m.comments[f.Path]) == 0 {
				continue
			}
		case filterOutdated:
			if len(m.outdatedComments[f.Path]) == 0 {
				continue
			}
		case filterBookmarked:
			if len(m.bookmarks[f.Path]) == 0 {
				continue
			}
		}
		if q != "" && !strings.Contains(strings.ToLower(f.Path), q) {
			continue
		}
		visible = append(visible, f)
	}
	tree := diff.BuildTree(visible)
	var restore func(ns []*diff.TreeNode)
	restore = func(ns []*diff.TreeNode) {
		for _, n := range ns {
			if !n.IsDir {
				continue
			}
			if m.collapsedDirs[n.Path] {
				n.Expanded = false
			}
			restore(n.Children)
		}
	}
	restore(tree)
	diff.Annotate(tree)
	return tree
}

func treeRowsSignature(tree []*diff.TreeNode) string {
	var rows []diff.Row
	diff.VisibleRows(tree, 0, nil, &rows)
	var b strings.Builder
	for _, r := range rows {
		b.WriteString(r.Node.Name)
		b.WriteByte('|')
		b.WriteString(r.Node.Path)
		b.WriteByte('|')
		if r.Node.IsDir {
			b.WriteString("d")
		} else {
			b.WriteString("f")
		}
		b.WriteString("|")
		if r.Node.IsDir {
			b.WriteString(itoa(r.Node.Files))
			b.WriteByte('/')
			b.WriteString(itoa(r.Node.Reviewed))
		}
		b.WriteByte('\n')
	}
	return b.String()
}

func TestRebuildUsesPrunedBaseTreeMatchingFullBuild(t *testing.T) {
	files := []diff.FileEntry{
		{Path: "a/one.go", Status: diff.Modified, Added: 3, Deleted: 1, Reviewed: true},
		{Path: "a/two.go", Status: diff.Modified, Added: 2},
		{Path: "b/three.go", Status: diff.Added, Added: 5, Reviewed: true},
		{Path: "b/four.go", Status: diff.Modified, Added: 1},
		{Path: "c/lock.lock", Status: diff.Modified, Added: 9, LowAttention: true},
		{Path: "c/five.go", Status: diff.Modified, Added: 1, LowAttention: true, Reviewed: true},
	}
	m := model{files: files, width: 100, height: 30, opts: DefaultOptions()}
	m.theme = m.opts.Theme
	m.comments = map[string]map[string]Comment{
		"a/one.go":  {"c1": {ID: "c1", Path: "a/one.go"}},
		"b/four.go": {"c2": {ID: "c2", Path: "b/four.go", Resolved: true}},
	}
	m.bookmarks = map[string]map[string]bool{
		"a/one.go":   {"n:1": true},
		"b/three.go": {"n:2": true, "o:2": true},
	}
	for _, showAll := range []bool{false, true} {
		for _, rf := range []reviewedFilter{filterAll, filterUnreviewed, filterReviewed, filterWithComments, filterOutdated, filterBookmarked} {
			for _, filter := range []string{"", "a/", "one", "zzz"} {
				for _, collapse := range []string{"", "a", "b"} {
					m.showAll = showAll
					m.revFilter = rf
					m.filter = filter
					m.collapsedDirs = map[string]bool{}
					if collapse != "" {
						m.collapsedDirs[collapse] = true
					}
					m.baseTree = nil // force base rebuild for the first combination
					m.rebuild()
					got := treeRowsSignature(m.tree)
					want := treeRowsSignature(refRebuildTree(m))
					if got != want {
						t.Fatalf("showAll=%v rf=%v filter=%q collapse=%q mismatch:\ngot:\n%s\nwant:\n%s", showAll, rf, filter, collapse, got, want)
					}
					// Now the cached base tree is reused: toggle one mark, rebuild,
					// and compare again.
					m.files[0].Reviewed = !m.files[0].Reviewed
					m.rebuild()
					got = treeRowsSignature(m.tree)
					want = treeRowsSignature(refRebuildTree(m))
					if got != want {
						t.Fatalf("after toggle showAll=%v rf=%v filter=%q mismatch:\ngot:\n%s\nwant:\n%s", showAll, rf, filter, got, want)
					}
					m.files[0].Reviewed = !m.files[0].Reviewed
				}
			}
		}
	}
}

func TestRebuildInvalidatesBaseTreeOnPathChange(t *testing.T) {
	m := testModel(3)
	m.files[0].Path = "renamed/新.go"
	m.rebuild()
	if m.baseTreeKey == 0 {
		t.Fatal("base tree key not set")
	}
	got := treeRowsSignature(m.tree)
	want := treeRowsSignature(refRebuildTree(m))
	if got != want {
		t.Fatalf("path change mismatch:\ngot:\n%s\nwant:\n%s", got, want)
	}
	// Shrink the file list (test-style mutation) and rebuild.
	m.files = m.files[:2]
	m.rebuild()
	if got, want := treeRowsSignature(m.tree), treeRowsSignature(refRebuildTree(m)); got != want {
		t.Fatalf("shrink mismatch:\ngot:\n%s\nwant:\n%s", got, want)
	}
	// Replace with a same-length, same-path slice of new entries (reload-style).
	old := append([]diff.FileEntry(nil), m.files...)
	replacement := make([]diff.FileEntry, len(old))
	copy(replacement, old)
	for i := range replacement {
		replacement[i].Reviewed = true
	}
	m.files = replacement
	m.rebuild()
	// Every file node's File pointer must point into the new slice, not the
	// replaced one.
	byPath := map[string]*diff.FileEntry{}
	for i := range m.files {
		byPath[m.files[i].Path] = &m.files[i]
	}
	for _, r := range m.rows {
		if r.Node.IsDir || r.Node.File == nil {
			continue
		}
		if r.Node.File != byPath[r.Node.File.Path] {
			t.Fatalf("file node %q points to a stale entry", r.Node.File.Path)
		}
	}
	if got, want := treeRowsSignature(m.tree), treeRowsSignature(refRebuildTree(m)); got != want {
		t.Fatalf("replacement mismatch:\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func TestRebuildReusesBaseTreeSkeleton(t *testing.T) {
	m := testModel(200)
	base := m.baseTree
	// A reviewed toggle changes only the mark; the base skeleton (and its
	// file nodes) must be reused, not rebuilt.
	m.files[0].Reviewed = true
	m.rebuild()
	if len(m.baseTree) != len(base) {
		t.Fatalf("base tree length changed: %d vs %d", len(m.baseTree), len(base))
	}
	// A previously pruned-away review state change (filter) also reuses it.
	m.revFilter = filterUnreviewed
	m.rebuild()
	m.revFilter = filterReviewed
	m.rebuild()
	if len(m.baseTree) == 0 || m.baseTree[0] != base[0] {
		t.Fatal("base tree skeleton was rebuilt without a file-list change")
	}
	var filePtrs []*diff.FileEntry
	var walk func(ns []*diff.TreeNode)
	walk = func(ns []*diff.TreeNode) {
		for _, n := range ns {
			if n.IsDir {
				walk(n.Children)
				continue
			}
			filePtrs = append(filePtrs, n.File)
		}
	}
	walk(m.baseTree)
	for _, fp := range filePtrs {
		if fp == nil {
			t.Fatal("file node without File in base tree")
		}
	}
}

func BenchmarkTreeReviewedToggle(b *testing.B) {
	m := syntheticModel(2000)
	m.revFilter = filterUnreviewed
	m.rebuild()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.files[i%len(m.files)].Reviewed = !m.files[i%len(m.files)].Reviewed
		m.rebuild()
	}
}

// refRebuildToggleBench builds the visible tree directly (old path).
func BenchmarkRefTreeReviewedToggle(b *testing.B) {
	m := syntheticModel(2000)
	m.revFilter = filterUnreviewed
	m.rebuild()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.files[i%len(m.files)].Reviewed = !m.files[i%len(m.files)].Reviewed
		m.tree = refRebuildTree(m)
	}
}

func TestTreeReviewedToggleRefreshesFingerprint(t *testing.T) {
	repo, m := newModelRepo(t)
	path := firstFilePath(t, m)
	// Mutate the worktree after the initial load so the cached fingerprint is
	// stale, then toggle the mark with Space: the toggle must refresh the
	// fingerprint so the next open/refresh does not invalidate the mark just
	// set.
	if err := os.WriteFile(filepath.Join(repo.Dir, path), []byte("changed after load\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	oldFP := m.fingerprints[path]
	m = markFileReviewed(t, m)
	if !fileReviewed(m, path) {
		t.Fatalf("Space did not mark %s reviewed", path)
	}
	if m.fingerprints[path] == oldFP {
		t.Fatalf("toggle did not refresh fingerprint for %s (still %q)", path, oldFP)
	}
	// A diff open/refresh now sees the refreshed snapshot and keeps the mark.
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	m = runCmd(nm.(model), cmd)
	if !fileReviewed(m, path) {
		t.Fatalf("mark invalidated right after toggle for %s", path)
	}
}
