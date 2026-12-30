package ui

import (
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/lonsty/diffwalk/internal/git"
)

// Reference implementations of the old layered string concatenation for the
// chrome renderers; the single-builder versions must match them byte for byte.

func refKeyHint(m model, keys, desc string) string {
	if desc == "" {
		return bold(fg(m.theme.Body, keys))
	}
	return bold(fg(m.theme.Body, keys)) + " " + fg(m.theme.Dim, desc)
}

func refRenderTitleSeg(m model, seg pageTitleSeg) string {
	switch {
	case seg.raw:
		return seg.text
	case seg.body:
		return fg(m.theme.Body, seg.text)
	default:
		return fg(m.theme.Dim, seg.text)
	}
}

func refPageTitle(m model, segs ...pageTitleSeg) string {
	title := ""
	first := true
	for _, seg := range segs {
		if seg.text == "" {
			continue
		}
		if first {
			title = " " + bold(fg(m.theme.Body, seg.text))
			first = false
			continue
		}
		title += fg(m.theme.Faint, " › ")
		title += refRenderTitleSeg(m, seg)
	}
	if title == "" {
		title = " "
	}
	return title
}

func refChipInsideStyled(m model, p chipPart) string {
	out := fg(m.theme.Body, p.name)
	if p.hash != "" {
		out += fg(m.theme.Dim, "@") + fg(m.theme.Hash, p.hash)
	}
	if p.behind > 0 {
		out += fg(m.theme.Dim, "⇣"+itoa(p.behind))
	}
	return out
}

func refChipSuffix(m model, p chipPart, icons bool) string {
	out := ""
	if p.view {
		out += " " + fg(m.theme.Dim, "@") + fg(m.theme.Hash, p.vhash)
		if p.vbehind > 0 {
			out += fg(m.theme.Dim, "⇣"+itoa(p.vbehind))
		}
	}
	if p.wt {
		out += " " + fg(m.theme.Dim, wtGlyph(icons))
	}
	return out
}

func refChipSpanParts(m model, p chipPart, which string) string {
	inside := underline(refChipInsideStyled(m, p))
	out := fg(m.theme.Faint, "‹") + inside + fg(m.theme.Faint, "›")
	out += refChipSuffix(m, p, m.opts.Icons)
	k := "b"
	if which == "head" {
		k = "h"
	}
	return bold(fg(m.theme.Body, k)) + " " + out
}

func refModeBadge(m model, label string) string {
	return fg(m.theme.Faint, "[") + fg(m.theme.Dim, label) + fg(m.theme.Faint, "]")
}

// refChipRenderedSpans is the old chipRenderedSpans built only from the
// reference part renderer, independent of the production single-builder code.
func refChipRenderedSpans(m model) (base, sep, head string) {
	bp := m.chipParts(m.base, "base")
	hp := m.chipParts(m.head, "head")
	sepText := m.chipSeparatorText()
	render := func(b, h chipPart) (string, string, string) {
		bs := m.chipSpanHover(refChipSpanParts(m, b, "base"), "base")
		hs := m.chipSpanHover(refChipSpanParts(m, h, "head"), "head")
		return bs, sepText, hs
	}
	base, sep, head = render(bp, hp)
	budget := m.width - 1
	if m.width <= 0 || vw(base)+1+vw(sep)+1+vw(head) <= budget {
		return
	}
	bp.view, bp.vhash, bp.vbehind = false, "", 0
	hp.view, hp.vhash, hp.vbehind = false, "", 0
	base, sep, head = render(bp, hp)
	if vw(base)+1+vw(sep)+1+vw(head) <= budget {
		return
	}
	for m.chipSpansWidth(bp, hp, sepText) > budget {
		rb, rh := []rune(bp.name), []rune(hp.name)
		canB, canH := len(rb) > 1, len(rh) > 1
		if !canB && !canH {
			break
		}
		if canB && (!canH || len(rb) >= len(rh)) {
			bp = bp.shrunk()
		} else {
			hp = hp.shrunk()
		}
	}
	base, sep, head = render(bp, hp)
	return
}

func refHeaderChips(m model) string {
	base, sep, head := refChipRenderedSpans(m)
	return base + " " + fg(m.theme.Dim, sep) + " " + head
}

func TestKeyHintMatchesReference(t *testing.T) {
	_, base := newModelRepo(t)
	for _, th := range []Theme{themes["dark"], themes["light"], monoTheme, {Body: "", Dim: "75"}, {Body: "#112233", Dim: ""}} {
		m := base
		m.theme = th
		for _, k := range []string{"esc", "⏎", "↑↓", "Shift+↓", "中文"} {
			for _, d := range []string{"", "back", "move between rows", "显示全部"} {
				if got, want := m.keyHint(k, d), refKeyHint(m, k, d); got != want {
					t.Fatalf("keyHint(%q,%q) th=%+v:\ngot  %q\nwant %q", k, d, th, got, want)
				}
			}
		}
		for _, label := range []string{"2-dot", "3-dot", ""} {
			if got, want := m.modeBadge(label), refModeBadge(m, label); got != want {
				t.Fatalf("modeBadge(%q) th=%+v:\ngot  %q\nwant %q", label, th, got, want)
			}
		}
	}
}

func TestPageTitleMatchesReference(t *testing.T) {
	_, base := newModelRepo(t)
	sets := [][]pageTitleSeg{
		{{text: "tree"}, {text: "3 files · 1 reviewed"}, {text: "[2-dot]", raw: true, badge: true}},
		{{text: "diff"}, {text: "internal/ui/tree.go", body: true}, {text: "whole file", body: true, fixed: true}, {text: "[3-dot]", raw: true, badge: true}},
		{{text: "help"}},
		{{text: ""}, {text: "x"}, {text: ""}},
		{{text: ""}, {text: ""}},
		{{text: "refs"}, {text: "base ref"}},
	}
	for _, th := range []Theme{themes["dark"], themes["light"], monoTheme, {Faint: "", Body: "75", Dim: "240"}} {
		m := base
		m.theme = th
		for _, segs := range sets {
			if got, want := m.pageTitle(segs...), refPageTitle(m, segs...); got != want {
				t.Fatalf("pageTitle(%+v) th=%+v:\ngot  %q\nwant %q", segs, th, got, want)
			}
		}
	}
}

func TestChipSpanPartsMatchesReference(t *testing.T) {
	_, base := newModelRepo(t)
	parts := []chipPart{
		{name: "master"},
		{name: "feature/x", wt: true},
		{name: "feature/x", hash: "abc12345", behind: 3},
		{name: "origin/master", view: true, vhash: "5b914ab", vbehind: 1},
		{name: "unset"},
		{name: "detached", wt: true},
		{name: "中文分支", hash: "abc", behind: 12},
	}
	for _, th := range []Theme{themes["dark"], themes["light"], monoTheme, {Faint: "", Body: "", Dim: "", Hash: "75"}} {
		for _, icons := range []bool{false, true} {
			m := base
			m.theme = th
			m.opts.Icons = icons
			for _, p := range parts {
				for _, which := range []string{"base", "head"} {
					if got, want := m.chipSpanParts(p, which), refChipSpanParts(m, p, which); got != want {
						t.Fatalf("chipSpanParts(%+v,%s) th=%+v icons=%v:\ngot  %q\nwant %q", p, which, th, icons, got, want)
					}
				}
			}
		}
	}
}

func TestHeaderChipsMatchesReferenceAcrossWidths(t *testing.T) {
	_, base := newModelRepo(t)
	refs := []struct {
		base, head git.Ref
	}{
		{git.Ref{Branch: "main"}, git.Ref{}},
		{git.Ref{Branch: "origin/master"}, git.Ref{Branch: "feature/x"}},
		{git.Ref{Branch: "origin/master"}, git.Ref{Commit: "5b914ab00112233445566778899aabbccddeeff00", Short: "5b914ab"}},
		{git.Ref{Branch: "", Commit: "1111111122222222333333334444444455555555", Short: "11111111"}, git.Ref{Branch: "feature/y", Commit: "2222222233333333444444445555555566666666", Short: "22222222"}},
	}
	for _, th := range []Theme{themes["dark"], themes["light"], monoTheme, {Faint: "", Body: "#334455", Dim: "75", Hash: ""}, {Faint: "238", Body: "", Dim: ""}} {
		for _, icons := range []bool{false, true} {
			for _, r := range refs {
				for _, w := range []int{10, 20, 30, 40, 60, 80, 120, 200} {
					for _, hover := range []int{0, 1, 2} {
						m := base
						m.theme = th
						m.opts.Icons = icons
						m.base, m.head = r.base, r.head
						m.width = w
						m.hoverChip = hover
						for _, cur := range []page{pageTree, pagePicker} {
							m.cur = cur
							for _, editing := range []pickTarget{0, editBase, editHead} {
								m.picker.editing = editing
								if got, want := m.headerChips(), refHeaderChips(m); got != want {
									t.Fatalf("headerChips w=%d th=%+v icons=%v refs=%+v hover=%d cur=%d edit=%d:\ngot  %q\nwant %q",
										w, th, icons, r, hover, cur, editing, got, want)
								}
							}
						}
					}
				}
			}
		}
	}
}

// refFitPageTitle is the old fitPageTitle string-concatenation implementation
// kept as the byte-for-byte behavioural reference.
func refFitPageTitle(m model, budget int, segs []pageTitleSeg) string {
	full := refPageTitle(m, segs...)
	if budget <= 0 {
		return ""
	}
	if vw(full) <= budget {
		return full
	}
	var first *pageTitleSeg
	var mids, badges []pageTitleSeg
	for _, seg := range segs {
		if seg.text == "" {
			continue
		}
		if first == nil {
			s := seg
			first = &s
			continue
		}
		if seg.badge {
			badges = append(badges, seg)
		} else {
			mids = append(mids, seg)
		}
	}
	if first == nil {
		return clip(full, budget)
	}
	sep := fg(m.theme.Faint, " › ")
	sepW := vw(sep)
	firstRendered := " " + bold(fg(m.theme.Body, first.text))
	build := func(kept []string, badgeParts []string) string {
		t := firstRendered
		for _, k := range kept {
			t += sep + k
		}
		for _, b := range badgeParts {
			t += sep + b
		}
		return t
	}
	badgeParts := make([]string, 0, len(badges))
	for _, b := range badges {
		badgeParts = append(badgeParts, refRenderTitleSeg(m, b))
	}
	base := build(nil, badgeParts)
	if vw(base) > budget {
		return clip(build(nil, nil), budget)
	}
	rem := budget - vw(base)
	var kept []string
	for _, seg := range mids {
		cost := sepW + vw(seg.text)
		if cost <= rem {
			kept = append(kept, refRenderTitleSeg(m, seg))
			rem -= cost
			continue
		}
		if seg.body && !seg.fixed && rem-sepW >= 6 {
			avail := rem - sepW
			if vw(seg.text) > avail {
				truncated := ansi.Truncate(seg.text, avail, "…")
				if w := vw(truncated); w >= 4 && w <= avail {
					kept = append(kept, fg(m.theme.Body, truncated))
				}
			}
		}
		break
	}
	return build(kept, badgeParts)
}

func TestFitPageTitleMatchesReference(t *testing.T) {
	_, base := newModelRepo(t)
	sets := [][]pageTitleSeg{
		{
			{text: "diff"},
			{text: "internal/ui/tree.go", body: true},
			{text: "whole file", body: true, fixed: true},
			{text: "[2-dot]", raw: true, badge: true},
		},
		{
			{text: "tree"},
			{text: "12 files · 4 reviewed · 2 comments"},
			{text: "8 hidden"},
			{text: "[3-dot]", raw: true, badge: true},
		},
		{{text: "中文文件名称很长的路径.go", body: true}, {text: "hm", body: true, fixed: true}, {text: "[x]", raw: true, badge: true}},
		{{text: "help"}},
	}
	for _, th := range []Theme{themes["dark"], themes["light"], monoTheme, {Faint: "", Body: "75", Dim: "240"}} {
		for _, segs := range sets {
			for budget := 0; budget <= 120; budget++ {
				m := base
				m.theme = th
				m.width = budget
				got := m.fitPageTitle(budget, segs)
				want := refFitPageTitle(m, budget, segs)
				if got != want {
					t.Fatalf("fitPageTitle budget=%d th=%+v segs=%+v:\ngot  %q\nwant %q", budget, th, segs, got, want)
				}
			}
		}
	}
}
