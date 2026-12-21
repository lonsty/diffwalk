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

	// confirmDiscard marks the editor after Esc was pressed on modified text:
	// a second Esc discards the edit, any other key cancels the confirmation
	// and is consumed without reaching the editor.
	confirmDiscard bool
	// confirmQuit marks the editor after Ctrl+C was pressed on modified text:
	// a second Ctrl+C quits diffwalk, any other key cancels the confirmation
	// and keeps editing without reaching the editor.
	confirmQuit bool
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

func (e *commentEditor) visualRowCount(width int) int {
	return len(wrapEditorRows(e.lines, width))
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
	case tea.KeyCtrlE, tea.KeyEnd:
		e.curCol = utf8.RuneCountInString(e.lines[e.curLine])
	case tea.KeyCtrlHome:
		e.curLine = 0
		e.curCol = 0
	case tea.KeyCtrlEnd:
		e.curLine = len(e.lines) - 1
		e.curCol = utf8.RuneCountInString(e.lines[e.curLine])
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
	for i, part := range strings.Split(s, "\n") {
		if i > 0 {
			e.insertNewline()
		}
		if part != "" {
			e.insertRunes([]rune(part))
		}
	}
}

func (e *commentEditor) backspace() {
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
	e.curLine, e.curCol = e.prevWordPos()
	e.goalCol = -1
}

func (e *commentEditor) moveWordRight() {
	e.curLine, e.curCol = e.nextWordPos()
	e.goalCol = -1
}

func (e *commentEditor) deleteWordBackward() {
	fl, fc := e.prevWordPos()
	if fl == e.curLine && fc == e.curCol {
		return
	}
	if removed := e.deleteRange(fl, fc, e.curLine, e.curCol); removed != "" {
		e.kill = removed
	}
}

func (e *commentEditor) deleteWordForward() {
	tl, tc := e.nextWordPos()
	if tl == e.curLine && tc == e.curCol {
		return
	}
	if removed := e.deleteRange(e.curLine, e.curCol, tl, tc); removed != "" {
		e.kill = removed
	}
}

func (e *commentEditor) killToLineStart() {
	if e.curCol <= 0 {
		return
	}
	if removed := e.deleteRange(e.curLine, 0, e.curLine, e.curCol); removed != "" {
		e.kill = removed
	}
}

func (e *commentEditor) killToLineEnd() {
	rs := e.runes()
	if e.curCol < len(rs) {
		if removed := e.deleteRange(e.curLine, e.curCol, e.curLine, len(rs)); removed != "" {
			e.kill = removed
		}
		return
	}
	if e.curLine < len(e.lines)-1 {
		if removed := e.deleteRange(e.curLine, e.curCol, e.curLine+1, 0); removed != "" {
			e.kill = removed
		}
	}
}

func (e *commentEditor) yank() {
	if e.kill == "" {
		return
	}
	e.insertString(e.kill)
}

func (e *commentEditor) moveLeft() {
	if e.curCol > 0 {
		e.curCol--
	} else if e.curLine > 0 {
		e.curLine--
		e.curCol = utf8.RuneCountInString(e.lines[e.curLine])
	}
	e.goalCol = -1
}

func (e *commentEditor) moveRight() {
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

// editorHeight is the number of display rows the inline editor box occupies
// (top border, wrapped input rows, bottom border), growing with the text up
// to a cap.
func (m model) editorHeight() int {
	if !m.editor.open {
		return 0
	}
	bodyH := m.bodyHeight()
	if bodyH < 3 {
		return bodyH
	}
	n := m.editor.visualRowCount(m.editorContentWidth())
	h := n + 2
	maxH := min(12, max(3, bodyH/2))
	if maxH > bodyH {
		maxH = bodyH
	}
	if h < 3 {
		h = 3
	}
	if h > maxH {
		h = maxH
	}
	return h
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
	innerRows := edH - 2
	rows := wrapEditorRows(m.editor.lines, m.editorContentWidth())
	curVis := cursorVisualIndex(rows, m.editor.curLine, m.editor.curCol)
	off := clamp(m.editor.off, 0, max(0, len(rows)-innerRows))
	rowInBox := clamp(curVis-off, 0, innerRows-1) + 1 // +1 for the top border
	return boxTop + rowInBox, true
}

// rebuildEditorDisplay refreshes the display list after the inline editor's
// content or height changed, then keeps the edited line and cursor visible.
func (m *model) rebuildEditorDisplay() {
	m.rebuildDiffDisplay()
	m.syncEditorScroll()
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
	// Ctrl+C keeps its global quit meaning; a dirty editor asks first so a
	// stray Ctrl+C cannot throw away an unsaved comment. A second Ctrl+C
	// confirms the quit, any other key returns to editing.
	if msg.Type == tea.KeyCtrlC {
		return m.editorCtrlC()
	}
	// A dirty editor asks before discarding: the first Esc arms the
	// confirmation (the footer shows it), a second Esc discards, any other
	// key cancels the confirmation and is consumed without editing the text.
	if m.editor.confirmDiscard {
		m.editor.confirmDiscard = false
		if msg.Type != tea.KeyEsc {
			return m, nil
		}
		m.editor = commentEditor{}
		m.rebuildDiffDisplay()
		m.ensureDiffCursorVisible(m.diffVisibleRows())
		return m, enableMouseCmd()
	}
	if m.editor.confirmQuit {
		m.editor.confirmQuit = false
		return m, nil
	}
	if msg.Type == tea.KeyEsc && m.editor.dirty() {
		m.editor.confirmDiscard = true
		return m, nil
	}
	saved, cancelled := m.editor.handleKey(msg, m.editorContentWidth())
	if saved {
		return m, m.saveEditor()
	}
	if cancelled {
		m.editor = commentEditor{}
		m.rebuildDiffDisplay()
		m.ensureDiffCursorVisible(m.diffVisibleRows())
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

// editorContentWidth is the text width inside the comment editor box.
func (m model) editorContentWidth() int {
	return commentContentWidth(m.width)
}

// syncEditorScroll keeps the cursor row inside the editor's visible input
// rows after an edit or cursor move.
func (m *model) syncEditorScroll() {
	if !m.editor.open {
		return
	}
	h := m.editorHeight()
	if h < 3 {
		return
	}
	m.editor.ensureVisible(h-2, m.editorContentWidth())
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
	mode, replyTo := m.editor.mode, m.editor.replyTo
	if mode == editorReply {
		if body != "" {
			m.addReply(replyTo, body)
		}
	} else {
		m.setComment(m.editor.old, m.editor.new, m.editor.quote, body)
	}
	m.editor = commentEditor{}
	if mode == editorReply {
		delete(m.foldedComments, foldKey(m.diffPath, replyTo))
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
	m.editor = commentEditor{open: true, mode: editorReply, replyTo: c.ID, path: m.diffPath, old: mt.old, new: mt.new, quote: m.lineQuote(mt)}
	m.editor.setText("")
	m.rebuildEditorDisplay()
	return disableMouseCmd()
}

// renderEditorRow renders one row of the inline comment editor box below the
// code line being edited. It shares the rounded box structure, border colour
// and comment background with the cards; the active input row carries a block
// cursor in CommentCursorBg/CommentCursorFg.
func (m model) renderEditorRow(d diffDisplay, width int) string {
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
		if e.mode == editorReply {
			meta = commentIcon(m.opts.Icons) + " reply to " + e.replyTo + " · " + loc
		}
		head := fg(m.theme.CommentMeta, meta)
		return m.commentBoxTop(head, "", width)
	case d.cardRows - 1:
		return m.commentBoxBottom(width)
	default:
		inputRows := max(1, d.cardRows-2)
		contentW := commentContentWidth(width)
		eRows := wrapEditorRows(e.lines, contentW)
		curVis := cursorVisualIndex(eRows, e.curLine, e.curCol)
		off := e.off
		if curVis < off {
			off = curVis
		}
		if curVis >= off+inputRows {
			off = curVis - inputRows + 1
		}
		off = clamp(off, 0, max(0, len(eRows)-inputRows))
		idx := off + d.cardRow - 1
		if idx >= len(eRows) {
			return m.editorBoxRow("", contentW, width)
		}
		r := eRows[idx]
		rs := []rune(e.lines[r.line])
		s := clamp(r.start, 0, len(rs))
		en := clamp(r.end, s, len(rs))
		if idx == curVis {
			return m.editorCursorRow(rs[s:en], e.curCol-s, contentW, width)
		}
		return m.editorBoxRow(string(rs[s:en]), contentW, width)
	}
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
		b.WriteString(strings.Repeat(" ", pad))
	}
	b.WriteByte(' ')
	b.WriteString("\033[49m")
	b.WriteString(fg(m.theme.CommentBorder, "│"))
	return trimWidth(b.String(), width)
}
