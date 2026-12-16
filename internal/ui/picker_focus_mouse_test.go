package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func openPickerModel(t *testing.T) model {
	t.Helper()
	_, m := newModelRepo(t)
	m.width, m.height = 100, 30
	nm, cmd := m.openPicker(targetSource)
	m = nm.(model)
	return runCmd(m, cmd)
}

func TestPickerOpensOnCommitColumn(t *testing.T) {
	m := openPickerModel(t)
	if m.picker.col != 1 {
		t.Fatalf("newPicker col = %d, want 1 (commit column focused by default)", m.picker.col)
	}
	if len(m.picker.commits) == 0 {
		t.Fatal("commit column should be populated")
	}
	// Keyboard movement acts on the commit column immediately.
	before := m.picker.ccursor
	m.picker.commits = append(m.picker.commits, m.picker.commits[0])
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	m = nm.(model)
	if m.picker.ccursor != before+1 {
		t.Fatalf("j on open picker moved commit cursor %d -> %d", before, m.picker.ccursor)
	}
	if m.picker.bcursor != 0 {
		t.Fatalf("branch cursor moved to %d", m.picker.bcursor)
	}
}

func TestPickerTargetDefaultsToWorkingTreeRow(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 30
	nm, cmd := m.openPicker(targetHead)
	m = runCmd(nm.(model), cmd)
	if m.picker.col != 1 {
		t.Fatalf("col = %d, want 1", m.picker.col)
	}
	if len(m.picker.commits) == 0 || m.picker.commits[0].kind != refWorktree {
		t.Fatalf("target commit list should start with the working tree row: %+v", m.picker.commits)
	}
	if m.picker.ccursor != 0 {
		t.Fatalf("target defaults to working tree, cursor = %d, want 0", m.picker.ccursor)
	}
}

func TestPickerWheelFollowsPointerColumnWithoutChangingFocus(t *testing.T) {
	m := openPickerModel(t)
	// Need at least two branches and two commits.
	m.picker.branches = append(m.picker.branches,
		refItem{kind: refBranch, ref: refItemBranch("zzz-one")}, refItem{kind: refBranch, ref: refItemBranch("zzz-two")})
	m.picker.commits = append(m.picker.commits, m.picker.commits[0], m.picker.commits[0])
	leftW, _ := m.pickerColumns()
	bodyY := 2 + 1 // title, rule, body starts with the column header at row 2; first data row at Y=3

	// Pointer over the commit column: wheel scrolls commits, branch cursor and
	// keyboard focus stay put even if focus is elsewhere.
	m.picker.col = 0
	m.picker.bcursor = 0
	m.picker.ccursor = 0
	nm, _ := m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelDown, X: leftW + 4, Y: bodyY})
	m = nm.(model)
	if m.picker.ccursor != 1 {
		t.Fatalf("wheel over commit column: ccursor = %d, want 1", m.picker.ccursor)
	}
	if m.picker.bcursor != 0 || m.picker.col != 0 {
		t.Fatalf("commit-column wheel changed branch cursor/focus: bcursor=%d col=%d", m.picker.bcursor, m.picker.col)
	}

	// Pointer over the branch column: wheel scrolls branches and loads their
	// commits, without touching the focused commit cursor.
	m.picker.col = 1
	m.picker.commits = append(m.picker.commits, m.picker.commits[0], m.picker.commits[0])
	m.picker.ccursor = 0
	nm, cmd := m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelDown, X: 2, Y: bodyY})
	m = runCmd(nm.(model), cmd)
	if m.picker.bcursor != 1 {
		t.Fatalf("wheel over branch column: bcursor = %d, want 1", m.picker.bcursor)
	}
	if m.picker.col != 1 {
		t.Fatalf("branch-column wheel changed keyboard focus col to %d", m.picker.col)
	}
	if m.picker.ccursor != 0 {
		t.Fatalf("branch-column wheel changed commit cursor to %d", m.picker.ccursor)
	}

	// Wheel up in the branch column moves back.
	nm, cmd = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelUp, X: 2, Y: bodyY})
	m = runCmd(nm.(model), cmd)
	if m.picker.bcursor != 0 {
		t.Fatalf("wheel up over branch column: bcursor = %d, want 0", m.picker.bcursor)
	}

	// Clamps at the edges without panicking.
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelUp, X: leftW + 4, Y: bodyY})
	m = nm.(model)
	if m.picker.ccursor != 0 {
		t.Fatalf("wheel up at top: ccursor = %d, want 0", m.picker.ccursor)
	}
}
