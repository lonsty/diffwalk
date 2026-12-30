package ui

import (
	"os"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestOptionsFromEnvWhitespace(t *testing.T) {
	cases := []struct {
		env  string
		want bool
	}{
		{"ignore", true},
		{"1", true},
		{"TRUE", true},
		{" Ignore ", true},
		{"off", false},
		{"", false},
	}
	for _, c := range cases {
		t.Setenv("DIFFWALK_WHITESPACE", c.env)
		if got := OptionsFromEnv().IgnoreWhitespace; got != c.want {
			t.Fatalf("DIFFWALK_WHITESPACE=%q -> %v, want %v", c.env, got, c.want)
		}
	}
}

func TestDiffWhitespaceKeyTogglesAndReloads(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width, m.height = 120, 30
	if m.diffIgnoreWS {
		t.Fatal("default must not ignore whitespace")
	}
	genBefore := m.reloadGen
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'w'}})
	m = nm.(model)
	if !m.diffIgnoreWS {
		t.Fatal("w must enable ignore whitespace")
	}
	if cmd == nil || !m.diffLoading || m.reloadGen != genBefore+1 || !m.reloading {
		t.Fatalf("w: cmd=%v loading=%v gen=%d/%d reloading=%v", cmd != nil, m.diffLoading, m.reloadGen, genBefore, m.reloading)
	}
	// Toggle back off.
	nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'w'}})
	m = nm.(model)
	if m.diffIgnoreWS || cmd == nil {
		t.Fatalf("second w: ignoreWS=%v cmd=%v", m.diffIgnoreWS, cmd != nil)
	}
}

func TestDiffWhitespaceBadgeAndHint(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width, m.height = 160, 30
	if title := stripANSI(m.pageSpec().Title(m)); strings.Contains(title, "[ignore-ws]") {
		t.Fatalf("badge shown while off: %q", title)
	}
	m.diffIgnoreWS = true
	if title := stripANSI(m.pageSpec().Title(m)); !strings.Contains(title, "[ignore-ws]") {
		t.Fatalf("title missing [ignore-ws] badge: %q", title)
	}
	if hint := stripANSI(m.pageSpec().Hint(m)); !strings.Contains(hint, "whitespace") {
		t.Fatalf("diff hint missing whitespace: %q", hint)
	}
}

func TestDiffWhitespaceModalIsolation(t *testing.T) {
	em := diffModelWithLines(t, unifiedLines())
	em.width, em.height = 120, 30
	em.diffCur = 1
	nm, _ := em.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	em = nm.(model)
	if !em.editor.open {
		t.Fatal("editor should open")
	}
	nm, _ = em.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'w'}})
	em = nm.(model)
	if em.diffIgnoreWS || em.editor.text() != "w" {
		t.Fatalf("editor w: ignoreWS=%v text=%q", em.diffIgnoreWS, em.editor.text())
	}
	sm := diffModelWithLines(t, unifiedLines())
	sm.width, sm.height = 120, 30
	nm, _ = sm.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	sm = nm.(model)
	nm, _ = sm.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'w'}})
	sm = nm.(model)
	if sm.diffIgnoreWS || sm.searchQuery != "w" {
		t.Fatalf("search w: ignoreWS=%v query=%q", sm.diffIgnoreWS, sm.searchQuery)
	}
}

func TestReloadInputCarriesIgnoreWhitespace(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.diffIgnoreWS = true
	if in := m.reloadInput(); !in.ignoreWS {
		t.Fatal("reloadInput must carry ignoreWS")
	}
	m.diffIgnoreWS = false
	if in := m.reloadInput(); in.ignoreWS {
		t.Fatal("reloadInput ignoreWS must be false when off")
	}
}

func TestDiffWhitespaceDocsSynced(t *testing.T) {
	rawBytes, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatalf("read README: %v", err)
	}
	raw := string(rawBytes)
	if !strings.Contains(raw, "| `DIFFWALK_WHITESPACE` |") {
		t.Fatal("README config table missing DIFFWALK_WHITESPACE")
	}
	if !strings.Contains(raw, "| `w` | toggle ignoring whitespace-only changes |") {
		t.Fatal("README keymap missing w whitespace row")
	}
	usageBytes, err := os.ReadFile("../../cmd/diffwalk/main.go")
	if err != nil {
		t.Fatalf("read main.go: %v", err)
	}
	if !strings.Contains(string(usageBytes), "DIFFWALK_WHITESPACE") {
		t.Fatal("--help usage missing DIFFWALK_WHITESPACE")
	}
}

func TestIgnoreWhitespaceToggleKeepsOutdatedAndMarksStable(t *testing.T) {
	repo, m := newModelRepo(t)
	m.width, m.height = 100, 30
	// Comment on a.txt (a real change), then toggle ignore whitespace on and
	// off through the model's synchronous reload path: comment state and
	// reviewed marks must not flip because of the view filter.
	m2, err := New(repo, "HEAD", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	m2.width, m2.height = 100, 30
	m2.cur = pageDiff
	m2.diffPath = "a.txt"
	m2.diffFile = m2.fileAt("a.txt")
	m2.base = m2.base.Resolved(m2.repo)
	m2.head = m2.head.Resolved(m2.repo)
	m2.applyDiffLoaded(unifiedLines(), "")
	m2.setComment(0, 2, "TWO", "check")
	c, ok := m2.commentFor(0, 2)
	if !ok {
		t.Fatal("comment not created")
	}
	if m2.isOutdated("a.txt", c.ID) {
		t.Fatal("fresh comment must not be outdated")
	}
	// Mark a.txt reviewed, then toggle ignore whitespace on through the key
	// path (reloadCmd) and apply the result. The view filter must not change
	// the comment's outdated state or drop the reviewed mark.
	m2.setTreeNodeReviewed("a.txt", true)
	nm, cmd := m2.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'w'}})
	m2 = nm.(model)
	if cmd == nil {
		t.Fatal("w must return reload cmd")
	}
	msg, ok := cmd().(reloadMsg)
	if !ok {
		t.Fatal("expected reloadMsg")
	}
	if msg.err != nil {
		t.Fatalf("reload failed: %v", msg.err)
	}
	nm, _ = m2.Update(msg)
	m2 = nm.(model)
	if m2.isOutdated("a.txt", c.ID) {
		t.Fatal("toggle made the active comment outdated")
	}
	if f := m2.fileAt("a.txt"); f == nil || !f.Reviewed {
		t.Fatal("reviewed mark lost on toggle")
	}
	_ = m
}

func TestDiffWhitespaceKeyWithNoDiffOnlyFlips(t *testing.T) {
	// A tree-page w is not the diff key at all; on the diff page with no file
	// path there is nothing to reload, so the state flips without a command.
	m := testModel(0)
	m.width, m.height = 120, 30
	m.cur = pageTree
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'w'}})
	m = nm.(model)
	if m.diffIgnoreWS || cmd != nil {
		t.Fatalf("tree w: ignoreWS=%v cmd=%v", m.diffIgnoreWS, cmd != nil)
	}
	m.cur = pageDiff
	nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'w'}})
	m = nm.(model)
	if !m.diffIgnoreWS || cmd != nil {
		t.Fatalf("diff w without path: ignoreWS=%v cmd=%v", m.diffIgnoreWS, cmd != nil)
	}
}

func TestReloadErrorClearsDiffLoading(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width, m.height = 120, 30
	m.reloading = true
	m.diffLoading = true
	nm, _ := m.Update(reloadMsg{gen: m.reloadGen, err: errDummy{}})
	m = nm.(model)
	if m.diffLoading {
		t.Fatal("failed reload left diffLoading set")
	}
	if m.listErr == "" {
		t.Fatal("reload error not recorded")
	}
}

type errDummy struct{}

func (errDummy) Error() string { return "boom" }
