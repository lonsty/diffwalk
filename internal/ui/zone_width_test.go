package ui

import (
	"testing"

	"github.com/lonsty/diffwalk/internal/diff"
)

// refRenderRowZoneWidth is a reference renderRow that measures the zone widths
// with vw every time (the old behaviour), used to verify the cached-width
// path produces the same bytes.
func refRenderRowZoneWidth(m model, r diff.Row, selected, hovered bool, width int) string {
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
		icon := iconDirOpen
		if !n.Expanded {
			icon = iconDirShut
		}
		if !m.opts.Icons {
			icon = "▸"
			if n.Expanded {
				icon = "▾"
			}
		}
		allReviewed := n.Files > 0 && n.Reviewed == n.Files
		dirColor := m.theme.Dir
		if allReviewed {
			dirColor = m.theme.Reviewed
		}
		b.addColored(dirColor, icon)
		b.add(" ")
		label := ""
		labelW := 0
		if n.Files > 0 {
			color := m.theme.Dim
			label = itoa(n.Files)
			boldLabel := false
			switch {
			case allReviewed:
				label = itoa(n.Files) + "/" + itoa(n.Files)
				color = m.theme.Reviewed
			case n.Reviewed > 0:
				label = itoa(n.Reviewed) + "/" + itoa(n.Files)
				color = m.theme.Body
				boldLabel = true
			}
			label = fg(color, label)
			if boldLabel {
				label = bold(label)
			}
			labelW = vw(label)
		}
		countLimit, _, _ := treeRowRightEdge(width, b.Width()+2)
		avail := countLimit - b.displayWidth() - 1
		if labelW > 0 {
			avail -= labelW + 1
		}
		dirName := n.Name
		if avail < vw(dirName) {
			dirName = clip(dirName, max(1, avail))
		}
		if allReviewed {
			b.addColored(dirColor, dirName)
		} else {
			b.add(bold(fg(dirColor, dirName)))
		}
		b.addColored(m.theme.Dim, "/")
		if labelW > 0 {
			b.rightAlign(label, countLimit)
		}
	} else {
		f := n.File
		dimmed := f.Reviewed || f.LowAttention
		nameColor, iconColor := m.theme.Body, m.theme.Body
		if dimmed {
			if f.LowAttention && !f.Reviewed {
				nameColor, iconColor = m.theme.LowAttention, m.theme.LowAttention
			} else {
				nameColor, iconColor = m.theme.Reviewed, m.theme.Reviewed
			}
		}
		b.addColored(iconColor, m.iconForFile(f.Path))
		b.add(" ")
		st := statusOf(f)
		if dimmed {
			b.addColored(iconColor, string(st)+" ")
		} else {
			b.addColored(statusColor(f, m.theme), string(st)+" ")
		}
		if !dimmed {
			switch st {
			case 'A':
				nameColor = m.theme.Added
			case 'D':
				nameColor = m.theme.Deleted
			case 'R':
				nameColor = m.theme.Modified
			case '?':
				nameColor = m.theme.Untracked
			}
		}
		tokens := m.fileStatusZone(f)
		zoneFull := m.joinStatusTokens(tokens)
		zoneFullW := vw(zoneFull)
		zoneLimit, barW, hasSlot := treeRowRightEdge(width, b.Width())
		includeBar := hasSlot && zoneFull != ""
		name := n.Name
		zone, zoneW := zoneFull, zoneFullW
		if len(tokens) > 0 {
			bw := b.displayWidth()
			avail := zoneLimit - bw - zoneFullW - 1
			if avail < vw(name) {
				name = clip(name, max(1, avail))
			}
			kept := m.fitTokens(tokens, zoneLimit-bw-vw(name)-1)
			if len(kept) != len(tokens) {
				zone = m.joinStatusTokens(kept)
				zoneW = vw(zone)
			}
		}
		b.addColored(nameColor, name)
		if zone != "" {
			if avail := zoneLimit - b.displayWidth() - 1; avail > 0 {
				if zoneW > avail {
					zone = trimWidth(zone, avail)
				}
				b.rightAlign(zone, zoneLimit)
			}
		}
		if includeBar {
			b.padTo(width - 1 - barW)
			b.add(fill(m.diffBar(f, width), barW))
		}
	}
	line := b.StringPadded(width)
	return withHover(line, selected, hovered, m.theme)
}

func TestRenderRowZoneWidthMatchesReference(t *testing.T) {
	files := []diff.FileEntry{
		{Path: "pkg/sub/a.go", Status: diff.Modified, Added: 3, Deleted: 1, Reviewed: true},
		{Path: "pkg/sub/b.go", Status: diff.Added, Added: 10},
		{Path: "lock/yarn.lock", Status: diff.Modified, Added: 50, Deleted: 20, LowAttention: true},
		{Path: "pkg/sub/c.go", Status: diff.Deleted, Deleted: 4, Reviewed: true, LowAttention: true},
		{Path: "中文/文件名.go", Status: diff.Modified, Added: 2, Deleted: 2},
	}
	m := model{files: files, width: 100, height: 40, opts: DefaultOptions()}
	m.theme = m.opts.Theme
	m.maxChange = 50
	m.comments = map[string]map[string]Comment{
		"pkg/sub/a.go": {"n:1": {ID: "n:1", New: 1, Messages: []Message{{Seq: 1, Body: "c"}}}},
		"pkg/sub/b.go": {"n:1": {ID: "n:1", New: 1, Resolved: true, Messages: []Message{{Seq: 1, Body: "c"}}}},
	}
	m.rebuild()
	for _, icons := range []bool{false, true} {
		m.opts.Icons = icons
		for _, th := range []Theme{themes["dark"], monoTheme} {
			m.theme = th
			for _, width := range []int{8, 14, 20, 30, 40, 60, 100, 120} {
				for _, selected := range []bool{false, true} {
					for _, hovered := range []bool{false, true} {
						for _, r := range m.rows {
							got := m.renderRow(r, selected, hovered, width)
							if vw(got) > width {
								t.Fatalf("renderRow overflows width: got %d > %d: %q", vw(got), width, stripANSI(got))
							}
							want := trimWidth(refRenderRowZoneWidth(m, r, selected, hovered, width), width)
							if got != want {
								t.Fatalf("icons=%v width=%d sel=%v hov=%v row=%q mismatch\ngot:  %q\nwant: %q", icons, width, selected, hovered, r.Node.Path, got, want)
							}
						}
					}
				}
			}
		}
	}
}

func TestZoneWidthSimpleMatchesVW(t *testing.T) {
	for _, in := range []string{
		"", "plain", "+57 -11", fg("75", "✓"), faint("+57 -11"),
		"\x1b[38;5;75m✓\x1b[39m \x1b[2m·\x1b[22m \x1b[38;5;75m+1\x1b[39m",
		"e\u0301", "👍🏽", "\U000f0189 2/3", "中文",
	} {
		if got, want := zoneWidthSimple(in), vw(in); got != want {
			t.Fatalf("zoneWidthSimple(%q) = %d, vw = %d", in, got, want)
		}
	}
}

func TestSimpleWidthRuneSupplementaryPUA(t *testing.T) {
	for _, r := range []rune{0xF0000, 0xF0189, 0xFFFFD} {
		if !simpleWidthRune(r) {
			t.Fatalf("simpleWidthRune(U+%X) = false, want true", r)
		}
		n, simple := widthOfSimple(string(r))
		if n != 1 || !simple {
			t.Fatalf("widthOfSimple(U+%X) = (%d, %v), want (1, true)", r, n, simple)
		}
		if vw(string(r)) != 1 || vw(string(r)) != ansiWidthRef(string(r)) {
			t.Fatalf("vw(U+%X) mismatch", r)
		}
	}
	for _, r := range []rune{0xEFFFF, 0xFFFFE, 0x10FFFF} {
		if simpleWidthRune(r) {
			t.Fatalf("simpleWidthRune(U+%X) = true, want false", r)
		}
	}
}

func ansiWidthRef(s string) int {
	for _, r := range s {
		if r >= 0x20 && r < 0x7f || r >= 0xE000 && r <= 0xF8FF || r >= 0xF0000 && r <= 0xFFFFD {
			continue
		}
	}
	return len([]rune(s))
}
