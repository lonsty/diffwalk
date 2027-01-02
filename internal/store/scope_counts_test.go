package store

import (
	"testing"
)

// TestListScopesBookmarkAndMarkCounts guards ScopeInfo.Bookmarks/Marks: the
// per-scope subqueries count only this scope's rows.
func TestListScopesBookmarkAndMarkCounts(t *testing.T) {
	t.Setenv("DIFFWALK_HOME", t.TempDir())
	repo, _ := testRepo(t)
	db, err := Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	scopeA, scopeB := "master...feature/a", "master...feature/b"
	if err := db.SetBookmark(scopeA, "two-dot", "mr", "base1", "a.txt", "n:1", true); err != nil {
		t.Fatal(err)
	}
	if err := db.SetBookmark(scopeA, "two-dot", "mr", "base1", "a.txt", "n:2", true); err != nil {
		t.Fatal(err)
	}
	if err := db.SetBookmark(scopeB, "two-dot", "mr", "base1", "b.txt", "o:3", true); err != nil {
		t.Fatal(err)
	}
	if err := db.SaveMarks(scopeA, "two-dot", "mr", "base1", map[string]bool{"a.txt": true}, nil, []string{"a.txt"}, map[string]string{"a.txt": "fp"}); err != nil {
		t.Fatal(err)
	}
	got := map[string]ScopeInfo{}
	for _, si := range db.ListScopes() {
		got[si.Key] = si
	}
	a, b := got[scopeA], got[scopeB]
	if a.Bookmarks != 2 || a.Marks != 1 || b.Bookmarks != 1 || b.Marks != 0 {
		t.Fatalf("scope counts A=%+v B=%+v", a, b)
	}
}
