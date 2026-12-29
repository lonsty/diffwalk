package ui

import (
	"strings"
	"testing"
)

// TestQuickPicksRefreshBoundsRevParseCalls guards that one refresh resolves
// each distinct ref at most once: the active check reuses the resolutions made
// while building the quick picks instead of re-running rev-parse per entry.
func TestQuickPicksRefreshBoundsRevParseCalls(t *testing.T) {
	m := newQuickModel(t, 6)
	var revParses []string
	m.repo.OnCommand = func(args []string) {
		if len(args) > 0 && args[0] == "rev-parse" {
			revParses = append(revParses, strings.Join(args, " "))
		}
	}
	m.refreshQuickPicks()
	m.repo.OnCommand = nil
	// Count duplicates: no rev should be parsed more than once per refresh.
	seen := map[string]int{}
	for _, l := range revParses {
		seen[l]++
		if seen[l] > 1 {
			t.Fatalf("rev-parse repeated within one refresh: %q", l)
		}
	}
	// The active entry is still marked correctly.
	actives := 0
	for _, q := range m.quick {
		if q.active {
			actives++
		}
	}
	if actives != 1 {
		t.Fatalf("active entries = %d, want 1 (%v)", actives, quickLabels(m.quick))
	}
}

// TestQuickPicksRefreshResultMatchesCached guards computeQuickPicksCached and
// computeQuickPicks produce identical entries.
func TestQuickPicksRefreshResultMatchesCached(t *testing.T) {
	m := newQuickModel(t, 6)
	head := m.repo.HeadSnapshot()
	plain := computeQuickPicks(m.repo, head, 2)
	cached := computeQuickPicksCached(m.repo, head, 2, map[string]string{})
	if len(plain) != len(cached) {
		t.Fatalf("len %d vs %d", len(plain), len(cached))
	}
	for i := range plain {
		a, b := plain[i], cached[i]
		if a.key != b.key || a.label != b.label || a.base.Rev() != b.base.Rev() || a.head.Rev() != b.head.Rev() || a.editing != b.editing {
			t.Fatalf("entry %d differs: %+v vs %+v", i, a, b)
		}
	}
}
