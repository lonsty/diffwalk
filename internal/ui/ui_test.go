package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/diff"
	"github.com/lonsty/diffwalk/internal/git"
)

func TestFuzzyScore(t *testing.T) {
	cases := []struct {
		name   string
		s      string
		query  string
		wantOK bool
	}{
		{"empty query matches", "origin/master", "", true},
		{"prefix", "origin/master", "ori", true},
		{"ordered subsequence", "origin/feature/retro_review-workflow", "rtw", true},
		{"case insensitive", "Origin/Feature", "of", true},
		{"out of order", "master", "rtm", false},
		{"missing rune", "master", "mx", false},
		{"empty string no query", "", "", true},
		{"non-ascii chinese", "feature/中文分支", "中文", true},
		{"non-ascii accents", "feat/café-fix", "café", true},
		{"non-ascii ordered subsequence", "feature/中文分支", "中支", true},
		{"non-ascii out of order", "feature/中文分支", "支中", false},
		{"non-ascii missing rune", "feature/中文分支", "日", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, ok := fuzzyScore(c.s, c.query)
			if ok != c.wantOK {
				t.Fatalf("fuzzyScore(%q, %q) matched=%v, want %v", c.s, c.query, ok, c.wantOK)
			}
		})
	}

	early, _ := fuzzyScore("abcxxxx", "abc")
	late, _ := fuzzyScore("xxxxabc", "abc")
	if early >= late {
		t.Fatalf("early match scored %d, later match %d; early should be cheaper", early, late)
	}
	contiguous, _ := fuzzyScore("abcdef", "abc")
	spread, _ := fuzzyScore("axbxcx", "abc")
	if contiguous >= spread {
		t.Fatalf("contiguous %d vs spread %d; contiguous should be cheaper", contiguous, spread)
	}
	// Non-ASCII names rank by rune position the same way: a contiguous early
	// match beats a spread-out later one.
	ea, _ := fuzzyScore("中文分支", "中文")
	eb, _ := fuzzyScore("分支中文", "中文")
	if ea >= eb {
		t.Fatalf("early non-ASCII match scored %d, later %d", ea, eb)
	}
	ca, _ := fuzzyScore("ab中文cd", "中文")
	sa, _ := fuzzyScore("a中b文c", "中文")
	if ca >= sa {
		t.Fatalf("contiguous non-ASCII %d vs spread %d", ca, sa)
	}
}

func TestRefLabelAndRev(t *testing.T) {
	cases := []struct {
		ref   git.Ref
		want  string
		rev   string
		label string
	}{
		{git.Ref{}, "", "", "working tree"},
		{git.Ref{Branch: "master"}, "master", "master", "master"},
		{git.Ref{Branch: "feat", Commit: "abc123def456", Short: "abc123d"}, "abc123def456", "feat@abc123d", ""},
		{git.Ref{Commit: "abc123def456", Short: "abc123d"}, "abc123def456", "", ""},
	}
	for _, c := range cases {
		if got := c.ref.Rev(); got != c.want {
			t.Errorf("%+v.Rev() = %q, want %q", c.ref, got, c.want)
		}
		if c.label != "" && c.ref.Label() != c.label {
			t.Errorf("%+v.Label() = %q, want %q", c.ref, c.ref.Label(), c.label)
		}
	}
	got := git.Ref{Branch: "x", Commit: "0123456789abcdef"}.Label()
	if got != "x@01234567" {
		t.Errorf("Label() = %q, want x@01234567", got)
	}
}

func TestWidthOfMatchesAnsiStringWidth(t *testing.T) {
	inputs := []string{
		"", "plain ascii",
		"\033[38;5;75mcoloured\033[39m",
		"\033[1mbold\033[22m and \033[2mfaint\033[22m",
		"中文两列", "mixed 中文 and ascii",
		"\033[38;5;114m* \033[39m\033[38;5;51mmaster\033[39m",
		"", "\033[0K",
	}
	for _, in := range inputs {
		if got, want := widthOf(in), vw(in); got != want {
			t.Errorf("widthOf(%q) = %d, ansi.StringWidth = %d", in, got, want)
		}
	}
}

func TestFitWidthExact(t *testing.T) {
	inputs := []string{"", "short", "exactly ten", "中文中文中文", "\033[38;5;51mcyan\033[39m"}
	for _, in := range inputs {
		for _, w := range []int{0, 1, 5, 12, 40} {
			out := fitWidth(in, w)
			if got := widthOf(out); got != w && w >= widthOf(in) {
				t.Errorf("fitWidth(%q, %d) has width %d", in, w, got)
			}
		}
	}
}

func TestStatusOf(t *testing.T) {
	cases := []struct {
		f    diff.FileEntry
		want byte
	}{
		{diff.FileEntry{Status: diff.Added}, 'A'},
		{diff.FileEntry{Status: diff.Deleted}, 'D'},
		{diff.FileEntry{Status: diff.Modified}, 'M'},
		{diff.FileEntry{Status: diff.Renamed}, 'R'},
		{diff.FileEntry{}, 'M'},
	}
	for _, c := range cases {
		if got := statusOf(&c.f); got != c.want {
			t.Errorf("statusOf(%+v) = %c, want %c", c.f, got, c.want)
		}
	}
}

func testModel(nFiles int) model {
	files := make([]diff.FileEntry, 0, nFiles)
	for i := 0; i < nFiles; i++ {
		files = append(files, diff.FileEntry{
			Path:   "pkg/sub/file_" + itoa(i) + ".go",
			Status: diff.Modified,
			Added:  i % 7, Deleted: i % 3,
		})
	}
	m := model{files: files, width: 120, height: 40, opts: DefaultOptions()}
	m.theme = m.opts.Theme
	m.rebuild()
	return m
}

func TestScaffoldHasStableHeight(t *testing.T) {
	m := testModel(0)
	for _, body := range []string{"", "one", "1\n2\n3", strings.Repeat("x\n", 40)} {
		out := m.scaffold(body)
		if got := len(strings.Split(out, "\n")); got != m.height {
			t.Fatalf("body %q: %d lines, want %d", body, got, m.height)
		}
	}
}

func TestEmptyTreeLinesDistinguishesStates(t *testing.T) {
	m := testModel(0)
	m.opts.Icons = false
	m.headInfo = git.HeadInfo{Branch: "feature/x", Hash: "abc1234", Short: "abc1234"}
	m.base = git.Ref{Branch: "master"}
	lines := joinEmpty(m)
	if !strings.Contains(lines, "no changes") || !strings.Contains(lines, "b ‹master› ... h ‹feature/x› wt") {
		t.Fatalf("no files should say no changes with MR identity and WT suffix:\n%s", lines)
	}
	m.compare = git.CompareThreeDot
	if lines3 := joinEmpty(m); !strings.Contains(lines3, "b ‹master› ... h ‹feature/x› wt") {
		t.Fatalf("three-dot empty state should keep MR identity separator and WT suffix:\n%s", lines3)
	}
	m.compare = git.CompareTwoDot
	m.headInfo = git.HeadInfo{Branch: "master", Hash: "abc1234", Short: "abc1234"}
	if same := joinEmpty(m); !strings.Contains(same, "b ‹master› .. h ‹master› wt") {
		t.Fatalf("same-branch empty state should use range separator:\n%s", same)
	}
	m.opts.Icons = true
	m.headInfo = git.HeadInfo{Branch: "feature/x", Hash: "abc1234", Short: "abc1234"}
	if icon := joinEmpty(m); !strings.Contains(icon, "b ‹master› ... h ‹feature/x› 󰉋") {
		t.Fatalf("icons-on empty state should show folder icon:\n%s", icon)
	}
	m.opts.Icons = false

	m.files = []diff.FileEntry{{Path: "go.sum", LowAttention: true}}
	lines = joinEmpty(m)
	if !strings.Contains(lines, "only low-attention files changed") {
		t.Fatalf("hidden-only should name the filter:\n%s", lines)
	}
	if !strings.Contains(lines, "b choose another base") || !strings.Contains(lines, "h choose another head") || strings.Contains(lines, "s or t") {
		t.Fatalf("hidden-only hint should use b/h keys:\n%s", lines)
	}
	if strings.Contains(stripANSI(lines), "no changes") {
		t.Fatalf("hidden-only must not claim nothing changed:\n%s", stripANSI(lines))
	}
}

func joinEmpty(m model) string {
	lines := m.emptyTreeLines()
	for i := range lines {
		lines[i] = stripANSI(lines[i])
	}
	return strings.Join(lines, "\n")
}

func TestTreeToggleReviewedAndCounts(t *testing.T) {
	m := testModel(3)
	if m.rows[0].Node.Files != 3 {
		t.Fatalf("root files = %d, want 3", m.rows[0].Node.Files)
	}
	// Move the cursor to the first file row (columns above are directories).
	m.cursor = 0
	for i, r := range m.rows {
		if !r.Node.IsDir {
			m.cursor = i
			break
		}
	}
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeySpace})
	mm := nm.(model)
	if !mm.files[0].Reviewed && !mm.files[1].Reviewed && !mm.files[2].Reviewed {
		t.Fatalf("space should mark a file reviewed")
	}
}

func TestSearchInputIsolation(t *testing.T) {
	m := testModel(0)
	m.cur = pageDiff
	m.diffLines = []string{"plain line", "\033[38;5;75mfunc Search()\033[39m", "search again"}
	m.diffPlain = plainTexts(m.diffLines)
	m.diffHunks = []int{0}

	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	m = nm.(model)
	if m.searchMode {
		// "/" handler is only reached through updateDiff once searchMode is set
		// via '/' key; emulate direct call if needed.
	}
	m.searchMode = true
	m.searchQuery = ""
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	m = nm.(model)
	if m.searchQuery != "s" {
		t.Fatalf("query = %q, want s", m.searchQuery)
	}
	if len(m.searchHits) != 2 {
		t.Fatalf("hits = %v, want 2 lines", m.searchHits)
	}
	// "q" must be typed into the query, not quit or close.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	m = nm.(model)
	if m.searchQuery != "sq" {
		t.Fatalf("query = %q, want sq", m.searchQuery)
	}
	if m.cur != pageDiff {
		t.Fatalf("typing q in search must not leave the diff page")
	}
}

func TestSearchNavigationAndExit(t *testing.T) {
	m := testModel(0)
	m.cur = pageDiff
	m.diffLines = []string{"a match", "b", "c match"}
	m.diffPlain = plainTexts(m.diffLines)
	m.searchQuery = "match"
	m.refreshSearch(true)
	if len(m.searchHits) != 2 || m.searchIdx != 0 || m.diffOff != 0 {
		t.Fatalf("hits=%v idx=%d off=%d", m.searchHits, m.searchIdx, m.diffOff)
	}
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}})
	m = nm.(model)
	if m.searchIdx != 1 {
		t.Fatalf("idx = %d, want 1", m.searchIdx)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'N'}})
	m = nm.(model)
	if m.searchIdx != 0 {
		t.Fatalf("idx = %d, want 0", m.searchIdx)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.searchQuery != "" || len(m.searchHits) != 0 || m.cur != pageDiff {
		t.Fatalf("esc should clear the search first")
	}
}

func TestHunkJumpClamps(t *testing.T) {
	m := testModel(0)
	m.cur = pageDiff
	m.diffLines = make([]string, 50)
	m.diffPlain = make([]string, 50)
	m.diffMeta = make([]diffLineMeta, 50)
	m.rebuildDiffDisplay()
	m.diffHunks = []int{5, 20, 40}
	m.diffOff = 0
	m.diffCur = 0

	m.jumpHunk(1)
	if m.diffCur != 5 {
		t.Fatalf("cursor = %d, want 5", m.diffCur)
	}
	m.jumpHunk(1)
	m.jumpHunk(1)
	if m.diffCur != 40 {
		t.Fatalf("cursor = %d, want 40", m.diffCur)
	}
	m.jumpHunk(1)
	if m.diffCur != 40 {
		t.Fatalf("cursor at end = %d, want 40 (clamped)", m.diffCur)
	}
	m.jumpHunk(-1)
	if m.diffCur != 20 {
		t.Fatalf("cursor = %d, want 20", m.diffCur)
	}
	m.jumpHunk(-1)
	m.jumpHunk(-1)
	if m.diffCur != 5 {
		t.Fatalf("cursor = %d, want 5", m.diffCur)
	}
	m.jumpHunk(-1)
	if m.diffCur != 5 {
		t.Fatalf("cursor at start = %d, want 5 (clamped)", m.diffCur)
	}
}

func TestFindHunks(t *testing.T) {
	lines := []string{
		"@@ -1,2 +1,3 @@ func hi() {",
		"\033[38;5;75m 1 ⋮ 1 │a\033[39m",
		"@@ -10,2 +10,3 @@",
		"@@x not a heading",
	}
	got := findHunks(lines)
	if len(got) != 2 || got[0] != 0 || got[1] != 2 {
		t.Fatalf("findHunks = %v, want [0 2]", got)
	}
}

func TestHighlightLineKeepsVisibleText(t *testing.T) {
	m := testModel(0)
	m.theme = DefaultOptions().Theme
	raw := "\033[38;5;75m中文 Search()\033[39m search"
	m.diffPlain = plainTexts([]string{raw})
	m.searchQuery = "search"
	m.searchHits = []int{0}
	m.searchIdx = 0
	out := m.highlightLine(raw, 0)
	if stripANSI(out) != stripANSI(raw) {
		t.Fatalf("highlight changed visible text: %q vs %q", stripANSI(out), stripANSI(raw))
	}
	if !strings.Contains(out, "\033[48;5;") {
		t.Fatalf("highlight inserted no background: %q", out)
	}
}

func TestRefChipClickOpensPicker(t *testing.T) {
	repo := &git.Repository{Dir: t.TempDir()}
	m := testModel(0)
	m.repo = repo
	m.base = git.Ref{Branch: "master", Short: "abc1234"}
	m.head = git.Ref{Branch: "feature", Short: "def5678"}
	m.width = 100
	lo, hi, _, _ := m.refChipZones()
	nm, _ := m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: lo, Y: 0})
	mm := nm.(model)
	if mm.cur != pagePicker {
		t.Fatalf("clicking base chip should open picker, cur=%v", mm.cur)
	}
	if mm.picker.editing != editBase {
		t.Fatalf("editing = %v, want base", mm.picker.editing)
	}
	_ = hi
}

func TestSearchEnterKeepsHighlight(t *testing.T) {
	m := testModel(0)
	m.cur = pageDiff
	m.diffLines = []string{"alpha beta", "gamma"}
	m.diffPlain = plainTexts(m.diffLines)
	m.searchMode = true
	m.searchQuery = "beta"
	m.refreshSearch(true)
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if m.searchMode || m.searchQuery != "beta" || len(m.searchHits) != 1 {
		t.Fatalf("enter should leave search mode but keep query/hits: mode=%v q=%q hits=%d",
			m.searchMode, m.searchQuery, len(m.searchHits))
	}
	if !strings.Contains(m.highlightLine(m.diffLines[0], 0), "\033[48;5;") {
		t.Fatalf("highlight should remain after enter")
	}
}

func TestSearchNoMatch(t *testing.T) {
	m := testModel(0)
	m.cur = pageDiff
	m.diffLines = []string{"alpha", "beta"}
	m.diffPlain = plainTexts(m.diffLines)
	m.searchMode = true
	m.searchQuery = "zzz"
	m.refreshSearch(true)
	if len(m.searchHits) != 0 || m.diffOff != 0 {
		t.Fatalf("no match: hits=%v off=%d", m.searchHits, m.diffOff)
	}
	out := m.viewDiff()
	if !strings.Contains(stripANSI(out), "/zzz  no match") {
		t.Fatalf("footer should show a no-match notice: %q", stripANSI(out))
	}
}

func TestRefChipShowsBranchOrRelativePosition(t *testing.T) {
	m := testModel(0)
	m.width = 120
	m.headInfo = git.HeadInfo{Branch: "feature/x", Hash: "1c13fce123", Short: "1c13fce"}
	cases := []struct {
		name string
		base git.Ref
		head git.Ref
		want string
	}{
		{"MR branch to working tree", git.Ref{Branch: "origin/main"}, git.Ref{}, "b ‹origin/main› ... h ‹feature/x› 󰉋"},
		{"MR branch pair", git.Ref{Branch: "main", Commit: "1c13fce123", Short: "1c13fce", AtTip: true}, git.Ref{Branch: "feat", Commit: "9ed9dc8", Short: "9ed9dc8", AtTip: true}, "b ‹main› ... h ‹feat›"},
		{"range pinned base", git.Ref{Branch: "feature/x", Commit: "d02eb61", Short: "d02eb61", Behind: 2}, git.Ref{}, "b ‹feature/x@d02eb61⇣2› .. h ‹feature/x› 󰉋"},
		{"range commit only", git.Ref{Commit: "abc1234def", Short: "abc1234"}, git.Ref{}, "b ‹abc1234› .. h ‹feature/x› 󰉋"},
		{"range unset base", git.Ref{}, git.Ref{}, "b ‹unset› .. h ‹feature/x› 󰉋"},
		{"detached working tree", git.Ref{Branch: "origin/main"}, git.Ref{}, "b ‹origin/main› .. h ‹detached› 󰉋"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mm := m
			mm.base, mm.head = c.base, c.head
			if c.name == "detached working tree" {
				mm.headInfo = git.HeadInfo{Hash: "1c13fce123", Short: "1c13fce"}
			}
			if got := stripANSI(mm.headerChips()); got != c.want {
				t.Fatalf("headerChips = %q, want %q", got, c.want)
			}
		})
	}
}
