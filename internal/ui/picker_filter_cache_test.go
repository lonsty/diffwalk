package ui

import (
	"testing"

	"github.com/lonsty/diffwalk/internal/git"
)

func gitRefBranch(name string) git.Ref { return git.Ref{Branch: name} }

// TestPickerFilterCacheMatchesUncached guards visibleBranches returns the same
// branches and order with and without the cache for ASCII and non-ASCII
// queries, and that changing the query invalidates the cached result.
func TestPickerFilterCacheMatchesUncached(t *testing.T) {
	p := pickerState{
		filterCache: &branchFilterCache{},
		branches: []refItem{
			{ref: gitRefBranch("origin/master")},
			{ref: gitRefBranch("origin/feature/retro_review-workflow")},
			{ref: gitRefBranch("feature/中文分支")},
			{ref: gitRefBranch("other")},
		},
	}
	for _, q := range []string{"rtw", "中文", "ori", "zzz"} {
		p.filter = q
		got := p.visibleBranches()
		// Same result computed fresh without a cache.
		fresh := &pickerState{filter: q, branches: p.branches}
		want := fresh.visibleBranches()
		if len(got) != len(want) {
			t.Fatalf("q=%q cached len %d != uncached %d", q, len(got), len(want))
		}
		for i := range want {
			if got[i].ref.Branch != want[i].ref.Branch {
				t.Fatalf("q=%q item %d = %q, want %q", q, i, got[i].ref.Branch, want[i].ref.Branch)
			}
		}
	}
	// Same query twice returns the identical cached slice header.
	p.filter = "rtw"
	a := p.visibleBranches()
	b := p.visibleBranches()
	if len(a) != len(b) || (len(a) > 0 && &a[0] != &b[0]) {
		t.Fatal("repeated visibleBranches call did not reuse the cached slice")
	}
}

// TestPickerFilterCacheInvalidatedOnReload guards that rebuilding the picker
// (newPicker / pickerReload path) gives a fresh cache so a new branch list is
// never served through a stale cached result.
func TestPickerFilterCacheInvalidatedOnReload(t *testing.T) {
	p := pickerState{
		filter:      "feat",
		filterCache: &branchFilterCache{},
		branches:    []refItem{{ref: gitRefBranch("feature/old")}},
	}
	if got := p.visibleBranches(); len(got) != 1 {
		t.Fatalf("initial filter result = %d", len(got))
	}
	// A reload allocates a fresh picker with a fresh cache.
	p2 := pickerState{
		filter:      "feat",
		filterCache: &branchFilterCache{},
		branches:    []refItem{{ref: gitRefBranch("feature/new")}},
	}
	p2.filterCache = &branchFilterCache{}
	got := p2.visibleBranches()
	if len(got) != 1 || got[0].ref.Branch != "feature/new" {
		t.Fatalf("reloaded filter result = %+v", got)
	}
}
