package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/git"
	"github.com/lonsty/diffwalk/internal/store"
)

func seedScopeBookmarks(t *testing.T, r cliRepo, scope string, rows ...store.BookmarkRow) {
	t.Helper()
	t.Setenv("DIFFWALK_HOME", r.home)
	repo, err := discoverIn(r.dir)
	if err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, row := range rows {
		if err := db.SetBookmark(scope, "two-dot", "mr", "base1", row.Path, row.AnchorKey, true); err != nil {
			t.Fatal(err)
		}
	}
}

func TestCommentScopesBookmarksAndEmpty(t *testing.T) {
	r := newCLIRepo(t)
	r.seedComment(t, "one")
	r.seedEmptyScope(t, "master...empty/plain")
	// A scope holding only bookmarks is not empty.
	bookScope := "master...bookmarks/only"
	seedScopeBookmarks(t, r, bookScope,
		store.BookmarkRow{Path: "a.txt", AnchorKey: "n:1"},
		store.BookmarkRow{Path: "a.txt", AnchorKey: "n:2"},
	)
	seedScopeBookmarks(t, r, "master...bookmarks/one", store.BookmarkRow{Path: "b.txt", AnchorKey: "o:1"})
	code, out, errs := r.run(t, "", "scopes", "--json")
	if code != 0 {
		t.Fatalf("scopes json: code=%d stderr=%q", code, errs)
	}
	var items []cliScope
	if err := json.Unmarshal([]byte(out), &items); err != nil {
		t.Fatalf("scopes json invalid: %v\n%s", err, out)
	}
	byKey := map[string]cliScope{}
	for _, it := range items {
		byKey[it.Key] = it
	}
	if got := byKey[bookScope]; got.Bookmarks != 2 || got.Comments != 0 {
		t.Fatalf("bookmark scope json = %+v", got)
	}
	// Text line appends the bookmark count only when > 0.
	_, text, _ := r.run(t, "", "scopes", "--sort", "bookmarks")
	for _, ln := range strings.Split(text, "\n") {
		if strings.HasPrefix(ln, bookScope) {
			if !strings.Contains(ln, "2 bookmarks") {
				t.Fatalf("text line missing bookmarks: %q", ln)
			}
		}
		if strings.HasPrefix(ln, "master...empty/plain") && strings.Contains(ln, "bookmark") {
			t.Fatalf("empty scope text has bookmark suffix: %q", ln)
		}
	}
	// --sort bookmarks puts the 2-bookmark scope first.
	_, text, _ = r.run(t, "", "scopes", "--sort", "bookmarks")
	first := strings.Split(strings.TrimSpace(text), "\n")[0]
	if !strings.HasPrefix(first, bookScope) {
		t.Fatalf("sort bookmarks first line = %q", first)
	}
	// --empty lists only the truly empty scope, not the bookmark-only one.
	code, out, errs = r.run(t, "", "scopes", "--empty")
	if code != 0 {
		t.Fatalf("scopes --empty: code=%d stderr=%q", code, errs)
	}
	if !strings.Contains(out, "master...empty/plain") || strings.Contains(out, bookScope) {
		t.Fatalf("--empty output = %q", out)
	}
	// --prune positional on a bookmark-only scope is refused with content.
	code, _, errs = r.run(t, "", "scopes", "--prune", bookScope, "--as", "Claude")
	if code != 2 || !strings.Contains(errs, "still has 2 bookmarks") {
		t.Fatalf("prune bookmark-only scope: code=%d stderr=%q", code, errs)
	}
	// --prune without keys deletes only the empty scope and keeps bookmarks.
	code, out, errs = r.run(t, "", "scopes", "--prune", "--as", "Claude")
	if code != 0 {
		t.Fatalf("prune: code=%d stderr=%q", code, errs)
	}
	if !strings.Contains(out, "master...empty/plain") || strings.Contains(out, bookScope) {
		t.Fatalf("prune output = %q", out)
	}
	if code, out, errs := runBookmark(t, r.dir, "list", "--scope", bookScope, "--json"); code != 0 || !strings.Contains(out, "\"bookmarks\"") || !strings.Contains(out, "n:1") {
		t.Fatalf("bookmarks lost by prune: code=%d out=%q errs=%q", code, out, errs)
	}
}

func derivedScopeFor(t *testing.T, r cliRepo) string {
	t.Helper()
	t.Setenv("DIFFWALK_HOME", r.home)
	repo, err := discoverIn(r.dir)
	if err != nil {
		t.Fatal(err)
	}
	spec, err := deriveScope(repo, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	return spec.key
}

func TestStatsBookmarks(t *testing.T) {
	r := newCLIRepo(t)
	// Scope of the derived comparison, then seed bookmarks on a.txt.
	scope := derivedScopeFor(t, r)
	seedScopeBookmarks(t, r, scope,
		store.BookmarkRow{Path: "a.txt", AnchorKey: "n:1"},
		store.BookmarkRow{Path: "a.txt", AnchorKey: "n:2"},
	)
	code, out, errs := runStats(t, r.dir, "--by-file", "--json")
	if code != 0 {
		t.Fatalf("stats --by-file --json: code=%d stderr=%q", code, errs)
	}
	var res statsResult
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("stats json invalid: %v\n%s", err, out)
	}
	if res.Bookmarks.Total != 2 || res.Bookmarks.Files != 1 {
		t.Fatalf("stats bookmarks = %+v", res.Bookmarks)
	}
	if res.FileRows == nil || len(*res.FileRows) != 1 || (*res.FileRows)[0].Bookmarks != 2 {
		t.Fatalf("stats fileRows = %+v", res.FileRows)
	}
	// --sort bookmarks orders rows (b.txt no bookmarks after a.txt).
	code, out, _ = runStats(t, r.dir, "--by-file", "--sort", "bookmarks", "--json")
	res = statsResult{}
	if err := json.Unmarshal([]byte(out), &res); err != nil || code != 0 {
		t.Fatalf("sort bookmarks: code=%d err=%v", code, err)
	}
	rows := *res.FileRows
	if len(rows) != 1 || rows[0].Path != "a.txt" || rows[0].Bookmarks != 2 {
		t.Fatalf("sort bookmarks rows = %+v", rows)
	}
	// --by-dir carries the bookmark count in its row.
	code, out, _ = runStats(t, r.dir, "--by-dir", "--json")
	res = statsResult{}
	if err := json.Unmarshal([]byte(out), &res); err != nil || code != 0 {
		t.Fatalf("by-dir: code=%d err=%v", code, err)
	}
	if res.Dirs == nil || len(*res.Dirs) != 1 || (*res.Dirs)[0].Bookmarks != 2 {
		t.Fatalf("by-dir rows = %+v", res.Dirs)
	}
	// Text output adds the summary line and column when bookmarks exist.
	code, text, _ := runStats(t, r.dir, "--by-file")
	if code != 0 || !strings.Contains(text, "bookmarks : 2 (1 file)") || !strings.Contains(text, "bookmarks") {
		t.Fatalf("stats text = %q", text)
	}
	// --sort bookmarks without a table is rejected.
	if code, _, errs := runStats(t, r.dir, "--sort", "bookmarks"); code != 2 || !strings.Contains(errs, "--sort bookmarks only applies") {
		t.Fatalf("sort bookmarks no table: code=%d err=%q", code, errs)
	}
}

func TestStatsBookmarksReadOnlyNoDB(t *testing.T) {
	r := newCLIRepo(t)
	home := t.TempDir()
	t.Setenv("DIFFWALK_HOME", home)
	code, text, errs := runStats(t, r.dir, "--by-file")
	if code != 0 {
		t.Fatalf("stats no db: code=%d stderr=%q", code, errs)
	}
	if strings.Contains(text, "bookmarks") {
		t.Fatalf("no-bookmark text should not mention bookmarks: %q", text)
	}
	if _, err := os.Stat(filepath.Join(home, "diffwalk.db")); err == nil {
		t.Fatal("stats created the database")
	}
	code, out, _ := runStats(t, r.dir, "--json")
	var res statsResult
	if err := json.Unmarshal([]byte(out), &res); err != nil || code != 0 {
		t.Fatalf("stats json: code=%d err=%v", code, err)
	}
	if res.Bookmarks.Total != 0 || res.Bookmarks.Files != 0 {
		t.Fatalf("no-bookmark json = %+v", res.Bookmarks)
	}
}

// TestStatsBookmarksNoAutoBase guards the no-main/master fallback: a repo
// whose only branch is trunk has no AutoBase(), and stats must still find the
// bookmarks stored under the TUI's HEAD..working-tree scope key.
func TestStatsBookmarksNoAutoBase(t *testing.T) {
	home := t.TempDir()
	cfg := t.TempDir()
	t.Setenv("DIFFWALK_HOME", home)
	t.Setenv("XDG_CONFIG_HOME", cfg)
	t.Setenv("DIFFWALK_BASE", "")
	t.Setenv("DIFFWALK_COMPARE", "")
	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t",
			"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("init", "-q", "-b", "trunk")
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("one\ntwo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run("add", "-A")
	run("commit", "-qm", "base")
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("one\nTWO\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// The TUI derives the scope key from HEAD..working tree; store a bookmark
	// under the same identity stats resolves via its fallback.
	repo, err := discoverIn(dir)
	if err != nil {
		t.Fatal(err)
	}
	baseRef, err := resolveRefArg(repo, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	mode, _ := git.ParseCompareMode("two-dot")
	key, _ := store.ReviewIdentity(repo, mode, baseRef, git.Ref{}, repo.HeadBranchName())
	baseCommit := store.BaselineCommit(repo, mode, baseRef, git.Ref{})
	db, err := store.Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.SetBookmark(key, "two-dot", "range", baseCommit, "a.txt", "n:2", true); err != nil {
		t.Fatal(err)
	}
	db.Close()
	code, out, errs := runStats(t, dir, "--json")
	if code != 0 {
		t.Fatalf("stats fallback: code=%d stderr=%q", code, errs)
	}
	var res statsResult
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("stats json invalid: %v\n%s", err, out)
	}
	if res.Bookmarks.Total != 1 || res.Bookmarks.Files != 1 {
		t.Fatalf("fallback bookmarks = %+v (scope %q)", res.Bookmarks, key)
	}
}
