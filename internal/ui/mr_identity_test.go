package ui

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/comment"
	"github.com/lonsty/diffwalk/internal/git"
	"github.com/lonsty/diffwalk/internal/store"
)

// mrRepo builds a repository on feature/x with master as the base. a.txt is
// committed on master, then changed on feature/x (committed) so the working
// tree and the branch tip share the same change.
func mrRepo(t *testing.T) (*git.Repository, string) {
	t.Helper()
	dir := t.TempDir()
	run := func(args ...string) string {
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
		return strings.TrimSpace(string(out))
	}
	run("init", "-q", "-b", "master")
	write := func(name, body string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("a.txt", "one\ntwo\nthree\n")
	write("other.txt", "other\n")
	run("add", "-A")
	run("commit", "-qm", "base")
	run("checkout", "-qb", "feature/x")
	write("a.txt", "one\nTWO feature\nthree\n")
	run("add", "-A")
	run("commit", "-qm", "feature change")
	return git.Open(dir), dir
}

// addMRComment opens a model on feature/x against master's working tree and
// adds a comment anchored to new-side line 2 of a.txt.
func addMRComment(t *testing.T, repo *git.Repository) model {
	t.Helper()
	m, err := New(repo, "master", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	m.width, m.height = 100, 30
	m.base = m.base.Resolved(m.repo)
	m.head = m.head.Resolved(m.repo)
	m.cur = pageDiff
	m.diffPath = "a.txt"
	m.applyDiffLoaded(unifiedLines(), "")
	m.setComment(1, 2, "TWO feature", "note")
	if _, ok := onlyComment(m, "a.txt"); !ok {
		t.Fatalf("comment not created: %+v", m.comments)
	}
	return m
}

func TestMRWorkingTreeAndBranchHeadShareComments(t *testing.T) {
	repo, _ := mrRepo(t)
	m := addMRComment(t, repo)
	if m.rangeScope != "master...feature/x" {
		t.Fatalf("scope = %q, want master...feature/x", m.rangeScope)
	}
	// Selecting the feature/x branch tip as the head is the same MR.
	m2, err := New(repo, "master", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	m2.SetHead("feature/x")
	if err := m2.Reload(); err != nil {
		t.Fatal(err)
	}
	if m2.rangeScope != m.rangeScope {
		t.Fatalf("branch head scope %q != working-tree scope %q", m2.rangeScope, m.rangeScope)
	}
	c, ok := onlyComment(m2, "a.txt")
	if !ok || c.RootText() != "note" {
		t.Fatalf("same MR branch head did not restore comment: %+v", m2.comments)
	}
	if m2.isOutdated("a.txt", c.ID) {
		t.Fatal("comment should stay active on the same MR")
	}
}

func TestMRSwitchFeatureBranchIsolatesComments(t *testing.T) {
	repo, dir := mrRepo(t)
	addMRComment(t, repo)
	// Check out another feature branch with its own difference.
	cmd := exec.Command("git", "checkout", "-qb", "feature/y", "master")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t",
		"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("checkout feature/y: %v\n%s", err, out)
	}
	if err := os.WriteFile(filepath.Join(dir, "other.txt"), []byte("other y\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	m2, err := New(repo, "master", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	if m2.rangeScope != "master...feature/y" {
		t.Fatalf("scope = %q, want master...feature/y", m2.rangeScope)
	}
	if len(m2.comments) != 0 {
		t.Fatalf("feature/x comments leaked into feature/y MR: %+v", m2.comments)
	}
}

func TestMRBaselineAdvanceNoticeAndRecheck(t *testing.T) {
	repo, dir := mrRepo(t)
	m := addMRComment(t, repo)
	// Unrelated commit on master advances the two-dot baseline.
	if err := os.WriteFile(filepath.Join(dir, "other.txt"), []byte("other master\n"), 0o644); err != nil {
		t.Fatal(err)
	}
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
	run("checkout", "-q", "master")
	run("commit", "-qam", "advance master")
	run("checkout", "-q", "feature/x")
	before := m.baseCommit
	m2, err := New(repo, "master", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	if m2.baseCommit == before {
		t.Fatalf("test setup: baseline did not advance: %q", m2.baseCommit)
	}
	if !strings.Contains(m2.notice, "base moved") || !strings.Contains(m2.notice, "1 comment rechecked") {
		t.Fatalf("notice = %q, want base moved + rechecked count", m2.notice)
	}
	if !strings.Contains(m2.notice, before[:8]) || !strings.Contains(m2.notice, m2.baseCommit[:8]) {
		t.Fatalf("notice = %q, want old %s and new %s short hashes", m2.notice, before[:8], m2.baseCommit[:8])
	}
	// The head-side anchor is unchanged, so the comment stays active.
	if m2.isOutdated("a.txt", "c1") {
		t.Fatalf("head-side comment should stay active after baseline advance: %+v", m2.outdatedComments)
	}
	// Reloading again with the recorded new baseline emits no notice.
	m2.notice = ""
	if err := m2.Reload(); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(m2.notice, "base moved") {
		t.Fatalf("baseline unchanged should not notify: %q", m2.notice)
	}
}

func TestMRBaselineAdvanceInvalidatesOldSideAnchor(t *testing.T) {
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
	run("init", "-q", "-b", "master")
	write := func(name, body string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("a.txt", "one\ntwo\n")
	run("add", "-A")
	run("commit", "-qm", "base")
	run("checkout", "-qb", "feature/x")
	// Delete a.txt on the feature branch so old-side comments exist.
	if err := os.Remove(filepath.Join(dir, "a.txt")); err != nil {
		t.Fatal(err)
	}
	run("add", "-A")
	run("commit", "-qm", "delete a")
	repo := git.Open(dir)
	m, err := New(repo, "master", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	m.width, m.height = 100, 30
	m.cur = pageDiff
	m.diffPath = "a.txt"
	m.applyDiffLoaded([]string{
		"@@ -1,2 +0,0 @@",
		"  1 ⋮    │one",
		"  2 ⋮    │two",
	}, "")
	m.setComment(1, 0, "one", "why delete")
	c, ok := onlyComment(m, "a.txt")
	if !ok || c.Blob == "" {
		t.Fatalf("old-side comment missing blob: %+v", c)
	}
	if m.isOutdated("a.txt", c.ID) {
		t.Fatalf("old-side comment should be active right after creation: %+v", m.outdatedComments)
	}
	// Advance master so the baseline-side blob of a.txt changes.
	run("checkout", "-q", "master")
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("master changed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run("commit", "-qam", "change a on master")
	run("checkout", "-q", "feature/x")
	m2, err := New(repo, "master", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	if !m2.isOutdated("a.txt", c.ID) {
		t.Fatalf("old-side comment should be outdated after baseline blob change: %+v", m2.outdatedComments)
	}
	if !strings.Contains(m2.notice, "base moved") {
		t.Fatalf("notice = %q, want base moved", m2.notice)
	}
}

func TestThreeDotBaselineFollowsMergeBase(t *testing.T) {
	repo, dir := mrRepo(t)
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
	src := git.Ref{Branch: "master"}
	dst := git.Ref{}
	base1 := reviewBaselineCommit(repo, git.CompareThreeDot, src, dst)
	if base1 == "" {
		t.Fatal("three-dot baseline empty")
	}
	// Advance master with an unrelated commit: the merge-base with the feature
	// branch stays the same, so the baseline must not move.
	run("checkout", "-q", "master")
	if err := os.WriteFile(filepath.Join(dir, "other.txt"), []byte("other master\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run("commit", "-qam", "advance master")
	run("checkout", "-q", "feature/x")
	base2 := reviewBaselineCommit(repo, git.CompareThreeDot, src, dst)
	if base2 != base1 {
		t.Fatalf("merge-base baseline moved on unrelated master commit: %q -> %q", base1, base2)
	}
	// Merging master into the feature branch moves the merge-base to master's
	// tip, so the baseline advances.
	run("checkout", "-q", "feature/x")
	run("merge", "--no-edit", "-q", "master")
	base3 := reviewBaselineCommit(repo, git.CompareThreeDot, src, dst)
	if base3 == base1 {
		t.Fatalf("merge-base baseline did not move after merging master: %q", base3)
	}
	// A model on the merged feature branch reports the baseline move.
	m, err := New(repo, "master", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	m.SetCompare(git.CompareThreeDot)
	m.notice = ""
	if err := m.Reload(); err != nil {
		t.Fatal(err)
	}
	if m.notice != "" && strings.Contains(m.notice, "base moved") {
		t.Fatalf("first three-dot load after switch should not report a move: %q", m.notice)
	}
}

func TestReattachUpdatesAnchoredBlob(t *testing.T) {
	repo, _ := newModelRepo(t)
	m := repoCommentModel(t, repo)
	m.width = 100
	m.applyDiffLoaded(unifiedLines(), "")
	m.setComment(1, 2, "TWO", "note")
	// Change the file so the comment's recorded blob is stale and the comment
	// becomes outdated; the new file has a distinct line 3 to reattach onto.
	if err := os.WriteFile(filepath.Join(repo.Dir, "a.txt"), []byte("one\nTWO\nthree\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	m.diffMeta = []diffLineMeta{
		{old: 1, new: 1, commentable: true, quote: "one"},
		{old: 0, new: 2, commentable: true, quote: "TWO"},
		{old: 0, new: 3, commentable: true, quote: "three"},
		{old: 2, new: 0, commentable: true, quote: "two"},
	}
	c, _ := onlyComment(m, "a.txt")
	m.outdatedComments = map[string]map[string]bool{"a.txt": {c.ID: true}}
	m.reattachID = c.ID
	m.confirmReattachTarget(0, 3)
	got, ok := m.commentByID("a.txt", c.ID)
	if !ok {
		t.Fatal("comment removed by reattach")
	}
	if got.ID != c.ID || got.New != 3 {
		t.Fatalf("reattached comment = %+v, want id %s at new 3", got, c.ID)
	}
	wantBlob := repo.Fingerprint("", "a.txt")
	if got.Blob == "" || got.Blob != wantBlob || got.Blob == c.Blob {
		t.Fatalf("reattached blob = %q, want current %q (old %q)", got.Blob, wantBlob, c.Blob)
	}
	// Reloading the same MR keeps the reattached comment active.
	m2, err := New(repo, "HEAD", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	if m2.isOutdated("a.txt", c.ID) {
		t.Fatalf("reattached comment should stay active after reload: %+v", m2.outdatedComments)
	}
}

func TestCommentStoresAndPreservesAnchoredBlob(t *testing.T) {
	repo, _ := mrRepo(t)
	m, err := New(repo, "master", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	m.width, m.height = 100, 30
	m.cur = pageDiff
	m.diffPath = "a.txt"
	m.applyDiffLoaded(unifiedLines(), "")
	m.setComment(1, 2, "TWO feature", "first")
	c, ok := m.commentFor(1, 2)
	if !ok {
		t.Fatal("comment not created")
	}
	want := repo.Fingerprint("", "a.txt")
	if c.Blob != want {
		t.Fatalf("created blob = %q, want head-side %q", c.Blob, want)
	}
	m.setComment(1, 2, "TWO feature", "edited")
	c2, _ := m.commentFor(1, 2)
	if c2.ID != c.ID || c2.Blob != want || c2.RootText() != "edited" {
		t.Fatalf("edited comment = %+v, want blob preserved %q", c2, want)
	}
}

func TestReloadBlobFetchIsBatchedNotPerFile(t *testing.T) {
	repo, dir := mrRepo(t)
	// Add four more changed files to the feature branch working tree and store
	// comments on all five files.
	names := []string{"b.txt", "c.txt", "d.txt", "e.txt"}
	for _, n := range names {
		if err := os.WriteFile(filepath.Join(dir, n), []byte("new\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	repo = git.Open(dir)
	m, err := New(repo, "master", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range append([]string{"a.txt"}, names...) {
		blob := repo.Fingerprint("", p)
		if _, err := m.store.CreateComment(store.NewComment{
			Scope: m.rangeKey(), Mode: "two-dot", Kind: "mr", Base: m.baseCommit,
			Path: p, New: 1, Quote: "x", Blob: blob, Body: "n",
		}, store.Actor{Name: "h", Source: comment.SourceHuman}); err != nil {
			t.Fatal(err)
		}
	}
	repo2 := git.Open(dir)
	counts := map[string]int{}
	repo2.OnCommand = func(args []string) {
		if len(args) > 0 {
			counts[args[0]]++
		}
	}
	m2, err := New(repo2, "master", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	if len(m2.comments) != 5 {
		t.Fatalf("loaded comments = %d files, want 5", len(m2.comments))
	}
	// Blob hashes for both sides use one batch call each, not one call per file.
	if counts["hash-object"] > 1 {
		t.Fatalf("hash-object calls = %d, want at most 1 batch call", counts["hash-object"])
	}
	if counts["ls-tree"] > 2 { // one for fingerprints, one for base blobs
		t.Fatalf("ls-tree calls = %d, want at most 2", counts["ls-tree"])
	}
}

func TestAsyncReloadCarriesAnchorBlobs(t *testing.T) {
	repo, _ := mrRepo(t)
	m, err := New(repo, "master", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	// Run an async reload through the message loop and confirm the model keeps
	// the batched blob snapshot instead of dropping it to nil.
	m.headInfo = git.HeadInfo{}
	m = runCmd(m, m.reloadCmd())
	if len(m.anchorBlobs.Head) == 0 || m.anchorBlobs.Head["a.txt"] == "" {
		t.Fatalf("async reload dropped anchor blobs: %+v", m.anchorBlobs)
	}
	if m.anchorBlobs.Head["a.txt"] != repo.Fingerprint("", "a.txt") {
		t.Fatalf("async reload blob = %q, want current head blob", m.anchorBlobs.Head["a.txt"])
	}
}

func TestStartupDoesNotReportAlreadyOutdatedComments(t *testing.T) {
	repo, _ := mrRepo(t)
	addMRComment(t, repo)
	// Make the comment outdated in the working tree and persist a new model:
	// startup loads it already outdated and must not report it as newly
	// outdated.
	if err := os.WriteFile(filepath.Join(repo.Dir, "a.txt"), []byte("one\nTWO changed\nthree\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	m2, err := New(repo, "master", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	if c, ok := onlyComment(m2, "a.txt"); !ok || !m2.isOutdated("a.txt", c.ID) {
		t.Fatalf("comment should be outdated after content change: %+v", m2.outdatedComments)
	}
	if strings.Contains(m2.notice, "outdated") {
		t.Fatalf("startup must not report already-outdated comments: %q", m2.notice)
	}
}

// TestMRPinnedBranchRefsStayOneMR covers the virtual-MR rule: a branch end
// pinned to a historical commit (as the ref picker produces: Branch plus
// Commit) still belongs to the branch pair's MR. Commits on the feature
// branch and the base branch advancing must not change the scope key.
func TestMRPinnedBranchRefsStayOneMR(t *testing.T) {
	repo, dir := mrRepo(t)
	run := func(args ...string) string {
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
		return strings.TrimSpace(string(out))
	}
	// Advance master once so the base tip is ahead of the commit we pin.
	if err := os.WriteFile(filepath.Join(dir, "other.txt"), []byte("other master\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run("checkout", "-q", "master")
	run("commit", "-qam", "advance master")
	baseTip := run("rev-parse", "master")
	pinnedCommit := run("rev-parse", "master~1")
	run("checkout", "-q", "feature/x")

	// Open the model with base pinned to master's previous commit, matching
	// b ‹master@<hash> ⇣1› .. h ‹working tree›.
	m, err := New(repo, "master", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	m.width, m.height = 100, 30
	m.base = git.Ref{Branch: "master", Commit: pinnedCommit}.Resolved(m.repo)
	if err := m.Reload(); err != nil {
		t.Fatal(err)
	}
	if m.rangeScope != "master...feature/x" {
		t.Fatalf("pinned base scope = %q, want master...feature/x", m.rangeScope)
	}
	if m.base.Commit == "" || m.base.Commit == baseTip {
		t.Fatalf("test setup: base should be pinned to %s, got %+v", pinnedCommit, m.base)
	}
	m.cur = pageDiff
	m.diffPath = "a.txt"
	m.applyDiffLoaded(unifiedLines(), "")
	m.setComment(1, 2, "TWO feature", "note")
	if _, ok := onlyComment(m, "a.txt"); !ok {
		t.Fatalf("comment not created: %+v", m.comments)
	}

	// Commit on the feature branch and advance master; the same branch pair
	// must keep the same MR scope and still load the comment. a.txt is
	// untouched by the new commit, so the head-side anchor stays active.
	run("checkout", "-q", "feature/x")
	if err := os.WriteFile(filepath.Join(dir, "other.txt"), []byte("other feature\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run("commit", "-qam", "feature follow-up")
	run("checkout", "-q", "master")
	if err := os.WriteFile(filepath.Join(dir, "other.txt"), []byte("other master 2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run("commit", "-qam", "advance master again")
	run("checkout", "-q", "feature/x")

	for _, tc := range []struct {
		name string
		base git.Ref
		head git.Ref
	}{
		{"pinned base + working tree", git.Ref{Branch: "master", Commit: pinnedCommit}, git.Ref{}},
		{"pinned base + branch head", git.Ref{Branch: "master", Commit: pinnedCommit}, git.Ref{Branch: "feature/x"}},
		{"pinned base + pinned head", git.Ref{Branch: "master", Commit: pinnedCommit}, git.Ref{Branch: "feature/x", Commit: run("rev-parse", "feature/x~1")}},
		{"branch base + working tree", git.Ref{Branch: "master"}, git.Ref{}},
	} {
		m2, err := New(repo, "master", OptionsFromEnv())
		if err != nil {
			t.Fatal(err)
		}
		m2.base, m2.head = tc.base, tc.head
		if err := m2.Reload(); err != nil {
			t.Fatal(err)
		}
		if m2.rangeScope != "master...feature/x" {
			t.Fatalf("%s: scope = %q, want master...feature/x", tc.name, m2.rangeScope)
		}
		c, ok := onlyComment(m2, "a.txt")
		if !ok || c.RootText() != "note" {
			t.Fatalf("%s: comment not restored: %+v", tc.name, m2.comments)
		}
		if tc.head.Commit == "" && m2.isOutdated("a.txt", c.ID) {
			t.Fatalf("%s: working-tree comment should stay active: %+v", tc.name, m2.outdatedComments)
		}
	}
	// Detached HEAD working tree stays outside the MR with a commit range key.
	m3, err := New(repo, "master", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	run("checkout", "-q", "--detach", "feature/x")
	defer run("checkout", "-q", "feature/x")
	m3.repo = git.Open(dir)
	m3.headInfo = git.HeadInfo{}
	if err := m3.Reload(); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(m3.rangeScope, "...") || !strings.Contains(m3.rangeScope, "wt@") {
		t.Fatalf("detached scope = %q, want commit..wt@HEAD range key", m3.rangeScope)
	}
	if len(m3.comments) != 0 {
		t.Fatalf("detached HEAD leaked MR comments: %+v", m3.comments)
	}

	// Quick pick "last n": base HEAD~n pinned on the current branch, head the
	// branch itself. It is a commit range within one branch, not a branch-pair
	// MR, so different n keep separate scopes.
	run("checkout", "-q", "feature/x")
	f1 := git.Ref{Branch: "feature/x", Commit: run("rev-parse", "feature/x~1")}.Resolved(repo)
	f2 := git.Ref{Branch: "feature/x", Commit: run("rev-parse", "feature/x~2")}.Resolved(repo)
	k1, mr1 := reviewIdentity(repo, git.CompareTwoDot, f1, git.Ref{Branch: "feature/x"}, "feature/x")
	k2, mr2 := reviewIdentity(repo, git.CompareTwoDot, f2, git.Ref{Branch: "feature/x"}, "feature/x")
	if mr1 || mr2 || k1 == k2 || !strings.HasPrefix(k1, f1.Commit+"..") {
		t.Fatalf("last-n scopes = %q/%q mr=%v/%v, want distinct commit ranges", k1, k2, mr1, mr2)
	}
}

// TestMRQuickLastNKeepsOwnRangeScope verifies the tree quick pick "last n"
// (base HEAD~n pinned on the current branch, head the branch tip) is a commit
// range within one branch and does not collapse into the branch-pair MR, so
// last 1 and last 3 stay separate scopes while the MR comments remain intact.
func TestMRQuickLastNKeepsOwnRangeScope(t *testing.T) {
	repo, dir := mrRepo(t)
	m := addMRComment(t, repo)
	if m.rangeScope != "master...feature/x" {
		t.Fatalf("scope = %q, want master...feature/x", m.rangeScope)
	}
	// Build enough history on feature/x for HEAD~2..HEAD.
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
	for i := 0; i < 2; i++ {
		if err := os.WriteFile(filepath.Join(dir, "other.txt"), []byte("feature "+itoa(i)+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		run("commit", "-qam", "feature "+itoa(i))
	}
	repo = git.Open(dir)
	m2, err := New(repo, "master", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	m2.width, m2.height = 100, 30
	nm, _ := m2.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
	m2 = nm.(model)
	nm, cmd := m2.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m2 = runCmd(nm.(model), cmd)
	if m2.rangeScope == "" || strings.Contains(m2.rangeScope, "...") || !strings.Contains(m2.rangeScope, "..") {
		t.Fatalf("last-1 scope = %q, want commit range", m2.rangeScope)
	}
	last1 := m2.rangeScope
	if len(m2.comments) != 0 {
		t.Fatalf("last-1 range leaked MR comments: %+v", m2.comments)
	}
	// Apply n=2 through the same quick-pick input: it must derive its own
	// range scope, distinct from last 1 and still outside the MR.
	nm, _ = m2.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
	m2 = nm.(model)
	nm, _ = m2.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
	m2 = nm.(model)
	nm, cmd = m2.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m2 = runCmd(nm.(model), cmd)
	if m2.rangeScope == "" || strings.Contains(m2.rangeScope, "...") || m2.rangeScope == last1 {
		t.Fatalf("last-2 scope = %q, want distinct commit range (last-1 %q)", m2.rangeScope, last1)
	}
	if len(m2.comments) != 0 {
		t.Fatalf("last-2 range leaked MR comments: %+v", m2.comments)
	}
}
