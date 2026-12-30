package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func diffJumpModel(t *testing.T) model {
	t.Helper()
	m := diffModelWithLines(t, unifiedLines())
	m.width, m.height = 100, 30
	m.diffCur = 0
	return m
}

func TestDiffGotoLineNewSideAndBadge(t *testing.T) {
	m := diffJumpModel(t)
	m = pressKey(m, ":")
	if !m.jumpOpen || m.textInputKind() != inputDiffJump {
		t.Fatalf("colon should open jump input: open=%v kind=%v", m.jumpOpen, m.textInputKind())
	}
	if b := m.pageSpec().Badge(m); b != "line" {
		t.Fatalf("empty jump badge = %q, want line", b)
	}
	m = typeRunes(m, "3")
	if b := m.pageSpec().Badge(m); b != "line 3" {
		t.Fatalf("jump badge = %q, want line 3", b)
	}
	hint := stripANSI(m.pageSpec().Hint(m))
	for _, want := range []string{"line number", "delete", "jump", "cancel"} {
		if !strings.Contains(hint, want) {
			t.Fatalf("jump hint missing %q: %q", want, hint)
		}
	}
	// Enter jumps to new-side line 3: in unifiedLines the row "  3 ⋮  3 │three".
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if m.jumpOpen || m.jumpInput != "" {
		t.Fatalf("enter should close jump input: open=%v input=%q", m.jumpOpen, m.jumpInput)
	}
	if !strings.Contains(m.diffPlain[m.diffCur], "three") {
		t.Fatalf("cursor landed on %q, want the line with three", m.diffPlain[m.diffCur])
	}
}

func TestDiffGotoLineOldSideFallbackAndMiss(t *testing.T) {
	lines := []string{
		"@@ -10,2 +10,2 @@",
		" 10 ⋮ 10 │ten",
		" 11 ⋮    │old only",
		"    ⋮ 11 │new only",
	}
	m := diffModelWithLines(t, lines)
	m.width, m.height = 100, 30
	m.diffCur = 0
	// New-side 11 wins over old-side 11 when both exist? Here new-only row is
	// the second row with new=11; old 11 is the deleted row. new 11 -> "new only".
	m = pressKey(m, ":")
	m = typeRunes(m, "11")
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if !strings.Contains(m.diffPlain[m.diffCur], "new only") {
		t.Fatalf("new 11 landed on %q", m.diffPlain[m.diffCur])
	}
	// Old-side 10 exists too; a line only on old side matches by fallback.
	m2 := diffModelWithLines(t, []string{
		"@@ -1,2 +1,1 @@",
		"  1 ⋮  1 │same",
		"  2 ⋮    │dropped",
	})
	m2.width, m2.height = 100, 30
	m2 = pressKey(m2, ":")
	m2 = typeRunes(m2, "2")
	nm, _ = m2.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m2 = nm.(model)
	if !strings.Contains(m2.diffPlain[m2.diffCur], "dropped") {
		t.Fatalf("old-only 2 landed on %q", m2.diffPlain[m2.diffCur])
	}
	// Unknown line: notice and cursor unchanged.
	before := m2.diffCur
	m2 = pressKey(m2, ":")
	m2 = typeRunes(m2, "9999")
	nm, _ = m2.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m2 = nm.(model)
	if m2.diffCur != before {
		t.Fatalf("miss moved cursor %d -> %d", before, m2.diffCur)
	}
	if m2.notice != "line 9999 is not in this diff" {
		t.Fatalf("miss notice = %q", m2.notice)
	}
	if m2.jumpOpen || m2.jumpInput != "" {
		t.Fatalf("miss must close input: open=%v input=%q", m2.jumpOpen, m2.jumpInput)
	}
}

func TestDiffGotoLineCancelNonDigitsAndEmpty(t *testing.T) {
	m := diffJumpModel(t)
	m.diffCur = 1
	m = pressKey(m, ":")
	m = typeRunes(m, "ab2c")
	if m.jumpInput != "2" {
		t.Fatalf("jump input = %q, want 2 (non-digits consumed)", m.jumpInput)
	}
	// Esc cancels keeping the cursor.
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.jumpOpen || m.jumpInput != "" || m.diffCur != 1 {
		t.Fatalf("esc: open=%v input=%q cur=%d", m.jumpOpen, m.jumpInput, m.diffCur)
	}
	// Empty Enter cancels without a notice.
	m = pressKey(m, ":")
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if m.jumpOpen || m.notice != "" || m.diffCur != 1 {
		t.Fatalf("empty enter: open=%v notice=%q cur=%d", m.jumpOpen, m.notice, m.diffCur)
	}
	// Backspace deletes a digit; a 7th digit is ignored; digits beyond 6 capped.
	m = pressKey(m, ":")
	m = typeRunes(m, "1234567")
	if m.jumpInput != "123456" {
		t.Fatalf("jump input cap = %q, want 123456", m.jumpInput)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyBackspace})
	m = nm.(model)
	if m.jumpInput != "12345" {
		t.Fatalf("after backspace = %q", m.jumpInput)
	}
	// Ctrl+U clears the mistyped number; Delete/Ctrl+D are consumed no-ops.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlU})
	m = nm.(model)
	if m.jumpInput != "" || !m.jumpOpen {
		t.Fatalf("ctrl+u jump input = %q open=%v", m.jumpInput, m.jumpOpen)
	}
	m = typeRunes(m, "7")
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyDelete})
	m = nm.(model)
	if m.jumpInput != "7" || !m.jumpOpen {
		t.Fatalf("delete jump input = %q open=%v", m.jumpInput, m.jumpOpen)
	}
}

func TestDiffJumpModalIsolationAndReset(t *testing.T) {
	// ':' while search is active is typed into the query, not jump.
	m := diffJumpModel(t)
	m = pressKey(m, "/")
	m = pressKey(m, ":")
	if m.jumpOpen || m.searchQuery != ":" {
		t.Fatalf("search : -> jumpOpen=%v query=%q", m.jumpOpen, m.searchQuery)
	}
	// Page shortcuts do not fire while jump input is open.
	m2 := diffJumpModel(t)
	m2 = pressKey(m2, ":")
	before := m2.diffCur
	m2 = pressKey(m2, "j")
	if m2.diffCur != before || !m2.jumpOpen {
		t.Fatalf("j consumed by jump input expected: cur=%d open=%v", m2.diffCur, m2.jumpOpen)
	}
	// Closing the diff clears jump state.
	m2.resetTransient()
	if m2.jumpOpen || m2.jumpInput != "" {
		t.Fatalf("resetTransient left jump state: %v %q", m2.jumpOpen, m2.jumpInput)
	}
	// Starting a search closes jump input.
	m3 := diffJumpModel(t)
	m3 = pressKey(m3, ":")
	m3 = typeRunes(m3, "1")
	nm3, _ := m3.diffStartSearch("")
	m3 = nm3.(model)
	if m3.jumpOpen || m3.jumpInput != "" {
		t.Fatalf("diffStartSearch left jump state: %v %q", m3.jumpOpen, m3.jumpInput)
	}
	// Editor open: ':' goes into the editor text, not jump.
	m4 := diffJumpModel(t)
	m4.diffCur = 1
	nm, _ := m4.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m4 = nm.(model)
	nm, _ = m4.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{':'}})
	m4 = nm.(model)
	if m4.jumpOpen || !strings.Contains(m4.editor.text(), ":") {
		t.Fatalf("editor : -> jumpOpen=%v text=%q", m4.jumpOpen, m4.editor.text())
	}
}

func TestDiffJumpConsumesHelpKeyAndHelpOutranksIt(t *testing.T) {
	m := diffJumpModel(t)
	m = pressKey(m, ":")
	m = typeRunes(m, "2")
	// The jump input consumes "?" instead of opening help.
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})
	m = nm.(model)
	if m.showHelp {
		t.Fatalf("? should be consumed by the jump input, not open help")
	}
	// The help overlay outranks a text input in modal precedence: with help
	// shown above the jump input, help's own keys are handled by the help
	// layer and Esc closes help first while the jump input stays underneath.
	m.showHelp = true
	if got := m.activeModal(); got != modalHelp {
		t.Fatalf("modal precedence with help over jump = %v, want modalHelp", got)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.showHelp {
		t.Fatalf("Esc should close help first")
	}
	// Help's resetTransient clears the transient jump input underneath.
	if m.jumpOpen || m.jumpInput != "" {
		t.Fatalf("help key should clear jump input: open=%v input=%q", m.jumpOpen, m.jumpInput)
	}
}

func TestDiffJumpMouseWheelKeepsInputClickBlurs(t *testing.T) {
	m := diffJumpModel(t)
	m.diffCur = 0
	m = pressKey(m, ":")
	m = typeRunes(m, "12")
	// Wheel keeps the jump input; the diff viewport still scrolls.
	nm, _ := m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelDown, X: 10, Y: 10})
	m = nm.(model)
	if !m.jumpOpen || m.jumpInput != "12" {
		t.Fatalf("wheel must keep jump input: open=%v input=%q", m.jumpOpen, m.jumpInput)
	}
	// A left click blurs the input and is consumed (does not move the cursor).
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 10, Y: 5})
	m = nm.(model)
	if m.jumpOpen || m.jumpInput != "" {
		t.Fatalf("left click should blur jump input: open=%v input=%q", m.jumpOpen, m.jumpInput)
	}
	if m.diffCur != 0 {
		t.Fatalf("left click while jump input active moved cursor to %d", m.diffCur)
	}
}
