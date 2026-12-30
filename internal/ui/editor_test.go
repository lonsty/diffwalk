package ui

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// plainWidth returns the display width of a rendered row with ANSI removed.
func plainWidth(s string) int {
	return vw(stripANSI(s))
}

func TestSelectedDiffRowWidthMatchesDiffWidth(t *testing.T) {
	lines := []string{
		"@@ -1,2 +1,2 @@",
		"\033[34m\033[38;5;28m    \033[34m⋮\033[38;5;28m  2 \033[34m│\033[48;2;0;40;0;38;2;248;248;242mTWO\033[0m\033[48;2;0;40;0m\033[0K\033[0m",
	}
	m := diffModelWithLines(t, lines)
	m.diffCur = 1
	out := m.viewDiff()
	var sel string
	for _, ln := range strings.Split(out, "\n") {
		if strings.Contains(stripANSI(ln), "TWO") && strings.Contains(stripANSI(ln), "│") {
			sel = ln
			break
		}
	}
	if sel == "" {
		t.Fatal("selected row not found")
	}
	if w := plainWidth(sel); w != m.diffWidth() {
		t.Fatalf("selected row width = %d, want diffWidth %d (terminal %d)", w, m.diffWidth(), m.width)
	}
	if strings.Contains(sel, "\x1b[0K") || strings.Contains(sel, "\x1b[K") {
		t.Fatalf("highlighted row must drop erase-to-EOL fill: %q", sel)
	}
}

func TestCommentCardHasCompleteBordersAndBackground(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width = 60
	m.setComment(0, 2, "TWO", "hello card")
	m.rebuildDiffDisplay()
	out := m.viewDiff()
	var card []string
	for _, ln := range strings.Split(out, "\n") {
		p := stripANSI(ln)
		if strings.Contains(p, "new 2") || strings.Contains(p, "hello card") ||
			(strings.HasPrefix(p, "╰") && strings.HasSuffix(p, "╯")) {
			card = append(card, ln)
		}
	}
	if len(card) != 3 {
		t.Fatalf("expected 3 card rows, got %d", len(card))
	}
	top, body, bottom := card[0], card[1], card[2]
	wantW := m.width
	if w := plainWidth(top); w != wantW {
		t.Fatalf("card top width = %d, want %d", w, wantW)
	}
	if !strings.HasPrefix(stripANSI(top), "╭") {
		t.Fatalf("card top must start at column 0: %q", stripANSI(top))
	}
	if !strings.HasSuffix(stripANSI(top), "╮") {
		t.Fatalf("card top border incomplete: %q", stripANSI(top))
	}
	bp := stripANSI(body)
	if !strings.HasPrefix(bp, "│") || !strings.HasSuffix(bp, "│") {
		t.Fatalf("card body missing side borders: %q", bp)
	}
	if w := plainWidth(body); w != wantW {
		t.Fatalf("card body width = %d, want %d", w, wantW)
	}
	bg := "\x1b[48;2;22;27;34m"
	if !strings.Contains(body, bg) {
		t.Fatalf("card body missing dark CommentBg (#161b22) background: %q", body)
	}
	// The background must span the interior right up to the right border:
	// reset comes immediately before the border escape.
	if !strings.Contains(body, "\x1b[49m\x1b[38;2;") {
		t.Fatalf("card background not filled to right border: %q", body)
	}
	// Light theme uses GitHub's light comment background (#f6f8fa).
	ml := m
	ml.theme = themes["light"]
	if got := ml.viewDiff(); !strings.Contains(got, "\x1b[48;2;246;248;250m") {
		t.Fatalf("light card missing #f6f8fa background: %q", got)
	}
	if !strings.HasSuffix(stripANSI(bottom), "╯") || plainWidth(bottom) != wantW {
		t.Fatalf("card bottom border incomplete: %q", stripANSI(bottom))
	}
}

func TestFoldedCommentHasNoRowAndHighlightsLine(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width = 60
	m.setComment(0, 2, "TWO", "collapsed note")
	c, _ := m.commentFor(0, 2)
	m.foldedComments = map[string]bool{foldKey(m.diffPath, c.ID): true}
	m.rebuildDiffDisplay()
	if len(m.diffDisplay) != len(unifiedLines()) {
		t.Fatalf("folded comment should add no display rows: got %d", len(m.diffDisplay))
	}
	out := m.viewDiff()
	if strings.Contains(stripANSI(out), "▸") || strings.Contains(stripANSI(out), "collapsed note") {
		t.Fatal("folded comment must not render a card or summary row")
	}
	bg := "\x1b[48;5;" + m.theme.CommentLine + "m"
	var row string
	for _, ln := range strings.Split(out, "\n") {
		if strings.Contains(stripANSI(ln), "TWO") && strings.Contains(ln, bg) {
			row = ln
			break
		}
	}
	if row == "" {
		t.Fatalf("commented code line should be highlighted with CommentLine:\n%s", out)
	}
	if plainWidth(row) != m.diffWidth() {
		t.Fatalf("highlighted line width = %d, want %d", plainWidth(row), m.diffWidth())
	}
}

func TestEditorBoxCompleteBordersNoInternalHint(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width = 60
	m.diffCur = 1
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	out := m.viewDiff()
	if got := len(strings.Split(out, "\n")); got != m.height {
		t.Fatalf("frame height = %d, want %d", got, m.height)
	}
	plain := stripANSI(out)
	if strings.Count(plain, "⏎ save") != 1 {
		t.Fatalf("save hint should appear only in the footer, got %d:\n%s", strings.Count(plain, "enter save"), plain)
	}
	lines := strings.Split(out, "\n")
	var top, input, bottom string
	for i, ln := range lines {
		p := stripANSI(ln)
		if strings.Contains(p, "new 1") {
			top = ln
			input = lines[i+1]
		}
		if strings.HasPrefix(p, "╰") && strings.HasSuffix(p, "╯") && strings.Contains(stripANSI(lines[i-1]), "│") {
			bottom = ln
		}
	}
	if top == "" || input == "" || bottom == "" {
		t.Fatalf("editor box rows not found:\n%s", plain)
	}
	if plainWidth(top) != m.width || !strings.HasSuffix(stripANSI(top), "╮") {
		t.Fatalf("editor top border incomplete (width %d): %q", plainWidth(top), stripANSI(top))
	}
	if !strings.HasPrefix(stripANSI(top), "╭") {
		t.Fatalf("editor box must start at column 0: %q", stripANSI(top))
	}
	ip := stripANSI(input)
	if !strings.HasPrefix(ip, "│") || !strings.HasSuffix(ip, "│") {
		t.Fatalf("editor input missing side borders: %q", ip)
	}
	if plainWidth(input) != m.width {
		t.Fatalf("editor input width = %d, want %d", plainWidth(input), m.width)
	}
	if !strings.Contains(input, "\x1b[48;2;22;27;34m") {
		t.Fatalf("editor input missing dark CommentBg (#161b22) background: %q", input)
	}
	if plainWidth(bottom) != m.width || !strings.HasSuffix(stripANSI(bottom), "╯") {
		t.Fatalf("editor bottom border incomplete: %q", stripANSI(bottom))
	}
}

func TestEditorWrapAndVerticalMovement(t *testing.T) {
	rows := wrapEditorRows([]string{"abcdefghij"}, 4)
	if len(rows) != 3 {
		t.Fatalf("hard wrap rows = %+v", rows)
	}
	if rows[0].start != 0 || rows[0].end != 4 || rows[1].start != 4 || rows[1].end != 8 || rows[2].end != 10 {
		t.Fatalf("hard wrap spans = %+v", rows)
	}
	// Word wrap breaks after the last space when one fits.
	rows = wrapEditorRows([]string{"abc def"}, 4)
	if len(rows) != 2 || rows[0].end != 4 || rows[1].start != 4 {
		t.Fatalf("word wrap spans = %+v", rows)
	}

	m := diffModelWithLines(t, unifiedLines())
	m.width = 40 // content width 34
	m.diffCur = 1
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	text := "aaaa bbbb cccc dddd eeee ffff gggg hhhh iiii jjjj kkkk llll"
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(text)})
	m = nm.(model)
	if m.editor.text() != text {
		t.Fatalf("typed text = %q", m.editor.text())
	}
	if got := m.editor.curLine; got != 0 {
		t.Fatalf("curLine = %d", got)
	}
	rows = wrapEditorRows(m.editor.lines, m.editorContentWidth())
	if len(rows) < 2 {
		t.Fatalf("expected wrapped rows, got %+v", rows)
	}
	// Cursor is at the end of the last wrapped row.
	curVis := cursorVisualIndex(rows, m.editor.curLine, m.editor.curCol)
	if curVis != len(rows)-1 {
		t.Fatalf("cursor visual row = %d, want %d", curVis, len(rows)-1)
	}
	goal := runesWidth([]rune(m.editor.lines[0])[rows[curVis].start:m.editor.curCol])
	// Up moves to the previous visual row and keeps the screen column.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyUp})
	m = nm.(model)
	upVis := cursorVisualIndex(rows, m.editor.curLine, m.editor.curCol)
	if upVis != curVis-1 {
		t.Fatalf("after up cursor visual row = %d, want %d", upVis, curVis-1)
	}
	pre := []rune(m.editor.lines[m.editor.curLine])[rows[upVis].start:m.editor.curCol]
	if got := runesWidth(pre); got != goal {
		t.Fatalf("up kept column = %d, want %d", got, goal)
	}
	// Down returns to the same column as before.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m = nm.(model)
	if m.editor.curCol != len([]rune(text)) {
		t.Fatalf("down col = %d, want %d", m.editor.curCol, len([]rune(text)))
	}
}

func TestEditorReadlineKeys(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width = 100
	m.diffCur = 1
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	key := func(k tea.KeyType, alt bool) {
		t.Helper()
		if alt {
			nm, _ = m.Update(tea.KeyMsg{Type: k, Alt: true})
		} else {
			nm, _ = m.Update(tea.KeyMsg{Type: k})
		}
		m = nm.(model)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("hello world")})
	m = nm.(model)
	// Ctrl+W kills the previous word; Ctrl+Y yanks it back.
	key(tea.KeyCtrlW, false)
	if m.editor.text() != "hello " || m.editor.curCol != 6 {
		t.Fatalf("ctrl+w text=%q col=%d", m.editor.text(), m.editor.curCol)
	}
	key(tea.KeyCtrlY, false)
	if m.editor.text() != "hello world" {
		t.Fatalf("ctrl+y text=%q", m.editor.text())
	}
	// Ctrl+A goes to line start, Ctrl+K kills to end, Ctrl+Y restores.
	key(tea.KeyCtrlA, false)
	if m.editor.curCol != 0 {
		t.Fatalf("ctrl+a col = %d", m.editor.curCol)
	}
	key(tea.KeyCtrlK, false)
	if m.editor.text() != "" || m.editor.curCol != 0 {
		t.Fatalf("ctrl+k text=%q col=%d", m.editor.text(), m.editor.curCol)
	}
	key(tea.KeyCtrlY, false)
	if m.editor.text() != "hello world" {
		t.Fatalf("ctrl+y after ctrl+k text=%q", m.editor.text())
	}
	// Ctrl+E to end, Ctrl+W, then Alt+Left moves by word, Alt+Right moves back.
	key(tea.KeyCtrlE, false)
	if m.editor.curCol != len("hello world") {
		t.Fatalf("ctrl+e col=%d", m.editor.curCol)
	}
	key(tea.KeyCtrlW, false) // removes "world"
	if m.editor.text() != "hello " {
		t.Fatalf("after ctrl+w text=%q", m.editor.text())
	}
	key(tea.KeyLeft, true)
	if m.editor.curCol != 0 {
		t.Fatalf("alt+left col=%d, want 0", m.editor.curCol)
	}
	key(tea.KeyRight, true)
	if m.editor.curCol != len("hello") {
		t.Fatalf("alt+right col=%d, want %d", m.editor.curCol, len("hello"))
	}
	// Alt+Backspace (KeyBackspace with Alt) deletes the previous word.
	key(tea.KeyBackspace, true)
	if m.editor.text() != " " {
		t.Fatalf("alt+backspace text=%q", m.editor.text())
	}
	key(tea.KeyBackspace, true)
	if m.editor.text() != " " {
		t.Fatalf("alt+backspace at line start changed text to %q", m.editor.text())
	}
	// Ctrl+U kills to line start on a multi-line comment.
	m.editor.setText("first line\nsecond line")
	m.editor.curLine = 1
	m.editor.curCol = 6 // after "second"
	key(tea.KeyCtrlU, false)
	if m.editor.lines[1] != " line" || m.editor.curCol != 0 {
		t.Fatalf("ctrl+u line=%q col=%d", m.editor.lines[1], m.editor.curCol)
	}
	// Ctrl+Left/Right move by word across lines.
	m.editor.setText("alpha beta")
	m.editor.curCol = len("alpha beta")
	key(tea.KeyCtrlLeft, false)
	if m.editor.curCol != len("alpha ") {
		t.Fatalf("ctrl+left col=%d, want %d", m.editor.curCol, len("alpha "))
	}
	key(tea.KeyCtrlLeft, false)
	if m.editor.curCol != 0 {
		t.Fatalf("second ctrl+left col=%d", m.editor.curCol)
	}
	key(tea.KeyCtrlRight, false)
	if m.editor.curCol != len("alpha") {
		t.Fatalf("ctrl+right col=%d, want %d", m.editor.curCol, len("alpha"))
	}
}

func TestEditorUndoRedo(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width = 100
	m.diffCur = 1
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	key := func(k tea.KeyType, alt bool) {
		t.Helper()
		nm, _ = m.Update(tea.KeyMsg{Type: k, Alt: alt})
		m = nm.(model)
	}
	typ := func(s string) {
		t.Helper()
		nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)})
		m = nm.(model)
	}
	undo := func() { key(tea.KeyCtrlZ, false) }
	redo := func() { key(tea.KeyCtrlZ, true) }

	// Consecutive typing is one undo step.
	typ("hello")
	if m.editor.text() != "hello" {
		t.Fatalf("typed %q", m.editor.text())
	}
	undo()
	if m.editor.text() != "" {
		t.Fatalf("undo grouped typing = %q, want empty", m.editor.text())
	}
	// Redo restores the text, then undo again and type a new edit: redo is cleared.
	redo()
	if m.editor.text() != "hello" {
		t.Fatalf("redo = %q, want hello", m.editor.text())
	}
	undo()
	typ("hi")
	redo()
	if m.editor.text() != "hi" {
		t.Fatalf("redo after new edit must be a no-op, got %q", m.editor.text())
	}

	// Moving the cursor ends the typing group, so the next run is a new step.
	typ("!")
	key(tea.KeyLeft, false)
	typ("?")
	if m.editor.text() != "hi?!" {
		t.Fatalf("text after move+type = %q", m.editor.text())
	}
	undo()
	if m.editor.text() != "hi!" {
		t.Fatalf("undo second typing run = %q, want hi!", m.editor.text())
	}
	undo()
	if m.editor.text() != "hi" {
		t.Fatalf("undo first typing run = %q, want hi", m.editor.text())
	}

	// Newline, backspace, delete, kill and yank are each their own undo step.
	m.editor.setText("abc")
	key(tea.KeyEnter, true) // Shift+Enter inserts a newline
	if len(m.editor.lines) != 2 {
		t.Fatalf("newline lines=%q", m.editor.lines)
	}
	undo()
	if m.editor.text() != "abc" || len(m.editor.lines) != 1 {
		t.Fatalf("undo newline lines=%q", m.editor.lines)
	}
	key(tea.KeyBackspace, false)
	if m.editor.text() != "ab" {
		t.Fatalf("backspace = %q", m.editor.text())
	}
	undo()
	if m.editor.text() != "abc" {
		t.Fatalf("undo backspace = %q", m.editor.text())
	}
	key(tea.KeyHome, false)
	key(tea.KeyDelete, false)
	if m.editor.text() != "bc" {
		t.Fatalf("delete = %q", m.editor.text())
	}
	undo()
	if m.editor.text() != "abc" {
		t.Fatalf("undo delete = %q", m.editor.text())
	}
	key(tea.KeyCtrlE, false)
	key(tea.KeyCtrlW, false)
	if m.editor.text() != "" {
		t.Fatalf("ctrl+w = %q", m.editor.text())
	}
	undo()
	if m.editor.text() != "abc" {
		t.Fatalf("undo ctrl+w = %q", m.editor.text())
	}
	key(tea.KeyCtrlA, false)
	key(tea.KeyCtrlK, false)
	if m.editor.text() != "" {
		t.Fatalf("ctrl+k = %q", m.editor.text())
	}
	key(tea.KeyCtrlY, false)
	if m.editor.text() != "abc" {
		t.Fatalf("ctrl+y = %q", m.editor.text())
	}
	undo()
	if m.editor.text() != "" {
		t.Fatalf("undo yank = %q", m.editor.text())
	}
	undo()
	if m.editor.text() != "abc" {
		t.Fatalf("undo ctrl+k = %q", m.editor.text())
	}

	// Undo restores the cursor position too.
	m.editor.setText("line one\nline two")
	m.editor.curLine = 1
	m.editor.curCol = 4
	key(tea.KeyCtrlU, false) // removes "line", cursor to col 0
	undo()
	if m.editor.curLine != 1 || m.editor.curCol != 4 || m.editor.lines[1] != "line two" {
		t.Fatalf("undo cursor = line %d col %d lines %q", m.editor.curLine, m.editor.curCol, m.editor.lines)
	}

	// Empty stack is a no-op; setText resets history.
	m.editor.setText("fresh")
	undo()
	if m.editor.text() != "fresh" {
		t.Fatalf("undo after setText changed text to %q", m.editor.text())
	}
	redo()
	if m.editor.text() != "fresh" {
		t.Fatalf("redo after setText changed text to %q", m.editor.text())
	}
}

func TestEditorUndoRedoCSIKeys(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width = 100
	m.diffCur = 1
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("draft")})
	m = nm.(model)
	// Ctrl+Z decoded from CSI-u ("122;5u") undoes.
	nm, _ = m.Update(fakeUnknownCSI("\x1b[122;5u"))
	m = nm.(model)
	if m.editor.text() != "" {
		t.Fatalf("ctrl+z CSI-u text = %q, want empty", m.editor.text())
	}
	// Ctrl+Shift+Z decoded from CSI-u ("122;6u") redoes.
	nm, _ = m.Update(fakeUnknownCSI("\x1b[122;6u"))
	m = nm.(model)
	if m.editor.text() != "draft" {
		t.Fatalf("ctrl+shift+z CSI-u text = %q, want draft", m.editor.text())
	}
}

func TestEditorUndoBoundaryAfterConfirmCancel(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width = 100
	m.diffCur = 1
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("hello")})
	m = nm.(model)
	// Esc on a dirty editor arms discard confirmation; the next key cancels it
	// without editing and must end the typing group.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if !m.editor.confirmDiscard {
		t.Fatal("first Esc should arm confirmDiscard")
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("x")})
	m = nm.(model)
	if m.editor.text() != "hello" {
		t.Fatalf("cancel key must not edit: %q", m.editor.text())
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("world")})
	m = nm.(model)
	// One undo removes "world" only; another removes "hello".
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlZ})
	m = nm.(model)
	if m.editor.text() != "hello" {
		t.Fatalf("undo after confirm cancel = %q, want hello", m.editor.text())
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlZ})
	m = nm.(model)
	if m.editor.text() != "" {
		t.Fatalf("second undo = %q, want empty", m.editor.text())
	}
}

func TestEditorUndoEmptyStackEndsTypingGroup(t *testing.T) {
	e := commentEditor{open: true, lines: []string{""}}
	e.insertRunes([]rune("abc"))
	// Redo on an empty redo stack is a no-op but must close the typing run.
	e.redo()
	e.insertRunes([]rune("xy"))
	if len(e.undoStack) != 2 {
		t.Fatalf("undo stack after empty redo + typing = %d, want 2", len(e.undoStack))
	}
	e.undo()
	if e.text() != "abc" {
		t.Fatalf("undo should remove only the post-redo run, got %q", e.text())
	}
	// Undo on an empty undo stack is also a no-op that closes the run.
	e.undo()
	e.insertRunes([]rune("q"))
	if len(e.undoStack) != 1 {
		t.Fatalf("undo stack after empty undo + typing = %d, want 1", len(e.undoStack))
	}
	e.undo()
	if e.text() != "" {
		t.Fatalf("undo after empty undo = %q, want empty", e.text())
	}
}

func TestEditorUndoLimitAndDirty(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width = 100
	m.diffCur = 1
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	e := &m.editor
	// Typing into the empty editor and undoing returns to the original text,
	// so the editor is no longer dirty.
	e.insertRunes([]rune("a"))
	if !e.dirty() {
		t.Fatal("editor should be dirty after typing")
	}
	e.undo()
	if e.dirty() || e.text() != "" {
		t.Fatalf("undo to original should clear dirty: text=%q dirty=%v", e.text(), e.dirty())
	}
	// Each edit records its own snapshot; the stack is capped at
	// editorUndoLimit entries, dropping the oldest snapshots.
	e.setText("base")
	for i := 0; i < editorUndoLimit+20; i++ {
		e.insertRunes([]rune{'x'})
		e.endTyping()
	}
	if len(e.undoStack) != editorUndoLimit {
		t.Fatalf("undo stack len = %d, want %d", len(e.undoStack), editorUndoLimit)
	}
	for i := 0; i < editorUndoLimit; i++ {
		e.undo()
	}
	if len(e.undoStack) != 0 {
		t.Fatalf("undo stack not drained: %d", len(e.undoStack))
	}
	want := "base" + strings.Repeat("x", 20)
	if e.text() != want {
		t.Fatalf("oldest retained text = %q, want %q", e.text(), want)
	}
	// A further undo is a no-op.
	e.undo()
	if e.text() != want {
		t.Fatalf("extra undo changed text to %q", e.text())
	}
}

func TestEditorGrowsWithTextAndKeepsFrameHeight(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width, m.height = 60, 24 // body = 20
	m.diffCur = 1
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	minH := m.editorHeight()
	if minH != 3 {
		t.Fatalf("empty editor height = %d, want 3 (top+input+bottom)", minH)
	}
	// Type several lines separated by Shift+Enter; the box grows and stays
	// within the terminal frame.
	for i := 0; i < 5; i++ {
		nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("line")})
		m = nm.(model)
		nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter, Alt: true})
		m = nm.(model)
	}
	if got := m.editorHeight(); got <= minH {
		t.Fatalf("editor did not grow: height %d (was %d)", got, minH)
	}
	if got := len(strings.Split(m.viewDiff(), "\n")); got != m.height {
		t.Fatalf("frame height = %d, want %d", got, m.height)
	}
	// A long pasted line wraps instead of being clipped away.
	long := strings.Repeat("abcdefghij", 20)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(long), Paste: true})
	m = nm.(model)
	if !strings.Contains(m.editor.text(), long) {
		t.Fatal("pasted long text was not stored whole")
	}
	rows := wrapEditorRows(m.editor.lines, m.editorContentWidth())
	found := false
	for _, r := range rows {
		if r.end-r.start >= 1 {
			found = true
		}
	}
	if !found || m.editorHeight() < 3 {
		t.Fatalf("wrapped rows = %+v height=%d", rows, m.editorHeight())
	}
	if got := len(strings.Split(m.viewDiff(), "\n")); got != m.height {
		t.Fatalf("frame height after paste = %d, want %d", got, m.height)
	}
}

func TestCommentResolveAndDelete(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.setComment(0, 2, "TWO", "fix me")
	m.rebuildDiffDisplay()
	m.diffCur = 3
	// x marks the comment resolved.
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	m = nm.(model)
	c, ok := m.commentFor(0, 2)
	if !ok || !c.Resolved {
		t.Fatalf("comment should be resolved: %+v ok=%v", c, ok)
	}
	if m.notice != "" {
		t.Fatalf("resolve should not add a notice, got %q", m.notice)
	}
	view := m.viewDiff()
	plain := stripANSI(view)
	if plain == "" {
		t.Fatal("empty view")
	}
	// A resolved comment defaults to folded: no card row, highlighted code line.
	if !m.commentFolded(c) {
		t.Fatal("resolved comment should default to folded")
	}
	if strings.Contains(plain, "new 2") || strings.Contains(plain, "fix me") {
		t.Fatalf("resolved comment should be folded by default:\n%s", plain)
	}
	m.diffCur = 1 // move the cursor off the commented line
	if !strings.Contains(m.viewDiff(), "\x1b[48;5;"+m.theme.CommentLine+"m") {
		t.Fatal("folded comment should highlight its code line")
	}
	// Unfold manually to verify the resolved card styling.
	if m.foldedComments == nil {
		m.foldedComments = map[string]bool{}
	}
	m.foldedComments[foldKey(m.diffPath, c.ID)] = false
	m.rebuildDiffDisplay()
	plain = stripANSI(m.viewDiff())
	if !strings.Contains(plain, "✓ resolved") || !strings.Contains(plain, "new 2") {
		t.Fatalf("unfolded resolved card missing resolved header:\n%s", plain)
	}
	// Export skips resolved comments: nothing left to export.
	if _, ok := m.exportText(); ok {
		t.Fatal("resolved-only range should have nothing to export")
	}
	// Reopen with x.
	m.diffCur = 3
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	m = nm.(model)
	if c, _ := m.commentFor(0, 2); c.Resolved {
		t.Fatal("second x should reopen the comment")
	}
	// Edit preserves resolved state.
	m.toggleCommentResolved()
	m.setComment(0, 2, "TWO", "edited while resolved")
	if c, _ := m.commentFor(0, 2); !c.Resolved || c.RootText() != "edited while resolved" {
		t.Fatalf("edit lost resolved state: %+v", c)
	}
	// d arms the delete confirmation; a second d deletes the comment.
	m.rebuildDiffDisplay()
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = nm.(model)
	if _, ok := m.commentFor(0, 2); !ok {
		t.Fatal("first d must not delete the comment")
	}
	if m.pendingConfirm != confirmDeleteComment {
		t.Fatalf("pendingConfirm = %v, want confirmDeleteComment", m.pendingConfirm)
	}
	if !strings.Contains(stripANSI(m.View()), "delete comment?") {
		t.Fatalf("status bar should show the delete confirmation prompt:\n%s", stripANSI(m.View()))
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = nm.(model)
	if _, ok := m.commentFor(0, 2); ok {
		t.Fatal("second d should delete the comment")
	}
	if m.pendingConfirm != confirmNone {
		t.Fatalf("pendingConfirm = %v after delete", m.pendingConfirm)
	}
	if m.commentCount() != 0 {
		t.Fatalf("commentCount = %d, want 0", m.commentCount())
	}
	if m.notice != "" {
		t.Fatalf("delete should not add a notice, got %q", m.notice)
	}
}

func TestExportSkipsResolvedAndReportsCount(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	var buf bytes.Buffer
	m.clipOut = &buf
	m.commentsDir = filepath.Join(t.TempDir(), "diffwalk")
	m.setComment(0, 2, "TWO", "still open")
	m.setComment(1, 1, "one", "already done")
	c1, _ := m.commentFor(0, 2)
	_ = c1
	// Resolve the second comment.
	m.diffCur = 1
	m.toggleCommentResolved()
	m.rebuildDiffDisplay()
	text, ok := m.exportText()
	if !ok {
		t.Fatal("one unresolved comment should still export")
	}
	if !strings.Contains(text, "still open") || strings.Contains(text, "already done") {
		t.Fatalf("export should only include unresolved comments:\n%s", text)
	}
	if !strings.Contains(text, "comments: 1") {
		t.Fatalf("export header count wrong:\n%s", text)
	}
	m.exportComments()
	if !strings.Contains(m.notice, "exported 1 comment") || !strings.Contains(m.notice, "1 resolved skipped") {
		t.Fatalf("notice = %q", m.notice)
	}
	// A resolved-only range refuses to export and keeps the clipboard untouched.
	buf.Reset()
	m.diffCur = 3
	m.toggleCommentResolved()
	m.exportComments()
	if buf.Len() != 0 {
		t.Fatal("resolved-only export must not write the clipboard")
	}
	if !strings.Contains(m.notice, "no open comments") {
		t.Fatalf("notice = %q", m.notice)
	}
}

func TestResolvedCommentPersistsAcrossReload(t *testing.T) {
	repo, m := newModelRepo(t)
	m.store = NewReviewStore(repo)
	m.repo = repo
	m.base = m.base.Resolved(repo)
	m.head = m.head.Resolved(repo)
	m.cur = pageDiff
	m.diffPath = "a.txt"
	m.applyDiffLoaded(unifiedLines(), "")
	m.diffCur = 3
	m.setComment(0, 2, "TWO", "resolve me")
	if _, ok := m.toggleCommentResolved(); !ok {
		t.Fatal("toggleCommentResolved found no comment")
	}
	m2, err := New(repo, "HEAD", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	c, ok := onlyComment(m2, "a.txt")
	if !ok || !c.Resolved || c.RootText() != "resolve me" {
		t.Fatalf("resolved state not restored: %+v ok=%v", c, ok)
	}
	if c := m2.rangeCommentCounts(); c.Open != 0 || c.Total() != 1 || c.Resolved != 1 {
		t.Fatalf("counts after reload: %+v", c)
	}
}

func TestCommentsFoldAllAndResolvedDefaultFolded(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width = 60
	m.setComment(0, 2, "TWO", "first note")
	m.setComment(1, 1, "one", "resolved note")
	// Mark the line-1 comment resolved: it must fold by default.
	m.diffCur = 1
	if _, ok := m.toggleCommentResolved(); !ok {
		t.Fatal("resolved toggle failed")
	}
	m.rebuildDiffDisplay()
	foldedCodeRows := func() int {
		n := 0
		for _, d := range m.diffDisplay {
			if !d.isComment && d.foldedComment {
				n++
			}
		}
		return n
	}
	commentCardRows := func() int {
		n := 0
		for _, d := range m.diffDisplay {
			if d.isComment {
				n++
			}
		}
		return n
	}
	if foldedCodeRows() != 1 || commentCardRows() == 0 {
		t.Fatalf("resolved comment folded (rows %d), unresolved card shown (rows %d)", foldedCodeRows(), commentCardRows())
	}
	// z with any comment open folds all comments in the file.
	m.diffCur = 3
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'z'}})
	m = nm.(model)
	c, _ := m.commentFor(0, 2)
	c2, _ := m.commentFor(1, 1)
	if foldedCodeRows() != 2 || commentCardRows() != 0 {
		t.Fatalf("z should fold every comment: folded rows=%d card rows=%d", foldedCodeRows(), commentCardRows())
	}
	if m.notice != "" {
		t.Fatalf("fold all should not add a notice, got %q", m.notice)
	}
	// z again unfolds all.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'z'}})
	m = nm.(model)
	if foldedCodeRows() != 0 || commentCardRows() == 0 {
		t.Fatalf("second z should unfold every comment: folded rows=%d card rows=%d", foldedCodeRows(), commentCardRows())
	}
	if m.notice != "" {
		t.Fatalf("unfold all should not add a notice, got %q", m.notice)
	}
	// Double-clicking one card toggles only that comment.
	var cardDisp int = -1
	for i, d := range m.diffDisplay {
		if d.isComment && d.codeIdx == 3 {
			cardDisp = i
			break
		}
	}
	if cardDisp < 0 {
		t.Fatal("card for line 3 not found")
	}
	y := 2 + cardDisp
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 2, Y: y})
	m = nm.(model)
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 2, Y: y})
	m = nm.(model)
	foldedCount := foldedCodeRows()
	if foldedCount != 1 {
		t.Fatalf("double-click should fold only one card, folded=%d", foldedCount)
	}
	if !m.commentFolded(c) {
		t.Fatal("clicked card should be folded")
	}
	if m.commentFolded(c2) {
		t.Fatal("other card should stay unfolded")
	}
}

func TestBoxesAlignWithPageEdges(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width = 60
	m.diffCur = 1
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	var a []string
	for _, ln := range strings.Split(m.viewDiff(), "\n") {
		p := stripANSI(ln)
		if strings.HasPrefix(p, "╭") || strings.HasPrefix(p, "│") || strings.HasPrefix(p, "╰") {
			a = append(a, ln)
		}
	}
	if len(a) == 0 || !strings.HasPrefix(stripANSI(a[0]), "╭") {
		t.Fatalf("editor top border must start at column 0: %q", a)
	}
	if w := plainWidth(a[0]); w != m.width {
		t.Fatalf("editor width = %d, want terminal width %d", w, m.width)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	m.setComment(0, 2, "TWO", "note")
	m.rebuildDiffDisplay()
	out := m.viewDiff()
	for _, ln := range strings.Split(out, "\n") {
		p := stripANSI(ln)
		if strings.HasPrefix(p, "╭") || strings.HasPrefix(p, "│") || strings.HasPrefix(p, "╰") {
			if plainWidth(ln) != m.width {
				t.Fatalf("card row width = %d, want terminal width %d: %q", plainWidth(ln), m.width, p)
			}
			if strings.HasPrefix(p, " ") {
				t.Fatalf("card row is indented: %q", p)
			}
		}
	}
}

func TestDoubleClickOnCommentedLineTogglesFold(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width = 60
	m.setComment(0, 2, "TWO", "note")
	m.rebuildDiffDisplay()
	// Fold it first so there is no card row to click.
	c, _ := m.commentFor(0, 2)
	m.foldedComments = map[string]bool{foldKey(m.diffPath, c.ID): true}
	m.rebuildDiffDisplay()
	pos := m.diffCodePos[3]
	y := 2 + pos
	nm, _ := m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 5, Y: y})
	m = nm.(model)
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 5, Y: y})
	m = nm.(model)
	if m.editor.open {
		t.Fatal("double-clicking a commented line must not open the editor")
	}
	if m.commentFolded(c) {
		t.Fatal("double-clicking a folded commented line should unfold it")
	}
	// Double-click the same line again folds it back.
	m.listClick.reset()
	pos = m.diffCodePos[3]
	y = 2 + pos
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 5, Y: y})
	m = nm.(model)
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 5, Y: y})
	m = nm.(model)
	if !m.commentFolded(c) {
		t.Fatal("second double-click should fold the comment again")
	}
	// `m` still edits an existing comment.
	m.diffCur = 3
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	if !m.editor.open || m.editor.text() != "note" {
		t.Fatalf("m should open the existing comment: open=%v text=%q", m.editor.open, m.editor.text())
	}
}

// sideRow builds one delta side-by-side row at width 40 (mid separator at
// column 20), matching the layout TestParseDiffMetaSideBySide uses.
func sideRow(oldTxt, newTxt, left, right string) string {
	mid := 20
	leftW := mid - 6
	l := left
	if len(l) < leftW {
		l += strings.Repeat(" ", leftW-len(l))
	}
	if len(l) > leftW {
		l = l[:leftW]
	}
	r := right
	pad4 := func(s string) string {
		for len(s) < 4 {
			s = " " + s
		}
		return s
	}
	return "│" + pad4(oldTxt) + "│" + l + "│" + pad4(newTxt) + "│" + r
}

func wrappedSideBySideLines() []string {
	return []string{
		"@@ -1,2 +1,2 @@",
		sideRow("1", "1", "a", "a"),
		sideRow("", "2", "", "first"),
		sideRow("", "", "", "second"),
		sideRow("", "", "", "third"),
	}
}

func TestWrappedCommentCardAppearsOnce(t *testing.T) {
	lines := wrappedSideBySideLines()
	m := diffModelWithLines(t, lines)
	m.width = 41 // diffWidth = 40, side-by-side mid = 20
	m.height = 30
	m.applyDiffLoaded(lines, "")
	// The added line 2 spans meta rows 2..4 (numbered + 2 continuations).
	for _, i := range []int{2, 3, 4} {
		if !m.diffMeta[i].commentable || m.diffMeta[i].new != 2 {
			t.Fatalf("row %d meta = %+v, want commentable new=2", i, m.diffMeta[i])
		}
	}
	if m.diffMeta[2].groupEnd || m.diffMeta[3].groupEnd || !m.diffMeta[4].groupEnd {
		t.Fatalf("groupEnd = [%v %v %v], want [false false true]",
			m.diffMeta[2].groupEnd, m.diffMeta[3].groupEnd, m.diffMeta[4].groupEnd)
	}
	m.setComment(0, 2, "first", "wrapped note")
	m.rebuildDiffDisplay()
	headers := 0
	headerRow := -1
	for i, d := range m.diffDisplay {
		if d.isComment && d.cardRow == 0 {
			headers++
			headerRow = i
		}
	}
	if headers != 1 {
		t.Fatalf("card headers = %d, want 1", headers)
	}
	// The single card sits directly after the group's last display row.
	if headerRow != 5 {
		t.Fatalf("card header display row = %d, want 5 (after group rows 2..4)", headerRow)
	}
	// Selection highlights the whole wrapped group when the cursor is on any
	// of its rows.
	m.diffCur = 2
	if !m.sameCommentLine(2, 4) || !m.sameCommentLine(4, 2) || m.sameCommentLine(2, 1) {
		t.Fatalf("sameCommentLine wrong for wrapped group")
	}
	// Fold the comment: every row of the group carries the folded comment
	// highlight.
	m.diffCur = 1
	wc, _ := m.commentFor(0, 2)
	m.foldedComments = map[string]bool{foldKey(m.diffPath, wc.ID): true}
	m.rebuildDiffDisplay()
	out := m.viewDiff()
	bg := "\x1b[48;5;" + m.theme.CommentLine + "m"
	plainLines := strings.Split(out, "\n")
	highlighted := 0
	for _, ln := range plainLines {
		if strings.Contains(ln, bg) && strings.HasPrefix(stripANSI(ln), "│") {
			highlighted++
		}
	}
	if highlighted != 3 {
		t.Fatalf("folded comment highlighted %d rows, want 3 (whole wrapped group):\n%s", highlighted, stripANSI(out))
	}
	// Comment actions from a continuation row act on the same comment.
	m.diffCur = 4
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	m = nm.(model)
	if c, ok := m.commentFor(0, 2); !ok || !c.Resolved {
		t.Fatalf("x on continuation row: comment = %+v ok=%v, want resolved", c, ok)
	}
	m.diffCur = 3
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	if !m.editor.open || m.editor.old != 0 || m.editor.new != 2 {
		t.Fatalf("m on continuation row opened editor old=%d new=%d open=%v", m.editor.old, m.editor.new, m.editor.open)
	}
}

// TestWrappedGroupIsOneLogicalCursorStep guards that keyboard movement and
// clicks treat a wrapped side-by-side line as one logical line: the cursor
// lands on the group's first row and j/k step over the whole group, while the
// selection highlight still covers every row of it.
func TestWrappedGroupIsOneLogicalCursorStep(t *testing.T) {
	lines := append(wrappedSideBySideLines(), sideRow("3", "3", "z", "z"))
	m := diffModelWithLines(t, lines)
	m.width = 41
	m.height = 30
	m.applyDiffLoaded(lines, "")
	if got := m.logicalLine(4); got != 2 {
		t.Fatalf("logicalLine(4) = %d, want 2", got)
	}
	if got := m.logicalLine(2); got != 2 {
		t.Fatalf("logicalLine(2) = %d, want 2", got)
	}
	m.diffCur = 1
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	m = nm.(model)
	if m.diffCur != 2 {
		t.Fatalf("j onto wrapped line cursor = %d, want 2", m.diffCur)
	}
	// The highlight covers the full group.
	if !m.sameCommentLine(2, m.diffCur) || !m.sameCommentLine(3, m.diffCur) || !m.sameCommentLine(4, m.diffCur) {
		t.Fatal("cursor on wrapped line should highlight the whole group")
	}
	// j again skips the continuation rows and lands on the next logical line.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	m = nm.(model)
	if m.diffCur != 5 {
		t.Fatalf("j off wrapped line cursor = %d, want 5", m.diffCur)
	}
	// k returns to the group start, not a continuation row.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'k'}})
	m = nm.(model)
	if m.diffCur != 2 {
		t.Fatalf("k back onto wrapped line cursor = %d, want 2", m.diffCur)
	}
	// Clicking a continuation row normalizes the cursor to the group start.
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 5, Y: 2 + 3})
	m = nm.(model)
	if m.diffCur != 2 {
		t.Fatalf("click on continuation row cursor = %d, want 2", m.diffCur)
	}
}

// TestCommentCardHoverUsesCommentHoverBg verifies an expanded comment card
// brightens with the comment-specific hover background instead of the generic
// row HoverBg.
func TestCommentCardHoverUsesCommentHoverBg(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width = 60
	m.setComment(0, 2, "TWO", "hover card")
	m.rebuildDiffDisplay()
	// Find the display index of the card body row.
	cardIdx := -1
	for i, d := range m.diffDisplay {
		if d.isComment && d.cardRow == 1 {
			cardIdx = i
			break
		}
	}
	if cardIdx < 0 {
		t.Fatal("card body row not found")
	}
	m.hoverRow = cardIdx + 1
	out := m.viewDiff()
	if !strings.Contains(out, bgc(m.theme.CommentHoverBg, "")) && !strings.Contains(out, "\x1b[48;2;33;38;45m") {
		t.Fatalf("hovered card should use CommentHoverBg (#21262d): %q", out)
	}
	if !strings.Contains(out, "hover card") {
		t.Fatal("card text missing")
	}
}

// TestEditorCursorUsesCommentCursorColours verifies the block cursor inside
// the inline editor uses the comment cursor pair rather than SelBg/Accent.
func TestEditorCursorUsesCommentCursorColours(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width = 60
	m.diffCur = 3 // TWO
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	m = nm.(model)
	out := m.viewDiff()
	if !strings.Contains(out, "\x1b[48;2;31;111;235m") {
		t.Fatalf("editor cursor missing CommentCursorBg (#1f6feb): %q", out)
	}
	if !strings.Contains(out, "\x1b[38;2;255;255;255m") {
		t.Fatalf("editor cursor missing CommentCursorFg (#ffffff): %q", out)
	}
}

// TestEditorInlineBelowHeadLine verifies the editor renders directly below
// the edited code line, not docked at the bottom of the page.
func TestEditorInlineBelowHeadLine(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width = 60
	m.height = 30
	m.diffCur = 1 // code line 1 ("one"), display row 1
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	lines := strings.Split(stripANSI(m.viewDiff()), "\n")
	// Body starts after header + rule (2 lines). Code line 1 is body row 1,
	// so the editor top border must be body row 2 (screen line 4).
	body := lines[2:]
	if !strings.Contains(body[1], "one") {
		t.Fatalf("head code line not at expected body row: %q", body[1])
	}
	if !strings.Contains(body[2], "new 1") {
		t.Fatalf("editor should start right below the head line:\n%s", strings.Join(body, "\n"))
	}
	// The bottom border of the editor is followed by the next code line, not
	// the page footer; the last body row is empty padding.
	if strings.Contains(strings.Join(body[len(body)-3:], "\n"), "new 1") {
		t.Fatal("editor must not be docked at the bottom")
	}
}

// TestEditorReplacesExistingCardAndRestoresOnCancel verifies editing an
// existing comment shows only the editor (no duplicate card) and cancelling
// brings the original card back.
func TestEditorReplacesExistingCardAndRestoresOnCancel(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width = 60
	m.height = 30
	m.setComment(0, 2, "TWO", "original note")
	m.rebuildDiffDisplay()
	m.diffCur = 3
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	out := stripANSI(m.viewDiff())
	if got := strings.Count(out, "new 2"); got != 1 {
		t.Fatalf("editing should show only the editor header once, got %d:\n%s", got, out)
	}
	if !strings.Contains(out, "original note") {
		t.Fatalf("editor should be prefilled with the comment text:\n%s", out)
	}
	// Cancel without edits closes directly and restores the card.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	out = stripANSI(m.viewDiff())
	if strings.Contains(out, "new 1") {
		t.Fatal("editor should close on esc")
	}
	if !strings.Contains(out, "new 2") || !strings.Contains(out, "original note") {
		t.Fatalf("card should be restored after cancel:\n%s", out)
	}
}

// TestEditorCancelDiscardRestoresCard verifies a dirty discard also restores
// the original card.
func TestEditorCancelDiscardRestoresCard(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width = 60
	m.height = 30
	m.setComment(0, 2, "TWO", "keep me")
	m.rebuildDiffDisplay()
	m.diffCur = 3
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(" changed")})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if !m.editor.confirmDiscard {
		t.Fatal("dirty esc should arm discard confirmation")
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.editor.open {
		t.Fatal("second esc should close editor")
	}
	out := stripANSI(m.viewDiff())
	if !strings.Contains(out, "new 2") || !strings.Contains(out, "keep me") {
		t.Fatalf("original card should be restored after discard:\n%s", out)
	}
}

// TestInlineEditorVisibleWithCursor verifies the viewport keeps the edited
// code line and the editor cursor visible when the line is near the bottom.
func TestInlineEditorVisibleWithCursor(t *testing.T) {
	lines := []string{"@@ -1,12 +1,12 @@"}
	for i := 1; i <= 12; i++ {
		lines = append(lines, "  "+itoa(i)+" ⋮ "+itoa(i)+" │line "+itoa(i))
	}
	m := diffModelWithLines(t, lines)
	m.width = 80
	m.height = 14 // body = (14 - 4) = 10 rows
	m.diffCur = len(lines) - 1
	m.ensureDiffCursorVisible(m.diffVisibleRows())
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	plain := stripANSI(m.viewDiff())
	if !strings.Contains(plain, "new 1") {
		t.Fatalf("inline editor not visible:\n%s", plain)
	}
	// The edited code line must remain visible too.
	if !strings.Contains(plain, "line 12") {
		t.Fatalf("edited code line scrolled away:\n%s", plain)
	}
}

// TestInlineEditorOnceOnWrappedGroup verifies a wrapped side-by-side code
// line gets the editor once, below the group's last row.
func TestInlineEditorOnceOnWrappedGroup(t *testing.T) {
	lines := wrappedSideBySideLines()
	m := diffModelWithLines(t, lines)
	m.width = 41 // diffWidth = 40, side-by-side mid = 20
	m.height = 30
	m.applyDiffLoaded(lines, "")
	// The added line 2 spans meta rows 2..4 (numbered + 2 continuations).
	m.diffCur = 2
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	if !m.editor.open {
		t.Fatal("editor did not open on wrapped line")
	}
	edRows := 0
	firstEditor := -1
	for i, d := range m.diffDisplay {
		if d.isEditor {
			edRows++
			if firstEditor < 0 {
				firstEditor = i
			}
		}
	}
	if edRows != m.editorHeight() || edRows == 0 {
		t.Fatalf("editor display rows = %d, want editorHeight %d", edRows, m.editorHeight())
	}
	// Editor rows follow the group's last row (display row 4).
	if firstEditor != 5 {
		t.Fatalf("first editor row = %d, want 5 (after group rows 2..4)", firstEditor)
	}
	out := stripANSI(m.viewDiff())
	if got := strings.Count(out, "new 2"); got != 1 {
		t.Fatalf("editor header count = %d, want 1:\n%s", got, out)
	}
}

// TestEditorGrowsInlineAndKeepsFrameHeight verifies the inline editor grows
// with its content up to the cap while the frame height stays fixed.
func TestEditorGrowsInlineAndKeepsFrameHeight(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width, m.height = 60, 24
	m.diffCur = 1
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	minH := m.editorHeight()
	if minH != 3 {
		t.Fatalf("empty editor height = %d, want 3", minH)
	}
	for i := 0; i < 5; i++ {
		nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("line")})
		m = nm.(model)
		nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter, Alt: true})
		m = nm.(model)
	}
	if got := m.editorHeight(); got <= minH {
		t.Fatalf("inline editor did not grow: height %d (was %d)", got, minH)
	}
	if got := len(strings.Split(m.viewDiff(), "\n")); got != m.height {
		t.Fatalf("frame height = %d, want %d", got, m.height)
	}
	// Editor rows in the display list match its current height.
	edRows := 0
	for _, d := range m.diffDisplay {
		if d.isEditor {
			edRows++
		}
	}
	if edRows != m.editorHeight() {
		t.Fatalf("display editor rows = %d, want %d", edRows, m.editorHeight())
	}
	// The edited line stays visible above the editor.
	if plain := stripANSI(m.viewDiff()); !strings.Contains(plain, "new 1") {
		t.Fatalf("inline editor missing from view:\n%s", plain)
	}
}

// TestInlineEditorCursorVisibleOnWrappedLine verifies the viewport scrolls
// enough to keep the editor cursor visible when editing a wrapped line near
// the bottom of a short viewport (the editor box starts after the group's
// continuation rows, not immediately after the numbered row).
func TestInlineEditorCursorVisibleOnWrappedLine(t *testing.T) {
	lines := []string{"@@ -1,2 +1,2 @"}
	// A wrapped side-by-side group with continuation rows at display rows 2..4.
	wrapped := wrappedSideBySideLines()
	lines = append(lines, wrapped[1:]...)
	m := diffModelWithLines(t, lines)
	m.width = 41
	m.height = 12 // body = 8 rows, so the group (2..4) plus the 3-row editor just fits
	m.applyDiffLoaded(lines, "")
	m.diffCur = 2
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	if !m.editor.open {
		t.Fatal("editor did not open")
	}
	curAbs, ok := m.editorCursorAbsRow(m.editorHeight())
	if !ok {
		t.Fatal("editor cursor row not found")
	}
	if curAbs >= m.diffOff+m.diffVisibleRows() {
		t.Fatalf("editor cursor row %d below viewport [%d,%d)", curAbs, m.diffOff, m.diffOff+m.diffVisibleRows())
	}
	// The cursor's block must be rendered inside the visible frame.
	out := m.viewDiff()
	if !strings.Contains(out, "\x1b[48;2;31;111;235m") {
		t.Fatalf("editor cursor not rendered in visible frame:\n%s", stripANSI(out))
	}
}

// TestInlineEditorTinyBodyShowsInput verifies that when the body is too short
// for a full box (height 2), the editor still renders its input line instead
// of only borders.
func TestInlineEditorTinyBodyShowsInput(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width, m.height = 60, 6 // body = 6 - 4 = 2 rows
	m.diffCur = 1
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("hello")})
	m = nm.(model)
	out := stripANSI(m.viewDiff())
	if !strings.Contains(out, "hello") {
		t.Fatalf("tiny body editor should show its input text:\n%s", out)
	}
}
