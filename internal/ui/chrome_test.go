package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/claude"
	"github.com/lonsty/diffwalk/internal/diff"
	"github.com/lonsty/diffwalk/internal/git"
)

// TestHeaderNoBrandAndModeBadge checks the header no longer prefixed with the
// app name, shows `[2-dot]`/`[3-dot]` mode badge, and tree shows hidden /
// low-attention counts.
func TestHeaderNoBrandAndModeBadge(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 120, 30
	hdr := stripANSI(strings.Split(m.View(), "\n")[0])
	if strings.Contains(hdr, "diffwalk") {
		t.Fatalf("header must not carry the app prefix: %q", hdr)
	}
	if !strings.HasPrefix(strings.TrimSpace(hdr), "tree") {
		t.Fatalf("header should start with page context: %q", hdr)
	}
	if !strings.Contains(hdr, "[2-dot]") {
		t.Fatalf("header should show a [2-dot] badge: %q", hdr)
	}
	// Switch via c to three-dot and back.
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'c'}})
	m = runCmd(nm.(model), cmd)
	if !strings.Contains(stripANSI(strings.Split(m.View(), "\n")[0]), "[3-dot]") {
		t.Fatalf("three-dot header should show [3-dot]: %q", strings.Split(stripANSI(m.View()), "\n")[0])
	}
}

func TestTreeTitleHiddenAndLowAttentionCounts(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 120, 30
	// Mark one file low-attention and hide it by default.
	for i := range m.files {
		m.files[i].LowAttention = false
	}
	m.files[0].LowAttention = true
	m.showAll = false
	m.rebuild()
	hdr := stripANSI(m.pageSpec().Title(m))
	if !strings.Contains(hdr, "1 hidden") {
		t.Fatalf("title should show hidden count: %q", hdr)
	}
	m.showAll = true
	m.rebuild()
	hdr = stripANSI(m.pageSpec().Title(m))
	if !strings.Contains(hdr, "1 low-attention") {
		t.Fatalf("title should show low-attention count when shown: %q", hdr)
	}
}

func TestChipKeycapClickOpensPicker(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 30
	lo, _, _, _ := m.refChipZones()
	// Zone starts at the 's ' keycap; clicking the keycap itself (first cell)
	// opens the source picker.
	nm, cmd := m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: lo, Y: 0})
	m = runCmd(nm.(model), cmd)
	if m.cur != pagePicker || m.picker.editing != targetSource {
		t.Fatalf("click source keycap: cur=%v editing=%v", m.cur, m.picker.editing)
	}
	// Re-open from target keycap.
	_, m2 := newModelRepo(t)
	m2.width, m2.height = 100, 30
	lo2, _, dlo2, _ := m2.refChipZones()
	_ = lo2
	nm, cmd = m2.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: dlo2, Y: 0})
	m2 = runCmd(nm.(model), cmd)
	if m2.cur != pagePicker || m2.picker.editing != targetHead {
		t.Fatalf("click target keycap: cur=%v editing=%v", m2.cur, m2.picker.editing)
	}
}

func TestPickerTailAndFilterCount(t *testing.T) {
	m := openPickerModel(t)
	m.width, m.height = 120, 30
	if got := stripANSI(m.pageSpec().Tail(m)); strings.TrimSpace(got) == "" || !strings.Contains(got, "/") {
		t.Fatalf("picker tail = %q, want cursor/total", got)
	}
	// Filter the branch column and check the column header shows matched/total.
	m.picker.searching = true
	m.picker.filter = "mast"
	m.picker.bcursor, m.picker.boffset = 0, 0
	m.picker.loadCommits()
	m = runCmd(m, nil)
	plain := stripANSI(m.viewPicker())
	if !strings.Contains(plain, "matched") && !strings.Contains(plain, "/") && !strings.Contains(plain, "1/") {
		t.Fatalf("filtered column header should show match count:\n%s", plain)
	}
	lines := strings.Split(plain, "\n")
	colHeader := lines[2]
	if !strings.Contains(colHeader, "/") || !strings.Contains(colHeader, "mast") {
		t.Fatalf("column header should include filter + match count: %q", colHeader)
	}
}

func TestRepoAndClaudeBodyDedup(t *testing.T) {
	// Repo picker body starts with the first tree row (no root line).
	rm, root := repoPickerModel(t)
	rm.width, rm.height = 100, 20
	lines := strings.Split(stripANSI(rm.View()), "\n")
	if len(lines) < 3 {
		t.Fatalf("repo picker view too short")
	}
	if strings.HasPrefix(strings.TrimSpace(lines[2]), root) || strings.Contains(lines[2], root+"/") {
		t.Fatalf("repo body must not repeat the scan root line: %q", lines[2])
	}
	if !strings.Contains(lines[2], "go/") && !strings.Contains(lines[2], "mine/") {
		t.Fatalf("repo body first line should be the first tree row: %q", lines[2])
	}
	// Empty directory keeps the explanation with the scanned root.
	em := NewRepoPicker(t.TempDir(), DefaultOptions())
	em.width, em.height = 100, 20
	em = runCmd(em, em.Init())
	if !strings.Contains(stripANSI(em.View()), "no repositories found") {
		t.Fatalf("empty repo picker should show the no-repositories explanation")
	}
	// Claude picker has no duplicated heading line and no ref chips.
	cm := claudeTestModel(t)
	cm.width, cm.height = 100, 20
	cm.cur = pageClaude
	cm.prevPage = pageDiff
	cm.claudePage.discover = func(string) []claude.Session { return nil }
	nm, _ := cm.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'Y'}})
	cm = runCmd(nm.(model), nil)
	if cm.cur != pageClaude {
		t.Fatalf("Y should open claude picker when comments exist; cur=%v", cm.cur)
	}
	plain := stripANSI(cm.View())
	for _, ln := range strings.Split(plain, "\n") {
		if strings.TrimSpace(ln) == "running Claude sessions" {
			t.Fatalf("claude body must not repeat the heading line:\n%s", plain)
		}
	}
	hdr := strings.Split(plain, "\n")[0]
	if strings.Contains(hdr, "‹") || strings.Contains(hdr, "→") {
		t.Fatalf("claude header must not show ref chips: %q", hdr)
	}
	if !strings.Contains(hdr, shortHome(cm.repo.Dir)) {
		t.Fatalf("claude header should show the repo dir summary: %q", hdr)
	}
}

func TestTreeReviewedMarker(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 30
	if len(m.rows) == 0 {
		t.Skip("no rows")
	}
	row := firstFileRow(m)
	m.cursor = row
	before := stripANSI(m.renderRow(m.rows[row], false, false, m.width))
	if strings.Contains(before, "✓") {
		t.Fatalf("unreviewed row should not show the marker: %q", before)
	}
	if m.rows[row].Node.File == nil {
		t.Skip("first row is not a file")
	}
	m.rows[row].Node.File.Reviewed = true
	m.syncReviewed()
	after := stripANSI(m.renderRow(m.rows[row], false, false, m.width))
	if !strings.Contains(after, "✓") {
		t.Fatalf("reviewed row should show ✓: %q", after)
	}
	// The check lives in the right-hand status zone, right of the name, not
	// in a leading marker column.
	name := m.rows[row].Node.Name
	if ni, ci := strings.Index(after, name), strings.Index(after, "✓"); ni < 0 || ci < ni {
		t.Fatalf("✓ should sit right of the file name: %q", after)
	}
	// Row widths stay stable across reviewed/unreviewed.
	if vw(before) != vw(after) {
		t.Fatalf("row width changed: %d -> %d", vw(before), vw(after))
	}
}

// TestHeaderInputHint verifies the footer shows a context hint while the n
// input of the last-n quick action is open.
func TestHeaderInputHint(t *testing.T) {
	m := newQuickModel(t, 6)
	m.width, m.height = 120, 30
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'3'}})
	m = nm.(model)
	if !m.headerEditing() {
		t.Fatal("key 3 should open the n input")
	}
	foot := stripANSI(strings.Split(m.View(), "\n")[len(strings.Split(m.View(), "\n"))-1])
	if !strings.Contains(foot, "type n") || !strings.Contains(foot, "apply") {
		t.Fatalf("footer should show the n input context hint: %q", foot)
	}
	// Esc returns to the normal hint.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	foot = stripANSI(strings.Split(m.View(), "\n")[len(strings.Split(m.View(), "\n"))-1])
	if !strings.Contains(foot, "move") || strings.Contains(foot, "type n") {
		t.Fatalf("footer should return to the normal keycap hint: %q", foot)
	}
}

// TestStatusNoticeUsesBodyColor verifies a transient notice is neutral (Body)
// rather than the accent colour.
func TestStatusNoticeUsesBodyColor(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 80, 20
	m.setNotice("saved")
	_, color := m.statusBarText()
	if color != m.theme.Body {
		t.Fatalf("notice color = %q, want Body (%q)", color, m.theme.Body)
	}
}

// TestNarrowHeaderWithChipsStaysInWidth guards the review finding that the
// s/t keycaps made the chip block wider than the terminal at narrow widths:
// the header must stay on one line within the width and chip zones stay inside
// [0, width).
func TestNarrowHeaderWithChipsStaysInWidth(t *testing.T) {
	m := newQuickModel(t, 6)
	m.source = git.Ref{Branch: "work"}
	m.target = git.Ref{}
	m.width = 25
	out := m.View()
	if got := len(strings.Split(out, "\n")); got != m.height {
		t.Fatalf("narrow view has %d lines, want %d", got, m.height)
	}
	hdr := strings.Split(out, "\n")[0]
	if vw(hdr) > m.width {
		t.Fatalf("header overflows width %d: %d", m.width, vw(hdr))
	}
	lo, hi, dlo, dhi := m.refChipZones()
	if lo < 0 || hi < lo || dlo < hi || dhi < dlo || dhi > m.width {
		t.Fatalf("zones out of range at width %d: %d %d %d %d", m.width, lo, hi, dlo, dhi)
	}
	// Super-narrow: right block clipped, still one line tall.
	m.width = 10
	nh := len(strings.Split(m.View(), "\n"))
	if nh != m.height {
		t.Fatalf("w=10 view has %d lines, want %d", nh, m.height)
	}
}

// TestEmptyStatesStartAtBodyLineZero guards the "body does not repeat header"
// requirement: empty repo and Claude pickers start with the explanation on the
// first body line.
func TestEmptyStatesStartAtBodyLineZero(t *testing.T) {
	em := NewRepoPicker(t.TempDir(), DefaultOptions())
	em.width, em.height = 100, 24
	em = runCmd(em, em.Init())
	lines := strings.Split(stripANSI(em.View()), "\n")
	if !strings.Contains(lines[2], "no repositories found") {
		t.Fatalf("repo empty state should start on body line 0: %q", lines[2])
	}

	cm := claudeTestModel(t)
	cm.width, cm.height = 100, 24
	cm.claudePage.discover = func(string) []claude.Session { return nil }
	nm, _ := cm.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'Y'}})
	cm = runCmd(nm.(model), nil)
	if cm.cur != pageClaude {
		t.Fatalf("Y should open claude picker; cur=%v", cm.cur)
	}
	lines = strings.Split(stripANSI(cm.View()), "\n")
	if !strings.Contains(lines[2], "no running Claude sessions") {
		t.Fatalf("claude empty state should start on body line 0: %q", lines[2])
	}
}

// TestDiffSearchHintAndTitleColor checks the search-mode hint no longer shows
// the printable "/" as a key, and diff file/mode title segments stay Body
// while stats stay Dim.
func TestDiffSearchHintAndTitleColor(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width, m.height = 120, 30
	m.searchMode = true
	hint := m.pageSpec().Hint(m)
	if strings.Contains(stripANSI(hint), " / ") && strings.Contains(stripANSI(hint), "/ type") {
		t.Fatalf("search hint should not show / as a keycap: %q", stripANSI(hint))
	}
	if !strings.Contains(stripANSI(hint), "delete") || !strings.Contains(stripANSI(hint), "keep") {
		t.Fatalf("search hint should mention delete and keep: %q", stripANSI(hint))
	}
	m.searchMode = false
	title := m.pageSpec().Title(m)
	wantBody := fg(m.theme.Body, m.diffDetail())
	if !strings.Contains(title, wantBody) {
		t.Fatalf("diff detail should be Body coloured: %q", title)
	}
	if !strings.Contains(title, fg(m.theme.Body, m.diffMode())) {
		t.Fatalf("diff mode should be Body coloured: %q", title)
	}
}

// TestPickerHeaderClippedToLeftColumn guards that a long filter query plus the
// match count does not push the column separator past leftW.
func TestPickerHeaderClippedToLeftColumn(t *testing.T) {
	m := openPickerModel(t)
	m.width, m.height = 60, 30
	m.picker.searching = true
	m.picker.filter = "feature/branch-long"
	m.picker.bcursor, m.picker.boffset = 0, 0
	m.picker.loadCommits()
	lines := strings.Split(stripANSI(m.View()), "\n")
	header := lines[2]
	leftW, _ := m.pickerColumns()
	sepIdx := strings.Index(header, " │ ")
	if sepIdx < 0 {
		t.Fatalf("column separator missing in header: %q", header)
	}
	if got := vw(header[:sepIdx]); got > leftW {
		t.Fatalf("header left column width %d exceeds leftW %d: %q", got, leftW, header)
	}
}

// TestTreeRowStatusZone verifies the unified right-hand status zone: reviewed
// ✓ sits on the right (no leading marker column), comments show a glyph +
// count, low-attention adds "low", and directory rows carry no file-level
// status. Icons are off here, so the comment glyph falls back to ◆.
func TestTreeRowStatusZone(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 30
	m.opts.Icons = false
	if len(m.rows) == 0 {
		t.Skip("no rows")
	}
	row := firstFileRow(m)
	if m.rows[row].Node.File == nil {
		t.Skip("first row is not a file")
	}
	f := m.rows[row].Node.File
	f.Reviewed = true
	m.comments = map[string]map[string]Comment{
		f.Path: {"n:1": {New: 1, Text: "one"}, "n:2": {New: 2, Text: "two", Resolved: true}},
	}
	m.syncReviewed()
	line := stripANSI(m.renderRow(m.rows[row], false, false, m.width))
	// No leading marker column: the icon follows the branch rail directly.
	rail := strings.Index(line, "└─ ")
	if rail < 0 {
		rail = strings.Index(line, "├─ ")
	}
	if rail >= 0 {
		afterRail := line[rail+len("└─ "):]
		// With icons off the icon cell is one space, then the status letter:
		// the row must not start with a ✓ marker column.
		if strings.HasPrefix(afterRail, "✓") {
			t.Fatalf("no marker column should sit before the icon: %q", line)
		}
		if !strings.HasPrefix(afterRail, "  M") {
			t.Fatalf("icon/status should follow the rail directly: %q", line)
		}
	}
	if !strings.Contains(line, "✓") {
		t.Fatalf("reviewed file should show ✓ in the status zone: %q", line)
	}
	if !strings.Contains(line, "◆ 1/2") {
		t.Fatalf("one resolved of two comments should show ◆ 1/2: %q", line)
	}
	if !strings.Contains(line, "✓ · ◆ 1/2 · ") {
		t.Fatalf("all status tokens should share the · separator: %q", line)
	}
	// The ✓ must be right of the file name (status zone on the right).
	nameIdx := strings.Index(line, f.Path[strings.LastIndex(f.Path, "/")+1:])
	checkIdx := strings.Index(line, "✓")
	if nameIdx >= 0 && checkIdx < nameIdx {
		t.Fatalf("✓ should be right of the name: %q", line)
	}

	// Low-attention shown by a: zone adds "low"; all-resolved comments show
	// the total in the dim tone.
	g := m.rows[row].Node.File
	g.Reviewed = false
	g.LowAttention = true
	m.comments[g.Path] = map[string]Comment{
		"n:1": {New: 1, Text: "one", Resolved: true},
		"n:2": {New: 2, Text: "two", Resolved: true},
	}
	line = stripANSI(m.renderRow(m.rows[row], false, false, m.width))
	if !strings.Contains(line, "low") {
		t.Fatalf("low-attention file should show low in the zone: %q", line)
	}
	if !strings.Contains(line, "◆ 2/2") {
		t.Fatalf("all-resolved comments should show ◆ 2/2: %q", line)
	}
	if strings.Contains(line, "✓") {
		t.Fatalf("unreviewed file must not show ✓: %q", line)
	}

	// Directory rows never render file-level status items.
	dirRow := -1
	for i, r := range m.rows {
		if r.Node.IsDir {
			dirRow = i
			break
		}
	}
	if dirRow >= 0 {
		dirLine := stripANSI(m.renderRow(m.rows[dirRow], false, false, m.width))
		for _, bad := range []string{"✓", "◆", "low"} {
			if strings.Contains(dirLine, bad) {
				t.Fatalf("directory row must not show %q: %q", bad, dirLine)
			}
		}
	}
}

// TestTreeStatusZoneNarrowWidth guards no overflow and stable widths with the
// status zone at narrow terminal widths.
func TestTreeStatusZoneNarrowWidth(t *testing.T) {
	_, m := newModelRepo(t)
	m.opts.Icons = false
	if len(m.rows) == 0 {
		t.Skip("no rows")
	}
	row := firstFileRow(m)
	if m.rows[row].Node.File == nil {
		t.Skip("first row is not a file")
	}
	f := m.rows[row].Node.File
	f.Reviewed = true
	f.LowAttention = true
	m.comments = map[string]map[string]Comment{
		f.Path: {"n:1": {New: 1, Text: "one"}, "n:5": {New: 5, Text: "two"}},
	}
	for _, w := range []int{40, 60, 100} {
		line := m.renderRow(m.rows[row], true, false, w)
		if got := vw(line); got != w {
			t.Fatalf("w=%d row width = %d, want %d: %q", w, got, w, stripANSI(line))
		}
	}
}

// TestTreeStatusZoneDeepNarrow guards the review finding that a deep node in
// a narrow terminal dropped the whole zone: at least the trailing stat token
// must remain visible and the row must stay within the width.
func TestTreeStatusZoneDeepNarrow(t *testing.T) {
	_, m := newModelRepo(t)
	m.opts.Icons = false
	row := diff.Row{
		Depth: 5, Last: true, More: []bool{true, true, true, true, true},
		Node: &diff.TreeNode{Name: "deepfile.go", Path: "a.txt",
			File: &diff.FileEntry{Path: "a.txt", Reviewed: true, LowAttention: true, Status: diff.Modified, Added: 8, Deleted: 2}},
	}
	for _, w := range []int{30, 41, 46, 60, 100} {
		line := stripANSI(m.renderRow(row, false, false, w))
		if vw(line) != w {
			t.Fatalf("w=%d row width = %d: %q", w, vw(line), line)
		}
		if !strings.Contains(line, "+8 -2") {
			t.Fatalf("w=%d trailing stat should survive in the zone: %q", w, line)
		}
	}
}
