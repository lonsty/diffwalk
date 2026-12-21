package ui

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/git"
)

// pagingRepo builds a repository with n commits on branch "work".
func pagingRepo(t *testing.T, n int) (*git.Repository, string) {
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
	run("init", "-q", "-b", "work")
	run("remote", "add", "origin", "/nonexistent")
	for i := 0; i < n; i++ {
		name := filepath.Join(dir, "f.txt")
		if err := os.WriteFile(name, []byte("v"+strconv.Itoa(i)+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		run("add", "-A")
		run("commit", "-qm", "c"+strconv.Itoa(i))
	}
	return git.Open(dir), dir
}

func TestListCommitsPageSkipsAndLimits(t *testing.T) {
	repo, _ := pagingRepo(t, 5)
	all := repo.ListCommitsPage("work", 0, 10)
	if len(all) != 5 {
		t.Fatalf("all = %d, want 5", len(all))
	}
	page := repo.ListCommitsPage("work", 2, 2)
	if len(page) != 2 {
		t.Fatalf("page = %d, want 2", len(page))
	}
	if page[0].Hash != all[2].Hash || page[1].Hash != all[3].Hash {
		t.Fatalf("page offsets wrong: got %s,%s want %s,%s", page[0].Short, page[1].Short, all[2].Short, all[3].Short)
	}
	if rest := repo.ListCommitsPage("work", 4, 10); len(rest) != 1 {
		t.Fatalf("tail = %d, want 1", len(rest))
	}
}

func TestPickerCommitListPagesPastPageSize(t *testing.T) {
	// Build more commits than one page so the second page is required.
	repo, _ := pagingRepo(t, 2*commitPageSize+5)
	m, err := New(repo, "HEAD", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	m.width, m.height = 100, 30
	nm, load := m.openPicker(targetSource)
	m = nm.(model)
	m = runCmd(m, load)
	if len(m.picker.commits) != commitPageSize {
		t.Fatalf("initial page = %d, want %d", len(m.picker.commits), commitPageSize)
	}
	if m.picker.commitsExhausted {
		t.Fatal("a full page must not mark the history exhausted")
	}
	// Move the cursor near the bottom: the next page loads automatically.
	m.picker.col = 1
	for i := 0; i < commitPageSize-1; i++ {
		nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
		m = nm.(model)
		if i == commitPageSize-21 {
			// Crossing into the near-bottom window should start a load.
			if cmd == nil {
				t.Fatal("moving near the bottom should request the next commit page")
			}
			m = runCmd(m, cmd)
		} else {
			m = runCmd(m, cmd)
		}
	}
	if len(m.picker.commits) < commitPageSize+1 {
		t.Fatalf("after reaching near-bottom commits = %d, want more than one page", len(m.picker.commits))
	}
	if !strings.Contains(m.picker.commits[len(m.picker.commits)-1].subject, "c") {
		t.Fatalf("unexpected commit subject: %+v", m.picker.commits[len(m.picker.commits)-1])
	}
	// Keep loading until exhausted; total must equal the whole history.
	for i := 0; i < 4*commitPageSize && !m.picker.commitsExhausted; i++ {
		nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
		m = nm.(model)
		m = runCmd(m, cmd)
	}
	if len(m.picker.commits) != 2*commitPageSize+5 {
		t.Fatalf("total commits = %d, want %d", len(m.picker.commits), 2*commitPageSize+5)
	}
	if !m.picker.commitsExhausted {
		t.Fatal("history should be marked exhausted after the short page")
	}
	if _, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}}); cmd != nil {
		t.Fatal("no further page should load once exhausted")
	}
}

func TestPickerResetsPagingOnBranchSwitch(t *testing.T) {
	repo, dir := pagingRepo(t, commitPageSize+10)
	// Add a second branch with only one commit; switching to it must reset
	// paging and start at its first page (not keep the old branch's rows).
	cmd := exec.Command("git", "checkout", "-qb", "tiny", "HEAD~"+strconv.Itoa(commitPageSize))
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t",
		"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("checkout tiny: %v\n%s", err, out)
	}
	m, err := New(repo, "HEAD", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	m.width, m.height = 100, 30
	nm, load := m.openPicker(targetSource)
	m = nm.(model)
	m = runCmd(m, load)
	// Find the row of branch "tiny" and switch to it in the branch column.
	m.picker.col = 0
	idx := -1
	for i, b := range m.picker.visibleBranches() {
		if b.ref.Branch == "tiny" {
			idx = i
			break
		}
	}
	if idx < 0 {
		t.Fatalf("branch tiny missing")
	}
	m.picker.bcursor = idx
	load = m.picker.loadCommits()
	m = runCmd(m, load)
	if m.picker.branch != "tiny" {
		t.Fatalf("branch = %q, want tiny", m.picker.branch)
	}
	// tiny starts at work~commitPageSize of a commitPageSize+10 history, so
	// it has 10 commits (far fewer than the work branch's loaded rows).
	if len(m.picker.commits) != 10 {
		t.Fatalf("tiny commits = %d, want 10 (paging must reset on branch switch)", len(m.picker.commits))
	}
	if !m.picker.commitsExhausted {
		t.Fatal("short branch should be exhausted")
	}
}

// TestPickerStaleCommitPageDoesNotDuplicateCache guards that a stale page
// response (superseded by a newer request) neither appends duplicate rows to
// the cache nor leaves paging blocked.
func TestPickerStaleCommitPageDoesNotDuplicateCache(t *testing.T) {
	repo, _ := pagingRepo(t, 3)
	m, err := New(repo, "HEAD", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	m.width, m.height = 100, 30
	nm, load := m.openPicker(targetSource)
	m = nm.(model)
	m = runCmd(m, load)
	branch := m.picker.branch
	before := len(m.picker.commitCache[branch])
	// Simulate a stale follow-up page: gen older than the current request.
	stale := commitsLoadedMsg{
		gen:    m.picker.commitGen - 1,
		branch: branch,
		off:    before,
		items:  []refItem{{kind: refCommit, ref: git.Ref{Branch: branch, Commit: "deadbeef"}}},
		more:   true,
	}
	nm, cmd := m.Update(stale)
	m = nm.(model)
	if cmd != nil {
		t.Fatalf("stale page must not start another load, got cmd")
	}
	if got := len(m.picker.commitCache[branch]); got != before {
		t.Fatalf("stale page changed cache length %d -> %d", before, got)
	}
	// A stale follow-up that was the active loadingMore request must not
	// leave the guard stuck: either it clears loadingMore or the follow-up
	// immediately starts a fresh page request.
	m.picker.loadingMore = true
	m.picker.loadingMoreGen = m.picker.commitGen - 1
	m.picker.commitsExhausted = false
	m.picker.repo = repo
	nm, cmd = m.Update(stale)
	m = nm.(model)
	if m.picker.loadingMore && cmd == nil {
		t.Fatalf("stale active follow-up left loadingMore stuck with no follow-up request")
	}
	_ = cmd
}
