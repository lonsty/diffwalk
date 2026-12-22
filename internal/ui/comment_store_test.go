package ui

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/git"
)

// diffModelWithLines builds a diff-page model with synthetic rendered lines
// (delta unified gutter) and no real git diff load.
func diffModelWithLines(t *testing.T, lines []string) model {
	t.Helper()
	_, m := newModelRepo(t)
	m.width, m.height = 100, 30
	m.cur = pageDiff
	m.diffPath = "a.txt"
	m.diffFile = &m.files[0]
	m.applyDiffLoaded(lines, "")
	return m
}

func unifiedLines() []string {
	return []string{
		"@@ -1,3 +1,3 @@",
		"  1 ⋮  1 │one",
		"  2 ⋮    │two",
		"    ⋮  2 │TWO",
		"  3 ⋮  3 │three",
	}
}

// onlyComment returns the single comment thread of path in m, if any.
func onlyComment(m model, path string) (Comment, bool) {
	var found Comment
	n := 0
	for _, c := range m.comments[path] {
		found = c
		n++
	}
	return found, n == 1
}

func TestCommentAnchorKeysAndSetDelete(t *testing.T) {
	if got := anchorKey(2, 0); got != "o:2" {
		t.Fatalf("deleted anchor = %q", got)
	}
	if got := anchorKey(0, 2); got != "n:2" {
		t.Fatalf("added anchor = %q", got)
	}
	if got := anchorKey(1, 1); got != "n:1" {
		t.Fatalf("context anchor = %q", got)
	}

	m := diffModelWithLines(t, unifiedLines())
	m.setComment(0, 2, "TWO", "first comment")
	if c, ok := m.commentFor(0, 2); !ok || c.RootText() != "first comment" || c.New != 2 || c.Quote != "TWO" {
		t.Fatalf("stored comment = %+v ok=%v", c, ok)
	}
	// Replace.
	m.setComment(0, 2, "TWO", "updated")
	if c, _ := m.commentFor(0, 2); c.RootText() != "updated" {
		t.Fatalf("replace failed: %+v", c)
	}
	// Empty body deletes.
	m.setComment(0, 2, "TWO", "   ")
	if _, ok := m.commentFor(0, 2); ok {
		t.Fatal("empty comment should be deleted")
	}
	if m.commentCount() != 0 {
		t.Fatalf("count = %d, want 0", m.commentCount())
	}
}

func TestCommentReloadRestoresAndIsolatesRanges(t *testing.T) {
	repo, m := newModelRepo(t)
	_ = m
	// Add a file comment through a model on this repo, then reload a fresh
	// model with the same refs.
	m2, err := New(repo, "HEAD", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	m2.width, m2.height = 100, 30
	m2.cur = pageDiff
	m2.diffPath = "a.txt"
	m2.base = m2.base.Resolved(m2.repo)
	m2.head = m2.head.Resolved(m2.repo)
	m2.setComment(1, 2, "TWO", "check this")

	m3, err := New(repo, "HEAD", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	if c, ok := onlyComment(m3, "a.txt"); !ok || c.RootText() != "check this" {
		t.Fatalf("comment not restored on restart: %+v", m3.comments)
	}

	// Different compare mode has its own comments.
	m3.SetCompare(git.CompareThreeDot)
	if err := m3.Reload(); err != nil {
		t.Fatal(err)
	}
	if _, ok := onlyComment(m3, "a.txt"); ok {
		t.Fatalf("two-dot comment leaked into three-dot range: %+v", m3.comments)
	}

	// Different head ref is isolated.
	m4, err := New(repo, "HEAD", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	m4.SetHead("HEAD")
	if err := m4.Reload(); err != nil {
		t.Fatal(err)
	}
	if _, ok := onlyComment(m4, "a.txt"); ok {
		t.Fatalf("comment leaked across head refs: %+v", m4.comments)
	}
}

func TestCommentPreservedAfterContentChange(t *testing.T) {
	repo, m := newModelRepo(t)
	_ = m
	m2, err := New(repo, "HEAD", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	m2.base = m2.base.Resolved(m2.repo)
	m2.head = m2.head.Resolved(m2.repo)
	m2.cur = pageDiff
	m2.diffPath = "a.txt"
	m2.setComment(1, 2, "TWO", "keep me")
	// Change the working tree file; review marks invalidate, comments stay.
	if err := os.WriteFile(filepath.Join(repo.Dir, "a.txt"), []byte("one\nTWO changed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	m3, err := New(repo, "HEAD", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	if c, ok := onlyComment(m3, "a.txt"); !ok || c.RootText() != "keep me" {
		t.Fatalf("comment should survive content change: %+v", m3.comments)
	}
}

func TestEditorInputIsolationAndSave(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	// Put cursor on the added line (index 3).
	m.diffCur = 3
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	if !m.editor.open {
		t.Fatal("m should open the editor on a commentable line")
	}
	// Type characters that would otherwise trigger page shortcuts.
	for _, r := range []rune{'q', 'c', 'y', '/'} {
		nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = nm.(model)
	}
	if m.cur != pageDiff || !m.editor.open {
		t.Fatalf("typing in editor changed page/editor state: cur=%v open=%v", m.cur, m.editor.open)
	}
	if got := m.editor.lines[0]; got != "qcy/" {
		t.Fatalf("editor text = %q, want qcy/", got)
	}
	// Shift+Enter then more text (web-editor convention: Shift+Enter is a
	// newline, Enter saves).
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter, Alt: true})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?', '!'}})
	m = nm.(model)
	if len(m.editor.lines) != 2 || m.editor.lines[1] != "?!" {
		t.Fatalf("editor lines = %q", m.editor.lines)
	}
	// Save with Enter.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if m.editor.open {
		t.Fatal("enter should save and close the editor")
	}
	c, ok := m.commentFor(0, 2)
	if !ok || c.RootText() != "qcy/\n?!" || c.Quote != "TWO" {
		t.Fatalf("saved comment = %+v ok=%v", c, ok)
	}
	// Reopen prefilled.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	if !m.editor.open || m.editor.text() != "qcy/\n?!" {
		t.Fatalf("reopen text = %q", m.editor.text())
	}
	// Ctrl+C still quits.
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	if cmd == nil {
		t.Fatal("ctrl+c in editor should still return a quit command")
	}
	_ = nm
	// Esc cancels and keeps old comment.
	m = diffModelWithLines(t, unifiedLines())
	m.diffCur = 3
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("x")})
	m = nm.(model)
	// Modified text: the first Esc arms the discard confirmation, the second
	// Esc discards and closes without saving.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if !m.editor.open || !m.editor.confirmDiscard {
		t.Fatalf("first esc on modified text should ask, open=%v confirm=%v", m.editor.open, m.editor.confirmDiscard)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.editor.open {
		t.Fatal("second esc should close the editor")
	}
	if _, ok := m.commentFor(0, 2); ok {
		t.Fatal("esc must not save")
	}
	// Empty save deletes an existing comment.
	m.setComment(0, 2, "TWO", "to delete")
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	for i := 0; i < len("to delete"); i++ {
		nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyBackspace})
		m = nm.(model)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if _, ok := m.commentFor(0, 2); ok {
		t.Fatal("saving empty text should delete the comment")
	}
}

func TestEditorPasteMultiRune(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.diffCur = 1
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	// A pasted multi-rune message must be inserted whole, not replayed as
	// shortcuts or split per rune through page handling.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("ab\ncd")})
	m = nm.(model)
	if m.editor.text() != "ab\ncd" {
		t.Fatalf("pasted text = %q, want %q", m.editor.text(), "ab\ncd")
	}
	if m.cur != pageDiff {
		t.Fatalf("paste left diff page: cur=%v", m.cur)
	}
}

func TestCommentEditorRejectedOnHunkHeader(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.diffCur = 0 // hunk header
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	if m.editor.open {
		t.Fatal("editor must not open on a hunk header")
	}
	if !strings.Contains(m.notice, "cannot be commented") {
		t.Fatalf("notice = %q", m.notice)
	}
}

func TestCommentRowsAndFooterCount(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.setComment(0, 2, "TWO", "first line\nsecond line")
	m.rebuildDiffDisplay()
	// 5 code lines + a comment card (top border, header, wrapped body, bottom
	// border) = 4 rows at this width.
	if len(m.diffDisplay) != 5+4 || !m.diffDisplay[5].isComment {
		t.Fatalf("display = %+v", m.diffDisplay)
	}
	out := m.viewDiff()
	plain := stripANSI(out)
	if !strings.Contains(plain, "new 2") || !strings.Contains(plain, "first line") {
		t.Fatalf("comment card missing:\n%s", plain)
	}
	if !strings.Contains(plain, "1 comment") {
		t.Fatalf("footer missing comment count:\n%s", plain)
	}
	// Delete removes the row.
	m.setComment(0, 2, "TWO", "")
	m.rebuildDiffDisplay()
	if len(m.diffDisplay) != 5 {
		t.Fatalf("display after delete = %d rows, want 5", len(m.diffDisplay))
	}
}

func TestEditorRenderingKeepsFrameHeight(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.diffCur = 1
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	out := m.viewDiff()
	if got := len(strings.Split(out, "\n")); got != m.height {
		t.Fatalf("frame height = %d, want %d", got, m.height)
	}
	plain := stripANSI(out)
	if !strings.Contains(plain, "new 1") || !strings.Contains(plain, "⏎ save") {
		t.Fatalf("editor panel missing:\n%s", plain)
	}
}

func TestCursorHighlightAndHover(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.diffCur = 3
	out := m.viewDiff()
	if !strings.Contains(out, "\x1b[48;5;"+m.theme.SelBg+"m") {
		t.Fatal("cursor row should use SelBg")
	}
	// Hover another row via motion event: screen Y = 2 + display row.
	vp := m.diffViewport()
	top := vp.top(m.diffOff, m.diffCur, len(m.diffDisplay))
	_ = top
	nm, _ := m.Update(tea.MouseMsg{Action: tea.MouseActionMotion, Button: tea.MouseButtonNone, X: 5, Y: 2 + m.diffCodePos[1]})
	m = nm.(model)
	if m.hoverRow == 0 {
		t.Fatal("hover row not set")
	}
	if !strings.Contains(m.viewDiff(), "\x1b[48;5;"+m.theme.HoverBg+"m") {
		t.Fatal("hovered diff row should use HoverBg")
	}
}

func TestCursorMoveAndClick(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.diffCur = 0
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	m = nm.(model)
	if m.diffCur != 1 {
		t.Fatalf("diffCur = %d, want 1", m.diffCur)
	}
	// Click display row for code line 3.
	pos := m.diffCodePos[3]
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 5, Y: 2 + pos})
	m = nm.(model)
	if m.diffCur != 3 {
		t.Fatalf("clicked cursor = %d, want 3", m.diffCur)
	}
	// Search jumps cursor.
	m.searchQuery = "three"
	m.refreshSearch(true)
	if m.diffCur != 4 {
		t.Fatalf("search cursor = %d, want 4", m.diffCur)
	}
}

func TestDiffMetaAnchorsSurviveWidthChange(t *testing.T) {
	// Unified lines parsed at one width; reparse as side-by-side at another
	// width and verify the same comment anchor resolves to the same line.
	m := diffModelWithLines(t, unifiedLines())
	sideWidth := m.diffWidth()
	mid := sideWidth / 2
	leftW := mid - 6 // "│" + 4-digit number + "│"
	pad := func(s string, w int) string {
		if len(s) >= w {
			return s[:w]
		}
		return s + strings.Repeat(" ", w-len(s))
	}
	row := func(oldTxt, newTxt, left, right string) string {
		return "│" + pad(oldTxt, 4) + "│" + pad(left, leftW) + "│" + pad(newTxt, 4) + "│" + right
	}
	side := []string{
		"@@ -1 +1 @@",
		row("1", "1", "one", "one"),
		row("", "2", "", "two"),
	}
	m.setComment(0, 2, "TWO", "anchor test")
	m.applyDiffLoaded(side, "")
	if _, ok := m.commentOnLine(2); !ok {
		t.Fatalf("comment not attached to new line 2 after reparse: %+v", m.diffMeta)
	}
}

func TestExportCommentsClipboardAndCopy(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	var buf bytes.Buffer
	m.clipOut = &buf
	m.commentsDir = filepath.Join(t.TempDir(), "diffwalk")

	// No comments: no clipboard write, no copy, notice set.
	m.exportComments()
	if buf.Len() != 0 {
		t.Fatal("empty export wrote clipboard")
	}
	if !strings.Contains(m.notice, "no comments") {
		t.Fatalf("notice = %q", m.notice)
	}
	if _, err := os.Stat(filepath.Join(m.commentsDir, "comments.md")); !os.IsNotExist(err) {
		t.Fatal("empty export created copy")
	}

	m.setComment(0, 2, "TWO", "fix this")
	m.setComment(2, 0, "two", "deleted line note")
	m.exportComments()
	out := buf.String()
	if !strings.HasPrefix(out, "\x1b]52;c;") || !strings.HasSuffix(out, "\x07") {
		t.Fatalf("clipboard sequence = %q", out)
	}
	text, err := os.ReadFile(filepath.Join(m.commentsDir, "comments.md"))
	if err != nil {
		t.Fatal(err)
	}
	if string(text) != m.exported {
		t.Fatalf("copy differs from exported text")
	}
	if !strings.Contains(string(text), "fix this") || !strings.Contains(string(text), "deleted line note") {
		t.Fatalf("copy missing comments:\n%s", text)
	}
	scope := m.rangeKey()
	if scope == "" || !strings.Contains(string(text), "scope: "+scope) || !strings.Contains(string(text), "list with: diffwalk comment list --scope "+scope) {
		t.Fatalf("copy missing scope hint (%q):\n%s", scope, text)
	}
	// The clipboard payload is the OSC 52 wrapper around the same text; check
	// the encoded segment matches the standalone sequence for the copy text.
	wantSeq := clipboardSequence(string(text))
	if out != wantSeq {
		t.Fatalf("clipboard sequence differs from exported text")
	}
	if !strings.Contains(m.notice, "exported 2 comments") {
		t.Fatalf("notice = %q", m.notice)
	}
}

func TestClipboardSequenceTmuxWrap(t *testing.T) {
	t.Setenv("TMUX", "")
	raw := clipboardSequence("hi")
	if !strings.HasPrefix(raw, "\x1b]52;c;") {
		t.Fatalf("raw seq = %q", raw)
	}
	t.Setenv("TMUX", "/tmp/tmux,1,0")
	wrapped := clipboardSequence("hi")
	if !strings.HasPrefix(wrapped, "\x1bPtmux;\x1b\x1b]52;c;") || !strings.HasSuffix(wrapped, "\x1b\\") {
		t.Fatalf("tmux seq = %q", wrapped)
	}
}

func TestExportCopyFailureStillWritesClipboard(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	var buf bytes.Buffer
	m.clipOut = &buf
	// Make the parent path a file so MkdirAll fails.
	bad := filepath.Join(t.TempDir(), "blocked")
	if err := os.WriteFile(bad, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	m.commentsDir = bad
	m.setComment(0, 2, "TWO", "note")
	m.exportComments()
	if buf.Len() == 0 {
		t.Fatal("clipboard should still be written when copy fails")
	}
	if !strings.Contains(m.notice, "copy failed") {
		t.Fatalf("notice = %q", m.notice)
	}
}

// longDiffLines builds a synthetic unified diff with n context lines.
func longDiffLines(n int) []string {
	lines := make([]string, 0, n+1)
	lines = append(lines, "@@ -1,200 +1,200 @@")
	for i := 1; i <= n; i++ {
		lines = append(lines, "  "+itoa(i)+" ⋮  "+itoa(i)+" │line "+itoa(i))
	}
	return lines
}

func TestDiffCursorHalfPageBoundsAndWheel(t *testing.T) {
	m := diffModelWithLines(t, longDiffLines(60))
	m.height = 30 // bodyHeight = 26, half page = 13
	// Half page down from 0.
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeySpace})
	m = nm.(model)
	if m.diffCur != 13 {
		t.Fatalf("space cursor = %d, want 13", m.diffCur)
	}
	if m.diffOff > m.diffCodePos[m.diffCur] || m.diffCodePos[m.diffCur] >= m.diffOff+m.diffVisibleRows() {
		t.Fatalf("cursor line %d display %d not visible in off=%d rows=%d", m.diffCur, m.diffCodePos[m.diffCur], m.diffOff, m.diffVisibleRows())
	}
	// Half page up.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlU})
	m = nm.(model)
	if m.diffCur != 0 {
		t.Fatalf("ctrl+u cursor = %d, want 0", m.diffCur)
	}
	// G then half page down clamps at the last line.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'G'}})
	m = nm.(model)
	if m.diffCur != 60 {
		t.Fatalf("G cursor = %d, want 60", m.diffCur)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyPgDown})
	m = nm.(model)
	if m.diffCur != 60 {
		t.Fatalf("pgdown at end cursor = %d, want clamped 60", m.diffCur)
	}
	// Wheel scrolls the viewport only: the selected line stays put even when
	// it leaves the visible window.
	m.diffCur = 0
	m.diffOff = 0
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelDown, X: 10, Y: 10})
	m = nm.(model)
	if m.diffOff != 3 {
		t.Fatalf("wheel diffOff = %d, want 3", m.diffOff)
	}
	if m.diffCur != 0 {
		t.Fatalf("wheel moved the line cursor to %d, want 0", m.diffCur)
	}
	// Scrolling back up restores the view; the cursor still has not moved.
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelUp, X: 10, Y: 10})
	m = nm.(model)
	if m.diffOff != 0 || m.diffCur != 0 {
		t.Fatalf("wheel up: off=%d cursor=%d, want 0/0", m.diffOff, m.diffCur)
	}
	// Keyboard movement still keeps the cursor visible: scroll down so the
	// cursor is out of view, then press j to move it and pull the view back.
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelDown, X: 10, Y: 10})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	m = nm.(model)
	if m.diffCur != 1 {
		t.Fatalf("j cursor = %d, want 1", m.diffCur)
	}
	if pos := m.diffCodePos[m.diffCur]; pos < m.diffOff || pos >= m.diffOff+m.diffVisibleRows() {
		t.Fatalf("keyboard move left cursor out of view: pos=%d off=%d rows=%d", pos, m.diffOff, m.diffVisibleRows())
	}
}

func TestDiffCursorSyncsHunkAndSearch(t *testing.T) {
	m := diffModelWithLines(t, []string{
		"@@ -1,2 +1,2 @@",
		"  1 ⋮  1 │one",
		"  2 ⋮  2 │two",
		"@@ -10,2 +10,2 @@",
		" 10 ⋮ 10 │ten",
		" 11 ⋮ 11 │eleven",
	})
	m.diffHunks = findHunks(m.diffLines)
	m.diffCur = 1
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{']'}})
	m = nm.(model)
	if m.diffCur != 3 {
		t.Fatalf("] cursor = %d, want hunk 3", m.diffCur)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'['}})
	m = nm.(model)
	if m.diffCur != 0 {
		t.Fatalf("[ cursor = %d, want hunk 0", m.diffCur)
	}
	m.searchQuery = "eleven"
	m.refreshSearch(true)
	if m.diffCur != 5 {
		t.Fatalf("search cursor = %d, want 5", m.diffCur)
	}
}

func TestOpenDiffAndToggleResetCursor(t *testing.T) {
	repo, _ := newModelRepo(t)
	m := diffModelWithLines(t, longDiffLines(40))
	m.repo = repo
	m.diffCur = 20
	m.diffOff = 10
	m.closeDiff()
	if m.diffCur != 0 || m.diffOff != 0 || m.diffDisplay != nil || m.diffMeta != nil {
		t.Fatalf("closeDiff left cursor=%d off=%d display=%v", m.diffCur, m.diffOff, m.diffDisplay != nil)
	}
	// Reopen a file resets to 0.
	m2 := diffModelWithLines(t, longDiffLines(40))
	m2.diffCur = 10
	nm, _ := m2.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'f'}})
	m2 = nm.(model)
	if m2.diffCur != 0 || m2.diffOff != 0 {
		t.Fatalf("f left cursor=%d off=%d", m2.diffCur, m2.diffOff)
	}
}

func TestFullRowHighlightSurvivesDeltaResets(t *testing.T) {
	// A delta-rendered row carries inner SGR resets; the highlight must be
	// re-applied after each reset so the whole row stays highlighted.
	lines := []string{
		"@@ -1,2 +1,2 @@",
		"\033[34m\033[38;5;28m    \033[34m⋮\033[38;5;28m  2 \033[34m│\033[48;2;0;40;0;38;2;248;248;242mTWO\033[0m\033[48;2;0;40;0m\033[0K\033[0m",
	}
	m := diffModelWithLines(t, lines)
	m.diffCur = 1
	out := m.viewDiff()
	// The selected row (code line 3, "TWO") must carry the selection
	// background on both the prefix and the text after delta's [0m.
	var selLine string
	for _, ln := range strings.Split(out, "\n") {
		if strings.Contains(stripANSI(ln), "TWO") && strings.Contains(stripANSI(ln), "│") {
			selLine = ln
			break
		}
	}
	if selLine == "" {
		t.Fatal("selected diff line not found")
	}
	bg := "\x1b[48;5;" + m.theme.SelBg + "m"
	if strings.Count(selLine, bg) < 2 {
		t.Fatalf("background should be re-applied after delta resets (count=%d): %q", strings.Count(selLine, bg), selLine)
	}
	// The text after the LAST background re-application must follow a reset.
	idx := strings.LastIndex(selLine, "TWO")
	if idx < 0 {
		t.Fatal("TWO missing")
	}
	before := selLine[:idx]
	if strings.LastIndex(before, bg) < strings.LastIndex(before, "\x1b[0m") {
		t.Fatalf("background not re-applied after the final reset: %q", selLine)
	}
}

func TestCommentCardFoldToggle(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.setComment(0, 2, "TWO", "first line\nsecond line")
	m.rebuildDiffDisplay()
	full := len(m.diffDisplay)
	m.diffCur = 3
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'z'}})
	m = nm.(model)
	c, _ := m.commentFor(0, 2)
	if !m.foldedComments[foldKey(m.diffPath, c.ID)] {
		t.Fatal("z should fold the comment")
	}
	if len(m.diffDisplay) != full-4 {
		t.Fatalf("folded display = %d rows, want %d (card rows removed)", len(m.diffDisplay), full-4)
	}
	m.diffCur = 1 // move the cursor off the commented line
	out := m.viewDiff()
	if strings.Contains(stripANSI(out), "new 2") || strings.Contains(stripANSI(out), "first line") {
		t.Fatal("folded comment should not render a card row")
	}
	if !strings.Contains(out, "\x1b[48;5;"+m.theme.CommentLine+"m") {
		t.Fatalf("folded comment should highlight its code line with CommentLine")
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'z'}})
	m = nm.(model)
	if m.foldedComments[foldKey(m.diffPath, "c1")] || len(m.diffDisplay) != full {
		t.Fatal("second z should unfold the comment")
	}
}

func TestDoubleClickOpensCommentEditor(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	pos := m.diffCodePos[3]
	y := 2 + pos
	nm, _ := m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 5, Y: y})
	m = nm.(model)
	if m.editor.open {
		t.Fatal("first click should only move the cursor")
	}
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 5, Y: y})
	m = nm.(model)
	if !m.editor.open {
		t.Fatal("double-click should open the comment editor")
	}
}
