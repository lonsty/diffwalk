package ui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/claude"
	"github.com/lonsty/diffwalk/internal/comment"
	"github.com/lonsty/diffwalk/internal/diff"
	"github.com/lonsty/diffwalk/internal/store"
)

// addTestComment inserts a comment thread into the model's in-memory map and
// store (when available) at path with the given line and body.
func addTestComment(t *testing.T, m *model, path string, newLine int, body string) Comment {
	t.Helper()
	if m.comments == nil {
		m.comments = map[string]map[string]Comment{}
	}
	if m.comments[path] == nil {
		m.comments[path] = map[string]Comment{}
	}
	id := "c" + itoa(len(m.comments[path])+1) + path
	if _, ok := m.comments[path][id]; ok {
		id += "x"
	}
	c := Comment{
		ID: id, Path: path, New: newLine, Quote: "line",
		Author: "ann", Source: comment.SourceHuman, CreatedAt: time.Now(),
		Messages: []Message{{Seq: 1, Author: "ann", Source: comment.SourceHuman, Body: body}},
	}
	if m.store != nil && m.store.Available() && m.repo != nil {
		created, err := m.store.CreateComment(store.NewComment{
			Scope: m.rangeKey(), Mode: "two-dot", Kind: "mr", Path: path, New: newLine,
			Quote: "line", Blob: "blob", Body: body,
		}, m.actor)
		if err == nil {
			c = created
			c.Path = path
			m.markCommentLoaded(c.ID)
		}
	}
	_ = store.NewComment{}
	m.comments[path][c.ID] = c
	return c
}

func TestCommentsOverviewListsAndBasicNav(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 20
	m.comments = map[string]map[string]Comment{}
	c1 := addTestComment(t, &m, "a.txt", 2, "fix the parser bug")
	c2 := addTestComment(t, &m, "b.txt", 1, "rename variable")
	c2.Resolved = true
	c2.ResolvedBy = "ann"
	c2.ResolvedSource = comment.SourceHuman
	if _, err := m.store.SetResolved(c2.ID, true, m.actor); err != nil {
		t.Fatal(err)
	}
	m.comments["b.txt"][c2.ID] = c2

	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'C'}})
	m = nm.(model)
	if m.cur != pageComments {
		t.Fatalf("C should open comments overview, cur=%v", m.cur)
	}
	vis := m.commentsVisible()
	if len(vis) != 2 || vis[0].path != "a.txt" || vis[1].path != "b.txt" {
		t.Fatalf("rows = %+v", vis)
	}
	if vis[0].c.ID != c1.ID {
		t.Fatalf("first row id = %q", vis[0].c.ID)
	}
	view := stripANSI(m.View())
	if !strings.Contains(view, "a.txt:2") || !strings.Contains(view, "open") || !strings.Contains(view, "fix the parser bug") {
		t.Fatalf("view missing first comment:\n%s", view)
	}
	if !strings.Contains(view, "b.txt:1") || !strings.Contains(view, "resolved") {
		t.Fatalf("view missing resolved status:\n%s", view)
	}
	title := stripANSI(m.pageSpec().Title(m))
	if !strings.Contains(title, "2 comments") {
		t.Fatalf("title = %q", title)
	}
	// Navigation moves within the visible list.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	m = nm.(model)
	if m.commentsPage.cursor != 1 {
		t.Fatalf("cursor after j = %d", m.commentsPage.cursor)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'g'}})
	m = nm.(model)
	if m.commentsPage.cursor != 0 {
		t.Fatalf("cursor after g = %d", m.commentsPage.cursor)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'G'}})
	m = nm.(model)
	if m.commentsPage.cursor != 1 {
		t.Fatalf("cursor after G = %d", m.commentsPage.cursor)
	}
	// Esc returns to the tree.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.cur != pageTree {
		t.Fatalf("esc should return to tree, cur=%v", m.cur)
	}
}

func TestCommentsOverviewEmptyAndReturn(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 20
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'C'}})
	m = nm.(model)
	view := stripANSI(m.View())
	if !strings.Contains(view, "no comments") {
		t.Fatalf("empty overview missing text:\n%s", view)
	}
	for _, key := range []string{"esc", "q"} {
		mm := m
		k := tea.KeyMsg{Type: tea.KeyEsc}
		if key == "q" {
			k = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}}
		}
		nm, _ := mm.Update(k)
		mm = nm.(model)
		if mm.cur != pageTree {
			t.Fatalf("%s should return to tree, cur=%v", key, mm.cur)
		}
	}
}

func TestCommentsOverviewFilterHighlightAndNoMatch(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 20
	m.comments = map[string]map[string]Comment{}
	addTestComment(t, &m, "a.txt", 2, "fix the parser bug")
	addTestComment(t, &m, "b.txt", 1, "rename variable")
	addTestComment(t, &m, "dir/c.txt", 3, "fix typo")
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'C'}})
	m = nm.(model)
	// / enters filter input.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	m = nm.(model)
	if !m.commentsPage.filterMode || m.textInputKind() != inputCommentsFilter {
		t.Fatalf("filter mode not active: mode=%v kind=%v", m.commentsPage.filterMode, m.textInputKind())
	}
	m = typeRunes(m, "fix")
	if m.commentsPage.filter != "fix" {
		t.Fatalf("filter = %q", m.commentsPage.filter)
	}
	vis := m.commentsVisible()
	if len(vis) != 2 {
		t.Fatalf("visible 'fix' = %d rows: %+v", len(vis), vis)
	}
	// Enter keeps the query and closes the input.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if m.commentsPage.filterMode || m.commentsPage.filter != "fix" {
		t.Fatalf("enter in filter: mode=%v filter=%q", m.commentsPage.filterMode, m.commentsPage.filter)
	}
	title := stripANSI(m.pageSpec().Title(m))
	if !strings.Contains(title, "2 of 3") {
		t.Fatalf("filtered title = %q", title)
	}
	if b := m.pageSpec().Badge(m); b != "filter fix" {
		t.Fatalf("badge = %q", b)
	}
	view := stripANSI(m.View())
	if strings.Contains(view, "rename variable") || !strings.Contains(view, "fix the parser bug") {
		t.Fatalf("filtered view wrong:\n%s", view)
	}
	// Rendered rows never exceed the terminal width even with match bold.
	for i, ln := range strings.Split(m.View(), "\n") {
		if got := vw(ln); got > m.width {
			t.Fatalf("line %d width = %d, want <= %d: %q", i, got, m.width, stripANSI(ln))
		}
	}
	// The selected rows carrying highlight fill the full width.
	for _, ln := range strings.Split(m.View(), "\n") {
		if strings.Contains(ln, "fix the parser bug") && vw(ln) != m.width {
			t.Fatalf("highlighted row width = %d, want %d: %q", vw(ln), m.width, stripANSI(ln))
		}
	}
	// No match shows the centred message.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	m = nm.(model)
	m.commentsPage.filter = ""
	m.commentsPage.filterCursor = 0
	m = typeRunes(m, "zzz")
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if len(m.commentsVisible()) != 0 {
		t.Fatalf("zzz should match nothing")
	}
	view = stripANSI(m.View())
	if !strings.Contains(view, `no comments match "zzz"`) {
		t.Fatalf("no-match message missing:\n%s", view)
	}
	// Esc clears the kept filter (first Esc) and returns (second Esc).
	m.commentsPage.cursor = 0
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.cur != pageComments || m.commentFilterActive() || len(m.commentsVisible()) != 3 {
		t.Fatalf("first esc should clear filter: cur=%v filter=%q rows=%d", m.cur, m.commentsPage.filter, len(m.commentsVisible()))
	}
}

func TestCommentsOverviewFilterByAuthorAndPath(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 20
	m.comments = map[string]map[string]Comment{}
	addTestComment(t, &m, "a.txt", 2, "hello")
	// Author filter matches RootAuthor case-insensitively.
	row := commentRow{path: "a.txt", c: Comment{Author: "Claude", Messages: []Message{{Body: "hello"}}}}
	if !commentRowMatches(row, "CLAUDE") {
		t.Fatal("author match failed")
	}
	if commentRowMatches(row, "missing") {
		t.Fatal("unexpected match")
	}
	row2 := commentRow{path: "pkg/x.go", c: Comment{New: 4, Messages: []Message{{Body: "body"}}}}
	if !commentRowMatches(row2, "x.go") || commentRowLabel(row2) != "pkg/x.go:4" {
		t.Fatalf("path match/label = %v %q", commentRowMatches(row2, "x.go"), commentRowLabel(row2))
	}
	if commentRowLabel(commentRow{path: "old.txt", c: Comment{Old: 3}}) != "old.txt:3" {
		t.Fatal("old-side label should use old line")
	}
}

func TestCommentsOverviewResolveAndDelete(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 20
	m.comments = map[string]map[string]Comment{}
	c1 := addTestComment(t, &m, "a.txt", 2, "first")
	c2 := addTestComment(t, &m, "b.txt", 1, "second")
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'C'}})
	m = nm.(model)
	// x toggles resolved.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	m = nm.(model)
	if !m.comments["a.txt"][c1.ID].Resolved {
		t.Fatal("x should resolve the selected comment")
	}
	if m.commentRowStatus(commentRow{path: "a.txt", c: m.comments["a.txt"][c1.ID]}) != "resolved" {
		t.Fatal("status after resolve should be resolved")
	}
	// Pressing x again reopens.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	m = nm.(model)
	if m.comments["a.txt"][c1.ID].Resolved {
		t.Fatal("second x should reopen")
	}
	// Move to the second row and arm delete: first d only arms.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	m = nm.(model)
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = nm.(model)
	if cmd != nil || m.pendingConfirm != confirmDeleteComment {
		t.Fatalf("first d should arm confirmation: cmd=%v pending=%v", cmd != nil, m.pendingConfirm)
	}
	if _, ok := m.comments["b.txt"][c2.ID]; !ok {
		t.Fatal("comment deleted before confirmation")
	}
	// Any other key cancels.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'z'}})
	m = nm.(model)
	if m.pendingConfirm != confirmNone || m.notice == "" {
		t.Fatalf("other key should cancel: pending=%v notice=%q", m.pendingConfirm, m.notice)
	}
	// Arm again and confirm with d.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = nm.(model)
	if _, ok := m.comments["b.txt"][c2.ID]; ok {
		t.Fatal("confirmed delete should remove the comment")
	}
	if m.cur != pageComments {
		t.Fatalf("delete should stay on overview, cur=%v", m.cur)
	}
	if len(m.commentsVisible()) != 1 {
		t.Fatalf("rows after delete = %d", len(m.commentsVisible()))
	}
}

func TestCommentsOverviewJumpToDiffLine(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 30
	m.cur = pageTree
	// Put a comment on a.txt's new-side line 2 (TWO line in the diff).
	m.comments = map[string]map[string]Comment{}
	c := Comment{
		ID: "cjump", Path: "a.txt", New: 2, Old: 2, Quote: "TWO",
		Author: "ann", Source: comment.SourceHuman,
		Messages: []Message{{Seq: 1, Author: "ann", Source: comment.SourceHuman, Body: "jump target"}},
	}
	m.comments["a.txt"] = map[string]Comment{c.ID: c}
	m.foldedComments = map[string]bool{foldKey("a.txt", c.ID): true}
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'C'}})
	m = nm.(model)
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if cmd == nil {
		t.Fatal("Enter should start the diff load")
	}
	if m.cur != pageDiff || m.diffPath != "a.txt" {
		t.Fatalf("jump did not open a.txt diff: cur=%v path=%q", m.cur, m.diffPath)
	}
	// Deliver the real diff load (through delta/raw fallback).
	m = runCmd(m, cmd)
	if m.cur != pageDiff || m.diffPath != "a.txt" {
		t.Fatalf("after load cur=%v path=%q err=%q", m.cur, m.diffPath, m.diffErr)
	}
	if m.commentsPage.jumpSet {
		t.Fatal("jump flag should be cleared after landing")
	}
	// The cursor should be on a line whose meta is the comment's anchor.
	if m.diffCur < 0 || m.diffCur >= len(m.diffMeta) {
		t.Fatalf("diffCur out of range: %d", m.diffCur)
	}
	mt := m.diffMeta[m.logicalLine(m.diffCur)]
	if mt.new != 2 && mt.old != 2 {
		t.Fatalf("cursor not on anchor line: %+v", mt)
	}
	// The folded comment should be unfolded by the jump.
	if m.foldedComments[foldKey("a.txt", c.ID)] {
		t.Fatal("jump should unfold the comment")
	}
}

func TestCommentsOverviewJumpMissingFileNotice(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 30
	m.comments = map[string]map[string]Comment{}
	addTestComment(t, &m, "gone.txt", 1, "stale")
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'C'}})
	m = nm.(model)
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if cmd != nil || m.cur != pageComments {
		t.Fatalf("missing file jump should stay on overview: cmd=%v cur=%v", cmd != nil, m.cur)
	}
	if !strings.Contains(m.notice, "not in the change set") {
		t.Fatalf("notice = %q", m.notice)
	}
}

func TestCommentsOverviewMouse(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 20
	m.comments = map[string]map[string]Comment{}
	addTestComment(t, &m, "a.txt", 2, "one")
	addTestComment(t, &m, "b.txt", 1, "two")
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'C'}})
	m = nm.(model)
	// Click the first body row (screen line 2 = body row 0).
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 2, Y: 2})
	m = nm.(model)
	if m.commentsPage.cursor != 0 {
		t.Fatalf("click row 0 cursor = %d", m.commentsPage.cursor)
	}
	// Wheel scrolls without moving the cursor.
	m.commentsPage.offset = 0
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelDown, X: 2, Y: 4})
	m = nm.(model)
	if m.commentsPage.cursor != 0 {
		t.Fatalf("wheel moved cursor to %d", m.commentsPage.cursor)
	}
	// Motion hover updates hoverRow.
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionMotion, X: 2, Y: 3})
	m = nm.(model)
	if m.hoverRow != 2 {
		t.Fatalf("hoverRow = %d, want 2", m.hoverRow)
	}
}

func TestCommentsOverviewExportAndSendUseSharedPath(t *testing.T) {
	m := claudeTestModel(t)
	m.width, m.height = 100, 30
	m.cur = pageTree
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'C'}})
	m = nm.(model)
	if m.cur != pageComments {
		t.Fatalf("cur = %v", m.cur)
	}
	// y exports via the shared path and sets the exported text.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'y'}})
	m = nm.(model)
	if !strings.Contains(m.exported, "fix this") {
		t.Fatalf("exported = %q", m.exported)
	}
	// Y opens the Claude session picker with prevPage pointing at the overview.
	m.claudePage.discover = func(string) []claude.Session { return nil }
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'Y'}})
	m = nm.(model)
	if m.cur != pageClaude {
		t.Fatalf("Y should open claude picker, cur=%v", m.cur)
	}
	if m.prevPage != pageComments {
		t.Fatalf("prevPage = %v, want comments", m.prevPage)
	}
}

func TestCommentsOverviewLongRowsStayWithinWidth(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 40, 20
	m.showAll = true
	m.comments = map[string]map[string]Comment{}
	longPath := "some/deeply/nested/directory/with/a/very/long/file_name_that_overflows.txt"
	longBody := strings.Repeat("word ", 40)
	c := Comment{ID: "clong", Path: "a.txt", New: 2, Author: "a-very-long-author-name", Source: comment.SourceHuman,
		Messages: []Message{{Seq: 1, Author: "a-very-long-author-name", Body: longBody}}}
	m.comments["a.txt"] = map[string]Comment{c.ID: c}
	c2 := Comment{ID: "clong2", Path: longPath, New: 9, Author: "ann", Source: comment.SourceHuman,
		Messages: []Message{{Seq: 1, Author: "ann", Body: "short"}}}
	m.comments[longPath] = map[string]Comment{c2.ID: c2}
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'C'}})
	m = nm.(model)
	for i, ln := range strings.Split(m.View(), "\n") {
		if got := vw(ln); got > m.width {
			t.Fatalf("line %d width = %d > %d: %q", i, got, m.width, stripANSI(ln))
		}
	}
}

func TestCommentsOverviewClickBlursFilterInput(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 20
	m.comments = map[string]map[string]Comment{}
	addTestComment(t, &m, "a.txt", 2, "fix me")
	addTestComment(t, &m, "b.txt", 1, "other")
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'C'}})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	m = nm.(model)
	if !m.commentsPage.filterMode {
		t.Fatal("filter mode should be active")
	}
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 2, Y: 2})
	m = nm.(model)
	if m.commentsPage.filterMode {
		t.Fatal("click should blur the filter input")
	}
	// A subsequent x resolves instead of typing into the filter.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	m = nm.(model)
	if strings.Contains(m.commentsPage.filter, "x") {
		t.Fatalf("x typed into filter: %q", m.commentsPage.filter)
	}
	if !m.comments["a.txt"][m.commentsVisible()[0].c.ID].Resolved {
		t.Fatal("x after blur should toggle resolved")
	}
}

func TestCommentsOverviewDeleteClampsCursor(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 20
	m.comments = map[string]map[string]Comment{}
	addTestComment(t, &m, "a.txt", 2, "one")
	addTestComment(t, &m, "b.txt", 1, "two")
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'C'}})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'G'}})
	m = nm.(model)
	if m.commentsPage.cursor != 1 {
		t.Fatalf("cursor = %d, want 1", m.commentsPage.cursor)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = nm.(model)
	if len(m.commentsVisible()) != 1 {
		t.Fatalf("rows = %d", len(m.commentsVisible()))
	}
	if m.commentsPage.cursor != 0 {
		t.Fatalf("cursor after deleting last row = %d, want 0", m.commentsPage.cursor)
	}
	if tail := stripANSI(m.pageSpec().Tail(m)); !strings.Contains(tail, "1/1") {
		t.Fatalf("tail = %q", tail)
	}
}

func TestCommentsOverviewJumpOldSideAnchorPrefersOldLine(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 30
	m.comments = map[string]map[string]Comment{}
	// Old-only anchor on deleted line 2 (no new-side anchor): the jump must
	// land on an old-side line 2, not a new-side line 2.
	c := Comment{ID: "cold", Path: "a.txt", Old: 2, New: 0, Author: "ann", Source: comment.SourceHuman,
		Messages: []Message{{Seq: 1, Author: "ann", Source: comment.SourceHuman, Body: "old side"}}}
	m.comments["a.txt"] = map[string]Comment{c.ID: c}
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'C'}})
	m = nm.(model)
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	m = runCmd(m, cmd)
	if m.cur != pageDiff {
		t.Fatalf("cur = %v", m.cur)
	}
	mt := m.diffMeta[m.logicalLine(m.diffCur)]
	if mt.new != 0 || mt.old != 2 {
		t.Fatalf("cursor meta = %+v, want old 2 only", mt)
	}
}

func TestCommentsOverviewJumpUnfoldsResolvedTargetOnly(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 30
	m.comments = map[string]map[string]Comment{}
	cTarget := Comment{ID: "ctarget", Path: "a.txt", New: 2, Old: 2, Quote: "TWO", Resolved: true, Author: "ann", Source: comment.SourceHuman,
		Messages: []Message{{Seq: 1, Author: "ann", Source: comment.SourceHuman, Body: "target"}}}
	// The other comment is resolved too, so it defaults to folded unless the
	// jump explicitly unfolds it; it must stay folded.
	cOther := Comment{ID: "cother", Path: "a.txt", New: 3, Old: 3, Quote: "three", Resolved: true, Author: "ann", Source: comment.SourceHuman,
		Messages: []Message{{Seq: 1, Author: "ann", Source: comment.SourceHuman, Body: "other"}}}
	m.comments["a.txt"] = map[string]Comment{cTarget.ID: cTarget, cOther.ID: cOther}
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'C'}})
	m = nm.(model)
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	m = runCmd(m, cmd)
	if m.commentFolded(m.comments["a.txt"][cTarget.ID]) {
		t.Fatal("resolved target should be unfolded after jump")
	}
	if !m.commentFolded(m.comments["a.txt"][cOther.ID]) {
		t.Fatal("other resolved comment should stay folded")
	}
}

func TestCommentsOverviewJumpHiddenTreeFile(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 30
	// Filter the tree so b.txt is not a visible row.
	m.filter = "a.txt"
	m.rebuild()
	m.comments = map[string]map[string]Comment{}
	c := Comment{ID: "chidden", Path: "b.txt", New: 1, Quote: "beta changed", Author: "ann", Source: comment.SourceHuman,
		Messages: []Message{{Seq: 1, Author: "ann", Source: comment.SourceHuman, Body: "hidden file"}}}
	m.comments["b.txt"] = map[string]Comment{c.ID: c}
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'C'}})
	m = nm.(model)
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if cmd == nil || m.cur != pageDiff || m.diffPath != "b.txt" {
		t.Fatalf("hidden tree file should still jump: cmd=%v cur=%v path=%q notice=%q", cmd != nil, m.cur, m.diffPath, m.notice)
	}
	m = runCmd(m, cmd)
	if m.cur != pageDiff || m.diffPath != "b.txt" {
		t.Fatalf("after load cur=%v path=%q", m.cur, m.diffPath)
	}
}

func TestCommentsOverviewStaleJumpClearedOnErrorAndOtherFile(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 30
	m.cur = pageTree
	m.commentsPage = commentsState{jumpPath: "a.txt", jumpLine: 2, jumpOld: 2, jumpID: "cx", jumpSet: true}
	// A failed load for the jump target clears the pending jump.
	nm, _ := m.Update(diffLoadedMsg{path: "a.txt", gen: m.diffGen, scope: m.rangeKey(), err: errString("boom")})
	m = nm.(model)
	if m.commentsPage.jumpSet {
		t.Fatal("failed diff load should clear the pending jump")
	}
	// Opening a different file drops a pending jump for another path.
	m.commentsPage = commentsState{jumpPath: "a.txt", jumpLine: 2, jumpSet: true}
	if cmd := m.openDiff(&diff.TreeNode{Name: "b.txt", Path: "b.txt", File: m.fileAt("b.txt")}); cmd == nil {
		t.Fatal("openDiff should return a load command")
	}
	if m.commentsPage.jumpSet {
		t.Fatal("opening another file should clear the stale jump")
	}
}

func TestCommentsOverviewStateFilter(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 20
	m.comments = map[string]map[string]Comment{}
	addTestComment(t, &m, "a.txt", 2, "open thread")
	c2 := addTestComment(t, &m, "b.txt", 1, "resolved thread")
	c3 := addTestComment(t, &m, "c.txt", 1, "outdated thread")
	// b.txt is resolved; c.txt is marked outdated in the model's outdated map.
	c2.Resolved = true
	c2.ResolvedBy = "ann"
	if _, err := m.store.SetResolved(c2.ID, true, m.actor); err != nil {
		t.Fatal(err)
	}
	m.comments["b.txt"][c2.ID] = c2
	m.outdatedComments = map[string]map[string]bool{"c.txt": {c3.ID: true}}
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'C'}})
	m = nm.(model)
	if len(m.commentsVisible()) != 3 {
		t.Fatalf("initial rows = %d", len(m.commentsVisible()))
	}

	// s cycles all -> open -> resolved -> outdated -> unresolved -> all.
	// c3 is both resolved and outdated; commentRowStatus reports outdated
	// first, so resolved mode yields only c2 (1 row), outdated mode yields
	// c3 (1 row) and unresolved yields c1 + c3 (2 rows).
	open := []int{1, 1, 1, 2, 3}
	steps := []commentsStateFilter{commentsFilterOpen, commentsFilterResolved, commentsFilterOutdated, commentsFilterUnresolved, commentsFilterAll}
	for i, want := range steps {
		nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
		m = nm.(model)
		if m.commentsPage.stateFilter != want {
			t.Fatalf("step %d: state filter = %v, want %v", i, m.commentsPage.stateFilter, want)
		}
		if got := len(m.commentsVisible()); got != open[i] {
			t.Fatalf("step %d (%v): rows = %d, want %d", i, want, got, open[i])
		}
		title := stripANSI(m.pageSpec().Title(m))
		if want == commentsFilterAll {
			if strings.Contains(title, "only") {
				t.Fatalf("all filter title should not say only: %q", title)
			}
			if b := m.pageSpec().Badge(m); strings.Contains(b, "state:") {
				t.Fatalf("all filter badge should be empty: %q", b)
			}
		} else {
			if !strings.Contains(title, want.label()+" only") {
				t.Fatalf("title = %q, want %q only", title, want.label())
			}
			if b := m.pageSpec().Badge(m); b != "state: "+want.label() {
				t.Fatalf("badge = %q, want state: %s", b, want.label())
			}
		}
	}
	// S cycles backwards from all to unresolved.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'S'}})
	m = nm.(model)
	if m.commentsPage.stateFilter != commentsFilterUnresolved || len(m.commentsVisible()) != 2 {
		t.Fatalf("S from all: filter=%v rows=%d", m.commentsPage.stateFilter, len(m.commentsVisible()))
	}
	// unresolved rows are open + outdated (not resolved).
	for _, row := range m.commentsVisible() {
		if st := m.commentRowStatus(row); st == "resolved" {
			t.Fatalf("unresolved filter returned a resolved row: %+v", row)
		}
	}
}

func TestCommentsOverviewStateAndTextFilterCombine(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 20
	m.comments = map[string]map[string]Comment{}
	addTestComment(t, &m, "a.txt", 2, "fix parser")
	addTestComment(t, &m, "b.txt", 1, "fix renderer")
	c3 := addTestComment(t, &m, "c.txt", 1, "fix renderer old")
	c3.Resolved = true
	m.comments["c.txt"][c3.ID] = c3
	m.outdatedComments = map[string]map[string]bool{"c.txt": {c3.ID: true}}
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'C'}})
	m = nm.(model)
	// state = unresolved -> a.txt (open) + b.txt (open), c.txt outdated? c3 is
	// both resolved and outdated: outdated wins in commentRowStatus, so it is
	// unresolved too.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'S'}})
	m = nm.(model)
	if len(m.commentsVisible()) != 3 {
		t.Fatalf("unresolved rows = %d", len(m.commentsVisible()))
	}
	// Add a text filter that keeps only the renderer rows: combined AND.
	m.commentsPage.filter = "renderer"
	vis := m.commentsVisible()
	if len(vis) != 2 {
		t.Fatalf("combined rows = %d: %+v", len(vis), vis)
	}
	for _, row := range vis {
		if row.path == "a.txt" {
			t.Fatalf("text filter not applied: %+v", row)
		}
	}
	// Badge combines both conditions with " · ".
	m.commentsPage.filterMode = false
	if b := m.pageSpec().Badge(m); b != "filter renderer · state: unresolved" {
		t.Fatalf("badge = %q", b)
	}
	// Title shows the of-count and the state suffix.
	title := stripANSI(m.pageSpec().Title(m))
	if !strings.Contains(title, "2 of 3") || !strings.Contains(title, "unresolved only") {
		t.Fatalf("title = %q", title)
	}
	// No match message names both conditions.
	m.commentsPage.filter = "zzz"
	m.commentsPage.cursor = 0
	view := stripANSI(m.View())
	if !strings.Contains(view, `no comments match "zzz" (state: unresolved)`) {
		t.Fatalf("no-match view missing combined condition:\n%s", view)
	}
	// State-only no match names the state alone.
	m.commentsPage.filter = ""
	m.commentsPage.stateFilter = commentsFilterResolved
	m.comments = map[string]map[string]Comment{"a.txt": m.comments["a.txt"]}
	view = stripANSI(m.View())
	if !strings.Contains(view, "no comments match (state: resolved)") {
		t.Fatalf("state-only no-match view:\n%s", view)
	}
}

func TestCommentsOverviewStateFilterEscLadder(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 20
	m.comments = map[string]map[string]Comment{}
	addTestComment(t, &m, "a.txt", 2, "only open")
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'C'}})
	m = nm.(model)
	// state=open + query, then Esc twice: first clears the query (state kept),
	// second clears the state filter (stays on the page), third returns.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	m = nm.(model)
	m.commentsPage.filter = "open"
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.cur != pageComments || m.commentFilterActive() || m.commentsPage.stateFilter != commentsFilterOpen {
		t.Fatalf("first esc: cur=%v filter=%q state=%v", m.cur, m.commentsPage.filter, m.commentsPage.stateFilter)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.cur != pageComments || m.commentsStateFiltered() {
		t.Fatalf("second esc: cur=%v state=%v", m.cur, m.commentsPage.stateFilter)
	}
	if len(m.commentsVisible()) != 1 {
		t.Fatalf("rows after clearing state filter = %d", len(m.commentsVisible()))
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.cur != pageTree {
		t.Fatalf("third esc should return to tree, cur=%v", m.cur)
	}
}

func TestCommentsOverviewStateFilterDoesNotMutateComments(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 20
	m.comments = map[string]map[string]Comment{}
	c1 := addTestComment(t, &m, "a.txt", 2, "keep open")
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'C'}})
	m = nm.(model)
	// Cycle through every state filter; the comment stays open and unchanged.
	for i := 0; i < len(commentsStateFilters); i++ {
		nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
		m = nm.(model)
	}
	if m.commentsVisible()[0].c.ID != c1.ID || m.comments["a.txt"][c1.ID].Resolved {
		t.Fatalf("filtering mutated the comment: %+v", m.comments["a.txt"][c1.ID])
	}
}

func TestCommentsOverviewStateFilterSurvivesJumpAndClearSyncs(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 30
	m.comments = map[string]map[string]Comment{}
	addTestComment(t, &m, "a.txt", 2, "jump me")
	addTestComment(t, &m, "b.txt", 1, "resolved one")
	// Resolve the b.txt one in the store+map so state filter resolved sees it.
	for id, c := range m.comments["b.txt"] {
		c.Resolved = true
		m.comments["b.txt"][id] = c
		if _, err := m.store.SetResolved(id, true, m.actor); err != nil {
			t.Fatal(err)
		}
	}
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'C'}})
	m = nm.(model)
	// state = resolved, jump via Enter to the resolved comment; the jump state
	// must keep the resolved filter so returning shows the filtered list.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	m = nm.(model)
	if m.commentsPage.stateFilter != commentsFilterResolved {
		t.Fatalf("state filter = %v", m.commentsPage.stateFilter)
	}
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if cmd == nil || m.cur != pageDiff {
		t.Fatalf("Enter jump: cur=%v cmd=%v", m.cur, cmd != nil)
	}
	if m.commentsPage.stateFilter != commentsFilterResolved {
		t.Fatalf("jump dropped the state filter: %v", m.commentsPage.stateFilter)
	}
	// State-only no-match hint reads "Esc clear state filter".
	m.cur = pageComments
	m.commentsPage.filter = ""
	m.commentsPage.stateFilter = commentsFilterOutdated
	m.commentsPage.jumpSet = false
	view := stripANSI(m.View())
	if !strings.Contains(view, "Esc clear state filter") {
		t.Fatalf("state-only no-match hint wrong:\n%s", view)
	}
	// Clearing the state filter resyncs the viewport.
	m.commentsPage.offset = 99
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.commentsStateFiltered() {
		t.Fatal("Esc should clear the state filter")
	}
	if m.commentsPage.offset > len(m.commentsVisible()) {
		t.Fatalf("offset not resynced after clear: %d", m.commentsPage.offset)
	}
}

func TestCommentsOverviewSortCycleAndOrder(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 20
	m.comments = map[string]map[string]Comment{}
	cOpen := addTestComment(t, &m, "a.txt", 2, "open early")
	cRes := addTestComment(t, &m, "b.txt", 1, "resolved latest")
	cOut := addTestComment(t, &m, "c.txt", 1, "outdated middle")
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'C'}})
	m = nm.(model)
	// The overview rereads comments from the store, so set the sort-relevant
	// state on the model's live copies: b resolved + updated latest, c
	// outdated + updated in between, a unchanged (oldest).
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	edit := func(path, id string, fn func(*Comment)) {
		c := m.comments[path][id]
		fn(&c)
		m.comments[path][id] = c
	}
	edit("a.txt", cOpen.ID, func(c *Comment) { c.CreatedAt, c.UpdatedAt = base, base })
	edit("b.txt", cRes.ID, func(c *Comment) {
		c.Resolved = true
		c.CreatedAt, c.UpdatedAt = base.Add(2*time.Hour), base.Add(3*time.Hour)
	})
	edit("c.txt", cOut.ID, func(c *Comment) {
		c.CreatedAt, c.UpdatedAt = base.Add(3*time.Hour), base.Add(1*time.Hour)
	})
	m.outdatedComments = map[string]map[string]bool{"c.txt": {cOut.ID: true}}

	// Default path order.
	if got := m.commentRows(); got[0].path != "a.txt" || got[1].path != "b.txt" || got[2].path != "c.txt" {
		t.Fatalf("path order = %+v", got)
	}
	if commentsSortHint(m).skip != true {
		t.Fatal("default sort should skip the footer hint")
	}
	// o -> status: open (a) < outdated (c) < resolved (b).
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'o'}})
	m = nm.(model)
	if m.commentsPage.sort != commentsSortStatus {
		t.Fatalf("sort after o = %v", m.commentsPage.sort)
	}
	rows := m.commentRows()
	if rows[0].path != "a.txt" || rows[1].path != "c.txt" || rows[2].path != "b.txt" {
		t.Fatalf("status order = %+v", rows)
	}
	if h := commentsSortHint(m); h.skip || h.desc != "sort: status" {
		t.Fatalf("status hint = %+v", h)
	}
	if view := stripANSI(m.View()); !strings.Contains(view, "sort: status") {
		t.Fatalf("sort hint missing from footer:\n%s", view)
	}
	// o -> updated: b (latest) first, then c, then a.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'o'}})
	m = nm.(model)
	rows = m.commentRows()
	if rows[0].path != "b.txt" || rows[1].path != "c.txt" || rows[2].path != "a.txt" {
		t.Fatalf("updated order = %+v", rows)
	}
	// O -> back to status, O -> back to path.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'O'}})
	m = nm.(model)
	if m.commentsPage.sort != commentsSortStatus {
		t.Fatalf("O from updated = %v", m.commentsPage.sort)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'O'}})
	m = nm.(model)
	if m.commentsPage.sort != commentsSortPath {
		t.Fatalf("O from status = %v", m.commentsPage.sort)
	}
	if commentsSortHint(m).skip != true {
		t.Fatal("path sort should hide the footer hint again")
	}
}

func TestCommentsOverviewSortKeepsCursorAndFilters(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 20
	m.comments = map[string]map[string]Comment{}
	c1 := addTestComment(t, &m, "a.txt", 2, "open one")
	c2 := addTestComment(t, &m, "b.txt", 1, "open two")
	c3 := addTestComment(t, &m, "c.txt", 1, "resolved one")
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'C'}})
	m = nm.(model)
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	edit := func(path, id string, fn func(*Comment)) {
		c := m.comments[path][id]
		fn(&c)
		m.comments[path][id] = c
	}
	edit("a.txt", c1.ID, func(c *Comment) { c.CreatedAt, c.UpdatedAt = base, base })
	edit("b.txt", c2.ID, func(c *Comment) { c.CreatedAt, c.UpdatedAt = base.Add(2*time.Hour), base.Add(2*time.Hour) })
	edit("c.txt", c3.ID, func(c *Comment) {
		c.Resolved = true
		c.CreatedAt, c.UpdatedAt = base.Add(3*time.Hour), base.Add(5*time.Hour)
	})
	// Select a.txt (cursor 0), cycle to updated: a.txt moves to the last
	// index (c, b, a) and the cursor follows it.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'o'}})
	m = nm.(model) // status
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'o'}})
	m = nm.(model) // updated
	sel, ok := m.commentsSelectedRow()
	if !ok || sel.path != "a.txt" {
		t.Fatalf("cursor did not follow a.txt: %+v", sel)
	}
	if m.commentsPage.cursor != 2 {
		t.Fatalf("cursor index after updated sort = %d, want 2", m.commentsPage.cursor)
	}
	// Filters keep the same visible set across sorts.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	m = nm.(model) // open filter
	before := len(m.commentsVisible())
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'o'}})
	m = nm.(model) // unresolved sort (next in the cycle after updated)
	if m.commentsPage.sort != commentsSortUnresolved {
		t.Fatalf("sort after o = %v, want unresolved", m.commentsPage.sort)
	}
	if got := len(m.commentsVisible()); got != before || got != 2 {
		t.Fatalf("filtered rows changed across sort: %d -> %d (want 2)", before, got)
	}
	for _, row := range m.commentsVisible() {
		if m.commentRowStatus(row) != "open" {
			t.Fatalf("sort changed the filtered set: %+v", row)
		}
	}
}

// Zero UpdatedAt sorts as the oldest under the updated sort.
func TestCommentsOverviewSortUpdatedZeroIsOldest(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 20
	m.comments = map[string]map[string]Comment{}
	c1 := addTestComment(t, &m, "a.txt", 1, "zero updated")
	c1.UpdatedAt = time.Time{}
	m.comments["a.txt"][c1.ID] = c1
	c2 := addTestComment(t, &m, "b.txt", 1, "recent updated")
	c2.UpdatedAt = c2.CreatedAt.Add(time.Hour)
	m.comments["b.txt"][c2.ID] = c2
	m.commentsPage.sort = commentsSortUpdated
	rows := m.commentRows()
	if rows[0].path != "b.txt" || rows[1].path != "a.txt" {
		t.Fatalf("zero UpdatedAt should sort last: %+v", rows)
	}
}

func TestCommentsOverviewSortSurvivesJump(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 30
	m.comments = map[string]map[string]Comment{}
	addTestComment(t, &m, "a.txt", 2, "jump me")
	addTestComment(t, &m, "b.txt", 1, "other")
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'C'}})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'o'}})
	m = nm.(model)
	if m.commentsPage.sort != commentsSortStatus {
		t.Fatalf("sort = %v", m.commentsPage.sort)
	}
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if cmd == nil || m.cur != pageDiff {
		t.Fatalf("jump: cur=%v cmd=%v", m.cur, cmd != nil)
	}
	if m.commentsPage.sort != commentsSortStatus {
		t.Fatalf("jump dropped the sort mode: %v", m.commentsPage.sort)
	}
	// Footer hint still reflects the kept sort once back on the overview.
	m.cur = pageComments
	if h := commentsSortHint(m); h.skip || h.desc != "sort: status" {
		t.Fatalf("sort hint after jump = %+v", h)
	}
}

func TestCommentsOverviewJumpReturnsToOverview(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 30
	m.comments = map[string]map[string]Comment{}
	addTestComment(t, &m, "a.txt", 2, "jump target one")
	addTestComment(t, &m, "b.txt", 1, "jump target two")
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'C'}})
	m = nm.(model)
	// Set a non-default state filter and sort, move to row 1, then jump.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'o'}})
	m = nm.(model) // status
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	m = nm.(model)
	sel, _ := m.commentsSelectedRow()
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if cmd == nil || m.cur != pageDiff {
		t.Fatalf("jump failed: cur=%v cmd=%v", m.cur, cmd != nil)
	}
	if !m.diffFromOverview {
		t.Fatal("jump should mark diffFromOverview")
	}
	// Esc returns to the overview, keeping the sort and the selected comment.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.cur != pageComments {
		t.Fatalf("Esc after jump: cur=%v, want pageComments", m.cur)
	}
	if m.diffFromOverview {
		t.Fatal("return should clear diffFromOverview")
	}
	if m.commentsPage.sort != commentsSortStatus {
		t.Fatalf("sort lost after return: %v", m.commentsPage.sort)
	}
	after, ok := m.commentsSelectedRow()
	if !ok || after.c.ID != sel.c.ID || after.path != sel.path {
		t.Fatalf("selection after return = %+v, want %+v", after, sel)
	}
}

func TestCommentsOverviewJumpNextFileStillReturnsToOverview(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 30
	m.comments = map[string]map[string]Comment{}
	addTestComment(t, &m, "a.txt", 2, "one")
	addTestComment(t, &m, "b.txt", 1, "two")
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'C'}})
	m = nm.(model)
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if cmd == nil || m.cur != pageDiff {
		t.Fatalf("jump failed")
	}
	m = runCmd(m, cmd)
	// J moves to the next file while keeping the overview origin.
	nm, cmd2 := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'J'}})
	m = nm.(model)
	if m.cur != pageDiff {
		t.Fatalf("J left diff: cur=%v", m.cur)
	}
	if cmd2 != nil {
		m = runCmd(m, cmd2)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.cur != pageComments {
		t.Fatalf("Esc after J: cur=%v, want pageComments", m.cur)
	}
}

func TestTreeOpenDiffStillReturnsToTree(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 30
	m.comments = map[string]map[string]Comment{}
	addTestComment(t, &m, "a.txt", 2, "one")
	// Open the diff from the tree: the next Esc must go back to the tree.
	m.cur = pageTree
	m.diffFromOverview = false
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if cmd == nil || m.cur != pageDiff {
		t.Fatalf("tree open failed: cur=%v cmd=%v", m.cur, cmd != nil)
	}
	if m.diffFromOverview {
		t.Fatal("tree-open diff must not set diffFromOverview")
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.cur != pageTree {
		t.Fatalf("Esc from tree-open diff: cur=%v, want pageTree", m.cur)
	}
}

// Returning to the overview re-finds the jumped comment by path+id against the
// rows visible then, so an external change while the diff was open cannot
// leave the cursor on a different row.
func TestCommentsOverviewJumpReturnRelocatesSelection(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 30
	m.comments = map[string]map[string]Comment{}
	addTestComment(t, &m, "a.txt", 2, "first")
	c2 := addTestComment(t, &m, "b.txt", 1, "second")
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'C'}})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	m = nm.(model) // select b.txt
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if cmd == nil {
		t.Fatal("jump failed")
	}
	// While on the diff, a new comment sorted before b.txt is added.
	m.comments["0.txt"] = map[string]Comment{"newone": {
		ID: "newone", Path: "0.txt", New: 1, Quote: "x", Author: "ann",
		Source: comment.SourceHuman, Messages: []Message{{Seq: 1, Body: "external"}},
	}}
	m.diffFromOverview = true
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.cur != pageComments {
		t.Fatalf("return cur = %v", m.cur)
	}
	sel, ok := m.commentsSelectedRow()
	if !ok || sel.c.ID != c2.ID || sel.path != "b.txt" {
		t.Fatalf("returned selection = %+v, want b.txt/%s", sel, c2.ID)
	}
}

// The tree cursor follows the viewed file even when the diff returns to the
// comments overview first.
func TestCommentsOverviewJumpReturnSyncsTreeCursor(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 30
	m.comments = map[string]map[string]Comment{}
	addTestComment(t, &m, "b.txt", 1, "on b")
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'C'}})
	m = nm.(model)
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if cmd == nil {
		t.Fatal("jump failed")
	}
	m = runCmd(m, cmd)
	for i, r := range m.rows {
		if r.Node != nil && !r.Node.IsDir && r.Node.Path == "b.txt" {
			m.cursor = i
		}
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.cur != pageComments {
		t.Fatalf("return cur = %v", m.cur)
	}
	if n := m.currentNode(); n == nil || n.Path != "b.txt" {
		t.Fatalf("tree cursor after overview return = %+v, want b.txt", n)
	}
}

func TestCommentsOverviewJumpClaudePickerReturnsToOverview(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 30
	m.comments = map[string]map[string]Comment{}
	addTestComment(t, &m, "a.txt", 2, "open")
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'C'}})
	m = nm.(model)
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if cmd == nil {
		t.Fatal("jump failed")
	}
	// Y opens the Claude picker from the jumped diff; closing it returns to
	// the overview (the diff opener), not the diff.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'Y'}})
	m = nm.(model)
	if m.cur != pageClaude {
		t.Skipf("claude picker not opened (no sessions/stub): cur=%v", m.cur)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.cur != pageComments {
		t.Fatalf("picker close cur = %v, want pageComments", m.cur)
	}
	if m.diffFromOverview {
		t.Fatal("diffFromOverview should be cleared when leaving via the picker")
	}
}

// TestCommentsOverviewSortTriageKeys checks the unresolved / open / outdated /
// replies sort modes added to the cycle, the O reverse cycle and the cursor
// follow across them.
func TestCommentsOverviewSortTriageKeys(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 20
	m.comments = map[string]map[string]Comment{}
	// a.txt resolved, b.txt outdated, c.txt open (2 messages), d.txt open
	// (3 messages) — path order a,b,c,d; open sorts c,d ahead of a,b.
	res := addTestComment(t, &m, "a.txt", 1, "resolved one")
	out := addTestComment(t, &m, "b.txt", 1, "outdated one")
	open1 := addTestComment(t, &m, "c.txt", 2, "open one message")
	open3 := addTestComment(t, &m, "d.txt", 1, "open three messages")
	_, _ = open1, open3
	// Open the comments overview page so o/O reach the sort cycle; the
	// overview rereads comments from the store, so apply the sort-relevant
	// state on the model's live copies afterwards.
	if nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'C'}}); true {
		m = nm.(model)
	}
	for _, path := range []string{"a.txt", "b.txt", "c.txt", "d.txt"} {
		for id, cc := range m.comments[path] {
			switch path {
			case "a.txt":
				cc.Resolved = true
			case "c.txt":
				cc.Messages = append(cc.Messages, Message{Seq: 2, Body: "r1"})
			case "d.txt":
				cc.Messages = append(cc.Messages, Message{Seq: 2, Body: "r1"}, Message{Seq: 3, Body: "r2"})
			}
			m.comments[path][id] = cc
		}
	}
	m.outdatedComments = map[string]map[string]bool{"b.txt": {out.ID: true}}
	_ = res
	paths := func() string {
		t.Helper()
		var ps []string
		for _, r := range m.commentRows() {
			ps = append(ps, r.path)
		}
		return strings.Join(ps, ",")
	}
	// Default path order.
	if got := paths(); got != "a.txt,b.txt,c.txt,d.txt" {
		t.Fatalf("path order = %s", got)
	}
	// o: status -> updated -> unresolved -> open -> outdated -> replies ->
	// author.
	for _, want := range []commentsSort{
		commentsSortStatus, commentsSortUpdated, commentsSortUnresolved,
		commentsSortOpen, commentsSortOutdated, commentsSortReplies, commentsSortAuthor,
	} {
		nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'o'}})
		m = nm.(model)
		if m.commentsPage.sort != want {
			t.Fatalf("sort after o = %v, want %v", m.commentsPage.sort, want)
		}
		if h := commentsSortHint(m); h.skip || h.desc != "sort: "+want.label() {
			t.Fatalf("hint for %v = %+v", want, h)
		}
		switch want {
		case commentsSortUnresolved:
			// resolved a.txt last; open/outdated before, path tie-break.
			if got := paths(); got != "b.txt,c.txt,d.txt,a.txt" {
				t.Fatalf("unresolved order = %s", got)
			}
		case commentsSortOpen:
			// open c.txt,d.txt jump ahead of resolved/outdated a.txt,b.txt.
			if got := paths(); got != "c.txt,d.txt,a.txt,b.txt" {
				t.Fatalf("open order = %s", got)
			}
		case commentsSortOutdated:
			// outdated b.txt first.
			if got := paths(); got != "b.txt,a.txt,c.txt,d.txt" {
				t.Fatalf("outdated order = %s", got)
			}
		case commentsSortReplies:
			// d.txt (3 messages) first, c.txt (2), then a/b (1 each, path order).
			if got := paths(); got != "d.txt,c.txt,a.txt,b.txt" {
				t.Fatalf("replies order = %s", got)
			}
		}
	}
	// One more o wraps back to path.
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'o'}})
	m = nm.(model)
	if m.commentsPage.sort != commentsSortPath {
		t.Fatalf("sort wrapped to %v, want path", m.commentsPage.sort)
	}
	if commentsSortHint(m).skip != true {
		t.Fatal("path sort should skip the footer hint")
	}
	// O from path goes backwards to author, replies, then outdated, open,
	// unresolved, updated, status, path.
	wantBack := []commentsSort{
		commentsSortAuthor, commentsSortReplies, commentsSortOutdated, commentsSortOpen,
		commentsSortUnresolved, commentsSortUpdated, commentsSortStatus, commentsSortPath,
	}
	for _, want := range wantBack {
		nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'O'}})
		m = nm.(model)
		if m.commentsPage.sort != want {
			t.Fatalf("sort after O = %v, want %v", m.commentsPage.sort, want)
		}
	}
	// Cursor follows the selected comment across the new sorts: select
	// c.txt (path cursor 2), cycle to replies where c.txt moves to index 1.
	m.commentsPage.cursor = 2
	sel, ok := m.commentsSelectedRow()
	if !ok || sel.path != "c.txt" {
		t.Fatalf("setup: cursor did not select c.txt: %+v", sel)
	}
	for i := 0; i < 6; i++ {
		nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'o'}})
		m = nm.(model)
	}
	if m.commentsPage.sort != commentsSortReplies {
		t.Fatalf("sort = %v, want replies", m.commentsPage.sort)
	}
	sel, ok = m.commentsSelectedRow()
	if !ok || sel.path != "c.txt" {
		t.Fatalf("cursor did not follow c.txt into replies: %+v", sel)
	}
	if m.commentsPage.cursor != 1 {
		t.Fatalf("cursor index after replies sort = %d, want 1", m.commentsPage.cursor)
	}
	// State filter + new sort: open filter hides resolved/outdated and shows
	// only open rows even under outdated sort.
	m.commentsPage.stateFilter = commentsFilterOpen
	m.commentsPage.sort = commentsSortOutdated
	if vis := m.commentsVisible(); len(vis) != 2 {
		t.Fatalf("open filter + outdated sort rows = %d, want 2", len(vis))
	}
	for _, row := range m.commentsVisible() {
		if m.commentRowStatus(row) != "open" {
			t.Fatalf("filtered row not open: %+v", row)
		}
	}
}
