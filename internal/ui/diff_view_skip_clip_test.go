package ui

import (
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/diff"
)

// refViewDiffCodeLines is the old code-line loop body from viewDiff: fitWidth
// for highlighted rows, then clip for every row.
func refViewDiffCodeLines(m model, line string, d diffDisplay, dispIdx, w int) string {
	selected := m.sameCommentLine(d.codeIdx, m.diffCur)
	hovered := m.hoverRow == dispIdx+1
	if selected || hovered || d.foldedComment {
		line = fitWidth(line, w)
	}
	if !selected && !hovered && d.foldedComment {
		line = applyBg(line, m.theme.CommentLine)
	} else {
		line = withHover(line, selected, hovered, m.theme)
	}
	return clip(line, w)
}

func TestFitWidthWMatchesFitWidth(t *testing.T) {
	inputs := []string{
		"plain", "中文两列", "e\u0301", "👍🏽", "\x1b[38;5;75mcoloured\x1b[39m",
		"\uf00d file.go", "\U0001F680 rocket", "", "a\x7fb",
	}
	for _, s := range inputs {
		for _, w := range []int{0, 1, 3, 5, 10, 20} {
			got := fitWidth(s, w)
			out, gw, simple := fitWidthW(s, w)
			if out != got {
				t.Fatalf("fitWidthW(%q,%d) = %q, want %q", s, w, out, got)
			}
			if gw > w && simple {
				t.Fatalf("fitWidthW(%q,%d) simple width %d > %d", s, w, gw, w)
			}
			if simple && vw(out) != gw {
				t.Fatalf("fitWidthW(%q,%d) simple width %d != vw %d", s, w, gw, vw(out))
			}
		}
	}
}

func TestViewDiffCodeLinesMatchReference(t *testing.T) {
	lines := []string{
		"   1 │ short",
		"   2 │ " + strings.Repeat("x", 200),
		"   3 │ 中文很长的一行" + strings.Repeat("中", 80),
		"   4 │ e\u0301 combining",
		"   5 │ 👍🏽 emoji",
		"   6 │ search target",
	}
	m := model{width: 100, height: 30, opts: DefaultOptions()}
	m.theme = m.opts.Theme
	m.diffPath = "a.go"
	m.diffLines = lines
	m.diffPlain = plainTexts(lines)
	m.diffHasContent = diffPlainHasContent(m.diffPlain)
	_ = diff.FileEntry{}
	m.diffDisplay = nil
	for i := range lines {
		m.diffDisplay = append(m.diffDisplay, diffDisplay{codeIdx: i})
	}
	m.diffFile = &diff.FileEntry{Path: "a.go", Status: diff.Modified, Added: 2}
	for _, w := range []int{40, 60, 80, 100, 120} {
		m.width = w + 2
		for _, selected := range []int{-1, 0, 1, 2, 5} {
			for _, hover := range []int{0, 1, 3} {
				for _, folded := range []bool{false, true} {
					for _, query := range []string{"", "target", "中"} {
						m.diffCur = selected
						m.hoverRow = hover
						m.searchQuery = query
						m.diffOff = 0
						for i := range m.diffDisplay {
							m.diffDisplay[i].foldedComment = folded && i == 2
						}
						for i := range m.diffDisplay {
							d := m.diffDisplay[i]
							line := m.diffLines[d.codeIdx]
							if m.searchQuery != "" {
								line = m.highlightLine(line, d.codeIdx)
							}
							want := refViewDiffCodeLines(m, line, d, i, w)
							// Mirror the new loop's logic.
							line2 := m.diffLines[d.codeIdx]
							if m.searchQuery != "" && !d.isComment && !d.isEditor {
								line2 = m.highlightLine(line2, d.codeIdx)
							}
							sel2 := m.sameCommentLine(d.codeIdx, m.diffCur)
							hov2 := m.hoverRow == i+1
							fitted := false
							if sel2 || hov2 || d.foldedComment {
								var fw int
								var simple bool
								line2, fw, simple = fitWidthW(line2, w)
								fitted = simple && fw <= w
							}
							if !sel2 && !hov2 && d.foldedComment {
								line2 = applyBg(line2, m.theme.CommentLine)
							} else {
								line2 = withHover(line2, sel2, hov2, m.theme)
							}
							got := line2
							if !fitted {
								got = clip(line2, w)
							}
							if got != want {
								t.Fatalf("w=%d sel=%d hov=%d folded=%v query=%q line=%d mismatch\ngot:  %q\nwant: %q", w, selected, hover, folded, query, i, got, want)
							}
						}
					}
				}
			}
		}
	}
}

func TestViewDiffEmptyStatePrecomputed(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width, m.height = 80, 20
	if !m.diffHasContent {
		t.Fatal("loaded diff should mark diffHasContent")
	}
	m.diffPlain = []string{" ", "(no changes)", ""}
	m.diffHasContent = false
	m.diffLines = []string{"", "", ""}
	view := stripANSI(m.viewDiff())
	if !strings.Contains(view, "no changes in this file") {
		t.Fatalf("empty diff should show empty state: %q", view)
	}
}

func BenchmarkViewDiff(b *testing.B) {
	lines := make([]string, 200)
	for i := range lines {
		lines[i] = "\x1b[38;5;245m" + itoa(i+1) + " │\x1b[39m " + strings.Repeat("code ", 15)
	}
	m := model{width: 120, height: 40, opts: DefaultOptions()}
	m.theme = m.opts.Theme
	m.diffPath = "a.go"
	m.diffLines = lines
	m.diffPlain = plainTexts(lines)
	m.diffHasContent = true
	m.diffMeta = parseDiffMeta(m.diffPlain, 100)
	for i := range lines {
		m.diffDisplay = append(m.diffDisplay, diffDisplay{codeIdx: i})
	}
	m.diffCur = 5
	m.hoverRow = 7
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = m.viewDiff()
	}
}

func TestViewDiffOutputMatchesReferenceAtProductionWidths(t *testing.T) {
	lines := []string{
		"   1 │ short",
		"   2 │ " + strings.Repeat("x", 200),
		"   3 │ 中文很长的一行" + strings.Repeat("中", 80),
		"   4 │ e\u0301 combining",
		"   5 │ 👍🏽 emoji",
	}
	m := model{width: 100, height: 30, opts: DefaultOptions()}
	m.theme = m.opts.Theme
	m.diffPath = "a.go"
	m.diffLines = lines
	m.diffPlain = plainTexts(lines)
	m.diffHasContent = true
	m.diffMeta = parseDiffMeta(m.diffPlain, 100)
	for i := range lines {
		m.diffDisplay = append(m.diffDisplay, diffDisplay{codeIdx: i})
	}
	for _, width := range []int{60, 80, 100, 140} {
		m.width = width
		w := m.diffWidth()
		for _, cur := range []int{-1, 0, 1, 2, 4} {
			m.diffCur = cur
			m.hoverRow = 0
			got := m.viewDiff()
			// Build the reference frame by replacing only the code rows.
			want := refViewDiffFrame(m, w)
			if got != want {
				t.Fatalf("width=%d cur=%d viewDiff mismatch\ngot:  %q\nwant: %q", width, cur, got, want)
			}
		}
	}
}

func refViewDiffFrame(m model, w int) string {
	bodyH := m.bodyHeight()
	diffRows := m.diffVisibleRows()
	m.clampDiffOff()
	end := min(len(m.diffDisplay), m.diffOff+diffRows)
	view := make([]string, 0, bodyH)
	for dispIdx := m.diffOff; dispIdx < end; dispIdx++ {
		d := m.diffDisplay[dispIdx]
		line := m.diffLines[d.codeIdx]
		view = append(view, refViewDiffCodeLines(m, line, d, dispIdx, w))
	}
	for len(view) < diffRows {
		view = append(view, "")
	}
	return m.scaffoldLines(view)
}
