package ui

import (
	"strings"
	"testing"
)

func TestCommentCardBodyRowsReusedInViewDiff(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width, m.height = 100, 30
	m.opts.Icons = false
	m.comments = map[string]map[string]Comment{
		"a.txt": {
			"c1": {
				ID: "c1", New: 1, Author: "alice",
				Messages: []Message{
					{Seq: 1, Author: "alice", Body: "first line of a longer comment body that wraps maybe\nsecond explicit line"},
					{Seq: 2, Author: "bob", Body: "reply body"},
				},
			},
		},
	}
	m.outdatedComments = nil
	m.rebuildDiffDisplay()
	// Find the comment card rows in the display list.
	var idxs []int
	for i, d := range m.diffDisplay {
		if d.isComment {
			idxs = append(idxs, i)
		}
	}
	if len(idxs) < 4 {
		t.Fatalf("expected multi-row card, got %d rows", len(idxs))
	}
	// Render each card row through the old per-row path and through the
	// view-level reused path; the rendered lines must be identical.
	inner := commentContentWidth(m.commentCardWidth())
	rows := m.commentCardBodyRows(m.diffDisplay[idxs[0]].comment, inner)
	for k, idx := range idxs {
		d := m.diffDisplay[idx]
		hovered := k%2 == 0
		want := m.renderCommentCardRow(d, m.commentCardWidth(), hovered)
		if d.cardRow > 0 && d.cardRow < d.cardRows-1 {
			got := m.renderCommentCardBodyRow(d, m.commentCardWidth(), hovered, inner, rows)
			if got != want {
				t.Fatalf("row %d mismatch:\n got=%q\nwant=%q", d.cardRow, got, want)
			}
		}
	}
	// The full view renders the card and includes the reply divider author.
	out := stripANSI(m.View())
	if !strings.Contains(out, "bob") {
		t.Fatalf("view missing reply divider:\n%s", out)
	}
	// Content change: the reused path must reflect the new body.
	c := m.comments["a.txt"]["c1"]
	c.Messages[0].Body = "changed body line"
	m.comments["a.txt"]["c1"] = c
	m.rebuildDiffDisplay()
	out = stripANSI(m.View())
	if !strings.Contains(out, "changed body line") {
		t.Fatalf("view missing changed body:\n%s", out)
	}
	if strings.Contains(out, "first line of a longer comment body") {
		t.Fatalf("view kept stale body:\n%s", out)
	}
}
