package ui

import (
	"strings"
	"testing"
)

// TestHelpLinesCacheReusedAndInvalidated guards that repeated helpLines calls
// for the same (query, width) reuse the cached lines, while query and width
// changes recompute them, and helpNoMatch agrees with the cached result.
func TestHelpLinesCacheReusedAndInvalidated(t *testing.T) {
	m := testModel(0)
	m.width, m.height = 100, 30
	m.showHelp = true
	m.helpCache = &helpLineCache{} // New/NewRepoPicker initialize this

	first := m.helpLines()
	if len(first) == 0 {
		t.Fatal("empty help lines")
	}
	// Repeated calls reuse the same cached slice header.
	again := m.helpLines()
	if len(again) != len(first) || &again[0] != &first[0] {
		t.Fatal("repeated helpLines did not reuse cached lines")
	}
	if m.helpTotalLines() != len(first) {
		t.Fatalf("helpTotalLines = %d, want %d", m.helpTotalLines(), len(first))
	}

	// Query change invalidates the cache (content differs from unfiltered).
	m.helpQuery = "search"
	got := m.helpLines()
	if len(got) == 0 || len(got) == len(first) {
		t.Fatal("query change did not recompute help lines")
	}
	if m.helpNoMatch() {
		t.Fatal("query search should match entries")
	}
	if !strings.Contains(stripANSI(strings.Join(got, "\n")), "search") {
		t.Fatalf("filtered lines missing search entries")
	}

	// No-match query flips helpNoMatch and renders the explanation.
	m.helpQuery = "zzzznotfound"
	none := m.helpLines()
	if !m.helpNoMatch() {
		t.Fatal("unmatched query should report helpNoMatch")
	}
	if !strings.Contains(stripANSI(strings.Join(none, "\n")), "no keys match") {
		t.Fatalf("no-match explanation missing:\n%s", strings.Join(none, "\n"))
	}

	// Width change invalidates the cached lines for the same query.
	m.helpQuery = "search"
	wide := m.helpLines()
	m.width = 40
	narrow := m.helpLines()
	if len(narrow) == 0 {
		t.Fatal("narrow help lines empty")
	}
	if strings.Join(narrow, "\n") == strings.Join(wide, "\n") {
		t.Fatal("width change did not recompute help lines")
	}
	// Back to the original width reuses the earlier key or recomputes equal
	// content; the content must match the wide render.
	m.width = 100
	back := m.helpLines()
	if strings.Join(back, "\n") != strings.Join(wide, "\n") {
		t.Fatal("restored width help lines differ")
	}
}
