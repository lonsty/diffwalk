package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// mouseYForDisplayRow maps a diffDisplay index to a bubbletea mouse Y
// coordinate for the current diff viewport.
func mouseYForDisplayRow(m model, dispIdx int) int {
	line := dispIdx - m.diffTop() + m.diffViewport().prefix
	return line + 2 // bodyLineAt adds 2 header rows
}

// displayRowForNewLine returns the display index of the first code row whose
// anchor is the given new-side line.
func displayRowForNewLine(m model, newLine int) int {
	for i, d := range m.diffDisplay {
		if d.isComment || d.isEditor || d.isPreAttach {
			continue
		}
		if d.codeIdx < len(m.diffMeta) && m.diffMeta[d.codeIdx].new == newLine {
			return i
		}
	}
	return -1
}

func TestPreAttachClickAndPreviewCard(t *testing.T) {
	m := outdatedModeModel(t, 1)
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	row := displayRowForNewLine(m, 3) // context line "three"
	if row < 0 {
		t.Fatalf("no display row for new 3: %+v", m.diffMeta)
	}
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 5, Y: mouseYForDisplayRow(m, row)})
	m = nm.(model)
	if !m.hasPreAttach {
		t.Fatal("click on commentable line should enter pre-attach")
	}
	if m.preAttachOld != 3 || m.preAttachNew != 3 {
		t.Fatalf("pre-attach anchor = %d/%d, want 3/3", m.preAttachOld, m.preAttachNew)
	}
	if m.reattachInfoCardHeight() != 0 {
		t.Fatalf("info card should be hidden in pre-attach, height=%d", m.reattachInfoCardHeight())
	}
	// The preview card renders below the pre-attach line with dashed borders.
	card := stripANSI(strings.Join(m.preAttachCardLines(m.commentCardWidth()), "\n"))
	for _, want := range []string{"pre-attach c1", "was old 1", "> old line 1", "fix note 1", "╭┄", "┆", "╰"} {
		if !strings.Contains(card, want) {
			t.Fatalf("preview card missing %q:\n%s", want, card)
		}
	}
	// The rendered view shows the preview card (dashed rows in the display
	// list) and hides the bottom info card.
	hasPreRow := false
	for _, d := range m.diffDisplay {
		if d.isPreAttach {
			hasPreRow = true
			break
		}
	}
	if !hasPreRow {
		t.Fatal("diffDisplay has no pre-attach rows")
	}
	body := stripANSI(m.viewDiff())
	if !strings.Contains(body, "pre-attach c1") || !strings.Contains(body, "╭┄") || !strings.Contains(body, "┆") {
		t.Fatalf("view missing dashed preview card:\n%s", body)
	}
	if strings.Count(body, "> old line 1") != 1 {
		t.Fatalf("preview card should appear exactly once (bottom info card hidden):\n%s", body)
	}
	if len(strings.Split(body, "\n")) != m.height {
		t.Fatalf("view height = %d, want %d", len(strings.Split(body, "\n")), m.height)
	}
	// find the code line row and ensure the pre-attach row follows it.
	lines := strings.Split(body, "\n")
	codeRow, cardRow := -1, -1
	for i, ln := range lines {
		if strings.Contains(ln, "three") && codeRow < 0 {
			codeRow = i
		}
		if strings.Contains(ln, "pre-attach c1") && cardRow < 0 {
			cardRow = i
		}
	}
	if codeRow < 0 || cardRow < 0 || cardRow <= codeRow {
		t.Fatalf("preview card not below pre-attach line: code=%d card=%d\n%s", codeRow, cardRow, body)
	}
	// Footer badge switches to pre-attach wording; the hint keeps the keycaps.
	if badge := m.pageSpec().Badge(m); !strings.Contains(badge, "pre-attach c1") {
		t.Fatalf("pre-attach badge = %q, want pre-attach c1", badge)
	}
	hint := stripANSI(m.pageSpec().Hint(m))
	if !strings.Contains(hint, "attach") || !strings.Contains(hint, "cancel") {
		t.Fatalf("pre-attach hint = %q", hint)
	}
}

func TestPreAttachEnterConfirmsAndAdvances(t *testing.T) {
	m := outdatedModeModel(t, 2)
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	row := displayRowForNewLine(m, 3)
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 5, Y: mouseYForDisplayRow(m, row)})
	m = nm.(model)
	if !m.hasPreAttach {
		t.Fatal("pre-attach not entered")
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if m.hasPreAttach {
		t.Fatal("confirm should clear pre-attach")
	}
	if m.reattachID != "c2" {
		t.Fatalf("after confirm next id = %q, want c2", m.reattachID)
	}
	c, _ := m.commentByID("a.txt", "c1")
	if c.New != 3 || c.Old != 3 || c.Quote != "three" {
		t.Fatalf("reattached comment = %+v", c)
	}
	if m.isOutdated("a.txt", "c1") {
		t.Fatal("reattached comment should be active")
	}
	if !strings.Contains(m.notice, "reattached c1 to new 3") {
		t.Fatalf("notice = %q", m.notice)
	}
}

func TestPreAttachEscCancelsOnlyPreview(t *testing.T) {
	m := outdatedModeModel(t, 1)
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	row := displayRowForNewLine(m, 3)
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 5, Y: mouseYForDisplayRow(m, row)})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.hasPreAttach {
		t.Fatal("Esc should clear pre-attach")
	}
	if m.reattachID != "c1" {
		t.Fatalf("Esc in pre-attach must keep the mode, id=%q", m.reattachID)
	}
	if m.reattachInfoCardHeight() == 0 {
		t.Fatal("info card should return after cancelling pre-attach")
	}
	// Second Esc exits the mode.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.reattachID != "" {
		t.Fatalf("second Esc should exit mode, id=%q", m.reattachID)
	}
}

func TestPreAttachFollowsCursorAndClearsOnNonCommentable(t *testing.T) {
	m := outdatedModeModel(t, 1)
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	// Pre-attach on new 3.
	m.diffCur = 4 // context line "three" (new 3)
	mt := m.diffMeta[m.diffCur]
	if !m.setPreAttach(mt) {
		t.Fatal("setPreAttach failed")
	}
	// Move up to line new 2 (changed line, commentable): preview follows.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyUp})
	m = nm.(model)
	if !m.hasPreAttach || m.preAttachNew != 2 {
		t.Fatalf("preview should follow to new 2: has=%v anchor=%d/%d", m.hasPreAttach, m.preAttachOld, m.preAttachNew)
	}
	// Move up again to the deleted line (old 2): preview follows to old 2.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyUp})
	m = nm.(model)
	if !m.hasPreAttach || m.preAttachOld != 2 || m.preAttachNew != 0 {
		t.Fatalf("preview should follow to old 2: has=%v anchor=%d/%d", m.hasPreAttach, m.preAttachOld, m.preAttachNew)
	}
	// Move to the hunk header (line 0, non-commentable): preview clears.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'g'}})
	m = nm.(model)
	if m.hasPreAttach {
		t.Fatal("preview should clear when cursor lands on a non-commentable line")
	}
	if m.reattachID != "c1" {
		t.Fatalf("mode should remain active, id=%q", m.reattachID)
	}
}

func TestPreAttachWheelScrollKeepsState(t *testing.T) {
	m := outdatedModeModel(t, 1)
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	row := displayRowForNewLine(m, 3)
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 5, Y: mouseYForDisplayRow(m, row)})
	m = nm.(model)
	beforeCur, beforeOld, beforeNew := m.diffCur, m.preAttachOld, m.preAttachNew
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelDown, X: 5, Y: 5})
	m = nm.(model)
	if m.diffCur != beforeCur || m.preAttachOld != beforeOld || m.preAttachNew != beforeNew || !m.hasPreAttach {
		t.Fatalf("wheel changed state: cur=%d->%d anchor=%d/%d has=%v", beforeCur, m.diffCur, beforeOld, beforeNew, m.hasPreAttach)
	}
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelUp, X: 5, Y: 5})
	m = nm.(model)
	if m.diffCur != beforeCur || !m.hasPreAttach {
		t.Fatal("wheel up changed state")
	}
}

func TestPreAttachDoubleClickAttachesDirectly(t *testing.T) {
	m := outdatedModeModel(t, 2)
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	row := displayRowForNewLine(m, 3)
	y := mouseYForDisplayRow(m, row)
	// Two left clicks within the double-click window on the same line.
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 5, Y: y})
	m = nm.(model)
	if !m.hasPreAttach {
		t.Fatal("first click should enter pre-attach")
	}
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 5, Y: y})
	m = nm.(model)
	if m.hasPreAttach {
		t.Fatal("double-click should attach directly and clear pre-attach")
	}
	if m.reattachID != "c2" {
		t.Fatalf("after double-click attach next id = %q, want c2", m.reattachID)
	}
	c, _ := m.commentByID("a.txt", "c1")
	if c.New != 3 || m.isOutdated("a.txt", "c1") {
		t.Fatalf("c1 = %+v outdated=%v", c, m.isOutdated("a.txt", "c1"))
	}
}

func TestPreAttachClickRejectsNonCommentableAndOccupied(t *testing.T) {
	m := outdatedModeModel(t, 1)
	// Add an active comment on new 1.
	m.comments["a.txt"]["c9"] = Comment{ID: "c9", Old: 1, New: 1, Quote: "one", Messages: []Message{{Seq: 1, Body: "active"}}}
	m.rebuildDiffDisplay()
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	// Click hunk header (non-commentable).
	hunkRow := -1
	for i, d := range m.diffDisplay {
		if !d.isComment && !d.isEditor && !d.isPreAttach && !m.diffMeta[d.codeIdx].commentable {
			hunkRow = i
			break
		}
	}
	if hunkRow < 0 {
		t.Fatal("no non-commentable display row")
	}
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 5, Y: mouseYForDisplayRow(m, hunkRow)})
	m = nm.(model)
	if m.hasPreAttach || !strings.Contains(m.notice, "cannot be commented") {
		t.Fatalf("non-commentable click: has=%v notice=%q", m.hasPreAttach, m.notice)
	}
	// Click occupied line new 1: refused, no pre-attach.
	row := displayRowForNewLine(m, 1)
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 5, Y: mouseYForDisplayRow(m, row)})
	m = nm.(model)
	if m.hasPreAttach || !strings.Contains(m.notice, "already has a comment") {
		t.Fatalf("occupied click: has=%v notice=%q", m.hasPreAttach, m.notice)
	}
	if m.reattachID != "c1" {
		t.Fatalf("mode should remain, id=%q", m.reattachID)
	}
}

func TestReattachMouseDoesNotTriggerPageActions(t *testing.T) {
	m := outdatedModeModel(t, 1)
	m.cur = pageDiff
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	// A click on the header row (Y=0) must not open a ref picker.
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 1, Y: 0})
	m = nm.(model)
	if m.cur != pageDiff || m.reattachID != "c1" {
		t.Fatalf("header click changed state: cur=%v id=%q", m.cur, m.reattachID)
	}
	if m.cur == pagePicker {
		t.Fatal("header click must not open the ref picker in mode")
	}
}

func TestPreAttachCardRowWidth(t *testing.T) {
	m := outdatedModeModel(t, 1)
	m.width = 60
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	m.diffCur = 4
	m.setPreAttach(m.diffMeta[m.diffCur])
	lines := m.preAttachCardLines(m.commentCardWidth())
	if len(lines) < 3 {
		t.Fatalf("preview card rows = %d, want at least 3", len(lines))
	}
	for i, ln := range lines {
		if vw(stripANSI(ln)) > m.commentCardWidth() {
			t.Fatalf("row %d width %d exceeds %d: %q", i, vw(stripANSI(ln)), m.commentCardWidth(), ln)
		}
	}
}

func TestReattachMouseBottomCardClickIgnored(t *testing.T) {
	m := outdatedModeModel(t, 2)
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	// The bottom info card occupies the rows after diffVisibleRows(): a click
	// there must not move the cursor or enter pre-attach on a hidden row.
	beforeCur := m.diffCur
	cardY := 2 + m.diffVisibleRows() // first body line below the code viewport
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 5, Y: cardY})
	m = nm.(model)
	if m.diffCur != beforeCur || m.hasPreAttach {
		t.Fatalf("click on info card changed state: cur %d->%d hasPre=%v", beforeCur, m.diffCur, m.hasPreAttach)
	}
}

func TestReattachMouseClickCancelsDeleteConfirm(t *testing.T) {
	m := outdatedModeModel(t, 1)
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = nm.(model)
	if m.pendingConfirm != confirmDeleteComment {
		t.Fatalf("d should arm delete, got %v", m.pendingConfirm)
	}
	row := displayRowForNewLine(m, 3)
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 5, Y: mouseYForDisplayRow(m, row)})
	m = nm.(model)
	if m.pendingConfirm != confirmNone {
		t.Fatal("click should cancel armed delete")
	}
	if m.hasPreAttach || !strings.Contains(m.notice, "delete cancelled") {
		t.Fatalf("click during confirm must cancel only: has=%v notice=%q", m.hasPreAttach, m.notice)
	}
	if _, ok := m.commentByID("a.txt", "c1"); !ok {
		t.Fatal("comment must survive cancelled delete")
	}
}

func TestPreAttachRefusalNoticeVisible(t *testing.T) {
	m := outdatedModeModel(t, 1)
	m.comments["a.txt"]["c9"] = Comment{ID: "c9", Old: 1, New: 1, Quote: "one", Messages: []Message{{Seq: 1, Body: "active"}}}
	m.rebuildDiffDisplay()
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	// Enter pre-attach on new 3, then try to move the preview onto occupied
	// new 1: refused while pre-attach stays, and the notice remains visible.
	m.diffCur = 4
	if !m.setPreAttach(m.diffMeta[m.diffCur]) {
		t.Fatal("pre-attach setup failed")
	}
	m.notice = ""
	m.setPreAttach(m.diffMeta[1]) // new 1 is occupied by c9
	if !strings.Contains(m.notice, "already has a comment") {
		t.Fatalf("notice = %q", m.notice)
	}
	text, _ := m.statusBarText()
	if !strings.Contains(text, "already has a comment") {
		t.Fatalf("status bar should show refusal notice: %q", text)
	}
}

func TestReattachEscResetsDoubleClickState(t *testing.T) {
	m := outdatedModeModel(t, 1)
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	row := displayRowForNewLine(m, 3)
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 5, Y: mouseYForDisplayRow(m, row)})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.listClick.at != 0 || m.listClick.key != 0 {
		t.Fatalf("click state not reset: key=%d at=%d", m.listClick.key, m.listClick.at)
	}
}

func TestPreAttachDeleteClearsPreviewAndConfirmHintFirst(t *testing.T) {
	m := outdatedModeModel(t, 2)
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	row := displayRowForNewLine(m, 3)
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 5, Y: mouseYForDisplayRow(m, row)})
	m = nm.(model)
	if !m.hasPreAttach {
		t.Fatal("pre-attach not entered")
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = nm.(model)
	if m.hasPreAttach {
		t.Fatal("d should clear pre-attach")
	}
	if m.pendingConfirm != confirmDeleteComment {
		t.Fatalf("confirm = %v", m.pendingConfirm)
	}
	hint := stripANSI(m.pageSpec().Hint(m))
	if !strings.Contains(hint, "confirm") || strings.Contains(hint, "attach") {
		t.Fatalf("hint should show confirm/cancel, got %q", hint)
	}
}

func TestReattachModeEntryResetsClickState(t *testing.T) {
	m := outdatedModeModel(t, 1)
	// A click right before entering the mode must not pair with a click
	// inside the mode as a double-click.
	row := displayRowForNewLine(m, 3)
	nm, _ := m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 5, Y: mouseYForDisplayRow(m, row)})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	if m.listClick.at != 0 || m.listClick.key != 0 {
		t.Fatalf("entry did not reset click state: key=%d at=%d", m.listClick.key, m.listClick.at)
	}
}

func TestPreAttachRefusedClickKeepsCursorAndPreview(t *testing.T) {
	m := outdatedModeModel(t, 1)
	m.comments["a.txt"]["c9"] = Comment{ID: "c9", Old: 1, New: 1, Quote: "one", Messages: []Message{{Seq: 1, Body: "active"}}}
	m.rebuildDiffDisplay()
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	// Start pre-attach on new 3.
	row3 := displayRowForNewLine(m, 3)
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 5, Y: mouseYForDisplayRow(m, row3)})
	m = nm.(model)
	if !m.hasPreAttach || m.preAttachNew != 3 {
		t.Fatalf("pre-attach setup: has=%v new=%d", m.hasPreAttach, m.preAttachNew)
	}
	beforeCur := m.diffCur
	// Click occupied new 1: cursor must stay on new 3 and preview stays 3/3.
	row1 := displayRowForNewLine(m, 1)
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 5, Y: mouseYForDisplayRow(m, row1)})
	m = nm.(model)
	if m.diffCur != beforeCur {
		t.Fatalf("refused click moved cursor: %d -> %d", beforeCur, m.diffCur)
	}
	if !m.hasPreAttach || m.preAttachNew != 3 {
		t.Fatalf("refused click changed preview: has=%v anchor=%d/%d", m.hasPreAttach, m.preAttachOld, m.preAttachNew)
	}
	if !strings.Contains(m.notice, "already has a comment") {
		t.Fatalf("notice = %q", m.notice)
	}
}
