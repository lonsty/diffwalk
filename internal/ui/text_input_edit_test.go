package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/claude"
)

func keyType(m model, k tea.KeyType) model {
	nm, _ := m.Update(tea.KeyMsg{Type: k})
	return nm.(model)
}

func TestTreeFilterLineEditing(t *testing.T) {
	m := testModel(6)
	for i := range m.files {
		if i%2 == 0 {
			m.files[i].Path = "alpha/file_" + itoa(i) + ".go"
		} else {
			m.files[i].Path = "beta/file_" + itoa(i) + ".go"
		}
	}
	m.rebuild()
	m = pressKey(m, "/")
	m = typeRunes(m, "alpha")
	if len(treeRowPaths(m)) != 3 {
		t.Fatalf("setup: alpha rows = %d, want 3", len(treeRowPaths(m)))
	}
	// Move left 2 and insert "x": "alxpha" matches nothing, then Backspace
	// at the cursor removes the x and the rows return.
	m = keyType(m, tea.KeyLeft)
	m = keyType(m, tea.KeyLeft)
	m = typeRunes(m, "x")
	if m.filter != "alpxha" {
		t.Fatalf("mid-line insert filter = %q, want alpxha", m.filter)
	}
	if len(treeRowPaths(m)) != 0 {
		t.Fatalf("alpxha rows = %d, want 0", len(treeRowPaths(m)))
	}
	m = keyType(m, tea.KeyBackspace)
	if m.filter != "alpha" || len(treeRowPaths(m)) != 3 {
		t.Fatalf("backspace filter=%q rows=%d", m.filter, len(treeRowPaths(m)))
	}
	// Ctrl+A moves to the start, Delete removes the first rune.
	m = keyType(m, tea.KeyCtrlA)
	m = keyType(m, tea.KeyDelete)
	if m.filter != "lpha" {
		t.Fatalf("delete at start = %q", m.filter)
	}
	// Home then insert at the start.
	m = keyType(m, tea.KeyHome)
	m = typeRunes(m, "a")
	if m.filter != "alpha" {
		t.Fatalf("home insert = %q", m.filter)
	}
	// End to the end, then Ctrl+W deletes the previous word ("alpha").
	m = keyType(m, tea.KeyEnd)
	m = keyType(m, tea.KeyCtrlW)
	if m.filter != "" {
		t.Fatalf("ctrl+w = %q, want empty", m.filter)
	}
	// Backspace removes the rune before the cursor.
	m = typeRunes(m, "alpha")
	m = keyType(m, tea.KeyBackspace)
	if m.filter != "alph" {
		t.Fatalf("backspace = %q", m.filter)
	}
	// Ctrl+U clears to the line start and restores rows while staying in input.
	m = keyType(m, tea.KeyCtrlU)
	if m.filter != "" || !m.filterMode {
		t.Fatalf("ctrl+u filter=%q mode=%v", m.filter, m.filterMode)
	}
	if len(treeRowPaths(m)) != 6 {
		t.Fatalf("rows after ctrl+u = %d, want 6", len(treeRowPaths(m)))
	}
	m = pressKey(m, "/")
	m = typeRunes(m, "beta")
	// Esc clears and leaves input.
	m = pressKey(m, "esc")
	if m.filterMode || m.filter != "" {
		t.Fatalf("esc filter=%q mode=%v", m.filter, m.filterMode)
	}
}

func TestTreeFilterWordMovement(t *testing.T) {
	m := testModel(2)
	m = pressKey(m, "/")
	m = typeRunes(m, "foo bar baz")
	// Ctrl+Left moves to the start of "baz", Alt+B also by word.
	m = keyType(m, tea.KeyCtrlLeft)
	m = typeRunes(m, "X")
	if m.filter != "foo bar Xbaz" {
		t.Fatalf("ctrl+left insert = %q", m.filter)
	}
	m = keyType(m, tea.KeyCtrlRight)
	m = typeRunes(m, "Y")
	if m.filter != "foo bar XbazY" {
		t.Fatalf("ctrl+right insert = %q", m.filter)
	}
	// Alt+B moves left by a word: from the end, insert a marker in "XbazY".
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'b'}, Alt: true})
	m = nm.(model)
	if m.filter != "foo bar XbazY" {
		t.Fatalf("alt+b must not edit text: %q", m.filter)
	}
	m = typeRunes(m, "Z")
	if m.filter != "foo bar ZXbazY" {
		t.Fatalf("alt+b did not move by word before insert: %q", m.filter)
	}
	// Alt+F moves right by a word.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'f'}, Alt: true})
	m = nm.(model)
	m = typeRunes(m, "Q")
	if m.filter != "foo bar ZXbazYQ" {
		t.Fatalf("alt+f did not move by word before insert: %q", m.filter)
	}
	// Alt+Left moves left one word: from the end it lands at the start of the
	// last word, so inserting W there yields "foo bar WZXbazYQ".
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyLeft, Alt: true})
	m = nm.(model)
	m = typeRunes(m, "W")
	if m.filter != "foo bar WZXbazYQ" {
		t.Fatalf("alt+left did not move by word: %q", m.filter)
	}
	// Alt+Right moves right one word to the end of "ZXbazYQ".
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight, Alt: true})
	m = nm.(model)
	m = typeRunes(m, "E")
	if m.filter != "foo bar WZXbazYQE" {
		t.Fatalf("alt+right did not move by word: %q", m.filter)
	}
	// Alt+Delete deletes the next word forward (none at end: no-op).
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyDelete, Alt: true})
	m = nm.(model)
	if m.filter != "foo bar WZXbazYQE" {
		t.Fatalf("alt+delete at end changed text: %q", m.filter)
	}
	// Alt+Backspace deletes the previous word ("WZXbazYQE").
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyBackspace, Alt: true})
	m = nm.(model)
	if m.filter != "foo bar " {
		t.Fatalf("alt+backspace = %q, want 'foo bar '", m.filter)
	}
}

func TestPickerCursorMoveDoesNotReloadCommits(t *testing.T) {
	m := openPickerModel(t)
	m = pressKey(m, "/")
	m = typeRunes(m, "main")
	baseGen := m.picker.commitGen
	baseCommits := len(m.picker.commits)
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyLeft})
	m = nm.(model)
	if cmd != nil {
		t.Fatalf("cursor move in picker search should not reload commits (cmd != nil)")
	}
	if m.picker.commitGen != baseGen || len(m.picker.commits) != baseCommits {
		t.Fatalf("cursor move reloaded commits: gen %d->%d commits %d->%d", baseGen, m.picker.commitGen, baseCommits, len(m.picker.commits))
	}
	if m.picker.filterCursor == 0 {
		t.Fatalf("cursor did not move left: %d", m.picker.filterCursor)
	}
}

func TestClaudeCursorMoveKeepsListOffset(t *testing.T) {
	m := claudeFilterModel(t)
	sessions := make([]claude.Session, 0, 30)
	for i := 0; i < 30; i++ {
		sessions = append(sessions, claude.Session{
			PID: i + 1, SessionID: "s-" + itoa(i), Name: "s" + itoa(i),
			CWD: "/work/a", Status: "idle", Socket: "/tmp/" + itoa(i) + ".sock", Token: "tok",
		})
	}
	m.claudePage.sessions = sessions
	m.width, m.height = 100, 16
	m = typeRunes(m, "/")
	m = typeRunes(m, "s")
	m.claudePage.offset = 2
	m.claudePage.cursor = 4
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyLeft})
	m = nm.(model)
	if m.claudePage.offset != 2 || m.claudePage.cursor != 4 {
		t.Fatalf("cursor move changed list state: offset=%d cursor=%d", m.claudePage.offset, m.claudePage.cursor)
	}
}

func TestDiffSearchLineEditing(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width, m.height = 100, 30
	m = pressKey(m, "/")
	m = typeRunes(m, "tw")
	hitsBefore := len(m.searchHits)
	if hitsBefore == 0 {
		t.Fatalf("search 'tw' should hit, hits=%d", hitsBefore)
	}
	// Insert middle char via Home + move: make it "tWO" (case-insensitive still hits).
	m = keyType(m, tea.KeyHome)
	m = keyType(m, tea.KeyRight)
	m = typeRunes(m, "W")
	if m.searchQuery != "tWw" {
		t.Fatalf("query = %q, want tWw", m.searchQuery)
	}
	// Delete at cursor removes the trailing w -> "tW" (same hits as "tw").
	m = keyType(m, tea.KeyDelete)
	if m.searchQuery != "tW" {
		t.Fatalf("after delete query = %q", m.searchQuery)
	}
	if len(m.searchHits) != hitsBefore {
		t.Fatalf("hits after edit = %d, want %d", len(m.searchHits), hitsBefore)
	}
	// Ctrl+D behaves like Delete; Ctrl+U clears the query.
	m = keyType(m, tea.KeyHome)
	m = keyType(m, tea.KeyCtrlD)
	if m.searchQuery != "W" {
		t.Fatalf("ctrl+d query = %q, want W", m.searchQuery)
	}
	// Ctrl+A goes Home; Ctrl+E goes to the end; Ctrl+U clears from the line
	// start to the cursor.
	m = keyType(m, tea.KeyCtrlA)
	m = keyType(m, tea.KeyCtrlE)
	if m.searchQuery != "W" {
		t.Fatalf("ctrl+a/ctrl+e lost text: %q", m.searchQuery)
	}
	m = keyType(m, tea.KeyCtrlU)
	if m.searchQuery != "" || !m.searchMode {
		t.Fatalf("ctrl+u query=%q mode=%v", m.searchQuery, m.searchMode)
	}
}

func TestHelpSearchLineEditing(t *testing.T) {
	m := testModel(0)
	m.width, m.height = 100, 20
	m = pressKey(m, "?")
	m = pressKey(m, "/")
	m = typeRunes(m, "undo")
	if !strings.Contains(stripANSI(strings.Join(m.helpLines(), "\n")), "undo") {
		t.Fatalf("help search undo should match")
	}
	// Home + insert "z" -> "zundo" no matches.
	m = keyType(m, tea.KeyHome)
	m = typeRunes(m, "z")
	if m.helpQuery != "zundo" {
		t.Fatalf("query = %q", m.helpQuery)
	}
	if !strings.Contains(stripANSI(strings.Join(m.helpLines(), "\n")), "no keys match") {
		t.Fatalf("zundo should match nothing")
	}
	// Backspace removes z at cursor 0 (no-op since cursor is after z).
	m = keyType(m, tea.KeyBackspace)
	if m.helpQuery != "undo" {
		t.Fatalf("backspace query = %q, want undo", m.helpQuery)
	}
}

func TestRepoFilterLineEditing(t *testing.T) {
	m := repoFilterTestModel(t)
	m = pressKey(m, "/")
	m = typeRunes(m, "j1")
	rowsJ1 := len(m.rps.rows)
	if rowsJ1 == 0 {
		t.Fatalf("filter j1 rows = %d", rowsJ1)
	}
	for _, r := range m.rps.rows {
		if r.Node != nil && r.Node.Entry != nil && !strings.Contains(r.Node.Rel, "proj1") {
			t.Fatalf("j1 matched %q", r.Node.Rel)
		}
	}
	// Home then insert "x": "xj1" matches nothing.
	m = keyType(m, tea.KeyHome)
	m = typeRunes(m, "x")
	if m.rps.filter != "xj1" {
		t.Fatalf("repo filter = %q", m.rps.filter)
	}
	if len(m.rps.rows) != 0 {
		t.Fatalf("xj1 rows = %d, want 0", len(m.rps.rows))
	}
	// Backspace at cursor (after the inserted x) restores j1.
	m = keyType(m, tea.KeyBackspace)
	if m.rps.filter != "j1" || len(m.rps.rows) != rowsJ1 {
		t.Fatalf("restored filter=%q rows=%d", m.rps.filter, len(m.rps.rows))
	}
}

func TestClaudeFilterLineEditing(t *testing.T) {
	m := claudeFilterModel(t)
	m = typeRunes(m, "/")
	m = typeRunes(m, "alpha")
	if len(m.claudeVisibleSessions()) != 1 {
		t.Fatalf("alpha visible = %d", len(m.claudeVisibleSessions()))
	}
	// Ctrl+W deletes the whole word.
	m = keyType(m, tea.KeyCtrlW)
	if m.claudePage.filter != "" {
		t.Fatalf("claude filter after ctrl+w = %q", m.claudePage.filter)
	}
	m = typeRunes(m, "alpha")
	m = keyType(m, tea.KeyHome)
	m = typeRunes(m, "b")
	if m.claudePage.filter != "balpha" {
		t.Fatalf("claude filter = %q", m.claudePage.filter)
	}
	if len(m.claudeVisibleSessions()) != 0 {
		t.Fatalf("balpha visible = %d, want 0", len(m.claudeVisibleSessions()))
	}
}

func TestPickerSearchLineEditing(t *testing.T) {
	m := openPickerModel(t)
	m = pressKey(m, "/")
	m = typeRunes(m, "zz")
	m = keyType(m, tea.KeyBackspace)
	if m.picker.filter != "z" {
		t.Fatalf("picker filter after backspace = %q", m.picker.filter)
	}
	m = keyType(m, tea.KeyCtrlW)
	if m.picker.filter != "" {
		t.Fatalf("picker filter after ctrl+w = %q", m.picker.filter)
	}
	// Ctrl+U clears from the cursor to the line start.
	m = typeRunes(m, "abc")
	m = keyType(m, tea.KeyLeft)
	m = keyType(m, tea.KeyCtrlU)
	if m.picker.filter != "c" {
		t.Fatalf("picker filter after ctrl+u = %q, want c", m.picker.filter)
	}
}
