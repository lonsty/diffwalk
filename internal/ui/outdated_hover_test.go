package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/comment"
	"github.com/lonsty/diffwalk/internal/store"
)

// TestOutdatedHoverDoesNotRereadStore guards that mouse motion in outdated
// mode only updates the hover row and does not reload the comment store (which
// would hit SQLite on every hover row). A non-motion press still rereads.
func TestOutdatedHoverDoesNotRereadStore(t *testing.T) {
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

	// Externally add a second comment via the store; a motion event must not
	// absorb it into memory, while a press event does reread.
	db, err := store.Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	scope := m.rangeKey()
	if _, err := db.CreateComment(store.NewComment{
		Scope: scope, Path: "a.txt", Old: 4, New: 0, Quote: "old line 4",
		Body: "external", Blob: "",
	}, store.Actor{Name: "cli", Source: comment.SourceClaude}); err != nil {
		t.Fatal(err)
	}

	before := len(m.comments["a.txt"])
	// Motion over a body row updates hoverRow without rereading.
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionMotion, Button: tea.MouseButtonNone, X: 5, Y: 4})
	m = nm.(model)
	if got := len(m.comments["a.txt"]); got != before {
		t.Fatalf("motion reread comments: %d -> %d", before, got)
	}
	// Press (click) rereads and absorbs the external comment.
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 5, Y: 4})
	m = nm.(model)
	if got := len(m.comments["a.txt"]); got <= before {
		t.Fatalf("press should reread comments: %d -> %d", before, got)
	}
}

// TestRepoPickerFilteredHintHidesFold guards that a kept repository filter
// shows the filtered-view hint (edit/clear filter) instead of advertising the
// no-op fold key.
func TestRepoPickerFilteredHintHidesFold(t *testing.T) {
	m := repoFilterTestModel(t)
	m.width, m.height = 100, 30
	// Enter the filter, type a query, then keep it with Enter.
	m = pressKey(m, "/")
	for _, r := range "proj1" {
		m = pressKey(m, string(r))
	}
	m = pressKey(m, "enter")
	if m.rps.filterMode || !m.rps.filtering() {
		t.Fatalf("setup: filterMode=%v filtering=%v", m.rps.filterMode, m.rps.filtering())
	}
	hint := stripANSI(m.pageSpec().Hint(m))
	if !strings.Contains(hint, "edit filter") || !strings.Contains(hint, "clear") {
		t.Fatalf("kept-filter hint = %q, want edit filter / clear", hint)
	}
	if strings.Contains(hint, "fold") {
		t.Fatalf("kept-filter hint must not advertise fold: %q", hint)
	}
	// Clearing the filter restores the idle hint with fold.
	m = pressKey(m, "esc")
	if m.rps.filtering() {
		t.Fatal("esc should clear the kept repo filter")
	}
	idle := stripANSI(m.pageSpec().Hint(m))
	if !strings.Contains(idle, "filter") || !strings.Contains(idle, "rescan") {
		t.Fatalf("idle hint after clear = %q", idle)
	}
}
