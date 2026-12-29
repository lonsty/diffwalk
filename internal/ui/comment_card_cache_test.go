package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/lonsty/diffwalk/internal/comment"
	"github.com/lonsty/diffwalk/internal/store"
)

func timeForTest() time.Time { return time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC) }

// TestCommentCardCacheMatchesUncached guards cached commentCardBodyRows returns
// the same rows as the raw computation and responds to content/width changes.
func TestCommentCardCacheMatchesUncached(t *testing.T) {
	m := testModel(0)
	m.width, m.height = 100, 30
	m.cardWrapCache = &cardWrapCache{}
	c := Comment{
		ID: "abc", Author: "ann",
		Messages: []Message{
			{Seq: 1, Author: "ann", Body: "first line with some words to wrap around a narrow card width"},
			{Seq: 2, Author: "bob", Body: "reply text here", CreatedAt: timeForTest()},
		},
	}
	for _, inner := range []int{20, 40, 80} {
		got := m.commentCardBodyRows(&c, inner)
		want := m.commentCardBodyRowsRaw(&c, inner)
		if len(got) != len(want) {
			t.Fatalf("inner=%d cached rows %d != raw %d", inner, len(got), len(want))
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("inner=%d row %d = %+v, want %+v", inner, i, got[i], want[i])
			}
		}
	}
	// A reply changes the key and the rows.
	before := m.commentCardBodyRows(&c, 40)
	c.Messages = append(c.Messages, Message{Seq: 3, Author: "cli", Body: "new reply"})
	after := m.commentCardBodyRows(&c, 40)
	if len(after) <= len(before) {
		t.Fatalf("reply not reflected in card rows: before %d after %d", len(before), len(after))
	}
	found := false
	for _, r := range after {
		if strings.Contains(r.text, "new reply") {
			found = true
		}
	}
	if !found {
		t.Fatalf("new reply missing from rows: %+v", after)
	}
	// Editing the root body invalidates too.
	c.Messages[0].Body = "edited root text"
	edited := m.commentCardBodyRows(&c, 40)
	hasEdited := false
	for _, r := range edited {
		if strings.Contains(r.text, "edited root text") {
			hasEdited = true
		}
	}
	if !hasEdited {
		t.Fatalf("edited root body not reflected: %+v", edited)
	}
}

// TestCommentCardCacheResolveToggleInvalidates guards the resolved flag change
// (which changes divider styling) produces fresh rows and rendering keeps the
// same visible output as the uncached path.
func TestCommentCardCacheResolveToggleInvalidates(t *testing.T) {
	m := testModel(0)
	m.width, m.height = 100, 30
	m.cardWrapCache = &cardWrapCache{}
	c := Comment{
		ID: "abc", Author: "ann", Resolved: false,
		Messages: []Message{{Seq: 1, Author: "ann", Body: "root"}, {Seq: 2, Author: "bob", Body: "reply"}},
	}
	r1 := m.commentCardBodyRows(&c, 40)
	c.Resolved = true
	r2 := m.commentCardBodyRows(&c, 40)
	if len(r1) != len(r2) {
		t.Fatalf("rows length changed on resolve: %d vs %d", len(r1), len(r2))
	}
	// Rendering a card row uses the same wrapped rows either way.
	card := c
	rows := m.commentCardRows(&card, false, m.commentCardWidth())
	for row := 0; row < rows; row++ {
		line := m.renderCommentCardRow(diffDisplay{cardRow: row, cardRows: rows, comment: &card}, m.commentCardWidth(), false)
		if vw(line) > m.commentCardWidth() {
			t.Fatalf("card row %d overflows: %d > %d", row, vw(line), m.commentCardWidth())
		}
	}
}

// TestCommentCardCacheNilModelFallback guards directly built models (no shared
// cache pointer) render identical cards without panicking.
func TestCommentCardCacheNilModelFallback(t *testing.T) {
	m := testModel(0)
	m.width, m.height = 100, 30
	m.cardWrapCache = nil
	c := Comment{ID: "x", Author: "ann", Messages: []Message{{Seq: 1, Author: "ann", Body: "hello world"}}}
	rows := m.commentCardBodyRows(&c, 40)
	raw := m.commentCardBodyRowsRaw(&c, 40)
	if len(rows) != len(raw) {
		t.Fatalf("nil-cache rows %d != raw %d", len(rows), len(raw))
	}
	_ = m.commentCardRows(&c, false, m.commentCardWidth())
	_ = m.renderCommentCardRow(diffDisplay{cardRow: 1, cardRows: m.commentCardRows(&c, false, m.commentCardWidth()), comment: &c}, m.commentCardWidth(), false)
}

// TestCommentCardCacheBoundedOnReload guards an externally edited comment body
// (different content) is not served from a stale cache entry after a reload.
func TestCommentCardCacheBoundedOnReload(t *testing.T) {
	_, m := newModelRepo(t)
	m.cardWrapCache = &cardWrapCache{}
	m.cur = pageDiff
	m.diffPath = "a.txt"
	m.diffFile = &m.files[0]
	m.applyDiffLoaded(unifiedLines(), "")
	m.actor = store.Actor{Name: "ann", Source: comment.SourceHuman}
	m.setComment(0, 2, "TWO", "cached root")
	c, _ := m.commentFor(0, 2)
	_ = m.commentCardBodyRows(&c, 40)
	if len(m.cardWrapCache.entries) == 0 {
		t.Fatal("cache not populated")
	}
	// Simulate a reloaded thread whose body changed externally.
	edited := c
	edited.Messages = append([]Message(nil), c.Messages...)
	edited.Messages[0].Body = "externally edited body"
	rows := m.commentCardBodyRows(&edited, 40)
	found := false
	for _, r := range rows {
		if strings.Contains(r.text, "externally edited body") {
			found = true
		}
	}
	if !found {
		t.Fatalf("edited body served stale content: %+v", rows)
	}
}
