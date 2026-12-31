package ui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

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
//	repository list (filter kept) -> clear the repo filter, stay on repos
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
		m.helpSearching = false
		m.helpQuery = ""
		return m, nil, true
	}
	switch m.cur {
	case pageDiff:
		if m.searchMode || strings.TrimSpace(m.searchQuery) != "" {
			m.clearDiffSearch()
			return m, nil, true
		}
		m.closeDiff()
		return m, nil, true
	case pagePicker:
		if m.picker.searching || m.picker.filter != "" {
			m.picker.searching = false
			m.picker.filter = ""
			m.picker.bcursor, m.picker.boffset = 0, 0
			return m, m.picker.loadCommits(m), true
		}
		m.cur = pageTree
		return m, nil, true
	case pageClaude:
		if m.claudePage.filterMode || m.claudePage.filter != "" {
			m.clearClaudeFilter()
			return m, nil, true
		}
		nm, cmd := m.closeClaudePicker()
		return nm, cmd, true
	case pageComments:
		if m.commentsPage.filterMode || m.commentFilterActive() {
			m.clearCommentsFilter()
			return m, nil, true
		}
		if m.commentsStateFiltered() {
			m.clearCommentsStateFilter()
			return m, nil, true
		}
		m.closeCommentsOverview()
		return m, nil, true
	case pageTree:
		if m.filterMode || treeFilterActive(m) {
			m.clearTreeFilter()
			return m, nil, true
		}
		if m.fromPicker {
			nm, cmd := m.backToRepoPicker()
			return nm, cmd, true
		}
		return m, tea.Quit, true
	case pageRepo:
		if m.rps.filterMode || m.rps.filter != "" {
			m.clearRepoFilter()
			return m, nil, true
		}
		return m, tea.Quit, true
	}
	return m, nil, true
}
