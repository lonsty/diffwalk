package ui

// viewport is the shared window over a list of rows: which row index is at the
// top of a pane, how many rows fit, and how a screen row maps back to a list
// index. Rendering and mouse handling both use it, so the two can never
// disagree about where a row is drawn.
//
// A page describes its body as a fixed number of header lines ("prefix") plus
// the list rows. Screen coordinates follow bubbletea's 0-based MouseMsg.Y,
// where the frame contributes its own fixed header lines:
//
//	Y=0 header, Y=1 rule, Y=2.. body line 0.., last-1 rule, last footer
type viewport struct {
	height int // body rows available for everything inside the frame
	prefix int // body lines drawn above the first list row
}

// listRows is how many list rows fit below the prefix.
func (v viewport) listRows() int {
	n := v.height - v.prefix
	if n < 1 {
		n = 1
	}
	return n
}

// halfRows is the half-page step for keyboard paging: half the visible list
// rows, at least one.
func (v viewport) halfRows() int {
	return max(1, v.listRows()/2)
}

// clamp keeps a scroll offset inside the list: the window never scrolls past
// the end and a small list pins at 0. It does not move the offset to follow a
// cursor; rendering and mouse hit-testing use it directly, so a wheel scroll
// can move the viewport while the selected row stays put.
func (v viewport) clamp(offset, total int) int {
	rows := v.listRows()
	maxTop := total - rows
	if maxTop < 0 {
		maxTop = 0
	}
	if offset < 0 {
		return 0
	}
	if offset > maxTop {
		return maxTop
	}
	return offset
}

// scroll returns offset moved by delta rows, clamped to the list. It changes
// only the viewport; no cursor is moved.
func (v viewport) scroll(offset, total, delta int) int {
	return v.clamp(offset+delta, total)
}

// top returns the first visible list index for cursor, clamped so the list
// never scrolls past its end and a small list pins at 0. Keyboard navigation
// uses it to keep the cursor in view; plain scrolling uses scroll/clamp.
func (v viewport) top(offset, cursor, total int) int {
	rows := v.listRows()
	if total <= rows {
		return 0
	}
	start := v.clamp(offset, total)
	if cursor < start {
		start = cursor
	}
	if cursor >= start+rows {
		start = cursor - rows + 1
	}
	return v.clamp(start, total)
}

// bodyLineAt converts a bubbletea MouseMsg.Y to a body line index, or -1 when
// the click is outside the body. The frame has two header rows (header, rule).
func (m model) bodyLineAt(y int) int {
	line := y - 2
	if line < 0 || line >= m.bodyHeight() {
		return -1
	}
	return line
}

// listIndexAt maps a mouse Y to a list index for a pane with the given
// prefix lines and current top row. It returns -1 outside the list rows.
func (m model) listIndexAt(y int, v viewport, top, total int) int {
	line := m.bodyLineAt(y)
	if line < 0 {
		return -1
	}
	idx := top + line - v.prefix
	if idx < 0 || idx >= total {
		return -1
	}
	return idx
}
