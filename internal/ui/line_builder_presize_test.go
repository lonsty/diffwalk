package ui

import (
	"testing"

	"github.com/lonsty/diffwalk/internal/claude"
	"github.com/lonsty/diffwalk/internal/diff"
	"github.com/lonsty/diffwalk/internal/git"
)

func TestNewLineBuilderMatchesZeroBuilder(t *testing.T) {
	for _, width := range []int{0, 1, 20, 80, 200} {
		var zero lineBuilder
		var pre lineBuilder
		pre.prealloc(width)
		add := func(l *lineBuilder) {
			l.addColored("237", "├─ ")
			l.addColored("252", "pkg/sub/file.go")
			l.add(" ")
			l.addColored("114", "+12 -3")
			l.padTo(width)
		}
		add(&zero)
		add(&pre)
		if pre.String() != zero.String() || pre.Width() != zero.Width() {
			t.Fatalf("width=%d: presized = %q (w=%d), want zero-builder %q (w=%d)",
				width, pre.String(), pre.Width(), zero.String(), zero.Width())
		}
	}
}

// TestPresizedRowRenderersMatchReference guards the three pre-sized row
// renderers produce identical output at narrow and wide widths, selected and
// hovered states included.
func TestPresizedRowRenderersMatchReference(t *testing.T) {
	files := []diff.FileEntry{
		{Path: "pkg/sub/a.go", Status: diff.Modified, Added: 3, Deleted: 1},
		{Path: "pkg/sub/b.go", Status: diff.Added, Added: 10},
	}
	m := model{files: files, width: 100, height: 40, opts: DefaultOptions()}
	m.theme = m.opts.Theme
	m.rebuild()
	for _, width := range []int{20, 40, 100} {
		for _, sel := range []bool{false, true} {
			for _, hov := range []bool{false, true} {
				for _, r := range m.rows {
					got := m.renderRow(r, sel, hov, width)
					want := refRenderRowVw(m, r, sel, hov, width)
					if got != want {
						t.Fatalf("renderRow width=%d sel=%v hov=%v mismatch:\ngot:  %q\nwant: %q", width, sel, hov, got, want)
					}
				}
			}
		}
		// The repo picker and Claude session row renderers pad to the requested
		// width, so a pre-sized builder must keep that row width invariant.
		row := repoRow{Node: &repoNode{Name: "repo", Entry: &repoEntry{
			Info:   git.RepoInfo{Path: "/tmp/repo", Name: "repo"},
			Status: git.RepoStatus{Branch: "main", Staged: 1, Untracked: 2},
		}}}
		if got := m.renderRepoRow(row, false, false, width); vw(got) < width {
			t.Fatalf("renderRepoRow width=%d rendered %d columns", width, vw(got))
		}
		sess := claude.Session{PID: 1, SessionID: "s1", Name: "work", Status: "idle", Socket: "/tmp/s1.sock", Token: "h"}
		if got := m.renderClaudeRow(sess, false, false, width); vw(got) < width {
			t.Fatalf("renderClaudeRow width=%d rendered %d columns", width, vw(got))
		}
	}
}
