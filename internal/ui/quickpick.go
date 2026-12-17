package ui

import (
	"fmt"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/git"
)

// headerMode is the transient interaction state of the header quick block.
// All transitions go through enterHeaderMode/leaveHeaderMode/resetTransient so
// every new interaction (page switch, modal, outside click) clears it through
// one path instead of each caller remembering to zero a flag.
type headerMode int

const (
	headerIdle   headerMode = iota
	headerQuickN            // inline input for the "last n" button
)

// quickPick is one button in the shared quick bar: a named pair of refs that
// can be applied with one key or click.
type quickPick struct {
	key     int // fixed shortcut digit: 1 baseline, 2 HEAD~1→wt, 3 last n
	label   string
	source  git.Ref
	target  git.Ref
	active  bool
	editing bool // this entry accepts an n argument (the "last n" button)
}

// keyLabel is the superscript keycap shown before the label.
func (q quickPick) keyLabel() string { return superscriptDigits[q.key] }

// Quick-bar keys use superscript digits as tiny keycaps, btop-style: the key
// is bright, the label is dim, and the bars sit at fixed gaps so the button
// positions never drift with the terminal width.
var superscriptDigits = [...]string{"⁰", "¹", "²", "³", "⁴", "⁵", "⁶", "⁷", "⁸", "⁹"}

const (
	quickBaseline = 1
	quickHead1WT  = 2
	quickLastN    = 3
	quickGap      = 3 // spaces between buttons
	quickMaxN     = 999
)

// computeQuickPicks builds the quick-pick set for repo: the default baseline
// to the working tree, HEAD~1 to the working tree, and the latest n commits
// (HEAD~n..HEAD, n from lastN, default 1). Unavailable entries are dropped:
// HEAD~1 when history is too short, the baseline when there is none, and the
// last-n entry when n does not fit the history. Duplicate (source, target)
// pairs keep the first occurrence; active is filled in by refreshQuickPicks.
func computeQuickPicks(repo *git.Repository, lastN int) []quickPick {
	if repo == nil {
		return nil
	}
	if lastN < 1 {
		lastN = 1
	}
	cur := repo.HeadBranchName()
	headHash, headShort := "", ""
	if out, err := repo.Out("rev-parse", "--verify", "HEAD"); err == nil && out != "" {
		headHash = out
		if s, err := repo.Out("rev-parse", "--short", headHash); err == nil {
			headShort = s
		}
	}
	// Target HEAD: a pinned commit on the checked-out branch renders as
	// "branch@hash" with no ~N suffix at the tip; detached HEAD has no branch
	// and renders as the short hash. Resolved fills Short and keeps Behind 0.
	headRef := git.Ref{Branch: cur}
	if headHash != "" {
		headRef = git.Ref{Branch: cur, Commit: headHash, Short: headShort}.Resolved(repo)
	}

	count := 0
	if out, err := repo.Out("rev-list", "--count", "HEAD"); err == nil {
		count, _ = strconv.Atoi(out)
	}

	// Each entry has a fixed key (1, 2, 3): keys must not shift when an
	// earlier entry is unavailable or suppressed by dedup.
	var out []quickPick
	seen := map[[2]string]bool{}
	canon := func(rev string) string {
		if rev == "" {
			return ""
		}
		if out, err := repo.Out("rev-parse", "--verify", rev); err == nil && out != "" {
			return out
		}
		return rev
	}
	add := func(entry quickPick) {
		key := [2]string{canon(entry.source.Rev()), canon(entry.target.Rev())}
		if seen[key] {
			return
		}
		// The last-n entry keeps its key even when its pair is currently an
		// earlier entry's duplicate: the pair may become distinct once the
		// user types another n, and the key must stay reachable.
		if key != [2]string{"", ""} {
			seen[key] = true
		}
		out = append(out, entry)
	}

	// Default baseline to the working tree: the range diffwalk starts on.
	if base := repo.AutoBase(); base != "" {
		add(quickPick{key: quickBaseline, label: base, source: git.Ref{Branch: base}.Resolved(repo), target: git.Ref{}})
	}

	// HEAD~N pinned to the current branch (empty when detached) so the chip
	// shows branch@hash ~N.
	pinned := func(n int) (git.Ref, bool) {
		if n < 1 || count <= n {
			return git.Ref{}, false
		}
		rev, err := repo.Out("rev-parse", "--verify", "HEAD~"+strconv.Itoa(n))
		if err != nil || rev == "" {
			return git.Ref{}, false
		}
		return git.Ref{Branch: cur, Commit: rev}.Resolved(repo), true
	}

	if src, ok := pinned(1); ok {
		add(quickPick{key: quickHead1WT, label: "HEAD~1→wt", source: src, target: git.Ref{}})
	}
	lastLabel := "last " + strconv.Itoa(lastN)
	if src, ok := pinned(lastN); ok {
		add(quickPick{key: quickLastN, label: lastLabel, source: src, target: headRef, editing: true})
	}
	return out
}

// refreshQuickPicks recomputes the cached quick bar and marks the entry whose
// resolved refs match the model's current comparison.
func (m *model) refreshQuickPicks() {
	m.quick = computeQuickPicks(m.repo, m.lastN)
	src := m.canonicalRev(m.source.Rev())
	dst := m.canonicalRev(m.target.Rev())
	for i := range m.quick {
		q := &m.quick[i]
		q.active = q.source.Rev() != "" &&
			m.canonicalRev(q.source.Rev()) == src && m.canonicalRev(q.target.Rev()) == dst
	}
}

func (m model) canonicalRev(rev string) string {
	if rev == "" || m.repo == nil {
		return rev
	}
	if out, err := m.repo.Out("rev-parse", "--verify", rev); err == nil && out != "" {
		return out
	}
	return rev
}

// quickEntry returns the button for key (1, 2, 3), or nil.
func (m model) quickEntry(key int) *quickPick {
	for i := range m.quick {
		if m.quick[i].key == key {
			return &m.quick[i]
		}
	}
	return nil
}

// applyQuickPick selects the button for key: sets both ends, resets the cursor
// and starts an async reload. The last-n button opens its n input instead.
func (m *model) applyQuickPick(key int) tea.Cmd {
	q := m.quickEntry(key)
	if q == nil {
		return nil
	}
	if q.editing {
		m.enterHeaderMode(headerQuickN)
		return nil
	}
	m.leaveHeaderMode()
	return m.applyQuickRef(q.source, q.target, q.label)
}

// applyQuickRef applies a resolved pair of refs and reloads asynchronously.
func (m *model) applyQuickRef(source, target git.Ref, label string) tea.Cmd {
	m.source, m.target = source, target
	m.cursor, m.offset = 0, 0
	m.setNotice("quick pick: " + label)
	return m.reloadCmd()
}

// enterHeaderMode enters a transient header interaction and resets its input.
func (m *model) enterHeaderMode(mode headerMode) {
	m.hdr = mode
	m.quickN = ""
}

// leaveHeaderMode returns to headerIdle, discarding any in-progress input.
func (m *model) leaveHeaderMode() {
	m.hdr = headerIdle
	m.quickN = ""
}

// resetTransient clears every transient interaction state; page transitions and
// opening a modal call it so no mode can leak into the new context.
func (m *model) resetTransient() {
	m.leaveHeaderMode()
}

// headerEditing reports whether a header input is active.
func (m model) headerEditing() bool { return m.hdr != headerIdle }

// handleHeaderKey consumes keys while a header input is active. Keys the input
// does not consume blur it and return handled=false so the key continues to
// the page as a normal shortcut.
func (m model) handleHeaderKey(k string) (tea.Model, tea.Cmd, bool) {
	switch m.hdr {
	case headerQuickN:
		return m.handleQuickNKey(k)
	}
	return m, nil, false
}

// handleQuickNKey handles keys in headerQuickN mode.
func (m model) handleQuickNKey(k string) (tea.Model, tea.Cmd, bool) {
	switch {
	case k == "esc":
		m.leaveHeaderMode()
		return m, nil, true
	case k == "backspace":
		if m.quickN != "" {
			m.quickN = m.quickN[:len(m.quickN)-1]
		}
		return m, nil, true
	case k == "enter":
		n := 1
		if m.quickN != "" {
			v, err := strconv.Atoi(m.quickN)
			if err != nil || v < 1 || v > quickMaxN {
				m.setNotice("invalid commit count: " + m.quickN)
				return m, nil, true
			}
			n = v
		}
		m.leaveHeaderMode()
		m.lastN = n
		// Resolve HEAD~n against the current history before applying.
		if out, err := m.repo.Out("rev-list", "--count", "HEAD"); err != nil {
			m.setNotice("cannot read history")
			return m, nil, true
		} else if count, _ := strconv.Atoi(out); n >= count {
			m.setNotice("history has only " + out + " commits")
			return m, nil, true
		}
		m.refreshQuickPicks()
		if q := m.quickEntry(quickLastN); q != nil && q.source.Rev() != "" {
			return m, m.applyQuickRef(q.source, q.target, q.label), true
		}
		m.setNotice("HEAD~" + strconv.Itoa(n) + " does not exist")
		return m, nil, true
	case len(k) == 1 && k[0] >= '0' && k[0] <= '9':
		if len(m.quickN) < 3 {
			m.quickN += k
		}
		return m, nil, true
	}
	// Any other key blurs the input and falls through to the page.
	m.leaveHeaderMode()
	return m, nil, false
}

// quickBarSegments is the plain text of each button, key and label split so
// the renderer can colour them separately while zones use the joined width.
type quickBarSegment struct {
	key   string
	label string
	text  string
}

func quickBarSegments(quick []quickPick, editing bool, typed string) []quickBarSegment {
	out := make([]quickBarSegment, len(quick))
	for i, q := range quick {
		label := q.label
		if q.editing && editing {
			label = q.label
			// Show the typed value (or the default) with a cursor.
			if typed == "" {
				label = "last 1"
			} else {
				label = "last " + typed
			}
			label += "▏"
		}
		out[i] = quickBarSegment{key: q.keyLabel(), label: label, text: q.keyLabel() + " " + label}
	}
	return out
}

// headerLayout describes how the single header row is split into three
// blocks: page info (left), quick buttons, and ref chips (right). The quick
// block is the only flexible one: as the terminal narrows, its rightmost
// buttons drop first, then the whole block disappears, and only then is the
// left title clipped (the existing behavior).
type headerLayout struct {
	title      string
	right      string
	quick      string // rendered quick block ("" when hidden)
	rightBlock string // quick + separator + right, or just right
	segs       []quickBarSegment
	shown      int // how many leading quick buttons fit
	start      int // 0-based column where the right block begins
	quickStart int // 0-based column of the first quick button, -1 if none
}

// headerRight is the rightmost block of the header: ref chips on
// single-repository pages, the scan root on the repository picker.
func (m model) headerRight() string {
	if m.cur == pageRepo {
		return fg(m.theme.Dim, shortHome(m.startDir))
	}
	return m.headerChips()
}

// computeHeader lays out the header for the current width and state.
func (m model) computeHeader(title string) headerLayout {
	right := m.headerRight()
	hl := headerLayout{title: title, right: right, quickStart: -1}
	rw := vw(right)
	sep := fg(m.theme.Faint, " │ ")
	sepW := vw(sep)

	// Quick buttons belong to the tree page only: other pages may grow their
	// own actions later, and the generic per-page quick-action model is a
	// separate change.
	var segs []quickBarSegment
	if m.repo != nil && m.cur == pageTree && !m.showHelp {
		segs = quickBarSegments(m.quick, m.hdr == headerQuickN, m.quickN)
	}
	hl.segs = segs

	// Space left for quick buttons after keeping the full title and chips,
	// with one column of air on each side of the quick block.
	avail := m.width - 1 - rw - sepW - vw(title) - 1
	shown, qw := 0, 0
	for shown < len(segs) && avail > 0 {
		add := vw(segs[shown].text)
		if shown > 0 {
			add += quickGap
		}
		if qw+add > avail {
			break
		}
		qw += add
		shown++
	}
	hl.shown = shown
	if shown > 0 {
		hl.quick = m.renderQuickSegs(segs[:shown])
		hl.rightBlock = hl.quick + sep + right
	} else {
		hl.rightBlock = right
	}
	hl.start = m.width - 1 - vw(hl.rightBlock)
	if shown > 0 {
		hl.quickStart = hl.start
	}
	return hl
}

// quickZones returns the 0-based column ranges [lo, hi) of each quick button
// currently visible in the header, matching computeHeader/renderQuickSegs.
func (m model) quickZones() [][2]int {
	hl := m.computeHeader(m.headerTitle())
	if hl.shown == 0 {
		return nil
	}
	zones := make([][2]int, 0, hl.shown)
	x := hl.quickStart
	for _, s := range hl.segs[:hl.shown] {
		w := vw(s.text)
		zones = append(zones, [2]int{x, x + w})
		x += w + quickGap
	}
	return zones
}

// renderQuickSegs renders the given quick buttons, btop-style: bright
// superscript keycap, dim label, fixed gaps, neutral white/grey only. The
// active label is bold white, hover brightens a dim label to white; neither
// uses a background block or underline.
func (m model) renderQuickSegs(segs []quickBarSegment) string {
	var line strings.Builder
	for i, s := range segs {
		if i > 0 {
			line.WriteString(strings.Repeat(" ", quickGap))
		}
		keyStyle := bold(fg(m.theme.Body, s.key))
		labelStyle := fg(m.theme.Dim, s.label)
		active := i < len(m.quick) && m.quick[i].active
		hovered := m.hoverQuick == m.quick[i].key
		if active {
			labelStyle = bold(fg(m.theme.Body, s.label))
		} else if hovered {
			labelStyle = fg(m.theme.Body, s.label)
		}
		line.WriteString(keyStyle + " " + labelStyle)
	}
	return line.String()
}

// renderHeader renders the header row: left title, optional quick block, ref
// chips on the right, with the narrow-screen fallback described on
// headerLayout.
func (m model) renderHeader() string {
	return m.renderHeaderWithTitle(m.headerTitle())
}

// renderHeaderWithTitle is renderHeader with an explicit left title; pages
// pass the title they computed so the header and the rest of the page agree.
func (m model) renderHeaderWithTitle(title string) string {
	hl := m.computeHeader(title)
	w := m.width
	rbw := vw(hl.rightBlock)
	left := clip(hl.title, max(0, w-rbw-2))
	return fill(left, max(0, w-rbw-1)) + hl.rightBlock + " "
}

// headerTitle is the left block of the header: the page title and its stats.
func (m model) headerTitle() string {
	if m.showHelp {
		return m.pageTitle("help")
	}
	switch m.cur {
	case pageRepo:
		total := repoCount(m.rps.tree)
		return m.pageTitle("repos", fmt.Sprintf("%d repos", total))
	case pageDiff:
		return m.pageTitle("diff", m.diffDetail(), m.diffMode(), m.compareLabel())
	case pagePicker:
		which := "source"
		if m.picker.editing == targetHead {
			which = "target"
		}
		return m.pageTitle("refs", which+" ref")
	}
	files, reviewed, lowAttention := m.counts()
	stats := fmt.Sprintf("%d files · %d reviewed", files, reviewed)
	if m.showAll && lowAttention > 0 {
		stats += fmt.Sprintf(" (%d low-attention)", lowAttention)
	}
	return m.pageTitle("tree", stats, m.compareLabel())
}

// tryQuickKey handles a quick-button number key on the tree page, the only
// page that owns quick buttons for now. Other pages ignore digits (it is the
// ref picker's search input, for example).
func (m model) tryQuickKey(k string) (tea.Model, tea.Cmd, bool) {
	if len(k) != 1 || k[0] < '1' || k[0] > '9' || m.repo == nil || m.cur != pageTree {
		return m, nil, false
	}
	key := int(k[0] - '0')
	if m.quickEntry(key) == nil {
		return m, nil, false
	}
	return m, m.applyQuickPick(key), true
}

// handleQuickMouse handles hover and clicks on the header quick buttons. Only
// the tree page draws quick buttons; other pages ignore the header quick zone.
func (m model) handleQuickMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd, bool) {
	if m.cur != pageTree || m.repo == nil || m.showHelp {
		return m, nil, false
	}
	btn := m.quickButtonAt(msg)
	if btn == 0 {
		if msg.Action == tea.MouseActionMotion && msg.Y == 0 && m.hoverQuick != 0 {
			m.hoverQuick = 0
		}
		return m, nil, false
	}
	if msg.Action == tea.MouseActionMotion {
		m.hoverQuick = btn
		return m, nil, true
	}
	if msg.Action != tea.MouseActionPress || msg.Button != tea.MouseButtonLeft {
		return m, nil, false
	}
	m.hoverQuick = 0
	key := btn
	// applyQuickPick enters or leaves header mode as needed.
	return m, m.applyQuickPick(key), true
}
