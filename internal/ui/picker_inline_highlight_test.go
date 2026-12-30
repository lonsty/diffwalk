package ui

import (
	"testing"

	"github.com/lonsty/diffwalk/internal/claude"
	"github.com/lonsty/diffwalk/internal/git"
)

func repoRowsFixture(m model) []repoRow {
	dir := &repoNode{Name: "group", Rel: "group", IsDir: true, Expanded: true, RepoCnt: 2}
	clean := &repoNode{Name: "alpha", Rel: "group/alpha", Entry: &repoEntry{
		Info:   git.RepoInfo{Rel: "group/alpha", Name: "alpha"},
		Status: git.RepoStatus{Branch: "master"},
	}}
	dirty := &repoNode{Name: "beta", Rel: "group/beta", Entry: &repoEntry{
		Info:   git.RepoInfo{Rel: "group/beta", Name: "beta"},
		Status: git.RepoStatus{Branch: "feature/x", Staged: 2, Modified: 3, Untracked: 1, Ahead: 1, Behind: 2},
	}}
	errNode := &repoNode{Name: "broken", Rel: "group/broken", Entry: &repoEntry{
		Info:   git.RepoInfo{Rel: "group/broken", Name: "broken"},
		Status: git.RepoStatus{Err: true},
	}}
	dir.Children = []*repoNode{clean, dirty, errNode}
	return []repoRow{
		{Node: dir, Depth: 0, Last: true},
		{Node: clean, Depth: 1, Last: false, More: []bool{true}},
		{Node: dirty, Depth: 1, Last: false, More: []bool{true}},
		{Node: errNode, Depth: 1, Last: true, More: []bool{true}},
	}
}

func TestRenderRepoRowInlineHighlightMatchesReference(t *testing.T) {
	base := model{width: 100, height: 30}
	rows := repoRowsFixture(base)
	for _, th := range []Theme{themes["dark"], themes["light"], monoTheme} {
		for _, icons := range []bool{true, false} {
			m := base
			m.theme = th
			m.opts = Options{Theme: th, Icons: icons}
			// Exercise the ANSI-bearing name fallback too.
			withEsc := rows[2]
			escNode := *withEsc.Node
			escNode.Name = "bad\x1b[31mname"
			withEsc.Node = &escNode
			all := append(append([]repoRow{}, rows...), withEsc)
			plain := m
			plain.theme.SelBg, plain.theme.HoverBg = "", ""
			for _, w := range []int{30, 60, 100, 140} {
				for _, sel := range []bool{false, true} {
					for _, hov := range []bool{false, true} {
						for _, r := range all {
							got := m.renderRepoRow(r, sel, hov, w)
							want := withHover(plain.renderRepoRow(r, false, false, w), sel, hov, m.theme)
							if got != want {
								t.Fatalf("repo theme=%s icons=%v w=%d sel=%v hov=%v row=%q:\ngot  %q\nwant %q", th.Name, icons, w, sel, hov, r.Node.Rel, got, want)
							}
						}
					}
				}
			}
		}
	}
}

func claudeSessionsFixture() []claude.Session {
	return []claude.Session{
		{PID: 1, SessionID: "aaaaaaaa-1", Name: "repo", CWD: "/home/user/proj", Status: "idle", Socket: "/tmp/a.sock", Token: "tok"},
		{PID: 2, SessionID: "bbbbbbbb-2", Name: "", CWD: "/tmp/other", Status: "busy", Socket: "/tmp/b.sock"},
		{PID: 3, SessionID: "cccccccc-3", Name: "esc", CWD: "/tmp/\x1b[31mred", Status: "waiting", Socket: "/tmp/c.sock", Token: "tok"},
	}
}

func TestRenderClaudeRowInlineHighlightMatchesReference(t *testing.T) {
	base := model{width: 100, height: 30}
	sessions := claudeSessionsFixture()
	for _, th := range []Theme{themes["dark"], themes["light"], monoTheme} {
		m := base
		m.theme = th
		m.opts = Options{Theme: th, Icons: true}
		plain := m
		plain.theme.SelBg, plain.theme.HoverBg = "", ""
		for _, w := range []int{30, 60, 100, 140} {
			for _, sel := range []bool{false, true} {
				for _, hov := range []bool{false, true} {
					for _, s := range sessions {
						got := m.renderClaudeRow(s, sel, hov, w)
						want := withHover(plain.renderClaudeRow(s, false, false, w), sel, hov, m.theme)
						if got != want {
							t.Fatalf("claude theme=%s w=%d sel=%v hov=%v sess=%s:\ngot  %q\nwant %q", th.Name, w, sel, hov, s.SessionID, got, want)
						}
					}
				}
			}
		}
	}
}

func TestColoredSmallMatchesFg(t *testing.T) {
	for _, th := range []Theme{themes["dark"], themes["light"], monoTheme} {
		for _, c := range []string{th.Guide, th.Accent, th.Dim, "#123456", "", "bogus"} {
			for _, s := range []string{"1", "12", "1234567890", ""} {
				if got, want := coloredSmall(c, s), fg(c, s); got != want {
					t.Fatalf("coloredSmall(%q,%q):\n got %q\nwant %q", c, s, got, want)
				}
			}
		}
	}
}

func BenchmarkRenderRepoRowSelected(b *testing.B) {
	m := model{width: 120, height: 30, opts: DefaultOptions(), theme: themes["dark"]}
	rows := repoRowsFixture(m)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = m.renderRepoRow(rows[2], true, false, 120)
	}
}

func BenchmarkRenderClaudeRowSelected(b *testing.B) {
	m := model{width: 120, height: 30, opts: DefaultOptions(), theme: themes["dark"]}
	s := claudeSessionsFixture()[0]
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = m.renderClaudeRow(s, true, false, 120)
	}
}
