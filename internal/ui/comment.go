package ui

import (
	"fmt"
	"strings"

	"github.com/lonsty/diffwalk/internal/comment"
)

// Comment is the review comment domain record; the implementation lives in
// internal/comment so the rules stay free of terminal UI dependencies.
type Comment = comment.Comment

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
			if n := comment.IDNum(id); n > maxID {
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
		blob := ""
		if id == "" {
			id = m.newCommentID()
			blob = m.anchorBlobFor(path, m.diffOldPath, old, new)
		} else {
			resolved = prev.Resolved
			blob = prev.Blob
		}
		byFile[id] = Comment{ID: id, Old: old, New: new, Quote: comment.NormalizeQuote(quote), Text: body, Resolved: resolved, Blob: blob}
		if m.outdatedComments != nil && m.outdatedComments[path] != nil {
			delete(m.outdatedComments[path], id)
		}
	}
	m.persistComments()
}

// persistComments saves the comment map to the review store, if any.
func (m *model) persistComments() {
	if m.store != nil {
		m.store.SaveComments(m.repo, m.rangeKey(), m.baseCommit, m.comments)
	}
}

// anchorBlobFor returns the current blob hash of the file on a comment's
// anchored side: the target side for new-side anchors, the baseline side for
// old-side anchors. oldPath is the file's pre-rename path (empty when not
// renamed).
func (m model) anchorBlobFor(path, oldPath string, old, new int) string {
	if m.repo == nil {
		return ""
	}
	if new > 0 {
		// A ref target is immutable between reloads: reuse the cached blob.
		if m.target.Rev() != "" {
			if b := m.anchorBlobs.Target[path]; b != "" {
				return b
			}
		}
		return m.repo.Fingerprint(m.target.Rev(), path)
	}
	if old > 0 {
		if oldPath == "" {
			oldPath = path
		}
		if b := m.anchorBlobs.Base[oldPath]; b != "" {
			return b
		}
		base := m.baseCommit
		if base == "" {
			base = resolvedCommit(m.repo, m.source)
		}
		return m.repo.Fingerprint(base, oldPath)
	}
	return ""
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

// commentCounts is the mutually exclusive three-type view of comments; the
// counting and formatting rules live in internal/comment.
type commentCounts = comment.Counts

// countComments classifies one file's comments relative to the current
// outdated state.
func (m model) countComments(path string, byFile map[string]Comment) commentCounts {
	return comment.Count(byFile, m.outdatedComments[path])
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

// formatCommentCounts renders a three-type summary; see internal/comment.
func formatCommentCounts(c commentCounts) string {
	return comment.FormatCounts(c)
}

// isOutdated reports whether the comment id in path is currently outdated.
// Missing derived state (tests, models built without a load) means active.
func (m model) isOutdated(path, id string) bool {
	if m.outdatedComments == nil {
		return false
	}
	return m.outdatedComments[path][id]
}

// setOutdatedNotice applies a fresh outdated snapshot and shows a notice
// when active comments just became outdated.
func (m *model) applyOutdated(next map[string]map[string]bool) {
	m.applyReloadOutdated(next, "", "", 0)
}

// applyReloadOutdated applies a fresh outdated snapshot and shows the notice
// for active comments that just became outdated, combined with the
// baseline-advance notice when the comparison baseline moved since the last
// load. total is the number of comments rechecked for the current entry.
func (m *model) applyReloadOutdated(next map[string]map[string]bool, baseBefore, baseAfter string, total int) {
	added := comment.NewlyOutdated(m.outdatedComments, next, m.comments)
	m.outdatedComments = next
	outdatedNotice := ""
	if added > 0 {
		noun := "comments"
		if added == 1 {
			noun = "comment"
		}
		outdatedNotice = fmt.Sprintf("%d %s outdated · m outdated", added, noun)
	}
	if notice := baseMovedNotice(baseBefore, baseAfter, total, outdatedNotice); notice != "" {
		m.setNotice(notice)
	}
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
