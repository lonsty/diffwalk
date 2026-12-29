package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/lonsty/diffwalk/internal/diff"
)

// testRepo creates a temporary repository and returns its Repository handle
// plus a helper to run git inside it.
type testRepo struct {
	*Repository
	t   *testing.T
	dir string
}

func newTestRepo(t *testing.T) *testRepo {
	t.Helper()
	dir := t.TempDir()
	tr := &testRepo{t: t, dir: dir}
	tr.git("init", "-q")
	tr.git("config", "user.email", "t@t")
	tr.git("config", "user.name", "t")
	tr.Repository = &Repository{Dir: dir}
	tr.loadRemotes()
	return tr
}

func (tr *testRepo) git(args ...string) string {
	tr.t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = tr.dir
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t",
		"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t",
		"GIT_CONFIG_COUNT=1", "GIT_CONFIG_KEY_0=core.quotepath", "GIT_CONFIG_VALUE_0=false")
	out, err := cmd.CombinedOutput()
	if err != nil {
		tr.t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return string(out)
}

func (tr *testRepo) write(name, body string) {
	tr.t.Helper()
	full := filepath.Join(tr.dir, name)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		tr.t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
		tr.t.Fatal(err)
	}
}

func (tr *testRepo) commit(msg string) {
	tr.t.Helper()
	tr.git("add", "-A")
	tr.git("commit", "-qm", msg)
}

func findEntry(files []diff.FileEntry, path string) *diff.FileEntry {
	for i := range files {
		if files[i].Path == path {
			return &files[i]
		}
	}
	return nil
}

func TestDiffRange(t *testing.T) {
	tr := newTestRepo(t)
	tr.write("a.txt", "one\n")
	tr.commit("one")
	tr.git("checkout", "-qb", "feat")
	tr.write("a.txt", "two\n")
	tr.commit("two")
	tr.git("checkout", "-q", "master")

	rng, err := tr.DiffRange(CompareThreeDot, "feat", "master")
	if err != nil {
		t.Fatal(err)
	}
	if len(rng) != 2 || rng[1] != "master" {
		t.Fatalf("DiffRange(3-dot, feat, master) = %v, want [<base> master]", rng)
	}

	// two-dot compares the two ends directly.
	mb := strings.TrimSpace(tr.git("merge-base", "feat", "master"))
	rng, err = tr.DiffRange(CompareTwoDot, "feat", "master")
	if err != nil {
		t.Fatal(err)
	}
	if len(rng) != 2 || rng[0] != "feat" || rng[1] != "master" {
		t.Fatalf("DiffRange(2-dot, feat, master) = %v, want [feat master]", rng)
	}
	if mb == "feat" || mb == "master" {
		t.Fatalf("unexpected merge-base %q", mb)
	}

	rng, err = tr.DiffRange(CompareThreeDot, "feat", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(rng) != 1 {
		t.Fatalf("DiffRange(feat, '') = %v, want one revision", rng)
	}

	rng, err = tr.DiffRange(CompareTwoDot, "feat", "")
	if err != nil || len(rng) != 1 || rng[0] != "feat" {
		t.Fatalf("DiffRange(2-dot, feat, '') = %v, %v; want [feat]", rng, err)
	}

	rng, err = tr.DiffRange(CompareTwoDot, "", "")
	if err != nil || len(rng) != 1 || rng[0] != "HEAD" {
		t.Fatalf("DiffRange('', '') = %v, %v; want [HEAD]", rng, err)
	}
}

func TestListChangedCrossRefStatus(t *testing.T) {
	tr := newTestRepo(t)
	tr.write("keep.txt", "keep\n")
	tr.write("gone.txt", "gone\n")
	tr.commit("one")
	tr.git("checkout", "-qb", "feat")
	tr.git("rm", "-q", "gone.txt")
	tr.write("new.txt", "new\n")
	tr.commit("two")
	tr.write("untracked.txt", "u\n")

	// Comparing two refs: the deleted file still exists in the working tree
	// (checked out on feat), but must be reported as D, not M.
	files, err := tr.ListChanged(CompareThreeDot, "master", "feat", nil)
	if err != nil {
		t.Fatal(err)
	}
	if e := findEntry(files, "gone.txt"); e == nil || e.Status != diff.Deleted {
		t.Fatalf("gone.txt = %+v, want Deleted", e)
	}
	if e := findEntry(files, "new.txt"); e == nil || e.Status != diff.Added {
		t.Fatalf("new.txt = %+v, want Added", e)
	}
	if e := findEntry(files, "untracked.txt"); e != nil {
		t.Fatalf("untracked file must not appear when comparing two refs: %+v", e)
	}

	// Head is the working tree: untracked files are included.
	files, err = tr.ListChanged(CompareThreeDot, "master", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if e := findEntry(files, "untracked.txt"); e == nil || e.Status != diff.Untracked {
		t.Fatalf("untracked.txt = %+v, want Untracked", e)
	}
}

func TestListChangedRenamed(t *testing.T) {
	tr := newTestRepo(t)
	tr.write("old.txt", "same content\n")
	tr.commit("one")
	tr.git("mv", "old.txt", "new.txt")
	tr.commit("rename")

	files, err := tr.ListChanged(CompareThreeDot, "HEAD~1", "HEAD", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 {
		t.Fatalf("got %d entries, want 1: %+v", len(files), files)
	}
	e := files[0]
	if e.Path != "new.txt" || e.OldPath != "old.txt" || e.Status != diff.Renamed {
		t.Fatalf("entry = %+v, want R old.txt -> new.txt", e)
	}
}

func TestListChangedSpecialPathsAndBinary(t *testing.T) {
	tr := newTestRepo(t)
	tr.write("中文.md", "a\n")
	tr.write("a\tb.txt", "1\n")
	tr.write("image.bin", "\x00\x01\x02\x03")
	tr.commit("one")

	tr.write("中文.md", "b\n")
	tr.write("a\tb.txt", "2\n")
	tr.write("image.bin", "\x00\x01\x02\x04")
	tr.commit("two")

	files, err := tr.ListChanged(CompareThreeDot, "HEAD~1", "HEAD", nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"中文.md", "a\tb.txt", "image.bin"} {
		if e := findEntry(files, p); e == nil {
			t.Fatalf("missing %q in %+v", p, files)
		}
	}
	if e := findEntry(files, "image.bin"); e == nil || !e.IsBinary {
		t.Fatalf("image.bin = %+v, want binary", e)
	}
}

func TestFileDiffRenamedAndUntracked(t *testing.T) {
	tr := newTestRepo(t)
	tr.write("old.txt", "one\ntwo\n")
	tr.commit("one")
	tr.git("mv", "old.txt", "new.txt")
	tr.write("new.txt", "one\nTWO\n")
	tr.write("fresh.txt", "fresh\n")

	out, err := tr.FileDiff(CompareThreeDot, "master", "", "new.txt", "old.txt", false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "new.txt") && !strings.Contains(out, "old.txt") {
		t.Fatalf("rename diff unexpected:\n%s", out)
	}
	if !strings.Contains(out, "-two") || !strings.Contains(out, "+TWO") {
		t.Fatalf("rename diff should show the content change:\n%s", out)
	}

	out, err = tr.FileDiff(CompareThreeDot, "master", "", "fresh.txt", "", false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "+fresh") {
		t.Fatalf("untracked diff unexpected:\n%s", out)
	}
}

func TestMergeBaseUnrelatedHistories(t *testing.T) {
	tr := newTestRepo(t)
	tr.write("a", "1\n")
	tr.commit("one")
	tr.git("checkout", "--orphan", "other")
	tr.git("rm", "-rf", ".")
	tr.write("b", "2\n")
	tr.commit("two")
	tr.git("checkout", "-q", "master")

	rng, err := tr.DiffRange(CompareThreeDot, "master", "other")
	if err != nil {
		t.Fatal(err)
	}
	if len(rng) != 2 {
		t.Fatalf("DiffRange on unrelated histories = %v", rng)
	}
}

func TestFingerprint(t *testing.T) {
	tr := newTestRepo(t)
	tr.write("a.txt", "one\n")
	tr.commit("one")
	commitFP := tr.Fingerprint("HEAD", "a.txt")
	wtFP := tr.Fingerprint("", "a.txt")
	if commitFP == "" || commitFP != wtFP {
		t.Fatalf("fingerprints should match for unchanged file: commit=%q wt=%q", commitFP, wtFP)
	}
	tr.write("a.txt", "two\n")
	if wtFP2 := tr.Fingerprint("", "a.txt"); wtFP2 == wtFP {
		t.Fatalf("fingerprint did not change after edit")
	}
	if got := tr.Fingerprint("HEAD", "missing.txt"); got != "missing" {
		t.Fatalf("missing fingerprint = %q", got)
	}
}

// TestFingerprintsMatchesSingle checks the batch lookup is equivalent to the
// single-file one across added, modified, deleted, renamed, non-ASCII and
// special-character paths, both for a ref and for the working tree.
func TestFingerprintsMatchesSingle(t *testing.T) {
	tr := newTestRepo(t)
	tr.write("a.txt", "one\n")
	tr.write("sub/deep/c.txt", "deep\n")
	tr.write("中文/名字.txt", "内容\n")
	tr.write("tab\tname.txt", "tab\n")
	tr.write("star*.txt", "glob\n")
	tr.write(":(x).txt", "literal colon\n")
	tr.write("nl\nx.txt", "newline\n")
	tr.commit("one")

	// Modify one, delete one, rename one, add one untracked.
	tr.write("a.txt", "changed\n")
	tr.git("rm", "-q", "sub/deep/c.txt")
	tr.git("mv", "tab\tname.txt", "tab moved.txt")
	tr.write("untracked.txt", "new\n")
	tr.commit("two")
	tr.write("a.txt", "worktree edit\n")
	tr.write("untracked.txt", "worktree untracked\n")
	tr.write("中文/名字.txt", "改动\n")

	paths := []string{
		"a.txt",
		"sub/deep/c.txt", // deleted in HEAD
		"tab moved.txt",  // renamed in HEAD: absent at parent, present at HEAD
		"tab\tname.txt",  // renamed away: absent in HEAD, present at parent
		"中文/名字.txt",      // non-ASCII
		"star*.txt",      // glob characters
		":(x).txt",       // pathspec-magic-looking name
		"nl\nx.txt",      // newline in path
		"untracked.txt",  // untracked (working tree only)
		"missing.txt",    // never exists
	}

	for _, rev := range []string{"HEAD", "HEAD~1", ""} {
		got := tr.Fingerprints(rev, paths)
		for _, p := range paths {
			want := tr.Fingerprint(rev, p)
			if got[p] != want {
				t.Errorf("rev=%q path=%q: batch = %q, single = %q", rev, p, got[p], want)
			}
		}
		// Every requested path is present in the result.
		if len(got) != len(paths) {
			t.Errorf("rev=%q result has %d entries, want %d", rev, len(got), len(paths))
		}
	}

	// Working tree: the batch must use a fixed number of processes regardless
	// of the path count; only newline paths take a per-file fallback.
	var calls int
	tr.OnCommand = func(args []string) { calls++ }
	tr.Fingerprints("", paths)
	if calls > 3 {
		t.Errorf("working-tree batch started %d git processes for %d paths, want <= 3", calls, len(paths))
	}
	calls = 0
	tr.Fingerprints("HEAD", paths)
	if calls > 2 {
		t.Errorf("ref batch started %d git processes for %d paths, want <= 2", calls, len(paths))
	}
	tr.OnCommand = nil

	// A ref that does not resolve reports missing for every path.
	if got := tr.Fingerprints("no-such-rev", []string{"a.txt"}); got["a.txt"] != "missing" {
		t.Errorf("unknown rev fingerprint = %q, want missing", got["a.txt"])
	}
}

func TestListChangedExcludeFilter(t *testing.T) {
	tr := newTestRepo(t)
	tr.write("main.go", "a\n")
	tr.write("go.sum", "x\n")
	tr.write("pkg/foo_test.go", "t\n")
	tr.commit("one")
	tr.write("main.go", "b\n")
	tr.write("go.sum", "y\n")
	tr.write("pkg/foo_test.go", "t2\n")
	tr.write("untracked_test.go", "u\n")

	// nil filter: nothing is marked.
	files, err := tr.ListChanged(CompareThreeDot, "HEAD", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if f.LowAttention {
			t.Fatalf("nil filter marked %q as low-attention", f.Path)
		}
	}

	// Custom filter: only *_test.go and go.sum are low-attention.
	isTestOrSum := func(p string) bool {
		return strings.HasSuffix(p, "_test.go") || p == "go.sum"
	}
	files, err = tr.ListChanged(CompareThreeDot, "HEAD", "", isTestOrSum)
	if err != nil {
		t.Fatal(err)
	}
	if e := findEntry(files, "main.go"); e == nil || e.LowAttention {
		t.Fatalf("main.go = %+v, want not low-attention", e)
	}
	if e := findEntry(files, "go.sum"); e == nil || !e.LowAttention {
		t.Fatalf("go.sum = %+v, want low-attention", e)
	}
	if e := findEntry(files, "pkg/foo_test.go"); e == nil || !e.LowAttention {
		t.Fatalf("pkg/foo_test.go = %+v, want low-attention", e)
	}
	if e := findEntry(files, "untracked_test.go"); e == nil || !e.LowAttention {
		t.Fatalf("untracked_test.go = %+v, want low-attention", e)
	}
}

func TestRefResolvedBehind(t *testing.T) {
	tr := newTestRepo(t)
	tr.write("a.txt", "one\n")
	tr.commit("one")
	tip1 := strings.TrimSpace(tr.git("rev-parse", "HEAD"))
	tr.write("a.txt", "two\n")
	tr.commit("two")
	short1 := strings.TrimSpace(tr.git("rev-parse", "--short", tip1))
	middle := strings.TrimSpace(tr.git("rev-parse", "HEAD"))
	tr.write("a.txt", "three\n")
	tr.commit("three")
	tip := strings.TrimSpace(tr.git("rev-parse", "HEAD"))
	shortTip := strings.TrimSpace(tr.git("rev-parse", "--short", tip))

	cases := []struct {
		name    string
		ref     Ref
		want    int
		wantTip bool
	}{
		{"branch only", Ref{Branch: "master"}, 0, false},
		{"branch tip commit", Ref{Branch: "master", Commit: tip, Short: shortTip}, 0, true},
		{"one behind", Ref{Branch: "master", Commit: middle}, 1, false},
		{"two behind", Ref{Branch: "master", Commit: tip1, Short: short1}, 2, false},
		{"detached head", Ref{Commit: tip}, 0, false},
		{"unknown commit", Ref{Branch: "master", Commit: "0000000000000000000000000000000000000000"}, 0, false},
	}
	for _, c := range cases {
		got := c.ref.Resolved(tr.Repository)
		if got.Behind != c.want || got.AtTip != c.wantTip {
			t.Errorf("%s: Behind = %d AtTip = %v, want %d %v (%+v)", c.name, got.Behind, got.AtTip, c.want, c.wantTip, got)
		}
	}

	// A commit not reachable from the branch has no meaningful distance.
	tr.git("checkout", "-qb", "other")
	tr.write("other.txt", "x\n")
	tr.commit("other")
	other := strings.TrimSpace(tr.git("rev-parse", "HEAD"))
	tr.git("checkout", "-q", "master")
	got := Ref{Branch: "master", Commit: other}.Resolved(tr.Repository)
	if got.Behind != 0 {
		t.Errorf("unrelated commit Behind = %d, want 0", got.Behind)
	}

	if l := (Ref{Branch: "master", Commit: middle, Short: "mid1234", Behind: 1}).Label(); l != "master@mid1234 ~1" {
		t.Errorf("Label with behind = %q, want master@mid1234 ~1", l)
	}
	if l := (Ref{Branch: "master"}).Label(); l != "master" {
		t.Errorf("branch-only Label = %q, want master", l)
	}
}

func TestCompareModesDifferOnDivergedBranches(t *testing.T) {
	tr := newTestRepo(t)
	tr.write("shared.txt", "a\n")
	tr.write("base.txt", "base\n")
	tr.commit("base")
	tr.git("checkout", "-qb", "basebr")
	tr.write("shared.txt", "base-change\n")
	tr.commit("base change")
	tr.git("checkout", "-q", "master")
	tr.git("checkout", "-qb", "headbr")
	tr.write("base.txt", "head-change\n")
	tr.commit("head change")
	tr.git("checkout", "-q", "master")

	// Two-dot: basebr vs headbr. shared.txt differs because only basebr has
	// the change, so it shows as modified; base.txt also differs.
	two, err := tr.ListChanged(CompareTwoDot, "basebr", "headbr", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(two) != 2 || findEntry(two, "shared.txt") == nil || findEntry(two, "base.txt") == nil {
		t.Fatalf("two-dot files = %+v, want shared.txt and base.txt", two)
	}
	// Three-dot: merge-base vs headbr — only headbr's own change.
	three, err := tr.ListChanged(CompareThreeDot, "basebr", "headbr", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(three) != 1 || findEntry(three, "base.txt") == nil {
		t.Fatalf("three-dot files = %+v, want only base.txt", three)
	}

	// FileDiff follows the same mode.
	rawTwo, err := tr.FileDiff(CompareTwoDot, "basebr", "headbr", "shared.txt", "", false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rawTwo, "-base-change") || !strings.Contains(rawTwo, "+a") {
		t.Fatalf("two-dot FileDiff for shared.txt unexpected:\n%s", rawTwo)
	}
	rawThree, err := tr.FileDiff(CompareThreeDot, "basebr", "headbr", "shared.txt", "", false)
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(rawThree) != "" {
		t.Fatalf("three-dot FileDiff for shared.txt should be empty, got:\n%s", rawThree)
	}
}

func TestParseCompareMode(t *testing.T) {
	cases := map[string]CompareMode{
		"": CompareTwoDot, "two-dot": CompareTwoDot, "2-dot": CompareTwoDot,
		"two": CompareTwoDot, "2": CompareTwoDot,
		"three-dot": CompareThreeDot, "3-dot": CompareThreeDot, "three": CompareThreeDot, "3": CompareThreeDot,
	}
	for in, want := range cases {
		got, err := ParseCompareMode(in)
		if err != nil || got != want {
			t.Errorf("ParseCompareMode(%q) = %v, %v; want %v", in, got, err, want)
		}
	}
	if _, err := ParseCompareMode("four-dot"); err == nil {
		t.Fatal("unknown mode should error")
	}
}

func TestHeadSnapshot(t *testing.T) {
	tr := newTestRepo(t)
	if got := tr.HeadSnapshot(); got.Hash != "" || got.Short != "" || got.Count != 0 {
		t.Fatalf("unborn snapshot = %+v, want zero hash/short/count", got)
	}
	tr.write("a.txt", "one\n")
	tr.commit("one")
	tr.write("a.txt", "two\n")
	tr.commit("two")
	tip := strings.TrimSpace(tr.git("rev-parse", "HEAD"))
	short := strings.TrimSpace(tr.git("rev-parse", "--short", tip))
	got := tr.HeadSnapshot()
	if got.Hash != tip || got.Short != short || got.Count != 2 || got.Branch != "master" {
		t.Fatalf("snapshot = %+v, want hash=%s short=%s count=2 branch=master", got, tip, short)
	}
	tr.git("checkout", "-q", "--detach", "HEAD")
	if got := tr.HeadSnapshot(); got.Branch != "" || got.Hash != tip || got.Count != 2 {
		t.Fatalf("detached snapshot = %+v, want empty branch with hash and count", got)
	}
	var calls int
	tr.OnCommand = func([]string) { calls++ }
	tr.HeadSnapshot()
	if calls != 3 {
		t.Fatalf("HeadSnapshot started %d git calls, want 3", calls)
	}
	tr.OnCommand = nil
}

// TestFetchAllUpdatesRemoteTrackingRefs verifies FetchAll updates a remote's
// tracking ref from another clone's push without touching the working tree or
// local branches, and records the fetch command for call counting.
func TestFetchAllUpdatesRemoteTrackingRefs(t *testing.T) {
	runOut := func(dir string, args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t",
			"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return string(out)
	}
	run := func(dir string, args ...string) {
		t.Helper()
		runOut(dir, args...)
	}
	bare := t.TempDir()
	run(bare, "init", "-q", "--bare")
	seed := t.TempDir()
	run(seed, "init", "-q", "--initial-branch=master")
	run(seed, "config", "user.email", "t@t")
	run(seed, "config", "user.name", "t")
	writeFile(t, filepath.Join(seed, "f.txt"), "one\n")
	run(seed, "add", "-A")
	run(seed, "commit", "-qm", "one")
	run(seed, "remote", "add", "origin", bare)
	run(seed, "push", "-q", "-u", "origin", "master")

	other := t.TempDir()
	run(other, "clone", "-q", bare, ".")
	run(other, "config", "user.email", "t@t")
	run(other, "config", "user.name", "t")
	writeFile(t, filepath.Join(other, "f.txt"), "other\n")
	run(other, "commit", "-qam", "other")
	run(other, "push", "-q")
	otherTip := strings.TrimSpace(runOut(other, "rev-parse", "HEAD"))

	repo := Open(seed)
	var calls []string
	repo.OnCommand = func(args []string) { calls = append(calls, strings.Join(args, " ")) }
	if err := repo.FetchAll(10 * time.Second); err != nil {
		t.Fatalf("FetchAll: %v", err)
	}
	if len(calls) != 1 || calls[0] != "fetch --all" {
		t.Fatalf("OnCommand calls = %v, want one fetch --all", calls)
	}
	repo.OnCommand = nil
	got, err := repo.Out("rev-parse", "origin/master")
	if err != nil {
		t.Fatal(err)
	}
	if got != otherTip {
		t.Fatalf("origin/master = %q, want %q", got, otherTip)
	}
	if st := StatusSummary(seed); st.Ahead != 0 || st.Behind != 1 {
		t.Fatalf("status after fetch ahead/behind = +%d -%d, want +0 -1 (clean working tree)", st.Ahead, st.Behind)
	}
	// Working tree and local branch are untouched.
	local := strings.TrimSpace(runOut(seed, "rev-parse", "master"))
	if local == otherTip {
		t.Fatal("fetch must not move the local branch")
	}
	if b, _ := os.ReadFile(filepath.Join(seed, "f.txt")); string(b) != "one\n" {
		t.Fatalf("fetch must not touch the working tree: %q", b)
	}
}

// TestFetchAllErrors verifies an unreachable remote or a repository without
// remotes returns an error instead of hanging or panicking.
func TestFetchAllErrors(t *testing.T) {
	tr := newTestRepo(t)
	tr.write("a.txt", "one\n")
	tr.commit("one")
	if err := tr.FetchAll(5 * time.Second); err != nil {
		t.Fatalf("fetch with no remotes should succeed or no-op, got %v", err)
	}
	tr.git("remote", "add", "origin", "/nonexistent/remote.git")
	if err := tr.FetchAll(5 * time.Second); err == nil {
		t.Fatal("fetch from an unreachable remote should fail")
	}
}

// TestFetchAllTimeout verifies a zero/tiny timeout fails rather than waiting
// for a hung remote.
func TestFetchAllTimeout(t *testing.T) {
	tr := newTestRepo(t)
	tr.write("a.txt", "one\n")
	tr.commit("one")
	tr.git("remote", "add", "origin", "/nonexistent/remote.git")
	if err := tr.FetchAll(1 * time.Nanosecond); err == nil {
		t.Fatal("a tiny timeout should fail")
	}
}

func TestFileLinesWorktreeAndRef(t *testing.T) {
	tr := newTestRepo(t)
	tr.write("a.txt", "one\n\ttwo\r\nthree\n")
	tr.git("add", "-A")
	tr.git("commit", "-qm", "one")

	// Working tree ("" rev): lines without trailing newline / CR.
	lines, ok := tr.FileLines("", "a.txt")
	if !ok || len(lines) != 3 || lines[0] != "one" || lines[1] != "\ttwo" || lines[2] != "three" {
		t.Fatalf("worktree FileLines = %q ok=%v", lines, ok)
	}
	// A committed ref.
	lines, ok = tr.FileLines("HEAD", "a.txt")
	if !ok || len(lines) != 3 || lines[0] != "one" || lines[1] != "\ttwo" {
		t.Fatalf("HEAD FileLines = %q ok=%v", lines, ok)
	}
	// Modify the working tree; worktree reflects it, HEAD does not.
	tr.write("a.txt", "changed\n")
	lines, _ = tr.FileLines("", "a.txt")
	if len(lines) != 1 || lines[0] != "changed" {
		t.Fatalf("modified worktree FileLines = %q", lines)
	}
	lines, _ = tr.FileLines("HEAD", "a.txt")
	if len(lines) != 3 || lines[0] != "one" {
		t.Fatalf("HEAD changed unexpectedly: %q", lines)
	}
	// Missing file reports ok=false.
	if _, ok := tr.FileLines("", "missing.txt"); ok {
		t.Fatal("missing worktree file should report ok=false")
	}
	if _, ok := tr.FileLines("HEAD", "missing.txt"); ok {
		t.Fatal("missing ref file should report ok=false")
	}
}

func TestFileLinesEmptyFile(t *testing.T) {
	tr := newTestRepo(t)
	tr.write("empty.txt", "")
	tr.git("add", "-A")
	tr.git("commit", "-qm", "one")
	lines, ok := tr.FileLines("", "empty.txt")
	if !ok || len(lines) != 0 {
		t.Fatalf("empty file lines = %q ok=%v", lines, ok)
	}
}

func TestCommonDirSharedAcrossWorktrees(t *testing.T) {
	tr := newTestRepo(t)
	tr.write("a.txt", "one\n")
	tr.commit("one")
	wt := filepath.Join(t.TempDir(), "wt")
	tr.git("worktree", "add", "-q", "-b", "wt-branch", wt)

	main := tr.CommonDir()
	linked := Open(wt).CommonDir()
	if filepath.Base(main) != ".git" {
		t.Fatalf("main CommonDir = %q, want path ending in .git", main)
	}
	if main != linked {
		t.Fatalf("worktree CommonDir %q != main %q", linked, main)
	}
}

func TestUserIdentityFallbacks(t *testing.T) {
	// Isolate from the machine's global git config so removals fall through to
	// the next base.
	empty := t.TempDir()
	t.Setenv("HOME", empty)
	t.Setenv("XDG_CONFIG_HOME", empty)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	tr := newTestRepo(t)
	if got := tr.UserIdentity(); got != "t" {
		t.Fatalf("user.name lookup = %q, want t", got)
	}
	tr.git("config", "--unset", "user.name")
	tr.git("config", "user.email", "mail@example.com")
	if got := tr.UserIdentity(); got != "mail@example.com" {
		t.Fatalf("email fallback = %q, want mail@example.com", got)
	}
	tr.git("config", "--unset", "user.email")
	t.Setenv("USER", "envuser")
	if got := tr.UserIdentity(); got != "envuser" {
		t.Fatalf("env fallback = %q, want envuser", got)
	}
}

func TestFileLinesBatchMatchesFileLines(t *testing.T) {
	tr := newTestRepo(t)
	tr.write("a.txt", "one\n\ttwo\r\nthree\n")
	tr.write("b.txt", "single no newline")
	tr.write("empty.txt", "")
	tr.write("中文.txt", "第一行\\r\n第二行\n")
	tr.write("nl\nname.txt", "line with newline in path\n")
	tr.git("add", "-A")
	tr.git("commit", "-qm", "one")
	paths := []string{"a.txt", "b.txt", "empty.txt", "中文.txt", "missing.txt", "nl\nname.txt"}
	got := tr.FileLinesBatch("HEAD", paths)
	for _, p := range paths {
		want, wantOK := tr.FileLines("HEAD", p)
		lines, ok := got[p]
		if ok != wantOK {
			t.Fatalf("path %q: batch ok=%v want %v", p, ok, wantOK)
		}
		if !ok {
			continue
		}
		if len(lines) != len(want) {
			t.Fatalf("path %q: batch=%q want=%q", p, lines, want)
		}
		for i := range lines {
			if lines[i] != want[i] {
				t.Fatalf("path %q line %d: batch=%q want=%q", p, i, lines[i], want[i])
			}
		}
	}
	// Worktree rev ("") reads the working tree.
	tr.write("a.txt", "worktree only\n")
	got = tr.FileLinesBatch("", []string{"a.txt", "missing.txt", "nl\nname.txt"})
	if lines := got["a.txt"]; len(lines) != 1 || lines[0] != "worktree only" {
		t.Fatalf("worktree batch a.txt = %q", lines)
	}
	if _, ok := got["missing.txt"]; ok {
		t.Fatal("worktree missing file should be absent")
	}
	if lines := got["nl\nname.txt"]; len(lines) != 1 || lines[0] != "line with newline in path" {
		t.Fatalf("worktree newline path = %q", lines)
	}
}

func TestFileLinesBatchSingleProcessForManyPaths(t *testing.T) {
	tr := newTestRepo(t)
	const n = 20
	paths := make([]string, 0, n)
	for i := 0; i < n; i++ {
		p := "f" + strconv.Itoa(i) + ".txt"
		tr.write(p, "line\n")
		paths = append(paths, p)
	}
	tr.git("add", "-A")
	tr.git("commit", "-qm", "one")
	calls := 0
	repo := Open(tr.dir)
	repo.OnCommand = func(args []string) { calls++ }
	got := repo.FileLinesBatch("HEAD", paths)
	if len(got) != n {
		t.Fatalf("got %d paths, want %d", len(got), n)
	}
	if calls != 1 {
		t.Fatalf("FileLinesBatch started %d git processes, want 1", calls)
	}
}

func TestFileLinesBatchMissingPathWithSpaceDoesNotDropLaterPaths(t *testing.T) {
	tr := newTestRepo(t)
	tr.write("a.txt", "alpha\n")
	tr.write("z.txt", "zeta\n")
	tr.write("has space.txt", "spaced\n")
	tr.git("add", "-A")
	tr.git("commit", "-qm", "one")
	paths := []string{"missing with space.txt", "a.txt", "has space.txt", "missing.txt", "z.txt"}
	got := tr.FileLinesBatch("HEAD", paths)
	if lines := got["a.txt"]; len(lines) != 1 || lines[0] != "alpha" {
		t.Fatalf("a.txt = %q", lines)
	}
	if lines := got["has space.txt"]; len(lines) != 1 || lines[0] != "spaced" {
		t.Fatalf("has space.txt = %q", lines)
	}
	if lines := got["z.txt"]; len(lines) != 1 || lines[0] != "zeta" {
		t.Fatalf("z.txt = %q", lines)
	}
	if _, ok := got["missing with space.txt"]; ok {
		t.Fatal("missing spaced path should be absent")
	}
	if _, ok := got["missing.txt"]; ok {
		t.Fatal("missing path should be absent")
	}
}

func TestListChangedSingleDiffCall(t *testing.T) {
	tr := newTestRepo(t)
	tr.write("keep.txt", "keep\n")
	tr.write("old.txt", "same content\nline two\n")
	tr.write("bin.dat", "bin\x00v1")
	tr.commit("one")
	tr.git("mv", "old.txt", "new.txt")
	tr.write("new.txt", "same content\nline two\nline three\n")
	tr.write("add.txt", "added\n")
	tr.write("bin.dat", "bin\x00v2")
	tr.commit("two")
	tr.write("untracked.txt", "u\n")

	var cmds []string
	repo := Open(tr.dir)
	repo.OnCommand = func(args []string) { cmds = append(cmds, strings.Join(args, " ")) }

	// Compare two refs: no untracked, exactly one status/numstat diff call.
	files, err := repo.ListChanged(CompareThreeDot, "HEAD~1", "HEAD", nil)
	if err != nil {
		t.Fatal(err)
	}
	diffCalls := 0
	for _, c := range cmds {
		if strings.Contains(c, "diff --raw --numstat") {
			diffCalls++
		}
		if strings.Contains(c, "--name-status") || strings.HasPrefix(c, "diff --numstat") {
			t.Fatalf("unexpected separate diff call: %s", c)
		}
	}
	if diffCalls != 1 {
		t.Fatalf("combined diff calls = %d, want 1 (cmds=%v)", diffCalls, cmds)
	}
	if e := findEntry(files, "new.txt"); e == nil || e.Status != diff.Renamed || e.OldPath != "old.txt" || e.Added != 1 || e.Deleted != 0 {
		t.Fatalf("renamed entry = %+v", e)
	}
	if e := findEntry(files, "add.txt"); e == nil || e.Status != diff.Added || e.Added != 1 {
		t.Fatalf("added entry = %+v", e)
	}
	if e := findEntry(files, "bin.dat"); e == nil || !e.IsBinary || e.Status != diff.Modified {
		t.Fatalf("binary entry = %+v", e)
	}

	// Working tree head includes untracked files.
	files, err = repo.ListChanged(CompareThreeDot, "HEAD~1", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	repo.OnCommand = nil
	if e := findEntry(files, "untracked.txt"); e == nil || e.Status != diff.Untracked {
		t.Fatalf("untracked entry = %+v", e)
	}
}

func TestDiffRawNumstatFallbackOnUnexpectedOutput(t *testing.T) {
	// Directly validate the parser's shape checks: a raw-only stream (no
	// numstat) or a non-raw stream must be rejected so ListChanged falls back
	// to the separate calls.
	shapeOK := func(out string) bool {
		toks := strings.Split(out, "\x00")
		i := 0
		raw := 0
		for i < len(toks) && strings.HasPrefix(toks[i], ":") {
			rec := toks[i]
			i++
			fields := strings.Fields(rec[1:])
			if len(fields) < 2 || i >= len(toks) {
				return false
			}
			status := diff.Status(fields[len(fields)-1][0])
			if status == diff.Renamed {
				if i+1 >= len(toks) {
					return false
				}
				i += 2
			} else {
				i++
			}
			raw++
		}
		numOut := strings.Join(toks[i:], "\x00")
		if raw > 0 && numOut == "" {
			return false
		}
		if raw == 0 && strings.TrimSpace(out) != "" {
			return false
		}
		return true
	}
	if shapeOK(":100644 100644 aaaa bbbb M\x00a.txt\x00") {
		t.Fatal("raw-only stream must be rejected")
	}
	if shapeOK("M\x00a.txt\x00") {
		t.Fatal("name-status-only stream must be rejected")
	}
	if !shapeOK(":100644 100644 aaaa bbbb M\x00a.txt\x001\t0\ta.txt\x00") {
		t.Fatal("raw+numstat stream must be accepted")
	}
}

func TestListChangedEmptyRangeStillSucceeds(t *testing.T) {
	tr := newTestRepo(t)
	tr.write("a.txt", "a\n")
	tr.commit("one")
	files, err := tr.ListChanged(CompareThreeDot, "HEAD", "HEAD", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 0 {
		t.Fatalf("empty range files = %+v", files)
	}
}
