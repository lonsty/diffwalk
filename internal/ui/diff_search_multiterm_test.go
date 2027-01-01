package ui

import (
	"strings"
	"testing"
)

func TestDiffSearchMultiTermAND(t *testing.T) {
	m := diffModelWithLines(t, []string{
		"@@ -1,4 +1,4 @@",
		"  1 ⋮  1 │func main() {",
		"  2 ⋮  2 │func other() {",
		"  3 ⋮  3 │main only",
		"  4 ⋮  4 │unrelated",
	})
	m.width, m.height = 100, 30
	// "func main" must hit only the line containing both terms.
	m.searchQuery = "func main"
	m.refreshSearch(false)
	if len(m.searchHits) != 1 || m.searchHits[0] != 1 {
		t.Fatalf("func main hits = %v, want [1]", m.searchHits)
	}
	spans := m.searchSpans[1]
	// Two separate terms -> two spans for the two words on the line.
	wantSpans := [][2]int{{10, 14}, {15, 19}}
	if len(spans) != 2 || spans[0] != wantSpans[0] || spans[1] != wantSpans[1] {
		t.Fatalf("spans = %v, want %v", spans, wantSpans)
	}
	// Reversed term order gives the same hit and spans (sorted).
	m.searchQuery = "main func"
	m.refreshSearch(false)
	if len(m.searchHits) != 1 || m.searchHits[0] != 1 {
		t.Fatalf("main func hits = %v", m.searchHits)
	}
	if got := m.searchSpans[1]; len(got) != 2 || got[0] != wantSpans[0] || got[1] != wantSpans[1] {
		t.Fatalf("reversed spans = %v, want %v", got, wantSpans)
	}
	// Terms appearing on different lines do not match any line.
	m.searchQuery = "other main"
	m.refreshSearch(false)
	if len(m.searchHits) != 0 {
		t.Fatalf("split-term hits = %v, want none", m.searchHits)
	}
	// Single-term query stays identical to the old substring search.
	m.searchQuery = "main"
	m.refreshSearch(false)
	if len(m.searchHits) != 2 || m.searchHits[0] != 1 || m.searchHits[1] != 3 {
		t.Fatalf("single-term hits = %v", m.searchHits)
	}
	// Case-insensitive across terms.
	m.searchQuery = "FUNC MAIN"
	m.refreshSearch(false)
	if len(m.searchHits) != 1 || m.searchHits[0] != 1 {
		t.Fatalf("case-insensitive hits = %v", m.searchHits)
	}
}

func TestDiffSearchMultiTermMergedHighlight(t *testing.T) {
	m := diffModelWithLines(t, []string{
		"@@ -1,2 +1,2 @@",
		"  1 ⋮  1 │alphabet alpha",
		"  2 ⋮  2 │beta",
	})
	m.width, m.height = 100, 30
	m.searchQuery = "alp alpha"
	m.refreshSearch(false)
	if len(m.searchHits) != 1 || m.searchHits[0] != 1 {
		t.Fatalf("hits = %v", m.searchHits)
	}
	// "alp" is inside "alpha" -> merged into one span; the second alpha on
	// the line stays a separate span.
	spans := m.searchSpans[1]
	if len(spans) != 2 || spans[0] != [2]int{10, 15} || spans[1] != [2]int{19, 24} {
		t.Fatalf("merged spans = %v, want [[10 15] [19 24]]", spans)
	}
	line := m.highlightLine(m.diffLines[1], 1)
	if stripANSI(line) != stripANSI(m.diffLines[1]) {
		t.Fatalf("highlight changed visible text")
	}
	if !strings.Contains(line, "\033[48;5;") || !strings.Contains(stripANSI(line), "alphabet alpha") {
		t.Fatalf("highlight missing backgrounds: %q", line)
	}
	// Merge is exact: spans must never overlap (each rune highlighted once).
	// The merged span's boundaries are visible as two background blocks.
	last := -1
	for _, sp := range spans {
		if sp[0] < last {
			t.Fatalf("overlapping spans: %v", spans)
		}
		last = sp[1]
	}
	if strings.Count(line, "\033[48;5;") < 2 {
		t.Fatalf("expected highlight backgrounds for both spans: %q", line)
	}
}

func TestDiffSearchBlankQueryIsNoSearch(t *testing.T) {
	m := diffModelWithLines(t, []string{
		"@@ -1,2 +1,2 @@",
		"  1 ⋮  1 │alpha",
		"  2 ⋮  2 │beta",
	})
	m.width, m.height = 100, 30
	m.searchQuery = "   "
	m.refreshSearch(false)
	if len(m.searchHits) != 0 || len(m.searchSpans) != 0 {
		t.Fatalf("blank query produced hits=%v spans=%v", m.searchHits, m.searchSpans)
	}
	if m.highlightLine(m.diffLines[1], 1) != m.diffLines[1] {
		t.Fatal("blank query should not highlight")
	}
	if m.fileSearchFallbackEligible() || m.searchFallbackAvailable() {
		t.Fatal("blank query must not be fallback eligible")
	}
	// The footer does not show a search segment for a blank query.
	m.cur = pageDiff
	if tail := stripANSI(m.pageSpec().Tail(m)); strings.Contains(tail, " /") {
		t.Fatalf("blank query should not render a search segment: %q", tail)
	}
	// Esc on the diff page skips the blank committed query and closes the
	// diff instead of burning a step clearing it.
	m.searchMode = false
	m.diffPath = "a.txt"
	nm, _, ok := m.backStep("esc")
	if !ok {
		t.Fatal("backStep not handled")
	}
	if nm.(model).cur == pageDiff {
		t.Fatalf("blank query consumed the Esc step: cur=%v query=%q", nm.(model).cur, nm.(model).searchQuery)
	}
}

func TestDiffSearchWholeFileFallbackMultiTerm(t *testing.T) {
	repo, m := fallbackRepo(t)
	m = openDiffPath(t, m, "a.txt")
	_ = repo
	// Both terms appear only in the whole file's marker line.
	m = startSearch(t, m, "MARKER here")
	if len(m.searchHits) != 0 {
		t.Fatalf("diff hits = %v, want none", m.searchHits)
	}
	if m.fileHits != 1 || !m.searchFallbackAvailable() {
		t.Fatalf("fileHits=%d fallback=%v, want 1/true", m.fileHits, m.searchFallbackAvailable())
	}
	// A term pair that never appears on one line counts 0 even though the
	// file contains both words on different lines. The whole-file lines are
	// already cached, so a direct refresh recounts synchronously.
	m.searchQuery = "filler UNIQUE_MARKER"
	m.refreshSearch(false)
	if len(m.searchHits) != 0 || m.fileHits != 0 || m.searchFallbackAvailable() {
		t.Fatalf("split terms: hits=%v fileHits=%d fallback=%v", m.searchHits, m.fileHits, m.searchFallbackAvailable())
	}
	// Reversed terms on the marker line still count one file line.
	m.searchQuery = "here MARKER"
	m.refreshSearch(false)
	if m.fileHits != 1 || !m.searchFallbackAvailable() {
		t.Fatalf("reversed terms: fileHits=%d fallback=%v", m.fileHits, m.searchFallbackAvailable())
	}
}

func TestLineSearchSpansUnit(t *testing.T) {
	include, exclude := diffSearchTerms("one two")
	if len(include) != 2 || len(exclude) != 0 {
		t.Fatalf("include=%q exclude=%q", include, exclude)
	}
	low := []rune("one two one")
	spans := lineSearchSpans(low, include, exclude)
	// "one" at 0-3 and 8-11, "two" at 4-7 -> three sorted spans (the space
	// between the words is not highlighted).
	if len(spans) != 3 || spans[0] != [2]int{0, 3} || spans[1] != [2]int{4, 7} || spans[2] != [2]int{8, 11} {
		t.Fatalf("spans = %v", spans)
	}
	// Contiguous terms merge into one span.
	inc, exc := diffSearchTerms("abc def")
	if got := lineSearchSpans([]rune("abcdef"), inc, exc); len(got) != 1 || got[0] != [2]int{0, 6} {
		t.Fatalf("touching merge = %v", got)
	}
	if got := lineSearchSpans([]rune("one only"), include, exclude); got != nil {
		t.Fatalf("missing term should return nil, got %v", got)
	}
	if got := lineSearchSpans(low, nil, nil); got != nil {
		t.Fatalf("empty terms should return nil, got %v", got)
	}
	// Overlapping terms merge into the longer range.
	inc, exc = diffSearchTerms("abc cde")
	if got := lineSearchSpans([]rune("abcdef"), inc, exc); len(got) != 1 || got[0] != [2]int{0, 5} {
		t.Fatalf("overlap merge = %v", got)
	}
	// Exclusion-only query: matching lines get an empty (non-nil) span list,
	// lines carrying the excluded text get nil.
	inc, exc = diffSearchTerms("!secret")
	if len(inc) != 0 || len(exc) != 1 {
		t.Fatalf("exclude terms = %q / %q", inc, exc)
	}
	if got := lineSearchSpans([]rune("public line"), inc, exc); got == nil || len(got) != 0 {
		t.Fatalf("exclusion-only match = %v", got)
	}
	if got := lineSearchSpans([]rune("a secret line"), inc, exc); got != nil {
		t.Fatalf("exclusion should not match, got %v", got)
	}
	// Include + exclude: excluded lines never match even when include hits.
	inc, exc = diffSearchTerms("two !three")
	if got := lineSearchSpans([]rune("two three"), inc, exc); got != nil {
		t.Fatalf("excluded line matched: %v", got)
	}
	if got := lineSearchSpans([]rune("two only"), inc, exc); len(got) != 1 || got[0] != [2]int{0, 3} {
		t.Fatalf("include+exclude match = %v", got)
	}
}

func TestDiffSearchBlankInputFooterNoCounter(t *testing.T) {
	m := diffModelWithLines(t, []string{
		"@@ -1,2 +1,2 @@",
		"  1 ⋮  1 │alpha",
		"  2 ⋮  2 │beta",
	})
	m.width, m.height = 100, 30
	// While the input is open with only spaces typed, the footer shows the
	// raw query but no 0/0 counter.
	m.searchMode = true
	m.searchQuery = "  "
	m.refreshSearch(false)
	tail := stripANSI(m.pageSpec().Tail(m))
	if strings.Contains(tail, "0/0") || strings.Contains(tail, "no match") {
		t.Fatalf("blank search input rendered a counter: %q", tail)
	}
	// A real query shows its counter.
	m.searchQuery = "alpha"
	m.refreshSearch(false)
	if tail := stripANSI(m.pageSpec().Tail(m)); !strings.Contains(tail, "1/1") {
		t.Fatalf("query counter missing: %q", tail)
	}
}

func TestDiffSearchGraphemeClusterNotSplit(t *testing.T) {
	// The line contains "e" followed by a combining acute accent; searching
	// "e" must count the line as a hit but must not split the cluster with a
	// highlight span.
	line := "  1 \u22ee  1 \u2502cafe\u0301"
	m := diffModelWithLines(t, []string{"@@ -1,2 +1,2 @@", line, "  2 \u22ee  2 \u2502beta"})
	m.width, m.height = 100, 30
	m.searchQuery = "e"
	m.refreshSearch(false)
	// Both lines contain an "e" (line 2 is "beta"), so both are hits; the
	// cluster-splitting span on line 1 is dropped, the clean one on line 2
	// is kept.
	found1 := false
	for _, hit := range m.searchHits {
		if hit == 1 {
			found1 = true
		}
	}
	if !found1 {
		t.Fatalf("hits = %v, want line 1 included", m.searchHits)
	}
	if spans := m.searchSpans[1]; len(spans) != 0 {
		t.Fatalf("cluster-splitting spans kept: %v", spans)
	}
	if spans := m.searchSpans[2]; len(spans) == 0 {
		t.Fatalf("clean line span dropped: %v", m.searchSpans)
	}
	if hl := m.highlightLine(m.diffLines[1], 1); hl != m.diffLines[1] {
		t.Fatalf("highlight split the grapheme cluster: %q", hl)
	}
	// A term whose span lies on cluster boundaries still highlights (the
	// accent after "cafe" is part of the cluster "e\u0301", so "cafe" itself
	// ends inside it and is dropped too; "caf" ends on a boundary).
	m.searchQuery = "cafe"
	m.refreshSearch(false)
	if spans := m.searchSpans[1]; len(spans) != 0 {
		t.Fatalf("cafe span should cut the cluster: %v", spans)
	}
	m.searchQuery = "caf"
	m.refreshSearch(false)
	if spans := m.searchSpans[1]; len(spans) != 1 {
		t.Fatalf("boundary-aware span missing: %v", spans)
	}
}
