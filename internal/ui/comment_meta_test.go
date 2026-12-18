package ui

import (
	"strings"
	"testing"
)

func TestParseDiffMetaUnified(t *testing.T) {
	lines := []string{
		"@@ -1,3 +1,3 @@",
		"  1 ⋮  1 │a",
		"  2 ⋮    │b",
		"    ⋮  2 │B",
		"  3 ⋮  3 │c",
		`\ No newline at end of file`,
	}
	meta := parseDiffMeta(lines, 100)
	if len(meta) != len(lines) {
		t.Fatalf("meta len = %d, want %d", len(meta), len(lines))
	}
	if meta[0].commentable {
		t.Fatal("hunk header must not be commentable")
	}
	if meta[1].old != 1 || meta[1].new != 1 || !meta[1].commentable || meta[1].quote != "a" {
		t.Fatalf("context row = %+v", meta[1])
	}
	if meta[2].old != 2 || meta[2].new != 0 || !meta[2].commentable || meta[2].quote != "b" {
		t.Fatalf("deleted row = %+v", meta[2])
	}
	if meta[3].old != 0 || meta[3].new != 2 || !meta[3].commentable || meta[3].quote != "B" {
		t.Fatalf("added row = %+v", meta[3])
	}
	if meta[5].commentable {
		t.Fatal("no-newline marker must not be commentable")
	}
	if anchorKey(meta[2].old, meta[2].new) != "o:2" {
		t.Fatalf("deleted anchor = %q", anchorKey(meta[2].old, meta[2].new))
	}
	if anchorKey(meta[3].old, meta[3].new) != "n:2" {
		t.Fatalf("added anchor = %q", anchorKey(meta[3].old, meta[3].new))
	}
	if anchorKey(meta[1].old, meta[1].new) != "n:1" {
		t.Fatalf("context anchor = %q", anchorKey(meta[1].old, meta[1].new))
	}
}

func TestParseDiffMetaSideBySide(t *testing.T) {
	// width 40 → mid separator at column 20; emulate delta's side-by-side
	// gutter: "│  1 │left.....│  1 │right".
	width := 40
	mid := width / 2
	row := func(oldTxt, newTxt, left, right string) string {
		leftW := mid - 6 // 0:│ 1-4:old 5:│ -> content cols 6..mid-1
		if leftW < 0 {
			leftW = 0
		}
		l := left
		if len(l) < leftW {
			l += strings.Repeat(" ", leftW-len(l))
		}
		if len(l) > leftW {
			l = l[:leftW]
		}
		s := "│" + pad4(oldTxt) + "│" + l + "│" + pad4(newTxt) + "│" + right
		return s
	}
	// Recompute with actual widths: prefix is "│"+4+"│" = 6 columns.
	lines := []string{
		"@@ -1,3 +1,3 @@",
		row("1", "1", "a", "a"),
		row("2", "", "old", ""),
		row("", "2", "", "new"),
		row("", "", "long", "longer"),
		row("", "", "cont", "cont"),
		row("3", "3", "z", "z"),
	}
	meta := parseDiffMeta(lines, width)
	if meta[0].commentable {
		t.Fatal("hunk header must not be commentable")
	}
	if !meta[1].commentable || meta[1].old != 1 || meta[1].new != 1 {
		t.Fatalf("context row = %+v", meta[1])
	}
	if !meta[2].commentable || meta[2].old != 2 || meta[2].new != 0 || meta[2].quote != "old" {
		t.Fatalf("deleted row = %+v (line %q)", meta[2], lines[2])
	}
	if !meta[3].commentable || meta[3].old != 0 || meta[3].new != 2 || meta[3].quote != "new" {
		t.Fatalf("added row = %+v", meta[3])
	}
	// Continuation row inherits the previous line's numbers and quote.
	if !meta[5].commentable || !meta[5].continuation || meta[5].new != 2 || meta[5].old != 0 {
		t.Fatalf("continuation row = %+v", meta[5])
	}
	if meta[5].quote != "new" {
		t.Fatalf("continuation quote = %q, want inherited %q", meta[5].quote, "new")
	}
	// The wrapped added line spans rows 3..5 (numbered row + two
	// continuations): only the last row of the group is groupEnd.
	if !meta[1].groupEnd || !meta[2].groupEnd {
		t.Fatalf("unwrapped rows 1 and 2 should be groupEnd: %v %v", meta[1].groupEnd, meta[2].groupEnd)
	}
	for _, i := range []int{3, 4} {
		if meta[i].groupEnd {
			t.Fatalf("row %d should not be groupEnd (group continues)", i)
		}
	}
	if !meta[5].groupEnd {
		t.Fatalf("last continuation row 5 should be groupEnd")
	}
	if meta[6].groupEnd != true {
		t.Fatalf("row 6 (next code line) should be groupEnd")
	}
}

func pad4(s string) string {
	for len(s) < 4 {
		s = " " + s
	}
	return s
}

func TestParseDiffMetaRawUnified(t *testing.T) {
	lines := []string{
		"diff --git a/f.txt b/f.txt",
		"index 111..222 100644",
		"--- a/f.txt",
		"+++ b/f.txt",
		"@@ -1,3 +1,3 @@",
		" a",
		"-b",
		"+B",
		" c",
		`\ No newline at end of file`,
		"@@ -10,2 +10,2 @@ func x() {",
		" x",
		"-y",
		"+Y",
	}
	meta := parseDiffMeta(lines, 0)
	if meta[0].commentable || meta[4].commentable {
		t.Fatal("metadata and hunk headers must not be commentable")
	}
	if meta[5].old != 1 || meta[5].new != 1 || meta[5].quote != "a" {
		t.Fatalf("context = %+v", meta[5])
	}
	if meta[6].old != 2 || meta[6].new != 0 || meta[6].quote != "b" {
		t.Fatalf("del = %+v", meta[6])
	}
	if meta[7].old != 0 || meta[7].new != 2 || meta[7].quote != "B" {
		t.Fatalf("add = %+v", meta[7])
	}
	if meta[8].old != 3 || meta[8].new != 3 || meta[8].quote != "c" {
		t.Fatalf("context2 = %+v", meta[8])
	}
	if meta[9].commentable {
		t.Fatal("no-newline marker must not be commentable")
	}
	if meta[11].old != 10 || meta[11].new != 10 {
		t.Fatalf("second hunk context = %+v", meta[11])
	}
	if meta[12].old != 11 || meta[12].new != 0 {
		t.Fatalf("second hunk del = %+v", meta[12])
	}
	if meta[13].old != 0 || meta[13].new != 11 {
		t.Fatalf("second hunk add = %+v", meta[13])
	}
}

func TestParseRawDiffLineTexts(t *testing.T) {
	raw := "@@ -1,3 +1,3 @@\n line one\n-old\tline\n+\tnew  line  \n line three\n"
	got := parseRawDiffLineTexts(raw)
	if got["n:1"] != "line one" {
		t.Fatalf("context line = %q", got["n:1"])
	}
	if got["o:2"] != "old\tline" {
		t.Fatalf("deleted line = %q", got["o:2"])
	}
	// Added line keeps tabs and trailing spaces from the raw diff; a long
	// line is never truncated here even though delta would wrap it later.
	if got["n:2"] != "\tnew  line  " {
		t.Fatalf("added line = %q", got["n:2"])
	}
	if got["n:3"] != "line three" {
		t.Fatalf("context line 3 = %q", got["n:3"])
	}
	long := strings.Repeat("x", 300)
	rawLong := "@@ -0,0 +1,1 @@\n+" + long + "\n"
	if got := parseRawDiffLineTexts(rawLong); got["n:1"] != long {
		t.Fatalf("long line truncated: len=%d", len(got["n:1"]))
	}
	// CRLF input is normalised.
	got = parseRawDiffLineTexts("@@ -1,1 +1,1 @@\r\n-old\r\n+new\r\n")
	if got["n:1"] != "new" || got["o:1"] != "old" {
		t.Fatalf("crlf lines = %q", got)
	}
	if parseRawDiffLineTexts("") != nil {
		t.Fatal("empty raw diff should return nil")
	}
}
