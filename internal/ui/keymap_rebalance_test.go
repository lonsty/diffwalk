package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// TestDiffPageSTOpensRefPicker guards that s/t on the diff page open the
// source/target ref picker and that confirming or cancelling lands back on the
// tree.
func TestDiffPageSTOpensRefPicker(t *testing.T) {
	for _, tc := range []struct {
		key  string
		side pickTarget
	}{
		{"s", targetSource},
		{"t", targetHead},
	} {
		m := diffModelWithLines(t, unifiedLines())
		m.width, m.height = 100, 30
		nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(tc.key)})
		m = nm.(model)
		m = runCmd(m, cmd)
		if m.cur != pagePicker || m.picker.editing != tc.side {
			t.Fatalf("diff %s: cur=%v editing=%v, want pagePicker/%v", tc.key, m.cur, m.picker.editing, tc.side)
		}
		// Cancelling from the picker returns to the tree.
		nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
		m = nm.(model)
		if m.cur != pageTree {
			t.Fatalf("diff %s cancel: cur=%v, want pageTree", tc.key, m.cur)
		}
		// Re-open and confirm picks a ref and finishes on the tree.
		nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(tc.key)})
		m = runCmd(nm.(model), cmd)
		nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		m = runCmd(nm.(model), cmd)
		if m.cur != pageTree {
			t.Fatalf("diff %s confirm: cur=%v, want pageTree", tc.key, m.cur)
		}
	}
}

// TestOutdatedModeOldSkipKeysIgnored guards that s/S/Tab no longer skip in
// outdated mode while } and { do.
func TestOutdatedModeOldSkipKeysIgnored(t *testing.T) {
	m := outdatedModeModel(t, 3)
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	for _, msg := range []tea.KeyMsg{
		{Type: tea.KeyRunes, Runes: []rune{'s'}},
		{Type: tea.KeyRunes, Runes: []rune{'S'}},
		{Type: tea.KeyTab},
		{Type: tea.KeyShiftTab},
	} {
		nm, _ := m.Update(msg)
		m = nm.(model)
		if m.reattachID != "c1" {
			t.Fatalf("%q must not skip in outdated mode: id=%q", msg.String(), m.reattachID)
		}
	}
	// s/t on the diff page in outdated mode must not open the ref picker.
	for _, k := range []string{"s", "t"} {
		nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)})
		m = nm.(model)
		if m.cur != pageDiff {
			t.Fatalf("%s in outdated mode must not leave diff: cur=%v", k, m.cur)
		}
	}
}

// TestTreeUnreviewedNavigationBothDirections guards n/N jump to the next and
// previous unreviewed file (wrapping) and u no longer jumps.
func TestTreeUnreviewedNavigationBothDirections(t *testing.T) {
	m := testModel(6)
	m.width, m.height = 100, 30
	for i := range m.files {
		m.files[i].Reviewed = false
	}
	m.files[1].Reviewed = true
	m.files[3].Reviewed = true
	m.files[5].Reviewed = true
	m.rebuild()
	// Find rows of the unreviewed files.
	var unreviewed []int
	for i, r := range m.rows {
		if !r.Node.IsDir && r.Node.File != nil && !r.Node.File.Reviewed {
			unreviewed = append(unreviewed, i)
		}
	}
	if len(unreviewed) != 3 {
		t.Fatalf("unreviewed rows = %v, want 3", unreviewed)
	}
	m.cursor = unreviewed[0]
	m = pressKey(m, "N")
	if m.cursor != unreviewed[len(unreviewed)-1] {
		t.Fatalf("N should wrap to previous unreviewed row %d, got %d", unreviewed[len(unreviewed)-1], m.cursor)
	}
	m = pressKey(m, "n")
	if m.cursor != unreviewed[0] {
		t.Fatalf("n should wrap to next unreviewed row %d, got %d", unreviewed[0], m.cursor)
	}
	// u is not a navigation key anymore.
	before := m.cursor
	m = pressKey(m, "u")
	if m.cursor != before {
		t.Fatalf("u should not jump anymore: %d -> %d", before, m.cursor)
	}
}

// TestTreeKeysIOldAndNew guards I (not i) arms ignore config generation.
func TestTreeKeysIOldAndNew(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 30
	m = pressKey(m, "i")
	if m.pendingConfirm != confirmNone {
		t.Fatalf("i on the tree must not arm ignore config: %v", m.pendingConfirm)
	}
	m = pressKey(m, "I")
	if m.pendingConfirm != confirmIgnoreConfig {
		t.Fatalf("I on the tree should arm ignore config: %v", m.pendingConfirm)
	}
	if !strings.Contains(m.pendingConfirm.prompt(), "I confirm") {
		t.Fatalf("prompt = %q, want I confirm", m.pendingConfirm.prompt())
	}
}

// TestRepoPickerExpandCollapseAll guards Shift+down / Shift+up expand and
// collapse the whole repository tree.
func TestRepoPickerExpandCollapseAll(t *testing.T) {
	m, _ := repoPickerModel(t)
	all := len(m.rps.rows)
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyShiftUp})
	m = nm.(model)
	if len(m.rps.rows) != 2 {
		t.Fatalf("collapse all rows = %d, want 2 groups: %v", len(m.rps.rows), rowNames(m.rps.rows))
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyShiftDown})
	m = nm.(model)
	if len(m.rps.rows) != all {
		t.Fatalf("expand all rows = %d, want %d", len(m.rps.rows), all)
	}
}
