package store

import (
	"database/sql"
	"path/filepath"
	"testing"
)

// TestBookmarksRoundTripAndScopeIsolation guards SetBookmark/LoadBookmarks:
// add, reload, remove, re-add idempotence and scope/repo isolation.
func TestBookmarksRoundTripAndScopeIsolation(t *testing.T) {
	t.Setenv("DIFFWALK_HOME", t.TempDir())
	repo, _ := testRepo(t)
	db, err := Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	scopeA, scopeB := "master...feature/a", "master...feature/b"
	if err := db.SetBookmark(scopeA, "two-dot", "mr", "base1", "a.txt", "n:2", true); err != nil {
		t.Fatalf("add bookmark: %v", err)
	}
	if err := db.SetBookmark(scopeA, "two-dot", "mr", "base1", "b.txt", "o:3", true); err != nil {
		t.Fatalf("add second bookmark: %v", err)
	}
	// Adding the same bookmark again is idempotent.
	if err := db.SetBookmark(scopeA, "two-dot", "mr", "base1", "a.txt", "n:2", true); err != nil {
		t.Fatalf("re-add bookmark: %v", err)
	}
	got := db.LoadBookmarks(scopeA)
	if len(got) != 2 || !got["a.txt"]["n:2"] || !got["b.txt"]["o:3"] {
		t.Fatalf("scope A bookmarks = %+v", got)
	}
	if other := db.LoadBookmarks(scopeB); len(other) != 0 {
		t.Fatalf("scope B leaked bookmarks: %+v", other)
	}
	// Removing a scope B bookmark never creates the scope or touches A.
	if err := db.SetBookmark(scopeB, "two-dot", "mr", "base1", "a.txt", "n:2", false); err != nil {
		t.Fatalf("remove absent scope bookmark: %v", err)
	}
	if again := db.LoadBookmarks(scopeA); len(again) != 2 {
		t.Fatalf("removing other scope changed A: %+v", again)
	}
	// Remove one bookmark; reopen and confirm persisted state.
	if err := db.SetBookmark(scopeA, "two-dot", "mr", "base1", "a.txt", "n:2", false); err != nil {
		t.Fatalf("remove bookmark: %v", err)
	}
	if got := db.LoadBookmarks(scopeA); len(got) != 1 || got["a.txt"] != nil || !got["b.txt"]["o:3"] {
		t.Fatalf("after remove = %+v", got)
	}
	db.Close()
	db2, err := Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	defer db2.Close()
	if got := db2.LoadBookmarks(scopeA); len(got) != 1 || !got["b.txt"]["o:3"] {
		t.Fatalf("reopened bookmarks = %+v", got)
	}
	// Validation: empty path or anchor key errors (except on=false no-op path).
	if err := db2.SetBookmark(scopeA, "two-dot", "mr", "", "", "n:1", true); err == nil {
		t.Fatal("empty path should error")
	}
	if err := db2.SetBookmark(scopeA, "two-dot", "mr", "", "a.txt", "", true); err == nil {
		t.Fatal("empty anchor should error")
	}
	// DeleteScopes removes the scope's bookmarks with it.
	if _, err := db2.DeleteScopes([]string{scopeA}); err != nil {
		t.Fatalf("DeleteScopes: %v", err)
	}
	if got := db2.LoadBookmarks(scopeA); len(got) != 0 {
		t.Fatalf("bookmarks survived DeleteScopes: %+v", got)
	}
}

// TestLoadBookmarksReadOnlyMissingTable guards an old database created
// before the bookmarks table exists: the pre-bookmarks schema is built by
// hand, OpenReadOnly must not create the table or write, and LoadBookmarks
// must return an empty map instead of failing with "no such table".
func TestLoadBookmarksReadOnlyMissingTable(t *testing.T) {
	home := t.TempDir()
	t.Setenv("DIFFWALK_HOME", home)
	repo, _ := testRepo(t)
	path := filepath.Join(home, "diffwalk.db")
	raw, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := raw.Exec("CREATE TABLE repos (repo_key TEXT PRIMARY KEY, name TEXT NOT NULL, root TEXT NOT NULL DEFAULT '', created_at INTEGER NOT NULL)"); err != nil {
		t.Fatal(err)
	}
	if _, err := raw.Exec("CREATE TABLE scopes (repo_key TEXT NOT NULL, scope_key TEXT NOT NULL, mode TEXT NOT NULL DEFAULT '', kind TEXT NOT NULL DEFAULT '', base_commit TEXT NOT NULL DEFAULT '', updated_at INTEGER NOT NULL, PRIMARY KEY (repo_key, scope_key))"); err != nil {
		t.Fatal(err)
	}
	raw.Close()
	ro, err := OpenReadOnly(repo)
	if err != nil {
		t.Fatalf("OpenReadOnly: %v", err)
	}
	defer ro.Close()
	if got := ro.LoadBookmarks("s"); len(got) != 0 {
		t.Fatalf("read-only bookmarks on old schema = %+v", got)
	}
	// The read-only open must not have created the table.
	raw2, err := sql.Open("sqlite", "file:"+path+"?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	defer raw2.Close()
	var n int
	if err := raw2.QueryRow("SELECT count(*) FROM sqlite_master WHERE type='table' AND name='bookmarks'").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("OpenReadOnly created the bookmarks table (count=%d)", n)
	}
}

// TestDeleteBookmarksScopeIsolation guards DeleteBookmarks: it removes all
// rows of one scope, returns the deleted count, leaves other scopes alone,
// is a no-op for a missing scope, and validates empty scope / nil db.
func TestDeleteBookmarksScopeIsolation(t *testing.T) {
	t.Setenv("DIFFWALK_HOME", t.TempDir())
	repo, _ := testRepo(t)
	db, err := Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.DeleteBookmarks(""); err == nil {
		t.Fatal("empty scope should error")
	}
	var nilDB *DB
	if _, err := nilDB.DeleteBookmarks("s"); err == nil {
		t.Fatal("nil db should error")
	}
	if rows, err := db.DeleteBookmarks("missing"); err != nil || len(rows) != 0 {
		t.Fatalf("missing scope delete = %v, %v", rows, err)
	}
	scopeA, scopeB := "master...feature/a", "master...feature/b"
	for _, sc := range []string{scopeA, scopeB} {
		if err := db.SetBookmark(sc, "two-dot", "mr", "base1", "a.txt", "n:2", true); err != nil {
			t.Fatal(err)
		}
		if err := db.SetBookmark(sc, "two-dot", "mr", "base1", "b.txt", "o:3", true); err != nil {
			t.Fatal(err)
		}
	}
	rows, err := db.DeleteBookmarks(scopeA)
	if err != nil || len(rows) != 2 || rows[0].Path != "a.txt" || rows[0].AnchorKey != "n:2" || rows[1].Path != "b.txt" || rows[1].AnchorKey != "o:3" {
		t.Fatalf("DeleteBookmarks(A) = %+v, %v", rows, err)
	}
	if got := db.LoadBookmarks(scopeA); len(got) != 0 {
		t.Fatalf("scope A rows survive: %+v", got)
	}
	if got := db.LoadBookmarks(scopeB); len(got) != 2 {
		t.Fatalf("scope B touched: %+v", got)
	}
	if again, err := db.DeleteBookmarks(scopeA); err != nil || len(again) != 0 {
		t.Fatalf("second delete = %v, %v", again, err)
	}
}

// TestDeleteBookmarksByKeys guards selective stale pruning: only the named
// (path, anchor key) rows of the scope are deleted, rows deleted concurrently
// are not reported, other scopes are untouched, and an empty slice is a no-op.
func TestDeleteBookmarksByKeys(t *testing.T) {
	t.Setenv("DIFFWALK_HOME", t.TempDir())
	repo, _ := testRepo(t)
	db, err := Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.DeleteBookmarksByKeys("", []BookmarkRow{{Path: "a.txt", AnchorKey: "n:1"}}); err == nil {
		t.Fatal("empty scope should error")
	}
	var nilDB *DB
	if _, err := nilDB.DeleteBookmarksByKeys("s", []BookmarkRow{{Path: "a.txt", AnchorKey: "n:1"}}); err == nil {
		t.Fatal("nil db should error")
	}
	scopeA, scopeB := "master...feature/a", "master...feature/b"
	for _, sc := range []string{scopeA, scopeB} {
		for _, row := range []BookmarkRow{{Path: "a.txt", AnchorKey: "n:2"}, {Path: "b.txt", AnchorKey: "o:3"}, {Path: "c.txt", AnchorKey: "n:1"}} {
			if err := db.SetBookmark(sc, "two-dot", "mr", "base1", row.Path, row.AnchorKey, true); err != nil {
				t.Fatal(err)
			}
		}
	}
	if rows, err := db.DeleteBookmarksByKeys(scopeA, nil); err != nil || len(rows) != 0 {
		t.Fatalf("empty slice delete = %v, %v", rows, err)
	}
	if got := db.LoadBookmarks(scopeA); len(got) != 3 {
		t.Fatalf("empty slice deleted rows: %+v", got)
	}
	// Delete two rows (one missing), keep c.txt.
	rows, err := db.DeleteBookmarksByKeys(scopeA, []BookmarkRow{
		{Path: "a.txt", AnchorKey: "n:2"},
		{Path: "missing.txt", AnchorKey: "n:9"},
		{Path: "b.txt", AnchorKey: "o:3"},
	})
	if err != nil || len(rows) != 2 || rows[0].Path != "a.txt" || rows[1].Path != "b.txt" {
		t.Fatalf("DeleteBookmarksByKeys = %+v, %v", rows, err)
	}
	got := db.LoadBookmarks(scopeA)
	if len(got) != 1 || !got["c.txt"]["n:1"] {
		t.Fatalf("scope A after delete = %+v", got)
	}
	if other := db.LoadBookmarks(scopeB); len(other) != 3 {
		t.Fatalf("scope B touched: %+v", other)
	}
	// Deleting an already-removed row reports nothing.
	again, err := db.DeleteBookmarksByKeys(scopeA, []BookmarkRow{{Path: "a.txt", AnchorKey: "n:2"}})
	if err != nil || len(again) != 0 {
		t.Fatalf("repeat delete = %+v, %v", again, err)
	}
}

// TestListScopesOldSchemaFallback guards ListScopes on a database created
// before the bookmarks/marks tables existed: read-only listing still returns
// the scopes with their comment counts instead of an empty list.
func TestListScopesOldSchemaFallback(t *testing.T) {
	home := t.TempDir()
	t.Setenv("DIFFWALK_HOME", home)
	testRepo(t)
	path := filepath.Join(home, "diffwalk.db")
	raw, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	stmts := []string{
		"CREATE TABLE repos (repo_key TEXT PRIMARY KEY, name TEXT NOT NULL, root TEXT NOT NULL DEFAULT '', created_at INTEGER NOT NULL)",
		"CREATE TABLE scopes (repo_key TEXT NOT NULL, scope_key TEXT NOT NULL, mode TEXT NOT NULL DEFAULT '', kind TEXT NOT NULL DEFAULT '', base_commit TEXT NOT NULL DEFAULT '', updated_at INTEGER NOT NULL, PRIMARY KEY (repo_key, scope_key))",
		"CREATE TABLE comments (repo_key TEXT NOT NULL, scope_key TEXT NOT NULL, id TEXT NOT NULL, path TEXT NOT NULL DEFAULT '', resolved INTEGER NOT NULL DEFAULT 0, created_at INTEGER NOT NULL DEFAULT 0, updated_at INTEGER NOT NULL DEFAULT 0, PRIMARY KEY (repo_key, scope_key, id))",
	}
	for _, st := range stmts {
		if _, err := raw.Exec(st); err != nil {
			t.Fatal(err)
		}
	}
	// Discover the repo key the store will use by opening once, then insert a
	// scope row under that key.
	repo, _ := testRepo(t)
	db, err := Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	db.Close()
	raw2, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	var key string
	if err := raw2.QueryRow("SELECT repo_key FROM repos LIMIT 1").Scan(&key); err != nil {
		t.Fatal(err)
	}
	if _, err := raw2.Exec("INSERT INTO scopes(repo_key, scope_key, mode, kind, base_commit, updated_at) VALUES(?,?,?,?,?,?)", key, "old...scope", "two-dot", "mr", "abc", 1000); err != nil {
		t.Fatal(err)
	}
	if _, err := raw2.Exec("INSERT INTO comments(repo_key, scope_key, id, path) VALUES(?,?,?,?)", key, "old...scope", "c1", "a.txt"); err != nil {
		t.Fatal(err)
	}
	raw2.Close()
	raw.Close()
	// Drop the new tables to simulate an old schema.
	raw3, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := raw3.Exec("DROP TABLE bookmarks"); err != nil {
		t.Fatal(err)
	}
	if _, err := raw3.Exec("DROP TABLE marks"); err != nil {
		t.Fatal(err)
	}
	raw3.Close()
	ro, err := OpenReadOnly(repo)
	if err != nil {
		t.Fatal(err)
	}
	defer ro.Close()
	scopes := ro.ListScopes()
	if len(scopes) != 1 || scopes[0].Key != "old...scope" || scopes[0].Comments != 1 || scopes[0].Bookmarks != 0 {
		t.Fatalf("old schema ListScopes = %+v", scopes)
	}
}
