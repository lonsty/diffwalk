package main

import (
	"fmt"
	"os/exec"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

type page int

const (
	pageTree page = iota
	pageDiff
)

type model struct {
	base    string
	files   []FileEntry
	tree    []*TreeNode
	rows    []row
	cursor  int
	offset  int
	width   int
	height  int
	showAll bool

	// diff 页
	cur      page
	diffPath string
	diffFile *FileEntry
	diffText string
	diffRaw  string
	diffOff  int
	diffXOff int

	quit bool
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
	m.tree = buildTree(visible)
	m.refreshRows()
}

func (m *model) refreshRows() {
	m.rows = nil
	visibleRows(m.tree, 0, nil, &m.rows)
	if m.cursor >= len(m.rows) {
		m.cursor = max(0, len(m.rows)-1)
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		if m.cur == pageDiff {
			m.refreshDiff()
		}
		return m, nil

	case tea.KeyMsg:
		k := msg.String()
		if k == "ctrl+c" {
			return m, tea.Quit
		}
		if m.cur == pageDiff {
			// diff 页：esc/q/← 都回列表（和懒猫、tig 一致）
			switch k {
			case "esc", "q", "left", "h":
				m.closeDiff()
				return m, nil
			}
			return m.updateDiff(k)
		}
		// 列表页：esc/q 退出
		switch k {
		case "esc", "q":
			return m, tea.Quit
		}
		return m.updateTree(k)
	}
	return m, nil
}

// ---------- 树页 ----------

func (m model) updateTree(k string) (tea.Model, tea.Cmd) {
	cur := m.currentNode()
	switch k {
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < len(m.rows)-1 {
			m.cursor++
		}
	case "home", "g":
		m.cursor = 0
	case "end", "G":
		m.cursor = max(0, len(m.rows)-1)

	case "right", "l", "enter":
		if cur == nil {
			return m, nil
		}
		if cur.IsDir {
			if !cur.Expanded {
				cur.Expanded = true
				m.refreshRows()
			} else if len(cur.Children) > 0 {
				m.cursor++
			}
		} else {
			m.openDiff(cur)
			m.cur = pageDiff
		}

	case "left", "h":
		if cur == nil {
			return m, nil
		}
		if cur.IsDir && cur.Expanded {
			cur.Expanded = false
			m.refreshRows()
		} else if p := m.parentRow(m.cursor); p >= 0 {
			m.cursor = p
		}

	case "tab":
		if cur != nil {
			cur.Expanded = !cur.Expanded
			m.refreshRows()
		}
	case "shift+tab", "shift+up":
		m.expandAll(false)
	case "shift+down":
		m.expandAll(true)

	case " ":
		if cur == nil {
			return m, nil
		}
		if cur.IsDir {
			cur.Expanded = !cur.Expanded
			m.refreshRows()
		} else if cur.File != nil {
			cur.File.Seen = !cur.File.Seen
			m.syncSeen()
		}

	case "s":
		if cur != nil && !cur.IsDir && cur.File != nil {
			cur.File.Seen = true
			m.syncSeen()
			m.nextFile()
		}
	case "a":
		m.showAll = !m.showAll
		m.rebuild()
	}
	return m, nil
}

func (m *model) currentNode() *TreeNode {
	if m.cursor < 0 || m.cursor >= len(m.rows) {
		return nil
	}
	return m.rows[m.cursor].node
}

func (m *model) parentRow(i int) int {
	if i < 0 || i >= len(m.rows) {
		return -1
	}
	d := m.rows[i].depth
	for j := i - 1; j >= 0; j-- {
		if m.rows[j].depth < d {
			return j
		}
	}
	return -1
}

func (m *model) expandAll(v bool) {
	var w func([]*TreeNode)
	w = func(ns []*TreeNode) {
		for _, n := range ns {
			if n.IsDir {
				n.Expanded = v
				w(n.Children)
			}
		}
	}
	w(m.tree)
	m.refreshRows()
}

// syncSeen 树的 File 指针指向 visible 切片，需要写回 m.files，
// 否则切换 showAll 重建树后已读状态会丢
func (m *model) syncSeen() {
	idx := map[string]int{}
	for i := range m.files {
		idx[m.files[i].Path] = i
	}
	var w func([]*TreeNode)
	w = func(ns []*TreeNode) {
		for _, n := range ns {
			if n.IsDir {
				w(n.Children)
				continue
			}
			if n.File != nil {
				if i, ok := idx[n.File.Path]; ok {
					m.files[i].Seen = n.File.Seen
				}
			}
		}
	}
	w(m.tree)
}

func (m *model) nextFile() {
	for i := m.cursor + 1; i < len(m.rows); i++ {
		if !m.rows[i].node.IsDir {
			m.cursor = i
			return
		}
	}
}

// ---------- diff 页 ----------

func (m *model) openDiff(n *TreeNode) {
	raw, err := fileDiff(m.base, n.Path)
	if err != nil {
		m.diffPath = n.Path
		m.diffFile = n.File
		m.diffRaw = ""
		m.diffText = "读取 diff 失败: " + err.Error()
		return
	}
	m.diffPath = n.Path
	m.diffFile = n.File
	m.diffRaw = raw
	m.diffOff = 0
	m.diffXOff = 0
	if n.File != nil && !n.File.Seen {
		n.File.Seen = true
		m.syncSeen()
	}
	m.refreshDiff()
}

func (m *model) refreshDiff() {
	width := m.width - 1
	if width < 40 {
		width = 40
	}
	m.diffText = renderWithDelta(m.diffRaw, width)
	m.diffOff = clamp(m.diffOff, 0, max(0, len(m.diffLines())-1))
}

func (m *model) closeDiff() {
	m.cur = pageTree
	m.diffText, m.diffRaw = "", ""
	m.diffOff, m.diffXOff = 0, 0
	m.diffPath, m.diffFile = "", nil
}

func (m model) diffLines() []string { return strings.Split(m.diffText, "\n") }

func (m model) updateDiff(k string) (tea.Model, tea.Cmd) {
	bodyH := m.bodyHeight()
	switch k {
	case "left", "h":
		m.closeDiff()
		return m, nil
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
		m.diffOff = max(0, len(m.diffLines())-bodyH)
	case "l", "right":
		m.diffXOff += 4
	case "H":
		m.diffXOff = max(0, m.diffXOff-8)
	case "s", "n", "J":
		if m.diffFile != nil {
			m.diffFile.Seen = true
			m.syncSeen()
		}
		m.gotoAdjacentFile(1)
	case "N", "K":
		m.gotoAdjacentFile(-1)
	case "u":
		if m.diffFile != nil {
			m.diffFile.Seen = false
			m.syncSeen()
		}
	}
	return m, nil
}

func (m *model) scrollDiff(n int) {
	top := max(0, len(m.diffLines())-m.bodyHeight())
	m.diffOff = clamp(m.diffOff+n, 0, top)
}

// gotoAdjacentFile 跳到改动清单里的上/下一个文件
func (m *model) gotoAdjacentFile(dir int) {
	if m.diffPath == "" {
		return
	}
	var list []*TreeNode
	var positions []int
	for i, r := range m.rows {
		if !r.node.IsDir {
			list = append(list, r.node)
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
		return
	}
	nx := idx + dir
	if nx < 0 || nx >= len(list) {
		return
	}
	m.cursor = positions[nx]
	m.openDiff(list[nx])
}

func renderWithDelta(diff string, width int) string {
	if strings.TrimSpace(diff) == "" {
		return "(无内容)"
	}
	args := []string{"--paging=never", "--width", fmt.Sprint(width),
		// 文件头/行号头在 TUI 里是噪音：标题栏已经显示了路径
		"--file-style=omit", "--hunk-header-style=omit",
		"--file-decoration-style=omit", "--hunk-header-decoration-style=omit",
		"--line-numbers", "--line-fill-method=ansi",
	}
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

// ---------- 渲染 ----------

const (
	hdrH  = 2 // 标题 + 分隔线
	footH = 2 // 分隔线 + 页脚
)

func (m model) bodyHeight() int {
	h := m.height - hdrH - footH
	if h < 1 {
		h = 1
	}
	return h
}

func (m model) View() string {
	if m.quit {
		return ""
	}
	if m.width == 0 {
		return "加载中…"
	}
	if m.cur == pageDiff {
		return m.viewDiff()
	}
	return m.viewTree()
}

// bar 拼一行：left 靠左，right 靠右，中间补空格
func (m model) bar(left, right string) string {
	w := m.width
	rw := vw(right)
	left = clip(left, max(0, w-rw-1))
	return fill(left, max(0, w-rw)) + right
}

func (m model) rule() string { return fg(cGuide, strings.Repeat("─", m.width)) }

func (m model) viewTree() string {
	bodyH := m.bodyHeight()
	w := m.width

	start := m.offset
	if m.cursor < start {
		start = m.cursor
	}
	if m.cursor >= start+bodyH {
		start = m.cursor - bodyH + 1
	}
	m.offset = start

	lines := make([]string, 0, bodyH)
	for i := start; i < len(m.rows) && len(lines) < bodyH; i++ {
		lines = append(lines, m.renderRow(m.rows[i], i == m.cursor, w))
	}
	for len(lines) < bodyH {
		lines = append(lines, "")
	}

	files, seen, noisy := m.counts()
	left := " " + bold(fg(cAccent, "diff-tui")) +
		fg(cDim, fmt.Sprintf("   %d 个文件 · 已看 %d", files, seen))
	if m.showAll && noisy > 0 {
		left += fg(cDim, fmt.Sprintf("（含 %d 个自动生成）", noisy))
	}
	right := ""
	if m.base != "" {
		right = fg(cDim, "基线 "+m.base+" ")
	}

	hint := "↑↓ 移动  ⏎ 打开  ←→ 折叠  space 标记已看  s 下一个  a 全部  esc 退出"
	pos := ""
	if len(m.rows) > 0 {
		pos = fg(cDim, fmt.Sprintf(" %d/%d ", m.cursor+1, len(m.rows)))
	}

	return m.bar(left, right) + "\n" +
		m.rule() + "\n" +
		strings.Join(lines, "\n") + "\n" +
		m.rule() + "\n" +
		m.bar(fg(cDim, " "+hint), pos)
}

func (m model) counts() (files, seen, noisy int) {
	for _, f := range m.files {
		if f.IsNoisy {
			noisy++
			if !m.showAll {
				continue
			}
		}
		files++
		if f.Seen {
			seen++
		}
	}
	return
}

// renderRow 渲染树的一行
func (m model) renderRow(r row, selected bool, width int) string {
	var b strings.Builder

	// 树线：每行固定占 depth+1 列。前 depth 列是祖先的通行竖线，
	// 最后一列是自己的分叉（├─ / └─）
	if r.depth > 0 {
		for i := 0; i < r.depth-1; i++ {
			if r.more[i] {
				b.WriteString(fg(cGuide, "│  "))
			} else {
				b.WriteString("   ")
			}
		}
		if r.last {
			b.WriteString(fg(cGuide, "└─ "))
		} else {
			b.WriteString(fg(cGuide, "├─ "))
		}
	}

	n := r.node
	if n.IsDir {
		icon := iconDirOpen
		if !n.Expanded {
			icon = iconDirShut
		}
		if !useIcons {
			icon = "▸"
			if n.Expanded {
				icon = "▾"
			}
		}
		// 目录下所有文件都看过了 → 整个目录压暗，和已读文件保持一致
		allSeen, total, seenInDir := dirProgress(n)
		dirColor := cDir
		if allSeen && total > 0 {
			dirColor = cSeen
		}
		b.WriteString(fg(dirColor, icon))
		b.WriteString(" ")
		if allSeen && total > 0 {
			b.WriteString(fg(dirColor, n.Name))
		} else {
			b.WriteString(bold(fg(dirColor, n.Name)))
		}
		b.WriteString(fg(cDim, "/"))

		// 右侧进度：没读过的只显示总数，读了一部分显示 2/5，读完压暗 5/5
		if total > 0 {
			label := itoa(total)
			color := cGuide
			switch {
			case allSeen:
				label = fmt.Sprintf("%d/%d", total, total)
				color = cSeen
			case seenInDir > 0:
				label = fmt.Sprintf("%d/%d", seenInDir, total)
				color = cAccent
			}
			pad := width - 1 - vw(b.String()) - vw(label)
			if pad > 0 {
				b.WriteString(strings.Repeat(" ", pad))
				b.WriteString(fg(color, label))
			}
		}
	} else {
		f := n.File
		// 已读：整行压暗（用颜色而不是标记，避免对齐问题）
		dimmed := f.Seen || f.IsNoisy
		nameColor := cBody
		iconColor := cBody
		if dimmed {
			if f.IsNoisy && !f.Seen {
				nameColor, iconColor = cNoisy, cNoisy
			} else {
				nameColor, iconColor = cSeen, cSeen
			}
		}
		b.WriteString(fg(iconColor, iconFor(f.Path)))
		b.WriteString(" ")

		// 状态字母：A/M/D。已读/噪音文件一并压暗
		st := statusOf(f)
		if dimmed {
			b.WriteString(fg(iconColor, string(st)+" "))
		} else {
			b.WriteString(fg(statusColor(f), string(st)+" "))
		}
		if !dimmed {
			switch st {
			case 'A':
				nameColor = cGreen
			case 'D':
				nameColor = cRed
			}
		}
		b.WriteString(fg(nameColor, n.Name))

		if stat, sw := statOf(f); stat != "" {
			if dimmed {
				stat = faint(stripANSI(stat))
			}
			pad := width - 1 - vw(b.String()) - sw
			if pad > 0 {
				b.WriteString(strings.Repeat(" ", pad))
				b.WriteString(stat)
			}
		}
	}

	line := fill(clip(b.String(), width), width)
	if selected {
		return bgc(cSelBg, line)
	}
	return line
}

// dirProgress 统计目录下（递归）文件总数与是否全部已读
func dirProgress(n *TreeNode) (allSeen bool, total, seen int) {
	var walk func(*TreeNode)
	walk = func(d *TreeNode) {
		for _, ch := range d.Children {
			if ch.IsDir {
				walk(ch)
				continue
			}
			total++
			if ch.File != nil && ch.File.Seen {
				seen++
			}
		}
	}
	walk(n)
	allSeen = total > 0 && seen == total
	return
}

// statOf 返回（带色统计, 可见宽度）
func statOf(f *FileEntry) (string, int) {
	if f.IsBinary {
		return fg(cDim, "bin"), 3
	}
	if f.IsDeleted {
		return fg(cRed, "D"), 1
	}
	var parts []string
	plain := 0
	if f.Added > 0 {
		s := "+" + itoa(f.Added)
		parts = append(parts, fg(cGreen, s))
		plain += len(s)
	}
	if f.Deleted > 0 {
		s := "-" + itoa(f.Deleted)
		if len(parts) > 0 {
			parts = append(parts, " ")
			plain++
		}
		parts = append(parts, fg(cRed, s))
		plain += len(s)
	}
	if len(parts) == 0 {
		return "", 0
	}
	return strings.Join(parts, ""), plain
}

func (m model) viewDiff() string {
	bodyH := m.bodyHeight()
	w := m.width

	lines := m.diffLines()
	m.diffOff = clamp(m.diffOff, 0, max(0, len(lines)-1))
	end := min(len(lines), m.diffOff+bodyH)
	view := make([]string, 0, bodyH)
	for i := m.diffOff; i < end; i++ {
		ln := lines[i]
		if m.diffXOff > 0 {
			ln = ansi.Cut(ln, m.diffXOff, m.diffXOff+w)
		}
		view = append(view, clip(ln, w))
	}
	for len(view) < bodyH {
		view = append(view, "")
	}

	left := " " + bold(fg(cAccent, "diff-tui")) + fg(cDim, " › ")
	if m.diffFile != nil {
		left += fg(statusColor(m.diffFile), string(statusOf(m.diffFile))+" ") +
			fg(cBody, m.diffPath)
	} else {
		left += fg(cBody, m.diffPath)
	}

	right := ""
	if m.diffFile != nil {
		if s, _ := statOf(m.diffFile); s != "" {
			right = s + " "
		}
	}

	pct := 0
	if len(lines) > bodyH {
		pct = (m.diffOff * 100) / max(1, len(lines)-bodyH)
	}
	tail := fg(cDim, fmt.Sprintf(" %d%%  %d/%d ", pct, min(m.diffOff+1, len(lines)), len(lines)))
	if m.diffXOff > 0 {
		tail = fg(cAccent, fmt.Sprintf(" →%d ", m.diffXOff)) + tail
	}

	hint := "↑↓ 翻页  n/N 下/上一个  l/H 平移  u 标记未读  ← 返回"

	return m.bar(left, right) + "\n" +
		m.rule() + "\n" +
		strings.Join(view, "\n") + "\n" +
		m.rule() + "\n" +
		m.bar(fg(cDim, " "+hint), tail)
}

// ---------- 工具 ----------

func itoa(n int) string { return fmt.Sprint(n) }

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// stripANSI 去掉 ANSI 序列
func stripANSI(s string) string {
	var b strings.Builder
	inEsc := false
	for _, r := range s {
		if r == '\033' {
			inEsc = true
			continue
		}
		if inEsc {
			if r == 'm' {
				inEsc = false
			}
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}
