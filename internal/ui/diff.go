package ui

import (
	"fmt"
	"os/exec"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/diff"
)

// openDiff switches to the diff page and starts an async load.
// Marking reviewed is immediate so the tree reflects it on return.
func (m *model) openDiff(n *diff.TreeNode) tea.Cmd {
	m.cur = pageDiff
	m.clickRow, m.lastClick = -1, 0
	m.diffPath = n.Path
	m.diffOldPath = ""
	if n.File != nil {
		m.diffOldPath = n.File.OldPath
	}
	m.diffFile = n.File
	m.diffOff = 0
	m.diffRaw = ""
	m.diffLines = nil
	m.diffPlain = nil
	m.diffHunks = nil
	m.diffLoading = true
	m.searchMode = false
	m.searchQuery = ""
	m.searchHits = nil
	m.searchIdx = 0
	if n.File != nil && !n.File.Reviewed {
		n.File.Reviewed = true
		m.syncReviewed()
	}
	return m.loadCmd(n.Path)
}

func (m *model) loadCmd(path string) tea.Cmd {
	full := m.diffFull
	m.diffGen++
	gen := m.diffGen
	base, head := m.source.Rev(), m.target.Rev()
	oldPath := m.diffOldPath
	repo := m.repo
	width := m.diffWidth()
	mode := m.compare
	return func() tea.Msg {
		raw, err := repo.FileDiff(mode, base, head, path, oldPath, full)
		if err != nil {
			return diffLoadedMsg{path: path, full: full, gen: gen, err: err}
		}
		return diffLoadedMsg{
			path: path, full: full, gen: gen, raw: raw,
			text: strings.Split(renderWithDelta(raw, width), "\n"),
		}
	}
}

// rerenderCmd re-renders the cached raw diff (after resize or mode toggle).
func (m *model) rerenderCmd() tea.Cmd {
	raw := m.diffRaw
	m.diffGen++
	gen := m.diffGen
	path := m.diffPath
	full := m.diffFull
	width := m.diffWidth()
	m.diffLoading = true
	return func() tea.Msg {
		return diffLoadedMsg{
			path: path, full: full, gen: gen, raw: raw,
			text: strings.Split(renderWithDelta(raw, width), "\n"),
		}
	}
}

func (m model) diffWidth() int {
	w := m.width - 1
	if w < 40 {
		w = 40
	}
	return w
}

func (m *model) closeDiff() {
	m.cur = pageTree
	m.diffRaw, m.diffLoading = "", false
	m.diffLines = nil
	m.diffPlain = nil
	m.diffHunks = nil
	m.diffOff = 0
	m.diffPath, m.diffOldPath, m.diffFile = "", "", nil
	m.searchMode = false
	m.searchQuery = ""
	m.searchHits = nil
	m.searchIdx = 0
}

func (m *model) scrollDiff(n int) {
	top := max(0, len(m.diffLines)-m.bodyHeight())
	m.diffOff = clamp(m.diffOff+n, 0, top)
}

func (m model) updateDiff(k string) (tea.Model, tea.Cmd) {
	bodyH := m.bodyHeight()
	switch k {
	case "down", "j":
		m.scrollDiff(1)
	case "up", "k":
		m.scrollDiff(-1)
	case "ctrl+d", "pgdown", " ":
		m.scrollDiff(bodyH / 2)
	case "ctrl+u", "pgup":
		m.scrollDiff(-bodyH / 2)
	case "g", "home":
		m.diffOff = 0
	case "G", "end":
		m.diffOff = max(0, len(m.diffLines)-bodyH)

	case "n", "J":
		if len(m.searchQuery) > 0 && len(m.searchHits) > 0 {
			m.jumpMatch(1)
			return m, nil
		}
		return m, m.gotoAdjacentFile(1)
	case "N", "K":
		if len(m.searchQuery) > 0 && len(m.searchHits) > 0 {
			m.jumpMatch(-1)
			return m, nil
		}
		return m, m.gotoAdjacentFile(-1)

	case "/":
		m.searchMode = true
		m.searchQuery = ""
		m.searchHits = nil
		m.searchIdx = 0
		return m, nil
	case "enter":
		if m.searchMode {
			m.searchMode = false // keep the query and highlights
			return m, nil
		}
	case "esc":
		if m.searchMode || m.searchQuery != "" {
			m.searchMode = false
			m.searchQuery = ""
			m.searchHits = nil
			m.searchIdx = 0
			return m, nil
		}
		m.closeDiff()
		return m, nil
	case "backspace":
		if m.searchMode && m.searchQuery != "" {
			r := []rune(m.searchQuery)
			m.searchQuery = string(r[:len(r)-1])
			m.refreshSearch(true)
		}

	// hunk navigation
	case "]":
		m.jumpHunk(1)
	case "[":
		m.jumpHunk(-1)

	case "f":
		m.diffFull = !m.diffFull
		m.diffOff = 0
		return m, m.loadCmd(m.diffPath)

	case "c":
		// Switch compare mode: the change list itself changes, so return to
		// the tree after reloading it.
		m.compare = otherCompare(m.compare)
		m.closeDiff()
		m.cursor, m.offset = 0, 0
		m.notice = "compare: " + m.compareLabel()
		return m, m.reloadCmd()
	}
	return m, nil
}

// jumpHunk moves to the next/prev hunk start, clamped at the boundaries.
func (m *model) jumpHunk(dir int) {
	if len(m.diffHunks) == 0 {
		return
	}
	cur := m.diffOff
	if dir > 0 {
		next := len(m.diffHunks) - 1
		for i, h := range m.diffHunks {
			if h > cur {
				next = i
				break
			}
		}
		if m.diffHunks[next] <= cur {
			return
		}
		m.diffOff = m.diffHunks[next]
	} else {
		prev := 0
		for i := len(m.diffHunks) - 1; i >= 0; i-- {
			if m.diffHunks[i] < cur {
				prev = i
				break
			}
		}
		if m.diffHunks[prev] >= cur {
			return
		}
		m.diffOff = m.diffHunks[prev]
	}
}

// refreshSearch recomputes matches for the current query. If moveToHit is
// true, the viewport jumps to the current match.
func (m *model) refreshSearch(moveToHit bool) {
	q := strings.ToLower(m.searchQuery)
	if q == "" {
		m.searchHits = nil
		m.searchIdx = 0
		return
	}
	m.searchHits = m.searchHits[:0]
	for i, pl := range m.diffPlain {
		if strings.Contains(strings.ToLower(pl), q) {
			m.searchHits = append(m.searchHits, i)
		}
	}
	if m.searchIdx >= len(m.searchHits) {
		m.searchIdx = 0
	}
	if moveToHit && len(m.searchHits) > 0 {
		m.scrollToLine(m.searchHits[m.searchIdx])
	}
}

func (m *model) jumpMatch(dir int) {
	if len(m.searchHits) == 0 {
		return
	}
	n := len(m.searchHits)
	m.searchIdx = (m.searchIdx + dir + n) % n
	m.scrollToLine(m.searchHits[m.searchIdx])
}

func (m *model) scrollToLine(line int) {
	bodyH := m.bodyHeight()
	if line < m.diffOff {
		m.diffOff = line
	}
	if line >= m.diffOff+bodyH {
		m.diffOff = line - bodyH + 1
	}
	m.diffOff = clamp(m.diffOff, 0, max(0, len(m.diffLines)-1))
}

// gotoAdjacentFile jumps to the next/previous file in the visible list.
func (m *model) gotoAdjacentFile(dir int) tea.Cmd {
	if m.diffPath == "" {
		return nil
	}
	var list []*diff.TreeNode
	var positions []int
	for i, r := range m.rows {
		if !r.Node.IsDir {
			list = append(list, r.Node)
			positions = append(positions, i)
		}
	}
	idx := -1
	for i, n := range list {
		if n.Path == m.diffPath {
			idx = i
			break
		}
	}
	if idx < 0 {
		return nil
	}
	nx := idx + dir
	if nx < 0 || nx >= len(list) {
		return nil
	}
	m.cursor = positions[nx]
	return m.openDiff(list[nx])
}

// deltaArgs are the flags delta is invoked with. True colour is left on for
// the best-looking diff; delta decides from the terminal environment.
func deltaArgs(width int) []string {
	args := []string{"--paging=never", "--width", fmt.Sprint(width),
		"--file-style=omit", "--hunk-header-style=raw",
		"--file-decoration-style=omit", "--hunk-header-decoration-style=omit",
		"--line-numbers", "--line-fill-method=ansi",
	}
	if width >= 150 {
		args = append(args, "--side-by-side")
	}
	return args
}

// renderWithDelta formats a raw diff with delta when available, keeping the
// hunk header line so hunk jumps can find it. Without delta the raw unified
// diff (which has its own @@ headers) is used.
func renderWithDelta(rawDiff string, width int) string {
	if strings.TrimSpace(rawDiff) == "" {
		return "(no changes)"
	}
	cmd := exec.Command("delta", deltaArgs(width)...)
	cmd.Stdin = strings.NewReader(rawDiff)
	out, err := cmd.Output()
	if err != nil {
		return rawDiff
	}
	return strings.TrimRight(string(out), "\n")
}

// findHunks returns the rendered line indices that start a hunk (a line whose
// visible text begins with "@@ ").
func findHunks(lines []string) []int {
	var out []int
	for i, ln := range lines {
		if strings.HasPrefix(stripANSI(ln), "@@ ") || stripANSI(ln) == "@@" {
			out = append(out, i)
		}
	}
	return out
}

// ---------- diff view ----------

func (m model) viewDiff() string {
	bodyH := m.bodyHeight()
	w := m.width

	m.diffOff = clamp(m.diffOff, 0, max(0, len(m.diffLines)-1))
	end := min(len(m.diffLines), m.diffOff+bodyH)
	view := make([]string, 0, bodyH)
	// A new empty file renders as a header-only diff, which delta prints as
	// nothing at all; treat "no visible line" as empty rather than showing a
	// blank pane.
	empty := !m.diffLoading && len(m.diffLines) == 0
	if !empty && !m.diffLoading {
		empty = true
		for _, ln := range m.diffLines {
			if t := strings.TrimSpace(stripANSI(ln)); t != "" && t != "(no changes)" {
				empty = false
				break
			}
		}
	}
	if empty {
		view = append(view, centerBlock([]string{
			fg(m.theme.Body, "no changes in this file"),
			fg(m.theme.Dim, m.diffDetail()+" · "+m.diffMode()),
			fg(m.theme.Faint, "f switch whole file / changed hunks"),
		}, w, bodyH)...)
	} else {
		for i := m.diffOff; i < end; i++ {
			line := m.diffLines[i]
			if m.searchQuery != "" {
				line = m.highlightLine(line, i)
			}
			view = append(view, clip(line, w))
		}
		for len(view) < bodyH {
			view = append(view, "")
		}
	}

	detail := m.diffDetail()
	mode := m.diffMode()

	tail := ""
	if s, _ := statOf(m.diffFile, m.theme); s != "" {
		tail = stripANSI(s) + "  "
	}
	if m.searchMode || m.searchQuery != "" {
		tail += fmt.Sprintf(" /%s  %d/%d  ", m.searchQuery, matchDisplay(m.searchHits, m.searchIdx), len(m.searchHits))
	}
	tail += fmt.Sprintf("%d/%d ", min(m.diffOff+1, len(m.diffLines)), len(m.diffLines))
	if m.diffLoading {
		tail = "rendering…  " + tail
	}

	hint := "↑↓ scroll  n/N file  f whole file/hunks  ← back"
	if m.searchMode {
		hint = "type to search  ⏎ keep  backspace delete  esc clear"
	}

	return m.scaffold(m.pageTitle("diff", detail, mode, m.compareLabel()), m.headerChips(),
		strings.Join(view, "\n"), hint, tail)
}

func matchDisplay(hits []int, idx int) int {
	if len(hits) == 0 {
		return 0
	}
	return idx + 1
}

// highlightLine wraps every occurrence of the query in line with the search
// background, using the current match colour for the selected hit.
func (m model) highlightLine(line string, lineIdx int) string {
	q := strings.ToLower(m.searchQuery)
	if q == "" {
		return line
	}
	plain := m.diffPlain[lineIdx]
	low := strings.ToLower(plain)
	if !strings.Contains(low, q) {
		return line
	}
	// Map match positions onto the original ANSI-bearing line by walking it
	// and counting visible runes, inserting SGR at the right boundaries.
	isCurrent := len(m.searchHits) > 0 && m.searchIdx < len(m.searchHits) &&
		m.searchHits[m.searchIdx] == lineIdx

	plainRunes := []rune(plain)
	lowRunes := []rune(low)
	qRunes := []rune(q)

	// Build visible-text offsets that are inside a match.
	inMatch := make([]bool, len(plainRunes))
	for pos := 0; pos+len(qRunes) <= len(lowRunes); {
		found := -1
		for i := pos; i+len(qRunes) <= len(lowRunes); i++ {
			ok := true
			for k := range qRunes {
				if lowRunes[i+k] != qRunes[k] {
					ok = false
					break
				}
			}
			if ok {
				found = i
				break
			}
		}
		if found < 0 {
			break
		}
		for k := found; k < found+len(qRunes) && k < len(inMatch); k++ {
			inMatch[k] = true
		}
		pos = found + len(qRunes)
	}
	color := m.theme.Search
	if isCurrent {
		color = m.theme.SearchCurrent
	}

	var b strings.Builder
	vis := 0
	inEsc := false
	open := false
	cur := inMatch[0]
	if cur {
		b.WriteString("\033[48;5;" + color + "m")
		open = true
	}
	for _, r := range line {
		if r == '\033' {
			inEsc = true
			b.WriteRune(r)
			continue
		}
		if inEsc {
			b.WriteRune(r)
			if r == 'm' {
				inEsc = false
			}
			continue
		}
		if vis < len(inMatch) && inMatch[vis] != cur {
			if open {
				b.WriteString("\033[49m")
				open = false
			}
			cur = inMatch[vis]
			if cur {
				b.WriteString("\033[48;5;" + color + "m")
				open = true
			}
		}
		b.WriteRune(r)
		vis++
	}
	if open {
		b.WriteString("\033[49m")
	}
	return b.String()
}

// diffDetail is the file's status and path, e.g. "M app/a.go".
func (m model) diffDetail() string {
	if m.diffFile != nil {
		if m.diffFile.Status == diff.Renamed && m.diffFile.OldPath != "" {
			return string(statusOf(m.diffFile)) + " " + m.diffFile.OldPath + " → " + m.diffPath
		}
		return string(statusOf(m.diffFile)) + " " + m.diffPath
	}
	return m.diffPath
}

// diffMode names what the pane is showing.
func (m model) diffMode() string {
	if m.diffFull {
		return "whole file"
	}
	return "changed hunks"
}
