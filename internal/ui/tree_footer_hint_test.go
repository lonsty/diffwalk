package ui

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/diff"
	"github.com/lonsty/diffwalk/internal/git"
)

// treeModelWithDir builds a repo model whose change set has a directory
// (pkg/) containing a file plus a top-level file, so the tree has both a
// directory row and a file row.
func treeModelWithDir(t *testing.T) model {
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
	write("a.txt", "one\n")
	write("pkg/b.txt", "two\n")
	run("add", "-A")
	run("commit", "-qm", "one")
	write("a.txt", "one changed\n")
	write("pkg/b.txt", "two changed\n")

	repo := git.Open(dir)
	m, err := New(repo, "HEAD", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	m.width, m.height = 120, 30
	return m
}

// TestTreeFooterSpaceHintFollowsCursor checks that the tree page's idle footer
// shows "Space reviewed" on a file row and "Space fold" on a directory row,
// falling back to "reviewed" when the tree is empty, while Space still folds a
// directory without changing any reviewed mark.
func TestTreeFooterSpaceHintFollowsCursor(t *testing.T) {
	m := treeModelWithDir(t)

	dirRow := -1
	fileRow := -1
	for i, r := range m.rows {
		if r.Node == nil {
			continue
		}
		if r.Node.IsDir && dirRow < 0 {
			dirRow = i
		}
		if !r.Node.IsDir && fileRow < 0 {
			fileRow = i
		}
	}
	if dirRow < 0 || fileRow < 0 {
		t.Fatalf("setup: dirRow=%d fileRow=%d, need both", dirRow, fileRow)
	}

	// File row hint.
	m.cursor = fileRow
	hint := stripANSI(m.pageSpec().Hint(m))
	if !strings.Contains(hint, "Space reviewed") {
		t.Fatalf("file row hint = %q, want Space reviewed", hint)
	}
	if strings.Contains(hint, "Space fold") {
		t.Fatalf("file row hint must not say fold: %q", hint)
	}

	// Directory row hint.
	m.cursor = dirRow
	hint = stripANSI(m.pageSpec().Hint(m))
	if !strings.Contains(hint, "Space fold") {
		t.Fatalf("dir row hint = %q, want Space fold", hint)
	}
	if strings.Contains(hint, "Space reviewed") {
		t.Fatalf("dir row hint must not say reviewed: %q", hint)
	}

	// Space on the directory still folds it and does not review any file.
	cur := m.currentNode()
	if cur == nil || !cur.IsDir {
		t.Fatalf("setup: cursor node = %+v, want directory", cur)
	}
	wasExpanded := cur.Expanded
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeySpace})
	m = nm.(model)
	if m.currentNode().Expanded == wasExpanded {
		t.Fatal("Space on a directory should toggle its fold state")
	}
	for _, f := range m.files {
		if f.Reviewed {
			t.Fatalf("Space on a directory must not mark %s reviewed", f.Path)
		}
	}

	// Empty tree / invalid cursor falls back to reviewed.
	m.rows = nil
	m.cursor = -1
	if hint := stripANSI(m.pageSpec().Hint(m)); !strings.Contains(hint, "Space reviewed") {
		t.Fatalf("empty tree hint = %q, want Space reviewed fallback", hint)
	}

	// Synthetic directory-only tree also reports fold.
	m.rows = []diff.Row{{Node: &diff.TreeNode{Name: "pkg", Path: "pkg", IsDir: true, Expanded: true}}}
	m.cursor = 0
	if hint := stripANSI(m.pageSpec().Hint(m)); !strings.Contains(hint, "Space fold") {
		t.Fatalf("synthetic dir hint = %q, want Space fold", hint)
	}

	// Filter input mode takes priority over the row context hint.
	m.filterMode = true
	if hint := stripANSI(m.pageSpec().Hint(m)); !strings.Contains(hint, "filter") {
		t.Fatalf("filter input hint = %q, want filter context", hint)
	}
}

// TestTreeFooterSpaceHintKeepsTailAtNarrowWidth checks that the
// context-dependent Space hint keeps the tree footer's right tail within the
// terminal width on narrow screens.
func TestTreeFooterSpaceHintKeepsTailAtNarrowWidth(t *testing.T) {
	m := treeModelWithDir(t)
	m.width, m.height = 60, 20
	dirRow := -1
	for i, r := range m.rows {
		if r.Node != nil && r.Node.IsDir {
			dirRow = i
			break
		}
	}
	if dirRow < 0 {
		t.Fatal("setup: no directory row")
	}
	m.cursor = dirRow
	foot := footerOf(m)
	if vw(foot) > m.width {
		t.Fatalf("footer width %d exceeds terminal width %d: %q", vw(foot), m.width, foot)
	}
	if tail := strings.TrimSpace(stripANSI(m.pageSpec().Tail(m))); tail != "" && !strings.Contains(foot, tail) {
		t.Fatalf("footer should keep tail %q: %q", tail, foot)
	}
}
