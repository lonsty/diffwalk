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

func openPickerModel(t *testing.T) model {
	t.Helper()
	_, m := newModelRepo(t)
	m.width, m.height = 100, 30
	nm, cmd := m.openPicker(editBase)
	m = nm.(model)
	return runCmd(m, cmd)
}

func TestPickerOpensOnCommitColumn(t *testing.T) {
	m := openPickerModel(t)
	if m.picker.col != 1 {
		t.Fatalf("newPicker col = %d, want 1 (commit column focused by default)", m.picker.col)
	}
	if len(m.picker.commits) == 0 {
		t.Fatal("commit column should be populated")
	}
	// Keyboard movement acts on the commit column immediately.
	before := m.picker.ccursor
	m.picker.commits = append(m.picker.commits, m.picker.commits[0])
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	m = nm.(model)
	if m.picker.ccursor != before+1 {
		t.Fatalf("j on open picker moved commit cursor %d -> %d", before, m.picker.ccursor)
	}
	if m.picker.bcursor != 0 {
		t.Fatalf("branch cursor moved to %d", m.picker.bcursor)
	}
}

func TestPickerHeadDefaultsToWorkingTreeRow(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 30
	nm, cmd := m.openPicker(editHead)
	m = runCmd(nm.(model), cmd)
	if m.picker.col != 1 {
		t.Fatalf("col = %d, want 1", m.picker.col)
	}
	if len(m.picker.commits) == 0 || m.picker.commits[0].kind != refWorktree {
		t.Fatalf("head commit list should start with the working tree row: %+v", m.picker.commits)
	}
	if m.picker.ccursor != 0 {
		t.Fatalf("head defaults to working tree, cursor = %d, want 0", m.picker.ccursor)
	}
}

func TestPickerWheelFollowsPointerColumnWithoutChangingFocus(t *testing.T) {
	m := openPickerModel(t)
	// Need many branches and commits so each column can scroll.
	for i := 0; i < 20; i++ {
		m.picker.branches = append(m.picker.branches,
			refItem{kind: refBranch, ref: refItemBranch("zzz-one-" + itoa(i))})
	}
	m.picker.commits = nil
	for i := 0; i < 20; i++ {
		m.picker.commits = append(m.picker.commits,
			refItem{kind: refCommit, ref: refItemBranch("c" + itoa(i))})
	}
	m.width, m.height = 100, 12
	leftW, _ := m.pickerColumns()
	bodyY := pickerBodyY()

	// Pointer over the commit column: the wheel scrolls the commit list, not
	// the cursor; branch state and keyboard focus stay put even if focus is
	// elsewhere.
	m.picker.col = 0
	m.picker.bcursor, m.picker.ccursor = 0, 0
	m.picker.boffset, m.picker.coffset = 0, 0
	nm, _ := m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelDown, X: leftW + 4, Y: bodyY})
	m = nm.(model)
	if m.picker.coffset != 3 {
		t.Fatalf("wheel over commit column: coffset = %d, want 3", m.picker.coffset)
	}
	if m.picker.ccursor != 0 {
		t.Fatalf("wheel over commit column moved ccursor to %d, want 0", m.picker.ccursor)
	}
	if m.picker.bcursor != 0 || m.picker.boffset != 0 || m.picker.col != 0 {
		t.Fatalf("commit-column wheel changed branch state/focus: bcursor=%d boffset=%d col=%d", m.picker.bcursor, m.picker.boffset, m.picker.col)
	}

	// Pointer over the branch column: the wheel scrolls the branch list
	// without moving either cursor, changing focus or loading commits.
	m.picker.col = 1
	m.picker.ccursor, m.picker.coffset = 0, 0
	nm, cmd := m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelDown, X: 2, Y: bodyY})
	m = nm.(model)
	if cmd != nil {
		t.Fatal("branch-column wheel should not load commits or move the branch cursor")
	}
	if m.picker.boffset != 3 {
		t.Fatalf("wheel over branch column: boffset = %d, want 3", m.picker.boffset)
	}
	if m.picker.bcursor != 0 || m.picker.col != 1 || m.picker.ccursor != 0 {
		t.Fatalf("branch-column wheel moved a cursor or focus: bcursor=%d ccursor=%d col=%d", m.picker.bcursor, m.picker.ccursor, m.picker.col)
	}

	// Wheel up scrolls back; clamps at the edges without panicking.
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelUp, X: 2, Y: bodyY})
	m = nm.(model)
	if m.picker.boffset != 0 {
		t.Fatalf("wheel up over branch column: boffset = %d, want 0", m.picker.boffset)
	}
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelUp, X: leftW + 4, Y: bodyY})
	m = nm.(model)
	if m.picker.coffset != 0 {
		t.Fatalf("wheel up over commit column: coffset = %d, want 0", m.picker.coffset)
	}
}

// pickerBodyY returns the 0-based screen Y of the first data row in the ref
// picker body (title, rule, column header above it).
func pickerBodyY() int { return 3 }

func clickPickerRow(m model, x, row int) (model, tea.Cmd) {
	nm, cmd := m.Update(tea.MouseMsg{
		Action: tea.MouseActionPress, Button: tea.MouseButtonLeft,
		X: x, Y: pickerBodyY() + row,
	})
	return nm.(model), cmd
}

func TestPickerDoubleClickBranchPicksLatestCommit(t *testing.T) {
	repo, m := newModelRepo(t)
	// Create another branch so the clicked branch is not the checked-out one.
	branchCmd := exec.Command("git", "branch", "side")
	branchCmd.Dir = repo.Dir
	if out, err := branchCmd.CombinedOutput(); err != nil {
		t.Fatalf("branch side: %v\n%s", err, out)
	}
	m.width, m.height = 100, 30
	nm, load := m.openPicker(editBase)
	m = runCmd(nm.(model), load)
	idx := -1
	for i, b := range m.picker.visibleBranches() {
		if b.ref.Branch == "side" {
			idx = i
			break
		}
	}
	if idx < 0 {
		t.Fatalf("branch side not listed")
	}
	m.picker.boffset = 0
	// Single click only selects the branch and loads its commits.
	m, cmd := clickPickerRow(m, 2, idx)
	if m.cur != pagePicker {
		t.Fatalf("single click should keep the picker open, cur=%v", m.cur)
	}
	if m.picker.bcursor != idx || m.picker.col != 0 {
		t.Fatalf("single click: bcursor=%d col=%d, want %d/0", m.picker.bcursor, m.picker.col, idx)
	}
	m = runCmd(m, cmd)
	if len(m.picker.commits) == 0 {
		t.Fatalf("single click should load commits for the branch")
	}
	// Second click within the double-click window confirms the branch tip.
	m, cmd = clickPickerRow(m, 2, idx)
	if cmd == nil {
		t.Fatalf("double-click on a branch should start an async reload")
	}
	if !m.reloading {
		t.Fatalf("double-click should leave the tree reloading asynchronously")
	}
	if m.cur != pageTree {
		t.Fatalf("double-click branch should close the picker, cur=%v", m.cur)
	}
	if m.base.Branch != "side" || m.base.Commit != "" {
		t.Fatalf("base = %+v, want branch side tip (no pinned commit)", m.base)
	}
	m = runCmd(m, cmd)
	if m.reloading {
		t.Fatalf("reload should complete")
	}
}

func TestPickerDoubleClickBranchOnHeadCurrentPicksWorktree(t *testing.T) {
	m := openPickerModel(t)
	m = setPickerEditing(t, m, editHead)
	// The checked-out branch is master; find its row.
	idx := -1
	for i, b := range m.picker.visibleBranches() {
		if b.ref.Branch == m.picker.curBranch {
			idx = i
			break
		}
	}
	if idx < 0 {
		t.Fatalf("current branch %q not listed", m.picker.curBranch)
	}
	// Put the cursor on the row first so the viewport shows it.
	m.picker.bcursor = idx
	m.picker.col = 0
	m.picker.boffset = m.pickerViewport().top(0, idx, len(m.picker.visibleBranches()))
	row := idx - m.picker.boffset
	m, cmd := clickPickerRow(m, 2, row)
	m = runCmd(m, cmd)
	if m.cur != pagePicker {
		t.Fatalf("single click closed the picker")
	}
	m, cmd = clickPickerRow(m, 2, row)
	if cmd == nil {
		t.Fatalf("double-click should start an async reload")
	}
	if !m.reloading {
		t.Fatalf("double-click should leave the tree reloading asynchronously")
	}
	if m.cur != pageTree {
		t.Fatalf("cur = %v, want tree", m.cur)
	}
	if m.head.Branch != "" || m.head.Commit != "" {
		t.Fatalf("head = %+v, want zero Ref (working tree)", m.head)
	}
}

func setPickerEditing(t *testing.T, m model, side pickTarget) model {
	t.Helper()
	nm, load := m.openPicker(side)
	return runCmd(nm.(model), load)
}

// TestPickerConfirmReloadsAsync verifies confirming a commit from the ref
// picker closes the picker immediately, marks the tree as reloading, returns
// a command carrying the current generation, and drops stale results.
func TestPickerConfirmReloadsAsync(t *testing.T) {
	m := openPickerModel(t)
	if m.cur != pagePicker || len(m.picker.commits) == 0 {
		t.Fatalf("picker not ready: cur=%v commits=%d", m.cur, len(m.picker.commits))
	}
	m.picker.col = 1
	m.picker.ccursor = 0
	chosen := m.picker.normalizePick(m.picker.commits[0].ref)
	genBefore := m.reloadGen
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if m.cur != pageTree {
		t.Fatalf("cur = %v, want tree immediately after confirm", m.cur)
	}
	if !m.reloading {
		t.Fatal("confirm should set reloading asynchronously")
	}
	if foot := footerLine(m.View()); !strings.Contains(foot, "reloading…") {
		t.Fatalf("status bar should show reloading after confirm: %q", foot)
	}
	if m.reloadGen != genBefore+1 {
		t.Fatalf("reloadGen = %d, want %d", m.reloadGen, genBefore+1)
	}
	if cmd == nil {
		t.Fatal("confirm should return a reload command")
	}
	// A result from an older generation must be ignored.
	nm, _ = m.Update(reloadMsg{gen: genBefore, files: nil})
	m = nm.(model)
	if !m.reloading || len(m.files) == 0 {
		t.Fatal("stale reload result must be dropped while newer one is in flight")
	}
	// The command carries the current generation and finishes the reload.
	msg, ok := cmd().(reloadMsg)
	if !ok {
		t.Fatalf("confirm command returned %T, want reloadMsg", cmd())
	}
	if msg.gen != m.reloadGen {
		t.Fatalf("command gen = %d, want %d", msg.gen, m.reloadGen)
	}
	nm, _ = m.Update(msg)
	m = nm.(model)
	// The chosen commit is the tip of the checked-out branch, so confirming it
	// normalizes to a branch reference.
	if m.reloading || m.base != chosen {
		t.Fatalf("after reload: reloading=%v base=%+v want %+v", m.reloading, m.base, chosen)
	}
}

// TestPickerConfirmTipNormalizesToBranch verifies confirming the latest commit
// of a branch (keyboard Enter or mouse double-click) yields a branch reference
// with no pinned commit, while a historical commit stays pinned.
func TestPickerConfirmTipNormalizesToBranch(t *testing.T) {
	repo, m := newModelRepo(t)
	// Add a second commit so the list has both a tip and a historical row.
	write := filepath.Join(repo.Dir, "c.txt")
	if err := os.WriteFile(write, []byte("third\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"add", "-A"}, {"commit", "-qm", "two"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = repo.Dir
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t",
			"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	m.repo = git.Open(repo.Dir)
	m.width, m.height = 100, 30
	nm, load := m.openPicker(editBase)
	m = runCmd(nm.(model), load)
	m.picker.col = 1
	m.picker.ccursor = 0
	if len(m.picker.commits) < 2 {
		t.Fatalf("need at least two commits, got %d", len(m.picker.commits))
	}
	if m.picker.commits[0].kind != refCommit {
		t.Fatalf("first row should be a commit: %+v", m.picker.commits[0])
	}
	// Keyboard Enter on the latest commit: normalized to the branch.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if m.base.Branch == "" || m.base.Commit != "" {
		t.Fatalf("tip confirm should normalize to branch ref, got %+v", m.base)
	}
	// Mouse double-click on a historical commit keeps the pinned commit.
	nm, load = m.openPicker(editBase)
	m = runCmd(nm.(model), load)
	m.picker.col = 1
	m.picker.boffset = 0
	if len(m.picker.commits) < 2 {
		t.Fatalf("commits = %d", len(m.picker.commits))
	}
	leftW, _ := m.pickerColumns()
	m, _ = clickPickerRow(m, leftW+4, 1)
	m, cmd := clickPickerRow(m, leftW+4, 1)
	if cmd == nil || m.cur != pageTree {
		t.Fatalf("double-click commit should confirm: cur=%v cmd=%v", m.cur, cmd != nil)
	}
	if m.base.Branch == "" || m.base.Commit == "" {
		t.Fatalf("historical commit should stay pinned, got %+v", m.base)
	}
}

// TestRefChipTipAndDirtyHead verifies MR chips keep branch identity inside
// brackets with view suffixes outside, range chips show exact endpoints inside
// brackets, and a working-tree head carries the WT suffix with the checked-out
// branch name.
func TestRefChipTipAndDirtyHead(t *testing.T) {
	m := testModel(0)
	m.width = 120
	m.headInfo = git.HeadInfo{Branch: "main", Hash: "1c13fce123", Short: "1c13fce"}
	m.opts.Icons = true
	m.status = git.RepoStatus{Modified: 1}
	m.statusOK = true
	cases := []struct {
		name string
		base git.Ref
		head git.Ref
		want string
	}{
		{"MR branch pair", git.Ref{Branch: "origin/master"}, git.Ref{Branch: "feature/x"}, "b ‹origin/master› ... h ‹feature/x›"},
		{"MR working tree branch name", git.Ref{Branch: "origin/master"}, git.Ref{}, "b ‹origin/master› ... h ‹main› 󰉋"},
		{"MR pinned base view suffix", git.Ref{Branch: "origin/master", Commit: "5b914ab", Short: "5b914ab", Behind: 1}, git.Ref{Branch: "feature/x"}, "b ‹origin/master› @5b914ab⇣1 ... h ‹feature/x›"},
		{"MR pinned head view suffix", git.Ref{Branch: "origin/master"}, git.Ref{Branch: "feature/x", Commit: "d02eb61", Short: "d02eb61", Behind: 2}, "b ‹origin/master› ... h ‹feature/x› @d02eb61⇣2"},
		{"range same branch pinned base", git.Ref{Branch: "feature/x", Commit: "f1a2b3c", Short: "f1a2b3c", Behind: 1}, git.Ref{Branch: "feature/x"}, "b ‹feature/x@f1a2b3c⇣1› .. h ‹feature/x›"},
		{"range working tree", git.Ref{Branch: "main", Commit: "d02eb61", Short: "d02eb61", Behind: 2}, git.Ref{}, "b ‹main@d02eb61⇣2› .. h ‹main› 󰉋"},
		{"range pure commits", git.Ref{Commit: "abc1234def", Short: "abc1234"}, git.Ref{Commit: "def5678abc", Short: "def5678"}, "b ‹abc1234› .. h ‹def5678›"},
		{"range unset base", git.Ref{}, git.Ref{}, "b ‹unset› .. h ‹main› 󰉋"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mm := m
			mm.base, mm.head = c.base, c.head
			if got := stripANSI(mm.headerChips()); got != c.want {
				t.Fatalf("headerChips = %q, want %q", got, c.want)
			}
		})
	}
	// Detached HEAD has no branch name to show for a working tree.
	m.headInfo = git.HeadInfo{}
	m.base, m.head = git.Ref{Branch: "main"}, git.Ref{}
	if got := stripANSI(m.headerChips()); got != "b ‹main› .. h ‹detached› 󰉋" {
		t.Fatalf("detached working tree chips = %q", got)
	}
	// Icons off falls back to the plain wt suffix.
	m.opts.Icons = false
	if got := stripANSI(m.headerChips()); got != "b ‹main› .. h ‹detached› wt" {
		t.Fatalf("icons-off WT chips = %q", got)
	}
	// The compare mode badge drives the mode, not the identity separator.
	m.opts.Icons = true
	m.compare = git.CompareThreeDot
	m.base, m.head = git.Ref{Branch: "main"}, git.Ref{Branch: "feat"}
	if got := stripANSI(m.headerChips()); got != "b ‹main› ... h ‹feat›" {
		t.Fatalf("three-dot MR chips = %q", got)
	}
	m.base, m.head = git.Ref{Branch: "main"}, git.Ref{Branch: "main"}
	if got := stripANSI(m.headerChips()); got != "b ‹main› .. h ‹main›" {
		t.Fatalf("three-dot range chips = %q", got)
	}
}
