package ui

import (
	"io"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/diff"
	"github.com/lonsty/diffwalk/internal/git"
)

type page int

const (
	pageTree page = iota
	pageDiff
	pagePicker
	pageRepo
	pageClaude
)

// Which end of the comparison the picker edits.
type pickTarget int

const (
	targetSource pickTarget = iota
	targetHead
)

// ---------- async messages ----------

type diffLoadedMsg struct {
	path string
	full bool
	gen  int
	raw  string
	text []string
	err  error
}

type reloadMsg struct {
	gen      int
	files    []diff.FileEntry
	source   git.Ref
	target   git.Ref
	comments map[string]map[string]Comment
	err      error
}

type model struct {
	repo  *git.Repository
	opts  Options
	theme Theme
	store *ReviewStore

	source  git.Ref         // what we diff from
	target  git.Ref         // what we diff to (zero value = working tree)
	compare git.CompareMode // two-dot (direct) or three-dot (merge-base to target)
	files   []diff.FileEntry
	tree    []*diff.TreeNode
	rows    []diff.Row
	cursor  int
	offset  int
	width   int
	height  int
	showAll bool

	// Low-attention files: rules loaded from the global ignore config, the
	// last load error (shown on the tree page), and a one-line notice for the
	// last explicit action such as generating the default config.
	ignore    *diff.IgnoreRules
	ignoreErr string
	notice    string

	// diff page
	cur         page
	diffPath    string
	diffOldPath string
	diffFile    *diff.FileEntry
	diffRaw     string
	diffLines   []string
	diffPlain   []string
	diffMeta    []diffLineMeta // parsed line numbers, parallel to diffLines
	diffHunks   []int
	diffOff     int
	diffCur     int // current line cursor (code line index)
	diffDisplay []diffDisplay
	diffCodePos []int // code line index -> display row index
	diffFull    bool  // whole file vs changed hunks only
	diffLoading bool
	listErr     string // the change list failed to load; shown on the tree
	diffGen     int    // guards against stale async results
	reloadGen   int
	reloading   bool

	// comments and export
	comments       map[string]map[string]Comment // path -> anchorKey -> comment (current range)
	foldedComments map[string]bool               // path::anchorKey -> folded (view-only, current file)
	editor         commentEditor
	clipOut        io.Writer   // OSC 52 sink; nil means os.Stdout
	commentsDir    string      // optional override for the exported comments.md directory (tests)
	exported       string      // last exported text (tests)
	claudePage     claudeState // session picker state
	prevPage       page        // page to return to when the session picker closes

	// diff search
	searchMode  bool
	searchQuery string
	searchHits  []int // line indices with a match
	searchIdx   int   // index into searchHits

	// repo picker mode: when diffwalk starts outside a git work tree
	startDir   string
	fromPicker bool // this single-repo model was entered from the repo picker
	rps        repoPickerState

	picker    pickerState
	showHelp  bool
	helpOff   int
	clickRow  int // row index of last click, for double-click detection
	clickCol  int // column of last click; left and right rows must not collide
	lastClick int64

	// Mouse hover feedback: hoverRow is 1-based (0 = nothing hovered),
	// hoverCol is the picker column under the pointer, hoverChip is 1 for the
	// source chip and 2 for the target chip (0 = none).
	hoverRow  int
	hoverCol  int
	hoverChip int

	quit bool
}

// New builds the TUI model for a repository and initial source ref.
func New(repo *git.Repository, base string, opts Options) (model, error) {
	if opts.Theme.Name == "" {
		opts.Theme = DefaultOptions().Theme
	}
	m := model{
		repo:    repo,
		opts:    opts,
		theme:   opts.Theme,
		source:  git.Ref{Branch: base},
		compare: opts.Compare,
		store:   NewReviewStore(repo),
	}
	m.loadIgnore()
	if err := m.reload(); err != nil {
		return model{}, err
	}
	return m, nil
}

// SetTarget sets the comparison target (a ref; empty means the working tree).
func (m *model) SetTarget(ref string) {
	m.target = git.Ref{Branch: ref}
}

// SetCompare sets the comparison mode.
func (m *model) SetCompare(mode git.CompareMode) {
	m.compare = mode
}

// Reload re-reads the change list synchronously.
func (m *model) Reload() error {
	return m.reload()
}

// reload re-reads the change list for the current refs, keeping review marks
// and restoring persisted ones.
// loadIgnore loads the global low-attention ignore rules. A missing config
// means the built-in defaults; an unreadable one also keeps the defaults and
// is reported on the tree page.
func (m *model) loadIgnore() {
	rules, err := diff.LoadIgnoreRules(diff.IgnoreConfigPath())
	m.ignore = rules
	if err != nil {
		m.ignoreErr = err.Error()
	} else {
		m.ignoreErr = ""
	}
}

func (m *model) reload() error {
	files, err := m.repo.ListChanged(m.compare, m.source.Rev(), m.target.Rev(), m.ignore.Match)
	if err != nil {
		return err
	}
	m.source = m.source.Resolved(m.repo)
	m.target = m.target.Resolved(m.repo)

	reviewed := map[string]bool{}
	paths := make([]string, 0, len(files))
	for _, f := range m.files {
		if f.Reviewed {
			reviewed[f.Path] = true
		}
	}
	for i := range files {
		paths = append(paths, files[i].Path)
	}
	if m.store != nil {
		for p := range m.store.Load(m.repo, m.compare, m.source, m.target, paths) {
			reviewed[p] = true
		}
		m.comments = m.store.LoadComments(m.repo, m.compare, m.source, m.target)
	}
	for i := range files {
		files[i].Reviewed = reviewed[files[i].Path]
	}
	m.files = files
	m.listErr = ""
	m.rebuild()
	return nil
}

// rebuild filters by showAll, then rebuilds the tree and its annotations.
func (m *model) rebuild() {
	visible := make([]diff.FileEntry, 0, len(m.files))
	for _, f := range m.files {
		if !m.showAll && f.LowAttention {
			continue
		}
		visible = append(visible, f)
	}
	m.tree = diff.BuildTree(visible)
	diff.Annotate(m.tree)
	m.refreshRows()
}

// reloadCmd re-reads the change list asynchronously.
func (m *model) reloadCmd() tea.Cmd {
	base, head := m.source.Rev(), m.target.Rev()
	source, target := m.source, m.target
	repo := m.repo
	store := m.store
	match := m.ignore.Match
	mode := m.compare
	oldReviewed := map[string]bool{}
	for _, f := range m.files {
		if f.Reviewed {
			oldReviewed[f.Path] = true
		}
	}
	m.reloadGen++
	gen := m.reloadGen
	m.reloading = true
	return func() tea.Msg {
		files, err := repo.ListChanged(mode, base, head, match)
		if err != nil {
			return reloadMsg{gen: gen, err: err}
		}
		source = source.Resolved(repo)
		target = target.Resolved(repo)
		paths := make([]string, 0, len(files))
		for i := range files {
			paths = append(paths, files[i].Path)
		}
		reviewed := map[string]bool{}
		for p := range oldReviewed {
			reviewed[p] = true
		}
		var comments map[string]map[string]Comment
		if store != nil {
			for p := range store.Load(repo, mode, source, target, paths) {
				reviewed[p] = true
			}
			comments = store.LoadComments(repo, mode, source, target)
		}
		for i := range files {
			files[i].Reviewed = reviewed[files[i].Path]
		}
		return reloadMsg{gen: gen, files: files, source: source, target: target, comments: comments}
	}
}

// treePrefixLines is the number of body lines above the first file row in
// the tree view: the project root, plus the reloading / error notice lines.
func (m model) treePrefixLines() int {
	n := 1 // project root
	if m.reloading {
		n++
	}
	if m.listErr != "" {
		n++
	}
	if m.ignoreErr != "" {
		n++
	}
	if m.notice != "" {
		n++
	}
	return n
}

// treeViewport describes the tree page's visible window.
func (m model) treeViewport() viewport {
	return viewport{height: m.bodyHeight(), prefix: m.treePrefixLines()}
}

// calcViewport returns the first visible row for the current cursor without
// mutating anything.
func (m model) calcViewport() int {
	return m.treeViewport().top(m.offset, m.cursor, len(m.rows))
}

// syncViewport persists the viewport after the cursor or size changed.
func (m *model) syncViewport() {
	m.offset = m.calcViewport()
}

func (m *model) refreshRows() {
	m.rows = m.rows[:0]
	diff.VisibleRows(m.tree, 0, nil, &m.rows)
	m.cursor = clamp(m.cursor, 0, max(0, len(m.rows)-1))
}

func (m model) Init() tea.Cmd {
	if m.cur == pageRepo && !m.rps.scanned && !m.rps.loading {
		return scanRepos(m.startDir, m.rps.gen)
	}
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	nm, cmd := m.update(msg)
	if mm, ok := nm.(model); ok {
		switch mm.cur {
		case pageTree:
			mm.syncViewport()
		case pageRepo:
			mm.syncRepoViewport()
		case pagePicker:
			mm.syncPickerViewport()
		case pageClaude:
			mm.syncClaudeViewport()
		}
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

	case reposScannedMsg:
		if msg.gen != m.rps.gen {
			return m, nil
		}
		m.rps.loading = false
		m.rps.scanned = true
		if msg.err != nil {
			m.rps.err = msg.err.Error()
			return m, nil
		}
		m.rps.tree = buildRepoTree(msg.entries)
		annotateRepos(m.rps.tree)
		m.rps.refreshRows()
		return m, nil

	case commitsLoadedMsg:
		if m.cur == pagePicker {
			m.picker.applyCommits(msg)
		}
		return m, nil

	case reloadMsg:
		if msg.gen != m.reloadGen || m.repo == nil {
			return m, nil
		}
		m.reloading = false
		if msg.err != nil {
			m.listErr = msg.err.Error()
			return m, nil
		}
		m.files = msg.files
		m.source = msg.source
		m.target = msg.target
		if msg.comments != nil {
			m.comments = msg.comments
		} else {
			m.comments = nil
		}
		m.listErr = ""
		m.rebuild()
		return m, nil

	case diffLoadedMsg:
		if msg.gen != m.diffGen {
			return m, nil // superseded by a newer request
		}
		m.diffLoading = false
		if msg.err != nil {
			m.diffLines = []string{"diff failed: " + msg.err.Error()}
			m.diffPlain = plainTexts(m.diffLines)
			m.diffMeta = nil
			m.diffDisplay = nil
			m.diffCodePos = nil
			m.diffHunks = nil
			return m, nil
		}
		m.applyDiffLoaded(msg.text, msg.raw)
		return m, nil

	case claudeSentMsg:
		return m.handleClaudeSent(msg)

	case tea.MouseMsg:
		return m.handleMouse(msg)

	case tea.KeyMsg:
		return m.dispatchKey(msg)
	}
	// bubbletea passes terminal reports it does not recognise (kitty keyboard
	// protocol CSI-u and xterm modifyOtherKeys reports) as an opaque message.
	// Translate them into the equivalent tea.KeyMsg and run the same path.
	if k, ok := decodeExtraKey(msg); ok {
		return m.dispatchKey(k)
	}
	return m, nil
}

// dispatchKey routes one key message to the editor when it is open and to the
// page keymap otherwise.
func (m model) dispatchKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// The comment editor consumes the raw key message first: pasted multi-rune
	// text and Shift+Enter must reach it intact, and page shortcuts must not
	// fire while it is open.
	if m.cur == pageDiff && m.editor.open {
		if msg.Type == tea.KeyCtrlC {
			return m, tea.Quit
		}
		m.notice = ""
		m.hoverRow, m.hoverCol, m.hoverChip = 0, 0, 0
		return m.updateCommentEditor(msg)
	}
	// Fast key repeat arrives batched as one multi-rune KeyMsg whose String()
	// is "jjj", which matches no case and gets dropped. Split it so every
	// press is applied.
	if msg.Type == tea.KeyRunes && len(msg.Runes) > 1 {
		// Replay each rune through the cheap state update only, not the full
		// Update wrapper: the viewport sync is idempotent and only needed once
		// at the end. Calling Update per rune made fast key repeat O(n^2) in
		// syncViewport/row geometry for long bursts.
		mm := m
		var cmd tea.Cmd
		for _, r := range msg.Runes {
			one := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}}
			tm, c := mm.handleKey(one.String())
			if next, ok := tm.(model); ok {
				mm = next
			}
			if c != nil {
				cmd = c
			}
			if mm.quit {
				break
			}
		}
		mm.syncViewport()
		mm.syncRepoViewport()
		mm.syncPickerViewport()
		return mm, cmd
	}
	return m.handleKey(msg.String())
}

func (m model) handleKey(k string) (tea.Model, tea.Cmd) {
	m.notice = "" // a notice lasts until the next key
	m.hoverRow, m.hoverCol, m.hoverChip = 0, 0, 0
	if k == "ctrl+c" {
		return m, tea.Quit
	}
	if m.showHelp {
		return m.updateHelp(k)
	}
	if m.cur == pageClaude {
		return m.updateClaudePicker(k)
	}
	if k == "?" && !(m.cur == pageDiff && m.searchMode) {
		m.showHelp = true
		m.helpOff = 0
		return m, nil
	}

	switch m.cur {
	case pageRepo:
		return m.updateRepoPicker(k)
	case pagePicker:
		return m.updatePicker(k)
	case pageDiff:
		// While typing a search query, printable characters belong to the
		// query rather than to shortcuts.
		if m.searchMode && len(k) == 1 && k[0] >= 0x20 && k[0] < 0x7f {
			m.searchQuery += k
			m.refreshSearch(true)
			return m, nil
		}
		if k == "esc" && (m.searchMode || m.searchQuery != "") {
			m.searchMode = false
			m.searchQuery = ""
			m.searchHits = nil
			m.searchIdx = 0
			return m, nil
		}
		switch k {
		case "esc":
			if m.fromPicker {
				return m.backToRepoPicker()
			}
			m.closeDiff()
			return m, nil
		case "q", "h", "left":
			m.closeDiff()
			return m, nil
		}
		return m.updateDiff(k)
	}

	if k == "esc" && m.fromPicker {
		return m.backToRepoPicker()
	}
	switch k {
	case "esc", "q":
		return m, tea.Quit
	}
	return m.updateTree(k)
}

// projectName is the repository directory name, or a fallback for models
// built without a repository (tests, benchmarks).
func (m model) projectName() string {
	if m.repo == nil {
		return "diffwalk"
	}
	return m.repo.ProjectName()
}

// isRemote reports whether a path prefix is a configured remote name.
func (m model) isRemote(name string) bool {
	if m.repo == nil {
		return false
	}
	return m.repo.IsRemote(name)
}

// currentNode returns the tree node under the cursor.
func (m *model) currentNode() *diff.TreeNode {
	if m.cursor < 0 || m.cursor >= len(m.rows) {
		return nil
	}
	return m.rows[m.cursor].Node
}

// persist writes the current review marks to the store.
func (m *model) persist() {
	if m.store == nil {
		return
	}
	reviewed := map[string]bool{}
	paths := make([]string, 0, len(m.files))
	for _, f := range m.files {
		paths = append(paths, f.Path)
		if f.Reviewed {
			reviewed[f.Path] = true
		}
	}
	m.store.Save(m.repo, m.compare, m.source, m.target, reviewed, paths)
}

// syncReviewed writes tree-side marks back to m.files (the tree holds a copy)
// and refreshes the per-directory counters, then persists.
func (m *model) syncReviewed() {
	idx := map[string]int{}
	for i := range m.files {
		idx[m.files[i].Path] = i
	}
	var walk func([]*diff.TreeNode)
	walk = func(ns []*diff.TreeNode) {
		for _, n := range ns {
			if n.IsDir {
				walk(n.Children)
				continue
			}
			if n.File != nil {
				if i, ok := idx[n.File.Path]; ok {
					m.files[i].Reviewed = n.File.Reviewed
				}
			}
		}
	}
	walk(m.tree)
	diff.Annotate(m.tree)
	m.persist()
}
