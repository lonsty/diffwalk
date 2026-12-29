package ui

import (
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/diff"
)

// TestTreeFilterMatchesUncached guards the lowercase-path filter cache produces
// the same filtered tree as a fresh scan for ASCII, case-insensitive and
// non-ASCII queries, and that a reloaded file list is matched (no stale cache).
func TestTreeFilterMatchesUncached(t *testing.T) {
	base := []diff.FileEntry{
		{Path: "pkg/a.go", Status: diff.Modified},
		{Path: "pkg/B.go", Status: diff.Modified},
		{Path: "doc/README.md", Status: diff.Modified},
		{Path: "src/中文文件.go", Status: diff.Modified},
	}
	m := model{files: base, width: 100, height: 30, opts: DefaultOptions()}
	m.theme = m.opts.Theme
	for _, q := range []string{"a.go", "b.go", "readme", "中文", "PGK", "zzz"} {
		m.filter = q
		m.rebuild()
		m.rebuild()
		got := filterPaths(m.rows)
		// Fresh reference: no cache.
		ref := model{files: base, width: 100, height: 30, opts: DefaultOptions()}
		ref.theme = ref.opts.Theme
		ref.filter = q
		ref.filterLowerRef()
		if len(got) != len(refPaths(ref)) {
			t.Fatalf("q=%q filtered %v != reference %v", q, got, refPaths(ref))
		}
		for i := range got {
			if got[i] != refPaths(ref)[i] {
				t.Fatalf("q=%q path %d = %q, want %q", q, i, got[i], refPaths(ref)[i])
			}
		}
	}
	// File list changes (reload) must be reflected, not served from cache.
	m.filter = "new"
	m.files = append(m.files, diff.FileEntry{Path: "pkg/new.go", Status: diff.Added})
	m.rebuild()
	if len(m.rows) == 0 {
		t.Fatal("reloaded file list not matched by filter")
	}
}

func filterPaths(rows []diff.Row) []string {
	var out []string
	for _, r := range rows {
		if !r.Node.IsDir && r.Node.File != nil {
			out = append(out, r.Node.File.Path)
		}
	}
	return out
}

// filterLowerRef is a reference implementation of the filter without a cache.
func (m *model) filterLowerRef() {
	q := ""
	for _, r := range m.filter {
		q += string(r)
	}
	visible := make([]diff.FileEntry, 0, len(m.files))
	for _, f := range m.files {
		if !m.showAll && f.LowAttention {
			continue
		}
		// Compare with the cached value computed here afresh (not via model cache).
		lp := strings.ToLower(f.Path)
		if q != "" && !strings.Contains(lp, q) {
			continue
		}
		visible = append(visible, f)
	}
	m.tree = diff.BuildTree(visible)
	m.refreshRows()
}

func refPaths(m model) []string {
	var out []string
	for _, r := range m.rows {
		if !r.Node.IsDir && r.Node.File != nil {
			out = append(out, r.Node.File.Path)
		}
	}
	return out
}
