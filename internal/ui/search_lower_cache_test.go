package ui

import (
	"reflect"
	"strings"
	"testing"
)

// oldSearchMatches is the pre-cache reference implementation: every query
// lowercases each plain line and scans it with matchSpans.
func oldSearchMatches(plain []string, query string) ([]int, map[int][][2]int) {
	q := strings.ToLower(query)
	var hits []int
	spans := map[int][][2]int{}
	if q == "" {
		return hits, spans
	}
	qRunes := []rune(q)
	for i, pl := range plain {
		low := strings.ToLower(pl)
		if !strings.Contains(low, q) {
			continue
		}
		hits = append(hits, i)
		spans[i] = matchSpans([]rune(low), qRunes)
	}
	return hits, spans
}

func TestSearchLowerCacheMatchesReference(t *testing.T) {
	lines := []string{
		"@@ -1,4 +1,4 @@",
		"  1 ⋮  1 │Alpha alpha ALPHA",
		"  2 ⋮    │beta 中文 Alpha",
		"    ⋮  2 │ÄÖÜ alpha",
		"  3 ⋮  3 │gamma",
	}
	m := diffModelWithLines(t, lines)
	m.width, m.height = 100, 30
	if len(m.diffLower) != len(m.diffPlain) {
		t.Fatalf("diffLower len=%d want %d", len(m.diffLower), len(m.diffPlain))
	}
	for _, q := range []string{"alpha", "ALPHA", "中文", "äöü", "a", "zzz"} {
		m.searchQuery = q
		m.refreshSearch(false)
		wantHits, wantSpans := oldSearchMatches(m.diffPlain, q)
		if len(m.searchHits) != len(wantHits) {
			t.Fatalf("q=%q hits=%v want %v", q, m.searchHits, wantHits)
		}
		for i := range wantHits {
			if m.searchHits[i] != wantHits[i] {
				t.Fatalf("q=%q hits=%v want %v", q, m.searchHits, wantHits)
			}
		}
		if !reflect.DeepEqual(m.searchSpans, wantSpans) {
			t.Fatalf("q=%q spans=%v want %v", q, m.searchSpans, wantSpans)
		}
	}
}

func TestSearchLowerCacheFallbackWithoutApplyLoaded(t *testing.T) {
	m := diffModelWithLines(t, []string{
		"@@ -1 +1 @@",
		"  1 ⋮  1 │Alpha",
	})
	m.width, m.height = 100, 30
	// Simulate a model built without applyDiffLoaded: diffPlain set, no diffLower.
	m.diffLower = nil
	m.searchQuery = "alpha"
	m.refreshSearch(false)
	wantHits, wantSpans := oldSearchMatches(m.diffPlain, "alpha")
	if len(m.searchHits) != len(wantHits) || !reflect.DeepEqual(m.searchSpans, wantSpans) {
		t.Fatalf("fallback hits=%v want %v spans=%v want %v", m.searchHits, wantHits, m.searchSpans, wantSpans)
	}
}

func TestSearchLowerCacheRefreshesOnReloadAndClose(t *testing.T) {
	m := diffModelWithLines(t, []string{
		"@@ -1 +1 @@",
		"  1 ⋮  1 │old content",
	})
	m.width, m.height = 100, 30
	m.searchQuery = "old"
	m.refreshSearch(false)
	if len(m.searchHits) != 1 {
		t.Fatalf("initial hits = %v", m.searchHits)
	}
	// Reload new content: diffLower must reflect it.
	m.applyDiffLoaded([]string{"@@ -1 +1 @@", "  1 ⋮  1 │new content"}, "")
	m.refreshSearch(false)
	if len(m.searchHits) != 0 {
		t.Fatalf("stale old hits after reload: %v", m.searchHits)
	}
	m.searchQuery = "new"
	m.refreshSearch(false)
	if len(m.searchHits) != 1 {
		t.Fatalf("new content hits = %v", m.searchHits)
	}
	// Closing the diff clears the lowercase view.
	m.closeDiff()
	if m.diffLower != nil {
		t.Fatalf("diffLower not cleared on closeDiff: %v", m.diffLower)
	}
}
