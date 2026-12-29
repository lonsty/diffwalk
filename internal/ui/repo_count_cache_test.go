package ui

import (
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/git"
)

func TestRepoPickerTotalCachedMatchesTreeWalk(t *testing.T) {
	m := NewRepoPicker("/root", DefaultOptions())
	m.rps.tree = buildRepoTree([]repoEntry{
		{Info: git.RepoInfo{Path: "/root/a/one", Rel: "a/one", Name: "one"}},
		{Info: git.RepoInfo{Path: "/root/a/two", Rel: "a/two", Name: "two"}},
		{Info: git.RepoInfo{Path: "/root/b/sub/three", Rel: "b/sub/three", Name: "three"}},
	})
	m.rps.totalRepos = annotateRepos(m.rps.tree)
	if got, want := m.repoPickerTotal(), repoCount(m.rps.tree); got != want || got != 3 {
		t.Fatalf("total = %d, want %d (tree walk %d)", got, 3, want)
	}
	// Directly constructed model without the cached count falls back to walking.
	m.rps.totalRepos = 0
	if got := m.repoPickerTotal(); got != 3 {
		t.Fatalf("fallback total = %d, want 3", got)
	}
	// Empty tree totals zero.
	m.rps.tree = nil
	m.rps.totalRepos = 0
	if got := m.repoPickerTotal(); got != 0 {
		t.Fatalf("empty total = %d, want 0", got)
	}
}

func TestRepoPickerTitleTotalUpdatesOnRescan(t *testing.T) {
	m := NewRepoPicker("/root", DefaultOptions())
	m.width, m.height = 100, 30
	m.rps.gen = 1
	install := func(entries []repoEntry) {
		nm, _ := m.Update(reposScannedMsg{gen: 1, entries: entries})
		m = nm.(model)
	}
	install([]repoEntry{
		{Info: git.RepoInfo{Path: "/root/a/one", Rel: "a/one", Name: "one"}},
		{Info: git.RepoInfo{Path: "/root/b/two", Rel: "b/two", Name: "two"}},
	})
	if m.rps.totalRepos != 2 {
		t.Fatalf("total after first scan = %d, want 2", m.rps.totalRepos)
	}
	// Filtering shows M/total with the cached total.
	m.rps.filter = "one"
	m.rps.refreshRows()
	title := stripANSI(m.pageSpec().Title(m))
	if !strings.Contains(title, "1/2 repo") {
		t.Fatalf("filtered title = %q, want 1/2 repos", title)
	}
	// Rescan with a different set updates the cached total.
	m.rps.filter = ""
	install([]repoEntry{
		{Info: git.RepoInfo{Path: "/root/x/three", Rel: "x/three", Name: "three"}},
	})
	if m.rps.totalRepos != 1 {
		t.Fatalf("total after rescan = %d, want 1", m.rps.totalRepos)
	}
	if got := m.repoPickerTotal(); got != 1 {
		t.Fatalf("cached total = %d, want 1", got)
	}
}
