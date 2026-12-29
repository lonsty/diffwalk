package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// TestEditorKeypressRebuildsDisplayOnce guards that one editor keypress
// rebuilds the diff display list at most once (scroll and cursor layout must
// not trigger a second full rebuild).
func TestEditorKeypressRebuildsDisplayOnce(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width, m.height = 100, 30
	m.diffCur = 3
	_ = m.openCommentEditor()
	if !m.editor.open {
		t.Fatal("editor did not open")
	}
	before := m.diffDisplayRebuilds
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("x")})
	m = nm.(model)
	if got := m.diffDisplayRebuilds - before; got > 1 {
		t.Fatalf("one editor keypress rebuilt diff display %d times, want at most 1", got)
	}
	// The editor rows and height stay consistent after the single rebuild.
	edH := m.editorHeight()
	if edH < 3 {
		t.Fatalf("editor height = %d, want at least 3", edH)
	}
	edRows := 0
	for _, d := range m.diffDisplay {
		if d.isEditor {
			edRows++
		}
	}
	if edRows != edH {
		t.Fatalf("editor display rows = %d, want height %d", edRows, edH)
	}
	// Cursor movement inside the editor also rebuilds at most once.
	before = m.diffDisplayRebuilds
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyLeft})
	m = nm.(model)
	if got := m.diffDisplayRebuilds - before; got > 1 {
		t.Fatalf("editor cursor move rebuilt diff display %d times, want at most 1", got)
	}
}
