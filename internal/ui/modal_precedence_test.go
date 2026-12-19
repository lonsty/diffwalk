package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// TestActiveModalResolvesPrecedence checks each modal condition maps to the
// expected modal layer and that simultaneous conditions pick the higher one.
func TestActiveModalResolvesPrecedence(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width, m.height = 100, 30
	if got := m.activeModal(); got != modalNone {
		t.Fatalf("idle diff modal = %v, want none", got)
	}
	// Editor alone.
	m.editor.open = true
	if got := m.activeModal(); got != modalEditor {
		t.Fatalf("editor modal = %v", got)
	}
	// Editor beats confirm, outdated, help and header when all are set.
	m.pendingConfirm = confirmDeleteComment
	m.reattachID = "c1"
	m.showHelp = true
	m.hdr = headerEditing
	if got := m.activeModal(); got != modalEditor {
		t.Fatalf("editor must win when several modals hold: %v", got)
	}
	// Without editor, confirm wins.
	m.editor.open = false
	if got := m.activeModal(); got != modalConfirm {
		t.Fatalf("confirm must beat outdated/help/header: %v", got)
	}
	// Without confirm, outdated wins (help excludes outdated via helper).
	m.pendingConfirm = confirmNone
	m.showHelp = false
	if got := m.activeModal(); got != modalOutdated {
		t.Fatalf("outdated modal = %v", got)
	}
	// Help beats text input and header.
	m.reattachID = ""
	m.searchMode = true
	m.showHelp = true
	if got := m.activeModal(); got != modalHelp {
		t.Fatalf("help modal = %v", got)
	}
	// Help above text input; text input above header.
	m.showHelp = false
	if got := m.activeModal(); got != modalTextInput {
		t.Fatalf("text input modal = %v", got)
	}
	m.searchMode = false
	if got := m.activeModal(); got != modalHeader {
		t.Fatalf("header modal = %v", got)
	}
	m.hdr = headerIdle
	if got := m.activeModal(); got != modalNone {
		t.Fatalf("all cleared modal = %v", got)
	}
}

// TestPointerModalBlocksEditorAndOutdated checks mouse events only treat the
// editor and outdated mode as pointer-blocking modals.
func TestPointerModalBlocksEditorAndOutdated(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width, m.height = 100, 30
	if got := m.pointerModal(); got != modalNone {
		t.Fatalf("idle pointer modal = %v", got)
	}
	m.showHelp = true
	m.hdr = headerEditing
	m.pendingConfirm = confirmDeleteComment
	if got := m.pointerModal(); got != modalNone {
		t.Fatalf("help/header/confirm must not be pointer modals, got %v", got)
	}
	m.showHelp = false
	m.pendingConfirm = confirmNone
	m.hdr = headerIdle
	m.reattachID = "c1"
	if got := m.pointerModal(); got != modalOutdated {
		t.Fatalf("outdated pointer modal = %v", got)
	}
	m.editor.open = true
	if got := m.pointerModal(); got != modalEditor {
		t.Fatalf("editor pointer modal = %v", got)
	}
}

// TestConfirmKeyConsumedWhenCancelled checks a confirmation cancel consumes
// the key without reaching page shortcuts (table-driven through handleKey).
func TestConfirmKeyConsumedWhenCancelled(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width, m.height = 100, 30
	m.diffCur = 3
	m.rebuildDiffDisplay()
	m.setComment(0, 2, "TWO", "fix")
	m.rebuildDiffDisplay()
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = nm.(model)
	if m.activeModal() != modalConfirm {
		t.Fatalf("d should arm confirm modal, got %v", m.activeModal())
	}
	before := m.diffCur
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	m = nm.(model)
	if m.diffCur != before {
		t.Fatalf("cancel key must not move cursor: %d -> %d", before, m.diffCur)
	}
	if m.pendingConfirm != confirmNone {
		t.Fatalf("confirm should clear on cancel: %v", m.pendingConfirm)
	}
}

// TestOutdatedModalInterceptsPageKeys checks the outdated mode consumes page
// shortcuts (i/z/y/Y) and Esc cancels locally.
func TestOutdatedModalInterceptsPageKeys(t *testing.T) {
	m := outdatedModeModel(t, 2)
	m.width, m.height = 100, 30
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	if m.activeModal() != modalOutdated {
		t.Fatalf("m should enter outdated modal, got %v", m.activeModal())
	}
	for _, r := range []rune{'i', 'z', 'y', 'Y'} {
		nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = nm.(model)
	}
	if m.editor.open || m.pendingConfirm != confirmNone || m.reattachID == "" {
		t.Fatalf("page shortcuts leaked through outdated modal: editor=%v confirm=%v id=%q", m.editor.open, m.pendingConfirm, m.reattachID)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.reattachID != "" {
		t.Fatalf("Esc should exit outdated mode, id=%q", m.reattachID)
	}
}

// TestHelpModalBeatsPageKeysAndYieldsToConfirm checks help consumes page keys
// while a pending confirmation still takes priority over help.
func TestHelpModalBeatsPageKeysAndYieldsToConfirm(t *testing.T) {
	m := newQuickModel(t, 6)
	m.width, m.height = 120, 30
	m.showHelp = true
	before := m.source
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'1'}})
	m = nm.(model)
	if m.source != before {
		t.Fatal("digit must not run quick action under help")
	}
	if m.activeModal() != modalHelp {
		t.Fatalf("help modal = %v", m.activeModal())
	}
	// A confirmation armed while help is open wins over help.
	m.pendingConfirm = confirmIgnoreConfig
	if m.activeModal() != modalConfirm {
		t.Fatalf("confirm must beat help: %v", m.activeModal())
	}
}

// TestHeaderInputUnconsumedKeyFallsThrough checks a key the header input does
// not consume blurs the input and continues to the page.
func TestHeaderInputUnconsumedKeyFallsThrough(t *testing.T) {
	m := newQuickModel(t, 6)
	m.width, m.height = 120, 30
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
	m = nm.(model)
	if !m.headerEditing() || m.activeModal() != modalHeader {
		t.Fatalf("2 should open header input: editing=%v modal=%v", m.headerEditing(), m.activeModal())
	}
	// 'a' is not consumed by the numeric input: it blurs and toggles low-attention.
	wasShowAll := m.showAll
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	m = nm.(model)
	if m.headerEditing() {
		t.Fatal("a should blur the header input")
	}
	if m.showAll == wasShowAll {
		t.Fatal("a should fall through to the tree and toggle showAll")
	}
}

// TestEditorPointerModalBlocksHeaderMouse checks clicks/hover don't reach the
// header while the inline editor is open.
func TestEditorPointerModalBlocksHeaderMouse(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width, m.height = 100, 30
	m.diffCur = 1
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	if !m.editor.open || m.pointerModal() != modalEditor {
		t.Fatalf("editor should open: open=%v modal=%v", m.editor.open, m.pointerModal())
	}
	lo, _, _, _ := m.refChipZones()
	nm, cmd := m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: lo, Y: 0})
	m = nm.(model)
	if m.cur != pageDiff || cmd != nil {
		t.Fatalf("click on header chip must be ignored while editor open: cur=%v cmd=%v", m.cur, cmd != nil)
	}
}
