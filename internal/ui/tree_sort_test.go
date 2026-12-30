package ui

import (
	"os"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/diff"
)

func sortModel() model {
	files := []diff.FileEntry{
		{Path: "a/small.go", Status: diff.Modified, Added: 1, Deleted: 0},
		{Path: "a/big.go", Status: diff.Added, Added: 9, Deleted: 0},
		{Path: "b/mid.go", Status: diff.Deleted, Added: 0, Deleted: 4},
		{Path: "root1.go", Status: diff.Modified, Added: 2},
		{Path: "root2.go", Status: diff.Untracked, Added: 7},
	}
	m := model{files: files, width: 100, height: 30, opts: DefaultOptions()}
	m.theme = m.opts.Theme
	m.maxChange = 20
	m.rebuild()
	return m
}

func TestTreeSortCyclesAndOrders(t *testing.T) {
	m := sortModel()
	if m.treeSort != diff.SortName {
		t.Fatalf("default sort = %v, want name", m.treeSort)
	}
	base := strings.Join(treeRowPaths(m), ",")
	if base != "a/big.go,a/small.go,b/mid.go,root1.go,root2.go" {
		t.Fatalf("name order = %s", base)
	}
	// o -> changes: root2 (7), root1 (2); within a: big.go (9), small.go (1).
	m = pressKey(m, "o")
	if m.treeSort != diff.SortChanges {
		t.Fatalf("after o sort = %v, want changes", m.treeSort)
	}
	if got := strings.Join(treeRowPaths(m), ","); got != "a/big.go,a/small.go,b/mid.go,root2.go,root1.go" {
		t.Fatalf("changes order = %s", got)
	}
	// o -> status: Added (a/big.go), Modified (a/small.go, root1.go),
	// Deleted (b/mid.go), Untracked (root2.go).
	m = pressKey(m, "o")
	if m.treeSort != diff.SortStatus {
		t.Fatalf("after second o sort = %v, want status", m.treeSort)
	}
	if got := strings.Join(treeRowPaths(m), ","); got != "a/big.go,a/small.go,b/mid.go,root1.go,root2.go" {
		t.Fatalf("status order = %s", got)
	}
	// o -> back to name.
	m = pressKey(m, "o")
	if m.treeSort != diff.SortName {
		t.Fatalf("after third o sort = %v, want name", m.treeSort)
	}
	if got := strings.Join(treeRowPaths(m), ","); got != base {
		t.Fatalf("name order after cycle = %s", got)
	}
}

func TestTreeSortKeepsCursorOnSameNode(t *testing.T) {
	m := sortModel()
	// Cursor on root2.go (last row in name order).
	for i, r := range m.rows {
		if r.Node != nil && r.Node.Path == "root2.go" {
			m.cursor = i
		}
	}
	m = pressKey(m, "o")
	cur := m.currentNode()
	if cur == nil || cur.Path != "root2.go" {
		t.Fatalf("cursor moved off root2.go: %+v", cur)
	}
	// On a file inside a directory too.
	for i, r := range m.rows {
		if r.Node != nil && r.Node.Path == "a/big.go" {
			m.cursor = i
		}
	}
	m = pressKey(m, "o")
	if cur := m.currentNode(); cur == nil || cur.Path != "a/big.go" {
		t.Fatalf("cursor moved off a/big.go: %+v", cur)
	}
}

func TestTreeSortHintAndDocs(t *testing.T) {
	m := sortModel()
	// The default sort keeps the footer unchanged (no sort hint); a
	// non-default sort adds the "sort: changes" hint so the help hint stays
	// visible on narrow terminals.
	hint := stripANSI(m.pageSpec().Hint(m))
	if strings.Contains(hint, "sort:") {
		t.Fatalf("default hint should not carry the sort hint: %q", hint)
	}
	if !strings.Contains(hint, "help") {
		t.Fatalf("default hint lost help: %q", hint)
	}
	m = pressKey(m, "o")
	if hint := stripANSI(m.pageSpec().Hint(m)); !strings.Contains(hint, "sort: changes") {
		t.Fatalf("hint missing sort changes: %q", hint)
	}
	rawBytes, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	raw := string(rawBytes)
	if !strings.Contains(raw, "| `o` | cycle file sort: name / changes / status |") {
		t.Fatal("README keymap missing o sort row")
	}
	if !strings.Contains(raw, "**Sort order**: `o` cycles") {
		t.Fatal("README tree section missing sort description")
	}
}

func TestTreeSortCombinesWithFilters(t *testing.T) {
	m := sortModel()
	m.filter = "root"
	m.rebuild()
	// Under a path filter only matching files remain and sorting still applies.
	if got := strings.Join(treeRowPaths(m), ","); got != "root1.go,root2.go" {
		t.Fatalf("filtered name order = %s", got)
	}
	m = pressKey(m, "o")
	if got := strings.Join(treeRowPaths(m), ","); got != "root2.go,root1.go" {
		t.Fatalf("filtered changes order = %s", got)
	}
	// Review filter + sort: mark root2 reviewed and show only reviewed.
	m.filter = ""
	m.revFilter = filterReviewed
	m.setTreeNodeReviewed("root2.go", true)
	m = pressKey(m, "o") // status
	if got := strings.Join(treeRowPaths(m), ","); got != "root2.go" {
		t.Fatalf("filtered reviewed status rows = %s", got)
	}
}

func TestTreeSortRebuildsBaseTreeCache(t *testing.T) {
	m := sortModel()
	first := m.baseTree
	m = pressKey(m, "o")
	if m.baseTreeSort != diff.SortChanges {
		t.Fatalf("baseTreeSort = %v, want changes", m.baseTreeSort)
	}
	if &m.baseTree[0] == &first[0] && sameTreeOrder(m.baseTree, first) {
		t.Fatal("base tree cache was not rebuilt for the new sort order")
	}
	// A filter rebuild with the same sort reuses the sorted base skeleton.
	sortedPtr := &m.baseTree[0]
	m.filter = "go"
	m.rebuild()
	if &m.baseTree[0] != sortedPtr {
		t.Fatal("filter rebuild should reuse the sorted base skeleton")
	}
	m.treeSort = diff.SortName
	m.rebuild()
	if m.baseTreeSort != diff.SortName {
		t.Fatal("switching sort back must rebuild the base tree")
	}
}

func sameTreeOrder(a, b []*diff.TreeNode) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestTreeSortPersistsAcrossReload(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 30
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'o'}})
	m = nm.(model)
	if m.treeSort != diff.SortChanges {
		t.Fatalf("sort = %v", m.treeSort)
	}
	// A reload rebuilds the change list but keeps the chosen sort.
	m = runCmd(m, m.reloadCmd())
	if m.treeSort != diff.SortChanges {
		t.Fatalf("reload lost sort: %v", m.treeSort)
	}
	if m.baseTreeSort != diff.SortChanges {
		t.Fatalf("baseTreeSort after reload = %v", m.baseTreeSort)
	}
}

func TestTreeSortEmptyDirAndFilePathCollision(t *testing.T) {
	// A deleted file `a` and an added directory `a/` share the path; sorting
	// must keep the cursor on the file, not jump to the directory.
	files := []diff.FileEntry{
		{Path: "a", Status: diff.Deleted, Deleted: 3},
		{Path: "a/b.go", Status: diff.Added, Added: 1},
	}
	m := model{files: files, width: 100, height: 30, opts: DefaultOptions()}
	m.theme = m.opts.Theme
	m.rebuild()
	for i, r := range m.rows {
		if r.Node != nil && r.Node.Path == "a" && !r.Node.IsDir {
			m.cursor = i
		}
	}
	m = pressKey(m, "o")
	cur := m.currentNode()
	if cur == nil || cur.Path != "a" || cur.IsDir {
		t.Fatalf("cursor moved to %+v, want the file a", cur)
	}
}

func TestTreeSortKeyUnderPathCollisionRebuild(t *testing.T) {
	m := sortModel()
	m.filter = "big"
	m.rebuild()
	for i, r := range m.rows {
		if r.Node != nil && r.Node.Path == "a/big.go" {
			m.cursor = i
		}
	}
	m = pressKey(m, "o")
	if cur := m.currentNode(); cur == nil || cur.Path != "a/big.go" {
		t.Fatalf("cursor lost under filter: %+v", cur)
	}
}

func TestTreeSortRebuildsWhenCountsChange(t *testing.T) {
	m := sortModel()
	m = pressKey(m, "o") // changes
	treeRowPaths(m)
	// Mutate a file's change counts in place: the base tree fingerprint
	// includes status/added/deleted so the order must be recomputed.
	for i := range m.files {
		if m.files[i].Path == "root1.go" {
			m.files[i].Added = 99
		}
	}
	m.rebuild()
	if got := strings.Join(treeRowPaths(m), ","); got != "a/big.go,a/small.go,b/mid.go,root1.go,root2.go" {
		t.Fatalf("order after in-place count change = %s", got)
	}
}
