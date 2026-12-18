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
		// Arm the confirmation; handleKey writes the config when i is
		// pressed again.
		m.pendingConfirm = confirmIgnoreConfig

	case "c":
		m.compare = otherCompare(m.compare)
		m.cursor, m.offset = 0, 0
		m.setNotice("compare: " + m.compareLabel())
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

	start := m.treeTop()

	lines := make([]string, 0, bodyH)
	// project root line
	root := " " + bold(fg(m.theme.Accent, m.projectName()+"/"))
	lines = append(lines, fill(root, w))
	if len(m.rows) == 0 && m.listErr == "" {
		// The block sits below everything already drawn; give it the rest of
		// the body so extra prefix lines cannot push the frame out of shape.
		remaining := max(1, bodyH-len(lines))
		lines = append(lines, centerBlock(m.emptyTreeLines(), w, remaining)...)
	}
	for i := start; i < len(m.rows) && len(lines) < bodyH; i++ {
		lines = append(lines, m.renderRow(m.rows[i], i == m.cursor, m.hoverRow == i+1, w))
	}
	for len(lines) < bodyH {
		lines = append(lines, "")
	}

	return m.scaffold(strings.Join(lines, "\n"))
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
		fg(m.theme.Faint, "a include them · i generate default ignore config (press twice) · s or t pick another ref"),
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
		m.setNotice("cannot locate the ignore config path")
		return
	}
	switch err := diff.WriteDefaultIgnoreFile(path); {
	case err == nil:
		m.ignore, m.ignoreErr = diff.DefaultIgnoreRules(), ""
		m.rebuild()
		m.setNotice("ignore rules written to " + shortHome(path))
	case errors.Is(err, os.ErrExist):
		m.setNotice("ignore rules already exist: " + shortHome(path))
	default:
		m.setNotice("could not write ignore rules: " + err.Error())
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

// fileStatusZone returns the unified right-hand status zone for a file row as
// a flat token list. Every token is joined by the same dim " · " (the header
// stats use the same separator), so the zone reads as one list:
//
//	✓ · <comments icon> 2/3 · low · +57 -11
//
// Fixed order: reviewed ✓, comment count, low-attention, diff stat. The
// comment count mirrors the directory reviewed/total convention (N when
// nothing is resolved, resolved/total while some are, total/total dimmed when
// all are) and puts a space between the comment icon (Nerd Font comments
// glyph, ◆ when icons are off) and its number so a wide glyph never overlaps.
func (m model) fileStatusZone(f *diff.FileEntry) []string {
	var tokens []string
	if f.Reviewed {
		tokens = append(tokens, fg(m.theme.Reviewed, "✓"))
	}
	if total, unresolved := m.fileCommentCounts(f.Path); total > 0 {
		resolved := total - unresolved
		ic := commentIcon(m.opts.Icons) + " "
		switch {
		case resolved == 0:
			tokens = append(tokens, fg(m.theme.CommentMeta, ic+itoa(total)))
		case resolved == total:
			tokens = append(tokens, fg(m.theme.CommentFold, ic+itoa(total)+"/"+itoa(total)))
		default:
			tokens = append(tokens, fg(m.theme.CommentMeta, ic+itoa(resolved)+"/"+itoa(total)))
		}
	}
	if f.LowAttention {
		tokens = append(tokens, fg(m.theme.LowAttention, "low"))
	}
	if stat, _ := statOf(f, m.theme); stat != "" {
		if f.Reviewed || f.LowAttention {
			stat = faint(stripANSI(stat))
		}
		tokens = append(tokens, stat)
	}
	return tokens
}

// joinStatusTokens joins status tokens with the shared dim separator.
func (m model) joinStatusTokens(tokens []string) string {
	return strings.Join(tokens, fg(m.theme.Faint, " · "))
}

// fitTokens keeps the trailing subset of tokens whose joined width fits in
// avail columns, dropping leading tokens (least important first) so a narrow
// row still shows the tail of the zone instead of losing it whole. A single
// token that still does not fit is kept as-is and trimmed by the caller.
func (m model) fitTokens(tokens []string, avail int) []string {
	for len(tokens) > 1 && vw(m.joinStatusTokens(tokens)) > avail {
		tokens = tokens[1:]
	}
	return tokens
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
		// Unified right-hand status zone: a flat token list joined by the
		// same dim " · " — reviewed ✓, comment count, low-attention, diff
		// stat — right-aligned as one block. The name yields space to the
		// zone; when even a clipped name leaves no room, leading tokens are
		// dropped rather than the whole zone disappearing.
		tokens := m.fileStatusZone(f)
		name := n.Name
		if len(tokens) > 0 {
			// Reserve room for the full zone first; the name clips into what
			// is left. If even a single-char name leaves too little, drop
			// leading tokens instead so the zone never vanishes whole.
			// Fit arithmetic uses vw (ansi.StringWidth) so it agrees with clip
			// and ansi.Truncate on combining graphemes.
			zone := m.joinStatusTokens(tokens)
			avail := width - 1 - vw(b.String()) - vw(zone) - 1
			if avail < vw(name) {
				name = clip(name, max(1, avail))
			}
			tokens = m.fitTokens(tokens, width-1-vw(b.String())-vw(fg(nameColor, name))-1)
		}
		b.add(fg(nameColor, name))
		if zone := m.joinStatusTokens(tokens); zone != "" {
			if avail := width - 1 - vw(b.String()) - 1; avail > 0 && vw(zone) > avail {
				zone = trimWidth(zone, avail)
			}
			if avail := width - 1 - vw(b.String()) - 1; avail > 0 {
				b.rightAlign(zone, width-1)
			}
		}
	}

	line := b.String()
	if pad := width - b.Width(); pad > 0 {
		line += strings.Repeat(" ", pad)
	}
	return withHover(line, selected, hovered, m.theme)
}
