package ui

import (
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/diff"
)

// refRenderRowVw is the previous renderRow implementation, kept as the
// reference for the incremental-width version. It measures the already-built
// string with vw(b.String()) for every budget read.
func refRenderRowVw(m model, r diff.Row, selected, hovered bool, width int) string {
	// Build using the same logic but with vw(b.String()) budgets.
	var b lineBuilder
	for i := 0; i < r.Depth; i++ {
		if r.More[i] {
			b.add(fg(m.theme.Guide, "│  "))
		} else {
			b.add("   ")
		}
	}
	if r.Last {
		b.add(fg(m.theme.Guide, "└─ "))
	} else {
		b.add(fg(m.theme.Guide, "├─ "))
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
		b.add(fg(dirColor, icon))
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
		avail := countLimit - vw(b.String()) - 1
		if labelW > 0 {
			avail -= labelW + 1
		}
		dirName := n.Name
		if avail < vw(dirName) {
			dirName = clip(dirName, max(1, avail))
		}
		if allReviewed {
			b.add(fg(dirColor, dirName))
		} else {
			b.add(bold(fg(dirColor, dirName)))
		}
		b.add(fg(m.theme.Dim, "/"))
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
		b.add(fg(iconColor, m.iconForFile(f.Path)))
		b.add(" ")
		st := statusOf(f)
		if dimmed {
			b.add(fg(iconColor, string(st)+" "))
		} else {
			b.add(fg(statusColor(f, m.theme), string(st)+" "))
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
		zoneLimit, barW, hasSlot := treeRowRightEdge(width, b.Width())
		includeBar := hasSlot && zoneFull != ""
		name := n.Name
		if len(tokens) > 0 {
			avail := zoneLimit - vw(b.String()) - vw(zoneFull) - 1
			if avail < vw(name) {
				name = clip(name, max(1, avail))
			}
			tokens = m.fitTokens(tokens, zoneLimit-vw(b.String())-vw(name)-1)
		}
		b.add(fg(nameColor, name))
		if zone := m.joinStatusTokens(tokens); zone != "" {
			if avail := zoneLimit - vw(b.String()) - 1; avail > 0 && vw(zone) > avail {
				zone = trimWidth(zone, avail)
			}
			if avail := zoneLimit - vw(b.String()) - 1; avail > 0 {
				b.rightAlign(zone, zoneLimit)
			}
		}
		if includeBar {
			b.padTo(width - 1 - barW)
			b.add(fill(m.diffBar(f, width), barW))
		}
	}
	line := b.String()
	if pad := width - b.Width(); pad > 0 {
		line += strings.Repeat(" ", pad)
	}
	return withHover(line, selected, hovered, m.theme)
}

func TestRenderRowMatchesVwReference(t *testing.T) {
	files := []diff.FileEntry{
		{Path: "pkg/sub/very_long_file_name_中文_测试_😀_one.go", Status: diff.Modified, Added: 3, Deleted: 1},
		{Path: "pkg/sub/evil.go", Status: diff.Added, Added: 10},
		{Path: "pkg/sub/gone.go", Status: diff.Deleted, Deleted: 5},
		{Path: "pkg/sub/done.go", Status: diff.Modified, Added: 1, Reviewed: true},
		{Path: "pkg/sub/low.go", Status: diff.Modified, Added: 100, Deleted: 50, LowAttention: true},
		{Path: "top.txt", Status: diff.Untracked},
		{Path: "emoji/a👨‍👩‍👧b.go", Status: diff.Modified, Added: 3, Deleted: 1},
		{Path: "emoji/thumb👍🏽.go", Status: diff.Modified, Added: 2},
		{Path: "emoji/key1️⃣.go", Status: diff.Added, Added: 4},
		{Path: "emoji/comb/é.go", Status: diff.Modified, Deleted: 2},
		{Path: "emoji/heb/אְ.go", Status: diff.Modified, Added: 1},
	}
	m := model{files: files, width: 100, height: 40, opts: DefaultOptions()}
	m.theme = m.opts.Theme
	m.rebuild()
	if len(m.rows) == 0 {
		t.Fatal("no rows")
	}
	for _, width := range []int{20, 30, 40, 60, 80, 100, 140} {
		for _, sel := range []bool{false, true} {
			for _, hov := range []bool{false, true} {
				for _, r := range m.rows {
					got := m.renderRow(r, sel, hov, width)
					want := refRenderRowVw(m, r, sel, hov, width)
					if got != want {
						t.Fatalf("width %d sel=%v hov=%v row depth=%d: mismatch\ngot:  %q\nwant: %q", width, sel, hov, r.Depth, got, want)
					}
				}
			}
		}
	}
}
