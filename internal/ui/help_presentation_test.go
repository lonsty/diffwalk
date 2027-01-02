package ui

import (
	"strings"
	"testing"
)

// TestHelpSectionHeaderStyle guards the section heading renders as a compact
// bold accent "▸ name" label (no full-width rule), and that narrow terminals
// clip rather than overflow.
func TestHelpSectionHeaderStyle(t *testing.T) {
	m := testModel(0)
	m.width = 80
	raw := m.helpSectionHeader(secDiff)
	if !strings.Contains(raw, sgrBold) || !strings.Contains(raw, fg(m.theme.Accent, "▸ "+secDiff)) {
		t.Fatalf("section header missing bold accent label: %q", raw)
	}
	if strings.Contains(stripANSI(raw), "─") {
		t.Fatalf("section header should be a compact label, not a rule line: %q", stripANSI(raw))
	}
	if vw(stripANSI(raw)) > 80 {
		t.Fatalf("section header overflows: %q", stripANSI(raw))
	}
	m.width = 12
	narrow := m.helpSectionHeader(secDiff)
	if vw(stripANSI(narrow)) > m.width {
		t.Fatalf("narrow header overflows: %q", stripANSI(narrow))
	}
	if !strings.Contains(stripANSI(narrow), "▸ diff") {
		t.Fatalf("narrow header clipped the label: %q", stripANSI(narrow))
	}
	m.width = 2
	if vw(stripANSI(m.helpSectionHeader(secDiff))) > m.width {
		t.Fatalf("tiny header overflows: %q", stripANSI(m.helpSectionHeader(secDiff)))
	}
	// The keymap lines use the styled header and separate sections with a
	// blank line.
	m.width = 100
	lines := m.helpKeymapLines()
	if len(lines) < 3 || stripANSI(lines[0]) != stripANSI(m.helpSectionHeader(helpSections[0])) {
		t.Fatalf("first keymap line is not the first section header: %q", stripANSI(lines[0]))
	}
	blankBeforeHeader := 0
	for i := 1; i < len(lines); i++ {
		if stripANSI(lines[i]) == "" && i+1 < len(lines) && strings.HasPrefix(stripANSI(lines[i+1]), " ▸ ") {
			blankBeforeHeader++
		}
	}
	if blankBeforeHeader < 2 {
		t.Fatalf("sections should be separated by blank lines, found %d", blankBeforeHeader)
	}
}

// TestHelpRowBoldKeyAndDimNotes guards the key column is bold accent, body
// descriptions stay body-coloured, and indented notes render dim.
func TestHelpRowBoldKeyAndDimNotes(t *testing.T) {
	m := testModel(0)
	m.width = 100
	row := m.helpRow("a", "back")
	want := "   " + sgrBold + fg(m.theme.Accent, fill("a", helpKeyWidth())) + sgrUnbold + fg(m.theme.Body, "back")
	if row != want {
		t.Fatalf("helpRow bytes = %q, want %q", row, want)
	}
	rows := m.helpEntryRows("esc q", "back one level", []string{"  (a note)"})
	if len(rows) < 2 {
		t.Fatalf("entry rows = %d", len(rows))
	}
	if !strings.Contains(rows[1], fg(m.theme.Dim, "  (a note)")) {
		t.Fatalf("note row should use the dim colour: %q", rows[1])
	}
}

// TestHelpSearchHighlightAndTitleCount guards query matches are highlighted in
// the description, exclusion terms are not highlighted, and the help title
// shows the matched/total key count.
func TestHelpSearchHighlightAndTitleCount(t *testing.T) {
	m := testModel(0)
	m.width, m.height = 120, 30
	m.showHelp = true
	matched, total := m.helpMatchCounts()
	if matched != total || total == 0 {
		t.Fatalf("blank query counts = %d/%d, want equal and nonzero", matched, total)
	}
	title := stripANSI(m.pageSpec().Title(m))
	if !strings.Contains(title, itoa(total)+" keys") {
		t.Fatalf("help title = %q, want %d keys", title, total)
	}
	m.helpQuery = "outdated"
	filtered, total2 := m.helpMatchCounts()
	if total2 != total || filtered <= 0 || filtered >= total {
		t.Fatalf("filtered counts = %d/%d, want 0 < matched < %d", filtered, total2, total)
	}
	if got := stripANSI(m.pageSpec().Title(m)); !strings.Contains(got, itoa(filtered)+"/"+itoa(total)+" keys") {
		t.Fatalf("filtered help title = %q, want %d/%d keys", got, filtered, total)
	}
	hl := sgrBold + fg(m.theme.Accent, "outdated")
	foundHighlight := false
	for _, ln := range m.helpLines() {
		idx := strings.Index(ln, hl)
		if idx > 3+helpKeyWidth()+4 {
			foundHighlight = true
			break
		}
	}
	if !foundHighlight {
		t.Fatal("help search did not highlight the matched substring in a description")
	}
	// Exclusion terms are filtered out but never highlighted.
	m.helpQuery = "!outdated"
	excl := sgrBold + fg(m.theme.Accent, "outdated")
	for _, ln := range m.helpLines() {
		if strings.Contains(ln, excl) {
			t.Fatalf("exclusion term must not be highlighted: %q", ln)
		}
	}
}

// TestHelpSearchCursorAndNoMatchCount guards the footer tail shows "_" while
// the search input is active, and a no-match query reports 0/N keys.
func TestHelpSearchCursorAndNoMatchCount(t *testing.T) {
	m := testModel(0)
	m.width, m.height = 100, 20
	m = pressKey(m, "?")
	m = pressKey(m, "/")
	for _, r := range "diff" {
		m = pressKey(m, string(r))
	}
	tail := stripANSI(m.pageSpec().Tail(m))
	if !strings.Contains(tail, "/diff_") {
		t.Fatalf("searching tail missing cursor: %q", tail)
	}
	m = pressKey(m, "enter")
	tail = stripANSI(m.pageSpec().Tail(m))
	if strings.Contains(tail, "/diff_") || !strings.Contains(tail, "/diff") {
		t.Fatalf("kept search tail should drop the cursor: %q", tail)
	}
	m.helpQuery = "zzzznomatch"
	if got := stripANSI(m.pageSpec().Title(m)); !strings.Contains(got, "0/") || !strings.Contains(got, " keys") {
		t.Fatalf("no-match title = %q, want 0/N keys", got)
	}
}

// TestHelpLegendBlankLineSeparator guards the repo status legend is separated
// from the keymap block by a blank line and uses the styled section header.
func TestHelpLegendBlankLineSeparator(t *testing.T) {
	m := testModel(0)
	m.width = 100
	lines := m.helpLines()
	legendIdx := -1
	for i, ln := range lines {
		if strings.HasPrefix(stripANSI(ln), " ▸ "+secRepoStat) {
			legendIdx = i
			break
		}
	}
	if legendIdx < 2 {
		t.Fatalf("repo status legend header not found (idx %d)", legendIdx)
	}
	if stripANSI(lines[legendIdx-1]) != "" {
		t.Fatalf("legend should be preceded by a blank line: %q", stripANSI(lines[legendIdx-1]))
	}
	if !strings.Contains(lines[legendIdx], sgrBold) || !strings.Contains(lines[legendIdx], fg(m.theme.Accent, "▸ "+secRepoStat)) {
		t.Fatalf("legend header not styled: %q", lines[legendIdx])
	}
}

// TestKeymapUsageTextWrapsAndAligns guards --help keymap entries wrap to the
// requested width with continuation rows aligned to the description column
// and the full description text preserved.
func TestKeymapUsageTextWrapsAndAligns(t *testing.T) {
	descCol := 4 + helpKeyWidth()
	usage := KeymapUsageTextAt(80)
	for _, ln := range strings.Split(strings.TrimRight(usage, "\n"), "\n") {
		if vw(ln) > 80 {
			t.Fatalf("--help line overflows 80 cols: %q", ln)
		}
	}
	// Rejoin and check every Usage entry's description text survives intact.
	joined := strings.Join(strings.Fields(strings.ReplaceAll(usage, "\n", " ")), " ")
	for _, e := range keymap {
		if !e.Usage || e.Keys == "" {
			continue
		}
		want := strings.Join(strings.Fields(e.Long), " ")
		if !strings.Contains(joined, want) {
			t.Fatalf("entry %q description lost in wrapped --help:\nwant %q", e.ID, want)
		}
	}
	// Wide width keeps single-line descriptions.
	wide := KeymapUsageTextAt(200)
	if !strings.Contains(wide, "    "+fill("space", helpKeyWidth()-1)+" toggle reviewed (on a directory: fold it)\n") {
		t.Fatalf("wide --help should keep single-line rows")
	}
	// Continuation rows of a wrapped entry begin at the description column.
	narrow := KeymapUsageTextAt(80)
	aligned := false
	for _, ln := range strings.Split(narrow, "\n") {
		if strings.HasPrefix(ln, strings.Repeat(" ", descCol)) && strings.TrimSpace(ln) != "" {
			aligned = true
			break
		}
	}
	if !aligned {
		t.Fatal("no continuation row aligned at the description column")
	}
}

// TestHelpKeymapUsageIncludesNotes guards --help keeps authored notes on the
// description column, matching the interactive help page.
func TestHelpKeymapUsageIncludesNotes(t *testing.T) {
	usage := KeymapUsageTextAt(80)
	flat := strings.Join(strings.Fields(usage), " ")
	for _, want := range []string{
		"(in the ref picker, Backspace removes the character before the cursor)",
		"(commented: files with any comment, including resolved and outdated)",
		"(outdated: files with at least one outdated comment)",
	} {
		if !strings.Contains(flat, want) {
			t.Fatalf("--help missing note %q:\n%s", want, usage)
		}
	}
	if !strings.Contains(usage, strings.Repeat(" ", 4+helpKeyWidth()+2)+"(in the ref picker") &&
		!strings.Contains(strings.ReplaceAll(usage, "\n                  ", " "), "(in the ref picker") {
		t.Fatalf("note row not aligned at the description column:\n%s", usage)
	}
}

// TestHelpTitleSingularCount guards the filtered help title uses the singular
// noun when only one key matches.
func TestHelpTitleSingularCount(t *testing.T) {
	m := testModel(0)
	m.width, m.height = 120, 30
	m.showHelp = true
	m.helpQuery = "detached HEAD"
	matched, total := m.helpMatchCounts()
	if matched != 1 {
		t.Fatalf("setup: detached HEAD matches %d entries, want 1", matched)
	}
	title := stripANSI(m.pageSpec().Title(m))
	if !strings.Contains(title, "1/"+countNoun(total, "key")) {
		t.Fatalf("singular filtered title = %q, want 1/%s", title, countNoun(total, "key"))
	}
	// The unfiltered total also counts exactly the rendered keymap entries
	// plus the repo status legend rows.
	m.helpQuery = ""
	matched, total = m.helpMatchCounts()
	noted := 0
	for _, sec := range helpSections {
		noted += len(keymapSectionIdx[sec])
	}
	if matched != noted+len(repoStatusRows) || total != noted+len(repoStatusRows) {
		t.Fatalf("helpMatchCounts = %d/%d, want %d", matched, total, noted+len(repoStatusRows))
	}
}

// TestHelpSectionGuideAndJump guards the unfiltered help overlay opens with
// the section guide (wrapped to the terminal width), and tab / shift+tab jump
// between section headers (wrapping), keeping the target header inside the
// viewport.
func TestHelpSectionGuideAndJump(t *testing.T) {
	m := testModel(0)
	m.width, m.height = 100, 20
	m = pressKey(m, "?")
	lines := m.helpLines()
	if !strings.Contains(stripANSI(lines[0]), "sections:") || !strings.Contains(stripANSI(lines[0]), "navigation") {
		t.Fatalf("help guide line missing at top: %q", stripANSI(lines[0]))
	}
	// The guide wraps to the terminal width; find the blank line after it and
	// require the first section header right after.
	guideEnd := 0
	for guideEnd < len(lines) && stripANSI(lines[guideEnd]) != "" {
		guideEnd++
	}
	if guideEnd+1 >= len(lines) || !strings.HasPrefix(stripANSI(lines[guideEnd+1]), " ▸ ") {
		t.Fatalf("guide should be followed by a blank line and the first section header, got %q", stripANSI(lines[guideEnd]))
	}
	guideText := strings.Join(strings.Fields(stripANSI(strings.Join(lines[:guideEnd], " "))), " ")
	for _, label := range []string{"navigation", "tree", "repo", "refs", "diff", "editor", "comments", "claude", "help", "mouse", "status"} {
		if !strings.Contains(guideText, label) {
			t.Fatalf("guide missing section %q: %q", label, guideText)
		}
	}
	// Tabbing moves to the next section header.
	m = pressKey(m, "tab")
	if m.helpOff == 0 {
		t.Fatalf("tab should scroll to the next section (off=0)")
	}
	shown := stripANSI(m.helpLines()[m.helpOff])
	if !strings.HasPrefix(shown, " ▸ ") {
		t.Fatalf("tab did not land on a section header: off=%d line=%q", m.helpOff, shown)
	}
	firstOff := m.helpOff
	m = pressKey(m, "tab")
	if m.helpOff <= firstOff {
		t.Fatalf("second tab should advance: %d -> %d", firstOff, m.helpOff)
	}
	m = pressKey(m, "shift+tab")
	if m.helpOff != firstOff {
		t.Fatalf("shift+tab should go back to the previous section: %d (want %d)", m.helpOff, firstOff)
	}
	// Search hides the guide line.
	m.helpQuery = "outdated"
	if strings.Contains(stripANSI(strings.Join(m.helpLines(), "\n")), "sections:") {
		t.Fatal("filtered help should not show the section guide")
	}
}

// TestHelpTabCyclesThroughAllSections guards tab/shift+tab reach every
// section (headers past maxOff clamp to the bottom) and wrap around, and
// that the wrapped guide lines never overflow tiny widths.
func TestHelpTabCyclesThroughAllSections(t *testing.T) {
	m := testModel(0)
	m.width, m.height = 100, 20
	m = pressKey(m, "?")
	maxOff := max(0, m.helpTotalLines()-m.bodyHeight())
	firstHeader := m.helpSectionOffsets()[0]
	seen := map[int]bool{}
	first := -1
	for i := 0; i < len(helpSections)+2; i++ {
		m = pressKey(m, "tab")
		if first < 0 {
			first = m.helpOff
		}
		seen[m.helpOff] = true
	}
	if first != firstHeader {
		t.Fatalf("first tab landed on %d, want first header %d", first, firstHeader)
	}
	if !seen[firstHeader] {
		t.Fatalf("tab cycle did not wrap back to the first header: seen=%v", seen)
	}
	if !seen[maxOff] {
		t.Fatalf("tab cycle never reached the bottom (maxOff=%d): seen=%v", maxOff, seen)
	}
	// Shift+Tab from the top wraps to the bottom, not stuck.
	m.helpOff = 0
	m = pressKey(m, "shift+tab")
	if m.helpOff != maxOff {
		t.Fatalf("shift+tab from top = %d, want bottom %d", m.helpOff, maxOff)
	}
	// The guide wraps to the terminal width instead of overflowing, and every
	// section name survives at usable widths.
	for _, w := range []int{2, 5, 10, 12, 20, 40, 80, 100} {
		tm := testModel(0)
		tm.width, tm.height = w, 20
		tm.showHelp = true
		lines := tm.helpLines()
		guideEnd := 0
		for guideEnd < len(lines) && stripANSI(lines[guideEnd]) != "" {
			guideEnd++
		}
		for i := 0; i < guideEnd; i++ {
			if vw(stripANSI(lines[i])) > w {
				t.Fatalf("width %d guide line overflows (%d): %q", w, vw(stripANSI(lines[i])), stripANSI(lines[i]))
			}
		}
		if w >= 20 {
			flat := strings.Join(strings.Fields(stripANSI(strings.Join(lines[:guideEnd], " "))), " ")
			for _, label := range []string{"navigation", "tree", "repo", "refs", "diff", "editor", "comments", "claude", "help", "mouse", "status"} {
				if !strings.Contains(flat, label) {
					t.Fatalf("width %d guide lost section %q: %q", w, label, flat)
				}
			}
		}
	}
}

// TestKeymapUsageHeader guards the "help keys" page opens with a title line, a
// sections index in helpSections order and a KEYS heading before the rows.
func TestKeymapUsageHeader(t *testing.T) {
	usage := KeymapUsageTextAt(100)
	lines := strings.Split(usage, "\n")
	if lines[0] != "diffwalk keys — full TUI key reference" {
		t.Fatalf("first line = %q", lines[0])
	}
	joined := strings.Join(strings.Fields(usage), " ")
	idx := strings.Index(joined, "sections: ")
	if idx < 0 {
		t.Fatalf("missing sections index:\n%s", usage)
	}
	rest := joined[idx+len("sections: "):]
	for _, sec := range helpSections {
		at := strings.Index(rest, sec)
		if at < 0 {
			t.Fatalf("sections index missing %q: %q", sec, rest)
		}
		rest = rest[at+len(sec):]
	}
	if !strings.Contains(joined, "mouse KEYS") || !strings.Contains(joined, "KEYS navigation:") {
		t.Fatalf("KEYS heading not between index and rows:\n%s", usage)
	}
	// The index wraps without truncation at narrow widths.
	narrow := KeymapUsageTextAt(50)
	for _, ln := range strings.Split(strings.TrimRight(narrow, "\n"), "\n") {
		if vw(ln) > 50 {
			t.Fatalf("narrow line overflows: %q", ln)
		}
	}
	flat := strings.Join(strings.Fields(narrow), " ")
	for _, sec := range helpSections {
		if !strings.Contains(flat, sec) {
			t.Fatalf("narrow usage lost section %q", sec)
		}
	}
}
