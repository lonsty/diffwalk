package ui

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/git"
)

// repoCommentModel opens a fresh model on the real test repo and positions it
// on the diff page for a.txt.
func repoCommentModel(t *testing.T, repo *git.Repository) model {
	t.Helper()
	m, err := New(repo, "HEAD", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	m.width, m.height = 100, 30
	m.cur = pageDiff
	m.diffPath = "a.txt"
	m.diffFile = &m.files[0]
	m.source = m.source.Resolved(m.repo)
	m.target = m.target.Resolved(m.repo)
	return m
}

// writeWorktree overwrites a file in the repository working tree.
func writeWorktree(t *testing.T, repo *git.Repository, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(repo.Dir, name), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestCommentIDStableAndUnique(t *testing.T) {
	repo, _ := newModelRepo(t)
	m := repoCommentModel(t, repo)
	m.applyDiffLoaded(unifiedLines(), "")

	m.setComment(0, 2, "TWO", "first")
	c1, ok := m.commentFor(0, 2)
	if !ok || c1.ID != "c1" {
		t.Fatalf("first comment = %+v ok=%v, want id c1", c1, ok)
	}
	// Editing the same line keeps its id.
	m.setComment(0, 2, "TWO", "first edited")
	c1b, _ := m.commentFor(0, 2)
	if c1b.ID != "c1" || c1b.Text != "first edited" {
		t.Fatalf("edited comment = %+v, want id c1", c1b)
	}
	// A second line gets the next id, and deleting the first never reuses it.
	m.setComment(1, 1, "one", "second")
	c2, ok := m.commentFor(1, 1)
	if !ok || c2.ID != "c2" {
		t.Fatalf("second comment = %+v ok=%v, want id c2", c2, ok)
	}
	c3, _ := m.commentByID("a.txt", "c2")
	if c3.ID != "c2" {
		t.Fatalf("commentByID = %+v", c3)
	}
	m.diffCur = 3
	m.deleteCommentAtCursor()
	m.setComment(0, 2, "TWO", "third")
	c3, ok = m.commentFor(0, 2)
	if !ok || c3.ID != "c3" {
		t.Fatalf("re-created comment = %+v ok=%v, want id c3 (ids not reused)", c3, ok)
	}
}

func TestCommentIDsPersistAcrossRestart(t *testing.T) {
	repo, _ := newModelRepo(t)
	m := repoCommentModel(t, repo)
	m.applyDiffLoaded(unifiedLines(), "")
	m.setComment(0, 2, "TWO", "check this")

	m2, err := New(repo, "HEAD", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	c, ok := m2.comments["a.txt"]["c1"]
	if !ok || c.ID != "c1" || c.Text != "check this" {
		t.Fatalf("comment after restart = %+v ok=%v", c, ok)
	}
	// Another comment created after the restart continues the counter.
	m2.source = m2.source.Resolved(m2.repo)
	m2.target = m2.target.Resolved(m2.repo)
	m2.cur = pageDiff
	m2.diffPath = "a.txt"
	m2.applyDiffLoaded(unifiedLines(), "")
	m2.setComment(1, 1, "one", "new after restart")
	c2, _ := m2.commentFor(1, 1)
	if c2.ID != "c2" {
		t.Fatalf("id after restart = %q, want c2", c2.ID)
	}
}

func TestStoreDropsLegacyAnchorKeys(t *testing.T) {
	repo, dir := setupStoreRepo(t)
	statePath := filepath.Join(dir, ".git", "diffwalk", "state.json")
	if err := os.MkdirAll(filepath.Dir(statePath), 0o755); err != nil {
		t.Fatal(err)
	}
	legacy := `{"ranges":{},"comments":{"HEAD..":{"a.txt":{"n:1":{"old":0,"new":1,"quote":"one","text":"legacy"}}}}}`
	if err := os.WriteFile(statePath, []byte(legacy), 0o644); err != nil {
		t.Fatal(err)
	}
	s := NewReviewStore(repo)
	got := s.LoadComments(repo, git.CompareTwoDot, git.Ref{Branch: "HEAD"}, git.Ref{})
	if len(got) != 0 {
		t.Fatalf("legacy anchor-keyed comments should be dropped: %+v", got)
	}
	if s.NextCommentID() != 1 {
		t.Fatalf("nextCommentID = %d, want 1 after dropping legacy data", s.NextCommentID())
	}
}

func TestComputeOutdatedStates(t *testing.T) {
	repo, _ := setupStoreRepo(t)
	// Change the working tree to three lines (HEAD still has one line); the
	// change set now lists a.txt against the working tree.
	_ = setupStoreRepo
	if err := os.WriteFile(filepath.Join(repo.Dir, "a.txt"), []byte("one\ntwo\nthree\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	src, dst := git.Ref{Branch: "HEAD"}, git.Ref{}
	files, err := repo.ListChanged(git.CompareTwoDot, src.Rev(), dst.Rev(), nil)
	if err != nil {
		t.Fatal(err)
	}
	c := map[string]map[string]Comment{
		"a.txt": {"c1": {ID: "c1", New: 1, Quote: "one", Text: "note"}},
	}
	if o := computeOutdated(repo, src, dst, files, c); len(o) != 0 {
		t.Fatalf("unchanged line should stay active: %+v", o)
	}
	// Rewrite line 1 in the working tree.
	writeWorktree(t, repo, "a.txt", "ONE changed\ntwo\nthree\n")
	if o := computeOutdated(repo, src, dst, files, c); !o["a.txt"]["c1"] {
		t.Fatalf("rewritten line should be outdated: %+v", o)
	}
	// Delete the line entirely.
	writeWorktree(t, repo, "a.txt", "two\nthree\n")
	if o := computeOutdated(repo, src, dst, files, c); !o["a.txt"]["c1"] {
		t.Fatalf("missing line should be outdated: %+v", o)
	}
	// Restore content: active again.
	writeWorktree(t, repo, "a.txt", "one\ntwo\nthree\n")
	if o := computeOutdated(repo, src, dst, files, c); len(o) != 0 {
		t.Fatalf("restored line should be active: %+v", o)
	}
	// File removed from the change set (no longer listed) -> outdated.
	if o := computeOutdated(repo, src, dst, nil, c); !o["a.txt"]["c1"] {
		t.Fatalf("file out of range should be outdated: %+v", o)
	}
}

func TestComputeOutdatedDeletedLineUsesSourceSide(t *testing.T) {
	repo, dir := setupStoreRepo(t)
	// Delete a.txt in the working tree: a deletion comment anchors to old:1.
	if err := os.Remove(filepath.Join(dir, "a.txt")); err != nil {
		t.Fatal(err)
	}
	src, dst := git.Ref{Branch: "HEAD"}, git.Ref{}
	files, err := repo.ListChanged(git.CompareTwoDot, src.Rev(), dst.Rev(), nil)
	if err != nil {
		t.Fatal(err)
	}
	c := map[string]map[string]Comment{
		"a.txt": {"c1": {ID: "c1", Old: 1, Quote: "one", Text: "why delete"}},
	}
	if o := computeOutdated(repo, src, dst, files, c); len(o) != 0 {
		t.Fatalf("unchanged deleted line should be active: %+v", o)
	}
	c["a.txt"]["c1"] = Comment{ID: "c1", Old: 1, Quote: "different", Text: "why delete"}
	if o := computeOutdated(repo, src, dst, files, c); !o["a.txt"]["c1"] {
		t.Fatalf("changed source line should be outdated: %+v", o)
	}
}

func TestReloadMarksOutdatedAndFiltersExport(t *testing.T) {
	repo, m0 := newModelRepo(t)
	_ = m0
	m := repoCommentModel(t, repo)
	m.width = 100
	m.applyDiffLoaded(unifiedLines(), "")
	m.setComment(0, 2, "TWO", "fix this")
	c, ok := m.commentFor(0, 2)
	if !ok || c.ID != "c1" {
		t.Fatalf("comment = %+v ok=%v", c, ok)
	}
	// Change line 2 in the working tree, then reload.
	if err := os.WriteFile(filepath.Join(repo.Dir, "a.txt"), []byte("one\nTWO fixed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	reloaded, err := New(repo, "HEAD", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	if !reloaded.isOutdated("a.txt", "c1") {
		t.Fatalf("rewritten line should mark c1 outdated: %+v", reloaded.outdatedComments)
	}
	if c := reloaded.rangeCommentCounts(); c.Open != 0 || c.Resolved != 0 || c.Outdated != 1 {
		t.Fatalf("counts: %+v", c)
	}
	if _, ok := reloaded.exportText(); ok {
		t.Fatal("outdated-only comment must not export")
	}
	if got := reloaded.noActiveNotice(); !strings.Contains(got, "outdated") {
		t.Fatalf("noActiveNotice = %q", got)
	}
}

func TestOutdatedCommentNotRenderedAndIgnoresActions(t *testing.T) {
	repo, _ := newModelRepo(t)
	m := repoCommentModel(t, repo)
	m.width = 100
	m.applyDiffLoaded(unifiedLines(), "")
	m.setComment(0, 2, "TWO", "fix this")
	// Make it outdated on the loaded model.
	c, _ := m.commentFor(0, 2)
	m.outdatedComments = map[string]map[string]bool{"a.txt": {c.ID: true}}
	m.rebuildDiffDisplay()

	// No card rows are rendered for the outdated comment.
	for _, d := range m.diffDisplay {
		if d.isComment {
			t.Fatalf("outdated comment must not render a card row: %+v", d)
		}
	}
	// The cursor line no longer reports a comment: x/d/i do nothing on it.
	m.diffCur = 3
	if _, ok := m.commentOnLine(3); ok {
		t.Fatal("outdated comment must not attach to the visible line")
	}
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	m = nm.(model)
	if !strings.Contains(m.notice, "no comment") {
		t.Fatalf("x notice = %q", m.notice)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = nm.(model)
	if m.pendingConfirm != confirmNone {
		t.Fatal("d must not arm deletion for an outdated comment")
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	if !m.editor.open || m.editor.text() != "" {
		t.Fatalf("i should open an empty editor rather than prefill the outdated comment: open=%v text=%q", m.editor.open, m.editor.text())
	}
	// The comment still counts as total/unresolved and is still stored.
	if c := m.rangeCommentCounts(); c.Total() != 1 || c.Outdated != 1 {
		t.Fatalf("counts: %+v", c)
	}
	if _, ok := m.commentByID("a.txt", "c1"); !ok {
		t.Fatal("outdated comment should remain in the store")
	}
}

func TestReattachModeFlow(t *testing.T) {
	repo, _ := newModelRepo(t)
	m := repoCommentModel(t, repo)
	m.width = 100
	m.applyDiffLoaded(unifiedLines(), "")
	m.setComment(0, 2, "TWO", "fix this")
	c, _ := m.commentFor(0, 2)
	m.outdatedComments = map[string]map[string]bool{"a.txt": {c.ID: true}}
	m.rebuildDiffDisplay()

	// m enters reattach mode for the oldest (only) outdated comment.
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	if m.reattachID != "c1" {
		t.Fatalf("reattachID = %q, want c1", m.reattachID)
	}
	hintText := stripANSI(m.pageSpec().Hint(m))
	if !strings.Contains(hintText, "outdated c1 1/1") || !strings.Contains(hintText, "cancel") {
		t.Fatalf("mode hint = %q", hintText)
	}

	// Page shortcuts are isolated while in reattach mode; x/d act on the
	// outdated comment itself.
	for _, r := range []rune{'i', 'z', 'y', 'Y'} {
		nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = nm.(model)
	}
	if m.editor.open || m.pendingConfirm != confirmNone || m.reattachID != "c1" {
		t.Fatalf("shortcut leaked in reattach mode: editor=%v confirm=%v reattach=%q",
			m.editor.open, m.pendingConfirm, m.reattachID)
	}
	if _, ok := m.commentByID("a.txt", "c1"); !ok {
		t.Fatal("comment must survive ignored shortcuts")
	}
	// d arms a deletion confirmation; a non-d key cancels without deleting.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = nm.(model)
	if m.pendingConfirm != confirmDeleteComment {
		t.Fatalf("d should arm delete confirmation, got %v", m.pendingConfirm)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	m = nm.(model)
	if m.pendingConfirm != confirmNone || m.reattachID != "c1" {
		t.Fatalf("cancel d: confirm=%v reattach=%q", m.pendingConfirm, m.reattachID)
	}
	if _, ok := m.commentByID("a.txt", "c1"); !ok {
		t.Fatal("cancelled delete must keep the comment")
	}
	// x resolves the outdated comment; it stays in the mode loop as resolved.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	m = nm.(model)
	if m.reattachID != "c1" || m.notice != "" {
		t.Fatalf("x should mark resolved, keep the current comment, and add no notice: reattach=%q notice=%q", m.reattachID, m.notice)
	}
	if c, _ := m.commentByID("a.txt", "c1"); !c.Resolved || !m.isOutdated("a.txt", "c1") {
		t.Fatalf("resolved outdated comment = %+v outdated=%v", c, m.isOutdated("a.txt", "c1"))
	}
	if m.fileCommentCounts("a.txt").Outdated != 1 {
		t.Fatal("resolved outdated comment still counts as outdated")
	}
	// Reopen for the remaining flow assertions (clear resolved and outdated).
	c, _ = m.commentByID("a.txt", "c1")
	c.Resolved = false
	m.comments["a.txt"]["c1"] = c
	m.outdatedComments = map[string]map[string]bool{"a.txt": {"c1": true}}
	m.rebuildDiffDisplay()
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)

	// Esc cancels without changing the comment.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.reattachID != "" {
		t.Fatalf("esc should leave reattach mode, id=%q", m.reattachID)
	}
	if c, _ := m.commentByID("a.txt", "c1"); c.New != 2 || !m.isOutdated("a.txt", "c1") {
		t.Fatalf("esc must not change the comment: %+v outdated=%v", c, m.isOutdated("a.txt", "c1"))
	}

	// Re-enter, move to a different commentable line, and confirm.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	m.diffCur = 1 // new 1 (context line "one")
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if m.reattachID != "" {
		t.Fatalf("enter should exit reattach mode, id=%q", m.reattachID)
	}
	cc, _ := m.commentByID("a.txt", "c1")
	if cc.New != 1 || cc.Old != 1 || cc.Quote != "one" || cc.ID != "c1" {
		t.Fatalf("reattached comment = %+v", cc)
	}
	if m.isOutdated("a.txt", "c1") {
		t.Fatal("reattached comment should be active")
	}
	if !strings.Contains(m.notice, "reattached c1 to new 1") {
		t.Fatalf("notice = %q", m.notice)
	}
	if _, ok := m.commentFor(1, 1); !ok {
		t.Fatal("reattached comment should attach to the target line")
	}
	// It is no longer reported by the old line.
	if _, ok := m.commentFor(0, 2); ok {
		t.Fatal("reattached comment should leave the old line")
	}
}

func TestReattachConflictAndNonCommentableLine(t *testing.T) {
	repo, _ := newModelRepo(t)
	m := repoCommentModel(t, repo)
	m.width = 100
	m.applyDiffLoaded(unifiedLines(), "")
	m.setComment(0, 2, "TWO", "old note")
	m.setComment(1, 1, "one", "existing note")
	c, _ := m.commentFor(0, 2)
	m.outdatedComments = map[string]map[string]bool{"a.txt": {c.ID: true}}
	m.rebuildDiffDisplay()

	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	if m.reattachID != "c1" {
		t.Fatalf("reattachID = %q, want c1", m.reattachID)
	}
	// Target line already has another comment: refuse and stay in mode.
	m.diffCur = 1
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if !strings.Contains(m.notice, "already has a comment") {
		t.Fatalf("conflict notice = %q", m.notice)
	}
	if m.reattachID != "c1" {
		t.Fatalf("conflict should keep reattach mode: %q", m.reattachID)
	}
	if c, _ := m.commentByID("a.txt", "c1"); c.New != 2 || !m.isOutdated("a.txt", "c1") {
		t.Fatalf("conflict must not change the comment: %+v", c)
	}
	// Non-commentable line (hunk header) is rejected too.
	m.diffCur = 0
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if !strings.Contains(m.notice, "cannot be commented") {
		t.Fatalf("non-commentable notice = %q", m.notice)
	}
	if m.reattachID != "c1" {
		t.Fatalf("non-commentable line should keep reattach mode: %q", m.reattachID)
	}
}

func TestReattachWithNoOutdatedShowsNotice(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	if m.reattachID != "" {
		t.Fatalf("reattachID = %q, want empty", m.reattachID)
	}
	if !strings.Contains(m.notice, "no outdated comment") {
		t.Fatalf("notice = %q", m.notice)
	}
}

func TestReattachUsesCompleteQuoteWhenAvailable(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	raw := "@@ -1,3 +1,3 @@\n one\n-two\n+\tLONG  line  \n three\n"
	m.applyDiffLoaded(unifiedLines(), raw)
	m.setComment(0, 2, m.lineQuote(m.diffMeta[3]), "note")
	c, _ := m.commentFor(0, 2)
	if c.Quote != "\tLONG  line  " {
		t.Fatalf("initial quote = %q, want complete raw line", c.Quote)
	}
	m.outdatedComments = map[string]map[string]bool{"a.txt": {c.ID: true}}
	m.rebuildDiffDisplay()
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	m.diffCur = 1 // context line "one"
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	cc, _ := m.commentByID("a.txt", "c1")
	if cc.Quote != "one" || cc.New != 1 {
		t.Fatalf("reattached comment = %+v", cc)
	}
}

func TestFooterShowsOutdatedCount(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width = 100
	m.setComment(0, 2, "TWO", "a note")
	m.setComment(1, 1, "one", "another")
	c, _ := m.commentFor(0, 2)
	m.outdatedComments = map[string]map[string]bool{"a.txt": {c.ID: true}}
	m.rebuildDiffDisplay()
	view := stripANSI(m.viewDiff())
	if !strings.Contains(view, "2 comments (1 open, 1 outdated)") {
		t.Fatalf("footer missing outdated count:\n%s", view)
	}
}

func TestTreeShowsOutdatedWarning(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 30
	m.opts.Icons = false
	row := firstFileRow(m)
	if m.rows[row].Node.File == nil {
		t.Skip("first row is not a file")
	}
	f := m.rows[row].Node.File
	m.comments = map[string]map[string]Comment{
		f.Path: {
			"c1": {ID: "c1", New: 1, Text: "active"},
			"c2": {ID: "c2", New: 2, Text: "outdated"},
		},
	}
	m.outdatedComments = map[string]map[string]bool{f.Path: {"c2": true}}
	line := stripANSI(m.renderRow(m.rows[row], false, false, m.width))
	if !strings.Contains(line, "◆ 2 !1") {
		t.Fatalf("tree row should show comment count with outdated warning: %q", line)
	}
	// Without outdated comments the warning is gone.
	m.outdatedComments = nil
	line = stripANSI(m.renderRow(m.rows[row], false, false, m.width))
	if strings.Contains(line, "!") {
		t.Fatalf("tree row without outdated should not show !N: %q", line)
	}
}

func TestExportIncludesCommentIDAndSkipsOutdated(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	var buf bytes.Buffer
	m.clipOut = &buf
	m.commentsDir = t.TempDir()
	m.setComment(0, 2, "TWO", "still open")
	m.setComment(1, 1, "one", "became outdated")
	c2, _ := m.commentFor(1, 1)
	m.outdatedComments = map[string]map[string]bool{"a.txt": {c2.ID: true}}
	m.rebuildDiffDisplay()
	text, ok := m.exportText()
	if !ok {
		t.Fatal("one active comment should export")
	}
	if !strings.Contains(text, "### [c1] new:2") {
		t.Fatalf("export title missing comment id:\n%s", text)
	}
	if strings.Contains(text, "became outdated") {
		t.Fatalf("outdated comment must not be exported:\n%s", text)
	}
	if !strings.Contains(text, "comments: 1") {
		t.Fatalf("export header count wrong:\n%s", text)
	}
	m.exportComments()
	if !strings.Contains(m.notice, "exported 1 comments") || !strings.Contains(m.notice, "1 outdated skipped") {
		t.Fatalf("notice = %q", m.notice)
	}
	// Now make the remaining comment outdated too: export refuses.
	c1, _ := m.commentFor(0, 2)
	m.outdatedComments["a.txt"][c1.ID] = true
	buf.Reset()
	m.exportComments()
	if buf.Len() != 0 {
		t.Fatal("outdated-only export must not write the clipboard")
	}
	if !strings.Contains(m.notice, "no open comments (2 outdated)") {
		t.Fatalf("notice = %q", m.notice)
	}
}

func TestSendRefusesWhenOnlyOutdated(t *testing.T) {
	m := claudeTestModel(t)
	c, _ := m.commentFor(0, 2)
	m.outdatedComments = map[string]map[string]bool{"a.txt": {c.ID: true}}
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'Y'}})
	m = nm.(model)
	if cmd != nil {
		t.Fatal("Y with only outdated comments must not start a command")
	}
	if m.cur != pageDiff {
		t.Fatalf("cur = %v, want diff", m.cur)
	}
	if !strings.Contains(m.notice, "no open comments (1 outdated)") {
		t.Fatalf("notice = %q", m.notice)
	}
}

func TestReloadNoticeWhenCommentBecomesOutdated(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.setComment(0, 2, "TWO", "note")
	// Simulate the async reload result: the comment is now outdated.
	c, _ := m.commentFor(0, 2)
	m.applyOutdated(map[string]map[string]bool{"a.txt": {c.ID: true}})
	if !strings.Contains(m.notice, "1 comment outdated") || !strings.Contains(m.notice, "m outdated") {
		t.Fatalf("notice = %q", m.notice)
	}
	// Applying the same snapshot again does not repeat the notice.
	m.notice = ""
	m.applyOutdated(map[string]map[string]bool{"a.txt": {c.ID: true}})
	if m.notice != "" {
		t.Fatalf("repeated snapshot should not re-notify: %q", m.notice)
	}
}

func TestDiffPageRefreshesFileAndComments(t *testing.T) {
	repo, m0 := newModelRepo(t)
	_ = m0
	m := repoCommentModel(t, repo)
	m.width = 100
	// Real load via r from the diff page.
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	if cmd == nil {
		t.Fatal("r should return a load command")
	}
	m = nm.(model)
	m = runCmd(m, cmd)
	if m.diffLoading {
		t.Fatal("loading flag should clear after reload")
	}
	if !strings.Contains(stripANSI(m.viewDiff()), "a.txt") {
		t.Fatalf("diff view missing file after r:\n%s", stripANSI(m.viewDiff()))
	}

	// Add a comment on the loaded line, modify the file, press r again: the
	// comment becomes outdated.
	found := false
	for i, mt := range m.diffMeta {
		if mt.commentable && mt.new == 2 {
			m.diffCur = i
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("no commentable new:2 line after load: %+v", m.diffMeta)
	}
	m.applyDiffLoaded(m.diffLines, m.diffRaw)
	mt := m.diffMeta[m.diffCur]
	m.setComment(mt.old, mt.new, m.lineQuote(mt), "check this")
	cc, ok := m.commentFor(mt.old, mt.new)
	if !ok || cc.ID != "c1" {
		t.Fatalf("comment on loaded line = %+v ok=%v", cc, ok)
	}
	if err := os.WriteFile(filepath.Join(repo.Dir, "b.txt"), []byte("beta\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo.Dir, "a.txt"), []byte("one\nTWO changed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	m = runCmd(nm.(model), cmd)
	if m.isOutdated("a.txt", cc.ID) {
		// The line content is "TWO changed" vs quote "TWO": outdated.
	} else {
		t.Fatalf("after r the comment should be outdated: %+v", m.outdatedComments)
	}
}

// gitRun runs git in dir for test setup.
func gitRun(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t",
		"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

// outdatedModeModel builds a model with n unresolved outdated comments on
// a.txt, all anchored to the active line new 2 (with distinct offsets via
// old lines) so multiple outdated comments can coexist.
func outdatedModeModel(t *testing.T, counts int) model {
	t.Helper()
	m := diffModelWithLines(t, unifiedLines())
	m.width = 100
	m.height = 30
	m.comments = map[string]map[string]Comment{"a.txt": {}}
	m.outdatedComments = map[string]map[string]bool{"a.txt": {}}
	for i := 0; i < counts; i++ {
		id := "c" + itoa(i+1)
		m.comments["a.txt"][id] = Comment{
			ID:    id,
			Old:   i + 1,
			New:   0,
			Quote: "old line " + itoa(i+1),
			Text:  "fix note " + itoa(i+1),
		}
		m.outdatedComments["a.txt"][id] = true
	}
	m.rebuildDiffDisplay()
	return m
}

func TestOutdatedModeInfoCardContent(t *testing.T) {
	m := outdatedModeModel(t, 2)
	m.width, m.height = 100, 30
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	if m.reattachID != "c1" {
		t.Fatalf("reattachID = %q", m.reattachID)
	}
	card := m.reattachInfoCardLines(m.commentCardWidth())
	joined := stripANSI(strings.Join(card, "\n"))
	for _, want := range []string{"c1", "1/2", "was old 1", "> old line 1", "fix note 1"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("info card missing %q:\n%s", want, joined)
		}
	}
	// The report includes was new for new-side anchors.
	if got := outdatedLocationLabel(Comment{Old: 0, New: 12}); got != "was new 12" {
		t.Fatalf("label = %q", got)
	}
	if got := outdatedLocationLabel(Comment{Old: 4, New: 0}); got != "was old 4" {
		t.Fatalf("label = %q", got)
	}
	// The card is pinned at the bottom of the rendered body and the code
	// viewport shrinks accordingly.
	body := stripANSI(m.viewDiff())
	if !strings.Contains(body, "fix note 1") || !strings.Contains(body, "> old line 1") {
		t.Fatalf("view missing info card:\n%s", body)
	}
	if m.diffVisibleRows() >= m.bodyHeight() {
		t.Fatalf("info card should shrink the code viewport: rows=%d body=%d", m.diffVisibleRows(), m.bodyHeight())
	}
	rows := strings.Split(body, "\n")
	if len(rows) != m.height {
		t.Fatalf("view height = %d, want %d", len(rows), m.height)
	}
	// Wheel scrolling keeps the card at the same bottom position.
	before := rows[len(rows)-6]
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelDown, X: 5, Y: 5})
	m = nm.(model)
	after := strings.Split(stripANSI(m.viewDiff()), "\n")
	if len(after) != len(rows) || after[len(after)-6] != before {
		t.Fatalf("info card moved while scrolling:\nbefore=%q\nafter=%q", before, after[len(after)-6])
	}
}

func TestOutdatedModeInfoCardSmallHeight(t *testing.T) {
	m := outdatedModeModel(t, 1)
	m.width, m.height = 100, 8
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	// bodyHeight = 8-4 = 4; info card capped so code keeps at least 1 row.
	if got := m.diffVisibleRows(); got < 1 {
		t.Fatalf("diffVisibleRows = %d", got)
	}
	body := strings.Split(stripANSI(m.viewDiff()), "\n")
	if len(body) != m.height {
		t.Fatalf("view height = %d, want %d", len(body), m.height)
	}
}

func TestOutdatedModeSkipCycles(t *testing.T) {
	m := outdatedModeModel(t, 3)
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	if m.reattachID != "c1" {
		t.Fatalf("start = %q", m.reattachID)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	m = nm.(model)
	if m.reattachID != "c2" || m.notice != "" {
		t.Fatalf("skip next: id=%q notice=%q", m.reattachID, m.notice)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m = nm.(model)
	if m.reattachID != "c3" {
		t.Fatalf("tab = %q", m.reattachID)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	m = nm.(model)
	if m.reattachID != "c1" {
		t.Fatalf("skip should wrap to c1, got %q", m.reattachID)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'S'}})
	m = nm.(model)
	if m.reattachID != "c3" {
		t.Fatalf("S should wrap back to c3, got %q", m.reattachID)
	}
	// Skipping never changes comment state.
	for i := 1; i <= 3; i++ {
		c, ok := m.commentByID("a.txt", "c"+itoa(i))
		if !ok || c.Resolved || !m.isOutdated("a.txt", "c"+itoa(i)) {
			t.Fatalf("skip changed c%d: %+v outdated=%v", i, c, m.isOutdated("a.txt", "c"+itoa(i)))
		}
	}
}

func TestOutdatedModeResolveAdvances(t *testing.T) {
	m := outdatedModeModel(t, 2)
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	m = nm.(model)
	if m.reattachID != "c1" {
		t.Fatalf("resolve should keep the current comment, id = %q", m.reattachID)
	}
	if m.notice != "" {
		t.Fatalf("resolve should not add a notice, got %q", m.notice)
	}
	c, _ := m.commentByID("a.txt", "c1")
	if !c.Resolved || !m.isOutdated("a.txt", "c1") {
		t.Fatalf("c1 = %+v outdated=%v", c, m.isOutdated("a.txt", "c1"))
	}
	// A resolved outdated comment stays in the outdated bucket.
	if c := m.fileCommentCounts("a.txt"); c.Resolved != 0 || c.Outdated != 2 || c.Open != 0 || c.Total() != 2 {
		t.Fatalf("counts after resolving c1 = %+v", c)
	}
	// Skip to c2 and resolve the remaining one; it stays current too.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	m = nm.(model)
	if m.reattachID != "c2" {
		t.Fatalf("skip from resolved c1 = %q, want c2", m.reattachID)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	m = nm.(model)
	if m.reattachID != "c2" || m.notice != "" {
		t.Fatalf("after resolving c2, current should stay c2: id=%q notice=%q", m.reattachID, m.notice)
	}
	if c := m.fileCommentCounts("a.txt"); c.Resolved != 0 || c.Outdated != 2 || c.Open != 0 || c.Total() != 2 {
		t.Fatalf("counts after resolving c2 = %+v", c)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.reattachID != "" {
		t.Fatalf("esc should exit mode, id=%q", m.reattachID)
	}
}

func TestOutdatedModeDeleteConfirmAndAdvance(t *testing.T) {
	m := outdatedModeModel(t, 2)
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = nm.(model)
	if m.pendingConfirm != confirmDeleteComment || m.reattachID != "c1" {
		t.Fatalf("first d: confirm=%v id=%q", m.pendingConfirm, m.reattachID)
	}
	if _, ok := m.commentByID("a.txt", "c1"); !ok {
		t.Fatal("first d must not delete")
	}
	// Cancel path keeps the comment and the mode.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	m = nm.(model)
	if m.pendingConfirm != confirmNone || m.reattachID != "c1" {
		t.Fatalf("cancel: confirm=%v id=%q", m.pendingConfirm, m.reattachID)
	}
	// Confirm path deletes c1 and advances to c2.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = nm.(model)
	if _, ok := m.commentByID("a.txt", "c1"); ok {
		t.Fatal("second d should delete c1")
	}
	if m.reattachID != "c2" || m.notice != "" {
		t.Fatalf("after delete: id=%q notice=%q", m.reattachID, m.notice)
	}
	// Delete last: exits mode.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = nm.(model)
	if m.reattachID != "" || m.commentCount() != 0 {
		t.Fatalf("after last delete: id=%q count=%d", m.reattachID, m.commentCount())
	}
}

func TestOutdatedModeReattachAdvancesAndExits(t *testing.T) {
	m := outdatedModeModel(t, 2)
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	m.diffCur = 1 // context line new 1
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if m.reattachID != "c2" {
		t.Fatalf("after reattach next id = %q, want c2", m.reattachID)
	}
	if !strings.Contains(m.notice, "reattached c1 to new 1") {
		t.Fatalf("notice = %q", m.notice)
	}
	// Reattach the last one: mode exits.
	m.diffCur = 3 // context line new 3
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if m.reattachID != "" {
		t.Fatalf("mode should exit after last reattach, id=%q", m.reattachID)
	}
	if m.rangeCommentCounts().Outdated != 0 {
		t.Fatalf("outdated remaining = %+v", m.rangeCommentCounts())
	}
	// After exiting, the code viewport is back to full body height.
	if m.diffVisibleRows() != m.bodyHeight() {
		t.Fatalf("rows=%d body=%d", m.diffVisibleRows(), m.bodyHeight())
	}
}

func TestOutdatedModeFooterHints(t *testing.T) {
	m := outdatedModeModel(t, 2)
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	hint := stripANSI(m.pageSpec().Hint(m))
	for _, want := range []string{"attach", "skip", "resolve", "delete", "cancel"} {
		if !strings.Contains(hint, want) {
			t.Fatalf("footer hint missing %q: %q", want, hint)
		}
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = nm.(model)
	hint = stripANSI(m.pageSpec().Hint(m))
	if !strings.Contains(hint, "confirm") || !strings.Contains(hint, "cancel") {
		t.Fatalf("confirm footer hint = %q", hint)
	}
}

func TestOutdatedModeNoticePrecedenceAndNextOrder(t *testing.T) {
	m := outdatedModeModel(t, 3)
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	// Skip to c2, resolve it: x toggles resolved in place and keeps c2 current.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	m = nm.(model)
	if m.reattachID != "c2" {
		t.Fatalf("skip = %q", m.reattachID)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	m = nm.(model)
	if m.reattachID != "c2" {
		t.Fatalf("after resolving c2 current = %q, want c2", m.reattachID)
	}
	if m.notice != "" {
		t.Fatalf("resolve should not add a notice, got %q", m.notice)
	}
	// x again reopens c2 in place.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	m = nm.(model)
	if m.reattachID != "c2" || m.comments["a.txt"]["c2"].Resolved {
		t.Fatalf("reopen c2: id=%q comment=%+v", m.reattachID, m.comments["a.txt"]["c2"])
	}
	text, _ := m.statusBarText()
	if strings.Contains(text, "resolved") || strings.Contains(text, "reopened") {
		t.Fatalf("status bar should not show resolve/reopen notices: %q", text)
	}
	// Conflict rejection notice is visible too.
	m.comments["a.txt"]["c9"] = Comment{ID: "c9", New: 1, Old: 1, Text: "active"}
	m.outdatedComments = map[string]map[string]bool{"a.txt": {"c1": true}}
	m.rebuildDiffDisplay()
	m.diffCur = 1 // context line new 1 with c9
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	text, _ = m.statusBarText()
	if !strings.Contains(text, "already has a comment") {
		t.Fatalf("status bar missing conflict notice: %q", text)
	}
}

func TestOutdatedModeBatchedRepeatCannotDoubleDelete(t *testing.T) {
	m := outdatedModeModel(t, 2)
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	// Arm delete with a single key.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = nm.(model)
	// A batched repeat of "dd" must delete only the current comment (one
	// confirmation); the next one must stay armed, not be deleted silently.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("dd")})
	m = nm.(model)
	if _, ok := m.commentByID("a.txt", "c1"); ok {
		t.Fatal("c1 should be deleted by the confirmed key")
	}
	if _, ok := m.commentByID("a.txt", "c2"); !ok {
		t.Fatal("c2 must not be deleted by a batched repeat")
	}
	if m.reattachID != "c2" {
		t.Fatalf("mode should advance to c2, got %q", m.reattachID)
	}
}

func TestOutdatedModeSkipWhenCurrentNoLongerOutdated(t *testing.T) {
	m := outdatedModeModel(t, 3)
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	// Simulate a reload that made c1 active while the mode still shows it.
	delete(m.outdatedComments["a.txt"], "c1")
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	m = nm.(model)
	if m.reattachID != "c2" {
		t.Fatalf("skip from missing current should land on first target c2, got %q", m.reattachID)
	}
	// Same for S: wraps to the last target c3.
	m.reattachID = "c1"
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'S'}})
	m = nm.(model)
	if m.reattachID != "c3" {
		t.Fatalf("S from missing current should land on last target c3, got %q", m.reattachID)
	}
}

func TestOutdatedModeLoadingHidesInfoCardHeight(t *testing.T) {
	m := outdatedModeModel(t, 1)
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	if m.reattachInfoCardHeight() == 0 {
		t.Fatal("info card height should be non-zero in mode")
	}
	m.diffLoading = true
	if got := m.reattachInfoCardHeight(); got != 0 {
		t.Fatalf("info card height while loading = %d, want 0", got)
	}
	if got := m.diffVisibleRows(); got != m.bodyHeight() {
		t.Fatalf("rows while loading = %d, want body %d", got, m.bodyHeight())
	}
}
