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

func newModelRepo(t *testing.T) (*git.Repository, model) {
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
		full := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("a.txt", "one\ntwo\n")
	write("b.txt", "beta\n")
	run("add", "-A")
	run("commit", "-qm", "one")
	write("a.txt", "one\nTWO\n")
	write("b.txt", "beta changed\n")

	repo := git.Open(dir)
	m, err := New(repo, "HEAD", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	m.width, m.height = 100, 30
	return repo, m
}

// runCmd drains a tea.Cmd synchronously, as the preview tool does.
func runCmd(m model, cmd tea.Cmd) model {
	for cmd != nil {
		msg := cmd()
		if msg == nil {
			break
		}
		var nm tea.Model
		nm, cmd = m.Update(msg)
		m = nm.(model)
	}
	return m
}

func firstFileRow(m model) int {
	for i, r := range m.rows {
		if !r.Node.IsDir {
			return i
		}
	}
	return 0
}

func TestOpenDiffMarksReviewedAndPersists(t *testing.T) {
	repo, m := newModelRepo(t)
	m.cursor = firstFileRow(m)
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = runCmd(nm.(model), cmd)
	if m.cur != pageDiff {
		t.Fatalf("cur = %v, want diff", m.cur)
	}
	if !m.diffFile.Reviewed {
		t.Fatalf("opening diff should mark the file reviewed")
	}

	// A new model over the same repo restores the mark.
	m2, err := New(repo, "HEAD",
		Options{Theme: DefaultOptions().Theme, Icons: false})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, f := range m2.files {
		if f.Path == m.diffPath && f.Reviewed {
			found = true
		}
	}
	if !found {
		t.Fatalf("review mark for %q not restored", m.diffPath)
	}
}

func TestAsyncReload(t *testing.T) {
	_, m := newModelRepo(t)
	before := len(m.files)
	// Add another change on disk, then refresh asynchronously.
	dir := m.repo.Dir
	if err := os.WriteFile(filepath.Join(dir, "c.txt"), []byte("new\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	m = nm.(model)
	if !m.reloading {
		t.Fatalf("reload should set reloading state")
	}
	if cmd == nil {
		t.Fatalf("reload should return a command")
	}
	m = runCmd(m, cmd)
	if m.reloading {
		t.Fatalf("reloading should clear after message")
	}
	if len(m.files) != before+1 {
		t.Fatalf("files = %d, want %d", len(m.files), before+1)
	}
}

func TestAsyncReloadDropsStaleResult(t *testing.T) {
	_, m := newModelRepo(t)
	m.reloadGen = 5
	nm, _ := m.Update(reloadMsg{gen: 4, files: nil})
	mm := nm.(model)
	if len(mm.files) == 0 {
		t.Fatalf("stale reload result must be dropped")
	}
}

func TestReloadErrorIsShown(t *testing.T) {
	_, m := newModelRepo(t)
	nm, _ := m.Update(reloadMsg{gen: m.reloadGen, err: os.ErrPermission})
	mm := nm.(model)
	if mm.listErr == "" {
		t.Fatalf("reload error should be stored for display")
	}
	if !strings.Contains(stripANSI(mm.viewTree()), "git failed") {
		t.Fatalf("tree view should show git failure")
	}
}

func TestPickerFuzzySearch(t *testing.T) {
	repo, _ := newModelRepo(t)
	// Create branches to search.
	for _, name := range []string{"feature/retro_review-workflow", "other"} {
		cmd := exec.Command("git", "branch", name)
		cmd.Dir = repo.Dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("branch %s: %v\n%s", name, err, out)
		}
	}
	m, err := New(repo, "HEAD", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	m.width, m.height = 100, 30
	m.picker = newPicker(m, targetSource)
	m.cur = pagePicker
	if len(m.picker.branches) < 3 {
		t.Fatalf("branches = %d, want >=3", len(m.picker.branches))
	}
	// "/" enters search; typing chars filters and does not trigger s/t.
	for _, k := range []string{"/", "r", "t", "w"} {
		nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)})
		m = nm.(model)
	}
	if m.picker.editing != targetSource {
		t.Fatalf("typing t in search changed editing side")
	}
	vis := m.picker.visibleBranches()
	if len(vis) == 0 || vis[0].ref.Branch != "feature/retro_review-workflow" {
		t.Fatalf("visible = %+v", vis)
	}
	// esc leaves search first
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.picker.searching || m.picker.filter != "" {
		t.Fatalf("esc should clear search before closing")
	}
	if m.cur != pagePicker {
		t.Fatalf("first esc must keep the picker open")
	}
}

func TestPickerSelectBranchAndReload(t *testing.T) {
	repo, m := newModelRepo(t)
	cmd := exec.Command("git", "branch", "side")
	cmd.Dir = repo.Dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("branch side: %v\n%s", err, out)
	}
	m.picker = newPicker(m, targetHead)
	m.cur = pagePicker
	// put cursor on "side" in the branch column
	for i, it := range m.picker.branches {
		if it.ref.Branch == "side" {
			m.picker.bcursor = i
		}
	}
	m.picker.loadCommits()
	m.picker.col = 0
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if m.cur != pageTree {
		t.Fatalf("enter on a branch should finish picking")
	}
	if m.target.Branch != "side" {
		t.Fatalf("target = %q, want side", m.target.Branch)
	}
}

func TestMouseWheelAndDoubleClick(t *testing.T) {
	_, m := newModelRepo(t)
	m.cursor = 0
	nm, _ := m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelDown, X: 1, Y: 5})
	m = nm.(model)
	if m.cursor == 0 {
		t.Fatalf("wheel down should move the cursor")
	}

	// Double-click on the first file row opens the diff.
	row := firstFileRow(m)
	m.cursor = 0
	m.offset = 0
	// bubbletea Y is 0-based: title=0, rule=1, root=2, first row=3.
	y := row + 3
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 5, Y: y})
	m = nm.(model)
	nm, cmd := m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 5, Y: y})
	m = runCmd(nm.(model), cmd)
	if m.cur != pageDiff {
		t.Fatalf("double click should open diff, cur=%v", m.cur)
	}
}

func TestMouseWheelDoesNotKeepCursorOutOfView(t *testing.T) {
	_, m := newModelRepo(t)
	m.height = 10
	nm, _ := m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelDown, X: 1, Y: 5})
	m = nm.(model)
	if m.offset != m.calcViewport() {
		t.Fatalf("viewport not synced after wheel: offset=%d calc=%d", m.offset, m.calcViewport())
	}
}
