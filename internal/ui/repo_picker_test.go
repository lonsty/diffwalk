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

func TestBuildRepoTreeAndRows(t *testing.T) {
	entries := []repoEntry{
		{Info: git.RepoInfo{Path: "/root/go/r1", Rel: "go/r1", Name: "r1"}},
		{Info: git.RepoInfo{Path: "/root/go/sub/r2", Rel: "go/sub/r2", Name: "r2"}},
		{Info: git.RepoInfo{Path: "/root/mine/diffwalk", Rel: "mine/diffwalk", Name: "diffwalk"}},
	}
	tree := buildRepoTree(entries)
	annotateRepos(tree)
	if len(tree) != 2 || tree[0].Name != "go" || tree[1].Name != "mine" {
		t.Fatalf("top = %v", names(tree))
	}
	var rows []repoRow
	visibleRepoRows(tree, 0, nil, &rows)
	// go/, go/r1, go/sub/, go/sub/r2, mine/, mine/diffwalk = 6
	if len(rows) != 6 {
		t.Fatalf("rows = %d, want 6: %v", len(rows), rowNames(rows))
	}
}

func names(ns []*repoNode) []string {
	var out []string
	for _, n := range ns {
		out = append(out, n.Name)
	}
	return out
}

func rowNames(rs []repoRow) []string {
	var out []string
	for _, r := range rs {
		out = append(out, r.Node.Name)
	}
	return out
}

func repoPickerModel(t *testing.T) (model, string) {
	t.Helper()
	root := t.TempDir()
	// Create two real repositories with git so entering works.
	for _, rel := range []string{"go/proj1", "mine/proj2"} {
		dir := filepath.Join(root, rel)
		if err := os.MkdirAll(dir, 0o755); err != nil {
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
		run("init", "-q")
		run("config", "user.email", "t@t")
		run("config", "user.name", "t")
		if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		run("add", "-A")
		run("commit", "-qm", "one")
	}
	m := NewRepoPicker(root, DefaultOptions())
	m.width, m.height = 100, 30
	// Run the scan command synchronously.
	m = runCmd(m, m.Init())
	return m, root
}

func TestRepoPickerViewHeightAndNoRefChips(t *testing.T) {
	m, _ := repoPickerModel(t)
	if m.cur != pageRepo {
		t.Fatalf("cur = %v, want pageRepo", m.cur)
	}
	out := m.View()
	if got := len(strings.Split(out, "\n")); got != m.height {
		t.Fatalf("view has %d lines, want %d", got, m.height)
	}
	plain := stripANSI(out)
	if strings.Contains(plain, "‹") || !strings.Contains(plain, "repos") {
		t.Fatalf("repo picker header should show summary, not ref chips:\n%s", plain)
	}
	if !strings.Contains(plain, "proj1") || !strings.Contains(plain, "proj2") {
		t.Fatalf("expected repos in view:\n%s", plain)
	}
	if !strings.Contains(plain, "go/") || !strings.Contains(plain, "mine/") {
		t.Fatalf("expected group directories in view:\n%s", plain)
	}
}

func TestRepoPickerNavigationAndFold(t *testing.T) {
	m, _ := repoPickerModel(t)
	// Two group directories + two repositories = 4 rows.
	if len(m.rps.rows) != 4 {
		t.Fatalf("rows = %d (%v), want 4", len(m.rps.rows), rowNames(m.rps.rows))
	}
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	m = nm.(model)
	if m.rps.cursor != 1 {
		t.Fatalf("cursor = %d, want 1", m.rps.cursor)
	}
	// Fold the first directory from cursor 0.
	m.rps.cursor = 0
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m = nm.(model)
	if len(m.rps.rows) >= 4 {
		t.Fatalf("fold should hide children, rows=%d", len(m.rps.rows))
	}
}

func TestRepoPickerEnterOpensRepoAndBack(t *testing.T) {
	m, _ := repoPickerModel(t)
	// Move to the first repository row.
	for i, r := range m.rps.rows {
		if r.Node.Entry != nil {
			m.rps.cursor = i
			break
		}
	}
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	m = runCmd(m, cmd)
	if m.cur != pageTree {
		t.Fatalf("cur = %v, want pageTree after entering repo", m.cur)
	}
	if !m.fromPicker {
		t.Fatalf("fromPicker should be set")
	}
	if m.repo == nil || m.repo.ProjectName() == "" {
		t.Fatalf("repo not set")
	}
	// 'esc' returns to the list.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.cur != pageRepo {
		t.Fatalf("cur = %v, want pageRepo after back", m.cur)
	}
}

func TestRepoPickerReturnPreservesReviewMarks(t *testing.T) {
	m, root := repoPickerModel(t)
	// Make a change in the first repository so entering it has files to review.
	if err := os.WriteFile(filepath.Join(root, "go", "proj1", "a.txt"), []byte("changed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for i, r := range m.rps.rows {
		if r.Node.Entry != nil {
			m.rps.cursor = i
			break
		}
	}
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = runCmd(nm.(model), cmd)
	if m.cur != pageTree || len(m.files) == 0 {
		t.Fatalf("entering repo: cur=%v files=%d", m.cur, len(m.files))
	}
	// Mark the first file reviewed through the tree cursor.
	for i, r := range m.rows {
		if !r.Node.IsDir {
			m.cursor = i
			break
		}
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeySpace})
	m = nm.(model)
	marked := m.files[0].Path
	if !m.files[0].Reviewed {
		t.Fatalf("space should mark %s reviewed", marked)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.cur != pageRepo {
		t.Fatalf("esc should return to picker, cur=%v", m.cur)
	}
	// Re-enter the same repository.
	for i, r := range m.rps.rows {
		if r.Node.Entry != nil {
			m.rps.cursor = i
			break
		}
	}
	nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = runCmd(nm.(model), cmd)
	if m.cur != pageTree {
		t.Fatalf("re-enter: cur=%v", m.cur)
	}
	for _, f := range m.files {
		if f.Path == marked && !f.Reviewed {
			t.Fatalf("review mark for %s lost across return", marked)
		}
	}
}

func TestRepoPickerScanErrorIsShown(t *testing.T) {
	m := NewRepoPicker("/no/such/dir-for-diffwalk-test", DefaultOptions())
	m.width, m.height = 80, 20
	m = runCmd(m, m.Init())
	out := stripANSI(m.View())
	if !strings.Contains(out, "scan failed") {
		t.Fatalf("scan error should be shown:\n%s", out)
	}
}

func TestRepoPickerStatusErrorAndDetachedRender(t *testing.T) {
	m := testModel(0)
	if got := stripANSI(m.repoBranchLabel(git.RepoStatus{Err: true})); !strings.Contains(got, "status error") {
		t.Errorf("err status label = %q", got)
	}
	if got := stripANSI(m.repoBranchLabel(git.RepoStatus{Detached: true, DetachedShort: "abc1234"})); !strings.Contains(got, "@abc1234") {
		t.Errorf("detached label = %q", got)
	}
}

func TestRepoPickerEmptyAndScanError(t *testing.T) {
	empty := t.TempDir()
	m := NewRepoPicker(empty, DefaultOptions())
	m.width, m.height = 80, 20
	m = runCmd(m, m.Init())
	out := stripANSI(m.View())
	if !strings.Contains(out, "no repositories found") {
		t.Fatalf("empty dir should say no repositories:\n%s", out)
	}
	if got := len(strings.Split(m.View(), "\n")); got != m.height {
		t.Fatalf("view height = %d, want %d", got, m.height)
	}
}

func TestRepoStatusSummaryRender(t *testing.T) {
	m := testModel(0)
	th := m.theme
	// Every status colour must be distinct from the others and from Added.
	colors := map[string]string{
		"ahead": th.RepoAhead, "behind": th.RepoBehind,
		"empty": th.RepoEmpty, "detached": th.RepoDetached,
		"added": th.Added, "modified": th.Modified, "accent": th.Accent,
	}
	seen := map[string]string{}
	for name, c := range colors {
		if prev, ok := seen[c]; ok {
			t.Errorf("status colours %s and %s are identical (%s)", name, prev, c)
		}
		seen[c] = name
	}
	cases := []struct {
		name string
		st   git.RepoStatus
		want []string
	}{
		{"clean", git.RepoStatus{Branch: "master"}, []string{"master"}},
		{"dirty", git.RepoStatus{Branch: "master", Modified: 2, Untracked: 1}, []string{"!2", "?1"}},
		{"staged", git.RepoStatus{Branch: "master", Staged: 1}, []string{"+1"}},
		{"diverged", git.RepoStatus{Branch: "master", Ahead: 2, Behind: 1}, []string{"⇡2", "⇣1"}},
		{"empty", git.RepoStatus{Empty: true, Branch: "master"}, []string{"(no commits)"}},
		{"detached", git.RepoStatus{Detached: true, DetachedShort: "abc1234"}, []string{"@abc1234"}},
	}
	for _, c := range cases {
		seg := stripANSI(m.repoStatusSegments(c.st))
		branch := stripANSI(m.repoBranchLabel(c.st))
		all := branch + " " + seg
		for _, w := range c.want {
			if !strings.Contains(all, w) {
				t.Errorf("%s: %q missing %q", c.name, all, w)
			}
		}
		if c.name == "clean" && seg != "" {
			t.Errorf("clean repo should have no status segment, got %q", seg)
		}
		if strings.Contains(seg, "\033[48;5;") {
			t.Errorf("%s: segment leaked background", c.name)
		}
	}
	_ = th
}

func TestRepoRowWidthStableSelected(t *testing.T) {
	m := testModel(0)
	entries := []repoEntry{{
		Info:   git.RepoInfo{Path: "/r/x/repo", Rel: "x/repo", Name: "repo"},
		Status: git.RepoStatus{Branch: "master", Modified: 1},
	}}
	m.rps.tree = buildRepoTree(entries)
	m.rps.refreshRows()
	for _, r := range m.rps.rows {
		a := m.renderRepoRow(r, false, false, 60)
		b := m.renderRepoRow(r, true, false, 60)
		if widthOf(stripANSI(a)) != widthOf(stripANSI(b)) {
			t.Fatalf("row width differs selected/unselected: %d vs %d", widthOf(stripANSI(a)), widthOf(stripANSI(b)))
		}
	}
}

func TestRepoPickerFilteredTitleAndGroupCount(t *testing.T) {
	m, _ := repoPickerModel(t)
	m.width, m.height = 100, 30
	// Unfiltered title shows the total.
	title := stripANSI(m.pageSpec().Title(m))
	if !strings.Contains(title, "repos") {
		t.Fatalf("unfiltered title = %q", title)
	}
	// Filter to one repository: title shows matched/total and group counts
	// reflect only the matching leaves.
	m.rps.filter = "proj1"
	m.rps.refreshRows()
	title = stripANSI(m.pageSpec().Title(m))
	if !strings.Contains(title, "1/") || !strings.Contains(title, " repos") {
		t.Fatalf("filtered title = %q, want matched/total repos", title)
	}
	for _, r := range m.rps.rows {
		if r.Node.IsDir && r.Node.RepoCnt > 1 {
			t.Fatalf("group %q RepoCnt = %d under filter, want <= 1", r.Node.Name, r.Node.RepoCnt)
		}
	}
	if got := m.rps.visibleRepoCount(); got != 1 {
		t.Fatalf("visibleRepoCount = %d, want 1", got)
	}
}

// TestRepoPickerReturnRestoresCursorRow guards that returning from an entered
// repository places the picker cursor on the row that was selected before
// entering, not back on the first row.
func TestRepoPickerReturnRestoresCursorRow(t *testing.T) {
	m, _ := repoPickerModel(t)
	// Move to the second repository leaf (not the first row, not a group dir).
	row := -1
	seen := 0
	for i, r := range m.rps.rows {
		if r.Node.Entry != nil {
			seen++
			if seen == 2 {
				row = i
				break
			}
		}
	}
	if row < 0 {
		t.Fatalf("setup: rows = %v", rowNames(m.rps.rows))
	}
	m.rps.cursor = row
	wantRel := m.rps.rows[row].Node.Rel
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = runCmd(nm.(model), cmd)
	if m.cur != pageTree {
		t.Fatalf("cur = %v, want pageTree", m.cur)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.cur != pageRepo {
		t.Fatalf("cur = %v, want pageRepo", m.cur)
	}
	if m.rps.cursor < 0 || m.rps.cursor >= len(m.rps.rows) {
		t.Fatalf("cursor out of range: %d/%d", m.rps.cursor, len(m.rps.rows))
	}
	if got := m.rps.rows[m.rps.cursor].Node.Rel; got != wantRel {
		t.Fatalf("returned cursor row = %q, want %q (cursor=%d)", got, wantRel, m.rps.cursor)
	}
}

// TestRepoPickerReturnClampsWhenAnchorGone guards that a remembered node that
// disappeared before returning does not leave the cursor out of range.
func TestRepoPickerReturnClampsWhenAnchorGone(t *testing.T) {
	m, _ := repoPickerModel(t)
	last := len(m.rps.rows) - 1
	m.rps.cursor = last
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	// Enter on a repo leaf unless the last row is a dir; use deterministic anchor instead.
	m = nm.(model)
	if m.cur != pageTree {
		for i := len(m.rps.rows) - 1; i >= 0; i-- {
			if m.rps.rows[i].Node.Entry != nil {
				m.rps.cursor = i
				nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
				m = runCmd(nm.(model), cmd)
				break
			}
		}
	}
	if m.cur != pageTree {
		t.Fatalf("setup: cur = %v", m.cur)
	}
	// Simulate the remembered node disappearing while inside the repo.
	m.rps.returnAnchorOK = true
	m.rps.returnAnchorRel = "gone/vanished"
	m.rps.returnAnchorDir = false
	m.rps.returnAnchorRow = 99
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.cur != pageRepo {
		t.Fatalf("cur = %v, want pageRepo", m.cur)
	}
	if m.rps.cursor < 0 || m.rps.cursor >= len(m.rps.rows) {
		t.Fatalf("cursor not clamped: %d/%d", m.rps.cursor, len(m.rps.rows))
	}
}
