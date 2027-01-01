package ui

import (
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/claude"
	"github.com/lonsty/diffwalk/internal/diff"
)

// TestQueryTermExclusionSemantics: !word excludes, a bare "!" and "foo!bar"
// stay plain include terms, and ! only works at the start of a term.
func TestQueryTermExclusionSemantics(t *testing.T) {
	terms := queryTerms("internal !_test")
	if len(terms) != 2 || terms[0] != "internal" || terms[1] != "!_test" {
		t.Fatalf("queryTerms = %q", terms)
	}
	if !matchesQueryTerms("internal/a.go", terms) {
		t.Fatal("a.go should match internal !_test")
	}
	if matchesQueryTerms("internal/a_test.go", terms) {
		t.Fatal("a_test.go should be excluded by !_test")
	}
	// Bare "!" is a plain substring term.
	if !matchesQueryTerms("a!b", queryTerms("!")) {
		t.Fatal("bare ! should match a literal ! substring")
	}
	if matchesQueryTerms("ab", queryTerms("!")) {
		t.Fatal("bare ! must not match text without !")
	}
	// "!" inside a term is literal, not an exclusion marker.
	if !matchesQueryTerms("foo!bar", queryTerms("foo!bar")) {
		t.Fatal("foo!bar should be a plain include term")
	}
	// Exclusion-only query matches everything missing the excluded text.
	if !matchesQueryTerms("readme", queryTerms("!test")) || matchesQueryTerms("a_test", queryTerms("!test")) {
		t.Fatal("exclusion-only query wrong")
	}
	// Multiple exclusions all apply.
	terms = queryTerms("internal !_test !docs")
	if matchesQueryTerms("internal/docs/x.go", terms) || !matchesQueryTerms("internal/x.go", terms) {
		t.Fatalf("multi-exclusion mismatch: %q", terms)
	}
}

// TestQueryMatchSpansSkipsExclusions: highlight spans come only from include
// terms; exclusion terms highlight nothing.
func TestQueryMatchSpansSkipsExclusions(t *testing.T) {
	spans := queryMatchSpans("internal/a.go", "internal !go")
	if len(spans) != 1 || spans[0] != [2]int{0, 8} {
		t.Fatalf("spans = %v", spans)
	}
	if got := queryMatchSpans("internal/a.go", "!internal"); len(got) != 0 {
		t.Fatalf("exclusion-only spans = %v", got)
	}
}

// TestMatchQueryTermsFieldsExclusion: the multi-field matcher (help, repo
// picker, comments overview) excludes a term when ANY field carries it.
func TestMatchQueryTermsFieldsExclusion(t *testing.T) {
	fields := []string{"pkg/a.go", "body text"}
	if !matchQueryTermsFields(queryTerms("pkg !secret"), fields...) {
		t.Fatal("pkg !secret should match")
	}
	if matchQueryTermsFields(queryTerms("pkg !text"), fields...) {
		t.Fatal("pkg !text must exclude (second field carries text)")
	}
	if matchQueryTermsFields(queryTerms("pkg !body"), fields...) {
		t.Fatal("pkg !body must exclude (second field carries body)")
	}
	if !matchQueryTermsFields(queryTerms("!secret"), fields...) {
		t.Fatal("exclusion-only should match when absent")
	}
}

// treeNegationModel builds a tree model with internal/a.go, internal/a_test.go
// and docs/x.md; internal/a.go is the only non-low file so the low-attention
// filter never interferes.
func treeNegationModel() model {
	files := []diff.FileEntry{
		{Path: "internal/a.go", Status: diff.Modified, Added: 1},
		{Path: "internal/a_test.go", Status: diff.Modified, Added: 1, LowAttention: true},
		{Path: "docs/x.md", Status: diff.Added, Added: 2},
	}
	m := model{files: files, width: 100, height: 30, opts: DefaultOptions()}
	m.theme = m.opts.Theme
	m.showAll = true
	m.rebuild()
	return m
}

// TestTreeFilterNegation: the tree path filter excludes matching files.
func TestTreeFilterNegation(t *testing.T) {
	m := treeNegationModel()
	m.filter = "internal !_test"
	m.rebuild()
	if got := strings.Join(treeRowPaths(m), ","); got != "internal/a.go" {
		t.Fatalf("filtered paths = %q, want internal/a.go", got)
	}
	// Without the exclusion both internal files show.
	m.filter = "internal"
	m.rebuild()
	if got := strings.Join(treeRowPaths(m), ","); got != "internal/a.go,internal/a_test.go" {
		t.Fatalf("unfiltered internal paths = %q", got)
	}
	// Exclusion-only filter keeps everything but the excluded path.
	m.filter = "!docs"
	m.rebuild()
	if got := strings.Join(treeRowPaths(m), ","); got != "internal/a.go,internal/a_test.go" {
		t.Fatalf("exclusion-only paths = %q", got)
	}
}

// TestDiffSearchNegation: diff search and the whole-file fallback count
// honour exclusion terms, and exclusion terms never highlight.
func TestDiffSearchNegation(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width, m.height = 100, 30
	m.searchQuery = "TWO !three"
	m.refreshSearch(false)
	// unifiedLines: "  1 ⋮  1 │one", "  2 ⋮    │two", "    ⋮  2 │TWO", "  3 ⋮  3 │three".
	// Rows: 1 "one", 2 "two", 3 "TWO" (added), 4 "three". "TWO" matches at
	// rows 2 and 3 (case-insensitive); row 4 is excluded for carrying "three".
	if len(m.searchHits) != 2 || m.searchHits[0] != 2 || m.searchHits[1] != 3 {
		t.Fatalf("hits = %v, want [2 3]", m.searchHits)
	}
	// Spans are index ranges into the rendered (gutter-prefixed) line: the
	// "TWO" match is highlighted once, the excluded "three" row none.
	if spans := m.searchSpans[3]; len(spans) != 1 {
		t.Fatalf("spans = %v", spans)
	}
	if len(m.searchSpans[4]) != 0 {
		t.Fatalf("excluded line has spans: %v", m.searchSpans[4])
	}
	// A file-search fallback line containing the excluded text is not hit.
	m.fileSearchLines = []string{"TWO here", "TWO three here"}
	m.fileSearchLower = lowerStrings(m.fileSearchLines)
	m.fileSearchReady = true
	m.fileSearchKey = "k"
	m.fileSearchQ = ""
	m.updateFileSearchHits()
	if m.fileHits != 1 {
		t.Fatalf("fileHits = %d, want 1", m.fileHits)
	}
}

// TestClaudeMatchQueryExclusion: the claude session filter supports !word.
func TestClaudeMatchQueryExclusion(t *testing.T) {
	sess := claude.Session{PID: 1, Name: "review", CWD: "/repo/app", SessionID: "abcdef123456"}
	if !sess.MatchQuery("review") || sess.MatchQuery("!review") {
		t.Fatal("claude exclusion failed on name")
	}
	if !sess.MatchQuery("app !secret") || sess.MatchQuery("app !abcdef") {
		t.Fatal("claude exclusion failed on fields")
	}
}

// TestHelpMatchExclusion: help search excludes entries carrying the term,
// both in the raw matcher and through the keymap lines the help page renders.
func TestHelpMatchExclusion(t *testing.T) {
	if !helpMatchTerms(queryTerms("filter !outdated"), "path filter", "filter files by state") {
		t.Fatal("help exclusion should allow fields without the excluded term")
	}
	if helpMatchTerms(queryTerms("filter !state"), "path filter", "filter files by state") {
		t.Fatal("help exclusion should reject a field carrying state")
	}
	if !helpMatchTerms(queryTerms("filter !state"), "path filter", "other text") {
		t.Fatal("help exclusion should allow fields without state")
	}
	m := commentedFilterModel()
	all := m.helpKeymapLinesFor("")
	outdatedOnly := m.helpKeymapLinesFor("!outdated")
	if len(outdatedOnly) == 0 || len(outdatedOnly) >= len(all) {
		t.Fatalf("keymap lines !outdated = %d, all = %d (exclusion should keep a subset)", len(outdatedOnly), len(all))
	}
	both := m.helpKeymapLinesFor("diff !outdated")
	if len(both) == 0 {
		t.Fatal("diff !outdated should keep matching keymap entries")
	}
	joined := strings.Join(outdatedOnly, "\n")
	if strings.Contains(joined, "outdated mode") {
		t.Fatalf("excluded entry still present:\n%s", joined)
	}
}

// TestBareExclamationTerms: "!!" and "!!!" stay plain literal terms.
func TestBareExclamationTerms(t *testing.T) {
	if !matchesQueryTerms("a!!b", queryTerms("!!")) || matchesQueryTerms("ab", queryTerms("!!")) {
		t.Fatal("!! should be a literal substring term")
	}
	if isExcludeTerm("!!") || isExcludeTerm("!") || !isExcludeTerm("!x") {
		t.Fatal("isExcludeTerm wrong for !!/!/!x")
	}
}
