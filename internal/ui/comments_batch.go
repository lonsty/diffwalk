package ui

import (
	"errors"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/comment"
	"github.com/lonsty/diffwalk/internal/store"
)

// comments_batch.go holds the comments overview's filtered batch actions:
// resolve/reopen and delete applied to every visible row.

// commentsBatchActive reports whether a text or state filter is active, which
// switches the overview's x/d keys from single-row to visible-set batch mode.
func (m model) commentsBatchActive() bool {
	return m.commentFilterActive() || m.commentsStateFiltered()
}

// batchResolveTarget returns the resolved direction a filtered batch resolve
// should use: resolve when any visible row is not resolved, reopen only when
// every visible row is already resolved (matching single-row toggle results).
func (m model) batchResolveTarget(vis []commentRow) bool {
	for _, row := range vis {
		if !row.c.Resolved {
			return true
		}
	}
	return false
}

// batchResolveComments marks ids resolved (or reopened) in one store
// transaction and applies the result to the in-memory maps. On a store error
// the whole batch rolls back and nothing in memory changes.
func (m *model) batchResolveComments(vis []commentRow, resolved bool) bool {
	if len(vis) == 0 {
		return false
	}
	ids := make([]string, 0, len(vis))
	for _, row := range vis {
		ids = append(ids, row.c.ID)
	}
	pathOf := make(map[string]string, len(vis))
	for _, row := range vis {
		pathOf[row.c.ID] = row.path
	}
	stored := false
	var updated []comment.Comment
	if m.store != nil && m.store.Available() && m.repo != nil {
		cms, err := m.store.SetResolvedMany(ids, resolved, m.actor)
		if err != nil {
			// A missing comment (concurrently deleted or only in memory) is a
			// batch failure here: the store transaction rolled the batch back,
			// so memory must not change either.
			var missing *store.MissingCommentError
			if errors.As(err, &missing) {
				m.setNotice("comment not found: " + missing.ID)
			} else if !ignorableStoreErr(err) {
				m.setNotice("resolve failed: " + err.Error())
			}
			m.syncCommentsViewport()
			return false
		}
		stored = true
		updated = cms
	}
	if stored {
		// Apply the store's updated comments (ResolvedAt, UpdatedAt,
		// resolver fields) so the in-memory rows match the database.
		for _, cm := range updated {
			path, ok := pathOf[cm.ID]
			if !ok {
				continue
			}
			byFile := m.comments[path]
			if byFile == nil {
				continue
			}
			cm.Path = path
			byFile[cm.ID] = cm
			m.markCommentLoaded(cm.ID)
			delete(m.foldedComments, foldKey(path, cm.ID))
		}
	} else {
		// Session-only comments (no store): apply in memory only.
		for _, row := range vis {
			byFile := m.comments[row.path]
			if byFile == nil {
				continue
			}
			c, ok := byFile[row.c.ID]
			if !ok {
				continue
			}
			c.Resolved = resolved
			if resolved {
				c.ResolvedBy = m.actor.Name
				c.ResolvedSource = m.actor.Source
			} else {
				c.ResolvedBy = ""
				c.ResolvedSource = ""
			}
			byFile[row.c.ID] = c
			delete(m.foldedComments, foldKey(row.path, row.c.ID))
		}
	}
	m.invalidateCommentsCache()
	verb := "reopened"
	if resolved {
		verb = "resolved"
	}
	m.syncCommentsViewport()
	m.setNotice(verb + " " + countNoun(len(vis), "comment"))
	return true
}

// batchDeleteComments removes every (path, id) in vis in one store
// transaction. A missing id rolls the batch back and leaves memory untouched;
// once the store succeeds the rows are dropped from the in-memory maps.
func (m *model) batchDeleteComments(vis []commentRow) bool {
	if len(vis) == 0 {
		return false
	}
	ids := make([]string, 0, len(vis))
	for _, row := range vis {
		ids = append(ids, row.c.ID)
	}
	if m.store != nil && m.store.Available() && m.repo != nil {
		if _, _, err := m.store.DeleteCommentsMany(ids); err != nil {
			var missing *store.MissingCommentError
			if errors.As(err, &missing) {
				m.setNotice("comment not found: " + missing.ID)
			} else if !ignorableStoreErr(err) {
				m.setNotice("delete comment failed: " + err.Error())
			}
			m.syncCommentsViewport()
			return false
		}
	}
	for _, row := range vis {
		m.deleteCommentInMemory(row.path, row.c.ID)
	}
	m.syncCommentsViewport()
	m.setNotice("deleted " + countNoun(len(vis), "comment"))
	return true
}

// commentsDeleteAll arms the batch delete confirmation for every visible
// comment (the X key), regardless of whether a filter is active.
func (m model) commentsDeleteAll(k string) (tea.Model, tea.Cmd) {
	vis := m.commentsVisibleCached()
	if len(vis) == 0 {
		return m, nil
	}
	m.armBatchDelete(vis)
	return m, nil
}

// armBatchDelete stores the visible rows a batch delete confirmation will
// act on (snapshot at arm time, so cursor movement during the prompt cannot
// change the target set).
func (m *model) armBatchDelete(vis []commentRow) {
	m.commentsPage.pendingRows = append(m.commentsPage.pendingRows[:0], vis...)
	m.commentsPage.pendingID, m.commentsPage.pendingPath = "", ""
	m.pendingConfirm = confirmDeleteComments
}
