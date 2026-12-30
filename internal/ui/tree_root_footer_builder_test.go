package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/lonsty/diffwalk/internal/git"
)

func refFill(s string, width int) string {
	if w := vw(s); w < width {
		return s + strings.Repeat(" ", width-w)
	}
	return s
}

func refTrimWidth(s string, width int) string {
	if widthOf(s) <= width {
		return s
	}
	return ansi.Truncate(s, width, "")
}

func refFooterBadge(m model, label string) string {
	return fg(m.theme.Accent, "[") + bold(fg(m.theme.Accent, label)) + fg(m.theme.Accent, "]")
}

func refTreeRootLineExact(m model, w int) string {
	root := " " + bold(fg(m.theme.Body, m.projectName())) + fg(m.theme.Dim, "/")
	if !m.statusOK {
		return refTrimWidth(refFill(root, w), w)
	}
	root += "  " + m.repoBranchLabel(m.status)
	if seg := m.treeStatusSegments(m.status); seg != "" {
		root += "  " + seg
	}
	return refFill(refTrimWidth(root, w), w)
}

func refFooterLineMode(m model, badgeLabel, main, tail string, hover bool) string {
	w := m.width
	if w < 1 {
		return ""
	}
	tailSeg := ""
	if tail != "" {
		tailSeg = fg(m.theme.Dim, strings.TrimSpace(tail))
		if vw(tailSeg) > w {
			tailSeg = ansi.TruncateLeft(tailSeg, vw(tailSeg)-w, "")
		}
	}
	tailSpace := 0
	if tailSeg != "" {
		tailSpace = 1
		if vw(tailSeg)+tailSpace > w {
			tailSpace = 0
			if vw(tailSeg) > w {
				tailSeg = ansi.TruncateLeft(tailSeg, vw(tailSeg)-w, "")
			}
		}
	}
	badgeSeg := ""
	if badgeLabel != "" {
		badgeSeg = " " + refFooterBadge(m, badgeLabel) + " "
		if maxW := w - vw(tailSeg) - tailSpace; vw(badgeSeg) > maxW {
			if maxW <= 0 {
				badgeSeg = ""
			} else {
				badgeSeg = clip(badgeSeg, maxW)
			}
		}
	}
	if main != "" && badgeSeg == "" {
		main = " " + main
	}
	avail := w - vw(badgeSeg) - vw(tailSeg) - tailSpace
	if avail < 0 {
		avail = 0
	}
	if hover {
		main = trimWidth(main, avail)
	} else {
		main = clip(main, avail)
	}
	content := badgeSeg + main
	if tailSeg == "" {
		return refFill(content, w)
	}
	pad := w - vw(content) - vw(tailSeg) - tailSpace
	if pad < 0 {
		pad = 0
	}
	return content + strings.Repeat(" ", pad+tailSpace) + tailSeg
}

func TestTreeRootLineMatchesReference(t *testing.T) {
	_, base := newModelRepo(t)
	statuses := []git.RepoStatus{
		{},
		{Branch: "main"},
		{Branch: "feature/x", Staged: 2, Modified: 3, Untracked: 4, Ahead: 1, Behind: 5},
		{Detached: true, DetachedShort: "abc1234", Staged: 1},
		{Empty: true},
		{Err: true},
	}
	for _, th := range []Theme{themes["dark"], themes["light"], monoTheme, {Body: "#112233", Dim: "75", Added: "114", Modified: "214", RepoAhead: "75", RepoBehind: "203"}} {
		for _, st := range statuses {
			for _, ok := range []bool{true, false} {
				for _, w := range []int{0, 1, 5, 10, 20, 40, 80, 120, 200} {
					m := base
					m.theme = th
					m.status = st
					m.statusOK = ok
					m.width = w
					if got, want := m.treeRootLine(w), refTreeRootLineExact(m, w); got != want {
						t.Fatalf("treeRootLine w=%d st=%+v ok=%v th=%+v:\ngot  %q\nwant %q", w, st, ok, th, got, want)
					}
				}
			}
		}
	}
	// Wide/emoji project name and status exercise the non-simple width path.
	m := base
	m.theme = themes["dark"]
	m.statusOK = true
	m.status = git.RepoStatus{Branch: "分支/emoji 🚀", Modified: 2}
	for _, w := range []int{0, 1, 8, 12, 20, 40} {
		if got, want := m.treeRootLine(w), refTreeRootLineExact(m, w); got != want {
			t.Fatalf("wide treeRootLine w=%d:\ngot  %q\nwant %q", w, got, want)
		}
	}
}

func TestFooterLineModeMatchesReference(t *testing.T) {
	_, base := newModelRepo(t)
	mains := []string{
		"",
		"↑↓ move  ⏎ open  Space reviewed",
		"displayed hint with a long description that must be clipped when the terminal is narrow",
		"中文提示文本很长的时候也会被裁剪并加省略号",
		"warn: emoji 🚀 and combining e\u0301 text",
	}
	tails := []string{"", " 1/1 · rows 1-1 ", " 12/34 · rows 1-20 · +12 -3 ", "很长很长的尾部统计信息 12/34 "}
	badges := []string{"", "filter", "outdated 1/2", "pre-attach very long badge label"}
	for _, th := range []Theme{themes["dark"], themes["light"], monoTheme, {Accent: "75", Dim: "240", Body: "252", Faint: "238"}} {
		for _, hover := range []bool{false, true} {
			for _, badge := range badges {
				for _, main := range mains {
					for _, tail := range tails {
						for _, w := range []int{0, 1, 5, 10, 20, 30, 50, 80, 120, 200} {
							m := base
							m.theme = th
							m.width = w
							if got, want := m.footerLineMode(badge, main, tail, hover), refFooterLineMode(m, badge, main, tail, hover); got != want {
								t.Fatalf("footerLineMode w=%d hover=%v badge=%q main=%q tail=%q th=%+v:\ngot  %q\nwant %q", w, hover, badge, main, tail, th, got, want)
							}
						}
					}
				}
			}
		}
	}
}

func BenchmarkFooterLine(b *testing.B) {
	m := syntheticModel(20)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = m.footerLineMode("filter", "↑↓ move  ⏎ open  Space reviewed  u filter: all  c compare  b/h refs  ? help", " 12/100 · rows 1-30 ", false)
	}
}

func BenchmarkRefFooterLine(b *testing.B) {
	m := syntheticModel(20)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = refFooterLineMode(m, "filter", "↑↓ move  ⏎ open  Space reviewed  u filter: all  c compare  b/h refs  ? help", " 12/100 · rows 1-30 ", false)
	}
}

func TestFooterBadgeMatchesReference(t *testing.T) {
	_, base := newModelRepo(t)
	for _, th := range []Theme{themes["dark"], themes["light"], monoTheme, {Accent: "#ff00aa"}, {Accent: ""}} {
		m := base
		m.theme = th
		for _, label := range []string{"", "filter", "outdated 1/2", "中文徽章"} {
			want := refFooterBadge(m, label)
			if got := m.footerBadge(label); got != want {
				t.Fatalf("footerBadge(%q) th=%+v:\ngot  %q\nwant %q", label, th, got, want)
			}
		}
	}
}

func TestTrimWidthEmojiUsesGraphemeWidth(t *testing.T) {
	// widthOf undercounts U+1F680; trimWidth must use vw so the trimmed line
	// never exceeds the requested columns.
	s := "012345678🚀"
	for _, w := range []int{8, 9, 10} {
		got := trimWidth(s, w)
		if vw(got) > w {
			t.Fatalf("trimWidth(%q,%d)=%q width %d exceeds %d", s, w, got, vw(got), w)
		}
	}
	if got := trimWidth("abcde\u0301fg", 4); vw(got) > 4 {
		t.Fatalf("combining trim overflow: %q width %d", got, vw(got))
	}
}
