package main

import (
	"fmt"
	"os/exec"
	"sort"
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

type refItem struct {
	kind    int
	ref     Ref    // the value this row selects
	subject string // commit subject, empty for branches
	author  string // commit author, empty for branches
	when    string
	head    bool // branch currently checked out
}

const (
	refWorktree = iota
	refBranch
	refCommit
)

// Two columns: branches on the left, the selected branch's commits on the
// right. This is the shape of every git UI people already know, so nothing
// needs to be learned about how refs are nested.
type pickerState struct {
	editing pickTarget
	col     int // 0 = branches, 1 = commits

	branches  []refItem
	commits   []refItem
	bcursor   int
	ccursor   int
	boffset   int
	coffset   int
	branch    string // branch whose commits are shown
	filter    string // applies to the branch column
	searching bool   // true while typing a filter
}

// visibleBranches applies the query as a fuzzy match: the characters must
// appear in order, but not adjacently. "rtw" finds "origin/feature/retro_review-workflow".
// Matches are ordered by how early and how tightly they match.
func (p *pickerState) visibleBranches() []refItem {
	if p.filter == "" {
		return p.branches
	}
	type scored struct {
		it    refItem
		score int
	}
	var hits []scored
	for _, it := range p.branches {
		if sc, ok := fuzzyScore(it.ref.Branch, p.filter); ok {
			hits = append(hits, scored{it, sc})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].score < hits[j].score })
	out := make([]refItem, len(hits))
	for i, h := range hits {
		out[i] = h.it
	}
	return out
}

// fuzzyScore reports whether every rune of query appears in s in order, and
// returns a cost that prefers earlier and more contiguous matches.
func fuzzyScore(s, query string) (int, bool) {
	low := strings.ToLower(s)
	q := strings.ToLower(query)
	pos := 0
	score := 0
	lastHit := -2
	for _, qr := range q {
		idx := strings.IndexRune(low[pos:], qr)
		if idx < 0 {
			return 0, false
		}
		abs := pos + idx
		score += abs // later matches cost more
		if abs != lastHit+1 {
			score += 4 // a gap costs more than an early match
		}
		lastHit = abs
		pos = abs + 1
	}
	return score, true
}

func (p *pickerState) cursor() *int {
	if p.col == 0 {
		return &p.bcursor
	}
	return &p.ccursor
}

func (p *pickerState) offset() *int {
	if p.col == 0 {
		return &p.boffset
	}
	return &p.coffset
}

func (p *pickerState) list() []refItem {
	if p.col == 0 {
		return p.visibleBranches()
	}
	return p.commits
}

func newPicker(source, target Ref, side pickTarget) pickerState {
	p := pickerState{editing: side}

	cur := ""
	for _, b := range listBranches() {
		if b.Current {
			cur = b.Name
		}
		p.branches = append(p.branches, refItem{
			kind: refBranch,
			ref:  Ref{Branch: b.Name, Short: b.Short},
			when: b.When, head: b.Current,
		})
	}

	// Open on the branch this side remembers. A commit reached from several
	// branches reopens on the one it was chosen on, which is why Ref carries
	// the branch and not just the hash.
	want := source
	if side == targetHead {
		want = target
	}
	matched := false
	for i, it := range p.branches {
		if it.kind == refBranch && it.ref.Branch == want.Branch {
			p.bcursor = i
			matched = true
			break
		}
	}
	// No remembered branch: fall back to the checked-out one.
	if !matched && cur != "" {
		for i, it := range p.branches {
			if it.kind == refBranch && it.ref.Branch == cur {
				p.bcursor = i
				break
			}
		}
	}

	p.loadCommits()
	// If this side is a specific commit, open with the focus already in the
	// commit column on that row, so the picker shows where you are.
	if want.Commit != "" {
		for i, c := range p.commits {
			if c.ref.Commit == want.Commit {
				p.ccursor = i
				p.col = 1
				break
			}
		}
	}
	return p
}

// loadCommits refreshes the right column for the branch under the left cursor.
func (p *pickerState) loadCommits() {
	p.commits = nil
	p.ccursor, p.coffset = 0, 0
	vis := p.visibleBranches()
	if p.bcursor < 0 || p.bcursor >= len(vis) {
		p.branch = "" // the header must not keep naming the previous branch
		return
	}
	it := vis[p.bcursor]
	branch := it.ref.Branch
	if it.kind == refWorktree {
		// The tree row lists HEAD's commits underneath.
		branch = headBranchName()
	}
	if branch == "" {
		return
	}
	p.branch = branch
	// The target's default is the working tree, which is not a branch, so it
	// cannot live in the branch column. It sits at the top of the commit
	// column as the "no commit pinned" option.
	if p.editing == targetHead && branch == headBranchName() {
		p.commits = append(p.commits, refItem{kind: refWorktree, ref: Ref{}})
	}
	for _, c := range listCommits(branch, 80) {
		p.commits = append(p.commits, refItem{
			kind:    refCommit,
			ref:     Ref{Branch: branch, Commit: c.Hash, Short: c.Short},
			subject: c.Subject,
			author:  c.Author,
			when:    c.When,
		})
	}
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
	source   Ref    // what we diff from
	target   Ref    // what we diff to (zero value = working tree)
	headName string // checked-out branch, resolved once per reload
	headHash string // its abbreviated commit
	files    []FileEntry
	tree     []*TreeNode
	rows     []row
	cursor   int
	offset   int
	width    int
	height   int
	showAll  bool

	// diff page
	cur         page
	diffPath    string
	diffFile    *FileEntry
	diffRaw     string
	diffLines   []string
	diffOff     int
	diffFull    bool // whole file vs changed hunks only
	diffLoading bool
	listErr     string // the change list failed to load; shown on the tree
	diffGen     int    // guards against stale async results

	picker    pickerState
	showHelp  bool
	helpOff   int
	clickRow  int // row index of last click, for double-click detection
	clickCol  int // column of last click; left and right rows must not collide
	lastClick int64
	quit      bool
}

func newModel(base string) (model, error) {
	m := model{source: Ref{Branch: base}}
	if err := m.reload(); err != nil {
		return model{}, err
	}
	return m, nil
}

// reload re-reads the change list for the current refs, keeping review marks
func (m *model) reload() error {
	files, err := listChanged(m.source.rev(), m.target.rev())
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
	m.source = m.source.resolved()
	m.target = m.target.resolved()
	m.headName, m.headHash = headBranchName(), headShort()
	m.files = files
	m.listErr = ""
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

// reloadAndNotify re-reads the change list, surfacing any git error in the
// diff pane's error slot where the footer can show it.
func (m *model) reloadAndNotify() tea.Cmd {
	if err := m.reload(); err != nil {
		m.listErr = err.Error()
	}
	return nil
}

// calcViewport returns the first visible row for the current cursor without
// mutating anything. View() runs on a copy of the model, so it must not write
// through a pointer expecting the change to survive; the mouse handlers call
// syncViewport instead, which does persist.
func (m model) calcViewport() int {
	bodyH := m.bodyHeight()
	start := m.offset
	if m.cursor < start {
		start = m.cursor
	}
	if m.cursor >= start+bodyH {
		start = m.cursor - bodyH + 1
	}
	return start
}

// syncViewport persists the viewport after the cursor or size changed. It
// must run in Update, not View: a click that arrives before the next repaint
// would otherwise read the offset from before the scroll and select the wrong
// row.
func (m *model) syncViewport() {
	m.offset = m.calcViewport()
}

func (m *model) refreshRows() {
	m.rows = m.rows[:0]
	visibleRows(m.tree, 0, nil, &m.rows)
	m.cursor = clamp(m.cursor, 0, max(0, len(m.rows)-1))
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	nm, cmd := m.update(msg)
	if mm, ok := nm.(model); ok && mm.cur == pageTree {
		mm.syncViewport()
		nm = mm
	}
	return nm, cmd
}

func (m model) update(msg tea.Msg) (tea.Model, tea.Cmd) {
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
			m.diffLines = []string{"diff failed: " + msg.err.Error()}
			return m, nil
		}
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
		return m.updateHelp(k)
	}
	if k == "?" {
		m.showHelp = true
		m.helpOff = 0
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
		// Toggle only. Advancing to the next file is what n/N in the diff
		// page is for; doing it here surprised people who wanted to unmark
		// the row they were on.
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
		m.picker = newPicker(m.source, m.target, targetSource)
		m.showHelp = false
		m.cur = pagePicker
	case "t":
		m.picker = newPicker(m.source, m.target, targetHead)
		m.showHelp = false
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

// ---------- picker page ----------

// finishPick closes the picker and reloads the change list
func (m model) finishPick() (tea.Model, tea.Cmd) {
	m.cur = pageTree
	m.cursor = 0
	if err := m.reload(); err != nil {
		m.listErr = err.Error()
	}
	return m, nil
}

func (m model) updatePicker(k string) (tea.Model, tea.Cmd) {
	p := &m.picker
	cur := p.cursor()
	off := p.offset()
	list := p.list()

	// In search mode only control keys act as commands. Everything else that
	// can be typed belongs in the query, otherwise "/s" would switch sides
	// instead of searching for a branch containing "s".
	if p.searching && len(k) == 1 && k[0] >= 0x20 && k[0] < 0x7f {
		p.filter += k
		p.bcursor, p.boffset = 0, 0
		p.loadCommits()
		return m, nil
	}

	switch k {
	case "esc", "q":
		if p.searching {
			p.searching = false
			p.filter = ""
			p.bcursor, p.boffset = 0, 0
			p.loadCommits()
			return m, nil
		}
		m.cur = pageTree
		return m, nil

	// jump straight to the other side from inside the picker
	case "s":
		if p.editing != targetSource {
			m.picker = newPicker(m.source, m.target, targetSource)
		}
		return m, nil
	case "t":
		if p.editing != targetHead {
			m.picker = newPicker(m.source, m.target, targetHead)
		}
		return m, nil

	case "tab", "left", "right", "h", "l":
		p.col = 1 - p.col
		return m, nil

	case "up", "k":
		if *cur > 0 {
			*cur--
			if p.col == 0 {
				p.loadCommits()
			}
		}
	case "down", "j":
		if *cur < len(list)-1 {
			*cur++
			if p.col == 0 {
				p.loadCommits()
			}
		}
	case "g", "home":
		*cur = 0
		if p.col == 0 {
			p.loadCommits()
		}
	case "G", "end":
		*cur = max(0, len(list)-1)
		if p.col == 0 {
			p.loadCommits()
		}

	case "backspace":
		if p.searching && p.filter != "" {
			r := []rune(p.filter)
			p.filter = string(r[:len(r)-1])
			p.bcursor, *off = 0, 0
			p.loadCommits()
		}

	case "/":
		// Search is explicit. Treating every stray byte as filter input let
		// terminal escape fragments (from a wheel event the terminal failed
		// to translate) corrupt the list.
		p.searching = true
		p.col = 0
		p.filter = ""
		p.bcursor, p.boffset = 0, 0
		p.loadCommits()

	case "enter":
		if len(list) == 0 {
			return m, nil
		}
		var chosen Ref
		if p.col == 0 {
			// A branch row picks the branch itself, i.e. its tip. Users
			// comparing two branches expect this to finish the choice;
			// forcing a trip through the commit column meant the branch could
			// never be selected on its own, and picking the wrong row there
			// produced an empty diff with no hint why.
			chosen = list[*cur].ref
		} else {
			chosen = p.commits[*cur].ref
		}
		if p.editing == targetSource {
			// the source has no working-tree option, so this is always a commit
			m.source = chosen
		} else {
			// an empty Ref means "uncommitted changes on HEAD", the default
			m.target = chosen
		}
		return m.finishPick()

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
	m.diffRaw = ""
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
	base, head := m.source.rev(), m.target.rev()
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
	m.diffRaw, m.diffLoading = "", false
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

	// next/previous file; the file we leave stays marked, since opening it
	// already marked it
	case "n", "J":
		return m, m.gotoAdjacentFile(1)
	case "N", "K":
		return m, m.gotoAdjacentFile(-1)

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
	if right == "" {
		return fill(clip(left, w), w)
	}
	rw := vw(right)
	left = clip(left, max(0, w-rw-2))
	return fill(left, max(0, w-rw-1)) + right + " "
}

func (m model) rule() string { return fg(theme.Rule, strings.Repeat("─", m.width)) }

// pageTitle is the left half of every page's title bar. Segments are joined
// with one separator so the pages share a rhythm: app › page › detail.
func (m model) pageTitle(segs ...string) string {
	title := " " + bold(fg(theme.Accent, "diffwalk"))
	for _, seg := range segs {
		if seg == "" {
			continue
		}
		title += fg(theme.Faint, " › ") + fg(theme.Body, seg)
	}
	return title
}

// scaffold assembles a page. Every page uses it, so the chrome — title bar,
// separators, footer, and their heights — cannot drift apart.
//
// The body is forced to exactly bodyHeight() lines. A page that returned one
// line too many would push the lower rule and footer down, which is visible
// as a jump when switching pages.
func (m model) scaffold(title, right, body, hint, tail string) string {
	bodyH := m.bodyHeight()
	lines := strings.Split(body, "\n")
	if len(lines) != bodyH {
		fixed := make([]string, bodyH)
		for i := range fixed {
			if i < len(lines) {
				fixed[i] = lines[i]
			}
		}
		lines = fixed
	}
	// Pad every body row to the full width. A short row leaves whatever the
	// previous frame put there, which shows up as leftover text — most often
	// a truncated CJK line from another page.
	// clip then fill would measure the line twice with ansi.StringWidth,
	// a grapheme pass each time. Measure once and act on the result.
	for i, ln := range lines {
		lines[i] = fitWidth(ln, m.width)
	}

	hintLine := fg(theme.Dim, " "+hint)
	if tail != "" {
		hintLine = m.bar(hintLine, fg(theme.Dim, tail))
	} else {
		hintLine = fill(hintLine, m.width)
	}
	return m.bar(title, right) + "\n" +
		m.rule() + "\n" +
		strings.Join(lines, "\n") + "\n" +
		m.rule() + "\n" +
		hintLine
}

// refChipZones returns the column ranges occupied by the two ref chips in the
// header, so a click on the row can open the matching picker. Recomputed on
// every render because it depends on the rendered widths.
func (m model) refChipZones() (srcLo, srcHi, dstLo, dstHi int) {
	src := m.refChip(m.source, "source")
	arrow := fg(theme.Dim, " → ")
	dst := m.refChip(m.target, "target")
	total := 1 + vw(src) + vw(arrow) + vw(dst) + 1 // leading/trailing space
	start := m.width - total + 1
	return start + 1, start + 1 + vw(src),
		start + 1 + vw(src) + vw(arrow), start + 1 + vw(src) + vw(arrow) + vw(dst)
}

// headerChips renders both ends. When the picker is open, the side being
// edited is boxed so the click has visible feedback.
func (m model) headerChips() string {
	src := m.refChipStyled(m.source, "source")
	dst := m.refChipStyled(m.target, "target")
	return src + fg(theme.Dim, " → ") + dst
}

func (m model) refChipStyled(ref Ref, which string) string {
	chip := m.refChip(ref, which)
	if m.cur != pagePicker {
		return chip
	}
	active := (which == "source" && m.picker.editing == targetSource) ||
		(which == "target" && m.picker.editing == targetHead)
	if !active {
		return chip
	}
	return bgc(theme.SelBg, chip)
}

// ---------- tree view ----------

func (m model) viewTree() string {
	bodyH := m.bodyHeight()
	w := m.width

	start := m.calcViewport()

	lines := make([]string, 0, bodyH)
	// project root line
	root := " " + bold(fg(theme.Accent, projectName()+"/"))
	lines = append(lines, fill(root, w))
	if m.listErr != "" {
		// The list could not be read. Say so instead of leaving a stale or
		// empty tree that looks like the app has nothing to show.
		lines = append(lines, fill("   "+fg(theme.Deleted, "git failed: ")+
			fg(theme.Body, m.listErr), w))
	}
	if len(m.rows) == 0 && m.listErr == "" {
		// A blank pane is indistinguishable from a hung app, and the hidden
		// case is worse: there is something to see, it is just filtered out.
		lines = append(lines, centerBlock(m.emptyTreeLines(), w, bodyH-1)...)
	}
	for i := start; i < len(m.rows) && len(lines) < bodyH; i++ {
		lines = append(lines, m.renderRow(m.rows[i], i == m.cursor, w))
	}
	for len(lines) < bodyH {
		lines = append(lines, "")
	}

	files, reviewed, noisy := m.counts()
	stats := fmt.Sprintf("%d files · %d reviewed", files, reviewed)
	if m.showAll && noisy > 0 {
		stats += fmt.Sprintf(" (%d generated)", noisy)
	}

	hint := "↑↓ move  ⏎ open  space toggle reviewed  s source  t target  ? help"
	// Position plus the visible range, so scrolling doesn't need a scrollbar
	// column: the bar would change on every row during a scroll and defeat
	// the renderer's line reuse.
	pos := ""
	if len(m.rows) > 0 {
		bodyEnd := min(start+bodyH, len(m.rows))
		pos = fmt.Sprintf(" %d/%d · rows %d-%d ", m.cursor+1, len(m.rows), start+1, bodyEnd)
	}

	title := m.pageTitle("tree", stats)
	return m.scaffold(title, m.headerChips(),
		strings.Join(lines, "\n"), hint, pos)
}

// emptyTreeLines explains why the tree has no rows. "Nothing changed" and
// "everything changed is filtered out" look the same on screen otherwise.
func (m model) emptyTreeLines() []string {
	hidden := 0
	for _, f := range m.files {
		if f.IsNoisy {
			hidden++
		}
	}
	if len(m.files) == 0 {
		return []string{
			fg(theme.Body, "no changes"),
			fg(theme.Dim, m.source.Label()+" → "+m.target.Label()),
			fg(theme.Faint, "s choose another source · t choose another target · r reload"),
		}
	}
	head := fmt.Sprintf("only generated files changed (%d hidden)", hidden)
	return []string{
		fg(theme.Body, head),
		fg(theme.Dim, "go.sum, generated code and test-only files are filtered out"),
		fg(theme.Faint, "a include them · s or t pick another ref"),
	}
}

// centerBlock pads a short block of lines with blank rows above and below,
// and centres each line horizontally.
func centerBlock(lines []string, width, height int) []string {
	out := make([]string, 0, height)
	top := max(0, (height-len(lines))/2)
	for i := 0; i < top; i++ {
		out = append(out, "")
	}
	for _, ln := range lines {
		pad := max(0, (width-widthOf(ln))/2)
		out = append(out, strings.Repeat(" ", pad)+ln)
	}
	for len(out) < height {
		out = append(out, "")
	}
	return out[:height]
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
	// Every row is one level deeper than its tree depth because the project
	// name occupies the root line above.
	for i := 0; i < r.depth; i++ {
		if r.more[i] {
			b.add(fg(theme.Guide, "│  "))
		} else {
			b.add("   ")
		}
	}
	if r.last {
		b.add(fg(theme.Guide, "└─ "))
	} else {
		b.add(fg(theme.Guide, "├─ "))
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
		dirColor := theme.Dir
		if allReviewed {
			dirColor = theme.Reviewed
		}
		b.add(fg(dirColor, icon))
		b.add(" ")
		if allReviewed {
			b.add(fg(dirColor, n.Name))
		} else {
			b.add(bold(fg(dirColor, n.Name)))
		}
		b.add(fg(theme.Dim, "/"))

		// right: total when untouched, reviewed/total while in progress
		if n.Files > 0 {
			label := itoa(n.Files)
			color := theme.Guide
			switch {
			case allReviewed:
				label = fmt.Sprintf("%d/%d", n.Files, n.Files)
				color = theme.Reviewed
			case n.Reviewed > 0:
				label = fmt.Sprintf("%d/%d", n.Reviewed, n.Files)
				color = theme.Accent
			}
			b.rightAlign(fg(color, label), width-1)
		}
	} else {
		f := n.File
		// reviewed and generated files share one dim tone; state is the colour
		dimmed := f.Reviewed || f.IsNoisy
		nameColor, iconColor := theme.Body, theme.Body
		if dimmed {
			if f.IsNoisy && !f.Reviewed {
				nameColor, iconColor = theme.Noisy, theme.Noisy
			} else {
				nameColor, iconColor = theme.Reviewed, theme.Reviewed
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
				nameColor = theme.Added
			case 'D':
				nameColor = theme.Deleted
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
		line = bgc(theme.SelBg, line)
	}
	return line
}

// statOf returns (coloured stat, visible width)
func statOf(f *FileEntry) (string, int) {
	if f.IsBinary {
		return fg(theme.Dim, "bin"), 3
	}
	if f.IsDeleted {
		return fg(theme.Deleted, "D"), 1
	}
	var parts []string
	plain := 0
	if f.Added > 0 {
		s := "+" + itoa(f.Added)
		parts = append(parts, fg(theme.Added, s))
		plain += len(s)
	}
	if f.Deleted > 0 {
		s := "-" + itoa(f.Deleted)
		if len(parts) > 0 {
			parts = append(parts, " ")
			plain++
		}
		parts = append(parts, fg(theme.Deleted, s))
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
			fg(theme.Body, "no changes in this file"),
			fg(theme.Dim, m.diffDetail()+" · "+m.diffMode()),
			fg(theme.Faint, "f switch whole file / changed hunks"),
		}, w, bodyH)...)
	} else {
		for i := m.diffOff; i < end; i++ {
			view = append(view, clip(m.diffLines[i], w))
		}
		for len(view) < bodyH {
			view = append(view, "")
		}
	}

	detail := m.diffDetail()
	mode := m.diffMode()

	// the diff page keeps the same right-hand ref chips as every other page;
	// the file's own +/- counts go to the footer instead
	tail := ""
	if s, _ := statOf(m.diffFile); s != "" {
		tail = stripANSI(s) + "  "
	}
	tail += fmt.Sprintf("%d/%d ", min(m.diffOff+1, len(m.diffLines)), len(m.diffLines))
	if m.diffLoading {
		tail = "rendering…  " + tail
	}

	hint := "↑↓ scroll  n/N file  f whole file/hunks  ← back"

	return m.scaffold(m.pageTitle("diff", detail, mode), m.headerChips(),
		strings.Join(view, "\n"), hint, tail)
}

// diffDetail is the file's status and path, e.g. "M app/a.go".
func (m model) diffDetail() string {
	if m.diffFile != nil {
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

// ---------- picker view ----------

// branchLabel renders a branch name, colouring the remote prefix and the
// local name separately so "origin/x" reads as a remote branch rather than a
// strange local one.
func branchLabel(name string, current bool) string {
	nameColor := theme.Body
	if current {
		nameColor = theme.Accent
	}
	if remote, rest, ok := strings.Cut(name, "/"); ok && isRemote(remote) {
		return italic(fg(theme.Faint, remote+"/")) + fg(nameColor, rest)
	}
	return fg(nameColor, name)
}

// isRemote reports whether a path prefix is a configured remote name.
func isRemote(name string) bool {
	for _, r := range remotes {
		if r == name {
			return true
		}
	}
	return false
}

// currentSide is the ref this picker is editing, for highlighting.
func (m model) currentSideRef() Ref {
	if m.picker.editing == targetSource {
		return m.source
	}
	return m.target
}

func (m model) currentSideBranch() string { return m.currentSideRef().Branch }
func (m model) currentSideCommit() string { return m.currentSideRef().Commit }

// effectiveCommit resolves what this side actually points at. A side that is
// only a branch means that branch's tip, which is the first commit row.
func (m model) effectiveCommit() string {
	side := m.currentSideRef()
	if side.Commit != "" {
		return side.Commit
	}
	if side.Branch == "" {
		return ""
	}
	for _, it := range m.picker.commits {
		if it.kind == refCommit && it.ref.Branch == side.Branch {
			return it.ref.Commit
		}
	}
	return ""
}

// pickerColumns splits the screen: branches narrow, commits wide.
func (m model) pickerColumns() (leftW, rightW int) {
	total := m.width
	leftW = total * 2 / 5
	if leftW < 22 {
		leftW = 22
	}
	if leftW > 44 {
		leftW = 44
	}
	return leftW, total - leftW - 3 // 3 = " │ "
}

func (m model) viewPicker() string {
	bodyH := m.bodyHeight()
	p := &m.picker
	leftW, rightW := m.pickerColumns()

	vis := p.visibleBranches()

	if p.bcursor < p.boffset {
		p.boffset = p.bcursor
	}
	if p.bcursor >= p.boffset+bodyH {
		p.boffset = p.bcursor - bodyH + 1
	}
	if p.ccursor < p.coffset {
		p.coffset = p.ccursor
	}
	if p.ccursor >= p.coffset+bodyH {
		p.coffset = p.ccursor - bodyH + 1
	}

	leftLines := make([]string, 0, bodyH)
	if len(vis) == 0 {
		msg := " no branches"
		if p.filter != "" {
			msg = " no match"
		}
		leftLines = append(leftLines, fill(fg(theme.Dim, msg), leftW))
	}
	for i := p.boffset; i < len(vis) && len(leftLines) < bodyH; i++ {
		it := vis[i]
		sel := i == p.bcursor
		focused := p.col == 0

		// A two-column gutter: "*" for the checked-out branch, blank otherwise.
		// Every row uses the same width so names line up.
		var line string
		switch it.kind {
		case refWorktree:
			line = fg(theme.Dim, "  ") + fg(theme.Accent, "working tree")
		default:
			// "*" means "the value of the side being edited" in both columns;
			// the checked-out branch gets its own glyph so the two markers
			// cannot be mistaken for each other.
			gutter := fg(theme.Dim, "  ")
			if it.ref.Branch == m.currentSideBranch() {
				gutter = fg(theme.Accent, "* ")
			} else if it.head {
				gutter = fg(theme.Added, "● ")
			}
			line = " " + gutter + branchLabel(it.ref.Branch, it.ref.Branch == m.currentSideBranch())
		}
		line = fill(clip(line, leftW), leftW)
		if sel && focused {
			line = bgc(theme.SelBg, line)
		}
		leftLines = append(leftLines, line)
	}
	for len(leftLines) < bodyH {
		leftLines = append(leftLines, strings.Repeat(" ", leftW))
	}

	rightLines := make([]string, 0, bodyH)
	if len(p.commits) == 0 {
		rightLines = append(rightLines, fill(fg(theme.Dim, " no commits"), rightW))
	}
	for i := p.coffset; i < len(p.commits) && len(rightLines) < bodyH; i++ {
		it := p.commits[i]
		sel := i == p.ccursor
		focused := p.col == 1

		if it.kind == refWorktree {
			// The default target is exactly this row, so mark it the way the
			// branch column marks the checked-out branch.
			gutter := fg(theme.Dim, "  ")
			if m.currentSideBranch() == "" && m.currentSideCommit() == "" {
				gutter = fg(theme.Accent, "* ")
			}
			line := " " + gutter + fg(theme.Accent, "working tree") +
				fg(theme.Dim, "  uncommitted changes")
			line = fill(clip(line, rightW), rightW)
			if sel && focused {
				line = bgc(theme.SelBg, line)
			}
			rightLines = append(rightLines, line)
			continue
		}
		// Highlight only the side being edited: the same commit can sit in
		// another branch's list without being this side's current pick.
		cur := it.ref.Commit == m.effectiveCommit() &&
			it.ref.Branch == m.currentSideBranch()
		hashColor := theme.Hash
		gutter := fg(theme.Dim, "  ")
		if cur {
			hashColor = theme.Accent
			gutter = fg(theme.Accent, "* ")
		}
		// gutter · hash · author · time · subject. Author and time are
		// column-aligned so the subject starts at the same place on every row.
		author := fill(clip(it.author, 14), 14)
		line := " " + gutter + fg(hashColor, it.ref.Short) + "  " +
			fg(theme.Dim, author) + " " +
			fg(theme.Faint, fill(it.when, 13)) + " " +
			fg(theme.Body, clip(it.subject, max(8, rightW-44)))
		line = fill(clip(line, rightW), rightW)
		if sel && focused {
			line = bgc(theme.SelBg, line)
		}
		rightLines = append(rightLines, line)
	}
	for len(rightLines) < bodyH {
		rightLines = append(rightLines, strings.Repeat(" ", rightW))
	}

	// column headers
	lc := fg(theme.Dim, " branches")
	if p.col == 0 {
		lc = fg(theme.Accent, " branches")
	}
	if p.searching {
		lc += fg(theme.Accent, " /"+p.filter+"_")
	} else if p.filter != "" {
		lc += fg(theme.Dim, " /"+p.filter)
	}
	rc := fg(theme.Dim, " commits")
	if p.col == 1 {
		rc = fg(theme.Accent, " commits")
	}
	if p.branch != "" {
		rc += fg(theme.Faint, "  in ") + branchLabel(p.branch, true)
	}
	sep := fg(theme.Guide, " │ ")

	body := make([]string, 0, bodyH)
	body = append(body, fill(lc, leftW)+sep+fill(rc, rightW))
	for i := 0; i < bodyH; i++ {
		body = append(body, leftLines[i]+sep+rightLines[i])
	}

	which := "source"
	if p.editing == targetHead {
		which = "target"
	}
	hint := "↑↓ move  ⇥ switch column  / search  ⏎ pick  esc cancel"

	return m.scaffold(m.pageTitle("refs", which+" ref"), m.headerChips(),
		strings.Join(body, "\n"), hint, "")
}

// ---------- help ----------

// helpLines is the keymap, one section per page. It deliberately leaves out
// the moves every terminal user already tries (arrows, esc, q); the point is
// to name the keys that would not be guessed.
func (m model) helpLines() []string {
	row := func(k, d string) string {
		return "   " + fg(theme.Accent, fill(k, 15)) + fg(theme.Body, d)
	}
	sec := func(t string) string { return " " + badge(t) }
	return []string{
		sec("tree"),
		row("⏎ l →", "open diff / expand directory"),
		row("h ←", "collapse / go to parent"),
		row("space", "toggle reviewed (directory: fold)"),
		row("tab", "fold / unfold directory"),
		row("shift+↑ ↓", "collapse / expand all"),
		row("g G", "first / last row"),
		row("a", "include generated files"),
		row("s t", "choose source / target ref"),
		row("r", "reload change list"),
		sec("ref picker"),
		row("tab ← →", "switch column"),
		row("⏎", "pick the branch or commit under the cursor"),
		row("/", "fuzzy search branches"),
		row("g G", "first / last row"),
		row("s t", "switch to the other ref"),
		row("esc", "close (leaves search first)"),
		sec("diff"),
		row("space ctrl+d", "half page down"),
		row("ctrl+u", "half page up"),
		row("g G", "top / bottom"),
		row("n J", "next file"),
		row("N K", "previous file"),
		row("f", "whole file vs changed hunks"),
		row("esc", "back to tree"),
		sec("mouse"),
		row("click", "select; click again to open or fold"),
		row("wheel", "scroll the tree or the diff"),
		row("header", "click a ref chip to pick that ref"),
		row("shift+drag", "select text with the terminal"),
	}
}

// updateHelp scrolls the keymap. A keymap longer than the window is more
// useful scrolled than silently cut off, which is what "any key closes" gave
// on a 30-row terminal.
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

func (m model) viewHelp() string {
	bodyH := m.bodyHeight()
	lines := m.helpLines()
	maxOff := max(0, len(lines)-bodyH)
	off := clamp(m.helpOff, 0, maxOff)
	end := min(off+bodyH, len(lines))

	view := make([]string, 0, bodyH)
	view = append(view, lines[off:end]...)
	for len(view) < bodyH {
		view = append(view, "")
	}

	hint := "esc close"
	tail := ""
	if len(lines) > bodyH {
		hint = "↑↓ scroll  esc close"
		tail = fmt.Sprintf("%d-%d/%d ", off+1, end, len(lines))
	}
	return m.scaffold(m.pageTitle("help"), m.headerChips(),
		strings.Join(view, "\n"), hint, tail)
}

func badge(s string) string { return fg(theme.Dim, "── "+s+" ") }

// ---------- mouse ----------

const doubleClickMs = 400

func (m model) handleMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	// The ref chips are on every page's title bar, so a click on them is
	// handled before any page-specific logic.
	if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonLeft && msg.Y == 0 {
		lo, hi, dlo, dhi := m.refChipZones()
		if msg.X >= lo && msg.X < hi {
			m.picker = newPicker(m.source, m.target, targetSource)
			m.showHelp = false
			m.cur = pagePicker
			return m, nil
		}
		if msg.X >= dlo && msg.X < dhi {
			m.picker = newPicker(m.source, m.target, targetHead)
			m.showHelp = false
			m.cur = pagePicker
			return m, nil
		}
		return m, nil
	}

	switch m.cur {
	case pagePicker:
		p := &m.picker
		leftW, _ := m.pickerColumns()
		// Screen rows: 1 title, 2 rule, 3 column header, 4 first data row.
		// SGR Y is 1-based, so the first data row maps to index 0 at Y-4,
		// which after the -1 in the click handler means subtract 3 here.
		row := msg.Y - 3
		onLeft := msg.X-1 < leftW

		isPress := msg.Action == tea.MouseActionPress
		switch {
		case isPress && msg.Button == tea.MouseButtonWheelUp:
			c := p.cursor()
			if *c > 0 {
				*c--
				if p.col == 0 {
					p.loadCommits()
				}
			}
		case isPress && msg.Button == tea.MouseButtonWheelDown:
			c := p.cursor()
			if *c < len(p.list())-1 {
				*c++
				if p.col == 0 {
					p.loadCommits()
				}
			}
		case isPress && msg.Button == tea.MouseButtonLeft:
			if row < 0 {
				return m, nil
			}
			if onLeft {
				p.col = 0
				if idx := p.boffset + row; idx < len(p.visibleBranches()) {
					p.bcursor = idx
					p.loadCommits()
					m.clickRow, m.clickCol, m.lastClick = idx, 0, time.Now().UnixMilli()
				}
			} else {
				p.col = 1
				if idx := p.coffset + row; idx < len(p.commits) {
					double := idx == m.clickRow && m.clickCol == 1 &&
						time.Since(time.UnixMilli(m.lastClick)) < doubleClickMs*time.Millisecond
					p.ccursor = idx
					m.clickRow, m.clickCol, m.lastClick = idx, 1, time.Now().UnixMilli()
					if double {
						m.clickRow, m.lastClick = -1, 0
						chosen := p.commits[idx].ref
						if p.editing == targetSource {
							m.source = chosen
						} else {
							m.target = chosen
						}
						return m.finishPick()
					}
				}
			}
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

	// Y offsets: title(1) + rule(1) + project root(1)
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
func (m model) refChip(ref Ref, which string) string {
	name, hash := ref.Branch, ref.Short
	if ref.Branch == "" && ref.Commit != "" {
		name, hash = ref.Short, ""
	}
	if ref.Branch == "" && ref.Commit == "" {
		if which == "source" {
			name = "unset"
		} else {
			// the target defaults to the working tree on the current branch
			name, hash = m.headName, m.headHash
		}
	}
	if name == "" {
		name = "HEAD"
	}

	nameColor := theme.Chip
	if which == "target" && ref.Branch == "" && ref.Commit == "" {
		nameColor = theme.Body
	}

	out := fg(nameColor, name)
	if hash != "" {
		out += fg(theme.Dim, "@") + fg(theme.Hash, hash)
	}
	return fg(theme.Faint, "‹") + underline(out) + fg(theme.Faint, "›")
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
