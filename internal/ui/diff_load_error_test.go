package ui

import (
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// TestDiffLoadErrorShowsReasonAndRetry guards that a failed diff load renders
// the error and a retry hint in the body and status bar instead of a blank
// page, and that r clears the error and retries.
func TestDiffLoadErrorShowsReasonAndRetry(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width, m.height = 100, 24
	m.diffPath = "a.txt"
	m.diffLoading = true

	nm, _ := m.Update(diffLoadedMsg{path: "a.txt", gen: m.diffGen, scope: m.rangeKey(), err: errors.New("boom")})
	m = nm.(model)
	if m.diffErr != "boom" {
		t.Fatalf("diffErr = %q, want boom", m.diffErr)
	}
	out := stripANSI(m.View())
	if !strings.Contains(out, "diff failed: boom") {
		t.Fatalf("body should show the failure reason:\n%s", out)
	}
	if !strings.Contains(out, "r retry") {
		t.Fatalf("body should show the retry hint:\n%s", out)
	}
	if strings.Contains(out, "no changes in this file") {
		t.Fatalf("failed load must not show the empty-file message:\n%s", out)
	}
	if got, _ := m.statusBarText(); !strings.Contains(got, "diff failed: boom") {
		t.Fatalf("status bar = %q, want diff failed: boom", got)
	}
	// The footer carries the error and keeps the tail.
	foot := footerOf(m)
	if !strings.Contains(foot, "diff failed: boom") {
		t.Fatalf("footer should show the error: %q", foot)
	}

	// r clears the error and starts a new load.
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	m = nm.(model)
	if m.diffErr != "" {
		t.Fatalf("r should clear diffErr, got %q", m.diffErr)
	}
	if !m.diffLoading || cmd == nil {
		t.Fatalf("r should start a retry load: loading=%v cmd=%v", m.diffLoading, cmd != nil)
	}
	if strings.Contains(stripANSI(m.View()), "diff failed") {
		t.Fatal("retry load should not keep showing the old error")
	}

	// A successful load clears the previous error.
	m.diffErr = "stale"
	nm, _ = m.Update(diffLoadedMsg{path: "a.txt", gen: m.diffGen, scope: m.rangeKey()})
	m = nm.(model)
	if m.diffErr != "" {
		t.Fatalf("successful load should clear diffErr, got %q", m.diffErr)
	}
	// Closing the diff clears it too.
	m.diffErr = "stale"
	m.closeDiff()
	if m.diffErr != "" {
		t.Fatalf("closeDiff should clear diffErr, got %q", m.diffErr)
	}
}

// TestDiffErrClearedWhenSwitchingFilesOrRange guards that a stale diff error
// does not leak onto another file: opening a file or reloading for a changed
// range clears the error.
func TestDiffErrClearedWhenSwitchingFilesOrRange(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 24
	m.cur = pageDiff
	m.diffPath = "a.txt"
	m.diffErr = "file a failed"
	m.diffLoading = false

	// Scope-mismatch drop clears the stale error.
	m.diffGen = 3
	nm, _ := m.Update(diffLoadedMsg{path: "a.txt", gen: 3, scope: "other-range"})
	m = nm.(model)
	if m.diffErr != "" {
		t.Fatalf("scope-mismatch drop should clear diffErr, got %q", m.diffErr)
	}

	// openDiff clears a previous error.
	m.diffErr = "old"
	m.cursor = firstFileRow(m)
	node := m.rows[m.cursor].Node
	m.openDiff(node)
	if m.diffErr != "" {
		t.Fatalf("openDiff should clear diffErr, got %q", m.diffErr)
	}

	// A reload while the diff is showing clears the error and reloads.
	m.diffErr = "old"
	nm, _ = m.Update(reloadMsg{gen: m.reloadGen, files: m.files, source: m.source, target: m.target, scope: m.rangeKey(), fingerprints: m.fingerprints})
	m = nm.(model)
	if m.diffErr != "" {
		t.Fatalf("reload refresh should clear diffErr, got %q", m.diffErr)
	}
}
