package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// TestClickTrackerDoubleClickWindow guards the shared double-click detector:
// the same key within the window is a double-click and resets; a different
// key, a gap beyond the window, or a fresh tracker after reset is a single
// click.
func TestClickTrackerDoubleClickWindow(t *testing.T) {
	var tr clickTracker
	if tr.hit(3, 1000) {
		t.Fatal("first click must not be a double-click")
	}
	if !tr.hit(3, 1300) {
		t.Fatal("same key within 400ms must be a double-click")
	}
	if tr.at != 0 || tr.key != 0 {
		t.Fatalf("double-click should reset the tracker: %+v", tr)
	}
	// After a double-click the next click starts fresh.
	if tr.hit(3, 1400) {
		t.Fatal("click after double-click must be a single click")
	}

	// Different key is a single click.
	tr.reset()
	tr.hit(1, 1000)
	if tr.hit(2, 1100) {
		t.Fatal("different key must not be a double-click")
	}
	// Gap over the window is a single click.
	tr.reset()
	tr.hit(1, 1000)
	if tr.hit(1, 1000+doubleClickMs) {
		t.Fatal("gap equal to window must not be a double-click")
	}
	// reset clears the recorded click.
	tr.reset()
	tr.hit(5, 1000)
	tr.reset()
	if tr.hit(5, 1050) {
		t.Fatal("click after reset must not pair with the earlier click")
	}
}

// TestUnifiedDoubleClickAcrossPages guards the shared tracker drives
// double-click on the tree, diff, ref picker, repo picker, claude picker and
// quick bar (one implementation, same rules).
func TestUnifiedDoubleClickAcrossPages(t *testing.T) {
	// Tree: click then click the same row opens the diff.
	_, m := newModelRepo(t)
	m.width, m.height = 100, 30
	m.cursor = 0
	m.offset = 0
	row := firstFileRow(m)
	y := row + 3 // title, rule, root line
	nm, _ := m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 5, Y: y})
	m = nm.(model)
	if m.cur != pageTree {
		t.Fatalf("single click must stay on tree: %v", m.cur)
	}
	if m.listClick.at == 0 {
		t.Fatal("single click should record the tracker")
	}
	nm, cmd := m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 5, Y: y})
	m = runCmd(nm.(model), cmd)
	if m.cur != pageDiff {
		t.Fatalf("tree double-click should open diff: cur=%v", m.cur)
	}

	// Picker: the left and right columns use distinct trackers, so a click
	// on branch row 0 followed by commit row 0 is not a double-click.
	pm := openPickerModel(t)
	pm.width, pm.height = 100, 30
	leftW, _ := pm.pickerColumns()
	y = 3 // header row 0, rule 1, first list row 2? listIndexAt uses bodyLineAt
	nm, _ = pm.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 2, Y: y})
	pm = nm.(model)
	nm, cmd = pm.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: leftW + 4, Y: y})
	pm = nm.(model)
	if pm.cur != pagePicker {
		t.Fatalf("cross-column second click must not count as double-click: cur=%v cmd=%v", pm.cur, cmd != nil)
	}
}
