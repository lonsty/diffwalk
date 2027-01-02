package ui

import (
	"strings"
	"testing"
)

// TestDiffBookmarkToggleAndJump: B toggles a bookmark on the current line,
// notices the change, marks the row in the rendered diff, and ' jumps between
// bookmarks in order (with wraparound); ' with no bookmarks shows a notice.
func TestDiffBookmarkToggleAndJump(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width, m.height = 120, 30
	// No bookmarks yet: ' is a no-op with a notice.
	before := m.diffCur
	m = pressDiffKey(m, "'")
	if m.notice != "no bookmarks" || m.diffCur != before {
		t.Fatalf("empty jump: notice=%q cur=%d", m.notice, m.diffCur)
	}
	// Bookmark the added line (index 3, new line 2).
	m.diffCur = 3
	m = pressDiffKey(m, "B")
	if m.notice != "bookmarked a.txt:2" {
		t.Fatalf("bookmark notice = %q", m.notice)
	}
	if !m.lineBookmarked(3) {
		t.Fatal("line 3 should be bookmarked")
	}
	if got := m.bookmarkMarker(3); got == "" || !strings.Contains(got, "⚑") {
		t.Fatalf("marker = %q", got)
	}
	// Bookmark the context line 1 (new line 1).
	m.diffCur = 1
	m = pressDiffKey(m, "B")
	if m.notice != "bookmarked a.txt:1" {
		t.Fatalf("second bookmark notice = %q", m.notice)
	}
	// ' from line 1 (cur anchor new=1) jumps to the next bookmark (new=2).
	m = pressDiffKey(m, "'")
	if m.notice != "" {
		t.Fatalf("jump notice = %q", m.notice)
	}
	if m.diffMeta[m.diffCur].new != 2 {
		t.Fatalf("after jump new line = %d, want 2", m.diffMeta[m.diffCur].new)
	}
	// ' again wraps back to new=1.
	m = pressDiffKey(m, "'")
	if m.diffMeta[m.diffCur].new != 1 {
		t.Fatalf("wrapped jump new line = %d, want 1", m.diffMeta[m.diffCur].new)
	}
	// Toggle off the bookmark on line 1: notice and marker gone.
	m = pressDiffKey(m, "B")
	if m.notice != "unbookmarked a.txt:1" {
		t.Fatalf("unbookmark notice = %q", m.notice)
	}
	if m.lineBookmarked(1) {
		t.Fatal("line 1 should be unbookmarked")
	}
	// A hunk header has nothing to bookmark.
	m.diffCur = 0
	m = pressDiffKey(m, "B")
	if m.notice != "nothing to bookmark on this line" {
		t.Fatalf("hunk bookmark notice = %q", m.notice)
	}
}

// TestDiffBookmarkCrossFileJump: a bookmark in another changed file makes '
// open that file and land on the bookmarked line after its load.
func TestDiffBookmarkCrossFileJump(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width, m.height = 120, 30
	// Bookmark a.txt:2 and b.txt:1 directly (simulating bookmarks made while
	// viewing each file).
	m.bookmarks = map[string]map[string]bool{
		"a.txt": {"n:2": true},
		"b.txt": {"n:1": true},
	}
	m.diffCur = 3 // a.txt new line 2 (the middle bookmark)
	// From a.txt:2 the next bookmark is b.txt:1, which opens b.txt.
	nm, cmd := m.diffBookmarkNext("'")
	m2 := nm.(model)
	if m2.cur != pageDiff || m2.diffPath != "b.txt" {
		t.Fatalf("cross-file jump: cur=%v path=%q", m2.cur, m2.diffPath)
	}
	if !m2.pendingBookmarkSet || m2.pendingBookmark != "n:1" {
		t.Fatalf("pending bookmark = %v %q", m2.pendingBookmarkSet, m2.pendingBookmark)
	}
	_ = cmd
	// Landing the load applies the pending jump to the b.txt line 1 row.
	lines := []string{
		"@@ -1,1 +1,1 @@",
		"  1 ⋮  1 │beta changed",
	}
	m2.applyDiffLoaded(lines, "@@ -1,1 +1,1 @@\n beta changed\n")
	if m2.pendingBookmarkSet {
		t.Fatal("pending bookmark should be consumed by applyDiffLoaded")
	}
	mt := m2.diffMeta[m2.diffCur]
	if mt.new != 1 && mt.old != 1 {
		t.Fatalf("landed on old=%d new=%d, want b.txt line 1", mt.old, mt.new)
	}
}

// TestDiffBookmarkKeymapDocs: the keymap documents B and '.
func TestDiffBookmarkKeymapDocs(t *testing.T) {
	for _, id := range []string{"diff-bookmark", "diff-bookmark-next"} {
		found := false
		for _, e := range keymap {
			if e.ID == id {
				found = true
			}
		}
		if !found {
			t.Fatalf("keymap entry %s missing", id)
		}
	}
}

// TestDiffBookmarkPendingClearedOnOtherFile: a pending cross-file bookmark
// jump is dropped when another file opens before it lands, so the wrong file
// never gets a stray jump or notice.
func TestDiffBookmarkPendingClearedOnOtherFile(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width, m.height = 120, 30
	m.bookmarks = map[string]map[string]bool{"b.txt": {"n:1": true}}
	m.pendingBookmark = "n:1"
	m.pendingBookmarkPath = "pkg/x_test.go"
	m.pendingBookmarkSet = true
	// Open a different changed file (b.txt is in the fixture).
	node := m.findTreeNodeForPath("b.txt")
	if node == nil {
		t.Fatal("fixture missing b.txt")
	}
	m.openDiff(node)
	if m.pendingBookmarkSet {
		t.Fatal("pending bookmark survived opening another file")
	}
	// Loading that file must not apply the stale jump notice.
	m.applyDiffLoaded([]string{"@@ -1,1 +1,1 @@", "  1 ⋮  1 │changed"}, "@@ -1,1 +1,1 @@\n changed\n")
	if m.notice != "" {
		t.Fatalf("stale bookmark notice = %q", m.notice)
	}
}

// TestDiffFooterBookmarkCount: the diff footer's bookmark hint shows the
// number of bookmarks in the current file and drops the count at zero.
func TestDiffFooterBookmarkCount(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width, m.height = 120, 30
	hint := m.pageSpec().Hint(m)
	if !strings.Contains(hint, "bookmark") || strings.Contains(hint, "bookmark (") {
		t.Fatalf("baseline hint = %q", hint)
	}
	// Bookmark one line of a.txt: the footer count appears immediately.
	m.diffCur = 3
	m = pressDiffKey(m, "B")
	if h := m.pageSpec().Hint(m); !strings.Contains(h, "bookmark (1)") {
		t.Fatalf("after one bookmark hint = %q", h)
	}
	m.diffCur = 1
	m = pressDiffKey(m, "B")
	if h := m.pageSpec().Hint(m); !strings.Contains(h, "bookmark (2)") {
		t.Fatalf("after two bookmarks hint = %q", h)
	}
	// A different file with one bookmark shows its own count.
	m.bookmarks["b.txt"] = map[string]bool{"n:1": true}
	m.diffPath = "b.txt"
	if h := m.pageSpec().Hint(m); !strings.Contains(h, "bookmark (1)") {
		t.Fatalf("b.txt hint = %q", h)
	}
	// Unbookmarking the only line in b.txt restores the bare hint.
	delete(m.bookmarks, "b.txt")
	if h := m.pageSpec().Hint(m); strings.Contains(h, "bookmark (") {
		t.Fatalf("no-bookmark file hint = %q", h)
	}
}
