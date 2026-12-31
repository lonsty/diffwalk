package ui

import (
	"bytes"
	"os"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// pressDiffKey runs one key through Update on the diff page, like a user
// pressing it in the terminal.
func pressDiffKey(m model, k string) model {
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)})
	return nm.(model)
}

// TestDiffCopyLineCopiesRawLine checks that C copies the raw diff line of the
// cursor (no line numbers or decoration), writes it through the OSC 52
// clipboard sequence and reports the anchor in the status bar.
func TestDiffCopyLineCopiesRawLine(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	var buf bytes.Buffer
	m.clipOut = &buf
	raw := "@@ -1,3 +1,3 @@\n one\n-two\n+TWO\n three\n"
	m.diffRaw = raw
	m.diffLineText = parseRawDiffLineTexts(raw)
	// Cursor on the added line (index 3 in unifiedLines).
	m.diffCur = 3
	m = pressDiffKey(m, "C")
	if got, want := buf.String(), clipboardSequence("TWO"); got != want {
		t.Fatalf("clipboard = %q, want %q", got, want)
	}
	if !strings.Contains(m.notice, "copied a.txt:2 (3 chars)") {
		t.Fatalf("notice = %q", m.notice)
	}
	// Context line: new side wins, raw text without the leading space.
	m.diffCur = 1
	buf.Reset()
	m = pressDiffKey(m, "C")
	if got, want := buf.String(), clipboardSequence("one"); got != want {
		t.Fatalf("context clipboard = %q, want %q", got, want)
	}
	if !strings.Contains(m.notice, "copied a.txt:1 (3 chars)") {
		t.Fatalf("context notice = %q", m.notice)
	}
	// Deleted line: old-side line number.
	rawDel := "@@ -1,3 +1,3 @@\n one\n-two\n+TWO\n three\n"
	m.diffRaw = rawDel
	m.diffLineText = parseRawDiffLineTexts(rawDel)
	m.diffCur = 2
	buf.Reset()
	m = pressDiffKey(m, "C")
	if got, want := buf.String(), clipboardSequence("two"); got != want {
		t.Fatalf("deleted clipboard = %q, want %q", got, want)
	}
	if !strings.Contains(m.notice, "copied a.txt:2 (3 chars)") {
		t.Fatalf("deleted notice = %q", m.notice)
	}
}

// TestDiffCopyLineEmptyTextGuard: a commentable row whose text resolves to
// empty (no raw text and no quote) must not write an empty OSC 52 payload
// (which would clear the clipboard) and reports the nothing-to-copy notice.
func TestDiffCopyLineEmptyTextGuard(t *testing.T) {
	lines := []string{"  2 ⋮  2 │"}
	m := diffModelWithLines(t, lines)
	var buf bytes.Buffer
	m.clipOut = &buf
	m.diffRaw = ""
	m.diffLineText = nil
	m.diffCur = 0
	if len(m.diffMeta) != 1 || !m.diffMeta[0].commentable {
		t.Fatalf("fixture meta = %+v", m.diffMeta)
	}
	m = pressDiffKey(m, "C")
	if buf.Len() != 0 {
		t.Fatalf("empty text wrote clipboard: %q", buf.String())
	}
	if m.notice != "nothing to copy on this line" {
		t.Fatalf("notice = %q", m.notice)
	}
}

// TestDiffCopyLineRuneCount: the char count counts runes, not UTF-8 bytes.
func TestDiffCopyLineRuneCount(t *testing.T) {
	raw := "@@ -1,1 +1,1 @@\n-\n+你好\n"
	lines := []string{
		"@@ -1,1 +1,1 @@",
		"    ⋮  1 │你好",
	}
	m := diffModelWithLines(t, lines)
	var buf bytes.Buffer
	m.clipOut = &buf
	m.diffRaw = raw
	m.diffLineText = parseRawDiffLineTexts(raw)
	m.diffCur = 1
	m = pressDiffKey(m, "C")
	if got, want := buf.String(), clipboardSequence("你好"); got != want {
		t.Fatalf("clipboard = %q, want %q", got, want)
	}
	if !strings.Contains(m.notice, "copied a.txt:1 (2 chars)") {
		t.Fatalf("notice = %q", m.notice)
	}
}

// TestDiffCopyLineApplyDiffLoadedPath drives the real load path: applyDiffLoaded
// with a raw diff wires diffLineText so the copy reads the original line.
func TestDiffCopyLineApplyDiffLoadedPath(t *testing.T) {
	m := diffModelWithLines(t, nil)
	m.width, m.height = 100, 30
	raw := "@@ -1,2 +1,2 @@\n keep\n-old\n+new line\n"
	text := []string{
		"@@ -1,2 +1,2 @@",
		"  1 ⋮  1 │keep",
		"  2 ⋮    │old",
		"    ⋮  2 │new line",
	}
	var buf bytes.Buffer
	m.clipOut = &buf
	m.applyDiffLoaded(text, raw)
	m.diffCur = 3
	m = pressDiffKey(m, "C")
	if got, want := buf.String(), clipboardSequence("new line"); got != want {
		t.Fatalf("clipboard = %q, want %q", got, want)
	}
	if !strings.Contains(m.notice, "copied a.txt:2 (8 chars)") {
		t.Fatalf("notice = %q", m.notice)
	}
}

// TestDiffCopyLineFallsBackToQuote covers synthetic rendered lines with no
// raw diff text: the code text parseDiffMeta extracted is copied.
func TestDiffCopyLineFallsBackToQuote(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	var buf bytes.Buffer
	m.clipOut = &buf
	m.diffRaw = ""
	m.diffLineText = nil
	m.diffCur = 3
	m = pressDiffKey(m, "C")
	if got, want := buf.String(), clipboardSequence("TWO"); got != want {
		t.Fatalf("fallback clipboard = %q, want %q", got, want)
	}
	if !strings.Contains(m.notice, "copied a.txt:2 (3 chars)") {
		t.Fatalf("notice = %q", m.notice)
	}
}

// TestDiffCopyLineNothingToCopy covers a hunk header, an empty diff and an
// out-of-range cursor: the clipboard stays untouched and the notice explains.
func TestDiffCopyLineNothingToCopy(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	var buf bytes.Buffer
	m.clipOut = &buf
	// Index 0 is the "@@ -1,3 +1,3 @@" hunk header.
	m.diffCur = 0
	m = pressDiffKey(m, "C")
	if buf.Len() != 0 {
		t.Fatalf("hunk header wrote clipboard: %q", buf.String())
	}
	if m.notice != "nothing to copy on this line" {
		t.Fatalf("hunk header notice = %q", m.notice)
	}
	// Empty diff.
	m2 := diffModelWithLines(t, nil)
	m2.clipOut = &buf
	m2.diffCur = 0
	m2 = pressDiffKey(m2, "C")
	if buf.Len() != 0 || m2.notice != "nothing to copy on this line" {
		t.Fatalf("empty diff wrote clipboard=%q notice=%q", buf.String(), m2.notice)
	}
	// Out-of-range cursor.
	m3 := diffModelWithLines(t, unifiedLines())
	m3.clipOut = &buf
	m3.diffCur = 99
	m3 = pressDiffKey(m3, "C")
	if buf.Len() != 0 || m3.notice != "nothing to copy on this line" {
		t.Fatalf("out of range wrote clipboard=%q notice=%q", buf.String(), m3.notice)
	}
}

// TestDiffCopyLineSideBySide checks the side-by-side quote fallback: the code
// text of the changed side is copied without the gutter or padding.
func TestDiffCopyLineSideBySide(t *testing.T) {
	// A delta side-by-side row: │<old>│<left padded>│<new>│<right>.
	// diffWidth is width-1, so width = 2*mid+1 gives width/2 == mid.
	row := "│  1 │" + "alpha" + strings.Repeat(" ", 10) + "│  2 │beta"
	lines := []string{row}
	mid := vw(strings.SplitN(row, "│  2 │", 2)[0])
	m := diffModelWithLines(t, lines)
	m.width = 2*mid + 1
	m.diffPlain = plainTexts(lines)
	m.diffMeta = parseDiffMeta(m.diffPlain, m.diffWidth())
	m.rebuildDiffDisplay()
	if len(m.diffMeta) != 1 || !m.diffMeta[0].commentable || m.diffMeta[0].new != 2 {
		t.Fatalf("meta = %+v (mid=%d width=%d)", m.diffMeta, mid, m.diffWidth())
	}
	var buf bytes.Buffer
	m.clipOut = &buf
	m.diffCur = 0
	m = pressDiffKey(m, "C")
	if got, want := buf.String(), clipboardSequence("beta"); got != want {
		t.Fatalf("side-by-side clipboard = %q, want %q (meta=%+v)", got, want, m.diffMeta)
	}
	if !strings.Contains(m.notice, "copied a.txt:2 (4 chars)") {
		t.Fatalf("notice = %q", m.notice)
	}
}

// TestDiffCopyLineKeymapAndHint checks the C binding, the diff footer hint
// and that c still switches compare mode.
func TestDiffCopyLineKeymapAndHint(t *testing.T) {
	// The footer hint list stays unchanged at 100 columns so Y send and ? help
	// stay visible; C is documented in the help page and README (HelpSec).
	m := diffModelWithLines(t, unifiedLines())
	hint := stripANSI(m.pageSpec().Hint(m))
	if strings.Contains(hint, "C copy") {
		t.Fatalf("diff hint unexpectedly carries C copy: %q", hint)
	}
	if entry := keymapByID["diff-copy-line"]; entry == nil || entry.HelpSec == "" || !entry.Usage {
		t.Fatalf("diff-copy-line keymap entry missing HelpSec/Usage: %+v", entry)
	}
	// README documents the key.
	rawBytes, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	raw := string(rawBytes)
	if !strings.Contains(raw, "| `C` | copy the current code line to the clipboard |") {
		t.Fatal("README keymap missing C copy row")
	}
	if !strings.Contains(raw, "Press `C` on the diff page to copy the code line") {
		t.Fatal("README prose missing C copy description")
	}
	// c still switches the compare mode (returns nil cmd here without a
	// reloader; the compare field flips).
	before := m.compare
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'c'}})
	if nm.(model).compare == before {
		t.Fatalf("c did not switch compare mode")
	}
}
