package ui

import (
	"fmt"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/comment"
)

// comment_outdated.go holds the outdated comment processing mode: the loop
// of outdated comments in the current file, pre-attach preview, the bottom
// info card, key/mouse handling and attach/delete progression.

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
	sort.Slice(ids, func(i, j int) bool { return m.commentCreatedBefore(path, ids[i], ids[j]) })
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
	m.rereadComments()
	byFile := m.comments[path]
	if byFile == nil {
		return false
	}
	if _, ok := byFile[id]; !ok {
		return false
	}
	if m.store != nil && m.store.Available() && m.repo != nil {
		if err := m.store.DeleteComment(id); err != nil && !ignorableStoreErr(err) {
			m.setNotice("delete comment failed: " + err.Error())
		}
	}
	m.deleteCommentInMemory(path, id)
	return true
}

// deleteCommentInMemory drops the comment id from the in-memory maps and
// derived view state without touching the store (the caller has already
// persisted the delete, or is applying a session-only comment).
func (m *model) deleteCommentInMemory(path, id string) bool {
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
	m.invalidateAnchorIndex()
	m.invalidateCommentsCache()
	delete(m.foldedComments, foldKey(path, id))
	if m.outdatedComments != nil && m.outdatedComments[path] != nil {
		delete(m.outdatedComments[path], id)
		if len(m.outdatedComments[path]) == 0 {
			delete(m.outdatedComments, path)
		}
	}
	m.rebuildIfCommentedFilter()
	return true
}

// toggleResolveCommentByID flips the resolved mark of the comment with the
// given id in path and persists the store. It reports the new resolved state
// and whether the comment existed. This matches the active-comment `x`
// semantics: resolved outdated comments can be reopened.
func (m *model) toggleResolveCommentByID(path, id string) (resolved, found bool) {
	m.rereadComments()
	byFile := m.comments[path]
	if byFile == nil {
		return false, false
	}
	c, ok := byFile[id]
	if !ok {
		return false, false
	}
	if m.store != nil && m.store.Available() && m.repo != nil {
		updated, err := m.store.SetResolved(id, !c.Resolved, m.actor)
		if err == nil {
			updated.Path = path
			c = updated
			m.markCommentLoaded(id)
		} else {
			if !ignorableStoreErr(err) {
				m.setNotice("resolve failed: " + err.Error())
			}
			c.Resolved = !c.Resolved
		}
	} else {
		c.Resolved = !c.Resolved
	}
	byFile[id] = c
	m.invalidateCommentsCache()
	delete(m.foldedComments, foldKey(path, id))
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

// reattachInfoCardHeight returns the number of body rows the bottom info card
// occupies while the outdated processing mode is active (0 outside the mode,
// while the diff is loading, or while a pre-attach preview is shown).
func (m model) reattachInfoCardHeight() int {
	if m.reattachID == "" || m.diffPath == "" || m.diffLoading || m.hasPreAttach {
		return 0
	}
	return len(m.reattachInfoCardLines(m.commentCardWidth()))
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
		m.setNotice("line already has a comment")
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
	key := m.outdatedCardCacheKey("pre", &c, inner, width, maxH, pos)
	if lines, ok := m.cachedOutdatedCard(key); ok {
		return lines
	}
	title := fg(m.theme.CommentMeta, commentIcon(m.opts.Icons)+" pre-attach "+c.ID+pos)
	if lbl := comment.OutdatedLocationLabel(c); lbl != "" {
		title += fg(m.theme.Dim, " · "+lbl)
	}
	top := m.dashedBoxTop(title, width)
	var lines []string
	if maxH == 1 {
		lines = []string{top}
	} else {
		content := m.outdatedCardContent(c, inner)
		avail := maxH - 2
		if avail < 0 {
			avail = 0
		}
		if len(content) > avail {
			content = content[:avail]
		}
		lines = make([]string, 0, len(content)+2)
		lines = append(lines, top)
		for _, row := range content {
			lines = append(lines, m.dashedBoxRow(row, inner, width, m.theme.CommentBg))
		}
		lines = append(lines, m.dashedBoxBottom(width))
	}
	m.storeOutdatedCard(key, lines)
	return lines
}

// outdatedCardCacheKey fingerprints every input the outdated bottom info card
// and pre-attach preview card rendering depends on: variant, comment content
// (messages, resolved state, resolved-by, quote), width/inner/maxH, position
// label, icon toggle, theme name and comment id.
func (m model) outdatedCardCacheKey(variant string, c *Comment, inner, width, maxH int, pos string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s|%d|%d|%d|%t|%s|%d|%d|%d:%s|%d:%s|%d:%s|",
		variant, inner, width, maxH, m.opts.Icons, m.theme.Name,
		c.Old, c.New, len(c.ID), c.ID, len(pos), pos, len(c.ResolvedBy), c.ResolvedBy)
	fmt.Fprintf(&b, "%d:%s|", len(c.Quote), c.Quote)
	b.WriteString(cardContentKey(c, inner))
	return b.String()
}

func (m model) cachedOutdatedCard(key string) ([]string, bool) {
	if m.cardWrapCache == nil {
		return nil, false
	}
	lines, ok := m.cardWrapCache.outdated[key]
	return lines, ok
}

func (m model) storeOutdatedCard(key string, lines []string) {
	if m.cardWrapCache == nil {
		return
	}
	if m.cardWrapCache.outdated == nil {
		m.cardWrapCache.outdated = map[string][]string{}
	}
	m.cardWrapCache.outdated[key] = lines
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
	for _, row := range m.commentCardBodyRows(&c, inner) {
		if row.divider {
			content = append(content, m.renderCardDivider(row.text, inner, c.Resolved))
			continue
		}
		textColor := m.theme.CommentFg
		if c.Resolved {
			textColor = m.theme.Dim
		}
		content = append(content, fitWidth(fg(textColor, row.text), inner))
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
	key := m.outdatedCardCacheKey("card", &c, inner, width, maxH, pos)
	if lines, ok := m.cachedOutdatedCard(key); ok {
		return lines
	}
	var title string
	loc := comment.LocationShort(&c)
	if c.Resolved {
		title = fg(m.theme.Added, "✓ resolved") + fg(m.theme.Dim, " · "+c.ID+pos)
		if lbl := comment.OutdatedLocationLabel(c); lbl != "" {
			title += fg(m.theme.Dim, " · "+lbl)
		}
	} else {
		title = fg(m.theme.CommentMeta, commentIcon(m.opts.Icons)+" "+c.ID+pos)
		if lbl := comment.OutdatedLocationLabel(c); lbl != "" {
			title += fg(m.theme.Dim, " · "+lbl)
		}
	}
	_ = loc
	top := m.commentBoxTop(title, "", width)
	var lines []string
	if maxH == 1 {
		lines = []string{top}
	} else {
		content := m.outdatedCardContent(c, inner)
		avail := maxH - 2
		if avail < 0 {
			avail = 0
		}
		if len(content) > avail {
			content = content[:avail]
		}
		lines = make([]string, 0, len(content)+2)
		lines = append(lines, top)
		for _, row := range content {
			lines = append(lines, m.commentBoxRow(row, inner, width, m.theme.CommentBg))
		}
		lines = append(lines, m.commentBoxBottom(width))
	}
	m.storeOutdatedCard(key, lines)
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
	m.listClick.reset()
	targets := m.outdatedAllTargets(m.diffPath)
	if len(targets) > 0 {
		next := targets[0]
		for i, tid := range targets {
			if tid == id && i+1 < len(targets) {
				next = targets[i+1]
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

// revalidateOutdated repairs the outdated processing mode after a reread: when
// the comment being processed no longer exists or is no longer outdated (for
// example deleted or reattached by a CLI process), it selects the next
// remaining outdated comment in the file (preferring unresolved ones, in
// creation order) or leaves the mode when none remain, clearing any stale
// pre-attach preview.
func (m *model) revalidateOutdated() bool {
	if m.reattachID == "" || m.diffPath == "" {
		return false
	}
	ids := m.outdatedAllTargets(m.diffPath)
	valid := false
	for _, id := range ids {
		if id == m.reattachID {
			valid = true
			break
		}
	}
	if valid {
		m.ensureDiffDisplayCurrent()
		return false
	}
	m.pendingConfirm = confirmNone
	m.clearPreAttach()
	if len(ids) == 0 {
		m.reattachID = ""
		m.ensureDiffDisplayCurrent()
		return true
	}
	pick := ids[0]
	for _, id := range ids {
		if c, ok := m.commentByID(m.diffPath, id); ok && !c.Resolved {
			pick = id
			break
		}
	}
	m.reattachID = pick
	m.ensureDiffDisplayCurrent()
	return true
}

// ensureDiffDisplayCurrent rebuilds the diff display when it is already
// loaded, so revalidation never runs a render before the diff page exists.
func (m *model) ensureDiffDisplayCurrent() {
	if len(m.diffLines) > 0 {
		m.rebuildDiffDisplay()
		m.ensureDiffCursorVisible(m.diffVisibleRows())
	}
}

// confirmReattachTarget attempts to reattach the current outdated comment to
// the anchor (old, new), following the same validation as Enter on a line:
// non-commentable lines and anchors already carrying another comment are
// refused with a notice and keep the mode and pre-attach state. On success it
// advances the mode (next comment or exit) and clears pre-attach.
func (m *model) confirmReattachTarget(old, new int) {
	m.rereadComments()
	if m.reattachID != "" {
		if _, ok := m.commentByID(m.diffPath, m.reattachID); !ok {
			m.revalidateOutdated()
			return
		}
	}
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
		m.setNotice("line already has a comment")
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
	c.Blob = m.anchorBlobFor(m.diffPath, m.diffOldPath, mt.old, mt.new)
	m.applyAnchorUpdate(id, c)
	m.finishOutdatedAction(id, "reattached "+id+" to "+comment.LocationShort(&c))
}

// updateReattachKey handles keys while the outdated processing mode is
// active: cursor movement, Enter (reattach), }/{ (skip), x (resolve),
// d (delete with confirmation) and Esc (exit). Every other key is consumed
// without triggering page shortcuts or opening the editor.
func (m model) updateReattachKey(k string) (tea.Model, tea.Cmd) {
	m.rereadComments()
	if m.reattachID != "" {
		if _, ok := m.commentByID(m.diffPath, m.reattachID); !ok {
			m.revalidateOutdated()
			if m.reattachID == "" {
				return m, nil
			}
		}
	}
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
	case "}":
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
	case "{":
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
			m.revalidateOutdated()
			if m.reattachID == "" {
				return m, nil
			}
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
	case "esc", "q":
		if m.hasPreAttach {
			m.clearPreAttach()
			m.rebuildDiffDisplay()
			m.ensureDiffCursorVisible(m.diffVisibleRows())
			return m, nil
		}
		m.reattachID = ""
		m.pendingConfirm = confirmNone
		m.listClick.reset()
	}
	return m, nil
}

// ---------- export ----------

// handleReattachMouse handles mouse events while the outdated processing mode
// is active: wheel scrolls the diff without moving the cursor or preview,
// a left click on a commentable line moves the cursor and enters pre-attach,
// and a double-click on the same line attaches directly without the pre-attach
// confirmation stage. Non-code rows and header areas are ignored.
func (m model) handleReattachMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	// Hover motion only moves the highlight; reading the comment store and
	// revalidating the current comment on every pixel/row move is unnecessary
	// and touches SQLite at pointer-motion frequency.
	if msg.Action == tea.MouseActionMotion {
		if m.pendingConfirm != confirmNone {
			return m, nil
		}
		line := m.bodyLineAt(msg.Y)
		if line < 0 || line >= m.diffVisibleRows() {
			m.hoverRow = 0
			return m, nil
		}
		vp := m.diffViewport()
		if idx := m.listIndexAt(msg.Y, vp, m.diffTop(), len(m.diffDisplay)); idx >= 0 {
			m.hoverRow = idx + 1
		} else {
			m.hoverRow = 0
		}
		return m, nil
	}
	m.rereadComments()
	if m.reattachID != "" {
		if _, ok := m.commentByID(m.diffPath, m.reattachID); !ok {
			m.revalidateOutdated()
			if m.reattachID == "" {
				return m, nil
			}
		}
	}
	if msg.Action == tea.MouseActionPress && (msg.Button == tea.MouseButtonWheelDown || msg.Button == tea.MouseButtonWheelUp) {
		if m.pendingConfirm != confirmNone {
			armed := m.pendingConfirm
			m.pendingConfirm = confirmNone
			m.setNotice(armed.cancelNotice())
			return m, nil
		}
		if msg.Button == tea.MouseButtonWheelDown {
			m.scrollDiff(3)
		} else {
			m.scrollDiff(-3)
		}
		return m, nil
	}
	if msg.Action != tea.MouseActionPress || msg.Button != tea.MouseButtonLeft {
		return m, nil
	}
	// A press while a confirmation is armed cancels it (matching the
	// "any other key cancel" prompt) instead of acting on the diff.
	if m.pendingConfirm != confirmNone {
		armed := m.pendingConfirm
		m.pendingConfirm = confirmNone
		m.setNotice(armed.cancelNotice())
		return m, nil
	}
	// Only rows actually drawn above the bottom info card are click targets;
	// clicks on the card area must not map to hidden rows below the viewport.
	line := m.bodyLineAt(msg.Y)
	if line < 0 || line >= m.diffVisibleRows() {
		return m, nil
	}
	vp := m.diffViewport()
	idx := m.listIndexAt(msg.Y, vp, m.diffTop(), len(m.diffDisplay))
	if idx < 0 || idx >= len(m.diffDisplay) {
		return m, nil
	}
	d := m.diffDisplay[idx]
	if d.isComment || d.isEditor || d.isPreAttach {
		return m, nil
	}
	codeLine := m.logicalLine(d.codeIdx)
	mt := diffLineMeta{}
	if codeLine >= 0 && codeLine < len(m.diffMeta) {
		mt = m.diffMeta[codeLine]
	}
	if m.listClick.hit(d.codeIdx, clickNow()) {
		if !m.preAttachAllowed(mt) {
			return m, nil
		}
		m.diffCur = codeLine
		m.ensureDiffCursorVisible(m.diffVisibleRows())
		m.confirmReattachTarget(mt.old, mt.new)
		return m, nil
	}
	// Refuse before moving the cursor so a rejected click leaves the
	// selection and any active pre-attach preview on the same line.
	if !m.preAttachAllowed(mt) {
		return m, nil
	}
	m.diffCur = codeLine
	m.ensureDiffCursorVisible(m.diffVisibleRows())
	m.setPreAttach(mt)
	return m, nil
}

// commentCreatedBefore orders two comments in path by creation time, then id.
func (m model) commentCreatedBefore(path, a, b string) bool {
	ca, cb := m.comments[path][a], m.comments[path][b]
	if !ca.CreatedAt.Equal(cb.CreatedAt) {
		return ca.CreatedAt.Before(cb.CreatedAt)
	}
	return a < b
}

// applyAnchorUpdate persists a reattached comment through the store and
// updates the in-memory maps, clearing its outdated entry.
func (m *model) applyAnchorUpdate(id string, c Comment) {
	if m.store != nil && m.store.Available() && m.repo != nil {
		if updated, err := m.store.UpdateAnchor(id, c.Path, c.Old, c.New, c.Quote, c.Blob); err == nil {
			updated.Path = c.Path
			c = updated
			m.markCommentLoaded(id)
		} else if !ignorableStoreErr(err) {
			m.setNotice("reattach failed: " + err.Error())
		}
	}
	if m.comments[m.diffPath] == nil {
		m.comments[m.diffPath] = map[string]Comment{}
	}
	m.comments[m.diffPath][id] = c
	m.invalidateAnchorIndex()
	m.invalidateCommentsCache()
	if m.outdatedComments != nil && m.outdatedComments[m.diffPath] != nil {
		delete(m.outdatedComments[m.diffPath], id)
		if len(m.outdatedComments[m.diffPath]) == 0 {
			delete(m.outdatedComments, m.diffPath)
		}
	}
	delete(m.foldedComments, foldKey(m.diffPath, id))
	// The outdated tree filter's visible rows follow the snapshot.
	m.rebuildIfCommentedFilter()
}
