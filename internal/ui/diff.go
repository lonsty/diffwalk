package ui

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/lonsty/diffwalk/internal/comment"
	"github.com/lonsty/diffwalk/internal/diff"
)

// diffDisplay is one row of the diff page's visible list: a code line, or one
// row of an inline comment card rendered directly below a commented code line.
// diffLayout selects how delta lays out the diff: auto uses side-by-side on
// wide terminals (>= 150 columns) and unified otherwise; unified and split
// force one layout regardless of width.
type diffLayout int

const (
	layoutAuto diffLayout = iota
	layoutUnified
	layoutSplit
)

// parseDiffLayout resolves a DIFFWALK_LAYOUT value (case-insensitive, trimmed).
// Empty or unknown values return ok=false so callers keep the auto default.
func parseDiffLayout(s string) (diffLayout, bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "auto":
		return layoutAuto, true
	case "unified":
		return layoutUnified, true
	case "split":
		return layoutSplit, true
	}
	return layoutAuto, false
}

// next cycles auto -> unified -> split -> auto.
func (l diffLayout) next() diffLayout {
	switch l {
	case layoutAuto:
		return layoutUnified
	case layoutUnified:
		return layoutSplit
	}
	return layoutAuto
}

// label is the short badge text shown in the diff page title.
func (l diffLayout) label() string {
	switch l {
	case layoutUnified:
		return "unified"
	case layoutSplit:
		return "split"
	}
	return "auto"
}

// sideBySide reports whether delta runs with --side-by-side for this layout at
// the given width.
func (l diffLayout) sideBySide(width int) bool {
	return l == layoutSplit || (l == layoutAuto && width >= 150)
}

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

// openDiff switches to the diff page and starts an async load.
// Marking reviewed is immediate so the tree reflects it on return.
func (m *model) openDiff(n *diff.TreeNode) tea.Cmd {
	m.resetTransient()
	m.rereadComments()
	m.cur = pageDiff
	m.listClick.reset()
	m.diffPath = n.Path
	m.diffOldPath = ""
	if n.File != nil {
		m.diffOldPath = n.File.OldPath
	}
	m.diffFile = n.File
	m.diffOff = 0
	m.diffCur = 0
	m.diffErr = ""
	m.diffRaw = ""
	m.diffLines = nil
	m.diffPlain = nil
	m.diffHasContent = false
	m.diffLower = nil
	m.diffMeta = nil
	m.diffLineText = nil
	m.diffHunks = nil
	m.diffRawHunks = nil
	m.diffDisplay = nil
	m.foldedComments = nil
	m.reattachID = ""
	m.hasPreAttach = false
	m.preAttachOld, m.preAttachNew = 0, 0
	m.diffLoading = true
	m.diffAutoMarkOff = false
	m.editor = commentEditor{}
	m.prepareDiffOpenSearch()
	m.jumpOpen = false
	m.jumpInput = ""
	m.diffHOff = 0
	if m.diffFullFallback {
		// The whole-file view came from a search fallback for the previous
		// file only; a newly opened file starts in the normal hunks view.
		m.diffFull = false
		m.diffFullFallback = false
	}
	// A pending overview jump applies only to the load this openDiff starts.
	if m.commentsPage.jumpSet && m.commentsPage.jumpPath != n.Path {
		m.commentsPage.jumpSet = false
	}
	// A pending bookmark jump is only valid for its target file; opening any
	// other file (or retrying) drops it.
	if m.pendingBookmarkSet && m.pendingBookmarkPath != n.Path {
		m.pendingBookmarkSet = false
		m.pendingBookmark = ""
		m.pendingBookmarkPath = ""
	}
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
	return m.loadCmdModeOpt(path, opened, true)
}

// loadCmdModeOpt is loadCmdMode with an option to skip recomputing outdated
// comment state. A reload that just refreshed the whole change list has
// already called applyOutdated with a fresh snapshot, so re-loading the
// currently shown diff on that same message must not run ComputeOutdated a
// second time (it re-reads every commented file with git show).
func (m *model) loadCmdModeOpt(path string, opened, computeOutdated bool) tea.Cmd {
	full := m.diffFull
	layout := m.layout
	ignoreWS := m.diffIgnoreWS
	m.diffGen++
	gen := m.diffGen
	base, head := m.base.Rev(), m.head.Rev()
	oldPath := m.diffOldPath
	repo := m.repo
	width := m.diffWidth()
	themeName := m.theme.Name
	noColor := m.opts.NoColor || m.theme.Name == "mono"
	mode := m.compare
	headRef := m.head
	baseCommit := m.baseCommit
	files := m.files
	comments := copyComments(m.comments)
	scope := m.rangeKey()
	// Reuse the outdated snapshot the last change-list reload computed for
	// this same scope when opening a file: opening then neither re-reads
	// every commented file with git show nor recomputes outdated state. A
	// refresh load (r / f) still recomputes because it explicitly rechecks
	// comment state. Without a snapshot (store-less or directly built
	// models) the fallback computes it here.
	reuseOutdated := computeOutdated && opened && m.hasLoadedOutdatedSnapshot(scope)
	return func() tea.Msg {
		raw, err := repo.FileDiffOpts(mode, base, head, path, oldPath, full, ignoreWS)
		if err != nil {
			return diffLoadedMsg{path: path, full: full, gen: gen, scope: scope, opened: opened, err: err}
		}
		var outdated map[string]map[string]bool
		if computeOutdated && !reuseOutdated {
			var blobs comment.AnchorBlobs
			if len(comments) > 0 {
				commented := make([]diff.FileEntry, 0, len(comments))
				for i := range files {
					if len(comments[files[i].Path]) > 0 {
						commented = append(commented, files[i])
					}
				}
				blobs = anchorBlobsFor(repo, baseCommit, headRef, commented)
			}
			outdated = comment.ComputeOutdated(repo, baseCommit, headRef, files, blobs, comments)
		}
		fp := pathFingerprints(repo, baseCommit, headRef, []string{path})[path]
		return diffLoadedMsg{
			path: path, full: full, gen: gen, raw: raw,
			text:        strings.Split(renderWithDelta(raw, width, themeName, noColor, layout), "\n"),
			outdated:    outdated,
			fingerprint: fp,
			opened:      opened,
			scope:       scope,
		}
	}
}

// resizeDebounce is how long the diff page waits after the last terminal
// size change before re-rendering through delta, so dragging a window resize
// edge starts one renderer process instead of one per cell.
const resizeDebounce = 60 * time.Millisecond

// rerenderTickMsg fires after a terminal size change settles. gen identifies
// the size-change generation; a newer WindowSizeMsg bumps the generation so
// an older tick is dropped.
type rerenderTickMsg struct{ gen int }

// debounceRerender schedules one deferred re-render for the size change
// generation gen. Tests can call rerenderTickMsg{gen} directly.
func debounceRerender(gen int) tea.Cmd {
	return tea.Tick(resizeDebounce, func(time.Time) tea.Msg {
		return rerenderTickMsg{gen: gen}
	})
}

// rerenderCmd re-renders the cached raw diff (after resize or mode toggle).
func (m *model) rerenderCmd() tea.Cmd {
	raw := m.diffRaw
	m.diffGen++
	gen := m.diffGen
	path := m.diffPath
	full := m.diffFull
	layout := m.layout
	width := m.diffWidth()
	themeName := m.theme.Name
	noColor := m.opts.NoColor || m.theme.Name == "mono"
	m.diffLoading = true
	return func() tea.Msg {
		return diffLoadedMsg{
			path: path, full: full, gen: gen, raw: raw,
			text: strings.Split(renderWithDelta(raw, width, themeName, noColor, layout), "\n"),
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

// syncTreeCursorToDiff points the tree cursor at the row of the file
// currently shown in the diff view and keeps it visible when the diff is
// left. When the file has no visible row (filtered or folded away) the cursor
// stays where it was.
func (m *model) syncTreeCursorToDiff() {
	if m.diffPath == "" {
		return
	}
	for i, r := range m.rows {
		if r.Node == nil || r.Node.IsDir || r.Node.File == nil {
			continue
		}
		if r.Node.Path == m.diffPath {
			m.cursor = i
			m.syncViewport()
			return
		}
	}
}

func (m *model) closeDiff() {
	fromOverview := m.diffFromOverview
	m.diffFromOverview = false
	jumpID, jumpPath := m.commentsPage.jumpID, m.commentsPage.jumpPath
	m.commentsPage.jumpSet = false
	// Keep the tree cursor on the file just viewed in both cases: when the
	// overview later closes to the tree the cursor is where the review left it.
	m.syncTreeCursorToDiff()
	m.resetTransient()
	m.listClick.reset()
	if fromOverview {
		m.cur = pageComments
		// Restore the selection by path+id against the rows that are visible
		// now: the list may have reflowed while the diff was open (external
		// writes, a filter change), so the saved index cannot be trusted.
		vis := m.commentsVisibleCached()
		found := false
		for i, row := range vis {
			if row.c.ID == jumpID && row.path == jumpPath {
				m.commentsPage.cursor = i
				found = true
				break
			}
		}
		if !found {
			m.commentsPage.cursor = 0
		}
		m.syncCommentsViewport()
	} else {
		m.cur = pageTree
	}
	m.diffRaw, m.diffLoading, m.diffOpened, m.diffErr = "", false, false, ""
	m.diffLines = nil
	m.diffPlain = nil
	m.diffHasContent = false
	m.diffLower = nil
	m.diffMeta = nil
	m.diffLineText = nil
	m.diffHunks = nil
	m.diffRawHunks = nil
	m.diffDisplay = nil
	m.foldedComments = nil
	m.reattachID = ""
	m.hasPreAttach = false
	m.preAttachOld, m.preAttachNew = 0, 0
	m.diffOff = 0
	m.diffCur = 0
	m.diffHOff = 0
	m.diffMaxW = 0
	m.diffPath, m.diffOldPath, m.diffFile = "", "", nil
	m.editor = commentEditor{}
	m.clearDiffSearch()
	if m.diffFullFallback {
		m.diffFull = false
		m.diffFullFallback = false
	}
}

// applyDiffLoaded installs freshly rendered diff lines and rebuilds derived
// state: metadata, display rows, cursor and viewport. It returns the search
// refresh command, which may start the head-side whole-file read when the
// kept query has no match in the diff.
func (m *model) applyDiffLoaded(text []string, raw string) tea.Cmd {
	m.diffErr = ""
	m.diffRaw = raw
	m.diffLines = text
	m.diffPlain = plainTexts(text)
	m.diffHasContent = diffPlainHasContent(m.diffPlain)
	m.computeDiffWidthLimit()
	m.diffLower = lowerRuneLines(m.diffPlain)
	m.diffMeta = parseDiffMeta(m.diffPlain, m.diffWidth())
	m.diffLineText = parseRawDiffLineTexts(raw)
	m.diffHunks = findHunksPlain(m.diffPlain)
	m.diffRawHunks = parseRawDiffHunks(raw)
	m.diffCur = m.logicalLine(clamp(m.diffCur, 0, max(0, len(m.diffLines)-1)))
	m.rebuildDiffDisplay()
	m.ensureDiffCursorVisible(m.diffVisibleRows())
	m.applyCommentsJump()
	m.applyBookmarkJump()
	return m.refreshSearch(true)
}

// applyCommentsJump lands a pending jump from the comments overview page: it
// finds the rendered line carrying the comment's anchor (new side only when
// the comment has a new-side anchor, otherwise old side), scrolls the cursor
// there and expands that comment's fold.
func (m *model) applyCommentsJump() {
	s := &m.commentsPage
	if !s.jumpSet || s.jumpPath != m.diffPath {
		return
	}
	s.jumpSet = false
	newLine, oldLine, targetID := s.jumpLine, s.jumpOld, s.jumpID
	idx := -1
	if newLine > 0 {
		for i, mt := range m.diffMeta {
			if !mt.continuation && mt.new == newLine {
				idx = i
				break
			}
		}
	}
	if idx < 0 && oldLine > 0 {
		for i, mt := range m.diffMeta {
			if !mt.continuation && mt.old == oldLine {
				idx = i
				break
			}
		}
	}
	if idx < 0 {
		line := newLine
		if line == 0 {
			line = oldLine
		}
		m.setNotice("line " + itoa(line) + " is not in this diff")
		return
	}
	if targetID != "" {
		// Expand only the jumped-to comment; an explicit false override
		// also unfolds resolved comments (which default to folded).
		if m.foldedComments == nil {
			m.foldedComments = map[string]bool{}
		}
		m.foldedComments[foldKey(m.diffPath, targetID)] = false
	}
	m.scrollToLine(idx)
	// Rebuild so the unfolded card shows, then place the cursor on the code
	// line again (rebuild keeps diffCur's logical line).
	m.rebuildDiffDisplay()
	m.scrollToLine(idx)
}

// computeDiffWidthLimit measures the widest rendered plain line for the
// horizontal scroll range and resets the offset: every fresh load starts at
// column 0, and the max offset is clamped to the new content.
func (m *model) computeDiffWidthLimit() {
	maxW := 0
	for _, pl := range m.diffPlain {
		if isHunkHeaderPlain(pl) {
			continue
		}
		if w := vw(pl); w > maxW {
			maxW = w
		}
	}
	m.diffMaxW = maxW
	m.diffHOff = 0
}

// isHunkHeaderPlain reports whether a plain diff row is a hunk header
// ("@@ ..." or bare "@@").
func isHunkHeaderPlain(pl string) bool {
	return strings.HasPrefix(pl, "@@ ") || pl == "@@"
}

// diffMaxHOff is the furthest horizontal scroll offset for the current file.
func (m model) diffMaxHOff() int {
	return max(0, m.diffMaxW-m.diffWidth())
}

// diffScrollLeft / diffScrollRight scroll long diff code lines horizontally
// by a fixed step (Shift+← / Shift+→). Comments, the inline editor and the
// pre-attach card are not scrolled. When nothing overflows, Shift+→ says so.
func (m model) diffScrollLeft(k string) (tea.Model, tea.Cmd) {
	m.diffHOff = clamp(m.diffHOff-8, 0, m.diffMaxHOff())
	return m, nil
}

func (m model) diffScrollRight(k string) (tea.Model, tea.Cmd) {
	if m.diffMaxHOff() == 0 {
		m.setNotice("no long lines to scroll")
		return m, nil
	}
	m.diffHOff = clamp(m.diffHOff+8, 0, m.diffMaxHOff())
	return m, nil
}

// diffPlainHasContent reports whether any plain diff line is non-blank and
// not the placeholder "(no changes)".
func diffPlainHasContent(plain []string) bool {
	for _, pl := range plain {
		if t := strings.TrimSpace(pl); t != "" && t != "(no changes)" {
			return true
		}
	}
	return false
}

// lineQuote returns the complete original text of the code line at rendered
// row idx: from the raw diff when available (delta may wrap or truncate long
// lines), otherwise the rendered quote (trimmed of a trailing CR).
func (m model) lineQuote(mt diffLineMeta) string {
	if m.diffLineText != nil {
		if q, ok := m.diffLineText[anchorKey(mt.old, mt.new)]; ok {
			return comment.NormalizeQuote(q)
		}
	}
	return comment.NormalizeQuote(mt.quote)
}

// rebuildDiffDisplay builds the code rows plus inline comment cards and
// records each code line's display index.
func (m *model) rebuildDiffDisplay() {
	m.diffDisplayRebuilds++
	m.diffDisplay = m.diffDisplay[:0]
	m.diffCodePos = make([]int, len(m.diffLines))
	cardW := m.commentCardWidth()
	// Build the per-file anchor index once per rebuild so each line's
	// comment lookup is a map hit instead of a scan over the file's comments.
	if m.comments != nil && m.diffPath != "" {
		m.anchorIndex = buildAnchorIndex(m.comments[m.diffPath])
		m.anchorIndexPath = m.diffPath
	} else {
		m.anchorIndex = nil
		m.anchorIndexPath = ""
	}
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
			rows := m.commentCardRows(comment, false, cardW)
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

// updateDiff dispatches a diff-page key through the keymap table.
func (m model) updateDiff(k string) (tea.Model, tea.Cmd) {
	if m.reattachID != "" {
		return m.updateReattachKey(k)
	}
	nm, cmd, _ := m.dispatchContext(ctxDiff, k)
	return nm, cmd
}

func (m model) diffMove(k string) (tea.Model, tea.Cmd) {
	if k == "down" || k == "j" {
		m.moveDiffCursor(1)
	} else {
		m.moveDiffCursor(-1)
	}
	return m, nil
}

func (m model) diffHalfDown(k string) (tea.Model, tea.Cmd) {
	m.moveDiffCursor(max(1, m.bodyHeight()/2))
	return m, nil
}

func (m model) diffHalfUp(k string) (tea.Model, tea.Cmd) {
	m.moveDiffCursor(-max(1, m.bodyHeight()/2))
	return m, nil
}

func (m model) diffGoto(k string) (tea.Model, tea.Cmd) {
	rows := m.diffVisibleRows()
	if k == "g" || k == "home" {
		m.diffCur = 0
	} else {
		m.diffCur = m.logicalLine(max(0, len(m.diffLines)-1))
	}
	m.ensureDiffCursorVisible(rows)
	return m, nil
}

// diffSearchNav navigates search matches only (vim/less convention); when
// there is no active search match it does nothing. File switching is J/K.
func (m model) diffSearchNav(k string) (tea.Model, tea.Cmd) {
	if len(m.searchQuery) > 0 && len(m.searchHits) > 0 {
		if k == "n" {
			m.jumpMatch(1)
		} else {
			m.jumpMatch(-1)
		}
	}
	return m, nil
}

func (m model) diffFileNav(k string) (tea.Model, tea.Cmd) {
	if k == "J" {
		return m, m.gotoAdjacentFile(1)
	}
	return m, m.gotoAdjacentFile(-1)
}

// diffStartJump opens the line-number jump input on the diff page.
func (m model) diffStartJump(k string) (tea.Model, tea.Cmd) {
	m.jumpOpen = true
	m.jumpInput = ""
	m.searchMode = false
	return m, nil
}

// jumpToLine moves the diff cursor to the first non-continuation line whose
// new-side line number is n, falling back to the old-side number. It shows a
// notice when no line matches.
func (m *model) jumpToLine(n int) {
	if n <= 0 || len(m.diffLines) == 0 {
		m.setNotice("line " + itoa(n) + " is not in this diff")
		return
	}
	match := -1
	for i, mt := range m.diffMeta {
		if !mt.continuation && mt.new == n {
			match = i
			break
		}
	}
	if match < 0 {
		for i, mt := range m.diffMeta {
			if !mt.continuation && mt.old == n {
				match = i
				break
			}
		}
	}
	if match < 0 {
		m.setNotice("line " + itoa(n) + " is not in this diff")
		return
	}
	m.setNotice("")
	m.diffCur = m.logicalLine(match)
	m.ensureDiffCursorVisible(m.diffVisibleRows())
}

func (m model) diffStartSearch(k string) (tea.Model, tea.Cmd) {
	m.jumpOpen = false
	m.jumpInput = ""
	m.resetDiffSearch()
	m.searchMode = true
	return m, nil
}

func (m model) diffHunk(k string) (tea.Model, tea.Cmd) {
	if k == "]" {
		m.jumpHunk(1)
	} else {
		m.jumpHunk(-1)
	}
	return m, nil
}

func (m model) diffFullKey(k string) (tea.Model, tea.Cmd) {
	m.diffFull = !m.diffFull
	m.diffFullFallback = false
	m.diffOff = 0
	m.diffCur = 0
	m.diffHOff = 0
	m.diffFile = m.fileAt(m.diffPath)
	return m, m.loadCmd(m.diffPath)
}

func (m model) diffCompare(k string) (tea.Model, tea.Cmd) {
	// Switch compare mode: the change list itself changes, so return to
	// the tree (or the comments overview when the diff was opened from it)
	// after reloading it.
	m.compare = otherCompare(m.compare)
	m.closeDiff()
	if m.cur == pageTree {
		m.cursor, m.offset = 0, 0
	}
	return m, m.reloadCmd()
}

func (m model) diffPickRef(k string) (tea.Model, tea.Cmd) {
	if k == "b" {
		return m.openPicker(editBase)
	}
	return m.openPicker(editHead)
}

func (m model) diffComment(k string) (tea.Model, tea.Cmd) {
	return m, m.openCommentEditor()
}

// diffLayoutKey cycles the diff layout (auto -> unified -> split) and
// re-renders the cached raw diff through delta when one is available, without
// re-running git diff or recomputing outdated state.
func (m model) diffLayoutKey(k string) (tea.Model, tea.Cmd) {
	m.layout = m.layout.next()
	m.diffHOff = 0
	if !m.diffShowing() {
		return m, nil
	}
	if m.diffRaw != "" {
		return m, m.rerenderCmd()
	}
	if m.diffLoading || m.diffErr != "" {
		// A load is in flight or the last one failed: re-issue it for the
		// new layout (generation bump drops the older result) without
		// recomputing outdated state, which this rerender does not change.
		m.diffLoading = true
		m.diffErr = ""
		return m, m.loadCmdModeOpt(m.diffPath, m.diffOpened, false)
	}
	return m, nil
}

// diffWhitespaceKey toggles ignoring whitespace-only changes. Toggling
// re-reads the change list and reloads the shown file through the normal
// reload pipeline (the file list itself changes when a file is whitespace-only
// edited); when there is nothing to reload only the state flips.
func (m model) diffWhitespaceKey(k string) (tea.Model, tea.Cmd) {
	m.diffIgnoreWS = !m.diffIgnoreWS
	m.diffHOff = 0
	if m.diffShowing() {
		m.diffLoading = true
		m.diffErr = ""
		return m, m.reloadCmd()
	}
	return m, nil
}

func (m model) diffWhitespaceBadge() string {
	if !m.diffIgnoreWS {
		return ""
	}
	return m.modeBadge("ignore-ws")
}

func (m model) diffReply(k string) (tea.Model, tea.Cmd) {
	return m, m.openReplyEditor()
}

func (m model) diffOutdatedKey(k string) (tea.Model, tea.Cmd) {
	if !m.startReattach() {
		m.setNotice("no outdated comment in this file")
		return m, nil
	}
	m.listClick.reset()
	m.rebuildDiffDisplay()
	m.ensureDiffCursorVisible(m.diffVisibleRows())
	return m, nil
}

func (m model) diffReload(k string) (tea.Model, tea.Cmd) {
	m.rereadComments()
	m.diffErr = ""
	m.reattachID = ""
	m.hasPreAttach = false
	m.preAttachOld, m.preAttachNew = 0, 0
	m.clearDiffSearch()
	m.jumpOpen = false
	m.jumpInput = ""
	m.diffHOff = 0
	m.hoverRow, m.hoverCol, m.hoverChip, m.hoverQuick = 0, 0, 0, 0
	m.diffLoading = true
	return m, m.loadCmd(m.diffPath)
}

func (m model) diffCommentNav(k string) (tea.Model, tea.Cmd) {
	if k == "}" {
		m.jumpComment(1)
	} else {
		m.jumpComment(-1)
	}
	return m, nil
}

func (m model) diffFold(k string) (tea.Model, tea.Cmd) {
	if _, ok := m.toggleAllCommentFold(); !ok {
		m.setNotice("no comments in this file")
	}
	return m, nil
}

func (m model) diffResolve(k string) (tea.Model, tea.Cmd) {
	if c, ok := m.commentOnLine(m.diffCur); ok {
		delete(m.foldedComments, foldKey(m.diffPath, c.ID))
	}
	if _, ok := m.toggleCommentResolved(); !ok {
		m.setNotice("no comment on this line")
		return m, nil
	}
	m.rebuildDiffDisplay()
	m.ensureDiffCursorVisible(m.diffVisibleRows())
	return m, nil
}

func (m model) diffDelete(k string) (tea.Model, tea.Cmd) {
	if _, ok := m.commentOnLine(m.diffCur); !ok {
		m.setNotice("no comment on this line")
		return m, nil
	}
	// Arm the confirmation; handleConfirmKey performs the delete when d is
	// pressed again.
	m.pendingConfirm = confirmDeleteComment
	return m, nil
}

func (m model) diffExport(k string) (tea.Model, tea.Cmd) {
	m.exportComments()
	return m, nil
}

// diffCopyCurrentAnchor resolves the current diff line's anchor meta and its
// display line number (new side when present, otherwise old). It returns
// ok=false for hunk headers, decoration rows and an empty diff; callers set
// the notice themselves.
func (m model) diffCopyCurrentAnchor() (meta diffLineMeta, lineNo int, ok bool) {
	if m.diffCur < 0 || m.diffCur >= len(m.diffMeta) {
		return diffLineMeta{}, 0, false
	}
	// A wrapped code line's continuation rows share the group start's
	// anchor; normalize so the meta read matches the other line handlers.
	cur := m.logicalLine(m.diffCur)
	if cur < 0 || cur >= len(m.diffMeta) {
		return diffLineMeta{}, 0, false
	}
	mt := m.diffMeta[cur]
	if !mt.commentable || mt.old == 0 && mt.new == 0 {
		return diffLineMeta{}, 0, false
	}
	lineNo = mt.new
	if lineNo == 0 {
		lineNo = mt.old
	}
	return mt, lineNo, true
}

// diffCopyCurrentLine resolves the current diff line's anchor meta, line
// number and code text. Unlike diffCopyCurrentAnchor it also fails when the
// line's text is empty (a copy would clear the clipboard); callers set the
// notice themselves.
func (m model) diffCopyCurrentLine() (meta diffLineMeta, lineNo int, text string, ok bool) {
	mt, lineNo, ok := m.diffCopyCurrentAnchor()
	if !ok {
		return diffLineMeta{}, 0, "", false
	}
	text, inMap := m.diffLineText[anchorKey(mt.old, mt.new)]
	if !inMap {
		text = mt.quote
	}
	if text == "" {
		return diffLineMeta{}, 0, "", false
	}
	return mt, lineNo, text, true
}

// writeClipboard writes text to the clipboard output as one OSC 52 sequence
// (never an empty payload, which would clear the clipboard).
func (m model) writeClipboard(text string) {
	if text == "" {
		return
	}
	out := m.clipOut
	if out == nil {
		out = os.Stdout
	}
	_, _ = io.WriteString(out, clipboardSequence(text))
}

// diffCopyLine (the C key) copies the code line under the cursor to the
// clipboard as an OSC 52 sequence. The text is the raw diff line when one was
// recorded for the line's anchor, otherwise the code text parseDiffMeta
// extracted (line numbers and layout padding already stripped). Hunk headers,
// decoration rows and an empty diff have nothing to copy.
func (m model) diffCopyLine(k string) (tea.Model, tea.Cmd) {
	if m.diffPath == "" {
		m.setNotice("nothing to copy on this line")
		return m, nil
	}
	_, lineNo, text, ok := m.diffCopyCurrentLine()
	if !ok {
		// Never write an empty OSC 52 payload: that clears the clipboard.
		m.setNotice("nothing to copy on this line")
		return m, nil
	}
	m.writeClipboard(text)
	m.setNotice(fmt.Sprintf("copied %s:%d (%d chars)", m.diffPath, lineNo, utf8.RuneCountInString(text)))
	return m, nil
}

// diffCopyAnchor copies one of three representations of the current diff
// position: "1" the code line (same as C), "2" the anchor "path:line"
// (new-side line when present, otherwise old), "3" the file path.
func (m model) diffCopyAnchor(k string) (tea.Model, tea.Cmd) {
	if k == "1" {
		return m.diffCopyLine(k)
	}
	if k == "3" {
		if m.diffPath == "" {
			m.setNotice("nothing to copy")
			return m, nil
		}
		m.writeClipboard(m.diffPath)
		m.setNotice(fmt.Sprintf("copied %s (%d chars)", m.diffPath, utf8.RuneCountInString(m.diffPath)))
		return m, nil
	}
	if m.diffPath == "" {
		m.setNotice("nothing to copy on this line")
		return m, nil
	}
	// The anchor needs no code text, so an added/deleted blank line still
	// copies path:line.
	_, lineNo, ok := m.diffCopyCurrentAnchor()
	if !ok {
		m.setNotice("nothing to copy on this line")
		return m, nil
	}
	anchor := fmt.Sprintf("%s:%d", m.diffPath, lineNo)
	m.writeClipboard(anchor)
	m.setNotice(fmt.Sprintf("copied %s (%d chars)", anchor, utf8.RuneCountInString(anchor)))
	return m, nil
}

// diffCurrentHunkIndex returns the index (into diffHunks/diffRawHunks) of the
// hunk containing the cursor's logical line: the last hunk header at or before
// it. A cursor on the header line belongs to that hunk; -1 only when the
// cursor is above the first hunk header or there are no hunks. Wrapping is
// handled by mapping continuation rows back to their group's first row, which
// always belongs to the same hunk as the surrounding rows.
func (m *model) diffCurrentHunkIndex() int {
	if len(m.diffHunks) == 0 {
		return -1
	}
	cur := m.logicalLine(m.diffCur)
	idx := -1
	for i, h := range m.diffHunks {
		if h <= cur {
			idx = i
		} else {
			break
		}
	}
	return idx
}

// diffCurrentHunkNumber returns the 1-based hunk number containing the cursor
// and the total hunk count; ok is false when there are no hunks, the whole
// file is shown as one continuous view, or the cursor is above the first hunk
// header.
func (m *model) diffCurrentHunkNumber() (num, total int, ok bool) {
	if m.diffFull {
		return 0, 0, false
	}
	idx := m.diffCurrentHunkIndex()
	if idx < 0 || len(m.diffHunks) == 0 {
		return 0, len(m.diffHunks), false
	}
	return idx + 1, len(m.diffHunks), true
}

// diffCopyHunk (the H key) copies the raw unified diff of the hunk under the
// cursor (its "@@" header through the lines before the next hunk, with no
// delta decoration or wrapping). A cursor outside any hunk, an empty diff or a
// missing raw diff copies nothing and sets a notice.
func (m model) diffCopyHunk(k string) (tea.Model, tea.Cmd) {
	idx := m.diffCurrentHunkIndex()
	if idx < 0 || idx >= len(m.diffRawHunks) || len(m.diffHunks) != len(m.diffRawHunks) {
		m.setNotice("nothing to copy in this hunk")
		return m, nil
	}
	hunk := m.diffRawHunks[idx]
	if hunk == "" {
		m.setNotice("nothing to copy in this hunk")
		return m, nil
	}
	oldStart, newStart := parseHunkStart(strings.SplitN(hunk, "\n", 2)[0])
	label := fmt.Sprintf("hunk %d", idx+1)
	if oldStart > 0 || newStart > 0 {
		label = fmt.Sprintf("hunk @@%d,%d", oldStart, newStart)
	}
	target := label
	if m.diffPath != "" {
		target = m.diffPath + " " + label
	}
	m.writeClipboard(hunk)
	m.setNotice(fmt.Sprintf("copied %s (%d chars)", target, utf8.RuneCountInString(hunk)))
	return m, nil
}

// diffCopyFileDiff (the D key) copies the current file's full raw diff
// ("diff --git ..." through the last hunk) with no decoration or wrapping.
func (m model) diffCopyFileDiff(k string) (tea.Model, tea.Cmd) {
	if m.diffPath == "" || m.diffRaw == "" {
		m.setNotice("nothing to copy")
		return m, nil
	}
	text := strings.TrimRight(m.diffRaw, "\n")
	if text == "" {
		m.setNotice("nothing to copy")
		return m, nil
	}
	m.writeClipboard(text)
	m.setNotice(fmt.Sprintf("copied diff %s (%d chars)", m.diffPath, utf8.RuneCountInString(text)))
	return m, nil
}

// diffBookmarkKey (the B key) toggles a bookmark on the current
// commentable line (path + anchor). Bookmarks persist in the review store per
// review scope, with a memory-only fallback when the store is unavailable.
func (m model) diffBookmarkKey(k string) (tea.Model, tea.Cmd) {
	if m.diffPath == "" {
		m.setNotice("nothing to bookmark on this line")
		return m, nil
	}
	mt, lineNo, ok := m.diffCopyCurrentAnchor()
	if !ok {
		m.setNotice("nothing to bookmark on this line")
		return m, nil
	}
	key := anchorKey(mt.old, mt.new)
	if m.bookmarks == nil {
		m.bookmarks = map[string]map[string]bool{}
	}
	byAnchor := m.bookmarks[m.diffPath]
	if byAnchor == nil {
		byAnchor = map[string]bool{}
		m.bookmarks[m.diffPath] = byAnchor
	}
	if byAnchor[key] {
		delete(byAnchor, key)
		if len(byAnchor) == 0 {
			delete(m.bookmarks, m.diffPath)
		}
		m.persistBookmark(m.diffPath, key, false)
		m.setNotice(fmt.Sprintf("unbookmarked %s:%d", m.diffPath, lineNo))
	} else {
		byAnchor[key] = true
		m.persistBookmark(m.diffPath, key, true)
		m.setNotice(fmt.Sprintf("bookmarked %s:%d", m.diffPath, lineNo))
	}
	m.rebuildDiffDisplay()
	m.rebuildIfBookmarkFilter()
	return m, nil
}

// fileBookmarkCount returns how many bookmarks the current scope holds for
// path (used by the tree row token and the bookmarked review filter).
func (m model) fileBookmarkCount(path string) int {
	if m.bookmarks == nil || path == "" {
		return 0
	}
	return len(m.bookmarks[path])
}

// persistBookmark mirrors a bookmark toggle into the review store for the
// current scope (best effort: an unavailable store keeps bookmarks in
// memory only).
func (m model) persistBookmark(path, anchorKey string, on bool) {
	if m.store == nil || !m.store.Available() || m.repo == nil {
		return
	}
	kind := "range"
	if reviewIsMR(m.base, m.head, m.headBranchName()) {
		kind = "mr"
	}
	m.store.SetBookmark(m.rangeKey(), m.baseCommit, m.compare, kind, path, anchorKey, on)
}

// bookmarkPos is one ordered bookmark target.
type bookmarkPos struct {
	path     string
	key      string
	old, new int
	line     int
}

// parseAnchorKey decodes an AnchorKey ("n:<new>" or "o:<old>") into its old
// and new line numbers (one side is always 0).
func parseAnchorKey(key string) (old, new int) {
	if strings.HasPrefix(key, "n:") {
		new, _ = strconv.Atoi(key[2:])
		return 0, new
	}
	if strings.HasPrefix(key, "o:") {
		old, _ = strconv.Atoi(key[2:])
		return old, 0
	}
	return 0, 0
}

// bookmarkList returns every bookmark ordered by path, then old, then new.
func (m model) bookmarkList() []bookmarkPos {
	paths := make([]string, 0, len(m.bookmarks))
	for p, byAnchor := range m.bookmarks {
		if len(byAnchor) > 0 {
			paths = append(paths, p)
		}
	}
	sort.Strings(paths)
	out := make([]bookmarkPos, 0, len(paths))
	for _, p := range paths {
		var positions []bookmarkPos
		for key := range m.bookmarks[p] {
			o, n := parseAnchorKey(key)
			line := n
			if line == 0 {
				line = o
			}
			positions = append(positions, bookmarkPos{path: p, key: key, old: o, new: n, line: line})
		}
		sort.Slice(positions, func(i, j int) bool {
			if positions[i].line != positions[j].line {
				return positions[i].line < positions[j].line
			}
			if positions[i].old != positions[j].old {
				return positions[i].old < positions[j].old
			}
			return positions[i].new < positions[j].new
		})
		out = append(out, positions...)
	}
	return out
}

// currentAnchor returns the anchor meta and line numbers of the current diff
// line (ok=false on non-commentable rows).
func (m model) currentAnchor() (diffLineMeta, bool) {
	mt, _, ok := m.diffCopyCurrentAnchor()
	return mt, ok
}

// diffBookmarkNext (the ' key) jumps to the next bookmark in (path, line)
// order, wrapping around; a bookmark in another file opens that file and lands
// on the line once its load finishes. When the cursor is on a bookmarked line
// the jump moves to the following bookmark; otherwise it goes to the first
// bookmark after the current path/line (or wraps to the first).
func (m model) diffBookmarkNext(k string) (tea.Model, tea.Cmd) {
	list := m.bookmarkList()
	if len(list) == 0 {
		m.setNotice("no bookmarks")
		return m, nil
	}
	curLine := 0
	curKey := ""
	if cur, ok := m.currentAnchor(); ok {
		curLine = cur.new
		if curLine == 0 {
			curLine = cur.old
		}
		curKey = anchorKey(cur.old, cur.new)
	}
	onBookmarked := false
	for _, b := range list {
		if b.path == m.diffPath && curKey != "" && b.key == curKey {
			onBookmarked = true
			break
		}
	}
	target := 0
	afterCur := func(b bookmarkPos) bool {
		if b.path != m.diffPath {
			return b.path > m.diffPath
		}
		return b.line > curLine
	}
	if onBookmarked {
		// Skip past the current bookmark: the first one strictly after it.
		found := false
		for i, b := range list {
			if b.path == m.diffPath && b.key == curKey {
				if i+1 < len(list) {
					target = i + 1
				}
				found = true
				break
			}
		}
		if !found {
			target = 0
		}
	} else if curLine > 0 || m.diffPath != "" {
		for i, b := range list {
			if afterCur(b) {
				target = i
				break
			}
		}
	}
	b := list[target]
	if b.path == m.diffPath {
		m.jumpToBookmark(b)
		return m, nil
	}
	node := m.findTreeNodeForPath(b.path)
	if node == nil {
		m.setNotice("bookmark file is not in the change list: " + b.path)
		return m, nil
	}
	m.pendingBookmark = b.key
	m.pendingBookmarkPath = b.path
	m.pendingBookmarkSet = true
	cmd := m.openDiff(node)
	return m, cmd
}

// jumpToBookmark moves the cursor to the bookmark's line in the current file
// and rebuilds the display.
func (m *model) jumpToBookmark(b bookmarkPos) {
	idx := -1
	for i, mt := range m.diffMeta {
		if !mt.commentable {
			continue
		}
		if anchorKey(mt.old, mt.new) == b.key {
			idx = i
			break
		}
	}
	if idx < 0 {
		m.setNotice("bookmark line is not in this diff")
		return
	}
	m.scrollToLine(idx)
	m.rebuildDiffDisplay()
	m.scrollToLine(idx)
}

// applyBookmarkJump lands a pending bookmark jump once the target file's diff
// has loaded.
func (m *model) applyBookmarkJump() {
	if !m.pendingBookmarkSet {
		return
	}
	key, path := m.pendingBookmark, m.pendingBookmarkPath
	m.pendingBookmarkSet = false
	m.pendingBookmark = ""
	m.pendingBookmarkPath = ""
	if path != "" && path != m.diffPath {
		return
	}
	oldLine, newLine := parseAnchorKey(key)
	m.jumpToBookmark(bookmarkPos{path: m.diffPath, key: key, old: oldLine, new: newLine})
}

// lineBookmarked reports whether the diff line at code index i carries a
// bookmark in the current file.
func (m model) lineBookmarked(i int) bool {
	if i < 0 || i >= len(m.diffMeta) || m.diffPath == "" || m.bookmarks == nil {
		return false
	}
	byAnchor := m.bookmarks[m.diffPath]
	if len(byAnchor) == 0 {
		return false
	}
	mt := m.diffMeta[i]
	if mt.continuation {
		// A wrapped continuation row shares the group start's anchor; mark
		// only the first row of the group to avoid repeated markers.
		return false
	}
	return byAnchor[anchorKey(mt.old, mt.new)]
}

// bookmarkMarker is the visible gutter prefix shown on a bookmarked diff row.
func (m model) bookmarkMarker(lineIdx int) string {
	if !m.lineBookmarked(lineIdx) {
		return ""
	}
	if m.opts.Icons {
		return fg(m.theme.Accent, "⚑ ")
	}
	return fg(m.theme.Accent, "* ")
}

func (m model) diffSend(k string) (tea.Model, tea.Cmd) {
	return m.openClaudePicker()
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

// jumpHunk moves the cursor to the next/prev hunk start, clamped at the
// boundaries. At a boundary or when the file has no hunks it stays put and
// explains why in the status bar instead of failing silently.
func (m *model) jumpHunk(dir int) {
	// The whole-file view renders one continuous document whose single @@
	// header is an artifact of the wide context; it has no hunk navigation.
	if m.diffFull || len(m.diffHunks) == 0 {
		m.setNotice("no hunks in this file")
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
			m.setNotice("already at last hunk")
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
			m.setNotice("already at first hunk")
			return
		}
		m.diffCur = m.logicalLine(m.diffHunks[prev])
	}
	m.setNotice("")
	m.ensureDiffCursorVisible(m.diffVisibleRows())
}

// refreshSearch recomputes matches for the current query. If moveToHit is
// true, the viewport jumps to the current match. Match spans are computed
// here once and cached for highlightLine so rendering never re-scans lines.
// When the query has no match in the shown diff and the whole-file view is
// not active, it also maintains the head-side whole-file fallback count:
// cached lines are rescanned synchronously, otherwise a command that reads
// the file is returned.
func (m *model) refreshSearch(moveToHit bool) tea.Cmd {
	include, exclude := diffSearchTerms(m.searchQuery)
	if len(include) == 0 && len(exclude) == 0 {
		m.searchHits = nil
		m.searchIdx = 0
		m.searchSpans = nil
		m.clearFileHits()
		return nil
	}
	m.searchHits = m.searchHits[:0]
	if m.searchSpans == nil {
		m.searchSpans = make(map[int][][2]int)
	}
	for k := range m.searchSpans {
		delete(m.searchSpans, k)
	}
	lower := m.diffLower
	if len(lower) != len(m.diffPlain) {
		// Models built without applyDiffLoaded (tests) may only set
		// diffPlain: build the lowercase rune view once here.
		lower = lowerRuneLines(m.diffPlain)
	}
	for i, low := range lower {
		spans := lineSearchSpans(low, include, exclude)
		if spans == nil {
			continue
		}
		if i < len(m.diffPlain) {
			spans = guardGraphemeSpans(m.diffPlain[i], spans)
		}
		m.searchHits = append(m.searchHits, i)
		if len(spans) > 0 {
			m.searchSpans[i] = spans
		}
	}
	if m.searchIdx >= len(m.searchHits) {
		m.searchIdx = 0
	}
	if moveToHit && len(m.searchHits) > 0 {
		m.scrollToLine(m.searchHits[m.searchIdx])
	}
	return m.refreshFileSearch()
}

// resetDiffSearch clears the search query, hits and whole-file hit state but
// keeps the cached head-side file lines (they stay valid for the same file).
func (m *model) resetDiffSearch() {
	m.searchMode = false
	m.searchQuery = ""
	m.searchCursor = 0
	m.searchHits = nil
	m.searchIdx = 0
	m.searchSpans = nil
	m.clearFileHits()
}

// clearDiffSearch clears the search state and invalidates the whole-file line
// cache: used when leaving or reloading the diff.
func (m *model) clearDiffSearch() {
	m.resetDiffSearch()
	m.resetFileSearchCache()
}

// prepareDiffOpenSearch keeps an active search query across a file switch
// (J/K or reopening a file from the tree): the committed query stays, the
// input mode closes, and the per-file hits/spans and whole-file fallback
// cache are dropped so the new file's load recomputes them. Without a query
// this is clearDiffSearch.
func (m *model) prepareDiffOpenSearch() {
	if strings.TrimSpace(m.searchQuery) == "" {
		m.clearDiffSearch()
		return
	}
	m.searchMode = false
	m.searchHits = nil
	m.searchIdx = 0
	m.searchSpans = nil
	m.fallbackOnReady = false
	m.resetFileSearchCache()
}

// clearFileHits drops the whole-file fallback count and its query marker.
func (m *model) clearFileHits() {
	m.fileHits = 0
	m.fileSearchQ = ""
	m.fallbackOnReady = false
}

// performSearchFallback switches the diff page to the whole-file view for the
// current no-diff-match query and reloads the file so the kept query lands on
// its first whole-file match.
func (m *model) performSearchFallback() tea.Cmd {
	m.diffFull = true
	m.diffFullFallback = true
	m.diffOff = 0
	m.diffCur = 0
	m.diffHOff = 0
	m.diffFile = m.fileAt(m.diffPath)
	m.setNotice("no match in diff · showing whole file")
	return m.loadCmd(m.diffPath)
}

// resetFileSearchCache invalidates the cached head-side file lines and any
// in-flight read (their generation no longer matches).
func (m *model) resetFileSearchCache() {
	m.fileSearchKey = ""
	m.fileSearchLines = nil
	m.fileSearchLower = nil
	m.fileSearchReady = false
	m.fileSearchPending = false
	m.fileSearchGen++
	m.clearFileHits()
}

// fileHeadKey identifies the head-side file read by the search fallback:
// the head rev (empty means the working tree) and the shown path.
func (m model) fileHeadKey() string {
	return m.head.Rev() + "\x00" + m.diffPath
}

// refreshFileSearch maintains the whole-file fallback count after a diff
// search refresh. It only applies on the diff page, with a query, no diff
// match, the changed-hunks view and a diff that actually renders code lines
// (binary files, pure renames, whitespace-only changes with -w and failed
// loads produce no hunks, so whole-file matches would not be reachable).
// Cached lines are recounted synchronously; an uncached file is read
// asynchronously (one read per key, retried if the read fails).
func (m *model) refreshFileSearch() tea.Cmd {
	if !m.fileSearchFallbackEligible() {
		m.clearFileHits()
		return nil
	}
	key := m.fileHeadKey()
	if m.fileSearchKey == key {
		if m.fileSearchReady {
			m.updateFileSearchHits()
			return nil
		}
		if m.fileSearchPending {
			// A read for this same file is already in flight; its result
			// recounts against whatever the query is by then.
			return nil
		}
	} else {
		m.fileSearchKey = key
		m.fileSearchLines = nil
		m.fileSearchLower = nil
		m.fileSearchReady = false
	}
	m.fileSearchPending = true
	m.fileSearchGen++
	gen := m.fileSearchGen
	rev, path := m.head.Rev(), m.diffPath
	scope := m.rangeKey()
	repo := m.repo
	// Stale hits belonged to the previous file/query; clear them until the
	// read lands and recounts.
	m.clearFileHits()
	return func() tea.Msg {
		lines, ok := repo.FileLines(rev, path)
		return diffFileSearchMsg{key: key, gen: gen, scope: scope, lines: lines, ok: ok}
	}
}

// fileSearchFallbackEligible reports whether the whole-file fallback can be
// used right now: diff page, non-empty query, no diff match, changed-hunks
// view, and a diff with rendered code lines to fall back from.
func (m model) fileSearchFallbackEligible() bool {
	if m.cur != pageDiff || strings.TrimSpace(m.searchQuery) == "" || len(m.searchHits) > 0 || m.diffFull ||
		m.repo == nil || m.diffPath == "" || m.diffErr != "" {
		return false
	}
	if m.diffFile != nil && m.diffFile.IsBinary {
		return false
	}
	return m.diffHasContent && len(m.diffHunks) > 0
}

// updateFileSearchHits counts the head-side file lines matching the current
// lowercased query against the precomputed lowercase lines.
func (m *model) updateFileSearchHits() {
	terms := queryTerms(m.searchQuery)
	q := strings.ToLower(strings.TrimSpace(m.searchQuery))
	if len(terms) == 0 || !m.fileSearchReady {
		m.clearFileHits()
		return
	}
	if m.fileSearchQ == q {
		return
	}
	hits := 0
	for _, low := range m.fileSearchLower {
		if matchesQueryTerms(low, terms) {
			hits++
		}
	}
	m.fileHits = hits
	m.fileSearchQ = q
}

// lowerStrings returns the lowercased copy of each line, built once when the
// head-side file lines land so per-keystroke recounts never lowercase again.
func lowerStrings(lines []string) []string {
	if len(lines) == 0 {
		return nil
	}
	out := make([]string, len(lines))
	for i, ln := range lines {
		out[i] = strings.ToLower(ln)
	}
	return out
}

// searchFallbackAvailable reports whether the current query has no match in
// the shown diff but does have matches in the head-side whole file, so the
// footer can offer (and Enter can perform) the whole-file fallback.
func (m model) searchFallbackAvailable() bool {
	return m.cur == pageDiff && !m.diffFull && strings.TrimSpace(m.searchQuery) != "" &&
		len(m.searchHits) == 0 && m.fileHits > 0 &&
		m.fileSearchQ == strings.ToLower(strings.TrimSpace(m.searchQuery))
}

// lowerRuneLines returns the lowercased rune slice of each line, computed once
// on diff load so refreshSearch reuses it instead of lowercasing and slicing
// every line on each query change.
func lowerRuneLines(lines []string) [][]rune {
	if len(lines) == 0 {
		return nil
	}
	out := make([][]rune, len(lines))
	for i, pl := range lines {
		out[i] = []rune(strings.ToLower(pl))
	}
	return out
}

// matchSpans returns the rune index ranges [start,end) of every non-overlapping
// case-insensitive match of q in low (both already lowercased rune slices).
func matchSpans(low, q []rune) [][2]int {
	if len(q) == 0 || len(low) < len(q) {
		return nil
	}
	var spans [][2]int
	for pos := 0; pos+len(q) <= len(low); {
		found := -1
		for i := pos; i+len(q) <= len(low); i++ {
			ok := true
			for k := range q {
				if low[i+k] != q[k] {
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
		spans = append(spans, [2]int{found, found + len(q)})
		pos = found + len(q)
	}
	return spans
}

// guardGraphemeSpans drops spans that would split a multi-rune grapheme
// cluster of the plain line (for example highlighting "e" inside "e\u0301"):
// SGR codes inserted inside a cluster corrupt its rendering. The line itself
// still counts as a hit; only the unsafe highlight range is dropped.
func guardGraphemeSpans(plain string, spans [][2]int) [][2]int {
	if len(spans) == 0 || strings.IndexByte(plain, '\033') >= 0 {
		return spans
	}
	out := spans[:0]
	for _, sp := range spans {
		if cutsGraphemeCluster(plain, sp[0]) || cutsGraphemeCluster(plain, sp[1]) {
			continue
		}
		out = append(out, sp)
	}
	return out
}

// diffSearchTerms splits a diff search query into lowercased whitespace
// terms as rune slices: include terms (every one must occur on a matching
// line) and exclusion terms ("!word", none may occur). A blank query returns
// nil, nil, which means no search.
func diffSearchTerms(q string) (include, exclude [][]rune) {
	terms := queryTerms(q)
	if len(terms) == 0 {
		return nil, nil
	}
	for _, t := range terms {
		if isExcludeTerm(t) {
			exclude = append(exclude, []rune(t[1:]))
			continue
		}
		include = append(include, []rune(t))
	}
	return include, exclude
}

// lineSearchSpans returns the merged rune ranges of every include term's
// matches in low (already lowercased): nil when any include term is missing
// or any exclude term is present, otherwise the per-term matchSpans ranges
// sorted and merged so overlapping or adjacent matches share one span.
func lineSearchSpans(low []rune, include, exclude [][]rune) [][2]int {
	if len(include) == 0 && len(exclude) == 0 {
		return nil
	}
	for _, t := range exclude {
		if len(matchSpans(low, t)) > 0 {
			return nil
		}
	}
	if len(include) == 0 {
		// Only exclusion terms: every line that passed the exclusion check
		// matches, with nothing to highlight; return a non-nil empty span so
		// callers distinguish "matched without highlight" from "no match".
		return [][2]int{}
	}
	var spans [][2]int
	for _, t := range include {
		sp := matchSpans(low, t)
		if len(sp) == 0 {
			return nil
		}
		spans = append(spans, sp...)
	}
	if len(spans) < 2 {
		return spans
	}
	sort.Slice(spans, func(i, j int) bool {
		if spans[i][0] != spans[j][0] {
			return spans[i][0] < spans[j][0]
		}
		return spans[i][1] < spans[j][1]
	})
	merged := spans[:1]
	for _, sp := range spans[1:] {
		last := &merged[len(merged)-1]
		if sp[0] <= last[1] {
			if sp[1] > last[1] {
				last[1] = sp[1]
			}
			continue
		}
		merged = append(merged, sp)
	}
	return merged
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
func deltaArgs(width int, themeName string, layout diffLayout) []string {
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
	if layout.sideBySide(width) {
		args = append(args, "--side-by-side")
	}
	return args
}

// renderWithDelta formats a raw diff with delta when available, keeping the
// hunk header line so hunk jumps can find it. Without delta the raw unified
// diff (which has its own @@ headers) is used.
func renderWithDelta(rawDiff string, width int, themeName string, noColor bool, layout diffLayout) string {
	if strings.TrimSpace(rawDiff) == "" {
		return "(no changes)"
	}
	cmd := exec.Command("delta", deltaArgs(width, themeName, layout)...)
	cmd.Stdin = strings.NewReader(rawDiff)
	out, err := cmd.Output()
	if err != nil {
		if noColor {
			return stripANSI(rawDiff)
		}
		return rawDiff
	}
	text := strings.TrimRight(string(out), "\n")
	if noColor {
		// NO_COLOR: delta still emits its colours; strip them so both the UI
		// and the diff have no colour escapes while keeping line numbers and
		// layout text intact for parseDiffMeta.
		text = stripANSI(text)
	}
	return text
}

// findHunksPlain returns the indices of plain (ANSI-stripped) lines that start
// a hunk: visible text beginning with "@@ " or equal to "@@".
func findHunksPlain(plain []string) []int {
	var out []int
	for i, ln := range plain {
		if strings.HasPrefix(ln, "@@ ") || ln == "@@" {
			out = append(out, i)
		}
	}
	return out
}

// findHunks returns the rendered line indices that start a hunk (a line whose
// visible text begins with "@@ "). It strips ANSI from each line, so load paths
// that already hold plain text should use findHunksPlain instead.
func findHunks(lines []string) []int {
	var out []int
	for i, ln := range lines {
		if t := stripANSI(ln); strings.HasPrefix(t, "@@ ") || t == "@@" {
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
	// A failed load shows the reason and a retry hint instead of a blank
	// page (diffDisplay is empty on an error, so the normal loop draws
	// nothing).
	if m.diffErr != "" && !m.diffLoading {
		view = append(view, centerBlock([]string{
			fg(m.theme.Deleted, "diff failed: "+m.diffErr),
			fg(m.theme.Dim, m.diffDetail()+" · "+m.diffMode()),
			fg(m.theme.Faint, "r retry · Esc back"),
		}, m.width, diffRows)...)
		for len(view) < bodyH {
			view = append(view, "")
		}
		return m.scaffoldLines(view)
	}
	// A new empty file renders as a header-only diff, which delta prints as
	// nothing at all; treat "no visible line" as empty rather than showing a
	// blank pane.
	empty := !m.diffLoading && len(m.diffLines) == 0
	if !empty && !m.diffLoading {
		if len(m.diffPlain) > 0 {
			empty = !m.diffHasContent
		} else {
			// Models built without applyDiffLoaded (tests) may only set
			// diffLines: fall back to stripping ANSI here.
			empty = true
			for _, ln := range m.diffLines {
				if t := strings.TrimSpace(stripANSI(ln)); t != "" && t != "(no changes)" {
					empty = false
					break
				}
			}
		}
	}
	if empty {
		view = append(view, centerBlock([]string{
			fg(m.theme.Body, "no changes in this file"),
			fg(m.theme.Dim, m.diffDetail()+" · "+m.diffMode()),
			fg(m.theme.Faint, "f switch whole file / changed hunks"),
		}, m.width, diffRows)...)
	} else {
		var edLay editorBoxLayout
		edLayDone := false
		// Cache the body rows for the comment card currently being drawn: its
		// rows are consecutive display entries, so fetch the wrapped rows once
		// per card and reuse them for every row instead of rebuilding the
		// content key and re-querying the cache per row.
		cardInner := commentContentWidth(boxW)
		var cardRows []cardBodyRow
		cardRowsFor := ""
		for dispIdx := m.diffOff; dispIdx < end; dispIdx++ {
			d := m.diffDisplay[dispIdx]
			line := m.diffLines[d.codeIdx]
			if m.searchQuery != "" && !d.isComment && !d.isEditor {
				line = m.highlightLine(line, d.codeIdx)
			}
			if d.isEditor {
				if !edLayDone {
					edLay = m.editorBoxLayout()
					edLayDone = true
				}
				view = append(view, m.renderEditorRowLayout(d, boxW, edLay))
				continue
			}
			if d.isPreAttach {
				view = append(view, m.renderPreAttachRow(d, boxW))
				continue
			}
			if d.isComment {
				hovered := m.hoverRow == dispIdx+1
				if d.cardRow > 0 && d.cardRow < d.cardRows-1 && d.comment != nil {
					if cardRowsFor != d.comment.ID {
						cardRows = m.commentCardBodyRows(d.comment, cardInner)
						cardRowsFor = d.comment.ID
					}
					view = append(view, m.renderCommentCardBodyRow(d, boxW, hovered, cardInner, cardRows))
					continue
				}
				cardRowsFor = ""
				view = append(view, m.renderCommentCardRow(d, boxW, hovered))
				continue
			}
			selected := m.sameCommentLine(d.codeIdx, m.diffCur)
			hovered := m.hoverRow == dispIdx+1
			fitted := false
			scrollable := m.diffHOff > 0 && (d.codeIdx < 0 || d.codeIdx >= len(m.diffPlain) || !isHunkHeaderPlain(m.diffPlain[d.codeIdx]))
			if (selected || hovered || d.foldedComment) && !scrollable {
				var fw int
				var simple bool
				line, fw, simple = fitWidthW(line, w)
				fitted = simple && fw <= w
			}
			if !selected && !hovered && d.foldedComment {
				line = applyBg(line, m.theme.CommentLine)
			} else {
				line = withHover(line, selected, hovered, m.theme)
			}
			if marker := m.bookmarkMarker(d.codeIdx); marker != "" {
				line = marker + line
				fitted = false
			}
			if scrollable {
				// Horizontal scroll: drop the first hoff visible columns of
				// the already-styled code row, then clip to the viewport; a
				// bookmark marker stays pinned at the left edge.
				line = clip(ansi.TruncateLeft(line, m.diffHOff, ""), w)
				if marker := m.bookmarkMarker(d.codeIdx); marker != "" {
					line = clip(marker+line, w)
				}
				view = append(view, line)
				continue
			}
			if fitted {
				// fitWidthW already bounded the line to w columns and the
				// background helpers do not change its visible width, so the
				// clip rescan can be skipped.
				view = append(view, line)
			} else {
				view = append(view, clip(line, w))
			}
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
	return m.scaffoldLines(view)
}

func matchDisplay(hits []int, idx int) int {
	if len(hits) == 0 {
		return 0
	}
	return idx + 1
}

// highlightLine wraps every occurrence of the query in line with the search
// background, using the current match colour for the selected hit. It uses
// the match spans refreshSearch precomputed for lineIdx; there is no
// per-frame lowercasing or matching scan.
func (m model) highlightLine(line string, lineIdx int) string {
	if strings.TrimSpace(m.searchQuery) == "" {
		return line
	}
	spans := m.searchSpans[lineIdx]
	if m.searchSpans == nil {
		// Direct callers (tests, models built without refreshSearch) may set
		// the query without populated spans: derive them for this line.
		if lineIdx >= 0 && lineIdx < len(m.diffPlain) {
			include, exclude := diffSearchTerms(m.searchQuery)
			spans = guardGraphemeSpans(m.diffPlain[lineIdx], lineSearchSpans([]rune(strings.ToLower(m.diffPlain[lineIdx])), include, exclude))
		}
	}
	if len(spans) == 0 {
		return line
	}
	isCurrent := len(m.searchHits) > 0 && m.searchIdx < len(m.searchHits) &&
		m.searchHits[m.searchIdx] == lineIdx
	color := m.theme.Search
	if isCurrent {
		color = m.theme.SearchCurrent
	}
	// The monochrome theme has no search colour: emit no SGR at all rather
	// than a malformed background sequence.
	bgOpen := sgrBgOpenSeq(color)
	if bgOpen == "" {
		return line
	}

	// Insert SGR at span boundaries while walking the ANSI-bearing line and
	// counting visible runes.
	var b strings.Builder
	vis := 0
	inEsc := false
	spanIdx := 0
	open := false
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
		for spanIdx < len(spans) && vis >= spans[spanIdx][1] {
			spanIdx++
			if open {
				b.WriteString("\033[49m")
				open = false
			}
		}
		inMatch := spanIdx < len(spans) && vis >= spans[spanIdx][0] && vis < spans[spanIdx][1]
		if inMatch && !open {
			b.WriteString(bgOpen)
			open = true
		} else if !inMatch && open {
			b.WriteString("\033[49m")
			open = false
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
