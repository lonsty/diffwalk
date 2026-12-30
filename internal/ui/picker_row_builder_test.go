package ui

import (
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/claude"
	"github.com/lonsty/diffwalk/internal/git"
)

// refRenderRepoRow is the old string-concatenation row renderer kept as the
// byte-for-byte reference.
func refRenderRepoRow(m model, r repoRow, selected, hovered bool, width int) string {
	var b lineBuilder
	b.prealloc(width)
	for i := 0; i < r.Depth; i++ {
		if r.More[i] {
			b.addColored(m.theme.Guide, "│  ")
		} else {
			b.add("   ")
		}
	}
	if r.Last {
		b.addColored(m.theme.Guide, "└─ ")
	} else {
		b.addColored(m.theme.Guide, "├─ ")
	}
	n := r.Node
	if n.IsDir {
		open := n.Expanded || strings.TrimSpace(m.rps.filter) != ""
		icon := iconDirOpen
		if !open {
			icon = iconDirShut
		}
		if !m.opts.Icons {
			icon = "▸"
			if open {
				icon = "▾"
			}
		}
		b.addColored(m.theme.Dir, icon)
		b.add(" " + bold(fg(m.theme.Dir, n.Name)) + fg(m.theme.Dim, "/"))
		if n.RepoCnt > 0 {
			b.rightAlign(fg(m.theme.Guide, itoa(n.RepoCnt)), width-1)
		}
	} else if n.Entry != nil {
		st := n.Entry.Status
		b.addColored(m.theme.Body, repoIcon(m.opts.Icons))
		b.add(" " + fg(m.theme.Body, n.Name))
		b.add("  " + m.repoBranchLabel(st))
		if seg := m.repoStatusSegments(st); seg != "" {
			b.add("  " + seg)
		}
	}
	line := b.StringPadded(width)
	return withHover(line, selected, hovered, m.theme)
}

// refRenderClaudeRow is the old Claude session row renderer kept as the
// byte-for-byte reference.
func refRenderClaudeRow(m model, sess claude.Session, selected, hovered bool, width int) string {
	var b lineBuilder
	b.prealloc(width)
	b.addColored(m.theme.Accent, " "+sess.DisplayName())
	b.add("  ")
	status := sess.Status
	if status == "" {
		status = "unknown"
	}
	if !sess.Sendable() {
		status += " (not sendable)"
	}
	b.addColored(m.theme.Dim, status)
	if sess.CWD != "" {
		b.add("  " + fg(m.theme.Faint, shortHome(sess.CWD)))
	}
	line := b.StringPadded(width)
	return withHover(line, selected, hovered, m.theme)
}

func TestRenderRepoRowMatchesReference(t *testing.T) {
	_, base := newModelRepo(t)
	statuses := []git.RepoStatus{
		{}, {Branch: "main"}, {Branch: "feature/x", Staged: 2, Modified: 3, Untracked: 4, Ahead: 1, Behind: 5},
		{Detached: true, DetachedShort: "abc1234"}, {Detached: true}, {Empty: true}, {Err: true},
	}
	dirRow := func(name string, expanded bool, cnt int, depth int, last bool) repoRow {
		return repoRow{Node: &repoNode{Name: name, IsDir: true, Expanded: expanded, RepoCnt: cnt}, Depth: depth, Last: last, More: []bool{true, false}}
	}
	repoRows := func() []repoRow {
		var out []repoRow
		for i, st := range statuses {
			name := "repo" + itoa(i)
			if i == 0 {
				name = "中文仓库 🚀"
			} else if i == 1 {
				name = "long-" + strings.Repeat("r", 80)
			} else if i == 2 {
				name = "esc\x1b[3"
			}
			out = append(out, repoRow{
				Node:  &repoNode{Name: name, Entry: &repoEntry{Info: git.RepoInfo{Path: "/tmp/repo" + itoa(i)}, Status: st}},
				Depth: 1, Last: i%2 == 0, More: []bool{i%3 == 0},
			})
		}
		return out
	}
	rows := append([]repoRow{
		dirRow("group", true, 3, 1, true),
		dirRow("shut", false, 12, 2, false),
		dirRow("中文目录", true, 0, 0, false),
		dirRow("long-"+strings.Repeat("d", 80), false, 1234, 1, true),
		dirRow("esc\x1b[3", true, 0, 1, false),
	}, repoRows()...)
	themesList := []Theme{themes["dark"], themes["light"], monoTheme, {Dir: "#112233", Body: "75", Dim: "240", Guide: "238", Added: "114", Modified: "214", Accent: "51", RepoAhead: "75", RepoBehind: "203", RepoEmpty: "245", RepoDetached: "141"}}
	for _, th := range themesList {
		for _, icons := range []bool{false, true} {
			for _, filter := range []string{"", "ma"} {
				for _, w := range []int{5, 20, 40, 80, 120} {
					for _, sel := range []bool{false, true} {
						for _, hov := range []bool{false, true} {
							m := base
							m.theme = th
							m.opts.Icons = icons
							m.rps.filter = filter
							for _, r := range rows {
								got := m.renderRepoRow(r, sel, hov, w)
								want := refRenderRepoRow(m, r, sel, hov, w)
								// Filter-active rows with a name match highlight the
								// query in the name: compare visible text and width,
								// and require the emphasis to be present. Rows without
								// a match stay byte-identical to the reference.
								if filter != "" && !r.Node.IsDir && subtreeMatch(r.Node.Name, filter) {
									if !strings.Contains(got, matchHighlightSeq(m)) {
										t.Fatalf("renderRepoRow w=%d filter=%q row=%+v missing match emphasis: %q", w, filter, r.Node, got)
									}
									if stripANSI(got) != stripANSI(want) || vw(got) != vw(want) {
										t.Fatalf("renderRepoRow visible w=%d icons=%v filter=%q sel=%v hov=%v row=%+v th=%+v:\ngot  %q\nwant %q",
											w, icons, filter, sel, hov, r.Node, th, stripANSI(got), stripANSI(want))
									}
									continue
								}
								if got != want {
									t.Fatalf("renderRepoRow w=%d icons=%v filter=%q sel=%v hov=%v row=%+v th=%+v:\ngot  %q\nwant %q",
										w, icons, filter, sel, hov, r.Node, th, got, want)
								}
							}
						}
					}
				}
			}
		}
	}
}

func TestRenderClaudeRowMatchesReference(t *testing.T) {
	_, base := newModelRepo(t)
	sessions := []claude.Session{
		{Name: "repo-session", CWD: "/tmp/work/repo", Status: "idle", PID: 1, Token: "tok", Socket: "/tmp/x.sock", SessionID: "aaaa"},
		{SessionID: "aaaaaaaa-1234", CWD: "/home/user/projects/diffwalk", Status: ""},
		{Name: "中文 会话 🚀", CWD: "", Status: "busy", PID: 0},
		{Name: strings.Repeat("very-long-session-name-", 6), CWD: "/tmp/a", Status: "idle", Socket: "/tmp/y.sock", SessionID: "bbbb"},
		{Name: "esc\x1b[3", CWD: "/tmp/esc\x1b[3", Status: "idle", Socket: "/tmp/z.sock", SessionID: "cccc"},
	}
	for _, th := range []Theme{themes["dark"], themes["light"], monoTheme, {Accent: "75", Dim: "240", Faint: ""}} {
		for _, w := range []int{0, 5, 20, 60, 120} {
			for _, sel := range []bool{false, true} {
				for _, hov := range []bool{false, true} {
					m := base
					m.theme = th
					m.width = w
					for _, sess := range sessions {
						got := m.renderClaudeRow(sess, sel, hov, w)
						want := refRenderClaudeRow(m, sess, sel, hov, w)
						if got != want {
							t.Fatalf("renderClaudeRow w=%d sel=%v hov=%v sess=%+v th=%+v:\ngot  %q\nwant %q", w, sel, hov, sess, th, got, want)
						}
					}
				}
			}
		}
	}
}

func benchRepoRowModel() model {
	m := model{width: 120, height: 40, opts: DefaultOptions()}
	m.theme = m.opts.Theme
	return m
}

func BenchmarkRenderRepoRow(b *testing.B) {
	m := benchRepoRowModel()
	r := repoRow{Node: &repoNode{Name: "service-name", Entry: &repoEntry{Info: git.RepoInfo{Path: "/tmp/service-name"}, Status: git.RepoStatus{Branch: "feature/long-branch-name", Staged: 2, Modified: 3, Untracked: 1, Ahead: 1, Behind: 2}}}, Depth: 1, Last: true, More: []bool{true}}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = m.renderRepoRow(r, false, false, 120)
	}
}

func BenchmarkRefRenderRepoRow(b *testing.B) {
	m := benchRepoRowModel()
	r := repoRow{Node: &repoNode{Name: "service-name", Entry: &repoEntry{Info: git.RepoInfo{Path: "/tmp/service-name"}, Status: git.RepoStatus{Branch: "feature/long-branch-name", Staged: 2, Modified: 3, Untracked: 1, Ahead: 1, Behind: 2}}}, Depth: 1, Last: true, More: []bool{true}}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = refRenderRepoRow(m, r, false, false, 120)
	}
}

func BenchmarkRenderClaudeRow(b *testing.B) {
	m := benchRepoRowModel()
	sess := claude.Session{Name: "repo-session", CWD: "/tmp/work/repo", Status: "idle", Socket: "/tmp/x.sock", SessionID: "aaaa", PID: 1}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = m.renderClaudeRow(sess, false, false, 120)
	}
}

func BenchmarkRefRenderClaudeRow(b *testing.B) {
	m := benchRepoRowModel()
	sess := claude.Session{Name: "repo-session", CWD: "/tmp/work/repo", Status: "idle", Socket: "/tmp/x.sock", SessionID: "aaaa", PID: 1}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = refRenderClaudeRow(m, sess, false, false, 120)
	}
}

func TestRepoAndClaudeRowsTrimAtNarrowWidths(t *testing.T) {
	_, base := newModelRepo(t)
	base.theme = themes["dark"]
	// Long names at narrow widths match the old renderer byte for byte (the
	// frame's scaffold trims the physical rows afterwards).
	r := repoRow{Node: &repoNode{Name: strings.Repeat("dir", 30), IsDir: true, Expanded: true, RepoCnt: 9}, Depth: 1, Last: true, More: []bool{true}}
	for _, w := range []int{1, 5, 10, 20} {
		if got, want := base.renderRepoRow(r, false, false, w), refRenderRepoRow(base, r, false, false, w); got != want {
			t.Fatalf("renderRepoRow narrow width %d:\ngot  %q\nwant %q", w, got, want)
		}
	}
	sess := claude.Session{Name: strings.Repeat("session", 20), CWD: "/tmp/" + strings.Repeat("dir/", 20), Status: "idle", Socket: "/tmp/x.sock", SessionID: "aaaa"}
	for _, w := range []int{1, 5, 10, 20} {
		if got, want := base.renderClaudeRow(sess, false, false, w), refRenderClaudeRow(base, sess, false, false, w); got != want {
			t.Fatalf("renderClaudeRow narrow width %d:\ngot  %q\nwant %q", w, got, want)
		}
	}
}
