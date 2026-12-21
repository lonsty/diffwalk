package ui

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

const doubleClickMs = 400

// clickTracker is the shared double-click detector used by every list page,
// the outdated mode and the header quick bar. hit reports whether key repeats
// within the double-click window and resets the tracker in that case;
// otherwise it records key at now and returns false. Key spaces are separated
// by callers (list rows use the row index, the ref picker encodes row*2+col,
// the header quick bar keeps its own tracker).
type clickTracker struct {
	key int
	at  int64 // unix milliseconds; 0 = no click recorded
}

// hit records or matches a click on key at now (unix milliseconds).
func (t *clickTracker) hit(key int, now int64) bool {
	if t.at > 0 && t.key == key && now-t.at < doubleClickMs {
		t.key, t.at = 0, 0
		return true
	}
	t.key, t.at = key, now
	return false
}

// reset clears any recorded click.
func (t *clickTracker) reset() { t.key, t.at = 0, 0 }

// clickNow returns the current time in unix milliseconds for clickTracker.
func clickNow() int64 { return time.Now().UnixMilli() }

// hoverChipAt returns 1 for the source chip and 2 for the target chip when
// the pointer is on a title-bar chip, 0 otherwise. A page declares whether
// its right block is ref chips (spec.Chips).
func (m model) hoverChipAt(msg tea.MouseMsg) int {
	if m.repo == nil || msg.Y != 0 || !m.pageSpec().Chips {
		return 0
	}
	// Quick actions sit to the left of the chips on the same row; ignore
	// points that fall in the quick block.
	for _, z := range m.quickZones() {
		if msg.X >= z[0] && msg.X < z[1] {
			return 0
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

// quickButtonAt returns the key of the quick action under the pointer, 0
// when the pointer is elsewhere or off a button. Quick action buttons live in
// the header row (Y=0) and come from the current page's declaration.
func (m model) quickButtonAt(msg tea.MouseMsg) int {
	if m.repo == nil || msg.Y != 0 {
		return 0
	}
	spec := m.pageSpec()
	if spec.QuickOff || spec.Quick == nil {
		return 0
	}
	actions := spec.Quick(m)
	zones := m.quickZones()
	for i, z := range zones {
		if i >= len(actions) {
			break
		}
		if msg.X >= z[0] && msg.X < z[1] {
			return actions[i].Key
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
	if h := m.pageSpec().Hover; h != nil {
		m = h(m, msg)
	}
	return m
}

// handleHelpMouse routes mouse events on the help overlay: wheel scrolls the
// help body and a left press only blurs the help search input (keeping the
// query), never reaching the page underneath.
func (m model) handleHelpMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonWheelDown {
		m.scrollHelp(3)
	} else if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonWheelUp {
		m.scrollHelp(-3)
	} else if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonLeft {
		m.blurTextInput()
	}
	return m, nil
}

func (m model) handleMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	if msg.Action == tea.MouseActionMotion {
		// The ref picker consumes motion while a drag selection is active so
		// dragging across commit rows extends the selection.
		if m.cur == pagePicker && m.picker.dragging {
			return m.dispatchPageMouse(msg)
		}
		return m.updateHover(msg), nil
	}
	if m.showHelp {
		return m.handleHelpMouse(msg)
	}
	// A press clears any stale hover; the next motion event re-establishes it.
	m.hoverRow, m.hoverCol, m.hoverChip, m.hoverQuick = 0, 0, 0, 0
	// Any press that reaches this point is outside the quick-button block
	// (handleQuickMouse consumed those), so it blurs any header input. Header
	// zones are measured first: the input changes the quick block width and
	// with it the chip columns.
	isPress := msg.Action == tea.MouseActionPress
	chips := m.repo != nil && m.pageSpec().Chips
	var srcLo, srcHi, dstLo, dstHi int
	if isPress && chips && msg.Y == 0 {
		srcLo, srcHi, dstLo, dstHi = m.refChipZones()
	}
	if isPress {
		m.resetTransient()
	}
	// A left-click while a text input is active blurs the input (keeping the
	// query and its filtered result) and is consumed instead of reaching the
	// list row under the pointer. Wheel events still scroll the page.
	wasTextInput := isPress && msg.Button == tea.MouseButtonLeft && m.textInputActive()
	if wasTextInput {
		m.blurTextInput()
	}
	// The ref chips are on the title bar of every page that declares them, so
	// a click on them is handled before any page-specific logic.
	if chips && isPress && msg.Button == tea.MouseButtonLeft && msg.Y == 0 {
		// A commit/commits range chip reopens the picker in its own mode.
		if _, isRange := m.commitRangeLabel(); isRange {
			if msg.X >= srcLo && msg.X < srcHi {
				mode := pickerModeCommit
				if m.rangeKind == rangeKindCommits {
					mode = pickerModeCommits
				}
				return m.openPickerMode(targetSource, mode)
			}
			return m, nil
		}
		if msg.X >= srcLo && msg.X < srcHi {
			return m.openPicker(targetSource)
		}
		if msg.X >= dstLo && msg.X < dstHi {
			return m.openPicker(targetHead)
		}
		return m, nil
	}
	if wasTextInput {
		return m, nil
	}

	return m.dispatchPageMouse(msg)
}

// dispatchPageMouse routes a non-header mouse event to the current page
// declaration.
func (m model) dispatchPageMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	if handler := m.pageSpec().Mouse; handler != nil {
		nm, cmd, _ := handler(m, msg)
		return nm, cmd
	}
	return m, nil
}
