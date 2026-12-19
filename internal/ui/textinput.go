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
)

// textInputKind returns the active page text input, or inputNone.
func (m model) textInputKind() textInputKind {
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
	}
	return m, nil
}

// applyTreeFilterKey applies a key to the tree path filter input.
func (m model) applyTreeFilterKey(k string) (tea.Model, tea.Cmd) {
	switch k {
	case "esc":
		m.filterMode = false
		m.filter = ""
		m.rebuild()
		m.cursor, m.offset = 0, 0
		return m, nil
	case "enter":
		m.filterMode = false
		return m, nil
	case "backspace":
		if m.filter != "" {
			m.filter = dropLastRune(m.filter)
			m.rebuild()
			m.cursor, m.offset = 0, 0
		}
		return m, nil
	}
	if r, ok := printableInputRune(k); ok {
		m.filter += string(r)
		m.rebuild()
		m.cursor, m.offset = 0, 0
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
		return m, p.loadCommits()
	case "enter":
		// First Enter accepts the query and keeps the filtered list; the
		// next Enter selects the row under the cursor.
		p.searching = false
		return m, nil
	case "backspace":
		if p.filter != "" {
			p.filter = dropLastRune(p.filter)
			p.bcursor, p.boffset = 0, 0
			return m, p.loadCommits()
		}
		return m, nil
	}
	if r, ok := printableInputRune(k); ok {
		p.filter += string(r)
		p.bcursor, p.boffset = 0, 0
		return m, p.loadCommits()
	}
	return m, nil
}
