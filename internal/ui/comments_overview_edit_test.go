package ui

import (
	"strings"
	"testing"
)

// TestCommentsOverviewEditSave checks e opens the inline editor prefilled with
// the root body, o/x/d edit text instead of triggering shortcuts, and Enter
// replaces the root message (replies/resolved state kept, store updated).
func TestCommentsOverviewEditSave(t *testing.T) {
	m, c := openOverviewReplyTest(t)
	// Add a reply first so we can check it survives the edit.
	if _, ok, _ := m.addReplyIn("a.txt", c.ID, "kept reply"); !ok {
		t.Fatal("setup reply failed")
	}
	if _, found := m.toggleResolveCommentByID("a.txt", c.ID); !found {
		t.Fatal("setup resolve failed")
	}
	m = typeKeys(m, "e")
	if !m.editor.open || m.editor.mode != editorComment || m.editor.replyTo != c.ID || m.editor.path != "a.txt" {
		t.Fatalf("editor = %+v", m.editor)
	}
	if m.editor.text() != "root body" {
		t.Fatalf("prefill = %q", m.editor.text())
	}
	if !m.editor.dirty() == false {
		t.Fatalf("fresh edit should not be dirty")
	}
	// Editing keys do not trigger overview shortcuts.
	m = typeKeys(m, "o", "x", "d")
	got := m.editor.text()
	if !strings.HasSuffix(got, "oxd") {
		t.Fatalf("text = %q, want suffix oxd", got)
	}
	if m.cur != pageComments || !m.editor.open {
		t.Fatalf("editor closed or page changed: cur=%v open=%v", m.cur, m.editor.open)
	}
	m = typeKeys(m, "enter")
	if m.editor.open {
		t.Fatal("editor still open after save")
	}
	cur := m.comments["a.txt"][c.ID]
	if !strings.HasSuffix(cur.RootText(), "oxd") {
		t.Fatalf("root not updated: %q", cur.RootText())
	}
	if len(cur.Messages) != 2 || cur.Messages[1].Body != "kept reply" {
		t.Fatalf("reply lost: %+v", cur.Messages)
	}
	if !cur.Resolved {
		t.Fatal("resolved state lost")
	}
	if !strings.Contains(m.notice, "edited "+c.ID) {
		t.Fatalf("notice = %q", m.notice)
	}
	if m.store != nil && m.store.Available() {
		loaded := m.store.LoadComments(m.rangeKey())
		if !strings.HasSuffix(loaded["a.txt"][c.ID].RootText(), "oxd") {
			t.Fatalf("store root = %q", loaded["a.txt"][c.ID].RootText())
		}
	}
}

// TestCommentsOverviewEditEmptyDeletes checks saving an empty root removes the
// comment.
func TestCommentsOverviewEditEmptyDeletes(t *testing.T) {
	m, c := openOverviewReplyTest(t)
	m = typeKeys(m, "e")
	// Select all text and delete it: easiest via setText through the editor.
	m.editor.setText("")
	m = typeKeys(m, "enter")
	if m.editor.open {
		t.Fatal("editor still open")
	}
	if _, ok := m.comments["a.txt"][c.ID]; ok {
		t.Fatalf("comment not deleted: %+v", m.comments["a.txt"])
	}
	if !strings.Contains(m.notice, "deleted "+c.ID) {
		t.Fatalf("notice = %q", m.notice)
	}
}

// TestCommentsOverviewEditCancel checks Esc closes an untouched editor
// directly and asks for a second Esc after edits, keeping the root unchanged.
func TestCommentsOverviewEditCancel(t *testing.T) {
	m, c := openOverviewReplyTest(t)
	m = typeKeys(m, "e", "esc")
	if m.editor.open {
		t.Fatal("esc did not close untouched editor")
	}
	m = typeKeys(m, "e", "z", "esc")
	if !m.editor.open || !m.editor.confirmDiscard {
		t.Fatalf("dirty esc should arm discard: open=%v confirm=%v", m.editor.open, m.editor.confirmDiscard)
	}
	m = typeKeys(m, "esc")
	if m.editor.open {
		t.Fatal("second esc did not close editor")
	}
	if got := m.comments["a.txt"][c.ID].RootText(); got != "root body" {
		t.Fatalf("cancelled edit changed root: %q", got)
	}
	// Overview keys work again.
	before := m.commentsPage.sort
	m = typeKeys(m, "o")
	if m.commentsPage.sort == before {
		t.Fatal("o did not work after cancel")
	}
}

// TestCommentsOverviewEditRender checks the comment-mode editor box renders on
// the overview and the badge/hint switch.
func TestCommentsOverviewEditRender(t *testing.T) {
	m, _ := openOverviewReplyTest(t)
	m = typeKeys(m, "e")
	view := stripANSI(m.viewComments())
	if !strings.Contains(view, "root body") {
		t.Fatalf("editor box not rendered:\n%s", view)
	}
	if badge := m.pageSpec().Badge(m); badge != "edit" {
		t.Fatalf("badge = %q", badge)
	}
	if hint := stripANSI(m.pageSpec().Hint(m)); !strings.Contains(hint, "save") {
		t.Fatalf("hint = %q", hint)
	}
}

// TestCommentsOverviewEditKeepsOutdated checks editing an outdated thread's
// root text keeps it outdated (does not clear the outdated snapshot).
func TestCommentsOverviewEditKeepsOutdated(t *testing.T) {
	m, c := openOverviewReplyTest(t)
	m.outdatedComments = map[string]map[string]bool{"a.txt": {c.ID: true}}
	m.invalidateCommentsCache()
	m = typeKeys(m, "e", "!", "enter")
	if m.editor.open {
		t.Fatal("editor still open")
	}
	if !m.outdatedComments["a.txt"][c.ID] {
		t.Fatalf("outdated state cleared by edit: %+v", m.outdatedComments)
	}
	if !strings.HasSuffix(m.comments["a.txt"][c.ID].RootText(), "!") {
		t.Fatalf("root = %q", m.comments["a.txt"][c.ID].RootText())
	}
}
