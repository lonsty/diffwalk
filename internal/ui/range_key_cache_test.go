package ui

import (
	"testing"

	"github.com/lonsty/diffwalk/internal/git"
)

func TestRangeKeyCacheReusesAcrossCallsAndView(t *testing.T) {
	repo, m := newModelRepo(t)
	m.base = m.base.Resolved(repo)
	m.head = m.head.Resolved(repo)
	m.width, m.height = 100, 30
	m.rangeKeyCache = &rangeKeyCacheEntry{}

	want, _ := reviewIdentity(repo, m.compare, m.base, m.head, m.headBranchName())
	calls := 0
	repo.OnCommand = func(args []string) { calls++ }
	// Warm the cache with an initial render; then repeated calls and renders
	// must not spawn any more git processes.
	_ = m.View()
	first := m.rangeKey()
	if first != want {
		t.Fatalf("rangeKey = %q, want %q", first, want)
	}
	afterWarm := calls
	for i := 0; i < 3; i++ {
		if k := m.rangeKey(); k != want {
			t.Fatalf("cached rangeKey = %q, want %q", k, want)
		}
		_ = m.View()
	}
	if calls != afterWarm {
		t.Fatalf("cached calls spawned %d git processes, want 0", calls-afterWarm)
	}
	// Persisting marks uses the cached key too.
	m.persist()
	if calls != afterWarm {
		t.Fatalf("persist spawned %d git processes after cache warm, want 0", calls-afterWarm)
	}
	repo.OnCommand = nil
}

func TestRangeKeyCacheInvalidatesOnInputChange(t *testing.T) {
	repo, m := newModelRepo(t)
	m.width, m.height = 100, 30
	m.rangeKeyCache = &rangeKeyCacheEntry{}

	// Head change invalidates.
	m.base = git.Ref{Branch: "HEAD"}
	m.head = git.Ref{}
	first := m.rangeKey()
	wantFirst, _ := reviewIdentity(repo, m.compare, m.base, m.head, m.headBranchName())
	if first != wantFirst {
		t.Fatalf("first rangeKey = %q, want %q", first, wantFirst)
	}
	m.head = git.Ref{Branch: "HEAD"}
	second := m.rangeKey()
	wantSecond, _ := reviewIdentity(repo, m.compare, m.base, m.head, m.headBranchName())
	if second != wantSecond || second == first {
		t.Fatalf("head change: rangeKey = %q, want %q (first %q)", second, wantSecond, first)
	}
	// Compare mode change invalidates.
	m.compare = 1 - m.compare
	third := m.rangeKey()
	wantThird, _ := reviewIdentity(repo, m.compare, m.base, m.head, m.headBranchName())
	if third != wantThird || third == second {
		t.Fatalf("compare change: rangeKey = %q, want %q", third, wantThird)
	}
	// headBranch change invalidates.
	m.head = git.Ref{}
	before := m.rangeKey()
	m.headInfo.Branch = "feature/other"
	after := m.rangeKey()
	wantAfter, _ := reviewIdentity(repo, m.compare, m.base, m.head, "feature/other")
	if after != wantAfter || after == before {
		t.Fatalf("headBranch change: rangeKey = %q, want %q (before %q)", after, wantAfter, before)
	}
}
