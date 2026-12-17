package ui

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/git"
)

// TestToggleReviewMarkDoesNotScaleGitCalls guards that toggling review marks
// only refreshes the changed file's fingerprint instead of re-hashing every
// reviewed file, so the git process count per keypress stays constant as the
// review grows.
func TestToggleReviewMarkDoesNotScaleGitCalls(t *testing.T) {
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
	const n = 40
	for i := 0; i < n; i++ {
		name := filepath.Join(dir, "file"+itoa(i)+".txt")
		if err := os.WriteFile(name, []byte("base\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	run("add", "-A")
	run("commit", "-qm", "one")
	for i := 0; i < n; i++ {
		name := filepath.Join(dir, "file"+itoa(i)+".txt")
		if err := os.WriteFile(name, []byte("changed\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	repo := git.Open(dir)
	m, err := New(repo, "HEAD", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	m.width, m.height = 100, 30
	if len(m.files) != n {
		t.Fatalf("files = %d, want %d", len(m.files), n)
	}
	// Mark all but one file reviewed through the tree.
	for i := 0; i < n-1; i++ {
		m.cursor = i
		nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{' '}})
		m = nm.(model)
	}
	// Measure git calls for one more toggle with n-1 reviewed files.
	var calls int
	repo.OnCommand = func(args []string) { calls++ }
	m.cursor = n - 1
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{' '}})
	m = nm.(model)
	// One file's fingerprint is at most 2 git calls (source side + target).
	if calls > 2 {
		t.Fatalf("toggle with %d reviewed files started %d git processes, want <= 2", n-1, calls)
	}
	// The mark and its fresh fingerprint were persisted.
	fp, ok := m.fingerprints[m.files[n-1].Path]
	if !ok || fp == "" {
		t.Fatalf("fingerprint for toggled file missing after persist: %q ok=%v", fp, ok)
	}
	repo.OnCommand = nil
}
