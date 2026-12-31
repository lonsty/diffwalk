package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// stickySearchRepo builds a repo with two changed files: a.txt and b.txt both
// carry the same marker, so keeping the query across J/K lands on a match in
// each.
func stickySearchRepo(t *testing.T) model {
	t.Helper()
	_, m := newModelRepo(t)
	m.width, m.height = 100, 30
	return m
}

// J keeps the committed diff search query, recomputes the hits on the next
// file and jumps to its first match; K keeps it back.
func TestDiffSearchQueryKeptAcrossFileNav(t *testing.T) {
	m := stickySearchRepo(t)
	m.diffLines = []string{"@@ -1 +1 @@", "-one", "+one", "+needle alpha"}
	m.diffPlain = plainTexts(m.diffLines)
	m.applyDiffLoaded(m.diffLines, "")
	m.diffPath = "a.txt"
	m.searchQuery = "needle"
	m.refreshSearch(true)
	if len(m.searchHits) != 1 {
		t.Fatalf("setup hits = %v", m.searchHits)
	}
	// Simulate J switching to b.txt whose diff also has needle: openDiff
	// clears per-file hits but keeps the query, then the load recomputes.
	m.applyDiffLoaded([]string{"@@ -5 +5 @@", "-old", "+needle beta"}, "")
	if m.searchQuery != "needle" {
		t.Fatalf("query after J = %q, want needle", m.searchQuery)
	}
	if len(m.searchHits) != 1 || !strings.Contains(m.diffPlain[m.diffCur], "needle beta") {
		t.Fatalf("hits after J = %v cur=%q", m.searchHits, m.diffPlain[m.diffCur])
	}
	// The hit is highlighted in the rendered row.
	if !strings.Contains(m.highlightLine(m.diffLines[m.searchHits[0]], m.searchHits[0]), "\033[") {
		t.Fatal("recomputed hit should be highlighted")
	}
}

// J/K through the real key path keeps the query: openDiff prepares a fresh
// search for the new file and the loaded diff refreshes hits.
func TestDiffSearchQueryKeptThroughOpenDiff(t *testing.T) {
	m := stickySearchRepo(t)
	// Open the first file row as the diff, then commit a query.
	m.cursor = firstFileRow(m)
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = runCmd(nm.(model), cmd)
	if m.cur != pageDiff {
		t.Fatalf("open diff: cur=%v", m.cur)
	}
	first := m.diffPath
	// While the search input is active J is typed into the query, not a file
	// switch; Enter commits the query and leaves the input.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("zz_unique_query")})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'J'}})
	m = nm.(model)
	if m.diffPath != first || m.searchQuery != "zz_unique_queryJ" {
		t.Fatalf("J in input: path=%q q=%q", m.diffPath, m.searchQuery)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlU})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("zz_unique_query")})
	m = nm.(model)
	nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if m.searchMode || m.searchQuery != "zz_unique_query" {
		t.Fatalf("Enter should commit: mode=%v q=%q", m.searchMode, m.searchQuery)
	}
	// J (outside the input) moves to the next file keeping the query.
	nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'J'}})
	m = nm.(model)
	if cmd == nil {
		t.Fatal("J should load the next file")
	}
	if m.searchMode {
		t.Fatal("J should leave the search input committed")
	}
	if m.searchQuery != "zz_unique_query" {
		t.Fatalf("J dropped the query: %q", m.searchQuery)
	}
	m = runCmd(m, cmd)
	if m.diffPath == first {
		t.Fatalf("J did not switch file: still %q", m.diffPath)
	}
	if m.searchQuery != "zz_unique_query" {
		t.Fatalf("query lost after load: %q", m.searchQuery)
	}
	// No match in the new diff: the footer reports the no-match state.
	tail := stripANSI(m.pageSpec().Tail(m))
	if !strings.Contains(tail, "/zz_unique_query") || !strings.Contains(tail, "no match") {
		t.Fatalf("tail after J = %q", tail)
	}
	// K keeps it back to the previous file.
	nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'K'}})
	m = nm.(model)
	m = runCmd(m, cmd)
	if m.diffPath != first || m.searchQuery != "zz_unique_query" {
		t.Fatalf("K back: path=%q (want %q) q=%q", m.diffPath, first, m.searchQuery)
	}
	// Esc on the diff clears the query before leaving (back ladder), then a
	// second Esc returns to the tree.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.searchQuery != "" || m.cur != pageDiff {
		t.Fatalf("first esc should clear query: q=%q cur=%v", m.searchQuery, m.cur)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.cur != pageTree || m.searchQuery != "" {
		t.Fatalf("second esc should return to tree: cur=%v q=%q", m.cur, m.searchQuery)
	}
}

// A committed query survives closing a diff and reopening a file from the
// tree only when it was not cleared; closeDiff clears it.
func TestDiffSearchQueryClearedByReloadAndClose(t *testing.T) {
	m := stickySearchRepo(t)
	m.cursor = firstFileRow(m)
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = runCmd(nm.(model), cmd)
	m.searchQuery = "kept"
	m.searchHits = []int{0}
	// Reload (r) clears the query and the whole-file cache.
	nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	m = runCmd(nm.(model), cmd)
	if m.searchQuery != "" || len(m.searchHits) != 0 || m.fileSearchKey != "" {
		t.Fatalf("reload did not clear search: q=%q hits=%v key=%q", m.searchQuery, m.searchHits, m.fileSearchKey)
	}
	// Search again, then close the diff: closeDiff clears the query.
	m.searchQuery = "kept"
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.searchQuery != "" || m.cur != pageDiff {
		t.Fatalf("esc should clear query first: q=%q cur=%v", m.searchQuery, m.cur)
	}
	m.searchQuery = "kept"
	m.diffPath = "a.txt"
	m.closeDiff()
	if m.searchQuery != "" || len(m.searchHits) != 0 {
		t.Fatalf("closeDiff did not clear search: q=%q", m.searchQuery)
	}
	// f (whole file toggle) keeps the query and recomputes hits on the new
	// view.
	m.cur = pageDiff
	m.diffPath = "a.txt"
	m.searchQuery = "kept"
	nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'f'}})
	m = runCmd(nm.(model), cmd)
	if m.searchQuery != "kept" || m.diffFull != true {
		t.Fatalf("f should keep search in whole-file view: q=%q full=%v", m.searchQuery, m.diffFull)
	}
}

// Opening the ref picker from the diff and cancelling leaves the diff page
// for the tree; the old query must not resurface when a file is opened.
func TestDiffSearchQueryClearedByRefPickerFromDiff(t *testing.T) {
	m := stickySearchRepo(t)
	m.cursor = firstFileRow(m)
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = runCmd(nm.(model), cmd)
	m.searchQuery = "stale_query"
	m.searchHits = []int{0}
	// b opens the ref picker from the diff.
	nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'b'}})
	m = nm.(model)
	if m.cur != pagePicker {
		t.Fatalf("b: cur=%v", m.cur)
	}
	if m.searchQuery != "" || len(m.searchHits) != 0 {
		t.Fatalf("ref picker from diff kept search: q=%q hits=%v", m.searchQuery, m.searchHits)
	}
	// Cancel back to the tree and open a file: no stale query returns.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.cur != pageTree {
		t.Fatalf("cancel: cur=%v", m.cur)
	}
	m.cursor = firstFileRow(m)
	nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = runCmd(nm.(model), cmd)
	if m.cur != pageDiff || m.searchQuery != "" {
		t.Fatalf("open after picker cancel: cur=%v q=%q", m.cur, m.searchQuery)
	}
}
