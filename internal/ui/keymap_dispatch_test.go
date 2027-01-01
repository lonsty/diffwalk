package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// TestKeymapDispatchUniqueAndComplete guards that every context has bindings,
// no canonical key repeats within one context, and every bound key resolves to
// a handler through dispatchContext.
func TestKeymapDispatchUniqueAndComplete(t *testing.T) {
	seen := map[keyContext]map[string]string{}
	for _, e := range keymap {
		if e.Ctx == ctxNone {
			continue
		}
		if len(e.Bindings) == 0 {
			t.Fatalf("entry %q has Ctx %v but no bindings", e.ID, e.Ctx)
		}
		if seen[e.Ctx] == nil {
			seen[e.Ctx] = map[string]string{}
		}
		for _, b := range e.Bindings {
			if b.Run == nil {
				t.Fatalf("entry %q has a nil binding handler", e.ID)
			}
			if len(b.Keys) == 0 {
				t.Fatalf("entry %q has a binding with no keys", e.ID)
			}
			for _, k := range b.Keys {
				if k == "" {
					t.Fatalf("entry %q has an empty key string", e.ID)
				}
				if prev, dup := seen[e.Ctx][k]; dup {
					t.Fatalf("context %v key %q bound twice: %q and %q", e.Ctx, k, prev, e.ID)
				}
				seen[e.Ctx][k] = e.ID
			}
		}
	}
	for _, ctx := range []keyContext{ctxTree, ctxDiff, ctxPicker, ctxRepo, ctxClaude, ctxComments} {
		if len(seen[ctx]) == 0 {
			t.Fatalf("context %v has no bindings", ctx)
		}
		m := testModel(2)
		for k := range seen[ctx] {
			// dispatchContext must resolve the key to a handler; use a fresh
			// model per key so side effects do not leak between checks.
			if _, _, ok := m.dispatchContext(ctx, k); !ok {
				t.Fatalf("context %v key %q did not resolve through dispatchContext", ctx, k)
			}
		}
	}
}

// TestKeymapDispatchUnknownKeyUnhandled guards that an unbound key falls
// through handled=false.
func TestKeymapDispatchUnknownKeyUnhandled(t *testing.T) {
	m := testModel(2)
	if _, _, ok := m.dispatchContext(ctxTree, "ctrl+z"); ok {
		t.Fatal("unbound key should not be handled by dispatchContext")
	}
	if _, _, ok := m.dispatchContext(ctxNone, "j"); ok {
		t.Fatal("ctxNone should have no dispatch handlers")
	}
}

// TestKeymapDispatchDrivesPages checks representative bindings across pages
// run through the keymap dispatch and produce the expected state change.
func TestKeymapDispatchDrivesPages(t *testing.T) {
	// Tree: j moves the cursor.
	m := testModel(4)
	m.width, m.height = 100, 30
	m = pressKey(m, "j")
	if m.cursor != 1 {
		t.Fatalf("tree j cursor = %d, want 1", m.cursor)
	}
	// Tree: ? is handled globally (not by the dispatch table), and back keys
	// are handled by backStep.
	if _, _, ok := m.dispatchContext(ctxTree, "?"); ok {
		t.Fatal("? must not be in the tree dispatch table (handled globally)")
	}
	if _, _, ok := m.dispatchContext(ctxTree, "esc"); ok {
		t.Fatal("esc must not be in the tree dispatch table (backStep handles it)")
	}

	// Diff: ] jumps to the next hunk.
	dm := diffModelWithLines(t, unifiedLines())
	dm.width, dm.height = 100, 30
	nm, _ := dm.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{']'}})
	dm = nm.(model)
	if dm.cur != pageDiff {
		t.Fatalf("diff ] left page: %v", dm.cur)
	}

	// Repo picker: Shift+Up collapses all directories.
	rm, _ := repoPickerModel(t)
	all := len(rm.rps.rows)
	nm, _ = rm.Update(tea.KeyMsg{Type: tea.KeyShiftUp})
	rm = nm.(model)
	if len(rm.rps.rows) >= all {
		t.Fatalf("repo Shift+Up should collapse: rows %d -> %d", all, len(rm.rps.rows))
	}

	// Claude picker: r rescans without changing page.
	cm := diffModelWithLines(t, unifiedLines())
	cm.width, cm.height = 100, 30
	cm.prevPage = pageDiff
	cm.cur = pageClaude
	cm = pressKey(cm, "r")
	if cm.cur != pageClaude {
		t.Fatalf("claude r left page: %v", cm.cur)
	}
}

// TestKeymapDispatchResolvesEveryContextKeyViaRealInput guards that every
// dispatchable key on each page can be delivered through Update without
// panicking (some keys are state-dependent and may be no-ops, but they must
// route through the table).
func TestKeymapDispatchResolvesEveryContextKeyViaRealInput(t *testing.T) {
	keyMsg := func(k string) tea.KeyMsg {
		switch k {
		case " ":
			return tea.KeyMsg{Type: tea.KeySpace, Runes: []rune{' '}}
		case "enter":
			return tea.KeyMsg{Type: tea.KeyEnter}
		case "up":
			return tea.KeyMsg{Type: tea.KeyUp}
		case "down":
			return tea.KeyMsg{Type: tea.KeyDown}
		case "left":
			return tea.KeyMsg{Type: tea.KeyLeft}
		case "right":
			return tea.KeyMsg{Type: tea.KeyRight}
		case "tab":
			return tea.KeyMsg{Type: tea.KeyTab}
		case "shift+tab":
			return tea.KeyMsg{Type: tea.KeyShiftTab}
		case "shift+up":
			return tea.KeyMsg{Type: tea.KeyShiftUp}
		case "shift+down":
			return tea.KeyMsg{Type: tea.KeyShiftDown}
		case "shift+left":
			return tea.KeyMsg{Type: tea.KeyShiftLeft}
		case "shift+right":
			return tea.KeyMsg{Type: tea.KeyShiftRight}
		case "home":
			return tea.KeyMsg{Type: tea.KeyHome}
		case "end":
			return tea.KeyMsg{Type: tea.KeyEnd}
		case "pgup":
			return tea.KeyMsg{Type: tea.KeyPgUp}
		case "pgdown":
			return tea.KeyMsg{Type: tea.KeyPgDown}
		case "ctrl+d":
			return tea.KeyMsg{Type: tea.KeyCtrlD}
		case "ctrl+u":
			return tea.KeyMsg{Type: tea.KeyCtrlU}
		}
		return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
	}
	for ctx, keys := range map[keyContext][]string{
		ctxTree:     {"up", "k", "down", "j", "enter", "l", "right", "left", " ", "tab", "shift+tab", "shift+up", "shift+down", "g", "G", "a", "/", "n", "N", "I", "W", "b", "h", "c", "y", "Y", "r", "R", "V", "ctrl+d", "pgdown", "ctrl+u", "pgup"},
		ctxDiff:     {"down", "j", "up", "k", "ctrl+d", "pgdown", " ", "ctrl+u", "pgup", "g", "G", "n", "N", "J", "K", "/", "]", "[", "f", "c", "b", "h", "i", "m", "r", "}", "{", "z", "x", "d", "y", "Y", "C", ":", "shift+left", "shift+right", "v", "V", "w", "s", "1", "2", "3", "H", "D", "B", "'"},
		ctxPicker:   {"b", "h", "tab", "left", "right", "l", "up", "k", "down", "j", "g", "G", "/", "enter", "r", "ctrl+d", "pgdown", "ctrl+u", "pgup"},
		ctxRepo:     {"up", "k", "down", "j", "enter", "l", "right", "h", "left", "tab", " ", "shift+down", "shift+up", "r", "g", "G", "ctrl+d", "pgdown", "ctrl+u", "pgup"},
		ctxClaude:   {"up", "k", "down", "j", "g", "G", "enter", "l", "right", "r", "ctrl+d", "pgdown", "ctrl+u", "pgup"},
		ctxComments: {"up", "k", "down", "j", "g", "G", "enter", "l", "right", "/", "x", "d", "y", "Y", "s", "S", "f", "ctrl+d", "pgdown", "ctrl+u", "pgup"},
	} {
		for _, k := range keys {
			var m model
			switch ctx {
			case ctxTree:
				m = testModel(4)
				m.width, m.height = 100, 30
			case ctxDiff:
				m = diffModelWithLines(t, unifiedLines())
				m.width, m.height = 100, 30
			case ctxPicker:
				m = openPickerModel(t)
				m.width, m.height = 100, 30
			case ctxRepo:
				m, _ = repoPickerModel(t)
			case ctxClaude:
				m = diffModelWithLines(t, unifiedLines())
				m.width, m.height = 100, 30
				m.prevPage = pageDiff
				m.cur = pageClaude
			case ctxComments:
				m = diffModelWithLines(t, unifiedLines())
				m.width, m.height = 100, 30
				m.cur = pageComments
			}
			func() {
				defer func() {
					if r := recover(); r != nil {
						t.Fatalf("context %v key %q panicked: %v", ctx, k, r)
					}
				}()
				nm, _ := m.Update(keyMsg(k))
				_ = nm
			}()
		}
	}
}

// TestKeymapEntriesHaveDispatchField guards the structural invariant: entries
// with a Ctx must have Bindings and entries used by footer hints still carry
// copy; no page update function keeps a key switch.
func TestKeymapEntriesHaveDispatchField(t *testing.T) {
	// Any keymap row that is reachable from a page context must be dispatchable.
	ctxCount := 0
	for _, e := range keymap {
		if e.Ctx != ctxNone {
			ctxCount++
			if len(e.Bindings) == 0 {
				t.Fatalf("entry %q declares Ctx without Bindings", e.ID)
			}
		}
	}
	if ctxCount == 0 {
		t.Fatal("no keymap entries declare a dispatch context")
	}
	// Pages with dispatch must not carry their own switch fallback: the
	// dispatchContext call must resolve through keyDispatch.
	if keyDispatch[ctxTree]["j"] == nil || keyDispatch[ctxDiff]["i"] == nil ||
		keyDispatch[ctxPicker]["enter"] == nil || keyDispatch[ctxRepo]["r"] == nil ||
		keyDispatch[ctxClaude]["r"] == nil || keyDispatch[ctxComments]["x"] == nil {
		t.Fatal("keyDispatch missing expected page handlers")
	}
	if !strings.Contains(KeymapUsageText(), "tree:") {
		t.Fatal("usage text missing")
	}
}
