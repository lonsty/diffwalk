package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/store"
)

// seedBookmark adds a bookmark directly in the store (for stale rows the CLI
// refuses) and returns the derived scope key.
func seedBookmark(t *testing.T, r cliRepo, path, anchorKey string) string {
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
	db, err := store.Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.SetBookmark(spec.key, "two-dot", "mr", "b", path, anchorKey, true); err != nil {
		t.Fatal(err)
	}
	return spec.key
}

func gitRun(t *testing.T, dir string, args ...string) {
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

func TestCommentReviewBookmarkSummary(t *testing.T) {
	r := newReviewRepo(t)
	seedBookmark(t, r, "a.txt", "n:2")
	seedBookmark(t, r, "a.txt", "n:1")
	seedBookmark(t, r, "ghost.txt", "n:1")
	code, out, errs := r.run(t, "", "review", "--json")
	if code != 0 {
		t.Fatalf("review json: code=%d stderr=%q", code, errs)
	}
	var res reviewResult
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("review json invalid: %v\n%s", err, out)
	}
	if res.Bookmarks.Total != 3 || res.Bookmarks.Files != 1 || res.Bookmarks.Stale != 1 {
		t.Fatalf("review bookmarks = %+v", res.Bookmarks)
	}
	byPath := map[string]int{}
	for _, f := range res.Files {
		byPath[f.Path] = f.Bookmarks
	}
	if byPath["a.txt"] != 2 || byPath["b.txt"] != 0 {
		t.Fatalf("per-file bookmarks = %v", byPath)
	}
	code, out, errs = r.run(t, "", "review")
	if code != 0 {
		t.Fatalf("review text: code=%d stderr=%q", code, errs)
	}
	for _, want := range []string{
		"bookmarks: 3 (1 files, 1 stale)",
		"reviewed  M  a.txt  comments: 0 open, 0 resolved, 0 outdated  bookmarks: 2",
		"b.txt  comments: 0 open, 0 resolved, 0 outdated  bookmarks: 0",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("review text missing %q:\n%s", want, out)
		}
	}
	code, out, _ = r.run(t, "", "review", "--jsonl")
	if code != 0 {
		t.Fatalf("review jsonl code=%d", code)
	}
	var header reviewHeaderLineJSON
	foundHeader := false
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		var raw map[string]json.RawMessage
		if err := json.Unmarshal([]byte(line), &raw); err != nil {
			t.Fatalf("jsonl invalid: %v\n%s", err, line)
		}
		if string(raw["type"]) == `"header"` {
			foundHeader = true
			if err := json.Unmarshal([]byte(line), &header); err != nil {
				t.Fatalf("header: %v", err)
			}
		}
	}
	if !foundHeader || header.Bookmarks.Total != 3 || header.Bookmarks.Files != 1 || header.Bookmarks.Stale != 1 {
		t.Fatalf("jsonl header bookmarks = %+v", header.Bookmarks)
	}
	code, out, _ = r.run(t, "", "review", "--markdown")
	if code != 0 {
		t.Fatalf("review markdown code=%d", code)
	}
	if !strings.Contains(out, "- bookmarks: 3 (1 files, 1 stale)") || !strings.Contains(out, "2 bookmarks") {
		t.Fatalf("markdown missing bookmarks:\n%s", out)
	}
}

func TestCommentReviewCheckStaleBookmarks(t *testing.T) {
	r := newReviewRepo(t)
	if code, _, errs := runMark(t, r.dir, "add", "--all"); code != 0 {
		t.Fatalf("mark add --all: code=%d stderr=%q", code, errs)
	}
	seedBookmark(t, r, "a.txt", "n:2")
	code, out, errs := r.run(t, "", "review", "--check")
	if code != 0 || !strings.Contains(out, "check   : ok") {
		t.Fatalf("valid bookmark check: code=%d out=%q stderr=%q", code, out, errs)
	}
	seedBookmark(t, r, "ghost.txt", "n:1")
	code, out, errs = r.run(t, "", "review", "--check")
	if code != 1 || !strings.Contains(out, "check   : pending (0 unreviewed, 0 open, 0 outdated, 1 stale bookmarks)") {
		t.Fatalf("stale check: code=%d out=%q stderr=%q", code, out, errs)
	}
	code, out, _ = r.run(t, "", "review", "--check", "--json")
	var res reviewResult
	if err := json.Unmarshal([]byte(out), &res); err != nil || code != 1 {
		t.Fatalf("stale check json: code=%d err=%v\n%s", code, err, out)
	}
	if res.Check == nil || res.Check.OK || res.Check.StaleBookmarks != 1 {
		t.Fatalf("stale check = %+v", res.Check)
	}
	// Remove the stale bookmark through the store (the CLI refuses stale
	// anchors); the gate is green again.
	t.Setenv("DIFFWALK_HOME", r.home)
	repo, _ := discoverIn(r.dir)
	spec, _ := deriveScope(repo, "", "", "")
	db, err := store.Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.DeleteBookmarksByKeys(spec.key, []store.BookmarkRow{{Path: "ghost.txt", AnchorKey: "n:1"}}); err != nil {
		t.Fatal(err)
	}
	db.Close()
	code, out, _ = r.run(t, "", "review", "--check")
	if code != 0 || !strings.Contains(out, "check   : ok") {
		t.Fatalf("after removing stale: code=%d out=%q", code, out)
	}
}

func TestCommentReviewSortBookmarks(t *testing.T) {
	r := newReviewRepo(t)
	seedBookmark(t, r, "a.txt", "n:2")
	seedBookmark(t, r, "a.txt", "n:1")
	seedBookmark(t, r, "b.txt", "n:1")
	code, out, errs := r.run(t, "", "review", "--sort", "bookmarks", "--json")
	if code != 0 {
		t.Fatalf("review sort bookmarks: code=%d stderr=%q", code, errs)
	}
	var res reviewResult
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("review json invalid: %v\n%s", err, out)
	}
	paths := make([]string, len(res.Files))
	for i, f := range res.Files {
		paths[i] = f.Path
	}
	if strings.Join(paths, ",") != "a.txt,b.txt,pkg/x_test.go" {
		t.Fatalf("sort bookmarks order = %v", paths)
	}
	code, out, _ = r.run(t, "", "review", "--sort", "bookmarks", "--reverse", "--json")
	var rev reviewResult
	if err := json.Unmarshal([]byte(out), &rev); err != nil || code != 0 {
		t.Fatalf("reverse: code=%d err=%v", code, err)
	}
	if rev.Files[0].Path != "pkg/x_test.go" || rev.Files[1].Path != "b.txt" || rev.Files[2].Path != "a.txt" {
		t.Fatalf("sort bookmarks reverse = %+v", rev.Files)
	}
}

func TestCommentReviewBookmarksReadOnly(t *testing.T) {
	r := newReviewRepo(t)
	home := t.TempDir()
	t.Setenv("DIFFWALK_HOME", home)
	code, out, errs := r.run(t, "", "review", "--json")
	if code != 0 {
		t.Fatalf("review no store: code=%d stderr=%q", code, errs)
	}
	var res reviewResult
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("json: %v", err)
	}
	if res.Bookmarks.Total != 0 || res.Bookmarks.Files != 0 || res.Bookmarks.Stale != 0 {
		t.Fatalf("empty bookmarks = %+v", res.Bookmarks)
	}
	if _, err := os.Stat(filepath.Join(home, "diffwalk.db")); err == nil {
		t.Fatal("review created the database")
	}
	code, out, _ = r.run(t, "", "review", "--check")
	if code != 1 || !strings.Contains(out, "check   : pending (3 unreviewed, 0 open, 0 outdated)") {
		t.Fatalf("check text with zero stale: code=%d out=%q", code, out)
	}
}

// TestCommentReviewWhitespaceHiddenBookmarks guards bookmarks on files hidden
// by --ignore-whitespace: still counted in total, not in files, and pending
// for --check.
func TestCommentReviewWhitespaceHiddenBookmarks(t *testing.T) {
	r := newReviewRepo(t)
	// Commit the whitespace-only edit in a second worktree whose HEAD is
	// master, so the derived range treats a.txt as unchanged except for
	// whitespace (hidden by --ignore-whitespace).
	wtDir := filepath.Join(t.TempDir(), "wt")
	gitRun(t, r.dir, "worktree", "add", "-q", "-b", "ws-line", wtDir, "master")
	orig, err := os.ReadFile(filepath.Join(wtDir, "a.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(wtDir, "a.txt"), []byte(strings.ReplaceAll(string(orig), "two\n", "two   \n")), 0o644); err != nil {
		t.Fatal(err)
	}
	gitRun(t, wtDir, "add", "-A")
	gitRun(t, wtDir, "commit", "-qm", "ws only")
	// Point the bookmark at a.txt on this worktree's scope.
	r.dir = wtDir
	if code, _, errs := runMark(t, r.dir, "add", "--all"); code != 0 {
		t.Fatalf("mark add --all: code=%d stderr=%q", code, errs)
	}
	seedBookmark(t, r, "a.txt", "n:2")
	code, out, errs := r.run(t, "", "review", "--ignore-whitespace", "--json")
	if code != 0 {
		t.Fatalf("review --ignore-whitespace: code=%d stderr=%q", code, errs)
	}
	var res reviewResult
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("json: %v", err)
	}
	if res.Bookmarks.Total != 1 || res.Bookmarks.Files != 0 || res.Bookmarks.Stale != 1 {
		t.Fatalf("hidden ws bookmarks = %+v files=%+v", res.Bookmarks, res.Files)
	}
	code, out, _ = r.run(t, "", "review", "--ignore-whitespace", "--check")
	if code != 1 || !strings.Contains(out, "1 stale bookmarks") {
		t.Fatalf("ws check: code=%d out=%q", code, out)
	}
	code, out, errs = r.run(t, "", "review", "--json")
	if code != 0 {
		t.Fatalf("review plain: code=%d stderr=%q", code, errs)
	}
	res = reviewResult{}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("json: %v", err)
	}
	if res.Bookmarks.Total != 1 || res.Bookmarks.Files != 1 || res.Bookmarks.Stale != 0 {
		t.Fatalf("plain bookmarks = %+v", res.Bookmarks)
	}
}
