package ui

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/lonsty/diffwalk/internal/diff"
	"github.com/lonsty/diffwalk/internal/git"
)

// Comment is one inline review comment anchored to a diff line. ID is a
// repository-wide stable identifier (c<N>). Old/New are the source line
// numbers on either side (New is 0 for deleted lines, Old is 0 for added
// lines); Quote is the complete code line text when the comment was written;
// Text is the comment body (may be multi-line).
type Comment struct {
	ID       string `json:"id"`
	Old      int    `json:"old,omitempty"`
	New      int    `json:"new,omitempty"`
	Quote    string `json:"quote,omitempty"`
	Text     string `json:"text"`
	Resolved bool   `json:"resolved,omitempty"`
}

// commentAnchor is the storage key for a line: the new-side number when
// available, otherwise the old-side number.
func commentAnchor(old, new int) string { return anchorKey(old, new) }

// foldKey is the per-view folded-state key for one comment.
func foldKey(path, id string) string { return path + "::" + id }

// maxCommentID returns the largest numeric comment id currently loaded.
func (m model) maxCommentID() int {
	maxID := 0
	for _, byFile := range m.comments {
		for id := range byFile {
			if n := commentIDNum(id); n > maxID {
				maxID = n
			}
		}
	}
	return maxID
}

func (m model) commentIDExists(n int) bool {
	id := "c" + itoa(n)
	for _, byFile := range m.comments {
		if _, ok := byFile[id]; ok {
			return true
		}
	}
	return false
}

// newCommentID allocates the next repository-wide stable comment id. Ids are
// never reused, even after deletions.
func (m *model) newCommentID() string {
	next := m.maxCommentID() + 1
	if m.nextCommentID > next {
		next = m.nextCommentID
	}
	if m.store != nil && m.store.NextCommentID() > next {
		next = m.store.NextCommentID()
	}
	for m.commentIDExists(next) {
		next++
	}
	m.nextCommentID = next + 1
	return "c" + itoa(next)
}

// commentAtAnchor returns the active comment in the current file anchored to
// old/new, if any. Outdated comments are not attached to visible code lines.
func (m model) commentFor(old, new int) (Comment, bool) {
	if m.comments == nil || m.diffPath == "" {
		return Comment{}, false
	}
	key := commentAnchor(old, new)
	for id, c := range m.comments[m.diffPath] {
		if commentAnchor(c.Old, c.New) != key {
			continue
		}
		if m.isOutdated(m.diffPath, id) {
			continue
		}
		return c, true
	}
	return Comment{}, false
}

// anyOtherCommentAtAnchor reports whether path has a comment with an id other
// than excludeID anchored to old/new (active or outdated). Reattach uses it
// to refuse targets that already carry a different comment; excludeID is the
// comment being moved, so map iteration order cannot make it look like a
// conflict.
func (m model) anyOtherCommentAtAnchor(path string, old, new int, excludeID string) bool {
	key := commentAnchor(old, new)
	for id, c := range m.comments[path] {
		if id == excludeID {
			continue
		}
		if commentAnchor(c.Old, c.New) == key {
			return true
		}
	}
	return false
}

// commentByID returns the comment with id in path.
func (m model) commentByID(path, id string) (Comment, bool) {
	if m.comments == nil {
		return Comment{}, false
	}
	c, ok := m.comments[path][id]
	return c, ok
}

// commentOnLine returns the active comment anchored to rendered line idx (if
// any).
func (m model) commentOnLine(idx int) (Comment, bool) {
	if idx < 0 || idx >= len(m.diffMeta) || !m.diffMeta[idx].commentable {
		return Comment{}, false
	}
	mt := m.diffMeta[idx]
	return m.commentFor(mt.old, mt.new)
}

// setComment stores or replaces the active comment for the current file at
// anchor. An empty (whitespace-only) body deletes the comment instead.
func (m *model) setComment(old, new int, quote, text string) {
	if m.comments == nil {
		m.comments = map[string]map[string]Comment{}
	}
	path := m.diffPath
	if path == "" {
		return
	}
	body := strings.TrimSpace(text)
	byFile := m.comments[path]
	// Find an existing active comment at this anchor: editing a line keeps its
	// id and resolved state. An outdated comment at the same anchor is a
	// different comment and is left untouched (the user reattaches or deletes
	// it through m).
	var prevID string
	var prev Comment
	if byFile != nil {
		for id, c := range byFile {
			if commentAnchor(c.Old, c.New) == commentAnchor(old, new) && !m.isOutdated(path, id) {
				prevID, prev = id, c
				break
			}
		}
	}
	if body == "" {
		if prevID != "" {
			delete(byFile, prevID)
			delete(m.foldedComments, foldKey(path, prevID))
			delete(m.outdatedComments[path], prevID)
			if len(byFile) == 0 {
				delete(m.comments, path)
			}
		}
	} else {
		if byFile == nil {
			byFile = map[string]Comment{}
			m.comments[path] = byFile
		}
		id := prevID
		resolved := false
		if id == "" {
			id = m.newCommentID()
		} else {
			resolved = prev.Resolved
		}
		byFile[id] = Comment{ID: id, Old: old, New: new, Quote: normalizeQuote(quote), Text: body, Resolved: resolved}
		if m.outdatedComments != nil && m.outdatedComments[path] != nil {
			delete(m.outdatedComments[path], id)
		}
	}
	m.persistComments()
}

// persistComments saves the comment map to the range store, if any.
func (m *model) persistComments() {
	if m.store != nil {
		m.store.SaveComments(m.repo, m.compare, m.source, m.target, m.comments)
	}
}

// commentResolved reports whether the comment on the current file at old/new
// is resolved.
func (m model) commentResolved(old, new int) bool {
	c, ok := m.commentFor(old, new)
	return ok && c.Resolved
}

// toggleCommentResolved flips the resolved mark on the active comment attached
// to the current diff line and persists it. It reports the new state and
// whether a comment was found.
func (m *model) toggleCommentResolved() (resolved, found bool) {
	if m.comments == nil || m.diffPath == "" {
		return false, false
	}
	c, ok := m.commentOnLine(m.diffCur)
	if !ok {
		return false, false
	}
	byFile := m.comments[m.diffPath]
	if byFile == nil {
		return false, false
	}
	c.Resolved = !c.Resolved
	byFile[c.ID] = c
	m.persistComments()
	return c.Resolved, true
}

// deleteCommentAtCursor removes the active comment attached to the current
// diff line and persists the change. It reports whether a comment was
// removed.
func (m *model) deleteCommentAtCursor() bool {
	if m.comments == nil || m.diffPath == "" {
		return false
	}
	c, ok := m.commentOnLine(m.diffCur)
	if !ok {
		return false
	}
	byFile := m.comments[m.diffPath]
	if byFile == nil {
		return false
	}
	delete(byFile, c.ID)
	if len(byFile) == 0 {
		delete(m.comments, m.diffPath)
	}
	delete(m.foldedComments, foldKey(m.diffPath, c.ID))
	if m.outdatedComments != nil && m.outdatedComments[m.diffPath] != nil {
		delete(m.outdatedComments[m.diffPath], c.ID)
	}
	m.persistComments()
	return true
}

// commentCounts is the mutually exclusive three-type view of comments: every
// comment is exactly one of open, resolved or outdated, so
// Total == Open + Resolved + Outdated. Outdated comments always count as
// Outdated, even when they are also marked resolved; resolved only counts
// non-outdated resolved comments.
type commentCounts struct {
	Open     int
	Resolved int
	Outdated int
}

// Total returns the number of comments across the three types.
func (c commentCounts) Total() int { return c.Open + c.Resolved + c.Outdated }

// countComments classifies one file's comments relative to the current
// outdated state. byFile maps comment id to Comment; path is used to look up
// outdated state.
func (m model) countComments(path string, byFile map[string]Comment) commentCounts {
	var c commentCounts
	for id, cm := range byFile {
		switch {
		case m.isOutdated(path, id):
			c.Outdated++
		case cm.Resolved:
			c.Resolved++
		default:
			c.Open++
		}
	}
	return c
}

// rangeCommentCounts classifies every comment in the current comparison range.
func (m model) rangeCommentCounts() commentCounts {
	var total commentCounts
	for path, byFile := range m.comments {
		c := m.countComments(path, byFile)
		total.Open += c.Open
		total.Resolved += c.Resolved
		total.Outdated += c.Outdated
	}
	return total
}

// fileCommentCounts classifies the comments on one file. The tree and the diff
// footer read it so both show the same numbers for that file.
func (m model) fileCommentCounts(path string) commentCounts {
	return m.countComments(path, m.comments[path])
}

// commentCount is the total number of comments in the current comparison range,
// including resolved and outdated ones.
func (m model) commentCount() int {
	return m.rangeCommentCounts().Total()
}

// formatCommentCounts renders a three-type summary: "N comments" when every
// comment is open, otherwise "N comments (X open, Y resolved, Z outdated)"
// with zero types omitted. An empty count renders "".
func formatCommentCounts(c commentCounts) string {
	n := c.Total()
	if n == 0 {
		return ""
	}
	noun := "comments"
	if n == 1 {
		noun = "comment"
	}
	if c.Open == n {
		return itoa(n) + " " + noun
	}
	var parts []string
	if c.Open > 0 {
		parts = append(parts, itoa(c.Open)+" open")
	}
	if c.Resolved > 0 {
		parts = append(parts, itoa(c.Resolved)+" resolved")
	}
	if c.Outdated > 0 {
		parts = append(parts, itoa(c.Outdated)+" outdated")
	}
	return itoa(n) + " " + noun + " (" + strings.Join(parts, ", ") + ")"
}

// isOutdated reports whether the comment id in path is currently outdated.
// Missing derived state (tests, models built without a load) means active.
func (m model) isOutdated(path, id string) bool {
	if m.outdatedComments == nil {
		return false
	}
	return m.outdatedComments[path][id]
}

// normalizeQuote compares line text ignoring a trailing carriage return, so
// Windows-style checkouts and raw diff output match consistently.
func normalizeQuote(s string) string {
	return strings.TrimSuffix(s, "\r")
}

// computeOutdated derives the outdated state of every comment from the
// current source/target file contents. A comment is outdated when its file
// is no longer in the change set, when its anchored line no longer exists, or
// when that line's current full text differs from the saved quote. It never
// re-locates comments: a changed line is outdated and the user reattaches it.
// The result maps path -> comment id -> true and only contains outdated
// entries.
func computeOutdated(repo *git.Repository, source, target git.Ref, files []diff.FileEntry, comments map[string]map[string]Comment) map[string]map[string]bool {
	out := map[string]map[string]bool{}
	if repo == nil || len(comments) == 0 {
		return out
	}
	inRange := make(map[string]bool, len(files))
	for i := range files {
		inRange[files[i].Path] = true
	}
	// Cache file lines per side+path so each file is read once.
	type sidePath struct {
		rev  string
		path string
	}
	cache := map[sidePath][]string{}
	readLines := func(rev, path string) ([]string, bool) {
		k := sidePath{rev, path}
		if lines, ok := cache[k]; ok {
			return lines, true
		}
		lines, ok := repo.FileLines(rev, path)
		if !ok {
			return nil, false
		}
		cache[k] = lines
		return lines, true
	}
	// A renamed file's old-side (deletion) comments live under OldPath; other
	// files use their own path on both sides.
	oldPathOf := make(map[string]string, len(files))
	for i := range files {
		old := files[i].OldPath
		if old == "" {
			old = files[i].Path
		}
		oldPathOf[files[i].Path] = old
	}
	for path, byFile := range comments {
		marked := map[string]bool{}
		oldPath := oldPathOf[path]
		if oldPath == "" {
			oldPath = path
		}
		for id, c := range byFile {
			if !inRange[path] {
				marked[id] = true
				continue
			}
			rev := target.Rev()
			line, readAt := c.New, path
			if c.New <= 0 {
				rev = source.Rev()
				line, readAt = c.Old, oldPath
			}
			if line <= 0 {
				marked[id] = true
				continue
			}
			lines, ok := readLines(rev, readAt)
			if !ok || line > len(lines) {
				marked[id] = true
				continue
			}
			if normalizeQuote(lines[line-1]) != normalizeQuote(c.Quote) {
				marked[id] = true
			}
		}
		if len(marked) > 0 {
			out[path] = marked
		}
	}
	return out
}

// newlyOutdated counts comments that moved from active to unresolved
// outdated between two derived-state snapshots.
func newlyOutdated(prev, next map[string]map[string]bool, comments map[string]map[string]Comment) int {
	n := 0
	for path, byID := range next {
		for id := range byID {
			if prev[path][id] {
				continue
			}
			if c, ok := comments[path][id]; ok && c.Resolved {
				continue
			}
			n++
		}
	}
	return n
}

// setOutdatedNotice applies a fresh outdated snapshot and shows a notice
// when active comments just became outdated.
func (m *model) applyOutdated(next map[string]map[string]bool) {
	added := newlyOutdated(m.outdatedComments, next, m.comments)
	m.outdatedComments = next
	if added > 0 {
		noun := "comments"
		if added == 1 {
			noun = "comment"
		}
		m.setNotice(fmt.Sprintf("%d %s outdated · m outdated", added, noun))
	}
}

// commentSummary collapses a multi-line comment into one visible line.
func commentSummary(text string) string {
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], "\r")
	}
	return strings.Join(lines, " ↵ ")
}

// ---------- multi-line editor ----------

// commentEditor is the multi-line comment editor shown at the bottom of the
// diff page. It keeps logical lines plus a rune cursor; visual wrapping is
// computed from the editor's content width so the cursor can move by visual
// rows (Up/Down) and the box can grow with the comment.
type commentEditor struct {
	open     bool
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
}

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
//   - Enter saves; Shift+Enter inserts a newline (Ctrl+J also inserts one)
//   - Esc cancels without saving
//   - Ctrl+S also saves, as a fallback where the terminal cannot report
//     Shift+Enter distinctly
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

// outdatedTargets returns the unresolved outdated comment ids in sorted id
// order for a path (creation order, since ids increase monotonically).
func (m model) outdatedTargets(path string) []string {
	var ids []string
	for id, c := range m.comments[path] {
		if !c.Resolved && m.isOutdated(path, id) {
			ids = append(ids, id)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return commentIDNum(ids[i]) < commentIDNum(ids[j]) })
	return ids
}

// outdatedAllTargets returns every outdated comment id for a path (resolved
// and unresolved) in sorted id order. The outdated processing mode cycles
// through this list so resolved outdated comments stay visible and can be
// reopened or deleted.
func (m model) outdatedAllTargets(path string) []string {
	var ids []string
	for id := range m.comments[path] {
		if m.isOutdated(path, id) {
			ids = append(ids, id)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return commentIDNum(ids[i]) < commentIDNum(ids[j]) })
	return ids
}

// startReattach enters the outdated processing mode: unresolved outdated
// comments first (the earliest unresolved one), otherwise the earliest
// resolved outdated comment so it can be reopened or deleted.
func (m *model) startReattach() bool {
	if m.diffPath == "" {
		return false
	}
	ids := m.outdatedAllTargets(m.diffPath)
	if len(ids) == 0 {
		return false
	}
	pick := ids[0]
	for _, id := range ids {
		if c, ok := m.commentByID(m.diffPath, id); ok && !c.Resolved {
			pick = id
			break
		}
	}
	m.reattachID = pick
	return true
}

// deleteCommentByID removes the comment with the given id from path, cleaning
// up per-view and derived state and persisting the store. It reports whether
// the comment existed.
func (m *model) deleteCommentByID(path, id string) bool {
	byFile := m.comments[path]
	if byFile == nil {
		return false
	}
	if _, ok := byFile[id]; !ok {
		return false
	}
	delete(byFile, id)
	if len(byFile) == 0 {
		delete(m.comments, path)
	}
	delete(m.foldedComments, foldKey(path, id))
	if m.outdatedComments != nil && m.outdatedComments[path] != nil {
		delete(m.outdatedComments[path], id)
		if len(m.outdatedComments[path]) == 0 {
			delete(m.outdatedComments, path)
		}
	}
	m.persistComments()
	return true
}

// toggleResolveCommentByID flips the resolved mark of the comment with the
// given id in path and persists the store. It reports the new resolved state
// and whether the comment existed. This matches the active-comment `x`
// semantics: resolved outdated comments can be reopened.
func (m *model) toggleResolveCommentByID(path, id string) (resolved, found bool) {
	byFile := m.comments[path]
	if byFile == nil {
		return false, false
	}
	c, ok := byFile[id]
	if !ok {
		return false, false
	}
	c.Resolved = !c.Resolved
	byFile[id] = c
	delete(m.foldedComments, foldKey(path, id))
	m.persistComments()
	return c.Resolved, true
}

// currentOutdatedIndex returns the 0-based position of id in the current
// file's outdated processing list (resolved and unresolved) and the total
// count. idx is -1 when id is not in the list.
func (m model) currentOutdatedIndex(id string) (idx, total int) {
	ids := m.outdatedAllTargets(m.diffPath)
	for i, tid := range ids {
		if tid == id {
			return i, len(ids)
		}
	}
	return -1, len(ids)
}

// reattachSummary returns the compact mode label for the current outdated
// comment: comment id and position in the file's outdated list.
func (m model) reattachSummary() string {
	idx, total := m.currentOutdatedIndex(m.reattachID)
	if total > 0 && idx >= 0 {
		return m.reattachID + " " + itoa(idx+1) + "/" + itoa(total)
	}
	return m.reattachID
}

// outdatedLocationLabel renders the original anchor of a comment for the
// outdated processing card: "was new N" for target-side anchors, "was old N"
// for source-side (deleted-line) anchors.
func outdatedLocationLabel(c Comment) string {
	if c.New > 0 {
		return "was new " + itoa(c.New)
	}
	if c.Old > 0 {
		return "was old " + itoa(c.Old)
	}
	return ""
}

// reattachInfoCardHeight returns the number of body rows the bottom info card
// occupies while the outdated processing mode is active (0 outside the mode,
// while the diff is loading, or while a pre-attach preview is shown).
func (m model) reattachInfoCardHeight() int {
	if m.reattachID == "" || m.diffPath == "" || m.diffLoading || m.hasPreAttach {
		return 0
	}
	return len(m.reattachInfoCardLines(m.commentCardWidth()))
}

// preAttachAnchor returns the logical anchor of the pre-attach target.
func (m model) preAttachAnchor() (old, new int, ok bool) {
	if !m.hasPreAttach {
		return 0, 0, false
	}
	return m.preAttachOld, m.preAttachNew, true
}

// preAttachLineIndex returns the first rendered diff line index whose anchor
// matches the pre-attach target, or -1 when the anchor no longer exists in
// the current diff.
func (m model) preAttachLineIndex() int {
	if !m.hasPreAttach {
		return -1
	}
	for i, mt := range m.diffMeta {
		if !mt.commentable || mt.continuation {
			continue
		}
		if mt.old == m.preAttachOld && mt.new == m.preAttachNew {
			return i
		}
	}
	return -1
}

// clearPreAttach clears the pre-attach preview state.
func (m *model) clearPreAttach() {
	m.hasPreAttach = false
	m.preAttachOld, m.preAttachNew = 0, 0
}

// preAttachAllowed reports whether mt can be pre-attached or attached, setting
// the refusal notice when it cannot. It leaves state untouched on refusal.
func (m *model) preAttachAllowed(mt diffLineMeta) bool {
	if c, ok := m.commentByID(m.diffPath, m.reattachID); ok && c.Resolved {
		m.setNotice("resolved outdated comment cannot be attached")
		return false
	}
	if !mt.commentable {
		m.setNotice("this line cannot be commented")
		return false
	}
	if m.anyOtherCommentAtAnchor(m.diffPath, mt.old, mt.new, m.reattachID) {
		m.setNotice("target line already has a comment")
		return false
	}
	return true
}

// setPreAttach enters the pre-attach state for mt. It refuses non-commentable
// lines and anchors already carrying another comment with a notice, keeping
// any existing pre-attach state unchanged.
func (m *model) setPreAttach(mt diffLineMeta) bool {
	if !m.preAttachAllowed(mt) {
		return false
	}
	m.hasPreAttach = true
	m.preAttachOld, m.preAttachNew = mt.old, mt.new
	m.rebuildDiffDisplay()
	m.ensureDiffCursorVisible(m.diffVisibleRows())
	return true
}

// followCursorPreAttach keeps the pre-attach preview in sync with the cursor
// after any cursor movement. A commentable line with no conflicting comment
// and an unresolved current comment enters/updates the pre-attach preview;
// landing on a non-commentable or occupied line (or a resolved comment) clears
// the preview and returns to the bottom info card.
func (m *model) followCursorPreAttach() {
	if m.diffCur < 0 || m.diffCur >= len(m.diffMeta) {
		if m.hasPreAttach {
			m.clearPreAttach()
			m.rebuildDiffDisplay()
		}
		return
	}
	mt := m.diffMeta[m.diffCur]
	c, ok := m.commentByID(m.diffPath, m.reattachID)
	if !ok || c.Resolved || !mt.commentable || m.anyOtherCommentAtAnchor(m.diffPath, mt.old, mt.new, m.reattachID) {
		if m.hasPreAttach {
			m.clearPreAttach()
			m.rebuildDiffDisplay()
		}
		m.ensureDiffCursorVisible(m.diffVisibleRows())
		return
	}
	if m.hasPreAttach && m.preAttachOld == mt.old && m.preAttachNew == mt.new {
		return
	}
	m.hasPreAttach = true
	m.preAttachOld, m.preAttachNew = mt.old, mt.new
	m.rebuildDiffDisplay()
	m.ensureDiffCursorVisible(m.diffVisibleRows())
}

// preAttachCardLines renders the dashed preview card for the pre-attach target
// using the same content as the bottom info card (id, position, original line
// label, original quote and comment body).
func (m model) preAttachCardLines(width int) []string {
	if !m.hasPreAttach || m.reattachID == "" || m.diffPath == "" {
		return nil
	}
	c, ok := m.commentByID(m.diffPath, m.reattachID)
	if !ok {
		return nil
	}
	bodyH := m.bodyHeight()
	maxH := bodyH - 3
	if maxH < 1 {
		maxH = 1
	}
	if bodyH >= 2 && maxH > bodyH-1 {
		maxH = bodyH - 1
	}
	inner := commentContentWidth(width)
	idx, total := m.currentOutdatedIndex(c.ID)
	pos := ""
	if total > 0 && idx >= 0 {
		pos = " (" + itoa(idx+1) + "/" + itoa(total) + ")"
	}
	title := fg(m.theme.CommentMeta, commentIcon(m.opts.Icons)+" pre-attach "+c.ID+pos)
	if lbl := outdatedLocationLabel(c); lbl != "" {
		title += fg(m.theme.Dim, " · "+lbl)
	}
	top := m.dashedBoxTop(title, width)
	if maxH == 1 {
		return []string{top}
	}
	content := m.outdatedCardContent(c, inner)
	avail := maxH - 2
	if avail < 0 {
		avail = 0
	}
	if len(content) > avail {
		content = content[:avail]
	}
	lines := make([]string, 0, len(content)+2)
	lines = append(lines, top)
	for _, row := range content {
		lines = append(lines, m.dashedBoxRow(row, inner, width, m.theme.CommentBg))
	}
	lines = append(lines, m.dashedBoxBottom(width))
	return lines
}

// quoteBlockLines renders an original code quote as a Markdown blockquote:
// each line starts with "> " and wrapped continuation lines keep the prefix,
// fitting within inner columns. Tabs expand to 4 spaces.
func quoteBlockLines(quote string, inner int) []string {
	if quote == "" {
		return nil
	}
	q := strings.ReplaceAll(quote, "\t", "    ")
	width := inner - 2
	if width < 2 {
		width = 2
	}
	var out []string
	for _, ln := range wrapCommentLines(q, width) {
		out = append(out, "> "+ln)
	}
	return out
}

// outdatedCardContent builds the wrapped interior lines shared by the bottom
// info card and the pre-attach preview card: the Markdown blockquote of the
// original code line followed by the comment body.
func (m model) outdatedCardContent(c Comment, inner int) []string {
	var content []string
	for _, ln := range quoteBlockLines(c.Quote, inner) {
		content = append(content, fitWidth(fg(m.theme.Dim, ln), inner))
	}
	for _, ln := range wrapCommentLines(c.Text, inner) {
		content = append(content, fitWidth(fg(m.theme.CommentFg, ln), inner))
	}
	return content
}

// reattachInfoCardLines renders the fixed bottom info card for the current
// outdated comment: id + position + original line label in the header, the
// original code quote as a Markdown blockquote, and the wrapped comment body.
// Resolved comments reuse the existing resolved style (green ✓ resolved marker
// with a dim location label, same card colours). Its height is capped so the
// code viewport keeps at least 3 rows when the body allows it.
func (m model) reattachInfoCardLines(width int) []string {
	if m.reattachID == "" || m.diffPath == "" {
		return nil
	}
	c, ok := m.commentByID(m.diffPath, m.reattachID)
	if !ok {
		return nil
	}
	bodyH := m.bodyHeight()
	maxH := bodyH - 3
	if maxH < 1 {
		maxH = 1
	}
	if bodyH >= 2 && maxH > bodyH-1 {
		maxH = bodyH - 1
	}
	inner := commentContentWidth(width)
	idx, total := m.currentOutdatedIndex(c.ID)
	pos := ""
	if total > 0 && idx >= 0 {
		pos = " (" + itoa(idx+1) + "/" + itoa(total) + ")"
	}
	var title string
	loc := commentLocationShort(&c)
	if c.Resolved {
		title = fg(m.theme.Added, "✓ resolved") + fg(m.theme.Dim, " · "+c.ID+pos)
		if lbl := outdatedLocationLabel(c); lbl != "" {
			title += fg(m.theme.Dim, " · "+lbl)
		}
	} else {
		title = fg(m.theme.CommentMeta, commentIcon(m.opts.Icons)+" "+c.ID+pos)
		if lbl := outdatedLocationLabel(c); lbl != "" {
			title += fg(m.theme.Dim, " · "+lbl)
		}
	}
	_ = loc
	top := m.commentBoxTop(title, "", width)
	if maxH == 1 {
		return []string{top}
	}
	content := m.outdatedCardContent(c, inner)
	avail := maxH - 2
	if avail < 0 {
		avail = 0
	}
	if len(content) > avail {
		content = content[:avail]
	}
	lines := make([]string, 0, len(content)+2)
	lines = append(lines, top)
	for _, row := range content {
		lines = append(lines, m.commentBoxRow(row, inner, width, m.theme.CommentBg))
	}
	lines = append(lines, m.commentBoxBottom(width))
	return lines
}

// finishOutdatedAction advances the outdated processing mode after the current
// comment left the outdated list (reattached or deleted). It selects the next
// remaining outdated comment (resolved or unresolved) after the acted one in
// id order (wrapping to the smallest id), keeping the mode open, or exits the
// mode when none remain. An empty notice writes no status-bar message: the
// resulting card/list change is visible on screen already.
func (m *model) finishOutdatedAction(id, notice string) {
	m.pendingConfirm = confirmNone
	m.hasPreAttach = false
	m.preAttachOld, m.preAttachNew = 0, 0
	m.hoverRow, m.hoverCol, m.hoverChip, m.hoverQuick = 0, 0, 0, 0
	m.clickRow, m.lastClick, m.clickCode = -1, 0, -1
	targets := m.outdatedAllTargets(m.diffPath)
	if len(targets) > 0 {
		actedNum := commentIDNum(id)
		next := targets[0]
		for _, tid := range targets {
			if commentIDNum(tid) > actedNum {
				next = tid
				break
			}
		}
		m.reattachID = next
	} else {
		m.reattachID = ""
	}
	m.rebuildDiffDisplay()
	m.ensureDiffCursorVisible(m.diffVisibleRows())
	if notice != "" {
		m.setNotice(notice)
	}
}

// reattachCurrent moves the comment identified by m.reattachID onto the line
// under the diff cursor. It fails when the cursor is not on a commentable
// line or the target line already carries a different comment (active or
// outdated). On success the comment keeps its id and resolved state, gets its
// outdated state cleared, and is persisted.
func (m *model) reattachCurrent() (ok bool, targetLine string) {
	mt, valid := m.commentAtCursor()
	if !valid {
		return false, ""
	}
	id := m.reattachID
	c, exists := m.commentByID(m.diffPath, id)
	if !exists {
		return false, ""
	}
	if m.anyOtherCommentAtAnchor(m.diffPath, mt.old, mt.new, id) {
		return false, ""
	}
	c.Old, c.New = mt.old, mt.new
	c.Quote = m.lineQuote(mt)
	m.comments[m.diffPath][id] = c
	if m.outdatedComments != nil && m.outdatedComments[m.diffPath] != nil {
		delete(m.outdatedComments[m.diffPath], id)
		if len(m.outdatedComments[m.diffPath]) == 0 {
			delete(m.outdatedComments, m.diffPath)
		}
	}
	delete(m.foldedComments, foldKey(m.diffPath, id))
	m.persistComments()
	return true, commentLocationShort(&c)
}

// confirmReattachTarget attempts to reattach the current outdated comment to
// the anchor (old, new), following the same validation as Enter on a line:
// non-commentable lines and anchors already carrying another comment are
// refused with a notice and keep the mode and pre-attach state. On success it
// advances the mode (next comment or exit) and clears pre-attach.
func (m *model) confirmReattachTarget(old, new int) {
	if c, ok := m.commentByID(m.diffPath, m.reattachID); ok && c.Resolved {
		m.setNotice("resolved outdated comment cannot be attached")
		return
	}
	if old == 0 && new == 0 {
		m.setNotice("this line cannot be commented")
		return
	}
	mt := diffLineMeta{old: old, new: new, commentable: true}
	found := false
	for _, dm := range m.diffMeta {
		if dm.commentable && dm.old == old && dm.new == new {
			mt = dm
			found = true
			break
		}
	}
	if !found {
		m.setNotice("this line cannot be commented")
		return
	}
	if m.anyOtherCommentAtAnchor(m.diffPath, mt.old, mt.new, m.reattachID) {
		m.setNotice("target line already has a comment")
		return
	}
	id := m.reattachID
	c, exists := m.commentByID(m.diffPath, id)
	if !exists {
		m.setNotice("cannot reattach here")
		return
	}
	c.Old, c.New = mt.old, mt.new
	c.Quote = m.lineQuote(mt)
	m.comments[m.diffPath][id] = c
	if m.outdatedComments != nil && m.outdatedComments[m.diffPath] != nil {
		delete(m.outdatedComments[m.diffPath], id)
		if len(m.outdatedComments[m.diffPath]) == 0 {
			delete(m.outdatedComments, m.diffPath)
		}
	}
	delete(m.foldedComments, foldKey(m.diffPath, id))
	m.persistComments()
	m.finishOutdatedAction(id, "reattached "+id+" to "+commentLocationShort(&c))
}

// updateReattachKey handles keys while the outdated processing mode is
// active: cursor movement, Enter (reattach), s/S/Tab (skip), x (resolve),
// d (delete with confirmation) and Esc (exit). Every other key is consumed
// without triggering page shortcuts or opening the editor.
func (m model) updateReattachKey(k string) (tea.Model, tea.Cmd) {
	bodyH := m.bodyHeight()
	rows := m.diffVisibleRows()
	switch k {
	case "down", "j":
		m.moveDiffCursor(1)
		m.followCursorPreAttach()
	case "up", "k":
		m.moveDiffCursor(-1)
		m.followCursorPreAttach()
	case "ctrl+d", "pgdown", " ":
		m.moveDiffCursor(max(1, bodyH/2))
		m.followCursorPreAttach()
	case "ctrl+u", "pgup":
		m.moveDiffCursor(-max(1, bodyH/2))
		m.followCursorPreAttach()
	case "g", "home":
		m.diffCur = 0
		m.ensureDiffCursorVisible(rows)
		m.followCursorPreAttach()
	case "G", "end":
		m.diffCur = m.logicalLine(max(0, len(m.diffLines)-1))
		m.ensureDiffCursorVisible(rows)
		m.followCursorPreAttach()
	case "enter":
		if m.hasPreAttach {
			m.confirmReattachTarget(m.preAttachOld, m.preAttachNew)
			return m, nil
		}
		mt, ok := m.commentAtCursor()
		if !ok {
			m.setNotice("this line cannot be commented")
			return m, nil
		}
		m.confirmReattachTarget(mt.old, mt.new)
	case "s", "tab":
		m.clearPreAttach()
		targets := m.outdatedAllTargets(m.diffPath)
		if len(targets) == 0 {
			m.finishOutdatedAction(m.reattachID, "no outdated comment")
			return m, nil
		}
		idx, _ := m.currentOutdatedIndex(m.reattachID)
		next := 0
		if idx >= 0 {
			next = (idx + 1) % len(targets)
		}
		m.reattachID = targets[next]
		m.rebuildDiffDisplay()
		m.ensureDiffCursorVisible(m.diffVisibleRows())
	case "S", "shift+tab":
		m.clearPreAttach()
		targets := m.outdatedAllTargets(m.diffPath)
		if len(targets) == 0 {
			m.finishOutdatedAction(m.reattachID, "no outdated comment")
			return m, nil
		}
		idx, _ := m.currentOutdatedIndex(m.reattachID)
		prev := len(targets) - 1
		if idx >= 0 {
			prev = (idx - 1 + len(targets)) % len(targets)
		}
		m.reattachID = targets[prev]
		m.rebuildDiffDisplay()
		m.ensureDiffCursorVisible(m.diffVisibleRows())
	case "x":
		if m.hasPreAttach {
			m.clearPreAttach()
			m.rebuildDiffDisplay()
		}
		id := m.reattachID
		resolved, found := m.toggleResolveCommentByID(m.diffPath, id)
		if !found {
			m.setNotice("cannot resolve outdated comment")
			return m, nil
		}
		// Resolving or reopening keeps the comment in the loop and keeps the
		// current item selected; only the card style changes. A reopened
		// (now attachable) comment follows the cursor into pre-attach when the
		// cursor is on an eligible line.
		m.rebuildDiffDisplay()
		m.ensureDiffCursorVisible(m.diffVisibleRows())
		if !resolved {
			m.followCursorPreAttach()
		}
	case "d":
		if m.hasPreAttach {
			m.clearPreAttach()
			m.rebuildDiffDisplay()
		}
		m.pendingConfirm = confirmDeleteComment
	case "esc":
		if m.hasPreAttach {
			m.clearPreAttach()
			m.rebuildDiffDisplay()
			m.ensureDiffCursorVisible(m.diffVisibleRows())
			return m, nil
		}
		m.reattachID = ""
		m.pendingConfirm = confirmNone
		m.clickRow, m.lastClick, m.clickCode = -1, 0, -1
	}
	return m, nil
}

// ---------- export ----------

// formatComments renders the given comments as compact Markdown for
// LLM-based fixes. Comments are ordered by path and then by line number, and
// grouped under one heading per file so the path is not repeated for each
// comment. Each entry carries its stable comment id alongside the line
// anchors (new and/or old), the quoted source line and the comment body; the
// caller passes only active unresolved comments.
func formatComments(repoName string, source, target git.Ref, mode git.CompareMode, comments map[string]map[string]Comment) string {
	type item struct {
		path string
		c    Comment
	}
	var items []item
	for path, byID := range comments {
		for _, c := range byID {
			if c.Resolved {
				continue
			}
			items = append(items, item{path: path, c: c})
		}
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].path != items[j].path {
			return items[i].path < items[j].path
		}
		li, lj := commentLine(items[i].c), commentLine(items[j].c)
		if li != lj {
			return li < lj
		}
		return commentIDNum(items[i].c.ID) < commentIDNum(items[j].c.ID)
	})
	var b strings.Builder
	fmt.Fprintf(&b, "# diffwalk review comments\n")
	fmt.Fprintf(&b, "repo: %s | source: %s | target: %s | compare: %s | comments: %d\n",
		repoName, source.Label(), target.Label(), mode, len(items))
	lastPath := ""
	for _, it := range items {
		if it.path != lastPath {
			b.WriteString("\n## ")
			b.WriteString(it.path)
			b.WriteByte('\n')
			lastPath = it.path
		}
		b.WriteString("\n### ")
		if it.c.ID != "" {
			b.WriteString("[" + it.c.ID + "] ")
		}
		var loc []string
		if it.c.New > 0 {
			loc = append(loc, "new:"+itoa(it.c.New))
		}
		if it.c.Old > 0 {
			loc = append(loc, "old:"+itoa(it.c.Old))
		}
		b.WriteString(strings.Join(loc, " "))
		b.WriteByte('\n')
		if it.c.Quote != "" {
			b.WriteString("> " + it.c.Quote + "\n")
		}
		b.WriteString("\n")
		b.WriteString(strings.TrimRight(it.c.Text, "\n"))
		b.WriteString("\n")
	}
	return b.String()
}

func commentLine(c Comment) int {
	if c.New > 0 {
		return c.New
	}
	return c.Old
}

// clipboardSequence returns the OSC 52 sequence that writes text to the system
// clipboard. Inside tmux the sequence is wrapped in tmux's DCS passthrough
// form so it reaches the outer terminal.
func clipboardSequence(text string) string {
	seq := ansi.SetSystemClipboard(text)
	if os.Getenv("TMUX") != "" {
		return "\x1bPtmux;\x1b" + seq + "\x1b\\"
	}
	return seq
}

// commentsCopyPath is where the exported comments Markdown is saved.
func (m model) commentsCopyPath() string {
	if m.commentsDir != "" {
		return filepath.Join(m.commentsDir, "comments.md")
	}
	if m.repo == nil {
		return ""
	}
	return filepath.Join(m.repo.GitDir(), "diffwalk", "comments.md")
}

// writeCommentsCopy writes text to the git-dir copy atomically.
func (m model) writeCommentsCopy(text string) (string, error) {
	path := m.commentsCopyPath()
	if path == "" {
		return "", fmt.Errorf("no repository for comments copy")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return path, err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(text), 0o644); err != nil {
		return path, err
	}
	if err := os.Rename(tmp, path); err != nil {
		return path, err
	}
	return path, nil
}

// exportableComments returns a copy of the current range's active unresolved
// comments, keyed by path and id. Outdated and resolved comments are skipped.
func (m model) exportableComments() map[string]map[string]Comment {
	out := map[string]map[string]Comment{}
	for path, byFile := range m.comments {
		for id, c := range byFile {
			if c.Resolved || m.isOutdated(path, id) {
				continue
			}
			if out[path] == nil {
				out[path] = map[string]Comment{}
			}
			out[path][id] = c
		}
	}
	return out
}

// skippedCommentCounts returns how many resolved and outdated comments the
// current range skips on export/send, using the disjoint three-type counts:
// resolved only counts non-outdated resolved comments and outdated counts all
// outdated comments (including resolved outdated ones).
func (m model) skippedCommentCounts() (resolved, outdated int) {
	c := m.rangeCommentCounts()
	return c.Resolved, c.Outdated
}

// skipSummary renders " (M resolved, K outdated skipped)" for notices.
func skipSummary(resolved, outdated int) string {
	var parts []string
	if resolved > 0 {
		parts = append(parts, fmt.Sprintf("%d resolved", resolved))
	}
	if outdated > 0 {
		parts = append(parts, fmt.Sprintf("%d outdated", outdated))
	}
	if len(parts) == 0 {
		return ""
	}
	return " (" + strings.Join(parts, ", ") + " skipped)"
}

// noActiveNotice explains why export/send has nothing to do, using the
// three-type vocabulary (open / resolved / outdated).
func (m model) noActiveNotice() string {
	c := m.rangeCommentCounts()
	if c.Total() == 0 {
		return "no comments"
	}
	if c.Open == 0 && c.Outdated > 0 {
		return fmt.Sprintf("no open comments (%d outdated)", c.Outdated)
	}
	return "no open comments"
}

// exportText builds the current range's export text and reports whether any
// open (active unresolved) comments exist.
func (m model) exportText() (string, bool) {
	if m.rangeCommentCounts().Open == 0 {
		return "", false
	}
	repoName := m.projectName()
	return formatComments(repoName, m.source, m.target, m.compare, m.exportableComments()), true
}

// exportComments copies all comments to the clipboard (OSC 52), writes the
// git-dir copy, and sets the notice.
func (m *model) exportComments() {
	text, ok := m.exportText()
	if !ok {
		m.setNotice(m.noActiveNotice() + " to export")
		return
	}
	n := m.rangeCommentCounts().Open
	resolved, outdated := m.skippedCommentCounts()
	out := m.clipOut
	if out == nil {
		out = os.Stdout
	}
	_, _ = io.WriteString(out, clipboardSequence(text))
	path, err := m.writeCommentsCopy(text)
	m.exported = text
	if err != nil {
		m.setNotice(fmt.Sprintf("exported %d comments to clipboard; copy failed: %v", n, err))
		return
	}
	note := fmt.Sprintf("exported %d comments", n) + skipSummary(resolved, outdated)
	m.setNotice(note + " → " + shortHome(path))
}

// commentAtCursor reports the comment and metadata for the current diff line.
func (m model) commentAtCursor() (diffLineMeta, bool) {
	if m.diffCur < 0 || m.diffCur >= len(m.diffMeta) {
		return diffLineMeta{}, false
	}
	mt := m.diffMeta[m.diffCur]
	if !mt.commentable {
		return mt, false
	}
	return mt, true
}

// updateCommentEditor routes a key to the open editor. The editor receives the
// raw tea.KeyMsg (not the string form) so pasted multi-rune text and Alt+Enter
// can be told apart.
func (m model) updateCommentEditor(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// Ctrl+C keeps its global quit meaning.
	if msg.Type == tea.KeyCtrlC {
		return m, tea.Quit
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

// ansiTruncatePlain clips a plain (no ANSI) string to at most width columns.
func ansiTruncatePlain(s string, width int) string {
	if width <= 0 {
		return ""
	}
	var b strings.Builder
	c := 0
	for _, r := range s {
		w := 1
		if isWide(r) {
			w = 2
		}
		if c+w > width {
			break
		}
		b.WriteRune(r)
		c += w
	}
	return b.String()
}
