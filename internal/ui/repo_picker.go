package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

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
	root     string
	tree     []*repoNode
	rows     []repoRow
	cursor   int
	offset   int
	loading  bool
	scanned  bool
	gen      int
	err      string
	openErr  string // last failure entering a repository
	clickRow int
	lastClk  int64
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

func (p *repoPickerState) refreshRows() {
	p.rows = p.rows[:0]
	visibleRepoRows(p.tree, 0, nil, &p.rows)
	p.cursor = clamp(p.cursor, 0, max(0, len(p.rows)-1))
}

// repoPrefixLines is the number of body lines rendered above the first
// repository row: the scan root, plus the scanning / scan-error / open-error
// status lines when present.
func (m model) repoPrefixLines() int {
	n := 1 // scan root
	if m.rps.loading {
		n++
	}
	if m.rps.err != "" {
		n++
	}
	if m.rps.openErr != "" {
		n++
	}
	return n
}

// repoViewport describes the repo picker page's visible window.
func (m model) repoViewport() viewport {
	return viewport{height: m.bodyHeight(), prefix: m.repoPrefixLines()}
}

// repoViewportCap is how many repository rows fit in the body.
func (m *model) repoViewportCap() int {
	return m.repoViewport().listRows()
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
	m := model{opts: opts, theme: opts.Theme, cur: pageRepo, startDir: root}
	m.rps = repoPickerState{root: root}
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
		entries := make([]repoEntry, 0, len(infos))
		for _, info := range infos {
			entries = append(entries, repoEntry{Info: info, Status: git.StatusSummary(info.Path)})
		}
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
	base := os.Getenv("DIFFWALK_BASE")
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
	nm.rps = m.rps
	nm.offset = 0
	return nm, nil
}

func (m model) backToRepoPicker() (tea.Model, tea.Cmd) {
	m.closeDiff() // resets diff state and sets cur = pageTree
	m.cur = pageRepo
	m.showHelp = false
	m.repo = nil
	// Drop the per-repository state so a late async result cannot be applied
	// and the help header cannot show the previous repository's refs.
	m.source, m.target = git.Ref{}, git.Ref{}
	m.headName, m.headHash = "", ""
	m.files, m.tree, m.rows = nil, nil, nil
	m.store = nil
	m.listErr = ""
	m.reloading = false
	m.reloadGen++
	m.diffGen++
	m.picker = pickerState{}
	m.rps.openErr = ""
	return m, nil
}

// ---------- repo picker update ----------

func (m model) updateRepoPicker(k string) (tea.Model, tea.Cmd) {
	p := &m.rps
	cur := p.currentNode()
	switch k {
	case "up", "k":
		if p.cursor > 0 {
			p.cursor--
		}
	case "down", "j":
		if p.cursor < len(p.rows)-1 {
			p.cursor++
		}
	case "home", "g":
		p.cursor = 0
	case "end", "G":
		p.cursor = max(0, len(p.rows)-1)

	case "enter", "l", "right":
		if cur == nil {
			return m, nil
		}
		if cur.IsDir {
			if !cur.Expanded {
				cur.Expanded = true
				p.refreshRows()
			} else if len(cur.Children) > 0 {
				p.cursor++
			}
		} else if cur.Entry != nil {
			return m.openRepo(cur.Entry.Info.Path)
		}

	case "h", "left":
		if cur == nil {
			return m, nil
		}
		if cur.IsDir && cur.Expanded {
			cur.Expanded = false
			p.refreshRows()
		} else if pr := p.parentRow(p.cursor); pr >= 0 {
			p.cursor = pr
		}

	case "tab", " ":
		if cur != nil && cur.IsDir {
			cur.Expanded = !cur.Expanded
			p.refreshRows()
		}

	case "r":
		return m, m.rescanCmd()

	case "esc", "q":
		return m, tea.Quit
	}
	return m, nil
}

// ---------- repo picker view ----------

// shortHome replaces the user's home directory prefix with ~.
func shortHome(p string) string {
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		if p == home {
			return "~"
		}
		if strings.HasPrefix(p, home+string(filepath.Separator)) {
			return "~/" + filepath.ToSlash(p[len(home)+1:])
		}
	}
	return filepath.ToSlash(p)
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
	capH := vp.listRows()
	start := vp.top(p.offset, p.cursor, len(p.rows))

	lines := make([]string, 0, bodyH)
	rootLine := " " + bold(fg(m.theme.Accent, shortHome(p.root)+"/"))
	lines = append(lines, fill(rootLine, w))
	if p.loading {
		lines = append(lines, fill("   "+fg(m.theme.Dim, "scanning repositories…"), w))
	}
	if p.err != "" {
		lines = append(lines, fill("   "+fg(m.theme.Deleted, "scan failed: ")+fg(m.theme.Body, p.err), w))
	}
	if p.openErr != "" {
		lines = append(lines, fill("   "+fg(m.theme.Deleted, p.openErr), w))
	}
	if len(p.rows) == 0 && !p.loading && p.err == "" {
		lines = append(lines, centerBlock([]string{
			fg(m.theme.Body, "no repositories found"),
			fg(m.theme.Dim, "scanned "+shortHome(p.root)+" up to two group levels deep"),
			fg(m.theme.Faint, "r rescan · q quit"),
		}, w, max(1, bodyH-len(lines)))...)
	}
	for i := start; i < len(p.rows) && len(lines) < bodyH; i++ {
		lines = append(lines, m.renderRepoRow(p.rows[i], i == p.cursor, w))
	}
	for len(lines) < bodyH {
		lines = append(lines, "")
	}

	total := repoCount(p.tree)
	stats := fmt.Sprintf("%d repos", total)
	title := m.pageTitle("repos", stats)

	right := fg(m.theme.Dim, shortHome(p.root))
	hint := "↑↓ move  ⏎ open  tab fold  r rescan  ? help  q quit"
	pos := ""
	if len(p.rows) > 0 {
		bodyEnd := min(start+capH, len(p.rows))
		pos = fmt.Sprintf(" %d/%d · rows %d-%d ", p.cursor+1, len(p.rows), start+1, bodyEnd)
	}
	return m.scaffold(title, right, strings.Join(lines, "\n"), hint, pos)
}

func (m model) renderRepoRow(r repoRow, selected bool, width int) string {
	var b lineBuilder
	for i := 0; i < r.Depth; i++ {
		if r.More[i] {
			b.add(fg(m.theme.Guide, "│  "))
		} else {
			b.add("   ")
		}
	}
	if r.Last {
		b.add(fg(m.theme.Guide, "└─ "))
	} else {
		b.add(fg(m.theme.Guide, "├─ "))
	}

	n := r.Node
	if n.IsDir {
		icon := iconDirOpen
		if !n.Expanded {
			icon = iconDirShut
		}
		if !m.opts.Icons {
			icon = "▸"
			if n.Expanded {
				icon = "▾"
			}
		}
		b.add(fg(m.theme.Dir, icon))
		b.add(" " + bold(fg(m.theme.Dir, n.Name)) + fg(m.theme.Dim, "/"))
		if n.RepoCnt > 0 {
			b.rightAlign(fg(m.theme.Guide, itoa(n.RepoCnt)), width-1)
		}
	} else if n.Entry != nil {
		e := n.Entry
		st := e.Status
		b.add(fg(m.theme.Body, iconFor(e.Info.Path, m.opts.Icons)))
		b.add(" " + fg(m.theme.Body, n.Name))
		b.add("  " + m.repoBranchLabel(st))
		if seg := m.repoStatusSegments(st); seg != "" {
			b.add("  " + seg)
		}
	}

	line := b.String()
	if pad := width - b.Width(); pad > 0 {
		line += strings.Repeat(" ", pad)
	}
	if selected {
		line = bgc(m.theme.SelBg, line)
	}
	return line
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
	// the absence of markers is the clean signal.
	var segs []string
	if st.Staged > 0 {
		segs = append(segs, fg(m.theme.Added, "+"+itoa(st.Staged)))
	}
	if st.Modified > 0 {
		segs = append(segs, fg(m.theme.Modified, "!"+itoa(st.Modified)))
	}
	if st.Untracked > 0 {
		segs = append(segs, fg(m.theme.Accent, "?"+itoa(st.Untracked)))
	}
	if st.Ahead > 0 {
		segs = append(segs, fg(m.theme.RepoAhead, "⇡"+itoa(st.Ahead)))
	}
	if st.Behind > 0 {
		segs = append(segs, fg(m.theme.RepoBehind, "⇣"+itoa(st.Behind)))
	}
	return strings.Join(segs, " ")
}

func (m model) handleRepoMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	p := &m.rps
	isPress := msg.Action == tea.MouseActionPress
	if isPress && msg.Button == tea.MouseButtonWheelDown {
		p.cursor = min(p.cursor+3, max(0, len(p.rows)-1))
		return m, nil
	}
	if isPress && msg.Button == tea.MouseButtonWheelUp {
		p.cursor = max(0, p.cursor-3)
		return m, nil
	}
	if !isPress || msg.Button != tea.MouseButtonLeft {
		return m, nil
	}
	vp := m.repoViewport()
	top := vp.top(p.offset, p.cursor, len(p.rows))
	row := m.listIndexAt(msg.Y, vp, top, len(p.rows))
	if row < 0 {
		return m, nil
	}
	n := p.rows[row].Node
	if row == p.clickRow && p.lastClk > 0 &&
		time.Since(time.UnixMilli(p.lastClk)) < doubleClickMs*time.Millisecond {
		p.cursor = row
		p.clickRow = -1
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
	p.clickRow = row
	p.lastClk = time.Now().UnixMilli()
	p.cursor = row
	return m, nil
}
