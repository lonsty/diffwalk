package ui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/lonsty/diffwalk/internal/comment"
	"github.com/lonsty/diffwalk/internal/diff"
	"github.com/lonsty/diffwalk/internal/store"
)

// findNode returns the tree node for path, walking the visible rows.
func findNode(m model, path string) *diff.TreeNode {
	for _, r := range m.rows {
		if !r.Node.IsDir && r.Node.File != nil && r.Node.File.Path == path {
			return r.Node
		}
	}
	return nil
}

// TestOpenDiffReusesLoadedOutdatedSnapshot guards that opening a diff file
// reuses the outdated snapshot the last change-list reload computed for the
// same scope instead of re-reading every commented file with git show.
func TestOpenDiffReusesLoadedOutdatedSnapshot(t *testing.T) {
	repo, m := newModelRepo(t)
	m.actor = store.Actor{Name: "ann", Source: comment.SourceHuman}
	// Seed comments on both changed files so the snapshot covers more than
	// one commented file.
	m.cur = pageDiff
	m.diffPath = "a.txt"
	m.diffFile = &m.files[0]
	m.applyDiffLoaded(unifiedLines(), "")
	m.setComment(0, 2, "TWO", "check a")
	m.diffPath = "b.txt"
	m.applyDiffLoaded([]string{
		"@@ -1 +1 @@",
		"  1 ⋮    │beta",
		"    ⋮  1 │beta changed",
	}, "")
	m.setComment(0, 1, "beta changed", "check b")

	// Reload so the model carries the fresh snapshot for this range.
	m, err := New(repo, "HEAD", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	m.width, m.height = 100, 30
	if !m.hasLoadedOutdatedSnapshot(m.rangeKey()) {
		t.Fatalf("reloaded model should hold a snapshot (rangeScope=%q scope=%q)", m.rangeScope, m.rangeKey())
	}
	node := findNode(m, "a.txt")
	if node == nil {
		t.Fatal("a.txt row not found")
	}
	shows := 0
	repo.OnCommand = func(args []string) {
		if len(args) > 0 && args[0] == "show" {
			shows++
		}
	}
	cmd := m.openDiff(node)
	if cmd == nil {
		t.Fatal("openDiff returned no command")
	}
	m = runCmd(m, cmd)
	repo.OnCommand = nil
	if shows != 0 {
		t.Fatalf("opening a file started %d git show processes, want 0 (snapshot reuse)", shows)
	}
	if _, ok := m.commentFor(0, 2); !ok {
		t.Fatalf("comment lost after opening with reused snapshot: %+v", m.comments)
	}
}

// TestOpenDiffSeesExternalCommentAfterReload guards the reuse path stays
// correct when another process rewrites the file and the model reloads: the
// fresh reload snapshot still drives active/outdated classification on open.
func TestOpenDiffSeesExternalCommentAfterReload(t *testing.T) {
	repo, m := newModelRepo(t)
	m.actor = store.Actor{Name: "ann", Source: comment.SourceHuman}
	m.cur = pageDiff
	m.diffPath = "a.txt"
	m.diffFile = &m.files[0]
	m.applyDiffLoaded(unifiedLines(), "")
	m.setComment(0, 2, "TWO", "root")
	if err := os.WriteFile(filepath.Join(repo.Dir, "a.txt"), []byte("one\nTWO changed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	m, err := New(repo, "HEAD", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	m.width, m.height = 100, 30
	if !m.hasLoadedOutdatedSnapshot(m.rangeKey()) {
		t.Fatal("reloaded model should hold a snapshot")
	}
	node := findNode(m, "a.txt")
	if node == nil {
		t.Fatal("a.txt row not found")
	}
	cmd := m.openDiff(node)
	if cmd == nil {
		t.Fatal("openDiff returned no command")
	}
	m = runCmd(m, cmd)
	// The comment's quote no longer matches the rewritten line: outdated.
	if _, ok := m.commentFor(0, 2); ok {
		t.Fatalf("rewritten line comment should be outdated, still attached: %+v", m.comments)
	}
	// Re-opening after the reload reuses the snapshot without git show.
	shows := 0
	repo.OnCommand = func(args []string) {
		if len(args) > 0 && args[0] == "show" {
			shows++
		}
	}
	cmd = m.openDiff(node)
	m = runCmd(m, cmd)
	repo.OnCommand = nil
	if shows != 0 {
		t.Fatalf("second open started %d git show processes, want 0", shows)
	}
}

// TestOpenDiffDoesNotReuseSnapshotWithSessionOnlyComments guards that when the
// comment store is unavailable the reload snapshot never saw the session-only
// comments merged into memory, so opening a diff falls back to computing their
// outdated state instead of reusing the empty snapshot.
func TestOpenDiffDoesNotReuseSnapshotWithSessionOnlyComments(t *testing.T) {
	repo, _ := newModelRepo(t)
	blocker := filepath.Join(t.TempDir(), "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DIFFWALK_HOME", filepath.Join(blocker, "sub"))
	m, err := New(repo, "HEAD", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	m.width, m.height = 100, 30
	m.cur = pageDiff
	m.diffPath = "a.txt"
	m.diffFile = &m.files[0]
	m.applyDiffLoaded(unifiedLines(), "")
	m.setComment(0, 2, "TWO", "session only")
	c, ok := m.commentFor(0, 2)
	if !ok {
		t.Fatal("session comment not created")
	}
	if m.hasLoadedOutdatedSnapshot(m.rangeKey()) {
		t.Fatal("snapshot must not be reused while session-only comments exist")
	}
	// Rewrite the anchored line, then open the file: the session comment must
	// be rechecked and turn outdated via the fallback computation.
	if err := os.WriteFile(filepath.Join(repo.Dir, "a.txt"), []byte("one\nTWO changed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	node := findNode(m, "a.txt")
	if node == nil {
		t.Fatal("a.txt row not found")
	}
	cmd := m.openDiff(node)
	if cmd == nil {
		t.Fatal("openDiff returned no command")
	}
	m = runCmd(m, cmd)
	if !m.isOutdated("a.txt", c.ID) {
		t.Fatalf("session-only comment should be outdated after reopen: %+v", m.outdatedComments)
	}
}
