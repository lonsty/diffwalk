package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/comment"
	"github.com/lonsty/diffwalk/internal/store"
)

// outdatedModeResolvedModel builds n outdated comments with the first
// `resolved` of them marked resolved.
func outdatedModeResolvedModel(t *testing.T, counts, resolved int) model {
	t.Helper()
	m := outdatedModeModel(t, counts)
	for i := 0; i < resolved && i < counts; i++ {
		id := "c" + itoa(i+1)
		c := m.comments["a.txt"][id]
		c.Resolved = true
		m.comments["a.txt"][id] = c
	}
	m.rebuildDiffDisplay()
	return m
}

func TestOutdatedModeKeyboardMoveEntersPreAttach(t *testing.T) {
	m := outdatedModeModel(t, 2)
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	// Entering the mode does not pre-attach on its own.
	if m.hasPreAttach {
		t.Fatal("entering mode must not auto pre-attach")
	}
	// Move the cursor onto a commentable line with no conflicting comment
	// (new 3 "three"): pre-attach appears.
	m.diffCur = 4
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyUp})
	m = nm.(model)
	if !m.hasPreAttach {
		t.Fatalf("keyboard move to commentable line should enter pre-attach (meta=%+v)", m.diffMeta[m.diffCur])
	}
	if m.preAttachOld != m.diffMeta[m.diffCur].old || m.preAttachNew != m.diffMeta[m.diffCur].new {
		t.Fatalf("pre-attach anchor = %d/%d, cursor = %d/%d", m.preAttachOld, m.preAttachNew, m.diffMeta[m.diffCur].old, m.diffMeta[m.diffCur].new)
	}
	if m.reattachInfoCardHeight() != 0 {
		t.Fatal("info card should be hidden during pre-attach")
	}
	// Enter confirms the pre-attached target.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if m.reattachID != "c2" {
		t.Fatalf("after attach next id = %q, want c2", m.reattachID)
	}
	c, _ := m.commentByID("a.txt", "c1")
	if c.New != m.diffMeta[m.diffCur].new || m.isOutdated("a.txt", "c1") {
		t.Fatalf("attached comment = %+v dest meta=%d/%d outdated=%v", c, m.diffMeta[m.diffCur].old, m.diffMeta[m.diffCur].new, m.isOutdated("a.txt", "c1"))
	}
}

func TestOutdatedModeCursorOnNonCommentableClearsPreAttach(t *testing.T) {
	m := outdatedModeModel(t, 1)
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	// First move to a commentable line (new 1), then to the hunk header.
	m.diffCur = 1
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m = nm.(model)
	if !m.hasPreAttach {
		t.Fatal("expected pre-attach on commentable line")
	}
	m.diffCur = 1
	m.followCursorPreAttach()
	m.diffCur = 0 // hunk header (non-commentable)
	m.followCursorPreAttach()
	if m.hasPreAttach {
		t.Fatal("non-commentable line must clear pre-attach")
	}
	if m.reattachInfoCardHeight() == 0 {
		t.Fatal("info card should return when pre-attach clears")
	}
	if m.reattachID != "c1" {
		t.Fatalf("mode should remain active, id=%q", m.reattachID)
	}
}

func TestOutdatedModeQuoteBlockFormat(t *testing.T) {
	m := outdatedModeModel(t, 1)
	m.comments["a.txt"]["c1"] = Comment{
		ID: "c1", Old: 0, New: 12, Quote: "TWO\tline\nsecond line", Messages: []Message{{Seq: 1, Body: "fix note"}}, Resolved: false,
	}
	m.outdatedComments["a.txt"]["c1"] = true
	m.rebuildDiffDisplay()
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	card := stripANSI(strings.Join(m.reattachInfoCardLines(m.commentCardWidth()), "\n"))
	if strings.Contains(card, "orig:") {
		t.Fatalf("info card must not use orig: prefix:\n%s", card)
	}
	if !strings.Contains(card, "> TWO    line") || !strings.Contains(card, "> second line") {
		t.Fatalf("info card quote block missing or tabs not expanded:\n%s", card)
	}
	// Widths stay within the card width.
	for _, ln := range m.reattachInfoCardLines(m.commentCardWidth()) {
		if vw(stripANSI(ln)) > m.commentCardWidth() {
			t.Fatalf("card row exceeds width: %q", stripANSI(ln))
		}
	}
	// Long quotes wrap and keep the "> " prefix on continuation lines.
	q := strings.Repeat("x", 200)
	lines := quoteBlockLines(q, 30)
	if len(lines) < 2 {
		t.Fatalf("long quote should wrap, got %d lines", len(lines))
	}
	for i, ln := range lines {
		if !strings.HasPrefix(ln, "> ") {
			t.Fatalf("quote line %d missing prefix: %q", i, ln)
		}
		if vw(ln) > 30 {
			t.Fatalf("quote line %d too wide (%d > 30): %q", i, vw(ln), ln)
		}
	}
}

func TestOutdatedModeResolvedStaysInLoop(t *testing.T) {
	m := outdatedModeResolvedModel(t, 2, 1) // c1 resolved, c2 unresolved
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	// Entering prefers the first unresolved comment (c2).
	if m.reattachID != "c2" {
		t.Fatalf("entry should prefer unresolved c2, got %q", m.reattachID)
	}
	// Skip wraps to the resolved c1 and shows it in the loop.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'}'}})
	m = nm.(model)
	if m.reattachID != "c1" {
		t.Fatalf("skip should reach resolved c1, got %q", m.reattachID)
	}
	card := stripANSI(strings.Join(m.reattachInfoCardLines(m.commentCardWidth()), "\n"))
	if !strings.Contains(card, "✓ resolved") || !strings.Contains(card, "c1") {
		t.Fatalf("resolved info card should show ✓ resolved marker:\n%s", card)
	}
	styled := strings.Join(m.reattachInfoCardLines(m.commentCardWidth()), "\n")
	if !strings.Contains(styled, fg(m.theme.Added, "✓ resolved")) {
		t.Fatalf("resolved marker should use the existing green Added style")
	}
	// A resolved outdated comment cannot be attached (cursor on a free
	// commentable line; Enter checks resolved first).
	m.diffCur = 4 // new 3 "three"
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if !strings.Contains(m.notice, "resolved outdated comment cannot be attached") {
		t.Fatalf("resolved attach notice = %q", m.notice)
	}
	if m.isOutdated("a.txt", "c1") == false || m.comments["a.txt"]["c1"].New != 0 {
		t.Fatal("resolved comment must not change on refused attach")
	}
	// Keyboard movement must not pre-attach while the current comment is resolved.
	m.diffCur = 2
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m = nm.(model)
	if m.hasPreAttach {
		t.Fatal("resolved comment must not enter pre-attach")
	}
	// x reopens it as unresolved and persists.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	m = nm.(model)
	c, _ := m.commentByID("a.txt", "c1")
	if c.Resolved || m.notice != "" {
		t.Fatalf("x should reopen resolved c1 without a notice: resolved=%v notice=%q", c.Resolved, m.notice)
	}
	if m.reattachID != "c1" {
		t.Fatalf("x should keep the current outdated comment, got %q", m.reattachID)
	}
	if m.fileCommentCounts("a.txt").Outdated != 2 {
		t.Fatalf("reopened comment is still outdated: %+v", m.fileCommentCounts("a.txt"))
	}
}

func TestOutdatedModeOnlyResolvedEnters(t *testing.T) {
	m := outdatedModeResolvedModel(t, 1, 1)
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	if m.reattachID != "c1" {
		t.Fatalf("m with only resolved outdated should enter mode on c1, got %q", m.reattachID)
	}
	// d deletes the resolved outdated comment and exits when none remain.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = nm.(model)
	if m.reattachID != "" {
		t.Fatalf("deleting last outdated should exit mode, id=%q", m.reattachID)
	}
	if _, ok := m.commentByID("a.txt", "c1"); ok {
		t.Fatal("c1 should be deleted")
	}
}

func TestOutdatedModeMouseResolvedRefused(t *testing.T) {
	m := outdatedModeResolvedModel(t, 1, 1)
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	row := displayRowForNewLine(m, 3)
	y := mouseYForDisplayRow(m, row)
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 5, Y: y})
	m = nm.(model)
	if m.hasPreAttach || !strings.Contains(m.notice, "resolved outdated comment cannot be attached") {
		t.Fatalf("click on resolved comment: has=%v notice=%q", m.hasPreAttach, m.notice)
	}
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 5, Y: y})
	m = nm.(model)
	if m.hasPreAttach || !strings.Contains(m.notice, "resolved outdated comment cannot be attached") {
		t.Fatalf("double-click on resolved comment: has=%v notice=%q", m.hasPreAttach, m.notice)
	}
}

func TestOutdatedModeConfirmAdvancesAfterExternalDelete(t *testing.T) {
	repo, _ := newModelRepo(t)
	m := repoCommentModel(t, repo)
	m.actor = store.Actor{Name: "ann", Source: comment.SourceHuman}
	m.applyDiffLoaded(unifiedLines(), "")
	m.diffCur = 3
	m.setComment(0, 2, "TWO", "root")
	c, _ := m.commentFor(0, 2)
	m.outdatedComments = map[string]map[string]bool{"a.txt": {c.ID: true}}
	m.rebuildDiffDisplay()
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	if m.reattachID != c.ID {
		t.Fatalf("mode id = %q, want %q", m.reattachID, c.ID)
	}
	db, err := store.Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.DeleteComment(c.ID); err != nil {
		t.Fatal(err)
	}
	// With the current comment deleted externally, Enter revalidates and exits
	// the mode (no remaining outdated comments) instead of reporting
	// "cannot reattach here" and staying on the missing id.
	m.diffCur = 4 // a free commentable line
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if m.reattachID != "" {
		t.Fatalf("mode should exit after external delete, id=%q", m.reattachID)
	}
	if strings.Contains(m.notice, "cannot reattach here") {
		t.Fatalf("misleading notice after external delete: %q", m.notice)
	}
}
