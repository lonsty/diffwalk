package ui

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/lonsty/diffwalk/internal/git"
)

func setupStoreRepo(t *testing.T) (*git.Repository, string) {
	t.Helper()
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
	run("init", "-q")
	write := func(name, body string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("a.txt", "one\n")
	write("b.txt", "two\n")
	run("add", "-A")
	run("commit", "-qm", "one")
	return git.Open(dir), dir
}

func TestReviewStoreSaveLoad(t *testing.T) {
	repo, dir := setupStoreRepo(t)
	src, dst := git.Ref{Branch: "HEAD"}, git.Ref{}
	paths := []string{"a.txt", "b.txt"}

	s := NewReviewStore(repo)
	s.Save(repo, git.CompareTwoDot, src, dst, map[string]bool{"a.txt": true}, paths)

	// A fresh store simulates a restart.
	s2 := NewReviewStore(repo)
	got := s2.Load(repo, git.CompareTwoDot, src, dst, paths)
	if !got["a.txt"] || got["b.txt"] {
		t.Fatalf("restored = %v, want only a.txt", got)
	}

	// State lives under the git dir, not the work tree.
	if _, err := os.Stat(filepath.Join(dir, ".git", "diffwalk", "state.json")); err != nil {
		t.Fatalf("state file not in .git: %v", err)
	}
}

func TestReviewStoreFingerprintInvalidates(t *testing.T) {
	repo, dir := setupStoreRepo(t)
	src, dst := git.Ref{Branch: "HEAD"}, git.Ref{}
	paths := []string{"a.txt"}

	s := NewReviewStore(repo)
	s.Save(repo, git.CompareTwoDot, src, dst, map[string]bool{"a.txt": true}, paths)

	// Modify the working-tree file; the target fingerprint changes.
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("changed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s2 := NewReviewStore(repo)
	if got := s2.Load(repo, git.CompareTwoDot, src, dst, paths); got["a.txt"] {
		t.Fatalf("stale mark survived content change")
	}
}

func TestReviewStoreRangeIsolation(t *testing.T) {
	repo, _ := setupStoreRepo(t)
	paths := []string{"a.txt"}
	s := NewReviewStore(repo)
	s.Save(repo, git.CompareTwoDot, git.Ref{Branch: "HEAD"}, git.Ref{}, map[string]bool{"a.txt": true}, paths)

	got := s.Load(repo, git.CompareTwoDot, git.Ref{Branch: "HEAD~1"}, git.Ref{}, paths)
	if got["a.txt"] {
		t.Fatalf("marks leaked across ranges")
	}
}

func TestReviewStoreReadOnlyDirDoesNotPanic(t *testing.T) {
	repo, dir := setupStoreRepo(t)
	// Make the git dir read-only so MkdirAll/WriteFile fail.
	if err := os.Chmod(filepath.Join(dir, ".git"), 0o555); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(filepath.Join(dir, ".git"), 0o755)
	s := NewReviewStore(repo)
	s.Save(repo, git.CompareTwoDot, git.Ref{Branch: "HEAD"}, git.Ref{}, map[string]bool{"a.txt": true}, []string{"a.txt"})
	// Saving and loading comments on a read-only git dir must not panic.
	comments := map[string]map[string]Comment{"a.txt": {"n:1": {New: 1, Quote: "one", Text: "note"}}}
	s.SaveComments(repo, git.CompareTwoDot, git.Ref{Branch: "HEAD"}, git.Ref{}, comments)
	if got := s.LoadComments(repo, git.CompareTwoDot, git.Ref{Branch: "HEAD"}, git.Ref{}); got["a.txt"]["n:1"].Text != "note" {
		t.Fatalf("in-memory comments lost on read-only dir: %+v", got)
	}
}

func TestReviewStoreCommentsCoexistAndIsolate(t *testing.T) {
	repo, _ := setupStoreRepo(t)
	src, dst := git.Ref{Branch: "HEAD"}, git.Ref{}
	paths := []string{"a.txt", "b.txt"}
	s := NewReviewStore(repo)

	comments := map[string]map[string]Comment{
		"a.txt": {"n:1": {Old: 0, New: 1, Quote: "one", Text: "multi\nline"}},
	}
	// Save comments first, then review marks: both survive each other.
	s.SaveComments(repo, git.CompareTwoDot, src, dst, comments)
	s.Save(repo, git.CompareTwoDot, src, dst, map[string]bool{"b.txt": true}, paths)

	s2 := NewReviewStore(repo)
	if got := s2.Load(repo, git.CompareTwoDot, src, dst, paths); !got["b.txt"] || got["a.txt"] {
		t.Fatalf("marks lost after comment save: %v", got)
	}
	gotC := s2.LoadComments(repo, git.CompareTwoDot, src, dst)
	if gotC["a.txt"]["n:1"].Text != "multi\nline" {
		t.Fatalf("comments lost after mark save: %+v", gotC)
	}

	// Save marks again after comments: comments remain.
	s2.Save(repo, git.CompareTwoDot, src, dst, map[string]bool{"a.txt": true}, paths)
	s3 := NewReviewStore(repo)
	if got := s3.LoadComments(repo, git.CompareTwoDot, src, dst); got["a.txt"]["n:1"].Quote != "one" {
		t.Fatalf("comments lost after second mark save: %+v", got)
	}

	// Three-dot mode has its own comment map.
	if got := s3.LoadComments(repo, git.CompareThreeDot, src, dst); len(got) != 0 {
		t.Fatalf("two-dot comments leaked into three-dot: %+v", got)
	}
	s3.SaveComments(repo, git.CompareThreeDot, src, dst, map[string]map[string]Comment{
		"a.txt": {"n:1": {New: 1, Text: "three-dot only"}},
	})
	s4 := NewReviewStore(repo)
	if got := s4.LoadComments(repo, git.CompareTwoDot, src, dst); got["a.txt"]["n:1"].Text != "multi\nline" {
		t.Fatalf("two-dot comments changed by three-dot save: %+v", got)
	}
	if got := s4.LoadComments(repo, git.CompareThreeDot, src, dst); got["a.txt"]["n:1"].Text != "three-dot only" {
		t.Fatalf("three-dot comments not restored: %+v", got)
	}

	// Clearing a range's comments removes the range key from the file.
	s4.SaveComments(repo, git.CompareThreeDot, src, dst, map[string]map[string]Comment{})
	s5 := NewReviewStore(repo)
	if got := s5.LoadComments(repo, git.CompareThreeDot, src, dst); len(got) != 0 {
		t.Fatalf("cleared comments still present: %+v", got)
	}
}
