package ui

import (
	"strconv"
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
	inputDiffJump
	inputCommentsFilter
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
		if m.jumpOpen {
			return inputDiffJump
		}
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
	case pageComments:
		if m.commentsPage.filterMode {
			return inputCommentsFilter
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
	case inputDiffJump:
		m.jumpOpen = false
		m.jumpInput = ""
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
	case inputCommentsFilter:
		m.commentsPage.filterMode = false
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

// lineInput is one single-line text field: the typed text plus a rune-indexed
// cursor. Every page text input (tree path filter, diff search, ref picker
// branch search, repository filter, Claude session filter, help keymap
// search) edits its query through the same rules: printable runes insert at
// the cursor, arrows/Home/End move, Backspace/Delete/Ctrl+D/W/U delete.
type lineInput struct {
	text   string
	cursor int // rune index in [0, runeLen(text)]
}

func (l lineInput) runes() []rune { return []rune(l.text) }

func (l lineInput) runeLen() int { return len([]rune(l.text)) }

// set replaces the text and leaves the cursor at the end.
func (l *lineInput) set(s string) {
	l.text = s
	l.cursor = l.runeLen()
}

func (l *lineInput) clear() {
	l.text = ""
	l.cursor = 0
}

// clamp keeps the cursor inside the current text.
func (l *lineInput) clamp() {
	n := l.runeLen()
	if l.cursor < 0 {
		l.cursor = 0
	} else if l.cursor > n {
		l.cursor = n
	}
}

// insertRunes inserts rs at the cursor and advances the cursor past it.
func (l *lineInput) insertRunes(rs []rune) bool {
	if len(rs) == 0 {
		return false
	}
	l.clamp()
	cur := l.runes()
	out := make([]rune, 0, len(cur)+len(rs))
	out = append(out, cur[:l.cursor]...)
	out = append(out, rs...)
	out = append(out, cur[l.cursor:]...)
	l.text = string(out)
	l.cursor += len(rs)
	return true
}

// backspace removes the rune before the cursor. It reports whether the text
// changed.
func (l *lineInput) backspace() bool {
	l.clamp()
	if l.cursor == 0 {
		return false
	}
	cur := l.runes()
	cur = append(cur[:l.cursor-1], cur[l.cursor:]...)
	l.text = string(cur)
	l.cursor--
	return true
}

// deleteForward removes the rune at the cursor.
func (l *lineInput) deleteForward() bool {
	l.clamp()
	cur := l.runes()
	if l.cursor >= len(cur) {
		return false
	}
	cur = append(cur[:l.cursor], cur[l.cursor+1:]...)
	l.text = string(cur)
	return true
}

// moveLeft/moveRight move the cursor one rune, returning whether it moved.
func (l *lineInput) moveLeft() bool {
	if l.cursor <= 0 {
		return false
	}
	l.cursor--
	return true
}

func (l *lineInput) moveRight() bool {
	if l.cursor >= l.runeLen() {
		return false
	}
	l.cursor++
	return true
}

func (l *lineInput) moveHome() bool {
	if l.cursor == 0 {
		return false
	}
	l.cursor = 0
	return true
}

func (l *lineInput) moveEnd() bool {
	n := l.runeLen()
	if l.cursor == n {
		return false
	}
	l.cursor = n
	return true
}

// linePrevWord returns the start of the previous word before cursor in rs.
func linePrevWord(rs []rune, cursor int) int {
	i := clamp(cursor, 0, len(rs))
	for i > 0 && !isWordRune(rs[i-1]) {
		i--
	}
	for i > 0 && isWordRune(rs[i-1]) {
		i--
	}
	return i
}

// lineNextWord returns the end of the next word after cursor in rs.
func lineNextWord(rs []rune, cursor int) int {
	i := clamp(cursor, 0, len(rs))
	for i < len(rs) && !isWordRune(rs[i]) {
		i++
	}
	for i < len(rs) && isWordRune(rs[i]) {
		i++
	}
	return i
}

func (l *lineInput) moveWordLeft() bool {
	rs := l.runes()
	l.clamp()
	i := linePrevWord(rs, l.cursor)
	if i == l.cursor {
		return false
	}
	l.cursor = i
	return true
}

func (l *lineInput) moveWordRight() bool {
	rs := l.runes()
	l.clamp()
	i := lineNextWord(rs, l.cursor)
	if i == l.cursor {
		return false
	}
	l.cursor = i
	return true
}

// deleteWordBackward deletes from the start of the previous word to the
// cursor.
func (l *lineInput) deleteWordBackward() bool {
	rs := l.runes()
	l.clamp()
	i := linePrevWord(rs, l.cursor)
	if i == l.cursor {
		return false
	}
	out := append(rs[:i], rs[l.cursor:]...)
	l.text = string(out)
	l.cursor = i
	return true
}

// deleteToStart deletes from the line start to the cursor.
func (l *lineInput) deleteToStart() bool {
	rs := l.runes()
	l.clamp()
	if l.cursor == 0 {
		return false
	}
	out := append([]rune(nil), rs[l.cursor:]...)
	l.text = string(out)
	l.cursor = 0
	return true
}

// deleteWordForward deletes from the cursor to the end of the next word.
func (l *lineInput) deleteWordForward() bool {
	rs := l.runes()
	l.clamp()
	i := lineNextWord(rs, l.cursor)
	if i == l.cursor {
		return false
	}
	out := append(rs[:l.cursor], rs[i:]...)
	l.text = string(out)
	return true
}

// editLineInput applies the shared in-line editing keys to l. It returns
// handled=true when k is an editing key; textChanged reports whether the text
// itself changed (cursor-only movement returns handled=true, textChanged=false
// so callers do not re-filter or reload on a mere move).
func (l *lineInput) editLineInput(k string) (handled, changed bool) {
	switch k {
	case "left", "ctrl+b":
		l.moveLeft()
		return true, false
	case "right", "ctrl+f":
		l.moveRight()
		return true, false
	case "home", "ctrl+a":
		l.moveHome()
		return true, false
	case "end", "ctrl+e":
		l.moveEnd()
		return true, false
	case "ctrl+left", "alt+b", "alt+left":
		l.moveWordLeft()
		return true, false
	case "ctrl+right", "alt+f", "alt+right":
		l.moveWordRight()
		return true, false
	case "ctrl+home":
		l.moveHome()
		return true, false
	case "ctrl+end":
		l.moveEnd()
		return true, false
	case "backspace", "ctrl+h":
		return true, l.backspace()
	case "delete", "ctrl+d":
		return true, l.deleteForward()
	case "ctrl+w", "alt+backspace":
		return true, l.deleteWordBackward()
	case "alt+delete":
		return true, l.deleteWordForward()
	case "ctrl+u":
		return true, l.deleteToStart()
	}
	return false, false
}

// applyTextInput handles one key while a page text input is active. All
// inputs share the same rules: printable Unicode runes (including each rune
// of a pasted multi-rune message) insert at the cursor, the shared editing
// keys (arrows, Home/End, Ctrl+A/E/B/F/W/U, Alt+B/F, Delete, Ctrl+D) edit
// the text in place, Enter accepts and leaves the input keeping the
// query/filter, Esc clears the query/filter and leaves the input.
// Non-printable keys are consumed so page shortcuts never fire while typing.
func (m model) applyTextInput(k string) (tea.Model, tea.Cmd) {
	kind := m.textInputKind()
	// Up/Down browse committed queries for every query/filter input (the
	// line-number jump keeps no history and keeps its own key handling).
	// Without any committed query yet the key falls through to the page
	// handler (which consumes it like before).
	if kind != inputDiffJump && (k == "up" || k == "down") {
		if h := m.historyFor(kind); len(h.entries) > 0 {
			li := m.activeLineInput()
			var next string
			var changed bool
			if k == "up" {
				next, changed = h.up(li.text)
			} else {
				next, changed = h.down(li.text)
			}
			if changed {
				li.set(next)
				cmd := m.setPageLineInput(li, true)
				return m, cmd
			}
			return m, nil
		}
	}
	// Enter commits a non-blank query to the input's history before the page
	// handles it (Esc clears the query but leaves the history alone).
	if k == "enter" && kind != inputDiffJump {
		if h := m.historyFor(kind); h != nil {
			before := len(h.entries)
			last := ""
			if before > 0 {
				last = h.entries[before-1]
			}
			q := m.activeLineInput().text
			h.push(q)
			// Only write the file when the committed query actually changed
			// the history (a blank query or an adjacent repeat is a no-op).
			if q != "" && (before == 0 || last != q) {
				m.persistHistory()
			}
		}
	}
	switch kind {
	case inputTreeFilter:
		return m.applyTreeFilterKey(k)
	case inputDiffJump:
		return m.applyDiffJumpKey(k)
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
	case inputCommentsFilter:
		return m.applyCommentsFilterKey(k)
	}
	return m, nil
}

// pageLineInput returns the active page's text input state for the six
// query fields (text + cursor), or a zero value when none is active.
func (m model) activeLineInput() lineInput {
	switch m.textInputKind() {
	case inputTreeFilter:
		return lineInput{text: m.filter, cursor: m.filterCursor}
	case inputDiffSearch:
		return lineInput{text: m.searchQuery, cursor: m.searchCursor}
	case inputPickerSearch:
		return lineInput{text: m.picker.filter, cursor: m.picker.filterCursor}
	case inputRepoFilter:
		return lineInput{text: m.rps.filter, cursor: m.rps.filterCursor}
	case inputHelpSearch:
		return lineInput{text: m.helpQuery, cursor: m.helpCursor}
	case inputClaudeFilter:
		return lineInput{text: m.claudePage.filter, cursor: m.claudePage.filterCursor}
	case inputCommentsFilter:
		return lineInput{text: m.commentsPage.filter, cursor: m.commentsPage.filterCursor}
	}
	return lineInput{}
}

// setPageLineInput writes a lineInput back to its page's state and refreshes
// whatever the page derives from the query. changed carries whether the text
// or the cursor moved; callers only refresh when the text changed.
func (m *model) setPageLineInput(l lineInput, textChanged bool) tea.Cmd {
	switch m.textInputKind() {
	case inputTreeFilter:
		m.filter, m.filterCursor = l.text, l.cursor
		if textChanged {
			m.rebuild()
		}
	case inputDiffSearch:
		m.searchQuery, m.searchCursor = l.text, l.cursor
		if textChanged {
			return m.refreshSearch(true)
		}
	case inputPickerSearch:
		p := &m.picker
		had := p.filter
		p.filter, p.filterCursor = l.text, l.cursor
		if had != l.text {
			p.bcursor, p.boffset = 0, 0
			return p.loadCommits(*m)
		}
	case inputRepoFilter:
		p := &m.rps
		p.filter, p.filterCursor = l.text, l.cursor
		if textChanged {
			p.refreshRows()
		}
	case inputHelpSearch:
		m.helpQuery, m.helpCursor = l.text, l.cursor
		if textChanged {
			m.helpOff = 0
		}
	case inputClaudeFilter:
		s := &m.claudePage
		s.filter, s.filterCursor = l.text, l.cursor
		if textChanged {
			s.cursor = clamp(s.cursor, 0, max(0, len(m.claudeVisibleSessions())-1))
			s.offset = 0
		}
	case inputCommentsFilter:
		s := &m.commentsPage
		s.filter, s.filterCursor = l.text, l.cursor
		if textChanged {
			s.cursor = clamp(s.cursor, 0, max(0, len(m.commentsVisibleCached())-1))
			s.offset = 0
		}
	}
	return nil
}

// applyLineEditKey applies the shared in-line editing keys to the active text
// input. It returns handled=true when the key was an editing key (consumed,
// page shortcuts never see it), the updated model and any refresh command.
func (m model) applyLineEditKey(k string) (tea.Model, tea.Cmd, bool) {
	li := m.activeLineInput()
	handled, changed := li.editLineInput(k)
	if !handled {
		return m, nil, false
	}
	cmd := m.setPageLineInput(li, changed)
	return m, cmd, true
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
	}
	if nm, cmd, ok := m.applyLineEditKey(k); ok {
		return nm, cmd
	}
	if r, ok := printableInputRune(k); ok {
		li := m.activeLineInput()
		li.insertRunes([]rune{r})
		cmd := m.setPageLineInput(li, true)
		return m, cmd
	}
	return m, nil
}

// applyDiffSearchKey applies a key to the diff search input.
func (m model) applyDiffSearchKey(k string) (tea.Model, tea.Cmd) {
	switch k {
	case "esc":
		// Clearing the query keeps the cached whole-file lines for this
		// file; only leaving/reloading the diff invalidates them.
		m.resetDiffSearch()
		return m, nil
	case "enter":
		m.searchMode = false // keep the query and highlights
		if m.searchFallbackAvailable() {
			// No match in the shown hunk view but the head-side whole file
			// has matches: switch to the whole-file view and reload so the
			// kept query lands on its first match.
			return m, m.performSearchFallback()
		}
		if m.fileSearchPending && m.fileSearchFallbackEligible() {
			// The whole-file read is still in flight: remember the Enter so
			// the fallback switches as soon as the read lands with matches.
			m.fallbackOnReady = true
		}
		return m, nil
	}
	if nm, cmd, ok := m.applyLineEditKey(k); ok {
		return nm, cmd
	}
	if r, ok := printableInputRune(k); ok {
		li := m.activeLineInput()
		li.insertRunes([]rune{r})
		cmd := m.setPageLineInput(li, true)
		return m, cmd
	}
	return m, nil
}

// applyDiffJumpKey applies a key to the diff page's line-number jump input:
// digits build the number, Enter jumps, Esc cancels, Backspace deletes the
// last digit; other keys are consumed without editing or firing page
// shortcuts.
func (m model) applyDiffJumpKey(k string) (tea.Model, tea.Cmd) {
	switch k {
	case "esc":
		m.jumpOpen = false
		m.jumpInput = ""
		return m, nil
	case "enter":
		raw := m.jumpInput
		m.jumpOpen = false
		m.jumpInput = ""
		if raw == "" {
			return m, nil
		}
		n, err := strconv.Atoi(raw)
		if err != nil || n <= 0 {
			m.setNotice("line " + raw + " is not in this diff")
			return m, nil
		}
		m.jumpToLine(n)
		return m, nil
	case "backspace", "ctrl+h":
		if m.jumpInput != "" {
			m.jumpInput = m.jumpInput[:len(m.jumpInput)-1]
		}
		return m, nil
	case "ctrl+u", "ctrl+w", "alt+backspace":
		m.jumpInput = ""
		return m, nil
	case "delete", "ctrl+d":
		// The cursor sits at the end while typing digits, so forward delete is
		// a no-op that is still consumed as an input editing key.
		return m, nil
	}
	if r, ok := printableInputRune(k); ok && r >= '0' && r <= '9' {
		if len(m.jumpInput) < 6 {
			m.jumpInput += string(r)
		}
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
		p.filterCursor = 0
		p.bcursor, p.boffset = 0, 0
		return m, p.loadCommits(m)
	case "enter":
		// First Enter accepts the query and keeps the filtered list; the
		// next Enter selects the row under the cursor.
		p.searching = false
		return m, nil
	}
	if nm, cmd, ok := m.applyLineEditKey(k); ok {
		return nm, cmd
	}
	if r, ok := printableInputRune(k); ok {
		li := m.activeLineInput()
		li.insertRunes([]rune{r})
		cmd := m.setPageLineInput(li, true)
		return m, cmd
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
	}
	if nm, cmd, ok := m.applyLineEditKey(k); ok {
		return nm, cmd
	}
	if r, ok := printableInputRune(k); ok {
		li := m.activeLineInput()
		li.insertRunes([]rune{r})
		cmd := m.setPageLineInput(li, true)
		return m, cmd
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
		m.helpCursor = 0
		m.helpOff = 0
		return m, nil
	case "enter":
		m.helpSearching = false
		return m, nil
	}
	if nm, cmd, ok := m.applyLineEditKey(k); ok {
		return nm, cmd
	}
	if r, ok := printableInputRune(k); ok {
		li := m.activeLineInput()
		li.insertRunes([]rune{r})
		cmd := m.setPageLineInput(li, true)
		return m, cmd
	}
	return m, nil
}

// applyClaudeFilterKey applies a key to the Claude session picker's filter
// input. Esc clears the query and leaves the input without leaving the page;
// Enter keeps the query and closes the input.
func (m model) applyClaudeFilterKey(k string) (tea.Model, tea.Cmd) {
	switch k {
	case "esc":
		m.clearClaudeFilter()
		return m, nil
	case "enter":
		m.claudePage.filterMode = false
		return m, nil
	}
	if nm, cmd, ok := m.applyLineEditKey(k); ok {
		return nm, cmd
	}
	if r, ok := printableInputRune(k); ok {
		li := m.activeLineInput()
		li.insertRunes([]rune{r})
		cmd := m.setPageLineInput(li, true)
		return m, cmd
	}
	return m, nil
}
