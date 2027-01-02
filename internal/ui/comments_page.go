package ui

import (
	"fmt"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/comment"
	"github.com/lonsty/diffwalk/internal/diff"
)

// commentsOverviewState is the embedded feature unit holding the comments
// overview page state and the page it returns to.
type commentsOverviewState struct {
	commentsPage commentsState
	commentsPrev page
}

// commentsState is the comments overview page: every thread in the current
// range listed with its file, anchor, status, author and summary, with
// keyboard/mouse navigation, filtering, a jump back to the diff line and
// inline resolve/delete.
// commentsStateFilter is the comments overview's status filter cycle.
type commentsStateFilter int

const (
	commentsFilterAll commentsStateFilter = iota
	commentsFilterOpen
	commentsFilterResolved
	commentsFilterOutdated
	commentsFilterUnresolved
)

// commentsStateFilters is the cycle order for s/S.
var commentsStateFilters = []commentsStateFilter{
	commentsFilterAll, commentsFilterOpen, commentsFilterResolved,
	commentsFilterOutdated, commentsFilterUnresolved,
}

// next cycles the state filter in dir (+1 forward, -1 backward).
func (f commentsStateFilter) next(dir int) commentsStateFilter {
	for i, v := range commentsStateFilters {
		if v == f {
			n := len(commentsStateFilters)
			return commentsStateFilters[(i+dir+n)%n]
		}
	}
	return commentsFilterAll
}

func (f commentsStateFilter) label() string {
	switch f {
	case commentsFilterOpen:
		return "open"
	case commentsFilterResolved:
		return "resolved"
	case commentsFilterOutdated:
		return "outdated"
	case commentsFilterUnresolved:
		return "unresolved"
	}
	return "all"
}

// matches reports whether a row's current status passes the filter.
func (f commentsStateFilter) matches(status string) bool {
	switch f {
	case commentsFilterOpen:
		return status == "open"
	case commentsFilterResolved:
		return status == "resolved"
	case commentsFilterOutdated:
		return status == "outdated"
	case commentsFilterUnresolved:
		return status == "open" || status == "outdated"
	}
	return true
}

// commentsSort is the comments overview's sort cycle.
type commentsSort int

const (
	commentsSortPath commentsSort = iota
	commentsSortStatus
	commentsSortUpdated
	commentsSortUnresolved
	commentsSortOpen
	commentsSortOutdated
	commentsSortReplies
	commentsSortAuthor
)

var commentsSorts = []commentsSort{
	commentsSortPath, commentsSortStatus, commentsSortUpdated,
	commentsSortUnresolved, commentsSortOpen, commentsSortOutdated, commentsSortReplies,
	commentsSortAuthor,
}

func (s commentsSort) next(dir int) commentsSort {
	for i, v := range commentsSorts {
		if v == s {
			n := len(commentsSorts)
			return commentsSorts[(i+dir+n)%n]
		}
	}
	return commentsSortPath
}

func (s commentsSort) label() string {
	switch s {
	case commentsSortStatus:
		return "status"
	case commentsSortUpdated:
		return "updated"
	case commentsSortUnresolved:
		return "unresolved"
	case commentsSortOpen:
		return "open"
	case commentsSortOutdated:
		return "outdated"
	case commentsSortReplies:
		return "replies"
	case commentsSortAuthor:
		return "author"
	}
	return "path"
}

type commentsState struct {
	cursor       int
	offset       int
	filterMode   bool
	filter       string
	filterCursor int
	stateFilter  commentsStateFilter
	sort         commentsSort
	click        clickTracker
	// pendingID/pendingPath remember the row a delete confirmation was armed
	// for, so the confirmation deletes that comment even if the selection
	// moved during the prompt.
	pendingID   string
	pendingPath string
	// pendingRows holds the visible-set snapshot a filtered d or X batch
	// delete confirmation acts on (arm-time snapshot so cursor moves while
	// armed do not change the target set).
	pendingRows []commentRow
	// jumpPath/jumpLine/jumpOld/jumpID carry the target of an Enter jump
	// until the diff load lands in applyDiffLoaded.
	jumpPath string
	jumpLine int // new-side anchor when the comment has one, else 0
	jumpOld  int
	jumpID   string
	jumpSet  bool
}

// commentRow is one row of the overview list.
type commentRow struct {
	path string
	c    Comment
}

// commentRowStatus returns the exclusive three-type state label: outdated,
// resolved or open (outdated wins over resolved, matching the CLI).
func (m model) commentRowStatus(row commentRow) string {
	if m.isOutdated(row.path, row.c.ID) {
		return "outdated"
	}
	if row.c.Resolved {
		return "resolved"
	}
	return "open"
}

// commentsVisibleCache is a pointer-shared memo of the overview's sorted rows
// and filtered visible rows. The model is copied by value on every Update and
// View, so the memo lives behind a pointer and is invalidated by a revision
// bump (invalidateCommentsCache) whenever m.comments or m.outdatedComments
// changes. Sort mode, text filter and state filter are separate keys for the
// rows and the visible slice so recomputing one never validates the other.
type commentsVisibleCache struct {
	rev uint64

	rowsSet  bool
	rowsRev  uint64
	rowsSort commentsSort
	rows     []commentRow

	visibleSet bool
	visRev     uint64
	visSort    commentsSort
	visFilter  string
	visState   commentsStateFilter
	visible    []commentRow

	// computes counts visible-set recomputations; tests use it to prove a
	// render frame computes the visible set at most once per key.
	computes int
}

// invalidateCommentsCache drops every memoized overview result; call it after
// any change to m.comments or m.outdatedComments.
func (m *model) invalidateCommentsCache() {
	if m.commentsRowsCache != nil {
		c := m.commentsRowsCache
		c.rev++
		c.rowsSet = false
		c.rows = nil
		c.visibleSet = false
		c.visible = nil
	}
}

// commentRowsCached returns the sorted overview rows, reusing the memo when
// the data revision and sort mode match.
func (m model) commentRowsCached() []commentRow {
	c := m.commentsRowsCache
	if c == nil {
		return m.commentRows()
	}
	mode := m.commentsPage.sort
	if c.rowsSet && c.rowsRev == c.rev && c.rowsSort == mode {
		return c.rows
	}
	rows := m.commentRows()
	c.rows = rows
	c.rowsRev = c.rev
	c.rowsSort = mode
	c.rowsSet = true
	return rows
}

// commentsVisibleCached returns the filtered, sorted visible rows from the
// shared memo; it recomputes only when the data revision, sort mode, text
// filter or state filter changed.
func (m model) commentsVisibleCached() []commentRow {
	c := m.commentsRowsCache
	if c == nil {
		return m.commentsVisible()
	}
	q := strings.TrimSpace(m.commentsPage.filter)
	sf := m.commentsPage.stateFilter
	mode := m.commentsPage.sort
	if c.visibleSet && c.visRev == c.rev && c.visSort == mode && c.visFilter == q && c.visState == sf {
		return c.visible
	}
	rows := m.commentRowsCached()
	var vis []commentRow
	if q == "" && sf == commentsFilterAll {
		vis = rows
	} else {
		terms := queryTerms(q)
		vis = make([]commentRow, 0, len(rows))
		for _, row := range rows {
			if !sf.matches(m.commentRowStatus(row)) {
				continue
			}
			if commentRowMatchesTerms(row, terms) {
				vis = append(vis, row)
			}
		}
	}
	c.visible = vis
	c.visRev = c.rev
	c.visSort = mode
	c.visFilter = q
	c.visState = sf
	c.visibleSet = true
	c.computes++
	return vis
}

// commentRows returns every comment in the current range ordered by path,
// anchor line, creation time and id.
func (m model) commentRows() []commentRow {
	var rows []commentRow
	for path, byID := range m.comments {
		for _, c := range byID {
			rows = append(rows, commentRow{path: path, c: c})
		}
	}
	mode := m.commentsPage.sort
	sort.SliceStable(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		if mode == commentsSortStatus {
			ra, rb := commentRowStatusRankValue(m.commentRowStatus(a)), commentRowStatusRankValue(m.commentRowStatus(b))
			if ra != rb {
				return ra < rb
			}
		}
		switch mode {
		case commentsSortUpdated:
			ua, ub := a.c.UpdatedAt, b.c.UpdatedAt
			if !ua.Equal(ub) {
				if ua.IsZero() != ub.IsZero() {
					return ub.IsZero()
				}
				return ua.After(ub)
			}
		case commentsSortUnresolved:
			ra, rb := unresolvedRank(m.commentRowStatus(a)), unresolvedRank(m.commentRowStatus(b))
			if ra != rb {
				return ra < rb
			}
		case commentsSortOpen:
			ra, rb := statusIsRank(m.commentRowStatus(a), "open"), statusIsRank(m.commentRowStatus(b), "open")
			if ra != rb {
				return ra < rb
			}
		case commentsSortOutdated:
			ra, rb := statusIsRank(m.commentRowStatus(a), "outdated"), statusIsRank(m.commentRowStatus(b), "outdated")
			if ra != rb {
				return ra < rb
			}
		case commentsSortReplies:
			na, nb := len(a.c.Messages), len(b.c.Messages)
			if na != nb {
				return na > nb
			}
		case commentsSortAuthor:
			aa, ab := overviewAuthorSortKey(a.c.RootAuthor()), overviewAuthorSortKey(b.c.RootAuthor())
			if aa != ab {
				return aa < ab
			}
		}
		return commentRowPathLess(a, b)
	})
	return rows
}

// overviewAuthorSortKey is the overview's case-insensitive author sort key;
// blank authors sort as "unknown" (matching the CLI's --sort author).
func overviewAuthorSortKey(author string) string {
	a := strings.ToLower(strings.TrimSpace(author))
	if a == "" {
		return "unknown"
	}
	return a
}

// unresolvedRank puts open and outdated ahead of resolved (0 vs 1).
func unresolvedRank(status string) int {
	if status == "resolved" {
		return 1
	}
	return 0
}

// statusIsRank ranks rows matching status first (0) and the rest after (1).
func statusIsRank(status, want string) int {
	if status == want {
		return 0
	}
	return 1
}

// commentRowStatusRankValue mirrors the CLI's open < outdated < resolved
// order (commentStatusRank: open 0, outdated 1, resolved 2).
func commentRowStatusRankValue(status string) int {
	switch status {
	case "open":
		return 0
	case "outdated":
		return 1
	default:
		return 2
	}
}

// commentRowPathLess is the default path -> line -> created -> id order.
func commentRowPathLess(a, b commentRow) bool {
	if a.path != b.path {
		return a.path < b.path
	}
	al, bl := commentRowLine(a.c), commentRowLine(b.c)
	if al != bl {
		return al < bl
	}
	if !a.c.CreatedAt.Equal(b.c.CreatedAt) {
		return a.c.CreatedAt.Before(b.c.CreatedAt)
	}
	return a.c.ID < b.c.ID
}

// commentsSortKey cycles the sort mode (o forward, O backward), keeping the
// cursor on the selected comment by id.
func (m model) commentsSortKey(k string) (tea.Model, tea.Cmd) {
	dir := 1
	if k == "O" {
		dir = -1
	}
	prev, hasPrev := m.commentsSelectedRow()
	m.commentsPage.sort = m.commentsPage.sort.next(dir)
	if hasPrev {
		vis := m.commentsVisibleCached()
		for i, row := range vis {
			if row.c.ID == prev.c.ID && row.path == prev.path {
				m.commentsPage.cursor = i
				break
			}
		}
	}
	m.syncCommentsViewport()
	return m, nil
}

// commentRowLine is the display line number of a comment: its new-side line
// when set, otherwise the old-side line.
func commentRowLine(c Comment) int {
	if c.New > 0 {
		return c.New
	}
	return c.Old
}

// commentRowLabel is the "path:line" label for a row.
func commentRowLabel(row commentRow) string {
	if ln := commentRowLine(row.c); ln > 0 {
		return row.path + ":" + itoa(ln)
	}
	return row.path
}

// commentRowSummary is a single-line summary of a comment's root message.
func commentRowSummary(c Comment) string {
	return commentSummaryText(c.RootText())
}

// commentSummaryText collapses whitespace runs in a comment body to one line.
func commentSummaryText(s string) string {
	fields := strings.Fields(s)
	return strings.Join(fields, " ")
}

// commentFilterActive reports whether a non-blank filter query is in effect.
func (m model) commentFilterActive() bool {
	return strings.TrimSpace(m.commentsPage.filter) != ""
}

// commentRowMatches reports whether row matches the filter query: the query
// is split into whitespace-separated terms (AND) and each term must be a
// case-insensitive substring of the path, the root message summary, the root
// author, or any message's body or author (root and replies; a term may hit
// any field). A term written "!word" is an exclusion: no field may contain
// it. An empty or blank query matches every row.
func commentRowMatches(row commentRow, q string) bool {
	return commentRowMatchesTerms(row, queryTerms(q))
}

// commentRowMatchesTerms is commentRowMatches with the query already split
// into terms, so a filtered list parses its query once instead of per row.
// Reply bodies and authors are folded lazily: the root message is already
// covered by the summary and root-author checks, so a term that hits those
// fields never lowercases the thread's replies.
func commentRowMatchesTerms(row commentRow, terms []string) bool {
	if len(terms) == 0 {
		return true
	}
	path := strings.ToLower(row.path)
	summary := strings.ToLower(commentRowSummary(row.c))
	rootAuthor := strings.ToLower(row.c.RootAuthor())
	replyLowered := false
	type msgLower struct{ body, author string }
	var replies []msgLower
	for _, t := range terms {
		exclude := isExcludeTerm(t)
		needle := t
		if exclude {
			needle = t[1:]
		}
		hit := strings.Contains(path, needle) || strings.Contains(summary, needle) || strings.Contains(rootAuthor, needle)
		if !hit {
			if !replyLowered {
				// Messages[0] is the root, already covered by summary and
				// rootAuthor; only replies need folding here.
				if len(row.c.Messages) > 1 {
					replies = make([]msgLower, 0, len(row.c.Messages)-1)
					for _, msg := range row.c.Messages[1:] {
						replies = append(replies, msgLower{body: strings.ToLower(msg.Body), author: strings.ToLower(msg.Author)})
					}
				}
				replyLowered = true
			}
			for _, msg := range replies {
				if strings.Contains(msg.body, needle) || strings.Contains(msg.author, needle) {
					hit = true
					break
				}
			}
		}
		if exclude {
			if hit {
				return false
			}
			continue
		}
		if !hit {
			return false
		}
	}
	return true
}

// commentsVisibleStatusCounts classifies the given visible overview rows by
// their exclusive three-type status through comment.Count (the same rule the
// CLI/tree counts use). ok is false when no row is visible so the title
// omits the breakdown.
func (m model) commentsVisibleStatusCounts(vis []commentRow) (commentCounts, bool) {
	var c commentCounts
	if len(vis) == 0 {
		return c, false
	}
	byID := make(map[string]comment.Comment, len(vis))
	outdated := map[string]bool{}
	for _, row := range vis {
		byID[row.c.ID] = row.c
		if m.commentRowStatus(row) == "outdated" {
			outdated[row.c.ID] = true
		}
	}
	return comment.Count(byID, outdated), true
}

// commentsVisible returns the displayed rows: all rows when no filter is kept,
// otherwise the matching rows in the same order.
func (m model) commentsVisible() []commentRow {
	rows := m.commentRows()
	q := strings.TrimSpace(m.commentsPage.filter)
	sf := m.commentsPage.stateFilter
	if q == "" && sf == commentsFilterAll {
		return rows
	}
	terms := queryTerms(q)
	out := make([]commentRow, 0, len(rows))
	for _, row := range rows {
		if !sf.matches(m.commentRowStatus(row)) {
			continue
		}
		if commentRowMatchesTerms(row, terms) {
			out = append(out, row)
		}
	}
	return out
}

// commentsStateFilterKey cycles the status filter (s forward, S backward);
// f toggles between only unresolved comments (open + outdated) and all.
func (m model) commentsStateFilterKey(k string) (tea.Model, tea.Cmd) {
	if k == "f" {
		if m.commentsPage.stateFilter == commentsFilterAll {
			m.commentsPage.stateFilter = commentsFilterUnresolved
		} else {
			m.commentsPage.stateFilter = commentsFilterAll
		}
		m.syncCommentsViewport()
		return m, nil
	}
	dir := 1
	if k == "S" {
		dir = -1
	}
	m.commentsPage.stateFilter = m.commentsPage.stateFilter.next(dir)
	m.syncCommentsViewport()
	return m, nil
}

// commentsStateFiltered reports whether a status filter other than all is
// active.
func (m model) commentsStateFiltered() bool {
	return m.commentsPage.stateFilter != commentsFilterAll
}

// clearCommentsStateFilter resets the status filter and keeps the cursor
// inside the restored list.
func (m *model) clearCommentsStateFilter() {
	m.commentsPage.stateFilter = commentsFilterAll
	m.syncCommentsViewport()
}

// commentsViewport describes the overview page's visible window.
func (m model) commentsViewport() viewport {
	h := m.bodyHeight()
	if m.editor.open {
		h -= min(m.editorBoxLayout().height, h)
	}
	if h < 0 {
		h = 0
	}
	return viewport{height: h, prefix: 0}
}

func (m *model) syncCommentsViewport() {
	vp := m.commentsViewport()
	s := &m.commentsPage
	n := len(m.commentsVisibleCached())
	s.cursor = clamp(s.cursor, 0, max(0, n-1))
	s.offset = vp.top(s.offset, s.cursor, n)
}

// openCommentsOverview opens the comments overview page from the tree.
func (m *model) openCommentsOverview() {
	m.rereadComments()
	m.resetTransient()
	m.listClick.reset()
	prev := m.cur
	m.commentsPage = commentsState{}
	m.commentsPage.jumpPath = ""
	m.commentsPrev = prev
	m.cur = pageComments
}

// closeCommentsOverview returns to the page the overview was opened from.
func (m *model) closeCommentsOverview() {
	m.commentsPage.filterMode = false
	m.commentsPage.filter = ""
	m.commentsPage.filterCursor = 0
	m.commentsPage.jumpSet = false
	back := m.commentsPrev
	if back == pageComments || back == pageDiff || back == pageClaude || back == pagePicker || back == pageRepo {
		back = pageTree
	}
	m.cur = back
	m.commentsPrev = pageTree
}

// commentsSelectedRow returns the selected visible row, if any.
func (m model) commentsSelectedRow() (commentRow, bool) {
	vis := m.commentsVisibleCached()
	if len(vis) == 0 {
		return commentRow{}, false
	}
	return vis[clamp(m.commentsPage.cursor, 0, len(vis)-1)], true
}

// commentsMove handles up/down/home/end in the visible list.
func (m model) commentsMove(k string) (tea.Model, tea.Cmd) {
	s := &m.commentsPage
	vis := m.commentsVisibleCached()
	switch k {
	case "up", "k":
		if s.cursor > 0 {
			s.cursor--
		}
	case "down", "j":
		if s.cursor < len(vis)-1 {
			s.cursor++
		}
	case "home", "g":
		s.cursor = 0
	case "end", "G":
		s.cursor = max(0, len(vis)-1)
	}
	m.syncCommentsViewport()
	return m, nil
}

// commentsHalfPage moves the cursor half a visible page within the list.
func (m model) commentsHalfPage(k string) (tea.Model, tea.Cmd) {
	vis := m.commentsVisibleCached()
	if len(vis) == 0 {
		return m, nil
	}
	delta := m.commentsViewport().halfRows()
	if k == "pgup" || k == "ctrl+u" {
		delta = -delta
	}
	m.commentsPage.cursor = clamp(m.commentsPage.cursor+delta, 0, len(vis)-1)
	m.syncCommentsViewport()
	return m, nil
}

// commentsStartFilter enters the filter input, keeping any existing query.
func (m model) commentsStartFilter(k string) (tea.Model, tea.Cmd) {
	s := &m.commentsPage
	s.filterMode = true
	s.filterCursor = len([]rune(s.filter))
	s.cursor, s.offset = 0, 0
	return m, nil
}

// clearCommentsFilter clears the kept query and restores an unfiltered list.
func (m *model) clearCommentsFilter() {
	s := &m.commentsPage
	s.filterMode = false
	s.filter = ""
	s.filterCursor = 0
	vis := m.commentsVisibleCached()
	s.cursor = clamp(s.cursor, 0, max(0, len(vis)-1))
	s.offset = 0
}

// applyCommentsFilterKey handles keys while the filter input is active.
func (m model) applyCommentsFilterKey(k string) (tea.Model, tea.Cmd) {
	switch k {
	case "esc":
		m.clearCommentsFilter()
		return m, nil
	case "enter":
		m.commentsPage.filterMode = false
		return m, nil
	}
	if nm, cmd, ok := m.applyLineEditKey(k); ok {
		return nm, cmd
	}
	if r, ok := printableInputRune(k); ok {
		li := m.activeLineInput()
		li.insertRunes([]rune{r})
		cmd := m.setPageLineInput(li, true)
		return m, cmd
	}
	return m, nil
}

// findTreeNodeForPath returns the file node for path in the visible tree,
// or builds a minimal node from the file entry.
func (m model) findTreeNodeForPath(path string) *diff.TreeNode {
	if f := m.fileAt(path); f != nil {
		return &diff.TreeNode{Name: f.Path, Path: f.Path, File: f}
	}
	return nil
}

// syncCommentsViewportKeepSelection clamps the overview cursor and scroll after
// a reload while keeping the cursor on the comment selected before the reload
// (matched by path and id). When the previously selected comment is gone the
// cursor resets to the first row instead of silently landing on whichever
// unrelated row now occupies the old index, then clamps into the visible set.
func (m *model) syncCommentsViewportKeepSelection(path, id string) {
	vis := m.commentsVisibleCached()
	found := false
	if path != "" && id != "" {
		for i, r := range vis {
			if r.path == path && r.c.ID == id {
				m.commentsPage.cursor = i
				found = true
				break
			}
		}
	}
	if !found {
		m.commentsPage.cursor = 0
	}
	m.syncCommentsViewport()
}

// commentsOpenSelected jumps to the selected comment's diff line.
func (m model) commentsOpenSelected(k string) (tea.Model, tea.Cmd) {
	row, ok := m.commentsSelectedRow()
	if !ok {
		return m, nil
	}
	m.rereadComments()
	// Re-resolve the row after the store re-read in case it changed.
	if fresh, ok2 := m.commentByID(row.path, row.c.ID); ok2 {
		row.c = fresh
	}
	node := m.findTreeNodeForPath(row.path)
	if node == nil {
		m.setNotice(row.path + " is not in the change set")
		return m, nil
	}
	prev := m.commentsPage
	m.commentsPage = commentsState{filter: prev.filter, filterCursor: prev.filterCursor, stateFilter: prev.stateFilter, sort: prev.sort, jumpPath: row.path, jumpLine: row.c.New, jumpOld: row.c.Old, jumpID: row.c.ID, jumpSet: true}
	// Remember the overview row the jump came from so returning to the
	// overview restores the selection even if sorting/filtering reflows.
	for i, r := range m.commentsVisibleCached() {
		if r.c.ID == row.c.ID && r.path == row.path {
			m.commentsPage.cursor = i
			break
		}
	}
	cmd := m.openDiff(node)
	m.diffFromOverview = true
	return m, cmd
}

// commentsEdit opens the inline editor for the selected overview row's root
// message (comment mode, prefilled with the root body). The row's path is
// remembered on the editor so saving edits that thread even when it is not
// the open diff file.
func (m model) commentsEdit(k string) (tea.Model, tea.Cmd) {
	row, ok := m.commentsSelectedRow()
	if !ok {
		return m, nil
	}
	m.rereadComments()
	c, found := m.commentByID(row.path, row.c.ID)
	if !found {
		m.setNotice("comment not found")
		m.syncCommentsViewport()
		return m, nil
	}
	m.resetTransient()
	m.editor = commentEditor{
		open: true, mode: editorComment, replyTo: c.ID, path: row.path,
		old: c.Old, new: c.New, quote: c.Quote,
		rootAuthor: c.RootAuthor(), resolved: c.Resolved, resolvedBy: c.ResolvedBy,
	}
	m.editor.setText(c.RootText())
	m.editor.orig = m.editor.text()
	m.syncCommentsViewport()
	return m, disableMouseCmd()
}

// commentsReply opens the inline reply editor for the selected overview row.
// The thread snapshot is re-read first so external writes are merged; the
// editor remembers the row's path so saveEditor appends to the right thread.
func (m model) commentsReply(k string) (tea.Model, tea.Cmd) {
	row, ok := m.commentsSelectedRow()
	if !ok {
		return m, nil
	}
	m.rereadComments()
	c, found := m.commentByID(row.path, row.c.ID)
	if !found {
		m.setNotice("comment not found")
		m.syncCommentsViewport()
		return m, nil
	}
	m.resetTransient()
	history := append([]Message(nil), c.Messages...)
	if len(history) == 0 {
		history = []Message{{Seq: 1, Author: c.RootAuthor(), Body: c.RootText()}}
	}
	m.editor = commentEditor{
		open: true, mode: editorReply, replyTo: c.ID, path: row.path,
		old: c.Old, new: c.New, quote: c.Quote,
		rootAuthor: c.RootAuthor(), resolved: c.Resolved, resolvedBy: c.ResolvedBy, history: history,
		histWrap: &editorHistoryWrap{},
	}
	m.editor.setText("")
	m.syncCommentsViewport()
	return m, disableMouseCmd()
}

// setCommentsViewportAfterReply keeps the overview cursor on the replied
// thread after the list re-sorts.
func (m *model) setCommentsViewportAfterReply(path, id string) {
	for i, r := range m.commentsVisibleCached() {
		if r.path == path && r.c.ID == id {
			m.commentsPage.cursor = i
			break
		}
	}
	m.syncCommentsViewport()
}

// commentsResolve toggles the selected comment's resolved state; with a text
// or state filter active it resolves every visible comment (or reopens every
// visible comment when all are already resolved).
func (m model) commentsResolve(k string) (tea.Model, tea.Cmd) {
	if m.commentsBatchActive() {
		// Re-read first so external (CLI/agent) writes are merged before the
		// visible set and direction are computed.
		m.rereadComments()
		vis := m.commentsVisibleCached()
		if len(vis) == 0 {
			return m, nil
		}
		m.batchResolveComments(vis, m.batchResolveTarget(vis))
		return m, nil
	}
	row, ok := m.commentsSelectedRow()
	if !ok {
		return m, nil
	}
	if _, found := m.toggleResolveCommentByID(row.path, row.c.ID); !found {
		m.setNotice("comment not found")
		return m, nil
	}
	m.syncCommentsViewport()
	return m, nil
}

// commentsDelete arms the delete confirmation: with a filter active it
// targets every visible comment (batch), otherwise the selected one.
func (m model) commentsDelete(k string) (tea.Model, tea.Cmd) {
	if m.commentsBatchActive() {
		vis := m.commentsVisibleCached()
		if len(vis) == 0 {
			return m, nil
		}
		m.armBatchDelete(vis)
		return m, nil
	}
	row, ok := m.commentsSelectedRow()
	if !ok {
		return m, nil
	}
	m.commentsPage.pendingID = row.c.ID
	m.commentsPage.pendingPath = row.path
	m.pendingConfirm = confirmDeleteComment
	return m, nil
}

// commentsExport reuses the shared export (clipboard + .git copy).
func (m model) commentsExport(k string) (tea.Model, tea.Cmd) {
	m.exportComments()
	return m, nil
}

// commentsSend opens the Claude session picker from the overview page.
func (m model) commentsSend(k string) (tea.Model, tea.Cmd) {
	return m.openClaudePicker()
}

// commentsReload reloads the change list through the same asynchronous path as
// the tree's r key, so external comment/outdated updates show up in the
// overview; the reload result keeps the overview's filter, sort and selected
// comment (see syncCommentsViewportKeepSelection).
func (m model) commentsReload(k string) (tea.Model, tea.Cmd) {
	m.resetTransient()
	return m, m.reloadCmd()
}

// updateComments dispatches overview keys through the keymap table.
func (m model) updateComments(k string) (tea.Model, tea.Cmd) {
	nm, cmd, _ := m.dispatchContext(ctxComments, k)
	return nm, cmd
}

// renderCommentRow draws one overview row. Matched filter characters get
// the bold accent treatment; the row is always exactly width columns.
func (m model) renderCommentRow(row commentRow, selected, hovered bool, width int) string {
	bg := highlightBg(m.theme, selected, hovered)
	var b lineBuilder
	b.prealloc(width)
	if bg != "" {
		b.highlighted(bg)
	}
	q := strings.TrimSpace(m.commentsPage.filter)
	writeField := func(baseColor, text string, spans [][2]int) {
		if q != "" && strings.IndexByte(text, '\033') < 0 {
			b.writeMatchText(baseColor, false, m.theme.Accent, text, spans)
		} else {
			b.addColored(baseColor, text)
		}
	}
	b.add(" ")
	status := m.commentRowStatus(row)
	statusColor := m.theme.Body
	switch status {
	case "resolved":
		statusColor = m.theme.Reviewed
	case "outdated":
		statusColor = m.theme.Modified
	}
	msgs := len(row.c.Messages)
	noun := "messages"
	if msgs == 1 {
		noun = "message"
	}
	countText := fmt.Sprintf("(%d %s)", msgs, noun)
	// Budget the label and status so the author/summary part always fits and
	// the whole row stays within width.
	avail := width - 1
	statusW := vw(status)
	label := commentRowLabel(row)
	labelBudget := avail - statusW - 2
	if labelBudget < 12 {
		labelBudget = 12
	}
	clippedLabel := clipPlain(label, labelBudget)
	var labelSpans [][2]int
	if q != "" {
		labelSpans = queryMatchSpans(clippedLabel, q)
	}
	writeField(m.theme.Body, clippedLabel, labelSpans)
	b.add("  ")
	if b.Width()+statusW > avail {
		return b.StringPadded(width)
	}
	b.addColored(statusColor, status)
	rest := avail - b.Width()
	author := nonEmptyStr(row.c.RootAuthor(), "unknown")
	summary := commentRowSummary(row.c)
	countW := vw(countText)
	// Put the message count at the right when there is room for it plus some
	// summary; otherwise drop it.
	showCount := rest >= 2+2+countW+12
	if showCount {
		rest -= 2 + countW
	}
	if rest > 4 {
		prefix := author + ": "
		prefix = clipPlain(prefix, max(1, rest-4))
		b.add("  ")
		if q != "" && row.c.RootAuthor() != "" {
			writeField(m.theme.Dim, prefix, queryMatchSpans(prefix, q))
		} else {
			b.addColored(m.theme.Dim, prefix)
		}
		if budget := avail - b.Width(); budget > 0 && (showCount || budget > 2) {
			if showCount {
				budget -= 2 + countW
			}
			if budget > 0 {
				clipped := clipPlain(summary, budget)
				if q != "" {
					writeField(m.theme.Body, clipped, queryMatchSpans(clipped, q))
				} else {
					b.addColored(m.theme.Body, clipped)
				}
			}
		}
	}
	if showCount && b.Width()+2+countW <= avail {
		b.addColored(m.theme.Faint, "  "+countText)
	}
	return b.StringPadded(width)
}

// clipPlain cuts a plain (un-styled) string to at most width display columns,
// appending an ellipsis when it was cut.
func clipPlain(s string, width int) string {
	if width <= 0 {
		return ""
	}
	if vw(s) <= width {
		return s
	}
	if width == 1 {
		return "…"
	}
	runes := []rune(s)
	var b strings.Builder
	w := 0
	for _, r := range runes {
		rw := vw(string(r))
		if w+rw > width-1 {
			break
		}
		b.WriteRune(r)
		w += rw
	}
	b.WriteString("…")
	return b.String()
}

// nonEmptyStr returns s when non-blank, otherwise fallback.
func nonEmptyStr(s, fallback string) string {
	if strings.TrimSpace(s) == "" {
		return fallback
	}
	return s
}

// viewComments renders the overview page body.
func (m model) viewComments() string {
	bodyH := m.bodyHeight()
	w := m.width
	s := &m.commentsPage
	vis := m.commentsVisibleCached()
	vp := m.commentsViewport()
	start := vp.clamp(s.offset, len(vis))
	lines := make([]string, 0, bodyH)
	// When the inline reply editor is open on the overview, reserve its box
	// rows at the bottom of the body so the editor is always visible.
	editorRows := 0
	if m.editor.open {
		lay := m.editorBoxLayout()
		editorRows = min(lay.height, bodyH)
		bodyH -= editorRows
		if bodyH < 0 {
			bodyH = 0
		}
	}
	if len(vis) == 0 {
		if (m.commentFilterActive() || m.commentsStateFiltered()) && len(m.commentRowsCached()) > 0 {
			hint := "Esc clear filter"
			if s.filterMode {
				hint = "type to filter · ⏎ keep · esc clear"
			} else if m.commentsStateFiltered() && !m.commentFilterActive() {
				hint = "Esc clear state filter"
			}
			msg := m.commentsNoMatchText()
			detail := "comments match path, text and author; !term excludes"
			if s.filterMode {
				detail = "filter is active: type to narrow, ⏎ keeps it, esc clears"
			} else if !m.commentFilterActive() {
				detail = "the state filter hides every comment in this range"
			} else if m.commentsStateFiltered() {
				detail = "the text and state filters together hide every comment; esc clears the text filter first"
			}
			lines = append(lines, centerBlock(m.emptyStateLines(msg, detail, hint, w), w, bodyH)...)
		} else {
			lines = append(lines, centerBlock(m.emptyStateLines(
				"no comments",
				"comments made in the diff page show up here",
				"esc back", w), w, bodyH)...)
		}
	}
	for i := start; i < len(vis) && len(lines) < bodyH; i++ {
		lines = append(lines, m.renderCommentRow(vis[i], i == s.cursor, m.hoverRow == i+1, w))
	}
	for len(lines) < bodyH {
		lines = append(lines, "")
	}
	if editorRows > 0 {
		lay := m.editorBoxLayout()
		ers := m.renderEditorRows(m.commentCardWidth(), lay)
		if len(ers) > editorRows {
			ers = ers[len(ers)-editorRows:]
		}
		lines = append(lines, ers...)
	}
	return m.scaffoldLinesBounded(lines)
}

// handleCommentsMouse implements click, double-click, wheel and hover on the
// comments overview page.
func (m model) handleCommentsMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	s := &m.commentsPage
	isPress := msg.Action == tea.MouseActionPress
	visible := len(m.commentsVisibleCached())
	if isPress && msg.Button == tea.MouseButtonWheelDown {
		vp := m.commentsViewport()
		s.offset = vp.scroll(s.offset, visible, 3)
		return m, nil
	}
	if isPress && msg.Button == tea.MouseButtonWheelUp {
		vp := m.commentsViewport()
		s.offset = vp.scroll(s.offset, visible, -3)
		return m, nil
	}
	if !isPress || msg.Button != tea.MouseButtonLeft {
		return m, nil
	}
	vp := m.commentsViewport()
	top := vp.clamp(s.offset, visible)
	row := m.listIndexAt(msg.Y, vp, top, visible)
	if row < 0 {
		return m, nil
	}
	if s.click.hit(row, clickNow()) {
		s.cursor = row
		m.syncCommentsViewport()
		return m.commentsOpenSelected("")
	}
	s.cursor = row
	m.syncCommentsViewport()
	return m, nil
}

// commentsNoMatchText is the centred no-match message: the query, the status
// filter or both.
func (m model) commentsNoMatchText() string {
	q := m.commentsPage.filter
	if strings.TrimSpace(q) == "" {
		q = ""
	}
	state := ""
	if m.commentsStateFiltered() {
		state = "state: " + m.commentsPage.stateFilter.label()
	}
	switch {
	case q != "" && state != "":
		return `no comments match "` + q + `" (` + state + `)`
	case state != "":
		return "no comments match (" + state + ")"
	default:
		return `no comments match "` + q + `"`
	}
}

// hoverCommentsAt updates hover state for the overview page.
func (m model) hoverCommentsAt(msg tea.MouseMsg) model {
	s := &m.commentsPage
	visible := len(m.commentsVisibleCached())
	if visible == 0 {
		return m
	}
	vp := m.commentsViewport()
	top := vp.clamp(s.offset, visible)
	row := m.listIndexAt(msg.Y, vp, top, visible)
	if row >= 0 {
		m.hoverRow = row + 1
	} else {
		m.hoverRow = 0
	}
	return m
}
