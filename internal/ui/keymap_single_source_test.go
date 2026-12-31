package ui

import (
	"os"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// TestKeymapIDsUnique guards that every keymap row has a unique non-empty ID.
func TestKeymapIDsUnique(t *testing.T) {
	seen := map[string]bool{}
	for _, e := range keymap {
		if e.ID == "" {
			t.Fatalf("keymap entry with empty id: %+v", e)
		}
		if seen[e.ID] {
			t.Fatalf("duplicate keymap id %q", e.ID)
		}
		seen[e.ID] = true
		if e.Short != "" && e.HintKey == "" && e.Keys == "" {
			t.Fatalf("footer entry %q has neither HintKey nor Keys", e.ID)
		}
		if e.Long == "" && e.Short == "" {
			t.Fatalf("keymap entry %q has no copy at all", e.ID)
		}
		// Every footer hint entry must carry a description: a keycap-only
		// hint with an empty Short renders as a bare key name.
		if e.HintKey != "" && e.Short == "" && e.Keys == "" {
			t.Fatalf("footer hint entry %q has no Short description", e.ID)
		}
		if e.HintKey != "" && !strings.Contains(e.Short, "") && e.Short == "" && strings.HasPrefix(e.ID, "tree-") && e.Keys != "" && e.Long != "" && strings.Contains(e.Keys, " ") {
			t.Fatalf("multi-key hint entry %q needs a Short description", e.ID)
		}
	}
	// The tree footer's refs hint must have a description.
	if e := keymapByID["tree-refs"]; e == nil || e.Short == "" {
		t.Fatalf("tree-refs must define Short for the tree footer hint: %+v", e)
	}
	if e := keymapByID["outdated-skip"]; e == nil || e.HintKey != "}" || e.Short != "next" {
		t.Fatalf("outdated-skip entry = %+v, want } next", e)
	}
	if e := keymapByID["outdated-prev"]; e == nil || e.HintKey != "{" || e.Short != "prev" {
		t.Fatalf("outdated-prev entry = %+v, want { prev", e)
	}
}

// TestKeymapHintIDsResolve guards that every hint id referenced by each
// page's idle and mode hint resolves against the table: hintFor/hintDescFor
// and hintGroupItems (which resolves through hintKey/hintDesc too) panic on
// an unknown ID.
func TestKeymapHintIDsResolve(t *testing.T) {
	// Tree idle + show-all + input editing.
	_, m := newModelRepo(t)
	m.width, m.height = 100, 30
	for _, setup := range []func(){
		func() {},
		func() { m.showAll = true },
		func() {
			m.showAll = false
			m.hdr = headerEditing
			m.headerEditKey = quickLastN
			m.quickNSelected = true
		},
	} {
		setup()
		if m.pageSpec().Hint(m) == "" {
			t.Fatalf("tree hint empty for cur=%v", m.cur)
		}
	}
	m.hdr = headerIdle

	// Diff idle, editor, search, outdated and pre-attach don't panic.
	dm := diffModelWithLines(t, unifiedLines())
	dm.width, dm.height = 120, 30
	_ = dm.pageSpec().Hint(dm)
	dm.diffCur = 1
	nm, _ := dm.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	dm = nm.(model)
	_ = dm.pageSpec().Hint(dm)
	dm2 := diffModelWithLines(t, unifiedLines())
	dm2.width, dm2.height = 120, 30
	nm2, _ := dm2.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	dm2 = nm2.(model)
	_ = dm2.pageSpec().Hint(dm2)
	om := outdatedModeModel(t, 2)
	nm3, _ := om.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	om = nm3.(model)
	_ = om.pageSpec().Hint(om)

	// Picker, repo, claude, help hints.
	for _, cur := range []page{pagePicker, pageRepo, pageClaude, pageComments} {
		m.cur = cur
		if m.pageSpec().Hint(m) == "" {
			t.Fatalf("hint empty for page %v", cur)
		}
	}
	m.cur = pageTree
	m.showHelp = true
	_ = m.pageSpec().Hint(m)
}

// TestKeymapCopyConsistent checks the single-source table reaches the help
// page and --help with the same outdated wording and no stale reattach name.
func TestKeymapCopyConsistent(t *testing.T) {
	m := testModel(0)
	help := stripANSI(strings.Join(m.helpLines(), "\n"))
	usage := KeymapUsageText()
	if strings.Contains(help, "reattach") {
		t.Fatalf("help page must not say reattach:\n%s", help)
	}
	if strings.Contains(usage, "reattach") {
		t.Fatalf("--help key block must not say reattach:\n%s", usage)
	}
	for _, want := range []string{"outdated", "attach", "} next", "resolve", "delete"} {
		if !strings.Contains(help, want) {
			t.Fatalf("help missing %q for outdated mode:\n%s", want, help)
		}
		if !strings.Contains(usage, want) {
			t.Fatalf("--help missing %q for outdated mode:\n%s", want, usage)
		}
	}
	// The unified back entry exists and the old h/left aliases are gone from
	// the key tables and the generated docs.
	if _, ok := keymapByID["back"]; !ok {
		t.Fatal("keymap missing the unified back entry")
	}
	if !strings.Contains(help, "back one level") || !strings.Contains(usage, "back one level") {
		t.Fatal("help and --help must document the unified back entry")
	}
	// The comment editor's Ctrl+S description names its real role: the same as
	// Enter, never a Shift+Enter fallback (Ctrl+J is the newline fallback).
	if strings.Contains(help, "fallback for terminals that cannot report Shift+Enter") {
		t.Fatalf("help still describes Ctrl+S as a Shift+Enter fallback:\n%s", help)
	}
	if e := keymapByID["editor-save-alt"]; e == nil || !strings.Contains(e.Long, "same as Enter") {
		t.Fatalf("editor-save-alt entry = %+v, want save (same as Enter)", e)
	}
	if e := keymapByID["editor-newline"]; e == nil || !strings.Contains(e.Long, "Ctrl+J") || !strings.Contains(e.Long, "Shift+Enter") {
		t.Fatalf("editor-newline entry = %+v, want Ctrl+J fallback wording", e)
	}
	for _, id := range []string{"back", "tree-esc", "diff-esc", "picker-cancel", "claude-cancel"} {
		e, ok := keymapByID[id]
		if !ok {
			t.Fatalf("keymap missing back-related entry %q", id)
		}
		if strings.Contains(e.Keys, "h") || strings.Contains(e.Keys, "←") || strings.Contains(e.ReadmeKeys, "h") || strings.Contains(e.ReadmeKeys, "←") {
			t.Fatalf("back entry %q must not list h/left aliases: keys=%q readme=%q", id, e.Keys, e.ReadmeKeys)
		}
	}
	// Every usage entry appears in the help page too.
	for _, e := range keymap {
		if e.Usage && e.Keys != "" && !strings.Contains(help, e.Keys) {
			t.Fatalf("help missing usage key %q (%s)", e.Keys, e.ID)
		}
	}
	// The interactive help wraps long descriptions to the terminal width, so
	// compare each entry's own wrapped rows (whitespace collapsed) against its
	// keymap copy at both a wide and a narrow width.
	for _, width := range []int{120, 80, 40} {
		m.width = width
		for _, e := range keymap {
			if e.HelpSec == "" || e.Long == "" {
				continue
			}
			rows := m.helpEntryRows(e.Keys, e.Long, e.Notes)
			for i := range rows {
				rows[i] = stripANSI(rows[i])
			}
			// Compare with all whitespace removed: hard-wrapped long words
			// split without inserting spaces, so only the non-space characters
			// must survive in order.
			if got := strings.Join(strings.Fields(strings.Join(rows, "\n")), ""); !strings.Contains(got, strings.Join(strings.Fields(e.Long), "")) {
				t.Fatalf("width %d entry %q wrapped copy = %q, want to contain %q", width, e.ID, got, e.Long)
			}
		}
	}
}

// TestReadmeKeymapUpToDate guards that README's generated keymap block matches
// the table. Run with UPDATE_README=1 to rewrite the block in place.
func TestReadmeKeymapUpToDate(t *testing.T) {
	raw, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatalf("read README: %v", err)
	}
	const startMark = "<!-- keymap:start -->\n"
	const endMark = "<!-- keymap:end -->"
	s := string(raw)
	si := strings.Index(s, startMark)
	ei := strings.Index(s, endMark)
	if si < 0 || ei < si {
		t.Fatalf("README missing keymap markers")
	}
	want := readmeKeymapMarkdown()
	got := strings.TrimSpace(s[si+len(startMark) : ei])
	want = strings.TrimSpace(want)
	if got != want {
		if os.Getenv("UPDATE_README") == "1" {
			updated := s[:si+len(startMark)] + want + "\n" + s[ei:]
			if err := os.WriteFile("../../README.md", []byte(updated), 0o644); err != nil {
				t.Fatalf("write README: %v", err)
			}
			return
		}
		t.Fatalf("README keymap block is stale; run `UPDATE_README=1 go test ./internal/ui -run TestReadmeKeymapUpToDate`")
	}
}
