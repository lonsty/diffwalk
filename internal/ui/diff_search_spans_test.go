package ui

import (
	"strings"
	"testing"
)

// TestSearchSpansReusedAcrossRenders guards that refreshSearch precomputes
// match spans once and highlightLine produces the same output on repeated
// renders (no per-frame lowercasing/scanning is observable in the result).
func TestSearchSpansReusedAcrossRenders(t *testing.T) {
	m := diffModelWithLines(t, []string{
		"@@ -1,3 +1,3 @@",
		"  1 ⋮  1 │Alpha alpha ALPHA",
		"  2 ⋮    │beta",
		"    ⋮  2 │alpha 中文 alpha",
		"  3 ⋮  3 │gamma",
	})
	m.width, m.height = 100, 30
	m.searchQuery = "alpha"
	m.refreshSearch(true)
	if len(m.searchSpans) == 0 {
		t.Fatal("refreshSearch did not populate searchSpans")
	}
	if len(m.searchHits) != 2 {
		t.Fatalf("hits = %v, want 2 lines", m.searchHits)
	}
	first := m.highlightLine(m.diffLines[m.searchHits[0]], m.searchHits[0])
	if !strings.Contains(first, "\033[48;5;") {
		t.Fatalf("highlight missing background: %q", first)
	}
	if stripANSI(first) != stripANSI(m.diffLines[m.searchHits[0]]) {
		t.Fatalf("highlight changed visible text")
	}
	for i := 0; i < 3; i++ {
		again := m.highlightLine(m.diffLines[m.searchHits[0]], m.searchHits[0])
		if again != first {
			t.Fatalf("render %d differs: %q vs %q", i, again, first)
		}
	}
}

// TestSearchSpansClearedOnQueryChangeAndReload guards stale spans never
// outlive their query or diff content.
func TestSearchSpansClearedOnQueryChangeAndReload(t *testing.T) {
	m := diffModelWithLines(t, []string{
		"@@ -1,3 +1,3 @@",
		"  1 ⋮  1 │Alpha alpha",
		"  2 ⋮    │beta",
		"    ⋮  2 │alpha",
		"  3 ⋮  3 │gamma",
	})
	m.width, m.height = 100, 30
	m.searchQuery = "alpha"
	m.refreshSearch(false)
	if len(m.searchSpans) == 0 {
		t.Fatal("spans not populated")
	}
	// Changing the query recomputes spans for the new query only.
	m.searchQuery = "beta"
	m.refreshSearch(false)
	if len(m.searchHits) != 1 || m.searchHits[0] != 2 {
		t.Fatalf("hits after query change = %v", m.searchHits)
	}
	if _, ok := m.searchSpans[1]; ok {
		t.Fatal("stale span for previous query line remains")
	}
	if len(m.searchSpans[2]) == 0 {
		t.Fatalf("new query span missing for line 2: %+v", m.searchSpans)
	}
	// Clearing the query clears spans.
	m.searchQuery = ""
	m.refreshSearch(false)
	if m.searchSpans != nil {
		t.Fatalf("spans not cleared: %+v", m.searchSpans)
	}
	// Reloading diff content re-derives spans from the new lines.
	m.searchQuery = "gamma"
	m.applyDiffLoaded([]string{
		"@@ -1 +1 @@",
		"  1 ⋮    │gamma gamma",
		"    ⋮  1 │nothing",
	}, "")
	if len(m.searchHits) != 1 || m.searchHits[0] != 1 {
		t.Fatalf("hits after reload = %v", m.searchHits)
	}
	if len(m.searchSpans[1]) != 2 {
		t.Fatalf("reloaded spans = %+v, want 2 matches on line 1", m.searchSpans)
	}
}

// TestHighlightLineANSIMultiByteSpans guards span boundaries land on the right
// visible runes for lines with ANSI escapes and wide characters.
func TestHighlightLineANSIMultiByteSpans(t *testing.T) {
	m := diffModelWithLines(t, nil)
	m.width, m.height = 100, 30
	raw := "\033[38;5;75m中文 alpha 搜索\033[39m alpha"
	m.diffPlain = plainTexts([]string{raw})
	m.searchQuery = "alpha"
	m.refreshSearch(false)
	out := m.highlightLine(raw, 0)
	if stripANSI(out) != stripANSI(raw) {
		t.Fatalf("visible text changed: %q", stripANSI(out))
	}
	// Two matches, each opens a background; the reset between them closes it.
	if got := strings.Count(out, "\033[48;5;"); got < 2 {
		t.Fatalf("expected background opens for two matches, got %d: %q", got, out)
	}
	if !strings.Contains(out, "\033[49m") {
		t.Fatalf("expected background reset after matches: %q", out)
	}
}
