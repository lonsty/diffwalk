package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/git"
)

// TestRepoStatusLegendAligned guards that every repo status legend row starts
// its description in the same column as the keymap rows and that long key
// names ((no commits), A ? M D R) do not push the description right.
func TestRepoStatusLegendAligned(t *testing.T) {
	m := testModel(0)
	m.width, m.height = 100, 30
	legend := m.repoStatusLegend()
	keymapLines := m.helpKeymapLines()
	if len(legend) < 9 || len(keymapLines) < 2 {
		t.Fatalf("legend=%d keymap=%d", len(legend), len(keymapLines))
	}
	wantCol := 3 + helpKeyWidth()
	for _, row := range []struct {
		line string
		desc string
	}{
		{legend[1], "staged changes"},
		{legend[7], "repository has no commits yet"},
		{legend[8], "change status: added, untracked (?)"},
		{keymapLines[1], ""},
	} {
		if row.desc == "" {
			continue
		}
		plain := stripANSI(row.line)
		idx := strings.Index(plain, row.desc)
		if idx < 0 {
			t.Fatalf("description %q not found in %q", row.desc, plain)
		}
		if col := vw(plain[:idx]); col != wantCol {
			t.Fatalf("description %q starts at column %d, want %d: %q", row.desc, col, wantCol, plain)
		}
	}
}

// TestHelpSearchFiltersAndKeepsSections guards that / in help filters rows by
// key/description, keeps only sections with matches, keeps the search open
// until Esc clears it, and treats ?, q and digits as query characters.
func TestHelpSearchFiltersAndKeepsSections(t *testing.T) {
	m := testModel(0)
	m.width, m.height = 100, 20
	m = pressKey(m, "?")
	if !m.showHelp {
		t.Fatal("? should open help")
	}
	m = pressKey(m, "/")
	if !m.helpSearching {
		t.Fatal("/ should enter help search input")
	}
	if b := m.pageSpec().Badge(m); b != "search" {
		t.Fatalf("help search badge = %q, want search", b)
	}
	hint := stripANSI(m.pageSpec().Hint(m))
	for _, want := range []string{"type", "delete", "keep", "clear"} {
		if !strings.Contains(hint, want) {
			t.Fatalf("help search hint missing %q: %q", want, hint)
		}
	}
	for _, r := range "outdated" {
		m = pressKey(m, string(r))
	}
	if m.helpQuery != "outdated" {
		t.Fatalf("help query = %q", m.helpQuery)
	}
	lines := stripANSI(strings.Join(m.helpLines(), "\n"))
	if !strings.Contains(lines, "outdated") {
		t.Fatalf("filtered help missing outdated entry:\n%s", lines)
	}
	if strings.Contains(lines, "filter files by path") {
		t.Fatalf("filtered help should drop non-matching tree rows:\n%s", lines)
	}
	// Section titles without matches are dropped; the diff section stays.
	if strings.Contains(lines, "── navigation") {
		t.Fatalf("filtered help should drop empty navigation section:\n%s", lines)
	}
	if !strings.Contains(lines, "── diff") {
		t.Fatalf("filtered help missing diff section:\n%s", lines)
	}
	// Enter keeps the filter and exits the input; the query stays visible.
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if m.helpSearching || m.helpQuery != "outdated" {
		t.Fatalf("Enter should keep query and exit input: searching=%v q=%q", m.helpSearching, m.helpQuery)
	}
	if b := m.pageSpec().Badge(m); b != "search outdated" {
		t.Fatalf("kept help search badge = %q, want search outdated", b)
	}
	if got := stripANSI(m.pageSpec().Tail(m)); !strings.Contains(got, "/outdated") {
		t.Fatalf("kept help search tail missing query: %q", got)
	}
	// First Esc/q clears the kept query but leaves help open.
	m = pressKey(m, "esc")
	if !m.showHelp || m.helpQuery != "" {
		t.Fatalf("first Esc should clear query and stay in help: show=%v q=%q", m.showHelp, m.helpQuery)
	}
	m = pressKey(m, "q")
	if m.showHelp {
		t.Fatal("second Esc/q should close help")
	}
}

// TestHelpSearchNoMatchAndSpecialCharacters guards that a query with no
// matches shows an explanation, and that ?/q/digits are typed while searching
// instead of closing help or opening another modal.
func TestHelpSearchNoMatchAndSpecialCharacters(t *testing.T) {
	m := testModel(0)
	m.width, m.height = 24, 10
	m = pressKey(m, "?")
	m = pressKey(m, "/")
	for _, ch := range []string{"?", "q", "1"} {
		m = pressKey(m, ch)
		if !m.showHelp || !m.helpSearching {
			t.Fatalf("%s should be typed in help search: show=%v searching=%v", ch, m.showHelp, m.helpSearching)
		}
	}
	if m.helpQuery != "?q1" {
		t.Fatalf("help query = %q, want ?q1", m.helpQuery)
	}
	out := stripANSI(strings.Join(m.helpLines(), "\n"))
	if !strings.Contains(out, `no keys match "?q1"`) {
		t.Fatalf("no-match help should explain:\n%s", out)
	}
	// Esc only clears the input (stays in help); a second Esc closes.
	m = pressKey(m, "esc")
	if m.helpSearching || !m.showHelp || m.helpQuery != "" {
		t.Fatalf("Esc in search should clear and stay: searching=%v show=%v q=%q", m.helpSearching, m.showHelp, m.helpQuery)
	}
	m = pressKey(m, "esc")
	if m.showHelp {
		t.Fatal("second Esc should close help")
	}
	// ? closes help directly and resets any kept query.
	m = pressKey(m, "?")
	m = pressKey(m, "/")
	m = pressKey(m, "j")
	m = pressKey(m, "enter")
	m = pressKey(m, "?")
	if m.showHelp || m.helpQuery != "" || m.helpSearching {
		t.Fatalf("? should close help and reset search: show=%v q=%q searching=%v", m.showHelp, m.helpQuery, m.helpSearching)
	}
}

// TestHelpSearchClickBlursAndWheelScrolls guards that the help overlay only
// scrolls on wheel, and that a click blurs the search keeping the query.
func TestHelpSearchClickBlursAndWheelScrolls(t *testing.T) {
	m := testModel(0)
	m.width, m.height = 100, 8
	m = pressKey(m, "?")
	m = pressKey(m, "/")
	for _, r := range "repo" {
		m = pressKey(m, string(r))
	}
	nm, _ := m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 4, Y: 4})
	m = nm.(model)
	if !m.showHelp || m.helpSearching || m.helpQuery != "repo" {
		t.Fatalf("help click should blur search keeping query: show=%v searching=%v q=%q", m.showHelp, m.helpSearching, m.helpQuery)
	}
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelDown, X: 4, Y: 4})
	m = nm.(model)
	if m.helpOff == 0 {
		t.Fatal("wheel should scroll filtered help when it overflows")
	}
}

func repoFilterTestModel(t *testing.T) model {
	t.Helper()
	entries := []repoEntry{
		{Info: git.RepoInfo{Path: "/root/go/proj1", Rel: "go/proj1", Name: "proj1"}},
		{Info: git.RepoInfo{Path: "/root/go/sub/proj2", Rel: "go/sub/proj2", Name: "proj2"}},
		{Info: git.RepoInfo{Path: "/root/mine/diffwalk", Rel: "mine/diffwalk", Name: "diffwalk"}},
	}
	m := NewRepoPicker("/root", DefaultOptions())
	m.width, m.height = 100, 30
	m.rps.tree = buildRepoTree(entries)
	annotateRepos(m.rps.tree)
	m.rps.scanned = true
	m.rps.loading = false
	m.rps.refreshRows()
	return m
}

// TestRepoFilterFiltersAndKeepsAncestors guards the repo picker's / filter:
// matching repos keep their group directories, rows lay out expanded while
// filtering without changing node state, and the badge/hint reflect input.
func TestRepoFilterFiltersAndKeepsAncestors(t *testing.T) {
	m := repoFilterTestModel(t)
	if len(m.rps.rows) != 6 {
		t.Fatalf("unfiltered rows = %d, want 6", len(m.rps.rows))
	}
	m = pressKey(m, "/")
	if !m.rps.filterMode {
		t.Fatal("/ should enter repo filter input")
	}
	if b := m.pageSpec().Badge(m); b != "filter" {
		t.Fatalf("empty repo filter badge = %q, want filter", b)
	}
	hint := stripANSI(m.pageSpec().Hint(m))
	for _, want := range []string{"filter", "keep", "clear"} {
		if !strings.Contains(hint, want) {
			t.Fatalf("repo filter hint missing %q: %q", want, hint)
		}
	}
	for _, r := range "proj2" {
		m = pressKey(m, string(r))
	}
	if m.rps.filter != "proj2" {
		t.Fatalf("repo filter = %q", m.rps.filter)
	}
	if b := m.pageSpec().Badge(m); b != "filter proj2" {
		t.Fatalf("repo filter badge = %q, want filter proj2", b)
	}
	names := rowNames(m.rps.rows)
	// go/, go/sub/, go/sub/proj2
	if len(names) != 3 || names[0] != "go" || names[1] != "sub" || names[2] != "proj2" {
		t.Fatalf("filtered repo rows = %v, want [go sub proj2]", names)
	}
	// Filtering does not mutate the nodes' Expanded state.
	if !m.rps.tree[0].Expanded || !m.rps.tree[0].Children[0].Expanded {
		t.Fatal("filter must not change node Expanded")
	}
	// Enter keeps the filter and exits the input.
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if m.rps.filterMode || m.rps.filter != "proj2" || len(m.rps.rows) != 3 {
		t.Fatalf("Enter should keep repo filter: mode=%v filter=%q rows=%d", m.rps.filterMode, m.rps.filter, len(m.rps.rows))
	}
	// Esc while outside input clears the kept filter; a second Esc quits.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.rps.filter != "" || len(m.rps.rows) != 6 {
		t.Fatalf("Esc should clear repo filter: %q rows=%d", m.rps.filter, len(m.rps.rows))
	}
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if !m.quit && cmd == nil {
		t.Fatal("Esc with no filter should quit the repo picker")
	}
}

// TestRepoFilterInputOwnsSpecialKeysAndBlur guards that ?/q/digits are typed
// in repo filter input and a body click blurs keeping the filter.
func TestRepoFilterInputOwnsSpecialKeysAndBlur(t *testing.T) {
	m := repoFilterTestModel(t)
	m = pressKey(m, "/")
	for _, ch := range []string{"?", "q", "1"} {
		m = pressKey(m, ch)
		if m.showHelp || !m.rps.filterMode {
			t.Fatalf("%s in repo filter should be typed: help=%v mode=%v", ch, m.showHelp, m.rps.filterMode)
		}
	}
	if m.rps.filter != "?q1" {
		t.Fatalf("repo filter = %q, want ?q1", m.rps.filter)
	}
	// Body click blurs the input keeping the query; no row action fires.
	nm, _ := m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 4, Y: 3})
	m = nm.(model)
	if m.rps.filterMode || m.rps.filter != "?q1" {
		t.Fatalf("click should blur repo filter keeping query: mode=%v filter=%q", m.rps.filterMode, m.rps.filter)
	}
	// A no-match query shows the explanation instead of a blank body.
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 4, Y: 3})
	m = nm.(model)
	m.rps.filter = "zzz"
	m.rps.refreshRows()
	out := stripANSI(m.View())
	if !strings.Contains(out, `no repositories match "zzz"`) {
		t.Fatalf("no-match repo filter should show explanation:\n%s", out)
	}
}

// TestRepoFilterClearedWhenOpeningRepo guards that entering a repository from
// a filtered list clears the filter so returning shows the full list.
func TestRepoFilterClearedWhenOpeningRepo(t *testing.T) {
	m, _ := repoPickerModel(t)
	m = pressKey(m, "/")
	for _, r := range "proj1" {
		m = pressKey(m, string(r))
	}
	m = pressKey(m, "enter")
	// Find the repository row and open it.
	for i, r := range m.rps.rows {
		if r.Node.Entry != nil {
			m.rps.cursor = i
			break
		}
	}
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	mm, ok := nm.(model)
	m = runCmd(mm, cmd)
	if m.cur != pageTree || !m.fromPicker {
		t.Fatalf("entering repo from filter: cur=%v fromPicker=%v", m.cur, m.fromPicker)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.cur != pageRepo {
		t.Fatalf("back to repo picker: cur=%v", m.cur)
	}
	if m.rps.filter != "" || m.rps.filterMode {
		t.Fatalf("filter should be cleared after entering repo: %q mode=%v", m.rps.filter, m.rps.filterMode)
	}
	if len(m.rps.rows) != 4 {
		t.Fatalf("returned repo rows = %d, want 4 (full list)", len(m.rps.rows))
	}
	_ = ok
}

// TestHelpSearchOwnsKeysOverPageInput guards that the help overlay's search
// stays in the help modal layer: the underlying page keeps its kept filter,
// help search keys never leak into it, and closing help restores the page.
func TestHelpSearchOwnsKeysOverPageInput(t *testing.T) {
	m := testModel(4)
	m.width, m.height = 100, 20
	m = pressKey(m, "/")
	m = pressKey(m, "a")
	m = pressKey(m, "enter")
	if m.filterMode || m.filter != "a" {
		t.Fatalf("kept tree filter setup: mode=%v filter=%q", m.filterMode, m.filter)
	}
	m = pressKey(m, "?")
	m = pressKey(m, "/")
	// Force the page input flag back on to prove the help layer still owns
	// the key while its search is active.
	m.filterMode = true
	if m.textInputKind() != inputHelpSearch {
		t.Fatalf("help search should outrank page input: kind=%v", m.textInputKind())
	}
	m = pressKey(m, "o")
	if m.helpQuery != "o" || m.filter != "a" {
		t.Fatalf("help search should own keys: helpQuery=%q treeFilter=%q", m.helpQuery, m.filter)
	}
	m = pressKey(m, "esc")
	if m.helpSearching || !m.showHelp || m.helpQuery != "" {
		t.Fatalf("Esc in help search should clear and stay in help: searching=%v show=%v q=%q", m.helpSearching, m.showHelp, m.helpQuery)
	}
	m = pressKey(m, "esc")
	if m.showHelp || !m.filterMode || m.filter != "a" {
		t.Fatalf("closing help should restore tree input: show=%v filterMode=%v filter=%q", m.showHelp, m.filterMode, m.filter)
	}
}

// TestRepoFilterEnterMovesIntoVisibleChildren guards the review fix: while a
// filter is kept, a group directory row is rendered open, so Enter moves to
// its first visible child and fold does not silently mutate a discarded copy.
func TestRepoFilterEnterMovesIntoVisibleChildren(t *testing.T) {
	m := repoFilterTestModel(t)
	// Collapse go/ before filtering: the filtered copy still shows it open.
	m.rps.tree[0].Expanded = false
	m.rps.refreshRows()
	if len(m.rps.rows) != 3 {
		t.Fatalf("setup: collapsed go/ rows = %d, want 3", len(m.rps.rows))
	}
	m = pressKey(m, "/")
	for _, r := range "proj2" {
		m = pressKey(m, string(r))
	}
	m = pressKey(m, "enter")
	if len(m.rps.rows) != 3 || m.rps.cursor != 0 {
		t.Fatalf("filtered rows=%d cursor=%d", len(m.rps.rows), m.rps.cursor)
	}
	m = pressKey(m, "enter")
	if m.rps.cursor != 1 {
		t.Fatalf("Enter on filtered group directory should move into children: cursor=%d", m.rps.cursor)
	}
	// Fold/Tab is a no-op while filtering and must not mutate the real tree.
	before := m.rps.tree[0].Expanded
	m = pressKey(m, "tab")
	if m.rps.tree[0].Expanded != before || len(m.rps.rows) != 3 {
		t.Fatalf("fold while filtering should be a no-op: expanded=%v rows=%d", m.rps.tree[0].Expanded, len(m.rps.rows))
	}
}

func TestHelpWidestKeyKeepsSpaceBeforeDescription(t *testing.T) {
	m := testModel(0)
	m.width, m.height = 120, 40
	lines := m.helpKeymapLines()
	found := false
	for _, ln := range lines {
		plain := stripANSI(ln)
		if !strings.Contains(plain, "expand all / collapse all") {
			continue
		}
		found = true
		idx := strings.Index(plain, "expand all / collapse all")
		if idx <= 0 || plain[idx-1] != ' ' {
			t.Fatalf("description glued to widest key: %q", plain)
		}
		if col := vw(plain[:idx]); col != 3+helpKeyWidth() {
			t.Fatalf("widest key description starts at %d, want %d: %q", col, 3+helpKeyWidth(), plain)
		}
	}
	if !found {
		t.Fatal("help missing expand-all row")
	}
	// --help usage uses the same width: no line glues key and description.
	for _, ln := range strings.Split(KeymapUsageText(), "\n") {
		if strings.Contains(ln, "shift+↓ shift+↑") && !strings.Contains(ln, "shift+↓ shift+↑ ") {
			t.Fatalf("--help widest key glued to description: %q", ln)
		}
	}
}

// TestHelpWrapsLongDescriptionsAtNarrowWidth guards that long help copy is
// word-wrapped inside the description column instead of being clipped at the
// terminal edge, continuation rows align with the description column, help
// line counting reflects wrapped rows, and --help keeps single-line copy.
func TestHelpWrapsLongDescriptionsAtNarrowWidth(t *testing.T) {
	m := testModel(0)
	m.width, m.height = 80, 30
	lines := m.helpKeymapLines()
	descCol := 3 + helpKeyWidth()

	// Every logical entry's full copy survives wrapping: collapsing the
	// wrapped rows back to single spaces reproduces the original text.
	for _, e := range keymap {
		if e.HelpSec == "" || e.Long == "" {
			continue
		}
		rows := m.helpEntryRows(e.Keys, e.Long, e.Notes)
		var body []string
		for _, r := range rows {
			plain := stripANSI(r)
			if vw(plain) > m.width {
				t.Fatalf("entry %s row overflows width %d: %q", e.ID, m.width, plain)
			}
			body = append(body, dropCols(plain, descCol))
		}
		got := strings.Join(strings.Fields(strings.Join(body, " ")), " ")
		want := strings.Join(strings.Fields(e.Long+" "+strings.Join(e.Notes, " ")), " ")
		if got != want {
			t.Fatalf("entry %s wrapped text = %q, want %q", e.ID, got, want)
		}
	}
	// Continuation rows begin at the description column (or the two-space
	// note indent past it) and never overhang.
	noteRows := 0
	for i, raw := range lines {
		plain := stripANSI(raw)
		if vw(plain) > m.width {
			t.Fatalf("help line %d overflows width %d: %q", i, m.width, plain)
		}
		if !strings.HasPrefix(plain, "   ") || strings.TrimSpace(plain[:min(descCol, len(plain))]) != "" {
			continue
		}
		rest := dropCols(plain, descCol)
		if strings.TrimSpace(rest) == "" {
			continue
		}
		first := len(rest) - len(strings.TrimLeft(rest, " "))
		if first != 0 && first != 2 {
			t.Fatalf("continuation row misaligned at line %d (indent %d): %q", i, first, plain)
		}
		if first == 2 {
			noteRows++
		}
	}
	if noteRows == 0 {
		t.Fatal("expected indented note continuation rows at 80 columns")
	}
	// The repo status legend rows wrap the same way.
	legend := m.repoStatusLegend()
	legendPlain := stripANSI(strings.Join(legend, "\n"))
	if !strings.Contains(legendPlain, "renamed") {
		t.Fatalf("wrapped legend should keep the full rename description:\n%s", legendPlain)
	}
	for i, raw := range legend {
		if vw(stripANSI(raw)) > m.width {
			t.Fatalf("legend line %d overflows width %d: %q", i, m.width, stripANSI(raw))
		}
	}
	// Wrapping increases the rendered line count relative to the unwrapped
	// logical rows (sections + entries + notes + legend).
	logical := len(m.repoStatusLegend())
	for _, e := range keymap {
		if e.HelpSec == "" {
			continue
		}
		logical += 1 + len(e.Notes)
	}
	if len(lines) <= logical {
		t.Fatalf("80-col help lines = %d, want more than %d logical rows", len(lines), logical)
	}
	if m.helpTotalLines() != len(m.helpLines()) {
		t.Fatalf("helpTotalLines = %d, want %d", m.helpTotalLines(), len(m.helpLines()))
	}
	// Tiny terminal: the description column can be narrower than the usual
	// 4-column floor; rows still never exceed the terminal width.
	m.width = 22
	tiny := m.helpKeymapLines()
	for i, raw := range tiny {
		if plain := stripANSI(raw); vw(plain) > m.width {
			t.Fatalf("tiny help line %d overflows width %d: %q", i, m.width, plain)
		}
	}
	// --help keeps the full description: single-line at a wide width, wrapped
	// at a narrow one, never truncated.
	if wide := KeymapUsageTextAt(200); !strings.Contains(wide, "generate default ignore config (press twice to confirm; never overwrites an existing one)") {
		t.Fatalf("--help wide should keep single-line copy")
	}
	narrow := KeymapUsageTextAt(80)
	if got := strings.Join(strings.Fields(narrow), " "); !strings.Contains(got, "generate default ignore config (press twice to confirm; never overwrites an existing one)") {
		t.Fatalf("--help narrow lost copy: %q", got)
	}
}

// TestHelpScrollClampsAfterResize guards that resizing while help is open
// keeps the scroll offset inside the wrapped help length.
func TestHelpScrollClampsAfterResize(t *testing.T) {
	m := testModel(0)
	m.width, m.height = 80, 20
	m = pressKey(m, "?")
	m = pressKey(m, "G")
	if m.helpOff == 0 {
		t.Fatal("G should scroll help to the end")
	}
	nm, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 20})
	m = nm.(model)
	maxOff := max(0, m.helpTotalLines()-m.bodyHeight())
	if m.helpOff > maxOff {
		t.Fatalf("resize left helpOff %d above max %d", m.helpOff, maxOff)
	}
	// Narrowing again and pressing k never leaves the offset above maxOff.
	nm, _ = m.Update(tea.WindowSizeMsg{Width: 80, Height: 20})
	m = nm.(model)
	m = pressKey(m, "G")
	m = pressKey(m, "k")
	if m.helpOff > max(0, m.helpTotalLines()-m.bodyHeight()) {
		t.Fatalf("k left helpOff %d above max", m.helpOff)
	}
}

// TestHelpNoMatchWrapsToWidth guards the no-match explanation wraps instead
// of clipping at narrow widths.
func TestHelpNoMatchWrapsToWidth(t *testing.T) {
	m := testModel(0)
	m.width, m.height = 40, 12
	m = pressKey(m, "?")
	m = pressKey(m, "/")
	for _, ch := range []string{"?", "q", "1"} {
		m = pressKey(m, ch)
	}
	for i, ln := range m.helpLines() {
		if plain := stripANSI(ln); vw(plain) > m.width {
			t.Fatalf("no-match help line %d overflows width %d: %q", i, m.width, plain)
		}
	}
}

// dropCols returns s without its first n visible columns.
func dropCols(s string, n int) string {
	col := 0
	for i, r := range s {
		if col >= n {
			return s[i:]
		}
		if isWide(r) {
			col += 2
		} else {
			col++
		}
	}
	return ""
}

// TestRepoFilterRestoresCursorAfterClear guards that clearing the repo picker
// filter returns the cursor to the row it was on when filtering started and
// keeps it in range while typing.
func TestRepoFilterRestoresCursorAfterClear(t *testing.T) {
	m := repoFilterTestModel(t)
	// Move the cursor to the diffwalk repository leaf.
	anchor := -1
	for i, r := range m.rps.rows {
		if r.Node != nil && !r.Node.IsDir && r.Node.Name == "diffwalk" {
			anchor = i
			break
		}
	}
	if anchor < 0 {
		t.Fatal("setup: diffwalk row not found")
	}
	m.rps.cursor = anchor
	m.syncRepoViewport()
	m = pressKey(m, "/")
	for _, r := range "proj2" {
		m = pressKey(m, string(r))
		if m.rps.cursor < 0 || m.rps.cursor >= len(m.rps.rows) {
			t.Fatalf("cursor out of range while filtering: %d/%d", m.rps.cursor, len(m.rps.rows))
		}
	}
	m = pressKey(m, "esc")
	if m.rps.filter != "" || len(m.rps.rows) != 6 {
		t.Fatalf("filter not cleared: %q rows=%d", m.rps.filter, len(m.rps.rows))
	}
	if m.rps.cursor != anchor || m.rps.rows[m.rps.cursor].Node == nil || m.rps.rows[m.rps.cursor].Node.Name != "diffwalk" {
		t.Fatalf("cursor after clear = %d (%v), want anchor %d", m.rps.cursor, m.rps.rows[m.rps.cursor].Node, anchor)
	}
	// Kept filter cleared with Esc on the list restores too.
	m = pressKey(m, "/")
	for _, r := range "proj1" {
		m = pressKey(m, string(r))
	}
	m = pressKey(m, "enter")
	m = pressKey(m, "esc")
	if m.rps.cursor != anchor {
		t.Fatalf("cursor after kept-filter clear = %d, want anchor %d", m.rps.cursor, anchor)
	}
	// If the anchor node disappears, the cursor clamps into range.
	m = pressKey(m, "/")
	for _, r := range "proj2" {
		m = pressKey(m, string(r))
	}
	m.rps.tree = m.rps.tree[:1]
	m.rps.refreshRows()
	m = pressKey(m, "esc")
	if m.rps.cursor < 0 || m.rps.cursor >= len(m.rps.rows) {
		t.Fatalf("cursor not clamped after anchor removal: %d/%d", m.rps.cursor, len(m.rps.rows))
	}
}
