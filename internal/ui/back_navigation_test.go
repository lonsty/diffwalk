package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// TestUnifiedBackNavigation covers the shared Esc/q back ladder: help, diff
// (with and without a kept search query), tree filter, and the direct-start
// quit paths. The fromPicker path is covered by the existing repository
// picker tests and review_fix_test.go.
func TestUnifiedBackNavigation(t *testing.T) {
	// Help closes on both Esc and q.
	for _, k := range []string{"esc", "q"} {
		m := diffModelWithLines(t, unifiedLines())
		m.width, m.height = 100, 30
		m.showHelp = true
		nm := pressKey(m, k)
		if nm.showHelp || nm.cur != pageDiff {
			t.Fatalf("%s on help: help=%v cur=%v, want help closed on diff", k, nm.showHelp, nm.cur)
		}
	}

	// Diff with a kept search query: the first Esc/q clears the query, the
	// second returns to the tree.
	for _, k := range []string{"esc", "q"} {
		m := diffModelWithLines(t, unifiedLines())
		m.width, m.height = 100, 30
		m.searchQuery = "func"
		m.refreshSearch(true)
		m = pressKey(m, k)
		if m.cur != pageDiff || m.searchQuery != "" || len(m.searchHits) != 0 {
			t.Fatalf("%s first press on diff: cur=%v q=%q, want diff with query cleared", k, m.cur, m.searchQuery)
		}
		m = pressKey(m, k)
		if m.cur != pageTree {
			t.Fatalf("%s second press on diff: cur=%v, want pageTree", k, m.cur)
		}
	}

	// Tree with a kept filter: Esc or q clears the filter and stays on tree.
	for _, k := range []string{"esc", "q"} {
		m := testModel(4)
		m.width, m.height = 100, 30
		m.filter = "alpha"
		m.rebuild()
		m = pressKey(m, k)
		if m.cur != pageTree || m.filter != "" || len(m.rows) == 0 {
			t.Fatalf("%s with filter: cur=%v filter=%q rows=%d, want cleared", k, m.cur, m.filter, len(m.rows))
		}
	}

	// Tree with no filter and no picker origin: Esc and q quit.
	for _, k := range []string{"esc", "q"} {
		m := testModel(4)
		m.width, m.height = 100, 30
		nm, cmd := m.Update(keyMsgFor(k))
		mm := nm.(model)
		if !mm.quit && cmd == nil {
			t.Fatalf("%s on direct-start tree should quit", k)
		}
		if mm.cur != pageTree {
			t.Fatalf("%s on tree changed page to %v", k, mm.cur)
		}
	}

	// Ref picker: Esc clears search first, q is typed while searching; then
	// both return to the tree.
	{
		_, m := newModelRepo(t)
		m.width, m.height = 100, 30
		m.picker = newPicker(m, editBase)
		m.cur = pagePicker
		m.picker.searching = true
		m.picker.filter = "ma"
		m = pressKey(m, "esc")
		if m.cur != pagePicker || m.picker.searching || m.picker.filter != "" {
			t.Fatalf("esc in picker search: cur=%v searching=%v filter=%q", m.cur, m.picker.searching, m.picker.filter)
		}
		m = pressKey(m, "q")
		if m.cur != pageTree {
			t.Fatalf("q in picker after search: cur=%v, want pageTree", m.cur)
		}
	}
	{
		_, m := newModelRepo(t)
		m.width, m.height = 100, 30
		m.picker = newPicker(m, editBase)
		m.cur = pagePicker
		m = pressKey(m, "q")
		if m.cur != pageTree {
			t.Fatalf("q in picker: cur=%v, want pageTree", m.cur)
		}
	}

	// Claude picker: Esc and q return to the previous page.
	for _, k := range []string{"esc", "q"} {
		m := diffModelWithLines(t, unifiedLines())
		m.width, m.height = 100, 30
		m.prevPage = pageDiff
		m.cur = pageClaude
		m = pressKey(m, k)
		if m.cur != pageDiff {
			t.Fatalf("%s on claude picker: cur=%v, want pageDiff", k, m.cur)
		}
	}
}

// TestBackKeysDoNotUseHOrLeft guards that h and left never act as a back key
// on diff or claude pages. On the diff page h opens the head picker.
func TestBackKeysDoNotUseHOrLeft(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width, m.height = 100, 30
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'h'}})
	m = nm.(model)
	if m.cur != pagePicker || m.picker.editing != editHead {
		t.Fatalf("h on diff should open head picker: cur=%v editing=%v", m.cur, m.picker.editing)
	}
	m = diffModelWithLines(t, unifiedLines())
	m.width, m.height = 100, 30
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyLeft})
	m = nm.(model)
	if m.cur != pageDiff {
		t.Fatalf("left on diff must not leave the page, cur=%v", m.cur)
	}
	cm := diffModelWithLines(t, unifiedLines())
	cm.width, cm.height = 100, 30
	cm.prevPage = pageDiff
	cm.cur = pageClaude
	cm = pressKey(cm, "h")
	nm, _ = cm.Update(tea.KeyMsg{Type: tea.KeyLeft})
	cm = nm.(model)
	if cm.cur != pageClaude {
		t.Fatalf("h/left on claude picker must not leave the page, cur=%v", cm.cur)
	}
}

// TestOutdatedModeQMatchesEsc guards that q cancels pre-attach / exits the
// outdated processing mode exactly like Esc.
func TestOutdatedModeQMatchesEsc(t *testing.T) {
	m := outdatedModeModel(t, 2)
	m.width, m.height = 100, 30
	nm := pressKey(m, "m")
	if nm.reattachID == "" {
		t.Fatal("m should enter outdated mode")
	}
	nm = pressKey(nm, "q")
	if nm.reattachID != "" {
		t.Fatalf("q should exit outdated mode, id=%q", nm.reattachID)
	}
	if nm.cur != pageDiff {
		t.Fatalf("q in outdated mode must stay on diff, cur=%v", nm.cur)
	}
}

// TestQInSearchIsTypedNotBack guards that in diff search and picker search q
// is a query character, not the back key.
func TestQInSearchIsTypedNotBack(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width, m.height = 100, 30
	m = pressKey(m, "/")
	m = pressKey(m, "q")
	if !m.searchMode || m.searchQuery != "q" || m.cur != pageDiff {
		t.Fatalf("q in diff search: mode=%v q=%q cur=%v", m.searchMode, m.searchQuery, m.cur)
	}

	_, p := newModelRepo(t)
	p.width, p.height = 100, 30
	p.picker = newPicker(p, editBase)
	p.cur = pagePicker
	p = pressKey(p, "/")
	p = pressKey(p, "q")
	if !p.picker.searching || p.picker.filter != "q" || p.cur != pagePicker {
		t.Fatalf("q in picker search: searching=%v filter=%q cur=%v", p.picker.searching, p.picker.filter, p.cur)
	}
}
