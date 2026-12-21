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

// rangeRepo builds a repository with n linear commits on branch "work",
// each changing f.txt, and returns the repository and its dir.
func rangeRepo(t *testing.T, n int) (*git.Repository, string) {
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
		path := filepath.Join(dir, "f.txt")
		if err := os.WriteFile(path, []byte("v"+itoa(i)+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		run("add", "-A")
		run("commit", "-qm", "c"+itoa(i))
	}
	return git.Open(dir), dir
}

func openCommitPicker(t *testing.T, repo *git.Repository, mode pickerMode) model {
	t.Helper()
	m, err := New(repo, "HEAD~1", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	m.width, m.height = 120, 30
	nm, cmd := m.openPickerMode(targetSource, mode)
	m = runCmd(nm.(model), cmd)
	if m.cur != pagePicker {
		t.Fatalf("cur = %v, want pagePicker", m.cur)
	}
	return m
}

// TestPickerModeBarAndSingleCommit applies one commit through the picker's
// commit mode and checks the resulting comparison is commit^..commit with its
// own scope and header chip.
func TestPickerModeBarAndSingleCommit(t *testing.T) {
	repo, _ := rangeRepo(t, 3)
	m := openCommitPicker(t, repo, pickerModeCommit)
	plain := stripANSI(m.View())
	if !strings.Contains(plain, "2 commit") || !strings.Contains(plain, "-m ") && !strings.Contains(plain, "c2") {
		t.Fatalf("commit mode view should show mode hint and commits:\n%s", plain)
	}
	// Cursor on the newest commit (row 0): Enter applies commit^..commit.
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = runCmd(nm.(model), cmd)
	if m.cur != pageTree {
		t.Fatalf("cur = %v, want pageTree after applying a commit", m.cur)
	}
	if m.rangeKind != rangeKindCommit || m.rangeCount != 1 {
		t.Fatalf("rangeKind = %v count=%d, want commit/1", m.rangeKind, m.rangeCount)
	}
	commit := m.rangeNewest
	parent := repo.CommitParent(commit)
	if m.source.Commit != parent || m.target.Commit != commit {
		t.Fatalf("refs = %s..%s, want %s..%s", m.source.Commit, m.target.Commit, parent, commit)
	}
	if len(m.files) != 1 || m.files[0].Path != "f.txt" {
		t.Fatalf("files = %+v, want only f.txt", m.files)
	}
	chip := stripANSI(m.headerChips())
	if !strings.Contains(chip, "commit "+repo.ShortRev(commit)) {
		t.Fatalf("chip = %q, want commit <short>", chip)
	}
	if strings.Contains(chip, "→") || strings.Contains(chip, "‹work") {
		t.Fatalf("commit chip must not look like a ref pair: %q", chip)
	}
	if !strings.Contains(stripANSI(m.pageSpec().Title(m)), "commit") {
		t.Fatalf("title should show commit mode: %q", stripANSI(m.pageSpec().Title(m)))
	}
}

// TestPickerCommitRootUsesEmptyTree checks the oldest (root) commit compares
// against the empty tree and shows all of its files.
func TestPickerCommitRootUsesEmptyTree(t *testing.T) {
	repo, _ := rangeRepo(t, 2)
	m := openCommitPicker(t, repo, pickerModeCommit)
	// Move to the oldest commit row (last row).
	m.picker.col = 1
	m.picker.ccursor = len(m.picker.commits) - 1
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = runCmd(nm.(model), cmd)
	if m.source.Commit != git.EmptyTreeHash {
		t.Fatalf("root commit source = %q, want empty tree", m.source.Commit)
	}
	if len(m.files) != 1 || m.files[0].Status.String() != "A" {
		t.Fatalf("root commit files = %+v, want f.txt added", m.files)
	}
}

// TestPickerCommitsRangeSelectsContiguous applies a two-commit contiguous
// selection via v + move + Enter and checks base/head and count.
func TestPickerCommitsRangeSelectsContiguous(t *testing.T) {
	repo, _ := rangeRepo(t, 4)
	m := openCommitPicker(t, repo, pickerModeCommits)
	m.picker.col = 1
	m.picker.ccursor = 0
	// v starts selection at row 0, moving down extends to row 1.
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'v'}})
	m = nm.(model)
	if m.picker.selAnchor != 0 || m.picker.selFocus != 0 {
		t.Fatalf("selection = anchor %d focus %d, want 0/0", m.picker.selAnchor, m.picker.selFocus)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	m = nm.(model)
	if m.picker.selFocus != 1 {
		t.Fatalf("selection focus = %d, want 1 after j", m.picker.selFocus)
	}
	if plain := stripANSI(m.View()); !strings.Contains(plain, "preview ") || !strings.Contains(plain, "2 commits") {
		t.Fatalf("mode view should preview the contiguous range:\n%s", plain)
	}
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = runCmd(nm.(model), cmd)
	if m.cur != pageTree || m.rangeKind != rangeKindCommits || m.rangeCount != 2 {
		t.Fatalf("after apply: cur=%v kind=%v count=%d", m.cur, m.rangeKind, m.rangeCount)
	}
	newest := m.picker.commits[0].ref.Commit
	oldest := m.picker.commits[1].ref.Commit
	if m.rangeNewest != newest || m.rangeOldest != oldest {
		t.Fatalf("range = %s..%s, want %s..%s", m.rangeOldest, m.rangeNewest, oldest, newest)
	}
	if m.source.Commit != repo.CommitParent(oldest) || m.target.Commit != newest {
		t.Fatalf("refs = %s..%s", m.source.Commit, m.target.Commit)
	}
	if chip := stripANSI(m.headerChips()); !strings.Contains(chip, repo.ShortRev(oldest)+".."+repo.ShortRev(newest)) {
		t.Fatalf("chip = %q, want oldest..newest", chip)
	}
	if len(m.files) != 1 || m.files[0].Path != "f.txt" {
		t.Fatalf("files = %+v", m.files)
	}
	// The chip opens the picker in commits mode when clicked.
	lo, hi, _, _ := m.refChipZones()
	nm, cmd = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: lo, Y: 0})
	m = runCmd(nm.(model), cmd)
	if m.cur != pagePicker || m.picker.mode != pickerModeCommits {
		t.Fatalf("clicking range chip should open the commits picker: cur=%v mode=%v", m.cur, m.picker.mode)
	}
	if hi <= lo {
		t.Fatalf("range chip zone empty")
	}
}

// TestCommitRangeScopeIsolation guards commit comparisons have their own
// scope key and review marks/comments do not leak to a ref range.
func TestCommitRangeScopeIsolation(t *testing.T) {
	repo, dir := rangeRepo(t, 3)
	m := openCommitPicker(t, repo, pickerModeCommit)
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = runCmd(nm.(model), cmd)
	commit := m.target.Commit
	commitScope := m.rangeKey()
	if commitScope == "" {
		t.Fatal("commit scope empty")
	}
	// Add a comment on the commit scope.
	nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = runCmd(nm.(model), cmd)
	if m.cur != pageDiff {
		t.Fatalf("cur = %v, want diff", m.cur)
	}
	if m.rangeKindName() != "commit" {
		t.Fatalf("kind name = %q, want commit", m.rangeKindName())
	}
	m.diffCur = 1
	m.setComment(0, 1, "v2", "commit note")
	if _, ok := onlyComment(m, "f.txt"); !ok {
		t.Fatalf("comment not stored: %+v", m.comments)
	}
	// A ref range model over the same repo must not see the commit comment.
	m2, err := New(repo, "HEAD~2", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	m2.SetTarget("HEAD")
	if err := m2.Reload(); err != nil {
		t.Fatal(err)
	}
	if m2.rangeKey() == commitScope {
		t.Fatalf("ref range and commit range share scope %q", commitScope)
	}
	if len(m2.comments) != 0 {
		t.Fatalf("commit comment leaked into ref range: %+v", m2.comments)
	}
	_ = dir
	_ = commit
}

// TestPickerTabSwitchesModesAndCompare checks digit keys switch modes and c
// toggles 2-dot/3-dot only in range mode.
func TestPickerTabSwitchesModesAndCompare(t *testing.T) {
	repo, _ := rangeRepo(t, 3)
	m := openCommitPicker(t, repo, pickerModeRange)
	for _, step := range []struct {
		k    string
		want pickerMode
	}{{"2", pickerModeCommit}, {"3", pickerModeCommits}, {"1", pickerModeRange}} {
		nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(step.k)})
		m = nm.(model)
		if m.picker.mode != step.want {
			t.Fatalf("key %s mode = %v, want %v", step.k, m.picker.mode, step.want)
		}
	}
	// Range mode: c toggles compare mode without closing.
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'c'}})
	m = nm.(model)
	if m.compare != git.CompareThreeDot {
		t.Fatalf("compare = %v, want three-dot", m.compare)
	}
	// Commit mode: c is a no-op.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
	m = nm.(model)
	before := m.compare
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'c'}})
	m = nm.(model)
	if m.compare != before {
		t.Fatalf("c in commit mode changed compare %v -> %v", before, m.compare)
	}
}

// TestPickerDragSelectionAppliesRange checks mouse drag selection in commits
// mode applies the contiguous range on release, and Shift+click extends.
func TestPickerDragSelectionAppliesRange(t *testing.T) {
	repo, _ := rangeRepo(t, 4)
	m := openCommitPicker(t, repo, pickerModeCommits)
	m.picker.coffset = 0
	// Body row 0 is the header line, row 1 is commit 0 (screen Y = 2+1).
	rowY := func(row int) int { return 3 + row }
	// Press on row 0, drag to row 1, release on row 1.
	nm, _ := m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 10, Y: rowY(0)})
	m = nm.(model)
	if !m.picker.dragging || m.picker.selAnchor != 0 {
		t.Fatalf("press should start drag at row 0: dragging=%v anchor=%d", m.picker.dragging, m.picker.selAnchor)
	}
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionMotion, Button: tea.MouseButtonNone, X: 10, Y: rowY(1)})
	m = nm.(model)
	if m.picker.selFocus != 1 {
		t.Fatalf("drag motion focus = %d, want 1", m.picker.selFocus)
	}
	nm, cmd := m.Update(tea.MouseMsg{Action: tea.MouseActionRelease, Button: tea.MouseButtonLeft, X: 10, Y: rowY(1)})
	m = runCmd(nm.(model), cmd)
	if m.cur != pageTree || m.rangeKind != rangeKindCommits || m.rangeCount != 2 {
		t.Fatalf("drag release should apply 2-commit range: cur=%v kind=%v count=%d", m.cur, m.rangeKind, m.rangeCount)
	}
	// Reopen commits mode: Shift+click from cursor row 0 to row 2 selects 3.
	nm, cmd = m.openPickerMode(targetSource, pickerModeCommits)
	m = runCmd(nm.(model), cmd)
	m.picker.ccursor = 0
	m.picker.col = 1
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, Shift: true, X: 10, Y: rowY(2)})
	m = nm.(model)
	lo, hi, ok := m.picker.selBounds()
	if !ok || lo != 0 || hi != 2 {
		t.Fatalf("shift+click selection = %d..%d ok=%v, want 0..2", lo, hi, ok)
	}
}

// TestPickerSingleClickAppliesCommit guards that a click (press+release on the
// same row) in commit mode applies that commit, matching the release contract.
func TestPickerSingleClickAppliesCommit(t *testing.T) {
	repo, _ := rangeRepo(t, 3)
	m := openCommitPicker(t, repo, pickerModeCommit)
	m.picker.coffset = 0
	rowY := 3
	nm, _ := m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 10, Y: rowY})
	m = nm.(model)
	if !m.picker.dragging || m.picker.selAnchor != 0 {
		t.Fatalf("press should start selection: dragging=%v anchor=%d", m.picker.dragging, m.picker.selAnchor)
	}
	nm, cmd := m.Update(tea.MouseMsg{Action: tea.MouseActionRelease, Button: tea.MouseButtonLeft, X: 10, Y: rowY})
	m = runCmd(nm.(model), cmd)
	if m.cur != pageTree || m.rangeKind != rangeKindCommit || m.rangeCount != 1 {
		t.Fatalf("single click in commit mode should apply commit: cur=%v kind=%v count=%d", m.cur, m.rangeKind, m.rangeCount)
	}
}

// TestExportUsesEffectiveCompareForCommitRange guards that exported comment
// headers use two-dot for a commit range even when m.compare is three-dot.
func TestExportUsesEffectiveCompareForCommitRange(t *testing.T) {
	repo, _ := rangeRepo(t, 2)
	m := openCommitPicker(t, repo, pickerModeCommit)
	nm, cmd := m.pickerApplyCommitSelection()
	m = runCmd(nm.(model), cmd)
	m.compare = git.CompareThreeDot
	m.comments = map[string]map[string]Comment{
		"f.txt": {"c1": {ID: "c1", New: 1, Messages: []Message{{Seq: 1, Body: "note"}}}},
	}
	text, ok := m.exportText()
	if !ok {
		t.Fatal("active comment should export")
	}
	if !strings.Contains(text, "compare: two-dot") || strings.Contains(text, "three-dot") {
		t.Fatalf("export header should report two-dot for commit range:\n%s", text)
	}
}
