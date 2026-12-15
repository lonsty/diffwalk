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

	branches  []refItem
	commits   []refItem
	bcursor   int
	ccursor   int
	boffset   int
	coffset   int
	branch    string // branch whose commits are shown
	filter    string // applies to the branch column
	searching bool   // true while typing a filter
	curBranch string // checked-out branch name
	repo      *git.Repository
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

func newPicker(m model, side pickTarget) pickerState {
	p := pickerState{editing: side, repo: m.repo}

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
		branch = p.curBranch
	}
	if branch == "" {
		return
	}
	p.branch = branch
	// The target's default is the working tree, which is not a branch, so it
	// cannot live in the branch column. It sits at the top of the commit
	// column as the "no commit pinned" option.
	if p.editing == targetHead && branch == p.curBranch {
		p.commits = append(p.commits, refItem{kind: refWorktree, ref: git.Ref{}})
	}
	if p.repo == nil {
		return
	}
	for _, c := range p.repo.ListCommits(branch, 80) {
		p.commits = append(p.commits, refItem{
			kind:    refCommit,
			ref:     git.Ref{Branch: branch, Commit: c.Hash, Short: c.Short},
			subject: c.Subject,
			author:  c.Author,
			when:    c.When,
		})
	}
}

// ---------- picker update ----------

// finishPick closes the picker and reloads the change list.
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
			m.picker = newPicker(m, targetSource)
		}
		return m, nil
	case "t":
		if p.editing != targetHead {
			m.picker = newPicker(m, targetHead)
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
		var chosen git.Ref
		if p.col == 0 {
			// A branch row picks the branch itself, i.e. its tip.
			chosen = list[*cur].ref
		} else {
			chosen = p.commits[*cur].ref
		}
		if p.editing == targetSource {
			m.source = chosen
		} else {
			// an empty Ref means "uncommitted changes on HEAD", the default
			m.target = chosen
		}
		return m.finishPick()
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
		leftLines = append(leftLines, fill(fg(m.theme.Dim, msg), leftW))
	}
	for i := p.boffset; i < len(vis) && len(leftLines) < bodyH; i++ {
		it := vis[i]
		sel := i == p.bcursor
		focused := p.col == 0

		// A two-column gutter: "*" for the current value of the side being
		// edited, "●" for the checked-out branch.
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
		if sel && focused {
			line = bgc(m.theme.SelBg, line)
		}
		leftLines = append(leftLines, line)
	}
	for len(leftLines) < bodyH {
		leftLines = append(leftLines, strings.Repeat(" ", leftW))
	}

	rightLines := make([]string, 0, bodyH)
	if len(p.commits) == 0 {
		rightLines = append(rightLines, fill(fg(m.theme.Dim, " no commits"), rightW))
	}
	for i := p.coffset; i < len(p.commits) && len(rightLines) < bodyH; i++ {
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
			if sel && focused {
				line = bgc(m.theme.SelBg, line)
			}
			rightLines = append(rightLines, line)
			continue
		}
		// Highlight only the side being edited: the same commit can sit in
		// another branch's list without being this side's current pick.
		cur := it.ref.Commit == m.effectiveCommit() &&
			it.ref.Branch == m.currentSideBranch()
		hashColor := m.theme.Hash
		gutter := fg(m.theme.Dim, "  ")
		if cur {
			hashColor = m.theme.Accent
			gutter = fg(m.theme.Accent, "* ")
		}
		// gutter · hash · author · time · subject. Author and time are
		// column-aligned so the subject starts at the same place on every row.
		author := fill(clip(it.author, 14), 14)
		line := " " + gutter + fg(hashColor, it.ref.Short) + "  " +
			fg(m.theme.Dim, author) + " " +
			fg(m.theme.Faint, fill(it.when, 13)) + " " +
			fg(m.theme.Body, clip(it.subject, max(8, rightW-44)))
		line = fill(clip(line, rightW), rightW)
		if sel && focused {
			line = bgc(m.theme.SelBg, line)
		}
		rightLines = append(rightLines, line)
	}
	for len(rightLines) < bodyH {
		rightLines = append(rightLines, strings.Repeat(" ", rightW))
	}

	// column headers
	lc := fg(m.theme.Dim, " branches")
	if p.col == 0 {
		lc = fg(m.theme.Accent, " branches")
	}
	if p.searching {
		lc += fg(m.theme.Accent, " /"+p.filter+"_")
	} else if p.filter != "" {
		lc += fg(m.theme.Dim, " /"+p.filter)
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
