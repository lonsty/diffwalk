package ui

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

const doubleClickMs = 400

func (m model) handleMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	// The ref chips are on every page's title bar, so a click on them is
	// handled before any page-specific logic. The repo picker has no chips.
	if m.cur != pageRepo && msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonLeft && msg.Y == 0 {
		lo, hi, dlo, dhi := m.refChipZones()
		if msg.X >= lo && msg.X < hi {
			return m.openPicker(targetSource)
		}
		if msg.X >= dlo && msg.X < dhi {
			return m.openPicker(targetHead)
		}
		return m, nil
	}

	switch m.cur {
	case pageRepo:
		return m.handleRepoMouse(msg)

	case pagePicker:
		p := &m.picker
		leftW, _ := m.pickerColumns()
		vp := m.pickerViewport()
		btop := vp.top(p.boffset, p.bcursor, len(p.visibleBranches()))
		ctop := vp.top(p.coffset, p.ccursor, len(p.commits))
		// 0-based X: columns [0, leftW) are the branch column, then " │ "
		// and the commit column starts at leftW+3.
		onLeft := msg.X < leftW

		isPress := msg.Action == tea.MouseActionPress
		switch {
		case isPress && msg.Button == tea.MouseButtonWheelUp:
			c := p.cursor()
			if *c > 0 {
				*c--
				if p.col == 0 {
					return m, p.loadCommits()
				}
			}
		case isPress && msg.Button == tea.MouseButtonWheelDown:
			c := p.cursor()
			if *c < len(p.list())-1 {
				*c++
				if p.col == 0 {
					return m, p.loadCommits()
				}
			}
		case isPress && msg.Button == tea.MouseButtonLeft:
			if onLeft {
				p.col = 0
				if idx := m.listIndexAt(msg.Y, vp, btop, len(p.visibleBranches())); idx >= 0 {
					p.bcursor = idx
					m.clickRow, m.clickCol, m.lastClick = idx, 0, time.Now().UnixMilli()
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
		}
		if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonWheelUp {
			m.scrollDiff(-3)
		}
		return m, nil
	}

	if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonWheelDown {
		m.cursor = min(m.cursor+3, max(0, len(m.rows)-1))
		return m, nil
	}
	if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonWheelUp {
		m.cursor = max(0, m.cursor-3)
		return m, nil
	}
	if msg.Action != tea.MouseActionPress || msg.Button != tea.MouseButtonLeft {
		return m, nil
	}

	vp := m.treeViewport()
	top := vp.top(m.offset, m.cursor, len(m.rows))
	row := m.listIndexAt(msg.Y, vp, top, len(m.rows))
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
