package ui

import (
	"os"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// openRepoDiff opens path from the tree page of a real repo model and drains
// the load command, leaving the diff page showing the file (which opening
// marks reviewed).
func openRepoDiff(t *testing.T, path string) model {
	t.Helper()
	_, m := newModelRepo(t)
	m.width, m.height = 120, 30
	for i, r := range m.rows {
		if r.Node != nil && !r.Node.IsDir && r.Node.File != nil && r.Node.Path == path {
			m.cursor = i
			break
		}
	}
	if cur := m.currentNode(); cur == nil || cur.File == nil || cur.Path != path {
		t.Fatalf("cursor not on %s: %+v", path, m.currentNode())
	}
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = runCmd(nm.(model), cmd)
	if m.cur != pageDiff || m.diffPath != path {
		t.Fatalf("cur=%v diffPath=%q, want diff %s", m.cur, m.diffPath, path)
	}
	return m
}

func TestDiffReviewedKeyTogglesAndPersists(t *testing.T) {
	m := openRepoDiff(t, "a.txt")
	if f := m.fileAt("a.txt"); f == nil || !f.Reviewed {
		t.Fatal("opening the file must mark it reviewed")
	}
	// v clears the mark, updates the tree node and the store.
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'v'}})
	m = nm.(model)
	if m.fileAt("a.txt").Reviewed {
		t.Fatal("v should unmark the current file")
	}
	if m.notice != "unreviewed · a.txt" {
		t.Fatalf("notice = %q, want unreviewed · a.txt", m.notice)
	}
	if m.diffFile == nil || m.diffFile.Reviewed {
		t.Fatalf("diffFile not synced: %+v", m.diffFile)
	}
	// The tree node carries the same flag so returning to the tree shows it.
	found := false
	for _, r := range m.rows {
		if r.Node != nil && !r.Node.IsDir && r.Node.File != nil && r.Node.Path == "a.txt" {
			found = true
			if r.Node.File.Reviewed {
				t.Fatal("tree node still reviewed after v")
			}
		}
	}
	if !found {
		m.rebuild()
		for _, r := range m.rows {
			if r.Node != nil && !r.Node.IsDir && r.Node.File != nil && r.Node.Path == "a.txt" {
				found = true
				if r.Node.File.Reviewed {
					t.Fatal("tree node still reviewed after v (after rebuild)")
				}
			}
		}
	}
	if !found {
		t.Fatal("a.txt row not found in the tree rows")
	}
	paths := []string{}
	for _, f := range m.files {
		paths = append(paths, f.Path)
	}
	if stored := m.store.Load(m.rangeKey(), paths, m.fingerprints); stored["a.txt"] {
		t.Fatalf("stored mark for a.txt not deleted: %v", stored)
	}
	// v again re-marks and stores it.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'v'}})
	m = nm.(model)
	if !m.fileAt("a.txt").Reviewed || m.notice != "marked reviewed · a.txt" {
		t.Fatalf("second v: reviewed=%v notice=%q", m.fileAt("a.txt").Reviewed, m.notice)
	}
	if stored := m.store.Load(m.rangeKey(), paths, m.fingerprints); !stored["a.txt"] {
		t.Fatalf("stored mark for a.txt missing after re-mark: %v", stored)
	}
}

func TestDiffReviewedAllTogglesEveryFile(t *testing.T) {
	m := openRepoDiff(t, "a.txt")
	// Only a.txt is reviewed (opened); b.txt is unreviewed. V marks all.
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'V'}})
	m = nm.(model)
	for _, f := range m.files {
		if !f.Reviewed {
			t.Fatalf("%s not reviewed after V", f.Path)
		}
	}
	if m.notice != "marked 1 file reviewed" {
		t.Fatalf("notice = %q", m.notice)
	}
	// V again clears every mark.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'V'}})
	m = nm.(model)
	for _, f := range m.files {
		if f.Reviewed {
			t.Fatalf("%s still reviewed after second V", f.Path)
		}
	}
	if !strings.HasPrefix(m.notice, "cleared ") || !strings.Contains(m.notice, "reviewed mark") {
		t.Fatalf("notice = %q", m.notice)
	}
}

func TestDiffReviewedKeyWithoutFileIsNoop(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width, m.height = 120, 30
	m.diffPath = ""
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'v'}})
	m = nm.(model)
	if m.notice != "" {
		t.Fatalf("v without a file set notice %q", m.notice)
	}
	m.diffPath = "missing.txt"
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'v'}})
	m = nm.(model)
	if m.notice != "" {
		t.Fatalf("v with missing file set notice %q", m.notice)
	}
	// V acts on the whole change set even when no file matches diffPath.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'V'}})
	m = nm.(model)
	if m.notice == "" {
		t.Fatal("V should still toggle the change set")
	}
}

func TestDiffReviewedKeymapHintAndDocs(t *testing.T) {
	if e, ok := keymapByID["diff-reviewed"]; !ok || e.Keys != "v" || e.Ctx != ctxDiff || e.Short != "reviewed" {
		t.Fatalf("diff-reviewed entry = %+v ok=%v", e, ok)
	}
	if e, ok := keymapByID["diff-review-all"]; !ok || e.Keys != "V" || e.Ctx != ctxDiff {
		t.Fatalf("diff-review-all entry = %+v ok=%v", e, ok)
	}
	m := openRepoDiff(t, "a.txt")
	hint := stripANSI(m.pageSpec().Hint(m))
	if !strings.Contains(hint, "v reviewed") {
		t.Fatalf("diff hint missing v reviewed: %q", hint)
	}
	rawBytes, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	raw := string(rawBytes)
	for _, want := range []string{
		"| `v` | mark the current file reviewed / unreviewed |",
		"| `V` | toggle all files reviewed (mark every file in the change set, or clear all marks) |",
		"`v`\ntoggles the current file's reviewed mark",
	} {
		if !strings.Contains(raw, want) {
			t.Fatalf("README missing %q", want)
		}
	}
}

func TestDiffReviewedKeyWhileOpenLoadInFlight(t *testing.T) {
	// Simulate an opening load still in flight: diffOpened is set and the
	// fingerprint has not landed yet. Pressing v must survive the load landing.
	_, m := newModelRepo(t)
	m.width, m.height = 120, 30
	m.cur = pageDiff
	m.diffPath = "a.txt"
	m.diffFile = m.fileAt("a.txt")
	m.diffOpened = true
	m.setTreeNodeReviewed("a.txt", true)
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'v'}})
	m = nm.(model)
	if m.fileAt("a.txt").Reviewed {
		t.Fatal("v should unmark the file")
	}
	if m.diffOpened {
		t.Fatal("explicit toggle must clear diffOpened so the landing load does not re-mark")
	}
	fp := pathFingerprints(m.repo, m.baseCommit, m.head, []string{"a.txt"})["a.txt"]
	nm, _ = m.Update(diffLoadedMsg{
		path: "a.txt", gen: m.diffGen, scope: m.rangeKey(),
		text: unifiedLines(), fingerprint: fp, opened: true,
	})
	m = nm.(model)
	if m.fileAt("a.txt").Reviewed {
		t.Fatal("landing open load re-marked the file after explicit v")
	}
	// A fresh open resets the override: opening a new file still auto-marks.
	m.diffAutoMarkOff = false
	m.diffPath = "b.txt"
	m.setTreeNodeReviewed("b.txt", false)
	m.applyDiffFingerprint("b.txt", pathFingerprints(m.repo, m.baseCommit, m.head, []string{"b.txt"})["b.txt"], true)
	if !m.fileAt("b.txt").Reviewed {
		t.Fatal("opening a file after an explicit toggle must still auto-mark")
	}
}

func TestDiffReviewedKeySkipsFailedDiffAndStaleContent(t *testing.T) {
	m := openRepoDiff(t, "a.txt")
	// Unmark first, then fail the diff: v must not mark it reviewed.
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'v'}})
	m = nm.(model)
	m.diffErr = "boom"
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'v'}})
	m = nm.(model)
	if m.fileAt("a.txt").Reviewed || !strings.Contains(m.notice, "cannot mark reviewed") {
		t.Fatalf("v on failed diff: reviewed=%v notice=%q", m.fileAt("a.txt").Reviewed, m.notice)
	}
	m.diffErr = ""
	// A fingerprint snapshot that differs from disk means the file changed
	// since the diff was rendered: v refuses and asks for a reload.
	m.fingerprints["a.txt"] = "stale-fingerprint"
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'v'}})
	m = nm.(model)
	if m.fileAt("a.txt").Reviewed || !strings.Contains(m.notice, "file changed on disk") {
		t.Fatalf("v on stale content: reviewed=%v notice=%q", m.fileAt("a.txt").Reviewed, m.notice)
	}
}

func TestDiffReviewAllClampsTreeCursorAcrossFilter(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 120, 30
	m.revFilter = filterUnreviewed
	m.rebuild()
	m.cursor = len(m.rows) - 1
	m.cur = pageDiff
	m.diffPath = "a.txt"
	m.diffFile = m.fileAt("a.txt")
	// V marks everything reviewed: the unreviewed-only tree becomes empty.
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'V'}})
	m = nm.(model)
	if len(m.rows) != 0 {
		t.Fatalf("rows = %d, want 0 under unreviewed filter", len(m.rows))
	}
	if m.cursor != 0 {
		t.Fatalf("cursor = %d, want clamped to 0 after rows shrank", m.cursor)
	}
}
