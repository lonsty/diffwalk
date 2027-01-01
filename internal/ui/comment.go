package ui

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/lonsty/diffwalk/internal/comment"
	"github.com/lonsty/diffwalk/internal/git"
	"github.com/lonsty/diffwalk/internal/store"
)

// Comment is the review comment domain record; the implementation lives in
// internal/comment so the rules stay free of terminal UI dependencies.
type Comment = comment.Comment

// Message is one message in a comment thread (root or reply).
type Message = comment.Message

// commentAnchor is the storage key for a line: the new-side number when
// available, otherwise the old-side number.
func commentAnchor(old, new int) string { return anchorKey(old, new) }

// foldKey is the per-view folded-state key for one comment.
func foldKey(path, id string) string { return path + "::" + id }

// hasLoadedOutdatedSnapshot reports whether the model holds the outdated and
// anchor-blob snapshot produced by a change-list reload for scope. A diff open
// within that same range reuses the snapshot instead of recomputing outdated
// state across every commented file. rangeScope is set by applyReloadResult;
// models built without a reload (tests) have an empty rangeScope and fall back
// to on-demand computation.
//
// The snapshot only covers comments the reload read from the store: when the
// store is unavailable, or when session-only comments (never persisted) are
// merged into memory, the snapshot did not see them and must not be reused.
func (m model) hasLoadedOutdatedSnapshot(scope string) bool {
	if scope == "" || m.rangeScope != scope || m.anchorBlobs.Head == nil || m.outdatedComments == nil {
		return false
	}
	if m.store != nil && !m.store.Available() {
		return false
	}
	for _, byFile := range m.comments {
		for id := range byFile {
			if !m.loadedIDs[id] {
				return false
			}
		}
	}
	return true
}

// buildAnchorIndex builds the anchorKey -> comment ids lookup for path from
// m.comments. It indexes every comment (active or outdated); commentFor skips
// outdated ids at lookup time so outdated-state changes do not invalidate it.
func buildAnchorIndex(byFile map[string]Comment) map[string][]string {
	idx := make(map[string][]string, len(byFile))
	for id, c := range byFile {
		key := commentAnchor(c.Old, c.New)
		idx[key] = append(idx[key], id)
	}
	for k := range idx {
		ids := idx[k]
		sort.Strings(ids)
		idx[k] = ids
	}
	return idx
}

// invalidateAnchorIndex drops the cached anchor lookup after any change to
// m.comments; the next rebuildDiffDisplay or commentFor fallback re-derives it.
func (m *model) invalidateAnchorIndex() {
	m.anchorIndex = nil
	m.anchorIndexPath = ""
}

// commentFor returns the active comment in the current file anchored to
// old/new, if any. Outdated comments are not attached to visible code lines.
// Lookup goes through the per-file anchor index when one is loaded for the
// current file, giving constant-time lookup per diff line; otherwise (for
// example a directly built model) it falls back to a linear scan.
func (m model) commentFor(old, new int) (Comment, bool) {
	if m.comments == nil || m.diffPath == "" {
		return Comment{}, false
	}
	key := commentAnchor(old, new)
	byFile := m.comments[m.diffPath]
	if len(byFile) == 0 {
		return Comment{}, false
	}
	if m.anchorIndex != nil && m.anchorIndexPath == m.diffPath {
		for _, id := range m.anchorIndex[key] {
			if c, ok := byFile[id]; ok && !m.isOutdated(m.diffPath, id) {
				return c, true
			}
		}
		return Comment{}, false
	}
	for id, c := range byFile {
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

// warnStoreUnavailable sets a startup notice when the global comment store
// could not be opened, so in-memory-only writes are not mistaken for saved
// ones.
func (m *model) warnStoreUnavailable() {
	if m.store != nil && m.store.Err() != nil {
		m.notice = "comment store unavailable: " + m.store.Err().Error()
	}
}

// noteSessionOnlyWrites records that a write could not reach the database and
// stayed in memory for this session.
func (m *model) noteSessionOnlyWrites() {
	if m.store != nil && !m.store.Available() {
		m.notice = "comment store unavailable · changes kept in memory only"
	}
}

// commentIDSet collects the comment ids present in comments.
func commentIDSet(comments map[string]map[string]Comment) map[string]bool {
	ids := map[string]bool{}
	for _, byID := range comments {
		for id := range byID {
			ids[id] = true
		}
	}
	return ids
}

// markCommentLoaded records that id came from the store or was persisted this
// session, so a later reread may drop it when the database no longer has it.
func (m *model) markCommentLoaded(id string) {
	if id == "" {
		return
	}
	if m.loadedIDs == nil {
		m.loadedIDs = map[string]bool{}
	}
	m.loadedIDs[id] = true
}

// rereadComments reloads the current scope's comment threads from the store
// so external (CLI/agent) writes made since the last load are merged before a
// TUI write is applied. Comments loaded from the store that no longer exist in
// the database are dropped; comments that only exist in memory and were never
// persisted (session-only comments) are kept. Without a store (or when reading
// fails) it is a no-op.
func (m *model) rereadComments() {
	if m.store == nil || !m.store.Available() || m.repo == nil {
		return
	}
	scope := m.rangeKey()
	if scope == "" {
		return
	}
	fresh := m.store.LoadComments(scope)
	dbIDs := commentIDSet(fresh)
	// Keep session-only comments that were never loaded from or written to
	// the store (for example a comment created while the store was
	// unavailable, or injected in memory). A comment that was loaded and is
	// absent from fresh was deleted externally and must not be resurrected.
	for path, byID := range m.comments {
		for id, c := range byID {
			if m.loadedIDs[id] {
				continue
			}
			if fresh[path] == nil {
				fresh[path] = map[string]Comment{}
			}
			if _, ok := fresh[path][id]; !ok {
				fresh[path][id] = c
			}
		}
	}
	// Derived outdated state is preserved for comments already known (it is
	// recomputed on change-list reloads and diff loads); externally added
	// comments start active until the next reload rechecks them.
	changed := commentPresenceChanged(m.comments, fresh)
	m.comments = fresh
	m.loadedIDs = dbIDs
	m.invalidateAnchorIndex()
	m.invalidateCommentsCache()
	if changed || m.revFilter == filterOutdated {
		// The outdated filter depends on which comments are outdated, not
		// only on whether a file has comments, so it rebuilds on every
		// re-read (outdated state may have shifted externally).
		m.rebuildIfCommentedFilter()
	}
}

// commentPresenceChanged reports whether the set of file paths that have at
// least one comment differs between before and after; the commented tree
// filter only depends on that set, so it re-prunes only when it changes.
func commentPresenceChanged(before, after map[string]map[string]Comment) bool {
	count := func(cs map[string]map[string]Comment) int {
		n := 0
		for _, byID := range cs {
			if len(byID) > 0 {
				n++
			}
		}
		return n
	}
	if count(before) != count(after) {
		return true
	}
	for path, byID := range after {
		if len(byID) == 0 {
			continue
		}
		if len(before[path]) == 0 {
			return true
		}
	}
	return false
}

// setComment stores or replaces the root message of the active comment for
// the current file at anchor. An empty (whitespace-only) body deletes the
// comment instead. Writes go through the store (re-reading the scope first)
// so concurrent CLI writes are never overwritten; without a store the model
// mutates its in-memory map for the current session.
func (m *model) setComment(old, new int, quote, text string) {
	path := m.diffPath
	if path == "" {
		return
	}
	body := strings.TrimSpace(text)
	m.rereadComments()
	// Find an existing active comment at this anchor: editing a line keeps its
	// id and resolved state. An outdated comment at the same anchor is a
	// different comment and is left untouched.
	var prev Comment
	found := false
	for id, c := range m.comments[path] {
		if commentAnchor(c.Old, c.New) == commentAnchor(old, new) && !m.isOutdated(path, id) {
			prev, found = c, true
			break
		}
	}
	m.noteSessionOnlyWrites()
	if body == "" {
		if found {
			m.applyDelete(prev)
		}
		return
	}
	if found {
		m.applyEditRoot(prev, body)
		return
	}
	m.applyCreate(old, new, quote, body)
}

// applyDelete removes c through the store (falling back to memory) and
// updates the in-memory maps.
func (m *model) applyDelete(c Comment) {
	if m.store != nil && m.store.Available() && m.repo != nil {
		if err := m.store.DeleteComment(c.ID); err != nil && !ignorableStoreErr(err) {
			m.setNotice("delete comment failed: " + err.Error())
		}
	}
	byFile := m.comments[m.diffPath]
	if byFile != nil {
		delete(byFile, c.ID)
		if len(byFile) == 0 {
			delete(m.comments, m.diffPath)
		}
		m.invalidateAnchorIndex()
		m.invalidateCommentsCache()
	}
	delete(m.loadedIDs, c.ID)
	delete(m.foldedComments, foldKey(m.diffPath, c.ID))
	if m.outdatedComments != nil && m.outdatedComments[m.diffPath] != nil {
		delete(m.outdatedComments[m.diffPath], c.ID)
		if len(m.outdatedComments[m.diffPath]) == 0 {
			delete(m.outdatedComments, m.diffPath)
		}
	}
	m.rebuildIfCommentedFilter()
}

// applyEditRoot replaces the root message body of prev through the store.
func (m *model) applyEditRoot(prev Comment, body string) {
	if prev.Path == "" {
		prev.Path = m.diffPath
	}
	m.editRootIn(prev.Path, prev.ID, body)
}

// editRootIn replaces the root message body of thread id in path and persists
// it. The comment keeps its id, replies, resolved state and author. It
// reports the updated comment, whether the thread existed and whether the
// edit reached the store (memory-only models count as persisted; an
// unavailable store already showed its notice). A thread deleted externally
// is not resurrected.
func (m *model) editRootIn(path, id, body string) (Comment, bool, bool) {
	if path == "" {
		path = m.diffPath
	}
	m.noteSessionOnlyWrites()
	m.rereadComments()
	c, ok := m.commentByID(path, id)
	if !ok {
		return Comment{}, false, false
	}
	// persisted is true when the edit reached the store or no store is
	// configured at all (memory-only models); an available store without a
	// repo cannot persist, and a failed write must not look saved.
	persisted := m.store == nil
	if m.store != nil && m.store.Available() && m.repo != nil {
		updated, err := m.store.UpdateRoot(id, body)
		if err == nil {
			c = updated
			c.Path = path
			m.markCommentLoaded(c.ID)
			persisted = true
		} else if !ignorableStoreErr(err) {
			m.setNotice("save comment failed: " + err.Error())
			return c, true, false
		}
	}
	if c.Messages == nil {
		c.Messages = []Message{{Seq: 1, Author: c.Author, Source: c.Source, Body: body}}
	} else {
		c.Messages = append([]Message(nil), c.Messages...)
		c.Messages[0].Body = body
	}
	if c.Path == "" {
		c.Path = path
	}
	if m.comments[path] == nil {
		m.comments[path] = map[string]Comment{}
	}
	m.comments[path][id] = c
	m.invalidateAnchorIndex()
	m.invalidateCommentsCache()
	return c, true, persisted
}

// applyCreate inserts a new comment thread through the store (or in memory
// when no store is available) and updates the in-memory maps.
func (m *model) applyCreate(old, new int, quote, body string) {
	q := comment.NormalizeQuote(quote)
	blob := m.anchorBlobFor(m.diffPath, m.diffOldPath, old, new)
	var c Comment
	if m.store != nil && m.store.Available() && m.repo != nil {
		modeStr, kind := "two-dot", "range"
		if m.compare == git.CompareThreeDot {
			modeStr = "three-dot"
		}
		if reviewIsMR(m.base, m.head, m.headBranchName()) {
			kind = "mr"
		}
		created, err := m.store.CreateComment(store.NewComment{
			Scope: m.rangeKey(), Mode: modeStr, Kind: kind, Base: m.baseCommit,
			Path: m.diffPath, Old: old, New: new, Quote: q, Blob: blob, Body: body,
		}, m.actor)
		if err == nil {
			c = created
			m.markCommentLoaded(c.ID)
		} else if !ignorableStoreErr(err) {
			m.setNotice("save comment failed: " + err.Error())
		}
	}
	if c.ID == "" {
		now := time.Now().UTC()
		c = Comment{
			ID: comment.NewID(), Path: m.diffPath, Old: old, New: new, Quote: q, Blob: blob,
			Author: m.actor.Name, Source: m.actor.Source, CreatedAt: now, UpdatedAt: now,
			Messages: []Message{{Seq: 1, Author: m.actor.Name, Source: m.actor.Source, Body: body, CreatedAt: now}},
		}
	}
	if m.comments == nil {
		m.comments = map[string]map[string]Comment{}
	}
	if m.comments[m.diffPath] == nil {
		m.comments[m.diffPath] = map[string]Comment{}
	}
	m.comments[m.diffPath][c.ID] = c
	m.invalidateAnchorIndex()
	m.invalidateCommentsCache()
	if m.outdatedComments != nil && m.outdatedComments[m.diffPath] != nil {
		delete(m.outdatedComments[m.diffPath], c.ID)
	}
	m.rebuildIfCommentedFilter()
}

// addReply appends a reply to thread id through the store (re-reading the
// scope first), falling back to memory when no store is available. It
// returns the updated thread.
func (m *model) addReply(id, body string) (Comment, bool) {
	c, ok, _ := m.addReplyIn(m.diffPath, id, body)
	return c, ok
}

// addReplyIn appends body to the thread id in path and persists the change;
// the overview reply editor uses it for rows whose path is not the open diff
// file. It reports the updated comment, whether the thread existed and
// whether the reply was persisted to the store (false when it stayed in
// memory: store unavailable or the write failed).
func (m *model) addReplyIn(path, id, body string) (Comment, bool, bool) {
	body = strings.TrimSpace(body)
	if body == "" {
		return Comment{}, false, false
	}
	if path == "" {
		path = m.diffPath
	}
	c, ok := m.commentByID(path, id)
	if !ok {
		return Comment{}, false, false
	}
	m.noteSessionOnlyWrites()
	m.rereadComments()
	fresh, ok := m.commentByID(path, id)
	if !ok {
		// The thread was deleted (externally) while the editor was open: do
		// not resurrect it with a stale copy that lacks the new reply.
		return Comment{}, false, false
	}
	c = fresh
	// persisted is true when the reply reached the store or no store is
	// configured at all (memory-only models); an unavailable store already
	// showed its own notice in noteSessionOnlyWrites and must not be replaced.
	persisted := m.store == nil || m.store.Available()
	if m.store != nil && m.store.Available() && m.repo != nil {
		updated, err := m.store.AddReply(id, body, m.actor, false, false)
		if err == nil {
			c = updated
			m.markCommentLoaded(id)
		} else if !ignorableStoreErr(err) {
			m.setNotice("reply failed: " + err.Error())
			return c, true, false
		}
	}
	if updated, ok := m.commentByID(path, id); ok && len(updated.Messages) > len(c.Messages) {
		c = updated
	}
	if cur, ok := m.comments[path][id]; ok && len(c.Messages) == len(cur.Messages) {
		now := time.Now().UTC()
		nextSeq := len(c.Messages) + 1
		if len(c.Messages) > 0 {
			// Deleted replies leave seq gaps; the next seq continues after the
			// highest one instead of colliding with a gap slot.
			nextSeq = c.Messages[len(c.Messages)-1].Seq + 1
		}
		c.Messages = append(append([]Message(nil), c.Messages...), Message{
			Seq: nextSeq, Author: m.actor.Name, Source: m.actor.Source, Body: body, CreatedAt: now,
		})
		c.UpdatedAt = now
	}
	if c.Path == "" {
		c.Path = path
	}
	if m.comments[path] == nil {
		m.comments[path] = map[string]Comment{}
	}
	m.comments[path][id] = c
	m.invalidateAnchorIndex()
	m.invalidateCommentsCache()
	return c, true, persisted
}

// anchorBlobFor returns the current blob hash of the file on a comment's
// anchored side: the head side for new-side anchors, the baseline side for
// old-side anchors. oldPath is the file's pre-rename path (empty when not
// renamed).
func (m model) anchorBlobFor(path, oldPath string, old, new int) string {
	if m.repo == nil {
		return ""
	}
	if new > 0 {
		// A ref head is immutable between reloads: reuse the cached blob.
		if m.head.Rev() != "" {
			if b := m.anchorBlobs.Head[path]; b != "" {
				return b
			}
		}
		return m.repo.Fingerprint(m.head.Rev(), path)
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
			base = resolvedCommit(m.repo, m.base)
		}
		return m.repo.Fingerprint(base, oldPath)
	}
	return ""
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
	m.noteSessionOnlyWrites()
	m.rereadComments()
	if fresh, ok := m.commentByID(m.diffPath, c.ID); ok {
		c = fresh
	}
	if m.store != nil && m.store.Available() && m.repo != nil {
		updated, err := m.store.SetResolved(c.ID, !c.Resolved, m.actor)
		if err == nil {
			updated.Path = m.diffPath
			c = updated
			m.markCommentLoaded(c.ID)
		} else {
			if !ignorableStoreErr(err) {
				m.setNotice("resolve failed: " + err.Error())
			}
			c.Resolved = !c.Resolved
		}
	} else {
		c.Resolved = !c.Resolved
	}
	if byFile := m.comments[m.diffPath]; byFile != nil {
		byFile[c.ID] = c
		m.invalidateCommentsCache()
	}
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
	m.applyDelete(c)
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
	byFile := m.comments[path]
	if len(byFile) == 0 {
		// Count iterates only byFile, so an empty thread is always the zero
		// count; skip the outdated lookup too.
		return commentCounts{}
	}
	return m.countComments(path, byFile)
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
	m.revalidateOutdated()
}

// applyReloadOutdated applies a fresh outdated snapshot and shows the notice
// for active comments that just became outdated, combined with the
// baseline-advance notice when the comparison baseline moved since the last
// load. total is the number of comments rechecked for the current entry.
func (m *model) applyReloadOutdated(next map[string]map[string]bool, baseBefore, baseAfter string, total int) {
	added := comment.NewlyOutdated(m.outdatedComments, next, m.comments)
	m.outdatedComments = next
	m.invalidateCommentsCache()
	// Visibility under the outdated tree filter depends on this snapshot.
	m.rebuildIfCommentedFilter()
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
	m.revalidateOutdated()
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
	folded = !allFolded
	if m.foldedComments == nil {
		m.foldedComments = map[string]bool{}
	}
	for _, c := range active {
		m.foldedComments[foldKey(m.diffPath, c.ID)] = folded
	}
	m.rebuildDiffDisplay()
	m.ensureDiffCursorVisible(m.diffVisibleRows())
	return folded, true
}

// ignorableStoreErr reports store errors that mean the comment is session-only
// (not persisted in the database), such as comments injected directly into the
// in-memory maps by tests. Those fall back to the in-memory map silently; an
// unavailable store is reported to the user instead.
func ignorableStoreErr(err error) bool {
	return errors.Is(err, store.ErrCommentNotFound)
}
