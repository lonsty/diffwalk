package ui

import (
	"bytes"
	"strings"
	"testing"
)

// TestDiffCopyAnchorKeys: 1 copies the code line like C, 2 copies path:line
// and 3 copies the file path; hunk headers have nothing to copy.
func TestDiffCopyAnchorKeys(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	var buf bytes.Buffer
	m.clipOut = &buf
	raw := "@@ -1,3 +1,3 @@\n one\n-two\n+TWO\n three\n"
	m.diffRaw = raw
	m.diffLineText = parseRawDiffLineTexts(raw)
	m.diffCur = 3 // added line TWO (new line 2)
	m = pressDiffKey(m, "2")
	if got, want := buf.String(), clipboardSequence("a.txt:2"); got != want {
		t.Fatalf("anchor clipboard = %q, want %q", got, want)
	}
	if !strings.Contains(m.notice, "copied a.txt:2 (7 chars)") {
		t.Fatalf("anchor notice = %q", m.notice)
	}
	// 3 copies the file path.
	buf.Reset()
	m = pressDiffKey(m, "3")
	if got, want := buf.String(), clipboardSequence("a.txt"); got != want {
		t.Fatalf("path clipboard = %q, want %q", got, want)
	}
	if !strings.Contains(m.notice, "copied a.txt (5 chars)") {
		t.Fatalf("path notice = %q", m.notice)
	}
	// 1 copies the raw code line (same as C).
	buf.Reset()
	m = pressDiffKey(m, "1")
	if got, want := buf.String(), clipboardSequence("TWO"); got != want {
		t.Fatalf("line clipboard = %q, want %q", got, want)
	}
	// Deleted line: old-side line number in the anchor.
	m.diffCur = 2
	buf.Reset()
	m = pressDiffKey(m, "2")
	if got, want := buf.String(), clipboardSequence("a.txt:2"); got != want {
		t.Fatalf("deleted anchor clipboard = %q, want %q", got, want)
	}
	// Hunk header: nothing to copy for both 1 and 2.
	m.diffCur = 0
	for _, k := range []string{"1", "2"} {
		buf.Reset()
		m = pressDiffKey(m, k)
		if buf.Len() != 0 {
			t.Fatalf("key %s on hunk header wrote clipboard: %q", k, buf.String())
		}
		if m.notice != "nothing to copy on this line" {
			t.Fatalf("key %s hunk notice = %q", k, m.notice)
		}
	}
	// 3 has no path when no file is open.
	m.diffPath = ""
	buf.Reset()
	m = pressDiffKey(m, "3")
	if buf.Len() != 0 || m.notice != "nothing to copy" {
		t.Fatalf("missing path: buf=%q notice=%q", buf.String(), m.notice)
	}
}

// TestDiffCopyAnchorKeymapDocs: the keymap entry documents the three keys and
// the README keymap block is kept in sync by TestReadmeKeymapUpToDate.
func TestDiffCopyAnchorKeymapDocs(t *testing.T) {
	found := false
	for _, e := range keymap {
		if e.ID == "diff-copy-anchor" {
			found = true
			if e.Keys != "1 2 3" || !strings.Contains(e.Long, "path:line") || !strings.Contains(e.Long, "file path") {
				t.Fatalf("entry = %+v", e)
			}
		}
	}
	if !found {
		t.Fatal("keymap entry diff-copy-anchor missing")
	}
}

// TestDiffCopyAnchorBlankLine: an added/deleted blank line has no code text
// but is still a valid anchor, so 2 copies path:line while 1/C refuse (an
// empty OSC 52 payload would clear the clipboard).
func TestDiffCopyAnchorBlankLine(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	var buf bytes.Buffer
	m.clipOut = &buf
	// Build a diff with an added empty line (new line 2) using the raw parser
	// so diffMeta carries the blank line anchor.
	raw := "@@ -1,2 +1,3 @@\n one\n+\n two\n"
	m.applyDiffLoaded([]string{
		"@@ -1,2 +1,3 @@",
		"  1 ⋮  1 │one",
		"    ⋮  2 │ ",
		"  2 ⋮  3 │two",
	}, raw)
	// Find the added blank line row (meta commentable with new==2 and old==0).
	row := -1
	for i, mt := range m.diffMeta {
		if mt.commentable && mt.new == 2 && mt.old == 0 {
			row = i
			break
		}
	}
	if row < 0 {
		t.Fatalf("no added blank line meta in %+v", m.diffMeta)
	}
	m.diffCur = row
	m = pressDiffKey(m, "2")
	if got, want := buf.String(), clipboardSequence("a.txt:2"); got != want {
		t.Fatalf("blank anchor clipboard = %q, want %q", got, want)
	}
	buf.Reset()
	m = pressDiffKey(m, "1")
	if buf.Len() != 0 || m.notice != "nothing to copy on this line" {
		t.Fatalf("blank line copy: buf=%q notice=%q", buf.String(), m.notice)
	}
	// A loaded diff whose diffPath was cleared refuses both 2 and C.
	m.diffPath = ""
	buf.Reset()
	m = pressDiffKey(m, "2")
	if buf.Len() != 0 || m.notice != "nothing to copy on this line" {
		t.Fatalf("empty path 2: buf=%q notice=%q", buf.String(), m.notice)
	}
	buf.Reset()
	m = pressDiffKey(m, "C")
	if buf.Len() != 0 || m.notice != "nothing to copy on this line" {
		t.Fatalf("empty path C: buf=%q notice=%q", buf.String(), m.notice)
	}
}
