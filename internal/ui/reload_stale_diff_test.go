package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/diff"
)

// TestReloadClosesDiffWhenFileLeftChangeSet guards that a reload landing while
// the diff page shows a file that is no longer in the change set closes the
// diff, returns to the tree and reports the file as gone instead of leaving an
// empty "no changes" diff page open.
func TestReloadClosesDiffWhenFileLeftChangeSet(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 30
	// Open the first file's diff.
	m.cursor = firstFileRow(m)
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = runCmd(nm.(model), cmd)
	if m.cur != pageDiff || m.diffPath == "" {
		t.Fatalf("setup: cur=%v diffPath=%q", m.cur, m.diffPath)
	}
	gone := m.diffPath

	// A reload completes with a file list that no longer contains the shown
	// file (it was reverted while the diff page was open).
	var remaining []diff.FileEntry
	for _, f := range m.files {
		if f.Path != gone {
			remaining = append(remaining, f)
		}
	}
	nm, cmd = m.Update(reloadMsg{
		gen: m.reloadGen, files: remaining,
		source: m.source, target: m.target, scope: m.rangeKey(),
		baseCommit: m.baseCommit, fingerprints: m.fingerprints,
		storedMarks: m.savedMarks,
	})
	m = nm.(model)
	if cmd != nil {
		t.Fatal("closing a stale diff must not start a reload of the gone file")
	}
	if m.cur != pageTree {
		t.Fatalf("cur = %v, want pageTree after the diff file left the change set", m.cur)
	}
	if m.diffPath != "" || m.diffLines != nil || m.diffLoading {
		t.Fatalf("diff state should be cleared: path=%q lines=%d loading=%v", m.diffPath, len(m.diffLines), m.diffLoading)
	}
	if !strings.Contains(m.notice, gone+" is no longer in the change set") {
		t.Fatalf("notice = %q, want no-longer-in-change-set message for %s", m.notice, gone)
	}
	// The tree cursor stays in range after closing.
	if m.cursor < 0 || m.cursor >= len(m.rows) {
		t.Fatalf("cursor %d out of range for %d rows", m.cursor, len(m.rows))
	}
	// The status bar surfaces the notice on the tree page.
	if got, _ := m.statusBarText(); !strings.Contains(got, gone+" is no longer in the change set") {
		t.Fatalf("status bar = %q, want the gone-file notice", got)
	}
}

// TestReloadKeepsDiffWhenFileStillPresent guards the existing behavior: a
// reload whose file list still contains the shown file refreshes its diff.
func TestReloadKeepsDiffWhenFileStillPresent(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 30
	m.cursor = firstFileRow(m)
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = runCmd(nm.(model), cmd)
	if m.cur != pageDiff || m.diffPath == "" {
		t.Fatalf("setup: cur=%v diffPath=%q", m.cur, m.diffPath)
	}
	shown := m.diffPath
	nm, cmd = m.Update(reloadMsg{
		gen: m.reloadGen, files: m.files,
		source: m.source, target: m.target, scope: m.rangeKey(),
		baseCommit: m.baseCommit, fingerprints: m.fingerprints,
		storedMarks: m.savedMarks,
	})
	m = nm.(model)
	if cmd == nil {
		t.Fatal("reload while the diff file still exists should refresh the diff")
	}
	if m.cur != pageDiff || m.diffPath != shown || !m.diffLoading {
		t.Fatalf("diff should stay and reload: cur=%v path=%q loading=%v", m.cur, m.diffPath, m.diffLoading)
	}
}
