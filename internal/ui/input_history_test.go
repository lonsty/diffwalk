package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestHistBrowseUnit(t *testing.T) {
	var h histBrowse
	if next, changed := h.up(""); next != "" || changed {
		t.Fatalf("empty history up = %q changed=%v", next, changed)
	}
	h.push("")
	if len(h.entries) != 0 {
		t.Fatalf("blank push recorded %v", h.entries)
	}
	h.push("foo")
	h.push("foo") // adjacent duplicate ignored
	h.push("bar")
	if strings.Join(h.entries, ",") != "foo,bar" {
		t.Fatalf("entries = %v", h.entries)
	}
	next, changed := h.up("")
	if next != "bar" || !changed {
		t.Fatalf("first up = %q changed=%v", next, changed)
	}
	next, _ = h.up(next)
	if next != "foo" {
		t.Fatalf("second up = %q", next)
	}
	next, _ = h.up(next) // at oldest: stays
	if next != "foo" {
		t.Fatalf("up at oldest = %q", next)
	}
	next, _ = h.down(next)
	if next != "bar" {
		t.Fatalf("down = %q", next)
	}
	next, changed = h.down(next)
	if next != "" || !changed {
		t.Fatalf("down past newest = %q changed=%v, want draft", next, changed)
	}
	if next, changed := h.down(""); next != "" || changed {
		t.Fatalf("down when not browsing = %q changed=%v", next, changed)
	}
	// Edited text becomes the new draft.
	if next, _ := h.up(""); next != "bar" {
		t.Fatalf("up = %q", next)
	}
	edited := "barx"
	if next, changed := h.up(edited); next != "bar" || !changed {
		t.Fatalf("up after edit = %q changed=%v, want bar saved as draft", next, changed)
	}
	if next, _ := h.down("bar"); next != "barx" {
		t.Fatalf("down after edit = %q, want barx", next)
	}
	// Limit drops the oldest entries.
	h = histBrowse{}
	for i := 0; i < histLimit+5; i++ {
		h.push(strings.Repeat("x", i+1))
	}
	if len(h.entries) != histLimit {
		t.Fatalf("entries = %d, want %d", len(h.entries), histLimit)
	}
	if h.entries[0] != strings.Repeat("x", 6) {
		t.Fatalf("oldest kept = %q", h.entries[0])
	}
}

func pressKeyMsg(m model, k string) model {
	var msg tea.KeyMsg
	switch k {
	case "up":
		msg = tea.KeyMsg{Type: tea.KeyUp}
	case "down":
		msg = tea.KeyMsg{Type: tea.KeyDown}
	default:
		msg = keyMsgFor(k)
	}
	nm, _ := m.Update(msg)
	return nm.(model)
}

func pressString(m model, s string) model {
	for _, r := range s {
		nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = nm.(model)
	}
	return m
}

func TestDiffSearchHistoryBrowse(t *testing.T) {
	t.Setenv("DIFFWALK_HOME", t.TempDir())
	m := diffModelWithLines(t, unifiedLines())
	m.width, m.height = 120, 30
	// Search "TWO" and commit with Enter; Esc clears the query/hits.
	m = pressKeyMsg(m, "/")
	m = pressString(m, "TWO")
	if len(m.searchHits) == 0 {
		t.Fatal("search should match TWO")
	}
	m = pressKeyMsg(m, "enter")
	if m.searchMode {
		t.Fatal("enter should leave search mode")
	}
	if m.searchQuery != "TWO" {
		t.Fatalf("query after enter = %q", m.searchQuery)
	}
	m = pressKeyMsg(m, "/")
	m = pressKeyMsg(m, "esc")
	if m.searchQuery != "" || m.searchMode {
		t.Fatalf("esc should clear search: %q mode=%v", m.searchQuery, m.searchMode)
	}
	// Second search: Up restores the committed query and recomputes hits.
	m = pressKeyMsg(m, "/")
	if m.searchQuery != "" {
		t.Fatalf("new search should start empty, got %q", m.searchQuery)
	}
	m = pressKeyMsg(m, "up")
	if m.searchQuery != "TWO" {
		t.Fatalf("up = %q, want TWO", m.searchQuery)
	}
	if len(m.searchHits) == 0 || m.searchCursor != len([]rune("TWO")) {
		t.Fatalf("hits=%v cursor=%d, want recomputed hits and cursor at end", m.searchHits, m.searchCursor)
	}
	// Down restores the empty draft.
	m = pressKeyMsg(m, "down")
	if m.searchQuery != "" {
		t.Fatalf("down draft = %q, want empty", m.searchQuery)
	}
	if len(m.searchHits) != 0 {
		t.Fatalf("draft should refresh hits, got %v", m.searchHits)
	}
}

func TestTreeFilterHistoryAndMultipleEntries(t *testing.T) {
	t.Setenv("DIFFWALK_HOME", t.TempDir())
	m := testModel(4)
	m.width, m.height = 120, 30
	for _, q := range []string{"file_1", "file_3"} {
		m = pressKeyMsg(m, "/")
		m = pressString(m, q)
		m = pressKeyMsg(m, "enter")
		// Clear for the next query.
		m = pressKeyMsg(m, "/")
		m = pressKeyMsg(m, "esc")
	}
	m = pressKeyMsg(m, "/")
	m = pressKeyMsg(m, "up")
	if m.filter != "file_3" {
		t.Fatalf("up = %q, want file_3", m.filter)
	}
	m = pressKeyMsg(m, "up")
	if m.filter != "file_1" {
		t.Fatalf("second up = %q, want file_1", m.filter)
	}
	if len(m.rows) == 0 {
		t.Fatal("browsing should refresh rows for file_1")
	}
	// Typing edits the browsed entry and restarts browsing on the next Up.
	m = pressString(m, "x")
	m = pressKeyMsg(m, "up")
	if m.filter != "file_3" {
		t.Fatalf("up after edit = %q, want file_3", m.filter)
	}
	m = pressKeyMsg(m, "down")
	if m.filter != "file_1x" {
		t.Fatalf("down after edit = %q, want draft file_1x", m.filter)
	}
	// Esc clears the input but keeps history.
	m = pressKeyMsg(m, "esc")
	if m.filter != "" || m.filterMode {
		t.Fatalf("esc: filter=%q mode=%v", m.filter, m.filterMode)
	}
	m = pressKeyMsg(m, "/")
	m = pressKeyMsg(m, "up")
	if m.filter != "file_3" {
		t.Fatalf("history lost after esc: up = %q", m.filter)
	}
}

func TestCommentsFilterHistory(t *testing.T) {
	t.Setenv("DIFFWALK_HOME", t.TempDir())
	m, _ := overviewFilterModel(t)
	m = pressKeyMsg(m, "C")
	m = pressKeyMsg(m, "/")
	m = pressString(m, "parser")
	m = pressKeyMsg(m, "enter")
	vis := m.commentsVisibleCached()
	if len(vis) != 1 {
		t.Fatalf("visible = %d, want 1", len(vis))
	}
	m = pressKeyMsg(m, "/")
	m = pressKeyMsg(m, "esc")
	m = pressKeyMsg(m, "/")
	m = pressKeyMsg(m, "up")
	if m.commentsPage.filter != "parser" {
		t.Fatalf("overview history up = %q", m.commentsPage.filter)
	}
	if got := len(m.commentsVisibleCached()); got != 1 {
		t.Fatalf("visible after browse = %d, want 1", got)
	}
}

func TestHistoryEscDoesNotRecordAndJumpIgnoresHistory(t *testing.T) {
	t.Setenv("DIFFWALK_HOME", t.TempDir())
	m := testModel(3)
	m.width, m.height = 120, 30
	// Esc in the tree filter records nothing.
	m = pressKeyMsg(m, "/")
	m = pressString(m, "nope")
	m = pressKeyMsg(m, "esc")
	if h := m.historyBrowse(inputTreeFilter); h != nil && len(h.entries) != 0 {
		t.Fatalf("esc recorded history: %v", h.entries)
	}
	// The diff line-number jump neither browses nor records history.
	dm := diffModelWithLines(t, unifiedLines())
	dm.width, dm.height = 120, 30
	dm = pressKeyMsg(dm, ":")
	dm = pressKeyMsg(dm, "up")
	if dm.jumpInput != "" {
		t.Fatalf("jump up changed input: %q", dm.jumpInput)
	}
	dm = pressString(dm, "2")
	dm = pressKeyMsg(dm, "enter")
	if h := dm.historyBrowse(inputDiffJump); h != nil {
		t.Fatalf("jump recorded history: %+v", h)
	}
	// Adjacent duplicate commits are not stored twice.
	dm = pressKeyMsg(dm, "/")
	dm = pressString(dm, "one")
	dm = pressKeyMsg(dm, "enter")
	dm = pressKeyMsg(dm, "/")
	dm = pressString(dm, "one")
	dm = pressKeyMsg(dm, "enter")
	h := dm.historyBrowse(inputDiffSearch)
	if h == nil || len(h.entries) != 1 {
		t.Fatalf("diff search history = %+v, want one entry", h)
	}
}

func TestHistoryUpBeforeAnyCommitIsNoop(t *testing.T) {
	t.Setenv("DIFFWALK_HOME", t.TempDir())
	m := diffModelWithLines(t, unifiedLines())
	m.width, m.height = 120, 30
	m = pressKeyMsg(m, "/")
	m = pressKeyMsg(m, "up")
	m = pressKeyMsg(m, "down")
	if m.searchQuery != "" || len(m.searchHits) != 0 {
		t.Fatalf("browse without history changed state: query=%q hits=%v", m.searchQuery, m.searchHits)
	}
	if !m.searchMode {
		t.Fatal("Up/Down without history must not leave search mode")
	}
	// The page handler still consumes the key (no cursor movement side effects).
	if m.searchCursor != 0 {
		t.Fatalf("searchCursor = %d", m.searchCursor)
	}
}
