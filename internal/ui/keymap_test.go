package ui

import (
	"fmt"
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
	if m.notice != "" {
		t.Fatalf("delete should not add a notice, got %q", m.notice)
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
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'I'}})
	m = nm.(model)
	if m.pendingConfirm != confirmIgnoreConfig {
		t.Fatalf("I should arm confirmation, got %v", m.pendingConfirm)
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

// TestCommentKeyIsIAndMDoesNothing verifies the comment shortcut moved from
// m to i: i opens the editor, m no longer triggers a comment.
func TestCommentKeyIsIAndMDoesNothing(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.diffCur = 3
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	if m.editor.open {
		t.Fatal("m must no longer open the comment editor")
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	if !m.editor.open || m.editor.old != 0 || m.editor.new != 2 {
		t.Fatalf("i should open the editor on the cursor line: %+v", m.editor)
	}
}

// TestEditorDiscardConfirmFlow covers the unsaved-edit guard: an untouched
// editor closes on one Esc; modified text asks first, a second Esc discards,
// and any other key cancels the confirmation without reaching the editor.
func TestEditorDiscardConfirmFlow(t *testing.T) {
	// Untouched empty editor: one Esc closes directly.
	m := diffModelWithLines(t, unifiedLines())
	m.diffCur = 3
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.editor.open || m.editor.confirmDiscard {
		t.Fatalf("untouched editor should close on first Esc: open=%v confirm=%v", m.editor.open, m.editor.confirmDiscard)
	}

	// Type, then Esc: arms the confirmation and shows the prompt.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("draft")})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if !m.editor.open || !m.editor.confirmDiscard {
		t.Fatalf("first Esc on modified text should arm: open=%v confirm=%v", m.editor.open, m.editor.confirmDiscard)
	}
	foot := lastLine(stripANSI(m.View()))
	if !strings.Contains(foot, "discard unsaved comment?") || !strings.Contains(foot, "Esc confirm") {
		t.Fatalf("status bar should show the discard prompt: %q", foot)
	}
	// Other key cancels the confirmation and is consumed (not typed).
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	m = nm.(model)
	if m.editor.confirmDiscard || !m.editor.open {
		t.Fatalf("j should cancel confirmation and keep editing: confirm=%v open=%v", m.editor.confirmDiscard, m.editor.open)
	}
	if m.editor.text() != "draft" {
		t.Fatalf("cancel key must not be typed: text=%q", m.editor.text())
	}
	// Esc again arms, second Esc discards without saving.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.editor.open {
		t.Fatal("second Esc should discard and close the editor")
	}
	if _, ok := m.commentFor(0, 2); ok {
		t.Fatal("discarded edit must not be saved")
	}

	// Editing an existing comment counts as dirty; reverting to the same text
	// closes with one Esc.
	m.setComment(0, 2, "TWO", "keep")
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("x")})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if !m.editor.confirmDiscard || !m.editor.open {
		t.Fatal("editing an existing comment should require confirmation on Esc")
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if c, ok := m.commentFor(0, 2); !ok || c.RootText() != "keep" {
		t.Fatalf("discarding an edit must keep the old comment: %+v ok=%v", c, ok)
	}
	// Reopen, change nothing but add trailing space: not dirty, one Esc closes.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeySpace})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.editor.open {
		t.Fatal("whitespace-only change must not require confirmation")
	}
	// Ctrl+C on a dirty editor asks first: the first press only arms the
	// confirmation, a second press quits.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("z")})
	m = nm.(model)
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	m = nm.(model)
	if cmd != nil || !m.editor.confirmQuit || !m.editor.open {
		t.Fatalf("first ctrl+c on a dirty editor should arm confirmation: cmd=%v confirm=%v open=%v", cmd != nil, m.editor.confirmQuit, m.editor.open)
	}
	if foot := lastLine(stripANSI(m.View())); !strings.Contains(foot, "quit diffwalk?") || !strings.Contains(foot, "Ctrl+C confirm") {
		t.Fatalf("status bar should explain the quit confirmation: %q", foot)
	}
	// Any other key cancels the confirmation and keeps editing.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("y")})
	m = nm.(model)
	if m.editor.confirmQuit || !m.editor.open || !strings.HasSuffix(m.editor.text(), "z") || strings.HasSuffix(m.editor.text(), "zy") {
		t.Fatalf("other key should cancel quit confirmation and keep editing: confirm=%v open=%v text=%q", m.editor.confirmQuit, m.editor.open, m.editor.text())
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	m = nm.(model)
	if !m.editor.confirmQuit {
		t.Fatal("ctrl+c should arm confirmation again")
	}
	_, cmd = m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	if cmd == nil {
		t.Fatal("second ctrl+c on a dirty editor should quit")
	}

	// An untouched editor quits on the first Ctrl+C without confirmation.
	m2 := diffModelWithLines(t, unifiedLines())
	m2.diffCur = 3
	nm2, _ := m2.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m2 = nm2.(model)
	if _, cmd := m2.Update(tea.KeyMsg{Type: tea.KeyCtrlC}); cmd == nil {
		t.Fatal("ctrl+c on an untouched editor should quit immediately")
	}
}

// TestCommentNavigationJumpsAndUnfolds verifies } / { move between comments
// in the file in row order, wrap at the ends, include folded and resolved
// comments and unfold a folded comment as the cursor lands on it.
func TestCommentNavigationJumpsAndUnfolds(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	// Comments on line 1 (index 1, context old=1) and line 2 (index 3, added).
	m.setComment(1, 1, "one", "first")
	m.setComment(0, 2, "TWO", "second")
	m.rebuildDiffDisplay()

	// No comments yet: } reports a notice and leaves the cursor.
	empty := diffModelWithLines(t, unifiedLines())
	empty.diffCur = 1
	nm, _ := empty.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'}'}})
	empty = nm.(model)
	if empty.diffCur != 1 || !strings.Contains(empty.notice, "no comments") {
		t.Fatalf("empty navigation should stay put and notice: cur=%d notice=%q", empty.diffCur, empty.notice)
	}

	// From the hunk header, } jumps to the first comment (line 1).
	m.diffCur = 0
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'}'}})
	m = nm.(model)
	if m.diffCur != 1 {
		t.Fatalf("} from header: cur=%d, want 1", m.diffCur)
	}
	// } again to line 2.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'}'}})
	m = nm.(model)
	if m.diffCur != 3 {
		t.Fatalf("second }: cur=%d, want 3", m.diffCur)
	}
	// } at the last comment wraps to the first.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'}'}})
	m = nm.(model)
	if m.diffCur != 1 {
		t.Fatalf("} wrap: cur=%d, want 1", m.diffCur)
	}
	// { from the first comment wraps to the last.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'{'}})
	m = nm.(model)
	if m.diffCur != 3 {
		t.Fatalf("{ wrap: cur=%d, want 3", m.diffCur)
	}
	// { moves back to line 1.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'{'}})
	m = nm.(model)
	if m.diffCur != 1 {
		t.Fatalf("second {: cur=%d, want 1", m.diffCur)
	}
	// Already on a comment: } moves forward to the next one, not stuck on the
	// current line; { already at the first wraps to the last.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'}'}})
	m = nm.(model)
	if m.diffCur != 3 {
		t.Fatalf("} while on a comment: cur=%d, want 3", m.diffCur)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'{'}})
	m = nm.(model)
	if m.diffCur != 1 {
		t.Fatalf("{ while on a comment: cur=%d, want 1", m.diffCur)
	}

	// Fold both comments (z folds all when any is unfolded; force folded).
	k1, _ := m.commentFor(1, 1)
	k2, _ := m.commentFor(0, 2)
	m.foldedComments = map[string]bool{foldKey(m.diffPath, k1.ID): true, foldKey(m.diffPath, k2.ID): true}
	m.rebuildDiffDisplay()
	if !m.commentFolded(k1) {
		t.Fatal("setup: line 1 comment should be folded")
	}
	m.diffCur = 0
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'}'}})
	m = nm.(model)
	if m.diffCur != 1 {
		t.Fatalf("folded navigation: cur=%d, want 1", m.diffCur)
	}
	if m.commentFolded(k1) {
		t.Fatal("jumping to a folded comment should unfold it")
	}
	if !m.commentFolded(k2) {
		t.Fatal("other folded comment must stay folded")
	}
	// A resolved comment defaults to folded and still gets unfolded by jump.
	m.toggleCommentResolved()
	m.diffCur = 0
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'{'}})
	m = nm.(model)
	// line 1 is now resolved; whether we reach it depends on order: both are
	// still navigable, and whichever is landed on is unfolded.
	c1, _ := m.commentFor(1, 1)
	if m.diffCur == 1 && m.commentFolded(c1) {
		t.Fatal("resolved folded comment should unfold when jumped to")
	}
	if m.diffCur != 3 && m.diffCur != 1 {
		t.Fatalf("unexpected cursor after navigation: %d", m.diffCur)
	}

	// Comments can exist in the store yet not be rendered in the current
	// view (e.g. hunk view hides the line): the notice names the view and
	// the cursor stays put.
	hidden := diffModelWithLines(t, unifiedLines())
	hidden.comments = map[string]map[string]Comment{
		"a.txt": {"c9": {ID: "c9", New: 99, Messages: []Message{{Seq: 1, Body: "not rendered"}}}},
	}
	hidden.diffCur = 3
	nm, _ = hidden.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'}'}})
	hidden = nm.(model)
	if hidden.diffCur != 3 || !strings.Contains(hidden.notice, "no comments in view") {
		t.Fatalf("hidden comments: cur=%d notice=%q", hidden.diffCur, hidden.notice)
	}
}

// TestMouseIgnoredWhileEditorOpen guards that a click, wheel or hover on the
// diff page while the comment editor is open does not open the ref picker,
// scroll the page, or clear the discard confirmation prompt.
func TestMouseIgnoredWhileEditorOpen(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width, m.height = 100, 30
	m.cur = pageDiff
	m.diffCur = 3
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("draft")})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if !m.editor.confirmDiscard {
		t.Fatal("setup: Esc on dirty editor should arm discard confirmation")
	}
	// Wheel over the diff body is ignored while the editor is open.
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelDown, X: 5, Y: 5})
	m = nm.(model)
	if m.cur != pageDiff || !m.editor.open || !m.editor.confirmDiscard {
		t.Fatalf("wheel while editing: cur=%v open=%v confirm=%v", m.cur, m.editor.open, m.editor.confirmDiscard)
	}
	// Clicking the title-bar chips does not open the ref picker.
	lo, hi, _, _ := m.refChipZones()
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: (lo + hi) / 2, Y: 0})
	m = nm.(model)
	if m.cur != pageDiff || !m.editor.open || !m.editor.confirmDiscard {
		t.Fatalf("chip click while editing: cur=%v open=%v confirm=%v", m.cur, m.editor.open, m.editor.confirmDiscard)
	}
	// A second Esc still discards and closes.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.editor.open {
		t.Fatal("second Esc should discard and close the editor")
	}
}

// TestJumpCommentUnfoldKeepsCursorVisible guards that jumping to a folded
// comment low in the diff and unfolding its card keeps the cursor on screen.
func TestJumpCommentUnfoldKeepsCursorVisible(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width, m.height = 100, 8 // small body so a long card can push the row down
	m.applyDiffLoaded(unifiedLines(), "")
	m.setComment(0, 2, "TWO", "line one\nline two\nline three")
	kc, _ := m.commentFor(0, 2)
	m.foldedComments = map[string]bool{foldKey(m.diffPath, kc.ID): true}
	m.rebuildDiffDisplay()
	m.diffCur = 0
	m.diffOff = 0
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'}'}})
	m = nm.(model)
	if m.commentFolded(kc) {
		t.Fatal("jumping to a folded comment should unfold it")
	}
	pos := m.diffCodePos[m.diffCur]
	rows := m.diffVisibleRows()
	if pos < m.diffOff || pos >= m.diffOff+rows {
		t.Fatalf("cursor row %d not visible in window [%d,%d)", pos, m.diffOff, m.diffOff+rows)
	}
}

// mouseCmdKind classifies the message a tea.Cmd produces into the mouse
// reporting toggles the editor drives. bubbletea keeps those message types
// unexported, so the command's formatted message name is the stable probe.
func mouseCmdKind(t *testing.T, cmd tea.Cmd) string {
	t.Helper()
	if cmd == nil {
		return ""
	}
	msg := cmd()
	if msg == nil {
		return ""
	}
	switch name := strings.TrimPrefix(fmt.Sprintf("%T", msg), "tea."); {
	case strings.Contains(name, "disableMouse"):
		return "disable"
	case strings.Contains(name, "enableMouseAllMotion"):
		return "enable"
	default:
		return name
	}
}

// TestEditorTogglesMouseReporting verifies the comment editor gives the
// terminal its native mouse selection back while open and restores the
// app's mouse reporting on every close path.
func TestEditorTogglesMouseReporting(t *testing.T) {
	// Save path (Enter).
	{
		m := diffModelWithLines(t, unifiedLines())
		m.diffCur = 3
		nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
		m = nm.(model)
		nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("note")})
		m = nm.(model)
		nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		m = nm.(model)
		if m.editor.open {
			t.Fatal("Enter should save and close the editor")
		}
		if got := mouseCmdKind(t, cmd); got != "enable" {
			t.Fatalf("saving the editor should restore mouse reporting, got %q", got)
		}
	}
	// Cancel path (untouched Esc).
	{
		m := diffModelWithLines(t, unifiedLines())
		m.diffCur = 3
		nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
		m = nm.(model)
		if got := mouseCmdKind(t, cmd); got != "disable" {
			t.Fatalf("opening the editor should disable mouse reporting, got %q", got)
		}
		nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
		m = nm.(model)
		if m.editor.open {
			t.Fatal("Esc on an untouched editor should close it")
		}
		if got := mouseCmdKind(t, cmd); got != "enable" {
			t.Fatalf("cancelling the editor should restore mouse reporting, got %q", got)
		}
	}
	// Discard-confirm path (dirty, Esc, Esc).
	{
		m := diffModelWithLines(t, unifiedLines())
		m.diffCur = 3
		nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
		m = nm.(model)
		nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("draft")})
		m = nm.(model)
		nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
		m = nm.(model)
		if !m.editor.confirmDiscard {
			t.Fatal("first Esc on a dirty editor should arm the discard confirmation")
		}
		if cmd != nil && mouseCmdKind(t, cmd) != "" {
			t.Fatalf("arming the discard confirmation must not toggle mouse reporting: %s", mouseCmdKind(t, cmd))
		}
		nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
		m = nm.(model)
		if m.editor.open {
			t.Fatal("second Esc should discard and close the editor")
		}
		if got := mouseCmdKind(t, cmd); got != "enable" {
			t.Fatalf("discarding should restore mouse reporting, got %q", got)
		}
	}
	// Not-commentable line: no editor, no mouse toggle.
	{
		m := diffModelWithLines(t, unifiedLines())
		m.diffCur = 0 // hunk header
		nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
		m = nm.(model)
		if m.editor.open {
			t.Fatal("hunk header must not open the editor")
		}
		if mouseCmdKind(t, cmd) != "" {
			t.Fatalf("rejected comment must not toggle mouse reporting, got %q", mouseCmdKind(t, cmd))
		}
	}
	// Double-click opens the editor and disables mouse reporting too.
	{
		m := diffModelWithLines(t, unifiedLines())
		m.width, m.height = 100, 30
		m.cur = pageDiff
		m.diffCur = 3
		m.rebuildDiffDisplay()
		idx := m.diffCodePos[1]
		y := 2 + idx
		nm, _ := m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 2, Y: y})
		m = nm.(model)
		nm, cmd := m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 2, Y: y})
		m = nm.(model)
		if !m.editor.open {
			t.Fatalf("double-click should open the editor (diffCur=%d y=%d)", m.diffCur, y)
		}
		if got := mouseCmdKind(t, cmd); got != "disable" {
			t.Fatalf("double-click opening the editor should disable mouse reporting, got %q", got)
		}
	}
}
