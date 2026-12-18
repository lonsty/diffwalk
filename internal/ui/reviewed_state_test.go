package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/git"
)

// markFileReviewed toggles the reviewed mark of the first file row via space.
func markFileReviewed(t *testing.T, m model) model {
	t.Helper()
	row := firstFileRow(m)
	m.cursor = row
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{' '}})
	return nm.(model)
}

// reviewedPath returns the first file path and whether it is reviewed.
func firstFilePath(t *testing.T, m model) string {
	t.Helper()
	if len(m.files) == 0 {
		t.Fatal("no files in change set")
	}
	return m.files[0].Path
}

func fileReviewed(m model, path string) bool {
	for _, f := range m.files {
		if f.Path == path {
			return f.Reviewed
		}
	}
	return false
}

func TestReviewedFileInvalidatedOnReloadAfterChange(t *testing.T) {
	repo, m := newModelRepo(t)
	m = markFileReviewed(t, m)
	path := firstFilePath(t, m)
	if !fileReviewed(m, path) {
		t.Fatalf("setup: %s not reviewed", path)
	}
	// Change the file content after review.
	if err := os.WriteFile(filepath.Join(repo.Dir, path), []byte("content changed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	m = runCmd(nm.(model), cmd)
	if fileReviewed(m, path) {
		t.Fatalf("reviewed mark survived content change after r reload for %s", path)
	}
}

func TestReviewedFileKeptOnReloadWhenUnchanged(t *testing.T) {
	_, m := newModelRepo(t)
	m = markFileReviewed(t, m)
	path := firstFilePath(t, m)
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	m = runCmd(nm.(model), cmd)
	if !fileReviewed(m, path) {
		t.Fatalf("reviewed mark lost on reload although %s did not change", path)
	}
}

func TestReviewedFileInvalidatedOnSyncReloadAfterChange(t *testing.T) {
	repo, m := newModelRepo(t)
	m = markFileReviewed(t, m)
	path := firstFilePath(t, m)
	if !fileReviewed(m, path) {
		t.Fatalf("setup: %s not reviewed", path)
	}
	if err := os.WriteFile(filepath.Join(repo.Dir, path), []byte("changed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := m.Reload(); err != nil {
		t.Fatal(err)
	}
	if fileReviewed(m, path) {
		t.Fatalf("reviewed mark survived content change after Reload() for %s", path)
	}
}

func TestReviewedMarkNotCarriedAcrossRangeChange(t *testing.T) {
	repo, m := newModelRepo(t)
	m = markFileReviewed(t, m)
	path := firstFilePath(t, m)
	if !fileReviewed(m, path) {
		t.Fatalf("setup: %s not reviewed", path)
	}
	// Switching target to a different ref starts a new range: the in-memory
	// mark must not carry across (the new range has no stored mark for it).
	m.SetTarget("HEAD")
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	m = runCmd(nm.(model), cmd)
	if fileReviewed(m, path) {
		t.Fatalf("reviewed mark leaked into a new target range for %s", path)
	}
	_ = repo
}

func TestReviewedMarkNotCarriedAcrossCompareModeChange(t *testing.T) {
	_, m := newModelRepo(t)
	m = markFileReviewed(t, m)
	path := firstFilePath(t, m)
	if !fileReviewed(m, path) {
		t.Fatalf("setup: %s not reviewed", path)
	}
	// Switch compare mode through the tree 'c' key and reload.
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'c'}})
	m = runCmd(nm.(model), cmd)
	if fileReviewed(m, path) {
		t.Fatalf("reviewed mark leaked into three-dot range for %s", path)
	}
	// Switch back: the original range's persisted mark is restored by
	// fingerprint.
	nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'c'}})
	m = runCmd(nm.(model), cmd)
	if !fileReviewed(m, path) {
		t.Fatalf("reviewed mark not restored when switching back to the original range for %s", path)
	}
}

func TestDiffPageRefreshInvalidatesReviewedFile(t *testing.T) {
	repo, m := newModelRepo(t)
	// Mark a.txt reviewed through the tree, then open its diff page.
	m = markFileReviewed(t, m)
	path := firstFilePath(t, m)
	if !fileReviewed(m, path) {
		t.Fatalf("setup: %s not reviewed", path)
	}
	m.cursor = firstFileRow(m)
	// Opening the diff page loads the file (and confirms its fingerprint).
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = runCmd(nm.(model), cmd)
	if m.cur != pageDiff {
		t.Fatalf("cur = %v, want diff", m.cur)
	}
	if !fileReviewed(m, path) {
		t.Fatalf("opening the diff should keep %s reviewed", path)
	}
	// Change the file content while on the diff page, then refresh with r.
	if err := os.WriteFile(filepath.Join(repo.Dir, path), []byte("changed on disk\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	m = runCmd(nm.(model), cmd)
	if fileReviewed(m, path) {
		t.Fatalf("diff page r refresh should invalidate changed %s", path)
	}
	if !strings.Contains(m.notice, "review invalidated") {
		t.Fatalf("notice = %q, want review invalidated notice", m.notice)
	}
	// The fingerprint snapshot moved to the new content.
	if got := m.fingerprints[path]; got == "" {
		t.Fatalf("fingerprint snapshot for %s not recorded after refresh", path)
	}
}

func TestDiffPageRefreshKeepsReviewedWhenUnchanged(t *testing.T) {
	_, m := newModelRepo(t)
	m = markFileReviewed(t, m)
	path := firstFilePath(t, m)
	m.cursor = firstFileRow(m)
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = runCmd(nm.(model), cmd)
	nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	m = runCmd(nm.(model), cmd)
	if !fileReviewed(m, path) {
		t.Fatalf("unchanged file %s lost its reviewed mark on diff r refresh", path)
	}
	if strings.Contains(m.notice, "review invalidated") {
		t.Fatalf("unexpected invalidation notice: %q", m.notice)
	}
}

func TestOpenDiffMarksUnreviewedFileReviewedAfterLoad(t *testing.T) {
	repo, m := newModelRepo(t)
	path := firstFilePath(t, m)
	if fileReviewed(m, path) {
		t.Fatalf("setup: %s unexpectedly reviewed", path)
	}
	m.cursor = firstFileRow(m)
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = runCmd(nm.(model), cmd)
	if m.cur != pageDiff {
		t.Fatalf("cur = %v, want diff", m.cur)
	}
	if !fileReviewed(m, path) {
		t.Fatalf("opening diff should mark %s reviewed", path)
	}
	if m.fingerprints[path] == "" {
		t.Fatalf("opening diff should record the fingerprint for %s", path)
	}
	// Restart restores the mark (same range, same content fingerprint).
	m2, err := New(repo, "HEAD", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	if !fileReviewed(m2, path) {
		t.Fatalf("reviewed mark for %s not restored after restart", path)
	}
}

func TestReviewedFileRestoredAfterRestartOnlyWhenUnchanged(t *testing.T) {
	repo, m := newModelRepo(t)
	m = markFileReviewed(t, m)
	path := firstFilePath(t, m)
	// Unchanged content: restart restores the mark.
	m2, err := New(repo, "HEAD", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	if !fileReviewed(m2, path) {
		t.Fatalf("reviewed mark for %s not restored on restart", path)
	}
	// Changed content: restart invalidates.
	if err := os.WriteFile(filepath.Join(repo.Dir, path), []byte("changed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	m3, err := New(repo, "HEAD", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	if fileReviewed(m3, path) {
		t.Fatalf("reviewed mark for %s survived content change on restart", path)
	}
}

func TestReloadDoesNotTearDownUnrelatedReviewedFile(t *testing.T) {
	repo, m := newModelRepo(t)
	// Mark the first file; change a *different* file and reload.
	m = markFileReviewed(t, m)
	reviewedPath := firstFilePath(t, m)
	other := ""
	for _, f := range m.files {
		if f.Path != reviewedPath {
			other = f.Path
			break
		}
	}
	if other == "" {
		t.Fatal("need a second changed file")
	}
	if err := os.WriteFile(filepath.Join(repo.Dir, other), []byte("changed other\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	m = runCmd(nm.(model), cmd)
	if !fileReviewed(m, reviewedPath) {
		t.Fatalf("unchanged reviewed file %s lost its mark after reload", reviewedPath)
	}
}

var _ = git.CompareTwoDot

func TestDiffRefreshDoesNotReMarkInvalidatedFile(t *testing.T) {
	repo, m := newModelRepo(t)
	m = markFileReviewed(t, m)
	path := firstFilePath(t, m)
	m.cursor = firstFileRow(m)
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = runCmd(nm.(model), cmd)
	if err := os.WriteFile(filepath.Join(repo.Dir, path), []byte("changed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	m = runCmd(nm.(model), cmd)
	if fileReviewed(m, path) {
		t.Fatalf("first r should invalidate %s", path)
	}
	// A second refresh with the same content must not silently re-mark it.
	nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	m = runCmd(nm.(model), cmd)
	if fileReviewed(m, path) {
		t.Fatalf("second r must not re-mark invalidated %s reviewed", path)
	}
	// The full-file toggle f reloads the diff and also must not re-mark it.
	nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'f'}})
	m = runCmd(nm.(model), cmd)
	if fileReviewed(m, path) {
		t.Fatalf("f toggle must not re-mark invalidated %s reviewed", path)
	}
}

func TestRefreshDoesNotMarkUnreviewedFileReviewed(t *testing.T) {
	_, m := newModelRepo(t)
	path := firstFilePath(t, m)
	m.cursor = firstFileRow(m)
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = runCmd(nm.(model), cmd)
	if !fileReviewed(m, path) {
		t.Fatalf("opening diff should mark %s reviewed", path)
	}
	// Explicitly unmark via the tree, then start a *refresh* of the diff
	// file: r must not auto-mark it reviewed again.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	m.cursor = firstFileRow(m)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{' '}})
	m = nm.(model)
	if fileReviewed(m, path) {
		t.Fatalf("setup: %s should be unreviewed after toggle", path)
	}
	nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	// Apply the diff load for reopening first marks it reviewed...
	m = runCmd(m, cmd)
	if !fileReviewed(m, path) {
		t.Fatalf("re-opening diff should mark %s reviewed", path)
	}
	// ...then unmark again via the tree and refresh through the diff page's
	// load command (same path as r) without reopening.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	m.cursor = firstFileRow(m)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{' '}})
	m = nm.(model)
	m.diffPath = path
	cmd = m.loadCmd(path)
	if cmd == nil {
		t.Fatal("loadCmd should return a command")
	}
	m = runCmd(m, cmd)
	if fileReviewed(m, path) {
		t.Fatalf("refresh load must not mark unreviewed %s reviewed", path)
	}
}

func TestStaleDiffLoadedDroppedAfterScopeChange(t *testing.T) {
	repo, m := newModelRepo(t)
	// Open a diff to get a load started for the current range; capture the
	// command instead of running it yet.
	m = markFileReviewed(t, m)
	path := firstFilePath(t, m)
	m.cursor = firstFileRow(m)
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if cmd == nil {
		t.Fatal("open diff should return a load command")
	}
	oldMsg := cmd()
	// Before that result lands, change the range and reload (as switching
	// compare mode does; the change set stays the same but the range key
	// changes).
	m.SetCompare(git.CompareThreeDot)
	if err := m.Reload(); err != nil {
		t.Fatal(err)
	}
	newScope := m.rangeKey()
	// The stale diff result carries the old scope and must be dropped.
	dm, ok := oldMsg.(diffLoadedMsg)
	if !ok {
		t.Fatalf("load command returned %T, want diffLoadedMsg", oldMsg)
	}
	if dm.scope == newScope {
		t.Fatalf("test setup: diff scope %q equals new range scope", dm.scope)
	}
	// Modify the working tree so that applying the stale result would
	// otherwise write a mismatched fingerprint.
	if err := os.WriteFile(filepath.Join(repo.Dir, path), []byte("changed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	nm, _ = m.Update(oldMsg)
	m = nm.(model)
	if len(m.files) == 0 {
		t.Fatal("files lost")
	}
	if m.diffRaw != "" {
		t.Fatalf("stale diff result must not be applied: raw=%q", m.diffRaw)
	}
}

func TestReloadWhileDiffOpeningMarksFileReviewed(t *testing.T) {
	repo, m := newModelRepo(t)
	path := firstFilePath(t, m)
	if fileReviewed(m, path) {
		t.Fatalf("setup: %s unexpectedly reviewed", path)
	}
	m.cursor = firstFileRow(m)
	nm, openCmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if openCmd == nil {
		t.Fatal("open diff should return a load command")
	}
	// A reload (e.g. triggered by the tree's R fetch) lands before the open
	// load result is applied. It bumps diffGen and reissues the diff load;
	// the reissued load must remain an open load so the file still gets
	// marked reviewed.
	reload := m.reloadCmd()
	if reload == nil {
		t.Fatal("reloadCmd should return a command")
	}
	nm, reissue := m.Update(reload())
	m = nm.(model)
	if reissue == nil {
		t.Fatal("reload on the diff page should reissue a diff load")
	}
	// The superseded open result is dropped.
	nm, _ = m.Update(openCmd())
	m = nm.(model)
	// The reissued load lands and marks the opened file reviewed.
	nm, _ = m.Update(reissue())
	m = nm.(model)
	if !fileReviewed(m, path) {
		t.Fatalf("file %s opened on the diff page should be marked reviewed after reload reissue", path)
	}
	_ = repo
}

func TestReloadRepointsDiffFileEntry(t *testing.T) {
	_, m := newModelRepo(t)
	path := firstFilePath(t, m)
	m.cursor = firstFileRow(m)
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = runCmd(nm.(model), cmd)
	if m.diffFile == nil || m.diffFile.Path != path {
		t.Fatalf("diffFile = %+v", m.diffFile)
	}
	// A reload rebuilds m.files; the diff page's file pointer must track the
	// new slice entry, not the old tree copy.
	reload := m.reloadCmd()
	if reload == nil {
		t.Fatal("reloadCmd should return a command")
	}
	nm, reissue := m.Update(reload())
	m = nm.(model)
	if m.diffFile == nil || m.diffFile.Path != path {
		t.Fatalf("diffFile after reload = %+v", m.diffFile)
	}
	if m.diffFile != m.fileAt(path) {
		t.Fatal("diffFile should point at the rebuilt m.files entry after reload")
	}
	_ = reissue
}
