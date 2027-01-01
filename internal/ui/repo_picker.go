package ui

import (
	"errors"
	"sort"
	"strings"
	"sync"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/claude"
	"github.com/lonsty/diffwalk/internal/config"
	"github.com/lonsty/diffwalk/internal/git"
)

// ---------- repo picker state ----------

type repoEntry struct {
	Info   git.RepoInfo
	Status git.RepoStatus
}

type repoNode struct {
	Name     string
	Rel      string // path relative to the scan root
	IsDir    bool
	Expanded bool
	Children []*repoNode
	Entry    *repoEntry // set on repository leaves
	RepoCnt  int        // number of repositories under this directory
}

type repoRow struct {
	Node  *repoNode
	Depth int
	Last  bool
	More  []bool
}

type repoPickerState struct {
	root         string
	tree         []*repoNode
	rows         []repoRow
	cursor       int
	offset       int
	filterMode   bool   // repo filter input is active
	filter       string // repo filter query (case-insensitive substring of Rel)
	filterCursor int    // rune cursor in the repo filter input
	// filterAnchor records the row the cursor was on when the filter input
	// opened, so clearing the filter restores it.
	filterAnchorRel string
	filterAnchorDir bool
	filterAnchorRow int
	filterAnchorOK  bool
	loading         bool
	scanned         bool
	gen             int
	err             string
	openErr         string // last failure entering a repository
	// returnAnchor remembers the node the cursor was on before entering a
	// repository, so returning to the picker can restore that row.
	returnAnchorRel string
	returnAnchorDir bool
	returnAnchorRow int
	returnAnchorOK  bool
	// lowerCache memoizes the lowercased Rel/Name of each repository leaf for
	// filter matching. Rebuilt whenever a scan result installs a new tree.
	lowerCache map[*repoNode]repoLowerFields
	// totalRepos is the number of repositories in the installed tree, set when
	// a scan result is installed so title rendering never walks the tree.
	totalRepos int
}

type repoLowerFields struct {
	rel  string
	name string
}

type reposScannedMsg struct {
	gen     int
	entries []repoEntry
	err     error
}

func buildRepoTree(entries []repoEntry) []*repoNode {
	root := &repoNode{IsDir: true, Expanded: true}
	for i := range entries {
		e := entries[i]
		parts := strings.Split(e.Info.Rel, "/")
		cur := root
		for idx, part := range parts {
			if idx == len(parts)-1 {
				cur.Children = append(cur.Children, &repoNode{
					Name: part, Rel: e.Info.Rel, Entry: &entries[i],
				})
				continue
			}
			rel := strings.Join(parts[:idx+1], "/")
			var next *repoNode
			for _, c := range cur.Children {
				if c.IsDir && c.Rel == rel {
					next = c
					break
				}
			}
			if next == nil {
				next = &repoNode{Name: part, Rel: rel, IsDir: true, Expanded: true}
				cur.Children = append(cur.Children, next)
			}
			cur = next
		}
	}
	sortRepoTree(root)
	return root.Children
}

func sortRepoTree(n *repoNode) {
	sort.SliceStable(n.Children, func(i, j int) bool {
		a, b := n.Children[i], n.Children[j]
		if a.IsDir != b.IsDir {
			return a.IsDir
		}
		return a.Name < b.Name
	})
	for _, c := range n.Children {
		if c.IsDir {
			sortRepoTree(c)
		}
	}
}

func visibleRepoRows(nodes []*repoNode, depth int, more []bool, out *[]repoRow) {
	for i, n := range nodes {
		last := i == len(nodes)-1
		*out = append(*out, repoRow{Node: n, Depth: depth, Last: last, More: more})
		if n.IsDir && n.Expanded {
			next := make([]bool, len(more)+1)
			copy(next, more)
			next[len(more)] = !last
			visibleRepoRows(n.Children, depth+1, next, out)
		}
	}
}

// filtering reports whether a non-empty filter query is currently applied.
func (p *repoPickerState) filtering() bool { return strings.TrimSpace(p.filter) != "" }

// rebuildRepoLowerCache refreshes the lowercased Rel/Name memo for every
// repository leaf in the current tree.
func (p *repoPickerState) rebuildRepoLowerCache() {
	cache := make(map[*repoNode]repoLowerFields)
	var walk func(nodes []*repoNode)
	walk = func(nodes []*repoNode) {
		for _, n := range nodes {
			if n.IsDir {
				walk(n.Children)
				continue
			}
			if n.Entry == nil {
				continue
			}
			cache[n] = repoLowerFields{
				rel:  strings.ToLower(n.Entry.Info.Rel),
				name: strings.ToLower(n.Entry.Info.Name),
			}
		}
	}
	walk(p.tree)
	p.lowerCache = cache
}

// repoMatches reports whether a repository leaf matches the filter query:
// every whitespace-separated term must be a case-insensitive substring of its
// name or relative path (AND), reusing the
// precomputed lowercase fields when available.
func (p *repoPickerState) repoMatches(n *repoNode, q string) bool {
	if n.IsDir || n.Entry == nil {
		return false
	}
	terms := queryTerms(q)
	if len(terms) == 0 {
		return true
	}
	lf, ok := p.lowerCache[n]
	if !ok {
		lf = repoLowerFields{
			rel:  strings.ToLower(n.Entry.Info.Rel),
			name: strings.ToLower(n.Entry.Info.Name),
		}
		if p.lowerCache != nil {
			p.lowerCache[n] = lf
		}
	}
	for _, t := range terms {
		if !strings.Contains(lf.rel, t) && !strings.Contains(lf.name, t) {
			return false
		}
	}
	return true
}

// filteredRepoNodes keeps only repositories matching q plus the group
// directories that lead to them, preserving the original ordering.
func (p *repoPickerState) filteredRepoNodes(nodes []*repoNode, q string) []*repoNode {
	var out []*repoNode
	for _, n := range nodes {
		if n.IsDir {
			kids := p.filteredRepoNodes(n.Children, q)
			if len(kids) == 0 {
				continue
			}
			cp := *n
			cp.Children = kids
			cp.RepoCnt = annotateRepos(kids)
			out = append(out, &cp)
			continue
		}
		if p.repoMatches(n, q) {
			out = append(out, n)
		}
	}
	return out
}

// filteredRepoRows lays out the filtered tree with every surviving group
// directory shown open, without changing the nodes' Expanded state.
func filteredRepoRows(nodes []*repoNode, depth int, more []bool, out *[]repoRow) {
	for i, n := range nodes {
		last := i == len(nodes)-1
		*out = append(*out, repoRow{Node: n, Depth: depth, Last: last, More: more})
		if n.IsDir {
			next := make([]bool, len(more)+1)
			copy(next, more)
			next[len(more)] = !last
			filteredRepoRows(n.Children, depth+1, next, out)
		}
	}
}

// visibleRepoCount returns the number of repository leaves currently shown in
// p.rows (the full count when no filter is applied).
func (p *repoPickerState) visibleRepoCount() int {
	n := 0
	for _, r := range p.rows {
		if r.Node != nil && !r.Node.IsDir && r.Node.Entry != nil {
			n++
		}
	}
	return n
}

func (p *repoPickerState) refreshRows() {
	p.rows = p.rows[:0]
	if q := strings.TrimSpace(p.filter); q != "" {
		q = strings.ToLower(q)
		filteredRepoRows(p.filteredRepoNodes(p.tree, q), 0, nil, &p.rows)
	} else {
		visibleRepoRows(p.tree, 0, nil, &p.rows)
	}
	p.cursor = clamp(p.cursor, 0, max(0, len(p.rows)-1))
}

// repoPrefixLines is the number of body lines rendered above the first
// repository row. The scan root lives in the header, so the body starts with
// the tree; loading and error feedback live in the bottom status bar.
func (m model) repoPrefixLines() int {
	return 0
}

// repoViewport describes the repo picker page's visible window.
func (m model) repoViewport() viewport {
	return viewport{height: m.bodyHeight(), prefix: m.repoPrefixLines()}
}

func (m *model) syncRepoViewport() {
	vp := m.repoViewport()
	m.rps.offset = vp.top(m.rps.offset, m.rps.cursor, len(m.rps.rows))
}

func (p *repoPickerState) currentNode() *repoNode {
	if p.cursor < 0 || p.cursor >= len(p.rows) {
		return nil
	}
	return p.rows[p.cursor].Node
}

func (p *repoPickerState) parentRow(i int) int {
	if i < 0 || i >= len(p.rows) {
		return -1
	}
	d := p.rows[i].Depth
	for j := i - 1; j >= 0; j-- {
		if p.rows[j].Depth < d {
			return j
		}
	}
	return -1
}

// NewRepoPicker builds a model that opens on the repository picker rooted at
// root, used when diffwalk starts outside a git work tree.
func NewRepoPicker(root string, opts Options) model {
	if opts.Theme.Name == "" {
		opts.Theme = DefaultOptions().Theme
	}
	m := model{opts: opts, theme: opts.Theme, cur: pageRepo, startDir: root, dispatch: &statusDispatch{}, helpCache: &helpLineCache{}, rangeKeyCache: &rangeKeyCacheEntry{}, commentsRowsCache: &commentsVisibleCache{}, commentState: commentState{cardWrapCache: &cardWrapCache{}}}
	m.rps = repoPickerState{root: root, loading: true}
	hist, histErr := loadHistory()
	m.hist = hist
	m.historyErr = histErr
	m.historyBlocked = errors.Is(histErr, errHistoryVersion)
	if histErr != nil {
		m.setNotice("history: " + histErr.Error())
	}
	m.loadIgnore()
	return m
}

// scanReposCmd returns a command that discovers repositories under the start
// directory. The gen tag guards against stale results when a rescan starts.
func (m *model) rescanCmd() tea.Cmd {
	root := m.startDir
	m.rps.gen++
	gen := m.rps.gen
	m.rps.loading = true
	m.rps.err = ""
	m.rps.openErr = ""
	return scanRepos(root, gen)
}

func scanRepos(root string, gen int) tea.Cmd {
	return func() tea.Msg {
		infos, err := git.DiscoverReposErr(root)
		if err != nil {
			return reposScannedMsg{gen: gen, err: err}
		}
		entries := make([]repoEntry, len(infos))
		const maxParallel = 8
		sem := make(chan struct{}, maxParallel)
		var wg sync.WaitGroup
		for i, info := range infos {
			wg.Add(1)
			sem <- struct{}{}
			go func(i int, info git.RepoInfo) {
				defer wg.Done()
				defer func() { <-sem }()
				entries[i] = repoEntry{Info: info, Status: git.StatusSummary(info.Path)}
			}(i, info)
		}
		wg.Wait()
		return reposScannedMsg{gen: gen, entries: entries}
	}
}

// entering a repository

func (m model) openRepo(path string) (tea.Model, tea.Cmd) {
	repo := git.Open(path)
	if !repo.HasCommits() {
		m.rps.openErr = path + ": repository has no commits yet"
		return m, nil
	}
	cfg, _ := config.Load()
	base := envOr("DIFFWALK_BASE", cfg.Base)
	if base == "" {
		base = repo.AutoBase()
	}
	nm, err := New(repo, base, m.opts)
	if err != nil {
		m.rps.openErr = path + ": " + err.Error()
		return m, nil
	}
	nm.width, nm.height = m.width, m.height
	nm.startDir = m.startDir
	nm.fromPicker = true
	// Remember the node under the cursor before the filter and rows are
	// reset, so backToRepoPicker can place the cursor on that row again.
	m.rps.rememberReturnAnchor()
	// Entering a repository clears any list filter so returning to the
	// picker shows the full repository tree again.
	m.rps.filterMode = false
	m.rps.filter = ""
	m.rps.filterCursor = 0
	m.rps.filterAnchorOK = false
	m.rps.refreshRows()
	m.rps.cursor, m.rps.offset = 0, 0
	nm.rps = m.rps
	nm.dispatch = m.dispatch // share the bound status sender across pages
	nm.offset = 0
	return nm, nil
}

func (p *repoPickerState) rememberReturnAnchor() {
	p.returnAnchorOK = false
	p.returnAnchorRel = ""
	p.returnAnchorDir = false
	p.returnAnchorRow = p.cursor
	if n := p.currentNode(); n != nil {
		p.returnAnchorRel = n.Rel
		p.returnAnchorDir = n.IsDir
		p.returnAnchorOK = true
	}
}

// restoreReturnAnchor places the repo picker cursor back on the node that
// was under it when the repository was entered, matching by Rel/IsDir so it
// survives row rebuilds. When the node is gone it falls back to the recorded
// row index, clamped.
func (m *model) restoreReturnAnchor() {
	p := &m.rps
	if p.returnAnchorOK {
		for i, r := range p.rows {
			if r.Node != nil && r.Node.Rel == p.returnAnchorRel && r.Node.IsDir == p.returnAnchorDir {
				p.cursor = i
				m.syncRepoViewport()
				p.returnAnchorOK = false
				return
			}
		}
		p.cursor = clamp(p.returnAnchorRow, 0, max(0, len(p.rows)-1))
		m.syncRepoViewport()
		p.returnAnchorOK = false
		return
	}
	p.cursor = clamp(p.cursor, 0, max(0, len(p.rows)-1))
	m.syncRepoViewport()
}

func (m model) backToRepoPicker() (tea.Model, tea.Cmd) {
	m.resetTransient()
	m.listClick.reset()
	m.closeDiff() // resets diff state and sets cur = pageTree
	m.cur = pageRepo
	m.showHelp = false
	m.repo = nil
	// Drop the per-repository state so a late async result cannot be applied
	// and the help header cannot show the previous repository's refs.
	m.base, m.head = git.Ref{}, git.Ref{}
	m.files, m.tree, m.rows = nil, nil, nil
	m.maxChange = 0
	m.store = nil
	m.listErr = ""
	m.reloading = false
	m.reloadGen++
	m.diffGen++
	m.picker = pickerState{}
	m.rps.openErr = ""
	m.restoreReturnAnchor()
	return m, nil
}

// ---------- repo picker update ----------

// expandAll expands (v=true) or collapses every directory in the repository
// tree.
func (p *repoPickerState) expandAll(v bool) {
	var walk func([]*repoNode)
	walk = func(ns []*repoNode) {
		for _, n := range ns {
			if n.IsDir {
				n.Expanded = v
				walk(n.Children)
			}
		}
	}
	walk(p.tree)
	p.refreshRows()
}

// updateRepoPicker dispatches a repository-picker key through the keymap table.
func (m model) updateRepoPicker(k string) (tea.Model, tea.Cmd) {
	nm, cmd, _ := m.dispatchContext(ctxRepo, k)
	return nm, cmd
}

func (m model) repoMove(k string) (tea.Model, tea.Cmd) {
	p := &m.rps
	switch k {
	case "up", "k":
		if p.cursor > 0 {
			p.cursor--
		}
	case "down", "j":
		if p.cursor < len(p.rows)-1 {
			p.cursor++
		}
	}
	return m, nil
}

// repoHalfPage moves the repository picker cursor half a visible page up or
// down (PgUp/Ctrl+U, PgDn/Ctrl+D).
func (m model) repoHalfPage(k string) (tea.Model, tea.Cmd) {
	if len(m.rps.rows) == 0 {
		return m, nil
	}
	delta := m.repoViewport().halfRows()
	if k == "pgup" || k == "ctrl+u" {
		delta = -delta
	}
	m.rps.cursor = clamp(m.rps.cursor+delta, 0, len(m.rps.rows)-1)
	m.syncRepoViewport()
	return m, nil
}

func (m model) repoGoto(k string) (tea.Model, tea.Cmd) {
	p := &m.rps
	if k == "home" || k == "g" {
		p.cursor = 0
	} else {
		p.cursor = max(0, len(p.rows)-1)
	}
	return m, nil
}

func (m model) repoOpen(k string) (tea.Model, tea.Cmd) {
	p := &m.rps
	cur := p.currentNode()
	if cur == nil {
		return m, nil
	}
	if cur.IsDir {
		// While a filter is kept, group directories are rendered open and the
		// rows are rebuilt from filtered copies, so Enter moves into the
		// visible children instead of toggling a discarded copy.
		if p.filtering() {
			if len(p.rows[p.cursor].Node.Children) > 0 && p.cursor < len(p.rows)-1 && p.rows[p.cursor+1].Depth > p.rows[p.cursor].Depth {
				p.cursor++
			}
		} else if !cur.Expanded {
			cur.Expanded = true
			p.refreshRows()
		} else if len(cur.Children) > 0 {
			p.cursor++
		}
	} else if cur.Entry != nil {
		return m.openRepo(cur.Entry.Info.Path)
	}
	return m, nil
}

func (m model) repoBack(k string) (tea.Model, tea.Cmd) {
	p := &m.rps
	cur := p.currentNode()
	if cur == nil {
		return m, nil
	}
	if cur.IsDir && cur.Expanded && !p.filtering() {
		cur.Expanded = false
		p.refreshRows()
	} else if pr := p.parentRow(p.cursor); pr >= 0 {
		p.cursor = pr
	}
	return m, nil
}

func (m model) repoFold(k string) (tea.Model, tea.Cmd) {
	p := &m.rps
	// Filtered rows are rebuilt from unexpanded copies shown open, so a fold
	// toggle cannot persist while a filter is kept.
	if p.filtering() {
		return m, nil
	}
	if cur := p.currentNode(); cur != nil && cur.IsDir {
		cur.Expanded = !cur.Expanded
		p.refreshRows()
	}
	return m, nil
}

func (m model) repoExpandAll(k string) (tea.Model, tea.Cmd) {
	m.rps.expandAll(k == "shift+down")
	return m, nil
}

func (m model) repoRescan(k string) (tea.Model, tea.Cmd) {
	return m, m.rescanCmd()
}

func (m model) repoStartFilter(k string) (tea.Model, tea.Cmd) {
	m.rps.filterMode = true
	m.rps.filterCursor = len([]rune(m.rps.filter))
	m.rps.rememberRepoFilterAnchor()
	m.rps.cursor, m.rps.offset = 0, 0
	return m, nil
}

// rememberRepoFilterAnchor records the node under the cursor when the repo
// filter opens, so clearing the filter can restore that row.
func (p *repoPickerState) rememberRepoFilterAnchor() {
	p.filterAnchorOK = false
	p.filterAnchorRel = ""
	p.filterAnchorDir = false
	p.filterAnchorRow = p.cursor
	if n := p.currentNode(); n != nil {
		p.filterAnchorRel = n.Rel
		p.filterAnchorDir = n.IsDir
		p.filterAnchorOK = true
	}
}

// restoreRepoFilterAnchor moves the repo cursor back to the row recorded when
// the filter opened, matching by Rel/IsDir so it survives row rebuilds. When
// the node is gone it falls back to the recorded row index, clamped.
func (m *model) restoreRepoFilterAnchor() {
	p := &m.rps
	if p.filterAnchorOK {
		for i, r := range p.rows {
			if r.Node != nil && r.Node.Rel == p.filterAnchorRel && r.Node.IsDir == p.filterAnchorDir {
				p.cursor = i
				m.syncRepoViewport()
				p.filterAnchorOK = false
				return
			}
		}
		p.cursor = clamp(p.filterAnchorRow, 0, max(0, len(p.rows)-1))
		m.syncRepoViewport()
		p.filterAnchorOK = false
		return
	}
	p.cursor = clamp(p.cursor, 0, max(0, len(p.rows)-1))
	m.syncRepoViewport()
}

// clearRepoFilter clears the repo filter and restores the remembered cursor.
func (m *model) clearRepoFilter() {
	m.rps.filterMode = false
	m.rps.filter = ""
	m.rps.filterCursor = 0
	m.rps.refreshRows()
	m.restoreRepoFilterAnchor()
}

// ---------- repo picker view ----------

// shortHome replaces the user's home directory prefix with ~.
func shortHome(p string) string {
	return claude.ShortHome(p)
}

// repoPickerTotal returns the cached repository count of the installed tree,
// falling back to walking the tree when the cache was never set (models built
// directly in tests).
func (m model) repoPickerTotal() int {
	if m.rps.totalRepos != 0 || len(m.rps.tree) == 0 {
		return m.rps.totalRepos
	}
	return repoCount(m.rps.tree)
}

func repoCount(nodes []*repoNode) int {
	n := 0
	for _, nd := range nodes {
		if nd.IsDir {
			n += repoCount(nd.Children)
		} else {
			n++
		}
	}
	return n
}

// annotateRepos caches subtree repository counts on directory nodes once
// after the tree is built, so rendering a row never walks the subtree.
func annotateRepos(nodes []*repoNode) (repos int) {
	for _, nd := range nodes {
		if nd.IsDir {
			nd.RepoCnt = annotateRepos(nd.Children)
			repos += nd.RepoCnt
		} else {
			repos++
		}
	}
	return repos
}

func (m model) viewRepoPicker() string {
	bodyH := m.bodyHeight()
	w := m.width
	p := &m.rps
	vp := m.repoViewport()
	start := vp.clamp(p.offset, len(p.rows))

	lines := make([]string, 0, bodyH)
	if len(p.rows) == 0 && !p.loading && p.err == "" {
		// Empty states are centred in the body like every other page.
		var block []string
		if q := strings.TrimSpace(p.filter); q != "" && len(p.tree) > 0 {
			block = []string{
				fg(m.theme.Body, "no repositories match \""+p.filter+"\""),
				fg(m.theme.Dim, "repo filter is case-insensitive; space-separated terms must all match name or path"),
				fg(m.theme.Faint, "esc clear filter · / edit filter"),
			}
		} else {
			block = []string{
				fg(m.theme.Body, "no repositories found"),
				fg(m.theme.Dim, "scanned "+shortHome(p.root)+" up to two group levels deep"),
				fg(m.theme.Faint, "r rescan · q quit"),
			}
		}
		lines = append(lines, centerBlock(block, w, bodyH)...)
	}
	for i := start; i < len(p.rows) && len(lines) < bodyH; i++ {
		lines = append(lines, m.renderRepoRow(p.rows[i], i == p.cursor, m.hoverRow == i+1, w))
	}
	for len(lines) < bodyH {
		lines = append(lines, "")
	}

	return m.scaffoldLines(lines)
}

func (m model) renderRepoRow(r repoRow, selected, hovered bool, width int) string {
	bg := highlightBg(m.theme, selected, hovered)
	var b lineBuilder
	b.prealloc(width)
	if bg != "" {
		b.highlighted(bg)
	}
	for i := 0; i < r.Depth; i++ {
		if r.More[i] {
			b.addColored(m.theme.Guide, "│  ")
		} else {
			b.add("   ")
		}
	}
	if r.Last {
		b.addColored(m.theme.Guide, "└─ ")
	} else {
		b.addColored(m.theme.Guide, "├─ ")
	}

	n := r.Node
	if n.IsDir {
		open := n.Expanded || strings.TrimSpace(m.rps.filter) != ""
		icon := iconDirOpen
		if !open {
			icon = iconDirShut
		}
		if !m.opts.Icons {
			icon = "▸"
			if open {
				icon = "▾"
			}
		}
		b.addColored(m.theme.Dir, icon)
		if strings.IndexByte(n.Name, '\033') >= 0 {
			// A name with an unterminated escape must be measured together
			// with its trailing SGR like the old combined add did.
			b.add(" " + bold(fg(m.theme.Dir, n.Name)) + fg(m.theme.Dim, "/"))
		} else {
			b.add(" ")
			b.addBoldColored(m.theme.Dir, n.Name)
			b.addColored(m.theme.Dim, "/")
		}
		if n.RepoCnt > 0 {
			// The count is plain ASCII digits, so its display width is its
			// byte length; rightAlignWidth reuses that instead of rescanning.
			cnt := itoa(n.RepoCnt)
			b.rightAlignWidth(coloredSmall(m.theme.Guide, cnt), len(cnt), width-1)
		}
	} else if n.Entry != nil {
		e := n.Entry
		st := e.Status
		b.addColored(m.theme.Body, repoIcon(m.opts.Icons))
		if strings.IndexByte(n.Name, '\033') >= 0 {
			b.add(" " + fg(m.theme.Body, n.Name))
		} else {
			b.add(" ")
			if q := strings.TrimSpace(m.rps.filter); q != "" {
				b.writeMatchText(m.theme.Body, false, m.theme.Accent, n.Name, queryMatchSpans(n.Name, q))
			} else {
				b.addColored(m.theme.Body, n.Name)
			}
		}
		b.add("  ")
		b.add(m.repoBranchLabel(st))
		if seg := m.repoStatusSegments(st); seg != "" {
			b.add("  ")
			b.add(seg)
		}
	}

	return b.StringPadded(width)
}

func (m model) repoBranchLabel(st git.RepoStatus) string {
	switch {
	case st.Err:
		return fg(m.theme.Deleted, "(status error)")
	case st.Empty:
		return fg(m.theme.RepoEmpty, "(no commits)")
	case st.Detached:
		name := st.DetachedShort
		if name == "" {
			name = "detached"
		}
		return fg(m.theme.RepoDetached, "@"+name)
	case st.Branch != "":
		return fg(m.theme.Dim, st.Branch)
	}
	return fg(m.theme.RepoDetached, "(detached)")
}

// repoStatusSegments renders the p10k/starship-style status summary.
func (m model) repoStatusSegments(st git.RepoStatus) string {
	if st.Empty {
		return ""
	}
	// Like starship/p10k, a clean, in-sync repository has no status segment:
	// the absence of markers is the clean signal. Each segment is written
	// straight into one pre-sized builder instead of a []string + Join.
	var b strings.Builder
	b.Grow(64)
	first := true
	seg := func(color, text string) {
		if !first {
			b.WriteByte(' ')
		}
		first = false
		writeFg(&b, color, text)
	}
	if st.Staged > 0 {
		seg(m.theme.Added, "+"+itoa(st.Staged))
	}
	if st.Modified > 0 {
		seg(m.theme.Modified, "!"+itoa(st.Modified))
	}
	if st.Untracked > 0 {
		seg(m.theme.Accent, "?"+itoa(st.Untracked))
	}
	if st.Ahead > 0 {
		seg(m.theme.RepoAhead, "⇡"+itoa(st.Ahead))
	}
	if st.Behind > 0 {
		seg(m.theme.RepoBehind, "⇣"+itoa(st.Behind))
	}
	return b.String()
}

func (m model) handleRepoMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	p := &m.rps
	isPress := msg.Action == tea.MouseActionPress
	if isPress && msg.Button == tea.MouseButtonWheelDown {
		vp := m.repoViewport()
		p.offset = vp.scroll(p.offset, len(p.rows), 3)
		return m, nil
	}
	if isPress && msg.Button == tea.MouseButtonWheelUp {
		vp := m.repoViewport()
		p.offset = vp.scroll(p.offset, len(p.rows), -3)
		return m, nil
	}
	if !isPress || msg.Button != tea.MouseButtonLeft {
		return m, nil
	}
	vp := m.repoViewport()
	top := vp.clamp(p.offset, len(p.rows))
	row := m.listIndexAt(msg.Y, vp, top, len(p.rows))
	if row < 0 {
		return m, nil
	}
	n := p.rows[row].Node
	if m.listClick.hit(row, clickNow()) {
		p.cursor = row
		if n.IsDir {
			n.Expanded = !n.Expanded
			p.refreshRows()
			return m, nil
		}
		if n.Entry != nil {
			return m.openRepo(n.Entry.Info.Path)
		}
		return m, nil
	}
	p.cursor = row
	return m, nil
}
