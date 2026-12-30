package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func hscrollModel(t *testing.T, long bool) model {
	t.Helper()
	row := "  1 ⋮  1 │short"
	if long {
		row = "  1 ⋮  1 │" + strings.Repeat("abcdefghij", 12) // 120 visible cols
	}
	lines := []string{
		"@@ -1,1 +1,1 @@",
		row,
	}
	m := diffModelWithLines(t, lines)
	m.width, m.height = 60, 20
	m.diffCur = 1
	m.applyDiffLoaded(lines, "")
	return m
}

func lineContaining(t *testing.T, m model, sub string) string {
	t.Helper()
	for _, ln := range strings.Split(m.viewDiff(), "\n") {
		if strings.Contains(stripANSI(ln), sub) {
			return stripANSI(ln)
		}
	}
	return ""
}

func TestDiffHorizontalScrollRightLeftAndClamp(t *testing.T) {
	m := hscrollModel(t, true)
	if max := m.diffMaxHOff(); max <= 0 {
		t.Fatalf("maxHOff = %d, want > 0 (maxW=%d width=%d)", max, m.diffMaxW, m.diffWidth())
	}
	// Shift+Right moves 8 columns and the view shows the later text.
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyShiftRight})
	m = nm.(model)
	if m.diffHOff != 8 {
		t.Fatalf("shift+right hoff = %d, want 8", m.diffHOff)
	}
	view := stripANSI(m.View())
	if !strings.Contains(view, "col 8") {
		t.Fatalf("footer missing col 8:\n%s", view)
	}
	// The scrolled row drops its left prefix columns: the line-number gutter
	// (which appears in columns 0..N) is cut off at offset 8.
	if got := lineContaining(t, m, "abcdefghij"); strings.HasPrefix(got, "  1 ⋮") {
		t.Fatalf("scrolled row still starts at column 0: %q", got)
	}
	// Repeated Shift+Right clamps to maxHOff.
	for i := 0; i < 100; i++ {
		nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyShiftRight})
		m = nm.(model)
	}
	if m.diffHOff != m.diffMaxHOff() {
		t.Fatalf("hoff = %d, want clamped max %d", m.diffHOff, m.diffMaxHOff())
	}
	// Shift+Left walks back to 0 and stops there with no col indicator.
	for i := 0; i < 100; i++ {
		nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyShiftLeft})
		m = nm.(model)
	}
	if m.diffHOff != 0 {
		t.Fatalf("hoff = %d, want 0", m.diffHOff)
	}
	if view := stripANSI(m.View()); strings.Contains(view, "col ") {
		t.Fatalf("footer should hide col at offset 0:\n%s", view)
	}
}

func TestDiffHorizontalScrollShortFileNoop(t *testing.T) {
	m := hscrollModel(t, false)
	if m.diffMaxHOff() != 0 {
		t.Fatalf("short file max=%d, want 0", m.diffMaxHOff())
	}
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyShiftRight})
	m = nm.(model)
	if m.diffHOff != 0 {
		t.Fatalf("short file hoff = %d, want 0", m.diffHOff)
	}
	if m.notice != "no long lines to scroll" {
		t.Fatalf("notice = %q", m.notice)
	}
	// Shift+Left is a silent no-op.
	m.notice = ""
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyShiftLeft})
	m = nm.(model)
	if m.diffHOff != 0 || m.notice != "" {
		t.Fatalf("short file shift+left: hoff=%d notice=%q", m.diffHOff, m.notice)
	}
}

func TestDiffHorizontalScrollKeepsCardsAndEditor(t *testing.T) {
	m := hscrollModel(t, true)
	m.diffCur = 1
	// Add a comment card on the long line via the store-less in-memory path.
	m.setComment(0, 1, "quote", "card body text here")
	m.applyDiffLoaded([]string{
		"@@ -1,1 +1,1 @@",
		"  1 ⋮  1 │" + strings.Repeat("abcdefghij", 12),
	}, "")
	m.width, m.height = 60, 30
	m.diffCur = 1
	m.rebuildDiffDisplay()
	// Scrolled viewport keeps the comment card body un-clipped.
	m.diffHOff = 8
	view := stripANSI(m.viewDiff())
	if !strings.Contains(view, "card body text here") {
		t.Fatalf("comment card lost under horizontal scroll:\n%s", view)
	}
	// Open the editor on the same line (it replaces the card): its text must
	// also stay whole under the scrolled viewport.
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	m.editor.setText("editor text stays whole")
	m.diffHOff = 8
	m.rebuildDiffDisplay()
	view = stripANSI(m.viewDiff())
	if !strings.Contains(view, "editor text stays whole") {
		t.Fatalf("editor text lost under horizontal scroll:\n%s", view)
	}
	// The long code row is scrolled though.
	if strings.Contains(view, "  1 ⋮  1 │abcdefghij") {
		t.Fatalf("code row should be scrolled at hoff %d:\n%s", m.diffHOff, view)
	}
}

func TestDiffHorizontalScrollResetsOnReloadAndFileSwitch(t *testing.T) {
	repo, m := newModelRepo(t)
	m.width, m.height = 60, 20
	m.cur = pageDiff
	m.diffPath = m.files[1].Path
	m.diffFile = &m.files[1]
	// Build a model with a long diff and scroll it.
	m.diffCur = 0
	m.applyDiffLoaded([]string{"@@ -1,1 +1,1 @@", "  1 ⋮  1 │" + strings.Repeat("x", 200)}, "")
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyShiftRight})
	m = nm.(model)
	if m.diffHOff == 0 {
		t.Fatal("setup: did not scroll")
	}
	// Reload (r) resets the offset.
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	m = nm.(model)
	if m.diffHOff != 0 {
		t.Fatalf("r reload kept hoff %d", m.diffHOff)
	}
	m = runCmd(m, cmd)
	if m.diffHOff != 0 {
		t.Fatalf("after reload hoff = %d", m.diffHOff)
	}
	// Fresh applyDiffLoaded (new file content) also resets.
	m.diffHOff = 16
	m.applyDiffLoaded([]string{"@@ -1,1 +1,1 @@", "  1 ⋮  1 │" + strings.Repeat("y", 200)}, "")
	if m.diffHOff != 0 {
		t.Fatalf("applyDiffLoaded kept hoff %d", m.diffHOff)
	}
	_ = repo
}

func TestDiffHorizontalScrollShiftKeyDecoding(t *testing.T) {
	// Legacy xterm Shift+Right ("\x1b[1;2C") reaches the diff handler through
	// bubbletea's normal KeyMsg decoding; the handler itself is what matters.
	m := hscrollModel(t, true)
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyShiftRight})
	m = nm.(model)
	if m.diffHOff != 8 {
		t.Fatalf("decoded shift+right hoff = %d, want 8", m.diffHOff)
	}
}

func TestDiffHorizontalScrollSelectedLineScrolls(t *testing.T) {
	m := hscrollModel(t, true)
	// diffCur=1 is the long row and is selected; scrolling must still reveal
	// columns past the viewport width (not clip before offsetting).
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyShiftRight})
	m = nm.(model)
	for i := 0; i < 5; i++ {
		nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyShiftRight})
		m = nm.(model)
	}
	if m.diffHOff != 48 {
		t.Fatalf("hoff = %d, want 48", m.diffHOff)
	}
	got := lineContaining(t, m, "abcdefghij")
	if got == "" {
		t.Fatal("selected scrolled row rendered empty")
	}
	// The visible tail of the 120-col line ("abcdefghij..." repeated) must
	// extend to the end: the row shows the columns at offset 48..107, whose
	// last visible chars are part of the final repetition.
	if strings.Contains(got, "│abcdefghij") {
		t.Fatalf("selected row was clipped before scrolling: %q", got)
	}
}

func TestDiffHorizontalScrollHunkHeadersDoNotScroll(t *testing.T) {
	lines := []string{
		"@@ -1,1 +1,1 @@ this hunk header is very long and should not scroll because it is not code",
		"  1 ⋮  1 │short",
	}
	m := diffModelWithLines(t, lines)
	m.width, m.height = 60, 20
	m.applyDiffLoaded(lines, "")
	if m.diffMaxHOff() != 0 {
		t.Fatalf("hunk header alone enabled scrolling: maxHOff=%d maxW=%d", m.diffMaxHOff(), m.diffMaxW)
	}
	// Even with a long code row, at offset >0 the hunk header stays put.
	lines[1] = "  1 ⋮  1 │" + strings.Repeat("abcdefghij", 12)
	m.applyDiffLoaded(lines, "")
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyShiftRight})
	m = nm.(model)
	view := stripANSI(m.viewDiff())
	if !strings.Contains(view, "@@ -1,1 +1,1 @@ this hunk header") {
		t.Fatalf("hunk header scrolled under offset %d:\n%s", m.diffHOff, view)
	}
}

func TestDiffHorizontalScrollSurvivesMouseAndEditor(t *testing.T) {
	m := hscrollModel(t, true)
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyShiftRight})
	m = nm.(model)
	if m.diffHOff != 8 {
		t.Fatalf("setup hoff = %d", m.diffHOff)
	}
	// Wheel press keeps the offset.
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelDown, X: 10, Y: 10})
	m = nm.(model)
	if m.diffHOff != 8 {
		t.Fatalf("wheel reset hoff to %d", m.diffHOff)
	}
	// Opening the editor keeps the offset too (the card/editor rows never
	// scroll, but the long code line stays scrolled).
	m.diffCur = 1
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	if m.diffHOff != 8 {
		t.Fatalf("opening editor reset hoff to %d", m.diffHOff)
	}
}
