package ui

import (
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
	headerIdle    headerMode = iota
	headerEditing            // inline argument input for an editable quick action
)

// quickAction is one button in a page's quick action group: a fixed key, a
// label, whether it is currently active, and what running it does. Editable
// actions take an inline argument (Prefix/Default) typed into the header.
type quickAction struct {
	Key      int
	Label    string
	Active   bool
	Editable bool
	Prefix   string
	Default  string
	// Validate returns a user-facing error for an invalid inline argument, or
	// "" when the argument is acceptable. Editable actions use it to keep the
	// input open while the user corrects the value.
	Validate func(m model, arg string) string
	Run      func(m model, arg string) (tea.Model, tea.Cmd, bool)
}

// quickPick is one tree-page ref quick button before it is wrapped into a
// quickAction: availability, dedup and active are computed here.
type quickPick struct {
	key     int // fixed shortcut digit: 1 baseline, 2 last n
	label   string
	base    git.Ref
	head    git.Ref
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
	quickLastN    = 2
	quickGap      = 3 // spaces between buttons
	quickMaxN     = 999
)

// computeQuickPicks builds the quick-pick set for repo: the default baseline
// to the working tree and the latest n commits (HEAD~n..HEAD, n from lastN,
// default 1). Unavailable entries are dropped: the baseline when there is
// none, and the last-n entry when n does not fit the history. Duplicate
// (base, head) pairs keep the first occurrence; active is filled in by
// refreshQuickPicks. head is the one-shot HEAD snapshot taken for this
// refresh; the HEAD questions (branch, hash, short, commit count) are read
// from it instead of running git again per button.
func computeQuickPicks(repo *git.Repository, head git.HeadInfo, lastN int) []quickPick {
	return computeQuickPicksCached(repo, head, lastN, map[string]string{})
}

// computeQuickPicksCached is computeQuickPicks with a caller-provided rev
// resolution cache (rev string -> resolved commit) so the caller's active
// check reuses the resolutions made while building the entries.
func computeQuickPicksCached(repo *git.Repository, head git.HeadInfo, lastN int, resolved map[string]string) []quickPick {
	if repo == nil {
		return nil
	}
	if lastN < 1 {
		lastN = 1
	}
	cur := head.Branch
	// One resolution per rev for the whole call: canon feeds dedup and the
	// caller's active check (via the shared cache), so the same ref is never
	// asked of git twice within one refresh.
	canon := func(rev string) string {
		if rev == "" {
			return ""
		}
		if v, ok := resolved[rev]; ok {
			return v
		}
		v := rev
		if out, err := repo.Out("rev-parse", "--verify", rev); err == nil && out != "" {
			v = out
		}
		resolved[rev] = v
		return v
	}
	// verify reports whether ref resolves to a commit, sharing canon's cache
	// so a ref verified here is not parsed again by canon or resolveRef. canon
	// falls back to the raw name when verification fails, so a value equal to
	// the ref itself means it did not resolve.
	verify := func(ref string) bool {
		v := canon(ref)
		return v != "" && v != ref
	}
	// resolveRef resolves a Ref using the shared rev cache: Commit/Short come
	// from the cache when already resolved, avoiding repeated rev-parse within
	// one refresh. Behind/AtTip still use the cached branch tip.
	resolveRef := func(r git.Ref) git.Ref {
		if r.Commit == "" && r.Branch != "" {
			if v, ok := resolved[r.Branch]; ok && v != r.Branch {
				r.Commit = v
			}
		}
		if r.Commit != "" {
			if v, ok := resolved[r.Commit]; ok && v != r.Commit {
				r.Commit = v
			}
		}
		if r.Short == "" && r.Commit != "" {
			if r.Commit == head.Hash && head.Short != "" {
				r.Short = head.Short
			} else if s, err := repo.Out("rev-parse", "--short", r.Commit); err == nil {
				r.Short = s
			}
		}
		if r.Short == "" && r.Branch != "" && r.Commit == "" {
			if short, ok := resolved["short:"+r.Branch]; ok {
				r.Short = short
			} else if s, err := repo.Out("rev-parse", "--short", r.Branch); err == nil {
				r.Short = s
				resolved["short:"+r.Branch] = s
			}
		}
		if r.Commit != "" && r.Branch != "" {
			r.Behind = 0
			r.AtTip = false
			if tip := canon(r.Branch); tip == r.Commit && len(tip) >= 7 {
				r.AtTip = true
			} else if _, err := repo.Out("merge-base", "--is-ancestor", r.Commit, r.Branch); err == nil {
				if out, err := repo.Out("rev-list", "--count", r.Commit+".."+r.Branch); err == nil {
					if n, err := strconv.Atoi(strings.TrimSpace(out)); err == nil {
						if n > 0 {
							r.Behind = n
						} else {
							r.AtTip = true
						}
					}
				}
			}
		}
		return r
	}
	// HEAD is normalised to a branch reference (not pinned to a hash):
	// a branch-only ref follows the branch tip, and the chip shows the branch
	// name (or branch@short while the working tree is dirty). Detached HEAD
	// has no branch and falls back to the pinned commit.
	headRef := git.Ref{Branch: cur}
	if head.Hash != "" && cur == "" {
		headRef = resolveRef(git.Ref{Commit: head.Hash, Short: head.Short})
	}

	count := head.Count

	// Each entry has a fixed key (1, 2): keys must not shift when an earlier
	// entry is unavailable or suppressed by dedup.
	var out []quickPick
	seen := map[[2]string]bool{}
	add := func(entry quickPick) {
		key := [2]string{canon(entry.base.Rev()), canon(entry.head.Rev())}
		if seen[key] {
			return
		}
		if key != [2]string{"", ""} {
			seen[key] = true
		}
		out = append(out, entry)
	}

	// autoBaseCached mirrors Repository.AutoBase but records its rev-parse
	// resolutions in the shared cache, so the baseline branch is not verified
	// a second time by canon/resolveRef.
	autoBaseCached := func() string {
		if len(repo.Remotes) > 0 {
			for _, c := range []string{"origin/main", "origin/master", "origin/HEAD"} {
				if verify(c) {
					return c
				}
			}
			if up, err := repo.Out("rev-parse", "--abbrev-ref", "--symbolic-full-name", "@{u}"); err == nil && up != "" {
				return up
			}
		}
		for _, c := range []string{"main", "master"} {
			if verify(c) {
				return c
			}
		}
		return ""
	}

	// Default baseline to the working tree: the range diffwalk starts on.
	if base := autoBaseCached(); base != "" {
		add(quickPick{key: quickBaseline, label: base, base: resolveRef(git.Ref{Branch: base}), head: git.Ref{}})
	}

	// HEAD~N pinned to the current branch (empty when detached) so the chip
	// shows branch@hash ⇣N.
	pinned := func(n int) (git.Ref, bool) {
		if n < 1 || count <= n {
			return git.Ref{}, false
		}
		v := canon("HEAD~" + strconv.Itoa(n))
		if v == "" || v == "HEAD~"+strconv.Itoa(n) {
			return git.Ref{}, false
		}
		return resolveRef(git.Ref{Branch: cur, Commit: v}), true
	}

	// The last-n entry is hidden when n does not fit the history (the
	// specification's "history too short" scenario); when it has a base it
	// keeps its key even if the pair duplicates an earlier entry, since the
	// pair becomes distinct once the user types another n.
	lastLabel := "last " + strconv.Itoa(lastN)
	if src, ok := pinned(lastN); ok {
		key := [2]string{canon(src.Rev()), canon(headRef.Rev())}
		if !seen[key] {
			seen[key] = true
			out = append(out, quickPick{key: quickLastN, label: lastLabel, base: src, head: headRef, editing: true})
		}
	}
	return out
}

// refreshQuickPicks recomputes the cached quick bar from a single HEAD
// snapshot and marks the entry whose resolved refs match the model's current
// comparison.
func (m *model) refreshQuickPicks() {
	m.refreshQuickPicksWithCache()
}

// refreshQuickPicksWithCache recomputes the quick bar and returns the rev
// resolution cache used for this refresh (rev string -> resolved commit), so
// callers that just fetched refs can compare their own refs without running
// rev-parse again for revs already resolved here.
func (m *model) refreshQuickPicksWithCache() map[string]string {
	return m.refreshQuickPicksWithBranchAndCache("", false)
}

// refreshQuickPicksWithBranch refreshes the quick bar reusing an already-known
// checked-out branch name (skipping the HEAD branch rev-parse call). branchKnown
// distinguishes a detached HEAD (branch == "", known) from an unknown branch.
func (m *model) refreshQuickPicksWithBranch(branch string, branchKnown bool) {
	m.refreshQuickPicksWithBranchAndCache(branch, branchKnown)
}

// refreshQuickPicksWithBranchAndCache is refreshQuickPicksWithCache with a
// known branch name: when branchKnown is true HeadSnapshotWithBranch skips its
// own rev-parse --abbrev-ref HEAD.
func (m *model) refreshQuickPicksWithBranchAndCache(branch string, branchKnown bool) map[string]string {
	if m.repo == nil {
		m.headInfo = git.HeadInfo{}
		m.quick = nil
		return nil
	}
	m.headInfo = m.repo.HeadSnapshotWithBranch(branch, branchKnown)
	// Resolve each distinct rev once for this refresh: the base/head ends and
	// every quick pick's ends share one cache, so a ref already resolved
	// while building the entries is not asked of git again. The cache lives
	// only for this call unless returned to a caller.
	revCache := map[string]string{}
	rev := func(s string) string {
		if s == "" || m.repo == nil {
			return s
		}
		if v, ok := revCache[s]; ok {
			return v
		}
		v := s
		if out, err := m.repo.Out("rev-parse", "--verify", s); err == nil && out != "" {
			v = out
		}
		revCache[s] = v
		return v
	}
	m.quick = computeQuickPicksCached(m.repo, m.headInfo, m.lastN, revCache)
	src := rev(m.base.Rev())
	dst := rev(m.head.Rev())
	for i := range m.quick {
		q := &m.quick[i]
		q.active = rev(q.base.Rev()) == src && rev(q.head.Rev()) == dst
	}
	return revCache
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

// quickEntry returns the cached ref quick button for key (1, 2, 3), or nil.
func (m model) quickEntry(key int) *quickPick {
	for i := range m.quick {
		if m.quick[i].key == key {
			return &m.quick[i]
		}
	}
	return nil
}

// treeQuickActions converts the tree page's cached ref quick buttons into the
// generic quick action group declared by the tree page spec.
func treeQuickActions(m model) []quickAction {
	out := make([]quickAction, 0, len(m.quick))
	for i := range m.quick {
		q := m.quick[i]
		a := quickAction{
			Key:      q.key,
			Label:    q.label,
			Active:   q.active,
			Editable: q.editing,
		}
		if q.editing {
			a.Prefix = "last "
			a.Default = "1"
			a.Validate = func(mm model, arg string) string { return mm.quickNError(arg) }
			a.Run = func(mm model, arg string) (tea.Model, tea.Cmd, bool) {
				return mm.runLastN(arg)
			}
		} else {
			a.Run = func(mm model, _ string) (tea.Model, tea.Cmd, bool) {
				return mm, mm.applyQuickRef(q.base, q.head, q.label), true
			}
		}
		out = append(out, a)
	}
	return out
}

// quickActionByKey looks up the current page's declared action for key.
func (m model) quickActionByKey(key int) (quickAction, bool) {
	spec := m.pageSpec()
	if spec.QuickOff || spec.Quick == nil {
		return quickAction{}, false
	}
	for _, a := range spec.Quick(m) {
		if a.Key == key {
			return a, true
		}
	}
	return quickAction{}, false
}

// runQuickAction executes the current page's action for key, or opens the
// inline input when the action is editable.
func (m *model) runQuickAction(key int) (tea.Model, tea.Cmd, bool) {
	return m.runQuickActionFor(m.pageSpec(), key)
}

// runQuickActionFor dispatches key against an explicit spec's action group, so
// the framework stays independent of the page type.
func (m *model) runQuickActionFor(spec pageSpec, key int) (tea.Model, tea.Cmd, bool) {
	if spec.QuickOff || spec.Quick == nil {
		return *m, nil, false
	}
	for _, a := range spec.Quick(*m) {
		if a.Key != key {
			continue
		}
		m.pendingConfirm = confirmNone
		if a.Editable {
			m.enterHeaderMode(key)
			return *m, nil, true
		}
		m.leaveHeaderMode()
		return a.Run(*m, "")
	}
	return *m, nil, false
}

// applyQuickRef applies a resolved pair of refs and reloads asynchronously.
func (m *model) applyQuickRef(base, head git.Ref, _ string) tea.Cmd {
	m.base, m.head = base, head
	m.cursor, m.offset = 0, 0
	return m.reloadCmd()
}

// quickNError validates the last-n argument without mutating the model,
// returning a user-facing error or "".
func (m model) quickNError(arg string) string {
	n := 1
	if arg != "" {
		v, err := strconv.Atoi(arg)
		if err != nil || v < 1 || v > quickMaxN {
			return "invalid commit count: " + arg
		}
		n = v
	}
	// Read the count fresh on Enter rather than trusting the snapshot cached at
	// the last load: commits made in another terminal since then would make the
	// error message wrong. This runs once per Enter, not per button.
	out, err := m.repo.Out("rev-list", "--count", "HEAD")
	if err != nil {
		return "cannot read history"
	}
	count, _ := strconv.Atoi(out)
	if n >= count {
		return "history has only " + out + " commits"
	}
	if rev, err := m.repo.Out("rev-parse", "--verify", "HEAD~"+strconv.Itoa(n)); err != nil || rev == "" {
		return "HEAD~" + strconv.Itoa(n) + " does not exist"
	}
	return ""
}

// runLastN recomputes the ref quick picks and applies HEAD~n. An invalid
// argument leaves lastN untouched so the cached quick picks never lose the
// editable last-n entry.
func (m model) runLastN(arg string) (tea.Model, tea.Cmd, bool) {
	if msg := m.quickNError(arg); msg != "" {
		m.setNotice(msg)
		return m, nil, true
	}
	n := 1
	if arg != "" {
		n, _ = strconv.Atoi(arg)
	}
	m.lastN = n
	m.refreshQuickPicks()
	if q := m.quickEntry(quickLastN); q != nil && q.base.Rev() != "" {
		return m, m.applyQuickRef(q.base, q.head, q.label), true
	}
	m.setNotice("HEAD~" + strconv.Itoa(n) + " does not exist")
	return m, nil, true
}

// enterHeaderMode enters a transient header interaction for action key and
// pre-fills the input with the action's current value, selected as a whole so
// the first typed digit replaces it.
func (m *model) enterHeaderMode(key int) {
	m.pendingConfirm = confirmNone
	m.hdr = headerEditing
	m.headerEditKey = key
	m.quickN = strconv.Itoa(max(1, m.lastN))
	m.quickNSelected = true
}

// leaveHeaderMode returns to headerIdle, discarding any in-progress input.
func (m *model) leaveHeaderMode() {
	m.hdr = headerIdle
	m.headerEditKey = 0
	m.quickN = ""
	m.quickNSelected = false
}

// resetTransient clears every transient interaction state; page transitions and
// opening a modal call it so no mode can leak into the new context.
func (m *model) resetTransient() {
	m.jumpOpen = false
	m.jumpInput = ""
	m.leaveHeaderMode()
	m.quickClick.reset()
	m.pendingConfirm = confirmNone
	m.commentsPage.pendingID, m.commentsPage.pendingPath = "", ""
	m.commentsPage.pendingRows = nil
	m.editor.confirmDiscard = false
	m.editor.confirmQuit = false
	m.reattachID = ""
	m.hasPreAttach = false
	m.preAttachOld, m.preAttachNew = 0, 0
}

// headerEditing reports whether a header input is active.
func (m model) headerEditing() bool { return m.hdr != headerIdle }

// handleHeaderKey consumes keys while a header input is active. Keys the input
// does not consume blur it and return handled=false so the key continues to
// the page as a normal shortcut.
func (m model) handleHeaderKey(k string) (tea.Model, tea.Cmd, bool) {
	switch m.hdr {
	case headerEditing:
		return m.handleQuickNKey(k)
	}
	return m, nil, false
}

// handleQuickNKey handles keys while an editable quick action's inline input
// is open. The input starts with the current value selected: the first digit
// replaces it, later digits append, and Backspace deletes the last digit (an
// emptied input shows the dimmed default placeholder).
func (m model) handleQuickNKey(k string) (tea.Model, tea.Cmd, bool) {
	switch {
	case k == "esc":
		m.leaveHeaderMode()
		return m, nil, true
	case k == "backspace":
		m.quickNSelected = false
		if m.quickN != "" {
			m.quickN = m.quickN[:len(m.quickN)-1]
		}
		return m, nil, true
	case k == "enter":
		key := m.headerEditKey
		arg := m.quickN
		a, ok := m.quickActionByKey(key)
		if !ok {
			m.leaveHeaderMode()
			return m, nil, true
		}
		if arg == "" {
			arg = a.Default
		}
		if a.Validate != nil {
			if msg := a.Validate(m, arg); msg != "" {
				// Keep the input open so the user can correct the value.
				m.quickNSelected = false
				m.setNotice(msg)
				return m, nil, true
			}
		}
		m.leaveHeaderMode()
		return a.Run(m, arg)
	case len(k) == 1 && k[0] >= '0' && k[0] <= '9':
		if m.quickNSelected {
			m.quickN = k
			m.quickNSelected = false
		} else if len(m.quickN) < 3 {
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
// An editable action in edit mode carries a pre-styled label: the current
// value is shown with the selection background (or the dimmed default when the
// input is empty), with no trailing cursor glyph.
type quickBarSegment struct {
	key         string
	label       string
	text        string
	styledLabel string // non-empty in edit mode
}

func quickBarSegments(actions []quickAction, editKey int, typed string, selected bool, th Theme) []quickBarSegment {
	out := make([]quickBarSegment, len(actions))
	for i, a := range actions {
		label := a.Label
		styledLabel := ""
		if a.Editable && a.Key == editKey {
			val := typed
			if val == "" {
				val = a.Default
				styledLabel = fg(th.Dim, a.Prefix) + fg(th.Faint, val)
			} else if selected {
				styledLabel = fg(th.Dim, a.Prefix) + bgc(th.SelBg, fg(th.Body, val))
			} else {
				styledLabel = fg(th.Dim, a.Prefix) + fg(th.Body, val)
			}
			label = a.Prefix + val
		}
		key := superscriptDigits[a.Key]
		out[i] = quickBarSegment{key: key, label: label, text: key + " " + label, styledLabel: styledLabel}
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
	// rightBlockW is vw(rightBlock), cached so renderHeaderWithTitle and the
	// chip click zones read the same width the layout positioned against.
	rightBlockW int
	segs        []quickBarSegment
	shown       int // how many leading quick buttons fit
	start       int // 0-based column where the right block begins
	quickStart  int // 0-based column of the first quick button, -1 if none
}

// computeHeader lays out the header for the current width and state using the
// current page's declaration.
func (m model) computeHeader(title string) headerLayout {
	return m.computeHeaderFor(m.pageSpec(), title)
}

// computeHeaderFor lays out the header from an explicit spec; the framework
// never inspects the page type here.
func (m model) computeHeaderFor(spec pageSpec, title string) headerLayout {
	right := ""
	if spec.Right != nil {
		right = spec.Right(m)
	}
	hl := headerLayout{title: title, right: right, quickStart: -1}
	rw := vw(right)
	sep := fg(m.theme.Faint, " │ ")
	sepW := vw(sep)

	// Quick buttons come from the page declaration; pages without declared
	// actions get an empty block.
	var segs []quickBarSegment
	var actions []quickAction
	if !spec.QuickOff && spec.Quick != nil && m.repo != nil {
		if actions = spec.Quick(m); len(actions) > 0 {
			editKey := 0
			if m.hdr == headerEditing {
				editKey = m.headerEditKey
			}
			segs = quickBarSegments(actions, editKey, m.quickN, m.quickNSelected, m.theme)
		}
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
	rightBlockW := rw
	if shown > 0 {
		hl.quick = m.renderQuickSegs(segs[:shown], actions[:shown])
		hl.rightBlock = hl.quick + sep + right
		// Measure the quick block once instead of re-scanning the whole
		// quick + sep + right string (sep and right widths are already known).
		// Measuring hl.quick keeps the old whole-block width when a grapheme
		// spans a segment boundary.
		rightBlockW = vw(hl.quick) + sepW + rw
	} else {
		hl.rightBlock = right
	}
	hl.rightBlockW = rightBlockW
	hl.start = m.width - 1 - rightBlockW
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
func (m model) renderQuickSegs(segs []quickBarSegment, actions []quickAction) string {
	gap := spaceString(quickGap)
	var line strings.Builder
	// Best-effort size: each segment is a keycap plus its label plus styling.
	size := 0
	for _, s := range segs {
		if add := len(s.key) + len(s.label) + 24 + len(gap); add > 0 && size < 1<<20-add {
			size += add
		}
	}
	line.Grow(size)
	writeFg := func(open, text string) {
		if open != "" {
			line.WriteString(open)
		}
		line.WriteString(text)
		if open != "" {
			line.WriteString("\033[39m")
		}
	}
	writeBoldFg := func(open, text string) {
		line.WriteString("\033[1m")
		writeFg(open, text)
		line.WriteString("\033[22m")
	}
	for i, s := range segs {
		if i > 0 {
			line.WriteString(gap)
		}
		writeBoldFg(sgrFgOpen(m.theme.Body), s.key)
		line.WriteByte(' ')
		if s.styledLabel != "" {
			line.WriteString(s.styledLabel)
			continue
		}
		active := i < len(actions) && actions[i].Active
		hovered := i < len(actions) && m.hoverQuick == actions[i].Key
		switch {
		case active:
			writeBoldFg(sgrFgOpen(m.theme.Body), s.label)
		case hovered:
			writeFg(sgrFgOpen(m.theme.Body), s.label)
		default:
			writeFg(sgrFgOpen(m.theme.Dim), s.label)
		}
	}
	return line.String()
}

// renderHeaderWithTitle is renderHeader with an explicit left title; pages
// pass the title they computed so the header and the rest of the page agree.
func (m model) renderHeaderWithTitle(title string) string {
	hl := m.computeHeader(title)
	w := m.width
	if w <= 0 {
		return ""
	}
	rbw := hl.rightBlockW
	if rbw > w-1 {
		// The right block alone is wider than the header: clip it to the
		// header width and drop the title, so the row never wraps and breaks
		// the fixed frame height.
		return trimWidth(hl.rightBlock, w-1) + " "
	}
	budget := max(0, w-rbw-2)
	left := ""
	if vw(title) <= budget {
		left = title
	} else if spec := m.pageSpec(); spec.TitleSegs != nil {
		left = m.fitPageTitle(budget, spec.TitleSegs(m))
	} else {
		left = clip(title, budget)
	}
	return fill(left, max(0, w-rbw-1)) + hl.rightBlock + " "
}

// headerTitle is the left block of the header: the page title and its stats,
// from the current page declaration.
func (m model) headerTitle() string {
	spec := m.pageSpec()
	if spec.Title == nil {
		return ""
	}
	return spec.Title(m)
}

// tryQuickKey handles a quick-action number key on the current page. The
// framework calls it before page Keys, so a page that declares a quick action
// group (the tree page today) answers digits 1-9 and other pages fall through
// to their own key handling (the ref picker's search input, for example).
func (m model) tryQuickKey(k string) (tea.Model, tea.Cmd, bool) {
	if len(k) != 1 || k[0] < '1' || k[0] > '9' || m.repo == nil {
		return m, nil, false
	}
	key := int(k[0] - '0')
	if _, ok := m.quickActionByKey(key); !ok {
		return m, nil, false
	}
	mm := &m
	return mm.runQuickAction(key)
}

// handleQuickMouse handles hover and clicks on the header quick buttons from
// the current page's declaration; pages without quick actions ignore the zone.
func (m model) handleQuickMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd, bool) {
	if m.repo == nil || m.showHelp {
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
	// A header quick action click while a text input is active blurs the
	// input first so two inputs are never active at once.
	m.blurTextInput()
	if m.quickClick.hit(btn, clickNow()) {
		m.leaveHeaderMode()
		mm := &m
		a, ok := mm.quickActionByKey(btn)
		if !ok {
			return m, nil, true
		}
		if a.Editable {
			return mm.runLastN(strconv.Itoa(max(1, mm.lastN)))
		}
		return mm.runQuickAction(btn)
	}
	mm := &m
	return mm.runQuickAction(btn)
}
