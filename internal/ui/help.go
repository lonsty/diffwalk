package ui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// helpLines is the keymap, one section per page. It deliberately leaves out
// the moves every terminal user already tries (arrows, esc, q); the point is
// to name the keys that would not be guessed.
func (m model) helpLines() []string {
	return append(m.helpKeymapLines(), m.repoStatusLegend()...)
}

// repoStatusLegend explains the status markers on repository rows.
func (m model) repoStatusLegend() []string {
	row := func(k, d string) string {
		return "   " + fg(m.theme.Accent, fill(k, 8)) + fg(m.theme.Body, d)
	}
	return []string{
		" " + badge(m.theme, "repo status"),
		row("+ n", "staged changes"),
		row("! n", "unstaged changes"),
		row("? n", "untracked files"),
		row("⇡ n", "commits ahead of upstream"),
		row("⇣ n", "commits behind upstream"),
		row("@h", "detached HEAD"),
		row("(no commits)", "repository has no commits yet"),
		row("A ? M D R", "change status: added, untracked (?), modified, deleted, renamed"),
	}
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
	switch k {
	case "esc", "q", "?":
		m.showHelp = false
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

// helpTotalLines is the help keymap length, reusing the count viewHelp
// already computed when available.
func (m model) helpTotalLines() int {
	if m.helpTotal > 0 {
		return m.helpTotal
	}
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
