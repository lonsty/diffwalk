package main

import (
	"fmt"
	"os/exec"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

type page int

const (
	pageTree page = iota
	pageDiff
	pagePicker
)

// ---------- ref picker ----------

// Which end of the comparison the picker edits.
type pickTarget int

const (
	targetSource pickTarget = iota
	targetHead
)

// One flat list: working tree, then every branch, then the current branch's
// commits. No nesting — a ref is one keypress plus an arrow away.
type refItem struct {
	kind  int // refWorktree | refBranch | refCommit
	label string
	value string // ref passed to git ("" = working tree)
	short string // abbreviated hash, when there is one
	when  string
	head  bool // branch is currently checked out
}

const (
	refWorktree = iota
	refBranch
	refCommit
)

type pickerState struct {
	editing pickTarget
	items   []refItem
	filter  string // typed prefix filter
	cursor  int
	offset  int
}

func (p *pickerState) visible() []refItem {
	if p.filter == "" {
		return p.items
	}
	var out []refItem
	for _, it := range p.items {
		if strings.HasPrefix(strings.ToLower(it.label), strings.ToLower(p.filter)) {
			out = append(out, it)
		}
	}
	return out
}

func newPicker(source, head string, target pickTarget) pickerState {
	p := pickerState{editing: target}

	// Only the target can be the working tree: diffing *to* uncommitted
	// state is meaningful, diffing *from* it is not.
	if target == targetHead {
		p.items = append(p.items, refItem{
			kind: refWorktree, label: "working tree", value: "",
			short: "", when: headLabel(),
		})
	}

	cur := ""
	for _, b := range listBranches() {
		if b.Current {
			cur = b.Name
		}
		p.items = append(p.items, refItem{
			kind: refBranch, label: b.Name, value: b.Name,
			short: b.Short, when: b.When, head: b.Current,
		})
	}

	// Recent commits of the checked-out branch, so a nearby commit is also
	// one arrow away rather than a drill-down.
	if cur != "" {
		for _, c := range listCommits(cur, 30) {
			p.items = append(p.items, refItem{
				kind: refCommit, label: c.Subject, value: c.Hash,
				short: c.Short, when: c.When,
			})
		}
	}

	// Preselect the side's current ref so enter is a no-op cancel.
	for i, it := range p.items {
		want := source
		if target == targetHead {
			want = head
		}
		if (it.kind == refWorktree && want == "") || (want != "" && it.value == want) {
			p.cursor = i
			break
		}
	}
	return p
}

// ---------- async diff ----------

type diffLoadedMsg struct {
	path string
	full bool
	gen  int
	raw  string
	text []string
	err  error
}

type model struct {
	base    string // source: what we diff from
	head    string // target: what we diff to ("" = working tree / HEAD)
	baseLbl string // cached display label for base
	headLbl string // cached display label for head
	files   []FileEntry
	tree    []*TreeNode
	rows    []row
	cursor  int
	offset  int
	width   int
	height  int
	showAll bool

	// diff page
	cur         page
	diffPath    string
	diffFile    *FileEntry
	diffRaw     string
	diffLines   []string
	diffOff     int
	diffFull    bool // whole file vs changed hunks only
	diffLoading bool
	diffErr     string
	diffGen     int // guards against stale async results

	picker    pickerState
	showHelp  bool
	clickRow  int // row clicked, for double-click detection
	lastClick int64
	quit      bool
}

func newModel(base string) (model, error) {
	m := model{base: base}
	if err := m.reload(); err != nil {
		return model{}, err
	}
	return m, nil
}

// reload re-reads the change list for the current refs, keeping review marks
func (m *model) reload() error {
	files, err := listChanged(m.base, m.head)
	if err != nil {
		return err
	}
	reviewed := map[string]bool{}
	for _, f := range m.files {
		if f.Reviewed {
			reviewed[f.Path] = true
		}
	}
	for i := range files {
		files[i].Reviewed = reviewed[files[i].Path]
	}
	m.files = files
	m.rebuild()
	m.refreshLabels()
	return nil
}

// refreshLabels resolves display labels once per ref change. Resolving them in
// View() spawned a git subprocess per frame.
func (m *model) refreshLabels() {
	m.baseLbl = refDisplay(m.base)
	m.headLbl = refDisplay(m.head)
}

// rebuild filters by showAll, then rebuilds the tree and its annotations
func (m *model) rebuild() {
	visible := make([]FileEntry, 0, len(m.files))
	for _, f := range m.files {
		if !m.showAll && f.IsNoisy {
			continue
		}
		visible = append(visible, f)
	}
	m.tree = buildTree(visible)
	annotate(m.tree)
	m.refreshRows()
}

// reloadAndNotify re-reads the change list, surfacing any git error in the
// diff pane's error slot where the footer can show it.
func (m *model) reloadAndNotify() tea.Cmd {
	if err := m.reload(); err != nil {
		m.diffErr = err.Error()
	}
	return nil
}

func (m *model) refreshRows() {
	m.rows = m.rows[:0]
	visibleRows(m.tree, 0, nil, &m.rows)
	m.cursor = clamp(m.cursor, 0, max(0, len(m.rows)-1))
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		if m.cur == pageDiff && m.diffRaw != "" {
			return m, m.rerenderCmd()
		}
		return m, nil

	case diffLoadedMsg:
		if msg.gen != m.diffGen {
			return m, nil // superseded by a newer request
		}
		m.diffLoading = false
		if msg.err != nil {
			m.diffErr = msg.err.Error()
			m.diffLines = []string{"diff failed: " + msg.err.Error()}
			return m, nil
		}
		m.diffErr = ""
		m.diffRaw = msg.raw
		m.diffLines = msg.text
		return m, nil

	case tea.MouseMsg:
		return m.handleMouse(msg)

	case tea.KeyMsg:
		// Fast key repeat arrives batched as one multi-rune KeyMsg whose
		// String() is "jjj", which matches no case and gets dropped.
		// Split it so every press is applied.
		if msg.Type == tea.KeyRunes && len(msg.Runes) > 1 {
			var tm tea.Model = m
			var cmd tea.Cmd
			for _, r := range msg.Runes {
				one := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}}
				var c tea.Cmd
				tm, c = tm.Update(one) // assign, don't shadow
				if c != nil {
					cmd = c // keep the last command (diff load / quit)
				}
				if mm, ok := tm.(model); ok && mm.quit {
					break
				}
			}
			return tm, cmd
		}
		return m.handleKey(msg.String())
	}
	return m, nil
}

func (m model) handleKey(k string) (tea.Model, tea.Cmd) {
	if k == "ctrl+c" {
		return m, tea.Quit
	}
	if m.showHelp {
		// any key closes help; q still quits outright
		m.showHelp = false
		if k == "q" {
			return m, tea.Quit
		}
		return m, nil
	}
	if k == "?" {
		m.showHelp = true
		return m, nil
	}

	switch m.cur {
	case pagePicker:
		return m.updatePicker(k)
	case pageDiff:
		switch k {
		case "esc", "q", "h", "left":
			m.closeDiff()
			return m, nil
		}
		return m.updateDiff(k)
	}

	switch k {
	case "esc", "q":
		return m, tea.Quit
	}
	return m.updateTree(k)
}

// ---------- tree page ----------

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

	// main review loop: enter the diff, space marks and advances
	case "enter", "l", "right":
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
			return m, m.openDiff(cur)
		}

	case " ":
		if cur == nil {
			return m, nil
		}
		if cur.IsDir {
			cur.Expanded = !cur.Expanded
			m.refreshRows()
		} else if cur.File != nil {
			cur.File.Reviewed = true
			m.syncReviewed()
			m.nextFile()
		}

	case "x":
		if cur != nil && !cur.IsDir && cur.File != nil {
			cur.File.Reviewed = !cur.File.Reviewed
			m.syncReviewed()
		}

	case "h", "left":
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

	case "a":
		m.showAll = !m.showAll
		m.rebuild()

	case "s":
		m.picker = newPicker(m.base, m.head, targetSource)
		m.cur = pagePicker
	case "t":
		m.picker = newPicker(m.base, m.head, targetHead)
		m.cur = pagePicker
	case "r":
		return m, m.reloadAndNotify()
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

// syncReviewed writes tree-side marks back to m.files (the tree holds a copy)
// and refreshes the per-directory counters
func (m *model) syncReviewed() {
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
					m.files[i].Reviewed = n.File.Reviewed
				}
			}
		}
	}
	w(m.tree)
	annotate(m.tree)
}

func (m *model) nextFile() {
	for i := m.cursor + 1; i < len(m.rows); i++ {
		if !m.rows[i].node.IsDir {
			m.cursor = i
			return
		}
	}
}

// ---------- picker page ----------

// finishPick closes the picker and reloads the change list
func (m model) finishPick() (tea.Model, tea.Cmd) {
	m.cur = pageTree
	m.cursor = 0
	if err := m.reload(); err != nil {
		m.diffErr = err.Error()
	}
	return m, nil
}

func (m model) updatePicker(k string) (tea.Model, tea.Cmd) {
	p := &m.picker
	vis := p.visible()

	switch k {
	case "esc":
		m.cur = pageTree
		return m, nil
	case "q":
		m.cur = pageTree
		return m, nil

	case "up", "k":
		if p.cursor > 0 {
			p.cursor--
		}
	case "down", "j":
		if p.cursor < len(vis)-1 {
			p.cursor++
		}
	case "g", "home":
		p.cursor = 0
	case "G", "end":
		p.cursor = max(0, len(vis)-1)

	case "backspace":
		if p.filter != "" {
			r := []rune(p.filter)
			p.filter = string(r[:len(r)-1])
			p.cursor, p.offset = 0, 0
		}

	case "enter", "right", "l":
		if len(vis) == 0 {
			return m, nil
		}
		it := vis[p.cursor]
		if p.editing == targetSource {
			m.base = it.value
		} else {
			m.head = it.value
		}
		return m.finishPick()

	default:
		// printable characters build a prefix filter
		if len(k) == 1 && k >= " " && k <= "~" {
			p.filter += k
			p.cursor, p.offset = 0, 0
		}
	}
	return m, nil
}

// ---------- diff page ----------

// openDiff switches to the diff page and starts an async load.
// Marking reviewed is immediate so the tree reflects it on return.
func (m *model) openDiff(n *TreeNode) tea.Cmd {
	m.cur = pageDiff
	m.clickRow, m.lastClick = -1, 0
	m.diffPath = n.Path
	m.diffFile = n.File
	m.diffOff = 0
	m.diffRaw, m.diffErr = "", ""
	m.diffLines = nil
	m.diffLoading = true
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
	base, head := m.base, m.head
	width := m.diffWidth()
	return func() tea.Msg {
		raw, err := fileDiff(base, head, path, full)
		if err != nil {
			return diffLoadedMsg{path: path, full: full, gen: gen, err: err}
		}
		return diffLoadedMsg{
			path: path, full: full, gen: gen, raw: raw,
			text: strings.Split(renderWithDelta(raw, width), "\n"),
		}
	}
}

// rerenderCmd re-renders the cached raw diff (after resize or mode toggle)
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
	m.diffRaw, m.diffErr, m.diffLoading = "", "", false
	m.diffLines = nil
	m.diffOff = 0
	m.diffPath, m.diffFile = "", nil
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

	// next/previous file, marking the one we leave
	case "n", "J":
		if m.diffFile != nil {
			m.diffFile.Reviewed = true
			m.syncReviewed()
		}
		return m, m.gotoAdjacentFile(1)
	case "N", "K":
		return m, m.gotoAdjacentFile(-1)

	case "x":
		if m.diffFile != nil {
			m.diffFile.Reviewed = !m.diffFile.Reviewed
			m.syncReviewed()
		}
	case "f":
		m.diffFull = !m.diffFull
		m.diffOff = 0
		return m, m.loadCmd(m.diffPath)
	}
	return m, nil
}

// gotoAdjacentFile jumps to the next/previous file in the visible list
func (m *model) gotoAdjacentFile(dir int) tea.Cmd {
	if m.diffPath == "" {
		return nil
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
		return nil
	}
	nx := idx + dir
	if nx < 0 || nx >= len(list) {
		return nil
	}
	m.cursor = positions[nx]
	return m.openDiff(list[nx])
}

func renderWithDelta(diff string, width int) string {
	if strings.TrimSpace(diff) == "" {
		return "(no changes)"
	}
	args := []string{"--paging=never", "--width", fmt.Sprint(width),
		// file and hunk headers are noise here: the title bar has the path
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

// ---------- layout ----------

const (
	hdrH  = 2 // title + rule
	footH = 2 // rule + footer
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
		return "loading…"
	}
	if m.showHelp {
		return m.viewHelp()
	}
	switch m.cur {
	case pageDiff:
		return m.viewDiff()
	case pagePicker:
		return m.viewPicker()
	}
	return m.viewTree()
}

// bar lays out left and right text on one line
func (m model) bar(left, right string) string {
	w := m.width
	rw := vw(right)
	left = clip(left, max(0, w-rw-1))
	return fill(left, max(0, w-rw)) + right
}

func (m model) rule() string { return fg(cGuide, strings.Repeat("─", m.width)) }

// refChipZones returns the column ranges occupied by the two ref chips in the
// header, so a click on the row can open the matching picker. Recomputed on
// every render because it depends on the rendered widths.
func (m model) refChipZones() (srcLo, srcHi, dstLo, dstHi int) {
	src := m.refChip(m.base, "source")
	arrow := fg(cDim, " → ")
	dst := m.refChip(m.head, "target")
	total := 1 + vw(src) + vw(arrow) + vw(dst) + 1 // leading/trailing space
	start := m.width - total + 1
	return start + 1, start + 1 + vw(src),
		start + 1 + vw(src) + vw(arrow), start + 1 + vw(src) + vw(arrow) + vw(dst)
}

// ---------- tree view ----------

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

	files, reviewed, noisy := m.counts()
	left := " " + bold(fg(cAccent, "diff-tui")) +
		fg(cDim, fmt.Sprintf("   %d files · %d reviewed", files, reviewed))
	if m.showAll && noisy > 0 {
		left += fg(cDim, fmt.Sprintf(" (%d generated)", noisy))
	}
	right := " " + m.refChip(m.base, "source") +
		fg(cDim, " → ") + m.refChip(m.head, "target") + " "

	hint := "↑↓ move  ⏎ open  space reviewed+next  x toggle  s source  t target  ? help"
	// Position plus the visible range, so scrolling doesn't need a scrollbar
	// column: the bar would change on every row during a scroll and defeat
	// the renderer's line reuse.
	pos := ""
	if len(m.rows) > 0 {
		bodyEnd := min(start+bodyH, len(m.rows))
		pos = fg(cDim, fmt.Sprintf(" %d/%d · rows %d-%d ",
			m.cursor+1, len(m.rows), start+1, bodyEnd))
	}

	return m.bar(left, right) + "\n" +
		m.rule() + "\n" +
		strings.Join(lines, "\n") + "\n" +
		m.rule() + "\n" +
		m.bar(fg(cDim, " "+hint), pos)
}

func (m model) counts() (files, reviewed, noisy int) {
	for _, f := range m.files {
		if f.IsNoisy {
			noisy++
			if !m.showAll {
				continue
			}
		}
		files++
		if f.Reviewed {
			reviewed++
		}
	}
	return
}

// renderRow draws one tree line
func (m model) renderRow(r row, selected bool, width int) string {
	var b lineBuilder

	// tree rails: depth columns of ancestry, then this row's branch
	if r.depth > 0 {
		for i := 0; i < r.depth-1; i++ {
			if r.more[i] {
				b.add(fg(cGuide, "│  "))
			} else {
				b.add("   ")
			}
		}
		if r.last {
			b.add(fg(cGuide, "└─ "))
		} else {
			b.add(fg(cGuide, "├─ "))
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
		// a directory whose files are all reviewed dims with them
		allReviewed := n.Files > 0 && n.Reviewed == n.Files
		dirColor := cDir
		if allReviewed {
			dirColor = cReviewed
		}
		b.add(fg(dirColor, icon))
		b.add(" ")
		if allReviewed {
			b.add(fg(dirColor, n.Name))
		} else {
			b.add(bold(fg(dirColor, n.Name)))
		}
		b.add(fg(cDim, "/"))

		// right: total when untouched, reviewed/total while in progress
		if n.Files > 0 {
			label := itoa(n.Files)
			color := cGuide
			switch {
			case allReviewed:
				label = fmt.Sprintf("%d/%d", n.Files, n.Files)
				color = cReviewed
			case n.Reviewed > 0:
				label = fmt.Sprintf("%d/%d", n.Reviewed, n.Files)
				color = cAccent
			}
			b.rightAlign(fg(color, label), width-1)
		}
	} else {
		f := n.File
		// reviewed and generated files share one dim tone; state is the colour
		dimmed := f.Reviewed || f.IsNoisy
		nameColor, iconColor := cBody, cBody
		if dimmed {
			if f.IsNoisy && !f.Reviewed {
				nameColor, iconColor = cNoisy, cNoisy
			} else {
				nameColor, iconColor = cReviewed, cReviewed
			}
		}
		b.add(fg(iconColor, iconFor(f.Path)))
		b.add(" ")

		st := statusOf(f)
		if dimmed {
			b.add(fg(iconColor, string(st)+" "))
		} else {
			b.add(fg(statusColor(f), string(st)+" "))
		}
		if !dimmed {
			switch st {
			case 'A':
				nameColor = cGreen
			case 'D':
				nameColor = cRed
			}
		}
		b.add(fg(nameColor, n.Name))

		if stat, sw := statOf(f); stat != "" {
			if dimmed {
				stat = faint(stripANSI(stat))
			}
			b.rightAlign(stat, width-1)
			_ = sw
		}
	}

	// Every row renders to exactly the terminal width whether selected or not.
	// bubbletea diffs frames line by line; a row whose width depended on
	// selection would change when the cursor left it and force a repaint of
	// the whole viewport.
	line := b.String()
	if pad := width - b.Width(); pad > 0 {
		line += strings.Repeat(" ", pad)
	}
	if selected {
		line = bgc(cSelBg, line)
	}
	return line
}

// statOf returns (coloured stat, visible width)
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

// ---------- diff view ----------

func (m model) viewDiff() string {
	bodyH := m.bodyHeight()
	w := m.width

	m.diffOff = clamp(m.diffOff, 0, max(0, len(m.diffLines)-1))
	end := min(len(m.diffLines), m.diffOff+bodyH)
	view := make([]string, 0, bodyH)
	for i := m.diffOff; i < end; i++ {
		view = append(view, clip(m.diffLines[i], w))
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
	if m.diffFull {
		left += fg(cAccent, "  [whole file]")
	} else {
		left += fg(cDim, "  [changed hunks]")
	}

	right := ""
	if s, _ := statOf(m.diffFile); s != "" {
		right = s + " "
	}

	tail := fg(cDim, " "+fmt.Sprintf("%d/%d ", min(m.diffOff+1, len(m.diffLines)), len(m.diffLines)))
	if m.diffLoading {
		tail = fg(cAccent, " rendering… ") + tail
	}

	hint := "↑↓ scroll  n/N file  f whole file/hunks  x reviewed  ← back"

	return m.bar(left, right) + "\n" +
		m.rule() + "\n" +
		strings.Join(view, "\n") + "\n" +
		m.rule() + "\n" +
		m.bar(fg(cDim, " "+hint), tail)
}

// ---------- picker view ----------

func (m model) viewPicker() string {
	bodyH := m.bodyHeight()
	w := m.width
	p := &m.picker
	vis := p.visible()

	if p.cursor < p.offset {
		p.offset = p.cursor
	}
	if p.cursor >= p.offset+bodyH {
		p.offset = p.cursor - bodyH + 1
	}

	lines := make([]string, 0, bodyH)
	for i := p.offset; i < len(vis) && len(lines) < bodyH; i++ {
		it := vis[i]
		selected := i == p.cursor

		var tag, label, right string
		switch it.kind {
		case refWorktree:
			tag = fg(cAccent, "tree ")
			label = fg(cBody, fill(clip(it.label, w-34), w-34))
			right = fg(cDim, it.short+"  "+it.when)
		case refBranch:
			mark := " "
			if it.head {
				mark = "*"
			}
			tag = fg(cDim, mark+"br  ")
			label = fg(cBody, fill(clip(it.label, w-34), w-34))
			right = fg(cDim, it.short+"  "+it.when)
		case refCommit:
			tag = fg(cDim, " cmt ")
			label = fg(cBody, fill(clip(it.short+"  "+it.label, w-34), w-34))
			right = fg(cDim, it.when)
		}

		line := fg(cDim, " ") + tag + " " + label + right
		line = fill(line, w)
		if selected {
			line = bgc(cSelBg, line)
		}
		lines = append(lines, line)
	}
	for len(lines) < bodyH {
		lines = append(lines, "")
	}

	which := "source"
	if p.editing == targetHead {
		which = "target"
	}
	title := " choose " + which + " "

	filter := ""
	if p.filter != "" {
		filter = fg(cAccent, "  /"+p.filter)
	}
	left := " " + bold(fg(cAccent, "diff-tui")) + fg(cDim, " › ") + fg(cBody, title) + filter

	cur := " " + m.refChip(m.base, "source") + fg(cDim, " → ") +
		m.refChip(m.head, "target") + " "
	hint := "↑↓ move  type to filter  ⏎ pick  esc back"

	return m.bar(left, cur) + "\n" +
		m.rule() + "\n" +
		strings.Join(lines, "\n") + "\n" +
		m.rule() + "\n" +
		m.bar(fg(cDim, " "+hint), fg(cDim, fmt.Sprintf(" %d/%d ", min(p.cursor+1, len(vis)), len(vis))))
}

// ---------- help ----------

func (m model) viewHelp() string {
	row := func(k, d string) string {
		return "   " + fg(cAccent, fill(k, 14)) + fg(cBody, d)
	}
	sec := func(t string) string { return "\n " + badge(t) }

	lines := []string{
		" " + bold(fg(cAccent, "diff-tui")) + fg(cDim, "  keys"),
		m.rule(),
		sec("tree"),
		row("↑↓ j k", "move"),
		row("⏎ l →", "open diff / expand directory"),
		row("h ←", "collapse / go to parent"),
		row("space", "mark reviewed, jump to next file"),
		row("x", "toggle reviewed"),
		row("tab", "fold the current directory"),
		row("a", "show generated files"),
		row("s", "choose source ref"),
		row("t", "choose target ref"),
		row("r", "reload change list"),
		sec("diff"),
		row("↑↓ / ctrl+d u", "scroll"),
		row("n N", "next / previous file"),
		row("f", "whole file vs changed hunks"),
		row("x", "toggle reviewed"),
		row("esc", "back to tree"),
		sec("everywhere"),
		row("?", "this help"),
		row("q", "quit"),
	}
	for len(lines) < m.height-2 {
		lines = append(lines, "")
	}
	return strings.Join(lines[:m.height-2], "\n") + "\n" + m.rule() + "\n" +
		fg(cDim, " press any key to close")
}

func badge(s string) string { return fg(cDim, "── "+s+" ") }

// ---------- mouse ----------

const doubleClickMs = 400

func (m model) handleMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	switch m.cur {
	case pagePicker:
		vis := m.picker.visible()
		if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonWheelUp {
			if m.picker.cursor > 0 {
				m.picker.cursor--
			}
			return m, nil
		}
		if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonWheelDown {
			if m.picker.cursor < len(vis)-1 {
				m.picker.cursor++
			}
			return m, nil
		}
		if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonLeft {
			if row := msg.Y - 3; row >= 0 && m.picker.offset+row < len(vis) {
				idx := m.picker.offset + row
				if idx == m.picker.cursor {
					// second click on the selected row commits it
					it := vis[idx]
					if m.picker.editing == targetSource {
						m.base = it.value
					} else {
						m.head = it.value
					}
					return m.finishPick()
				}
				m.picker.cursor = idx
			}
			return m, nil
		}
		return m, nil

	case pageDiff:
		if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonWheelDown {
			m.scrollDiff(3)
		}
		if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonWheelUp {
			m.scrollDiff(-3)
		}
		return m, nil
	}

	// tree page
	if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonLeft && msg.Y == 0 {
		lo, hi, dlo, dhi := m.refChipZones()
		if msg.X >= lo && msg.X < hi {
			m.picker = newPicker(m.base, m.head, targetSource)
			m.cur = pagePicker
			return m, nil
		}
		if msg.X >= dlo && msg.X < dhi {
			m.picker = newPicker(m.base, m.head, targetHead)
			m.cur = pagePicker
			return m, nil
		}
		return m, nil
	}
	if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonWheelDown {
		m.cursor = min(m.cursor+3, max(0, len(m.rows)-1))
		return m, nil
	}
	if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonWheelUp {
		m.cursor = max(0, m.cursor-3)
		return m, nil
	}
	if msg.Action != tea.MouseActionPress || msg.Button != tea.MouseButtonLeft {
		return m, nil
	}

	row := m.offset + msg.Y - 3
	if row < 0 || row >= len(m.rows) {
		return m, nil
	}
	n := m.rows[row].node

	// double click on the same row opens it
	if row == m.clickRow && m.lastClick > 0 &&
		time.Since(time.UnixMilli(m.lastClick)) < doubleClickMs*time.Millisecond {
		m.cursor = row
		m.clickRow = -1
		if n.IsDir {
			n.Expanded = !n.Expanded
			m.refreshRows()
			return m, nil
		}
		return m, m.openDiff(n)
	}
	m.clickRow = row
	m.lastClick = time.Now().UnixMilli()
	m.cursor = row
	return m, nil
}

// ---------- helpers ----------

// refChip renders one end of the comparison as a clickable-looking chip.
// Clicking it opens the picker for that side (handled in handleMouse).
func (m model) refChip(ref, which string) string {
	label := m.baseLbl
	if which == "target" {
		label = m.headLbl
	}
	if label == "" && ref != "" {
		label = ref // fall back to the raw ref, never a subprocess
	}
	// source has no meaningful "working tree" state, so an empty source
	// means "not set" rather than a tree diff
	if ref == "" && which == "source" {
		label = "unset"
	}
	color := cAccent
	if which == "target" && ref == "" {
		color = cReviewed // the default target is unremarkable
	}
	return fg(cDim, "‹") + underline(fg(color, label)) + fg(cDim, "›")
}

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

// stripANSI removes ANSI sequences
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
