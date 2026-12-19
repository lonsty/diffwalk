package ui

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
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

// keyFor resolves the storage key for a comparison, using the repository's
// checked-out branch for working-tree targets.
func keyFor(repo *git.Repository, mode git.CompareMode, src, dst git.Ref) string {
	head := ""
	if repo != nil {
		head = repo.HeadBranchName()
	}
	k, _ := reviewIdentity(repo, mode, src, dst, head)
	return k
}

func TestReviewStoreSaveLoad(t *testing.T) {
	repo, dir := setupStoreRepo(t)
	src, dst := git.Ref{Branch: "HEAD"}, git.Ref{}
	paths := []string{"a.txt", "b.txt"}

	s := NewReviewStore(repo)
	s.Save(keyFor(repo, git.CompareTwoDot, src, dst), "", map[string]bool{"a.txt": true}, paths, fingerprintsFor(repo, src, dst, paths))

	// A fresh store simulates a restart.
	s2 := NewReviewStore(repo)
	got := s2.Load(keyFor(repo, git.CompareTwoDot, src, dst), paths, fingerprintsFor(repo, src, dst, paths))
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
	s.Save(keyFor(repo, git.CompareTwoDot, src, dst), "", map[string]bool{"a.txt": true}, paths, fingerprintsFor(repo, src, dst, paths))

	// Modify the working-tree file; the target fingerprint changes.
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("changed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s2 := NewReviewStore(repo)
	if got := s2.Load(keyFor(repo, git.CompareTwoDot, src, dst), paths, fingerprintsFor(repo, src, dst, paths)); got["a.txt"] {
		t.Fatalf("stale mark survived content change")
	}
}

func TestReviewStoreRangeIsolation(t *testing.T) {
	repo, _ := setupStoreRepo(t)
	paths := []string{"a.txt"}
	s := NewReviewStore(repo)
	s.Save(keyFor(repo, git.CompareTwoDot, git.Ref{Branch: "HEAD"}, git.Ref{}), "", map[string]bool{"a.txt": true}, paths, fingerprintsFor(repo, git.Ref{Branch: "HEAD"}, git.Ref{}, paths))

	got := s.Load(keyFor(repo, git.CompareTwoDot, git.Ref{Branch: "HEAD~1"}, git.Ref{}), paths, fingerprintsFor(repo, git.Ref{Branch: "HEAD~1"}, git.Ref{}, paths))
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
	s.Save(keyFor(repo, git.CompareTwoDot, git.Ref{Branch: "HEAD"}, git.Ref{}), "", map[string]bool{"a.txt": true}, []string{"a.txt"}, fingerprintsFor(repo, git.Ref{Branch: "HEAD"}, git.Ref{}, []string{"a.txt"}))
	// Saving and loading comments on a read-only git dir must not panic.
	comments := map[string]map[string]Comment{"a.txt": {"c1": {ID: "c1", New: 1, Quote: "one", Text: "note"}}}
	s.SaveComments(repo, keyFor(repo, git.CompareTwoDot, git.Ref{Branch: "HEAD"}, git.Ref{}), "", comments)
	if got := s.LoadComments(repo, keyFor(repo, git.CompareTwoDot, git.Ref{Branch: "HEAD"}, git.Ref{})); got["a.txt"]["c1"].Text != "note" {
		t.Fatalf("in-memory comments lost on read-only dir: %+v", got)
	}
}

func TestReviewStoreCommentsCoexistAndIsolate(t *testing.T) {
	repo, _ := setupStoreRepo(t)
	src, dst := git.Ref{Branch: "HEAD"}, git.Ref{}
	paths := []string{"a.txt", "b.txt"}
	s := NewReviewStore(repo)

	comments := map[string]map[string]Comment{
		"a.txt": {"c1": {ID: "c1", Old: 0, New: 1, Quote: "one", Text: "multi\nline"}},
	}
	// Save comments first, then review marks: both survive each other.
	s.SaveComments(repo, keyFor(repo, git.CompareTwoDot, src, dst), "", comments)
	s.Save(keyFor(repo, git.CompareTwoDot, src, dst), "", map[string]bool{"b.txt": true}, paths, fingerprintsFor(repo, src, dst, paths))

	s2 := NewReviewStore(repo)
	if got := s2.Load(keyFor(repo, git.CompareTwoDot, src, dst), paths, fingerprintsFor(repo, src, dst, paths)); !got["b.txt"] || got["a.txt"] {
		t.Fatalf("marks lost after comment save: %v", got)
	}
	gotC := s2.LoadComments(repo, keyFor(repo, git.CompareTwoDot, src, dst))
	if gotC["a.txt"]["c1"].Text != "multi\nline" {
		t.Fatalf("comments lost after mark save: %+v", gotC)
	}

	// Save marks again after comments: comments remain.
	s2.Save(keyFor(repo, git.CompareTwoDot, src, dst), "", map[string]bool{"a.txt": true}, paths, fingerprintsFor(repo, src, dst, paths))
	s3 := NewReviewStore(repo)
	if got := s3.LoadComments(repo, keyFor(repo, git.CompareTwoDot, src, dst)); got["a.txt"]["c1"].Quote != "one" {
		t.Fatalf("comments lost after second mark save: %+v", got)
	}

	// Three-dot mode has its own comment map.
	if got := s3.LoadComments(repo, keyFor(repo, git.CompareThreeDot, src, dst)); len(got) != 0 {
		t.Fatalf("two-dot comments leaked into three-dot: %+v", got)
	}
	s3.SaveComments(repo, keyFor(repo, git.CompareThreeDot, src, dst), "", map[string]map[string]Comment{
		"a.txt": {"c2": {ID: "c2", New: 1, Text: "three-dot only"}},
	})
	s4 := NewReviewStore(repo)
	if got := s4.LoadComments(repo, keyFor(repo, git.CompareTwoDot, src, dst)); got["a.txt"]["c1"].Text != "multi\nline" {
		t.Fatalf("two-dot comments changed by three-dot save: %+v", got)
	}
	if got := s4.LoadComments(repo, keyFor(repo, git.CompareThreeDot, src, dst)); got["a.txt"]["c2"].Text != "three-dot only" {
		t.Fatalf("three-dot comments not restored: %+v", got)
	}

	// Clearing a range's comments removes the range key from the file.
	s4.SaveComments(repo, keyFor(repo, git.CompareThreeDot, src, dst), "", map[string]map[string]Comment{})
	s5 := NewReviewStore(repo)
	if got := s5.LoadComments(repo, keyFor(repo, git.CompareThreeDot, src, dst)); len(got) != 0 {
		t.Fatalf("cleared comments still present: %+v", got)
	}
}

// TestReviewStoreRenamedFileFingerprint verifies a renamed file is keyed by
// its new path and the source side is "missing" there, matching the
// per-file fingerprint semantics the batch path replaced.
func TestReviewStoreRenamedFileFingerprint(t *testing.T) {
	repo, dir := setupStoreRepo(t)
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
	run("mv", "a.txt", "renamed.txt")
	run("commit", "-qm", "rename")
	repo = git.Open(dir)
	src, dst := git.Ref{Branch: "HEAD~1"}, git.Ref{Branch: "HEAD"}
	paths := []string{"renamed.txt"}
	s := NewReviewStore(repo)
	fps := fingerprintsFor(repo, src, dst, paths)
	if want := "missing:" + repo.Fingerprint("HEAD", "renamed.txt"); fps["renamed.txt"] != want {
		t.Fatalf("fingerprint = %q, want %q", fps["renamed.txt"], want)
	}
	s.Save(keyFor(repo, git.CompareTwoDot, src, dst), "", map[string]bool{"renamed.txt": true}, paths, fps)
	if got := NewReviewStore(repo).Load(keyFor(repo, git.CompareTwoDot, src, dst), paths, fps); !got["renamed.txt"] {
		t.Fatalf("renamed mark not restored: %v", got)
	}
	// Changing the file contents invalidates the mark on the next load.
	if err := os.WriteFile(filepath.Join(dir, "renamed.txt"), []byte("edited\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := NewReviewStore(repo).Load(keyFor(repo, git.CompareTwoDot, src, git.Ref{}), paths, fingerprintsFor(repo, src, git.Ref{}, paths)); got["renamed.txt"] {
		t.Fatalf("mark survived content change: %v", got)
	}
}

func TestReviewIdentityMRKeys(t *testing.T) {
	repo, _ := setupStoreRepo(t)
	head := repo.HeadBranchName()
	src := git.Ref{Branch: "origin/master"}
	// Working-tree target on the checked-out feature branch and a branch-ref
	// target for the same feature share one MR key.
	wtKey, mrWT := reviewIdentity(repo, git.CompareTwoDot, src, git.Ref{}, "feature/x")
	branchKey, mrBranch := reviewIdentity(repo, git.CompareTwoDot, src, git.Ref{Branch: "feature/x"}, head)
	if !mrWT || !mrBranch {
		t.Fatalf("expected MR identities: wt=%v branch=%v", mrWT, mrBranch)
	}
	if wtKey != branchKey || wtKey != "origin/master...feature/x" {
		t.Fatalf("MR key mismatch: wt=%q branch=%q", wtKey, branchKey)
	}
	// Another feature branch gets a different MR key.
	otherKey, _ := reviewIdentity(repo, git.CompareTwoDot, src, git.Ref{}, "feature/y")
	if otherKey == wtKey {
		t.Fatalf("different feature branches share key %q", wtKey)
	}
	// Compare mode stays part of the MR identity.
	threeKey, _ := reviewIdentity(repo, git.CompareThreeDot, src, git.Ref{}, "feature/x")
	if threeKey == wtKey || threeKey != "3dot:origin/master...feature/x" {
		t.Fatalf("three-dot MR key = %q, want prefixed distinct key", threeKey)
	}
	// A pinned source commit is not an MR.
	pinned := git.Ref{Branch: "origin/master", Commit: "0123456789abcdef0123456789abcdef01234567"}
	key, mr := reviewIdentity(repo, git.CompareTwoDot, pinned, git.Ref{}, "feature/x")
	if mr {
		t.Fatalf("pinned source should use a range key, got MR key %q", key)
	}
	if strings.Contains(key, "...") || !strings.HasPrefix(key, pinned.Commit+"..") {
		t.Fatalf("pinned range key = %q", key)
	}
	// Detached HEAD working tree is not an MR.
	key, mr = reviewIdentity(repo, git.CompareTwoDot, src, git.Ref{}, "")
	if mr || !strings.HasPrefix(key, "origin/master..") || !strings.Contains(key, "wt@") {
		t.Fatalf("detached range key = %q mr=%v", key, mr)
	}
}

func TestReviewStoreMRCoexist(t *testing.T) {
	repo, _ := setupStoreRepo(t)
	paths := []string{"a.txt"}
	mrA := "origin/master...feature/x"
	mrB := "origin/master...feature/y"
	s := NewReviewStore(repo)
	fps := fingerprintsFor(repo, git.Ref{Branch: "HEAD"}, git.Ref{}, paths)
	s.SaveComments(repo, mrA, "baseA", map[string]map[string]Comment{
		"a.txt": {"c1": {ID: "c1", New: 1, Quote: "one", Text: "from x"}},
	})
	s.Save(mrA, "baseA", map[string]bool{"a.txt": true}, paths, fps)
	s.SaveComments(repo, mrB, "baseB", map[string]map[string]Comment{
		"a.txt": {"c2": {ID: "c2", New: 1, Quote: "one", Text: "from y"}},
	})

	s2 := NewReviewStore(repo)
	if got := s2.LoadComments(repo, mrA); got["a.txt"]["c1"].Text != "from x" {
		t.Fatalf("MR A comments lost: %+v", got)
	}
	if got := s2.LoadComments(repo, mrB); got["a.txt"]["c2"].Text != "from y" {
		t.Fatalf("MR B comments lost: %+v", got)
	}
	if got := s2.Load(mrA, paths, fps); !got["a.txt"] {
		t.Fatalf("MR A marks lost: %v", got)
	}
	if got := s2.Load(mrB, paths, fps); got["a.txt"] {
		t.Fatalf("MR A marks leaked into MR B: %v", got)
	}
	if s2.MetaBase(mrA) != "baseA" || s2.MetaBase(mrB) != "baseB" {
		t.Fatalf("baseline commits = %q/%q, want baseA/baseB", s2.MetaBase(mrA), s2.MetaBase(mrB))
	}
}

func TestReviewStoreBaselineCommitPersistsAndRecords(t *testing.T) {
	repo, _ := setupStoreRepo(t)
	key := "origin/master...feature/x"
	s := NewReviewStore(repo)
	if s.MetaBase(key) != "" {
		t.Fatalf("fresh entry base = %q, want empty", s.MetaBase(key))
	}
	s.RecordBase(key, "commitA")
	s2 := NewReviewStore(repo)
	if got := s2.MetaBase(key); got != "commitA" {
		t.Fatalf("persisted base = %q, want commitA", got)
	}
	// Recording the same commit does not change it; a new commit updates it.
	s2.RecordBase(key, "commitA")
	if got := NewReviewStore(repo).MetaBase(key); got != "commitA" {
		t.Fatalf("base changed unexpectedly: %q", got)
	}
	s2.RecordBase(key, "commitB")
	if got := NewReviewStore(repo).MetaBase(key); got != "commitB" {
		t.Fatalf("updated base = %q, want commitB", got)
	}
}
