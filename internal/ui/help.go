package ui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// helpLines is the keymap, one section per page. It deliberately leaves out
// the moves every terminal user already tries (arrows, esc, q); the point is
// to name the keys that would not be guessed.
func (m model) helpLines() []string {
	row := func(k, d string) string {
		return "   " + fg(m.theme.Accent, fill(k, 15)) + fg(m.theme.Body, d)
	}
	sec := func(t string) string { return " " + badge(m.theme, t) }
	return append([]string{
		sec("tree"),
		row("⏎ l →", "open diff / expand directory"),
		row("h ←", "collapse / go to parent"),
		row("space", "toggle reviewed (directory: fold)"),
		row("tab", "fold / unfold directory"),
		row("shift+↑ ↓", "collapse / expand all"),
		row("g G", "first / last row"),
		row("a", "include low-attention files"),
		row("i", "generate default ignore config (press twice to confirm)"),
		row("¹ ²", "tree header quick buttons: baseline to working tree, last n commits"),
		row("", "  (²: type n and Enter, first digit overwrites, double-click applies current n)"),
		row("s t", "choose source / target ref"),
		row("c", "switch compare mode (2-dot direct / 3-dot from merge-base)"),
		row("y", "export open comments to clipboard and .git/diffwalk/comments.md"),
		row("Y", "send open comments to a running Claude Code session"),
		row("r", "reload change list"),
		row("R", "fetch from all remotes (non-interactive) and refresh refs"),
		row("esc", "back to repository list (when opened from it)"),
		sec("repo picker"),
		row("⏎ l →", "open repository / expand group directory"),
		row("h ←", "collapse / go to parent"),
		row("tab space", "fold / unfold group directory"),
		row("r", "rescan repositories"),
		row("esc q", "quit"),
		sec("ref picker"),
		row("tab ← →", "switch column (opens focused on commits)"),
		row("⏎", "pick the branch or commit under the cursor"),
		row("/", "fuzzy search branches"),
		row("g G", "first / last row"),
		row("s t", "switch to the other ref"),
		row("esc", "close (leaves search first)"),
		sec("diff"),
		row("space ctrl+d", "half page down"),
		row("ctrl+u", "half page up"),
		row("g G", "top / bottom"),
		row("[ ]", "previous / next hunk"),
		row("/", "search in diff"),
		row("n N", "next / previous search match"),
		row("J K", "next / previous file"),
		row("f", "whole file vs changed hunks"),
		row("i", "comment on the current line (or double-click an uncommented line)"),
		row("m", "outdated mode: move/click pre-attach, Enter attach, s/Tab skip, x resolve (stays), d delete"),
		row("", "  (bottom info card shows id, original line quote and comment text; resolved stay with the ✓ resolved marker)"),
		row("", "  (mouse: wheel scroll, click pre-attach dashed preview, double-click attach)"),
		row("r", "reload the current file and recheck comment state"),
		row("} {", "next / previous comment (unfolds a folded comment)"),
		row("z", "fold all comments / unfold all (double-click a commented line or card for one)"),
		row("x", "mark the comment under the cursor resolved / reopened"),
		row("d", "delete the comment under the cursor (press twice to confirm)"),
		row("y", "export open comments to clipboard and .git/diffwalk/comments.md"),
		row("Y", "send open comments to a running Claude Code session"),
		row("", "  counts: open / resolved / outdated are exclusive; tree: !N = file outdated, footer: current file"),
		row("c", "switch compare mode (back to tree)"),
		row("esc", "back to tree (or repository list when opened from it)"),
		sec("comment editor"),
		row("", "  inline below the edited line; replaces its comment card while open"),
		row("enter", "save (empty text deletes the comment)"),
		row("shift+enter", "new line (ctrl+j also works)"),
		row("esc", "cancel (press twice when modified)"),
		row("ctrl+s", "save (fallback)"),
		row("← → ↑ ↓", "move by character / wrapped line"),
		row("home end", "line start / end (ctrl+a / ctrl+e also work)"),
		row("ctrl+← →", "move by word (alt+← → also work)"),
		row("ctrl+w", "delete previous word (alt+backspace also works)"),
		row("ctrl+u k", "delete to line start / end"),
		row("ctrl+y", "paste the last deleted text"),
		sec("claude sessions"),
		row("↑↓ j k", "move between running sessions"),
		row("⏎ l →", "send comments to the selected running session"),
		row("r", "rescan running sessions"),
		row("esc q", "back without sending"),
		sec("mouse"),
		row("click", "select; click again to open or fold"),
		row("double-click", "open an uncommented line's editor, fold/unfold a commented line or card, or pick a branch's default ref"),
		row("hover", "highlight rows and ref chips (lighter than selection)"),
		row("wheel", "scroll the viewport on any page without moving the cursor; in the ref picker it scrolls the column under the pointer"),
		row("header", "click a ref chip to pick that ref; click a quick button to edit it, double-click to apply"),
		row("shift+drag", "select text with the terminal (while the comment editor is open, just drag: mouse reporting is off)"),
	}, m.repoStatusLegend()...)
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
