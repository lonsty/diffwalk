package ui

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

const doubleClickMs = 400

// hoverChipAt returns 1 for the source chip and 2 for the target chip when
// the pointer is on a title-bar chip, 0 otherwise.
func (m model) hoverChipAt(msg tea.MouseMsg) int {
	if m.cur == pageRepo || m.repo == nil || msg.Y != 0 {
		return 0
	}
	// Quick buttons sit to the left of the chips on the same row on the tree
	// page; ignore points that fall in the quick block.
	if m.cur == pageTree && !m.showHelp {
		for _, z := range m.quickZones() {
			if msg.X >= z[0] && msg.X < z[1] {
				return 0
			}
		}
	}
	lo, hi, dlo, dhi := m.refChipZones()
	switch {
	case msg.X >= lo && msg.X < hi:
		return 1
	case msg.X >= dlo && msg.X < dhi:
		return 2
	}
	return 0
}

// quickButtonAt returns the shortcut key (1, 2 or 3) of the quick button
// under the pointer, 0 when the pointer is elsewhere or off a button. Quick
// buttons live in the header row (Y=0) between the page title and the ref
// chips on every single-repository page. The help page shows them read-only;
// the repository picker has none.
func (m model) quickButtonAt(msg tea.MouseMsg) int {
	if m.cur != pageTree || m.repo == nil || m.showHelp || msg.Y != 0 {
		return 0
	}
	zones := m.quickZones()
	for i, z := range zones {
		if msg.X >= z[0] && msg.X < z[1] {
			return m.quick[i].key
		}
	}
	return 0
}

// updateHover recomputes the hover state from a motion event. It only
// changes which row/chip is highlighted; it never performs an action.
func (m model) updateHover(msg tea.MouseMsg) model {
	m.hoverRow, m.hoverCol, m.hoverChip, m.hoverQuick = 0, 0, 0, 0
	if m.showHelp {
		return m
	}
	if chip := m.hoverChipAt(msg); chip != 0 {
		m.hoverChip = chip
		return m
	}
	if an := m.quickButtonAt(msg); an != 0 {
		m.hoverQuick = an
		return m
	}
	if m.cur == pageClaude {
		return m.hoverClaudeAt(msg)
	}
	switch m.cur {
	case pageRepo:
		vp := m.repoViewport()
		top := vp.clamp(m.rps.offset, len(m.rps.rows))
		if idx := m.listIndexAt(msg.Y, vp, top, len(m.rps.rows)); idx >= 0 {
			m.hoverRow = idx + 1
		}
	case pagePicker:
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
	case pageDiff:
		if !m.editor.open {
			vp := m.diffViewport()
			if idx := m.listIndexAt(msg.Y, vp, m.diffTop(), len(m.diffDisplay)); idx >= 0 {
				m.hoverRow = idx + 1
			}
		}
	default:
		vp := m.treeViewport()
		if idx := m.listIndexAt(msg.Y, vp, m.treeTop(), len(m.rows)); idx >= 0 {
			m.hoverRow = idx + 1
		}
	}
	return m
}

func (m model) handleMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	if msg.Action == tea.MouseActionMotion {
		return m.updateHover(msg), nil
	}
	if m.showHelp {
		if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonWheelDown {
			m.scrollHelp(3)
		} else if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonWheelUp {
			m.scrollHelp(-3)
		}
		return m, nil
	}
	// A press clears any stale hover; the next motion event re-establishes it.
	m.hoverRow, m.hoverCol, m.hoverChip, m.hoverQuick = 0, 0, 0, 0
	// Any press that reaches this point is outside the quick-button block
	// (handleQuickMouse consumed those), so it blurs any header input. Header
	// zones are measured first: the input changes the quick block width and
	// with it the chip columns.
	isPress := msg.Action == tea.MouseActionPress
	var srcLo, srcHi, dstLo, dstHi int
	if isPress && m.cur != pageRepo && m.repo != nil && msg.Y == 0 {
		srcLo, srcHi, dstLo, dstHi = m.refChipZones()
	}
	if isPress {
		m.resetTransient()
	}
	// The ref chips are on every page's title bar, so a click on them is
	// handled before any page-specific logic. The repo picker has no chips.
	if m.cur != pageRepo && m.repo != nil && isPress && msg.Button == tea.MouseButtonLeft && msg.Y == 0 {
		if msg.X >= srcLo && msg.X < srcHi {
			return m.openPicker(targetSource)
		}
		if msg.X >= dstLo && msg.X < dstHi {
			return m.openPicker(targetHead)
		}
		return m, nil
	}

	if m.cur == pageClaude {
		return m.handleClaudeMouse(msg)
	}
	switch m.cur {
	case pageRepo:
		return m.handleRepoMouse(msg)

	case pagePicker:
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

	case pageDiff:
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

	// handleMouse is reached from handleKey-free paths only on the tree page
	//; quick-button clicks for the other pages are handled in handleMouseQuick.
	vp := m.treeViewport()
	row := m.listIndexAt(msg.Y, vp, m.treeTop(), len(m.rows))
	if row < 0 {
		return m, nil
	}
	n := m.rows[row].Node

	// double click on the same row opens it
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
