package ui

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestPageSpecChromeMatchesExpected(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 120, 30

	// Tree
	m.cur = pageTree
	spec := m.pageSpec()
	if !strings.Contains(stripANSI(spec.Title(m)), "tree") ||
		!strings.Contains(stripANSI(spec.Title(m)), "files ·") {
		t.Fatalf("tree title = %q", stripANSI(spec.Title(m)))
	}
	if !strings.Contains(stripANSI(spec.Right(m)), "‹") {
		t.Fatalf("tree right = %q", stripANSI(spec.Right(m)))
	}
	if len(spec.Quick(m)) == 0 {
		t.Fatalf("tree quick actions = %d, want > 0", len(spec.Quick(m)))
	}
	if !strings.Contains(spec.Hint(m), "¹²³ quick") {
		t.Fatalf("tree hint = %q", spec.Hint(m))
	}
	if !strings.Contains(spec.Tail(m), "rows ") {
		t.Fatalf("tree tail = %q", spec.Tail(m))
	}

	// Diff
	m.cur = pageDiff
	m.diffPath = "a.txt"
	m.diffFile = nil
	spec = m.pageSpec()
	if !strings.Contains(stripANSI(spec.Title(m)), "diff") {
		t.Fatalf("diff title = %q", stripANSI(spec.Title(m)))
	}
	if len(spec.Quick(m)) != 0 {
		t.Fatalf("diff quick actions = %d, want 0", len(spec.Quick(m)))
	}
	if !strings.Contains(spec.Hint(m), "comment") {
		t.Fatalf("diff hint = %q", spec.Hint(m))
	}
	if !strings.Contains(spec.Tail(m), "/") {
		t.Fatalf("diff tail = %q", spec.Tail(m))
	}

	// Picker
	m.cur = pagePicker
	spec = m.pageSpec()
	if !strings.Contains(stripANSI(spec.Title(m)), "refs") {
		t.Fatalf("picker title = %q", stripANSI(spec.Title(m)))
	}
	if len(spec.Quick(m)) != 0 {
		t.Fatalf("picker quick actions = %d, want 0", len(spec.Quick(m)))
	}
	if spec.Hint(m) == "" || spec.Tail(m) != "" {
		t.Fatalf("picker hint=%q tail=%q", spec.Hint(m), spec.Tail(m))
	}

	// Help overlay
	m.cur = pageTree
	m.showHelp = true
	spec = m.pageSpec()
	if !strings.Contains(stripANSI(spec.Title(m)), "help") {
		t.Fatalf("help title = %q", stripANSI(spec.Title(m)))
	}
	if len(spec.Quick(m)) != 0 || !spec.QuickOff {
		t.Fatalf("help quick actions = %d off=%v, want 0/true", len(spec.Quick(m)), spec.QuickOff)
	}

	// Repository picker
	rm, _ := repoPickerModel(t)
	rm.cur = pageRepo
	spec = rm.pageSpec()
	if !strings.Contains(stripANSI(spec.Title(rm)), "repos") {
		t.Fatalf("repo title = %q", stripANSI(spec.Title(rm)))
	}
	if len(spec.Quick(rm)) != 0 {
		t.Fatalf("repo quick actions = %d, want 0", len(spec.Quick(rm)))
	}
	if strings.Contains(stripANSI(spec.Right(rm)), "‹") {
		t.Fatalf("repo right should be scan root, not chips: %q", stripANSI(spec.Right(rm)))
	}
}

func TestTreeQuickActionsKeysAndLabels(t *testing.T) {
	m := newQuickModel(t, 6)
	actions := treeQuickActions(m)
	if len(actions) != 3 {
		t.Fatalf("tree actions = %d, want 3", len(actions))
	}
	if actions[0].Key != 1 || actions[1].Key != 2 || actions[2].Key != 3 {
		t.Fatalf("tree keys = %d %d %d", actions[0].Key, actions[1].Key, actions[2].Key)
	}
	if !actions[2].Editable || actions[2].Prefix != "last " || actions[2].Default != "1" {
		t.Fatalf("last action = %+v, want editable with prefix/default", actions[2])
	}
}

func TestHeaderLayoutFromSpecWithoutPageType(t *testing.T) {
	m := newQuickModel(t, 6)
	m.width, m.height = 120, 30

	// A synthetic page spec on the diff page proves the header layout and
	// action rendering come from the declaration, not from pageTree.
	ran := false
	spec := pageSpec{
		Title: func(model) string { return " synthetic" },
		Right: func(model) string { return "R" },
		Quick: func(model) []quickAction {
			return []quickAction{{
				Key:   7,
				Label: "act",
				Run: func(mm model, _ string) (tea.Model, tea.Cmd, bool) {
					ran = true
					return mm, nil, true
				},
			}}
		},
	}
	hl := m.computeHeaderFor(spec, spec.Title(m))
	if hl.shown != 1 || !strings.Contains(stripANSI(hl.quick), "⁷ act") {
		t.Fatalf("synthetic quick block: shown=%d quick=%q", hl.shown, stripANSI(hl.quick))
	}
	mm := &m
	if _, _, ok := mm.runQuickActionFor(spec, 7); !ok || !ran {
		t.Fatalf("synthetic action did not run: ok=%v ran=%v", ok, ran)
	}
}

func TestQuickActionKeysUnavailableOnPagesWithoutActions(t *testing.T) {
	m := newQuickModel(t, 6)
	m.cur = pageDiff
	m.diffLines = []string{"a"}
	m.diffPlain = []string{"a"}
	prev := m.source
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
	m = nm.(model)
	if m.source != prev || cmd != nil {
		t.Fatalf("diff digit must not run tree actions: %+v cmd=%v", m.source, cmd)
	}
	if _, ok := m.quickActionByKey(2); ok {
		t.Fatal("diff page must declare no quick actions")
	}
	// Hover/click on the header where tree would have quick buttons does
	// nothing on diff.
	if btn := m.quickButtonAt(tea.MouseMsg{X: 70, Y: 0}); btn != 0 {
		t.Fatalf("diff quickButtonAt = %d, want 0", btn)
	}
	// Sanity: tree still declares them.
	m.cur = pageTree
	if _, ok := m.quickActionByKey(2); !ok {
		t.Fatal("tree page should declare action 2")
	}
}

func TestPagespecHandlersDriveHoverAndKeys(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 20
	// Tree keys via spec
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	m = nm.(model)
	if !m.showAll {
		t.Fatal("tree key a should toggle low-attention via spec handler")
	}
	// Tree mouse via spec: click a row and check it becomes the selection. Start
	// the cursor elsewhere so a no-op click cannot pass by accident.
	if len(m.rows) == 0 {
		t.Skip("no rows")
	}
	row := len(m.rows) - 1
	if row == 0 && len(m.rows) == 1 {
		// Single row: click it after moving the cursor is not needed; still
		// verify the click maps to the list by choosing the first row with a
		// non-zero start offset below.
		row = 0
	}
	m.cursor = 0
	y := row + 3 // header=0, rule=1, root=2, first list row=3
	if row == 0 {
		// With only one row the cursor is already on it; clicking a body row
		// outside the list must not move it, and the list row click maps to 0.
		nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 5, Y: y})
		m = nm.(model)
		if m.cursor != 0 {
			t.Fatalf("tree mouse via spec selected %d, want 0", m.cursor)
		}
	} else {
		nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 5, Y: y})
		m = nm.(model)
		if m.cursor != row {
			t.Fatalf("tree mouse via spec selected %d, want %d", m.cursor, row)
		}
	}
	// Switching to diff and back keeps the right handlers.
	m.cur = pageDiff
	m.diffLines = []string{"a"}
	m.diffPlain = []string{"a"}
	m.diffDisplay = []diffDisplay{{codeIdx: 0}}
	m.diffCur = 0
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelDown, X: 5, Y: 5})
	m = nm.(model)
	if m.cur != pageDiff {
		t.Fatalf("wheel on diff changed page: %v", m.cur)
	}
}

func TestUpdateTreeStillReachableViaSpec(t *testing.T) {
	_, m := newModelRepo(t)
	m.cursor = 0
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	m = nm.(model)
	if m.cursor == 0 && len(m.rows) > 1 {
		t.Fatal("j should move tree cursor through spec keys handler")
	}
}

func TestTreeTailFitsViewport(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 10 // bodyHeight 6; tree shows root + 5 list rows
	m.showAll = true
	m.rebuild()
	for len(m.rows) < 12 {
		m.rows = append(m.rows, m.rows[0])
	}
	tail := m.pageSpec().Tail(m)
	wantRows := m.treeViewport().listRows()
	var a, b int
	if _, err := fmt.Sscanf(tail, " %d/%d · rows %d-%d ", new(int), new(int), &a, &b); err != nil {
		t.Fatalf("unexpected tail %q: %v", tail, err)
	}
	if b-a+1 != wantRows {
		t.Fatalf("tail %q shows %d rows, viewport fits %d", tail, b-a+1, wantRows)
	}
}
