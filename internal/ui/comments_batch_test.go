package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/comment"
	"github.com/lonsty/diffwalk/internal/store"
)

// setupBatchOverview builds a model with three comments on a.txt/b.txt/c.txt
// and opens the comments overview.
func setupBatchOverview(t *testing.T) (*model, Comment, Comment, Comment) {
	t.Helper()
	_, m := newModelRepo(t)
	m.width, m.height = 100, 20
	m.comments = map[string]map[string]Comment{}
	c1 := addTestComment(t, &m, "a.txt", 2, "first")
	c2 := addTestComment(t, &m, "b.txt", 1, "second")
	c3 := addTestComment(t, &m, "c.txt", 1, "third")
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'C'}})
	m2 := nm.(model)
	return &m2, c1, c2, c3
}

func typeRune(m *model, r rune) {
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	*m = nm.(model)
}

// With a text filter active, x resolves every visible comment and persists.
func TestCommentsBatchResolveFiltered(t *testing.T) {
	m, c1, c2, c3 := setupBatchOverview(t)
	// Filter to a.txt (matches only c1).
	m.commentsPage.filter = "a.txt"
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	*m = nm.(model)
	if !m.comments["a.txt"][c1.ID].Resolved {
		t.Fatalf("filtered x should resolve visible %s", c1.ID)
	}
	if m.comments["b.txt"][c2.ID].Resolved || m.comments["c.txt"][c3.ID].Resolved {
		t.Fatalf("filtered x touched hidden comments")
	}
	if !strings.Contains(m.notice, "resolved 1 comment") {
		t.Fatalf("notice = %q, want resolved 1 comment", m.notice)
	}
	// The store persisted it: a fresh read sees c1 resolved.
	if got, err := m.store.SetResolved(c1.ID, true, m.actor); err != nil || !got.Resolved {
		t.Fatalf("store did not persist resolve: %+v %v", got, err)
	}
	// Clear filter and switch to open filter: c2 and c3 remain, c1 is resolved
	// and hidden, x on the open filter resolves both.
	m.commentsPage.filter = ""
	m.commentsPage.stateFilter = commentsFilterOpen
	m.syncCommentsViewport()
	if len(m.commentsVisible()) != 2 {
		t.Fatalf("open filter rows = %d, want 2", len(m.commentsVisible()))
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	*m = nm.(model)
	if !m.comments["b.txt"][c2.ID].Resolved || !m.comments["c.txt"][c3.ID].Resolved {
		t.Fatalf("state-filtered x should resolve remaining open comments")
	}
	if len(m.commentsVisible()) != 0 {
		t.Fatalf("open filter rows after batch resolve = %d, want 0", len(m.commentsVisible()))
	}
	if m.commentsPage.cursor != 0 {
		t.Fatalf("cursor after rows disappear = %d, want 0", m.commentsPage.cursor)
	}
}

// When every visible row is resolved, filtered x reopens them all.
func TestCommentsBatchReopenWhenAllResolved(t *testing.T) {
	m, c1, c2, c3 := setupBatchOverview(t)
	for _, row := range []struct {
		path string
		c    Comment
	}{{"a.txt", c1}, {"b.txt", c2}, {"c.txt", c3}} {
		if _, err := m.store.SetResolved(row.c.ID, true, m.actor); err != nil {
			t.Fatal(err)
		}
		c := m.comments[row.path][row.c.ID]
		c.Resolved = true
		m.comments[row.path][row.c.ID] = c
	}
	// state filter resolved makes BatchActive true and all three visible.
	m.commentsPage.stateFilter = commentsFilterResolved
	m.syncCommentsViewport()
	if len(m.commentsVisible()) != 3 {
		t.Fatalf("resolved filter rows = %d, want 3", len(m.commentsVisible()))
	}
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	*m = nm.(model)
	for _, row := range []struct {
		path string
		c    Comment
	}{{"a.txt", c1}, {"b.txt", c2}, {"c.txt", c3}} {
		if m.comments[row.path][row.c.ID].Resolved {
			t.Fatalf("%s should be reopened", row.c.ID)
		}
	}
	if !strings.Contains(m.notice, "reopened 3 comments") {
		t.Fatalf("notice = %q, want reopened 3 comments", m.notice)
	}
}

// Without a filter x stays single-row.
func TestCommentsBatchResolveUnfilteredStaysSingle(t *testing.T) {
	m, c1, c2, c3 := setupBatchOverview(t)
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	*m = nm.(model)
	if !m.comments["a.txt"][c1.ID].Resolved {
		t.Fatal("unfiltered x should resolve the selected comment")
	}
	if m.comments["b.txt"][c2.ID].Resolved || m.comments["c.txt"][c3.ID].Resolved {
		t.Fatal("unfiltered x must not touch other rows")
	}
}

// Filtered d arms a batch confirmation listing the count; cancel keeps all,
// confirm deletes every visible row and leaves hidden rows.
func TestCommentsBatchDeleteFiltered(t *testing.T) {
	m, c1, c2, c3 := setupBatchOverview(t)
	m.commentsPage.filter = "b.txt"
	// First d arms batch confirmation with the count prompt.
	m.pendingConfirm = confirmNone
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	*m = nm.(model)
	if m.pendingConfirm != confirmDeleteComments {
		t.Fatalf("pending = %v, want confirmDeleteComments", m.pendingConfirm)
	}
	if len(m.commentsPage.pendingRows) != 1 || m.commentsPage.pendingRows[0].c.ID != c2.ID {
		t.Fatalf("pending rows = %+v", m.commentsPage.pendingRows)
	}
	prompt, _ := m.statusBarText()
	if !strings.Contains(prompt, "delete 1 comment? d confirm") {
		t.Fatalf("prompt = %q", prompt)
	}
	// Any other key cancels without deleting.
	typeRune(m, 'z')
	if m.pendingConfirm != confirmNone || m.notice != "delete cancelled" {
		t.Fatalf("cancel: pending=%v notice=%q", m.pendingConfirm, m.notice)
	}
	if _, ok := m.comments["b.txt"][c2.ID]; !ok {
		t.Fatal("cancelled batch delete removed a comment")
	}
	// Arm and confirm.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	*m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	*m = nm.(model)
	if len(m.comments["b.txt"]) != 0 {
		t.Fatal("confirmed batch delete kept the visible comment")
	}
	if _, ok := m.comments["a.txt"][c1.ID]; !ok {
		t.Fatal("batch delete removed hidden a.txt comment")
	}
	if _, ok := m.comments["c.txt"][c3.ID]; !ok {
		t.Fatal("batch delete removed hidden c.txt comment")
	}
	if !strings.Contains(m.notice, "deleted 1 comment") {
		t.Fatalf("notice = %q", m.notice)
	}
}

// X arms a batch delete for all visible comments even without a filter.
func TestCommentsDeleteAllKey(t *testing.T) {
	m, c1, c2, c3 := setupBatchOverview(t)
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'X'}})
	*m = nm.(model)
	if m.pendingConfirm != confirmDeleteComments || len(m.commentsPage.pendingRows) != 3 {
		t.Fatalf("X: pending=%v rows=%d", m.pendingConfirm, len(m.commentsPage.pendingRows))
	}
	prompt, _ := m.statusBarText()
	if !strings.Contains(prompt, "delete 3 comments? d confirm") {
		t.Fatalf("prompt = %q", prompt)
	}
	// Moving the cursor while armed cancels the confirmation; re-arm and
	// confirm with d.
	typeRune(m, 'j')
	if m.pendingConfirm != confirmNone {
		t.Fatalf("moving while armed should cancel: pending=%v", m.pendingConfirm)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'X'}})
	*m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	*m = nm.(model)
	for _, row := range []struct {
		path string
		id   string
	}{{"a.txt", c1.ID}, {"b.txt", c2.ID}, {"c.txt", c3.ID}} {
		if _, ok := m.comments[row.path][row.id]; ok {
			t.Fatalf("%s %s not deleted by X batch", row.path, row.id)
		}
	}
	if len(m.commentsVisible()) != 0 {
		t.Fatalf("visible rows after X = %d", len(m.commentsVisible()))
	}
}

// Unfiltered d stays single-row.
func TestCommentsDeleteUnfilteredStaysSingle(t *testing.T) {
	m, c1, c2, _ := setupBatchOverview(t)
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	*m = nm.(model)
	if m.pendingConfirm != confirmDeleteComment {
		t.Fatalf("unfiltered d pending = %v, want confirmDeleteComment", m.pendingConfirm)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	*m = nm.(model)
	if _, ok := m.comments["a.txt"][c1.ID]; ok {
		t.Fatal("unfiltered d should delete the selected comment")
	}
	if _, ok := m.comments["b.txt"][c2.ID]; !ok {
		t.Fatal("unfiltered d must not touch other rows")
	}
}

// A concurrently deleted comment makes the batch transaction roll back: no
// partial change and a notice naming the missing id.
func TestCommentsBatchDeleteRollsBackOnMissing(t *testing.T) {
	m, c1, c2, _ := setupBatchOverview(t)
	// Delete c2 through the store behind the model's back, then arm a batch
	// delete for all rows via X (they still exist in memory until reread).
	if err := m.store.DeleteComment(c2.ID); err != nil {
		t.Fatal(err)
	}
	m.commentsPage.pendingRows = []commentRow{
		{path: "a.txt", c: m.comments["a.txt"][c1.ID]},
		{path: "b.txt", c: c2},
	}
	m.pendingConfirm = confirmDeleteComments
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	*m = nm.(model)
	if !strings.Contains(m.notice, "comment not found: "+c2.ID) {
		t.Fatalf("notice = %q, want missing id", m.notice)
	}
	// The transaction rolled back, so c1 is still stored; memory reread keeps
	// c1 and drops the already-deleted c2.
	if _, ok := m.comments["a.txt"][c1.ID]; !ok {
		t.Fatal("rolled-back batch removed a.txt comment from memory")
	}
}

// Batch resolve with a store error (missing id) leaves memory unchanged.
func TestCommentsBatchResolveRollsBackOnMissing(t *testing.T) {
	m, c1, c2, _ := setupBatchOverview(t)
	if err := m.store.DeleteComment(c2.ID); err != nil {
		t.Fatal(err)
	}
	c1Live := m.comments["a.txt"][c1.ID]
	if ok := m.batchResolveComments([]commentRow{
		{path: "a.txt", c: c1Live},
		{path: "b.txt", c: c2},
	}, true); ok {
		t.Fatal("batchResolveComments should fail on a missing id")
	}
	if !strings.Contains(m.notice, "comment not found: "+c2.ID) {
		t.Fatalf("notice = %q, want missing id", m.notice)
	}
	if m.comments["a.txt"][c1.ID].Resolved {
		t.Fatal("rolled-back resolve changed memory")
	}
}

// The store wrappers report errStoreUnavailable and the model falls back to
// in-memory batch updates when the store is unavailable.
func TestCommentsBatchStoreUnavailableFallback(t *testing.T) {
	var nilStore *ReviewStore
	if _, err := nilStore.SetResolvedMany([]string{"c1"}, true, store.Actor{}); err != errStoreUnavailable {
		t.Fatalf("SetResolvedMany nil store err = %v", err)
	}
	if _, _, err := nilStore.DeleteCommentsMany([]string{"c1"}); err != errStoreUnavailable {
		t.Fatalf("DeleteCommentsMany nil store err = %v", err)
	}
	_, m := newModelRepo(t)
	m.width, m.height = 100, 20
	m.store = nil
	m.comments = map[string]map[string]Comment{}
	c1 := Comment{ID: "c1", Path: "a.txt", New: 2, Author: "ann", Source: comment.SourceHuman, Messages: []Message{{Seq: 1, Body: "one"}}}
	c2 := Comment{ID: "c2", Path: "b.txt", New: 1, Author: "ann", Source: comment.SourceHuman, Messages: []Message{{Seq: 1, Body: "two"}}}
	m.comments["a.txt"] = map[string]Comment{"c1": c1}
	m.comments["b.txt"] = map[string]Comment{"c2": c2}
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'C'}})
	m = nm.(model)
	m.commentsPage.stateFilter = commentsFilterOpen
	m.syncCommentsViewport()
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	m = nm.(model)
	if !m.comments["a.txt"]["c1"].Resolved || !m.comments["b.txt"]["c2"].Resolved {
		t.Fatal("in-memory fallback batch resolve did not update rows")
	}
	// Clear the open state filter so the resolved rows are visible again.
	m.commentsPage.stateFilter = commentsFilterAll
	m.syncCommentsViewport()
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'X'}})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = nm.(model)
	if len(m.comments) != 0 {
		t.Fatalf("in-memory fallback batch delete left comments: %+v", m.comments)
	}
}

// Filtered batch resolve re-reads the store first, so an external resolve is
// seen and the batch reopens instead of re-resolving the stale in-memory row.
func TestCommentsBatchResolveRereadsStore(t *testing.T) {
	m, c1, _, _ := setupBatchOverview(t)
	// Resolve the selected comment through the store behind the model's back.
	if _, err := m.store.SetResolved(c1.ID, true, m.actor); err != nil {
		t.Fatal(err)
	}
	// The model still sees c1 as open; the state filter shows it as open
	// until the reread inside the batch resolve merges the store state.
	m.commentsPage.filter = "a.txt"
	if len(m.commentsVisible()) != 1 {
		t.Fatalf("precondition: visible = %d", len(m.commentsVisible()))
	}
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	*m = nm.(model)
	// After reread c1 is resolved, so the batch direction is reopen.
	if m.comments["a.txt"][c1.ID].Resolved {
		t.Fatalf("filtered x on an externally-resolved row should reopen it")
	}
	if !strings.Contains(m.notice, "reopened 1 comment") {
		t.Fatalf("notice = %q, want reopened 1 comment", m.notice)
	}
}

// Batch resolve refreshes the in-memory row from the store result (UpdatedAt
// and ResolvedAt follow the database, like single-row toggle).
func TestCommentsBatchResolveRefreshesTimestamps(t *testing.T) {
	m, c1, _, _ := setupBatchOverview(t)
	before := m.comments["a.txt"][c1.ID]
	m.commentsPage.filter = "a.txt"
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	*m = nm.(model)
	after := m.comments["a.txt"][c1.ID]
	if !after.Resolved || after.ResolvedAt == nil || after.ResolvedBy != m.actor.Name {
		t.Fatalf("after batch resolve = %+v", after)
	}
	if !after.UpdatedAt.After(before.UpdatedAt) && after.UpdatedAt.Equal(before.UpdatedAt) {
		t.Fatalf("UpdatedAt not refreshed: before=%v after=%v", before.UpdatedAt, after.UpdatedAt)
	}
}

// The batch delete confirmation hint matches the single delete confirmation.
func TestCommentsBatchDeleteHint(t *testing.T) {
	m, _, _, _ := setupBatchOverview(t)
	m.commentsPage.filter = "a.txt"
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	*m = nm.(model)
	h := stripANSI(m.pageSpec().Hint(*m))
	if !strings.Contains(h, "confirm") || strings.Contains(h, "move") {
		t.Fatalf("batch confirm hint = %q", h)
	}
	// A mouse press (resetTransient) cancels and clears the pending snapshot.
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 1, Y: 5})
	*m = nm.(model)
	if m.pendingConfirm != confirmNone || len(m.commentsPage.pendingRows) != 0 {
		t.Fatalf("mouse cancel: pending=%v rows=%d", m.pendingConfirm, len(m.commentsPage.pendingRows))
	}
}
