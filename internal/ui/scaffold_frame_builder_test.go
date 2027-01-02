package ui

import (
	"strings"
	"testing"
)

// refScaffoldJoin is the previous frame assembly (Join + concatenation).
func refScaffoldJoin(m model, lines []string) string {
	// Mirror the embedded-newline expansion of the old Join+Split path.
	var expanded []string
	for _, ln := range lines {
		expanded = append(expanded, strings.Split(ln, "\n")...)
	}
	lines = expanded
	bodyH := m.bodyHeight()
	if len(lines) != bodyH {
		fixed := make([]string, bodyH)
		for i := range fixed {
			if i < len(lines) {
				fixed[i] = lines[i]
			}
		}
		lines = fixed
	}
	trimmed := make([]string, len(lines))
	for i, ln := range lines {
		trimmed[i] = trimWidth(ln, m.width)
	}
	spec := m.pageSpec()
	title := ""
	if spec.Title != nil {
		title = spec.Title(m)
	}
	hint, tail := "", ""
	if spec.Hint != nil {
		hint = spec.Hint(m)
	}
	if spec.Tail != nil {
		tail = spec.Tail(m)
	}
	main := hint
	hoverMode := false
	confirming := false
	if status, statusColor := m.statusBarText(); status != "" {
		main = fg(statusColor, status)
		if _, _, _, ok := m.confirmParts(); ok {
			confirming = true
			main = m.confirmMain()
		}
	} else if m.hoverChip == 1 || m.hoverChip == 2 {
		if text := m.chipHoverText(m.hoverChip); text != "" {
			main = fg(m.theme.Dim, text)
			hoverMode = true
		}
	}
	badgeLabel := ""
	badgeColor := m.theme.Accent
	if confirming {
		badgeLabel = "confirm"
		badgeColor = m.confirmBadgeColor()
	} else if spec.Badge != nil {
		badgeLabel = spec.Badge(m)
	}
	hintLine := m.footerLineModeColored(badgeLabel, badgeColor, main, tail, hoverMode)
	return m.renderHeaderWithTitle(title) + "\n" +
		m.rule() + "\n" +
		strings.Join(trimmed, "\n") + "\n" +
		m.rule() + "\n" +
		hintLine
}

func TestScaffoldFrameMatchesJoinReference(t *testing.T) {
	m := testModel(10)
	for _, size := range [][2]int{{100, 30}, {80, 5}, {40, 3}, {20, 2}} {
		m.width, m.height = size[0], size[1]
		full := make([]string, m.bodyHeight())
		for i := range full {
			full[i] = "row " + itoa(i)
		}
		bodies := [][]string{
			full,
			{"one"},
			{"a\nb", "c"},
			{strings.Repeat("z", 200)},
			{withHover("selected row", true, false, m.theme)},
		}
		for _, lines := range bodies {
			got := m.scaffoldLines(append([]string(nil), lines...))
			want := refScaffoldJoin(m, append([]string(nil), lines...))
			if got != want {
				t.Fatalf("size=%v lines=%d: frame mismatch\ngot:  %q\nwant: %q", size, len(lines), got, want)
			}
			if m.height >= 5 {
				if n := len(strings.Split(got, "\n")); n != m.height {
					t.Fatalf("size=%v: frame height %d, want %d", size, n, m.height)
				}
			}
		}
	}
}
