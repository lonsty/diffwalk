package ui

import (
	"errors"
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
	// Zone starts at the 'b ' keycap; clicking the keycap itself (first cell)
	// opens the base picker.
	nm, cmd := m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: lo, Y: 0})
	m = runCmd(nm.(model), cmd)
	if m.cur != pagePicker || m.picker.editing != editBase {
		t.Fatalf("click base keycap: cur=%v editing=%v", m.cur, m.picker.editing)
	}
	// Re-open from head keycap.
	_, m2 := newModelRepo(t)
	m2.width, m2.height = 100, 30
	lo2, _, dlo2, _ := m2.refChipZones()
	_ = lo2
	nm, cmd = m2.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: dlo2, Y: 0})
	m2 = runCmd(nm.(model), cmd)
	if m2.cur != pagePicker || m2.picker.editing != editHead {
		t.Fatalf("click head keycap: cur=%v editing=%v", m2.cur, m2.picker.editing)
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
	m.picker.loadCommits(m)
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
	if strings.Contains(hdr, "‹") || strings.Contains(hdr, " .. ") || strings.Contains(hdr, " ... ") {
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
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
	m = nm.(model)
	if !m.headerEditing() {
		t.Fatal("key 2 should open the n input")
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
// b/h keycaps made the chip block wider than the terminal at narrow widths:
// the header must stay on one line within the width and chip zones stay inside
// [0, width).
func TestNarrowHeaderWithChipsStaysInWidth(t *testing.T) {
	m := newQuickModel(t, 6)
	m.base = git.Ref{Branch: "work"}
	m.head = git.Ref{}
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

// TestEmptyStatesCenteredInBody guards the unified empty-state requirement:
// the repo and Claude picker empty explanations are centred in the body
// (horizontally and vertically) instead of pinned to the first body line.
func TestEmptyStatesCenteredInBody(t *testing.T) {
	em := NewRepoPicker(t.TempDir(), DefaultOptions())
	em.width, em.height = 100, 24
	em = runCmd(em, em.Init())
	checkCenteredEmptyBlock(t, em, "no repositories found")

	cm := claudeTestModel(t)
	cm.width, cm.height = 100, 24
	cm.claudePage.discover = func(string) []claude.Session { return nil }
	nm, _ := cm.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'Y'}})
	cm = runCmd(nm.(model), nil)
	if cm.cur != pageClaude {
		t.Fatalf("Y should open claude picker; cur=%v", cm.cur)
	}
	checkCenteredEmptyBlock(t, cm, "no running Claude sessions")
}

// checkCenteredEmptyBlock asserts that the page body shows want as a block
// centred both horizontally and vertically instead of pinned to the top.
func checkCenteredEmptyBlock(t *testing.T, m model, want string) {
	t.Helper()
	lines := strings.Split(stripANSI(m.View()), "\n")
	if len(lines) != m.height {
		t.Fatalf("view has %d lines, want %d", len(lines), m.height)
	}
	bodyH := m.bodyHeight()
	body := lines[2 : 2+bodyH]
	idx := -1
	for i, ln := range body {
		if strings.Contains(ln, want) {
			idx = i
			break
		}
	}
	if idx < 0 {
		t.Fatalf("empty state %q missing from body:\n%s", want, strings.Join(body, "\n"))
	}
	// The block is three lines; find its vertical extent.
	block := body[idx:min(idx+3, len(body))]
	top, bottom := idx, idx+len(block)
	if top < 1 {
		t.Fatalf("empty state pinned to the top of the body (line %d):\n%s", top, strings.Join(body, "\n"))
	}
	above, below := top, bodyH-bottom
	if d := above - below; d < -1 || d > 1 {
		t.Fatalf("empty state not vertically centred: %d blank rows above, %d below", above, below)
	}
	// Horizontal centring: each non-blank line's left and right margins
	// differ by at most one column.
	for _, ln := range block {
		plain := strings.TrimRight(ln, " ")
		if plain == "" {
			continue
		}
		left := len(plain) - len(strings.TrimLeft(plain, " "))
		right := m.width - vw(plain)
		if d := left - right; d < -1 || d > 1 {
			t.Fatalf("empty state not horizontally centred: left pad %d, right pad %d: %q", left, right, plain)
		}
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
	m.picker.loadCommits(m)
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
		f.Path: {"n:1": {New: 1, Messages: []Message{{Seq: 1, Body: "one"}}}, "n:2": {New: 2, Messages: []Message{{Seq: 1, Body: "two"}}, Resolved: true}},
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
		"n:1": {New: 1, Messages: []Message{{Seq: 1, Body: "one"}}, Resolved: true},
		"n:2": {New: 2, Messages: []Message{{Seq: 1, Body: "two"}}, Resolved: true},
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
		f.Path: {"n:1": {New: 1, Messages: []Message{{Seq: 1, Body: "one"}}}, "n:5": {New: 5, Messages: []Message{{Seq: 1, Body: "two"}}}},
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

// TestTreeDiffBarProportional verifies the per-file +/- change bar: channel
// width 16 on wide rows (width/5 on narrow rows), proportional to
// Added/Deleted against maxChange, binary files get no bar.
func TestTreeDiffBarProportional(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 120, 30
	m.opts.Icons = false
	full := &diff.FileEntry{Path: "a.go", Status: diff.Modified, Added: 8, Deleted: 0}
	mixed := &diff.FileEntry{Path: "b.go", Status: diff.Modified, Added: 4, Deleted: 4}
	addOnly := &diff.FileEntry{Path: "c.go", Status: diff.Added, Added: 16}
	delOnly := &diff.FileEntry{Path: "d.go", Status: diff.Deleted, Deleted: 16}
	bin := &diff.FileEntry{Path: "e.bin", Status: diff.Modified, IsBinary: true}
	m.maxChange = 16
	const w = 100 // wide row -> 16-cell bar
	if got := stripANSI(m.diffBar(full, w)); got != "++++++++" {
		t.Fatalf("full (50%% of max) bar = %q, want 8 pluses of 16", got)
	}
	if got := stripANSI(m.diffBar(mixed, w)); got != "++++----" {
		t.Fatalf("mixed bar = %q, want ++++----", got)
	}
	if got := stripANSI(m.diffBar(addOnly, w)); got != "++++++++++++++++" {
		t.Fatalf("max added bar = %q, want 16 pluses", got)
	}
	if got := stripANSI(m.diffBar(delOnly, w)); got != "----------------" {
		t.Fatalf("max deleted bar = %q, want 16 minuses", got)
	}
	if got := m.diffBar(bin, w); got != "" {
		t.Fatalf("binary file must not get a bar: %q", got)
	}
	if got := m.diffBar(&diff.FileEntry{Path: "x.go"}, w); got != "" {
		t.Fatalf("zero-change file must not get a bar: %q", got)
	}
	// Very small change still gets at least one cell.
	m.maxChange = 1000
	if got := stripANSI(m.diffBar(full, w)); len([]rune(got)) != 1 {
		t.Fatalf("tiny change bar = %q, want one cell", got)
	}
	// Narrow terminal shrinks the channel: width 60 -> 12 cells, 40 -> 8.
	if got := diffBarWidthFor(60); got != 12 {
		t.Fatalf("diffBarWidthFor(60) = %d, want 12", got)
	}
	if got := diffBarWidthFor(40); got != 8 {
		t.Fatalf("diffBarWidthFor(40) = %d, want 8", got)
	}
	if got := diffBarWidthFor(200); got != diffBarMaxWidth {
		t.Fatalf("diffBarWidthFor(200) = %d, want %d", got, diffBarMaxWidth)
	}
	// The bar is not a status token: it sits in a fixed-width column at the
	// row's right edge, left-aligned, so bars align across rows and their
	// lengths are directly comparable.
	m.maxChange = 16
	zone := m.fileStatusZone(full)
	if len(zone) == 0 || strings.Contains(stripANSI(m.joinStatusTokens(zone)), "++++") {
		t.Fatalf("bar must not be a status-zone token: %v", zone)
	}
	row := diff.Row{Node: &diff.TreeNode{Name: "a.go", Path: "a.go", File: full}, Last: true}
	line := stripANSI(m.renderRow(row, false, false, 100))
	trimmed := strings.TrimRight(line, " ")
	if !strings.HasSuffix(trimmed, "++++++++") {
		t.Fatalf("bar should be left-aligned in the right-edge column: %q", trimmed)
	}
	if strings.Index(trimmed, "++++++++") != len(trimmed)-8 {
		t.Fatalf("bar start should be fixed at width-1-barW: %q", trimmed)
	}
	// Shorter bar starts at the same column as the full one.
	shortRow := diff.Row{Node: &diff.TreeNode{Name: "b.go", Path: "b.go", File: mixed}, Last: true}
	shortLine := strings.TrimRight(stripANSI(m.renderRow(shortRow, false, false, 100)), " ")
	if idx := strings.Index(shortLine, "++++----"); idx != len(trimmed)-8 {
		t.Fatalf("short bar should start at the same column: %d vs %d (%q)", idx, len(trimmed)-8, shortLine)
	}
}

// TestMaxChangeCacheIncludesHiddenLowAttention verifies maxChange is
// computed over all files (including hidden low-attention) so toggling "a"
// does not change any bar width.
func TestMaxChangeCacheIncludesHiddenLowAttention(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 30
	m.files = []diff.FileEntry{
		{Path: "big.lock", LowAttention: true, Status: diff.Modified, Added: 40, Deleted: 0},
		{Path: "small.go", Status: diff.Modified, Added: 4, Deleted: 0},
	}
	m.maxChange = maxChangeOf(m.files)
	if m.maxChange != 40 {
		t.Fatalf("maxChange = %d, want 40 (includes low-attention)", m.maxChange)
	}
	before := m.renderRow(diff.Row{Node: &diff.TreeNode{Name: "small.go", Path: "small.go", File: &m.files[1]}, Last: true}, false, false, m.width)
	m.showAll = true
	after := m.renderRow(diff.Row{Node: &diff.TreeNode{Name: "small.go", Path: "small.go", File: &m.files[1]}, Last: true}, false, false, m.width)
	if stripANSI(before) != stripANSI(after) {
		t.Fatalf("bar width must not change with the low-attention filter:\n%q\n%q", stripANSI(before), stripANSI(after))
	}
}

// TestTreeStatusZoneDropsBarFirstOnNarrow verifies the clipping priority on
// narrow rows: the name clips first and the right-edge bar column is dropped
// before the status tokens, with the diff stat kept last.
func TestTreeStatusZoneDropsBarFirstOnNarrow(t *testing.T) {
	_, m := newModelRepo(t)
	m.opts.Icons = false
	m.maxChange = 60
	f := &diff.FileEntry{Path: "a.go", Status: diff.Modified, Added: 30, Deleted: 30, Reviewed: true}
	m.comments = map[string]map[string]Comment{f.Path: {"n:1": {New: 1, Messages: []Message{{Seq: 1, Body: "c"}}}}}
	row := diff.Row{Node: &diff.TreeNode{Name: "a.go", Path: "a.go", File: f}, Last: true}
	// Wide row keeps both the bar column and the tokens.
	wide := stripANSI(m.renderRow(row, false, false, 60))
	if !strings.Contains(wide, "++") || !strings.Contains(wide, "✓") || !strings.Contains(wide, "+30 -30") {
		t.Fatalf("wide row should show bar and zone: %q", wide)
	}
	// Very narrow row drops the bar column before the stat token survives.
	tiny := strings.TrimRight(stripANSI(m.renderRow(row, false, false, 14)), " ")
	if strings.Contains(tiny, "++") && strings.Contains(tiny, "+30 -30") {
		t.Fatalf("w=14 should not fit both bar and stat: %q", tiny)
	}
	// At a moderate width both bar and stat fit, with the stat right-aligned
	// against the bar column (constant position across rows).
	narrow := strings.TrimRight(stripANSI(m.renderRow(row, false, false, 24)), " ")
	if !strings.Contains(narrow, "+30 -30") {
		t.Fatalf("diff stat should survive on a narrow row: %q", narrow)
	}
	// The status tokens themselves keep their order and last-token rule.
	tokens := m.fileStatusZone(f)
	if len(tokens) == 0 || !strings.Contains(stripANSI(tokens[len(tokens)-1]), "+30") {
		t.Fatalf("diff stat should be the last status token: %v", tokens)
	}
}

// TestCommentIconGlyph checks the chosen Nerd Font comment glyph and the
// non-icon fallback.
func TestCommentIconGlyph(t *testing.T) {
	if got := commentIcon(true); got != "\U000f0189" {
		t.Fatalf("commentIcon(true) = %q, want nf-md-comment_text_outline U+F0189", got)
	}
	if got := commentIcon(false); got != "◆" {
		t.Fatalf("commentIcon(false) = %q, want ◆", got)
	}
}

// TestDiffBarColumnConsistentAcrossRows guards the review finding: at a given
// terminal width the bar column is present for every file row (its visibility
// must not depend on each row's own status tokens), so bars stay aligned and
// comparable. Also covers the single-cell direction fix and directory name
// clipping.
func TestDiffBarColumnConsistentAcrossRows(t *testing.T) {
	_, m := newModelRepo(t)
	m.opts.Icons = false
	m.maxChange = 40
	bare := &diff.FileEntry{Path: "bare.go", Status: diff.Modified, Added: 30, Deleted: 10}
	rich := &diff.FileEntry{Path: "rich.go", Status: diff.Modified, Added: 30, Deleted: 10, Reviewed: true}
	m.comments = map[string]map[string]Comment{"rich.go": {"n:1": {New: 1, Messages: []Message{{Seq: 1, Body: "c"}}}}}
	rows := []diff.Row{
		{Node: &diff.TreeNode{Name: "bare.go", Path: "bare.go", File: bare}, Last: true},
		{Node: &diff.TreeNode{Name: "rich.go", Path: "rich.go", File: rich}, Last: true},
	}
	for _, w := range []int{50, 60, 100} {
		barStart := w - 1 - diffBarWidthFor(w)
		lineBare := stripANSI(m.renderRow(rows[0], false, false, w))
		lineRich := stripANSI(m.renderRow(rows[1], false, false, w))
		// Measure column by rune index, not byte index: "✓" / "◆" are multi-byte.
		gotBare := len([]rune(lineBare[:strings.Index(lineBare, "+++")]))
		gotRich := len([]rune(lineRich[:strings.Index(lineRich, "+++")]))
		if (gotBare >= 0) != (gotRich >= 0) {
			t.Fatalf("w=%d bar visibility differs: bare=%q rich=%q", w, lineBare, lineRich)
		}
		if gotBare >= 0 && (gotBare != barStart || gotRich != barStart) {
			t.Fatalf("w=%d bar column start differs: bare=%d rich=%d want %d", w, gotBare, gotRich, barStart)
		}
	}
	// A mixed change that scales to a single cell shows the dominant side.
	m.maxChange = 1000
	f := &diff.FileEntry{Path: "a.go", Status: diff.Modified, Added: 10, Deleted: 1}
	if got := stripANSI(m.diffBar(f, 100)); got != "+" {
		t.Fatalf("one-cell mixed bar = %q, want + (dominant side)", got)
	}
	g := &diff.FileEntry{Path: "b.go", Status: diff.Modified, Added: 1, Deleted: 10}
	if got := stripANSI(m.diffBar(g, 100)); got != "-" {
		t.Fatalf("one-cell mixed bar = %q, want - (dominant side)", got)
	}
	// Long directory names are clipped within a narrow width.
	dirRow := diff.Row{Node: &diff.TreeNode{Name: "verylongdirectoryname", Path: "verylongdirectoryname", IsDir: true, Expanded: true, Files: 2, Reviewed: 1}, Last: true}
	line := stripANSI(m.renderRow(dirRow, false, false, 20))
	if vw(line) > 20 {
		t.Fatalf("long directory name overflowed width 20: vw=%d %q", vw(line), strings.TrimRight(line, " "))
	}
}

// TestTreeRootRowNeutralStyle verifies the project root line no longer uses
// the accent colour: the name is bold body text and the slash is dim.
func TestTreeRootRowNeutralStyle(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 30
	m.opts.Icons = false
	body := strings.Split(m.viewTree(), "\n")
	root := body[2] // header, rule, then body
	if !strings.Contains(root, bold(fg(m.theme.Body, m.projectName()))) {
		t.Fatalf("root name should be bold body colour: %q", root)
	}
	if !strings.Contains(root, fg(m.theme.Dim, "/")) {
		t.Fatalf("root slash should be dim: %q", root)
	}
	if strings.Contains(root, fg(m.theme.Accent, "")) {
		t.Fatalf("root row must not use the accent colour: %q", root)
	}
}

// TestTreeDirCountNeutralProgression verifies the directory count uses a
// neutral three-step progression (dim -> bold body -> reviewed) and never the
// accent colour.
func TestTreeDirCountNeutralProgression(t *testing.T) {
	_, m := newModelRepo(t)
	m.opts.Icons = false
	width := 100

	untouched := diff.Row{Node: &diff.TreeNode{Name: "a", Path: "a", IsDir: true, Expanded: true, Files: 3}, Last: true}
	line := m.renderRow(untouched, false, false, width)
	if !strings.Contains(line, fg(m.theme.Dim, "3")) {
		t.Fatalf("untouched count should be dim: %q", line)
	}
	if strings.Contains(line, fg(m.theme.Accent, "")) {
		t.Fatalf("untouched count must not use accent: %q", line)
	}

	partial := diff.Row{Node: &diff.TreeNode{Name: "a", Path: "a", IsDir: true, Expanded: true, Files: 3, Reviewed: 1}, Last: true}
	line = m.renderRow(partial, false, false, width)
	if !strings.Contains(line, bold(fg(m.theme.Body, "1/3"))) {
		t.Fatalf("in-progress count should be bold body: %q", line)
	}
	if strings.Contains(line, fg(m.theme.Accent, "")) {
		t.Fatalf("in-progress count must not use accent: %q", line)
	}

	done := diff.Row{Node: &diff.TreeNode{Name: "a", Path: "a", IsDir: true, Expanded: true, Files: 3, Reviewed: 3}, Last: true}
	line = m.renderRow(done, false, false, width)
	if !strings.Contains(line, fg(m.theme.Reviewed, "3/3")) {
		t.Fatalf("completed count should be reviewed dim: %q", line)
	}
	if strings.Contains(line, fg(m.theme.Accent, "")) {
		t.Fatalf("completed count must not use accent: %q", line)
	}
}

// rightTextEnd returns the column index (0-based) of the last non-space cell
// in a plain (ANSI-stripped) row.
func rightTextEnd(line string) int {
	trimmed := strings.TrimRight(line, " ")
	return vw(trimmed) - 1
}

// TestTreeDirCountAlignsWithFileStatusZone verifies directory counts share
// the file status zone's right edge: the bar slot sits at the row's right
// edge, and directory counts end where the file tokens end.
func TestTreeDirCountAlignsWithFileStatusZone(t *testing.T) {
	_, m := newModelRepo(t)
	m.opts.Icons = false
	m.maxChange = 40
	file := &diff.FileEntry{Path: "a.go", Status: diff.Modified, Added: 20, Deleted: 20}
	fileRow := diff.Row{Node: &diff.TreeNode{Name: "a.go", Path: "a.go", File: file}, Last: true}
	dirRow := diff.Row{Node: &diff.TreeNode{Name: "dir", Path: "dir", IsDir: true, Expanded: true, Files: 2, Reviewed: 1}, Last: true}
	for _, w := range []int{40, 60, 100} {
		fileLine := stripANSI(m.renderRow(fileRow, false, false, w))
		dirLine := stripANSI(m.renderRow(dirRow, false, false, w))
		// The file row ends with its bar at the right edge; the tokens end
		// just before the slot.
		bar := m.diffBar(file, w)
		if bar == "" {
			t.Fatalf("w=%d expected a bar", w)
		}
		if !strings.HasSuffix(strings.TrimRight(fileLine, " "), stripANSI(bar)) {
			t.Fatalf("w=%d file row should end with its bar: %q", w, fileLine)
		}
		tokenEnd := rightTextEnd(fileLine) - diffBarWidthFor(w) - 1
		dirEnd := rightTextEnd(dirLine)
		if dirEnd != tokenEnd {
			t.Fatalf("w=%d dir count ends at %d, file status zone ends at %d\nfile=%q\ndir =%q", w, dirEnd, tokenEnd, fileLine, dirLine)
		}
		if dirEnd >= w-1 {
			t.Fatalf("w=%d dir count should leave the bar slot blank, ended at %d", w, dirEnd)
		}
	}
}

// TestTreeDirCountNarrowFallbackToRowEdge verifies that when the file-row
// geometry at this width keeps no bar slot, a directory row's count falls back
// to the row edge and the row stays within the width. The slot decision is
// made from the file-row prefix (dir prefix + 2 for the status letter), so a
// directory and a file row at the same depth always agree.
func TestTreeDirCountNarrowFallbackToRowEdge(t *testing.T) {
	_, m := newModelRepo(t)
	m.opts.Icons = false
	dirRow := diff.Row{
		Depth: 3, Last: true, More: []bool{true, true, true},
		Node: &diff.TreeNode{Name: "dir", Path: "a/b/c/dir", IsDir: true, Expanded: true, Files: 2, Reviewed: 1},
	}
	// Rails (3*3), branch (3), icon cell (2: glyph + space), slash (1).
	dirPrefix := 3*3 + 3 + 2 + 1
	for w := dirPrefix + 4; w < dirPrefix+30; w++ {
		_, _, hasSlot := treeRowRightEdge(w, dirPrefix+2)
		dirLine := stripANSI(m.renderRow(dirRow, false, false, w))
		if vw(dirLine) != w {
			t.Fatalf("w=%d dir row width = %d, want %d: %q", w, vw(dirLine), w, dirLine)
		}
		if hasSlot {
			continue
		}
		if strings.Contains(dirLine, "…") {
			continue // name clipped: the count still holds the edge (same as file rows)
		}
		if got := rightTextEnd(dirLine); got != w-2 {
			t.Fatalf("w=%d dir count should end one space before the row edge (%d), got %d: %q", w, w-2, got, dirLine)
		}
		return
	}
	t.Fatal("no narrow width without the bar slot found")
}

// rootBodyLine returns the first body line (screen line 2) of the tree page
// with ANSI stripped.
func rootBodyLine(m model) string {
	body := strings.Split(stripANSI(m.viewTree()), "\n")
	if len(body) < 3 {
		return ""
	}
	return body[2]
}

// TestTreeRootLineShowsBranchAndStatus verifies the root line shows the
// checked-out branch and the status summary (mirroring the repository
// picker), omits counts when clean, and handles detached/error states.
func TestTreeRootLineShowsBranchAndStatus(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 30
	m.status = git.RepoStatus{Branch: "main"}
	m.statusOK = true
	line := rootBodyLine(m)
	if !strings.Contains(line, m.projectName()+"/") || !strings.Contains(line, "main") {
		t.Fatalf("clean root line should show repo and branch: %q", line)
	}
	for _, bad := range []string{"+", "!", "?", "⇡", "⇣"} {
		if strings.Contains(line, bad) {
			t.Fatalf("clean root line must not show status marker %q: %q", bad, line)
		}
	}

	m.status = git.RepoStatus{Branch: "main", Staged: 1, Modified: 2, Untracked: 1, Ahead: 1, Behind: 3}
	line = rootBodyLine(m)
	for _, want := range []string{"main", "+1", "!2", "?1", "⇡1", "⇣3"} {
		if !strings.Contains(line, want) {
			t.Fatalf("dirty root line missing %q: %q", want, line)
		}
	}

	m.status = git.RepoStatus{Detached: true, DetachedShort: "1a2b3c4"}
	line = rootBodyLine(m)
	if !strings.Contains(line, "@1a2b3c4") {
		t.Fatalf("detached root line should show @short: %q", line)
	}

	// Status read failure: no counts, root line still shows the name.
	m.statusOK = false
	line = rootBodyLine(m)
	if !strings.Contains(line, m.projectName()+"/") {
		t.Fatalf("status error should keep the repo name: %q", line)
	}
	if strings.Contains(line, "main") || strings.Contains(line, "@") {
		t.Fatalf("status error must not show branch/status: %q", line)
	}

	// The status markers use no accent colour on the tree body.
	m.status = git.RepoStatus{Branch: "main", Staged: 1, Modified: 2, Untracked: 1, Ahead: 1, Behind: 3}
	m.statusOK = true
	raw := strings.Split(m.viewTree(), "\n")[2]
	if strings.Contains(raw, fg(m.theme.Accent, "")) {
		t.Fatalf("root status must not use accent colour: %q", raw)
	}
}

// TestTreeRootLineClipsToWidth verifies a long root line never overflows the
// terminal width.
func TestTreeRootLineClipsToWidth(t *testing.T) {
	_, m := newModelRepo(t)
	m.opts.Icons = false
	m.status = git.RepoStatus{Branch: "feature/very-long-branch-name", Staged: 12, Modified: 34, Untracked: 56, Ahead: 7, Behind: 8}
	m.statusOK = true
	for _, w := range []int{20, 30, 40, 60} {
		line := m.treeRootLine(w)
		if vw(line) > w {
			t.Fatalf("w=%d root line overflows: vw=%d %q", w, vw(line), stripANSI(line))
		}
	}
}

// TestTreeFetchKeyTriggersAsyncFetch verifies R on the tree page starts an
// async fetch, sets the fetching status, and applies results; other pages do
// not respond to R.
func TestTreeFetchKeyTriggersAsyncFetch(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 30

	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'R'}})
	m = nm.(model)
	if !m.fetching {
		t.Fatal("R on tree should set fetching")
	}
	if cmd == nil {
		t.Fatal("R on tree should return a fetch command")
	}
	if got := stripANSI(m.View()); !strings.Contains(lastLine(got), "fetching…") {
		t.Fatalf("status bar should show fetching: %q", lastLine(got))
	}
	// A second R while fetching is ignored.
	nm, cmd2 := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'R'}})
	m = nm.(model)
	if cmd2 != nil {
		t.Fatal("second R while fetching should be ignored")
	}
	// Drive the command to completion (the fixture has no remotes: fetch is a
	// fast no-op).
	msg := cmd()
	nm, _ = m.Update(msg)
	m = nm.(model)
	if m.fetching || m.fetchErr != "" {
		t.Fatalf("fetch with no remotes should finish cleanly: fetching=%v err=%q", m.fetching, m.fetchErr)
	}
	if !strings.Contains(m.notice, "fetch") {
		t.Fatalf("successful fetch should leave a notice, got %q", m.notice)
	}

	// Failure path: the error lands in the status bar and clears on r.
	m.fetchErr = "remote unreachable"
	if got := footerLine(m.View()); !strings.Contains(got, "fetch failed: remote unreachable") {
		t.Fatalf("status bar should show the fetch error: %q", got)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	m = nm.(model)
	if m.fetchErr != "" {
		t.Fatalf("reload r should clear the fetch error, got %q", m.fetchErr)
	}

	// Other pages ignore R.
	m.cur = pageDiff
	m.diffLines = []string{"a"}
	m.diffPlain = []string{"a"}
	nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'R'}})
	m = nm.(model)
	if cmd != nil || m.fetching {
		t.Fatalf("R on diff page should do nothing: cmd=%v fetching=%v", cmd, m.fetching)
	}
	m.cur = pageTree
	m.showHelp = true
	nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'R'}})
	m = nm.(model)
	if cmd != nil || m.fetching {
		t.Fatalf("R in help overlay should do nothing: cmd=%v fetching=%v", cmd, m.fetching)
	}
	m.showHelp = false
	nm, cmd = m.openPicker(editBase)
	m = runCmd(nm.(model), cmd)
	nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'R'}})
	m = nm.(model)
	if cmd != nil || m.fetching {
		t.Fatalf("R in ref picker should do nothing: cmd=%v fetching=%v", cmd, m.fetching)
	}
}

// TestFetchMsgAppliesOnlyCurrentGen verifies a stale fetch result is dropped.
func TestFetchMsgAppliesOnlyCurrentGen(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 30
	m.fetchGen = 5
	m.fetching = true
	nm, _ := m.Update(fetchMsg{gen: 4, err: errors.New("old boom")})
	m = nm.(model)
	if m.fetchErr != "" || !m.fetching {
		t.Fatalf("stale fetch result must be ignored: err=%q fetching=%v", m.fetchErr, m.fetching)
	}
	nm, _ = m.Update(fetchMsg{gen: 5, err: errors.New("new boom")})
	m = nm.(model)
	if m.fetchErr != "new boom" || m.fetching {
		t.Fatalf("current fetch result should apply: err=%q fetching=%v", m.fetchErr, m.fetching)
	}
}

// TestNarrowTitleKeepsCompareBadge guards the header clipping priority: when
// the terminal is too narrow for the full title and ref chips, statistics and
// diff detail are shed first while the page context and the [N-dot] badge
// survive.
func TestNarrowTitleKeepsCompareBadge(t *testing.T) {
	m := newQuickModel(t, 6)
	m.base = git.Ref{Branch: "work"}
	m.head = git.Ref{}
	// Tree title with long comment stats.
	m.tree = m.tree[:0]
	m.rows = nil
	m.comments = map[string]map[string]Comment{
		"pkg/sub/file_0.go": {"a": {ID: "a", New: 1, Messages: []Message{{Seq: 1, Body: "x"}}}},
	}
	for w := 60; w >= 48; w-- {
		m.width = w
		hdr := stripANSI(strings.Split(m.View(), "\n")[0])
		if !strings.Contains(hdr, "tree") || !strings.Contains(hdr, "[2-dot]") {
			t.Fatalf("w=%d tree header lost context or badge: %q", w, hdr)
		}
		if vw(hdr) > w {
			t.Fatalf("w=%d tree header overflows: %d > %d", w, vw(hdr), w)
		}
	}
	// Diff title: the detail path truncates, the badge stays.
	dm := diffModelWithLines(t, unifiedLines())
	dm.width, dm.height = 70, 20
	dm.diffPath = "internal/logic/pipeline.go"
	dm.cur = pageDiff
	hdr := stripANSI(strings.Split(dm.View(), "\n")[0])
	if !strings.Contains(hdr, "diff") || !strings.Contains(hdr, "[2-dot]") {
		t.Fatalf("narrow diff header lost context or badge: %q", hdr)
	}
	if vw(hdr) > dm.width {
		t.Fatalf("narrow diff header overflows: %d > %d", vw(hdr), dm.width)
	}
	// At a comfortable width the full detail path remains.
	dm.width = 160
	hdr = stripANSI(strings.Split(dm.View(), "\n")[0])
	if !strings.Contains(hdr, "internal/logic/pipeline.go") || !strings.Contains(hdr, "[2-dot]") {
		t.Fatalf("wide diff header missing detail or badge: %q", hdr)
	}
}

// TestNarrowTitleEmojiWidthStaysInWidth guards that truncating a detail
// segment with wide emoji graphemes keeps the header within the terminal
// width so the badge cannot collide with the right chips.
func TestNarrowTitleEmojiWidthStaysInWidth(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.cur = pageDiff
	m.diffPath = "🚀🚀🚀🚀/x.go"
	for w := 80; w >= 28; w-- {
		m.width, m.height = w, 20
		line := strings.Split(m.View(), "\n")[0]
		if got := vw(line); got > w {
			t.Fatalf("w=%d emoji title header overflows: %d > %d: %q", w, got, w, stripANSI(line))
		}
	}
}

// TestDiffSearchNoMatchTailStates guards the diff footer's search reading:
// a query with no match shows an explicit "no match" notice both while
// typing and after Enter keeps the query, and clearing restores the plain
// footer.
func TestDiffSearchNoMatchTailStates(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width, m.height = 100, 24
	m = pressKey(m, "/")
	for _, ch := range []string{"z", "z", "z"} {
		m = pressKey(m, ch)
	}
	if tail := stripANSI(m.pageSpec().Tail(m)); !strings.Contains(tail, "/zzz") || !strings.Contains(tail, "no match") {
		t.Fatalf("input-state tail = %q, want /zzz no match", tail)
	}
	if foot := footerOf(m); strings.Contains(foot, "0/0") {
		t.Fatalf("no-match footer should not show 0/0: %q", foot)
	}
	m = pressKey(m, "enter")
	if tail := stripANSI(m.pageSpec().Tail(m)); !strings.Contains(tail, "/zzz") || !strings.Contains(tail, "no match") {
		t.Fatalf("kept-query tail = %q, want /zzz no match", tail)
	}
	// Esc clears the kept query and removes the notice.
	m = pressKey(m, "esc")
	if tail := stripANSI(m.pageSpec().Tail(m)); strings.Contains(tail, "no match") || strings.Contains(tail, "/zzz") {
		t.Fatalf("cleared tail should drop the search reading: %q", tail)
	}
	// A query with matches keeps the i/n reading.
	m = pressKey(m, "/")
	for _, ch := range []string{"o", "n", "e"} {
		m = pressKey(m, ch)
	}
	if tail := stripANSI(m.pageSpec().Tail(m)); !strings.Contains(tail, "/one") || !strings.Contains(tail, "1/1") {
		t.Fatalf("matched tail = %q, want /one 1/1", tail)
	}
}

// TestTreeCursorFollowsDiffFile guards that J/K navigation in the diff page
// and returning to the tree leave the tree cursor on the file being viewed.
func TestTreeCursorFollowsDiffFile(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 30
	first := firstFileRow(m)
	m.cursor = first
	m = pressKey(m, "enter")
	if m.cur != pageDiff {
		t.Fatalf("Enter should open diff, cur=%v", m.cur)
	}
	opened := m.diffPath
	cmd := m.gotoAdjacentFile(1)
	if cmd == nil {
		t.Fatal("J should move to the next file")
	}
	m = runCmd(m, cmd)
	next := m.diffPath
	if next == "" || next == opened {
		t.Fatalf("adjacent navigation did not change file: %q -> %q", opened, next)
	}
	if m.cursor < 0 || m.cursor >= len(m.rows) || m.rows[m.cursor].Node == nil || m.rows[m.cursor].Node.Path != next {
		t.Fatalf("after J tree cursor = %d (%+v), want row for %q", m.cursor, m.rows[m.cursor].Node, next)
	}
	// Returning to the tree leaves the cursor on the file shown in the diff.
	m = pressKey(m, "esc")
	if m.cur != pageTree {
		t.Fatalf("Esc should close the diff, cur=%v", m.cur)
	}
	if m.cursor < 0 || m.cursor >= len(m.rows) || m.rows[m.cursor].Node == nil || m.rows[m.cursor].Node.Path != next {
		t.Fatalf("tree cursor = %d (%+v), want row for %q", m.cursor, m.rows[m.cursor].Node, next)
	}
	// When the file's row is hidden from the tree, the cursor stays put.
	_, m2 := newModelRepo(t)
	m2.width, m2.height = 100, 30
	first2 := firstFileRow(m2)
	m2.cursor = first2
	m2 = pressKey(m2, "enter")
	target := m2.diffPath
	m2.rows = nil // simulate a filtered tree with no visible rows
	m2.cursor = 0
	m2 = pressKey(m2, "esc")
	if m2.cursor != 0 || target == "" {
		t.Fatalf("hidden file row should keep the tree cursor, got %d", m2.cursor)
	}
}

// TestChipSeparatorHoverAndClickTogglesCompare guards the range separator in
// the header chips: hovering highlights it and clicking toggles two-dot /
// three-dot like c, without changing the selected refs.
func TestChipSeparatorHoverAndClickTogglesCompare(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 30
	sepLo, sepHi := m.refChipSepZone()
	x := (sepLo + sepHi) / 2
	nm, _ := m.Update(tea.MouseMsg{Action: tea.MouseActionMotion, Button: tea.MouseButtonNone, X: x, Y: 0})
	m = nm.(model)
	if m.hoverChip != 3 {
		t.Fatalf("hoverChip = %d, want 3 (separator)", m.hoverChip)
	}
	if !strings.Contains(m.View(), "\x1b[48;5;"+m.theme.HoverBg+"m") {
		t.Fatalf("hovered separator should use HoverBg")
	}
	// Click toggles the compare mode and reloads.
	before := m.compare
	nm, cmd := m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: x, Y: 0})
	m = runCmd(nm.(model), cmd)
	if m.compare == before {
		t.Fatalf("separator click did not toggle compare mode")
	}
	if m.cur != pageTree {
		t.Fatalf("separator click changed page to %v", m.cur)
	}
	// Clicking again returns to the original mode; the separator text follows.
	nm, cmd = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: x, Y: 0})
	m = runCmd(nm.(model), cmd)
	if m.compare != before {
		t.Fatalf("second separator click: compare=%v, want %v", m.compare, before)
	}
	// On the ref picker, clicking the separator flips the mode and keeps the
	// picker open.
	nm, cmd = m.openPicker(editBase)
	m = runCmd(nm.(model), cmd)
	if m.cur != pagePicker {
		t.Fatalf("picker did not open")
	}
	want := otherCompare(m.compare)
	sepLo, sepHi = m.refChipSepZone()
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: (sepLo + sepHi) / 2, Y: 0})
	m = nm.(model)
	if m.cur != pagePicker || m.compare != want {
		t.Fatalf("picker separator click: cur=%v compare=%v, want pagePicker/%v", m.cur, m.compare, want)
	}
}

// TestChipZonesTrackQuickBlockAndClipAtNarrowWidth guards that chip click
// zones follow the rendered header geometry when quick buttons push the chips
// and when the right block is clipped or the separator falls off-screen.
func TestChipZonesTrackQuickBlockAndClipAtNarrowWidth(t *testing.T) {
	_, m := newModelRepo(t)
	for _, w := range []int{140, 110, 95, 80, 60, 40, 25, 10} {
		m.width, m.height = w, 30
		plainR := []rune(stripANSI(strings.Split(m.View(), "\n")[0]))
		plain := string(plainR)
		// Find where the rendered base chip starts (rune index, matching zones).
		idx := -1
		if bi := strings.Index(plain, "b ‹"); bi >= 0 {
			idx = len([]rune(plain[:bi]))
		}
		if idx >= 0 {
			lo, hi, dlo, dhi := m.refChipZones()
			if lo != idx {
				t.Fatalf("width %d: base zone lo=%d, rendered base keycap at %d: %q", w, lo, idx, plain)
			}
			// The separator zone, when present, must land on dots in the
			// rendered row and never on the flanking spaces.
			slo, shi := m.refChipSepZone()
			if shi > slo {
				if slo < 0 || shi > len(plainR) || !isDots(string(plainR[slo:shi])) {
					t.Fatalf("width %d: sep zone [%d,%d) reads %q, want dots", w, slo, shi, string(plainR[slo:shi]))
				}
				if slo > 0 && plainR[slo-1] != ' ' {
					t.Fatalf("width %d: sep zone starts inside non-space: %q", w, string(plainR[slo-1:shi]))
				}
			}
			_ = hi
			// Head zone must point at the rendered head keycap when visible.
			hidx := -1
			if hi := strings.Index(plain, "h ‹"); hi >= 0 {
				hidx = len([]rune(plain[:hi]))
			}
			if hidx >= 0 && dhi > dlo && dlo != hidx {
				t.Fatalf("width %d: head zone lo=%d, rendered head keycap at %d: %q", w, dlo, hidx, plain)
			}
		}
	}
}

func isDots(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r != '.' {
			return false
		}
	}
	return true
}
