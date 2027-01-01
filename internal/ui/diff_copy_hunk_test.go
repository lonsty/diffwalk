package ui

import (
	"bytes"
	"strings"
	"testing"
)

const twoHunkRaw = `diff --git a/a.txt b/a.txt
index 1111111..2222222 100644
--- a/a.txt
+++ b/a.txt
@@ -1,3 +1,3 @@
 one
-two
+TWO
 three
@@ -10,3 +10,3 @@
 ten
-eleven
+ELEVEN
 twelve
`

// TestDiffCopyHunkAndDiff: H copies the raw hunk under the cursor (header plus
// its lines, no file headers, no decoration) and D copies the whole raw diff.
func TestDiffCopyHunkAndDiff(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	var buf bytes.Buffer
	m.clipOut = &buf
	lines := []string{
		"@@ -1,3 +1,3 @@",
		"  1 ⋮  1 │one",
		"  2 ⋮    │two",
		"    ⋮  2 │TWO",
		"  3 ⋮  3 │three",
		"@@ -10,3 +10,3 @@",
		" 10 ⋮ 10 │ten",
		" 11 ⋮    │eleven",
		"    ⋮ 11 │ELEVEN",
		" 12 ⋮ 12 │twelve",
	}
	m.applyDiffLoaded(lines, twoHunkRaw)
	// Second hunk: cursor on the added ELEVEN line (row 8, new line 11).
	m.diffCur = 8
	m = pressDiffKey(m, "H")
	want := "@@ -10,3 +10,3 @@\n ten\n-eleven\n+ELEVEN\n twelve\n"
	if got := buf.String(); got != clipboardSequence(want) {
		t.Fatalf("hunk clipboard = %q, want %q", got, clipboardSequence(want))
	}
	if !strings.Contains(m.notice, "copied a.txt hunk @@10,10") {
		t.Fatalf("hunk notice = %q", m.notice)
	}
	if !strings.Contains(m.notice, "(47 chars)") {
		t.Fatalf("hunk notice chars = %q", m.notice)
	}
	// First hunk: cursor on its header row copies that hunk.
	buf.Reset()
	m.diffCur = 0
	m = pressDiffKey(m, "H")
	want1 := "@@ -1,3 +1,3 @@\n one\n-two\n+TWO\n three\n"
	if got := buf.String(); got != clipboardSequence(want1) {
		t.Fatalf("first hunk clipboard = %q", got)
	}
	if !strings.Contains(m.notice, "copied a.txt hunk @@1,1") {
		t.Fatalf("first hunk notice = %q", m.notice)
	}
	// D copies the complete raw diff (without a trailing newline).
	buf.Reset()
	m = pressDiffKey(m, "D")
	wantDiff := strings.TrimSuffix(twoHunkRaw, "\n")
	if got := buf.String(); got != clipboardSequence(wantDiff) {
		t.Fatalf("diff clipboard = %q", got)
	}
	if !strings.Contains(m.notice, "copied diff a.txt") {
		t.Fatalf("diff notice = %q", m.notice)
	}
}

// TestDiffCopyHunkGuards: no raw diff or no path copies nothing and notices.
func TestDiffCopyHunkGuards(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	var buf bytes.Buffer
	m.clipOut = &buf
	// diffModelWithLines loads with an empty raw diff.
	m.diffCur = 1
	m = pressDiffKey(m, "H")
	if buf.Len() != 0 || m.notice != "nothing to copy in this hunk" {
		t.Fatalf("no raw H: buf=%q notice=%q", buf.String(), m.notice)
	}
	m = pressDiffKey(m, "D")
	if buf.Len() != 0 || m.notice != "nothing to copy" {
		t.Fatalf("no raw D: buf=%q notice=%q", buf.String(), m.notice)
	}
	// Raw diff present but file path cleared.
	m.applyDiffLoaded(unifiedLines(), twoHunkRaw)
	m.diffPath = ""
	buf.Reset()
	m = pressDiffKey(m, "D")
	if buf.Len() != 0 || m.notice != "nothing to copy" {
		t.Fatalf("empty path D: buf=%q notice=%q", buf.String(), m.notice)
	}
	// H still copies the hunk without a path (label falls back to the hunk).
	// unifiedLines() has one rendered hunk while twoHunkRaw has two; align the
	// raw hunks so the count guard allows the copy.
	m.diffRawHunks = m.diffRawHunks[:1]
	buf.Reset()
	m.diffCur = 1
	m = pressDiffKey(m, "H")
	if got := buf.String(); got != clipboardSequence("@@ -1,3 +1,3 @@\n one\n-two\n+TWO\n three\n") {
		t.Fatalf("empty path H clipboard = %q", got)
	}
	if !strings.Contains(m.notice, "hunk @@1,1") {
		t.Fatalf("empty path H notice = %q", m.notice)
	}
	// Cursor above the first hunk header: nothing to copy in this hunk.
	m.diffHunks = []int{4, 6}
	buf.Reset()
	m.diffCur = 0
	m = pressDiffKey(m, "H")
	if buf.Len() != 0 || m.notice != "nothing to copy in this hunk" {
		t.Fatalf("above first hunk: buf=%q notice=%q", buf.String(), m.notice)
	}
}

// TestParseRawDiffHunks: hunks split on @@ headers, file metadata dropped,
// and an empty or hunk-less raw diff yields no hunks.
func TestParseRawDiffHunks(t *testing.T) {
	got := parseRawDiffHunks(twoHunkRaw)
	if len(got) != 2 {
		t.Fatalf("hunks = %d %q", len(got), got)
	}
	if !strings.HasPrefix(got[0], "@@ -1,3 +1,3 @@\n") || !strings.HasSuffix(got[0], " three\n") {
		t.Fatalf("hunk 0 = %q", got[0])
	}
	if strings.Contains(got[0], "diff --git") || strings.Contains(got[0], "--- a/a.txt") {
		t.Fatalf("hunk 0 has file headers: %q", got[0])
	}
	if !strings.HasPrefix(got[1], "@@ -10,3 +10,3 @@\n") || !strings.HasSuffix(got[1], " twelve\n") {
		t.Fatalf("hunk 1 = %q", got[1])
	}
	if parseRawDiffHunks("") != nil {
		t.Fatal("empty raw diff should yield nil")
	}
	if hs := parseRawDiffHunks("diff --git a/a b/a\nindex 1..2 100644\n"); len(hs) != 0 {
		t.Fatalf("hunk-less diff = %q", hs)
	}
}

// TestDiffCopyHunkKeymapDocs: the keymap entries exist with their descriptions.
func TestDiffCopyHunkKeymapDocs(t *testing.T) {
	byID := map[string]keyEntry{}
	for _, e := range keymap {
		byID[e.ID] = e
	}
	h, ok := byID["diff-copy-hunk"]
	if !ok || h.Keys != "H" || !strings.Contains(h.Long, "hunk") {
		t.Fatalf("diff-copy-hunk = %+v", h)
	}
	d, ok := byID["diff-copy-diff"]
	if !ok || d.Keys != "D" || !strings.Contains(d.Long, "raw diff") {
		t.Fatalf("diff-copy-diff = %+v", d)
	}
}

// TestParseRawDiffHunksHeaderShape: a body line starting with "@@" (e.g. an
// added line whose content begins with "@@") is not a hunk header, matching
// findHunksPlain, so diffRawHunks stays aligned with diffHunks.
func TestParseRawDiffHunksHeaderShape(t *testing.T) {
	raw := "@@ -1,2 +1,2 @@\n a\n+@@@not-a-header\n b\n"
	got := parseRawDiffHunks(raw)
	if len(got) != 1 || !strings.Contains(got[0], "+@@@not-a-header\n") {
		t.Fatalf("hunks = %q", got)
	}
	// parseHunkStart ignores trailing context that contains -/+ fields.
	oldStart, newStart := parseHunkStart("@@ -12,4 +12,5 @@ func foo(x - 1, y + 2)")
	if oldStart != 12 || newStart != 12 {
		t.Fatalf("parseHunkStart = %d,%d", oldStart, newStart)
	}
}

// TestDiffCopyHunkHeaderWithContext: the H notice label uses the range between
// the two @@ markers even when the hunk header carries a function signature.
func TestDiffCopyHunkHeaderWithContext(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	var buf bytes.Buffer
	m.clipOut = &buf
	raw := "@@ -12,4 +12,5 @@ func foo(x - 1)\n one\n+TWO\n"
	m.applyDiffLoaded([]string{"@@ -12,4 +12,5 @@ func foo(x - 1)", " 12 ⋮ 12 │one", "    ⋮ 13 │TWO"}, raw)
	m.diffCur = 2
	m = pressDiffKey(m, "H")
	if !strings.Contains(m.notice, "hunk @@12,12") {
		t.Fatalf("notice = %q", m.notice)
	}
	if got := buf.String(); got != clipboardSequence(raw) {
		t.Fatalf("clipboard = %q", got)
	}
}

// TestDiffCopyHunkMismatchGuard: when rendered hunk count and raw hunk count
// disagree, H copies nothing instead of indexing the wrong hunk.
func TestDiffCopyHunkMismatchGuard(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	var buf bytes.Buffer
	m.clipOut = &buf
	m.applyDiffLoaded(unifiedLines(), twoHunkRaw)
	// unifiedLines() has one rendered hunk while twoHunkRaw has two: a
	// mismatch must refuse instead of copying the wrong hunk.
	m.diffCur = 1
	m = pressDiffKey(m, "H")
	if buf.Len() != 0 || m.notice != "nothing to copy in this hunk" {
		t.Fatalf("mismatch H: buf=%q notice=%q", buf.String(), m.notice)
	}
}

// TestDiffCopyDiffTrailingNewlines: D strips all trailing newlines, like the
// per-hunk copy keeps exactly one.
func TestDiffCopyDiffTrailingNewlines(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	var buf bytes.Buffer
	m.clipOut = &buf
	m.applyDiffLoaded(unifiedLines(), twoHunkRaw+"\n\n")
	m = pressDiffKey(m, "D")
	want := strings.TrimRight(twoHunkRaw, "\n")
	if got := buf.String(); got != clipboardSequence(want) {
		t.Fatalf("clipboard = %q, want %q", got, clipboardSequence(want))
	}
}
