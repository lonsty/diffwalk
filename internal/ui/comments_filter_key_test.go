package ui

import (
	"strings"
	"testing"
)

// TestCommentsUnresolvedFilterKey drives the f key on the comments overview:
// from all it narrows to unresolved (open + outdated), and pressing f again
// restores all rows; s/S cycling keeps its order.
func TestCommentsUnresolvedFilterKey(t *testing.T) {
	m, _ := overviewFilterModel(t)
	m = pressKey(m, "C")
	total := len(m.commentsVisibleCached())
	if total < 2 {
		t.Fatalf("fixture has %d visible comments, want >= 2", total)
	}
	if m.commentsPage.stateFilter != commentsFilterAll {
		t.Fatalf("initial state filter = %v", m.commentsPage.stateFilter)
	}
	m = pressKey(m, "f")
	if m.commentsPage.stateFilter != commentsFilterUnresolved {
		t.Fatalf("f from all = %v, want unresolved", m.commentsPage.stateFilter)
	}
	vis := m.commentsVisibleCached()
	for _, row := range vis {
		st := m.commentRowStatus(row)
		if st == "resolved" {
			t.Fatalf("f filter kept resolved row: %+v", row)
		}
	}
	if len(vis) >= total {
		t.Fatalf("unresolved rows = %d, total = %d, want fewer than all", len(vis), total)
	}
	m = pressKey(m, "f")
	if m.commentsPage.stateFilter != commentsFilterAll {
		t.Fatalf("f from unresolved = %v, want all", m.commentsPage.stateFilter)
	}
	if got := len(m.commentsVisibleCached()); got != total {
		t.Fatalf("visible after toggle back = %d, want %d", got, total)
	}
	// s cycles all -> open (f does not disturb the cycle order).
	m = pressKey(m, "s")
	if m.commentsPage.stateFilter != commentsFilterOpen {
		t.Fatalf("s from all = %v, want open", m.commentsPage.stateFilter)
	}
	// f from any non-all state returns to all; from all it goes to unresolved.
	m = pressKey(m, "f")
	if m.commentsPage.stateFilter != commentsFilterAll {
		t.Fatalf("f from open = %v, want all", m.commentsPage.stateFilter)
	}
	m = pressKey(m, "f")
	if m.commentsPage.stateFilter != commentsFilterUnresolved {
		t.Fatalf("f from all = %v, want unresolved", m.commentsPage.stateFilter)
	}
	m = pressKey(m, "f")
	if m.commentsPage.stateFilter != commentsFilterAll {
		t.Fatalf("f from unresolved = %v, want all", m.commentsPage.stateFilter)
	}
	// The keymap documents f.
	found := false
	for _, e := range keymap {
		if e.ID == "comments-unresolved-filter" {
			found = true
			if e.Keys != "f" || !strings.Contains(e.Long, "unresolved") {
				t.Fatalf("entry = %+v", e)
			}
		}
	}
	if !found {
		t.Fatal("keymap entry comments-unresolved-filter missing")
	}
}
