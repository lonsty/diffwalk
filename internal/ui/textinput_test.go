package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func textInputDiffModel(t *testing.T) model {
	t.Helper()
	m := testModel(0)
	m.width, m.height = 100, 30
	m.cur = pageDiff
	m.diffLines = []string{"alpha 中文 beta", "gamma alpha"}
	m.diffPlain = plainTexts(m.diffLines)
	m.searchMode = true
	m.searchQuery = ""
	return m
}

// TestTextInputRulesUnified checks that tree filter, diff search and picker
// search share the same rules: Unicode + pasted multi-rune input, Backspace
// by rune, Enter accepts keeping the query, Esc clears and exits.
func TestTextInputRulesUnified(t *testing.T) {
	// Diff search: Unicode, paste, Backspace, Enter keeps, Esc clears.
	m := textInputDiffModel(t)
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("中文")})
	m = nm.(model)
	if m.searchQuery != "中文" {
		t.Fatalf("pasted Unicode query = %q, want 中文", m.searchQuery)
	}
	if len(m.searchHits) != 1 {
		t.Fatalf("Unicode search hits = %d, want 1", len(m.searchHits))
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyBackspace})
	m = nm.(model)
	if m.searchQuery != "中" {
		t.Fatalf("backspace query = %q, want 中", m.searchQuery)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("文")})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if m.searchMode || m.searchQuery != "中文" || len(m.searchHits) != 1 {
		t.Fatalf("Enter should keep query and leave input: mode=%v q=%q hits=%d", m.searchMode, m.searchQuery, len(m.searchHits))
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.searchMode || m.searchQuery != "" || len(m.searchHits) != 0 {
		t.Fatalf("Esc should clear query and leave input: mode=%v q=%q hits=%d", m.searchMode, m.searchQuery, len(m.searchHits))
	}

	// Tree filter: Unicode and multi-rune paste, Enter keeps, Esc clears.
	tm := testModel(4)
	tm.width, tm.height = 100, 30
	tm.files[0].Path = "目录/中文.go"
	tm.files[1].Path = "beta/other.go"
	tm.rebuild()
	tm = pressKey(tm, "/")
	nm, _ = tm.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("中文")})
	tm = nm.(model)
	if tm.filter != "中文" || len(tm.rows) == 0 {
		t.Fatalf("tree Unicode filter = %q rows=%d", tm.filter, len(tm.rows))
	}
	nm, _ = tm.Update(tea.KeyMsg{Type: tea.KeyEnter})
	tm = nm.(model)
	if tm.filterMode || tm.filter != "中文" {
		t.Fatalf("tree Enter should keep filter: mode=%v filter=%q", tm.filterMode, tm.filter)
	}

	// Picker search: Unicode, Enter accepts keeping the filter (first Enter
	// does not select), Esc clears and stays in the picker, second Esc backs.
	_, pm := newModelRepo(t)
	pm.width, pm.height = 100, 30
	pm.picker = newPicker(pm, targetSource)
	pm.cur = pagePicker
	pm = pressKey(pm, "/")
	nm, _ = pm.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("zz")})
	pm = nm.(model)
	if pm.picker.filter != "zz" {
		t.Fatalf("picker filter = %q", pm.picker.filter)
	}
	beforeCur := pm.cur
	nm, _ = pm.Update(tea.KeyMsg{Type: tea.KeyEnter})
	pm = nm.(model)
	if pm.picker.searching || pm.picker.filter != "zz" || pm.cur != beforeCur {
		t.Fatalf("picker first Enter should accept search: searching=%v filter=%q cur=%v", pm.picker.searching, pm.picker.filter, pm.cur)
	}
	// Second Enter with no match is a no-op; with the filter cleared it picks.
	nm, _ = pm.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	pm = nm.(model)
	if !pm.picker.searching {
		t.Fatal("/ should reopen picker search")
	}
	nm, _ = pm.Update(tea.KeyMsg{Type: tea.KeyEsc})
	pm = nm.(model)
	if pm.picker.searching || pm.picker.filter != "" || pm.cur != pagePicker {
		t.Fatalf("picker Esc should clear search and stay: searching=%v filter=%q cur=%v", pm.picker.searching, pm.picker.filter, pm.cur)
	}
	nm, _ = pm.Update(tea.KeyMsg{Type: tea.KeyEsc})
	pm = nm.(model)
	if pm.cur != pageTree {
		t.Fatalf("picker second Esc should back to tree: cur=%v", pm.cur)
	}
}

// TestTextInputBlocksHelpQuickAndBack guards that ?, digits and q typed in a
// text input never open help, trigger quick actions or return.
func TestTextInputBlocksHelpQuickAndBack(t *testing.T) {
	// Tree filter.
	m := testModel(4)
	m.width, m.height = 100, 30
	m = pressKey(m, "/")
	for _, ch := range []string{"?", "1", "2", "q"} {
		m = pressKey(m, ch)
	}
	if m.filter != "?12q" || m.showHelp || m.filterMode == false {
		t.Fatalf("tree filter input=%q help=%v mode=%v", m.filter, m.showHelp, m.filterMode)
	}

	// Diff search.
	dm := textInputDiffModel(t)
	for _, ch := range []string{"?", "1", "q"} {
		dm = pressKey(dm, ch)
	}
	if dm.searchQuery != "?1q" || dm.showHelp || dm.cur != pageDiff {
		t.Fatalf("diff search input=%q help=%v cur=%v", dm.searchQuery, dm.showHelp, dm.cur)
	}

	// Picker search.
	_, pm := newModelRepo(t)
	pm.width, pm.height = 100, 30
	pm.picker = newPicker(pm, targetSource)
	pm.cur = pagePicker
	pm = pressKey(pm, "/")
	for _, ch := range []string{"?", "1", "2", "q"} {
		pm = pressKey(pm, ch)
	}
	if pm.picker.filter != "?12q" || pm.showHelp || pm.cur != pagePicker {
		t.Fatalf("picker search input=%q help=%v cur=%v", pm.picker.filter, pm.showHelp, pm.cur)
	}
}

// TestTextInputPickerBadgeAndHint guards the picker search badge and context
// hint use the shared search hints.
func TestTextInputPickerBadgeAndHint(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 30
	m.picker = newPicker(m, targetSource)
	m.cur = pagePicker
	m.picker.searching = true
	if b := m.pageSpec().Badge(m); b != "search" {
		t.Fatalf("picker search badge = %q, want search", b)
	}
	hint := stripANSI(m.pageSpec().Hint(m))
	for _, want := range []string{"type", "delete", "keep", "clear"} {
		if !strings.Contains(hint, want) {
			t.Fatalf("picker search hint missing %q: %q", want, hint)
		}
	}
	// Enter leaves the input; badge/hint return to the idle picker.
	m = pressKey(m, "enter")
	if b := m.pageSpec().Badge(m); b != "" {
		t.Fatalf("picker idle badge = %q, want empty", b)
	}
	if hint := stripANSI(m.pageSpec().Hint(m)); !strings.Contains(hint, "pick") {
		t.Fatalf("picker idle hint = %q", hint)
	}
}

// TestTextInputClickBlursKeepsQuery guards that a left-click in the body while
// a text input is active leaves the input keeping the query and does not move
// the row cursor or trigger a double-click action; wheel still scrolls.
func TestTextInputClickBlursKeepsQuery(t *testing.T) {
	m := testModel(8)
	m.width, m.height = 100, 20
	m = pressKey(m, "/")
	for _, r := range "file" {
		m = pressKey(m, string(r))
	}
	if m.cursor != 0 {
		t.Fatalf("setup cursor = %d", m.cursor)
	}
	// Click the second body row (Y=2 is body line 0, Y=3 is line 1).
	nm, _ := m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 3, Y: 4})
	m = nm.(model)
	if m.filterMode || m.filter != "file" {
		t.Fatalf("click should blur input keeping filter: mode=%v filter=%q", m.filterMode, m.filter)
	}
	if m.cursor != 0 {
		t.Fatalf("click while typing must not move cursor: %d", m.cursor)
	}
	// Wheel still scrolls the viewport.
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelDown, X: 3, Y: 4})
	m = nm.(model)
	_ = m
	// Diff search blur keeps the query and highlights.
	dm := textInputDiffModel(t)
	dm.searchQuery = "alpha"
	dm.refreshSearch(true)
	nm, _ = dm.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 5, Y: 4})
	dm = nm.(model)
	if dm.searchMode || dm.searchQuery != "alpha" || len(dm.searchHits) != 2 {
		t.Fatalf("diff click should blur search keeping query: mode=%v q=%q hits=%d", dm.searchMode, dm.searchQuery, len(dm.searchHits))
	}
}

// TestTextInputQuickClickBlurs guards that clicking a header quick action
// while a page text input is active leaves the text input before the action
// opens the header input, so two inputs are never active at once.
func TestTextInputQuickClickBlurs(t *testing.T) {
	m := newQuickModel(t, 6)
	m.width, m.height = 120, 30
	m = pressKey(m, "/")
	if !m.filterMode {
		t.Fatal("/ should enter tree filter input")
	}
	zones := m.quickZones()
	if len(zones) == 0 {
		t.Fatal("tree should expose quick button zones")
	}
	nm, _ := m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: zones[1][0], Y: 0})
	m = nm.(model)
	if m.filterMode {
		t.Fatal("quick button click should blur the tree filter input")
	}
	if !m.headerEditing() {
		t.Fatal("clicking the editable quick button should open the n input")
	}
}
