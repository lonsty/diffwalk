package ui

import (
	tea "github.com/charmbracelet/bubbletea"
)

// textInputActive reports whether a text-entry mode currently owns printable
// characters (so q must be typed, not treated as the back key).
func (m model) textInputActive() bool {
	switch m.cur {
	case pageDiff:
		return m.searchMode
	case pagePicker:
		return m.picker.searching
	case pageTree:
		return m.filterMode
	}
	return false
}

// backStep implements the unified "back one level" ladder shared by Esc and q
// on every non-input page:
//
//	help overlay          -> close help, stay on the underlying page
//	diff (search query)   -> clear the search query, stay on diff
//	diff                  -> close the diff, return to the tree
//	ref picker            -> return to the tree (search cleared before)
//	claude picker         -> return to the previous page
//	tree (filter kept)    -> clear the tree path filter, stay on tree
//	tree (from picker)    -> back to the repository list
//	tree (direct start)   -> quit
//	repository list       -> quit
//
// The return key is handled here once so pages no longer each duplicate their
// own Esc/q back branches. Modal layers above the page (editor, confirmation,
// outdated mode, header input, text inputs) consume keys before this runs.
// It reports handled=false when the key is not a back key.
func (m model) backStep(k string) (tea.Model, tea.Cmd, bool) {
	if k != "esc" && k != "q" {
		return m, nil, false
	}
	if m.showHelp {
		m.showHelp = false
		return m, nil, true
	}
	switch m.cur {
	case pageDiff:
		if m.searchMode || m.searchQuery != "" {
			m.searchMode = false
			m.searchQuery = ""
			m.searchHits = nil
			m.searchIdx = 0
			return m, nil, true
		}
		m.closeDiff()
		return m, nil, true
	case pagePicker:
		if m.picker.searching || m.picker.filter != "" {
			m.picker.searching = false
			m.picker.filter = ""
			m.picker.bcursor, m.picker.boffset = 0, 0
			return m, m.picker.loadCommits(), true
		}
		m.cur = pageTree
		return m, nil, true
	case pageClaude:
		nm, cmd := m.closeClaudePicker()
		return nm, cmd, true
	case pageTree:
		if m.filterMode || m.filter != "" {
			m.filterMode = false
			m.filter = ""
			m.rebuild()
			m.cursor, m.offset = 0, 0
			return m, nil, true
		}
		if m.fromPicker {
			nm, cmd := m.backToRepoPicker()
			return nm, cmd, true
		}
		return m, tea.Quit, true
	case pageRepo:
		return m, tea.Quit, true
	}
	return m, nil, true
}
