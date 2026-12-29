package ui

import (
	"testing"

	"github.com/lonsty/diffwalk/internal/comment"
	"github.com/lonsty/diffwalk/internal/store"
)

// TestAnchorIndexReflectsCommentMutations guards that the anchor index stays
// in sync with every comment mutation path: create, delete, resolve toggle,
// reattach and reload all produce the right attachment on the next rebuild.
func TestAnchorIndexReflectsCommentMutations(t *testing.T) {
	_, m := newModelRepo(t)
	m.actor = store.Actor{Name: "ann", Source: comment.SourceHuman}
	m.cur = pageDiff
	m.diffPath = "a.txt"
	m.diffFile = &m.files[0]
	m.applyDiffLoaded(unifiedLines(), "")

	// Create two comments on different lines.
	m.diffCur = 3
	m.setComment(0, 2, "TWO", "root")
	m.diffCur = 1
	m.setComment(1, 1, "one", "first")
	m.rebuildDiffDisplay()
	c1, ok1 := m.commentFor(0, 2)
	c2, ok2 := m.commentFor(1, 1)
	if !ok1 || !ok2 || c1.ID == c2.ID {
		t.Fatalf("comments after create: %+v %+v", c1, c2)
	}
	if _, ok := m.commentFor(2, 0); ok {
		t.Fatal("uncommented line must have no comment")
	}

	// Resolve toggle keeps the comment attached at its anchor.
	m.diffCur = 1
	if resolved, found := m.toggleCommentResolved(); !found || !resolved {
		t.Fatalf("resolve toggle: resolved=%v found=%v", resolved, found)
	}
	m.rebuildDiffDisplay()
	if got, ok := m.commentFor(1, 1); !ok || !got.Resolved {
		t.Fatalf("after resolve: %+v ok=%v", got, ok)
	}

	// Delete one comment: its anchor disappears, the other remains.
	m.applyDelete(c2)
	m.rebuildDiffDisplay()
	if _, ok := m.commentFor(1, 1); ok {
		t.Fatal("deleted comment still attached")
	}
	if got, ok := m.commentFor(0, 2); !ok || got.ID != c1.ID {
		t.Fatalf("remaining comment = %+v ok=%v", got, ok)
	}

	// Reattach moves the comment to a new anchor.
	m.comments["a.txt"][c1.ID] = Comment{ID: c1.ID, Path: "a.txt", Old: 0, New: 3, Quote: "TWO", Messages: c1.Messages}
	m.outdatedComments = nil
	m.invalidateAnchorIndex()
	m.rebuildDiffDisplay()
	if _, ok := m.commentFor(0, 2); ok {
		t.Fatal("old anchor still attached after move")
	}
	if _, ok := m.commentFor(0, 3); !ok {
		t.Fatal("new anchor missing after move")
	}

	// External delete + reread: the index must follow the reread set.
	c := m.comments["a.txt"][c1.ID]
	if err := m.store.DeleteComment(c.ID); err != nil {
		t.Fatal(err)
	}
	m.rereadComments()
	m.rebuildDiffDisplay()
	if _, ok := m.commentFor(0, 3); ok {
		t.Fatal("externally deleted comment still attached after reread")
	}
}

// TestAnchorIndexLookupMatchesScan guards the indexed lookup returns the same
// comment the linear scan would for every anchor shape, and skips outdated
// comments.
func TestAnchorIndexLookupMatchesScan(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.comments = map[string]map[string]Comment{
		"a.txt": {
			"n1": {ID: "n1", New: 1, Messages: []Message{{Seq: 1, Body: "one"}}},
			"o2": {ID: "o2", Old: 2, Messages: []Message{{Seq: 1, Body: "old two"}}},
		},
	}
	m.outdatedComments = map[string]map[string]bool{"a.txt": {"o2": true}}
	m.rebuildDiffDisplay()
	if m.anchorIndex == nil {
		t.Fatal("rebuildDiffDisplay did not build the anchor index")
	}
	if c, ok := m.commentFor(0, 1); !ok || c.ID != "n1" {
		t.Fatalf("new-side lookup = %+v ok=%v", c, ok)
	}
	if _, ok := m.commentFor(2, 0); ok {
		t.Fatal("outdated comment must not be returned")
	}
	if _, ok := m.commentFor(9, 9); ok {
		t.Fatal("unknown anchor must not match")
	}
	// Same result without an index (fallback scan).
	m.anchorIndex = nil
	if c, ok := m.commentFor(0, 1); !ok || c.ID != "n1" {
		t.Fatalf("fallback lookup = %+v ok=%v", c, ok)
	}
}
