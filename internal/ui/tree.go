package ui

import (
	"errors"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/lonsty/diffwalk/internal/diff"
	"github.com/lonsty/diffwalk/internal/git"
)

// updateTree dispatches a tree-page key through the keymap table.
func (m model) updateTree(k string) (tea.Model, tea.Cmd) {
	nm, cmd, _ := m.dispatchContext(ctxTree, k)
	return nm, cmd
}

func (m model) treeMove(k string) (tea.Model, tea.Cmd) {
	switch k {
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < len(m.rows)-1 {
			m.cursor++
		}
	}
	return m, nil
}

func (m model) treeOpen(k string) (tea.Model, tea.Cmd) {
	cur := m.currentNode()
	if cur == nil {
		return m, nil
	}
	if cur.IsDir {
		if !cur.Expanded {
			cur.Expanded = true
			m.refreshRows()
		} else if len(cur.Children) > 0 {
			m.cursor++
		}
		return m, nil
	}
	m.diffFromOverview = false
	return m, m.openDiff(cur)
}

func (m model) treeBack(k string) (tea.Model, tea.Cmd) {
	cur := m.currentNode()
	if cur == nil {
		return m, nil
	}
	if cur.IsDir && cur.Expanded {
		cur.Expanded = false
		m.refreshRows()
	} else if p := m.parentRow(m.cursor); p >= 0 {
		m.cursor = p
	}
	return m, nil
}

func (m model) treeReviewed(k string) (tea.Model, tea.Cmd) {
	cur := m.currentNode()
	if cur == nil {
		return m, nil
	}
	if cur.IsDir {
		cur.Expanded = !cur.Expanded
		m.refreshRows()
	} else if cur.File != nil {
		path := cur.File.Path
		cur.File.Reviewed = !cur.File.Reviewed
		m.syncReviewed(path)
		if m.treeSortSortsReviewed() {
			m.baseTree = nil
		}
		if m.revFilter != filterAll || m.treeSortSortsReviewed() {
			m.rebuild()
			m.cursor = m.treeRowIndex(path, false)
		}
	}
	return m, nil
}

// treeRowIndex returns the index of the visible row for path (a directory when
// isDir, else a file), or the clamped current cursor when the row is gone.
func (m *model) treeRowIndex(path string, isDir bool) int {
	for i, r := range m.rows {
		if r.Node != nil && r.Node.Path == path && r.Node.IsDir == isDir {
			return i
		}
	}
	return clamp(m.cursor, 0, max(0, len(m.rows)-1))
}

// treeHalfPage moves the tree cursor half a visible page up or down and keeps
// it in view (PgUp/Ctrl+U, PgDn/Ctrl+D), like the diff and help pages.
func (m model) treeHalfPage(k string) (tea.Model, tea.Cmd) {
	if len(m.rows) == 0 {
		return m, nil
	}
	delta := m.treeViewport().halfRows()
	if k == "pgup" || k == "ctrl+u" {
		delta = -delta
	}
	m.cursor = clamp(m.cursor+delta, 0, len(m.rows)-1)
	m.syncViewport()
	return m, nil
}

// treeReviewedAll is the V key: mark every file in the change set reviewed
// when any file is unreviewed, otherwise clear all reviewed marks. Only paths
// whose mark changed get fresh fingerprints and persistence; directory counts
// and filtered views follow the new marks.
func (m model) treeReviewedAll(k string) (tea.Model, tea.Cmd) {
	return m.toggleAllReviewed(), nil
}

// toggleAllReviewed flips the whole change set's reviewed marks: when any
// file is unreviewed every file is marked reviewed, otherwise all marks are
// cleared. Shared by the tree page's V and the diff page's V so both report
// the same notice and persist the same way.
func (m model) toggleAllReviewed() model {
	if len(m.files) == 0 {
		return m
	}
	mark := false
	for i := range m.files {
		if !m.files[i].Reviewed {
			mark = true
			break
		}
	}
	var changed []string
	for i := range m.files {
		if m.files[i].Reviewed == mark {
			continue
		}
		m.files[i].Reviewed = mark
		changed = append(changed, m.files[i].Path)
	}
	if len(changed) == 0 {
		return m
	}
	// Reconcile detached tree nodes with the new marks before syncing.
	var walk func([]*diff.TreeNode)
	walk = func(ns []*diff.TreeNode) {
		for _, n := range ns {
			if n.IsDir {
				walk(n.Children)
				continue
			}
			if n.File != nil {
				n.File.Reviewed = mark
			}
		}
	}
	if m.treeSortSortsReviewed() {
		m.baseTree = nil
	}
	walk(m.tree)
	if m.diffFile != nil {
		m.diffFile = m.fileAt(m.diffFile.Path)
	}
	// An explicit toggle wins over the opening load's auto-mark: the in-flight
	// diff load must not re-mark the file when it lands.
	m.diffOpened = false
	m.diffAutoMarkOff = true
	m.syncReviewed(changed...)
	if m.revFilter != filterAll || m.treeSortSortsReviewed() {
		m.rebuild()
	}
	// Clamp unconditionally so returning to the tree after the rows changed
	// (for example under an active review filter) shows a valid selection.
	m.cursor = clamp(m.cursor, 0, max(0, len(m.rows)-1))
	m.syncViewport()
	if mark {
		m.setNotice("marked " + countNoun(len(changed), "file") + " reviewed")
	} else {
		m.setNotice("cleared " + countNoun(len(changed), "reviewed mark"))
	}
	return m
}

// diffReviewedKey toggles the reviewed mark of the file shown on the diff
// page. It shares the tree page's persistence and node sync so directory
// counts, review filters and stored marks follow immediately.
func (m model) diffReviewedKey(k string) (tea.Model, tea.Cmd) {
	if m.diffPath == "" {
		return m, nil
	}
	idx := m.fileIndex(m.diffPath)
	if idx < 0 {
		return m, nil
	}
	path := m.diffPath
	mark := !m.files[idx].Reviewed
	if mark {
		// Marking records the content the reviewer saw: a failed diff or a
		// file that changed on disk since it was rendered must not be marked
		// reviewed for content the user never actually viewed.
		if m.diffErr != "" {
			m.setNotice("cannot mark reviewed: diff failed")
			return m, nil
		}
		if fresh := pathFingerprints(m.repo, m.baseCommit, m.head, []string{path})[path]; fresh != "" && m.fingerprints[path] != "" && fresh != m.fingerprints[path] {
			m.setNotice("file changed on disk · r reloads")
			return m, nil
		}
	}
	// An explicit toggle wins over the in-flight opening load's auto-mark.
	m.diffOpened = false
	m.diffAutoMarkOff = true
	m.files[idx].Reviewed = mark
	m.setTreeNodeReviewed(path, mark)
	m.persist(path)
	if mark {
		m.setNotice("marked reviewed · " + path)
	} else {
		m.setNotice("unreviewed · " + path)
	}
	return m, nil
}

// diffReviewedAll is the diff page's V key: the same whole-change-set toggle
// as the tree page's V.
func (m model) diffReviewedAll(k string) (tea.Model, tea.Cmd) {
	return m.toggleAllReviewed(), nil
}

func (m model) treeFold(k string) (tea.Model, tea.Cmd) {
	if cur := m.currentNode(); cur != nil {
		cur.Expanded = !cur.Expanded
		m.refreshRows()
	}
	return m, nil
}

func (m model) treeExpandAll(k string) (tea.Model, tea.Cmd) {
	m.expandAll(k == "shift+down")
	return m, nil
}

func (m model) treeGoto(k string) (tea.Model, tea.Cmd) {
	if k == "home" || k == "g" {
		m.cursor = 0
	} else {
		m.cursor = max(0, len(m.rows)-1)
	}
	return m, nil
}

func (m model) treeLowAttention(k string) (tea.Model, tea.Cmd) {
	m.showAll = !m.showAll
	m.rebuild()
	return m, nil
}

// treeSortKey cycles the tree sibling sort order (o forward, O backward)
// and keeps the cursor on the node it was on, matched by path (an internal
// directory keeps its path; a file keeps its file path).
func (m model) treeSortKey(k string) (tea.Model, tea.Cmd) {
	anchor := ""
	anchorDir := false
	haveAnchor := false
	if cur := m.currentNode(); cur != nil {
		anchor = cur.Path
		anchorDir = cur.IsDir
		haveAnchor = true
	}
	if k == "O" {
		m.treeSort = m.treeSort.PrevSort()
	} else {
		m.treeSort = m.treeSort.NextSort()
	}
	m.rebuild()
	if haveAnchor {
		for i, r := range m.rows {
			// Match path and kind: a deleted file `a` and an added directory
			// `a/` share the path, so matching the path alone could jump to
			// the other node.
			if r.Node != nil && r.Node.Path == anchor && r.Node.IsDir == anchorDir {
				m.cursor = i
				break
			}
		}
	}
	m.cursor = clamp(m.cursor, 0, max(0, len(m.rows)-1))
	m.syncViewport()
	return m, nil
}

func (m model) treeReviewedFilter(k string) (tea.Model, tea.Cmd) {
	dir := 1
	if k == "U" {
		dir = -1
	}
	m.revFilter = m.revFilter.next(dir)
	m.rebuild()
	return m, nil
}

func (m model) treeStartFilter(k string) (tea.Model, tea.Cmd) {
	m.filterMode = true
	m.filterCursor = len([]rune(m.filter))
	m.rememberFilterAnchor()
	m.cursor, m.offset = 0, 0
	return m, nil
}

// rememberFilterAnchor records the tree node under the cursor when the path
// filter input opens, so clearing the filter can restore that position.
func (m *model) rememberFilterAnchor() {
	m.filterAnchorOK = false
	m.filterAnchorPath = ""
	m.filterAnchorRow = m.cursor
	if n := m.currentNode(); n != nil {
		m.filterAnchorPath = n.Path
		m.filterAnchorOK = true
	}
}

// restoreFilterAnchor moves the tree cursor back to the row recorded when the
// path filter opened, matched by path so it survives the tree rebuild. When
// the node is gone it falls back to the recorded row index, clamped to the
// current rows.
func (m *model) restoreFilterAnchor() {
	if !m.filterAnchorOK {
		m.cursor = clamp(m.cursor, 0, max(0, len(m.rows)-1))
		m.syncViewport()
		return
	}
	for i, r := range m.rows {
		if r.Node != nil && r.Node.Path == m.filterAnchorPath {
			m.cursor = i
			m.syncViewport()
			m.filterAnchorOK = false
			return
		}
	}
	m.cursor = clamp(m.filterAnchorRow, 0, max(0, len(m.rows)-1))
	m.syncViewport()
	m.filterAnchorOK = false
}

// treeFilterActive reports whether a non-blank path filter is in effect. A
// whitespace-only query matches every path and is treated like no filter by
// badges, empty states and the Esc ladder as well as rebuild().
func treeFilterActive(m model) bool {
	return strings.TrimSpace(m.filter) != ""
}

// clearTreeFilter clears the active path filter and restores the cursor
// position remembered when the filter opened.
func (m *model) clearTreeFilter() {
	m.filterMode = false
	m.filter = ""
	m.filterCursor = 0
	m.rebuild()
	m.restoreFilterAnchor()
}

func (m model) treeNextUnreviewed(k string) (tea.Model, tea.Cmd) {
	dir := 1
	if k == "N" {
		dir = -1
	}
	m.jumpUnreviewed(dir)
	return m, nil
}

func (m model) treeIgnore(k string) (tea.Model, tea.Cmd) {
	// Arm the confirmation; handleConfirmKey writes the config when I is
	// pressed again.
	m.pendingConfirm = confirmIgnoreConfig
	return m, nil
}

// treeIgnoreWhitespace toggles the ignore-whitespace view from the tree page.
// It shares the state with the diff page's w key and reloads the change list
// so whitespace-only files drop out or come back.
func (m model) treeIgnoreWhitespace(k string) (tea.Model, tea.Cmd) {
	m.diffIgnoreWS = !m.diffIgnoreWS
	m.diffHOff = 0
	if m.repo == nil {
		return m, nil
	}
	return m, m.reloadCmd()
}

func (m model) treePickRef(k string) (tea.Model, tea.Cmd) {
	if k == "b" {
		return m.openPicker(editBase)
	}
	return m.openPicker(editHead)
}

// treeComments opens the comments overview page (all threads in the range).
func (m model) treeComments(k string) (tea.Model, tea.Cmd) {
	m.openCommentsOverview()
	return m, nil
}

func (m model) treeCompare(k string) (tea.Model, tea.Cmd) {
	m.compare = otherCompare(m.compare)
	m.cursor, m.offset = 0, 0
	return m, m.reloadCmd()
}

func (m model) treeExport(k string) (tea.Model, tea.Cmd) {
	m.exportComments()
	return m, nil
}

func (m model) treeSend(k string) (tea.Model, tea.Cmd) {
	return m.openClaudePicker()
}

func (m model) treeReload(k string) (tea.Model, tea.Cmd) {
	m.fetchErr = ""
	return m, m.reloadCmd()
}

func (m model) treeFetch(k string) (tea.Model, tea.Cmd) {
	if m.fetching {
		return m, nil
	}
	return m, m.fetchCmd()
}

// jumpUnreviewed moves the cursor to the next (dir > 0) or previous
// (dir < 0) unreviewed file row, wrapping around. With no unreviewed files it
// leaves the cursor in place and sets a notice.
func (m *model) jumpUnreviewed(dir int) {
	n := len(m.rows)
	if n == 0 {
		return
	}
	for step := 1; step <= n; step++ {
		idx := (m.cursor + dir*step%n + n) % n
		r := m.rows[idx]
		if r.Node != nil && !r.Node.IsDir && r.Node.File != nil && !r.Node.File.Reviewed {
			m.cursor = idx
			m.syncViewport()
			return
		}
	}
	if m.revFilter != filterAll {
		m.setNotice("no unreviewed files shown · u changes the filter")
		return
	}
	m.setNotice("all files reviewed")
}

func (m *model) parentRow(i int) int {
	if i < 0 || i >= len(m.rows) {
		return -1
	}
	d := m.rows[i].Depth
	for j := i - 1; j >= 0; j-- {
		if m.rows[j].Depth < d {
			return j
		}
	}
	return -1
}

func (m *model) expandAll(v bool) {
	var walk func([]*diff.TreeNode)
	walk = func(ns []*diff.TreeNode) {
		for _, n := range ns {
			if n.IsDir {
				n.Expanded = v
				walk(n.Children)
			}
		}
	}
	walk(m.tree)
	m.refreshRows()
}

// ---------- tree view ----------

func (m model) viewTree() string {
	bodyH := m.bodyHeight()
	w := m.width

	start := m.treeTop()

	lines := make([]string, 0, bodyH)
	// project root line: neutral bold name + dim slash (the root is context,
	// not a clickable entry, so it stays off the accent colour) followed by
	// the branch and repository status summary.
	lines = append(lines, m.treeRootLine(w))
	if len(m.rows) == 0 && m.listErr == "" {
		// The block sits below everything already drawn; give it the rest of
		// the body so extra prefix lines cannot push the frame out of shape.
		remaining := max(1, bodyH-len(lines))
		block := centerBlock(m.emptyTreeLines(), w, remaining)
		for i, ln := range block {
			block[i] = trimWidth(ln, w)
		}
		lines = append(lines, block...)
	}
	for i := start; i < len(m.rows) && len(lines) < bodyH; i++ {
		lines = append(lines, m.renderRow(m.rows[i], i == m.cursor, m.hoverRow == i+1, w))
	}
	for len(lines) < bodyH {
		lines = append(lines, "")
	}

	return m.scaffoldLinesBounded(lines)
}

// treeRootLine renders the tree's top line: the repository name, then the
// checked-out branch (or detached short hash) and the status summary, mirroring
// the repository picker's markers. The status is read asynchronously with the
// change list; when it failed to load, only the name and "/" are shown. The
// line is clipped to the width so narrow terminals never wrap.
func (m model) treeRootLine(w int) string {
	name := m.projectName()
	var b lineBuilder
	b.prealloc(w)
	b.sb.WriteByte(' ')
	b.addBoldColored(m.theme.Body, name)
	b.addColored(m.theme.Dim, "/")
	if m.statusOK {
		b.add("  ")
		b.add(m.repoBranchLabel(m.status))
		if seg := m.treeStatusSegments(m.status); seg != "" {
			b.add("  ")
			b.add(seg)
		}
		// fill/trimWidth keep the exact old byte semantics (including the
		// non-simple ansi.Truncate path); the builder only removes the
		// layered + allocations that built the pre-trim string.
		return fill(trimWidth(b.String(), w), w)
	}
	return trimWidth(fill(b.String(), w), w)
}

// treeStatusSegments mirrors repoStatusSegments for the tree root line but
// keeps every count off the accent colour: the tree body reserves no accent
// colour. Semantic colours for added/modified/ahead/behind are shared with the
// repository picker.
func (m model) treeStatusSegments(st git.RepoStatus) string {
	if st.Empty {
		return ""
	}
	var b strings.Builder
	b.Grow(64)
	first := true
	seg := func(color, text string) {
		if !first {
			b.WriteByte(' ')
		}
		first = false
		writeFg(&b, color, text)
	}
	if st.Staged > 0 {
		seg(m.theme.Added, "+"+itoa(st.Staged))
	}
	if st.Modified > 0 {
		seg(m.theme.Modified, "!"+itoa(st.Modified))
	}
	if st.Untracked > 0 {
		seg(m.theme.Dim, "?"+itoa(st.Untracked))
	}
	if st.Ahead > 0 {
		seg(m.theme.RepoAhead, "⇡"+itoa(st.Ahead))
	}
	if st.Behind > 0 {
		seg(m.theme.RepoBehind, "⇣"+itoa(st.Behind))
	}
	return b.String()
}

// emptyTreeLines explains why the tree has no rows. "Nothing changed" and
// "everything changed is filtered out" look the same on screen otherwise.
// emptyRangeSummary is the plain chip line shown when the tree has no
// changes; it renders the same keycap + chip text as the header without
// styling so the empty state stays readable.
func (m model) emptyRangeSummary() string {
	bp := m.chipParts(m.base, "base")
	hp := m.chipParts(m.head, "head")
	return m.chipSpanStyledPartsPlain(bp, "base") + " " + m.chipSeparatorText() + " " + m.chipSpanStyledPartsPlain(hp, "head")
}

func (m model) emptyTreeLines() []string {
	if treeFilterActive(m) && len(m.rows) == 0 {
		return []string{
			fg(m.theme.Body, "no files match \""+m.filter+"\""),
			fg(m.theme.Dim, "path filter is case-insensitive; space-separated terms must all match, !term excludes"),
			fg(m.theme.Faint, "esc clear filter · / edit filter"),
		}
	}
	hidden := 0
	visibleIgnoringRev := 0
	for _, f := range m.files {
		if f.LowAttention {
			hidden++
			if !m.showAll {
				continue
			}
		}
		visibleIgnoringRev++
	}
	wsHidden := 0
	if m.diffIgnoreWS {
		wsHidden = len(m.hiddenWS)
	}
	if len(m.files) == 0 {
		if m.diffIgnoreWS && m.hiddenWS == nil {
			// The ignore-whitespace view dropped every listed file but the full
			// change set could not be listed to count them; do not claim the
			// tree is clean.
			return []string{
				fg(m.theme.Body, "no visible changes"),
				fg(m.theme.Dim, "the ignore-whitespace view is on and hidden files could not be counted"),
				fg(m.theme.Faint, "W show them · b choose another base · h choose another head · r reload"),
			}
		}
		if wsHidden > 0 {
			return []string{
				fg(m.theme.Body, fmt.Sprintf("only whitespace-only changes (%d hidden)", wsHidden)),
				fg(m.theme.Dim, "git diff -w hides whitespace-only files"),
				fg(m.theme.Faint, "W show them · b choose another base · h choose another head"),
			}
		}
		return []string{
			fg(m.theme.Body, "no changes"),
			fg(m.theme.Dim, m.emptyRangeSummary()),
			fg(m.theme.Faint, "b choose another base · h choose another head · r reload"),
		}
	}
	// A reviewed filter that hides every otherwise-visible file gets its own
	// message telling the user how to clear it. When no file survives the
	// low-attention toggle either, the low-attention explanation is the useful
	// one instead.
	if m.revFilter != filterAll && len(m.rows) == 0 && visibleIgnoringRev > 0 {
		head := "no unreviewed files"
		dim := "the tree shows only unreviewed files"
		switch m.revFilter {
		case filterReviewed:
			head, dim = "no reviewed files", "the tree shows only reviewed files"
		case filterWithComments:
			head, dim = "no commented files", "the tree shows only files with comments"
		case filterOutdated:
			head, dim = "no outdated files", "the tree shows only files with outdated comments"
		case filterBookmarked:
			head, dim = "no bookmarked files", "the tree shows only bookmarked files"
		}
		return []string{
			fg(m.theme.Body, head),
			fg(m.theme.Dim, dim),
			fg(m.theme.Faint, "u show all files"),
		}
	}
	if wsHidden > 0 {
		return []string{
			fg(m.theme.Body, fmt.Sprintf("only low-attention or whitespace-only changes (%d hidden)", hidden+wsHidden)),
			fg(m.theme.Dim, "low-attention files follow the ignore rules · git diff -w hides whitespace-only files"),
			fg(m.theme.Faint, "a include low-attention · W show whitespace-only · b choose another base · h choose another head"),
		}
	}
	head := fmt.Sprintf("only low-attention files changed (%d hidden)", hidden)
	return []string{
		fg(m.theme.Body, head),
		fg(m.theme.Dim, "locked, generated and test files are filtered by the ignore rules"),
		fg(m.theme.Faint, "a include them · I generate default ignore config (press twice) · b choose another base · h choose another head"),
	}
}

func (m model) counts() (files, reviewed, lowAttention int) {
	for _, f := range m.files {
		if f.LowAttention {
			lowAttention++
			if !m.showAll {
				continue
			}
		}
		switch m.revFilter {
		case filterUnreviewed:
			if f.Reviewed {
				continue
			}
		case filterReviewed:
			if !f.Reviewed {
				continue
			}
		case filterWithComments:
			if m.fileCommentCounts(f.Path).Total() == 0 {
				continue
			}
		case filterOutdated:
			if m.fileCommentCounts(f.Path).Outdated == 0 {
				continue
			}
		case filterBookmarked:
			if m.fileBookmarkCount(f.Path) == 0 {
				continue
			}
		}
		files++
		if f.Reviewed {
			reviewed++
		}
	}
	return
}

// generateIgnoreConfig writes the commented default ignore rules to the
// global config path on demand. It never overwrites an existing file and
// reports the outcome on the tree page.
func (m *model) generateIgnoreConfig() {
	path := diff.IgnoreConfigPath()
	if path == "" {
		m.setNotice("cannot locate the ignore config path")
		return
	}
	switch err := diff.WriteDefaultIgnoreFile(path); {
	case err == nil:
		// Recompute the effective rules so a repository-local .diffwalkignore
		// layer is kept after the global default file is created.
		m.loadIgnore()
		m.rebuild()
		m.setNotice("ignore rules written to " + shortHome(path))
	case errors.Is(err, os.ErrExist):
		m.setNotice("ignore rules already exist: " + shortHome(path))
	default:
		m.setNotice("could not write ignore rules: " + err.Error())
	}
}

func otherCompare(mode git.CompareMode) git.CompareMode {
	if mode == git.CompareTwoDot {
		return git.CompareThreeDot
	}
	return git.CompareTwoDot
}

// compareLabel is the short mode name shown in page titles.
func (m model) compareLabel() string {
	if m.compare == git.CompareThreeDot {
		return "3-dot"
	}
	return "2-dot"
}

// diffBarMaxWidth is the upper bound of the per-file +/- change bar channel.
// Rationale (measured against mature tools, not picked arbitrarily):
//   - git diff --stat sizes its graph at ~36% of the terminal width
//     (COLUMNS=80 -> 21 cells, 100 -> 28, 120 -> 36 in this repo), but the
//     tree row also carries the name and the status zone.
//   - 8 cells gave poor resolution: on this repo's 16-file change set only 4
//     distinct bar lengths appeared (~35 lines/cell); 16 cells doubles it
//     (~17 lines/cell) while still fitting a 100-column row.
//
// The bar shrinks to width/5 on narrow terminals (see diffBarWidthFor) so it
// never crowds out the name, and is dropped entirely when even that is tight.
const diffBarMaxWidth = 16

// diffBarWidthFor returns the bar channel width for a terminal of width
// columns: 16 on wide rows, width/5 on narrow ones (a 60-column row keeps 12
// cells, a 40-column row keeps 8), never below 1.
func diffBarWidthFor(width int) int {
	if width/5 < diffBarMaxWidth {
		return max(1, width/5)
	}
	return diffBarMaxWidth
}

// treeRowRightEdge computes the shared right-hand geometry for a tree row whose
// left prefix (rails, icon, status letter and name) is prefixW columns wide.
// It returns the column where the row's right-aligned text ends (textLimit),
// the change-bar slot width (barW) and whether the slot exists (hasSlot). A
// file row keeps the fixed-width bar slot at the right edge and right-aligns
// its status zone against the slot; a directory row reserves the same slot as
// blank space so its count shares the file rows' text right edge. Callers
// pass the file-row prefix width (directory rows add the 2-column status
// letter slot) so both row kinds take the same branch. When the row is too
// narrow to keep the slot, the text falls back to the row's edge.
func treeRowRightEdge(width, prefixW int) (textLimit, barW int, hasSlot bool) {
	barW = diffBarWidthFor(width)
	if width-1-barW > prefixW+2 {
		return width - 1 - barW - 1, barW, true
	}
	return width - 1, 0, false
}

// diffBar draws a fixed-width ratio bar (git diff --stat style "++++----")
// scaled against the largest change in the change set: '+' proportional to
// Added, '-' proportional to Deleted. A file with no line changes or a binary
// file gets no bar. The scale comes from the cached m.maxChange so the bar
// never depends on scroll position or the low-attention filter.
func (m model) diffBar(f *diff.FileEntry, width int) string {
	plus, minus, ok := m.diffBarCounts(f, width)
	if !ok {
		return ""
	}
	plusText, minusText := diffBarText(&diffBarPlus, plus), diffBarText(&diffBarMinus, minus)
	if f.Reviewed || f.LowAttention {
		// Reviewed / low-attention rows dim the bar: build the plain text
		// directly and faint it instead of colouring then stripping.
		return faint(plusText + minusText)
	}
	var bar strings.Builder
	if plus > 0 {
		bar.WriteString(fg(m.theme.Added, plusText))
	}
	if minus > 0 {
		bar.WriteString(fg(m.theme.Deleted, minusText))
	}
	return bar.String()
}

// diffBarCounts returns the bar's plus/minus cell counts and whether the file
// draws a bar at all.
func (m model) diffBarCounts(f *diff.FileEntry, width int) (plus, minus int, ok bool) {
	if f == nil || f.IsBinary || m.maxChange <= 0 {
		return 0, 0, false
	}
	total := f.Added + f.Deleted
	if total <= 0 {
		return 0, 0, false
	}
	maxW := diffBarWidthFor(width)
	barLen := int(math.Round(float64(total) / float64(m.maxChange) * float64(maxW)))
	if barLen < 1 {
		barLen = 1
	}
	if barLen > maxW {
		barLen = maxW
	}
	// Split barLen into plus/minus proportional to Added/Deleted. When only
	// one cell is available for a mixed change, show the dominant side so the
	// bar never inverts direction.
	switch {
	case f.Added == 0:
		plus = 0
	case f.Deleted == 0:
		plus = barLen
	case barLen == 1:
		if f.Added >= f.Deleted {
			plus = 1
		}
	default:
		plus = int(math.Round(float64(f.Added) / float64(total) * float64(barLen)))
		if plus < 1 {
			plus = 1
		}
		if plus > barLen-1 {
			plus = barLen - 1
		}
	}
	return plus, barLen - plus, true
}

var diffBarPlus = [...]string{"", "+", "++", "+++", "++++", "+++++", "++++++", "+++++++", "++++++++", "+++++++++", "++++++++++", "+++++++++++", "++++++++++++", "+++++++++++++", "++++++++++++++", "+++++++++++++++", "++++++++++++++++"}

var diffBarMinus = [...]string{"", "-", "--", "---", "----", "-----", "------", "-------", "--------", "---------", "----------", "-----------", "------------", "-------------", "--------------", "---------------", "----------------"}

func diffBarText(table *[diffBarMaxWidth + 1]string, n int) string {
	if n < 0 {
		n = 0
	}
	if n >= len(table) {
		n = len(table) - 1
	}
	return table[n]
}

// addDiffBar writes the change bar directly into the row builder and pads the
// slot to barW columns, avoiding the temporary diffBar string and its second
// width scan in fill. barW MUST be diffBarWidthFor(width) or wider, so the
// scaled bar never exceeds the slot.
func (m model) addDiffBar(l *lineBuilder, f *diff.FileEntry, width, barW int) {
	plus, minus, ok := m.diffBarCounts(f, width)
	if !ok {
		l.padTo(l.Width() + barW)
		return
	}
	barLen := plus + minus
	plusText, minusText := diffBarText(&diffBarPlus, plus), diffBarText(&diffBarMinus, minus)
	if f.Reviewed || f.LowAttention {
		l.sb.WriteString("\033[2m")
		l.sb.WriteString(plusText)
		l.sb.WriteString(minusText)
		l.sb.WriteString("\033[22m")
		l.w += barLen
	} else {
		if plus > 0 {
			l.addColoredKnown(m.theme.Added, plusText, plus)
		}
		if minus > 0 {
			l.addColoredKnown(m.theme.Deleted, minusText, minus)
		}
	}
	l.padTo(l.Width() + barW - barLen)
}

// Status-letter-plus-space strings are fixed and reused so the row prefix
// does not allocate a new string per rendered row.
const (
	statusAddedSpace     = "A "
	statusDeletedSpace   = "D "
	statusModifiedSpace  = "M "
	statusRenamedSpace   = "R "
	statusUntrackedSpace = "? "
)

func statusLetterSpace(st byte) string {
	switch st {
	case 'A':
		return statusAddedSpace
	case 'D':
		return statusDeletedSpace
	case 'R':
		return statusRenamedSpace
	case '?':
		return statusUntrackedSpace
	}
	return statusModifiedSpace
}

// fileStatusZone returns the unified right-hand status zone for a file row as
// a flat token list. Every token is joined by the same dim " · " (the header
// stats use the same separator), so the zone reads as one list:
//
//	✓ · <comments icon> 2/3 · low · +57 -11
//
// Fixed order: reviewed ✓, comment count, low-attention, diff stat. The
// change bar is NOT a token: it lives in a fixed-width column at the row's
// right edge (see renderRow) so bars align across rows and their lengths are
// directly comparable. The comment count mirrors the directory
// reviewed/total convention (N when nothing is resolved, resolved/total while
// some are, total/total dimmed when all are) and puts a space between the
// comment icon (Nerd Font md-comment_text_outline glyph, ◆ when icons are
// off) and its number so a wide glyph never overlaps.
func (m model) fileStatusZone(f *diff.FileEntry) []string {
	tokens := m.appendStatusTokens(nil, f)
	if len(tokens) == 0 {
		return nil
	}
	out := make([]string, len(tokens))
	for i, t := range tokens {
		out[i] = t.text
	}
	return out
}

// appendStatusTokens appends the status-zone tokens (each with its measured
// width) to dst. renderRow passes a small stack buffer so the common row does
// not allocate a token slice; fileStatusZone wraps it for the tests and any
// caller that wants the plain token strings.
func (m model) appendStatusTokens(dst []statusToken, f *diff.FileEntry) []statusToken {
	if f.Reviewed {
		dst = append(dst, makeStatusTokenKnown(fg(m.theme.Reviewed, "✓"), 1, true))
	}
	if counts := m.fileCommentCounts(f.Path); counts.Total() > 0 {
		dst = appendCommentCountToken(dst, m, counts)
	}
	if n := m.fileBookmarkCount(f.Path); n > 0 {
		dst = append(dst, makeStatusTokenKnown(fg(m.theme.Accent, "b "+itoa(n)), 2+digitLen(n), true))
	}
	if f.LowAttention {
		dst = append(dst, makeStatusTokenKnown(fg(m.theme.LowAttention, "low"), 3, true))
	}
	if f.Reviewed || f.LowAttention {
		// Dimmed rows faint the plain stat directly instead of colouring and
		// stripping it back out. The plain stat is printable ASCII, so its
		// width is its byte length and it takes the simple width path.
		if st, w := statFaint(f); st != "" {
			dst = append(dst, makeStatusTokenKnown(st, w, true))
		}
	} else if stat, w := statOf(f, m.theme); stat != "" {
		dst = append(dst, makeStatusTokenKnown(stat, w, true))
	}
	return dst
}

// appendCommentCountToken builds the comment-count status token (icon count or
// resolved/total fraction, plus " !N" when outdated comments exist) directly
// into one stack-buffered string with the cached foreground SGR prefixes,
// matching the old fg(...) concatenation bytes without intermediate strings.
func appendCommentCountToken(dst []statusToken, m model, counts commentCounts) []statusToken {
	total := counts.Total()
	// The fraction's numerator is the active resolved count only (outdated
	// comments, even resolved ones, belong to the !N warning).
	resolved := counts.Resolved
	ic := commentIcon(m.opts.Icons) + " "
	color := m.theme.CommentMeta
	num := resolved
	showTotal := true
	switch {
	case resolved == 0:
		num, showTotal = total, false
	case resolved == total:
		num, showTotal = total, true
		color = m.theme.CommentFold
	}
	var buf [64]byte
	out := buf[:0]
	open := sgrFgOpen(color)
	if open != "" {
		out = append(out, open...)
	}
	iconW, iconSimple := widthOfSimple(ic)
	out = append(out, ic...)
	out = strconv.AppendInt(out, int64(num), 10)
	w := iconW + digitLen(num)
	if showTotal {
		out = append(out, '/')
		out = strconv.AppendInt(out, int64(total), 10)
		w += 1 + digitLen(total)
	}
	if open != "" {
		out = append(out, "\033[39m"...)
	}
	if counts.Outdated > 0 {
		if open2 := sgrFgOpen(m.theme.Modified); open2 != "" {
			out = append(out, open2...)
		}
		out = append(out, " !"...)
		out = strconv.AppendInt(out, int64(counts.Outdated), 10)
		if open2 := sgrFgOpen(m.theme.Modified); open2 != "" {
			out = append(out, "\033[39m"...)
		}
		w += 2 + digitLen(counts.Outdated)
	}
	return append(dst, makeStatusTokenKnown(string(out), w, iconSimple))
}

// digitLen is the decimal digit count of n >= 0.
func digitLen(n int) int {
	if n < 10 {
		return 1
	}
	d := 0
	for n > 0 {
		n /= 10
		d++
	}
	return d
}

// statusToken is one status-zone token with its width measured once at
// construction time, so joining, fitting and right-aligning the zone never
// rescan the same text. simple records whether the width came from the
// widthOf scan (all runes in the simple set) rather than the vw fallback.
type statusToken struct {
	text   string
	w      int
	simple bool
}

func makeStatusToken(text string) statusToken {
	w, simple := widthOfSimple(text)
	if !simple {
		w = vw(text)
	}
	return statusToken{text: text, w: w, simple: simple}
}

// makeStatusTokenKnown builds a token whose visible width w and simple-width
// status are already known (fixed-vocabulary or plain-ASCII tokens), skipping
// the width scan. Callers MUST only pass text whose visible runes are in the
// simple width set and whose width equals w (the theme colour only adds SGR
// escapes, which contribute no columns).
func makeStatusTokenKnown(text string, w int, simple bool) statusToken {
	return statusToken{text: text, w: w, simple: simple}
}

// statusTokensSimple reports whether every token in tokens takes the simple
// width path; when true the joined zone width equals the sum of token widths
// plus separators.
func statusTokensSimple(tokens []statusToken) bool {
	for _, t := range tokens {
		if !t.simple {
			return false
		}
	}
	return true
}

// statusZoneJoin joins tokens from index from with sep into one string and
// returns its width. Simple tokens sum their recorded widths; a non-simple
// token falls back to vw on the joined string so grapheme boundaries behave
// exactly like the old join+vw path.
func statusZoneJoin(tokens []statusToken, from int, sep string, sepW int) (string, int) {
	if from >= len(tokens) {
		return "", 0
	}
	var sb strings.Builder
	size := 0
	for _, t := range tokens[from:] {
		size += len(t.text)
	}
	if n := len(tokens) - from; n > 1 {
		size += (n - 1) * len(sep)
	}
	sb.Grow(size)
	width := 0
	for i := from; i < len(tokens); i++ {
		if i > from {
			sb.WriteString(sep)
			width += sepW
		}
		sb.WriteString(tokens[i].text)
		width += tokens[i].w
	}
	joined := sb.String()
	if statusTokensSimple(tokens[from:]) {
		return joined, width
	}
	return joined, vw(joined)
}

// statusZoneWidth returns the joined width of tokens from index from without
// building the joined string. Simple tokens sum their recorded widths.
func statusZoneWidth(tokens []statusToken, from, sepW int) int {
	n := len(tokens) - from
	if n <= 0 {
		return 0
	}
	width := (n - 1) * sepW
	for _, t := range tokens[from:] {
		width += t.w
	}
	return width
}

// fitStatusTokenFrom returns the index of the first token kept in the trailing
// subset whose joined width fits in avail columns, applying the same rule as
// fitTokens using the widths recorded on the tokens.
func fitStatusTokenFrom(tokens []statusToken, avail, sepW int) int {
	if len(tokens) <= 1 {
		return 0
	}
	total := (len(tokens) - 1) * sepW
	for _, t := range tokens {
		total += t.w
	}
	from := 0
	for len(tokens)-from > 1 && total > avail {
		total -= tokens[from].w + sepW
		from++
	}
	return from
}

// joinStatusTokens joins status tokens with the shared dim separator.
func (m model) joinStatusTokens(tokens []string) string {
	return strings.Join(tokens, fg(m.theme.Faint, " · "))
}

// fitTokens keeps the trailing subset of tokens whose joined width fits in
// avail columns, dropping leading tokens (least important first) so a narrow
// row still shows the tail of the zone instead of losing it whole. A single
// token that still does not fit is kept as-is and trimmed by the caller.
func (m model) fitTokens(tokens []string, avail int) []string {
	if len(tokens) <= 1 {
		return tokens
	}
	sepW := vw(fg(m.theme.Faint, " · "))
	total := 0
	for _, t := range tokens {
		total += vw(t)
	}
	total += (len(tokens) - 1) * sepW
	for len(tokens) > 1 && total > avail {
		total -= vw(tokens[0]) + sepW
		tokens = tokens[1:]
	}
	return tokens
}

// dirCountLabel renders a directory row's right-hand count label ("N" when
// untouched, "R/N" while in progress, "N/N" when complete) and its visible
// width in one allocation from stack-buffered digits, with the same bytes as
// fg(color, plain) or bold(fg(color, plain)).
func dirCountLabel(n *diff.TreeNode, th Theme) (string, int) {
	allReviewed := n.Files > 0 && n.Reviewed == n.Files
	var nbuf [32]byte
	out := nbuf[:0]
	color := th.Dim
	boldLabel := false
	switch {
	case allReviewed:
		out = strconv.AppendInt(out, int64(n.Files), 10)
		out = append(out, '/')
		out = strconv.AppendInt(out, int64(n.Files), 10)
		color = th.Reviewed
	case n.Reviewed > 0:
		out = strconv.AppendInt(out, int64(n.Reviewed), 10)
		out = append(out, '/')
		out = strconv.AppendInt(out, int64(n.Files), 10)
		color = th.Body
		boldLabel = true
	default:
		out = strconv.AppendInt(out, int64(n.Files), 10)
	}
	w := len(out)
	open := sgrFgOpen(color)
	var sb strings.Builder
	sb.Grow(len(open)*2 + w + 16)
	if boldLabel {
		sb.WriteString(sgrBold)
	}
	if open != "" {
		sb.WriteString(open)
	}
	sb.Write(out)
	if open != "" {
		sb.WriteString("\033[39m")
	}
	if boldLabel {
		sb.WriteString(sgrUnbold)
	}
	return sb.String(), w
}

// renderRow draws one tree line. Selected/hovered rows carry their
// highlight background inline while the line is built (one allocation for
// the final string instead of building the plain row and rewriting it
// through applyBg); over-wide or multi-line rows are trimmed in place on the
// already-highlighted row.
func (m model) renderRow(r diff.Row, selected, hovered bool, width int) string {
	bg := highlightBg(m.theme, selected, hovered)
	var b lineBuilder
	b.prealloc(width)
	if bg != "" {
		b.highlighted(bg)
	}
	m.buildRow(&b, r, width)
	line := b.StringPadded(width)
	needsTrim := strings.ContainsRune(line, '\n') || b.Width() > width || (b.needsVW && vw(line) > width)
	if needsTrim {
		// Trim the already-highlighted row in place: the highlight was applied
		// while building, so no plain rebuild + applyBg rewrite is needed
		// (TestRenderRowMatchesReference compares against the old order).
		line = trimTreeRow(line, &b, width)
	}
	return line
}

// trimTreeRow truncates an over-wide tree row (and trims each physical line
// of a row containing a newline) to width, using the grapheme-aware ansi
// path when the builder saw a non-simple rune.
func trimTreeRow(line string, b *lineBuilder, width int) string {
	switch {
	case strings.ContainsRune(line, '\n'):
		parts := strings.Split(line, "\n")
		for i, p := range parts {
			if b.needsVW {
				if vw(p) > width {
					parts[i] = ansi.Truncate(p, width, "")
				}
			} else {
				parts[i] = trimWidth(p, width)
			}
		}
		return strings.Join(parts, "\n")
	case b.Width() > width || (b.needsVW && vw(line) > width):
		if b.needsVW {
			return ansi.Truncate(line, width, "")
		}
		return trimWidth(line, width)
	}
	return line
}

// buildRow writes the content of one tree row into b (prefix rails, icon,
// name, status zone and diff bar); renderRow owns the width fitting and
// highlight background.
func (m model) buildRow(b *lineBuilder, r diff.Row, width int) {
	// tree rails: depth columns of ancestry, then this row's branch
	for i := 0; i < r.Depth; i++ {
		if r.More[i] {
			b.addColored(m.theme.Guide, "│  ")
		} else {
			b.add("   ")
		}
	}
	if r.Last {
		b.addColored(m.theme.Guide, "└─ ")
	} else {
		b.addColored(m.theme.Guide, "├─ ")
	}

	n := r.Node
	if n.IsDir {
		icon := iconDirOpen
		if !n.Expanded {
			icon = iconDirShut
		}
		if !m.opts.Icons {
			icon = "▸"
			if n.Expanded {
				icon = "▾"
			}
		}
		// a directory whose files are all reviewed dims with them
		allReviewed := n.Files > 0 && n.Reviewed == n.Files
		dirColor := m.theme.Dir
		if allReviewed {
			dirColor = m.theme.Reviewed
		}
		b.addColored(dirColor, icon)
		b.add(" ")
		// Clip a long directory name so the "/" and the right-hand count (or
		// the row edge) always fit within the terminal width.
		label := ""
		labelW := 0
		if n.Files > 0 {
			// Neutral progression: weak when untouched, bold body while in
			// progress, reviewed-dim when complete. No accent colour: the
			// count is state, not a clickable entry.
			label, labelW = dirCountLabel(n, m.theme)
		}
		// The directory count shares the file rows' text right edge: when a
		// file row at this width keeps the change-bar slot, reserve the same
		// slot as blank space on the directory row too. Slot existence is
		// decided from the file-row prefix (icon + space + status letter +
		// space = this row's prefix plus 2), so directory and file rows can
		// never disagree about whether the slot exists; like the file rows,
		// the name clips (down to one column) rather than dropping the slot.
		countLimit, _, _ := treeRowRightEdge(width, b.Width()+2)
		avail := countLimit - b.displayWidth() - 1 // "/" plus one space before count
		if labelW > 0 {
			avail -= labelW + 1
		}
		dirName := n.Name
		if avail < vw(dirName) {
			dirName = clip(dirName, max(1, avail))
		}
		if treeFilterActive(m) {
			spans := queryMatchSpans(dirName, m.filter)
			b.writeMatchText(dirColor, !allReviewed, m.theme.Accent, dirName, spans)
		} else if allReviewed {
			b.addColored(dirColor, dirName)
		} else {
			b.addBoldColored(dirColor, dirName)
		}
		b.addColored(m.theme.Dim, "/")
		// right: total when untouched, reviewed/total while in progress
		if labelW > 0 {
			b.rightAlign(label, countLimit)
		}
	} else {
		f := n.File
		// reviewed and low-attention files share one dim tone; state is the colour
		dimmed := f.Reviewed || f.LowAttention
		nameColor, iconColor := m.theme.Body, m.theme.Body
		if dimmed {
			if f.LowAttention && !f.Reviewed {
				nameColor, iconColor = m.theme.LowAttention, m.theme.LowAttention
			} else {
				nameColor, iconColor = m.theme.Reviewed, m.theme.Reviewed
			}
		}
		b.addColored(iconColor, m.iconForFile(f.Path))
		b.add(" ")

		st := statusOf(f)
		stText := statusLetterSpace(st)
		if dimmed {
			b.addColoredKnown(iconColor, stText, 2)
		} else {
			b.addColoredKnown(statusColor(f, m.theme), stText, 2)
		}
		if !dimmed {
			switch st {
			case 'A':
				nameColor = m.theme.Added
			case 'D':
				nameColor = m.theme.Deleted
			case 'R':
				nameColor = m.theme.Modified
			case '?':
				nameColor = m.theme.Untracked
			}
		}
		// Right-hand layout of a file row, right to left:
		//   1. a fixed-width change bar column at the right edge (left-aligned
		//      inside its slot), so bars start at the same column on every row
		//      and their lengths are directly comparable;
		//   2. one gap column;
		//   3. the flat status zone ("✓ · <icon> 2/3 · low · +57 -11"),
		//      right-aligned against the bar column.
		// Clipping priority: clip the name first, then drop the bar column,
		// then drop leading status tokens; the diff stat stays last.
		// Token collection without a slice: the common row has just the diff
		// stat, so the status zone is built into a small array on the stack.
		// appendStatusTokens emits at most five tokens (reviewed, comment
		// count, bookmark count, low, diff stat); a sixth would grow past
		// tokBuf onto the heap (still correct, just allocated).
		var tokBuf [5]statusToken
		tokens := m.appendStatusTokens(tokBuf[:0], f)
		// The separator string and its width are only needed when the zone
		// joins two or more tokens; the common single-token row (diff stat
		// only) never builds or scans it.
		sep, sepW := "", 0
		if len(tokens) > 1 {
			sep = fg(m.theme.Faint, " · ")
			sepW = 3
		}
		// The bar column exists for every file row at a given width, based on
		// the row prefix only (never on this row's own tokens) so bars start
		// at the same column on every row and stay comparable; the name and
		// the zone clip into the room left of the column. A row without any
		// status tokens does not paint the slot (but the shared geometry above
		// still counts the slot for alignment).
		zoneLimit, barW, hasSlot := treeRowRightEdge(width, b.Width())
		includeBar := hasSlot && len(tokens) > 0
		name := n.Name
		from := 0
		zone := ""
		zoneW := 0
		if len(tokens) > 0 {
			// Reserve room for the full zone first; the name clips into what
			// is left. If even a single-char name leaves too little, drop
			// leading tokens instead so the zone never vanishes whole.
			// Fit arithmetic uses vw (ansi.StringWidth) so it agrees with clip
			// and ansi.Truncate on combining graphemes. displayWidth reuses the
			// builder's maintained width for simple text and rescans only when
			// a grapheme sequence made widthOf ambiguous.
			zoneFull, zoneFullW := tokens[0].text, tokens[0].w
			if len(tokens) > 1 {
				zoneFull, zoneFullW = statusZoneJoin(tokens, 0, sep, sepW)
			}
			bw := b.displayWidth()
			avail := zoneLimit - bw - zoneFullW - 1
			nameW := zoneWidthSimple(name)
			if avail < nameW {
				name = clip(name, max(1, avail))
				nameW = zoneWidthSimple(name)
			}
			from = fitStatusTokenFrom(tokens, zoneLimit-bw-nameW-1, sepW)
			if from == 0 {
				zone, zoneW = zoneFull, zoneFullW
			} else {
				zone, zoneW = statusZoneJoin(tokens, from, sep, sepW)
			}
		}
		if treeFilterActive(m) {
			b.writeMatchText(nameColor, false, m.theme.Accent, name, queryMatchSpans(name, m.filter))
		} else {
			b.addColored(nameColor, name)
		}
		if zone != "" {
			if avail := zoneLimit - b.displayWidth() - 1; avail > 0 {
				if zoneW > avail {
					zone = trimWidth(zone, avail)
					zoneW = widthOf(zone)
				}
				b.rightAlignWidth(zone, zoneW, zoneLimit)
			}
		}
		if includeBar {
			b.padTo(width - 1 - barW)
			m.addDiffBar(b, f, width, barW)
		}
	}

}
