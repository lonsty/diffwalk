package ui

import (
	"fmt"
	"os/exec"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/diff"
)

// diffDisplay is one row of the diff page's visible list: a code line, or one
// row of an inline comment card rendered directly below a commented code line.
type diffDisplay struct {
	codeIdx   int // index into diffLines (always valid)
	comment   *Comment
	isComment bool
	// cardRow is the 0-based visual row within the comment card (0 = header).
	cardRow int
	// cardRows is the total number of rows the card spreads over (1 when the
	// comment is folded or the card is a single-line summary).
	cardRows int
	// folded marks a collapsed comment card (a one-line summary).
	folded bool
	// foldedComment marks a code row whose comment is folded; folded comments
	// add no rows and are shown by highlighting the code line instead.
	foldedComment bool
	// isEditor marks an inline comment editor row rendered directly below the
	// code line being edited; cardRow/cardRows carry its visible row index
	// and total height. Editor rows replace the line's comment card while
	// the editor is open.
	isEditor bool
	// isPreAttach marks a row of the dashed pre-attach preview card rendered
	// below the pre-attach target code line; cardRow/cardRows carry its row
	// index and total height.
	isPreAttach bool
}

// commentCardRows is the card height for a comment at the current width: a
// top border, header, each wrapped body line, and a bottom border. Folded
// comments collapse to a single summary row.
func commentCardRows(text string, folded bool, width int) int {
	if folded {
		return 1
	}
	return 2 + len(wrapCommentLines(text, commentContentWidth(width)))
}

// commentContentWidth is the text width inside a comment card or editor box
// of the given total width: left/right borders and one column of padding on
// each side are excluded. Boxes span the diff area from its left edge, so a
// box of width W has content width W-4.
func commentContentWidth(width int) int {
	w := width - 4
	if w < 4 {
		w = 4
	}
	return w
}

// wrapCommentLines breaks a comment body into visible lines fitting width
// columns (display width aware), preserving the author's own line breaks.
func wrapCommentLines(text string, width int) []string {
	if width < 4 {
		width = 4
	}
	src := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	var out []string
	for _, ln := range src {
		if vw(ln) <= width {
			out = append(out, ln)
			continue
		}
		// Hard-wrap on rune boundaries; a comment is prose, not code, and
		// breaking exactly at the column keeps the card width predictable.
		cur := ""
		curW := 0
		for _, r := range ln {
			rw := 1
			if isWide(r) {
				rw = 2
			}
			if curW+rw > width && cur != "" {
				out = append(out, cur)
				cur, curW = "", 0
			}
			cur += string(r)
			curW += rw
		}
		out = append(out, cur)
	}
	if len(out) == 0 {
		out = []string{""}
	}
	return out
}

// openDiff switches to the diff page and starts an async load.
// Marking reviewed is immediate so the tree reflects it on return.
func (m *model) openDiff(n *diff.TreeNode) tea.Cmd {
	m.resetTransient()
	m.cur = pageDiff
	m.clickRow, m.lastClick = -1, 0
	m.diffPath = n.Path
	m.diffOldPath = ""
	if n.File != nil {
		m.diffOldPath = n.File.OldPath
	}
	m.diffFile = n.File
	m.diffOff = 0
	m.diffCur = 0
	m.diffRaw = ""
	m.diffLines = nil
	m.diffPlain = nil
	m.diffMeta = nil
	m.diffLineText = nil
	m.diffHunks = nil
	m.diffDisplay = nil
	m.foldedComments = nil
	m.reattachID = ""
	m.hasPreAttach = false
	m.preAttachOld, m.preAttachNew = 0, 0
	m.clickCode = -1
	m.diffLoading = true
	m.editor = commentEditor{}
	m.searchMode = false
	m.searchQuery = ""
	m.searchHits = nil
	m.searchIdx = 0
	// Marking a file reviewed happens once the load confirms its content
	// fingerprint; see applyDiffFingerprint. A file whose content changed
	// since it was marked reviewed is invalidated instead of re-marked.
	m.diffOpened = true
	return m.loadCmdMode(n.Path, true)
}

// loadCmd starts a refresh load for path; refresh loads never auto-mark a
// file reviewed.
func (m *model) loadCmd(path string) tea.Cmd {
	m.diffOpened = false
	return m.loadCmdMode(path, false)
}

// loadCmdMode starts an async diff load. opened marks the load as one
// triggered by opening a file (rather than refresh / full-file toggle), which
// lets applyDiffFingerprint mark an unreviewed file reviewed.
func (m *model) loadCmdMode(path string, opened bool) tea.Cmd {
	full := m.diffFull
	m.diffGen++
	gen := m.diffGen
	base, head := m.source.Rev(), m.target.Rev()
	oldPath := m.diffOldPath
	repo := m.repo
	width := m.diffWidth()
	themeName := m.theme.Name
	mode := m.compare
	source, target := m.source, m.target
	files := m.files
	comments := copyComments(m.comments)
	scope := m.rangeKey()
	return func() tea.Msg {
		raw, err := repo.FileDiff(mode, base, head, path, oldPath, full)
		if err != nil {
			return diffLoadedMsg{path: path, full: full, gen: gen, scope: scope, opened: opened, err: err}
		}
		fp := fingerprintsFor(repo, source, target, []string{path})[path]
		return diffLoadedMsg{
			path: path, full: full, gen: gen, raw: raw,
			text:        strings.Split(renderWithDelta(raw, width, themeName), "\n"),
			outdated:    computeOutdated(repo, source, target, files, comments),
			fingerprint: fp,
			opened:      opened,
			scope:       scope,
		}
	}
}

// copyComments shallow-copies the nested comment map for background
// goroutines that derive outdated state without racing the UI model.
func copyComments(src map[string]map[string]Comment) map[string]map[string]Comment {
	if src == nil {
		return nil
	}
	out := make(map[string]map[string]Comment, len(src))
	for path, byID := range src {
		cp := make(map[string]Comment, len(byID))
		for id, c := range byID {
			cp[id] = c
		}
		out[path] = cp
	}
	return out
}

// rerenderCmd re-renders the cached raw diff (after resize or mode toggle).
func (m *model) rerenderCmd() tea.Cmd {
	raw := m.diffRaw
	m.diffGen++
	gen := m.diffGen
	path := m.diffPath
	full := m.diffFull
	width := m.diffWidth()
	themeName := m.theme.Name
	m.diffLoading = true
	return func() tea.Msg {
		return diffLoadedMsg{
			path: path, full: full, gen: gen, raw: raw,
			text: strings.Split(renderWithDelta(raw, width, themeName), "\n"),
		}
	}
}

func (m model) diffWidth() int {
	w := m.width - 1
	if w < 40 {
		w = 40
	}
	return w
}

func (m *model) closeDiff() {
	m.resetTransient()
	m.cur = pageTree
	m.diffRaw, m.diffLoading, m.diffOpened = "", false, false
	m.diffLines = nil
	m.diffPlain = nil
	m.diffMeta = nil
	m.diffLineText = nil
	m.diffHunks = nil
	m.diffDisplay = nil
	m.foldedComments = nil
	m.reattachID = ""
	m.hasPreAttach = false
	m.preAttachOld, m.preAttachNew = 0, 0
	m.clickCode = -1
	m.diffOff = 0
	m.diffCur = 0
	m.diffPath, m.diffOldPath, m.diffFile = "", "", nil
	m.editor = commentEditor{}
	m.searchMode = false
	m.searchQuery = ""
	m.searchHits = nil
	m.searchIdx = 0
}

// applyDiffLoaded installs freshly rendered diff lines and rebuilds derived
// state: metadata, display rows, cursor and viewport.
func (m *model) applyDiffLoaded(text []string, raw string) {
	m.diffRaw = raw
	m.diffLines = text
	m.diffPlain = plainTexts(text)
	m.diffMeta = parseDiffMeta(m.diffPlain, m.diffWidth())
	m.diffLineText = parseRawDiffLineTexts(raw)
	m.diffHunks = findHunks(text)
	m.diffCur = m.logicalLine(clamp(m.diffCur, 0, max(0, len(m.diffLines)-1)))
	m.rebuildDiffDisplay()
	m.ensureDiffCursorVisible(m.diffVisibleRows())
	m.refreshSearch(true)
}

// lineQuote returns the complete original text of the code line at rendered
// row idx: from the raw diff when available (delta may wrap or truncate long
// lines), otherwise the rendered quote (trimmed of a trailing CR).
func (m model) lineQuote(mt diffLineMeta) string {
	if m.diffLineText != nil {
		if q, ok := m.diffLineText[anchorKey(mt.old, mt.new)]; ok {
			return normalizeQuote(q)
		}
	}
	return normalizeQuote(mt.quote)
}

// rebuildDiffDisplay builds the code rows plus inline comment cards and
// records each code line's display index.
func (m *model) rebuildDiffDisplay() {
	m.diffDisplay = m.diffDisplay[:0]
	m.diffCodePos = make([]int, len(m.diffLines))
	cardW := m.commentCardWidth()
	for i := range m.diffLines {
		m.diffCodePos[i] = len(m.diffDisplay)
		row := diffDisplay{codeIdx: i}
		var comment *Comment
		if c, ok := m.commentOnLine(i); ok {
			cc := c
			comment = &cc
			row.comment = comment
		}
		folded := false
		if comment != nil {
			folded = m.commentFolded(*comment)
			row.foldedComment = folded
		}
		m.diffDisplay = append(m.diffDisplay, row)
		// The inline editor follows the edited code line (its group's last
		// visual row) and replaces that line's comment card while open.
		editing := m.editor.open && i < len(m.diffMeta) && m.diffMeta[i].old == m.editor.old && m.diffMeta[i].new == m.editor.new
		if editing && m.diffMeta[i].groupEnd {
			rows := m.editorHeight()
			for r := 0; r < rows; r++ {
				m.diffDisplay = append(m.diffDisplay, diffDisplay{
					codeIdx:  i,
					isEditor: true,
					cardRow:  r,
					cardRows: rows,
				})
			}
			continue
		}
		// A wrapped code line spans several display rows (side-by-side
		// continuation rows inherit its anchor); the card is attached once,
		// below the last row of the group, never under every continuation.
		groupEnd := i >= len(m.diffMeta) || m.diffMeta[i].groupEnd
		if !editing && groupEnd && comment != nil && !folded {
			rows := commentCardRows(comment.Text, false, cardW)
			for r := 0; r < rows; r++ {
				m.diffDisplay = append(m.diffDisplay, diffDisplay{
					codeIdx:   i,
					comment:   comment,
					isComment: true,
					cardRow:   r,
					cardRows:  rows,
				})
			}
		}
		// The pre-attach preview card sits directly below the target line
		// (after its wrapped group) independent of any comment card state.
		if !editing && groupEnd && m.hasPreAttach && i < len(m.diffMeta) &&
			m.diffMeta[i].old == m.preAttachOld && m.diffMeta[i].new == m.preAttachNew {
			rows := len(m.preAttachCardLines(cardW))
			for r := 0; r < rows; r++ {
				m.diffDisplay = append(m.diffDisplay, diffDisplay{
					codeIdx:     i,
					isPreAttach: true,
					cardRow:     r,
					cardRows:    rows,
				})
			}
		}
	}
	m.diffOff = clamp(m.diffOff, 0, max(0, len(m.diffDisplay)-1))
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

// commentFolded reports whether c is collapsed in the current view. Resolved
// comments default to folded; foldedComments holds explicit per-comment
// overrides toggled from the UI.
func (m model) commentFolded(c Comment) bool {
	key := foldKey(m.diffPath, c.ID)
	if v, ok := m.foldedComments[key]; ok {
		return v
	}
	return c.Resolved
}

// toggleCommentFoldAt flips the folded state of the comment at old/new. It
// reports whether such a comment exists.
func (m *model) toggleCommentFoldAt(old, new int) bool {
	c, ok := m.commentFor(old, new)
	if !ok {
		return false
	}
	key := foldKey(m.diffPath, c.ID)
	cur := m.commentFolded(c)
	if m.foldedComments == nil {
		m.foldedComments = map[string]bool{}
	}
	m.foldedComments[key] = !cur
	m.rebuildDiffDisplay()
	m.ensureDiffCursorVisible(m.diffVisibleRows())
	return true
}

// toggleCommentFold folds or unfolds the comment under the cursor.
func (m *model) toggleCommentFold() bool {
	if m.diffCur < 0 || m.diffCur >= len(m.diffLines) {
		return false
	}
	c, ok := m.commentOnLine(m.diffCur)
	if !ok {
		return false
	}
	return m.toggleCommentFoldAt(c.Old, c.New)
}

// toggleAllCommentFold folds every comment on the current file when any is
// unfolded, otherwise unfolds every comment. Only active comments render as
// cards; outdated ones are left untouched. It returns whether any active
// comment exists and the new folded state.
func (m *model) toggleAllCommentFold() (folded, found bool) {
	byFile := m.comments[m.diffPath]
	active := make([]Comment, 0, len(byFile))
	for id, c := range byFile {
		if !m.isOutdated(m.diffPath, id) {
			active = append(active, c)
		}
	}
	if len(active) == 0 {
		return false, false
	}
	allFolded := true
	for _, c := range active {
		if !m.commentFolded(c) {
			allFolded = false
			break
		}
	}
	target := !allFolded
	if m.foldedComments == nil {
		m.foldedComments = map[string]bool{}
	}
	for _, c := range active {
		m.foldedComments[foldKey(m.diffPath, c.ID)] = target
	}
	m.rebuildDiffDisplay()
	m.ensureDiffCursorVisible(m.diffVisibleRows())
	return target, true
}

// diffViewport describes the diff page's visible display window. When the
// comment editor is open the diff body shrinks to diffVisibleRows().
func (m model) diffViewport() viewport {
	return viewport{height: m.diffVisibleRows(), prefix: 0}
}

// diffVisibleRows is how many body rows the diff content may use. The
// comment editor is inline in the display list, so it never shrinks the
// viewport; the outdated processing mode reserves the fixed bottom info card
// out of the body height instead.
func (m model) diffVisibleRows() int {
	return max(1, m.bodyHeight()-m.reattachInfoCardHeight())
}

// clampDiffOff keeps diffOff inside the display list for the current viewport.
func (m *model) clampDiffOff() {
	rows := m.diffVisibleRows()
	m.diffOff = clamp(m.diffOff, 0, max(0, len(m.diffDisplay)-rows))
}

// ensureDiffCursorVisible scrolls the viewport so the code line at diffCur is
// inside the visible display window.
func (m *model) ensureDiffCursorVisible(rows int) {
	if rows < 1 {
		rows = 1
	}
	if len(m.diffDisplay) == 0 {
		m.diffOff = 0
		return
	}
	if m.diffCur < 0 || m.diffCur >= len(m.diffCodePos) {
		return
	}
	pos := m.diffCodePos[m.diffCur]
	if pos < m.diffOff {
		m.diffOff = pos
	}
	if pos >= m.diffOff+rows {
		m.diffOff = pos - rows + 1
	}
	// With the inline editor open below diffCur, keep the edited code line
	// and the editor's active input row visible; the editor box sits directly
	// under the code line's group, so scroll just enough for the cursor row.
	if m.editor.open && m.diffCur < len(m.diffMeta) && m.diffMeta[m.diffCur].old == m.editor.old && m.diffMeta[m.diffCur].new == m.editor.new {
		edH := m.editorHeight()
		if curAbs, ok := m.editorCursorAbsRow(edH); ok {
			if curAbs >= m.diffOff+rows {
				m.diffOff = curAbs - rows + 1
			}
			if curAbs < m.diffOff {
				m.diffOff = curAbs
			}
			// Keep the edited code line above the editor when both fit;
			// otherwise the cursor row wins.
			if m.diffOff > pos && curAbs-pos < rows {
				m.diffOff = pos
			}
		}
	}
	m.diffOff = clamp(m.diffOff, 0, max(0, len(m.diffDisplay)-rows))
}

// moveDiffCursor moves the current line cursor by delta logical lines and
// keeps it visible. A wrapped code line (numbered row plus side-by-side
// continuation rows) counts as one logical line, so j/k step over the whole
// group instead of landing on continuation rows the highlight already covers.
func (m *model) moveDiffCursor(delta int) {
	if len(m.diffLines) == 0 {
		m.diffCur = 0
		return
	}
	m.diffCur = clamp(m.diffCur, 0, len(m.diffLines)-1)
	if delta != 0 {
		step, n := 1, delta
		if delta < 0 {
			step, n = -1, -delta
		}
		for i := 0; i < n; i++ {
			next := m.logicalLineByDelta(m.diffCur, step)
			if next == m.diffCur {
				break
			}
			m.diffCur = next
		}
	}
	m.diffCur = m.logicalLine(m.diffCur)
	m.ensureDiffCursorVisible(m.diffVisibleRows())
}

// scrollDiff moves the viewport by n display rows (mouse wheel). The line
// cursor stays where it is: wheel scrolling browses the diff without changing
// the selected line, and only keyboard navigation brings the cursor back into
// view.
func (m *model) scrollDiff(n int) {
	m.diffOff += n
	m.clampDiffOff()
}

// diffTop returns the first display row drawn in the diff viewport. Rendering
// and mouse hit-testing both use it, so a wheel scroll that leaves the cursor
// outside the window can never make clicks map to the wrong row.
func (m model) diffTop() int {
	rows := m.diffVisibleRows()
	return clamp(m.diffOff, 0, max(0, len(m.diffDisplay)-rows))
}

func (m model) updateDiff(k string) (tea.Model, tea.Cmd) {
	if m.reattachID != "" {
		return m.updateReattachKey(k)
	}
	bodyH := m.bodyHeight()
	rows := m.diffVisibleRows()
	switch k {
	case "down", "j":
		m.moveDiffCursor(1)
	case "up", "k":
		m.moveDiffCursor(-1)
	case "ctrl+d", "pgdown", " ":
		m.moveDiffCursor(max(1, bodyH/2))
	case "ctrl+u", "pgup":
		m.moveDiffCursor(-max(1, bodyH/2))
	case "g", "home":
		m.diffCur = 0
		m.ensureDiffCursorVisible(rows)
	case "G", "end":
		m.diffCur = m.logicalLine(max(0, len(m.diffLines)-1))
		m.ensureDiffCursorVisible(rows)

	// n/N navigate search matches only (vim/less convention); when there is
	// no active search match they do nothing. File switching is J/K only.
	case "n":
		if len(m.searchQuery) > 0 && len(m.searchHits) > 0 {
			m.jumpMatch(1)
		}
		return m, nil
	case "N":
		if len(m.searchQuery) > 0 && len(m.searchHits) > 0 {
			m.jumpMatch(-1)
		}
		return m, nil
	case "J":
		return m, m.gotoAdjacentFile(1)
	case "K":
		return m, m.gotoAdjacentFile(-1)

	case "/":
		m.searchMode = true
		m.searchQuery = ""
		m.searchHits = nil
		m.searchIdx = 0
		return m, nil
	case "enter":
		if m.searchMode {
			m.searchMode = false // keep the query and highlights
			return m, nil
		}
	case "esc":
		if m.searchMode || m.searchQuery != "" {
			m.searchMode = false
			m.searchQuery = ""
			m.searchHits = nil
			m.searchIdx = 0
			return m, nil
		}
		m.closeDiff()
		return m, nil
	case "backspace":
		if m.searchMode && m.searchQuery != "" {
			r := []rune(m.searchQuery)
			m.searchQuery = string(r[:len(r)-1])
			m.refreshSearch(true)
		}

	// hunk navigation
	case "]":
		m.jumpHunk(1)
	case "[":
		m.jumpHunk(-1)

	case "f":
		m.diffFull = !m.diffFull
		m.diffOff = 0
		m.diffCur = 0
		m.diffFile = m.fileAt(m.diffPath)
		return m, m.loadCmd(m.diffPath)

	case "c":
		// Switch compare mode: the change list itself changes, so return to
		// the tree after reloading it.
		m.compare = otherCompare(m.compare)
		m.closeDiff()
		m.cursor, m.offset = 0, 0
		m.setNotice("compare: " + m.compareLabel())
		return m, m.reloadCmd()

	case "i":
		return m, m.openCommentEditor()

	case "m":
		if !m.startReattach() {
			m.setNotice("no outdated comment in this file")
			return m, nil
		}
		m.clickRow, m.lastClick, m.clickCode = -1, 0, -1
		m.rebuildDiffDisplay()
		m.ensureDiffCursorVisible(m.diffVisibleRows())

	case "r":
		m.reattachID = ""
		m.hasPreAttach = false
		m.preAttachOld, m.preAttachNew = 0, 0
		m.searchMode = false
		m.searchQuery = ""
		m.searchHits = nil
		m.searchIdx = 0
		m.hoverRow, m.hoverCol, m.hoverChip, m.hoverQuick = 0, 0, 0, 0
		m.diffLoading = true
		return m, m.loadCmd(m.diffPath)

	case "}":
		m.jumpComment(1)
		return m, nil
	case "{":
		m.jumpComment(-1)
		return m, nil

	case "z":
		folded, ok := m.toggleAllCommentFold()
		if !ok {
			m.setNotice("no comments in this file")
			return m, nil
		}
		if folded {
			m.setNotice("all comments folded")
		} else {
			m.setNotice("all comments unfolded")
		}
		return m, nil

	case "x":
		if c, ok := m.commentOnLine(m.diffCur); ok {
			delete(m.foldedComments, foldKey(m.diffPath, c.ID))
		}
		resolved, ok := m.toggleCommentResolved()
		if !ok {
			m.setNotice("no comment on this line")
			return m, nil
		}
		m.rebuildDiffDisplay()
		m.ensureDiffCursorVisible(m.diffVisibleRows())
		if resolved {
			m.setNotice("comment resolved")
		} else {
			m.setNotice("comment reopened")
		}
		return m, nil

	case "d":
		if _, ok := m.commentOnLine(m.diffCur); !ok {
			m.setNotice("no comment on this line")
			return m, nil
		}
		// Arm the confirmation; handleKey performs the delete when d is
		// pressed again.
		m.pendingConfirm = confirmDeleteComment
		return m, nil

	case "y":
		m.exportComments()
		return m, nil

	case "Y":
		return m.openClaudePicker()
	}
	return m, nil
}

// jumpComment moves the cursor to the next (dir>0) or previous (dir<0)
// commented code line in the current file, wrapping at the ends. It includes
// folded and resolved comments and unfolds a folded comment when the cursor
// lands on it so the card is visible. With no comments it reports a notice
// and leaves the cursor alone.
func (m *model) jumpComment(dir int) {
	if m.diffPath == "" || len(m.comments[m.diffPath]) == 0 {
		m.setNotice("no comments in this file")
		return
	}
	var lines []int
	for i, mt := range m.diffMeta {
		// Continuation rows share the group start's anchors; counting only
		// the group start keeps a wrapped comment one stop, not several.
		if !mt.commentable || mt.continuation {
			continue
		}
		if _, ok := m.commentFor(mt.old, mt.new); ok {
			lines = append(lines, i)
		}
	}
	if len(lines) == 0 {
		m.setNotice("no comments in view")
		return
	}
	cur := m.logicalLine(clamp(m.diffCur, 0, max(0, len(m.diffMeta)-1)))
	next := lines[0]
	if dir > 0 {
		found := false
		for _, ln := range lines {
			if ln > cur {
				next = ln
				found = true
				break
			}
		}
		if !found {
			next = lines[0]
		}
	} else {
		found := false
		for i := len(lines) - 1; i >= 0; i-- {
			if lines[i] < cur {
				next = lines[i]
				found = true
				break
			}
		}
		if !found {
			next = lines[len(lines)-1]
		}
	}
	m.diffCur = m.logicalLine(next)
	mt := m.diffMeta[next]
	if c, ok := m.commentFor(mt.old, mt.new); ok && m.commentFolded(c) {
		if m.foldedComments == nil {
			m.foldedComments = map[string]bool{}
		}
		m.foldedComments[foldKey(m.diffPath, c.ID)] = false
		m.rebuildDiffDisplay()
	}
	m.ensureDiffCursorVisible(m.diffVisibleRows())
}

// disableMouseCmd turns off terminal mouse reporting while the comment editor
// is open so the terminal's native text selection works; enableMouseCmd
// restores the app's all-motion reporting when the editor closes.
func disableMouseCmd() tea.Cmd { return func() tea.Msg { return tea.DisableMouse() } }

func enableMouseCmd() tea.Cmd { return func() tea.Msg { return tea.EnableMouseAllMotion() } }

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
		text = c.Text
	}
	m.resetTransient()
	m.editor = commentEditor{open: true, path: m.diffPath, old: mt.old, new: mt.new, quote: m.lineQuote(mt)}
	m.editor.setText(text)
	// The editor is an inline row below the target line; rebuild and keep the
	// edited line plus the editor cursor visible.
	m.rebuildEditorDisplay()
	return disableMouseCmd()
}

// saveEditor writes or deletes the comment from the editor's text and
// re-enables mouse reporting for the closed editor.
func (m *model) saveEditor() tea.Cmd {
	body := strings.TrimSpace(m.editor.text())
	m.setComment(m.editor.old, m.editor.new, m.editor.quote, body)
	m.editor = commentEditor{}
	m.rebuildDiffDisplay()
	m.ensureDiffCursorVisible(m.diffVisibleRows())
	if body == "" {
		m.setNotice("comment removed")
	} else {
		m.setNotice("comment saved")
	}
	return enableMouseCmd()
}

// jumpHunk moves the cursor to the next/prev hunk start, clamped at the
// boundaries.
func (m *model) jumpHunk(dir int) {
	if len(m.diffHunks) == 0 {
		return
	}
	cur := m.diffCur
	if dir > 0 {
		next := len(m.diffHunks) - 1
		for i, h := range m.diffHunks {
			if h > cur {
				next = i
				break
			}
		}
		if m.diffHunks[next] <= cur {
			return
		}
		m.diffCur = m.logicalLine(m.diffHunks[next])
	} else {
		prev := 0
		for i := len(m.diffHunks) - 1; i >= 0; i-- {
			if m.diffHunks[i] < cur {
				prev = i
				break
			}
		}
		if m.diffHunks[prev] >= cur {
			return
		}
		m.diffCur = m.logicalLine(m.diffHunks[prev])
	}
	m.ensureDiffCursorVisible(m.diffVisibleRows())
}

// refreshSearch recomputes matches for the current query. If moveToHit is
// true, the viewport jumps to the current match.
func (m *model) refreshSearch(moveToHit bool) {
	q := strings.ToLower(m.searchQuery)
	if q == "" {
		m.searchHits = nil
		m.searchIdx = 0
		return
	}
	m.searchHits = m.searchHits[:0]
	for i, pl := range m.diffPlain {
		if strings.Contains(strings.ToLower(pl), q) {
			m.searchHits = append(m.searchHits, i)
		}
	}
	if m.searchIdx >= len(m.searchHits) {
		m.searchIdx = 0
	}
	if moveToHit && len(m.searchHits) > 0 {
		m.scrollToLine(m.searchHits[m.searchIdx])
	}
}

func (m *model) jumpMatch(dir int) {
	if len(m.searchHits) == 0 {
		return
	}
	n := len(m.searchHits)
	m.searchIdx = (m.searchIdx + dir + n) % n
	m.scrollToLine(m.searchHits[m.searchIdx])
}

// scrollToLine makes line visible and places the cursor on it.
func (m *model) scrollToLine(line int) {
	if len(m.diffLines) == 0 {
		return
	}
	line = clamp(line, 0, len(m.diffLines)-1)
	m.diffCur = m.logicalLine(line)
	m.ensureDiffCursorVisible(m.diffVisibleRows())
}

// gotoAdjacentFile jumps to the next/previous file in the visible list.
func (m *model) gotoAdjacentFile(dir int) tea.Cmd {
	if m.diffPath == "" {
		return nil
	}
	var list []*diff.TreeNode
	var positions []int
	for i, r := range m.rows {
		if !r.Node.IsDir {
			list = append(list, r.Node)
			positions = append(positions, i)
		}
	}
	idx := -1
	for i, n := range list {
		if n.Path == m.diffPath {
			idx = i
			break
		}
	}
	if idx < 0 {
		return nil
	}
	nx := idx + dir
	if nx < 0 || nx >= len(list) {
		return nil
	}
	m.cursor = positions[nx]
	return m.openDiff(list[nx])
}

// deltaArgs are the flags delta is invoked with. --no-gitconfig isolates the
// output from the user's [delta] git config: a custom line-number format or
// side-by-side switch there would otherwise override the defaults diffwalk's
// line-number parser depends on. The theme is passed explicitly for the same
// reason and so the diff matches diffwalk's own colours. True colour is left
// on for the best-looking diff; delta decides from the terminal environment.
func deltaArgs(width int, themeName string) []string {
	args := []string{"--paging=never", "--no-gitconfig", "--width", fmt.Sprint(width),
		"--file-style=omit", "--hunk-header-style=raw",
		"--file-decoration-style=omit", "--hunk-header-decoration-style=omit",
		"--line-numbers", "--line-fill-method=ansi",
		"--tabs", "4",
	}
	if themeName == "light" {
		args = append(args, "--light")
	} else {
		args = append(args, "--dark")
	}
	if width >= 150 {
		args = append(args, "--side-by-side")
	}
	return args
}

// renderWithDelta formats a raw diff with delta when available, keeping the
// hunk header line so hunk jumps can find it. Without delta the raw unified
// diff (which has its own @@ headers) is used.
func renderWithDelta(rawDiff string, width int, themeName string) string {
	if strings.TrimSpace(rawDiff) == "" {
		return "(no changes)"
	}
	cmd := exec.Command("delta", deltaArgs(width, themeName)...)
	cmd.Stdin = strings.NewReader(rawDiff)
	out, err := cmd.Output()
	if err != nil {
		return rawDiff
	}
	return strings.TrimRight(string(out), "\n")
}

// findHunks returns the rendered line indices that start a hunk (a line whose
// visible text begins with "@@ ").
func findHunks(lines []string) []int {
	var out []int
	for i, ln := range lines {
		if strings.HasPrefix(stripANSI(ln), "@@ ") || stripANSI(ln) == "@@" {
			out = append(out, i)
		}
	}
	return out
}

// ---------- diff view ----------

func (m model) viewDiff() string {
	bodyH := m.bodyHeight()
	diffRows := m.diffVisibleRows()
	w := m.diffWidth() // diff render width (delta width)
	boxW := m.commentCardWidth()

	m.clampDiffOff()
	end := min(len(m.diffDisplay), m.diffOff+diffRows)
	view := make([]string, 0, bodyH)
	// A new empty file renders as a header-only diff, which delta prints as
	// nothing at all; treat "no visible line" as empty rather than showing a
	// blank pane.
	empty := !m.diffLoading && len(m.diffLines) == 0
	if !empty && !m.diffLoading {
		empty = true
		for _, ln := range m.diffLines {
			if t := strings.TrimSpace(stripANSI(ln)); t != "" && t != "(no changes)" {
				empty = false
				break
			}
		}
	}
	if empty {
		view = append(view, centerBlock([]string{
			fg(m.theme.Body, "no changes in this file"),
			fg(m.theme.Dim, m.diffDetail()+" · "+m.diffMode()),
			fg(m.theme.Faint, "f switch whole file / changed hunks"),
		}, w, diffRows)...)
	} else {
		for dispIdx := m.diffOff; dispIdx < end; dispIdx++ {
			d := m.diffDisplay[dispIdx]
			line := m.diffLines[d.codeIdx]
			if m.searchQuery != "" && !d.isComment && !d.isEditor {
				line = m.highlightLine(line, d.codeIdx)
			}
			if d.isEditor {
				view = append(view, m.renderEditorRow(d, boxW))
				continue
			}
			if d.isPreAttach {
				view = append(view, m.renderPreAttachRow(d, boxW))
				continue
			}
			if d.isComment {
				hovered := m.hoverRow == dispIdx+1
				view = append(view, m.renderCommentCardRow(d, boxW, hovered))
				continue
			}
			selected := m.sameCommentLine(d.codeIdx, m.diffCur)
			hovered := m.hoverRow == dispIdx+1
			if selected || hovered || d.foldedComment {
				line = fitWidth(line, w)
			}
			if !selected && !hovered && d.foldedComment {
				line = applyBg(line, m.theme.CommentLine)
			} else {
				line = withHover(line, selected, hovered, m.theme)
			}
			view = append(view, clip(line, w))
		}
		for len(view) < diffRows {
			view = append(view, "")
		}
	}
	// The outdated processing mode pins its info card to the bottom of the
	// body; the code viewport above already excludes those rows. In
	// pre-attach the bottom card is hidden in favour of the inline preview.
	if m.reattachID != "" && !m.diffLoading && !m.hasPreAttach {
		card := m.reattachInfoCardLines(boxW)
		if len(card) > bodyH {
			card = card[:bodyH]
		}
		if len(view)+len(card) > bodyH {
			view = view[:max(0, bodyH-len(card))]
		}
		view = append(view, card...)
	}
	return m.scaffold(strings.Join(view, "\n"))
}

// commentBoxTop renders the rounded top border of a comment card or editor
// box: the left/right border colour, a styled title segment, an optional
// location label, and the dashed rule filling up to the corner.
func (m model) commentBoxTop(title, loc string, width int) string {
	bc := m.theme.CommentBorder
	label := fg(bc, "╭─ ") + title
	if loc != "" {
		label += fg(m.theme.Dim, "  "+loc)
	}
	label += fg(bc, " ")
	used := vw(stripANSI(label))
	rule := max(0, width-used-1)
	return trimWidth(label+fg(bc, strings.Repeat("─", rule)+"╮"), width)
}

// commentBoxBottom renders the rounded bottom border of a card/editor box.
func (m model) commentBoxBottom(width int) string {
	rule := strings.Repeat("─", max(0, width-2))
	return trimWidth(fg(m.theme.CommentBorder, "╰"+rule+"╯"), width)
}

// commentBoxRow wraps one interior row in the side borders and fills the
// whole interior (one column of padding on each side) with bg. content must
// already fit inner columns.
func (m model) commentBoxRow(content string, inner, width int, bg string) string {
	row := fg(m.theme.CommentBorder, "│") + bgc(bg, " "+content+" ") + fg(m.theme.CommentBorder, "│")
	return trimWidth(row, width)
}

// dashedBoxTop renders the dashed variant of commentBoxTop used by the
// pre-attach preview card: light dashed corners/rule with the same title
// layout.
func (m model) dashedBoxTop(title string, width int) string {
	bc := m.theme.CommentBorder
	label := fg(bc, "╭┄ ") + title + fg(bc, " ")
	used := vw(stripANSI(label))
	rule := max(0, width-used-1)
	return trimWidth(label+fg(bc, strings.Repeat("┄", rule)+"╮"), width)
}

// dashedBoxBottom renders the dashed bottom border of the pre-attach card.
func (m model) dashedBoxBottom(width int) string {
	rule := strings.Repeat("┄", max(0, width-2))
	return trimWidth(fg(m.theme.CommentBorder, "╰"+rule+"╯"), width)
}

// dashedBoxRow wraps one interior row of the pre-attach card with dashed side
// borders and the comment background.
func (m model) dashedBoxRow(content string, inner, width int, bg string) string {
	row := fg(m.theme.CommentBorder, "┆") + bgc(bg, " "+content+" ") + fg(m.theme.CommentBorder, "┆")
	return trimWidth(row, width)
}

// renderPreAttachRow renders one row of the dashed pre-attach preview card
// below the pre-attach target line.
func (m model) renderPreAttachRow(d diffDisplay, width int) string {
	lines := m.preAttachCardLines(width)
	if d.cardRow < 0 || d.cardRow >= len(lines) {
		return ""
	}
	return lines[d.cardRow]
}

// renderCommentCardRow renders one row of an inline comment card. Cards mimic
// GitHub's PR review comment box: a complete rounded border, a header with the
// shared comment icon and line label, wrapped body lines on the theme's
// comment background filling the interior between the borders, and a rounded
// bottom border. Folded comments add no rows (their code line is highlighted
// instead).
func (m model) renderCommentCardRow(d diffDisplay, width int, hovered bool) string {
	c := d.comment
	if c == nil {
		return ""
	}
	bg := m.theme.CommentBg
	if hovered {
		bg = m.theme.CommentHoverBg
	}
	inner := commentContentWidth(width)
	switch d.cardRow {
	case 0:
		// Top border: ╭─ 󰆉 new 2 ──────╮ (resolved: ✓ resolved · new 2)
		loc := commentLocationShort(c)
		var marker string
		if c.Resolved {
			marker = fg(m.theme.Added, "✓ resolved") + fg(m.theme.Dim, " · "+loc)
		} else {
			marker = fg(m.theme.CommentMeta, commentIcon(m.opts.Icons)+" "+loc)
		}
		return m.commentBoxTop(marker, "", width)
	case d.cardRows - 1:
		return m.commentBoxBottom(width)
	default:
		lines := wrapCommentLines(c.Text, inner)
		idx := d.cardRow - 1
		text := ""
		if idx >= 0 && idx < len(lines) {
			text = lines[idx]
		}
		textColor := m.theme.CommentFg
		if c.Resolved {
			textColor = m.theme.Dim
		}
		body := fitWidth(fg(textColor, text), inner)
		return m.commentBoxRow(body, inner, width, bg)
	}
}

// commentLocationShort returns the compact line label for card/editor
// headers: "new 42" when available, otherwise "old 40".
func commentLocationShort(c *Comment) string {
	if c.New > 0 {
		return "new " + itoa(c.New)
	}
	if c.Old > 0 {
		return "old " + itoa(c.Old)
	}
	return ""
}

// clipPlain clips a plain (no ANSI) string to width columns.
func clipPlain(s string, width int) string {
	if width <= 0 {
		return ""
	}
	if vw(s) <= width {
		return s
	}
	return ansiTruncatePlain(s, width-1)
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
		loc := commentLocationShort(&Comment{Old: e.old, New: e.new})
		head := fg(m.theme.CommentMeta, commentIcon(m.opts.Icons)+" "+loc)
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

func matchDisplay(hits []int, idx int) int {
	if len(hits) == 0 {
		return 0
	}
	return idx + 1
}

// highlightLine wraps every occurrence of the query in line with the search
// background, using the current match colour for the selected hit.
func (m model) highlightLine(line string, lineIdx int) string {
	q := strings.ToLower(m.searchQuery)
	if q == "" {
		return line
	}
	plain := m.diffPlain[lineIdx]
	low := strings.ToLower(plain)
	if !strings.Contains(low, q) {
		return line
	}
	// Map match positions onto the original ANSI-bearing line by walking it
	// and counting visible runes, inserting SGR at the right boundaries.
	isCurrent := len(m.searchHits) > 0 && m.searchIdx < len(m.searchHits) &&
		m.searchHits[m.searchIdx] == lineIdx

	plainRunes := []rune(plain)
	lowRunes := []rune(low)
	qRunes := []rune(q)

	// Build visible-text offsets that are inside a match.
	inMatch := make([]bool, len(plainRunes))
	for pos := 0; pos+len(qRunes) <= len(lowRunes); {
		found := -1
		for i := pos; i+len(qRunes) <= len(lowRunes); i++ {
			ok := true
			for k := range qRunes {
				if lowRunes[i+k] != qRunes[k] {
					ok = false
					break
				}
			}
			if ok {
				found = i
				break
			}
		}
		if found < 0 {
			break
		}
		for k := found; k < found+len(qRunes) && k < len(inMatch); k++ {
			inMatch[k] = true
		}
		pos = found + len(qRunes)
	}
	color := m.theme.Search
	if isCurrent {
		color = m.theme.SearchCurrent
	}

	var b strings.Builder
	vis := 0
	inEsc := false
	open := false
	cur := inMatch[0]
	if cur {
		b.WriteString("\033[48;5;" + color + "m")
		open = true
	}
	for _, r := range line {
		if r == '\033' {
			inEsc = true
			b.WriteRune(r)
			continue
		}
		if inEsc {
			b.WriteRune(r)
			if r == 'm' {
				inEsc = false
			}
			continue
		}
		if vis < len(inMatch) && inMatch[vis] != cur {
			if open {
				b.WriteString("\033[49m")
				open = false
			}
			cur = inMatch[vis]
			if cur {
				b.WriteString("\033[48;5;" + color + "m")
				open = true
			}
		}
		b.WriteRune(r)
		vis++
	}
	if open {
		b.WriteString("\033[49m")
	}
	return b.String()
}

// diffDetail is the file's status and path, e.g. "M app/a.go".
func (m model) diffDetail() string {
	if m.diffFile != nil {
		if m.diffFile.Status == diff.Renamed && m.diffFile.OldPath != "" {
			return string(statusOf(m.diffFile)) + " " + m.diffFile.OldPath + " → " + m.diffPath
		}
		return string(statusOf(m.diffFile)) + " " + m.diffPath
	}
	return m.diffPath
}

// diffMode names what the pane is showing.
func (m model) diffMode() string {
	if m.diffFull {
		return "whole file"
	}
	return "changed hunks"
}
