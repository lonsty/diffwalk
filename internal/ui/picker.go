package ui

import (
	"fmt"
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
// pickerMode is the top mode bar of the unified comparison picker: ref range
// (base branch + target branch/working tree), a single commit, or a
// contiguous commit range.
type pickerMode int

const (
	pickerModeRange pickerMode = iota
	pickerModeCommit
	pickerModeCommits
)

func (m pickerMode) String() string {
	switch m {
	case pickerModeCommit:
		return "commit"
	case pickerModeCommits:
		return "commits"
	}
	return "range"
}

type pickerState struct {
	editing pickTarget
	mode    pickerMode
	col     int // 0 = branches, 1 = commits
	// selAnchor is the commit row where a contiguous selection started; -1
	// means no selection is active. selFocus is the moving end of the range
	// (usually the commit cursor).
	selAnchor int
	selFocus  int
	// dragging is true while the left mouse button is held in the commit
	// column for a drag selection.
	dragging bool

	branches       []refItem
	commits        []refItem
	bcursor        int
	ccursor        int
	boffset        int
	coffset        int
	branch         string // branch whose commits are shown
	filter         string // applies to the branch column
	searching      bool   // true while typing a filter
	curBranch      string // checked-out branch name
	repo           *git.Repository
	commitCache    map[string][]refItem // branch -> commits, avoids repeated git log
	commitFull     map[string]bool      // branch -> all commits loaded (no more pages)
	commitGen      int                  // guards against stale async commit loads
	commitsFor     string               // branch whose commits are loaded/loading
	commitsLoading bool
	// commitsExhausted is true once a page came back shorter than
	// commitPageSize (or the cache recorded the branch's history as complete).
	commitsExhausted bool
	loadingMore      bool
	loadingMoreGen   int
	wantCommit       string  // commit to focus once its branch's commits arrive
	pendingCmd       tea.Cmd // set by loadCommits when a fetch must run
}

// commitPageSize is how many commits one page request fetches. Scrolling near
// the end of the loaded rows asks for the next page, so long histories are
// reachable without loading every commit up front.
const commitPageSize = 80

// commitsLoadedMsg carries the commit list for one branch, loaded off the
// update path so fast cursor movement never blocks on git.
type commitsLoadedMsg struct {
	gen    int
	branch string
	off    int // number of real commits already loaded before this page
	items  []refItem
	more   bool // the page was full, so another page may exist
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

func (p *pickerState) list() []refItem {
	if p.col == 0 {
		return p.visibleBranches()
	}
	return p.commits
}

// selBounds returns the inclusive [lo, hi] commit-row bounds of the active
// selection and whether a selection is active.
func (p *pickerState) selBounds() (lo, hi int, ok bool) {
	if p.selAnchor < 0 || len(p.commits) == 0 {
		return 0, 0, false
	}
	a := clamp(p.selAnchor, 0, len(p.commits)-1)
	f := clamp(p.selFocus, 0, len(p.commits)-1)
	if a > f {
		a, f = f, a
	}
	// A selection on the working-tree row alone has no commit to compare.
	if p.commits[a].kind == refWorktree {
		a++
	}
	if a > f {
		return 0, 0, false
	}
	return a, f, true
}

// clearSelection drops any active commit selection.
func (p *pickerState) clearSelection() {
	p.selAnchor = -1
	p.selFocus = -1
	p.dragging = false
}

// pickerBack handles Esc/q inside the picker: an active selection clears
// first; otherwise the caller's back ladder closes the picker.
func (m model) pickerBack(k string) (tea.Model, tea.Cmd, bool) {
	p := &m.picker
	if p.searching || p.filter != "" {
		return m, nil, false
	}
	if p.selAnchor >= 0 {
		p.clearSelection()
		return m, nil, true
	}
	return m, nil, false
}

// selectCommit makes row the resting selection (a single commit).
func (p *pickerState) selectCommit(row int) {
	p.selAnchor = row
	p.selFocus = row
}

// startSelection begins a selection at the cursor row; a second press on the
// same selection start clears it.
func (p *pickerState) startSelection() {
	if p.selAnchor >= 0 {
		p.clearSelection()
		return
	}
	p.col = 1
	p.selectCommit(p.ccursor)
}

// commitRangeAt extracts the oldest and newest commit hashes and count for a
// selected inclusive [lo, hi] row range. ok is false when the range contains
// no commit rows.
func (p *pickerState) commitRangeAt(lo, hi int) (oldest, newest string, count int, ok bool) {
	for i := lo; i <= hi && i < len(p.commits); i++ {
		it := p.commits[i]
		if it.kind != refCommit || it.ref.Commit == "" {
			continue
		}
		if !ok {
			// Rows are newest first: hi is the oldest commit, lo the newest.
			ok = true
		}
	}
	if !ok {
		return "", "", 0, false
	}
	for i := hi; i >= lo; i-- {
		if i < len(p.commits) && p.commits[i].kind == refCommit && p.commits[i].ref.Commit != "" {
			oldest = p.commits[i].ref.Commit
			break
		}
	}
	for i := lo; i <= hi && i < len(p.commits); i++ {
		if p.commits[i].kind == refCommit && p.commits[i].ref.Commit != "" {
			newest = p.commits[i].ref.Commit
			break
		}
	}
	for i := lo; i <= hi && i < len(p.commits); i++ {
		if p.commits[i].kind == refCommit && p.commits[i].ref.Commit != "" {
			count++
		}
	}
	return oldest, newest, count, oldest != "" && newest != ""
}

func newPicker(m model, side pickTarget) pickerState {
	return newPickerMode(m, side, pickerModeRange)
}

func newPickerMode(m model, side pickTarget, mode pickerMode) pickerState {
	// The commit column is the child list the user acts on: open with it
	// focused so the first arrow/wheel moves commits, not branches. The branch
	// column stays visible and one click (or Tab) away.
	p := pickerState{editing: side, mode: mode, repo: m.repo, col: 1, commitCache: map[string][]refItem{}, commitFull: map[string]bool{}, selAnchor: -1, selFocus: -1}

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
	want := m.source
	if side == targetHead {
		want = m.target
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
	p.pendingCmd = p.loadCommits()
	p.applyPendingCommit()
	return p
}

// pendingLoadCmd returns and clears the async command started by the last
// loadCommits call, if any.
func (p *pickerState) pendingLoadCmd() tea.Cmd {
	cmd := p.pendingCmd
	p.pendingCmd = nil
	return cmd
}

// applyPendingCommit places the cursor on the remembered commit once the
// commit column for its branch is available.
func (p *pickerState) applyPendingCommit() {
	if p.wantCommit == "" || len(p.commits) == 0 {
		return
	}
	for i, c := range p.commits {
		if c.ref.Commit == p.wantCommit {
			p.ccursor = i
			p.col = 1
			// The remembered commit is only ever applied once, when the picker
			// opens (or once its page loads).
			p.wantCommit = ""
			return
		}
	}
	// Keep looking through further pages; stop once the history is exhausted.
	if p.commitsExhausted {
		p.wantCommit = ""
	}
}

// commitsForBranch returns the commit rows for branch. Cached results and the
// working-tree row are filled synchronously; otherwise the right column is
// emptied and a command is returned to fetch the commits off the update path.
func (p *pickerState) loadCommits() tea.Cmd {
	p.commits = nil
	p.ccursor, p.coffset = 0, 0
	p.commitsLoading = false
	p.commitsExhausted = false
	p.loadingMore = false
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
	// The target's default is the working tree, which is not a branch, so it
	// cannot live in the branch column. It sits at the top of the commit
	// column as the "no commit pinned" option.
	if p.editing == targetHead && branch == p.curBranch {
		p.commits = append(p.commits, refItem{kind: refWorktree, ref: git.Ref{}})
	}
	if p.repo == nil {
		return nil
	}
	if items, ok := p.commitCache[branch]; ok {
		p.commits = append(p.commits, items...)
		p.commitsFor = branch
		p.commitsExhausted = p.commitFull[branch]
		return p.maybeMoreCommits(false)
	}
	p.commitsFor = branch
	p.commitsLoading = true
	return p.fetchCommitPage(branch, 0)
}

// realCommitCount returns how many commit rows (excluding the working-tree
// row) are currently loaded.
func (p *pickerState) realCommitCount() int {
	n := 0
	for i := range p.commits {
		if p.commits[i].kind == refCommit {
			n++
		}
	}
	return n
}

// fetchCommitPage starts an async load of the commit page at offset off for
// branch. A full page means another page may follow.
func (p *pickerState) fetchCommitPage(branch string, off int) tea.Cmd {
	p.commitGen++
	gen := p.commitGen
	repo := p.repo
	return func() tea.Msg {
		entries := repo.ListCommitsPage(branch, off, commitPageSize)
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
		return commitsLoadedMsg{gen: gen, branch: branch, off: off, items: items, more: len(items) == commitPageSize}
	}
}

// maybeMoreCommits starts the next commit page when force is set (a
// remembered commit is still being looked up) or the cursor is near the
// bottom of the loaded rows, and the branch has more history. It returns the
// load command, if any.
func (p *pickerState) maybeMoreCommits(force bool) tea.Cmd {
	if p.commitsLoading || p.loadingMore || p.commitsExhausted || p.branch == "" || p.repo == nil {
		return nil
	}
	if p.commitsFor != p.branch {
		return nil
	}
	nearBottom := len(p.commits) > 0 && p.ccursor >= len(p.commits)-20
	if !nearBottom && !force && p.wantCommit == "" {
		return nil
	}
	p.loadingMore = true
	cmd := p.fetchCommitPage(p.branch, p.realCommitCount())
	p.loadingMoreGen = p.commitGen
	return cmd
}

func forceBool(v bool) bool { return v }

// applyCommits fills or extends the right column from a completed async load.
func (p *pickerState) applyCommits(msg commitsLoadedMsg) {
	if p.commitCache == nil {
		p.commitCache = map[string][]refItem{}
	}
	if p.commitFull == nil {
		p.commitFull = map[string]bool{}
	}
	if msg.gen != p.commitGen || msg.branch != p.commitsFor {
		// A stale page must not touch the cache; if it was the follow-up
		// load for the current branch, release its guard so paging can
		// continue with the newer request.
		if p.loadingMore && p.loadingMoreGen == msg.gen {
			p.loadingMore = false
		}
		return // superseded by newer movement
	}
	if msg.off == 0 {
		p.commitCache[msg.branch] = msg.items
		p.commitFull[msg.branch] = !msg.more
	} else {
		p.commitCache[msg.branch] = append(p.commitCache[msg.branch], msg.items...)
		p.commitFull[msg.branch] = !msg.more
	}
	if msg.off == 0 {
		p.commits = nil
		if p.editing == targetHead && msg.branch == p.curBranch {
			p.commits = append(p.commits, refItem{kind: refWorktree, ref: git.Ref{}})
		}
		p.commits = append(p.commits, msg.items...)
		p.ccursor, p.coffset = 0, 0
	} else if msg.off == p.realCommitCount() {
		p.commits = append(p.commits, msg.items...)
	}
	p.commitsLoading = false
	p.loadingMore = false
	p.commitsExhausted = !msg.more
	p.applyPendingCommit()
}

// return commitsLoadedMsg and the command to continue paging when needed:
// applyCommits cannot start an async command itself, so the caller asks for
// the follow-up page through nextCommitCmd after applying.
func (p *pickerState) nextCommitCmd() tea.Cmd {
	return p.maybeMoreCommits(p.wantCommit != "")
}

// ---------- picker update ----------

// openPicker switches to the picker for one side and starts any async commit
// load it needs.
func (m model) openPicker(side pickTarget) (tea.Model, tea.Cmd) {
	return m.openPickerMode(side, pickerModeRange)
}

// openPickerMode opens the unified comparison picker in one of its modes.
func (m model) openPickerMode(side pickTarget, mode pickerMode) (tea.Model, tea.Cmd) {
	m.resetTransient()
	m.listClick.reset()
	m.picker = newPickerMode(m, side, mode)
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
	m.cur = pageTree
	m.cursor = 0
	m.offset = 0
	return m, m.reloadCmd()
}

// branchDefault returns the value a double-click on branch row idx picks: the
// working tree when editing the target on the checked-out branch, otherwise
// the branch itself (its latest commit, same as pressing Enter on that row).
// normalizePick turns a commit that is the latest commit of its branch into
// a branch reference, so the comparison follows the branch tip instead of
// staying pinned to a fixed hash. A historical commit (or a pick made before
// its branch's commits loaded) is returned unchanged.
func (p *pickerState) normalizePick(chosen git.Ref) git.Ref {
	chosen = cloneRef(chosen)
	if chosen.Commit == "" || chosen.Branch == "" {
		return chosen
	}
	items := p.commits
	if p.branch != chosen.Branch {
		items = p.commitCache[chosen.Branch]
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

// cloneRef breaks the value alias between the branch list and a selected
// commit: later AtTip/Behind updates on the picker list must not rewrite a
// ref that is already the model's comparison end.
func cloneRef(r git.Ref) git.Ref {
	return git.Ref{Branch: r.Branch, Commit: r.Commit, Short: r.Short, Behind: r.Behind, AtTip: r.AtTip}
}

func (p *pickerState) branchDefault(idx int) git.Ref {
	vis := p.visibleBranches()
	if idx < 0 || idx >= len(vis) {
		return git.Ref{}
	}
	it := vis[idx]
	if p.editing == targetHead && it.ref.Branch == p.curBranch {
		return git.Ref{}
	}
	return cloneRef(it.ref)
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
				p.clearSelection()
				return m, p.loadCommits()
			}
		}
	case "down", "j":
		if *cur < len(list)-1 {
			*cur++
			if p.col == 0 {
				p.wantCommit = ""
				p.clearSelection()
				return m, p.loadCommits()
			}
		}
	}
	if p.col == 1 && p.selAnchor >= 0 {
		// Moving with an active selection extends its moving end.
		p.selFocus = p.ccursor
	}
	if p.col == 1 {
		return m, p.maybeMoreCommits(false)
	}
	return m, nil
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
		p.clearSelection()
		return m, p.loadCommits()
	}
	if p.selAnchor >= 0 {
		p.selFocus = p.ccursor
	}
	return m, p.maybeMoreCommits(false)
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
	p.bcursor, p.boffset = 0, 0
	p.clearSelection()
	return m, p.loadCommits()
}

func (m model) pickerPick(k string) (tea.Model, tea.Cmd) {
	p := &m.picker
	cur := p.cursor()
	list := p.list()
	if len(list) == 0 {
		return m, nil
	}
	// Commit and commits modes act on the commit column and apply a commit
	// comparison object directly (both ends at once).
	if p.mode == pickerModeCommit || p.mode == pickerModeCommits {
		if p.col == 0 {
			// Enter on the branch column switches to the commit column so a
			// branch only selects whose history is listed.
			p.col = 1
			return m, nil
		}
		return m.pickerApplyCommitSelection()
	}
	var chosen git.Ref
	if p.col == 0 {
		// A branch row picks the branch itself, i.e. its tip.
		chosen = cloneRef(list[*cur].ref)
	} else {
		chosen = p.normalizePick(p.commits[*cur].ref)
	}
	m.clearCommitRange()
	if p.editing == targetSource {
		m.source = chosen
	} else {
		// an empty Ref means "uncommitted changes on HEAD", the default
		m.target = chosen
	}
	return m.finishPick()
}

// pickerApplyCommitSelection applies the selected commit or contiguous commit
// range as the comparison object and finishes the pick.
func (m model) pickerApplyCommitSelection() (tea.Model, tea.Cmd) {
	p := &m.picker
	lo, hi, ok := p.selBounds()
	if !ok {
		if len(p.commits) == 0 || p.ccursor < 0 || p.ccursor >= len(p.commits) {
			return m, nil
		}
		lo, hi = p.ccursor, p.ccursor
	}
	oldest, newest, count, ok := p.commitRangeAt(lo, hi)
	if !ok {
		m.setNotice("pick a commit row to compare")
		return m, nil
	}
	m.setCommitRange(m.repo, oldest, newest, count)
	m.listClick.reset()
	m.cur = pageTree
	m.cursor = 0
	m.offset = 0
	return m, m.reloadCmd()
}

// pickerToggleSelection starts or clears the contiguous selection in the
// commit column (v in commits mode).
func (m model) pickerToggleSelection(k string) (tea.Model, tea.Cmd) {
	p := &m.picker
	if p.col != 1 {
		p.col = 1
	}
	if p.mode == pickerModeRange {
		p.mode = pickerModeCommits
	}
	p.startSelection()
	return m, nil
}

// pickerSetMode switches the picker mode (1 range, 2 commit, 3 commits).
func (m model) pickerSetMode(k string) (tea.Model, tea.Cmd) {
	p := &m.picker
	switch k {
	case "1", "m":
		p.mode = pickerModeRange
	case "2":
		p.mode = pickerModeCommit
	case "3":
		p.mode = pickerModeCommits
	}
	p.clearSelection()
	if p.mode != pickerModeRange {
		p.col = 1
	}
	return m, nil
}

// pickerCompareMode toggles two-dot/three-dot while the picker is open in
// range mode.
func (m model) pickerCompareMode(k string) (tea.Model, tea.Cmd) {
	if m.picker.mode != pickerModeRange {
		return m, nil
	}
	m.compare = otherCompare(m.compare)
	return m, nil
}

func (m model) pickerSide(k string) (tea.Model, tea.Cmd) {
	p := &m.picker
	if p.mode != pickerModeRange {
		return m, nil
	}
	if k == "s" {
		if p.editing != targetSource {
			return m.openPicker(targetSource)
		}
		return m, nil
	}
	if p.editing != targetHead {
		return m.openPicker(targetHead)
	}
	return m, nil
}

// ---------- picker view ----------

// branchLabel renders a branch name, colouring the remote prefix and the
// local name separately so "origin/x" reads as a remote branch rather than a
// strange local one.
func (m model) branchLabel(name string, current bool) string {
	nameColor := m.theme.Body
	if current {
		nameColor = m.theme.Accent
	}
	if remote, rest, ok := strings.Cut(name, "/"); ok && m.isRemote(remote) {
		return italic(fg(m.theme.Faint, remote+"/")) + fg(nameColor, rest)
	}
	return fg(nameColor, name)
}

// currentSideRef is the ref this picker is editing, for highlighting.
func (m model) currentSideRef() git.Ref {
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

// pickerColumns splits the screen: branches narrow, commits wide. On a very
// narrow terminal the left column shrinks so the right column never goes
// negative (strings.Repeat on a negative width would panic).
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
	vp := m.pickerViewport()
	topPad := 1 // column/mode header row
	btop := vp.clamp(p.boffset, len(vis))
	ctop := vp.clamp(p.coffset, len(p.commits))
	rowsH := max(1, bodyH-topPad)

	if p.mode != pickerModeRange {
		// commit/commits modes show one full-width commit list under a single
		// header line: mode + branch + live preview of the selected commit or
		// contiguous range.
		header := " " + fg(m.theme.Accent, p.mode.String())
		if p.branch != "" {
			header += fg(m.theme.Faint, "  in ") + m.branchLabel(p.branch, true)
		}
		header += "  " + fg(m.theme.Faint, "1 range · 2 commit · 3 commits")
		if lo, hi, ok := p.selBounds(); ok {
			oldest, newest, count, rok := p.commitRangeAt(lo, hi)
			if rok {
				label := "commit " + m.previewShort(oldest)
				if count > 1 {
					label = m.previewShort(oldest) + ".." + m.previewShort(newest)
				}
				header += fg(m.theme.Faint, "  ·  ") + fg(m.theme.Body, "preview "+label) +
					fg(m.theme.Dim, fmt.Sprintf(" (%d commit%s)", count, pluralS(count)))
			}
		} else if cur := p.atCursorCommit(); cur != "" {
			header += fg(m.theme.Faint, "  ·  ") + fg(m.theme.Body, "preview commit "+m.previewShort(cur))
		}
		lines := make([]string, 0, bodyH)
		lines = append(lines, fill(clip(header, m.width), m.width))
		if len(p.commits) == 0 {
			lines = append(lines, centerBlock([]string{fg(m.theme.Dim, "no commits")}, m.width, rowsH)...)
		} else {
			lo, hi, hasSel := p.selBounds()
			for i := ctop; i < len(p.commits) && len(lines) < 1+rowsH; i++ {
				it := p.commits[i]
				sel := i == p.ccursor
				inSel := hasSel && i >= lo && i <= hi
				var line string
				if it.kind == refWorktree {
					line = " " + fg(m.theme.Dim, "  ") + fg(m.theme.Accent, "working tree") +
						fg(m.theme.Dim, "  uncommitted changes")
				} else {
					gutter := fg(m.theme.Dim, "  ")
					if inSel {
						gutter = fg(m.theme.Accent, "▌ ")
					}
					author := fill(clip(it.author, 14), 14)
					line = " " + gutter + fg(m.theme.Hash, it.ref.Short) + "  " +
						fg(m.theme.Dim, author) + " " +
						fg(m.theme.Faint, fillit(it.when, 13)) + " " +
						fg(m.theme.Body, clip(it.subject, max(8, m.width-48)))
				}
				line = fill(clip(line, m.width), m.width)
				hovered := m.hoverRow == i+1
				if inSel && !sel {
					line = bgc(m.theme.SelBg, line)
				} else {
					line = withHover(line, sel && p.col == 1, hovered, m.theme)
				}
				lines = append(lines, line)
			}
		}
		for len(lines) < bodyH {
			lines = append(lines, "")
		}
		return m.scaffold(strings.Join(lines[:bodyH], "\n"))
	}

	leftLines := make([]string, 0, rowsH)
	if len(vis) == 0 {
		msg := "no branches"
		if p.filter != "" {
			msg = "no match"
		}
		leftLines = append(leftLines, padColumn(centerBlock([]string{fg(m.theme.Dim, msg)}, leftW, rowsH), leftW)...)
	}
	for i := btop; i < len(vis) && len(leftLines) < rowsH; i++ {
		it := vis[i]
		sel := i == p.bcursor
		focused := p.col == 0

		var line string
		switch it.kind {
		case refWorktree:
			line = fg(m.theme.Dim, "  ") + fg(m.theme.Accent, "working tree")
		default:
			gutter := fg(m.theme.Dim, "  ")
			if it.ref.Branch == m.currentSideBranch() {
				gutter = fg(m.theme.Accent, "* ")
			} else if it.head {
				gutter = fg(m.theme.Added, "● ")
			}
			line = " " + gutter + m.branchLabel(it.ref.Branch, it.ref.Branch == m.currentSideBranch())
		}
		line = fill(clip(line, leftW), leftW)
		hovered := m.hoverCol == 0 && m.hoverRow == i+1
		line = withHover(line, sel && focused, hovered, m.theme)
		leftLines = append(leftLines, line)
	}
	for len(leftLines) < rowsH {
		leftLines = append(leftLines, strings.Repeat(" ", leftW))
	}

	rightLines := make([]string, 0, rowsH)
	if len(p.commits) == 0 {
		rightLines = append(rightLines, padColumn(centerBlock([]string{fg(m.theme.Dim, "no commits")}, rightW, rowsH), rightW)...)
	}
	for i := ctop; i < len(p.commits) && len(rightLines) < rowsH; i++ {
		it := p.commits[i]
		sel := i == p.ccursor
		focused := p.col == 1

		if it.kind == refWorktree {
			gutter := fg(m.theme.Dim, "  ")
			if m.currentSideBranch() == "" && m.currentSideCommit() == "" {
				gutter = fg(m.theme.Accent, "* ")
			}
			line := " " + gutter + fg(m.theme.Accent, "working tree") +
				fg(m.theme.Dim, "  uncommitted changes")
			line = fill(clip(line, rightW), rightW)
			hovered := m.hoverCol == 1 && m.hoverRow == i+1
			line = withHover(line, sel && focused, hovered, m.theme)
			rightLines = append(rightLines, line)
			continue
		}
		cur := it.ref.Commit == m.effectiveCommit() &&
			it.ref.Branch == m.currentSideBranch()
		hashColor := m.theme.Hash
		gutter := fg(m.theme.Dim, "  ")
		if cur {
			hashColor = m.theme.Accent
			gutter = fg(m.theme.Accent, "* ")
		}
		author := fill(clip(it.author, 14), 14)
		line := " " + gutter + fg(hashColor, it.ref.Short) + "  " +
			fg(m.theme.Dim, author) + " " +
			fg(m.theme.Faint, fillit(it.when, 13)) + " " +
			fg(m.theme.Body, clip(it.subject, max(8, rightW-44)))
		line = fill(clip(line, rightW), rightW)
		hovered := m.hoverCol == 1 && m.hoverRow == i+1
		line = withHover(line, sel && focused, hovered, m.theme)
		rightLines = append(rightLines, line)
	}
	for len(rightLines) < rowsH {
		rightLines = append(rightLines, strings.Repeat(" ", rightW))
	}

	lc := fg(m.theme.Dim, " branches")
	if p.col == 0 {
		lc = fg(m.theme.Accent, " branches")
	}
	if p.searching {
		lc += fg(m.theme.Accent, " /"+p.filter+"_")
	} else if p.filter != "" {
		lc += fg(m.theme.Dim, " /"+p.filter)
	}
	if p.filter != "" {
		lc += fg(m.theme.Faint, fmt.Sprintf(" %d/%d", len(vis), len(p.branches)))
	}
	if vw(lc) > leftW {
		lc = clip(lc, leftW)
	}
	rc := fg(m.theme.Dim, " commits")
	if p.col == 1 {
		rc = fg(m.theme.Accent, " commits")
	}
	if p.branch != "" {
		rc += fg(m.theme.Faint, "  in ") + m.branchLabel(p.branch, true)
	}
	sep := fg(m.theme.Guide, " │ ")

	body := make([]string, 0, bodyH)
	body = append(body, fill(lc, leftW)+sep+fill(rc, rightW))
	for i := 0; i < rowsH; i++ {
		body = append(body, leftLines[i]+sep+rightLines[i])
	}

	return m.scaffold(strings.Join(body, "\n"))
}

// fillit pads s to width with trailing spaces when shorter (kept separate
// from the local fill helper for clarity in the mode view).
func fillit(s string, width int) string {
	if vw(s) >= width {
		return s
	}
	return s + strings.Repeat(" ", width-vw(s))
}

// pluralS returns "s" for a count other than 1.
func pluralS(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

// previewShort abbreviates a commit hash for the mode-bar preview.
func (m model) previewShort(hash string) string {
	if m.repo != nil {
		if s, err := m.repo.Out("rev-parse", "--short", hash); err == nil && s != "" {
			return s
		}
	}
	if len(hash) > 8 {
		return hash[:8]
	}
	return hash
}

// atCursorCommit returns the commit hash under the commit column cursor.
func (p *pickerState) atCursorCommit() string {
	if p.ccursor < 0 || p.ccursor >= len(p.commits) {
		return ""
	}
	it := p.commits[p.ccursor]
	if it.kind != refCommit {
		return ""
	}
	return it.ref.Commit
}

// padColumn pads each emitted column row (including blank padding rows) to
// width so the │ separator stays on the same screen column across rows.
func padColumn(lines []string, width int) []string {
	out := make([]string, len(lines))
	for i, ln := range lines {
		out[i] = fill(clip(ln, width), width)
	}
	return out
}
