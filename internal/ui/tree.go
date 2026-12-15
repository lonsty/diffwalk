package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/diff"
)

func (m model) updateTree(k string) (tea.Model, tea.Cmd) {
	cur := m.currentNode()
	switch k {
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < len(m.rows)-1 {
			m.cursor++
		}
	case "home", "g":
		m.cursor = 0
	case "end", "G":
		m.cursor = max(0, len(m.rows)-1)

	// main review loop: enter the diff, space marks
	case "enter", "l", "right":
		if cur == nil {
			return m, nil
		}
		if cur.IsDir {
			if !cur.Expanded {
				cur.Expanded = true
				m.refreshRows()
			} else if len(cur.Children) > 0 {
				m.cursor++
			}
		} else {
			return m, m.openDiff(cur)
		}

	case " ":
		if cur == nil {
			return m, nil
		}
		if cur.IsDir {
			cur.Expanded = !cur.Expanded
			m.refreshRows()
		} else if cur.File != nil {
			cur.File.Reviewed = !cur.File.Reviewed
			m.syncReviewed()
		}

	case "h", "left":
		if cur == nil {
			return m, nil
		}
		if cur.IsDir && cur.Expanded {
			cur.Expanded = false
			m.refreshRows()
		} else if p := m.parentRow(m.cursor); p >= 0 {
			m.cursor = p
		}

	case "tab":
		if cur != nil {
			cur.Expanded = !cur.Expanded
			m.refreshRows()
		}
	case "shift+tab", "shift+up":
		m.expandAll(false)
	case "shift+down":
		m.expandAll(true)

	case "a":
		m.showAll = !m.showAll
		m.rebuild()

	case "s":
		m.picker = newPicker(m, targetSource)
		m.showHelp = false
		m.cur = pagePicker
	case "t":
		m.picker = newPicker(m, targetHead)
		m.showHelp = false
		m.cur = pagePicker
	case "r":
		return m, m.reloadCmd()
	}
	return m, nil
}

func (m *model) parentRow(i int) int {
	if i < 0 || i >= len(m.rows) {
		return -1
	}
	d := m.rows[i].Depth
	for j := i - 1; j >= 0; j-- {
		if m.rows[j].Depth < d {
			return j
		}
	}
	return -1
}

func (m *model) expandAll(v bool) {
	var walk func([]*diff.TreeNode)
	walk = func(ns []*diff.TreeNode) {
		for _, n := range ns {
			if n.IsDir {
				n.Expanded = v
				walk(n.Children)
			}
		}
	}
	walk(m.tree)
	m.refreshRows()
}

// ---------- tree view ----------

func (m model) viewTree() string {
	bodyH := m.bodyHeight()
	w := m.width

	start := m.calcViewport()

	lines := make([]string, 0, bodyH)
	// project root line
	root := " " + bold(fg(m.theme.Accent, m.projectName()+"/"))
	lines = append(lines, fill(root, w))
	if m.reloading {
		lines = append(lines, fill("   "+fg(m.theme.Dim, "reloading…"), w))
	}
	if m.listErr != "" {
		lines = append(lines, fill("   "+fg(m.theme.Deleted, "git failed: ")+
			fg(m.theme.Body, m.listErr), w))
	}
	if len(m.rows) == 0 && m.listErr == "" {
		lines = append(lines, centerBlock(m.emptyTreeLines(), w, bodyH-1)...)
	}
	for i := start; i < len(m.rows) && len(lines) < bodyH; i++ {
		lines = append(lines, m.renderRow(m.rows[i], i == m.cursor, w))
	}
	for len(lines) < bodyH {
		lines = append(lines, "")
	}

	files, reviewed, noisy := m.counts()
	stats := fmt.Sprintf("%d files · %d reviewed", files, reviewed)
	if m.showAll && noisy > 0 {
		stats += fmt.Sprintf(" (%d generated)", noisy)
	}

	hint := "↑↓ move  ⏎ open  space toggle reviewed  s source  t target  ? help"
	pos := ""
	if len(m.rows) > 0 {
		bodyEnd := min(start+bodyH, len(m.rows))
		pos = fmt.Sprintf(" %d/%d · rows %d-%d ", m.cursor+1, len(m.rows), start+1, bodyEnd)
	}

	title := m.pageTitle("tree", stats)
	return m.scaffold(title, m.headerChips(),
		strings.Join(lines, "\n"), hint, pos)
}

// emptyTreeLines explains why the tree has no rows. "Nothing changed" and
// "everything changed is filtered out" look the same on screen otherwise.
func (m model) emptyTreeLines() []string {
	hidden := 0
	for _, f := range m.files {
		if f.IsNoisy {
			hidden++
		}
	}
	if len(m.files) == 0 {
		return []string{
			fg(m.theme.Body, "no changes"),
			fg(m.theme.Dim, m.source.Label()+" → "+m.target.Label()),
			fg(m.theme.Faint, "s choose another source · t choose another target · r reload"),
		}
	}
	head := fmt.Sprintf("only generated files changed (%d hidden)", hidden)
	return []string{
		fg(m.theme.Body, head),
		fg(m.theme.Dim, "go.sum, generated code and test-only files are filtered out"),
		fg(m.theme.Faint, "a include them · s or t pick another ref"),
	}
}

func (m model) counts() (files, reviewed, noisy int) {
	for _, f := range m.files {
		if f.IsNoisy {
			noisy++
			if !m.showAll {
				continue
			}
		}
		files++
		if f.Reviewed {
			reviewed++
		}
	}
	return
}

// renderRow draws one tree line.
func (m model) renderRow(r diff.Row, selected bool, width int) string {
	var b lineBuilder

	// tree rails: depth columns of ancestry, then this row's branch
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
		// a directory whose files are all reviewed dims with them
		allReviewed := n.Files > 0 && n.Reviewed == n.Files
		dirColor := m.theme.Dir
		if allReviewed {
			dirColor = m.theme.Reviewed
		}
		b.add(fg(dirColor, icon))
		b.add(" ")
		if allReviewed {
			b.add(fg(dirColor, n.Name))
		} else {
			b.add(bold(fg(dirColor, n.Name)))
		}
		b.add(fg(m.theme.Dim, "/"))

		// right: total when untouched, reviewed/total while in progress
		if n.Files > 0 {
			label := itoa(n.Files)
			color := m.theme.Guide
			switch {
			case allReviewed:
				label = fmt.Sprintf("%d/%d", n.Files, n.Files)
				color = m.theme.Reviewed
			case n.Reviewed > 0:
				label = fmt.Sprintf("%d/%d", n.Reviewed, n.Files)
				color = m.theme.Accent
			}
			b.rightAlign(fg(color, label), width-1)
		}
	} else {
		f := n.File
		// reviewed and generated files share one dim tone; state is the colour
		dimmed := f.Reviewed || f.IsNoisy
		nameColor, iconColor := m.theme.Body, m.theme.Body
		if dimmed {
			if f.IsNoisy && !f.Reviewed {
				nameColor, iconColor = m.theme.Noisy, m.theme.Noisy
			} else {
				nameColor, iconColor = m.theme.Reviewed, m.theme.Reviewed
			}
		}
		b.add(fg(iconColor, iconFor(f.Path, m.opts.Icons)))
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
			}
		}
		b.add(fg(nameColor, n.Name))

		if stat, _ := statOf(f, m.theme); stat != "" {
			if dimmed {
				stat = faint(stripANSI(stat))
			}
			b.rightAlign(stat, width-1)
		}
	}

	// Every row renders to exactly the terminal width whether selected or not.
	line := b.String()
	if pad := width - b.Width(); pad > 0 {
		line += strings.Repeat(" ", pad)
	}
	if selected {
		line = bgc(m.theme.SelBg, line)
	}
	return line
}
