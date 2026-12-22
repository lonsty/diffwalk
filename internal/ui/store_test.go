package ui

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/comment"
	"github.com/lonsty/diffwalk/internal/git"
	"github.com/lonsty/diffwalk/internal/store"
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
// checked-out branch for working-tree heads.
func keyFor(repo *git.Repository, mode git.CompareMode, src, dst git.Ref) string {
	head := ""
	if repo != nil {
		head = repo.HeadBranchName()
	}
	k, _ := reviewIdentity(repo, mode, src, dst, head)
	return k
}

func humanActor() store.Actor { return store.Actor{Name: "ann", Source: comment.SourceHuman} }

func TestReviewStoreSaveLoad(t *testing.T) {
	repo, _ := setupStoreRepo(t)
	src, dst := git.Ref{Branch: "HEAD"}, git.Ref{}
	paths := []string{"a.txt", "b.txt"}

	s := NewReviewStore(repo)
	s.SaveMarks(keyFor(repo, git.CompareTwoDot, src, dst), "", git.CompareTwoDot, "", map[string]bool{"a.txt": true}, nil, paths, fingerprintsFor(repo, src, dst, paths))

	// A fresh store simulates a restart.
	s2 := NewReviewStore(repo)
	got := s2.Load(keyFor(repo, git.CompareTwoDot, src, dst), paths, fingerprintsFor(repo, src, dst, paths))
	if !got["a.txt"] || got["b.txt"] {
		t.Fatalf("restored = %v, want only a.txt", got)
	}
}

func TestReviewStoreFingerprintInvalidates(t *testing.T) {
	repo, dir := setupStoreRepo(t)
	src, dst := git.Ref{Branch: "HEAD"}, git.Ref{}
	paths := []string{"a.txt"}

	s := NewReviewStore(repo)
	s.SaveMarks(keyFor(repo, git.CompareTwoDot, src, dst), "", git.CompareTwoDot, "", map[string]bool{"a.txt": true}, nil, paths, fingerprintsFor(repo, src, dst, paths))

	// Modify the working-tree file; the head fingerprint changes.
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
	s.SaveMarks(keyFor(repo, git.CompareTwoDot, git.Ref{Branch: "HEAD"}, git.Ref{}), "", git.CompareTwoDot, "", map[string]bool{"a.txt": true}, nil, paths, fingerprintsFor(repo, git.Ref{Branch: "HEAD"}, git.Ref{}, paths))

	got := s.Load(keyFor(repo, git.CompareTwoDot, git.Ref{Branch: "HEAD~1"}, git.Ref{}), paths, fingerprintsFor(repo, git.Ref{Branch: "HEAD~1"}, git.Ref{}, paths))
	if got["a.txt"] {
		t.Fatalf("marks leaked across ranges")
	}
}

func TestReviewStoreCommentsCoexistAndIsolate(t *testing.T) {
	repo, _ := setupStoreRepo(t)
	src, dst := git.Ref{Branch: "HEAD"}, git.Ref{}
	paths := []string{"a.txt", "b.txt"}
	key2 := keyFor(repo, git.CompareTwoDot, src, dst)
	s := NewReviewStore(repo)

	c, err := s.CreateComment(store.NewComment{Scope: key2, Path: "a.txt", New: 1, Quote: "one", Blob: "blob", Body: "multi\nline"}, humanActor())
	if err != nil {
		t.Fatal(err)
	}
	// Save marks after comments: both survive each other.
	s.SaveMarks(key2, "", git.CompareTwoDot, "", map[string]bool{"b.txt": true}, nil, paths, fingerprintsFor(repo, src, dst, paths))

	s2 := NewReviewStore(repo)
	if got := s2.Load(key2, paths, fingerprintsFor(repo, src, dst, paths)); !got["b.txt"] || got["a.txt"] {
		t.Fatalf("marks lost after comment save: %v", got)
	}
	gotC := s2.LoadComments(key2)
	if gotC["a.txt"][c.ID].RootText() != "multi\nline" {
		t.Fatalf("comments lost after mark save: %+v", gotC)
	}

	// Save marks again after comments: comments remain.
	s2.SaveMarks(key2, "", git.CompareTwoDot, "", map[string]bool{"a.txt": true}, nil, paths, fingerprintsFor(repo, src, dst, paths))
	s3 := NewReviewStore(repo)
	if got := s3.LoadComments(key2); got["a.txt"][c.ID].Quote != "one" {
		t.Fatalf("comments lost after second mark save: %+v", got)
	}

	// Three-dot mode has its own comment map.
	key3 := keyFor(repo, git.CompareThreeDot, src, dst)
	if got := s3.LoadComments(key3); len(got) != 0 {
		t.Fatalf("two-dot comments leaked into three-dot: %+v", got)
	}
	c3, err := s3.CreateComment(store.NewComment{Scope: key3, Path: "a.txt", New: 1, Quote: "one", Blob: "blob", Body: "three-dot only"}, humanActor())
	if err != nil {
		t.Fatal(err)
	}
	s4 := NewReviewStore(repo)
	if got := s4.LoadComments(key2); got["a.txt"][c.ID].RootText() != "multi\nline" {
		t.Fatalf("two-dot comments changed by three-dot save: %+v", got)
	}
	if got := s4.LoadComments(key3); got["a.txt"][c3.ID].RootText() != "three-dot only" {
		t.Fatalf("three-dot comments not restored: %+v", got)
	}
}

// TestReviewStoreRenamedFileFingerprint verifies a renamed file is keyed by
// its new path and the base side is "missing" there, matching the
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
	s.SaveMarks(keyFor(repo, git.CompareTwoDot, src, dst), "", git.CompareTwoDot, "", map[string]bool{"renamed.txt": true}, nil, paths, fps)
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
	// Working-tree head on the checked-out feature branch and a branch-ref
	// head for the same feature share one MR key.
	wtKey, mrWT := reviewIdentity(repo, git.CompareTwoDot, src, git.Ref{}, "feature/x")
	branchKey, mrBranch := reviewIdentity(repo, git.CompareTwoDot, src, git.Ref{Branch: "feature/x"}, head)
	if !mrWT || !mrBranch {
		t.Fatalf("expected MR identities: wt=%v branch=%v", mrWT, mrBranch)
	}
	if wtKey != branchKey || wtKey != "origin/master...feature/x" {
		t.Fatalf("MR key mismatch: wt=%q branch=%q", wtKey, branchKey)
	}
	otherKey, _ := reviewIdentity(repo, git.CompareTwoDot, src, git.Ref{}, "feature/y")
	if otherKey == wtKey {
		t.Fatalf("different feature branches share key %q", wtKey)
	}
	threeKey, _ := reviewIdentity(repo, git.CompareThreeDot, src, git.Ref{}, "feature/x")
	if threeKey == wtKey || threeKey != "3dot:origin/master...feature/x" {
		t.Fatalf("three-dot MR key = %q, want prefixed distinct key", threeKey)
	}
	// A pinned commit on a branch still belongs to that branch's MR: choosing
	// a historical commit in the picker or a HEAD~n quick pick must not split
	// the comment set on every commit.
	pinnedBase := git.Ref{Branch: "origin/master", Commit: "0123456789abcdef0123456789abcdef01234567"}
	key, mr := reviewIdentity(repo, git.CompareTwoDot, pinnedBase, git.Ref{}, "feature/x")
	if !mr || key != "origin/master...feature/x" {
		t.Fatalf("pinned base identity = %q mr=%v, want MR key", key, mr)
	}
	key, mr = reviewIdentity(repo, git.CompareTwoDot, src, git.Ref{Branch: "feature/x", Commit: "1111111111111111111111111111111111111111"}, head)
	if !mr || key != "origin/master...feature/x" {
		t.Fatalf("pinned head identity = %q mr=%v, want MR key", key, mr)
	}
	key, mr = reviewIdentity(repo, git.CompareTwoDot, pinnedBase, git.Ref{Branch: "feature/x", Commit: "1111111111111111111111111111111111111111"}, head)
	if !mr || key != "origin/master...feature/x" {
		t.Fatalf("both pinned identity = %q mr=%v, want MR key", key, mr)
	}
	// Only comparisons without a branch on both ends fall back to a range key:
	// detached working tree, or a commit-only base (CLI --base <hash>).
	key, mr = reviewIdentity(repo, git.CompareTwoDot, src, git.Ref{}, "")
	if mr || !strings.HasPrefix(key, "origin/master..") || !strings.HasSuffix(key, "..WT") {
		t.Fatalf("detached range key = %q mr=%v", key, mr)
	}
	pureCommit := git.Ref{Commit: "0123456789abcdef0123456789abcdef01234567"}
	key, mr = reviewIdentity(repo, git.CompareTwoDot, pureCommit, git.Ref{}, "feature/x")
	if mr || !strings.HasPrefix(key, pureCommit.Commit+"..") || !strings.HasSuffix(key, "..WT") {
		t.Fatalf("commit-base range key = %q mr=%v", key, mr)
	}
	// Two ends naming the same branch are a commit range, not an MR.
	sameBase := git.Ref{Branch: "feature/x"}
	key, mr = reviewIdentity(repo, git.CompareTwoDot, sameBase, git.Ref{Branch: "feature/x"}, head)
	if mr || !strings.Contains(key, "..") || strings.Contains(key, "...") {
		t.Fatalf("same-branch range key = %q mr=%v", key, mr)
	}
	// Last-n quick picks compare two commits of the same branch (HEAD~n on
	// the checked-out branch to that branch); a pinned same-branch range must
	// stay a commit range so different n do not collapse into one MR.
	lastNBase := git.Ref{Branch: "feature/x", Commit: "2222222222222222222222222222222222222222"}
	key, mr = reviewIdentity(repo, git.CompareTwoDot, lastNBase, git.Ref{Branch: "feature/x"}, head)
	if mr || !strings.HasPrefix(key, lastNBase.Commit+"..") {
		t.Fatalf("same-branch pinned range key = %q mr=%v", key, mr)
	}
}

func TestReviewStoreMRCoexist(t *testing.T) {
	repo, _ := setupStoreRepo(t)
	paths := []string{"a.txt"}
	mrA := "origin/master...feature/x"
	mrB := "origin/master...feature/y"
	s := NewReviewStore(repo)
	fps := fingerprintsFor(repo, git.Ref{Branch: "HEAD"}, git.Ref{}, paths)
	ca, err := s.CreateComment(store.NewComment{Scope: mrA, Base: "baseA", Path: "a.txt", New: 1, Quote: "one", Body: "from x"}, humanActor())
	if err != nil {
		t.Fatal(err)
	}
	s.SaveMarks(mrA, "baseA", git.CompareTwoDot, "", map[string]bool{"a.txt": true}, nil, paths, fps)
	cb, err := s.CreateComment(store.NewComment{Scope: mrB, Base: "baseB", Path: "a.txt", New: 1, Quote: "one", Body: "from y"}, humanActor())
	if err != nil {
		t.Fatal(err)
	}

	s2 := NewReviewStore(repo)
	if got := s2.LoadComments(mrA); got["a.txt"][ca.ID].RootText() != "from x" {
		t.Fatalf("MR A comments lost: %+v", got)
	}
	if got := s2.LoadComments(mrB); got["a.txt"][cb.ID].RootText() != "from y" {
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
	s2.RecordBase(key, "commitA")
	if got := NewReviewStore(repo).MetaBase(key); got != "commitA" {
		t.Fatalf("base changed unexpectedly: %q", got)
	}
	s2.RecordBase(key, "commitB")
	if got := NewReviewStore(repo).MetaBase(key); got != "commitB" {
		t.Fatalf("updated base = %q, want commitB", got)
	}
}

func TestReviewStoreUnavailableKeepsSessionUsable(t *testing.T) {
	repo, _ := setupStoreRepo(t)
	s := NewReviewStore(repo)
	if err := s.Err(); err != nil {
		t.Fatalf("store open: %v", err)
	}
	// Unwritable data directory: NewReviewStore reports the error and every
	// operation is a no-op instead of panicking.
	blocker := filepath.Join(t.TempDir(), "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DIFFWALK_HOME", filepath.Join(blocker, "sub"))
	bad := NewReviewStore(repo)
	if bad.Err() == nil {
		t.Fatal("expected store open error")
	}
	bad.SaveMarks("b", "b", git.CompareTwoDot, "", map[string]bool{"a.txt": true}, nil, []string{"a.txt"}, map[string]string{"a.txt": "fp"})
	if got := bad.Load("b", []string{"a.txt"}, map[string]string{"a.txt": "fp"}); len(got) != 0 {
		t.Fatalf("load on unavailable store = %v", got)
	}
	if _, err := bad.CreateComment(store.NewComment{Scope: "b", Path: "a.txt", New: 1, Body: "x"}, humanActor()); err == nil {
		t.Fatal("expected create on unavailable store to fail")
	}
}
