package ui

import (
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/claude"
	"github.com/lonsty/diffwalk/internal/diff"
	"github.com/lonsty/diffwalk/internal/git"
)

func TestSubstringMatchSpans(t *testing.T) {
	cases := []struct {
		name  string
		s     string
		q     string
		spans [][2]int
	}{
		{"simple", "alpha.go", "a", [][2]int{{0, 1}, {4, 5}}},
		{"case insensitive", "AlphaAlPHA", "alpha", [][2]int{{0, 5}, {5, 10}}},
		{"non-overlapping", "aaaa", "aa", [][2]int{{0, 2}, {2, 4}}},
		{"unicode", "中文目录/文件", "文件", [][2]int{{5, 7}}},
		{"empty query", "abc", "", nil},
		{"no match", "abc", "zz", nil},
		{"longer query", "ab", "abc", nil},
		{"dotted capital I lowercases to i", "İabc", "abc", [][2]int{{1, 4}}},
	}
	for _, c := range cases {
		got := substringMatchSpans(c.s, c.q)
		if len(got) != len(c.spans) {
			t.Fatalf("%s: spans=%v want %v", c.name, got, c.spans)
		}
		for i := range got {
			if got[i] != c.spans[i] {
				t.Fatalf("%s: spans=%v want %v", c.name, got, c.spans)
			}
		}
	}
}

func TestFuzzyMatchSpans(t *testing.T) {
	cases := []struct {
		name  string
		s     string
		q     string
		spans [][2]int
	}{
		// "r" at 1 (origin), "t" at 10 (feature? no: origin/feature -> f=7,e=8,a=9,t=10),
		// "w" at 26 (workflow).
		{"ordered", "origin/feature/retro_review-workflow", "rtw", [][2]int{{1, 2}, {10, 11}, {26, 27}}},
		{"adjacent merged", "feature/x", "feat", [][2]int{{0, 4}}},
		{"case insensitive", "Origin/Main", "OM", [][2]int{{0, 1}, {7, 8}}},
		{"no match out of order", "abc", "ca", nil},
		{"empty query", "abc", "", nil},
		{"unicode", "主分支/功能", "主功", [][2]int{{0, 1}, {4, 5}}},
	}
	for _, c := range cases {
		got := fuzzyMatchSpans(c.s, c.q)
		if len(got) != len(c.spans) {
			t.Fatalf("%s: spans=%v want %v", c.name, got, c.spans)
		}
		for i := range got {
			if got[i] != c.spans[i] {
				t.Fatalf("%s: spans=%v want %v", c.name, got, c.spans)
			}
		}
	}
}

func matchHighlightSeq(m model) string {
	return "\033[1m" + sgrFgOpen(m.theme.Accent)
}

func TestTreeFilterHighlightsMatchedName(t *testing.T) {
	m := testModel(0)
	m.opts.Icons = false
	m.files = []diff.FileEntry{
		{Path: "alpha/file_one.go", Status: diff.Modified, Added: 1},
		{Path: "beta/other.go", Status: diff.Modified, Added: 1},
	}
	m.rebuild()
	m.width, m.height = 100, 30
	baseRow := diff.Row{}
	for _, r := range m.rows {
		if r.Node != nil && r.Node.Name == "alpha" {
			baseRow = r
			break
		}
	}
	if baseRow.Node == nil {
		t.Fatal("alpha directory row missing before filter")
	}
	base := m.renderRow(baseRow, false, false, 100)
	m.filter = "ALPHA"
	m.rebuild()
	var row diff.Row
	for _, r := range m.rows {
		if r.Node != nil && r.Node.Name == "alpha" {
			row = r
			break
		}
	}
	if row.Node == nil {
		t.Fatal("alpha directory row missing after filter")
	}
	got := m.renderRow(row, false, false, 100)
	if !strings.Contains(got, matchHighlightSeq(m)+"alpha") {
		t.Fatalf("dir row missing highlighted match: %q", got)
	}
	// The filter prunes sibling files so the remaining rows may move; the
	// highlighted name keeps its text and the row stays within width.
	if !strings.Contains(stripANSI(got), "alpha/") || vw(got) != vw(base) {
		t.Fatalf("highlight changed text or width: %q vs %q", stripANSI(got), stripANSI(base))
	}
	if strings.Contains(base, matchHighlightSeq(m)) {
		t.Fatalf("unfiltered row must not carry match emphasis: %q", base)
	}
	// File row highlight too.
	m2 := testModel(0)
	m2.opts.Icons = false
	m2.files = []diff.FileEntry{{Path: "one.go", Status: diff.Modified, Added: 1}, {Path: "two.go", Status: diff.Modified, Added: 1}}
	m2.rebuild()
	m2.filter = "one"
	m2.rebuild()
	for _, r := range m2.rows {
		if r.Node != nil && r.Node.Name == "one.go" {
			line := m2.renderRow(r, false, false, 100)
			if !strings.Contains(line, matchHighlightSeq(m2)+"one") {
				t.Fatalf("file row missing highlighted match: %q", line)
			}
			return
		}
	}
	t.Fatal("one.go row missing")
}

func TestRepoFilterHighlightsRepoName(t *testing.T) {
	_, base := newModelRepo(t)
	m := base
	m.rps.filter = "ALP"
	for _, r := range repoRowsFixture(m) {
		if r.Node.IsDir || r.Node.Name != "alpha" {
			continue
		}
		plain := m
		plain.rps.filter = ""
		got := m.renderRepoRow(r, false, false, 80)
		wantPlain := plain.renderRepoRow(r, false, false, 80)
		// The case-insensitive "ALP" query matches "alp" in the row name.
		if !strings.Contains(got, matchHighlightSeq(m)+"alp") {
			t.Fatalf("repo row missing highlighted match: %q", got)
		}
		if stripANSI(got) != stripANSI(wantPlain) || vw(got) != vw(wantPlain) {
			t.Fatalf("highlight changed repo row text/width:\ngot  %q\nwant %q", stripANSI(got), stripANSI(wantPlain))
		}
		return
	}
	t.Fatal("alpha repo row not found")
}

func TestClaudeFilterHighlightsNameAndCWD(t *testing.T) {
	m := claudeFilterModel(t)
	m.claudePage.filter = "ALP"
	vis := m.claudeVisibleSessions()
	var sess claude.Session
	for _, s := range vis {
		if s.Name == "alpha" {
			sess = s
			break
		}
	}
	if sess.Name == "" {
		t.Fatalf("alpha session not visible: %+v", vis)
	}
	got := m.renderClaudeRow(sess, false, false, 100)
	if !strings.Contains(got, matchHighlightSeq(m)+"alp") {
		t.Fatalf("claude row missing highlighted name: %q", got)
	}
	plain := m
	plain.claudePage.filter = ""
	if stripANSI(got) != stripANSI(plain.renderClaudeRow(sess, false, false, 100)) {
		t.Fatalf("highlight changed claude row text: %q", stripANSI(got))
	}
	// CWD match highlights the shortened path.
	m2 := claudeFilterModel(t)
	m2.claudePage.filter = "work/a"
	sess2 := m2.claudePage.sessions[0]
	got2 := m2.renderClaudeRow(sess2, false, false, 120)
	if !strings.Contains(got2, matchHighlightSeq(m2)+"work/a") {
		t.Fatalf("claude row missing highlighted cwd: %q", got2)
	}
}

func TestPickerFilterHighlightsBranchFuzzyMatch(t *testing.T) {
	_, base := newModelRepo(t)
	m := base
	m.repo.Remotes = []string{"origin"}
	m.picker.filter = "rtw"
	it := refItem{kind: refBranch, ref: git.Ref{Branch: "origin/feature/retro_review-workflow"}}
	got := m.pickerBranchRow(it, 100)
	// Remote prefix stays italic faint; fuzzy positions highlight in accent bold.
	if !strings.Contains(got, "\033[3m") || !strings.Contains(got, matchHighlightSeq(m)+"r") {
		t.Fatalf("branch row missing italic/emphasis: %q", got)
	}
	plain := m
	plain.picker.filter = ""
	if stripANSI(got) != stripANSI(plain.pickerBranchRow(it, 100)) || vw(got) != vw(plain.pickerBranchRow(it, 100)) {
		t.Fatalf("highlight changed branch row text/width:\ngot  %q\nwant %q", stripANSI(got), stripANSI(plain.pickerBranchRow(it, 100)))
	}
	// A query matching across the remote prefix highlights inside the italic part.
	m.picker.filter = "orw"
	got2 := m.pickerBranchRow(it, 100)
	if !strings.Contains(got2, "\033[3m") || !strings.Contains(got2, matchHighlightSeq(m)+"or") {
		t.Fatalf("prefix match not highlighted inside italics: %q", got2)
	}
	if stripANSI(got2) != stripANSI(plain.pickerBranchRow(it, 100)) {
		t.Fatalf("prefix match changed visible text: %q", stripANSI(got2))
	}
	// Clearing the filter removes the emphasis entirely.
	m.picker.filter = ""
	if got3 := m.pickerBranchRow(it, 100); strings.Contains(got3, "\033[1m") {
		t.Fatalf("cleared filter left bold emphasis: %q", got3)
	}
}

func TestFilterHighlightMonoThemeBoldsOnly(t *testing.T) {
	m := testModel(0)
	m.theme = monoTheme
	m.opts.Icons = false
	m.files = []diff.FileEntry{{Path: "alpha.go", Status: diff.Modified, Added: 1}}
	m.rebuild()
	m.filter = "alp"
	m.rebuild()
	line := m.renderRow(m.rows[0], false, false, 80)
	if !strings.Contains(line, "\033[1malp\033[22m") {
		t.Fatalf("mono highlight should bold matches: %q", line)
	}
	if strings.Contains(line, "\033[38;") {
		t.Fatalf("mono highlight must not emit colours: %q", line)
	}
}

func TestFilterHighlightSkipsANSITextAndSplitClusters(t *testing.T) {
	// A string that already carries an escape sequence is not styled: slicing
	// it would split the sequence.
	if got := substringMatchSpans("a\x1b[31mb.go", "31"); got != nil {
		t.Fatalf("ANSI-bearing text spans = %v, want nil", got)
	}
	if got := fuzzyMatchSpans("feat\x1b[31m", "feat"); got != nil {
		t.Fatalf("ANSI-bearing fuzzy spans = %v, want nil", got)
	}
	// A match that cuts a multi-rune grapheme cluster (ZWJ family emoji) is
	// skipped so the cluster stays intact and widths do not drift.
	family := "a\U0001F468\u200d\U0001F469\u200d\U0001F467.go"
	if got := substringMatchSpans(family, "\u200d"); got != nil {
		t.Fatalf("cluster-splitting spans = %v, want nil", got)
	}
	if got := substringMatchSpans(family, "\U0001F469"); got != nil {
		t.Fatalf("emoji-part spans = %v, want nil", got)
	}
	// A match on the whole cluster start still highlights: matching "a" at
	// index 0 is a cluster boundary.
	if got := substringMatchSpans(family, "a"); len(got) != 1 || got[0] != [2]int{0, 1} {
		t.Fatalf("boundary match spans = %v, want [[0 1]]", got)
	}
	// Combining mark: filter matching the base letter covers the cluster
	// boundary at the end only.
	comb := "e\u0301x"
	if got := substringMatchSpans(comb, "e"); got != nil {
		t.Fatalf("combining base spans = %v, want nil", got)
	}
	if got := substringMatchSpans(comb, "x"); len(got) != 1 || got[0] != [2]int{2, 3} {
		t.Fatalf("combining tail spans = %v, want [[2 3]]", got)
	}
	// The tree row with an ESC-bearing name stays byte-identical to the
	// unfiltered render even when a filter is active.
	m := testModel(0)
	m.opts.Icons = false
	m.files = []diff.FileEntry{{Path: "a\x1b[31mb.go", Status: diff.Modified, Added: 1}}
	m.rebuild()
	plain := m.renderRow(m.rows[0], false, false, 100)
	m.filter = "31"
	m.rebuild()
	got := m.renderRow(m.rows[0], false, false, 100)
	if strings.Contains(got, matchHighlightSeq(m)) {
		t.Fatalf("ANSI-bearing name should not be highlighted: %q", got)
	}
	if stripANSI(got) != stripANSI(plain) || vw(got) != vw(plain) {
		t.Fatalf("ANSI-bearing name changed: %q vs %q", got, plain)
	}
	// The Claude row with an ESC-bearing session name is likewise untouched.
	cm := claudeFilterModel(t)
	cm.claudePage.sessions = []claude.Session{{PID: 9, SessionID: "dddd", Name: "esc\x1b[31mname", CWD: "/tmp/z", Status: "idle", Socket: "/tmp/z.sock", Token: "t"}}
	cm.claudePage.filter = "31"
	row := cm.renderClaudeRow(cm.claudePage.sessions[0], false, false, 100)
	if strings.Contains(row, matchHighlightSeq(cm)) {
		t.Fatalf("ANSI-bearing session name should not be highlighted: %q", row)
	}
}

func TestPickerHighlightUsesRawFilterQuery(t *testing.T) {
	_, base := newModelRepo(t)
	m := base
	m.repo.Remotes = []string{"origin"}
	it := refItem{kind: refBranch, ref: git.Ref{Branch: "feat ure"}}
	// The matcher scans the raw (untrimmed) query, so the highlight must too:
	// the trailing space is matched and emphasised.
	m.picker.filter = "feat "
	got := m.pickerBranchRow(it, 100)
	if !strings.Contains(got, matchHighlightSeq(m)+"feat ") {
		t.Fatalf("raw filter query highlight missing the trailing space: %q", got)
	}
}
