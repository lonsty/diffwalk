package ui

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/git"
)

// makeCommitRepo builds a repository with n linear commits on the checked-out
// branch. Subjects are "commit-c0", "commit-c1", ..., newest last; the
// non-hex prefix keeps a subject from matching another row's short hash.
func makeCommitRepo(t *testing.T, n int) gitRepository {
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
	run("init", "-q", "-b", "main")
	write := func(i int) {
		if err := os.WriteFile(filepath.Join(dir, "f.txt"), []byte(strings.Repeat("line\n", i+1)), 0o644); err != nil {
			t.Fatal(err)
		}
		run("add", "-A")
		run("commit", "-qm", "commit-c"+itoa(i))
	}
	for i := 0; i < n; i++ {
		write(i)
	}
	return gitRepository{dir: dir}
}

type gitRepository struct{ dir string }

func TestListCommitsPageSkipsAndLimits(t *testing.T) {
	repo := makeCommitRepo(t, 5)
	r := git.Open(repo.dir)
	all := r.ListCommitsPage("main", 0, 2)
	if len(all) != 2 || all[0].Subject != "commit-c4" || all[1].Subject != "commit-c3" {
		t.Fatalf("first page = %+v, want commit-c4,commit-c3", all)
	}
	next := r.ListCommitsPage("main", 2, 2)
	if len(next) != 2 || next[0].Subject != "commit-c2" || next[1].Subject != "commit-c1" {
		t.Fatalf("second page = %+v, want commit-c2,commit-c1", next)
	}
	last := r.ListCommitsPage("main", 4, 2)
	if len(last) != 1 || last[0].Subject != "commit-c0" {
		t.Fatalf("last page = %+v, want commit-c0", last)
	}
	if got := r.ListCommitsPage("main", 5, 2); len(got) != 0 {
		t.Fatalf("past end = %+v, want empty", got)
	}
}

func TestPickerPagesByVisibleHeightAndWheel(t *testing.T) {
	repo := makeCommitRepo(t, 60)
	m := openPickerForRepo(t, repo.dir, 100, 12)
	// Body rows = height-4 = 8, prefix 1 -> 7 visible rows per page.
	page := m.commitPageSize()
	if page != 7 {
		t.Fatalf("commitPageSize = %d, want 7", page)
	}
	if len(m.picker.commits) != page {
		t.Fatalf("initial page loaded %d commits, want %d", len(m.picker.commits), page)
	}
	if m.picker.commitExhausted {
		t.Fatal("60 commits should not be exhausted after one page")
	}
	// Wheel down over the commit column: the wheel scrolls the viewport and
	// requests the next page once it reaches the loaded end.
	leftW, _ := m.pickerColumns()
	for tries := 0; tries < 10 && len(m.picker.commits) == page; tries++ {
		nm, cmd := m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelDown, X: leftW + 4, Y: pickerBodyY()})
		m = nm.(model)
		m = runCmd(m, cmd)
	}
	if len(m.picker.commits) != 2*page {
		t.Fatalf("wheel paging loaded %d commits, want %d", len(m.picker.commits), 2*page)
	}
	// Reaching the end of the loaded rows requests the next page when the
	// wheel hits the bottom; the newly loaded rows are reachable by scrolling.
	loadedBefore := len(m.picker.commits)
	scrolled := false
	for tries := 0; tries < 40; tries++ {
		nm, cmd := m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelDown, X: leftW + 4, Y: pickerBodyY()})
		m = nm.(model)
		m = runCmd(m, cmd)
		if strings.Contains(stripANSI(m.View()), "commit-c"+itoa(60-loadedBefore-1)) {
			scrolled = true
			break
		}
	}
	if !scrolled || len(m.picker.commits) <= loadedBefore {
		t.Fatalf("next page rows should be reachable after scrolling (loaded %d -> %d):\n%s", loadedBefore, len(m.picker.commits), stripANSI(m.View()))
	}
}

func TestPickerCursorNearEndLoadsNextPageAndNoHardCap(t *testing.T) {
	repo := makeCommitRepo(t, 250)
	m := openPickerForRepo(t, repo.dir, 100, 12)
	page := m.commitPageSize()
	// Another branch may cap or not; here the current branch must page to the root.
	if page != 7 {
		t.Fatalf("commitPageSize = %d, want 7", page)
	}
	// Move the cursor down to trigger loads until exhausted.
	for steps := 0; steps < 400 && !m.picker.commitExhausted; steps++ {
		nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
		m = nm.(model)
		m = runCmd(m, cmd)
		if m.picker.ccursor < len(m.picker.commits)-1 && len(m.picker.commits) < 250 {
			// Force cursor to the end of what is loaded so the next j loads.
			m.picker.ccursor = len(m.picker.commits) - 1
		}
	}
	if !m.picker.commitExhausted {
		t.Fatalf("history not exhausted; loaded %d commits", len(m.picker.commits))
	}
	// Every commit reachable: the oldest subject commit-c0 is present.
	found := false
	for _, it := range m.picker.commits {
		if it.subject == "commit-c0" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("oldest commit not loaded (%d commits)", len(m.picker.commits))
	}
}

func TestPickerResetsPagingOnBranchSwitchAndSearch(t *testing.T) {
	repo := makeCommitRepo(t, 40)
	createBranch(t, repo.dir, "side", 0)
	m := openPickerForRepo(t, repo.dir, 100, 12)
	page := m.commitPageSize()
	if len(m.picker.commits) != page {
		t.Fatalf("initial page = %d, want %d", len(m.picker.commits), page)
	}
	// Load one more page.
	m.picker.ccursor = len(m.picker.commits) - 1
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	m = nm.(model)
	m = runCmd(m, cmd)
	if len(m.picker.commits) <= page {
		t.Fatalf("expected second page, got %d", len(m.picker.commits))
	}
	// Switching branch resets paging to one page. Pick the side branch (it
	// only has the root commit, so its first page is short).
	m.picker.col = 0
	clickBranch := func(name string) {
		m.picker.col = 0
		m.picker.boffset = 0
		for i, it := range m.picker.visibleBranches() {
			if it.ref.Branch == name {
				m.picker.bcursor = i
				// A left click on the branch row loads its commits.
				nm, cmd := m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 2, Y: pickerBodyY() + i})
				m = nm.(model)
				m = runCmd(m, cmd)
				return
			}
		}
	}
	clickBranch("side")
	if m.picker.branch != "side" {
		t.Fatalf("branch = %q, want side", m.picker.branch)
	}
	if len(m.picker.commits) > page {
		t.Fatalf("branch switch kept %d commits, want <= %d", len(m.picker.commits), page)
	}
	// Switch back to main: the cached first page is shown, not both pages.
	clickBranch("main")
	if m.picker.branch != "main" {
		t.Fatalf("branch = %q, want main", m.picker.branch)
	}
	if len(m.picker.commits) > page {
		t.Fatalf("cached branch kept %d commits, want <= %d", len(m.picker.commits), page)
	}
	// Search reset also starts from one page and re-fetches fresh.
	m.picker.searching = true
	m.picker.filter = "m"
	nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	m = nm.(model)
	m = runCmd(m, cmd)
	if len(m.picker.commits) > page {
		t.Fatalf("search reset kept %d commits, want <= %d", len(m.picker.commits), page)
	}
}

func TestPickerResizeLoadsMoreWhenViewportGrows(t *testing.T) {
	repo := makeCommitRepo(t, 60)
	m := openPickerForRepo(t, repo.dir, 100, 8)
	// Small height -> small first page.
	small := m.commitPageSize()
	if small != 3 {
		t.Fatalf("small page = %d, want 3", small)
	}
	if len(m.picker.commits) != small {
		t.Fatalf("loaded %d, want %d", len(m.picker.commits), small)
	}
	// Resize taller: the visible rows grow, so the picker loads more to fill.
	nm, cmd := m.Update(tea.WindowSizeMsg{Width: 100, Height: 20})
	m = nm.(model)
	m = runCmd(m, cmd)
	if len(m.picker.commits) < m.pickerViewport().listRows() {
		t.Fatalf("after resize loaded %d commits, want at least %d visible rows", len(m.picker.commits), m.pickerViewport().listRows())
	}
}

func TestPickerReloadKey(t *testing.T) {
	repo := makeCommitRepo(t, 20)
	m := openPickerForRepo(t, repo.dir, 100, 12)
	m.picker.ccursor = 2
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	m = nm.(model)
	m = runCmd(m, cmd)
	if m.cur != pagePicker {
		t.Fatalf("reload should keep picker open, cur=%v", m.cur)
	}
	if len(m.picker.commits) == 0 || m.picker.ccursor != 2 {
		t.Fatalf("reload lost commits/cursor: n=%d cursor=%d", len(m.picker.commits), m.picker.ccursor)
	}
}

func openPickerForRepo(t *testing.T, dir string, w, h int) model {
	t.Helper()
	repo := git.Open(dir)
	m, err := New(repo, "HEAD", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	m.width, m.height = w, h
	nm, cmd := m.openPicker(editBase)
	m = runCmd(nm.(model), cmd)
	return m
}

func createBranch(t *testing.T, dir, name string, atHead int) {
	t.Helper()
	args := []string{"branch", name}
	if atHead > 0 {
		args = append(args, "HEAD~"+itoa(atHead))
	}
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git branch %s: %v\n%s", name, err, out)
	}
}

// syncPicker re-syncs the picker viewport the same way Update does after a
// direct offset change in tests.
func (m model) syncPicker() model {
	m.syncPickerViewport()
	return m
}

// TestPickerStalePageDropped guards that a page from a superseded load (wrong
// generation, picker instance or skip) never reaches the cache or the list.
func TestPickerStalePageDropped(t *testing.T) {
	repo := makeCommitRepo(t, 40)
	m := openPickerForRepo(t, repo.dir, 100, 12)
	page := m.commitPageSize()
	before := len(m.picker.commits)
	branch := m.picker.branch
	// Wrong generation.
	stale := commitsLoadedMsg{gen: m.picker.commitGen - 1, inst: m.picker.commitInst, branch: branch, requested: page, items: []refItem{{kind: refCommit, ref: git.Ref{Branch: branch, Commit: "deadbeef", Short: "deadbee"}, subject: "stale"}}}
	if next := m.applyCommits(stale); next != nil {
		t.Fatalf("stale gen returned a command")
	}
	// Wrong picker instance (reload/side switch).
	stale = commitsLoadedMsg{gen: m.picker.commitGen, inst: m.picker.commitInst - 1, branch: branch, requested: page, items: stale.items}
	if next := m.applyCommits(stale); next != nil {
		t.Fatalf("stale instance returned a command")
	}
	// Wrong skip for a later page.
	m.picker.loadingMore = true
	m.picker.pendingSkip = 99
	stale = commitsLoadedMsg{gen: m.picker.commitGen, inst: m.picker.commitInst, branch: branch, skip: 5, requested: page, items: stale.items}
	m.applyCommits(stale)
	m.picker.loadingMore = false
	m.picker.pendingSkip = 0
	if len(m.picker.commits) != before {
		t.Fatalf("stale page changed commits: %d -> %d", before, len(m.picker.commits))
	}
	for _, it := range m.picker.commits {
		if it.ref.Commit == "deadbeef" {
			t.Fatal("stale page leaked into the commit list")
		}
	}
	if len(m.picker.commitCache[branch].items) != before {
		t.Fatalf("stale page leaked into the cache: %d items, want %d", len(m.picker.commitCache[branch].items), before)
	}
}

// TestPickerReopenFindsRememberedDeepCommit guards that reopening the picker
// on a side pinned to a historical commit pages down to that commit.
func TestPickerReopenFindsRememberedDeepCommit(t *testing.T) {
	repo := makeCommitRepo(t, 40)
	m := openPickerForRepo(t, repo.dir, 100, 12)
	// Load enough pages to reach a commit beyond the first page, then pick it.
	for i := 0; i < 20; i++ {
		m.picker.ccursor = len(m.picker.commits) - 1
		nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
		m = runCmd(nm.(model), cmd)
	}
	deep := m.picker.commitCache["main"].items[20]
	m.base = deep.ref
	m.cur = pageTree
	nm, cmd := m.openPicker(editBase)
	m = runCmd(nm.(model), cmd)
	if m.picker.wantCommit != "" {
		t.Fatalf("remembered commit was not found; wantCommit=%q commits=%d", m.picker.wantCommit, len(m.picker.commits))
	}
	if m.picker.ccursor < 0 || m.picker.ccursor >= len(m.picker.commits) || m.picker.commits[m.picker.ccursor].ref.Commit != deep.ref.Commit {
		t.Fatalf("cursor=%d (%+v), want commit %s", m.picker.ccursor, m.picker.commits, deep.ref.Commit)
	}
}

// TestPickerCacheRevisitStillPages guards that revisiting a cached branch
// whose history was paged to the end still lets the user load older pages.
func TestPickerCacheRevisitStillPages(t *testing.T) {
	repo := makeCommitRepo(t, 40)
	createBranch(t, repo.dir, "side", 0)
	m := openPickerForRepo(t, repo.dir, 100, 12)
	page := m.commitPageSize()
	// Page main to exhaustion.
	for steps := 0; steps < 100 && !m.picker.commitExhausted; steps++ {
		m.picker.ccursor = len(m.picker.commits) - 1
		nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
		m = nm.(model)
		m = runCmd(m, cmd)
	}
	if !m.picker.commitExhausted || len(m.picker.commitCache["main"].items) != 40 {
		t.Fatalf("main not fully cached: exhausted=%v cached=%d", m.picker.commitExhausted, len(m.picker.commitCache["main"].items))
	}
	// Switch to side, then back to main: one page is shown and paging resumes.
	m.picker.col = 0
	switchBranch := func(name string) {
		for i, it := range m.picker.visibleBranches() {
			if it.ref.Branch == name {
				m.picker.bcursor = i
				nm, cmd := m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 2, Y: pickerBodyY() + i})
				m = nm.(model)
				m = runCmd(m, cmd)
				return
			}
		}
	}
	switchBranch("side")
	switchBranch("main")
	if len(m.picker.commits) != page {
		t.Fatalf("revisit loaded %d commits, want one page %d", len(m.picker.commits), page)
	}
	if m.picker.commitExhausted {
		t.Fatal("revisited branch with more cached pages must not be exhausted")
	}
	// One more page should load and not mark the history exhausted early.
	m.picker.col = 1
	m.picker.ccursor = len(m.picker.commits) - 1
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	m = nm.(model)
	m = runCmd(m, cmd)
	if len(m.picker.commits) != 2*page || m.picker.commitExhausted {
		t.Fatalf("after revisit page: commits=%d exhausted=%v, want %d false", len(m.picker.commits), m.picker.commitExhausted, 2*page)
	}
}

// TestPickerWheelAppendKeepsViewport guards that an arriving page does not
// snap a wheel-scrolled viewport back to a stationary cursor.
func TestPickerWheelAppendKeepsViewport(t *testing.T) {
	repo := makeCommitRepo(t, 60)
	m := openPickerForRepo(t, repo.dir, 100, 12)
	page := m.commitPageSize()
	leftW, _ := m.pickerColumns()
	wheel := func() {
		nm, cmd := m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelDown, X: leftW + 4, Y: pickerBodyY()})
		m = runCmd(nm.(model), cmd)
	}
	// First wheel at the loaded bottom loads page 2; scrolling to the bottom
	// of page 2 loads page 3 while the cursor stays at 0.
	for tries := 0; tries < 10 && len(m.picker.commits) < 3*page; tries++ {
		wheel()
	}
	if len(m.picker.commits) < 3*page {
		t.Fatalf("wheel paging loaded %d commits, want at least %d", len(m.picker.commits), 3*page)
	}
	if m.picker.ccursor != 0 {
		t.Fatalf("wheel moved cursor to %d", m.picker.ccursor)
	}
	if m.picker.coffset == 0 {
		t.Fatalf("page append snapped the wheel-scrolled viewport back to the cursor")
	}
	top := m.pickerViewport().clamp(m.picker.coffset, len(m.picker.commits))
	if top == 0 {
		t.Fatalf("viewport top = 0 after wheel paging, want scrolled position")
	}
}

// TestPickerResizeShorterClamps guards that shrinking the terminal clamps the
// loaded rows to the new page size behavior without losing the cursor.
func TestPickerResizeShorterClamps(t *testing.T) {
	repo := makeCommitRepo(t, 60)
	m := openPickerForRepo(t, repo.dir, 100, 20)
	before := len(m.picker.commits)
	m.picker.ccursor = before - 1
	nm, cmd := m.Update(tea.WindowSizeMsg{Width: 100, Height: 8})
	m = runCmd(nm.(model), cmd)
	if m.picker.ccursor >= len(m.picker.commits) {
		t.Fatalf("cursor %d out of range %d after shrink", m.picker.ccursor, len(m.picker.commits))
	}
	vp := m.pickerViewport()
	top := vp.top(m.picker.coffset, m.picker.ccursor, len(m.picker.commits))
	if m.picker.ccursor < top || m.picker.ccursor >= top+vp.listRows() {
		t.Fatalf("cursor %d not visible in [%d,%d)", m.picker.ccursor, top, top+vp.listRows())
	}
}

// TestPickerReloadPreservesColumnAndDeepCursor guards that r keeps the
// focused column and pages to the cursor's remembered commit.
func TestPickerReloadPreservesColumnAndDeepCursor(t *testing.T) {
	repo := makeCommitRepo(t, 40)
	createBranch(t, repo.dir, "side", 0)
	m := openPickerForRepo(t, repo.dir, 100, 12)
	// Focus the branch column and press r.
	m.picker.col = 0
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	m = runCmd(nm.(model), cmd)
	if m.picker.col != 0 {
		t.Fatalf("r changed focused column to %d, want 0", m.picker.col)
	}
	if m.picker.branch != "main" {
		t.Fatalf("r changed branch to %q, want main", m.picker.branch)
	}
	// Focus a deep commit and reload: cursor should page back to it.
	m.picker.col = 1
	m.picker.ccursor = 0
	for i := 0; i < 25; i++ {
		nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
		m = runCmd(nm.(model), cmd)
	}
	want := m.picker.commits[m.picker.ccursor].ref.Commit
	nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	m = runCmd(nm.(model), cmd)
	got := ""
	if m.picker.ccursor >= 0 && m.picker.ccursor < len(m.picker.commits) {
		got = m.picker.commits[m.picker.ccursor].ref.Commit
	}
	if got != want {
		t.Fatalf("r lost deep cursor: got %q at %d (commits=%d), want %q", got, m.picker.ccursor, len(m.picker.commits), want)
	}
}
