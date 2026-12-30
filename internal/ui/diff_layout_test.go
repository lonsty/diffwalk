package ui

import (
	"os"
	"os/exec"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestParseDiffLayout(t *testing.T) {
	cases := []struct {
		in   string
		want diffLayout
		ok   bool
	}{
		{"auto", layoutAuto, true},
		{" AUTO ", layoutAuto, true},
		{"unified", layoutUnified, true},
		{"Unified", layoutUnified, true},
		{"split", layoutSplit, true},
		{"unify", layoutAuto, false},
		{"side-by-side", layoutAuto, false},
		{"", layoutAuto, false},
		{"bogus", layoutAuto, false},
	}
	for _, c := range cases {
		got, ok := parseDiffLayout(c.in)
		if ok != c.ok || got != c.want {
			t.Fatalf("parseDiffLayout(%q) = %v,%v want %v,%v", c.in, got, ok, c.want, c.ok)
		}
	}
}

func TestOptionsFromEnvLayout(t *testing.T) {
	cases := []struct {
		env  string
		want diffLayout
	}{
		{"split", layoutSplit},
		{"unified", layoutUnified},
		{"AUTO", layoutAuto},
		{"bogus", layoutAuto},
		{"", layoutAuto},
	}
	for _, c := range cases {
		t.Setenv("DIFFWALK_LAYOUT", c.env)
		if got := OptionsFromEnv().Layout; got != c.want {
			t.Fatalf("DIFFWALK_LAYOUT=%q -> %v, want %v", c.env, got, c.want)
		}
	}
	if got := DefaultOptions().Layout; got != layoutAuto {
		t.Fatalf("DefaultOptions layout = %v, want auto", got)
	}
}

func TestDeltaArgsLayouts(t *testing.T) {
	has := func(list []string, want string) bool {
		for _, a := range list {
			if a == want {
				return true
			}
		}
		return false
	}
	if has(deltaArgs(120, "dark", layoutAuto), "--side-by-side") {
		t.Fatal("auto at 120 must stay unified")
	}
	if !has(deltaArgs(200, "dark", layoutAuto), "--side-by-side") {
		t.Fatal("auto at 200 must use side-by-side")
	}
	if has(deltaArgs(200, "dark", layoutUnified), "--side-by-side") {
		t.Fatal("unified at 200 must not use side-by-side")
	}
	if !has(deltaArgs(80, "dark", layoutSplit), "--side-by-side") {
		t.Fatal("split at 80 must force side-by-side")
	}
	// Other flags are identical across layouts.
	base := deltaArgs(120, "dark", layoutAuto)
	for _, l := range []diffLayout{layoutUnified, layoutSplit} {
		got := deltaArgs(120, "dark", l)
		if len(got) != len(base)+boolInt(l == layoutSplit) {
			t.Fatalf("layout %v args changed unexpectedly: %v vs %v", l, got, base)
		}
	}
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func TestDiffLayoutKeyCyclesAndRerenders(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width, m.height = 120, 30
	m.diffRaw = "diff --git a/a.txt b/a.txt\n--- a/a.txt\n+++ b/a.txt\n@@ -1,3 +1,3 @@\n-one\n+ONE\n two\n three\n"
	if m.layout != layoutAuto {
		t.Fatalf("initial layout = %v, want auto", m.layout)
	}
	for i, want := range []diffLayout{layoutUnified, layoutSplit, layoutAuto} {
		genBefore := m.diffGen
		nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
		m = nm.(model)
		if m.layout != want {
			t.Fatalf("after press %d layout = %v, want %v", i+1, m.layout, want)
		}
		if cmd == nil {
			t.Fatalf("press %d must return a rerender command", i+1)
		}
		if !m.diffLoading || m.diffGen != genBefore+1 {
			t.Fatalf("press %d loading=%v gen=%d (before %d)", i+1, m.diffLoading, m.diffGen, genBefore)
		}
		msg := cmd()
		if _, ok := msg.(diffLoadedMsg); !ok {
			t.Fatalf("rerender returned %T", msg)
		}
	}
}

func TestDiffLayoutKeyWithoutRawOnlyCycles(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width, m.height = 120, 30
	m.diffRaw = ""
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	m = nm.(model)
	if m.layout != layoutUnified {
		t.Fatalf("layout = %v, want unified", m.layout)
	}
	if cmd != nil {
		t.Fatal("no raw diff and not loading: must not start a rerender")
	}
	if m.diffLoading {
		t.Fatal("no raw diff and not loading: must not set loading")
	}
}

func TestDiffLayoutKeyReissuesInflightOrFailedLoad(t *testing.T) {
	repo, m := newModelRepo(t)
	m.width, m.height = 120, 30
	m.cur = pageDiff
	m.diffPath = m.files[0].Path
	m.diffRaw = ""
	m.diffLoading = true
	genBefore := m.diffGen
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	m = nm.(model)
	if m.layout != layoutUnified || cmd == nil || !m.diffLoading {
		t.Fatalf("inflight s: layout=%v cmd=%v loading=%v", m.layout, cmd != nil, m.diffLoading)
	}
	if m.diffGen != genBefore+1 {
		t.Fatalf("reissued load gen %d, want %d", m.diffGen, genBefore+1)
	}
	msg, ok := cmd().(diffLoadedMsg)
	if !ok || msg.err != nil || msg.gen != m.diffGen {
		t.Fatalf("reissued load = %+v ok=%v", msg, ok)
	}
	// Failed load reissues too and clears the error until the result lands.
	m.diffLoading = false
	m.diffErr = "boom"
	nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	m = nm.(model)
	if m.layout != layoutSplit || cmd == nil || m.diffErr != "" || !m.diffLoading {
		t.Fatalf("failed-load s: layout=%v cmd=%v err=%q loading=%v", m.layout, cmd != nil, m.diffErr, m.diffLoading)
	}
	_ = repo
}

func TestFitPageTitleKeepsCompareBadgeOverLayoutBadge(t *testing.T) {
	_, m := newModelRepo(t)
	m.cur = pageDiff
	m.diffPath = "internal/logic/pipeline.go"
	segs := m.pageSpec().TitleSegs(m)
	for _, budget := range []int{20, 24, 28, 32, 40, 60} {
		got := stripANSI(m.fitPageTitle(budget, segs))
		if strings.Contains(got, "[unified]") || strings.Contains(got, "[split]") {
			t.Fatalf("budget %d: narrow title kept layout badge: %q", budget, got)
		}
		if budget >= 24 && !strings.Contains(got, "[2-dot]") {
			t.Fatalf("budget %d: compare badge dropped on narrow title: %q", budget, got)
		}
	}
	wide := stripANSI(m.fitPageTitle(120, segs))
	if !strings.Contains(wide, "[2-dot]") || !strings.Contains(wide, "[auto]") {
		t.Fatalf("wide title missing badges: %q", wide)
	}
}

func TestDiffLayoutTitleAndHint(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width, m.height = 140, 30
	title := stripANSI(m.pageSpec().Title(m))
	if !strings.Contains(title, "[auto]") {
		t.Fatalf("title missing [auto] badge: %q", title)
	}
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	m = nm.(model)
	if title := stripANSI(m.pageSpec().Title(m)); !strings.Contains(title, "[unified]") {
		t.Fatalf("title missing [unified] badge: %q", title)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	m = nm.(model)
	if title := stripANSI(m.pageSpec().Title(m)); !strings.Contains(title, "[split]") {
		t.Fatalf("title missing [split] badge: %q", title)
	}
	idle := m.diffModelForHint()
	if hint := stripANSI(idle.pageSpec().Hint(idle)); !strings.Contains(hint, "layout") {
		t.Fatalf("diff idle hint missing layout: %q", hint)
	}
}

// diffModelForHint returns m with no modal state so Hint renders the idle row.
func (m model) diffModelForHint() model {
	m.diffLoading = false
	m.searchMode = false
	m.reattachID = ""
	m.editor = commentEditor{}
	return m
}

func TestDiffLayoutKeepsCursorSearchAndFolds(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width, m.height = 160, 30
	m.diffRaw = "diff --git a/a.txt b/a.txt\n--- a/a.txt\n+++ b/a.txt\n@@ -1,3 +1,3 @@\n one\n-two\n+TWO\n three\n"
	m.diffCur = 2
	m.searchQuery = "three"
	m.refreshSearch(true)
	hitsBefore := len(m.searchHits)
	m.foldedComments = map[string]bool{"a.txt::c1": true}

	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	m = nm.(model)
	if cmd == nil {
		t.Fatal("expected rerender cmd")
	}
	msg := cmd()
	dl, ok := msg.(diffLoadedMsg)
	if !ok {
		t.Fatalf("rerender returned %T", msg)
	}
	nm, _ = m.Update(dl)
	m = nm.(model)
	if m.diffCur < 0 || m.diffCur >= len(m.diffLines) {
		t.Fatalf("cursor %d out of range for %d lines", m.diffCur, len(m.diffLines))
	}
	if m.searchQuery != "three" || len(m.searchHits) != hitsBefore {
		t.Fatalf("search changed after layout switch: query=%q hits=%d want %d", m.searchQuery, len(m.searchHits), hitsBefore)
	}
	if !m.foldedComments["a.txt::c1"] {
		t.Fatalf("fold state lost: %v", m.foldedComments)
	}
}

func TestDiffLayoutModalIsolation(t *testing.T) {
	// Comment editor consumes s as text.
	em := diffModelWithLines(t, unifiedLines())
	em.width, em.height = 120, 30
	em.diffCur = 1
	nm, _ := em.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	em = nm.(model)
	if !em.editor.open {
		t.Fatal("editor should open on a commentable line")
	}
	nm, _ = em.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	em = nm.(model)
	if em.layout != layoutAuto {
		t.Fatalf("editor s changed layout: %v", em.layout)
	}
	if got := em.editor.text(); got != "s" {
		t.Fatalf("editor text = %q, want s", got)
	}
	// Search input consumes s as query.
	sm := diffModelWithLines(t, unifiedLines())
	sm.width, sm.height = 120, 30
	nm, _ = sm.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	sm = nm.(model)
	nm, _ = sm.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	sm = nm.(model)
	if sm.layout != layoutAuto || sm.searchQuery != "s" {
		t.Fatalf("search s: layout=%v query=%q", sm.layout, sm.searchQuery)
	}
}

func TestDiffLayoutSplitNarrowDeltaParses(t *testing.T) {
	if _, err := exec.LookPath("delta"); err != nil {
		t.Skip("delta not installed")
	}
	raw := "diff --git a/a.txt b/a.txt\n--- a/a.txt\n+++ b/a.txt\n@@ -1,3 +1,3 @@\n-one\n+ONE\n two\n three\n"
	text := renderWithDelta(raw, 80, "dark", false, layoutSplit)
	plain := plainTexts(strings.Split(text, "\n"))
	side := false
	for _, ln := range plain {
		if strings.HasPrefix(ln, "│") {
			side = true
			break
		}
	}
	if !side {
		t.Skip("delta build without side-by-side at narrow width")
	}
	meta := parseDiffMeta(plain, 80)
	count := 0
	for _, mt := range meta {
		if mt.commentable && (mt.old > 0 || mt.new > 0) {
			count++
		}
	}
	if count == 0 {
		t.Fatalf("side-by-side narrow output produced no commentable lines: %q", plain)
	}
}

func TestDiffLayoutDocsSynced(t *testing.T) {
	rawBytes, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatalf("read README: %v", err)
	}
	raw := string(rawBytes)
	if !strings.Contains(raw, "| `DIFFWALK_LAYOUT` |") {
		t.Fatal("README config table missing DIFFWALK_LAYOUT")
	}
	if !strings.Contains(raw, "| `s` | cycle diff layout") {
		t.Fatal("README keymap missing s layout row")
	}
	usageBytes, err := os.ReadFile("../../cmd/diffwalk/main.go")
	if err != nil {
		t.Fatalf("read main.go: %v", err)
	}
	if !strings.Contains(string(usageBytes), "DIFFWALK_LAYOUT") {
		t.Fatal("--help usage missing DIFFWALK_LAYOUT")
	}
}
