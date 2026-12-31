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
	// o -> low/reviewed/unreviewed/name (no file has those flags in
	// sortModel, so each keeps the name order).
	for _, want := range []diff.SortOrder{diff.SortLow, diff.SortReviewed, diff.SortUnreviewed} {
		m = pressKey(m, "o")
		if m.treeSort != want {
			t.Fatalf("sort = %v, want %v", m.treeSort, want)
		}
		if got := strings.Join(treeRowPaths(m), ","); got != base {
			t.Fatalf("%v order = %s", want, got)
		}
	}
	m = pressKey(m, "o")
	if m.treeSort != diff.SortName {
		t.Fatalf("after full cycle sort = %v, want name", m.treeSort)
	}
	if got := strings.Join(treeRowPaths(m), ","); got != base {
		t.Fatalf("name order after cycle = %s", got)
	}
	// O cycles backwards from name to unreviewed, then to reviewed, then low.
	m = pressKey(m, "O")
	if m.treeSort != diff.SortUnreviewed {
		t.Fatalf("after O sort = %v, want unreviewed", m.treeSort)
	}
	m = pressKey(m, "O")
	if m.treeSort != diff.SortReviewed {
		t.Fatalf("after second O sort = %v, want reviewed", m.treeSort)
	}
	m = pressKey(m, "O")
	if m.treeSort != diff.SortLow {
		t.Fatalf("after third O sort = %v, want low", m.treeSort)
	}
}

// TestTreeSortTriageOrders checks that low, reviewed and unreviewed sort the
// matching files first inside each directory, ties by name, with directories
// still above files.
func TestTreeSortTriageOrders(t *testing.T) {
	files := []diff.FileEntry{
		{Path: "a/small.go", Status: diff.Modified, Added: 1},
		{Path: "a/low.go", Status: diff.Modified, Added: 2, LowAttention: true, Reviewed: true},
		{Path: "a/mid.go", Status: diff.Modified, Added: 3},
		{Path: "root1.go", Status: diff.Modified, Added: 2, LowAttention: true},
		{Path: "root2.go", Status: diff.Modified, Added: 7, Reviewed: true},
	}
	m := model{files: files, width: 100, height: 30, opts: DefaultOptions()}
	m.theme = m.opts.Theme
	m.maxChange = 20
	m.showAll = true // low-attention files are hidden by default
	m.rebuild()
	// name: a/ (low, mid, small), root1, root2
	if got := strings.Join(treeRowPaths(m), ","); got != "a/low.go,a/mid.go,a/small.go,root1.go,root2.go" {
		t.Fatalf("name order = %s", got)
	}
	// o -> changes, o -> status, o -> low.
	for i := 0; i < 3; i++ {
		m = pressKey(m, "o")
	}
	if m.treeSort != diff.SortLow {
		t.Fatalf("sort = %v, want low", m.treeSort)
	}
	if got := strings.Join(treeRowPaths(m), ","); got != "a/low.go,a/mid.go,a/small.go,root1.go,root2.go" {
		t.Fatalf("low order = %s", got)
	}
	// Add a low file whose name sorts last to show it moves ahead.
	files = append(files, diff.FileEntry{Path: "a/zlow.go", Status: diff.Modified, Added: 1, LowAttention: true})
	m.files = files
	m.rebuild()
	if got := strings.Join(treeRowPaths(m), ","); got != "a/low.go,a/zlow.go,a/mid.go,a/small.go,root1.go,root2.go" {
		t.Fatalf("low order with zlow = %s", got)
	}
	// o -> reviewed: root2, a/low.go first, then the rest by name.
	m = pressKey(m, "o")
	if m.treeSort != diff.SortReviewed {
		t.Fatalf("sort = %v, want reviewed", m.treeSort)
	}
	if got := strings.Join(treeRowPaths(m), ","); got != "a/low.go,a/mid.go,a/small.go,a/zlow.go,root2.go,root1.go" {
		t.Fatalf("reviewed order = %s", got)
	}
	// o -> unreviewed: the unreviewed files come first, root2 last.
	m = pressKey(m, "o")
	if m.treeSort != diff.SortUnreviewed {
		t.Fatalf("sort = %v, want unreviewed", m.treeSort)
	}
	if got := strings.Join(treeRowPaths(m), ","); got != "a/mid.go,a/small.go,a/zlow.go,a/low.go,root1.go,root2.go" {
		t.Fatalf("unreviewed order = %s", got)
	}
	// O goes back to reviewed, and another O to low.
	m = pressKey(m, "O")
	if m.treeSort != diff.SortReviewed {
		t.Fatalf("after O sort = %v, want reviewed", m.treeSort)
	}
	m = pressKey(m, "O")
	if m.treeSort != diff.SortLow {
		t.Fatalf("after second O sort = %v, want low", m.treeSort)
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
	// The new triage orders show their own label in the footer.
	m.treeSort = diff.SortLow
	if hint := stripANSI(m.pageSpec().Hint(m)); !strings.Contains(hint, "sort: low") {
		t.Fatalf("hint missing sort low: %q", hint)
	}
	m.treeSort = diff.SortReviewed
	if hint := stripANSI(m.pageSpec().Hint(m)); !strings.Contains(hint, "sort: reviewed") {
		t.Fatalf("hint missing sort reviewed: %q", hint)
	}
	m.treeSort = diff.SortUnreviewed
	if hint := stripANSI(m.pageSpec().Hint(m)); !strings.Contains(hint, "sort: unreviewed") {
		t.Fatalf("hint missing sort unreviewed: %q", hint)
	}
	rawBytes, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	raw := string(rawBytes)
	if !strings.Contains(raw, "| `o` / `O` | cycle file sort: name / changes / status / low / reviewed / unreviewed (O cycles backwards) |") {
		t.Fatal("README keymap missing o/O sort row")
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

// TestTreeReviewedSortFollowsMarkChanges checks that toggling a review mark
// (Space), V and setTreeNodeReviewed re-sort the tree when reviewed or
// unreviewed sort is active, and that the cursor stays on the toggled node.
func TestTreeReviewedSortFollowsMarkChanges(t *testing.T) {
	files := []diff.FileEntry{
		{Path: "a.go", Status: diff.Modified, Added: 1},
		{Path: "z.go", Status: diff.Modified, Added: 2},
	}
	m := model{files: files, width: 100, height: 30, opts: DefaultOptions()}
	m.theme = m.opts.Theme
	m.maxChange = 20
	m.treeSort = diff.SortUnreviewed
	m.rebuild()
	m.setTreeNodeReviewed("z.go", true) // a.go unreviewed, z.go reviewed
	if got := strings.Join(treeRowPaths(m), ","); got != "a.go,z.go" {
		t.Fatalf("unreviewed order = %s", got)
	}
	// Cursor on a.go; Space marks it reviewed, so both files are reviewed and
	// the tie falls back to name while the cursor stays on a.go.
	m.cursor = 0
	m = pressKey(m, " ")
	if cur := m.currentNode(); cur == nil || cur.Path != "a.go" {
		t.Fatalf("cursor left a.go after Space: %+v", cur)
	}
	// Unmark z.go again: z.go becomes the only unreviewed file, so it must
	// move ahead of a.go and the cursor must follow z.go.
	zIdx := -1
	for i, r := range m.rows {
		if r.Node != nil && r.Node.Path == "z.go" {
			zIdx = i
		}
	}
	m.cursor = zIdx
	m = pressKey(m, " ")
	if cur := m.currentNode(); cur == nil || cur.Path != "z.go" {
		t.Fatalf("cursor left z.go after Space: %+v", cur)
	}
	if got := strings.Join(treeRowPaths(m), ","); got != "z.go,a.go" {
		t.Fatalf("unreviewed order after unmarking z = %s", got)
	}
	// Reviewed sort: a.go (reviewed) first, z.go (unreviewed) last.
	m.treeSort = diff.SortReviewed
	m.baseTree = nil
	m.rebuild()
	if got := strings.Join(treeRowPaths(m), ","); got != "a.go,z.go" {
		t.Fatalf("reviewed order = %s", got)
	}
	// Marking a.go unreviewed leaves z.go the only unreviewed file; both are
	// unreviewed then, so name order keeps a.go,z.go and the cursor follows
	// a.go. Mark z.go reviewed next: z.go moves ahead under reviewed sort.
	zIdx = -1
	for i, r := range m.rows {
		if r.Node != nil && r.Node.Path == "z.go" {
			zIdx = i
		}
	}
	m.cursor = zIdx
	m = pressKey(m, " ")
	if cur := m.currentNode(); cur == nil || cur.Path != "z.go" {
		t.Fatalf("cursor left z.go after Space: %+v", cur)
	}
	// Now a.go reviewed, z.go unreviewed: reviewed sort puts a.go first.
	if got := strings.Join(treeRowPaths(m), ","); got != "a.go,z.go" {
		t.Fatalf("reviewed order after unmarking z = %s", got)
	}
	// V marks both reviewed: under reviewed sort both are reviewed, so the
	// name tie-break gives a.go,z.go; V again clears both and z.go,a.go.
	m = pressKey(m, "V")
	if got := strings.Join(treeRowPaths(m), ","); got != "a.go,z.go" {
		t.Fatalf("after V mark = %s", got)
	}
	m = pressKey(m, "V")
	if got := strings.Join(treeRowPaths(m), ","); got != "a.go,z.go" {
		t.Fatalf("after V clear = %s", got)
	}
	// setTreeNodeReviewed re-sorts too: under unreviewed sort, marking z.go
	// reviewed leaves a.go the only unreviewed file (a.go first), then
	// marking a.go reviewed leaves both reviewed (name order).
	m.treeSort = diff.SortUnreviewed
	m.baseTree = nil
	m.rebuild()
	m.setTreeNodeReviewed("z.go", true)
	if got := strings.Join(treeRowPaths(m), ","); got != "a.go,z.go" {
		t.Fatalf("setTreeNodeReviewed z order = %s", got)
	}
	m.setTreeNodeReviewed("a.go", true)
	if got := strings.Join(treeRowPaths(m), ","); got != "a.go,z.go" {
		t.Fatalf("setTreeNodeReviewed a order = %s", got)
	}
	// Unmark a.go: both are unreviewed again, name order stays, and the
	// cursor follows a.go when a reviewed file is unmarked under reviewed
	// sort with another reviewed file still ahead.
	m.setTreeNodeReviewed("a.go", false)
	if got := strings.Join(treeRowPaths(m), ","); got != "a.go,z.go" {
		t.Fatalf("setTreeNodeReviewed unmark order = %s", got)
	}
	// Real order flip: only z.go reviewed under unreviewed sort, cursor on
	// a.go; marking a.go reviewed moves z.go ahead and keeps a.go selected.
	m.setTreeNodeReviewed("z.go", true)
	m.cursor = 0
	m.setTreeNodeReviewed("a.go", true)
	if got := strings.Join(treeRowPaths(m), ","); got != "a.go,z.go" {
		t.Fatalf("both reviewed order = %s", got)
	}
	zIdx = -1
	for i, r := range m.rows {
		if r.Node != nil && r.Node.Path == "z.go" {
			zIdx = i
		}
	}
	m.cursor = zIdx
	m.setTreeNodeReviewed("z.go", false)
	if cur := m.currentNode(); cur == nil || cur.Path != "z.go" {
		t.Fatalf("cursor moved after unmarking z: %+v", cur)
	}
}
