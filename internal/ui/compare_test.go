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

// divergedRepo builds master with base.txt, then two branches that both
// change different things: source changes shared.txt, target changes base.txt.
func divergedRepo(t *testing.T) model {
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
	write := func(name, body string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	run("init", "-q")
	write("shared.txt", "a\n")
	write("base.txt", "base\n")
	run("add", "-A")
	run("commit", "-qm", "base")
	run("checkout", "-qb", "source")
	write("shared.txt", "source-change\n")
	run("commit", "-qam", "source change")
	run("checkout", "-q", "master")
	run("checkout", "-qb", "target")
	write("base.txt", "target-change\n")
	run("commit", "-qam", "target change")
	run("checkout", "-q", "master")

	repo := git.Open(dir)
	m, err := New(repo, "source", DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	m.SetTarget("target")
	if err := m.Reload(); err != nil {
		t.Fatal(err)
	}
	m.width, m.height = 100, 30
	return m
}

func filePaths(m model) map[string]bool {
	out := map[string]bool{}
	for _, f := range m.files {
		out[f.Path] = true
	}
	return out
}

func TestCompareDefaultsToTwoDot(t *testing.T) {
	m := divergedRepo(t)
	if m.compare != git.CompareTwoDot {
		t.Fatalf("default compare = %v, want two-dot", m.compare)
	}
	paths := filePaths(m)
	if !paths["shared.txt"] || !paths["base.txt"] {
		t.Fatalf("two-dot files = %v, want shared.txt and base.txt", paths)
	}
	if !strings.Contains(stripANSI(m.View()), "2-dot") {
		t.Fatalf("tree title should show the compare mode:\n%s", stripANSI(m.View()))
	}
}

func TestCompareKeySwitchesMode(t *testing.T) {
	m := divergedRepo(t)
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'c'}})
	m = runCmd(nm.(model), cmd)
	if m.compare != git.CompareThreeDot {
		t.Fatalf("compare = %v, want three-dot after c", m.compare)
	}
	paths := filePaths(m)
	if paths["shared.txt"] || !paths["base.txt"] {
		t.Fatalf("three-dot files = %v, want only base.txt", paths)
	}
	if !strings.Contains(stripANSI(m.View()), "3-dot") {
		t.Fatalf("tree title should show 3-dot:\n%s", stripANSI(m.View()))
	}
	if m.notice != "" {
		t.Fatalf("compare switch should not add a notice, got %q", m.notice)
	}
	// Clicking c again returns to two-dot.
	nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'c'}})
	m = runCmd(nm.(model), cmd)
	if m.compare != git.CompareTwoDot {
		t.Fatalf("compare = %v, want two-dot after second c", m.compare)
	}
	if !filePaths(m)["shared.txt"] {
		t.Fatalf("two-dot files = %v, want shared.txt back", filePaths(m))
	}
}

func TestCompareKeyFromDiffReturnsToTree(t *testing.T) {
	m := divergedRepo(t)
	m.cursor = firstFileRow(m)
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = runCmd(nm.(model), cmd)
	if m.cur != pageDiff {
		t.Fatalf("cur = %v, want diff", m.cur)
	}
	nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'c'}})
	m = runCmd(nm.(model), cmd)
	if m.cur != pageTree {
		t.Fatalf("cur = %v, want tree after c in diff", m.cur)
	}
	if m.compare != git.CompareThreeDot {
		t.Fatalf("compare = %v, want three-dot", m.compare)
	}
}

func TestCompareOptionSelectsMode(t *testing.T) {
	dir := t.TempDir()
	run := func(args ...string) {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("init", "-q")
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("one\n"), 0o644)
	run("add", "-A")
	run("commit", "-qm", "one")

	opts := DefaultOptions()
	opts.Compare = git.CompareThreeDot
	m, err := New(git.Open(dir), "HEAD", opts)
	if err != nil {
		t.Fatal(err)
	}
	if m.compare != git.CompareThreeDot {
		t.Fatalf("compare = %v, want three-dot from options", m.compare)
	}

	t.Setenv("DIFFWALK_COMPARE", "three-dot")
	if got := OptionsFromEnv().Compare; got != git.CompareThreeDot {
		t.Fatalf("OptionsFromEnv compare = %v, want three-dot", got)
	}
	t.Setenv("DIFFWALK_COMPARE", "")
	if got := OptionsFromEnv().Compare; got != git.CompareTwoDot {
		t.Fatalf("OptionsFromEnv default compare = %v, want two-dot", got)
	}
}

func TestReviewStoreModeIsolation(t *testing.T) {
	repo, _ := setupStoreRepo(t)
	src, dst := git.Ref{Branch: "HEAD"}, git.Ref{}
	paths := []string{"a.txt"}
	s := NewReviewStore(repo)
	fps := fingerprintsFor(repo, src, dst, paths)
	s.SaveMarks(keyFor(repo, git.CompareTwoDot, src, dst), "", git.CompareTwoDot, "", map[string]bool{"a.txt": true}, nil, paths, fps)

	if got := s.Load(keyFor(repo, git.CompareThreeDot, src, dst), paths, fps); got["a.txt"] {
		t.Fatalf("two-dot mark leaked into three-dot")
	}
	if got := s.Load(keyFor(repo, git.CompareTwoDot, src, dst), paths, fps); !got["a.txt"] {
		t.Fatalf("two-dot mark not restored")
	}
}
