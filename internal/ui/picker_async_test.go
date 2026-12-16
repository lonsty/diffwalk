package ui

import (
	"os/exec"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestPickerCommitCacheAvoidsRepeatGit(t *testing.T) {
	repo, m := newModelRepo(t)
	for _, name := range []string{"other1", "other2"} {
		cmd := exec.Command("git", "branch", name)
		cmd.Dir = repo.Dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("branch %s: %v\n%s", name, err, out)
		}
	}
	nm, cmd := m.openPicker(targetSource)
	m = nm.(model)
	m = runCmd(m, cmd)
	if m.picker.commitsLoading || len(m.picker.commits) == 0 {
		t.Fatalf("initial commit load should complete: loading=%v commits=%d", m.picker.commitsLoading, len(m.picker.commits))
	}
	firstBranch := m.picker.branch
	if m.picker.commitCache[firstBranch] == nil {
		t.Fatalf("commit cache missing for %q", firstBranch)
	}
	// Move away and back in the branch column: the cached branch must be
	// filled synchronously with no new fetch started (commitGen unchanged, no
	// command returned).
	m.picker.col = 0
	nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	m = nm.(model)
	m = runCmd(m, cmd)
	genBefore := m.picker.genForTest()
	for m.picker.branch != firstBranch && m.picker.bcursor > 0 {
		nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'k'}})
		m = nm.(model)
		if cmd != nil {
			t.Fatalf("moving back to cached branch %q should not start a fetch", firstBranch)
		}
	}
	if m.picker.branch != firstBranch {
		t.Fatalf("did not return to %q, at %q", firstBranch, m.picker.branch)
	}
	if m.picker.genForTest() != genBefore {
		t.Fatalf("cache hit changed commitGen %d -> %d", genBefore, m.picker.genForTest())
	}
	if len(m.picker.commits) == 0 || m.picker.commitsLoading {
		t.Fatalf("cached branch commits not restored: loading=%v commits=%d", m.picker.commitsLoading, len(m.picker.commits))
	}
}

func (p *pickerState) genForTest() int { return p.commitGen }
