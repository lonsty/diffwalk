package ui

import (
	"testing"

	"github.com/lonsty/diffwalk/internal/git"
)

func repoNodeNames(ns []*repoNode) []string {
	var out []string
	for _, n := range ns {
		if n.IsDir {
			out = append(out, n.Name+"/")
		} else {
			out = append(out, n.Name)
		}
	}
	return out
}

func TestRepoFilterCacheMatchesUncached(t *testing.T) {
	entries := []repoEntry{
		{Info: git.RepoInfo{Path: "/root/Go/R1", Rel: "Go/R1", Name: "R1"}},
		{Info: git.RepoInfo{Path: "/root/go/sub/R2", Rel: "go/sub/R2", Name: "R2"}},
		{Info: git.RepoInfo{Path: "/root/中文/项目", Rel: "中文/项目", Name: "项目"}},
	}
	// Uncached (directly built tree, nil cache) and cached (after rebuild).
	uncached := repoPickerState{tree: buildRepoTree(entries)}
	annotateRepos(uncached.tree)
	cached := repoPickerState{tree: buildRepoTree(entries)}
	annotateRepos(cached.tree)
	cached.rebuildRepoLowerCache()

	for _, q := range []string{"go", "r1", "sub", "中文", "项目", "go/", "missing", ""} {
		got := repoNodeNames(cached.filteredRepoNodes(cached.tree, q))
		want := repoNodeNames(uncached.filteredRepoNodes(uncached.tree, q))
		if len(got) != len(want) {
			t.Fatalf("q=%q: cached=%v uncached=%v", q, got, want)
		}
		for i := range got {
			if got[i] != want[i] {
				t.Fatalf("q=%q: cached=%v uncached=%v", q, got, want)
			}
		}
	}
}

func TestRepoFilterCacheRefreshedOnNewScan(t *testing.T) {
	m := NewRepoPicker("/root", DefaultOptions())
	m.rps.filter = "alpha"
	m.rps.tree = buildRepoTree([]repoEntry{
		{Info: git.RepoInfo{Path: "/root/a/alpha", Rel: "a/alpha", Name: "alpha"}},
	})
	annotateRepos(m.rps.tree)
	m.rps.rebuildRepoLowerCache()
	m.rps.refreshRows()
	if len(m.rps.rows) != 2 { // a/ + alpha
		t.Fatalf("rows before rescan = %v", rowNames(m.rps.rows))
	}

	// Install a new scan result: old alpha is gone, beta now matches.
	m.rps.gen = 1
	next, _ := m.Update(reposScannedMsg{gen: 1, entries: []repoEntry{
		{Info: git.RepoInfo{Path: "/root/b/beta", Rel: "b/beta", Name: "beta"}},
	}})
	m = next.(model)
	m.rps.filter = "beta"
	m.rps.refreshRows()
	if len(m.rps.rows) != 2 || m.rps.rows[1].Node.Name != "beta" {
		t.Fatalf("rows after rescan = %v", rowNames(m.rps.rows))
	}
	m.rps.filter = "alpha"
	m.rps.refreshRows()
	if len(m.rps.rows) != 0 {
		t.Fatalf("stale alpha still matched: %v", rowNames(m.rps.rows))
	}
}
