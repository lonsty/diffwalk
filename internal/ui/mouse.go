package ui

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

const doubleClickMs = 400

func (m model) handleMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	// The ref chips are on every page's title bar, so a click on them is
	// handled before any page-specific logic.
	if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonLeft && msg.Y == 0 {
		lo, hi, dlo, dhi := m.refChipZones()
		if msg.X >= lo && msg.X < hi {
			m.picker = newPicker(m, targetSource)
			m.showHelp = false
			m.cur = pagePicker
			return m, nil
		}
		if msg.X >= dlo && msg.X < dhi {
			m.picker = newPicker(m, targetHead)
			m.showHelp = false
			m.cur = pagePicker
			return m, nil
		}
		return m, nil
	}

	switch m.cur {
	case pagePicker:
		p := &m.picker
		leftW, _ := m.pickerColumns()
		// Screen rows: 1 title, 2 rule, 3 column header, 4 first data row.
		// SGR Y is 1-based, so the first data row maps to index 0 at Y-4,
		// which after the -1 in the click handler means subtract 3 here.
		row := msg.Y - 3
		onLeft := msg.X-1 < leftW

		isPress := msg.Action == tea.MouseActionPress
		switch {
		case isPress && msg.Button == tea.MouseButtonWheelUp:
			c := p.cursor()
			if *c > 0 {
				*c--
				if p.col == 0 {
					p.loadCommits()
				}
			}
		case isPress && msg.Button == tea.MouseButtonWheelDown:
			c := p.cursor()
			if *c < len(p.list())-1 {
				*c++
				if p.col == 0 {
					p.loadCommits()
				}
			}
		case isPress && msg.Button == tea.MouseButtonLeft:
			if row < 0 {
				return m, nil
			}
			if onLeft {
				p.col = 0
				if idx := p.boffset + row; idx < len(p.visibleBranches()) {
					p.bcursor = idx
					p.loadCommits()
					m.clickRow, m.clickCol, m.lastClick = idx, 0, time.Now().UnixMilli()
				}
			} else {
				p.col = 1
				if idx := p.coffset + row; idx < len(p.commits) {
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

	// Y offsets: title(1) + rule(1) + project root(1)
	row := m.offset + msg.Y - 3
	if row < 0 || row >= len(m.rows) {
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
