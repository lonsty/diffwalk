package ui

import (
	"testing"

	"github.com/lonsty/diffwalk/internal/diff"
)

func refFitTokens(m model, tokens []string, avail int) []string {
	for len(tokens) > 1 && vw(m.joinStatusTokens(tokens)) > avail {
		tokens = tokens[1:]
	}
	return tokens
}

func TestFitTokensMatchesJoinReference(t *testing.T) {
	m := testModel(0)
	tokens := []string{
		fg(m.theme.Reviewed, "✓"),
		fg(m.theme.CommentMeta, "◆ 2/3"),
		fg(m.theme.LowAttention, "low"),
		fg(m.theme.Added, "+57") + " " + fg(m.theme.Deleted, "-11"),
	}
	for avail := -5; avail <= 60; avail++ {
		got := m.fitTokens(append([]string(nil), tokens...), avail)
		want := refFitTokens(m, append([]string(nil), tokens...), avail)
		if len(got) != len(want) {
			t.Fatalf("avail=%d: fitTokens = %d tokens, want %d (%v vs %v)", avail, len(got), len(want), got, want)
		}
		for i := range got {
			if got[i] != want[i] {
				t.Fatalf("avail=%d token %d mismatch: %q vs %q", avail, i, got[i], want[i])
			}
		}
		// Single-token case is always kept.
		if single := m.fitTokens([]string{"only"}, avail); len(single) != 1 {
			t.Fatalf("avail=%d: single token dropped", avail)
		}
	}
}

func TestRenderRowZoneMatchesReference(t *testing.T) {
	files := []diff.FileEntry{
		{Path: "pkg/sub/a.go", Status: diff.Modified, Added: 3, Deleted: 1},
		{Path: "pkg/sub/b.go", Status: diff.Added, Added: 10},
	}
	m := model{files: files, width: 100, height: 40, opts: DefaultOptions()}
	m.theme = m.opts.Theme
	m.rebuild()
	for _, width := range []int{20, 30, 40, 60, 100} {
		for _, r := range m.rows {
			got := m.renderRow(r, false, false, width)
			want := refRenderRowVw(m, r, false, false, width)
			if got != want {
				t.Fatalf("width=%d mismatch\ngot:  %q\nwant: %q", width, got, want)
			}
		}
	}
}
