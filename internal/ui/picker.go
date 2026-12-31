package ui

import (
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/git"
)

type refItem struct {
	kind    int
	ref     git.Ref // the value this row selects
	subject string  // commit subject, empty for branches
	author  string  // commit author, empty for branches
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

	branches        []refItem
	commits         []refItem
	bcursor         int
	ccursor         int
	boffset         int
	coffset         int
	branch          string // branch whose commits are shown
	filter          string // applies to the branch column
	filterCursor    int    // rune cursor in the branch filter input
	searching       bool   // true while typing a filter
	curBranch       string // checked-out branch name
	repo            *git.Repository
	commitCache     map[string]*commitCacheEntry // branch -> loaded pages, avoids repeated git log
	commitGen       int                          // guards against stale async commit loads
	commitInst      int                          // identity of this picker state; a fetch carries both gen and inst
	commitsFor      string                       // branch whose commits are loaded/loading
	commitsLoading  bool                         // first page of a branch is in flight
	loadingMore     bool                         // a later page is in flight
	pendingSkip     int                          // skip of the in-flight later page
	commitExhausted bool                         // history of the current branch is fully loaded
	wantCommit      string                       // commit to focus once its branch's commits arrive
	pendingCmd      tea.Cmd                      // set by loadCommits when a fetch must run
	reloadCursor    int                          // cursor row to restore after a picker reload
	reloadCursorOK  bool
	// filterCache caches the visibleBranches result for one filter query so
	// repeated reads per keypress/render do not re-score and re-sort every
	// branch. It is a shared pointer because model copies are made by value
	// in Update/View; a fresh picker gets a fresh cache.
	filterCache *branchFilterCache
}

// branchFilterCache holds the last visibleBranches result for one filter
// query. A query mismatch invalidates it; a fresh picker state (newPicker /
// pickerReload) allocates a new cache so branch-list reloads never reuse old
// results.
type branchFilterCache struct {
	query string
	ok    bool
	items []refItem
}

// commitCacheEntry holds the pages loaded so far for one branch. exhausted
// records that the history ended, so switching back does not re-request it.
type commitCacheEntry struct {
	items     []refItem
	exhausted bool
}

// commitsLoadedMsg carries one page of commits for a branch, loaded off the
// update path so fast cursor movement never blocks on git. requested is the
// page size the fetch asked for; a short or empty page marks the history
// exhausted.
type commitsLoadedMsg struct {
	gen       int
	inst      int
	branch    string
	skip      int
	requested int
	items     []refItem
}

// pickerInstSeq is a process-wide counter seeding each new picker's commitInst.
// commitGen restarts at 0 inside a fresh pickerState, so the instance id keeps
// a page started by a previous picker (side switch or reload) from matching.
var pickerInstSeq int

// visibleBranches applies the query as a fuzzy match: the characters must
// appear in order, but not adjacently. "rtw" finds "origin/feature/retro_review-workflow".
// Matches are ordered by how early and how tightly they match.
func (p *pickerState) visibleBranches() []refItem {
	if p.filter == "" {
		return p.branches
	}
	if p.filterCache != nil && p.filterCache.ok && p.filterCache.query == p.filter {
		return p.filterCache.items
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
	if p.filterCache == nil {
		p.filterCache = &branchFilterCache{}
	}
	p.filterCache.items = out
	p.filterCache.query = p.filter
	p.filterCache.ok = true
	return out
}

// fuzzyScore reports whether every rune of query appears in s in order, and
// returns a cost that prefers earlier and more contiguous matches. Matching
// and scoring walk rune positions (never byte offsets) so non-ASCII branch
// names match and rank the same way ASCII names do.
func fuzzyScore(s, query string) (int, bool) {
	runes := []rune(strings.ToLower(s))
	q := []rune(strings.ToLower(query))
	pos := 0
	score := 0
	lastHit := -2
	for _, qr := range q {
		found := -1
		for i := pos; i < len(runes); i++ {
			if runes[i] == qr {
				found = i
				break
			}
		}
		if found < 0 {
			return 0, false
		}
		score += found // later matches cost more
		if found != lastHit+1 {
			score += 4 // a gap costs more than an early match
		}
		lastHit = found
		pos = found + 1
	}
	return score, true
}

func (p *pickerState) cursor() *int {
	if p.col == 0 {
		return &p.bcursor
	}
	return &p.ccursor
}

func (p *pickerState) list() []refItem {
	if p.col == 0 {
		return p.visibleBranches()
	}
	return p.commits
}

func newPicker(m model, side pickTarget) pickerState {
	// The commit column is the child list the user acts on: open with it
	// focused so the first arrow/wheel moves commits, not branches. The branch
	// column stays visible and one click (or Tab) away.
	pickerInstSeq++
	p := pickerState{editing: side, repo: m.repo, col: 1, commitCache: map[string]*commitCacheEntry{}, commitInst: pickerInstSeq, filterCache: &branchFilterCache{}}

	cur := ""
	if m.repo != nil {
		for _, b := range m.repo.ListBranches() {
			if b.Current {
				cur = b.Name
			}
			p.branches = append(p.branches, refItem{
				kind: refBranch,
				ref:  git.Ref{Branch: b.Name, Short: b.Short},
				when: b.When, head: b.Current,
			})
		}
	}
	p.curBranch = cur

	// Open on the branch this side remembers. A commit reached from several
	// branches reopens on the one it was chosen on, which is why Ref carries
	// the branch and not just the hash.
	want := m.base
	if side == editHead {
		want = m.head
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

	p.wantCommit = want.Commit
	// loadCommits fills synchronously when the branch's commits are cached;
	// otherwise the picker opens with an empty commit column and the caller
	// runs pendingLoadCmd to fetch them.
	p.pendingCmd = p.loadCommits(m)
	if !p.applyPendingCommit() && p.pendingCmd == nil {
		// The branch's first page was served from cache but the remembered
		// commit is older: page forward until it is found.
		p.pendingCmd = p.moreCommits(m)
	}
	return p
}

// commitPageSize is the number of commits one fetch loads: the rows the
// commit column can show at the current terminal height, so a page matches
// what is actually visible instead of a fixed cap.
func (m model) commitPageSize() int {
	return max(1, m.pickerViewport().listRows())
}

// pendingLoadCmd returns and clears the async command started by the last
// loadCommits call, if any.
func (p *pickerState) pendingLoadCmd() tea.Cmd {
	cmd := p.pendingCmd
	p.pendingCmd = nil
	return cmd
}

// applyPendingCommit places the cursor on the remembered commit once the
// commit column for its branch has loaded enough pages to contain it. It
// reports whether the search is finished (found, or the history ended).
func (p *pickerState) applyPendingCommit() bool {
	if p.wantCommit == "" {
		return true
	}
	for i, c := range p.commits {
		if c.ref.Commit == p.wantCommit {
			p.ccursor = i
			p.col = 1
			p.wantCommit = ""
			return true
		}
	}
	if p.commitExhausted || p.branch == "" || p.repo == nil {
		// The remembered commit is not in this branch's history (or there is
		// no fetch that could bring it in).
		p.wantCommit = ""
		return true
	}
	return false
}

// commitItems converts git log entries into picker rows.
func commitItems(branch string, entries []git.CommitEntry) []refItem {
	items := make([]refItem, 0, len(entries))
	for _, c := range entries {
		items = append(items, refItem{
			kind:    refCommit,
			ref:     git.Ref{Branch: branch, Commit: c.Hash, Short: c.Short},
			subject: c.Subject,
			author:  c.Author,
			when:    c.When,
		})
	}
	return items
}

// fetchCommitPage returns a command that loads one page of commits: skip is
// the number of newest commits already loaded, n the page size.
func (p *pickerState) fetchCommitPage(branch string, skip, n int) tea.Cmd {
	repo := p.repo
	gen := p.commitGen
	inst := p.commitInst
	return func() tea.Msg {
		items := commitItems(branch, repo.ListCommitsPage(branch, skip, n))
		return commitsLoadedMsg{gen: gen, inst: inst, branch: branch, skip: skip, requested: n, items: items}
	}
}

// loadCommits resets the commit column for the selected branch and loads the
// first page (sized to the visible rows) unless the branch is already cached.
// Every call bumps the commit generation so in-flight pages of the previous
// branch are dropped.
func (p *pickerState) loadCommits(m model) tea.Cmd {
	p.commits = nil
	p.ccursor, p.coffset = 0, 0
	p.commitsLoading = false
	p.loadingMore = false
	p.pendingSkip = 0
	p.commitExhausted = false
	p.reloadCursorOK = false
	// Every reset invalidates any page still in flight, whether it was for
	// this branch or the previous one.
	p.commitGen++
	if p.commitCache == nil {
		p.commitCache = map[string]*commitCacheEntry{}
	}
	vis := p.visibleBranches()
	if p.bcursor < 0 || p.bcursor >= len(vis) {
		p.branch = "" // the header must not keep naming the previous branch
		p.commitsFor = ""
		return nil
	}
	it := vis[p.bcursor]
	branch := it.ref.Branch
	if it.kind == refWorktree {
		// The tree row lists HEAD's commits underneath.
		branch = p.curBranch
	}
	if branch == "" {
		return nil
	}
	p.branch = branch
	p.commitsFor = branch
	// The head's default is the working tree, which is not a branch, so it
	// cannot live in the branch column. It sits at the top of the commit
	// column as the "no commit pinned" option.
	wt := 0
	if p.editing == editHead && branch == p.curBranch {
		p.commits = append(p.commits, refItem{kind: refWorktree, ref: git.Ref{}})
		wt = 1
	}
	if p.repo == nil {
		return nil
	}
	rows := m.pickerViewport().listRows()
	if entry, ok := p.commitCache[branch]; ok {
		// Switching back resets paging to one displayed page; the remaining
		// cached rows stay in the cache and are re-requested as the user
		// scrolls. The working-tree row counts toward the visible page.
		show := min(len(entry.items), rows-wt)
		p.commits = append(p.commits, entry.items[:show]...)
		p.commitExhausted = show == len(entry.items) && entry.exhausted
		if p.commitExhausted || len(p.commits) >= rows {
			return nil
		}
		// The cache is short of the visible rows and the history is not
		// exhausted: fetch the next page beyond what the cache has.
		p.commitsLoading = true
		skip := len(entry.items)
		return p.fetchCommitPage(branch, skip, max(1, rows-wt))
	}
	p.commitsLoading = true
	return p.fetchCommitPage(branch, 0, max(1, rows-wt))
}

// worktreeRows is the number of leading working-tree rows in the commit
// column (one when editing the head on the checked-out branch).
func (p *pickerState) worktreeRows() int {
	if p.editing == editHead && p.branch == p.curBranch && len(p.commits) > 0 && p.commits[0].kind == refWorktree {
		return 1
	}
	return 0
}

// moreCommits starts loading the next page for the current branch when the
// history is not exhausted and no page is already in flight.
func (p *pickerState) moreCommits(m model) tea.Cmd {
	if p.repo == nil || p.branch == "" || p.commitsLoading || p.loadingMore || p.commitExhausted {
		return nil
	}
	loaded := len(p.commits) - p.worktreeRows()
	p.loadingMore = true
	p.pendingSkip = loaded
	p.commitGen++
	rows := m.pickerViewport().listRows()
	return p.fetchCommitPage(p.branch, loaded, max(1, rows-p.worktreeRows()))
}

// commitEndMode selects which page-end trigger to evaluate: filling an
// underfilled column, keyboard cursor proximity, or a wheel/scroll hitting
// the loaded bottom.
type commitEndMode int

const (
	endFill commitEndMode = iota
	endCursor
	endWheel
)

// nearCommitEnd reports whether a page should be requested for mode: filling
// a column shorter than the viewport, the keyboard cursor sitting within a
// few rows of the loaded end, or a wheel reaching the loaded bottom while the
// pointer is over the commit column.
func (m model) nearCommitEnd(mode commitEndMode) bool {
	p := &m.picker
	if p.repo == nil || p.branch == "" || p.commitsLoading || p.loadingMore || p.commitExhausted {
		return false
	}
	rows := m.pickerViewport().listRows()
	switch mode {
	case endFill:
		return len(p.commits) < rows
	case endWheel:
		// The wheel scrolls the column under the pointer; once the viewport is
		// showing the loaded bottom (including a column that fits the
		// viewport), request the next page.
		top := m.pickerViewport().clamp(p.coffset, len(p.commits))
		return len(p.commits) == 0 || top+rows >= len(p.commits)
	default:
		if p.col != 1 {
			return false
		}
		threshold := 3
		return p.ccursor >= len(p.commits)-threshold
	}
}

// maybeMoreCommits fills the commit column when it has fewer rows than the
// viewport can show (resize, reload, cache hit). Pointer receiver:
// moreCommits marks the page as in flight on the picker state.
func (m *model) maybeMoreCommits() tea.Cmd {
	if !m.nearCommitEnd(endFill) {
		return nil
	}
	return m.picker.moreCommits(*m)
}

// commitCursorPaged requests the next page when keyboard movement brings the
// commit cursor close to the loaded end.
func (m *model) commitCursorPaged() tea.Cmd {
	if !m.nearCommitEnd(endCursor) {
		return nil
	}
	return m.picker.moreCommits(*m)
}

// commitWheelPaged requests the next page when a wheel press over the commit
// column reaches the loaded bottom.
func (m *model) commitWheelPaged() tea.Cmd {
	if !m.nearCommitEnd(endWheel) {
		return nil
	}
	return m.picker.moreCommits(*m)
}

// applyCommits installs one completed page. Stale pages (superseded by a
// branch switch or reset) are dropped before they touch the cache. It returns
// a follow-up command when more pages are needed (still searching for the
// remembered commit, or the page did not fill the screen).
func (m *model) applyCommits(msg commitsLoadedMsg) tea.Cmd {
	p := &m.picker
	if p.commitCache == nil {
		p.commitCache = map[string]*commitCacheEntry{}
	}
	if msg.gen != p.commitGen || msg.inst != p.commitInst || msg.branch != p.commitsFor {
		return nil // superseded by newer movement
	}
	if msg.skip > 0 && msg.skip != p.pendingSkip {
		return nil
	}
	entry := p.commitCache[msg.branch]
	if entry == nil {
		entry = &commitCacheEntry{}
		p.commitCache[msg.branch] = entry
	}
	if msg.skip == 0 {
		entry.items = nil
	}
	if len(entry.items) > msg.skip {
		entry.items = entry.items[:msg.skip]
	}
	entry.items = append(entry.items, msg.items...)
	// Recompute exhaustion from this page: a full page means more history may
	// follow, so a cached branch revisited after reaching the end must not
	// stay marked exhausted from the previous visit.
	entry.exhausted = len(msg.items) < msg.requested
	p.commitExhausted = entry.exhausted
	if msg.skip == 0 {
		p.commitsLoading = false
	} else {
		p.loadingMore = false
	}
	// Rebuild the visible rows from the cache (plus the head's working
	// tree row) so out-of-order or duplicate pages cannot corrupt the list.
	p.commits = nil
	if p.editing == editHead && msg.branch == p.curBranch {
		p.commits = append(p.commits, refItem{kind: refWorktree, ref: git.Ref{}})
	}
	p.commits = append(p.commits, entry.items...)
	if msg.skip == 0 {
		p.ccursor, p.coffset = 0, 0
		if p.reloadCursorOK {
			p.ccursor = clamp(p.reloadCursor, 0, max(0, len(p.commits)-1))
			p.reloadCursorOK = false
		}
	}
	found := p.applyPendingCommit()
	if !found {
		// Still looking for the remembered commit: keep paging until found.
		return p.moreCommits(*m)
	}
	if len(p.commits) < m.pickerViewport().listRows() && !p.commitExhausted {
		return p.moreCommits(*m)
	}
	return nil
}

// ---------- picker update ----------

// openPicker switches to the picker for one side and starts any async commit
// load it needs.
func (m model) openPicker(side pickTarget) (tea.Model, tea.Cmd) {
	// Opening the ref picker from the diff page leaves the diff for the tree
	// (cancel or pick); clear the committed diff search so reopening a file
	// from the tree starts clean instead of resurrecting the old query.
	if m.cur == pageDiff {
		m.clearDiffSearch()
	}
	m.resetTransient()
	m.listClick.reset()
	m.picker = newPicker(m, side)
	m.showHelp = false
	m.helpSearching = false
	m.helpQuery = ""
	m.cur = pagePicker
	// newPicker may have started an async load; the state records the pending
	// branch, so issue the command for it now.
	return m, m.picker.pendingLoadCmd()
}

// finishPick closes the picker and starts an async reload of the change list,
// the same path as the refresh key and compare-mode toggle, so confirming a
// ref never blocks the input loop.
func (m model) finishPick() (tea.Model, tea.Cmd) {
	m.listClick.reset()
	m.diffFromOverview = false
	m.cur = pageTree
	m.cursor = 0
	m.offset = 0
	return m, m.reloadCmd()
}

// branchDefault returns the value a double-click on branch row idx picks: the
// working tree when editing the head on the checked-out branch, otherwise
// the branch itself (its latest commit, same as pressing Enter on that row).
// normalizePick turns a commit that is the latest commit of its branch into
// a branch reference, so the comparison follows the branch tip instead of
// staying pinned to a fixed hash. A historical commit (or a pick made before
// its branch's commits loaded) is returned unchanged.
func (p *pickerState) normalizePick(chosen git.Ref) git.Ref {
	if chosen.Commit == "" || chosen.Branch == "" {
		return chosen
	}
	items := p.commits
	if p.branch != chosen.Branch {
		if e := p.commitCache[chosen.Branch]; e != nil {
			items = e.items
		} else {
			items = nil
		}
	}
	for _, it := range items {
		if it.kind == refCommit && it.ref.Commit != "" {
			if it.ref.Commit == chosen.Commit {
				return git.Ref{Branch: chosen.Branch, Short: chosen.Short}
			}
			break
		}
	}
	return chosen
}

func (p *pickerState) branchDefault(idx int) git.Ref {
	vis := p.visibleBranches()
	if idx < 0 || idx >= len(vis) {
		return git.Ref{}
	}
	it := vis[idx]
	if p.editing == editHead && it.ref.Branch == p.curBranch {
		return git.Ref{}
	}
	return it.ref
}

// pickerViewport describes the picker page's visible window. The body has a
// one-line column header above the data rows.
func (m model) pickerViewport() viewport {
	return viewport{height: m.bodyHeight(), prefix: 1}
}

// syncPickerViewport persists both column offsets after cursor or size moves.
func (m *model) syncPickerViewport() {
	vp := m.pickerViewport()
	p := &m.picker
	p.boffset = vp.top(p.boffset, p.bcursor, len(p.visibleBranches()))
	p.coffset = vp.top(p.coffset, p.ccursor, len(p.commits))
}

// updatePicker dispatches a ref-picker key through the keymap table.
func (m model) updatePicker(k string) (tea.Model, tea.Cmd) {
	nm, cmd, _ := m.dispatchContext(ctxPicker, k)
	return nm, cmd
}

func (m model) pickerMove(k string) (tea.Model, tea.Cmd) {
	p := &m.picker
	cur := p.cursor()
	list := p.list()
	switch k {
	case "up", "k":
		if *cur > 0 {
			*cur--
			if p.col == 0 {
				p.wantCommit = ""
				return m, p.loadCommits(m)
			}
		}
	case "down", "j":
		if *cur < len(list)-1 {
			*cur++
			if p.col == 0 {
				p.wantCommit = ""
				return m, p.loadCommits(m)
			}
		}
	}
	if p.col == 1 {
		return m, m.commitCursorPaged()
	}
	return m, nil
}

// pickerHalfPage moves the focused column's cursor half a visible page up or
// down (PgUp/Ctrl+U, PgDn/Ctrl+D). The branch column reloads the selected
// branch's commits like arrow movement; the commit column keeps the existing
// end-of-list paging trigger.
func (m model) pickerHalfPage(k string) (tea.Model, tea.Cmd) {
	p := &m.picker
	delta := m.pickerViewport().halfRows()
	if k == "pgup" || k == "ctrl+u" {
		delta = -delta
	}
	cur := p.cursor()
	list := p.list()
	if len(list) == 0 {
		return m, nil
	}
	before := *cur
	*cur = clamp(*cur+delta, 0, len(list)-1)
	if p.col == 0 {
		if *cur == before {
			// No movement: keep the commit selection and avoid reloading.
			return m, nil
		}
		p.wantCommit = ""
		return m, p.loadCommits(m)
	}
	return m, m.commitCursorPaged()
}

func (m model) pickerGoto(k string) (tea.Model, tea.Cmd) {
	p := &m.picker
	cur := p.cursor()
	list := p.list()
	if k == "g" || k == "home" {
		*cur = 0
	} else {
		*cur = max(0, len(list)-1)
	}
	if p.col == 0 {
		p.wantCommit = ""
		return m, p.loadCommits(m)
	}
	if k == "G" || k == "end" {
		return m, m.commitCursorPaged()
	}
	return m, nil
}

func (m model) pickerColumn(k string) (tea.Model, tea.Cmd) {
	p := &m.picker
	p.col = 1 - p.col
	return m, nil
}

func (m model) pickerSearch(k string) (tea.Model, tea.Cmd) {
	p := &m.picker
	// Search is explicit. Treating every stray byte as filter input let
	// terminal escape fragments (from a wheel event the terminal failed
	// to translate) corrupt the list.
	p.searching = true
	p.col = 0
	p.filter = ""
	p.filterCursor = 0
	p.bcursor, p.boffset = 0, 0
	return m, p.loadCommits(m)
}

func (m model) pickerPick(k string) (tea.Model, tea.Cmd) {
	p := &m.picker
	cur := p.cursor()
	list := p.list()
	if len(list) == 0 {
		return m, nil
	}
	var chosen git.Ref
	if p.col == 0 {
		// A branch row picks the branch itself, i.e. its tip.
		chosen = list[*cur].ref
	} else {
		chosen = p.normalizePick(p.commits[*cur].ref)
	}
	if p.editing == editBase {
		m.base = chosen
	} else {
		// an empty Ref means "uncommitted changes on HEAD", the default
		m.head = chosen
	}
	return m.finishPick()
}

func (m model) pickerEnd(k string) (tea.Model, tea.Cmd) {
	p := &m.picker
	if k == "b" {
		if p.editing != editBase {
			return m.openPicker(editBase)
		}
		return m, nil
	}
	if p.editing != editHead {
		return m.openPicker(editHead)
	}
	return m, nil
}

// pickerReload rereads the branch list and the visible branch's first page,
// keeping the picker open on the same branch and cursor when it still exists.
func (m model) pickerReload(k string) (tea.Model, tea.Cmd) {
	p := &m.picker
	if p.repo == nil {
		return m, nil
	}
	keepBranch := p.branch
	keepCursor := p.ccursor
	keepCol := p.col
	keepFilter := p.filter
	keepSearching := p.searching
	keepCommit := ""
	if p.col == 1 && p.ccursor >= 0 && p.ccursor < len(p.commits) && p.commits[p.ccursor].ref.Commit != "" {
		keepCommit = p.commits[p.ccursor].ref.Commit
	}
	m.picker = newPicker(m, p.editing)
	p = &m.picker
	p.filter = keepFilter
	p.searching = keepSearching
	p.col = keepCol
	if keepBranch != "" {
		for i, it := range p.visibleBranches() {
			if it.ref.Branch == keepBranch {
				p.bcursor = i
				break
			}
		}
	}
	p.wantCommit = keepCommit
	p.reloadCursor = keepCursor
	p.reloadCursorOK = keepCommit == ""
	// Drop the initial command newPicker started; this reload issues its own
	// first-page fetch (or none when the branch is filtered out).
	p.pendingCmd = nil
	cmd := p.loadCommits(m)
	if cmd == nil {
		if p.branch == "" {
			// No branch is selected, so nothing can consume the restore state.
			p.reloadCursorOK = false
			p.wantCommit = ""
			return m, nil
		}
		// A cached branch may still need its visible rows filled or its
		// remembered commit paged in.
		if p.wantCommit != "" {
			cmd = p.moreCommits(m)
		} else if len(p.commits) < m.pickerViewport().listRows() && !p.commitExhausted {
			cmd = p.moreCommits(m)
		}
	}
	return m, cmd
}

// ---------- picker view ----------

// branchLabel renders a branch name, colouring the remote prefix and the
// local name separately so "origin/x" reads as a remote branch rather than a
// strange local one.
// pickerBranchRow renders one branch-column row (before column fill/clip and
// hover background) into a single pre-sized builder, matching the old string
// concatenation byte for byte.
func (m model) pickerBranchRow(it refItem, width int) string {
	var b lineBuilder
	b.prealloc(width)
	if it.kind == refWorktree {
		b.addColored(m.theme.Dim, "  ")
		b.addColored(m.theme.Accent, "working tree")
		return b.String()
	}
	b.add(" ")
	switch {
	case it.ref.Branch == m.currentSideBranch():
		b.addColored(m.theme.Accent, "* ")
	case it.head:
		b.addColored(m.theme.Added, "● ")
	default:
		b.addColored(m.theme.Dim, "  ")
	}
	if q := m.picker.filter; q != "" {
		m.writeBranchLabelSpans(&b, it.ref.Branch, it.ref.Branch == m.currentSideBranch(), fuzzyMatchSpans(it.ref.Branch, q))
		return b.String()
	}
	m.writeBranchLabel(&b, it.ref.Branch, it.ref.Branch == m.currentSideBranch())
	return b.String()
}

// writeBranchLabelSpans writes branchLabel(name, current) with the query's
// fuzzy match spans emphasised in bold accent. With no spans it is identical
// to writeBranchLabel; the remote prefix stays italic faint either way.
func (m model) writeBranchLabelSpans(b *lineBuilder, name string, current bool, spans [][2]int) {
	if len(spans) == 0 {
		m.writeBranchLabel(b, name, current)
		return
	}
	nameColor := m.theme.Body
	if current {
		nameColor = m.theme.Accent
	}
	italic := func(write func()) {
		b.sb.WriteString("\033[3m")
		write()
		b.sb.WriteString("\033[23m")
	}
	if remote, rest, ok := strings.Cut(name, "/"); ok && m.isRemote(remote) {
		prefix := remote + "/"
		offset := len([]rune(prefix))
		// Split the spans between the italic faint prefix and the rest.
		var pSpans, rSpans [][2]int
		for _, sp := range spans {
			if sp[0] < offset {
				end := min(sp[1], offset)
				pSpans = append(pSpans, [2]int{sp[0], end})
				if sp[1] > offset {
					rSpans = append(rSpans, [2]int{0, sp[1] - offset})
				}
				continue
			}
			rSpans = append(rSpans, [2]int{sp[0] - offset, sp[1] - offset})
		}
		italic(func() { b.writeMatchText(m.theme.Faint, false, m.theme.Accent, prefix, pSpans) })
		b.writeMatchText(nameColor, false, m.theme.Accent, rest, rSpans)
		return
	}
	b.writeMatchText(nameColor, false, m.theme.Accent, name, spans)
}

// writeBranchLabel writes branchLabel(name, current) into b: a remote prefix
// is italic faint, the branch name is body or accent.
func (m model) writeBranchLabel(b *lineBuilder, name string, current bool) {
	nameColor := m.theme.Body
	if current {
		nameColor = m.theme.Accent
	}
	if remote, rest, ok := strings.Cut(name, "/"); ok && m.isRemote(remote) {
		b.sb.WriteString("\033[3m")
		b.addColored(m.theme.Faint, remote+"/")
		b.sb.WriteString("\033[23m")
		b.addColored(nameColor, rest)
		return
	}
	b.addColored(nameColor, name)
}

// pickerCommitWorktreeRow renders the working-tree row of the commit column.
func (m model) pickerCommitWorktreeRow(width int) string {
	var b lineBuilder
	b.prealloc(width)
	b.add(" ")
	if m.currentSideBranch() == "" && m.currentSideCommit() == "" {
		b.addColored(m.theme.Accent, "* ")
	} else {
		b.addColored(m.theme.Dim, "  ")
	}
	b.addColored(m.theme.Accent, "working tree")
	b.addColored(m.theme.Dim, "  uncommitted changes")
	return b.String()
}

// pickerCommitRow renders one commit-column row (before column fill/clip and
// hover background): gutter · hash · author · time · subject.
func (m model) pickerCommitRow(it refItem, width int) string {
	return m.pickerCommitRowFor(it, width, m.effectiveCommit(), m.currentSideBranch())
}

// pickerCommitRowFor is pickerCommitRow with the side's effective commit and
// branch already resolved, so rendering a column does not rescan the commit
// list once per row.
func (m model) pickerCommitRowFor(it refItem, width int, effCommit, curBranch string) string {
	// Highlight only the side being edited: the same commit can sit in
	// another branch's list without being this side's current pick.
	cur := it.ref.Commit == effCommit && it.ref.Branch == curBranch
	hashColor := m.theme.Hash
	var b lineBuilder
	b.prealloc(width)
	b.add(" ")
	if cur {
		hashColor = m.theme.Accent
		b.addColored(m.theme.Accent, "* ")
	} else {
		b.addColored(m.theme.Dim, "  ")
	}
	// Author and time are column-aligned so the subject starts at the same
	// place on every row.
	author := fill(clip(it.author, 14), 14)
	b.addColored(hashColor, it.ref.Short)
	b.add("  ")
	b.addColored(m.theme.Dim, author)
	b.add(" ")
	b.addColored(m.theme.Faint, fill(it.when, 13))
	b.add(" ")
	b.addColored(m.theme.Body, clip(it.subject, max(8, width-44)))
	return b.String()
}

// pickerLeftHeader renders the branches column header with search/filter text.
func (m model) pickerLeftHeader(vis []refItem, width int) string {
	var b lineBuilder
	b.prealloc(width)
	if p := &m.picker; p.col == 0 {
		b.addColored(m.theme.Accent, " branches")
	} else {
		b.addColored(m.theme.Dim, " branches")
	}
	if p := &m.picker; p.searching {
		b.addColored(m.theme.Accent, " /"+p.filter+"_")
	} else if p.filter != "" {
		b.addColored(m.theme.Dim, " /"+p.filter)
	}
	if m.picker.filter != "" {
		b.addColored(m.theme.Faint, " "+itoa(len(vis))+"/"+itoa(len(m.picker.branches)))
	}
	lc := b.String()
	if vw(lc) > width {
		lc = clip(lc, width)
	}
	return lc
}

// pickerRightHeader renders the commits column header with the branch name.
func (m model) pickerRightHeader(width int) string {
	var b lineBuilder
	b.prealloc(width)
	if m.picker.col == 1 {
		b.addColored(m.theme.Accent, " commits")
	} else {
		b.addColored(m.theme.Dim, " commits")
	}
	if m.picker.branch != "" {
		b.addColored(m.theme.Faint, "  in ")
		m.writeBranchLabel(&b, m.picker.branch, true)
	}
	return b.String()
}

// currentSideRef is the ref this picker is editing, for highlighting.
func (m model) currentSideRef() git.Ref {
	if m.picker.editing == editBase {
		return m.base
	}
	return m.head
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

// pickerColumns splits the screen: branches narrow, commits wide. On a very
// narrow terminal the left column shrinks so the right column never goes
// negative (column rows are padded and measured with width-2 separators).
func (m model) pickerColumns() (leftW, rightW int) {
	total := m.width
	leftW = total * 2 / 5
	if leftW < 22 {
		leftW = 22
	}
	if leftW > 44 {
		leftW = 44
	}
	if leftW > total-3 {
		leftW = max(0, total-3)
	}
	rightW = max(0, total-leftW-3) // 3 = " │ "
	return leftW, rightW
}

func (m model) viewPicker() string {
	bodyH := m.bodyHeight()
	p := &m.picker
	leftW, rightW := m.pickerColumns()

	vis := p.visibleBranches()

	// View must not mutate state (the receiver is a copy); offsets are synced
	// in Update only when the cursor moves. Draw from the clamped stored
	// offsets so rendering and mouse handling map the same rows after a wheel
	// scroll that leaves a cursor outside the window.
	vp := m.pickerViewport()
	btop := vp.clamp(p.boffset, len(vis))
	ctop := vp.clamp(p.coffset, len(p.commits))

	leftLines := make([]string, 0, bodyH)
	if len(vis) == 0 {
		msg := "no branches"
		if p.filter != "" {
			msg = "no match"
		}
		// An empty column centres its message in the data rows below the
		// column header, matching the other pages' empty states. Pad each
		// row to the column width so the │ separator stays aligned.
		leftLines = append(leftLines, padColumn(centerBlock([]string{fg(m.theme.Dim, msg)}, leftW, bodyH), leftW)...)
	}
	for i := btop; i < len(vis) && len(leftLines) < bodyH; i++ {
		it := vis[i]
		sel := i == p.bcursor
		focused := p.col == 0

		line := m.pickerBranchRow(it, leftW)
		line = fillClip(line, leftW)
		hovered := m.hoverCol == 0 && m.hoverRow == i+1
		line = withHover(line, sel && focused, hovered, m.theme)
		leftLines = append(leftLines, line)
	}
	for len(leftLines) < bodyH {
		leftLines = append(leftLines, spaceString(leftW))
	}

	rightLines := make([]string, 0, bodyH)
	if len(p.commits) == 0 {
		// See leftLines: an empty commit column centres its message too and
		// pads rows to the column width.
		rightLines = append(rightLines, padColumn(centerBlock([]string{fg(m.theme.Dim, "no commits")}, rightW, bodyH), rightW)...)
	}
	// Resolve what this side points at once per frame instead of scanning
	// the commit list inside every rendered row.
	effCommit := m.effectiveCommit()
	curBranch := m.currentSideBranch()
	for i := ctop; i < len(p.commits) && len(rightLines) < bodyH; i++ {
		it := p.commits[i]
		sel := i == p.ccursor
		focused := p.col == 1

		if it.kind == refWorktree {
			line := m.pickerCommitWorktreeRow(rightW)
			line = fillClip(line, rightW)
			hovered := m.hoverCol == 1 && m.hoverRow == i+1
			line = withHover(line, sel && focused, hovered, m.theme)
			rightLines = append(rightLines, line)
			continue
		}
		line := m.pickerCommitRowFor(it, rightW, effCommit, curBranch)
		line = fillClip(line, rightW)
		hovered := m.hoverCol == 1 && m.hoverRow == i+1
		line = withHover(line, sel && focused, hovered, m.theme)
		rightLines = append(rightLines, line)
	}
	for len(rightLines) < bodyH {
		rightLines = append(rightLines, spaceString(rightW))
	}

	lc := m.pickerLeftHeader(vis, leftW)
	rc := m.pickerRightHeader(rightW)
	sep := fg(m.theme.Guide, " │ ")

	body := make([]string, 0, bodyH)
	body = append(body, fillClip(lc, leftW)+sep+fill(rc, rightW))
	for i := 0; i < bodyH; i++ {
		body = append(body, leftLines[i]+sep+rightLines[i])
	}

	return m.scaffoldLines(body)
}

// padColumn pads each emitted column row (including blank padding rows) to
// width so the │ separator stays on the same screen column across rows.
func padColumn(lines []string, width int) []string {
	out := make([]string, len(lines))
	for i, ln := range lines {
		out[i] = fillClip(ln, width)
	}
	return out
}
