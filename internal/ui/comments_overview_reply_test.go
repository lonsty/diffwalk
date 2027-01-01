package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/comment"
)

func openOverviewReplyTest(t *testing.T) (model, Comment) {
	t.Helper()
	_, m := newModelRepo(t)
	m.width, m.height = 100, 24
	m.cur = pageTree
	m.comments = map[string]map[string]Comment{}
	c := addTestComment(t, &m, "a.txt", 2, "root body")
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'C'}})
	m = nm.(model)
	return m, c
}

func typeKeys(m model, keys ...string) model {
	for _, k := range keys {
		var msg tea.KeyMsg
		if len([]rune(k)) == 1 {
			msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
		} else {
			switch k {
			case "enter":
				msg = tea.KeyMsg{Type: tea.KeyEnter}
			case "esc":
				msg = tea.KeyMsg{Type: tea.KeyEsc}
			}
		}
		nm, _ := m.Update(msg)
		m = nm.(model)
	}
	return m
}

// TestCommentsOverviewReplySave checks a opens the reply editor, typed text
// does not trigger overview shortcuts, and Enter appends the reply to the
// stored thread and refreshes the rows.
func TestCommentsOverviewReplySave(t *testing.T) {
	m, c := openOverviewReplyTest(t)
	m = typeKeys(m, "a")
	if !m.editor.open || m.editor.mode != editorReply || m.editor.replyTo != c.ID || m.editor.path != "a.txt" {
		t.Fatalf("editor state = %+v", m.editor)
	}
	// Typing letters that are overview shortcuts (o, s, x, d, q) edit text.
	m = typeKeys(m, "o", "x", "d")
	if m.editor.text() != "oxd" {
		t.Fatalf("editor text = %q, want oxd", m.editor.text())
	}
	if m.cur != pageComments {
		t.Fatalf("cur = %v", m.cur)
	}
	m = typeKeys(m, "enter")
	if m.editor.open {
		t.Fatal("editor still open after save")
	}
	got := m.comments["a.txt"][c.ID]
	if len(got.Messages) != 2 || got.Messages[1].Body != "oxd" {
		t.Fatalf("messages = %+v", got.Messages)
	}
	if !strings.Contains(m.notice, "replied") {
		t.Fatalf("notice = %q", m.notice)
	}
	// The stored thread carries the reply.
	if m.store != nil && m.store.Available() {
		loaded := m.store.LoadComments(m.rangeKey())
		if len(loaded["a.txt"][c.ID].Messages) != 2 {
			t.Fatalf("store thread = %+v", loaded["a.txt"][c.ID].Messages)
		}
	}
	// The overview body renders the updated message count.
	body := stripANSI(m.viewComments())
	if !strings.Contains(body, "(2 messages)") {
		t.Fatalf("overview row not refreshed:\n%s", body)
	}
}

// TestCommentsOverviewReplyEmptyAndCancel checks an empty Enter does not add a
// message and Esc cancels back to the normal overview keys.
func TestCommentsOverviewReplyEmptyAndCancel(t *testing.T) {
	m, c := openOverviewReplyTest(t)
	m = typeKeys(m, "a", "enter")
	if m.editor.open {
		t.Fatal("empty reply should close the editor")
	}
	if len(m.comments["a.txt"][c.ID].Messages) != 1 {
		t.Fatalf("empty reply added a message: %+v", m.comments["a.txt"][c.ID].Messages)
	}
	m = typeKeys(m, "a", "z", "esc")
	// A dirty editor asks for a second Esc before discarding.
	if !m.editor.open || !m.editor.confirmDiscard {
		t.Fatalf("first esc should arm discard confirmation: open=%v confirm=%v", m.editor.open, m.editor.confirmDiscard)
	}
	m = typeKeys(m, "esc")
	if m.editor.open {
		t.Fatal("second esc did not close the editor")
	}
	if len(m.comments["a.txt"][c.ID].Messages) != 1 {
		t.Fatalf("cancelled reply added a message")
	}
	// Overview keys work again after cancel: o changes sort.
	before := m.commentsPage.sort
	m = typeKeys(m, "o")
	if m.commentsPage.sort == before {
		t.Fatalf("sort key did not work after cancel")
	}
}

// TestCommentsOverviewReplyRenderAndHint checks the editor box renders on the
// overview page, the hint switches to editor hints and the badge shows edit.
func TestCommentsOverviewReplyRenderAndHint(t *testing.T) {
	m, _ := openOverviewReplyTest(t)
	m = typeKeys(m, "a", "h", "i")
	view := stripANSI(m.viewComments())
	if !strings.Contains(view, "reply") || !strings.Contains(view, "hi") {
		t.Fatalf("editor box not rendered:\n%s", view)
	}
	hint := stripANSI(m.pageSpec().Hint(m))
	if !strings.Contains(hint, "save") {
		t.Fatalf("hint = %q", hint)
	}
	if badge := m.pageSpec().Badge(m); badge != "edit" {
		t.Fatalf("badge = %q", badge)
	}
}

// TestCommentsOverviewReplyNoSelection checks a with an empty list does
// nothing.
func TestCommentsOverviewReplyNoSelection(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 24
	m.cur = pageComments
	m.commentsPage.filter = "zzz"
	m.comments = map[string]map[string]Comment{"a.txt": {"c1": {ID: "c1", Path: "a.txt", New: 1, Messages: []Message{{Seq: 1, Body: "b"}}}}}
	m = typeKeys(m, "a")
	if m.editor.open {
		t.Fatal("editor opened with no visible selection")
	}
	_ = comment.SourceHuman
}

// TestCommentsOverviewReplyViewportShrinks checks the viewport accounts for
// the editor box so the selected row stays visible when the reply editor opens
// near the end of a long list.
func TestCommentsOverviewReplyViewportShrinks(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 20
	m.cur = pageTree
	m.comments = map[string]map[string]Comment{}
	for i := 0; i < 40; i++ {
		addTestComment(t, &m, "a.txt", i+1, "note")
	}
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'C'}})
	m = nm.(model)
	// Move the cursor to the last row.
	m = typeKeys(m, "G")
	fullH := m.commentsViewport().height
	m = typeKeys(m, "a")
	if !m.editor.open {
		t.Fatal("editor did not open")
	}
	if m.commentsViewport().height >= fullH {
		t.Fatalf("viewport height did not shrink: %d vs %d", m.commentsViewport().height, fullH)
	}
	vis := m.commentsVisibleCached()
	cur := m.commentsPage.cursor
	if cur < 0 || cur >= len(vis) || cur < m.commentsPage.offset || cur >= m.commentsPage.offset+m.commentsViewport().height {
		t.Fatalf("selected row %d outside visible window offset=%d height=%d", cur, m.commentsPage.offset, m.commentsViewport().height)
	}
}

// TestCommentsOverviewReplySeqNotice checks the reply notice reports the new
// message's seq (after deleted replies leave gaps) using an in-memory model.
func TestCommentsOverviewReplySeqNotice(t *testing.T) {
	m, c := openOverviewReplyTest(t)
	// Session-only model: store disabled, so addReplyIn appends in memory.
	m.store = nil
	// Simulate a deleted reply: messages with seq 1 and 3, so the next is 4.
	cur := m.comments["a.txt"][c.ID]
	cur.Messages = append(cur.Messages, Message{Seq: 3, Author: "bob", Body: "third"})
	m.comments["a.txt"][c.ID] = cur
	m.invalidateCommentsCache()
	m = typeKeys(m, "a", "h", "i", "enter")
	if !m.editor.open || m.editor.confirmDiscard {
		// (editor closed by Enter)
	}
	if !strings.Contains(m.notice, "message 4") {
		t.Fatalf("notice = %q, want message 4", m.notice)
	}
}
