package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// footerOf returns the last line of a rendered view with ANSI stripped.
func footerOf(m model) string {
	lines := strings.Split(stripANSI(m.View()), "\n")
	return lines[len(lines)-1]
}

func TestFooterBadgeAndTailPositions(t *testing.T) {
	m := outdatedModeModel(t, 2)
	m.width, m.height = 130, 24
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)

	foot := footerOf(m)
	badge := "outdated " + m.reattachSummary()
	bi := strings.Index(foot, badge)
	if bi < 0 {
		t.Fatalf("footer missing mode badge %q: %q", badge, foot)
	}
	trimmed := strings.TrimLeft(foot, " ")
	if !strings.HasPrefix(trimmed, "["+badge+"]") {
		t.Fatalf("badge should be the left segment: %q", foot)
	}
	// The keycap hint sits after the badge and does not repeat the mode label.
	hint := stripANSI(m.pageSpec().Hint(m))
	if strings.Contains(hint, "outdated") || strings.Contains(hint, m.reattachSummary()) {
		t.Fatalf("hint must not repeat the mode label: %q", hint)
	}
	after := foot[bi+len(badge):]
	for _, want := range []string{"move", "attach", "next", "prev", "resolve", "delete", "cancel"} {
		if !strings.Contains(after, want) {
			t.Fatalf("footer main segment missing %q: %q", want, foot)
		}
	}
	// The right-hand position tail is present and the last thing on the line.
	if !strings.HasSuffix(strings.TrimRight(foot, " "), "/"+itoa(len(m.diffDisplay))) {
		t.Fatalf("footer should end with the position tail: %q", foot)
	}
	if vw(foot) > m.width {
		t.Fatalf("footer width %d exceeds terminal width %d", vw(foot), m.width)
	}
}

func TestFooterKeepsBadgeAndTailDuringNoticeAndStatus(t *testing.T) {
	m := outdatedModeModel(t, 2)
	m.width, m.height = 100, 24
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	badge := "outdated " + m.reattachSummary()

	// Transient notice replaces the main hint but leaves badge and tail.
	m.setNotice("reattached c1 to new 5")
	foot := footerOf(m)
	if !strings.Contains(foot, badge) {
		t.Fatalf("badge must stay visible during a notice: %q", foot)
	}
	if !strings.Contains(foot, "reattached c1 to new 5") {
		t.Fatalf("notice should be in the main segment: %q", foot)
	}
	if !strings.HasSuffix(strings.TrimRight(foot, " "), "/"+itoa(len(m.diffDisplay))) {
		t.Fatalf("tail must stay visible during a notice: %q", foot)
	}

	// Page loading status also keeps badge + tail.
	m.setNotice("")
	m.diffLoading = true
	foot = footerOf(m)
	if !strings.Contains(foot, badge) || !strings.Contains(foot, "rendering…") {
		t.Fatalf("loading status should keep badge: %q", foot)
	}
	if !strings.HasSuffix(strings.TrimRight(foot, " "), "/"+itoa(len(m.diffDisplay))) {
		t.Fatalf("tail must stay visible during loading: %q", foot)
	}
}

func TestFooterNoBadgeKeepsTwoSegmentLayout(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 24
	foot := footerOf(m)
	if strings.HasPrefix(strings.TrimLeft(foot, " "), "[") {
		t.Fatalf("idle tree footer must not show a badge: %q", foot)
	}
	if !strings.Contains(foot, "move") || !strings.Contains(foot, "rows ") {
		t.Fatalf("idle footer should show hint and tail: %q", foot)
	}
	// Tree input mode shows an input badge and its context hint.
	m.hdr = headerEditing
	m.headerEditKey = quickLastN
	foot = footerOf(m)
	if !strings.Contains(foot, "[input]") {
		t.Fatalf("input mode should show [input] badge: %q", foot)
	}
	if !strings.Contains(foot, "type n") || !strings.Contains(foot, "apply") {
		t.Fatalf("input mode should keep the context keycap hint: %q", foot)
	}
}

func TestFooterNarrowClipsMainNotBadgeOrTail(t *testing.T) {
	m := outdatedModeModel(t, 2)
	// Wide enough for badge + tail but not the long keycap hint: only the
	// middle segment is clipped, badge and tail stay intact.
	m.width, m.height = 70, 24
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	foot := footerOf(m)
	if vw(foot) > m.width {
		t.Fatalf("narrow footer width %d exceeds %d: %q", vw(foot), m.width, foot)
	}
	badge := "[" + "outdated " + m.reattachSummary() + "]"
	if !strings.HasPrefix(strings.TrimLeft(foot, " "), badge) {
		t.Fatalf("narrow footer must keep the badge: %q", foot)
	}
	tail := "/" + itoa(len(m.diffDisplay))
	if !strings.HasSuffix(strings.TrimRight(foot, " "), tail) {
		t.Fatalf("narrow footer must keep the tail %q: %q", tail, foot)
	}
	// diff footerLine directly: given wide main, narrow width only clips main.
	line := m.footerLine("outdated c1 1/2", strings.Repeat("x", 200), " 3/40 ")
	if vw(line) > m.width {
		t.Fatalf("footerLine width %d exceeds %d", vw(line), m.width)
	}
	plain := stripANSI(line)
	if !strings.HasPrefix(strings.TrimLeft(plain, " "), "[outdated c1 1/2]") {
		t.Fatalf("footerLine should keep the badge: %q", plain)
	}
	if !strings.HasSuffix(strings.TrimRight(plain, " "), "3/40") {
		t.Fatalf("footerLine should keep the tail: %q", plain)
	}
	// Extreme width: badge + tail alone cannot fit; the line still stays
	// within the width and the tail keeps its rightmost columns.
	m.width = 20
	line = m.footerLine("outdated c1 1/2", strings.Repeat("x", 200), " 3/40 ")
	if vw(line) > 20 {
		t.Fatalf("extreme footerLine width %d exceeds 20: %q", vw(line), stripANSI(line))
	}
	if !strings.Contains(stripANSI(line), "3/40") {
		t.Fatalf("extreme footerLine should keep the tail: %q", stripANSI(line))
	}
}

func TestFooterSearchAndEditorBadges(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width, m.height = 100, 24
	// Search input: badge "search".
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	m = nm.(model)
	if !strings.Contains(footerOf(m), "[search]") {
		t.Fatalf("search mode should show [search] badge: %q", footerOf(m))
	}
	// Editor: badge "edit".
	m = diffModelWithLines(t, unifiedLines())
	m.width, m.height = 100, 24
	m.diffCur = 1
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	if !strings.Contains(footerOf(m), "[edit]") {
		t.Fatalf("editor open should show [edit] badge: %q", footerOf(m))
	}
}
