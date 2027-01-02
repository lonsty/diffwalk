package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// confirmView renders m's frame and returns the last (footer) line raw.
func confirmFooterRaw(m model) string {
	lines := strings.Split(m.View(), "\n")
	return lines[len(lines)-1]
}

func TestConfirmPromptBadgeAndStyle(t *testing.T) {
	// Delete comment on the diff page: red badge + prompt, d confirm keycap.
	m := diffModelWithLines(t, unifiedLines())
	m.width, m.height = 120, 24
	m.diffCur = 3
	m.rebuildDiffDisplay()
	m.setComment(0, 2, "TWO", "fix this")
	m.rebuildDiffDisplay()
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = nm.(model)
	if m.pendingConfirm != confirmDeleteComment {
		t.Fatalf("d should arm deletion, got %v", m.pendingConfirm)
	}
	raw := confirmFooterRaw(m)
	if !strings.Contains(raw, sgrFgOpen(m.theme.Deleted)+"[") {
		t.Fatalf("delete confirm badge should be red: %q", raw)
	}
	if !strings.Contains(raw, fg(m.theme.Deleted, "delete comment?")) {
		t.Fatalf("delete question should be red: %q", raw)
	}
	if !strings.Contains(raw, sgrBold+fg(m.theme.Body, "d")) {
		t.Fatalf("d keycap should be bold body: %q", raw)
	}
	plain := stripANSI(raw)
	for _, want := range []string{"[confirm]", "delete comment?", "d confirm", "any other key cancel"} {
		if !strings.Contains(plain, want) {
			t.Fatalf("delete confirm footer missing %q: %q", want, plain)
		}
	}
	// Cancel still works and shows the original notice.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'z'}})
	m = nm.(model)
	if m.pendingConfirm != confirmNone || m.notice != "delete cancelled" {
		t.Fatalf("cancel behaviour changed: pending=%v notice=%q", m.pendingConfirm, m.notice)
	}
	// Confirm deletes.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = nm.(model)
	if _, ok := m.commentFor(0, 2); ok {
		t.Fatal("second d should delete the comment")
	}
}

func TestConfirmPromptBatchAndIgnore(t *testing.T) {
	m, _, _, _ := setupBatchOverview(t)
	m.width, m.height = 120, 24
	m.commentsPage.filter = "b.txt"
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	*m = nm.(model)
	if m.pendingConfirm != confirmDeleteComments {
		t.Fatalf("pending = %v", m.pendingConfirm)
	}
	raw := confirmFooterRaw(*m)
	if !strings.Contains(raw, sgrFgOpen(m.theme.Deleted)+"[") {
		t.Fatalf("batch delete badge should be red: %q", raw)
	}
	if !strings.Contains(stripANSI(raw), "delete 1 comment?") {
		t.Fatalf("batch prompt missing count: %q", stripANSI(raw))
	}
	// Ignore config confirmation is amber (Modified), not red.
	m2 := testModel(0)
	m2.width, m2.height = 120, 24
	m2.pendingConfirm = confirmIgnoreConfig
	raw2 := confirmFooterRaw(m2)
	if !strings.Contains(raw2, sgrFgOpen(m2.theme.Modified)+"[") {
		t.Fatalf("ignore confirm badge should be amber: %q", raw2)
	}
	if strings.Contains(raw2, fg(m2.theme.Deleted, "write default ignore config?")) {
		t.Fatalf("ignore prompt should not be red: %q", raw2)
	}
	if !strings.Contains(stripANSI(raw2), "I confirm") || !strings.Contains(raw2, sgrBold+fg(m2.theme.Body, "I")) {
		t.Fatalf("ignore confirm keycap wrong: %q", raw2)
	}
}

func TestConfirmPromptEditorDiscardAndQuit(t *testing.T) {
	// Editor discard prompt: amber badge with Esc confirm keycap.
	m := diffModelWithLines(t, unifiedLines())
	m.width, m.height = 120, 24
	m.diffCur = 3
	m.rebuildDiffDisplay()
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("draft")})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if !m.editor.confirmDiscard {
		t.Fatal("first esc should arm discard")
	}
	raw := confirmFooterRaw(m)
	if !strings.Contains(raw, sgrFgOpen(m.theme.Modified)+"[") {
		t.Fatalf("discard badge should be amber: %q", raw)
	}
	if !strings.Contains(raw, sgrBold+fg(m.theme.Body, "Esc")) {
		t.Fatalf("Esc keycap should be bold: %q", raw)
	}
	plain := stripANSI(raw)
	for _, want := range []string{"discard unsaved comment?", "Esc confirm", "any other key keep editing"} {
		if !strings.Contains(plain, want) {
			t.Fatalf("discard footer missing %q: %q", want, plain)
		}
	}
	// Ctrl+C on dirty editor arms quit confirm (amber, Ctrl+C keycap).
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	m = nm.(model)
	if !m.editor.confirmQuit {
		t.Fatal("ctrl+c should arm quit confirm")
	}
	raw = confirmFooterRaw(m)
	if !strings.Contains(raw, sgrFgOpen(m.theme.Modified)+"[") {
		t.Fatalf("quit badge should be amber: %q", raw)
	}
	if !strings.Contains(stripANSI(raw), "quit diffwalk?") || !strings.Contains(stripANSI(raw), "Ctrl+C confirm") {
		t.Fatalf("quit footer text wrong: %q", stripANSI(raw))
	}
	if !strings.Contains(raw, sgrBold+fg(m.theme.Body, "Ctrl+C")) {
		t.Fatalf("Ctrl+C keycap should be bold: %q", raw)
	}
}

func TestConfirmPromptMonoAndNarrow(t *testing.T) {
	m := testModel(0)
	m.theme = monoTheme
	m.width, m.height = 100, 24
	m.pendingConfirm = confirmDeleteComment
	raw := confirmFooterRaw(m)
	if strings.Contains(raw, "\x1b[3") || strings.Contains(raw, "\x1b[9") {
		t.Fatalf("mono confirm footer carries colour: %q", raw)
	}
	if !strings.Contains(raw, sgrBold) {
		t.Fatalf("mono confirm footer lost bold keycap: %q", raw)
	}
	// Narrow widths keep the badge and tail without overflowing.
	dm := diffModelWithLines(t, unifiedLines())
	dm.diffCur = 3
	dm.rebuildDiffDisplay()
	dm.pendingConfirm = confirmDeleteComment
	for _, w := range []int{10, 20, 40, 80} {
		dm.width, dm.height = w, 24
		plain := stripANSI(confirmFooterRaw(dm))
		if vw(plain) > w {
			t.Fatalf("w=%d footer overflows (%d): %q", w, vw(plain), plain)
		}
	}
	// At a width that has room, the badge and tail both survive.
	dm.width, dm.height = 80, 24
	plain := stripANSI(confirmFooterRaw(dm))
	if !strings.Contains(plain, "[confirm]") {
		t.Fatalf("badge dropped at w=80: %q", plain)
	}
	// A page with a tail keeps the tail while confirming.
	tm := testModel(3)
	tm.width, tm.height = 100, 24
	tm.pendingConfirm = confirmDeleteComment
	tplain := stripANSI(confirmFooterRaw(tm))
	if !strings.Contains(tplain, "[confirm]") {
		t.Fatalf("tree confirm footer missing badge: %q", tplain)
	}
	if !strings.Contains(tplain, "1/") {
		t.Fatalf("tree confirm footer lost tail: %q", tplain)
	}
	// The plain text matches the historical prompt wording.
	if got := stripANSI(confirmFooterRaw(dm)); !strings.Contains(got, "delete comment?") || !strings.Contains(got, "d confirm") || !strings.Contains(got, "any other key cancel") {
		t.Fatalf("plain confirm copy changed: %q", got)
	}
	// The status bar text colour follows the confirmation kind.
	if _, c := dm.statusBarText(); c != dm.theme.Deleted {
		t.Fatalf("delete confirm status colour = %q, want Deleted", c)
	}
	im := testModel(0)
	im.pendingConfirm = confirmIgnoreConfig
	if _, c := im.statusBarText(); c != im.theme.Modified {
		t.Fatalf("ignore confirm status colour = %q, want Modified", c)
	}
	_ = tea.KeyEsc
}

// TestConfirmPromptThemesAndStructure checks the confirm badge/prompt colours
// across dark, light and mono themes and that the structured prompt parts
// join to exactly the historical plain text.
func TestConfirmPromptThemesAndStructure(t *testing.T) {
	cases := []struct {
		kind   confirmKind
		q, k   string
		danger bool
	}{
		{confirmDeleteComment, "delete comment?", "d", true},
		{confirmDeleteComments, "delete comments?", "d", true},
		{confirmIgnoreConfig, "write default ignore config?", "I", false},
	}
	for _, tc := range cases {
		q, k, tail := tc.kind.parts()
		if q != tc.q || k != tc.k || tail != "any other key cancel" {
			t.Fatalf("parts = %q/%q/%q", q, k, tail)
		}
		if got := tc.kind.prompt(); got != q+" "+k+" confirm · any other key cancel" {
			t.Fatalf("prompt = %q", got)
		}
	}
	for _, th := range []Theme{themes["dark"], themes["light"], monoTheme} {
		m := testModel(0)
		m.theme = th
		m.width, m.height = 120, 24
		m.pendingConfirm = confirmDeleteComment
		plain, key, ok := m.confirmPrompt()
		if !ok || key != "d" {
			t.Fatalf("%s: confirmPrompt = %q/%q/%v", th.Name, plain, key, ok)
		}
		if got := stripANSI(m.confirmMain()); got != plain {
			t.Fatalf("%s: styled plain text = %q, want %q", th.Name, got, plain)
		}
		raw := confirmFooterRaw(m)
		if th.Name == "mono" {
			if hasColorSGR(raw) {
				t.Fatalf("mono confirm footer carries colour: %q", raw)
			}
		} else {
			if !strings.Contains(raw, sgrFgOpen(th.Deleted)+"[") {
				t.Fatalf("%s: delete badge not red: %q", th.Name, raw)
			}
			if !strings.Contains(raw, fg(th.Deleted, "delete comment?")) {
				t.Fatalf("%s: question not red: %q", th.Name, raw)
			}
		}
		m.pendingConfirm = confirmIgnoreConfig
		raw = confirmFooterRaw(m)
		if th.Name != "mono" && !strings.Contains(raw, sgrFgOpen(th.Modified)+"[") {
			t.Fatalf("%s: ignore badge not amber: %q", th.Name, raw)
		}
	}
}

// TestConfirmQuitClearedByResetTransient guards the transient reset clears
// both editor confirmations.
func TestConfirmQuitClearedByResetTransient(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width, m.height = 100, 24
	m.diffCur = 3
	m.rebuildDiffDisplay()
	m.editor.open = true
	m.editor.confirmQuit = true
	m.editor.confirmDiscard = true
	m.resetTransient()
	if m.editor.confirmQuit || m.editor.confirmDiscard {
		t.Fatalf("resetTransient kept editor confirm state: quit=%v discard=%v", m.editor.confirmQuit, m.editor.confirmDiscard)
	}
}
