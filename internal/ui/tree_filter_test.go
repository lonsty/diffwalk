package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/diff"
)

func treeRowPaths(m model) []string {
	var out []string
	for _, r := range m.rows {
		if !r.Node.IsDir && r.Node.File != nil {
			out = append(out, r.Node.File.Path)
		}
	}
	return out
}

func pressKey(m model, k string) model {
	nm, _ := m.Update(keyMsgFor(k))
	return nm.(model)
}

func keyMsgFor(k string) tea.KeyMsg {
	switch k {
	case "esc":
		return tea.KeyMsg{Type: tea.KeyEsc}
	case "enter":
		return tea.KeyMsg{Type: tea.KeyEnter}
	case "backspace":
		return tea.KeyMsg{Type: tea.KeyBackspace}
	case "tab":
		return tea.KeyMsg{Type: tea.KeyTab}
	case "shift+tab":
		return tea.KeyMsg{Type: tea.KeyShiftTab}
	}
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
}

func TestTreeFilterTypingMatchesAndBadge(t *testing.T) {
	m := testModel(6)
	// Give distinct paths so the filter can separate them.
	for i := range m.files {
		if i%2 == 0 {
			m.files[i].Path = "alpha/file_" + itoa(i) + ".go"
		} else {
			m.files[i].Path = "beta/file_" + itoa(i) + ".go"
		}
	}
	m.rebuild()
	if len(treeRowPaths(m)) != 6 {
		t.Fatalf("setup: %d file rows, want 6", len(treeRowPaths(m)))
	}

	// '/' enters filter input; badge shows "filter".
	m = pressKey(m, "/")
	if !m.filterMode {
		t.Fatal("/ should enter filter mode")
	}
	if b := m.pageSpec().Badge(m); b != "filter" {
		t.Fatalf("empty filter badge = %q, want filter", b)
	}
	for _, r := range "alpha" {
		m = pressKey(m, string(r))
	}
	if m.filter != "alpha" {
		t.Fatalf("filter = %q, want alpha", m.filter)
	}
	if b := m.pageSpec().Badge(m); b != "filter alpha" {
		t.Fatalf("filter badge = %q, want filter alpha", b)
	}
	paths := treeRowPaths(m)
	if len(paths) != 3 {
		t.Fatalf("filtered paths = %v, want 3 alpha files", paths)
	}
	for _, p := range paths {
		if !strings.Contains(p, "alpha/") {
			t.Fatalf("filtered row outside match: %q", p)
		}
	}
	// Page shortcuts do not fire while typing a filter: "a" is appended to the
	// query instead of toggling showAll.
	before := len(m.files)
	m = pressKey(m, "a")
	if m.showAll {
		t.Fatal("a must be typed into the filter, not toggle showAll")
	}
	if len(m.files) != before {
		t.Fatal("filter typing must not alter files")
	}
	if m.filter != "alphaa" {
		t.Fatalf("typed filter = %q, want alphaa", m.filter)
	}
	// Backspace removes a character and re-filters.
	m = pressKey(m, "backspace")
	if m.filter != "alpha" {
		t.Fatalf("after backspace filter = %q, want alpha", m.filter)
	}
	// Enter keeps the filter and exits input.
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if m.filterMode {
		t.Fatal("Enter should exit filter input")
	}
	if m.filter != "alpha" || len(treeRowPaths(m)) != 3 {
		t.Fatalf("filter should be kept after Enter: %q rows=%d", m.filter, len(treeRowPaths(m)))
	}
	// Esc on the tree (not in input) clears the filter and restores rows.
	m = pressKey(m, "esc")
	if m.filter != "" {
		t.Fatalf("Esc should clear filter: %q", m.filter)
	}
	if len(treeRowPaths(m)) != 6 {
		t.Fatalf("cleared filter rows = %d, want 6", len(treeRowPaths(m)))
	}
}

func TestTreeFilterNoMatchShowsMessage(t *testing.T) {
	m := testModel(3)
	m = pressKey(m, "/")
	for _, r := range "zzz" {
		m = pressKey(m, string(r))
	}
	if len(m.rows) != 0 {
		t.Fatalf("no-match rows = %d, want 0", len(m.rows))
	}
	view := stripANSI(strings.Join(m.emptyTreeLines(), "\n"))
	if !strings.Contains(view, "no files match") || !strings.Contains(view, "esc") {
		t.Fatalf("no-match message missing: %q", view)
	}
	// Esc in input clears the filter and restores the list.
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.filterMode || m.filter != "" || len(m.rows) == 0 {
		t.Fatalf("Esc should clear filter and restore rows: mode=%v filter=%q rows=%d", m.filterMode, m.filter, len(m.rows))
	}
}

func TestTreeFilterCaseInsensitiveAndSurvivesReloadLikeRebuild(t *testing.T) {
	m := testModel(4)
	m.files[0].Path = "Dir/Alpha.go"
	m.rebuild()
	m = pressKey(m, "/")
	for _, r := range "ALP" {
		m = pressKey(m, string(r))
	}
	if got := treeRowPaths(m); len(got) != 1 || got[0] != "Dir/Alpha.go" {
		t.Fatalf("case-insensitive filter got %v", got)
	}
	// A rebuild triggered by other actions keeps the filter applied.
	m.showAll = true
	m.rebuild()
	if got := treeRowPaths(m); len(got) != 1 || got[0] != "Dir/Alpha.go" {
		t.Fatalf("filter should persist across rebuild: %v", got)
	}
}

func TestTreeJumpNextUnreviewed(t *testing.T) {
	m := testModel(4)
	// Mark all reviewed, then leave file_1 unreviewed.
	for i := range m.files {
		m.files[i].Reviewed = true
	}
	m.files[1].Reviewed = false
	m.rebuild()
	// Put the cursor on a row before the unreviewed file (row 0 is root dir).
	m.cursor = 0
	m = pressKey(m, "n")
	wantRow := -1
	for i, r := range m.rows {
		if !r.Node.IsDir && r.Node.File != nil && r.Node.File.Path == m.files[1].Path {
			wantRow = i
			break
		}
	}
	if m.cursor != wantRow {
		t.Fatalf("n moved cursor to %d, want unreviewed row %d", m.cursor, wantRow)
	}
	// Pressing n again with only one unreviewed wraps to the same row.
	m = pressKey(m, "n")
	if m.cursor != wantRow {
		t.Fatalf("n wrap should land on same unreviewed row %d, got %d", wantRow, m.cursor)
	}
	// Mark everything reviewed: n sets a notice and keeps the cursor.
	m.files[1].Reviewed = true
	m.rebuild()
	cur := m.cursor
	m = pressKey(m, "n")
	if m.cursor != cur {
		t.Fatalf("all-reviewed n moved cursor %d -> %d", cur, m.cursor)
	}
	if !strings.Contains(m.notice, "reviewed") {
		t.Fatalf("all-reviewed n notice = %q", m.notice)
	}
}

func TestTreeFilterHintAndHelpEntries(t *testing.T) {
	m := testModel(2)
	m = pressKey(m, "/")
	hint := stripANSI(m.pageSpec().Hint(m))
	for _, want := range []string{"filter", "keep", "clear"} {
		if !strings.Contains(hint, want) {
			t.Fatalf("filter hint missing %q: %q", want, hint)
		}
	}
	help := stripANSI(strings.Join(m.helpLines(), "\n"))
	if !strings.Contains(help, "filter files by path") || !strings.Contains(help, "jump to the next / previous unreviewed file") {
		t.Fatalf("help missing filter/unreviewed entries")
	}
}

func TestTreeFilterInputOwnsDigitsAndHelp(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 120, 30
	if len(treeQuickActions(m)) == 0 {
		t.Fatal("setup: tree quick actions missing")
	}
	m = pressKey(m, "/")
	// Digits and "?" are query characters in filter mode, not quick action
	// keys or the help toggle.
	m = pressKey(m, "1")
	if m.headerEditing() || !m.filterMode {
		t.Fatalf("digit in filter mode should be typed: filterMode=%v hdr=%v", m.filterMode, m.headerEditing())
	}
	if m.filter != "1" {
		t.Fatalf("filter = %q, want 1", m.filter)
	}
	m = pressKey(m, "?")
	if m.showHelp {
		t.Fatal("? in filter mode must not open help")
	}
	if m.filter != "1?" {
		t.Fatalf("filter = %q, want 1?", m.filter)
	}
}

func TestTreeFilterAcceptsUnicode(t *testing.T) {
	m := testModel(3)
	m.files[0].Path = "目录/文件.go"
	m.files[1].Path = "src/main.go"
	m.files[2].Path = "src/util.go"
	m.rebuild()
	m = pressKey(m, "/")
	m = pressKey(m, "目")
	if m.filter != "目" {
		t.Fatalf("non-ASCII filter = %q, want 目", m.filter)
	}
	if got := treeRowPaths(m); len(got) != 1 || got[0] != "目录/文件.go" {
		t.Fatalf("unicode filter got %v", got)
	}
}

// TestTreeFilterClearedBeforeReturningToPicker guards that with a kept filter
// on a repository entered from the repository picker, Esc/q clear the filter
// first and only a subsequent press returns to the repository list.
func TestTreeFilterClearedBeforeReturningToPicker(t *testing.T) {
	m := testModel(6)
	m.width, m.height = 100, 30
	m.fromPicker = true
	for i := range m.files {
		if i%2 == 0 {
			m.files[i].Path = "alpha/file_" + itoa(i) + ".go"
		} else {
			m.files[i].Path = "beta/file_" + itoa(i) + ".go"
		}
	}
	m.rebuild()
	m.filter = "alpha"
	m.rebuild()
	if len(treeRowPaths(m)) != 3 {
		t.Fatalf("setup rows = %d, want 3", len(treeRowPaths(m)))
	}
	m = pressKey(m, "q")
	if m.cur != pageTree || m.filter != "" || len(treeRowPaths(m)) != 6 {
		t.Fatalf("q with filter: cur=%v filter=%q rows=%d, want tree cleared", m.cur, m.filter, len(treeRowPaths(m)))
	}
}

// TestTreeFilterRestoresCursorAfterClear guards that clearing the tree path
// filter returns the cursor to the row it was on when filtering started, and
// that typing/backspacing keeps the cursor in range.
func TestTreeFilterRestoresCursorAfterClear(t *testing.T) {
	m := testModel(6)
	for i := range m.files {
		if i%2 == 0 {
			m.files[i].Path = "alpha/file_" + itoa(i) + ".go"
		} else {
			m.files[i].Path = "beta/file_" + itoa(i) + ".go"
		}
	}
	m.rebuild()
	// Put the cursor on the last beta file.
	anchor := -1
	for i, r := range m.rows {
		if r.Node != nil && !r.Node.IsDir && strings.Contains(r.Node.Path, "beta/file_5.go") {
			anchor = i
			break
		}
	}
	if anchor < 0 {
		t.Fatal("setup: anchor row not found")
	}
	m.cursor = anchor
	m.syncViewport()
	// Filter to alpha only, then clear: cursor returns to the beta anchor.
	m = pressKey(m, "/")
	for _, r := range "alpha" {
		m = pressKey(m, string(r))
	}
	if len(m.rows) == 0 || m.cursor >= len(m.rows) {
		t.Fatalf("cursor out of range while filtering: cursor=%d rows=%d", m.cursor, len(m.rows))
	}
	m = pressKey(m, "esc")
	if m.filter != "" || len(treeRowPaths(m)) != 6 {
		t.Fatalf("filter not cleared: %q rows=%d", m.filter, len(treeRowPaths(m)))
	}
	if m.cursor != anchor || m.rows[m.cursor].Node == nil || m.rows[m.cursor].Node.Path != "beta/file_5.go" {
		t.Fatalf("cursor after clear = %d (%v), want anchor %d", m.cursor, m.rows[m.cursor].Node, anchor)
	}
	// Kept filter cleared with Esc on the tree (not in input) also restores.
	m = pressKey(m, "/")
	for _, r := range "alpha" {
		m = pressKey(m, string(r))
	}
	m = pressKey(m, "enter")
	m = pressKey(m, "esc")
	if m.cursor != anchor {
		t.Fatalf("cursor after kept-filter clear = %d, want anchor %d", m.cursor, anchor)
	}
	// If the anchor file disappears while filtering, the cursor clamps.
	m = pressKey(m, "/")
	for _, r := range "alpha" {
		m = pressKey(m, string(r))
	}
	m.files = m.files[:3]
	m.rebuild()
	m = pressKey(m, "esc")
	if m.cursor < 0 || m.cursor >= len(m.rows) {
		t.Fatalf("cursor not clamped after anchor removal: cursor=%d rows=%d", m.cursor, len(m.rows))
	}
}

func TestTreeFilterMultiTermAND(t *testing.T) {
	m := testModel(0)
	m.opts.Icons = false
	// Four files across two directories.
	m.files = []diff.FileEntry{
		{Path: "alpha/file_1.go", Status: diff.Modified, Added: 1},
		{Path: "alpha/other.go", Status: diff.Modified, Added: 1},
		{Path: "beta/file_2.go", Status: diff.Modified, Added: 1},
		{Path: "beta/file_1.go", Status: diff.Modified, Added: 1},
	}
	m.rebuild()
	// Terms combine with AND: "file_1" matches two files, adding "alpha"
	// narrows to the one in alpha.
	m.filter = "file_1"
	m.rebuild()
	if paths := treeRowPaths(m); len(paths) != 2 {
		t.Fatalf("single-term paths = %v", paths)
	}
	m.filter = "alpha file_1"
	m.rebuild()
	paths := treeRowPaths(m)
	if len(paths) != 1 || paths[0] != "alpha/file_1.go" {
		t.Fatalf("multi-term paths = %v", paths)
	}
	// Reverse order and mixed case behave the same.
	m.filter = "FILE_1 ALPHA"
	m.rebuild()
	if paths := treeRowPaths(m); len(paths) != 1 || paths[0] != "alpha/file_1.go" {
		t.Fatalf("reverse multi-term paths = %v", paths)
	}
	// Terms that only match different files yield no rows and the raw query
	// in the empty-state message.
	m.filter = "alpha file_2"
	m.rebuild()
	if len(m.rows) != 0 {
		t.Fatalf("disjoint terms rows = %d", len(m.rows))
	}
	if view := stripANSI(m.View()); !strings.Contains(view, `no files match "alpha file_2"`) {
		t.Fatalf("empty state missing raw query:\n%s", view)
	}
	// Whitespace-only filter behaves like no filter.
	m.filter = "   "
	m.rebuild()
	if paths := treeRowPaths(m); len(paths) != 4 {
		t.Fatalf("blank filter rows = %v", paths)
	}
}

func TestTreeFilterMultiTermHighlight(t *testing.T) {
	m := testModel(0)
	m.opts.Icons = false
	m.width = 100
	m.files = []diff.FileEntry{
		{Path: "alpha/file_1.go", Status: diff.Modified, Added: 1},
		{Path: "alpha/other.go", Status: diff.Modified, Added: 1},
	}
	m.rebuild()
	m.filter = "alpha file_1"
	m.rebuild()
	var fileRow, dirRow diff.Row
	for _, r := range m.rows {
		if r.Node == nil {
			continue
		}
		if r.Node.IsDir && r.Node.Name == "alpha" {
			dirRow = r
		}
		if !r.Node.IsDir && r.Node.Name == "file_1.go" {
			fileRow = r
		}
	}
	if fileRow.Node == nil || dirRow.Node == nil {
		t.Fatalf("filtered rows missing: %+v", m.rows)
	}
	hl := matchHighlightSeq(m)
	fileLine := m.renderRow(fileRow, false, false, 100)
	if !strings.Contains(fileLine, hl+"file_1") {
		t.Fatalf("file term not highlighted: %q", fileLine)
	}
	dirLine := m.renderRow(dirRow, false, false, 100)
	if !strings.Contains(dirLine, hl+"alpha") {
		t.Fatalf("dir term not highlighted: %q", dirLine)
	}
}
