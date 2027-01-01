package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// overviewReloadModel builds a store-backed model with two threads open in
// the comments overview.
func overviewReloadModel(t *testing.T) (model, Comment, Comment) {
	t.Helper()
	_, m := newModelRepo(t)
	m.width, m.height = 100, 24
	m.cur = pageTree
	m.comments = map[string]map[string]Comment{}
	c1 := addTestComment(t, &m, "a.txt", 2, "first thread")
	c2 := addTestComment(t, &m, "b.txt", 1, "second thread")
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'C'}})
	m = nm.(model)
	return m, c1, c2
}

// TestCommentsOverviewReloadKey checks r arms the asynchronous reload, the
// footer reports reloading…, and the reload result keeps the overview's
// filter, sort and selected comment while showing externally written comments.
func TestCommentsOverviewReloadKey(t *testing.T) {
	m, c1, c2 := overviewReloadModel(t)
	// Give the threads custom root authors after opening (avoiding a store
	// re-read clobbering the in-memory values) for a deterministic sort.
	m.commentsPage.filter = "thread"
	m.commentsPage.stateFilter = commentsFilterAll
	m.commentsPage.sort = commentsSortReplies
	// Select c1's row.
	for i, r := range m.commentsVisibleCached() {
		if r.path == "a.txt" && r.c.ID == c1.ID {
			m.commentsPage.cursor = i
		}
	}
	_ = c2
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	m = nm.(model)
	if cmd == nil || !m.reloading {
		t.Fatalf("r should start a reload: cmd==nil=%v reloading=%v", cmd == nil, m.reloading)
	}
	if text, _ := m.pageSpec().Status(m); text != "reloading…" {
		t.Fatalf("status while reloading = %q", text)
	}
	if !strings.Contains(stripANSI(m.View()), "reloading…") {
		t.Fatalf("footer missing reloading…:\n%s", stripANSI(m.View()))
	}
	// An external writer appends a reply to c2 while the reload is in flight.
	if m.store != nil && m.store.Available() {
		if _, err := m.store.AddReply(c2.ID, "external reply", m.actor, false, false); err != nil {
			t.Fatalf("external AddReply: %v", err)
		}
	}
	m = runCmd(m, cmd)
	if m.reloading {
		t.Fatalf("reloading still true after reload completed")
	}
	if m.commentsPage.filter != "thread" || m.commentsPage.stateFilter != commentsFilterAll || m.commentsPage.sort != commentsSortReplies {
		t.Fatalf("reload lost view state: filter=%q state=%v sort=%v", m.commentsPage.filter, m.commentsPage.stateFilter, m.commentsPage.sort)
	}
	row, ok := m.commentsSelectedRow()
	if !ok || row.path != "a.txt" || row.c.ID != c1.ID {
		t.Fatalf("selected row after reload = %+v ok=%v, want a.txt/%s", row, ok, c1.ID)
	}
}

// TestCommentsOverviewReloadKeepsSelectionAfterRangeChange checks a reload that
// removes the selected comment clamps the cursor into the new visible set.
func TestCommentsOverviewReloadKeepsSelectionAfterRangeChange(t *testing.T) {
	m, c1, c2 := overviewReloadModel(t)
	for i, r := range m.commentsVisibleCached() {
		if r.path == "b.txt" && r.c.ID == c2.ID {
			m.commentsPage.cursor = i
		}
	}
	if m.store != nil && m.store.Available() {
		if err := m.store.DeleteComment(c2.ID); err != nil {
			t.Fatalf("external DeleteComment: %v", err)
		}
	}
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	m = runCmd(nm.(model), cmd)
	vis := m.commentsVisibleCached()
	if len(vis) == 0 {
		t.Fatalf("expected c1 to remain after reload")
	}
	if m.commentsPage.cursor != 0 {
		t.Fatalf("cursor = %d after selected row vanished, want reset to 0", m.commentsPage.cursor)
	}
	if row, _ := m.commentsSelectedRow(); row.path != "a.txt" || row.c.ID != c1.ID {
		t.Fatalf("selected row = %+v, want surviving c1", row)
	}
}

// TestCommentsOverviewReloadErrorStatus checks a failed reload shows its git
// error in the overview footer instead of failing silently.
func TestCommentsOverviewReloadErrorStatus(t *testing.T) {
	m, _, _ := overviewReloadModel(t)
	m.reloading = true
	nm, _ := m.Update(reloadMsg{gen: m.reloadGen, err: errDummy{}})
	m = nm.(model)
	if m.reloading || m.listErr == "" {
		t.Fatalf("reload error state: reloading=%v listErr=%q", m.reloading, m.listErr)
	}
	text, _ := m.pageSpec().Status(m)
	if !strings.Contains(text, "git failed: ") || !strings.Contains(text, m.listErr) {
		t.Fatalf("overview status on reload error = %q", text)
	}
	if !strings.Contains(stripANSI(m.View()), "git failed: ") {
		t.Fatalf("footer missing git failed:\n%s", stripANSI(m.View()))
	}
}

// TestCommentsOverviewReloadModalGuards checks r does not reload while a
// filter input, delete confirmation, help overlay or editor is active.
func TestCommentsOverviewReloadModalGuards(t *testing.T) {
	// Filter input: r types into the query.
	m, _, _ := overviewReloadModel(t)
	m = typeKeys(m, "/", "r")
	if m.reloading || !m.commentsPage.filterMode || m.commentsPage.filter != "r" {
		t.Fatalf("r in filter input: reloading=%v mode=%v filter=%q", m.reloading, m.commentsPage.filterMode, m.commentsPage.filter)
	}
	// Delete confirmation: r cancels the confirmation without reloading.
	m, _, _ = overviewReloadModel(t)
	m = typeKeys(m, "d")
	if m.pendingConfirm != confirmDeleteComment {
		t.Fatalf("d did not arm delete confirmation")
	}
	m = typeKeys(m, "r")
	if m.pendingConfirm != confirmNone || m.reloading {
		t.Fatalf("r with armed confirm: pending=%v reloading=%v", m.pendingConfirm, m.reloading)
	}
	// Help overlay: r does not reload the overview underneath.
	m, _, _ = overviewReloadModel(t)
	m = typeKeys(m, "?")
	if !m.showHelp {
		t.Fatalf("? did not open help")
	}
	m = typeKeys(m, "r")
	if m.reloading {
		t.Fatalf("r inside help triggered overview reload")
	}
	// Reply editor: r edits the text.
	m, _, _ = overviewReloadModel(t)
	m = typeKeys(m, "a", "r")
	if m.reloading || !m.editor.open || m.editor.text() != "r" {
		t.Fatalf("r in editor: reloading=%v open=%v text=%q", m.reloading, m.editor.open, m.editor.text())
	}
}

// TestCommentsOverviewFilterMatchesReplies checks / filters on reply bodies and
// reply authors as well as root fields (same coverage as CLI --text/--author).
func TestCommentsOverviewFilterMatchesReplies(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 24
	m.cur = pageTree
	m.comments = map[string]map[string]Comment{}
	// Add replies only in memory (store nil avoids reread overwrites).
	m.store = nil
	c1 := addTestComment(t, &m, "a.txt", 2, "root message")
	c2 := addTestComment(t, &m, "b.txt", 1, "root note")
	a := m.comments["a.txt"][c1.ID]
	a.Messages = append(a.Messages, Message{Seq: 2, Author: "claude", Body: "retry later please", CreatedAt: a.CreatedAt})
	m.comments["a.txt"][c1.ID] = a
	b := m.comments["b.txt"][c2.ID]
	b.Messages = append(b.Messages, Message{Seq: 2, Author: "reviewer", Body: "looks fine", CreatedAt: b.CreatedAt})
	m.comments["b.txt"][c2.ID] = b
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'C'}})
	m = nm.(model)
	if len(m.commentsVisible()) != 2 {
		t.Fatalf("setup rows = %d", len(m.commentsVisible()))
	}
	// A keyword only present in a reply body matches that thread.
	m.commentsPage.filter = "retry"
	if vis := m.commentsVisible(); len(vis) != 1 || vis[0].path != "a.txt" {
		t.Fatalf("filter retry rows = %+v", vis)
	}
	// A reply author matches too.
	m.commentsPage.filter = "claude"
	if vis := m.commentsVisible(); len(vis) != 1 || vis[0].path != "a.txt" {
		t.Fatalf("filter claude rows = %+v", vis)
	}
	// Multi-term AND across path and reply body.
	m.commentsPage.filter = "a.txt later"
	if vis := m.commentsVisible(); len(vis) != 1 || vis[0].path != "a.txt" {
		t.Fatalf("filter a.txt later rows = %+v", vis)
	}
	// Terms spread over different threads do not match.
	m.commentsPage.filter = "a.txt reviewer"
	if vis := m.commentsVisible(); len(vis) != 0 {
		t.Fatalf("filter a.txt reviewer rows = %+v, want none", vis)
	}
	// Blank query matches every row.
	m.commentsPage.filter = "   "
	if vis := m.commentsVisible(); len(vis) != 2 {
		t.Fatalf("blank query rows = %d, want 2", len(vis))
	}
	// Cached and uncached results agree for reply terms.
	m.commentsRowsCache = &commentsVisibleCache{}
	for _, q := range []string{"retry", "claude", "looks fine", "reviewer", "nothing"} {
		m.commentsPage.filter = q
		cached := m.commentsVisibleCached()
		m.commentsRowsCache.visibleSet = false
		uncached := m.commentsVisible()
		if len(cached) != len(uncached) {
			t.Fatalf("query %q: cached %d rows, uncached %d", q, len(cached), len(uncached))
		}
	}
}

// TestCommentsOverviewReloadKeymap checks the keymap entry exists and its copy
// reaches the help/README source.
func TestCommentsOverviewReloadKeymap(t *testing.T) {
	e := keymapByID["comments-reload"]
	if e == nil || e.Keys != "r" || e.Ctx != ctxComments || e.HintKey != "r" || e.Short != "reload" || e.HelpSec != secComments || e.ReadmeSec != rmComments {
		t.Fatalf("comments-reload entry = %+v", e)
	}
	filter := keymapByID["comments-filter"]
	if filter == nil || !strings.Contains(filter.Long, "replies") {
		t.Fatalf("comments-filter copy should mention replies: %+v", filter)
	}
	_, m := newModelRepo(t)
	m.cur = pageComments
	if hint := stripANSI(m.pageSpec().Hint(m)); !strings.Contains(hint, "reload") {
		t.Fatalf("overview hint missing reload: %q", hint)
	}
	if usage := KeymapUsageText(); !strings.Contains(usage, "reload the change list") {
		t.Fatalf("usage missing comments reload description")
	}
}
