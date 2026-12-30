package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/comment"
	"github.com/lonsty/diffwalk/internal/diff"
	"github.com/lonsty/diffwalk/internal/store"
)

func TestReplyKeyAppendsMessageWithHumanAuthor(t *testing.T) {
	repo, _ := newModelRepo(t)
	m := repoCommentModel(t, repo)
	m.actor = store.Actor{Name: "eilianxiao", Source: comment.SourceHuman}
	m.applyDiffLoaded(unifiedLines(), "")
	m.diffCur = 3
	m.setComment(0, 2, "TWO", "root text")
	c, ok := m.commentFor(0, 2)
	if !ok || c.Author != "eilianxiao" || c.Source != comment.SourceHuman {
		t.Fatalf("created comment = %+v", c)
	}
	if len(c.Messages) != 1 || c.Messages[0].Body != "root text" {
		t.Fatalf("root messages = %+v", c.Messages)
	}
	// Press a to open the reply editor, type a reply and save.
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	m = nm.(model)
	if !m.editor.open || m.editor.mode != editorReply || m.editor.replyTo != c.ID {
		t.Fatalf("reply editor not open: %+v", m.editor)
	}
	for _, r := range "fixed" {
		nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = nm.(model)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if m.editor.open {
		t.Fatal("reply editor should close after save")
	}
	updated, ok := m.commentByID("a.txt", c.ID)
	if !ok {
		t.Fatal("comment lost after reply")
	}
	if len(updated.Messages) != 2 || updated.Messages[1].Body != "fixed" || updated.Messages[1].Author != "eilianxiao" || updated.Messages[1].Source != comment.SourceHuman {
		t.Fatalf("after reply = %+v", updated.Messages)
	}
	if updated.RootText() != "root text" {
		t.Fatalf("reply must not replace root: %q", updated.RootText())
	}
	// View still shows both messages.
	view := stripANSI(m.viewDiff())
	if !strings.Contains(view, "root text") || !strings.Contains(view, "fixed") {
		t.Fatalf("card missing thread messages:\n%s", view)
	}
}

func TestReplyEditorEmptyDoesNotAddAndEscapeCancels(t *testing.T) {
	repo, _ := newModelRepo(t)
	m := repoCommentModel(t, repo)
	m.actor = store.Actor{Name: "ann", Source: comment.SourceHuman}
	m.applyDiffLoaded(unifiedLines(), "")
	m.diffCur = 3
	m.setComment(0, 2, "TWO", "root")
	c, _ := m.commentFor(0, 2)

	// Empty reply: enter closes without appending.
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if m.editor.open {
		t.Fatal("empty reply should close the editor")
	}
	if got, _ := m.commentByID("a.txt", c.ID); len(got.Messages) != 1 {
		t.Fatalf("empty reply must not append: %+v", got.Messages)
	}

	// Escape after typing discards.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	m = nm.(model)
	for _, r := range "draft" {
		nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = nm.(model)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if !m.editor.open || !m.editor.confirmDiscard {
		t.Fatalf("first esc on dirty reply should confirm discard: %+v", m.editor)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.editor.open {
		t.Fatal("second esc should close reply editor")
	}
	if got, _ := m.commentByID("a.txt", c.ID); len(got.Messages) != 1 {
		t.Fatalf("cancelled reply appended: %+v", got.Messages)
	}
	// Input isolation: 'q' in reply editor does not quit or trigger shortcuts.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	m = nm.(model)
	for _, r := range "qy/" {
		nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = nm.(model)
	}
	if m.editor.text() != "qy/" || !m.editor.open {
		t.Fatalf("reply editor input isolation broken: %q open=%v", m.editor.text(), m.editor.open)
	}
}

func TestReplyKeyWithoutCommentShowsNotice(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.diffCur = 3
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	m = nm.(model)
	if m.editor.open {
		t.Fatal("reply must not open without a comment")
	}
	if !strings.Contains(m.notice, "no comment") {
		t.Fatalf("notice = %q", m.notice)
	}
}

func TestCLIWriteVisibleInTUIAndTUIWritePreservesIt(t *testing.T) {
	repo, _ := newModelRepo(t)
	m := repoCommentModel(t, repo)
	m.actor = store.Actor{Name: "ann", Source: comment.SourceHuman}
	m.applyDiffLoaded(unifiedLines(), "")
	m.diffCur = 3
	m.setComment(0, 2, "TWO", "root text")
	c, _ := m.commentFor(0, 2)

	// Simulate an agent writing through the CLI against the same database.
	db, err := store.Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.AddReply(c.ID, "agent reply", store.Actor{Name: "Claude", Source: comment.SourceClaude}, true, false); err != nil {
		t.Fatal(err)
	}

	// A TUI write rereads first, then applies the edit without losing the
	// CLI reply or resolved state.
	m.setComment(0, 2, "TWO", "edited in TUI")
	got, ok := m.commentFor(0, 2)
	if !ok {
		t.Fatal("comment lost")
	}
	if got.RootText() != "edited in TUI" {
		t.Fatalf("root = %q", got.RootText())
	}
	if len(got.Messages) != 2 || got.Messages[1].Body != "agent reply" || got.Messages[1].Author != "Claude" {
		t.Fatalf("CLI reply lost by TUI write: %+v", got.Messages)
	}
	if !got.Resolved || got.ResolvedBy != "Claude" || got.ResolvedSource != comment.SourceClaude {
		t.Fatalf("CLI resolve lost by TUI write: %+v", got)
	}
}

func TestCardShowsThreadAuthorsAndResolver(t *testing.T) {
	repo, _ := newModelRepo(t)
	m := repoCommentModel(t, repo)
	m.width, m.height = 100, 30
	m.actor = store.Actor{Name: "ann", Source: comment.SourceHuman}
	m.applyDiffLoaded(unifiedLines(), "")
	m.diffCur = 3
	m.setComment(0, 2, "TWO", "root text")
	c, _ := m.commentFor(0, 2)
	db, err := store.Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.AddReply(c.ID, "agent reply", store.Actor{Name: "Claude", Source: comment.SourceClaude}, false, false)
	m.rereadComments()
	m.rebuildDiffDisplay()
	view := stripANSI(m.viewDiff())
	for _, want := range []string{c.ID, "ann", "root text", "Claude", "agent reply"} {
		if !strings.Contains(view, want) {
			t.Fatalf("card missing %q:\n%s", want, view)
		}
	}
	// The reply is separated by a divider rule carrying its author and time.
	if !strings.Contains(view, "─ Claude") || !strings.Contains(view, "───") {
		t.Fatalf("card missing reply divider:\n%s", view)
	}
	// Resolve via x records the human actor.
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	m = nm.(model)
	got, _ := m.commentByID("a.txt", c.ID)
	if !got.Resolved || got.ResolvedBy != "ann" || got.ResolvedSource != comment.SourceHuman {
		t.Fatalf("resolved by = %+v", got)
	}
}

func TestTUIDefaultActorFromGitConfig(t *testing.T) {
	repo, _ := newModelRepo(t)
	// newModelRepo configures no user.name; the repo has no user.name set
	// either, so the actor falls back without failing.
	m := repoCommentModel(t, repo)
	if m.actor.Name == "" || m.actor.Source != comment.SourceHuman {
		t.Fatalf("actor = %+v", m.actor)
	}
}

func TestDiffReloadRereadsCLICommentUpdates(t *testing.T) {
	repo, _ := newModelRepo(t)
	m := repoCommentModel(t, repo)
	m.actor = store.Actor{Name: "ann", Source: comment.SourceHuman}
	m.applyDiffLoaded(unifiedLines(), "")
	m.diffCur = 3
	m.setComment(0, 2, "TWO", "root")
	c, _ := m.commentFor(0, 2)

	db, err := store.Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.AddReply(c.ID, "agent reply", store.Actor{Name: "Claude", Source: comment.SourceClaude}, true, false)

	// `r` on the diff page rereads comments from the store before reloading.
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	m = nm.(model)
	if cmd != nil {
		m = runCmd(m, cmd)
	}
	got, ok := m.commentFor(0, 2)
	if !ok {
		t.Fatal("comment missing after r")
	}
	if len(got.Messages) != 2 || got.Messages[1].Body != "agent reply" || !got.Resolved || got.ResolvedBy != "Claude" {
		t.Fatalf("r did not reread CLI updates: %+v", got)
	}
}

func TestOpenDiffRereadsCLICommentUpdates(t *testing.T) {
	repo, m := newModelRepo(t)
	m.actor = store.Actor{Name: "ann", Source: comment.SourceHuman}
	m.cur = pageDiff
	m.diffPath = "a.txt"
	m.diffFile = &m.files[0]
	m.applyDiffLoaded(unifiedLines(), "")
	m.diffCur = 3
	m.setComment(0, 2, "TWO", "root")
	c, _ := m.commentFor(0, 2)
	db, err := store.Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.AddReply(c.ID, "later reply", store.Actor{Name: "Claude", Source: comment.SourceClaude}, false, false)

	// Reopen the file from the tree: openDiff rereads comments first.
	var node *diff.TreeNode
	for _, r := range m.rows {
		if !r.Node.IsDir && r.Node.File != nil && r.Node.File.Path == "a.txt" {
			node = r.Node
			break
		}
	}
	if node == nil {
		t.Fatal("a.txt row not found")
	}
	cmd := m.openDiff(node)
	if cmd != nil {
		m = runCmd(m, cmd)
	}
	got, ok := m.commentFor(0, 2)
	if !ok || len(got.Messages) != 2 || got.Messages[1].Body != "later reply" {
		t.Fatalf("openDiff did not reread CLI reply: %+v ok=%v", got, ok)
	}
}

func TestResolveRereadsCLIBeforeToggling(t *testing.T) {
	repo, _ := newModelRepo(t)
	m := repoCommentModel(t, repo)
	m.actor = store.Actor{Name: "ann", Source: comment.SourceHuman}
	m.applyDiffLoaded(unifiedLines(), "")
	m.diffCur = 3
	m.setComment(0, 2, "TWO", "root")
	c, _ := m.commentFor(0, 2)

	db, _ := store.Open(repo)
	defer db.Close()
	// Agent resolves first; TUI still thinks it is open.
	if _, err := db.SetResolved(c.ID, true, store.Actor{Name: "Claude", Source: comment.SourceClaude}); err != nil {
		t.Fatal(err)
	}
	// x rereads first and therefore reopens instead of re-resolving.
	resolved, ok := m.toggleCommentResolved()
	if !ok || resolved {
		t.Fatalf("toggle after CLI resolve: resolved=%v ok=%v", resolved, ok)
	}
	got, _ := m.commentByID("a.txt", c.ID)
	if got.ResolvedBy != "" {
		t.Fatalf("reopen should clear resolver: %+v", got)
	}
}

func TestUnavailableStoreIsReportedAndKeepsCommentsInMemory(t *testing.T) {
	repo, _ := newModelRepo(t)
	blocker := filepath.Join(t.TempDir(), "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DIFFWALK_HOME", filepath.Join(blocker, "sub"))
	m, err := New(repo, "HEAD", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	m.width, m.height = 100, 30
	m.cur = pageDiff
	m.diffPath = "a.txt"
	m.diffFile = &m.files[0]
	m.base = m.base.Resolved(m.repo)
	m.head = m.head.Resolved(m.repo)
	m.applyDiffLoaded(unifiedLines(), "")
	if !strings.Contains(m.notice, "comment store unavailable") {
		t.Fatalf("startup notice = %q, want store unavailable", m.notice)
	}
	m.diffCur = 3
	m.setComment(0, 2, "TWO", "first")
	c, ok := m.commentFor(0, 2)
	if !ok || c.ID == "" {
		t.Fatal("comment should stay usable in memory")
	}
	// Editing keeps the same comment instead of wiping it via an empty reread.
	m.setComment(0, 2, "TWO", "second")
	c2, ok := m.commentFor(0, 2)
	if !ok || c2.ID != c.ID || c2.RootText() != "second" {
		t.Fatalf("edit with unavailable store = %+v ok=%v", c2, ok)
	}
	// Replying appends rather than panicking.
	if _, ok := m.addReply(c.ID, "reply"); !ok {
		t.Fatal("reply on in-memory comment failed")
	}
	got, _ := m.commentByID("a.txt", c.ID)
	if len(got.Messages) != 2 || got.Messages[1].Body != "reply" {
		t.Fatalf("in-memory reply = %+v", got.Messages)
	}
	if !strings.Contains(m.notice, "comment store unavailable") {
		t.Fatalf("write notice = %q", m.notice)
	}
}

func TestCardReplyDividerRobustness(t *testing.T) {
	repo, _ := newModelRepo(t)
	m := repoCommentModel(t, repo)
	m.width, m.height = 40, 30
	m.actor = store.Actor{Name: "ann", Source: comment.SourceHuman}
	m.applyDiffLoaded(unifiedLines(), "")
	m.diffCur = 3
	m.setComment(0, 2, "TWO", "root")
	c, _ := m.commentFor(0, 2)
	// Newline and control characters in the author must not break the row
	// layout; a wide emoji label at a narrow width must not overflow the card.
	m.comments["a.txt"][c.ID] = Comment{
		ID: c.ID, Path: "a.txt", Old: c.Old, New: c.New, Quote: c.Quote, Blob: c.Blob,
		Messages: []Message{
			{Seq: 1, Author: "ann", Body: "root"},
			{Seq: 2, Author: "evil\nname\x07", Body: "reply one"},
			{Seq: 3, Author: "🚀🚀a", Body: "reply two"},
		},
	}
	m.rebuildDiffDisplay()
	inner := commentContentWidth(m.commentCardWidth())
	card := m.comments["a.txt"][c.ID]
	rows := m.commentCardBodyRows(&card, inner)
	for _, r := range rows {
		if strings.ContainsAny(r.text, "\n\r\x07") {
			t.Fatalf("row contains control characters: %q", r.text)
		}
	}
	// Every card row fits the card width exactly.
	for row := 0; row < m.commentCardRows(&card, false, m.commentCardWidth()); row++ {
		line := m.renderCommentCardRow(diffDisplay{cardRow: row, cardRows: m.commentCardRows(&card, false, m.commentCardWidth()), comment: &card}, m.commentCardWidth(), false)
		if w := widthOf(line); w > m.commentCardWidth() {
			t.Fatalf("card row %d width %d exceeds card width %d: %q", row, w, m.commentCardWidth(), stripANSI(line))
		}
	}
	// A resolved thread renders its divider label in the dim colour.
	resolved := card
	resolved.Resolved = true
	divider := m.renderCardDivider("Claude · 2026-12-20 10:00", 20, resolved.Resolved)
	if !strings.Contains(divider, m.theme.Dim) || strings.Contains(divider, m.theme.CommentMeta) {
		t.Fatalf("resolved divider should be dim: %q", divider)
	}
	// The outdated bottom info card uses the same divider format for replies.
	content := m.outdatedCardContent(resolved, 20)
	if len(content) == 0 {
		t.Fatal("outdated card content empty")
	}
	plain := stripANSI(strings.Join(content, "\n"))
	if !strings.Contains(plain, "reply one") || !strings.Contains(plain, "reply two") {
		t.Fatalf("outdated card missing replies:\n%s", plain)
	}
}

func TestRereadDropsExternallyDeletedComment(t *testing.T) {
	repo, _ := newModelRepo(t)
	m := repoCommentModel(t, repo)
	m.actor = store.Actor{Name: "ann", Source: comment.SourceHuman}
	m.applyDiffLoaded(unifiedLines(), "")
	m.diffCur = 3
	m.setComment(0, 2, "TWO", "root")
	c, ok := m.commentFor(0, 2)
	if !ok {
		t.Fatal("comment not created")
	}
	// An external CLI process deletes the thread.
	db, err := store.Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.DeleteComment(c.ID); err != nil {
		t.Fatal(err)
	}
	// r on the diff page rereads and must not resurrect the deleted comment.
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	m = nm.(model)
	if cmd != nil {
		m = runCmd(m, cmd)
	}
	if _, ok := m.commentFor(0, 2); ok {
		t.Fatalf("deleted comment resurrected after r: %+v", m.comments["a.txt"])
	}
	if len(m.comments["a.txt"]) != 0 {
		t.Fatalf("deleted comment still in memory: %+v", m.comments["a.txt"])
	}
}

func TestOutdatedModeAdvancesWhenCurrentDeletedExternally(t *testing.T) {
	repo, _ := newModelRepo(t)
	m := repoCommentModel(t, repo)
	m.actor = store.Actor{Name: "ann", Source: comment.SourceHuman}
	m.applyDiffLoaded(unifiedLines(), "")
	m.diffCur = 3
	m.setComment(0, 2, "TWO", "root")
	c, ok := m.commentFor(0, 2)
	if !ok {
		t.Fatal("comment not created")
	}
	// Mark it outdated locally (both in memory and in the outdated map) and
	// enter the mode.
	m.outdatedComments = map[string]map[string]bool{"a.txt": {c.ID: true}}
	m.rebuildDiffDisplay()
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	if m.reattachID != c.ID {
		t.Fatalf("mode id = %q, want %q", m.reattachID, c.ID)
	}
	// External delete, then the next mode key rereads and leaves the mode
	// instead of hanging on the missing id.
	db, err := store.Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.DeleteComment(c.ID); err != nil {
		t.Fatal(err)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	m = nm.(model)
	if m.reattachID != "" {
		t.Fatalf("mode should exit after external delete, id=%q", m.reattachID)
	}
}

func TestOutdatedModeAdvancesToNextRemainingAfterExternalDelete(t *testing.T) {
	repo, _ := newModelRepo(t)
	m := repoCommentModel(t, repo)
	m.actor = store.Actor{Name: "ann", Source: comment.SourceHuman}
	m.applyDiffLoaded(unifiedLines(), "")
	// Create two comments and mark both outdated.
	m.diffCur = 1
	m.setComment(1, 1, "one", "first")
	first, _ := m.commentFor(1, 1)
	m.diffCur = 3
	m.setComment(0, 2, "TWO", "second")
	second, _ := m.commentFor(0, 2)
	m.outdatedComments = map[string]map[string]bool{"a.txt": {first.ID: true, second.ID: true}}
	m.rebuildDiffDisplay()
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	pick := m.reattachID
	if pick != first.ID && pick != second.ID {
		t.Fatalf("mode id = %q, want one of the two comments", pick)
	}
	other := second.ID
	if pick == second.ID {
		other = first.ID
	}
	db, err := store.Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.DeleteComment(pick); err != nil {
		t.Fatal(err)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	m = nm.(model)
	if m.reattachID != other {
		t.Fatalf("mode should advance to remaining %q, got %q", other, m.reattachID)
	}
}

func TestRereadKeepsSessionOnlyCommentWhenStoreUnavailable(t *testing.T) {
	repo, _ := newModelRepo(t)
	m := repoCommentModel(t, repo)
	// Simulate a session-only comment that never reached the database.
	m.comments = map[string]map[string]Comment{
		"a.txt": {"session1": {ID: "session1", Path: "a.txt", New: 2, Messages: []Message{{Seq: 1, Body: "local"}}}},
	}
	m.loadedIDs = nil
	m.rereadComments()
	if _, ok := m.commentByID("a.txt", "session1"); !ok {
		t.Fatalf("session-only comment dropped on reread: %+v", m.comments)
	}
}

func TestOutdatedModeAdvancesOnDeleteAndKeepsKey(t *testing.T) {
	repo, _ := newModelRepo(t)
	m := repoCommentModel(t, repo)
	m.actor = store.Actor{Name: "ann", Source: comment.SourceHuman}
	m.applyDiffLoaded(unifiedLines(), "")
	m.diffCur = 3
	m.setComment(0, 2, "TWO", "root")
	c, _ := m.commentFor(0, 2)
	m.diffCur = 1
	m.setComment(1, 1, "one", "first")
	first, _ := m.commentFor(1, 1)
	m.outdatedComments = map[string]map[string]bool{"a.txt": {c.ID: true, first.ID: true}}
	m.rebuildDiffDisplay()
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	if m.reattachID != c.ID {
		t.Fatalf("mode should start on unresolved first comment, got %q", m.reattachID)
	}
	db, err := store.Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.DeleteComment(c.ID); err != nil {
		t.Fatal(err)
	}
	// On the next key the reread drops the deleted comment, the mode advances
	// to the remaining outdated comment and the key still acts (j moves the
	// cursor) instead of being swallowed.
	cur := m.diffCur
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	m = nm.(model)
	if m.reattachID != first.ID {
		t.Fatalf("mode should advance to remaining %q, got %q", first.ID, m.reattachID)
	}
	if m.diffCur == cur {
		t.Fatal("j should still move the cursor after revalidation")
	}
}

func TestWrapCommentLinesWordBoundary(t *testing.T) {
	// "signature line" must not split "since" across rows.
	rows := wrapCommentLines("the signature line changed since this comment was written", 30)
	for _, r := range rows {
		if vw(r) > 30 {
			t.Fatalf("row too wide (%d > 30): %q", vw(r), r)
		}
	}
	joined := strings.Join(rows, " ")
	if !strings.Contains(joined, "since") {
		t.Fatalf("word cut across rows: %q", rows)
	}
	// A word longer than the width still hard-wraps.
	long := strings.Repeat("x", 25)
	rows = wrapCommentLines(long, 10)
	if len(rows) != 3 || rows[0] != strings.Repeat("x", 10) {
		t.Fatalf("long word wrap = %q", rows)
	}
	// Wide characters and explicit newlines are preserved.
	rows = wrapCommentLines("第一行\nsecond line with several words", 12)
	if rows[0] != "第一行" {
		t.Fatalf("explicit line break lost: %q", rows)
	}
	for _, r := range rows {
		if vw(r) > 12 {
			t.Fatalf("wide row overflow: %q", r)
		}
	}
}

// TestReplyEditorShowsThreadHistory verifies the reply editor renders the
// existing root message and replies read-only above the input, separated by a
// reply divider, while keeping the input empty.
func TestReplyEditorShowsThreadHistory(t *testing.T) {
	repo, _ := newModelRepo(t)
	m := repoCommentModel(t, repo)
	m.width, m.height = 80, 30
	m.actor = store.Actor{Name: "eilianxiao", Source: comment.SourceHuman}
	m.applyDiffLoaded(unifiedLines(), "")
	m.diffCur = 3
	m.setComment(0, 2, "TWO", "root text")
	c, _ := m.commentFor(0, 2)
	db, err := store.Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.AddReply(c.ID, "agent reply", store.Actor{Name: "Claude", Source: comment.SourceClaude}, false, false); err != nil {
		t.Fatal(err)
	}
	m.rereadComments()
	m.rebuildDiffDisplay()

	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	m = nm.(model)
	if !m.editor.open || m.editor.mode != editorReply {
		t.Fatalf("reply editor not open: %+v", m.editor)
	}
	if m.editor.text() != "" {
		t.Fatalf("reply input should start empty, got %q", m.editor.text())
	}
	out := stripANSI(m.viewDiff())
	for _, want := range []string{c.ID, "eilianxiao", "root text", "Claude", "agent reply", "─ reply", "new 2"} {
		if !strings.Contains(out, want) {
			t.Fatalf("reply editor missing %q:\n%s", want, out)
		}
	}
	// Root text appears before the reply, and the reply divider before the
	// reply body and the input divider.
	rootAt := strings.Index(out, "root text")
	replyAt := strings.Index(out, "agent reply")
	divAt := strings.Index(out, "─ reply ")
	if rootAt < 0 || replyAt < 0 || divAt < 0 || !(rootAt < replyAt && replyAt < divAt) {
		t.Fatalf("history order wrong (root=%d reply=%d divider=%d):\n%s", rootAt, replyAt, divAt, out)
	}
	// The frame height stays exact.
	if got := len(strings.Split(m.viewDiff(), "\n")); got != m.height {
		t.Fatalf("frame height = %d, want %d", got, m.height)
	}
	// Saving appends only the new reply; existing messages are untouched.
	for _, r := range "ack" {
		nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = nm.(model)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	got, _ := m.commentByID("a.txt", c.ID)
	if len(got.Messages) != 3 {
		t.Fatalf("messages after reply = %d, want 3: %+v", len(got.Messages), got.Messages)
	}
	if got.Messages[0].Body != "root text" || got.Messages[1].Body != "agent reply" || got.Messages[1].Author != "Claude" || got.Messages[2].Body != "ack" {
		t.Fatalf("existing messages changed: %+v", got.Messages)
	}
}

// TestReplyEditorHistoryOmitsEarlierLines verifies an overflowing thread
// history keeps recent rows, shows an earlier-lines marker, and keeps the
// input visible.
func TestReplyEditorHistoryOmitsEarlierLines(t *testing.T) {
	repo, _ := newModelRepo(t)
	m := repoCommentModel(t, repo)
	m.width, m.height = 60, 24 // body 20, box cap min(12, 10) = 10
	m.actor = store.Actor{Name: "ann", Source: comment.SourceHuman}
	m.applyDiffLoaded(unifiedLines(), "")
	m.diffCur = 3
	var b strings.Builder
	for i := 0; i < 20; i++ {
		b.WriteString("root line " + itoa(i) + "\n")
	}
	m.setComment(0, 2, "TWO", strings.TrimRight(b.String(), "\n"))
	c, _ := m.commentFor(0, 2)
	db, err := store.Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.AddReply(c.ID, "latest reply", store.Actor{Name: "Claude", Source: comment.SourceClaude}, false, false); err != nil {
		t.Fatal(err)
	}
	m.rereadComments()
	m.rebuildDiffDisplay()
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	m = nm.(model)
	lay := m.editorBoxLayout()
	if lay.omitted <= 0 {
		t.Fatalf("expected omitted history rows, layout=%+v", lay)
	}
	if !lay.showDivider || lay.inputRows < 1 {
		t.Fatalf("expected divider and input rows, layout=%+v", lay)
	}
	out := stripANSI(m.viewDiff())
	if !strings.Contains(out, "… ") || !strings.Contains(out, "earlier line") {
		t.Fatalf("reply editor missing omitted-lines marker:\n%s", out)
	}
	if !strings.Contains(out, "latest reply") || !strings.Contains(out, "─ reply ") {
		t.Fatalf("reply editor should keep the latest history rows and divider:\n%s", out)
	}
	if strings.Contains(out, "root line 0 ") || strings.Contains(out, "root line 0\t") {
		t.Fatalf("oldest root line should be omitted:\n%s", out)
	}
	if !lay.showHistory || len(lay.history) == 0 || lay.history[0].text == "root line 0" {
		t.Fatalf("omitted history should start after root line 0: first=%q omitted=%d", lay.history[0].text, lay.omitted)
	}
	if got := len(lay.history) + lay.omitted; got == 0 {
		t.Fatalf("history rows missing")
	}
	if m.editorHeight() > 12 {
		t.Fatalf("editor height %d exceeds cap", m.editorHeight())
	}
	if got := len(strings.Split(m.viewDiff(), "\n")); got != m.height {
		t.Fatalf("frame height = %d, want %d", got, m.height)
	}
	// Typing several lines shrinks the history but keeps the input visible.
	for i := 0; i < 4; i++ {
		nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("draft")})
		m = nm.(model)
		nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter, Alt: true})
		m = nm.(model)
	}
	lay = m.editorBoxLayout()
	if lay.inputRows < 1 || m.editorHeight() > 12 {
		t.Fatalf("input growth layout = %+v height=%d", lay, m.editorHeight())
	}
	out = stripANSI(m.viewDiff())
	if !strings.Contains(out, "draft") {
		t.Fatalf("input text not visible with long history:\n%s", out)
	}
	if curAbs, ok := m.editorCursorAbsRow(m.editorHeight()); !ok || curAbs >= m.diffOff+m.diffVisibleRows() {
		t.Fatalf("editor cursor row %d not visible in [%d,%d)", curAbs, m.diffOff, m.diffOff+m.diffVisibleRows())
	}
}

// TestReplyEditorHistoryHidesWhenInputFills verifies the history block hides
// instead of squeezing the input below one row.
func TestReplyEditorHistoryHidesWhenInputFills(t *testing.T) {
	repo, _ := newModelRepo(t)
	m := repoCommentModel(t, repo)
	m.width, m.height = 60, 24
	m.actor = store.Actor{Name: "ann", Source: comment.SourceHuman}
	m.applyDiffLoaded(unifiedLines(), "")
	m.diffCur = 3
	m.setComment(0, 2, "TWO", "root")
	c, _ := m.commentFor(0, 2)
	db, err := store.Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.AddReply(c.ID, "reply", store.Actor{Name: "Claude", Source: comment.SourceClaude}, false, false)
	m.rereadComments()
	m.rebuildDiffDisplay()
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	m = nm.(model)
	// Fill the editor cap (10-2 = 8 interior rows) with input lines.
	for i := 0; i < 9; i++ {
		nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("input")})
		m = nm.(model)
		if i < 8 {
			nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter, Alt: true})
			m = nm.(model)
		}
	}
	lay := m.editorBoxLayout()
	if lay.showHistory {
		t.Fatalf("history should hide when input fills the box, layout=%+v", lay)
	}
	if lay.inputRows != lay.height-2 || lay.height > 12 {
		t.Fatalf("layout = %+v, want input-only within cap", lay)
	}
	if got := len(strings.Split(m.viewDiff(), "\n")); got != m.height {
		t.Fatalf("frame height = %d, want %d", got, m.height)
	}
}

// TestReplyEditorHistoryReflowsOnResize verifies the read-only history rows
// re-wrap for the new width through the real resize path, updating the
// display editor rows and rendered frame.
func TestReplyEditorHistoryReflowsOnResize(t *testing.T) {
	repo, _ := newModelRepo(t)
	m := repoCommentModel(t, repo)
	m.width, m.height = 100, 30
	m.actor = store.Actor{Name: "ann", Source: comment.SourceHuman}
	m.applyDiffLoaded(unifiedLines(), "")
	m.diffCur = 3
	m.setComment(0, 2, "TWO", "a fairly long root comment body that wraps at narrow widths")
	m.rebuildDiffDisplay()
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	m = nm.(model)
	wide := len(m.editorBoxLayout().history)
	nm, cmd := m.Update(tea.WindowSizeMsg{Width: 40, Height: 30})
	m = nm.(model)
	if cmd != nil {
		// Resize schedules a debounced rerender of the diff, which does not
		// change the editor box itself; drain it so the model is settled.
		m = runCmd(m, cmd)
	}
	m.rebuildDiffDisplay()
	narrow := len(m.editorBoxLayout().history)
	if narrow <= wide {
		t.Fatalf("history rows should re-wrap at narrow width: wide=%d narrow=%d", wide, narrow)
	}
	edRows := 0
	for _, d := range m.diffDisplay {
		if d.isEditor {
			edRows++
		}
	}
	if edRows != m.editorHeight() {
		t.Fatalf("display editor rows = %d, want editorHeight %d", edRows, m.editorHeight())
	}
	if got := len(strings.Split(m.viewDiff(), "\n")); got != m.height {
		t.Fatalf("frame height after resize = %d, want %d", got, m.height)
	}
}

// TestReplyEditorResolvedHeaderShowsResolverAndSanitizesAuthors verifies the
// reply editor header matches the comment card (resolver marker) and flattens
// control characters in CLI-supplied identities.
func TestReplyEditorResolvedHeaderShowsResolverAndSanitizesAuthors(t *testing.T) {
	repo, _ := newModelRepo(t)
	m := repoCommentModel(t, repo)
	m.width, m.height = 100, 30
	m.actor = store.Actor{Name: "evil\nrow", Source: comment.SourceHuman}
	m.applyDiffLoaded(unifiedLines(), "")
	m.diffCur = 3
	m.setComment(0, 2, "TWO", "root")
	c, _ := m.commentFor(0, 2)
	db, err := store.Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.SetResolved(c.ID, true, store.Actor{Name: "Claude", Source: comment.SourceClaude}); err != nil {
		t.Fatal(err)
	}
	m.rereadComments()
	m.rebuildDiffDisplay()
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	m = nm.(model)
	out := stripANSI(m.viewDiff())
	if !strings.Contains(out, "✓ resolved · Claude") {
		t.Fatalf("reply editor header should show resolver:\n%s", out)
	}
	if strings.Contains(out, "evil\nrow") || strings.Contains(out, "evil\n row") {
		t.Fatalf("reply editor header leaked control characters:\n%s", out)
	}
	if got := len(strings.Split(m.viewDiff(), "\n")); got != m.height {
		t.Fatalf("frame height = %d, want %d", got, m.height)
	}
}

// TestReplyEditorResizeRebuildsDisplayImmediately verifies WindowSizeMsg
// refreshes the inline editor's display rows and layout synchronously, without
// waiting for the debounced diff rerender.
func TestReplyEditorResizeRebuildsDisplayImmediately(t *testing.T) {
	repo, _ := newModelRepo(t)
	m := repoCommentModel(t, repo)
	m.width, m.height = 100, 30
	m.actor = store.Actor{Name: "ann", Source: comment.SourceHuman}
	m.applyDiffLoaded(unifiedLines(), "")
	m.diffCur = 3
	m.setComment(0, 2, "TWO", "a fairly long root comment body that wraps at narrow widths")
	m.rebuildDiffDisplay()
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	m = nm.(model)
	if !m.editor.open {
		t.Fatal("reply editor should be open")
	}
	wide := m.editorHeight()
	nm, _ = m.Update(tea.WindowSizeMsg{Width: 30, Height: 30})
	m = nm.(model)
	// No debounce drain: the display rows must already match the new layout.
	if m.editorHeight() <= wide {
		t.Fatalf("narrow reply editor should grow with wrapped history: wide=%d narrow=%d", wide, m.editorHeight())
	}
	edRows := 0
	for _, d := range m.diffDisplay {
		if d.isEditor {
			edRows++
		}
	}
	if edRows != m.editorHeight() {
		t.Fatalf("display editor rows = %d, want editorHeight %d immediately after resize", edRows, m.editorHeight())
	}
	out := stripANSI(m.viewDiff())
	if got := len(strings.Split(out, "\n")); got != m.height {
		t.Fatalf("frame height after resize = %d, want %d", got, m.height)
	}
	if !strings.Contains(out, "─ reply ") {
		t.Fatalf("reply divider missing after resize:\n%s", out)
	}
}

// TestReplyEditorUnfoldsResolvedThreadAfterSave verifies posting a reply to a
// resolved thread unfolds its card so the new reply is visible immediately.
func TestReplyEditorUnfoldsResolvedThreadAfterSave(t *testing.T) {
	repo, _ := newModelRepo(t)
	m := repoCommentModel(t, repo)
	m.width, m.height = 100, 30
	m.actor = store.Actor{Name: "ann", Source: comment.SourceHuman}
	m.applyDiffLoaded(unifiedLines(), "")
	m.diffCur = 3
	m.setComment(0, 2, "TWO", "root")
	c, _ := m.commentFor(0, 2)
	db, err := store.Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.SetResolved(c.ID, true, store.Actor{Name: "Claude", Source: comment.SourceClaude}); err != nil {
		t.Fatal(err)
	}
	m.rereadComments()
	m.rebuildDiffDisplay()
	if c, _ = m.commentFor(0, 2); !m.commentFolded(c) {
		t.Fatal("resolved thread should default to folded")
	}
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	m = nm.(model)
	for _, r := range "reply" {
		nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = nm.(model)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if m.commentFolded(c) {
		t.Fatal("replying should unfold the resolved thread")
	}
	out := stripANSI(m.viewDiff())
	if !strings.Contains(out, "reply") || !strings.Contains(out, "✓ resolved · Claude") {
		t.Fatalf("reply should show in the unfolded resolved card:\n%s", out)
	}
}

// TestTinyBodyEditorRendersInputOnce verifies the tiny-body editor occupies
// one display row instead of duplicating the input line across two rows.
func TestTinyBodyEditorRendersInputOnce(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width, m.height = 60, 6 // body = 2 rows
	m.diffCur = 1
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("hello")})
	m = nm.(model)
	if got := m.editorHeight(); got != 1 {
		t.Fatalf("tiny body editor height = %d, want 1", got)
	}
	edRows := 0
	for _, d := range m.diffDisplay {
		if d.isEditor {
			edRows++
		}
	}
	if edRows != 1 {
		t.Fatalf("tiny body display editor rows = %d, want 1", edRows)
	}
	if got := strings.Count(stripANSI(m.viewDiff()), "hello"); got != 1 {
		t.Fatalf("tiny body editor rendered input %d times, want 1:\n%s", got, stripANSI(m.viewDiff()))
	}
}

// TestReplyEditorResolvedHeaderMatchesCard verifies the resolved reply
// editor header omits the comment icon, matching the resolved comment card.
func TestReplyEditorResolvedHeaderMatchesCard(t *testing.T) {
	repo, _ := newModelRepo(t)
	m := repoCommentModel(t, repo)
	m.width, m.height = 100, 30
	m.actor = store.Actor{Name: "ann", Source: comment.SourceHuman}
	m.applyDiffLoaded(unifiedLines(), "")
	m.diffCur = 3
	m.setComment(0, 2, "TWO", "root")
	c, _ := m.commentFor(0, 2)
	db, err := store.Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.SetResolved(c.ID, true, store.Actor{Name: "Claude", Source: comment.SourceClaude}); err != nil {
		t.Fatal(err)
	}
	m.rereadComments()
	m.rebuildDiffDisplay()
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	m = nm.(model)
	header := ""
	for _, ln := range strings.Split(stripANSI(m.viewDiff()), "\n") {
		if strings.Contains(ln, "╭─") && strings.Contains(ln, "resolved") {
			header = ln
			break
		}
	}
	if header == "" {
		t.Fatalf("resolved reply editor header not found:\n%s", stripANSI(m.viewDiff()))
	}
	if strings.Contains(header, commentIcon(m.opts.Icons)) {
		t.Fatalf("resolved reply editor header should omit the comment icon:\n%s", header)
	}
	if !strings.Contains(header, "╭─ ✓ resolved · Claude") {
		t.Fatalf("resolved reply editor header = %q", header)
	}
}

func TestAddReplyAfterSeqGapContinuesMaxSeq(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.comments = map[string]map[string]Comment{
		"a.txt": {"c1": {
			ID: "c1", Path: "a.txt", Old: 0, New: 2, Quote: "TWO", Author: "ann",
			Messages: []Message{
				{Seq: 1, Author: "ann", Body: "root"},
				{Seq: 3, Author: "Claude", Body: "kept reply"},
			},
		}},
	}
	// Store-less model: optimistic reply must continue after the highest seq.
	if got, ok := m.addReply("c1", "new reply"); !ok {
		t.Fatal("addReply failed")
	} else if len(got.Messages) != 3 || got.Messages[2].Seq != 4 {
		t.Fatalf("reply after gap seq = %+v, want seq 4", got.Messages)
	}
}
