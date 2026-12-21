package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestLateReloadAfterBackDoesNotPanic(t *testing.T) {
	m, _ := repoPickerModel(t)
	for i, r := range m.rps.rows {
		if r.Node.Entry != nil {
			m.rps.cursor = i
			break
		}
	}
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = runCmd(nm.(model), cmd)
	if m.cur != pageTree {
		t.Fatalf("cur=%v", m.cur)
	}
	// Start an async reload and return to the picker before it lands.
	nm, reloadCmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.cur != pageRepo {
		t.Fatalf("cur=%v, want pageRepo", m.cur)
	}
	if reloadCmd != nil {
		msg := reloadCmd()
		nm, _ = m.Update(msg)
		m = nm.(model)
	}
	if m.cur != pageRepo || m.repo != nil {
		t.Fatalf("late reload should be ignored; cur=%v repo=%v", m.cur, m.repo)
	}
}

func TestBatchedKeyRepeatSyncsPickerViewport(t *testing.T) {
	m, _ := repoPickerModel(t)
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = runCmd(nm.(model), cmd)
	nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'b'}})
	m = runCmd(nm.(model), cmd)
	m.width, m.height = 100, 10
	// Add many branches so the left column scrolls.
	for i := 0; i < 20; i++ {
		m.picker.branches = append(m.picker.branches, refItem{
			kind: refBranch,
			ref:  refItemBranch("zzz" + strings.Repeat("x", i)),
		})
	}
	// Move to the end so the viewport is scrolled, then batch upward.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(strings.Repeat("j", 25))})
	m = nm.(model)
	topBefore := m.pickerViewport().top(m.picker.boffset, m.picker.bcursor, len(m.picker.visibleBranches()))
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(strings.Repeat("k", 2))})
	m = nm.(model)
	topAfter := m.pickerViewport().top(m.picker.boffset, m.picker.bcursor, len(m.picker.visibleBranches()))
	if topAfter != topBefore {
		t.Fatalf("small move within visible window scrolled viewport: %d -> %d (offset=%d)", topBefore, topAfter, m.picker.boffset)
	}
}

func TestHelpOverRepoPickerHasNoRefChips(t *testing.T) {
	m, _ := repoPickerModel(t)
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = runCmd(nm.(model), cmd)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.cur != pageRepo {
		t.Fatalf("cur=%v", m.cur)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})
	m = nm.(model)
	plain := stripANSI(m.View())
	if strings.Contains(plain, "‹") {
		t.Fatalf("help over repo picker should not render stale ref chips:\n%s", plain)
	}
}

func TestDiffEscFromPickerReturnsToList(t *testing.T) {
	m, root := repoPickerModel(t)
	if err := writeTempFile(root, "go/proj1/a.txt", "changed\n"); err != nil {
		t.Fatal(err)
	}
	for i, r := range m.rps.rows {
		if r.Node.Entry != nil {
			m.rps.cursor = i
			break
		}
	}
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = runCmd(nm.(model), cmd)
	// Enter the first file's diff.
	for i, r := range m.rows {
		if !r.Node.IsDir {
			m.cursor = i
			break
		}
	}
	nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = runCmd(nm.(model), cmd)
	if m.cur != pageDiff {
		t.Fatalf("cur=%v, want pageDiff", m.cur)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.cur != pageTree {
		t.Fatalf("Esc on diff should return to tree first, cur=%v", m.cur)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	m = nm.(model)
	if m.cur != pageRepo {
		t.Fatalf("q on tree after diff should return to repo picker, cur=%v", m.cur)
	}
}

func TestPickerWantCommitNotReplayedAfterBranchMove(t *testing.T) {
	m, _ := repoPickerModel(t)
	for i, r := range m.rps.rows {
		if r.Node.Entry != nil {
			m.rps.cursor = i
			break
		}
	}
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = runCmd(nm.(model), cmd)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'b'}})
	m = runCmd(nm.(model), cmd)
	if m.cur != pagePicker {
		t.Fatalf("cur=%v, want pagePicker", m.cur)
	}
	// Ensure there is a row below the cursor to move to.
	m.picker.branches = append(m.picker.branches, refItem{kind: refBranch, ref: gitRef{Branch: "zzz-extra"}})
	m.picker.bcursor = 0
	m.picker.col = 0
	m.picker.wantCommit = "deadbeef"
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	m = nm.(model)
	if m.picker.bcursor == 0 {
		t.Fatalf("cursor did not move")
	}
	if m.picker.wantCommit != "" {
		t.Fatalf("wantCommit should clear on branch move")
	}
}

func refItemBranch(name string) gitRef {
	return gitRef{Branch: name}
}
