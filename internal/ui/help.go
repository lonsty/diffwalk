package ui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// helpLines is the keymap, one section per page, filtered by the help search
// query (all lines when the query is empty). It deliberately leaves out the
// moves every terminal user already tries (arrows, esc, q); the point is to
// name the keys that would not be guessed.
func (m model) helpLines() []string {
	q := strings.TrimSpace(m.helpQuery)
	raw := m.helpQuery
	// helpLines has a value receiver (model is copied everywhere), so the
	// cache is keyed on a shared pointer initialized in New/NewRepoPicker.
	// Models built directly in tests without the pointer compute uncached.
	if m.helpCache == nil {
		lines, _ := m.computeHelpLinesDisplay(q, raw)
		return lines
	}
	c := m.helpCache
	if c.valid && c.query == q && c.width == m.width && c.theme == m.theme {
		return c.lines
	}
	lines, noMatch := m.computeHelpLinesDisplay(q, raw)
	c.valid = true
	c.query = q
	c.width = m.width
	c.theme = m.theme
	c.lines = append(c.lines[:0], lines...)
	c.noMatch = noMatch
	return c.lines
}

// computeHelpLines builds the filtered help body for query q and reports
// whether it is the no-match explanation.
func (m model) computeHelpLines(q string) (lines []string, noMatch bool) {
	return m.computeHelpLinesDisplay(q, q)
}

// computeHelpLinesDisplay is computeHelpLines with the raw (untrimmed) query
// echoed in the no-match explanation: matching uses q, display uses raw.
func (m model) computeHelpLinesDisplay(q, raw string) (lines []string, noMatch bool) {
	if q == "" {
		body := joinHelpBlocks(m.helpKeymapLinesFor(""), m.repoStatusLegend())
		if len(body) == 0 {
			return body, false
		}
		guide := m.helpSectionGuideLines()
		return append(append(guide, ""), body...), false
	}
	lines = m.helpKeymapLinesFor(q)
	legend := m.repoStatusLegendFor(q)
	if len(lines) == 0 && len(legend) == 0 {
		return m.helpNoMatchLines(raw), true
	}
	return joinHelpBlocks(lines, legend), false
}

// helpSectionGuideLines renders the section index shown at the top of the
// unfiltered help overlay (k9s/less style): every section name (short labels)
// joined with a middle dot, wrapped to the terminal width so no section is
// ever clipped, with continuation rows indented under the "sections: "
// prefix. Every wrap keeps the " · " separator so rows read as one list.
func (m model) helpSectionGuideLines() []string {
	short := map[string]string{
		secNav: "navigation", secTree: "tree", secRepo: "repo", secPicker: "refs",
		secDiff: "diff", secEditor: "editor", secComments: "comments", secClaude: "claude",
		secHelp: "help", secMouse: "mouse", secRepoStat: "status",
	}
	names := make([]string, 0, len(helpSections)+1)
	for _, sec := range helpSections {
		names = append(names, short[sec])
	}
	names = append(names, short[secRepoStat])
	width := max(1, m.width)
	lead := " "
	if width <= vw(lead) {
		// No room for the leading column: render bare rows clipped to width.
		out := []string{trimWidth(fg(m.theme.Dim, "sections:"), width)}
		for _, ln := range wrapGuideNames(names, width) {
			out = append(out, trimWidth(fg(m.theme.Body, ln), width))
		}
		return out
	}
	prefix := "sections: "
	indent := lead + strings.Repeat(" ", len(prefix))
	avail := width - vw(lead) - vw(prefix)
	maxName := 0
	for _, n := range names {
		if vw(n) > maxName {
			maxName = vw(n)
		}
	}
	if avail < 1 || avail < maxName {
		// Too narrow to share a row with the prefix: put "sections:" on its
		// own line (hard-wrapped if needed) and wrap the names over the full
		// terminal width, so no name is split unless it alone exceeds width.
		out := hardWrapText(lead, "sections:", width, fg(m.theme.Dim, "sections:"))
		bodyW := width - vw(lead)
		if bodyW < 1 {
			return out
		}
		for _, ln := range wrapGuideNames(names, bodyW) {
			out = append(out, trimWidth(lead+fg(m.theme.Body, ln), width))
		}
		return out
	}
	rows := wrapGuideNames(names, avail)
	out := make([]string, 0, len(rows))
	for i, ln := range rows {
		line := indent + fg(m.theme.Body, ln)
		if i == 0 {
			line = lead + fg(m.theme.Dim, prefix) + fg(m.theme.Body, ln)
		}
		out = append(out, trimWidth(line, width))
	}
	return out
}

// hardWrapText wraps a plain label (label is the visible text, styled is its
// styled form) over rows of at most width columns, prefixing every row with
// lead. It splits rune by rune only when the label itself exceeds the width.
func hardWrapText(lead, label string, width int, styled string) []string {
	if vw(lead)+vw(label) <= width {
		return []string{trimWidth(lead+styled, width)}
	}
	rs := []rune(label)
	avail := max(1, width-vw(lead))
	var out []string
	for len(rs) > 0 {
		n := 0
		w := 0
		for n < len(rs) && w+vw(string(rs[n])) <= avail {
			w += vw(string(rs[n]))
			n++
		}
		if n == 0 {
			n = 1
		}
		out = append(out, trimWidth(lead+string(rs[:n]), width))
		rs = rs[n:]
	}
	return out
}

// wrapGuideNames packs the section names into lines of at most width columns,
// keeping the " · " separator between names intact by breaking before a name
// that would overflow: a row that is followed by another row ends with " ·"
// (or starts the next row with "· ") so the list stays visibly joined. A
// single name wider than width gets its own hard-wrapped rows, never merged
// with the following name.
func wrapGuideNames(names []string, width int) []string {
	if width < 1 {
		width = 1
	}
	var rows []string
	cur := ""
	flush := func(next bool) {
		if cur == "" {
			return
		}
		if next && vw(cur)+2 <= width {
			rows = append(rows, cur+" ·")
		} else {
			rows = append(rows, cur)
		}
		cur = ""
	}
	for i, name := range names {
		hasNext := i < len(names)-1
		add := name
		if cur != "" {
			add = " · " + name
		}
		if vw(cur)+vw(add) <= width {
			cur += add
			continue
		}
		if cur != "" {
			flush(hasNext)
		}
		if vw(name) <= width {
			cur = name
			continue
		}
		// A single name wider than the row: hard-wrap it rune by rune and
		// emit its fragments as their own rows, never merging with the next
		// name.
		rs := []rune(name)
		for len(rs) > 0 {
			n := 0
			w := 0
			for n < len(rs) && w+vw(string(rs[n])) <= width {
				w += vw(string(rs[n]))
				n++
			}
			if n == 0 {
				n = 1
			}
			if n < len(rs) {
				rows = append(rows, string(rs[:n]))
			} else {
				cur = string(rs[:n])
			}
			rs = rs[n:]
		}
	}
	flush(false)
	return rows
}

// helpSectionOffsets returns the line index of each section header in the
// current help lines (nil when no headers exist), used by tab/shift+tab jumps.
func (m model) helpSectionOffsets() []int {
	var offs []int
	for i, ln := range m.helpLines() {
		if strings.HasPrefix(stripANSI(ln), " ▸ ") {
			offs = append(offs, i)
		}
	}
	return offs
}

// jumpHelpSection scrolls the viewport so the next (dir > 0) or previous
// (dir < 0) section header becomes the first visible line, wrapping around at
// the ends. Headers past the maximum scroll offset are clamped to it, so the
// last reachable target is the bottom of the help; a step that would not move
// the viewport advances to the following header instead of sticking.
func (m *model) jumpHelpSection(dir int) {
	offs := m.helpSectionOffsets()
	if len(offs) == 0 {
		return
	}
	maxOff := max(0, len(m.helpLines())-m.bodyHeight())
	cur := clamp(m.helpOff, 0, maxOff)
	targets := make([]int, len(offs))
	for i, off := range offs {
		targets[i] = min(off, maxOff)
	}
	n := len(targets)
	// Find the first target strictly after (forward) or before (backward)
	// the current offset; the bottom-clamped duplicates are skipped because
	// they equal cur. When none is strictly beyond, wrap to the first header.
	next := -1
	if dir > 0 {
		for i, t := range targets {
			if t > cur {
				next = i
				break
			}
		}
		if next < 0 {
			next = 0
		}
	} else {
		for i := n - 1; i >= 0; i-- {
			if targets[i] < cur {
				next = i
				break
			}
		}
		if next < 0 {
			// Wrap to the bottom of the help (the last reachable target).
			next = n - 1
		}
	}
	if targets[next] != cur {
		m.helpOff = targets[next]
	}
}

// joinHelpBlocks joins the keymap block and the repo status legend with an
// empty line when both are non-empty.
func joinHelpBlocks(keymapLines, legend []string) []string {
	if len(keymapLines) == 0 {
		return legend
	}
	if len(legend) == 0 {
		return keymapLines
	}
	out := make([]string, 0, len(keymapLines)+1+len(legend))
	out = append(out, keymapLines...)
	out = append(out, "")
	out = append(out, legend...)
	return out
}

// helpNoMatchLines is the explanation shown when a help search matches no
// keymap entry or repo-status legend row. Its lines have no leading indent so
// viewHelp can centre the block in the body like every other empty state.
func (m model) helpNoMatchLines(q string) []string {
	wrapWidth := max(1, m.width-1)
	head := "no keys match \"" + q + "\""
	wrap := func(text string) []string {
		return wrapTextLines(text, wrapWidth)
	}
	headLines := wrap(head)
	out := make([]string, 0, len(headLines)+4)
	for _, wl := range headLines {
		out = append(out, bold(fg(m.theme.Accent, wl)))
	}
	for _, wl := range wrap("help search is case-insensitive; space-separated terms must all match, !term excludes") {
		out = append(out, fg(m.theme.Dim, wl))
	}
	for _, ln := range m.emptyStateWrappedActions("esc clear search · / edit search", wrapWidth) {
		out = append(out, ln)
	}
	return out
}

// repoStatusLegend explains the status markers on repository rows.
func (m model) repoStatusLegend() []string { return m.repoStatusLegendFor("") }

// repoStatusRows explains the status markers on repository rows.
var repoStatusRows = [][2]string{
	{"+ n", "staged changes"},
	{"! n", "unstaged changes"},
	{"? n", "untracked files"},
	{"⇡ n", "commits ahead of upstream"},
	{"⇣ n", "commits behind upstream"},
	{"@h", "detached HEAD"},
	{"(no commits)", "repository has no commits yet"},
	{"A ? M D R", "change status: added, untracked (?), modified, deleted, renamed"},
}

// repoStatusLegendFor renders the repo status legend, keeping only rows that
// match query when it is non-empty.
func (m model) repoStatusLegendFor(query string) []string {
	q := strings.TrimSpace(query)
	terms := queryTerms(q)
	out := make([]string, 0, len(repoStatusRows)+1)
	for _, r := range repoStatusRows {
		if len(terms) > 0 && !helpMatchTerms(terms, r[0], r[1]) {
			continue
		}
		out = append(out, m.helpEntryRowsQuery(r[0], r[1], nil, q)...)
	}
	if len(out) == 0 {
		return nil
	}
	return append([]string{m.helpSectionHeader(secRepoStat)}, out...)
}

// helpMatchCounts returns how many keymap entries and repo status legend rows
// match the current help search query, and the total count (all entries when
// the query is blank). The help page title shows these numbers.
func (m model) helpMatchCounts() (matched, total int) {
	q := strings.TrimSpace(m.helpQuery)
	terms := queryTerms(q)
	for _, sec := range helpSections {
		idxs := keymapSectionIdx[sec]
		total += len(idxs)
		for _, i := range idxs {
			if len(terms) == 0 || helpEntryMatchesLoweredTerms(i, terms) {
				matched++
			}
		}
	}
	total += len(repoStatusRows)
	for _, r := range repoStatusRows {
		if len(terms) == 0 || helpMatchTerms(terms, r[0], r[1]) {
			matched++
		}
	}
	return matched, total
}

// scrollHelp moves the help viewport by delta rows without touching any page
// state.
func (m *model) scrollHelp(delta int) {
	bodyH := m.bodyHeight()
	maxOff := max(0, len(m.helpLines())-bodyH)
	m.helpOff = clamp(m.helpOff+delta, 0, maxOff)
}

// updateHelp scrolls the keymap.
func (m model) updateHelp(k string) (tea.Model, tea.Cmd) {
	lines, bodyH := len(m.helpLines()), m.bodyHeight()
	maxOff := max(0, lines-bodyH)
	base := m.helpQuery
	switch k {
	case "tab":
		m.jumpHelpSection(1)
	case "shift+tab":
		m.jumpHelpSection(-1)
	case "/":
		m.helpSearching = true
		m.helpQuery = ""
		m.helpCursor = 0
		m.helpOff = 0
	case "esc", "q":
		if base != "" {
			m.helpQuery = ""
			m.helpOff = 0
		} else {
			m.showHelp = false
			m.helpSearching = false
		}
	case "?":
		m.showHelp = false
		m.helpSearching = false
		m.helpQuery = ""
	case "up", "k":
		m.helpOff = clamp(m.helpOff-1, 0, maxOff)
	case "down", "j":
		m.helpOff = min(m.helpOff+1, maxOff)
	case "pgdown", " ", "ctrl+d":
		m.helpOff = min(m.helpOff+bodyH/2, maxOff)
	case "pgup", "ctrl+u":
		m.helpOff = max(0, m.helpOff-bodyH/2)
	case "g", "home":
		m.helpOff = 0
	case "G", "end":
		m.helpOff = maxOff
	}
	return m, nil
}

// helpTotalLines is the current help body length (filtered when a search
// query is kept). Hint and Tail call it before View renders, so it counts the
// lines for the current query.
func (m model) helpTotalLines() int {
	return len(m.helpLines())
}

func (m model) viewHelp() string {
	bodyH := m.bodyHeight()
	lines := m.helpLines()
	m.helpTotal = len(lines)
	if m.helpNoMatch() {
		// A search with no matches is an empty state: centre it in the body
		// instead of leaving it pinned to the top-left.
		return m.scaffoldLines(centerBlock(lines, m.width, bodyH))
	}
	maxOff := max(0, len(lines)-bodyH)
	off := clamp(m.helpOff, 0, maxOff)
	end := min(off+bodyH, len(lines))

	view := make([]string, 0, bodyH)
	view = append(view, lines[off:end]...)
	for len(view) < bodyH {
		view = append(view, "")
	}

	return m.scaffoldLines(view)
}

// helpNoMatch reports whether the current help search has no matching
// entries, so the rendered body is the no-match explanation.
func (m model) helpNoMatch() bool {
	q := strings.TrimSpace(m.helpQuery)
	if q == "" {
		return false
	}
	if m.helpCache == nil {
		_, noMatch := m.computeHelpLines(q)
		return noMatch
	}
	m.helpLines() // populate or reuse the cache
	return m.helpCache.noMatch
}
