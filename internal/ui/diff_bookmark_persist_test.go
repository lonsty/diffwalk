package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/git"
)

// TestDiffBookmarkPersistsAcrossReload guards a bookmark toggled with B is
// stored for the current scope and restored by a fresh model's reload
// (simulating a restart); toggling it off removes the stored row.
func TestDiffBookmarkPersistsAcrossReload(t *testing.T) {
	repo, _ := newModelRepo(t)
	m, err := New(repo, "HEAD", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	m.width, m.height = 100, 30
	m.cur = pageDiff
	m.diffPath = "a.txt"
	m.base = m.base.Resolved(m.repo)
	m.head = m.head.Resolved(m.repo)
	m.applyDiffLoaded(unifiedLines(), "")
	// Move to a commentable line and bookmark it.
	lineIdx := -1
	for i, mt := range m.diffMeta {
		if mt.commentable {
			lineIdx = i
			break
		}
	}
	if lineIdx < 0 {
		t.Fatal("fixture has no commentable line")
	}
	m.diffCur = lineIdx
	m = pressDiffKey(m, "B")
	if !strings.HasPrefix(m.notice, "bookmarked ") {
		t.Fatalf("bookmark notice = %q", m.notice)
	}
	wantKey := anchorKey(m.diffMeta[lineIdx].old, m.diffMeta[lineIdx].new)
	if !m.bookmarks["a.txt"][wantKey] {
		t.Fatalf("bookmark missing in memory: %+v", m.bookmarks)
	}
	// A fresh model for the same repo sees the stored bookmark after reload.
	m2, err := New(repo, "HEAD", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	m2.width, m2.height = 100, 30
	if err := m2.Reload(); err != nil {
		t.Fatal(err)
	}
	if !m2.bookmarks["a.txt"][wantKey] {
		t.Fatalf("bookmark not restored after reload: %+v", m2.bookmarks)
	}
	// Toggling it off removes the stored row; a fresh reload sees none.
	m = pressDiffKey(m, "B")
	if !strings.HasPrefix(m.notice, "unbookmarked ") {
		t.Fatalf("unbookmark notice = %q", m.notice)
	}
	m3, err := New(repo, "HEAD", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	m3.width, m3.height = 100, 30
	if err := m3.Reload(); err != nil {
		t.Fatal(err)
	}
	if m3.bookmarks["a.txt"][wantKey] {
		t.Fatalf("unbookmark not persisted: %+v", m3.bookmarks)
	}
}

// TestDiffBookmarkMemoryOnlyWithoutStore guards bookmarks keep working in
// memory when the review store is unavailable.
func TestDiffBookmarkMemoryOnlyWithoutStore(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width, m.height = 120, 30
	m.store = nil
	m.diffCur = 3
	m = pressDiffKey(m, "B")
	if !m.lineBookmarked(3) {
		t.Fatal("bookmark should work in memory without a store")
	}
}

// TestReviewStoreBookmarksRoundTrip guards the UI store wrapper exposes the
// persisted bookmarks for a scope key.
func TestReviewStoreBookmarksRoundTrip(t *testing.T) {
	repo, _ := setupStoreRepo(t)
	key := keyFor(repo, git.CompareTwoDot, git.Ref{Branch: "HEAD"}, git.Ref{})
	s := NewReviewStore(repo)
	s.SetBookmark(key, "", git.CompareTwoDot, "range", "a.txt", "n:1", true)
	if got := NewReviewStore(repo).LoadBookmarks(key); !got["a.txt"]["n:1"] {
		t.Fatalf("bookmark not persisted: %+v", got)
	}
	s.SetBookmark(key, "", git.CompareTwoDot, "range", "a.txt", "n:1", false)
	if got := NewReviewStore(repo).LoadBookmarks(key); len(got) != 0 {
		t.Fatalf("bookmark not removed: %+v", got)
	}
}

// TestDiffBookmarkSurvivesAsyncReload guards an async reload (the r key path
// through reloadCmd/reloadMsg) copies the stored bookmarks through instead of
// clearing them, and that a nil-store model keeps its in-memory bookmarks
// across a reload.
func TestDiffBookmarkSurvivesAsyncReload(t *testing.T) {
	repo, _ := newModelRepo(t)
	m, err := New(repo, "HEAD", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	m.width, m.height = 100, 30
	m.cur = pageDiff
	m.diffPath = "a.txt"
	m.base = m.base.Resolved(m.repo)
	m.head = m.head.Resolved(m.repo)
	m.applyDiffLoaded(unifiedLines(), "")
	lineIdx := -1
	for i, mt := range m.diffMeta {
		if mt.commentable {
			lineIdx = i
			break
		}
	}
	if lineIdx < 0 {
		t.Fatal("fixture has no commentable line")
	}
	m.diffCur = lineIdx
	m = pressDiffKey(m, "B")
	if !strings.HasPrefix(m.notice, "bookmarked ") {
		t.Fatalf("bookmark notice = %q", m.notice)
	}
	wantKey := anchorKey(m.diffMeta[lineIdx].old, m.diffMeta[lineIdx].new)
	// Async reload (the r key) must keep the stored bookmark.
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	m = runCmd(nm.(model), cmd)
	if !m.bookmarks["a.txt"][wantKey] {
		t.Fatalf("async reload dropped bookmark: %+v", m.bookmarks)
	}
	// A nil-store model keeps its in-memory bookmarks across a reload too.
	mem := diffModelWithLines(t, unifiedLines())
	mem.store = nil
	mem.width, mem.height = 120, 30
	mem.diffCur = lineIdx
	mem = pressDiffKey(mem, "B")
	memKey := anchorKey(mem.diffMeta[lineIdx].old, mem.diffMeta[lineIdx].new)
	if err := mem.Reload(); err != nil {
		t.Fatal(err)
	}
	if !mem.bookmarks["a.txt"][memKey] {
		t.Fatalf("nil-store reload wiped memory bookmarks: %+v", mem.bookmarks)
	}
}
