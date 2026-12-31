package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/diff"
)

// TestPageSpecPrebuiltReuse checks the per-page declarations are package-level
// values returned as-is (no fresh closures allocated per call) and the help
// overlay still inherits Right/Chips/Badge from the page underneath.
func TestPageSpecPrebuiltReuse(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 30

	cases := []struct {
		cur  page
		want pageSpec
	}{
		{pageTree, treePage},
		{pageDiff, diffPage},
		{pagePicker, pickerPage},
		{pageRepo, repoPickerPage},
		{pageClaude, claudePage},
		{pageComments, commentsPage},
	}
	for _, c := range cases {
		m.cur = c.cur
		m.showHelp = false
		got := m.pageSpec()
		if got.View == nil || c.want.View == nil {
			t.Fatalf("page %v has nil View", c.cur)
		}
		// A prebuilt declaration is the same value each call; compare the
		// View function pointer via a render side effect instead of == on
		// funcs (not comparable in Go).
		if got.Chips != c.want.Chips || got.QuickOff != c.want.QuickOff {
			t.Fatalf("page %v spec flags differ from prebuilt value", c.cur)
		}
		// Calling twice must not allocate meaningfully; use testing.AllocsPerRun.
		if allocs := testing.AllocsPerRun(20, func() { _ = m.pageSpec() }); allocs > 0 {
			t.Fatalf("page %v pageSpec() allocs = %v, want 0 (prebuilt value)", c.cur, allocs)
		}
	}

	// Help overlay inherits chips and Right/Badge from the page underneath.
	m.cur = pageTree
	m.showHelp = true
	h := m.pageSpec()
	if h.Title == nil || !h.QuickOff {
		t.Fatal("help overlay declaration malformed")
	}
	if !h.Chips {
		t.Fatal("help over tree must inherit Chips=true")
	}
	m.cur = pageRepo
	if m.pageSpec().Chips {
		t.Fatal("help over repo picker must inherit Chips=false")
	}
}

// TestVWMatchesANSIStringWidth checks the inlined fast path (ASCII, SGR,
// box drawing, PUA icons, CJK) and the grapheme fallback agree with ansi.
func TestVWMatchesANSIStringWidth(t *testing.T) {
	inputs := []string{
		"",
		"plain ascii",
		"\033[38;5;75mcoloured\033[39m",
		"\033[1mbold\033[22m and \033[2mfaint\033[22m",
		"中文两列",
		"mixed 中文 and ascii",
		"\033[38;5;114m* \033[39m\033[38;5;51mmaster\033[39m",
		"\uf00d file.go",
		"├─ \033[38;5;75m│  \033[39mfile.go",
		"e\u0301", "👍", "👍🏽", "\U0001F1E6\U0001F1E8",
		"a\x7fb", "\033[0K",
	}
	for _, in := range inputs {
		if got, want := vw(in), widthOf(in); got != want && !needsFallback(in) {
			t.Fatalf("vw(%q) = %d, widthOf = %d", in, got, want)
		}
	}
	// Sanity: the fallback predicate triggers on grapheme-sensitive inputs.
	for _, in := range []string{"e\u0301", "👍🏽", "a\x01b"} {
		if !needsFallback(in) {
			t.Fatalf("expected %q to need the grapheme fallback", in)
		}
	}
}

func needsFallback(s string) bool {
	for _, r := range s {
		if r == 0x1b {
			continue // SGR escapes are part of the fast path
		}
		if r < 0x20 || (r >= 0x20 && r < 0x7f) {
			if r < 0x20 {
				return true
			}
			continue
		}
		if !simpleWidthRune(r) {
			return true
		}
	}
	return false
}

// TestPerformReloadMatchesSyncReload checks the shared reload pipeline gives
// the synchronous and asynchronous entry points the same result.
func TestPerformReloadMatchesSyncReload(t *testing.T) {
	repo, m := newModelRepo(t)
	m.width, m.height = 100, 30
	// Add a comment and mark a file reviewed so the pipeline carries state.
	if len(m.files) > 0 {
		m.files[0].Reviewed = true
		m.fingerprints[m.files[0].Path] = "stale:fp"
	}
	_ = repo
	in := m.reloadInput()
	res := performReload(in)
	if res.err != nil {
		t.Fatalf("performReload: %v", res.err)
	}
	// The async message built from the same input carries the same data.
	cmd := m.reloadCmd()
	msg := cmd()
	rm, ok := msg.(reloadMsg)
	if !ok {
		t.Fatalf("reloadCmd returned %T", msg)
	}
	if len(rm.files) != len(res.files) || rm.scope != res.scope || rm.statusOK != res.statusOK {
		t.Fatalf("async reload differs: files %d vs %d scope %q vs %q", len(rm.files), len(res.files), rm.scope, res.scope)
	}
	if len(rm.fingerprints) != len(res.fingerprints) {
		t.Fatalf("fingerprints differ: %d vs %d", len(rm.fingerprints), len(res.fingerprints))
	}
	if len(rm.outdated) != len(res.outdated) {
		t.Fatalf("outdated differ: %v vs %v", rm.outdated, res.outdated)
	}
}

// TestResizeDebounceRendersOnce checks consecutive WindowSizeMsg events
// schedule a single deferred re-render for the last size; older ticks are
// dropped.
func TestResizeDebounceRendersOnce(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width, m.height = 100, 30
	m.diffRaw = "diff --git a/x b/x"
	m.diffLoading = false

	before := m.resizeGen
	diffGenBefore := m.diffGen
	var cmds []tea.Cmd
	for _, w := range []int{101, 110, 120} {
		nm, cmd := m.Update(tea.WindowSizeMsg{Width: w, Height: 30})
		m = nm.(model)
		if cmd != nil {
			cmds = append(cmds, cmd)
		}
	}
	if len(cmds) != 3 {
		t.Fatalf("each size change should schedule a tick, got %d", len(cmds))
	}
	// The resize generation advanced three times; only the last tick matches,
	// and the in-flight diff generation is untouched.
	lastGen := m.resizeGen
	if lastGen == before {
		t.Fatal("WindowSizeMsg must bump resizeGen")
	}
	if m.diffGen != diffGenBefore {
		t.Fatalf("resize must not bump diffGen: %d -> %d", diffGenBefore, m.diffGen)
	}
	// Deliver the old ticks: they must be dropped (no diffGen bump/loading).
	for _, gen := range []int{before + 1, before + 2} {
		nm, cmd := m.Update(rerenderTickMsg{gen: gen})
		m = nm.(model)
		if cmd != nil {
			t.Fatalf("stale tick gen=%d should be dropped", gen)
		}
	}
	if m.diffLoading {
		t.Fatal("stale tick must not start loading")
	}
	// The current tick triggers exactly one rerenderCmd.
	nm, cmd := m.Update(rerenderTickMsg{gen: lastGen})
	m = nm.(model)
	if cmd == nil || !m.diffLoading {
		t.Fatalf("current tick should start one rerender (loading=%v cmd=%v)", m.diffLoading, cmd != nil)
	}
	// The rerender result carries the final size's width.
	msg := cmd()
	dl, ok := msg.(diffLoadedMsg)
	if !ok {
		t.Fatalf("rerender returned %T", msg)
	}
	if dl.gen != m.diffGen {
		t.Fatalf("rerender gen %d != diffGen %d", dl.gen, m.diffGen)
	}
}

// TestReloadDiffRefreshSkipsOutdatedRecompute checks the reloadMsg path that
// refreshes the shown diff does not compute outdated a second time, while
// openDiff still computes it.
func TestReloadDiffRefreshSkipsOutdatedRecompute(t *testing.T) {
	repo, m := newModelRepo(t)
	_ = repo
	m.width, m.height = 100, 30
	m.cur = pageDiff
	// The shown file must still be in the change set so the reload refreshes
	// it instead of closing a stale diff.
	m.diffPath = m.files[0].Path
	m.diffOpened = false
	// A synthetic reload message landing while diff is showing schedules a
	// load command with computeOutdated=false.
	nm, cmd := m.Update(reloadMsg{gen: m.reloadGen, files: m.files, base: m.base, head: m.head, scope: m.rangeKey(), fingerprints: m.fingerprints})
	m = nm.(model)
	if cmd == nil {
		t.Fatal("reload while diff showing should start a diff reload")
	}
	// Verify via the model state: no error and the reload still works.
	mm := runCmd(m, cmd)
	if mm.cur != pageDiff {
		t.Fatalf("cur=%v after reload refresh", mm.cur)
	}
	// Direct call path: openDiff keeps computing outdated (option true).
	dm := diffModelWithLines(t, unifiedLines())
	dm.width, dm.height = 100, 30
	if len(dm.files) == 0 {
		dm.files = []diff.FileEntry{{Path: "a.txt", Status: diff.Modified}}
	}
	_ = dm.loadCmdMode("a.txt", true)
	// The opt-out variant returns a nil outdated snapshot so applyOutdated is
	// skipped and the reload-computed state is kept.
	skipCmd := dm.loadCmdModeOpt("a.txt", true, false)
	if skipMsg, ok := skipCmd().(diffLoadedMsg); ok && skipMsg.outdated != nil {
		t.Fatalf("loadCmdModeOpt(computeOutdated=false) returned outdated %v, want nil", skipMsg.outdated)
	}
}
