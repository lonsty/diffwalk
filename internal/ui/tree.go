package ui

import (
	"errors"
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/diff"
	"github.com/lonsty/diffwalk/internal/git"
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
	case "i":
		m.generateIgnoreConfig()

	case "c":
		m.compare = otherCompare(m.compare)
		m.cursor, m.offset = 0, 0
		m.notice = "compare: " + m.compareLabel()
		return m, m.reloadCmd()

	case "s":
		return m.openPicker(targetSource)
	case "t":
		return m.openPicker(targetHead)
	case "r":
		return m, m.reloadCmd()

	case "y":
		m.exportComments()
		return m, nil

	case "Y":
		return m.openClaudePicker()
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

	vp := m.treeViewport()
	start := vp.top(m.offset, m.cursor, len(m.rows))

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
	if m.ignoreErr != "" {
		lines = append(lines, fill("   "+fg(m.theme.Deleted, "ignore config: ")+
			fg(m.theme.Body, m.ignoreErr), w))
	}
	if m.notice != "" {
		lines = append(lines, fill("   "+fg(m.theme.Accent, m.notice), w))
	}
	if len(m.rows) == 0 && m.listErr == "" {
		lines = append(lines, centerBlock(m.emptyTreeLines(), w, bodyH-1)...)
	}
	for i := start; i < len(m.rows) && len(lines) < bodyH; i++ {
		lines = append(lines, m.renderRow(m.rows[i], i == m.cursor, m.hoverRow == i+1, w))
	}
	for len(lines) < bodyH {
		lines = append(lines, "")
	}

	files, reviewed, lowAttention := m.counts()
	stats := fmt.Sprintf("%d files · %d reviewed", files, reviewed)
	if m.showAll && lowAttention > 0 {
		stats += fmt.Sprintf(" (%d low-attention)", lowAttention)
	}

	hint := "↑↓ move  ⏎ open  space reviewed  a low-attention  c compare  s/t ref  ? help"
	pos := ""
	if len(m.rows) > 0 {
		bodyEnd := min(start+bodyH, len(m.rows))
		pos = fmt.Sprintf(" %d/%d · rows %d-%d ", m.cursor+1, len(m.rows), start+1, bodyEnd)
	}

	title := m.pageTitle("tree", stats, m.compareLabel())
	return m.scaffold(title, m.headerChips(),
		strings.Join(lines, "\n"), hint, pos)
}

// emptyTreeLines explains why the tree has no rows. "Nothing changed" and
// "everything changed is filtered out" look the same on screen otherwise.
func (m model) emptyTreeLines() []string {
	hidden := 0
	for _, f := range m.files {
		if f.LowAttention {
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
	head := fmt.Sprintf("only low-attention files changed (%d hidden)", hidden)
	return []string{
		fg(m.theme.Body, head),
		fg(m.theme.Dim, "locked, generated and test files are filtered by the ignore rules"),
		fg(m.theme.Faint, "a include them · i generate default ignore config · s or t pick another ref"),
	}
}

func (m model) counts() (files, reviewed, lowAttention int) {
	for _, f := range m.files {
		if f.LowAttention {
			lowAttention++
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

// generateIgnoreConfig writes the commented default ignore rules to the
// global config path on demand. It never overwrites an existing file and
// reports the outcome on the tree page.
func (m *model) generateIgnoreConfig() {
	path := diff.IgnoreConfigPath()
	if path == "" {
		m.notice = "cannot locate the ignore config path"
		return
	}
	switch err := diff.WriteDefaultIgnoreFile(path); {
	case err == nil:
		m.ignore, m.ignoreErr = diff.DefaultIgnoreRules(), ""
		m.rebuild()
		m.notice = "ignore rules written to " + shortHome(path)
	case errors.Is(err, os.ErrExist):
		m.notice = "ignore rules already exist: " + shortHome(path)
	default:
		m.notice = "could not write ignore rules: " + err.Error()
	}
}

// otherCompare returns the other comparison mode.
func otherCompare(mode git.CompareMode) git.CompareMode {
	if mode == git.CompareTwoDot {
		return git.CompareThreeDot
	}
	return git.CompareTwoDot
}

// compareLabel is the short mode name shown in page titles.
func (m model) compareLabel() string {
	if m.compare == git.CompareThreeDot {
		return "3-dot"
	}
	return "2-dot"
}

// renderRow draws one tree line.
func (m model) renderRow(r diff.Row, selected, hovered bool, width int) string {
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
		// reviewed and low-attention files share one dim tone; state is the colour
		dimmed := f.Reviewed || f.LowAttention
		nameColor, iconColor := m.theme.Body, m.theme.Body
		if dimmed {
			if f.LowAttention && !f.Reviewed {
				nameColor, iconColor = m.theme.LowAttention, m.theme.LowAttention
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

	line := b.String()
	if pad := width - b.Width(); pad > 0 {
		line += strings.Repeat(" ", pad)
	}
	return withHover(line, selected, hovered, m.theme)
}
