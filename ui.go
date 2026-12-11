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
	pagePicker
)

// ---------- ref picker ----------

// Which end of the comparison the picker is editing.
type pickTarget int

const (
	targetSource pickTarget = iota
	targetHead
)

// Which list is on screen.
type pickStage int

const (
	stageTargets pickStage = iota // choose source or target, then a ref
	stageRefs                     // choose a branch
	stageCommits                  // choose a commit on that branch
)

type pickerState struct {
	stage    pickStage
	editing  pickTarget
	branches []branchEntry
	commits  []commitEntry
	branch   string
	cursor   int
	offset   int
	// stageTargets rows
	rows []pickRow
}

type pickRow struct {
	label string
	value string
	note  string
}

func (p *pickerState) count() int {
	switch p.stage {
	case stageRefs:
		if p.editing == targetHead {
			return len(p.branches) + 1 // +1 for "working tree"
		}
		return len(p.branches)
	case stageCommits:
		return len(p.commits) + 1 // +1 for "use branch tip"
	}
	return len(p.rows)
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
	diffXOff    int
	diffFull    bool // whole file vs changed hunks only
	diffLoading bool
	diffErr     string
	diffGen     int // guards against stale async results

	picker pickerState
	quit   bool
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
	return nil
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

	switch m.cur {
	case pagePicker:
		return m.updatePicker(k)
	case pageDiff:
		switch k {
		case "esc", "q", "left", "h":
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
			return m, m.openDiff(cur)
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
			cur.File.Reviewed = !cur.File.Reviewed
			m.syncReviewed()
		}

	case "s":
		if cur != nil && !cur.IsDir && cur.File != nil {
			cur.File.Reviewed = true
			m.syncReviewed()
			m.nextFile()
		}
	case "a":
		m.showAll = !m.showAll
		m.rebuild()

	case "b":
		m.picker = newPicker(m.base, m.head)
		m.cur = pagePicker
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

// newPicker opens on the source/target chooser, showing what each side is now.
func newPicker(source, head string) pickerState {
	p := pickerState{stage: stageTargets}
	headLabel := head
	if headLabel == "" {
		headLabel = "working tree"
	}
	p.rows = []pickRow{
		{label: "Source", value: source, note: "diff from this"},
		{label: "Target", value: headLabel, note: "diff to this"},
	}
	return p
}

// finishPick closes the picker and reloads the change list
func (m model) finishPick() (tea.Model, tea.Cmd) {
	m.cur = pageTree
	m.cursor = 0
	if err := m.reload(); err != nil {
		m.diffErr = err.Error()
	}
	return m, nil
}

func (p pickerState) current() string {
	if p.stage == stageTargets {
		return p.rows[p.cursor].value
	}
	if p.stage == stageCommits && p.cursor > 0 {
		return p.commits[p.cursor-1].Short
	}
	return p.branch
}

func (m model) updatePicker(k string) (tea.Model, tea.Cmd) {
	p := &m.picker
	switch k {
	case "esc":
		switch p.stage {
		case stageCommits:
			p.stage = stageRefs
		case stageRefs:
			p.stage = stageTargets
		default:
			m.cur = pageTree
		}
		p.cursor, p.offset = 0, 0
		return m, nil
	case "q":
		m.cur = pageTree
		return m, nil
	case "up", "k":
		if p.cursor > 0 {
			p.cursor--
		}
	case "down", "j":
		if p.cursor < p.count()-1 {
			p.cursor++
		}
	case "g", "home":
		p.cursor = 0
	case "G", "end":
		p.cursor = max(0, p.count()-1)

	case "enter", "right", "l":
		if p.count() == 0 {
			return m, nil
		}
		switch p.stage {
		case stageTargets:
			p.editing = targetSource
			if p.cursor == 1 {
				p.editing = targetHead
			}
			p.branches = listBranches()
			p.stage = stageRefs
			p.cursor, p.offset = 0, 0
			return m, nil

		case stageRefs:
			// target list starts with "working tree", which is the default
			if p.editing == targetHead {
				if p.cursor == 0 {
					m.head = ""
					return m.finishPick()
				}
				p.branch = p.branches[p.cursor-1].Name
			} else {
				p.branch = p.branches[p.cursor].Name
			}
			p.commits = listCommits(p.branch, 60)
			p.stage = stageCommits
			p.cursor, p.offset = 0, 0
			return m, nil

		case stageCommits:
			// row 0 is the branch tip; the rest pin a specific commit
			val := p.branch
			if p.cursor > 0 {
				val = p.commits[p.cursor-1].Short
			}
			if p.editing == targetSource {
				m.base = val
			} else {
				m.head = val
			}
			return m.finishPick()
		}
	}
	return m, nil
}

// ---------- diff page ----------

// openDiff switches to the diff page and starts an async load.
// Marking reviewed is immediate so the tree reflects it on return.
func (m *model) openDiff(n *TreeNode) tea.Cmd {
	m.cur = pageDiff
	m.diffPath = n.Path
	m.diffFile = n.File
	m.diffOff, m.diffXOff = 0, 0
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
	m.diffOff, m.diffXOff = 0, 0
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
	case "l", "right":
		m.diffXOff += 4
	case "H":
		m.diffXOff = max(0, m.diffXOff-8)
	case "s", "n", "J":
		if m.diffFile != nil {
			m.diffFile.Reviewed = true
			m.syncReviewed()
		}
		return m, m.gotoAdjacentFile(1)
	case "N", "K":
		return m, m.gotoAdjacentFile(-1)
	case "u":
		if m.diffFile != nil {
			m.diffFile.Reviewed = false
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
	right := fg(cDim, " "+m.refLabel()+" ")

	hint := "↑↓ move  ⏎ open  ←→ fold  space mark  s next  a all  b source/target  esc quit"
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
		ln := m.diffLines[i]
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
	if m.diffXOff > 0 {
		tail = fg(cAccent, fmt.Sprintf(" →%d ", m.diffXOff)) + tail
	}

	hint := "↑↓ scroll  f whole file/hunks  n/N file  l/H pan  u unseen  ← back"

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

	count := p.count()
	if p.cursor < p.offset {
		p.offset = p.cursor
	}
	if p.cursor >= p.offset+bodyH {
		p.offset = p.cursor - bodyH + 1
	}

	lines := make([]string, 0, bodyH)
	for i := p.offset; i < count && len(lines) < bodyH; i++ {
		selected := i == p.cursor
		var line string
		switch p.stage {
		case stageTargets:
			r := p.rows[i]
			line = fg(cDim, " ") + fg(cAccent, fill(r.label+" ", 8)) +
				fg(cBody, fill(clip(r.value, w-30), w-30)) + fg(cDim, r.note)

		case stageRefs:
			if p.editing == targetHead && i == 0 {
				line = fg(cDim, "   ") + fg(cAccent, "working tree") +
					fg(cDim, "  (default: uncommitted changes only)")
				break
			}
			idx := i
			if p.editing == targetHead {
				idx--
			}
			b := p.branches[idx]
			mark := " "
			if b.Current {
				mark = "*"
			}
			line = fg(cDim, " "+mark+" ") + fg(cBody, fill(clip(b.Name, w-30), w-30)) +
				fg(cDim, b.When)

		case stageCommits:
			if i == 0 {
				line = fg(cDim, "   ") + fg(cAccent, "use tip of "+p.branch)
			} else {
				c := p.commits[i-1]
				line = fg(cDim, "   "+c.Short+"  ") +
					fg(cBody, clip(c.Subject, w-32)) + fg(cDim, "  "+c.When)
			}
		}
		line = fill(clip(line, w), w)
		if selected {
			line = bgc(cSelBg, line)
		}
		lines = append(lines, line)
	}
	for len(lines) < bodyH {
		lines = append(lines, "")
	}

	title := " set source or target "
	switch p.stage {
	case stageRefs:
		which := "source"
		if p.editing == targetHead {
			which = "target"
		}
		title = " " + which + ": branch "
	case stageCommits:
		title = " " + p.branch + ": commit "
	}

	head := m.head
	if head == "" {
		head = "working tree"
	}
	cur := fg(cDim, "source "+m.base+"  →  target "+head+" ")

	left := " " + bold(fg(cAccent, "diff-tui")) + fg(cDim, " › ") + fg(cBody, title)

	hint := "↑↓ move  ⏎ pick  esc back"

	return m.bar(left, cur) + "\n" +
		m.rule() + "\n" +
		strings.Join(lines, "\n") + "\n" +
		m.rule() + "\n" +
		m.bar(fg(cDim, " "+hint), fg(cDim, fmt.Sprintf(" %d/%d ", p.cursor+1, max(1, count))))
}

// ---------- helpers ----------

// refLabel renders the comparison as "source → target".
func (m model) refLabel() string {
	target := m.head
	if target == "" {
		target = "working tree"
	}
	if m.base == "" {
		return "→ " + target
	}
	return m.base + " → " + target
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
