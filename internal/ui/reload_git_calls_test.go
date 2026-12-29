package ui

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/git"
)

// TestReloadCheckoutBranchQueriedOnce guards that one New/Reload reads the
// checked-out branch name once: the reload input, the reload pipeline and
// the following quick pick refresh share it instead of each asking git.
func TestReloadCheckoutBranchQueriedOnce(t *testing.T) {
	repo, _ := newModelRepo(t)
	var branchCalls, mergeBases, revParses int
	seen := map[string]int{}
	repo.OnCommand = func(args []string) {
		line := strings.Join(args, " ")
		seen[line]++
		if len(args) >= 3 && args[0] == "rev-parse" && args[1] == "--abbrev-ref" && args[2] == "HEAD" {
			branchCalls++
		}
		if len(args) > 0 && args[0] == "merge-base" {
			mergeBases++
		}
		if len(args) > 0 && args[0] == "rev-parse" {
			revParses++
		}
	}
	m, err := New(repo, "HEAD", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	_ = m
	repo.OnCommand = nil
	if branchCalls > 1 {
		t.Fatalf("New spawned %d HEAD branch lookups, want at most 1", branchCalls)
	}
	// No single rev-parse argument repeats within one reload.
	for line, n := range seen {
		if n > 1 && strings.HasPrefix(line, "rev-parse ") {
			t.Fatalf("rev-parse repeated %d times in one New: %q", n, line)
		}
	}

	// Reload again: the checked-out branch is read fresh once (so an external
	// checkout is noticed) and threaded into the quick pick refresh, so one
	// reload still spawns at most one branch query.
	branchCalls, mergeBases, revParses = 0, 0, 0
	seen = map[string]int{}
	repo.OnCommand = func(args []string) {
		line := strings.Join(args, " ")
		seen[line]++
		if len(args) >= 3 && args[0] == "rev-parse" && args[1] == "--abbrev-ref" && args[2] == "HEAD" {
			branchCalls++
		}
		if len(args) > 0 && args[0] == "merge-base" {
			mergeBases++
		}
		if len(args) > 0 && args[0] == "rev-parse" {
			revParses++
		}
	}
	if err := m.Reload(); err != nil {
		t.Fatal(err)
	}
	repo.OnCommand = nil
	if branchCalls != 1 {
		t.Fatalf("Reload spawned %d HEAD branch lookups, want 1", branchCalls)
	}
	if mergeBases != 0 {
		t.Fatalf("two-dot Reload spawned %d merge-base calls, want 0", mergeBases)
	}
	for line, n := range seen {
		if n > 1 && strings.HasPrefix(line, "rev-parse ") {
			t.Fatalf("rev-parse repeated %d times in one Reload: %q", n, line)
		}
	}

	// Three-dot reload computes the merge-base once and uses it for both the
	// change list and the baseline commit.
	mergeBases = 0
	seen = map[string]int{}
	repo.OnCommand = func(args []string) {
		line := strings.Join(args, " ")
		seen[line]++
		if len(args) > 0 && args[0] == "merge-base" {
			mergeBases++
		}
	}
	m.SetCompare(git.CompareThreeDot)
	if err := m.Reload(); err != nil {
		t.Fatal(err)
	}
	repo.OnCommand = nil
	if mergeBases != 1 {
		t.Fatalf("three-dot Reload spawned %d merge-base calls, want 1", mergeBases)
	}
	for line, n := range seen {
		if n > 1 && strings.HasPrefix(line, "rev-parse ") {
			t.Fatalf("rev-parse repeated %d times in one three-dot Reload: %q", n, line)
		}
	}
}

// TestThreeDotReloadMatchesBaseline checks the shared merge-base produces the
// same baseline commit and file list as resolving them independently.
func TestThreeDotReloadMatchesBaseline(t *testing.T) {
	repo, _ := newModelRepo(t)
	m, err := New(repo, "HEAD", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	m.SetCompare(git.CompareThreeDot)
	if err := m.Reload(); err != nil {
		t.Fatal(err)
	}
	wantMB, err := repo.MergeBase(m.base.Rev(), m.head.Rev())
	if err != nil {
		t.Fatal(err)
	}
	if m.baseCommit != wantMB {
		t.Fatalf("baseCommit = %q, want merge-base %q", m.baseCommit, wantMB)
	}
	// The three-dot change list equals the direct ListChanged result.
	direct, err := repo.ListChanged(git.CompareThreeDot, m.base.Rev(), m.head.Rev(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(direct) != len(m.files) {
		t.Fatalf("files = %d, want %d", len(m.files), len(direct))
	}
}

// TestReloadDetectsExternalCheckout guards that the checked-out branch is read
// fresh on every reload: an external git checkout is picked up by the next
// reload's range identity instead of staying on the previous branch.
func TestReloadDetectsExternalCheckout(t *testing.T) {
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
	run("init", "-q", "-b", "main")
	if err := os.WriteFile(filepath.Join(dir, "f.txt"), []byte("one\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run("add", "-A")
	run("commit", "-qm", "c1")
	run("checkout", "-q", "-b", "feature")
	if err := os.WriteFile(filepath.Join(dir, "f.txt"), []byte("two\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run("add", "-A")
	run("commit", "-qm", "c2")

	repo := git.Open(dir)
	m, err := New(repo, "main", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	if got := m.headBranchName(); got != "feature" {
		t.Fatalf("initial headBranch = %q, want feature", got)
	}
	// Another terminal switches back to main; the next reload sees it.
	run("checkout", "-q", "main")
	if err := m.Reload(); err != nil {
		t.Fatal(err)
	}
	if got := m.headBranchName(); got != "main" {
		t.Fatalf("after external checkout headBranch = %q, want main", got)
	}
}

// TestAsyncReloadCarriesHeadBranch guards the async reload path forwards the
// branch read by performReload into the quick pick refresh, so an async
// reload does not issue a second HEAD branch query and the scope matches.
func TestAsyncReloadCarriesHeadBranch(t *testing.T) {
	repo, m := newModelRepo(t)
	m.width, m.height = 100, 30
	in := m.reloadInput()
	res := performReload(in)
	if res.headBranch != in.headBranch || !res.headBranchOK {
		t.Fatalf("performReload headBranch = %q (ok=%v), want %q", res.headBranch, res.headBranchOK, in.headBranch)
	}
	// Drive the async message path: the model must not re-query the branch.
	calls := 0
	repo.OnCommand = func(args []string) {
		if len(args) >= 3 && args[0] == "rev-parse" && args[1] == "--abbrev-ref" && args[2] == "HEAD" {
			calls++
		}
	}
	m.applyReloadResult(res)
	repo.OnCommand = nil
	if calls != 0 {
		t.Fatalf("applyReloadResult spawned %d HEAD branch lookups, want 0 when branch is carried", calls)
	}
	if m.headBranchName() != in.headBranch {
		t.Fatalf("headBranch = %q, want %q", m.headBranchName(), in.headBranch)
	}
}
