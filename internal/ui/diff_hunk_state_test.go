package ui

import (
	"strings"
	"testing"
)

var hunkStateLines = []string{
	"@@ -1,2 +1,2 @@",
	"  1 ⋮  1 │one",
	"  2 ⋮    │two",
	"    ⋮  2 │TWO",
	"@@ -10,2 +10,2 @@",
	" 10 ⋮ 10 │ten",
	" 11 ⋮    │eleven",
	"    ⋮ 11 │ELEVEN",
}

func hunkModel(t *testing.T) model {
	t.Helper()
	m := diffModelWithLines(t, hunkStateLines)
	m.width, m.height = 120, 30
	return m
}

// TestDiffHunkJumpBoundaryNotices guards jumpHunk reports a status notice when
// already at the first/last hunk and does not move the cursor.
func TestDiffHunkJumpBoundaryNotices(t *testing.T) {
	m := hunkModel(t)
	m.diffCur = m.diffHunks[0]
	m = pressDiffKey(m, "[")
	if m.notice != "already at first hunk" {
		t.Fatalf("first-hunk notice = %q", m.notice)
	}
	if m.diffCur != m.diffHunks[0] {
		t.Fatalf("cursor moved on boundary: %d", m.diffCur)
	}
	last := m.diffHunks[len(m.diffHunks)-1]
	m.diffCur = last
	m = pressDiffKey(m, "]")
	if m.notice != "already at last hunk" {
		t.Fatalf("last-hunk notice = %q", m.notice)
	}
	if m.diffCur != last {
		t.Fatalf("cursor moved on last boundary: %d", m.diffCur)
	}
}

// TestDiffHunkJumpNoHunksNotice guards a file with no hunks reports the empty
// state instead of failing silently.
func TestDiffHunkJumpNoHunksNotice(t *testing.T) {
	lines := []string{
		"  1 ⋮  1 │one",
		"  2 ⋮  2 │two",
	}
	m := diffModelWithLines(t, lines)
	m.width, m.height = 100, 20
	m.diffHunks = nil
	m.diffCur = 1
	m = pressDiffKey(m, "]")
	if m.notice != "no hunks in this file" {
		t.Fatalf("no-hunks notice = %q", m.notice)
	}
	if m.diffCur != 1 {
		t.Fatalf("cursor moved without hunks: %d", m.diffCur)
	}
}

// TestDiffHunkWholeFileTreatedAsNoHunks guards the whole-file view (its single
// wide-context @@ header is not navigable) reports no hunks for ]/[ and omits
// the hunk title segment.
func TestDiffHunkWholeFileTreatedAsNoHunks(t *testing.T) {
	m := hunkModel(t)
	m.diffFull = true
	m.diffCur = m.diffHunks[0]
	if _, _, ok := m.diffCurrentHunkNumber(); ok {
		t.Fatal("whole-file view must not report a hunk number")
	}
	if title := stripANSI(m.pageSpec().Title(m)); strings.Contains(title, "hunk ") {
		t.Fatalf("whole-file title = %q", title)
	}
	m = pressDiffKey(m, "]")
	if m.notice != "no hunks in this file" {
		t.Fatalf("whole-file ] notice = %q", m.notice)
	}
	if m.diffCur != m.diffHunks[0] {
		t.Fatalf("whole-file ] moved cursor: %d", m.diffCur)
	}
}

// TestDiffHunkNumberAndTitle guards the title segment hunk K/N tracks the
// cursor and disappears above the first hunk or with no hunks.
func TestDiffHunkNumberAndTitle(t *testing.T) {
	m := hunkModel(t)
	if len(m.diffHunks) < 2 {
		t.Fatalf("setup: need 2+ hunks, got %v", m.diffHunks)
	}
	m.diffCur = m.diffHunks[0]
	if num, total, ok := m.diffCurrentHunkNumber(); !ok || num != 1 || total != len(m.diffHunks) {
		t.Fatalf("first hunk number = %d/%d ok=%v", num, total, ok)
	}
	if title := stripANSI(m.pageSpec().Title(m)); !strings.Contains(title, "hunk 1/"+itoa(len(m.diffHunks))) {
		t.Fatalf("first-hunk title = %q", title)
	}
	m.diffCur = m.diffHunks[1]
	if title := stripANSI(m.pageSpec().Title(m)); !strings.Contains(title, "hunk 2/"+itoa(len(m.diffHunks))) {
		t.Fatalf("second-hunk title = %q", title)
	}
	// A cursor above the first hunk header has no number and no title segment.
	if m.diffHunks[0] > 0 {
		m.diffCur = 0
		if _, _, ok := m.diffCurrentHunkNumber(); ok {
			t.Fatalf("cursor above first hunk should have no number")
		}
		if title := stripANSI(m.pageSpec().Title(m)); strings.Contains(title, "hunk ") {
			t.Fatalf("title above first hunk = %q", title)
		}
	}
	// Moving to the next hunk clears a prior boundary notice.
	m.diffCur = m.diffHunks[0]
	m = pressDiffKey(m, "[")
	if m.notice == "" {
		t.Fatal("setup: expected boundary notice")
	}
	m = pressDiffKey(m, "]")
	if m.notice != "" {
		t.Fatalf("successful jump left a notice: %q", m.notice)
	}
	if m.diffCur != m.diffHunks[1] {
		t.Fatalf("next hunk cursor = %d, want %d", m.diffCur, m.diffHunks[1])
	}
}

// TestDiffHunkTitleSegmentClippedOnNarrowWidth guards the hunk segment is a
// plain detail segment that the title fitter may drop on narrow terminals
// without overflowing.
func TestDiffHunkTitleSegmentClippedOnNarrowWidth(t *testing.T) {
	m := hunkModel(t)
	m.width = 40
	m.diffCur = m.diffHunks[0]
	// The page's Title is the full logical title; the header clips it to the
	// budget when rendered. Check the rendered header instead.
	// The rendered header row stays within the terminal width.
	header := stripANSI(strings.Split(m.View(), "\n")[0])
	if vw(header) > m.width {
		t.Fatalf("narrow header overflows %d: %q", m.width, header)
	}
}
