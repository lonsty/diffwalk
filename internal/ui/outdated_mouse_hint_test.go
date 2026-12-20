package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// TestOutdatedModeFooterShowsMouseHints guards that the normal outdated-mode
// footer mentions single-click pre-attach and double-click attach while the
// pre-attach hint shows only attach/cancel.
func TestOutdatedModeFooterShowsMouseHints(t *testing.T) {
	m := outdatedModeModel(t, 2)
	m.width, m.height = 140, 24
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	hint := stripANSI(m.pageSpec().Hint(m))
	for _, want := range []string{"move", "attach", "next", "prev", "resolve", "delete", "cancel", "click pre-attach", "double-click attach"} {
		if !strings.Contains(hint, want) {
			t.Fatalf("outdated mode hint missing %q: %q", want, hint)
		}
	}
	// The footer line at a wide width shows the mouse hints and keeps tail.
	foot := footerOf(m)
	if !strings.Contains(foot, "click pre-attach") {
		t.Fatalf("wide footer should show the mouse hint: %q", foot)
	}
	if !strings.HasSuffix(strings.TrimRight(foot, " "), "/"+itoa(len(m.diffDisplay))) {
		t.Fatalf("footer should keep its tail: %q", foot)
	}
	// Entering pre-attach switches to the short attach/cancel hints.
	m.hasPreAttach = true
	m.preAttachOld, m.preAttachNew = 1, 0
	pre := stripANSI(m.pageSpec().Hint(m))
	if !strings.Contains(pre, "attach") || !strings.Contains(pre, "cancel") {
		t.Fatalf("pre-attach hint = %q", pre)
	}
	if strings.Contains(pre, "click pre-attach") {
		t.Fatalf("pre-attach hint must not repeat the mouse hint: %q", pre)
	}
}
