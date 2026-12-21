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
// branch. Subjects are "c0", "c1", ..., newest last.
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
		run("commit", "-qm", "c"+itoa(i))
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
	if len(all) != 2 || all[0].Subject != "c4" || all[1].Subject != "c3" {
		t.Fatalf("first page = %+v, want c4,c3", all)
	}
	next := r.ListCommitsPage("main", 2, 2)
	if len(next) != 2 || next[0].Subject != "c2" || next[1].Subject != "c1" {
		t.Fatalf("second page = %+v, want c2,c1", next)
	}
	last := r.ListCommitsPage("main", 4, 2)
	if len(last) != 1 || last[0].Subject != "c0" {
		t.Fatalf("last page = %+v, want c0", last)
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
	// The next page's rows are reachable by scrolling further.
	for tries := 0; tries < 10; tries++ {
		nm, cmd := m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelDown, X: leftW + 4, Y: pickerBodyY()})
		m = nm.(model)
		m = runCmd(m, cmd)
	}
	if !strings.Contains(stripANSI(m.View()), "c"+(itoa(60-2*page+1))) {
		t.Fatalf("second page rows should be visible after scroll")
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
	// Every commit reachable: the oldest subject c0 is present.
	found := false
	for _, it := range m.picker.commits {
		if it.subject == "c0" {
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
	nm, cmd := m.openPicker(targetSource)
	m = runCmd(nm.(model), cmd)
	return m
}

func createBranch(t *testing.T, dir, name string, atHead int) {
	t.Helper()
	cmd := exec.Command("git", "branch", name)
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
