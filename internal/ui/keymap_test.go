package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// TestNNOnlyNavigatesMatches verifies n/N do not switch files when no search
// match is active, while J/K still switch to adjacent files.
func TestNNOnlyNavigatesMatches(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 30
	first := firstFileRow(m)
	m.cursor = first
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = runCmd(nm.(model), cmd)
	if m.cur != pageDiff || len(m.diffLines) == 0 {
		t.Fatalf("enter should open a diff; cur=%v lines=%d", m.cur, len(m.diffLines))
	}
	path := m.diffPath
	// No active search: n/N are no-ops and must not change the file.
	for _, k := range []string{"n", "N"} {
		nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)})
		m = runCmd(nm.(model), cmd)
		if m.diffPath != path || m.cur != pageDiff {
			t.Fatalf("%s without search changed file %q -> %q (cur=%v)", k, path, m.diffPath, m.cur)
		}
	}
	// J switches to the next file.
	nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'J'}})
	m = runCmd(nm.(model), cmd)
	if m.diffPath == path {
		t.Fatalf("J should switch to the next file, still %q", m.diffPath)
	}
	next := m.diffPath
	// K returns to the previous file.
	nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'K'}})
	m = runCmd(nm.(model), cmd)
	if m.diffPath != path {
		t.Fatalf("K should return to %q, got %q (next was %q)", path, m.diffPath, next)
	}
	// With an active search and matches, n jumps between matches.
	m.diffLines = []string{"a match", "b", "c match"}
	m.diffPlain = plainTexts(m.diffLines)
	m.applyDiffLoaded(m.diffLines, "")
	m.searchQuery = "match"
	m.refreshSearch(true)
	if len(m.searchHits) != 2 {
		t.Fatalf("search hits = %v", m.searchHits)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}})
	m = nm.(model)
	if m.searchIdx != 1 || m.diffPath != path {
		t.Fatalf("n with search: idx=%d path=%q", m.searchIdx, m.diffPath)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'N'}})
	m = nm.(model)
	if m.searchIdx != 0 || m.diffPath != path {
		t.Fatalf("N with search: idx=%d path=%q", m.searchIdx, m.diffPath)
	}
}

// TestDeleteCommentConfirmAndCancel verifies d arms a confirmation, another
// key cancels without deleting, and a second d deletes.
func TestDeleteCommentConfirmAndCancel(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.diffCur = 3
	m.rebuildDiffDisplay()
	m.setComment(0, 2, "TWO", "fix this")
	m.rebuildDiffDisplay()

	// First d arms; the comment stays and the status bar shows the prompt.
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = nm.(model)
	if m.pendingConfirm != confirmDeleteComment {
		t.Fatalf("first d should arm deletion, got %v", m.pendingConfirm)
	}
	if _, ok := m.commentFor(0, 2); !ok {
		t.Fatal("first d must not delete")
	}
	foot := lastLine(stripANSI(m.View()))
	if !strings.Contains(foot, "delete comment?") || !strings.Contains(foot, "confirm") {
		t.Fatalf("status bar should show the confirmation prompt: %q", foot)
	}
	// Another key cancels and is consumed (cursor must not move).
	cur := m.diffCur
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	m = nm.(model)
	if m.pendingConfirm != confirmNone {
		t.Fatalf("j should cancel confirmation, got %v", m.pendingConfirm)
	}
	if _, ok := m.commentFor(0, 2); !ok {
		t.Fatal("cancelled delete must keep the comment")
	}
	if m.diffCur != cur {
		t.Fatalf("cancelling key must be consumed; diffCur %d -> %d", cur, m.diffCur)
	}
	if !strings.Contains(m.notice, "cancelled") {
		t.Fatalf("cancel notice = %q", m.notice)
	}
	// Arm again and confirm with d.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = nm.(model)
	if _, ok := m.commentFor(0, 2); ok {
		t.Fatal("second d should delete the comment")
	}
	if !strings.Contains(m.notice, "deleted") {
		t.Fatalf("delete notice = %q", m.notice)
	}
}

// TestConfirmStateClearedOnTransitions guards that opening help, switching
// pages or clicking clears an armed confirmation.
func TestConfirmStateClearedOnTransitions(t *testing.T) {
	arm := func() model {
		m := diffModelWithLines(t, unifiedLines())
		m.diffCur = 3
		m.rebuildDiffDisplay()
		m.setComment(0, 2, "TWO", "fix this")
		m.rebuildDiffDisplay()
		nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
		m = nm.(model)
		if m.pendingConfirm != confirmDeleteComment {
			t.Fatalf("d should arm deletion, got %v", m.pendingConfirm)
		}
		return m
	}
	// Help cancels (and opens help via the next key? no: cancel consumes ?).
	m := arm()
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})
	m = nm.(model)
	if m.pendingConfirm != confirmNone {
		t.Fatalf("? should cancel the confirmation: %v", m.pendingConfirm)
	}
	// Esc cancels too.
	m = arm()
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.pendingConfirm != confirmNone {
		t.Fatalf("esc should cancel the confirmation: %v", m.pendingConfirm)
	}
	if _, ok := m.commentFor(0, 2); !ok {
		t.Fatal("cancelled delete must keep the comment")
	}
	// A mouse press clears an armed confirmation.
	m = arm()
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelDown, X: 1, Y: 5})
	m = nm.(model)
	if m.pendingConfirm != confirmNone {
		t.Fatalf("mouse press should clear the confirmation: %v", m.pendingConfirm)
	}
}

func lastLine(s string) string {
	lines := strings.Split(s, "\n")
	return lines[len(lines)-1]
}

// TestConfirmPromptBeatsPageStatus guards that an armed confirmation prompt
// is shown even while the page has a persistent error status.
func TestConfirmPromptBeatsPageStatus(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 24
	m.ignoreErr = "permission denied"
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	if m.pendingConfirm != confirmIgnoreConfig {
		t.Fatalf("i should arm confirmation, got %v", m.pendingConfirm)
	}
	foot := lastLine(stripANSI(m.View()))
	if !strings.Contains(foot, "write default ignore config?") {
		t.Fatalf("confirmation prompt should override page status: %q", foot)
	}
}

// TestBatchedRepeatCannotSelfConfirm guards that a single multi-rune KeyMsg
// ("dd" / "ii") arms the confirmation without also confirming it.
func TestBatchedRepeatCannotSelfConfirm(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.diffCur = 3
	m.rebuildDiffDisplay()
	m.setComment(0, 2, "TWO", "fix this")
	m.rebuildDiffDisplay()
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("dd")})
	m = nm.(model)
	if _, ok := m.commentFor(0, 2); !ok {
		t.Fatal("batched dd must not delete the comment")
	}
	if m.pendingConfirm != confirmDeleteComment {
		t.Fatalf("batched dd should leave confirmation armed, got %v", m.pendingConfirm)
	}
	// A separate d confirms.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = nm.(model)
	if _, ok := m.commentFor(0, 2); ok {
		t.Fatal("separate d should delete the armed comment")
	}
}
