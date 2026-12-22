package ui

import (
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// TestYaziKeyMissingShowsInstallNotice verifies v on the tree and diff pages
// leaves the page untouched and explains how to get yazi when it is missing.
func TestYaziKeyMissingShowsInstallNotice(t *testing.T) {
	oldLook := yaziLookPath
	t.Cleanup(func() { yaziLookPath = oldLook })
	yaziLookPath = func(string) (string, error) { return "", errors.New("not found") }

	_, tm := newModelRepo(t)
	tm.width, tm.height = 100, 30
	beforeCursor := tm.cursor
	nm, cmd := tm.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'v'}})
	tm = nm.(model)
	if cmd != nil {
		t.Fatalf("missing yazi must not return a command, got %T", cmd)
	}
	if tm.notice != "yazi not found · install yazi to browse all files" {
		t.Fatalf("tree notice = %q", tm.notice)
	}
	if tm.cur != pageTree || tm.cursor != beforeCursor {
		t.Fatalf("tree state changed on missing yazi: cur=%v cursor=%d", tm.cur, tm.cursor)
	}
	if !strings.Contains(stripANSI(tm.viewTree()), "yazi not found · install yazi to browse all files") {
		t.Fatalf("tree footer should show the install notice:\n%s", stripANSI(tm.viewTree()))
	}

	dm := diffModelWithLines(t, unifiedLines())
	dm.width, dm.height = 100, 30
	dm.diffCur = 1
	nm, cmd = dm.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'v'}})
	dm = nm.(model)
	if cmd != nil {
		t.Fatalf("missing yazi in diff must not return a command, got %T", cmd)
	}
	if dm.notice != "yazi not found · install yazi to browse all files" {
		t.Fatalf("diff notice = %q", dm.notice)
	}
	if dm.cur != pageDiff || dm.diffCur != 1 {
		t.Fatalf("diff state changed on missing yazi: cur=%v diffCur=%d", dm.cur, dm.diffCur)
	}
}

// TestYaziKeyRunsExecProcessWithRepoRoot verifies v builds an ExecProcess
// command rooted at the repository directory when yazi is available, without
// changing page state.
func TestYaziKeyRunsExecProcessWithRepoRoot(t *testing.T) {
	oldLook := yaziLookPath
	t.Cleanup(func() { yaziLookPath = oldLook })
	var looked string
	yaziLookPath = func(name string) (string, error) {
		looked = name
		return "/fake/bin/yazi", nil
	}

	repo, tm := newModelRepo(t)
	tm.width, tm.height = 100, 30
	nm, cmd := tm.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'v'}})
	tm = nm.(model)
	if looked != "yazi" {
		t.Fatalf("looked up %q, want yazi", looked)
	}
	if cmd == nil {
		t.Fatal("v with yazi available must return a command")
	}
	if tm.notice != "" {
		t.Fatalf("notice = %q, want empty", tm.notice)
	}
	if tm.cur != pageTree {
		t.Fatalf("v changed page to %v", tm.cur)
	}
	c := newYaziCmd("/fake/bin/yazi", repo.Dir)
	if c.Dir != repo.Dir || len(c.Args) != 2 || c.Args[0] != "/fake/bin/yazi" || c.Args[1] != repo.Dir {
		t.Fatalf("yazi cmd = dir %q args %v, want repo %q", c.Dir, c.Args, repo.Dir)
	}
}

// TestYaziDonePreservesStateAndReenablesMouse verifies the ExecProcess exit
// callback clears the notice on success, reports exit failures but keeps the
// current page state, and turns mouse reporting back on.
func TestYaziDonePreservesStateAndReenablesMouse(t *testing.T) {
	dm := diffModelWithLines(t, unifiedLines())
	dm.width, dm.height = 100, 30
	dm.diffCur = 2
	dm.notice = "stale"

	nm, cmd := dm.Update(yaziDoneMsg{})
	dm = nm.(model)
	if dm.notice != "" {
		t.Fatalf("successful exit should clear notice, got %q", dm.notice)
	}
	if cmd == nil {
		t.Fatal("yazi exit should re-enable mouse reporting")
	}
	if _, ok := cmd().(tea.Msg); !ok {
		t.Fatal("mouse re-enable command returned no message")
	}
	if dm.cur != pageDiff || dm.diffCur != 2 || dm.diffPath != "a.txt" {
		t.Fatalf("yazi exit changed diff state: cur=%v diffCur=%d path=%q", dm.cur, dm.diffCur, dm.diffPath)
	}

	nm, _ = dm.Update(yaziDoneMsg{err: errors.New("boom")})
	dm = nm.(model)
	if !strings.Contains(dm.notice, "yazi failed: boom") {
		t.Fatalf("failed exit notice = %q", dm.notice)
	}
	if !strings.Contains(stripANSI(dm.viewDiff()), "yazi failed: boom") {
		t.Fatalf("failed exit should be visible in the footer:\n%s", stripANSI(dm.viewDiff()))
	}
}

// TestYaziKeyInHelpAndUsage verifies the keymap table exposes v on both pages
// in the help page, --help and README source.
func TestYaziKeyInHelpAndUsage(t *testing.T) {
	m := testModel(0)
	help := stripANSI(strings.Join(m.helpLines(), "\n"))
	if !strings.Contains(help, "browse all files in the current head with yazi") {
		t.Fatalf("help page missing yazi key:\n%s", help)
	}
	usage := KeymapUsageText()
	if !strings.Contains(usage, "browse all files in the current head with yazi") {
		t.Fatalf("--help missing yazi key:\n%s", usage)
	}
}
