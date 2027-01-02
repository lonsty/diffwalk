package ui

import (
	"errors"
	tea "github.com/charmbracelet/bubbletea"
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/claude"
	"github.com/lonsty/diffwalk/internal/diff"
	"github.com/lonsty/diffwalk/internal/git"
)

// hasColorSGR reports whether s carries a foreground colour escape (as
// opposed to only bold/reset attributes).
func hasColorSGR(s string) bool {
	return strings.Contains(s, "[3") || strings.Contains(s, "[9")
}

// assertHierarchy checks a three-line empty state carries the shared visual
// hierarchy: bold headline, dim detail, and an action row whose keycaps are
// bold. Mono only keeps bold and emits no colour escapes.
func assertHierarchy(t *testing.T, th Theme, lines []string, label string) {
	t.Helper()
	if len(lines) != 3 {
		t.Fatalf("%s/%s: empty state has %d lines, want 3: %q", label, th.Name, len(lines), lines)
	}
	head, detail, actions := lines[0], lines[1], lines[2]
	if !strings.Contains(head, sgrBold) {
		t.Fatalf("%s/%s: headline is not bold: %q", label, th.Name, head)
	}
	if th.Name == "mono" {
		for i, ln := range lines {
			if hasColorSGR(ln) {
				t.Fatalf("%s/mono: line %d carries colour: %q", label, i, ln)
			}
		}
		for _, want := range []string{head, detail, actions} {
			if stripANSI(want) == "" {
				t.Fatalf("%s/mono: blank line: %q", label, want)
			}
		}
		return
	}
	// Headline uses Accent (or Deleted for an error block).
	if !strings.Contains(head, fg(th.Accent, stripANSI(head))) && !strings.Contains(head, fg(th.Deleted, stripANSI(head))) {
		t.Fatalf("%s/%s: headline is not accent/error coloured: %q", label, th.Name, head)
	}
	if !strings.Contains(detail, fg(th.Dim, stripANSI(detail))) {
		t.Fatalf("%s/%s: detail is not dim: %q", label, th.Name, detail)
	}
	// The first real keycap token (skipping the faint "type ..." placeholder)
	// is bold body text.
	for _, tok := range strings.Split(stripANSI(actions), " · ") {
		key := tok
		if i := strings.Index(key, " "); i >= 0 {
			key = key[:i]
		}
		if key == "type" {
			if strings.Contains(actions, sgrBold+fg(th.Body, "type")) {
				t.Fatalf("%s/%s: placeholder %q must not be styled as a keycap: %q", label, th.Name, key, actions)
			}
			continue
		}
		if !strings.Contains(actions, sgrBold+fg(th.Body, key)) {
			t.Fatalf("%s/%s: action keycap %q is not bold body text: %q", label, th.Name, key, actions)
		}
		break
	}
}

func TestEmptyStateBlockHierarchyAndWidths(t *testing.T) {
	base := model{opts: DefaultOptions()}
	themes := []Theme{themes["dark"], themes["light"], monoTheme}
	for _, th := range themes {
		m := base
		m.theme = th
		for _, w := range []int{2, 10, 20, 40, 100} {
			m.width = w
			lines := m.emptyStateLines("no changes", "b ‹master› ... h ‹feature/x› wt", "b choose another base · h choose another head · r reload", w)
			assertHierarchy(t, th, lines, "tree-no-changes")
			for i, ln := range lines {
				if got := vw(stripANSI(ln)); got > w {
					t.Fatalf("%s/w=%d: line %d width %d exceeds %d: %q", th.Name, w, i, got, w, stripANSI(ln))
				}
			}
			// Plain text keeps the original copy byte-for-byte at wide width.
			if w == 100 {
				want := []string{"no changes", "b ‹master› ... h ‹feature/x› wt", "b choose another base · h choose another head · r reload"}
				for i, s := range want {
					if got := stripANSI(lines[i]); got != s {
						t.Fatalf("%s: plain line %d = %q, want %q", th.Name, i, got, s)
					}
				}
			}
		}
		// Error blocks keep the error colour.
		errLines := m.emptyStateErrorLines("diff failed: boom", "a.txt · unified", "r retry · Esc back", 100)
		assertHierarchy(t, th, errLines, "diff-error")
		if th.Name != "mono" {
			if !strings.Contains(errLines[0], fg(th.Deleted, "diff failed: boom")) {
				t.Fatalf("%s: error head colour wrong: %q", th.Name, errLines[0])
			}
		}
		// A bare keycap token (no description) still renders as a keycap.
		bare := stripANSI(m.emptyStateActions("u show all files"))
		if bare != "u show all files" {
			t.Fatalf("%s: bare token plain text = %q", th.Name, bare)
		}
	}
}

// TestEmptyStateHierarchyPagesPiPe renders each page's empty state in dark,
// light and mono themes, asserting the three-level hierarchy and overflow
// safety at several widths.
func TestEmptyStateHierarchyPagesPipe(t *testing.T) {
	themesList := []Theme{themes["dark"], themes["light"], monoTheme}
	for _, th := range themesList {
		t.Run("tree-filter/"+th.Name, func(t *testing.T) {
			m := testModel(3)
			m.theme = th
			m.width = 100
			m.filter = "zzz"
			m.rebuild()
			assertHierarchy(t, th, m.emptyTreeLines(), "tree-filter")
			if got := stripANSI(strings.Join(m.emptyTreeLines(), "\n")); !strings.Contains(got, "esc clear filter · / edit filter") {
				t.Fatalf("tree filter action text = %q", got)
			}
		})
		t.Run("repo-empty/"+th.Name, func(t *testing.T) {
			m := NewRepoPicker(t.TempDir(), DefaultOptions())
			m.theme = th
			m.width, m.height = 100, 24
			m = runCmd(m, m.Init())
			found := false
			for _, ln := range bodyRows(m) {
				if strings.Contains(ln, "no repositories found") {
					found = true
				}
			}
			if !found {
				t.Fatalf("repo empty state missing")
			}
			raw := m.viewRepoPicker()
			for _, sub := range []string{"no repositories found", "r rescan · q quit"} {
				if !strings.Contains(stripANSI(raw), sub) {
					t.Fatalf("repo empty missing %q:\n%s", sub, stripANSI(raw))
				}
			}
		})
		t.Run("claude-empty/"+th.Name, func(t *testing.T) {
			m := claudeTestModel(t)
			m.theme = th
			m.width, m.height = 100, 24
			m.claudePage.discover = func(string) []claude.Session { return nil }
			nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'Y'}})
			m = runCmd(nm.(model), nil)
			m.cur = pageClaude
			m.rescanClaude()
			body := strings.Join(bodyRows(m), "\n")
			for _, sub := range []string{"no running Claude sessions", "r rescan · esc back"} {
				if !strings.Contains(body, sub) {
					t.Fatalf("claude empty missing %q:\n%s", sub, body)
				}
			}
			raw := m.viewClaudePicker()
			if !strings.Contains(raw, sgrBold+fg(th.Accent, "no running Claude sessions")) {
				t.Fatalf("claude view missing styled headline: %q", raw)
			}
		})
		t.Run("comments-empty/"+th.Name, func(t *testing.T) {
			_, m := newModelRepo(t)
			m.theme = th
			m.width, m.height = 120, 24
			m.comments = map[string]map[string]Comment{}
			nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'C'}})
			m = nm.(model)
			body := strings.Join(bodyRows(m), "\n")
			for _, sub := range []string{"no comments", "comments made in the diff page show up here", "esc back"} {
				if !strings.Contains(body, sub) {
					t.Fatalf("comments empty missing %q:\n%s", sub, body)
				}
			}
		})
		t.Run("comments-nomatch/"+th.Name, func(t *testing.T) {
			_, m := newModelRepo(t)
			m.theme = th
			m.width, m.height = 120, 24
			m.comments = map[string]map[string]Comment{}
			addTestComment(t, &m, "a.txt", 2, "hello")
			m.commentsPage.filter = "zzz"
			m.cur = pageComments
			body := strings.Join(bodyRows(m), "\n")
			for _, sub := range []string{`no comments match "zzz"`, "comments match path, text and author; !term excludes", "Esc clear filter"} {
				if !strings.Contains(body, sub) {
					t.Fatalf("comments no-match missing %q:\n%s", sub, body)
				}
			}
		})
		t.Run("diff-empty/"+th.Name, func(t *testing.T) {
			m := diffModelWithLines(t, unifiedLines())
			m.theme = th
			m.width, m.height = 100, 24
			m.diffLines = nil
			m.diffDisplay = nil
			m.diffPlain = nil
			m.diffLoading = false
			body := strings.Join(bodyRows(m), "\n")
			for _, sub := range []string{"no changes in this file", "f switch whole file / changed hunks"} {
				if !strings.Contains(body, sub) {
					t.Fatalf("diff empty missing %q:\n%s", sub, body)
				}
			}
		})
		t.Run("diff-error/"+th.Name, func(t *testing.T) {
			m := diffModelWithLines(t, unifiedLines())
			m.theme = th
			m.width, m.height = 100, 24
			m.diffLoading = true
			nm, _ := m.Update(diffLoadedMsg{path: m.diffPath, gen: m.diffGen, scope: m.rangeKey(), err: errors.New("boom")})
			m = nm.(model)
			body := strings.Join(bodyRows(m), "\n")
			for _, sub := range []string{"diff failed: boom", "r retry · Esc back"} {
				if !strings.Contains(body, sub) {
					t.Fatalf("diff error missing %q:\n%s", sub, body)
				}
			}
		})
		t.Run("help-nomatch/"+th.Name, func(t *testing.T) {
			m := testModel(0)
			m.theme = th
			m.width, m.height = 100, 24
			m.showHelp = true
			m.helpQuery = "zzz"
			lines := m.helpNoMatchLines("zzz")
			if len(lines) < 3 {
				t.Fatalf("help no-match lines = %d", len(lines))
			}
			if !strings.Contains(lines[0], sgrBold) {
				t.Fatalf("help no-match headline not bold: %q", lines[0])
			}
			if th.Name == "mono" {
				for i, ln := range lines {
					if hasColorSGR(ln) {
						t.Fatalf("help/mono line %d carries colour: %q", i, ln)
					}
				}
			} else {
				if !strings.Contains(lines[0], fg(th.Accent, `no keys match "zzz"`)) {
					t.Fatalf("help no-match headline not accent: %q", lines[0])
				}
			}
			joined := stripANSI(strings.Join(lines, " "))
			if !strings.Contains(joined, "esc clear search · / edit search") {
				t.Fatalf("help no-match actions = %q", joined)
			}
			// Narrow widths wrap every line instead of overflowing.
			m.width = 12
			for _, ln := range m.helpNoMatchLines("zzz") {
				if vw(ln) > m.width {
					t.Fatalf("help no-match line overflows width %d: %q", m.width, stripANSI(ln))
				}
			}
		})
	}
}

// TestEmptyStatePlainCopyUnchanged pins the original plain-text copy of every
// page's empty state so the styling refactor does not alter wording or keys.
func TestEmptyStatePlainCopyUnchanged(t *testing.T) {
	m := testModel(0)
	m.width = 200
	m.headInfo = git.HeadInfo{Branch: "feature/x", Hash: "abc1234", Short: "abc1234"}
	m.base = git.Ref{Branch: "master"}
	if got := stripANSI(strings.Join(m.emptyTreeLines(), "\n")); !strings.Contains(got, "b choose another base · h choose another head · r reload") {
		t.Fatalf("tree no-changes copy changed: %q", got)
	}
	// Every empty state line stays within the terminal width even with long
	// content at tiny widths.
	for _, w := range []int{2, 10, 20, 40} {
		m.width = w
		for _, ln := range m.emptyTreeLines() {
			if vw(stripANSI(ln)) > w {
				t.Fatalf("w=%d tree empty line overflows: %q", w, stripANSI(ln))
			}
		}
	}
	// The review-filter branches keep their action text. The file is visible
	// while the filter is off (and not hidden by low-attention), so the filter
	// itself is the reason the tree ends up empty.
	for _, tc := range []struct {
		filter reviewedFilter
		head   string
	}{
		{filterReviewed, "no reviewed files"},
		{filterUnreviewed, "no unreviewed files"},
		{filterWithComments, "no commented files"},
		{filterOutdated, "no outdated files"},
		{filterBookmarked, "no bookmarked files"},
	} {
		files := []diff.FileEntry{{Path: "a.go", Status: diff.Modified, Added: 1, Reviewed: tc.filter != filterReviewed}}
		mm := model{files: files, width: 100, height: 20, opts: DefaultOptions()}
		mm.theme = mm.opts.Theme
		mm.rebuild()
		mm.revFilter = tc.filter
		mm.rebuild()
		got := stripANSI(strings.Join(mm.emptyTreeLines(), "\n"))
		if !strings.Contains(got, tc.head) || !strings.Contains(got, "u show all files") {
			t.Fatalf("%s empty copy changed: %q", tc.head, got)
		}
	}
}

// TestHelpNoMatchActionWraps keeps the keycap hierarchy when the help
// no-match action row wraps at narrow widths, and guards overflowing rows.
func TestHelpNoMatchActionWraps(t *testing.T) {
	m := testModel(0)
	m.theme = themes["dark"]
	m.width = 18
	lines := m.helpNoMatchLines("zzz")
	if len(lines) < 4 {
		t.Fatalf("narrow help no-match should wrap: %d lines %q", len(lines), lines)
	}
	for i, ln := range lines {
		if vw(stripANSI(ln)) > m.width {
			t.Fatalf("line %d overflows width %d: %q", i, m.width, stripANSI(ln))
		}
	}
	// The action row keeps bold body keycaps and faint descriptions across the
	// wrapped lines; a line holding the second token starts with its keycap.
	joined := strings.Join(lines[len(lines)-3:], "\n")
	if !strings.Contains(joined, sgrBold+fg(m.theme.Body, "esc")) {
		t.Fatalf("wrapped action lost bold esc keycap: %q", joined)
	}
	if !strings.Contains(joined, fg(m.theme.Faint, "clear search")) {
		t.Fatalf("wrapped action lost faint description: %q", joined)
	}
	// Plain text across all rows keeps the original copy (wrapping inserts
	// row breaks only).
	plain := strings.Join(strings.Fields(stripANSI(strings.Join(lines, " "))), " ")
	for _, want := range []string{`no keys match "zzz"`, "help search is case-insensitive; space-separated terms must all match, !term excludes", "esc clear search", "/ edit search"} {
		if !strings.Contains(plain, want) {
			t.Fatalf("plain text missing %q: %q", want, plain)
		}
	}
	// In mono the wrapped action keeps bold keys and no colour escapes.
	m.theme = monoTheme
	for i, ln := range m.helpNoMatchLines("zzz") {
		if hasColorSGR(ln) {
			t.Fatalf("mono help no-match line %d has colour: %q", i, ln)
		}
	}
}

// TestEmptyStateCenteringAndHeightPreserved guards the three-row, centred
// contract of the empty-state block after the styling change.
func TestEmptyStateCenteringAndHeightPreserved(t *testing.T) {
	for _, w := range []int{20, 40, 100} {
		m := testModel(0)
		m.width, m.height = w, 20
		m.base = git.Ref{Branch: "master"}
		body := bodyRows(m)
		var rows []string
		for _, ln := range body {
			if strings.TrimSpace(ln) != "" {
				rows = append(rows, ln)
			}
		}
		// The root line plus the three-row empty block.
		if len(rows) != 4 {
			t.Fatalf("w=%d tree empty non-blank rows = %d, want root + 3: %q", w, len(rows), rows)
		}
		for i, ln := range rows[1:] {
			if vw(ln) > w {
				t.Fatalf("w=%d empty row %d overflows: %q", w, i, ln)
			}
			// Lines shorter than the width are centred; lines clipped by the
			// width clip from the left-hand centring, matching the existing
			// empty-state contract.
			if w == 20 && vw(ln) == w {
				continue
			}
			left := len(ln) - len(strings.TrimLeft(ln, " "))
			right := w - vw(ln)
			if d := left - right; d < -1 || d > 1 {
				t.Fatalf("w=%d empty row %d not centred: left %d right %d %q", w, i, left, right, ln)
			}
		}
	}
}

// TestEmptyStateWrappedActionsKeepsSeparator guards that wrapping the help
// no-match action row keeps the " · " separator (at normal widths) and the
// bold keycap even at the narrowest width that splits the key itself.
func TestEmptyStateWrappedActionsKeepsSeparator(t *testing.T) {
	m := testModel(0)
	m.theme = themes["dark"]
	for _, w := range []int{18, 12, 8, 2} {
		m.width = w
		lines := m.helpNoMatchLines("zzz")
		for i, ln := range lines {
			if vw(ln) > w {
				t.Fatalf("w=%d line %d overflows: %q", w, i, stripANSI(ln))
			}
		}
		joined := stripANSI(strings.Join(lines, ""))
		if !strings.Contains(joined, "esc") {
			t.Fatalf("w=%d lost esc keycap: %q", w, joined)
		}
		if w >= 18 && !strings.Contains(joined, "·") {
			t.Fatalf("w=%d dropped the action separator: %q", w, joined)
		}
		// The keycap pieces stay bold body text even when split.
		rawAll := strings.Join(lines, "")
		if !strings.Contains(rawAll, sgrBold+fg(m.theme.Body, "esc")) && !strings.Contains(rawAll, sgrBold+fg(m.theme.Body, "e")) {
			t.Fatalf("w=%d keycap not bold: %q", w, lines)
		}
	}
}

// TestCommentsNoMatchDetailVariants guards the reason line for the state
// filter, the active input and the combined text+state filters.
func TestCommentsNoMatchDetailVariants(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 120, 24
	m.comments = map[string]map[string]Comment{}
	addTestComment(t, &m, "a.txt", 2, "hello")
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'C'}})
	m = nm.(model)
	m.commentsPage.stateFilter = commentsFilterOutdated
	body := strings.Join(bodyRows(m), "\n")
	if !strings.Contains(body, "the state filter hides every comment in this range") {
		t.Fatalf("state-only detail missing:\n%s", body)
	}
	m.commentsPage.filter = "zzz"
	m.commentsPage.stateFilter = commentsFilterOutdated
	body = strings.Join(bodyRows(m), "\n")
	if !strings.Contains(body, "the text and state filters together hide every comment") {
		t.Fatalf("combined-filter detail missing:\n%s", body)
	}
	m.commentsPage.filterMode = true
	m.commentsPage.filter = ""
	body = strings.Join(bodyRows(m), "\n")
	if !strings.Contains(body, "filter is active: type to narrow, ⏎ keeps it, esc clears") {
		t.Fatalf("filter-mode detail missing:\n%s", body)
	}
}

// TestEmptyStateNoOverflowAcrossPageViews checks real page views at narrow
// widths never emit a body row wider than the terminal.
func TestEmptyStateNoOverflowAcrossPageViews(t *testing.T) {
	for _, w := range []int{10, 20, 40} {
		m := testModel(0)
		m.width, m.height = w, 20
		m.base = git.Ref{Branch: "master"}
		if body := bodyRows(m); len(body) > 0 {
			for _, ln := range body {
				if vw(ln) > w {
					t.Fatalf("tree w=%d overflow: %q", w, ln)
				}
			}
		}
		rp := NewRepoPicker(t.TempDir(), DefaultOptions())
		rp.width, rp.height = w, 20
		rp = runCmd(rp, rp.Init())
		for _, ln := range bodyRows(rp) {
			if vw(ln) > w {
				t.Fatalf("repo w=%d overflow: %q", w, ln)
			}
		}
		_, cm := newModelRepo(t)
		cm.width, cm.height = w, 20
		cm.comments = map[string]map[string]Comment{}
		nm, _ := cm.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'C'}})
		cm = nm.(model)
		for _, ln := range bodyRows(cm) {
			if vw(ln) > w {
				t.Fatalf("comments w=%d overflow: %q", w, ln)
			}
		}
		dm := diffModelWithLines(t, unifiedLines())
		dm.width, dm.height = w, 20
		dm.diffLines, dm.diffDisplay, dm.diffPlain = nil, nil, nil
		dm.diffLoading = false
		for _, ln := range bodyRows(dm) {
			if vw(ln) > w {
				t.Fatalf("diff w=%d overflow: %q", w, ln)
			}
		}
	}
}
