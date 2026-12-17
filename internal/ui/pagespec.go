package ui

import (
	"fmt"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// pageSpec declares the page-owned chrome and interactions: the left title,
// the rightmost header block, the quick action group, the footer hint and tail
// generators. The framework (scaffold, header layout, quick action dispatch)
// reads these instead of switching on the page type, so a page changes its
// header/footer/shortcuts by editing its own declaration.
type pageSpec struct {
	Title func(m model) string
	Right func(m model) string
	Quick func(m model) []quickAction
	Hint  func(m model) string
	Tail  func(m model) string
	// QuickOff marks a page that shows the quick block read-only or not at
	// all (help overlay). QuickOff pages do not dispatch quick actions.
	QuickOff bool
	// Keys handles page-specific keys; the framework handles shared ones
	// (help toggle, header input, global quit) first.
	Keys func(m model, k string) (tea.Model, tea.Cmd, bool)
	// Hover is the page's non-header hover hit test; it runs after the
	// shared header (chips / quick) hover handling.
	Hover func(m model, msg tea.MouseMsg) model
	// Mouse is the page's non-header mouse handler; it runs after shared
	// header click handling.
	Mouse func(m model, msg tea.MouseMsg) (tea.Model, tea.Cmd, bool)
}

// pageSpec returns the declaration for the current page (help overlay wins).
func (m model) pageSpec() pageSpec {
	if m.showHelp {
		return helpPageSpec()
	}
	switch m.cur {
	case pageDiff:
		return diffPageSpec()
	case pagePicker:
		return pickerPageSpec()
	case pageRepo:
		return repoPickerPageSpec()
	case pageClaude:
		return claudePageSpec()
	}
	return treePageSpec()
}

// ---- shared pieces ----

// helpPageSpec is the help overlay: title "help", right block inherited from
// the page underneath (titleRight), no quick block, scroll-aware hint/tail.
func helpPageSpec() pageSpec {
	return pageSpec{
		Title: func(m model) string { return m.pageTitle("help") },
		Right: func(m model) string {
			if m.cur == pageRepo || m.repo == nil {
				return fg(m.theme.Dim, shortHome(m.startDir))
			}
			return m.headerChips()
		},
		Quick:    func(m model) []quickAction { return nil },
		QuickOff: true,
		Hint: func(m model) string {
			if m.helpTotalLines() > m.bodyHeight() {
				return "↑↓ scroll  esc close"
			}
			return "esc close"
		},
		Tail: func(m model) string {
			lines, bodyH := m.helpTotalLines(), m.bodyHeight()
			if lines <= bodyH {
				return ""
			}
			off := clamp(m.helpOff, 0, max(0, lines-bodyH))
			end := min(off+bodyH, lines)
			return fmt.Sprintf("%d-%d/%d ", off+1, end, lines)
		},
		Keys: func(m model, k string) (tea.Model, tea.Cmd, bool) {
			nm, cmd := m.updateHelp(k)
			return nm, cmd, true
		},
	}
}

func treePageSpec() pageSpec {
	return pageSpec{
		Title: func(m model) string {
			files, reviewed, lowAttention := m.counts()
			stats := fmt.Sprintf("%d files · %d reviewed", files, reviewed)
			if m.showAll && lowAttention > 0 {
				stats += fmt.Sprintf(" (%d low-attention)", lowAttention)
			}
			return m.pageTitle("tree", stats, m.compareLabel())
		},
		Right: func(m model) string { return m.headerChips() },
		Quick: func(m model) []quickAction {
			if m.repo == nil {
				return nil
			}
			return treeQuickActions(m)
		},
		Hint: func(m model) string {
			return "↑↓ move  ⏎ open  space reviewed  ¹²³ quick  a low-attention  c compare  s/t ref  ? help"
		},
		Tail: func(m model) string {
			if len(m.rows) == 0 {
				return ""
			}
			start := m.treeTop()
			end := min(start+m.treeViewport().listRows(), len(m.rows))
			return fmt.Sprintf(" %d/%d · rows %d-%d ", m.cursor+1, len(m.rows), start+1, end)
		},
		Keys: func(m model, k string) (tea.Model, tea.Cmd, bool) {
			// Quick action keys are dispatched by the framework before page
			// keys; "?" and esc/q are shared; everything else is the tree's.
			if nm, cmd, ok := m.tryQuickKey(k); ok {
				return nm, cmd, true
			}
			if k == "esc" && m.fromPicker {
				nm, cmd := m.backToRepoPicker()
				return nm, cmd, true
			}
			switch k {
			case "esc", "q":
				return m, tea.Quit, true
			}
			nm, cmd := m.updateTree(k)
			return nm, cmd, true
		},
		Hover: func(m model, msg tea.MouseMsg) model {
			vp := m.treeViewport()
			if idx := m.listIndexAt(msg.Y, vp, m.treeTop(), len(m.rows)); idx >= 0 {
				m.hoverRow = idx + 1
			}
			return m
		},
		Mouse: func(m model, msg tea.MouseMsg) (tea.Model, tea.Cmd, bool) {
			nm, cmd := m.handleTreeMouse(msg)
			return nm, cmd, true
		},
	}
}

func diffPageSpec() pageSpec {
	return pageSpec{
		Title: func(m model) string {
			return m.pageTitle("diff", m.diffDetail(), m.diffMode(), m.compareLabel())
		},
		Right: func(m model) string { return m.headerChips() },
		Quick: func(m model) []quickAction { return nil },
		Hint: func(m model) string {
			if m.editor.open {
				return "enter save  shift+enter newline  esc cancel"
			}
			if m.searchMode {
				return "type to search  ⏎ keep  backspace delete  esc clear"
			}
			return "↑↓ n/N file  f file  m comment  z fold all  x resolve  d delete  y export  Y send  ← back"
		},
		Tail: func(m model) string {
			tail := ""
			if s, _ := statOf(m.diffFile, m.theme); s != "" {
				tail = stripANSI(s) + "  "
			}
			if n := m.commentCount(); n > 0 {
				if u := m.unresolvedCommentCount(); u != n {
					tail += fmt.Sprintf("%d comments (%d unresolved)  ", n, u)
				} else {
					tail += fmt.Sprintf("%d comments  ", n)
				}
			}
			if m.searchMode || m.searchQuery != "" {
				tail += fmt.Sprintf(" /%s  %d/%d  ", m.searchQuery, matchDisplay(m.searchHits, m.searchIdx), len(m.searchHits))
			}
			tail += fmt.Sprintf("%d/%d ", min(m.diffOff+1, len(m.diffDisplay)), len(m.diffDisplay))
			return tail
		},
		Keys: func(m model, k string) (tea.Model, tea.Cmd, bool) {
			// While typing a search query, printable characters belong to the
			// query rather than to shortcuts.
			if m.searchMode && len(k) == 1 && k[0] >= 0x20 && k[0] < 0x7f {
				m.searchQuery += k
				m.refreshSearch(true)
				return m, nil, true
			}
			if k == "esc" && (m.searchMode || m.searchQuery != "") {
				m.searchMode = false
				m.searchQuery = ""
				m.searchHits = nil
				m.searchIdx = 0
				return m, nil, true
			}
			switch k {
			case "esc":
				if m.fromPicker {
					nm, cmd := m.backToRepoPicker()
					return nm, cmd, true
				}
				m.closeDiff()
				return m, nil, true
			case "q", "h", "left":
				m.closeDiff()
				return m, nil, true
			}
			nm, cmd := m.updateDiff(k)
			return nm, cmd, true
		},
		Hover: func(m model, msg tea.MouseMsg) model {
			if !m.editor.open {
				vp := m.diffViewport()
				if idx := m.listIndexAt(msg.Y, vp, m.diffTop(), len(m.diffDisplay)); idx >= 0 {
					m.hoverRow = idx + 1
				}
			}
			return m
		},
		Mouse: func(m model, msg tea.MouseMsg) (tea.Model, tea.Cmd, bool) {
			nm, cmd := m.handleDiffMouse(msg)
			return nm, cmd, true
		},
	}
}

func pickerPageSpec() pageSpec {
	return pageSpec{
		Title: func(m model) string {
			which := "source"
			if m.picker.editing == targetHead {
				which = "target"
			}
			return m.pageTitle("refs", which+" ref")
		},
		Right: func(m model) string { return m.headerChips() },
		Quick: func(m model) []quickAction { return nil },
		Hint: func(m model) string {
			return "↑↓ move  ⇥ switch column  / search  ⏎ pick  esc cancel"
		},
		Tail: func(m model) string { return "" },
		Keys: func(m model, k string) (tea.Model, tea.Cmd, bool) {
			nm, cmd := m.updatePicker(k)
			return nm, cmd, true
		},
		Hover: func(m model, msg tea.MouseMsg) model {
			p := &m.picker
			leftW, _ := m.pickerColumns()
			vp := m.pickerViewport()
			if msg.X < leftW {
				top := vp.clamp(p.boffset, len(p.visibleBranches()))
				if idx := m.listIndexAt(msg.Y, vp, top, len(p.visibleBranches())); idx >= 0 {
					m.hoverRow, m.hoverCol = idx+1, 0
				}
			} else if msg.X >= leftW+3 {
				top := vp.clamp(p.coffset, len(p.commits))
				if idx := m.listIndexAt(msg.Y, vp, top, len(p.commits)); idx >= 0 {
					m.hoverRow, m.hoverCol = idx+1, 1
				}
			}
			return m
		},
		Mouse: func(m model, msg tea.MouseMsg) (tea.Model, tea.Cmd, bool) {
			nm, cmd := m.handlePickerMouse(msg)
			return nm, cmd, true
		},
	}
}

func repoPickerPageSpec() pageSpec {
	return pageSpec{
		Title: func(m model) string {
			total := repoCount(m.rps.tree)
			return m.pageTitle("repos", fmt.Sprintf("%d repos", total))
		},
		Right: func(m model) string { return fg(m.theme.Dim, shortHome(m.startDir)) },
		Quick: func(m model) []quickAction { return nil },
		Hint: func(m model) string {
			return "↑↓ move  ⏎ open  tab fold  r rescan  ? help  q quit"
		},
		Tail: func(m model) string {
			if len(m.rps.rows) == 0 {
				return ""
			}
			vp := m.repoViewport()
			start := vp.clamp(m.rps.offset, len(m.rps.rows))
			end := min(start+vp.listRows(), len(m.rps.rows))
			return fmt.Sprintf(" %d/%d · rows %d-%d ", m.rps.cursor+1, len(m.rps.rows), start+1, end)
		},
		Keys: func(m model, k string) (tea.Model, tea.Cmd, bool) {
			nm, cmd := m.updateRepoPicker(k)
			return nm, cmd, true
		},
		Hover: func(m model, msg tea.MouseMsg) model {
			vp := m.repoViewport()
			top := vp.clamp(m.rps.offset, len(m.rps.rows))
			if idx := m.listIndexAt(msg.Y, vp, top, len(m.rps.rows)); idx >= 0 {
				m.hoverRow = idx + 1
			}
			return m
		},
		Mouse: func(m model, msg tea.MouseMsg) (tea.Model, tea.Cmd, bool) {
			nm, cmd := m.handleRepoMouse(msg)
			return nm, cmd, true
		},
	}
}

func claudePageSpec() pageSpec {
	return pageSpec{
		Title: func(m model) string {
			return m.pageTitle("claude", fmt.Sprintf("%d sessions", len(m.claudePage.sessions)))
		},
		Right: func(m model) string {
			if m.cur == pageRepo || m.repo == nil {
				return fg(m.theme.Dim, shortHome(m.startDir))
			}
			return m.headerChips()
		},
		Quick: func(m model) []quickAction { return nil },
		Hint: func(m model) string {
			return "↑↓ move  ⏎ send  r rescan  esc cancel"
		},
		Tail: func(m model) string {
			if len(m.claudePage.sessions) == 0 {
				return ""
			}
			vp := m.claudeViewport()
			start := vp.clamp(m.claudePage.offset, len(m.claudePage.sessions))
			end := min(start+vp.listRows(), len(m.claudePage.sessions))
			return fmt.Sprintf(" %d/%d · rows %d-%d ", m.claudePage.cursor+1, len(m.claudePage.sessions), start+1, end)
		},
		Keys: func(m model, k string) (tea.Model, tea.Cmd, bool) {
			nm, cmd := m.updateClaudePicker(k)
			return nm, cmd, true
		},
		Hover: func(m model, msg tea.MouseMsg) model {
			return m.hoverClaudeAt(msg)
		},
		Mouse: func(m model, msg tea.MouseMsg) (tea.Model, tea.Cmd, bool) {
			nm, cmd := m.handleClaudeMouse(msg)
			return nm, cmd, true
		},
	}
}

// handleTreeMouse is the tree page's non-header mouse logic: wheel scroll,
// click select and double-click open.
func (m model) handleTreeMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonWheelDown {
		vp := m.treeViewport()
		m.offset = vp.scroll(m.offset, len(m.rows), 3)
		return m, nil
	}
	if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonWheelUp {
		vp := m.treeViewport()
		m.offset = vp.scroll(m.offset, len(m.rows), -3)
		return m, nil
	}
	if msg.Action != tea.MouseActionPress || msg.Button != tea.MouseButtonLeft {
		return m, nil
	}
	vp := m.treeViewport()
	row := m.listIndexAt(msg.Y, vp, m.treeTop(), len(m.rows))
	if row < 0 {
		return m, nil
	}
	n := m.rows[row].Node
	if row == m.clickRow && m.lastClick > 0 &&
		time.Since(time.UnixMilli(m.lastClick)) < doubleClickMs*time.Millisecond {
		m.cursor = row
		m.clickRow = -1
		if n.IsDir {
			n.Expanded = !n.Expanded
			m.refreshRows()
			return m, nil
		}
		return m, m.openDiff(n)
	}
	m.clickRow = row
	m.lastClick = time.Now().UnixMilli()
	m.cursor = row
	return m, nil
}

// handlePickerMouse is the ref picker's non-header mouse logic: wheel scrolls
// the column under the pointer, clicks select a branch/commit, double-click
// picks and closes.
func (m model) handlePickerMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	p := &m.picker
	leftW, _ := m.pickerColumns()
	vp := m.pickerViewport()
	btop := vp.clamp(p.boffset, len(p.visibleBranches()))
	ctop := vp.clamp(p.coffset, len(p.commits))
	// 0-based X: columns [0, leftW) are the branch column, then " │ "
	// and the commit column starts at leftW+3.
	onLeft := msg.X < leftW

	isPress := msg.Action == tea.MouseActionPress
	switch {
	case isPress && msg.Button == tea.MouseButtonWheelUp:
		if onLeft {
			p.boffset = vp.scroll(p.boffset, len(p.visibleBranches()), -3)
		} else {
			p.coffset = vp.scroll(p.coffset, len(p.commits), -3)
		}
	case isPress && msg.Button == tea.MouseButtonWheelDown:
		if onLeft {
			p.boffset = vp.scroll(p.boffset, len(p.visibleBranches()), 3)
		} else {
			p.coffset = vp.scroll(p.coffset, len(p.commits), 3)
		}
	case isPress && msg.Button == tea.MouseButtonLeft:
		if onLeft {
			p.col = 0
			if idx := m.listIndexAt(msg.Y, vp, btop, len(p.visibleBranches())); idx >= 0 {
				double := idx == m.clickRow && m.clickCol == 0 &&
					m.lastClick > 0 &&
					time.Since(time.UnixMilli(m.lastClick)) < doubleClickMs*time.Millisecond
				p.bcursor = idx
				p.wantCommit = ""
				m.clickRow, m.clickCol, m.lastClick = idx, 0, time.Now().UnixMilli()
				if double {
					// Double-click on a branch picks that branch's default
					// value directly: the working tree when editing the
					// target and the branch is checked out, otherwise the
					// branch tip (its latest commit).
					m.clickRow, m.lastClick = -1, 0
					chosen := p.branchDefault(idx)
					if p.editing == targetSource {
						m.source = chosen
					} else {
						m.target = chosen
					}
					return m.finishPick()
				}
				return m, p.loadCommits()
			}
		} else {
			p.col = 1
			if idx := m.listIndexAt(msg.Y, vp, ctop, len(p.commits)); idx >= 0 {
				double := idx == m.clickRow && m.clickCol == 1 &&
					time.Since(time.UnixMilli(m.lastClick)) < doubleClickMs*time.Millisecond
				p.ccursor = idx
				m.clickRow, m.clickCol, m.lastClick = idx, 1, time.Now().UnixMilli()
				if double {
					m.clickRow, m.lastClick = -1, 0
					chosen := p.commits[idx].ref
					if p.editing == targetSource {
						m.source = chosen
					} else {
						m.target = chosen
					}
					return m.finishPick()
				}
			}
		}
	}
	return m, nil
}

// handleDiffMouse is the diff page's non-header mouse logic: wheel scrolls,
// clicks move the line cursor, double-click comments or toggles a card fold.
func (m model) handleDiffMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonWheelDown {
		m.scrollDiff(3)
		return m, nil
	}
	if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonWheelUp {
		m.scrollDiff(-3)
		return m, nil
	}
	if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonLeft && !m.editor.open {
		vp := m.diffViewport()
		idx := m.listIndexAt(msg.Y, vp, m.diffTop(), len(m.diffDisplay))
		if idx < 0 || idx >= len(m.diffDisplay) {
			return m, nil
		}
		d := m.diffDisplay[idx]
		m.diffCur = m.logicalLine(d.codeIdx)
		m.ensureDiffCursorVisible(m.diffVisibleRows())
		// A double-click on a code line without a comment opens the
		// comment editor, as on GitHub's diff view. A double-click on a
		// line that already has a comment (folded or expanded), or on its
		// card, toggles that comment's folded state. Folded comments have
		// no summary row, so the highlighted code line itself is the
		// double-click target; `m` edits an existing comment.
		double := idx == m.clickRow && m.lastClick > 0 &&
			time.Since(time.UnixMilli(m.lastClick)) < doubleClickMs*time.Millisecond
		m.clickRow, m.lastClick = idx, time.Now().UnixMilli()
		if !double {
			return m, nil
		}
		m.clickRow = -1
		if d.comment != nil {
			m.toggleCommentFoldAt(d.comment.Old, d.comment.New)
			return m, nil
		}
		m.openCommentEditor()
	}
	return m, nil
}
