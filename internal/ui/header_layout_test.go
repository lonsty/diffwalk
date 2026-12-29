package ui

import (
	"strings"
	"testing"
)

// refRenderQuickSegs is the old per-segment concatenation version kept as the
// behavioural reference.
func refRenderQuickSegs(m model, segs []quickBarSegment, actions []quickAction) string {
	var line strings.Builder
	for i, s := range segs {
		if i > 0 {
			line.WriteString(strings.Repeat(" ", quickGap))
		}
		keyStyle := bold(fg(m.theme.Body, s.key))
		if s.styledLabel != "" {
			line.WriteString(keyStyle + " " + s.styledLabel)
			continue
		}
		labelStyle := fg(m.theme.Dim, s.label)
		active := i < len(actions) && actions[i].Active
		hovered := i < len(actions) && m.hoverQuick == actions[i].Key
		if active {
			labelStyle = bold(fg(m.theme.Body, s.label))
		} else if hovered {
			labelStyle = fg(m.theme.Body, s.label)
		}
		line.WriteString(keyStyle + " " + labelStyle)
	}
	return line.String()
}

func TestRenderQuickSegsMatchesReference(t *testing.T) {
	_, base := newModelRepo(t)
	url := func(s string) string { return s }
	actions := []quickAction{
		{Key: 1, Label: "master", Active: false},
		{Key: 2, Label: "last 1", Editable: true, Active: true, Prefix: "last ", Default: "1"},
		{Key: 3, Label: "中文 标签", Active: false},
	}
	for _, th := range []Theme{themes["dark"], monoTheme, {Body: "", Dim: "75"}} {
		for _, hover := range []int{0, 1, 2, 3} {
			for _, editKey := range []int{0, 2} {
				for _, typed := range []string{"", "12"} {
					for _, selected := range []bool{false, true} {
						m := base
						m.theme = th
						m.hoverQuick = hover
						var segs []quickBarSegment
						for _, a := range actions {
							segs = append(segs, quickBarSegment{key: superscriptDigits[a.Key], label: a.Label, text: superscriptDigits[a.Key] + " " + a.Label})
						}
						if editKey != 0 {
							segs = quickBarSegments(actions, editKey, typed, selected, th)
						}
						got := m.renderQuickSegs(segs, actions)
						want := refRenderQuickSegs(m, segs, actions)
						if got != want {
							t.Fatalf("renderQuickSegs mismatch th=%+v hover=%d editKey=%d typed=%q selected=%v:\ngot  %q\nwant %q", th, hover, editKey, typed, selected, got, want)
						}
						_ = url
					}
				}
			}
		}
	}
}

func TestComputeHeaderStartMatchesReference(t *testing.T) {
	_ = t
	_, base := newModelRepo(t)
	for _, w := range []int{10, 20, 40, 60, 80, 120, 200} {
		for _, icons := range []bool{false, true} {
			m := base
			m.width = w
			m.opts.Icons = icons
			actions := []quickAction{
				{Key: 1, Label: "master", Active: true},
				{Key: 2, Label: "last 1", Editable: true, Prefix: "last ", Default: "1"},
			}
			spec := treePage
			spec.Quick = func(model) []quickAction { return actions }
			for _, hover := range []int{0, 1, 2} {
				m.hoverQuick = hover
				for _, edit := range []int{0, 1, 2} {
					m.hdr = headerIdle
					if edit != 0 {
						m.hdr = headerEditing
						m.headerEditKey = edit
					}
					title := m.pageSpec().Title(m)
					hl := m.computeHeaderFor(spec, title)
					sepW := vw(fg(m.theme.Faint, " │ "))
					rw := vw(hl.right)
					refStart := 0
					if hl.shown > 0 {
						refStart = m.width - 1 - (vw(hl.quick) + sepW + rw)
					} else {
						refStart = m.width - 1 - rw
					}
					if hl.start != refStart {
						t.Fatalf("w=%d icons=%v hover=%d edit=%d: start=%d, want %d", w, icons, hover, edit, hl.start, refStart)
					}
					if got := m.renderHeaderWithTitle(title); vw(got) > w {
						t.Fatalf("w=%d header overflows: %d %q", w, vw(got), stripANSI(got))
					}
				}
			}
		}
	}
}

func BenchmarkRenderQuickSegs(b *testing.B) {
	m := syntheticModel(20)
	actions := []quickAction{{Key: 1, Label: "master", Active: true}, {Key: 2, Label: "last 1", Editable: true, Prefix: "last ", Default: "1"}}
	segs := quickBarSegments(actions, 0, "", false, m.theme)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = m.renderQuickSegs(segs, actions)
	}
}

func BenchmarkRefRenderQuickSegs(b *testing.B) {
	m := syntheticModel(20)
	actions := []quickAction{{Key: 1, Label: "master", Active: true}, {Key: 2, Label: "last 1", Editable: true, Prefix: "last ", Default: "1"}}
	segs := quickBarSegments(actions, 0, "", false, m.theme)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = refRenderQuickSegs(m, segs, actions)
	}
}
