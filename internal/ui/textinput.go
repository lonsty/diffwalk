package ui

import (
	"unicode"

	tea "github.com/charmbracelet/bubbletea"
)

// textInputKind identifies which text-entry mode currently owns printable
// characters. Every input (tree path filter, diff search, ref picker branch
// search) goes through the same applyTextInput rules; the header n input is
// its own modal (modalHeader) with numeric validation.
type textInputKind int

const (
	inputNone textInputKind = iota
	inputTreeFilter
	inputDiffSearch
	inputPickerSearch
	inputRepoFilter
	inputHelpSearch
	inputClaudeFilter
)

// textInputKind returns the active text input, or inputNone. The help overlay
// owns its own search input while open, so it is checked before the page
// underneath and suppresses that page's input.
func (m model) textInputKind() textInputKind {
	if m.showHelp {
		if m.helpSearching {
			return inputHelpSearch
		}
		return inputNone
	}
	switch m.cur {
	case pageTree:
		if m.filterMode {
			return inputTreeFilter
		}
	case pageDiff:
		if m.searchMode {
			return inputDiffSearch
		}
	case pagePicker:
		if m.picker.searching {
			return inputPickerSearch
		}
	case pageRepo:
		if m.rps.filterMode {
			return inputRepoFilter
		}
	case pageClaude:
		if m.claudePage.filterMode {
			return inputClaudeFilter
		}
	}
	return inputNone
}

// textInputActive reports whether a page text input currently owns printable
// keys. q is a typed character while this holds, not the back key.
func (m model) textInputActive() bool { return m.textInputKind() != inputNone }

// blurTextInput leaves the active text input while keeping the current query
// and its filtered result (used by mouse clicks outside the input context).
func (m *model) blurTextInput() {
	switch m.textInputKind() {
	case inputTreeFilter:
		m.filterMode = false
	case inputDiffSearch:
		m.searchMode = false
	case inputPickerSearch:
		m.picker.searching = false
	case inputRepoFilter:
		m.rps.filterMode = false
	case inputHelpSearch:
		m.helpSearching = false
	case inputClaudeFilter:
		m.claudePage.filterMode = false
	}
}

// printableInputRune returns the single printable rune carried by k, if any.
func printableInputRune(k string) (rune, bool) {
	rs := []rune(k)
	if len(rs) == 1 && unicode.IsPrint(rs[0]) {
		return rs[0], true
	}
	return 0, false
}

// dropLastRune returns s without its last rune.
func dropLastRune(s string) string {
	r := []rune(s)
	if len(r) == 0 {
		return s
	}
	return string(r[:len(r)-1])
}

// applyTextInput handles one key while a page text input is active. All
// inputs share the same rules: printable Unicode runes (including each rune
// of a pasted multi-rune message) extend the query, Backspace deletes the
// last rune, Enter accepts and leaves the input keeping the query/filter, Esc
// clears the query/filter and leaves the input. Non-printable keys are
// consumed so page shortcuts never fire while typing.
func (m model) applyTextInput(k string) (tea.Model, tea.Cmd) {
	switch m.textInputKind() {
	case inputTreeFilter:
		return m.applyTreeFilterKey(k)
	case inputDiffSearch:
		return m.applyDiffSearchKey(k)
	case inputPickerSearch:
		return m.applyPickerSearchKey(k)
	case inputRepoFilter:
		return m.applyRepoFilterKey(k)
	case inputHelpSearch:
		return m.applyHelpSearchKey(k)
	case inputClaudeFilter:
		return m.applyClaudeFilterKey(k)
	}
	return m, nil
}

// applyTreeFilterKey applies a key to the tree path filter input.
func (m model) applyTreeFilterKey(k string) (tea.Model, tea.Cmd) {
	switch k {
	case "esc":
		m.clearTreeFilter()
		return m, nil
	case "enter":
		m.filterMode = false
		return m, nil
	case "backspace":
		if m.filter != "" {
			m.filter = dropLastRune(m.filter)
			m.rebuild()
		}
		return m, nil
	}
	if r, ok := printableInputRune(k); ok {
		m.filter += string(r)
		m.rebuild()
	}
	return m, nil
}

// applyDiffSearchKey applies a key to the diff search input.
func (m model) applyDiffSearchKey(k string) (tea.Model, tea.Cmd) {
	switch k {
	case "esc":
		m.searchMode = false
		m.searchQuery = ""
		m.searchHits = nil
		m.searchIdx = 0
		return m, nil
	case "enter":
		m.searchMode = false // keep the query and highlights
		return m, nil
	case "backspace":
		if m.searchQuery != "" {
			m.searchQuery = dropLastRune(m.searchQuery)
			m.refreshSearch(true)
		}
		return m, nil
	}
	if r, ok := printableInputRune(k); ok {
		m.searchQuery += string(r)
		m.refreshSearch(true)
	}
	return m, nil
}

// applyPickerSearchKey applies a key to the ref picker branch filter input.
func (m model) applyPickerSearchKey(k string) (tea.Model, tea.Cmd) {
	p := &m.picker
	switch k {
	case "esc":
		p.searching = false
		p.filter = ""
		p.bcursor, p.boffset = 0, 0
		return m, p.loadCommits(m)
	case "enter":
		// First Enter accepts the query and keeps the filtered list; the
		// next Enter selects the row under the cursor.
		p.searching = false
		return m, nil
	case "backspace":
		if p.filter != "" {
			p.filter = dropLastRune(p.filter)
			p.bcursor, p.boffset = 0, 0
			return m, p.loadCommits(m)
		}
		return m, nil
	}
	if r, ok := printableInputRune(k); ok {
		p.filter += string(r)
		p.bcursor, p.boffset = 0, 0
		return m, p.loadCommits(m)
	}
	return m, nil
}

// applyRepoFilterKey applies a key to the repository picker's filter input.
func (m model) applyRepoFilterKey(k string) (tea.Model, tea.Cmd) {
	p := &m.rps
	switch k {
	case "esc":
		m.clearRepoFilter()
		return m, nil
	case "enter":
		p.filterMode = false
		return m, nil
	case "backspace":
		if p.filter != "" {
			p.filter = dropLastRune(p.filter)
			p.refreshRows()
		}
		return m, nil
	}
	if r, ok := printableInputRune(k); ok {
		p.filter += string(r)
		p.refreshRows()
	}
	return m, nil
}

// applyHelpSearchKey applies a key to the help overlay's keymap search input.
// Esc clears the query and leaves the input without closing help.
func (m model) applyHelpSearchKey(k string) (tea.Model, tea.Cmd) {
	switch k {
	case "esc":
		m.helpSearching = false
		m.helpQuery = ""
		m.helpOff = 0
		return m, nil
	case "enter":
		m.helpSearching = false
		return m, nil
	case "backspace":
		if m.helpQuery != "" {
			m.helpQuery = dropLastRune(m.helpQuery)
			m.helpOff = 0
		}
		return m, nil
	}
	if r, ok := printableInputRune(k); ok {
		m.helpQuery += string(r)
		m.helpOff = 0
	}
	return m, nil
}

// applyClaudeFilterKey applies a key to the Claude session picker's filter
// input. Esc clears the query and leaves the input without leaving the page;
// Enter keeps the query and closes the input.
func (m model) applyClaudeFilterKey(k string) (tea.Model, tea.Cmd) {
	clampCursor := func() {
		s := &m.claudePage
		s.cursor = clamp(s.cursor, 0, max(0, len(m.claudeVisibleSessions())-1))
		s.offset = 0
	}
	switch k {
	case "esc":
		m.clearClaudeFilter()
		return m, nil
	case "enter":
		m.claudePage.filterMode = false
		return m, nil
	case "backspace":
		if m.claudePage.filter != "" {
			m.claudePage.filter = dropLastRune(m.claudePage.filter)
			clampCursor()
		}
		return m, nil
	}
	if r, ok := printableInputRune(k); ok {
		m.claudePage.filter += string(r)
		clampCursor()
	}
	return m, nil
}
