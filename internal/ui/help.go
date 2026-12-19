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
	if q == "" {
		return append(m.helpKeymapLinesFor(""), m.repoStatusLegend()...)
	}
	lines := m.helpKeymapLinesFor(q)
	legend := m.repoStatusLegendFor(q)
	if len(lines) == 0 && len(legend) == 0 {
		return []string{
			fg(m.theme.Body, "no keys match \""+q+"\""),
			fg(m.theme.Dim, "help search is case-insensitive and matches keys and descriptions"),
			fg(m.theme.Faint, "esc clear search · / edit search"),
		}
	}
	return append(lines, legend...)
}

// repoStatusLegend explains the status markers on repository rows.
func (m model) repoStatusLegend() []string { return m.repoStatusLegendFor("") }

// repoStatusLegendFor renders the repo status legend, keeping only rows that
// match query when it is non-empty.
func (m model) repoStatusLegendFor(query string) []string {
	rows := [][2]string{
		{"+ n", "staged changes"},
		{"! n", "unstaged changes"},
		{"? n", "untracked files"},
		{"⇡ n", "commits ahead of upstream"},
		{"⇣ n", "commits behind upstream"},
		{"@h", "detached HEAD"},
		{"(no commits)", "repository has no commits yet"},
		{"A ? M D R", "change status: added, untracked (?), modified, deleted, renamed"},
	}
	q := strings.TrimSpace(query)
	out := make([]string, 0, len(rows)+1)
	for _, r := range rows {
		if q != "" && !helpMatch(q, r[0], r[1]) {
			continue
		}
		out = append(out, m.helpRow(r[0], r[1]))
	}
	if len(out) == 0 {
		return nil
	}
	return append([]string{" " + badge(m.theme, secRepoStat)}, out...)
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
	case "/":
		m.helpSearching = true
		m.helpQuery = ""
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
		m.helpOff = max(0, m.helpOff-1)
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
	maxOff := max(0, len(lines)-bodyH)
	off := clamp(m.helpOff, 0, maxOff)
	end := min(off+bodyH, len(lines))

	view := make([]string, 0, bodyH)
	view = append(view, lines[off:end]...)
	for len(view) < bodyH {
		view = append(view, "")
	}

	return m.scaffold(strings.Join(view, "\n"))
}

func badge(th Theme, s string) string { return fg(th.Dim, "── "+s+" ") }
