package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type pane int

const (
	paneTree pane = iota
	paneDiff
)

type model struct {
	base     string
	files    []FileEntry
	tree     []*TreeNode
	rows     []row
	cursor   int
	offset   int
	active   pane
	diff     string
	diffRaw  string
	width    int
	height   int
	showAll  bool
	status   string
	quitting bool
}

func newModel(base string) (model, error) {
	files, err := listChanged(base)
	if err != nil {
		return model{}, err
	}
	m := model{base: base, files: files}
	m.rebuild()
	return m, nil
}

// rebuild 按 showAll 过滤后重建树与可见行
func (m *model) rebuild() {
	visible := make([]FileEntry, 0, len(m.files))
	for _, f := range m.files {
		if !m.showAll && f.IsNoisy {
			continue
		}
		visible = append(visible, f)
	}
	// 树里持有的是 m.files 的副本，需要把 Seen 状态同步回去
	seen := map[string]bool{}
	for _, f := range m.files {
		if f.Seen {
			seen[f.Path] = true
		}
	}
	for i := range visible {
		visible[i].Seen = seen[visible[i].Path]
	}

	m.tree = buildTree(visible)
	m.rows = nil
	visibleRows(m.tree, 0, &m.rows)
	if m.cursor >= len(m.rows) {
		m.cursor = max(0, len(m.rows)-1)
	}
	m.syncFilesBack()
}

// syncFilesBack 把树里的 Seen 写回 m.files
func (m *model) syncFilesBack() {
	idx := map[string]int{}
	for i, f := range m.files {
		idx[f.Path] = i
	}
	var walk func([]*TreeNode)
	walk = func(ns []*TreeNode) {
		for _, n := range ns {
			if n.IsDir {
				walk(n.Children)
				continue
			}
			if n.File != nil {
				if i, ok := idx[n.File.Path]; ok {
					m.files[i].Seen = n.File.Seen
				}
			}
		}
	}
	walk(m.tree)
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "esc", "q", "ctrl+c":
			m.quitting = true
			return m, tea.Quit

		case "up", "k":
			if m.active == paneTree && m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.active == paneTree && m.cursor < len(m.rows)-1 {
				m.cursor++
			}
		case "home", "g":
			if m.active == paneTree {
				m.cursor = 0
			}
		case "end", "G":
			if m.active == paneTree {
				m.cursor = max(0, len(m.rows)-1)
			}

		case "right", "l", "enter":
			if m.active == paneTree {
				if len(m.rows) == 0 {
					return m, nil
				}
				n := m.rows[m.cursor].node
				if n.IsDir {
					if !n.Expanded {
						n.Expanded = true
						m.refreshRows()
					} else if len(n.Children) > 0 {
						m.cursor++
					}
				} else {
					m.openDiff(n)
					m.active = paneDiff
				}
			}

		case "left", "h":
			if m.active == paneDiff {
				m.active = paneTree
				m.diff = ""
				m.diffRaw = ""
				return m, nil
			}
			if len(m.rows) == 0 {
				return m, nil
			}
			n := m.rows[m.cursor].node
			if n.IsDir && n.Expanded {
				n.Expanded = false
				m.refreshRows()
			} else {
				// 跳到父目录
				if p := m.parentRow(m.cursor); p >= 0 {
					m.cursor = p
				}
			}

		case "tab":
			if m.active == paneTree && len(m.rows) > 0 {
				m.rows[m.cursor].node.Expanded = !m.rows[m.cursor].node.Expanded
				m.refreshRows()
			}
		case "shift+tab", "shift+up":
			m.expandAll(false)
		case "shift+down":
			m.expandAll(true)

		case " ":
			if m.active == paneTree && len(m.rows) > 0 {
				n := m.rows[m.cursor].node
				if n.IsDir {
					n.Expanded = !n.Expanded
				} else if n.File != nil {
					n.File.Seen = !n.File.Seen
				}
				m.refreshRows()
			}

		case "ctrl+d", "pgdown":
			m.scrollDiff(m.height / 2)
		case "ctrl+u", "pgup":
			m.scrollDiff(-m.height / 2)

		case "s":
			// 标记当前文件已看过并跳到下一个文件
			if len(m.rows) == 0 {
				return m, nil
			}
			n := m.rows[m.cursor].node
			if !n.IsDir && n.File != nil {
				n.File.Seen = true
				m.syncFilesBack()
				m.nextFile()
			}
		case "a":
			m.showAll = !m.showAll
			m.rebuild()
			m.status = statusFor(m.showAll)
		}
	}
	return m, nil
}

func statusFor(showAll bool) string {
	if showAll {
		return "显示全部（含自动生成文件）"
	}
	return "已隐藏自动生成文件"
}

func (m *model) refreshRows() {
	m.rows = nil
	visibleRows(m.tree, 0, &m.rows)
	if m.cursor >= len(m.rows) {
		m.cursor = max(0, len(m.rows)-1)
	}
	m.syncFilesBack()
}

func (m *model) parentRow(i int) int {
	if i < 0 || i >= len(m.rows) {
		return -1
	}
	d := m.rows[i].depth
	if d == 0 {
		return -1
	}
	for j := i - 1; j >= 0; j-- {
		if m.rows[j].depth < d {
			return j
		}
	}
	return -1
}

func (m *model) expandAll(v bool) {
	var walk func([]*TreeNode)
	walk = func(ns []*TreeNode) {
		for _, n := range ns {
			if n.IsDir {
				n.Expanded = v
				walk(n.Children)
			}
		}
	}
	walk(m.tree)
	m.refreshRows()
}

func (m *model) nextFile() {
	for i := m.cursor + 1; i < len(m.rows); i++ {
		if !m.rows[i].node.IsDir {
			m.cursor = i
			return
		}
	}
}

func (m *model) openDiff(n *TreeNode) {
	raw, err := fileDiff(m.base, n.Path)
	if err != nil {
		m.diff = "读取 diff 失败: " + err.Error()
		return
	}
	if n.File != nil {
		n.File.Seen = true
		m.syncFilesBack()
	}
	m.diffRaw = raw
	m.diff = renderWithDelta(raw, m.width)
}

func renderWithDelta(diff string, width int) string {
	if strings.TrimSpace(diff) == "" {
		return "(无内容)"
	}
	args := []string{"--paging=never", "--width", fmt.Sprint(width - 4)}
	if width >= 150 {
		args = append(args, "--side-by-side")
	}
	cmd := exec.Command("delta", args...)
	cmd.Stdin = strings.NewReader(diff)
	out, err := cmd.Output()
	if err != nil {
		return diff
	}
	return strings.TrimRight(string(out), "\n")
}

func (m *model) scrollDiff(n int) {
	lines := strings.Split(m.diff, "\n")
	if n == 0 {
		return
	}
	if n > 0 {
		if len(lines) > n {
			m.diff = strings.Join(lines[n:], "\n")
		} else {
			m.diff = ""
		}
	}
}

// ---------- 渲染 ----------

var (
	titleStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("245"))
	hintStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	activeBorder = lipgloss.NewStyle().Foreground(lipgloss.Color("6"))
	idleBorder   = lipgloss.NewStyle().Foreground(lipgloss.Color("238"))
)

func (m model) View() string {
	if m.quitting {
		return ""
	}
	if m.width == 0 {
		return "加载中…"
	}

	treeW := m.width / 3
	if treeW < 28 {
		treeW = 28
	}
	if treeW > 56 {
		treeW = 56
	}
	_ = m.width - treeW - 2
	bodyH := m.height - 3

	// 树
	var tl []string
	start := m.offset
	if m.cursor < start {
		start = m.cursor
	}
	if m.cursor >= start+bodyH {
		start = m.cursor - bodyH + 1
	}
	m.offset = start
	for i := start; i < len(m.rows) && len(tl) < bodyH; i++ {
		tl = append(tl, renderRow(m.rows[i], i == m.cursor && m.active == paneTree, treeW-1))
	}
	for len(tl) < bodyH {
		tl = append(tl, strings.Repeat(" ", treeW-1))
	}

	// diff
	dl := strings.Split(m.diff, "\n")
	var dr []string
	for i := 0; i < bodyH; i++ {
		if i < len(dl) {
			dr = append(dr, dl[i])
		} else {
			dr = append(dr, "")
		}
	}

	treeBorder, diffBorder := idleBorder, idleBorder
	if m.active == paneTree {
		treeBorder = activeBorder
	} else {
		diffBorder = activeBorder
	}

	treeBox := treeBorder.Render("│") + strings.Join(tl, "\n") + treeBorder.Render("│")
	diffBox := diffBorder.Render("│") + strings.Join(dr, "\n")

	// 标题行
	files := 0
	seen := 0
	for _, f := range m.files {
		if !m.showAll && f.IsNoisy {
			continue
		}
		files++
		if f.Seen {
			seen++
		}
	}
	header := titleStyle.Render(" diff-tui ") + hintStyle.Render(
		fmt.Sprintf("  %d 个文件 · 已看 %d ", files, seen))
	if m.base != "" {
		header += hintStyle.Render(" 基线 " + m.base)
	}

	footer := hintStyle.Render(
		" ↑↓ 移动  ←→ 折叠/展开  ⏎ 查看  esc 退出  s 标记已看  a 全部  space 折叠或标记 ")

	// 需要把两栏横向拼接
	treeLines := strings.Split(treeBox, "\n")
	diffLines := strings.Split(diffBox, "\n")
	var out []string
	for i := 0; i < bodyH; i++ {
		var l, r string
		if i < len(treeLines) {
			l = treeLines[i]
		}
		if i < len(diffLines) {
			r = diffLines[i]
		}
		out = append(out, l+" "+r)
	}

	return header + "\n" + strings.Join(out, "\n") + "\n" + footer
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func main() {
	base := os.Getenv("DIFF_TUI_BASE")
	if base == "" {
		base = autoBase()
	}
	if len(os.Args) > 1 && !strings.HasPrefix(os.Args[1], "-") {
		base = os.Args[1]
	}

	m, err := newModel(base)
	if err != nil {
		fmt.Fprintln(os.Stderr, "diff-tui:", err)
		os.Exit(1)
	}
	m.status = statusFor(false)

	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "diff-tui:", err)
		os.Exit(1)
	}
}
