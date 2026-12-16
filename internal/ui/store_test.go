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
}
