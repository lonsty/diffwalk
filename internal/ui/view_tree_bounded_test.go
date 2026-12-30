package ui

import (
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/diff"
)

// refViewTree is the old frame assembly: every body row goes through
// trimWidth in scaffoldLines.
func refViewTree(m model) string {
	bodyH := m.bodyHeight()
	w := m.width
	start := m.treeTop()
	lines := make([]string, 0, bodyH)
	lines = append(lines, refTreeRootLine(m, w))
	if len(m.rows) == 0 && m.listErr == "" {
		remaining := max(1, bodyH-len(lines))
		lines = append(lines, centerBlock(m.emptyTreeLines(), w, remaining)...)
	}
	for i := start; i < len(m.rows) && len(lines) < bodyH; i++ {
		lines = append(lines, refRenderRowZoneWidth(m, m.rows[i], i == m.cursor, m.hoverRow == i+1, w))
	}
	for len(lines) < bodyH {
		lines = append(lines, "")
	}
	return m.scaffoldLines(lines)
}

func TestViewTreeMatchesTrimmedScaffold(t *testing.T) {
	mk := func() model {
		files := []diff.FileEntry{
			{Path: "pkg/sub/a.go", Status: diff.Modified, Added: 3, Deleted: 1, Reviewed: true},
			{Path: "pkg/sub/b.go", Status: diff.Added, Added: 10},
			{Path: "pkg/sub/very_long_directory_name_that_should_clip_at_narrow_widths/中文文件名.go", Status: diff.Modified, Added: 2, Deleted: 2},
			{Path: "lock/yarn.lock", Status: diff.Modified, Added: 50, Deleted: 20, LowAttention: true},
		}
		m := model{files: files, width: 100, height: 15, opts: DefaultOptions()}
		m.theme = m.opts.Theme
		m.maxChange = 50
		m.rebuild()
		return m
	}
	for _, w := range []int{10, 20, 30, 40, 60, 100, 140} {
		for _, h := range []int{8, 15, 30} {
			for _, icons := range []bool{false, true} {
				for _, statusOK := range []bool{false, true} {
					for _, filter := range []string{"", "zzz-no-match", "sub"} {
						for _, showAll := range []bool{false, true} {
							m := mk()
							m.width, m.height = w, h
							m.opts.Icons = icons
							m.statusOK = statusOK
							m.filter = filter
							m.showAll = showAll
							m.rebuild()
							got := m.viewTree()
							want := refViewTree(m)
							if filter != "" && treeViewHasMatch(m, filter) {
								// Filter-active rows whose name matches emphasise
								// the query, so only the visible text must match
								// the reference (width is asserted below).
								if stripANSI(got) != stripANSI(want) {
									t.Fatalf("w=%d h=%d icons=%v statusOK=%v filter=%q showAll=%v visible mismatch\ngot:  %q\nwant: %q", w, h, icons, statusOK, filter, showAll, stripANSI(got), stripANSI(want))
								}
							} else if got != want {
								t.Fatalf("w=%d h=%d icons=%v statusOK=%v filter=%q showAll=%v mismatch\ngot:  %q\nwant: %q", w, h, icons, statusOK, filter, showAll, got, want)
							}
							for i, ln := range strings.Split(got, "\n") {
								if vw(ln) > w {
									t.Fatalf("w=%d h=%d icons=%v statusOK=%v filter=%q showAll=%v line %d overflows: %d > %d: %q", w, h, icons, statusOK, filter, showAll, i, vw(ln), w, stripANSI(ln))
								}
							}
						}
					}
				}
			}
		}
	}
}

func BenchmarkViewTree(b *testing.B) {
	m := syntheticModel(2000)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = m.viewTree()
	}
}

// refTreeRootLine is the old root line (fill before any trim).
func refTreeRootLine(m model, w int) string {
	root := " " + bold(fg(m.theme.Body, m.projectName())) + fg(m.theme.Dim, "/")
	if !m.statusOK {
		return fill(root, w)
	}
	root += "  " + m.repoBranchLabel(m.status)
	if seg := m.treeStatusSegments(m.status); seg != "" {
		root += "  " + seg
	}
	return fill(trimWidth(root, w), w)
}

func TestRenderRowEmbeddedNewlineBounded(t *testing.T) {
	m := model{width: 20, height: 10, opts: DefaultOptions()}
	m.theme = m.opts.Theme
	f := &diff.FileEntry{Path: "aaa\n" + strings.Repeat("b", 40), Status: diff.Modified}
	row := diff.Row{Node: &diff.TreeNode{Name: f.Path, Path: f.Path, File: f}, Last: true}
	got := m.renderRow(row, false, false, 20)
	want := refRenderRowZoneWidth(m, row, false, false, 20)
	for i, p := range strings.Split(want, "\n") {
		if vw(p) > 20 {
			// the old raw row was wider; scaffold trimmed per line
			parts := strings.Split(want, "\n")
			parts[i] = trimWidth(p, 20)
			want = strings.Join(parts, "\n")
		}
	}
	if got != want {
		t.Fatalf("embedded newline row mismatch\ngot:  %q\nwant: %q", got, want)
	}
	for i, p := range strings.Split(got, "\n") {
		if vw(p) > 20 {
			t.Fatalf("line %d overflows: %d > 20: %q", i, vw(p), stripANSI(p))
		}
	}
}

func TestRenderRowWideEmojiBounded(t *testing.T) {
	m := model{width: 20, height: 10, opts: DefaultOptions()}
	m.theme = m.opts.Theme
	name := strings.Repeat("\U0001F680", 8)
	f := &diff.FileEntry{Path: name, Status: diff.Modified}
	row := diff.Row{Node: &diff.TreeNode{Name: name, Path: name, File: f}, Last: true}
	got := m.renderRow(row, false, false, 20)
	if vw(got) > 20 {
		t.Fatalf("emoji row overflows: vw=%d > 20: %q", vw(got), stripANSI(got))
	}
}

func TestTreeRootLineNoStatusCJKBounded(t *testing.T) {
	m := model{width: 4, height: 10, opts: DefaultOptions()}
	m.theme = m.opts.Theme
	m.statusOK = false
	got := m.treeRootLine(4)
	if vw(got) > 4 {
		t.Fatalf("root line overflows: vw=%d > 4: %q", vw(got), stripANSI(got))
	}
}

// subtreeMatch reports whether name has a match for filter under the tree
// filter semantics.
func subtreeMatch(name, filter string) bool {
	return substringMatchSpans(name, filter) != nil
}

// treeViewHasMatch reports whether any rendered tree row's name matches
// filter.
func treeViewHasMatch(m model, filter string) bool {
	for _, r := range m.rows {
		if r.Node != nil && subtreeMatch(r.Node.Name, filter) {
			return true
		}
	}
	return false
}
