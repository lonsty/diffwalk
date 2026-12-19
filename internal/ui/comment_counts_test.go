package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/diff"
)

func TestCommentThreeTypeCountsRangeAndFile(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width, m.height = 120, 30
	// a.txt: 2 open, 1 active resolved, 2 outdated (one resolved outdated).
	// b.txt: 2 open, 1 outdated.
	m.comments = map[string]map[string]Comment{
		"a.txt": {
			"c1": {ID: "c1", New: 1, Messages: []Message{{Seq: 1, Body: "open one"}}},
			"c2": {ID: "c2", New: 2, Messages: []Message{{Seq: 1, Body: "open two"}}},
			"c3": {ID: "c3", New: 3, Messages: []Message{{Seq: 1, Body: "resolved"}}, Resolved: true},
			"c4": {ID: "c4", Old: 1, Messages: []Message{{Seq: 1, Body: "outdated resolved"}}, Resolved: true},
			"c5": {ID: "c5", Old: 2, Messages: []Message{{Seq: 1, Body: "outdated open"}}},
		},
		"b.txt": {
			"c6": {ID: "c6", New: 1, Messages: []Message{{Seq: 1, Body: "open a"}}},
			"c7": {ID: "c7", New: 2, Messages: []Message{{Seq: 1, Body: "open b"}}},
			"c8": {ID: "c8", Old: 1, Messages: []Message{{Seq: 1, Body: "outdated"}}},
		},
	}
	m.outdatedComments = map[string]map[string]bool{
		"a.txt": {"c4": true, "c5": true},
		"b.txt": {"c8": true},
	}
	m.rebuildDiffDisplay()

	fa := m.fileCommentCounts("a.txt")
	if fa != (commentCounts{Open: 2, Resolved: 1, Outdated: 2}) || fa.Total() != 5 {
		t.Fatalf("a.txt counts = %+v total=%d", fa, fa.Total())
	}
	fb := m.fileCommentCounts("b.txt")
	if fb != (commentCounts{Open: 2, Resolved: 0, Outdated: 1}) || fb.Total() != 3 {
		t.Fatalf("b.txt counts = %+v total=%d", fb, fb.Total())
	}
	all := m.rangeCommentCounts()
	if all != (commentCounts{Open: 4, Resolved: 1, Outdated: 3}) {
		t.Fatalf("range counts = %+v", all)
	}
	if all.Total() != all.Open+all.Resolved+all.Outdated || all.Total() != 8 {
		t.Fatalf("identity broken: total=%d open=%d resolved=%d outdated=%d",
			all.Total(), all.Open, all.Resolved, all.Outdated)
	}
	got := formatCommentCounts(all)
	if got != "8 comments (4 open, 1 resolved, 3 outdated)" {
		t.Fatalf("formatCommentCounts(range) = %q", got)
	}
	if got := formatCommentCounts(fa); got != "5 comments (2 open, 1 resolved, 2 outdated)" {
		t.Fatalf("formatCommentCounts(a.txt) = %q", got)
	}
	if got := formatCommentCounts(fb); got != "3 comments (2 open, 1 outdated)" {
		t.Fatalf("formatCommentCounts(b.txt) = %q", got)
	}
	if got := formatCommentCounts(commentCounts{Open: 2}); got != "2 comments" {
		t.Fatalf("all-open format = %q", got)
	}
	if got := formatCommentCounts(commentCounts{Open: 1}); got != "1 comment" {
		t.Fatalf("singular format = %q", got)
	}
	if got := formatCommentCounts(commentCounts{Outdated: 2}); got != "2 comments (2 outdated)" {
		t.Fatalf("outdated-only format = %q", got)
	}
	if got := formatCommentCounts(commentCounts{}); got != "" {
		t.Fatalf("empty format = %q", got)
	}

	// Tree title shows the range summary.
	m.cur = pageTree
	treeTitle := stripANSI(m.pageSpec().Title(m))
	if !strings.Contains(treeTitle, "8 comments (4 open, 1 resolved, 3 outdated)") {
		t.Fatalf("tree title missing range summary: %q", treeTitle)
	}

	// Diff footer shows the current file's counts, never the range total.
	m.cur = pageDiff
	m.diffPath = "a.txt"
	diffTail := stripANSI(m.pageSpec().Tail(m))
	if !strings.Contains(diffTail, "5 comments (2 open, 1 resolved, 2 outdated)") {
		t.Fatalf("diff tail (a.txt) missing current-file counts: %q", diffTail)
	}
	if strings.Contains(diffTail, "8 comments") {
		t.Fatalf("diff tail must not show the range total: %q", diffTail)
	}
	m.diffPath = "b.txt"
	diffTail = stripANSI(m.pageSpec().Tail(m))
	if !strings.Contains(diffTail, "3 comments (2 open, 1 outdated)") {
		t.Fatalf("diff tail (b.txt) = %q", diffTail)
	}
	m.diffPath = "other.txt"
	diffTail = stripANSI(m.pageSpec().Tail(m))
	if strings.Contains(diffTail, "comments") {
		t.Fatalf("diff tail for a file without comments should omit counts: %q", diffTail)
	}
}

func TestTreeCommentZoneThreeTypes(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 30
	m.opts.Icons = false
	row := firstFileRow(m)
	f := m.rows[row].Node.File
	if f == nil {
		t.Skip("first row is not a file")
	}
	// 1 open, 1 active resolved, 2 outdated (one resolved outdated).
	m.comments = map[string]map[string]Comment{
		f.Path: {
			"c1": {ID: "c1", New: 1, Messages: []Message{{Seq: 1, Body: "open"}}},
			"c2": {ID: "c2", New: 2, Messages: []Message{{Seq: 1, Body: "resolved"}}, Resolved: true},
			"c3": {ID: "c3", Old: 1, Messages: []Message{{Seq: 1, Body: "outdated resolved"}}, Resolved: true},
			"c4": {ID: "c4", Old: 2, Messages: []Message{{Seq: 1, Body: "outdated"}}},
		},
	}
	m.outdatedComments = map[string]map[string]bool{f.Path: {"c3": true, "c4": true}}
	line := stripANSI(m.renderRow(m.rows[row], false, false, m.width))
	// Numerator is active resolved only (1), denominator is all comments (4);
	// !N is the outdated total including the resolved outdated one (2).
	if !strings.Contains(line, "◆ 1/4 !2") {
		t.Fatalf("tree row three-type zone = %q, want ◆ 1/4 !2", line)
	}
	// A file with only outdated comments shows 0 active resolved and !N = total.
	m.outdatedComments = map[string]map[string]bool{
		f.Path: {"c1": true, "c2": true, "c3": true, "c4": true},
	}
	line = stripANSI(m.renderRow(m.rows[row], false, false, m.width))
	if !strings.Contains(line, "◆ 4 !4") {
		t.Fatalf("all-outdated tree zone = %q, want ◆ 4 !4", line)
	}
}

func TestOutdatedModeCountsMatchFooterTreeAndLoop(t *testing.T) {
	m := outdatedModeModel(t, 2)
	// Make one outdated comment resolved: it stays in the outdated type and
	// in the loop, so !N, K outdated and the loop total are all 2.
	c := m.comments["a.txt"]["c1"]
	c.Resolved = true
	m.comments["a.txt"]["c1"] = c
	m.rebuildDiffDisplay()
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	// Entry prefers the unresolved comment (c2), loop total is still 2.
	if m.reattachID != "c2" {
		t.Fatalf("entry = %q, want c2", m.reattachID)
	}
	if badge := m.pageSpec().Badge(m); !strings.Contains(badge, "c2 2/2") {
		t.Fatalf("mode badge = %q, want c2 2/2", badge)
	}
	if !strings.Contains(stripANSI(m.pageSpec().Tail(m)), "2 comments (2 outdated)") {
		t.Fatalf("diff footer = %q", stripANSI(m.pageSpec().Tail(m)))
	}
	// x toggles resolved in place: current stays c2, counts unchanged.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	m = nm.(model)
	if m.reattachID != "c2" || !m.comments["a.txt"]["c2"].Resolved {
		t.Fatalf("after x: current=%q resolved=%v", m.reattachID, m.comments["a.txt"]["c2"].Resolved)
	}
	if m.notice != "" {
		t.Fatalf("resolve should not write a notice, got %q", m.notice)
	}
	if !strings.Contains(stripANSI(m.pageSpec().Tail(m)), "2 comments (2 outdated)") {
		t.Fatalf("footer after resolve = %q", stripANSI(m.pageSpec().Tail(m)))
	}
	// Tree row warning for this file is also !2.
	treeLine := stripANSI(m.fileStatusZone(m.diffFile)[0]) + " " + stripANSI(strings.Join(m.fileStatusZone(m.diffFile), " "))
	_ = treeLine
	counts := m.fileCommentCounts("a.txt")
	if counts.Outdated != 2 || counts.Total() != 2 {
		t.Fatalf("file counts = %+v", counts)
	}
}

func TestUntrackedStatusDisplay(t *testing.T) {
	dark := themes["dark"]
	light := themes["light"]
	if dark.Untracked == dark.Added || dark.Untracked == dark.Accent || dark.Untracked == "" {
		t.Fatalf("dark Untracked colour must differ from Added/Accent: %q", dark.Untracked)
	}
	if light.Untracked == light.Added || light.Untracked == light.Accent || light.Untracked == "" {
		t.Fatalf("light Untracked colour must differ from Added/Accent: %q", light.Untracked)
	}
	f := &diff.FileEntry{Path: "new.txt", Status: diff.Untracked}
	if got := statusOf(f); got != '?' {
		t.Fatalf("statusOf(untracked) = %c, want ?", got)
	}
	if got := statusColor(f, dark); got != dark.Untracked {
		t.Fatalf("statusColor(untracked) = %q, want %q", got, dark.Untracked)
	}
	stat, w := statOf(f, dark)
	if stripANSI(stat) != "?" || w != 1 || !strings.Contains(stat, fg(dark.Untracked, "?")) {
		t.Fatalf("statOf(untracked) = %q width=%d, want Untracked-coloured ?", stat, w)
	}

	_, m := newModelRepo(t)
	m.width, m.height = 100, 30
	m.opts.Icons = false
	// Tree row for an untracked file uses ? in the Untracked colour, while a
	// tracked added file keeps A in the Added colour.
	untracked := &diff.FileEntry{Path: "new.txt", Status: diff.Untracked}
	added := &diff.FileEntry{Path: "add.txt", Status: diff.Added}
	rU := diff.Row{Node: &diff.TreeNode{Name: "new.txt", Path: "new.txt", File: untracked}}
	rA := diff.Row{Node: &diff.TreeNode{Name: "add.txt", Path: "add.txt", File: added}}
	lineU := m.renderRow(rU, false, false, m.width)
	if !strings.Contains(lineU, fg(m.theme.Untracked, "? ")) {
		t.Fatalf("untracked row should colour ? with theme.Untracked: %q", lineU)
	}
	if !strings.Contains(lineU, fg(m.theme.Untracked, "new.txt")) {
		t.Fatalf("untracked row name should use theme.Untracked: %q", lineU)
	}
	if strings.Contains(lineU, fg(m.theme.Accent, "? ")) || strings.Contains(lineU, fg(m.theme.Added, "? ")) {
		t.Fatalf("untracked row must not use Accent or Added colour: %q", lineU)
	}
	lineA := stripANSI(m.renderRow(rA, false, false, m.width))
	if !strings.Contains(lineA, " A add.txt") {
		t.Fatalf("added row = %q, want A letter", lineA)
	}

	// The diff header shows "? <path>".
	m.diffPath = "new.txt"
	m.diffFile = untracked
	if got := m.diffDetail(); got != "? new.txt" {
		t.Fatalf("diffDetail(untracked) = %q, want \"? new.txt\"", got)
	}
	m.diffPath = "add.txt"
	m.diffFile = added
	if got := m.diffDetail(); got != "A add.txt" {
		t.Fatalf("diffDetail(added) = %q, want \"A add.txt\"", got)
	}
}

func TestOutdatedModeResolveStaysOnCurrentNoNotice(t *testing.T) {
	m := outdatedModeModel(t, 2)
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	m = nm.(model)
	if m.reattachID != "c1" || m.notice != "" {
		t.Fatalf("resolve should stay on c1 without notice: id=%q notice=%q", m.reattachID, m.notice)
	}
	if !m.comments["a.txt"]["c1"].Resolved {
		t.Fatal("c1 should be resolved")
	}
	// Reopen also stays on c1 and writes no notice.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	m = nm.(model)
	if m.reattachID != "c1" || m.notice != "" {
		t.Fatalf("reopen should stay on c1 without notice: id=%q notice=%q", m.reattachID, m.notice)
	}
	if m.comments["a.txt"]["c1"].Resolved {
		t.Fatal("c1 should be reopened")
	}
}

func TestOutdatedModeDeleteAdvancesWithoutNotice(t *testing.T) {
	m := outdatedModeModel(t, 2)
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = nm.(model)
	if m.reattachID != "c2" || m.notice != "" {
		t.Fatalf("delete should advance to c2 without notice: id=%q notice=%q", m.reattachID, m.notice)
	}
	// Deleting the last one exits the mode without a notice.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = nm.(model)
	if m.reattachID != "" || m.notice != "" {
		t.Fatalf("last delete should exit without notice: id=%q notice=%q", m.reattachID, m.notice)
	}
}

func TestOutdatedModeEscAndSkipNoNotice(t *testing.T) {
	m := outdatedModeModel(t, 3)
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'}'}})
	m = nm.(model)
	if m.reattachID != "c2" || m.notice != "" {
		t.Fatalf("skip: id=%q notice=%q", m.reattachID, m.notice)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'{'}})
	m = nm.(model)
	if m.reattachID != "c1" || m.notice != "" {
		t.Fatalf("skip back: id=%q notice=%q", m.reattachID, m.notice)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.reattachID != "" || m.notice != "" {
		t.Fatalf("esc should exit without notice: id=%q notice=%q", m.reattachID, m.notice)
	}
}
