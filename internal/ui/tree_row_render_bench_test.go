package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/lonsty/diffwalk/internal/diff"
)

// refRenderRow is the old two-pass wrapper kept as the byte reference for
// renderRow's trim + highlight order: build the plain row (via buildRow, whose
// own bytes are locked by the status-token and header/footer builder tests),
// trim, then apply withHover.
func refRenderRow(m model, r diff.Row, selected, hovered bool, width int) string {
	var b lineBuilder
	b.prealloc(width)
	m.buildRow(&b, r, width)
	line := b.StringPadded(width)
	switch {
	case strings.ContainsRune(line, '\n'):
		parts := strings.Split(line, "\n")
		for i, p := range parts {
			if b.needsVW {
				if vw(p) > width {
					parts[i] = ansi.Truncate(p, width, "")
				}
			} else {
				parts[i] = trimWidth(p, width)
			}
		}
		line = strings.Join(parts, "\n")
	case b.Width() > width || (b.needsVW && vw(line) > width):
		if b.needsVW {
			line = ansi.Truncate(line, width, "")
		} else {
			line = trimWidth(line, width)
		}
	}
	return withHover(line, selected, hovered, m.theme)
}

func TestRenderRowMatchesReference(t *testing.T) {
	base := syntheticModel(40)
	m := base
	m.diffPath = "a.go"
	// Comment counts on one file so the status zone has multiple tokens.
	m.comments = map[string]map[string]Comment{
		base.files[0].Path: {"c1": {ID: "c1", Path: base.files[0].Path, New: 1, Resolved: true}, "c2": {ID: "c2", Path: base.files[0].Path, New: 2}},
	}
	m.outdatedComments = map[string]map[string]bool{base.files[0].Path: {"c2": true}}
	m.lowerPaths = map[string]string{}
	themesToTry := []Theme{themes["dark"], themes["light"], monoTheme}
	for _, th := range themesToTry {
		m.theme = th
		for _, w := range []int{20, 40, 80, 120} {
			for _, sel := range []bool{false, true} {
				for _, hov := range []bool{false, true} {
					for _, r := range m.rows {
						got := m.renderRow(r, sel, hov, w)
						want := refRenderRow(m, r, sel, hov, w)
						if got != want {
							t.Fatalf("theme=%s w=%d sel=%v hov=%v row=%q:\ngot  %q\nwant %q", th.Name, w, sel, hov, r.Node.Path, got, want)
						}
					}
				}
			}
		}
	}
}

func BenchmarkTreeRow(b *testing.B) {
	m := syntheticModel(200)
	rows := m.rows
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r := rows[i%len(rows)]
		_ = m.renderRow(r, i%2 == 0, false, 120)
	}
}

// refCommentCountToken is the old fg(...) concatenation for the comment-count
// status token kept as the byte reference.
func refCommentCountToken(m model, counts commentCounts) string {
	total := counts.Total()
	resolved := counts.Resolved
	ic := commentIcon(m.opts.Icons) + " "
	label := ""
	switch {
	case resolved == 0:
		label = fg(m.theme.CommentMeta, ic+itoa(total))
	case resolved == total:
		label = fg(m.theme.CommentFold, ic+itoa(total)+"/"+itoa(total))
	default:
		label = fg(m.theme.CommentMeta, ic+itoa(resolved)+"/"+itoa(total))
	}
	if counts.Outdated > 0 {
		label += fg(m.theme.Modified, " !"+itoa(counts.Outdated))
	}
	return label
}

func TestCommentCountTokenMatchesReference(t *testing.T) {
	for _, th := range []Theme{themes["dark"], themes["light"], monoTheme} {
		for _, icons := range []bool{true, false} {
			m := model{theme: th, opts: Options{Theme: th, Icons: icons}}
			for _, c := range []commentCounts{
				{Open: 1}, {Open: 12}, {Resolved: 3}, {Open: 2, Resolved: 3},
				{Open: 1, Outdated: 2}, {Resolved: 4, Outdated: 12}, {Open: 9, Resolved: 1, Outdated: 1},
			} {
				toks := appendCommentCountToken(nil, m, c)
				if len(toks) != 1 {
					t.Fatalf("tokens = %d", len(toks))
				}
				want := refCommentCountToken(m, c)
				if toks[0].text != want {
					t.Fatalf("theme=%s icons=%v counts=%+v:\ngot  %q\nwant %q", th.Name, icons, c, toks[0].text, want)
				}
				plain := stripANSI(want)
				if toks[0].w != vw(plain) {
					t.Fatalf("width = %d, want %d (%q)", toks[0].w, vw(plain), plain)
				}
				refTok := makeStatusToken(want)
				if toks[0].simple != refTok.simple || toks[0].w != refTok.w {
					t.Fatalf("token flags = %+v, reference %+v", toks[0], refTok)
				}
			}
		}
	}
}
