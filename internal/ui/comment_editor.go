package ui

import (
	"strings"
	"unicode"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/comment"
)

// comment_editor.go holds the inline multi-line comment editor: the pure
// text-editing unit (commentEditor), its key handling, inline box geometry and
// the routing from the model's raw key messages.

// ---------- multi-line editor ----------

// commentEditor is the multi-line comment editor shown at the bottom of the
// diff page. It keeps logical lines plus a rune cursor; visual wrapping is
// computed from the editor's content width so the cursor can move by visual
// rows (Up/Down) and the box can grow with the comment.
type commentEditor struct {
	open     bool
	mode     editorMode // comment (root message) or reply (append to thread)
	replyTo  string     // comment id being replied to in editorReply mode
	path     string
	old, new int
	quote    string
	orig     string // cleaned text when the editor opened, for dirty detection
	lines    []string
	curLine  int
	curCol   int    // rune column in the current line
	off      int    // first visible visual row
	goalCol  int    // preferred screen column for vertical moves (-1 = none)
	kill     string // last killed text for Ctrl+Y

	// Reply-mode thread snapshot shown read-only above the input: the root
	// author for the box header, resolved state and resolver for the header
	// marker, and every message of the thread as captured when the editor
	// opened.
	rootAuthor string
	resolved   bool
	resolvedBy string
	history    []Message
	// histWrap caches the wrapped history rows for one content width so
	// repeated layout queries during a keystroke or render do not re-wrap the
	// whole thread snapshot. It is allocated when the reply editor opens and
	// recomputed whenever the width changes.
	histWrap *editorHistoryWrap

	// confirmDiscard marks the editor after Esc was pressed on modified text:
	// a second Esc discards the edit, any other key cancels the confirmation
	// and is consumed without reaching the editor.
	confirmDiscard bool
	// confirmQuit marks the editor after Ctrl+C was pressed on modified text:
	// a second Ctrl+C quits diffwalk, any other key cancels the confirmation
	// and keeps editing without reaching the editor.
	confirmQuit bool

	// Undo/redo history: snapshots of the text lines and cursor taken before
	// edits. Consecutive typing merges into one undo step (typingGroup);
	// undoStack is capped at editorUndoLimit entries.
	undoStack   []editorSnapshot
	redoStack   []editorSnapshot
	typingGroup bool

	// externalFile is the temp file currently open in $VISUAL/$EDITOR ("" when
	// no external editor run is pending). While it is set, key input is
	// ignored (the terminal is released to the external process; a key queued
	// before the done message must not edit the stale buffer).
	externalFile string
}

// editorUndoLimit bounds the undo history depth.
const editorUndoLimit = 200

// editorSnapshot is one saved editor state for undo/redo.
type editorSnapshot struct {
	lines           []string
	curLine, curCol int
}

func (e *commentEditor) snapshot() editorSnapshot {
	return editorSnapshot{lines: append([]string(nil), e.lines...), curLine: e.curLine, curCol: e.curCol}
}

func (e *commentEditor) restore(s editorSnapshot) {
	e.lines = append([]string(nil), s.lines...)
	if len(e.lines) == 0 {
		e.lines = []string{""}
	}
	e.curLine = clamp(s.curLine, 0, len(e.lines)-1)
	e.curCol = clamp(s.curCol, 0, utf8.RuneCountInString(e.lines[e.curLine]))
	e.goalCol = -1
}

// pushUndo records the current state before an edit. groupTyping marks edits
// that belong to the current typing run (merged into the previous snapshot
// when typingGroup is set); every other edit starts its own undo step. A new
// edit always clears the redo stack.
func (e *commentEditor) pushUndo(groupTyping bool) {
	if groupTyping && e.typingGroup {
		e.redoStack = e.redoStack[:0]
		return
	}
	e.undoStack = append(e.undoStack, e.snapshot())
	if len(e.undoStack) > editorUndoLimit {
		copy(e.undoStack, e.undoStack[len(e.undoStack)-editorUndoLimit:])
		e.undoStack = e.undoStack[:editorUndoLimit]
	}
	e.redoStack = e.redoStack[:0]
	e.typingGroup = groupTyping
}

// endTyping closes the current typing run so the next edit records its own
// undo step.
func (e *commentEditor) endTyping() { e.typingGroup = false }

// undo restores the previous snapshot and moves the current state to the
// redo stack. It is a no-op when the undo stack is empty.
func (e *commentEditor) undo() {
	e.endTyping()
	if len(e.undoStack) == 0 {
		return
	}
	e.redoStack = append(e.redoStack, e.snapshot())
	last := e.undoStack[len(e.undoStack)-1]
	e.undoStack = e.undoStack[:len(e.undoStack)-1]
	e.restore(last)
	e.typingGroup = false
}

// redo re-applies the most recently undone snapshot.
func (e *commentEditor) redo() {
	e.endTyping()
	if len(e.redoStack) == 0 {
		return
	}
	e.undoStack = append(e.undoStack, e.snapshot())
	if len(e.undoStack) > editorUndoLimit {
		copy(e.undoStack, e.undoStack[len(e.undoStack)-editorUndoLimit:])
		e.undoStack = e.undoStack[:editorUndoLimit]
	}
	top := e.redoStack[len(e.redoStack)-1]
	e.redoStack = e.redoStack[:len(e.redoStack)-1]
	e.restore(top)
	e.typingGroup = false
}

// editorHistoryWrap caches commentCardBodyRows for the reply editor's thread
// snapshot at one interior width.
type editorHistoryWrap struct {
	width int
	set   bool
	rows  []cardBodyRow
}

// editorMode distinguishes the comment editor (create/edit the root message)
// from the reply editor (append a message to an existing thread).
type editorMode int

const (
	editorComment editorMode = iota
	editorReply
)

func (e *commentEditor) text() string {
	return strings.Join(e.lines, "\n")
}

// cleanEditorInput normalises pasted/typed text for the editor: line endings
// become \n, tabs expand to spaces, and other control characters are dropped
// so they cannot corrupt the frame.
func cleanEditorInput(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == '\n':
			b.WriteRune(r)
		case r == '\t':
			b.WriteString("    ")
		case r < 0x20 || (r >= 0x7f && r < 0xa0):
			// drop control characters
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func (e *commentEditor) setText(s string) {
	s = cleanEditorInput(s)
	e.orig = s
	e.lines = strings.Split(s, "\n")
	if len(e.lines) == 0 {
		e.lines = []string{""}
	}
	// Place the cursor at the end of the prefilled text, where edits continue.
	e.curLine = len(e.lines) - 1
	e.curCol = utf8.RuneCountInString(e.lines[e.curLine])
	e.off = 0
	e.goalCol = -1
	e.kill = ""
	e.undoStack = nil
	e.redoStack = nil
	e.typingGroup = false
}

// dirty reports whether the editor text differs from the text it opened
// with. Whitespace-only differences are ignored: saving trims the body, so a
// trailing space cannot turn a same-text cancel into a discard confirmation.
func (e *commentEditor) dirty() bool {
	return strings.TrimSpace(e.text()) != strings.TrimSpace(e.orig)
}

// runeCol returns the current line as a rune slice.
func (e *commentEditor) runes() []rune { return []rune(e.lines[e.curLine]) }

// editorRow is one visual (wrapped) row of the editor text: a rune range
// [start, end) inside logical line `line`.
type editorRow struct {
	line       int
	start, end int
}

// runeWidth is the display width of one rune for editor wrapping.
func runeWidth(r rune) int {
	if r == '\t' {
		return 4
	}
	if r < 0x20 || (r >= 0x7f && r < 0xa0) {
		return 0
	}
	if isWide(r) {
		return 2
	}
	return 1
}

func runesWidth(rs []rune) int {
	w := 0
	for _, r := range rs {
		w += runeWidth(r)
	}
	return w
}

// wrapEditorRows lays logical lines out into visual rows of at most width
// columns. It wraps at the last space on the row when there is one (word
// wrap) and hard-wraps otherwise, preserving the author's own line breaks.
func wrapEditorRows(lines []string, width int) []editorRow {
	if width < 1 {
		width = 1
	}
	var out []editorRow
	for li, ln := range lines {
		rs := []rune(ln)
		if len(rs) == 0 {
			out = append(out, editorRow{line: li, start: 0, end: 0})
			continue
		}
		start, col, lastSpace := 0, 0, -1
		i := 0
		for i < len(rs) {
			rw := runeWidth(rs[i])
			if col+rw > width && i > start {
				breakAt := i
				if lastSpace >= start {
					breakAt = lastSpace + 1
				}
				out = append(out, editorRow{line: li, start: start, end: breakAt})
				start = breakAt
				col = 0
				lastSpace = -1
				for j := breakAt; j < i; j++ {
					col += runeWidth(rs[j])
					if rs[j] == ' ' {
						lastSpace = j
					}
				}
				continue
			}
			if rs[i] == ' ' {
				lastSpace = i
			}
			col += rw
			i++
		}
		out = append(out, editorRow{line: li, start: start, end: len(rs)})
	}
	if len(out) == 0 {
		out = append(out, editorRow{line: 0, start: 0, end: 0})
	}
	return out
}

// cursorVisualIndex returns the visual row index that shows (line, col). A
// cursor exactly on a soft-wrap boundary belongs to the start of the next row;
// a cursor at the end of the logical line stays on its last row.
func cursorVisualIndex(rows []editorRow, line, col int) int {
	last := -1
	for i, r := range rows {
		if r.line != line {
			continue
		}
		last = i
		if col < r.end || (r.start == r.end && col == r.start) {
			return i
		}
	}
	if last >= 0 {
		return last
	}
	return 0
}

// colAtDisplay returns the rune column within [start, end) closest to the
// desired screen column without splitting a wide rune.
func colAtDisplay(rs []rune, start, end, goal int) int {
	w := 0
	i := start
	for i < end {
		rw := runeWidth(rs[i])
		if w+rw > goal {
			break
		}
		w += rw
		i++
	}
	return i
}

// clipRunesWidth returns the longest prefix of rs fitting maxWidth columns.
func clipRunesWidth(rs []rune, maxWidth int) []rune {
	if maxWidth <= 0 {
		return nil
	}
	w := 0
	for i, r := range rs {
		rw := runeWidth(r)
		if w+rw > maxWidth {
			return rs[:i]
		}
		w += rw
	}
	return rs
}

// ensureVisible adjusts the visual scroll offset so the cursor row is inside
// the input area of inputRows rows.
func (e *commentEditor) ensureVisible(inputRows, width int) {
	if inputRows < 1 {
		inputRows = 1
	}
	rows := wrapEditorRows(e.lines, width)
	if len(rows) == 0 {
		e.off = 0
		return
	}
	cur := cursorVisualIndex(rows, e.curLine, e.curCol)
	if cur < e.off {
		e.off = cur
	}
	if cur >= e.off+inputRows {
		e.off = cur - inputRows + 1
	}
	e.off = clamp(e.off, 0, max(0, len(rows)-inputRows))
}

// handleKey applies one key message to the editor. It returns saved=true when
// the editor was closed by a save (including deleting via empty text), and
// cancelled=true when closed by Esc.
//
// Keymap (web-editor convention, matching GitHub's comment box, with
// Claude Code / readline editing keys):
//   - Enter saves; Shift+Enter inserts a newline (Ctrl+J inserts one too,
//     as a fallback where the terminal cannot report Shift+Enter distinctly)
//   - Esc cancels without saving
//   - Ctrl+S also saves, the same as Enter
//   - arrows / Home / End / Ctrl+A / Ctrl+E move; Up/Down follow wrapped rows
//   - Ctrl+Left/Right or Alt+Left/Right move by word
//   - Ctrl+W or Alt+Backspace deletes the previous word, Alt+Delete the next
//   - Ctrl+U / Ctrl+K kill to line start / end, Ctrl+Y yanks the last kill
//   - Ctrl+Z undoes the last edit (consecutive typing merges into one step);
//     Ctrl+Shift+Z redoes
func (e *commentEditor) handleKey(msg tea.KeyMsg, width int) (saved, cancelled bool) {
	switch msg.Type {
	case tea.KeyCtrlC:
		return false, false // handled by the caller as quit
	case tea.KeyEsc:
		e.open = false
		return false, true
	case tea.KeyCtrlS:
		e.open = false
		return true, false
	case tea.KeyCtrlZ:
		// Ctrl+Z undoes; Ctrl+Shift+Z (synthesized as Ctrl+Z with Alt, like
		// Shift+Enter) redoes.
		if msg.Alt {
			e.redo()
		} else {
			e.undo()
		}
	case tea.KeyCtrlJ:
		// Ctrl+J is LF; terminals without Shift+Enter reporting use it to
		// type a newline.
		e.insertNewline()
	case tea.KeyEnter:
		if msg.Alt || isShiftEnterMsg(msg) {
			e.insertNewline()
		} else {
			e.open = false
			return true, false
		}
	case tea.KeyBackspace:
		if msg.Alt {
			e.deleteWordBackward()
		} else {
			e.backspace()
		}
	case tea.KeyCtrlH:
		e.backspace()
	case tea.KeyDelete:
		if msg.Alt {
			e.deleteWordForward()
		} else {
			e.deleteForward()
		}
	case tea.KeyCtrlD:
		e.deleteForward()
	case tea.KeyCtrlW:
		e.deleteWordBackward()
	case tea.KeyCtrlU:
		e.killToLineStart()
	case tea.KeyCtrlK:
		e.killToLineEnd()
	case tea.KeyCtrlY:
		e.yank()
	case tea.KeyCtrlA, tea.KeyHome:
		e.curCol = 0
		e.endTyping()
	case tea.KeyCtrlE, tea.KeyEnd:
		e.curCol = utf8.RuneCountInString(e.lines[e.curLine])
		e.endTyping()
	case tea.KeyCtrlHome:
		e.curLine = 0
		e.curCol = 0
		e.endTyping()
	case tea.KeyCtrlEnd:
		e.curLine = len(e.lines) - 1
		e.curCol = utf8.RuneCountInString(e.lines[e.curLine])
		e.endTyping()
	case tea.KeyCtrlB:
		e.moveLeft()
	case tea.KeyCtrlF:
		e.moveRight()
	case tea.KeyLeft:
		if msg.Alt {
			e.moveWordLeft()
		} else {
			e.moveLeft()
		}
	case tea.KeyCtrlLeft:
		e.moveWordLeft()
	case tea.KeyRight:
		if msg.Alt {
			e.moveWordRight()
		} else {
			e.moveRight()
		}
	case tea.KeyCtrlRight:
		e.moveWordRight()
	case tea.KeyUp, tea.KeyCtrlP:
		e.moveVertical(-1, width)
	case tea.KeyDown, tea.KeyCtrlN:
		e.moveVertical(1, width)
	case tea.KeySpace:
		e.insertRunes([]rune{' '})
	case tea.KeyRunes:
		if msg.Alt && len(msg.Runes) == 1 {
			switch msg.Runes[0] {
			case 'b':
				e.moveWordLeft()
			case 'f':
				e.moveWordRight()
			case 'd':
				e.deleteWordForward()
			default:
				e.insertString(string(msg.Runes))
			}
		} else {
			e.insertString(string(msg.Runes))
		}
	}
	if e.open && !isVerticalEditorKey(msg.Type) {
		e.goalCol = -1
	}
	return false, false
}

func isVerticalEditorKey(t tea.KeyType) bool {
	switch t {
	case tea.KeyUp, tea.KeyDown, tea.KeyCtrlP, tea.KeyCtrlN:
		return true
	}
	return false
}

func (e *commentEditor) insertRunes(rs []rune) {
	if len(rs) == 0 {
		return
	}
	e.pushUndo(true)
	e.insertRunesRaw(rs)
}

func (e *commentEditor) insertRunesRaw(rs []rune) {
	if len(rs) == 0 {
		return
	}
	if e.curLine < 0 || e.curLine >= len(e.lines) {
		e.lines = []string{""}
		e.curLine, e.curCol = 0, 0
	}
	cur := e.runes()
	at := clamp(e.curCol, 0, len(cur))
	out := make([]rune, 0, len(cur)+len(rs))
	out = append(out, cur[:at]...)
	out = append(out, rs...)
	out = append(out, cur[at:]...)
	e.lines[e.curLine] = string(out)
	e.curCol = at + len(rs)
	e.goalCol = -1
}

func (e *commentEditor) insertNewline() {
	e.pushUndo(false)
	e.insertNewlineRaw()
}

func (e *commentEditor) insertNewlineRaw() {
	cur := e.runes()
	at := clamp(e.curCol, 0, len(cur))
	before := string(cur[:at])
	after := string(cur[at:])
	e.lines[e.curLine] = before
	tail := append([]string{after}, e.lines[e.curLine+1:]...)
	e.lines = append(e.lines[:e.curLine+1], tail...)
	e.curLine++
	e.curCol = 0
	e.goalCol = -1
}

func (e *commentEditor) insertString(s string) {
	s = cleanEditorInput(s)
	if s == "" {
		return
	}
	e.pushUndo(true)
	e.insertStringRaw(s)
}

func (e *commentEditor) insertStringRaw(s string) {
	for i, part := range strings.Split(s, "\n") {
		if i > 0 {
			e.insertNewlineRaw()
		}
		if part != "" {
			e.insertRunesRaw([]rune(part))
		}
	}
}

func (e *commentEditor) backspace() {
	if e.curCol == 0 && e.curLine == 0 {
		return
	}
	e.pushUndo(false)
	e.backspaceRaw()
}

func (e *commentEditor) backspaceRaw() {
	if e.curCol > 0 {
		cur := e.runes()
		at := clamp(e.curCol, 0, len(cur))
		out := append(append([]rune{}, cur[:at-1]...), cur[at:]...)
		e.lines[e.curLine] = string(out)
		e.curCol--
		e.goalCol = -1
		return
	}
	if e.curLine > 0 {
		prev := e.lines[e.curLine-1]
		e.curCol = utf8.RuneCountInString(prev)
		e.lines[e.curLine-1] = prev + e.lines[e.curLine]
		e.lines = append(e.lines[:e.curLine], e.lines[e.curLine+1:]...)
		e.curLine--
		e.goalCol = -1
	}
}

func (e *commentEditor) deleteForward() {
	cur := e.runes()
	if e.curCol >= len(cur) && e.curLine >= len(e.lines)-1 {
		return
	}
	e.pushUndo(false)
	e.deleteForwardRaw()
}

func (e *commentEditor) deleteForwardRaw() {
	cur := e.runes()
	if e.curCol < len(cur) {
		out := append(append([]rune{}, cur[:e.curCol]...), cur[e.curCol+1:]...)
		e.lines[e.curLine] = string(out)
		e.goalCol = -1
		return
	}
	if e.curLine < len(e.lines)-1 {
		e.lines[e.curLine] += e.lines[e.curLine+1]
		e.lines = append(e.lines[:e.curLine+1], e.lines[e.curLine+2:]...)
		e.goalCol = -1
	}
}

// deleteRange removes text from (fl, fc) to (tl, tc), where (fl, fc) must not
// be after (tl, tc), joins the boundary lines when a range spans lines, and
// returns the removed text. The cursor ends at the start of the range.
func (e *commentEditor) deleteRange(fl, fc, tl, tc int) string {
	if fl == tl {
		rs := []rune(e.lines[fl])
		fc = clamp(fc, 0, len(rs))
		tc = clamp(tc, 0, len(rs))
		if fc > tc {
			fc, tc = tc, fc
		}
		if fc == tc {
			return ""
		}
		removed := string(rs[fc:tc])
		e.lines[fl] = string(append(append([]rune{}, rs[:fc]...), rs[tc:]...))
		e.curLine, e.curCol = fl, fc
		e.goalCol = -1
		return removed
	}
	if fl > tl {
		fl, fc, tl, tc = tl, tc, fl, fc
	}
	first := []rune(e.lines[fl])
	last := []rune(e.lines[tl])
	fc = clamp(fc, 0, len(first))
	tc = clamp(tc, 0, len(last))
	var removed strings.Builder
	removed.WriteString(string(first[fc:]))
	for i := fl + 1; i < tl; i++ {
		removed.WriteByte('\n')
		removed.WriteString(e.lines[i])
	}
	removed.WriteByte('\n')
	removed.WriteString(string(last[:tc]))
	merged := string(first[:fc]) + string(last[tc:])
	lines := make([]string, 0, len(e.lines)-(tl-fl))
	lines = append(lines, e.lines[:fl]...)
	lines = append(lines, merged)
	lines = append(lines, e.lines[tl+1:]...)
	e.lines = lines
	e.curLine, e.curCol = fl, fc
	e.goalCol = -1
	return removed.String()
}

func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}

// prevWordPos returns the start of the previous word before the cursor,
// crossing line boundaries and skipping whitespace/punctuation.
func (e *commentEditor) prevWordPos() (int, int) {
	line, col := e.curLine, e.curCol
	for {
		rs := []rune(e.lines[line])
		col = clamp(col, 0, len(rs))
		i := col
		for i > 0 && !isWordRune(rs[i-1]) {
			i--
		}
		if i > 0 {
			for i > 0 && isWordRune(rs[i-1]) {
				i--
			}
			return line, i
		}
		if line == 0 {
			return 0, 0
		}
		line--
		col = len([]rune(e.lines[line]))
	}
}

// nextWordPos returns the end of the next word after the cursor.
func (e *commentEditor) nextWordPos() (int, int) {
	line, col := e.curLine, e.curCol
	for {
		rs := []rune(e.lines[line])
		col = clamp(col, 0, len(rs))
		i := col
		for i < len(rs) && !isWordRune(rs[i]) {
			i++
		}
		if i < len(rs) {
			for i < len(rs) && isWordRune(rs[i]) {
				i++
			}
			return line, i
		}
		if line == len(e.lines)-1 {
			return line, len(rs)
		}
		line++
		col = 0
	}
}

func (e *commentEditor) moveWordLeft() {
	e.endTyping()
	e.curLine, e.curCol = e.prevWordPos()
	e.goalCol = -1
}

func (e *commentEditor) moveWordRight() {
	e.endTyping()
	e.curLine, e.curCol = e.nextWordPos()
	e.goalCol = -1
}

func (e *commentEditor) deleteWordBackward() {
	fl, fc := e.prevWordPos()
	if fl == e.curLine && fc == e.curCol {
		return
	}
	e.pushUndo(false)
	if removed := e.deleteRange(fl, fc, e.curLine, e.curCol); removed != "" {
		e.kill = removed
	}
}

func (e *commentEditor) deleteWordForward() {
	tl, tc := e.nextWordPos()
	if tl == e.curLine && tc == e.curCol {
		return
	}
	e.pushUndo(false)
	if removed := e.deleteRange(e.curLine, e.curCol, tl, tc); removed != "" {
		e.kill = removed
	}
}

func (e *commentEditor) killToLineStart() {
	if e.curCol <= 0 {
		return
	}
	e.pushUndo(false)
	if removed := e.deleteRange(e.curLine, 0, e.curLine, e.curCol); removed != "" {
		e.kill = removed
	}
}

func (e *commentEditor) killToLineEnd() {
	rs := e.runes()
	if e.curCol < len(rs) {
		e.pushUndo(false)
		if removed := e.deleteRange(e.curLine, e.curCol, e.curLine, len(rs)); removed != "" {
			e.kill = removed
		}
		return
	}
	if e.curLine < len(e.lines)-1 {
		e.pushUndo(false)
		if removed := e.deleteRange(e.curLine, e.curCol, e.curLine+1, 0); removed != "" {
			e.kill = removed
		}
	}
}

func (e *commentEditor) yank() {
	if e.kill == "" {
		return
	}
	e.pushUndo(false)
	e.insertStringRaw(e.kill)
}

func (e *commentEditor) moveLeft() {
	e.endTyping()
	if e.curCol > 0 {
		e.curCol--
	} else if e.curLine > 0 {
		e.curLine--
		e.curCol = utf8.RuneCountInString(e.lines[e.curLine])
	}
	e.goalCol = -1
}

func (e *commentEditor) moveRight() {
	e.endTyping()
	if n := utf8.RuneCountInString(e.lines[e.curLine]); e.curCol < n {
		e.curCol++
	} else if e.curLine < len(e.lines)-1 {
		e.curLine++
		e.curCol = 0
	}
	e.goalCol = -1
}

// moveVertical moves the cursor one visual row up or down, preserving the
// preferred screen column across wrapped rows and logical line breaks.
func (e *commentEditor) moveVertical(dir, width int) {
	e.endTyping()
	rows := wrapEditorRows(e.lines, width)
	if len(rows) == 0 {
		return
	}
	cur := cursorVisualIndex(rows, e.curLine, e.curCol)
	target := cur + dir
	if target < 0 || target >= len(rows) {
		return
	}
	if e.goalCol < 0 {
		r := rows[cur]
		rs := []rune(e.lines[r.line])
		end := clamp(e.curCol, r.start, r.end)
		e.goalCol = runesWidth(rs[r.start:end])
	}
	r := rows[target]
	rs := []rune(e.lines[r.line])
	e.curLine = r.line
	e.curCol = colAtDisplay(rs, r.start, r.end, e.goalCol)
}

// editorBoxLayout describes the interior rows of the inline editor box at the
// current terminal size: in reply mode the read-only thread history (with an
// optional omit row) above the reply divider and the visible input rows;
// comment mode has only input rows. Rendering, height, cursor row and scroll
// all derive from this one calculation.
type editorBoxLayout struct {
	height      int           // total box rows (borders included)
	contentW    int           // interior text width
	history     []cardBodyRow // visible thread history rows (reply mode)
	omitted     int           // hidden history rows above history (0 = none)
	showHistory bool
	showDivider bool
	eRows       []editorRow
	inputRows   int // visible wrapped input rows
	inputOff    int // first visible wrapped input row
	curVis      int // wrapped input row holding the cursor
}

// editorBoxLayout computes the inline editor's row allocation for the current
// terminal size and editor state. Reply mode keeps at least one input row and
// gives remaining space (up to the shared height cap) to the thread snapshot,
// keeping the most recent history rows and showing an omitted-lines marker at
// the top when the history overflows.
func (m model) editorBoxLayout() editorBoxLayout {
	bodyH := m.bodyHeight()
	contentW := commentContentWidth(m.commentCardWidth())
	maxH := min(12, max(3, bodyH/2))
	if maxH > bodyH {
		maxH = bodyH
	}
	e := m.editor
	eRows := wrapEditorRows(e.lines, contentW)
	curVis := cursorVisualIndex(eRows, e.curLine, e.curCol)
	lay := editorBoxLayout{contentW: contentW, eRows: eRows, curVis: curVis}
	if bodyH < 3 {
		// Tiny terminal: the box cannot fit borders plus an input row; the
		// caller renders the current input line without borders. One display
		// row is enough, so the input line is not duplicated when the body has
		// two rows.
		lay.height = 1
		lay.inputRows = 1
		return lay
	}
	innerMax := maxH - 2
	inputRows := min(len(eRows), innerMax)
	if inputRows < 1 {
		inputRows = 1
	}
	lay.inputRows = inputRows
	if e.mode == editorReply && len(e.history) > 0 {
		var hist []cardBodyRow
		if e.histWrap != nil {
			if !e.histWrap.set || e.histWrap.width != contentW {
				snap := Comment{Author: e.rootAuthor, Resolved: e.resolved, Messages: e.history}
				e.histWrap.rows = m.commentCardBodyRows(&snap, contentW)
				e.histWrap.width = contentW
				e.histWrap.set = true
			}
			hist = e.histWrap.rows
		} else {
			snap := Comment{Author: e.rootAuthor, Resolved: e.resolved, Messages: e.history}
			hist = m.commentCardBodyRows(&snap, contentW)
		}
		budget := innerMax - inputRows
		// A visible history block needs one row for the reply divider plus at
		// least one history row; a truncated history also needs the omit row.
		if budget >= 2 && len(hist) > 0 {
			histAvail := budget - 1
			switch {
			case len(hist) <= histAvail:
				lay.history = hist
				lay.showHistory = true
			case histAvail >= 2:
				bodyAvail := histAvail - 1
				start := len(hist) - bodyAvail
				lay.history = hist[start:]
				lay.omitted = start
				lay.showHistory = true
			}
			lay.showDivider = lay.showHistory
		}
	}
	inner := inputRows
	if lay.showHistory {
		inner += len(lay.history) + 1 // divider
		if lay.omitted > 0 {
			inner++
		}
	}
	lay.height = inner + 2
	off := e.off
	if curVis < off {
		off = curVis
	}
	if curVis >= off+inputRows {
		off = curVis - inputRows + 1
	}
	off = clamp(off, 0, max(0, len(eRows)-inputRows))
	lay.inputOff = off
	return lay
}

// historyBlockRows is the number of interior rows above the input in reply
// mode: the visible history rows, the optional omit row and the reply divider.
func (l editorBoxLayout) historyBlockRows() int {
	if !l.showHistory {
		return 0
	}
	n := len(l.history)
	if l.omitted > 0 {
		n++
	}
	if l.showDivider {
		n++
	}
	return n
}

// editorHeight is the number of display rows the inline editor box occupies
// (top border, interior rows, bottom border), growing with the text up to a
// cap. In reply mode the interior also holds the thread history.
func (m model) editorHeight() int {
	if !m.editor.open {
		return 0
	}
	return m.editorBoxLayout().height
}

// editorCursorAbsRow returns the display row index (within diffDisplay) of
// the editor's active input row. The inline editor box is emitted after the
// edited code line's whole wrapped group (groupEnd), so the anchor is the
// first display row carrying isEditor for diffCur rather than pos itself.
// ok is false when the box has no input rows or is not in the display list.
func (m model) editorCursorAbsRow(edH int) (int, bool) {
	if edH < 1 || m.diffCur < 0 || m.diffCur >= len(m.diffCodePos) {
		return 0, false
	}
	boxTop := -1
	for i := m.diffCodePos[m.diffCur]; i < len(m.diffDisplay); i++ {
		d := m.diffDisplay[i]
		if d.codeIdx != m.diffCur {
			break
		}
		if d.isEditor {
			boxTop = i
			break
		}
	}
	if boxTop < 0 {
		// diffCur may be a continuation row; scan for the editor row whose
		// code line matches the editor's anchor.
		for i, d := range m.diffDisplay {
			if d.isEditor && d.codeIdx < len(m.diffMeta) &&
				m.diffMeta[d.codeIdx].old == m.editor.old && m.diffMeta[d.codeIdx].new == m.editor.new {
				boxTop = i
				break
			}
		}
	}
	if boxTop < 0 {
		return 0, false
	}
	if edH < 3 {
		// Tiny body: the box is a single input row with no borders.
		return boxTop, true
	}
	lay := m.editorBoxLayout()
	rowInBox := clamp(lay.curVis-lay.inputOff, 0, lay.inputRows-1) + 1 // +1 for the top border
	return boxTop + lay.historyBlockRows() + rowInBox, true
}

// rebuildEditorDisplay refreshes the display list after the inline editor's
// content or height changed, then keeps the edited line and cursor visible.
// Scroll positioning only reads the editor layout (which does not depend on
// the diff display list), so the display list is rebuilt exactly once per
// keypress.
func (m *model) rebuildEditorDisplay() {
	m.syncEditorScroll()
	if m.cur == pageComments {
		return
	}
	m.rebuildDiffDisplay()
	m.ensureDiffCursorVisible(m.diffVisibleRows())
}

// editorCtrlC handles Ctrl+C while the inline editor is open: an untouched
// editor quits immediately, a modified one arms confirmQuit on the first press
// and quits on the second; any other key cancels the armed confirmation and
// stays in the editor.
func (m model) editorCtrlC() (tea.Model, tea.Cmd) {
	if m.editor.confirmQuit {
		m.editor.confirmQuit = false
		return m, tea.Quit
	}
	if m.editor.dirty() {
		m.editor.confirmDiscard = false
		m.editor.confirmQuit = true
		return m, nil
	}
	return m, tea.Quit
}

// updateCommentEditor routes a key to the open editor. The editor receives the
// raw tea.KeyMsg (not the string form) so pasted multi-rune text and Alt+Enter
// can be told apart.
func (m model) updateCommentEditor(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// While an external editor owns the temp file, keys that arrive before
	// the done message are dropped so they cannot edit the stale buffer.
	if m.editor.externalFile != "" {
		return m, nil
	}
	// Ctrl+C keeps its global quit meaning; a dirty editor asks first so a
	// stray Ctrl+C cannot throw away an unsaved comment. A second Ctrl+C
	// confirms the quit, any other key returns to editing.
	if msg.Type == tea.KeyCtrlC {
		m.editor.endTyping()
		return m.editorCtrlC()
	}
	// Ctrl+O opens $VISUAL/$EDITOR. In a confirmation state (discard or quit
	// prompt) the key is consumed and ignored so the prompt stays intact and
	// no process launches.
	if msg.Type == tea.KeyCtrlO {
		if m.editor.confirmDiscard || m.editor.confirmQuit {
			return m, nil
		}
		m.setNotice("")
		return m, m.openExternalEditor()
	}
	// A dirty editor asks before discarding: the first Esc arms the
	// confirmation (the footer shows it), a second Esc discards, any other
	// key cancels the confirmation and is consumed without editing the text.
	if m.editor.confirmDiscard {
		m.editor.confirmDiscard = false
		m.editor.endTyping()
		if msg.Type != tea.KeyEsc {
			return m, nil
		}
		m.editor = commentEditor{}
		if m.cur != pageComments {
			m.rebuildDiffDisplay()
			m.ensureDiffCursorVisible(m.diffVisibleRows())
		}
		return m, enableMouseCmd()
	}
	if m.editor.confirmQuit {
		m.editor.confirmQuit = false
		m.editor.endTyping()
		return m, nil
	}
	if msg.Type == tea.KeyEsc && m.editor.dirty() {
		m.editor.endTyping()
		m.editor.confirmDiscard = true
		return m, nil
	}
	saved, cancelled := m.editor.handleKey(msg, m.editorContentWidth())
	if saved {
		return m, m.saveEditor()
	}
	if cancelled {
		m.editor = commentEditor{}
		if m.cur != pageComments {
			m.rebuildDiffDisplay()
			m.ensureDiffCursorVisible(m.diffVisibleRows())
		}
		return m, enableMouseCmd()
	}
	m.rebuildEditorDisplay()
	return m, nil
}

// commentCardWidth is the total width of an inline comment card. Cards and
// the editor start at the diff left edge and span the full terminal width, so
// their right border lines up with the page rule and the diff area.
func (m model) commentCardWidth() int {
	w := m.width
	if w < 16 {
		w = 16
	}
	return w
}

// editorContentWidth is the text width inside the comment editor box (same
// box width the layout, renderer and cursor use).
func (m model) editorContentWidth() int {
	return commentContentWidth(m.commentCardWidth())
}

// syncEditorScroll keeps the cursor row inside the editor's visible input
// rows after an edit or cursor move.
func (m *model) syncEditorScroll() {
	if !m.editor.open {
		return
	}
	lay := m.editorBoxLayout()
	if lay.height < 3 {
		return
	}
	m.editor.ensureVisible(lay.inputRows, lay.contentW)
}

// openCommentEditor opens the editor for the current diff line. Lines without
// line numbers (hunk headers, markers, wrapped continuation? continuations
// are commentable) are rejected with a notice. While the editor is open the
// program does not listen for mouse reports, so the terminal's own text
// selection works; closing the editor re-enables them (see saveEditor and
// updateCommentEditor).
func (m *model) openCommentEditor() tea.Cmd {
	mt, ok := m.commentAtCursor()
	if !ok {
		m.setNotice("this line cannot be commented")
		return nil
	}
	text := ""
	if c, exists := m.commentFor(mt.old, mt.new); exists {
		text = c.RootText()
	}
	m.resetTransient()
	m.editor = commentEditor{open: true, path: m.diffPath, old: mt.old, new: mt.new, quote: m.lineQuote(mt)}
	m.editor.setText(text)
	// The editor is an inline row below the commented line; rebuild and keep the
	// edited line plus the editor cursor visible.
	m.rebuildEditorDisplay()
	return disableMouseCmd()
}

// saveEditor writes or deletes the comment from the editor's text, or
// appends a reply in reply mode, and re-enables mouse reporting for the
// closed editor.
func (m *model) saveEditor() tea.Cmd {
	body := strings.TrimSpace(m.editor.text())
	mode, replyTo, path := m.editor.mode, m.editor.replyTo, m.editor.path
	if m.cur == pageComments && mode == editorComment {
		if path == "" {
			path = m.diffPath
		}
		if body == "" {
			if m.deleteCommentByID(path, replyTo) {
				m.setNotice("deleted " + replyTo)
			} else {
				m.setNotice("comment not found")
			}
		} else if _, ok, persisted := m.editRootIn(path, replyTo, body); ok {
			if persisted {
				m.setNotice("edited " + replyTo)
			}
		} else {
			m.setNotice("comment not found")
		}
		m.editor = commentEditor{}
		m.setCommentsViewportAfterReply(path, replyTo)
		return enableMouseCmd()
	}
	if mode == editorReply {
		if body != "" {
			if c, ok, persisted := m.addReplyIn(path, replyTo, body); ok && persisted {
				state := "open"
				if c.Resolved {
					state = "resolved"
				}
				seq := len(c.Messages)
				if n := len(c.Messages); n > 0 {
					seq = c.Messages[n-1].Seq
				}
				m.setNotice("replied to " + replyTo + " (message " + itoa(seq) + ", " + state + ")")
			}
		}
	} else {
		m.setComment(m.editor.old, m.editor.new, m.editor.quote, body)
	}
	m.editor = commentEditor{}
	if mode == editorReply && body != "" {
		// Resolved threads default to folded; reply explicitly unfolds the
		// thread so the newly added message is visible right after saving.
		if m.foldedComments == nil {
			m.foldedComments = map[string]bool{}
		}
		if path == "" {
			path = m.diffPath
		}
		m.foldedComments[foldKey(path, replyTo)] = false
	}
	if m.cur == pageComments {
		// The overview keeps its cursor on the replied thread after the list
		// re-sorts and re-counts.
		m.setCommentsViewportAfterReply(path, replyTo)
		return enableMouseCmd()
	}
	m.rebuildDiffDisplay()
	m.ensureDiffCursorVisible(m.diffVisibleRows())
	return enableMouseCmd()
}

// openReplyEditor opens the inline reply editor for the active comment on the
// current diff line. It returns nil and sets a notice when there is none.
func (m *model) openReplyEditor() tea.Cmd {
	mt, ok := m.commentAtCursor()
	if !ok {
		m.setNotice("this line cannot be commented")
		return nil
	}
	m.rereadComments()
	c, exists := m.commentFor(mt.old, mt.new)
	if !exists {
		m.setNotice("no comment on this line")
		return nil
	}
	m.resetTransient()
	history := append([]Message(nil), c.Messages...)
	if len(history) == 0 {
		history = []Message{{Seq: 1, Author: c.RootAuthor(), Body: c.RootText()}}
	}
	m.editor = commentEditor{
		open: true, mode: editorReply, replyTo: c.ID, path: m.diffPath, old: mt.old, new: mt.new, quote: m.lineQuote(mt),
		rootAuthor: c.RootAuthor(), resolved: c.Resolved, resolvedBy: c.ResolvedBy, history: history,
		histWrap: &editorHistoryWrap{},
	}
	m.editor.setText("")
	m.rebuildEditorDisplay()
	return disableMouseCmd()
}

// renderEditorRowLayout renders one row of the inline editor box using a
// precomputed layout, so viewDiff wraps the thread history once per frame
// instead of once per box row.
func (m model) renderEditorRowLayout(d diffDisplay, width int, lay editorBoxLayout) string {
	e := m.editor
	if d.cardRows < 3 {
		// Tiny terminal: the box cannot fit borders plus an input row, so
		// show the current input line (or whichever input row is in view) as
		// the editor row.
		text := ""
		if len(e.lines) > 0 {
			text = e.lines[clamp(e.curLine, 0, len(e.lines)-1)]
		}
		return trimWidth(fg(m.theme.CommentFg, text), width)
	}
	switch d.cardRow {
	case 0:
		loc := comment.LocationShort(&Comment{Old: e.old, New: e.new})
		meta := commentIcon(m.opts.Icons) + " " + loc
		var head string
		if e.mode == editorReply {
			// Match the comment card header: resolved comments show the green
			// resolver marker, others the root author in the meta colour.
			idPart := ""
			if e.replyTo != "" {
				idPart = e.replyTo + " · "
			}
			if e.resolved {
				who := "resolved"
				if e.resolvedBy != "" {
					who = "resolved · " + sanitizeLabel(e.resolvedBy)
				}
				head = fg(m.theme.Added, "✓ "+who) + fg(m.theme.Dim, " · "+idPart+loc)
			} else {
				meta = commentIcon(m.opts.Icons) + " " + idPart + loc
				if author := sanitizeLabel(e.rootAuthor); author != "" {
					meta += " · " + author
				}
				head = fg(m.theme.CommentMeta, meta)
			}
		} else {
			head = fg(m.theme.CommentMeta, meta)
		}
		return m.commentBoxTop(head, "", width)
	case d.cardRows - 1:
		return m.commentBoxBottom(width)
	default:
		row := d.cardRow - 1
		if lay.showHistory {
			hb := lay.historyBlockRows()
			if row < hb {
				return m.renderEditorHistoryRow(lay, row, width)
			}
			row -= hb
		}
		idx := lay.inputOff + row
		if idx >= len(lay.eRows) {
			return m.editorBoxRow("", lay.contentW, width)
		}
		r := lay.eRows[idx]
		rs := []rune(e.lines[r.line])
		s := clamp(r.start, 0, len(rs))
		en := clamp(r.end, s, len(rs))
		if idx == lay.curVis {
			return m.editorCursorRow(rs[s:en], e.curCol-s, lay.contentW, width)
		}
		return m.editorBoxRow(string(rs[s:en]), lay.contentW, width)
	}
}

// renderEditorRows renders every row of the inline editor box for a page
// without a diffDisplay (the comments overview reply editor): the box uses
// the full card width and the shared editorBoxLayout allocation.
func (m model) renderEditorRows(width int, lay editorBoxLayout) []string {
	rows := make([]string, 0, lay.height)
	if lay.height < 3 {
		text := ""
		if len(m.editor.lines) > 0 {
			text = m.editor.lines[clamp(m.editor.curLine, 0, len(m.editor.lines)-1)]
		}
		return []string{trimWidth(fg(m.theme.CommentFg, text), width)}
	}
	for r := 0; r < lay.height; r++ {
		rows = append(rows, m.renderEditorRowLayout(diffDisplay{cardRow: r, cardRows: lay.height}, width, lay))
	}
	return rows
}

// renderEditorHistoryRow renders one interior row of the read-only thread
// history shown above the reply input: the optional omitted-lines marker, a
// message divider, or a body row, followed by the `reply` divider separating
// history from the input.
func (m model) renderEditorHistoryRow(lay editorBoxLayout, row, width int) string {
	inner, bg := lay.contentW, m.theme.CommentBg
	if lay.omitted > 0 {
		if row == 0 {
			text := "… " + countNoun(lay.omitted, "earlier line")
			return m.commentBoxRow(fitWidth(fg(m.theme.Dim, text), inner), inner, width, bg)
		}
		row--
	}
	if row < len(lay.history) {
		h := lay.history[row]
		if h.divider {
			return m.commentBoxRow(m.renderCardDivider(h.text, inner, m.editor.resolved), inner, width, bg)
		}
		color := m.theme.CommentFg
		if m.editor.resolved {
			color = m.theme.Dim
		}
		return m.commentBoxRow(fitWidth(fg(color, h.text), inner), inner, width, bg)
	}
	// The divider between the read-only history and the reply input.
	return m.commentBoxRow(m.renderCardDivider("reply", inner, m.editor.resolved), inner, width, bg)
}

// editorBoxRow renders one non-cursor input row inside the editor box: left
// and right borders and the comment background filling the full interior.
func (m model) editorBoxRow(text string, inner, width int) string {
	content := fitWidth(fg(m.theme.CommentFg, fitWidth(text, inner)), inner)
	row := fg(m.theme.CommentBorder, "│") +
		bgc(m.theme.CommentBg, " "+content+" ") +
		fg(m.theme.CommentBorder, "│")
	return trimWidth(row, width)
}

// editorCursorRow renders the active editor row with a block cursor. The
// cursor cell uses the comment cursor colours on the comment background.
func (m model) editorCursorRow(rs []rune, cursorCol, inner, width int) string {
	bg := m.theme.CommentBg
	curBg := m.theme.CommentCursorBg
	curFg := m.theme.CommentCursorFg
	col := clamp(cursorCol, 0, len(rs))
	var b strings.Builder
	b.WriteString(fg(m.theme.CommentBorder, "│"))
	b.WriteString(sgrBgOpenSeq(bg))
	b.WriteByte(' ')

	painted := 0
	pre := rs[:col]
	if col == len(rs) && runesWidth(pre) >= inner {
		// Cursor at the end of a full row: reserve its cell.
		pre = clipRunesWidth(pre, inner-1)
	}
	if len(pre) > 0 {
		pre = clipRunesWidth(pre, inner)
		b.WriteString(fg(m.theme.CommentFg, string(pre)))
		painted += runesWidth(pre)
	}
	if col < len(rs) {
		ch := rs[col]
		b.WriteString(sgrBgOpenSeq(curBg))
		b.WriteString(fg(curFg, string(ch)))
		b.WriteString(sgrBgOpenSeq(bg))
		painted += runeWidth(ch)
		rest := clipRunesWidth(rs[col+1:], max(0, inner-painted))
		if len(rest) > 0 {
			b.WriteString(fg(m.theme.CommentFg, string(rest)))
			painted += runesWidth(rest)
		}
	} else {
		b.WriteString(sgrBgOpenSeq(curBg))
		b.WriteString(fg(curFg, " "))
		b.WriteString(sgrBgOpenSeq(bg))
		painted++
	}
	if pad := inner - painted; pad > 0 {
		b.WriteString(spaceString(pad))
	}
	b.WriteByte(' ')
	b.WriteString("\033[49m")
	b.WriteString(fg(m.theme.CommentBorder, "│"))
	return trimWidth(b.String(), width)
}
