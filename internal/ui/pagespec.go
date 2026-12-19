package ui

import (
	"fmt"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// pageSpec declares the page-owned chrome and interactions: the left title,
// the rightmost header block (ref chips or a summary), the quick action
// group, the footer hint and tail generators, the status-bar feedback, the
// view renderer and the key/mouse handlers. The framework (scaffold, header
// layout, status bar, view dispatch, quick action dispatch, mouse routing)
// reads these instead of switching on the page type, so a page changes its
// header/footer/status/view/shortcuts by editing its own declaration.
type pageSpec struct {
	Title func(m model) string
	Right func(m model) string
	// Chips marks the right block as the clickable source/target ref chips.
	// Pages without refs (the repository picker) leave it false; the
	// framework skips chip hover and clicks for them.
	Chips  bool
	Quick  func(m model) []quickAction
	Hint   func(m model) string
	Tail   func(m model) string
	Status func(m model) (text, color string)
	View   func(m model) string
	// QuickOff marks a page that shows the quick block read-only or not at
	// all (help overlay). QuickOff pages do not dispatch quick actions.
	QuickOff bool
	// Keys handles page-specific keys; the framework handles shared ones
	// (help toggle, header input, global quit, quick action keys) first.
	Keys func(m model, k string) (tea.Model, tea.Cmd, bool)
	// Hover is the page's non-header hover hit test; it runs after the
	// shared header (chips / quick) hover handling.
	Hover func(m model, msg tea.MouseMsg) model
	// Mouse is the page's non-header mouse handler; it runs after shared
	// header click handling.
	Mouse func(m model, msg tea.MouseMsg) (tea.Model, tea.Cmd, bool)
}

// pageSpec returns the declaration for the current page (help overlay wins).
func (m model) pageSpec() pageSpec {
	if m.showHelp {
		return helpPageSpec(m)
	}
	return m.underlyingPageSpec()
}

// underlyingPageSpec returns the declaration of the page under any overlay:
// the help screen inherits its right block and chip capability from this.
func (m model) underlyingPageSpec() pageSpec {
	switch m.cur {
	case pageDiff:
		return diffPageSpec()
	case pagePicker:
		return pickerPageSpec()
	case pageRepo:
		return repoPickerPageSpec()
	case pageClaude:
		return claudePageSpec()
	}
	return treePageSpec()
}

// ---- shared pieces ----

// summaryRight is the right block of pages without ref chips: the scan root
// of the repository picker (and the help overlay over it).
func summaryRight(m model) string {
	return fg(m.theme.Dim, shortHome(m.startDir))
}

// helpPageSpec is the help overlay: title "help", the right block and chip
// capability inherited from the page underneath, no quick block, scroll-aware
// hint/tail, and the help keymap as its view.
func helpPageSpec(m model) pageSpec {
	base := m.underlyingPageSpec()
	return pageSpec{
		Title:    func(m model) string { return m.pageTitle(pageTitleSeg{text: "help"}) },
		Right:    base.Right,
		Chips:    base.Chips,
		View:     func(m model) string { return m.viewHelp() },
		Quick:    func(m model) []quickAction { return nil },
		QuickOff: true,
		Hint: func(m model) string {
			if m.helpTotalLines() > m.bodyHeight() {
				return hintGroup(m.keyHint("↑↓", "scroll"), m.keyHint("esc", "close"))
			}
			return m.keyHint("esc", "close")
		},
		Tail: func(m model) string {
			lines, bodyH := m.helpTotalLines(), m.bodyHeight()
			if lines <= bodyH {
				return ""
			}
			off := clamp(m.helpOff, 0, max(0, lines-bodyH))
			end := min(off+bodyH, lines)
			return fmt.Sprintf("%d-%d/%d ", off+1, end, lines)
		},
		Keys: func(m model, k string) (tea.Model, tea.Cmd, bool) {
			nm, cmd := m.updateHelp(k)
			return nm, cmd, true
		},
	}
}

func treePageSpec() pageSpec {
	return pageSpec{
		Title: func(m model) string {
			files, reviewed, lowAttention := m.counts()
			stats := fmt.Sprintf("%d files · %d reviewed", files, reviewed)
			if m.showAll && lowAttention > 0 {
				stats += fmt.Sprintf(" · %d low-attention", lowAttention)
			} else if !m.showAll && lowAttention > 0 {
				stats += fmt.Sprintf(" · %d hidden", lowAttention)
			}
			return m.pageTitle(pageTitleSeg{text: "tree"}, pageTitleSeg{text: stats}, pageTitleSeg{text: m.modeBadge(m.compareLabel()), raw: true})
		},
		Right: func(m model) string { return m.headerChips() },
		Chips: true,
		View:  func(m model) string { return m.viewTree() },
		Status: func(m model) (string, string) {
			errColor := m.theme.Deleted
			if m.listErr != "" {
				return "git failed: " + m.listErr, errColor
			}
			if m.ignoreErr != "" {
				return "ignore config: " + m.ignoreErr, errColor
			}
			if m.fetchErr != "" {
				return "fetch failed: " + m.fetchErr, errColor
			}
			if m.fetching {
				return "fetching…", m.theme.Dim
			}
			if m.reloading {
				return "reloading…", m.theme.Dim
			}
			return "", ""
		},
		Quick: func(m model) []quickAction {
			if m.repo == nil {
				return nil
			}
			return treeQuickActions(m)
		},
		Hint: func(m model) string {
			if m.headerEditing() {
				return hintGroup(m.keyHint("type n", "overwrites"), m.keyHint("⏎", "apply"), m.keyHint("esc", "cancel"))
			}
			show := "show hidden"
			if m.showAll {
				show = "hide hidden"
			}
			return hintGroup(
				m.keyHint("↑↓", "move"),
				m.keyHint("⏎", "open"),
				m.keyHint("Space", "reviewed"),
				m.keyHint("a", show),
				m.keyHint("c", "compare"),
				m.keyHint("s/t", "ref"),
				m.keyHint("?", "help"),
			)
		},
		Tail: func(m model) string {
			if len(m.rows) == 0 {
				return ""
			}
			start := m.treeTop()
			end := min(start+m.treeViewport().listRows(), len(m.rows))
			return fmt.Sprintf(" %d/%d · rows %d-%d ", m.cursor+1, len(m.rows), start+1, end)
		},
		Keys: func(m model, k string) (tea.Model, tea.Cmd, bool) {
			// Quick action keys are dispatched by the framework before page
			// keys; "?" and esc/q are shared; everything else is the tree's.
			if nm, cmd, ok := m.backToRepoPickerKey(k); ok {
				return nm, cmd, true
			}
			switch k {
			case "esc", "q":
				return m, tea.Quit, true
			}
			nm, cmd := m.updateTree(k)
			return nm, cmd, true
		},
		Hover: func(m model, msg tea.MouseMsg) model {
			vp := m.treeViewport()
			if idx := m.listIndexAt(msg.Y, vp, m.treeTop(), len(m.rows)); idx >= 0 {
				m.hoverRow = idx + 1
			}
			return m
		},
		Mouse: func(m model, msg tea.MouseMsg) (tea.Model, tea.Cmd, bool) {
			nm, cmd := m.handleTreeMouse(msg)
			return nm, cmd, true
		},
	}
}

func diffPageSpec() pageSpec {
	return pageSpec{
		Title: func(m model) string {
			return m.pageTitle(pageTitleSeg{text: "diff"}, pageTitleSeg{text: m.diffDetail(), body: true}, pageTitleSeg{text: m.diffMode(), body: true}, pageTitleSeg{text: m.modeBadge(m.compareLabel()), raw: true})
		},
		Right: func(m model) string { return m.headerChips() },
		Chips: true,
		View:  func(m model) string { return m.viewDiff() },
		Status: func(m model) (string, string) {
			if m.diffLoading {
				return "rendering…", m.theme.Dim
			}
			return "", ""
		},
		Quick: func(m model) []quickAction { return nil },
		Hint: func(m model) string {
			if m.editor.open {
				return hintGroup(m.keyHint("⏎", "save"), m.keyHint("shift+⏎", "newline"), m.keyHint("esc", "cancel"))
			}
			if m.searchMode {
				return hintGroup(m.keyHint("type", "to search"), m.keyHint("⌫", "delete"), m.keyHint("⏎", "keep"), m.keyHint("esc", "clear"))
			}
			if m.reattachID != "" {
				if m.pendingConfirm == confirmDeleteComment {
					return hintGroup(m.keyHint("d", "confirm"), m.keyHint("other", "cancel"))
				}
				label := fg(m.theme.Dim, "outdated "+m.reattachSummary())
				if m.hasPreAttach {
					label = fg(m.theme.Dim, "pre-attach "+m.reattachSummary())
					return label + "  " + hintGroup(m.keyHint("⏎", "attach"), m.keyHint("esc", "cancel"))
				}
				return label + "  " + hintGroup(
					m.keyHint("↑↓", "move"),
					m.keyHint("⏎", "attach"),
					m.keyHint("s", "skip"),
					m.keyHint("x", "resolve"),
					m.keyHint("d", "delete"),
					m.keyHint("esc", "cancel"),
				)
			}
			return hintGroup(
				m.keyHint("↑↓", "move"),
				m.keyHint("i", "comment"),
				m.keyHint("m", "outdated"),
				m.keyHint("y", "export"),
				m.keyHint("Y", "send"),
				m.keyHint("?", "help"),
			)
		},
		Tail: func(m model) string {
			tail := ""
			if s, _ := statOf(m.diffFile, m.theme); s != "" {
				tail = stripANSI(s) + "  "
			}
			if n := m.commentCount(); n > 0 {
				unresolved := m.unresolvedCommentCount()
				outdated := m.outdatedUnresolvedCount()
				if unresolved != n || outdated > 0 {
					detail := fmt.Sprintf("%d unresolved", unresolved)
					if outdated > 0 {
						detail += fmt.Sprintf(", %d outdated", outdated)
					}
					tail += fmt.Sprintf("%d comments (%s)  ", n, detail)
				} else {
					tail += fmt.Sprintf("%d comments  ", n)
				}
			}
			if m.searchMode || m.searchQuery != "" {
				tail += fmt.Sprintf(" /%s  %d/%d  ", m.searchQuery, matchDisplay(m.searchHits, m.searchIdx), len(m.searchHits))
			}
			tail += fmt.Sprintf("%d/%d ", min(m.diffOff+1, len(m.diffDisplay)), len(m.diffDisplay))
			return tail
		},
		Keys: func(m model, k string) (tea.Model, tea.Cmd, bool) {
			// While typing a search query, printable characters belong to the
			// query rather than to shortcuts.
			if m.searchMode && len(k) == 1 && k[0] >= 0x20 && k[0] < 0x7f {
				m.searchQuery += k
				m.refreshSearch(true)
				return m, nil, true
			}
			if k == "esc" && (m.searchMode || m.searchQuery != "") {
				m.searchMode = false
				m.searchQuery = ""
				m.searchHits = nil
				m.searchIdx = 0
				return m, nil, true
			}
			switch k {
			case "esc":
				if nm, cmd, ok := m.backToRepoPickerKey(k); ok {
					return nm, cmd, true
				}
				m.closeDiff()
				return m, nil, true
			case "q", "h", "left":
				m.closeDiff()
				return m, nil, true
			}
			nm, cmd := m.updateDiff(k)
			return nm, cmd, true
		},
		Hover: func(m model, msg tea.MouseMsg) model {
			if !m.editor.open {
				vp := m.diffViewport()
				if idx := m.listIndexAt(msg.Y, vp, m.diffTop(), len(m.diffDisplay)); idx >= 0 {
					m.hoverRow = idx + 1
				}
			}
			return m
		},
		Mouse: func(m model, msg tea.MouseMsg) (tea.Model, tea.Cmd, bool) {
			nm, cmd := m.handleDiffMouse(msg)
			return nm, cmd, true
		},
	}
}

func pickerPageSpec() pageSpec {
	return pageSpec{
		Title: func(m model) string {
			which := "source"
			if m.picker.editing == targetHead {
				which = "target"
			}
			return m.pageTitle(pageTitleSeg{text: "refs"}, pageTitleSeg{text: which + " ref"})
		},
		Right: func(m model) string { return m.headerChips() },
		Chips: true,
		View:  func(m model) string { return m.viewPicker() },
		Status: func(m model) (string, string) {
			if m.picker.commitsLoading {
				return "loading commits…", m.theme.Dim
			}
			return "", ""
		},
		Quick: func(m model) []quickAction { return nil },
		Hint: func(m model) string {
			return hintGroup(
				m.keyHint("↑↓", "move"),
				m.keyHint("Tab", "column"),
				m.keyHint("/", "search"),
				m.keyHint("⏎", "pick"),
				m.keyHint("s/t", "side"),
				m.keyHint("esc", "cancel"),
			)
		},
		Tail: func(m model) string {
			total, cursor := len(m.picker.commits), m.picker.ccursor
			if m.picker.col == 0 {
				total, cursor = len(m.picker.visibleBranches()), m.picker.bcursor
			}
			if total == 0 {
				return " 0/0 "
			}
			return fmt.Sprintf(" %d/%d ", cursor+1, total)
		},
		Keys: func(m model, k string) (tea.Model, tea.Cmd, bool) {
			nm, cmd := m.updatePicker(k)
			return nm, cmd, true
		},
		Hover: func(m model, msg tea.MouseMsg) model {
			p := &m.picker
			leftW, _ := m.pickerColumns()
			vp := m.pickerViewport()
			if msg.X < leftW {
				top := vp.clamp(p.boffset, len(p.visibleBranches()))
				if idx := m.listIndexAt(msg.Y, vp, top, len(p.visibleBranches())); idx >= 0 {
					m.hoverRow, m.hoverCol = idx+1, 0
				}
			} else if msg.X >= leftW+3 {
				top := vp.clamp(p.coffset, len(p.commits))
				if idx := m.listIndexAt(msg.Y, vp, top, len(p.commits)); idx >= 0 {
					m.hoverRow, m.hoverCol = idx+1, 1
				}
			}
			return m
		},
		Mouse: func(m model, msg tea.MouseMsg) (tea.Model, tea.Cmd, bool) {
			nm, cmd := m.handlePickerMouse(msg)
			return nm, cmd, true
		},
	}
}

func repoPickerPageSpec() pageSpec {
	return pageSpec{
		Title: func(m model) string {
			total := repoCount(m.rps.tree)
			return m.pageTitle(pageTitleSeg{text: "repos"}, pageTitleSeg{text: fmt.Sprintf("%d repos", total)})
		},
		Right: summaryRight,
		Chips: false,
		View:  func(m model) string { return m.viewRepoPicker() },
		Status: func(m model) (string, string) {
			errColor := m.theme.Deleted
			if m.rps.err != "" {
				return "scan failed: " + m.rps.err, errColor
			}
			if m.rps.openErr != "" {
				return m.rps.openErr, errColor
			}
			if m.rps.loading {
				return "scanning repositories…", m.theme.Dim
			}
			return "", ""
		},
		Quick: func(m model) []quickAction { return nil },
		Hint: func(m model) string {
			return hintGroup(
				m.keyHint("↑↓", "move"),
				m.keyHint("⏎", "open"),
				m.keyHint("Tab", "fold"),
				m.keyHint("r", "rescan"),
				m.keyHint("?", "help"),
				m.keyHint("q", "quit"),
			)
		},
		Tail: func(m model) string {
			if len(m.rps.rows) == 0 {
				return ""
			}
			vp := m.repoViewport()
			start := vp.clamp(m.rps.offset, len(m.rps.rows))
			end := min(start+vp.listRows(), len(m.rps.rows))
			return fmt.Sprintf(" %d/%d · rows %d-%d ", m.rps.cursor+1, len(m.rps.rows), start+1, end)
		},
		Keys: func(m model, k string) (tea.Model, tea.Cmd, bool) {
			nm, cmd := m.updateRepoPicker(k)
			return nm, cmd, true
		},
		Hover: func(m model, msg tea.MouseMsg) model {
			vp := m.repoViewport()
			top := vp.clamp(m.rps.offset, len(m.rps.rows))
			if idx := m.listIndexAt(msg.Y, vp, top, len(m.rps.rows)); idx >= 0 {
				m.hoverRow = idx + 1
			}
			return m
		},
		Mouse: func(m model, msg tea.MouseMsg) (tea.Model, tea.Cmd, bool) {
			nm, cmd := m.handleRepoMouse(msg)
			return nm, cmd, true
		},
	}
}

func claudePageSpec() pageSpec {
	return pageSpec{
		Title: func(m model) string {
			return m.pageTitle(pageTitleSeg{text: "claude"}, pageTitleSeg{text: fmt.Sprintf("%d sessions", len(m.claudePage.sessions))})
		},
		Right: func(m model) string {
			if m.repo == nil || m.repo.Dir == "" {
				return summaryRight(m)
			}
			return fg(m.theme.Dim, shortHome(m.repo.Dir))
		},
		Chips: false,
		View:  func(m model) string { return m.viewClaudePicker() },
		Status: func(m model) (string, string) {
			errColor := m.theme.Deleted
			if m.claudePage.err != "" {
				return m.claudePage.err, errColor
			}
			if m.claudePage.sending {
				return "sending…", m.theme.Dim
			}
			return "", ""
		},
		Quick: func(m model) []quickAction { return nil },
		Hint: func(m model) string {
			return hintGroup(
				m.keyHint("↑↓", "move"),
				m.keyHint("⏎", "send"),
				m.keyHint("r", "rescan"),
				m.keyHint("esc", "cancel"),
			)
		},
		Tail: func(m model) string {
			if len(m.claudePage.sessions) == 0 {
				return ""
			}
			vp := m.claudeViewport()
			start := vp.clamp(m.claudePage.offset, len(m.claudePage.sessions))
			end := min(start+vp.listRows(), len(m.claudePage.sessions))
			return fmt.Sprintf(" %d/%d · rows %d-%d ", m.claudePage.cursor+1, len(m.claudePage.sessions), start+1, end)
		},
		Keys: func(m model, k string) (tea.Model, tea.Cmd, bool) {
			nm, cmd := m.updateClaudePicker(k)
			return nm, cmd, true
		},
		Hover: func(m model, msg tea.MouseMsg) model {
			return m.hoverClaudeAt(msg)
		},
		Mouse: func(m model, msg tea.MouseMsg) (tea.Model, tea.Cmd, bool) {
			nm, cmd := m.handleClaudeMouse(msg)
			return nm, cmd, true
		},
	}
}

// backToRepoPickerKey is the shared "esc returns to the repository picker
// when this model was entered from it" rule used by the pages inside a
// selected repository. It reports handled=false when the model was started
// directly, leaving the key to the page.
func (m model) backToRepoPickerKey(k string) (tea.Model, tea.Cmd, bool) {
	if k != "esc" || !m.fromPicker {
		return m, nil, false
	}
	nm, cmd := m.backToRepoPicker()
	return nm, cmd, true
}

// handleTreeMouse is the tree page's non-header mouse logic: wheel scroll,
// click select and double-click open.
func (m model) handleTreeMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonWheelDown {
		vp := m.treeViewport()
		m.offset = vp.scroll(m.offset, len(m.rows), 3)
		return m, nil
	}
	if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonWheelUp {
		vp := m.treeViewport()
		m.offset = vp.scroll(m.offset, len(m.rows), -3)
		return m, nil
	}
	if msg.Action != tea.MouseActionPress || msg.Button != tea.MouseButtonLeft {
		return m, nil
	}
	vp := m.treeViewport()
	row := m.listIndexAt(msg.Y, vp, m.treeTop(), len(m.rows))
	if row < 0 {
		return m, nil
	}
	n := m.rows[row].Node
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

// handlePickerMouse is the ref picker's non-header mouse logic: wheel scrolls
// the column under the pointer, clicks select a branch/commit, double-click
// picks and closes.
func (m model) handlePickerMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	p := &m.picker
	leftW, _ := m.pickerColumns()
	vp := m.pickerViewport()
	btop := vp.clamp(p.boffset, len(p.visibleBranches()))
	ctop := vp.clamp(p.coffset, len(p.commits))
	// 0-based X: columns [0, leftW) are the branch column, then " │ "
	// and the commit column starts at leftW+3.
	onLeft := msg.X < leftW

	isPress := msg.Action == tea.MouseActionPress
	switch {
	case isPress && msg.Button == tea.MouseButtonWheelUp:
		if onLeft {
			p.boffset = vp.scroll(p.boffset, len(p.visibleBranches()), -3)
		} else {
			p.coffset = vp.scroll(p.coffset, len(p.commits), -3)
		}
	case isPress && msg.Button == tea.MouseButtonWheelDown:
		if onLeft {
			p.boffset = vp.scroll(p.boffset, len(p.visibleBranches()), 3)
		} else {
			p.coffset = vp.scroll(p.coffset, len(p.commits), 3)
		}
	case isPress && msg.Button == tea.MouseButtonLeft:
		if onLeft {
			p.col = 0
			if idx := m.listIndexAt(msg.Y, vp, btop, len(p.visibleBranches())); idx >= 0 {
				double := idx == m.clickRow && m.clickCol == 0 &&
					m.lastClick > 0 &&
					time.Since(time.UnixMilli(m.lastClick)) < doubleClickMs*time.Millisecond
				p.bcursor = idx
				p.wantCommit = ""
				m.clickRow, m.clickCol, m.lastClick = idx, 0, time.Now().UnixMilli()
				if double {
					// Double-click on a branch picks that branch's default
					// value directly: the working tree when editing the
					// target and the branch is checked out, otherwise the
					// branch tip (its latest commit).
					m.clickRow, m.lastClick = -1, 0
					chosen := p.branchDefault(idx)
					if p.editing == targetSource {
						m.source = chosen
					} else {
						m.target = chosen
					}
					return m.finishPick()
				}
				return m, p.loadCommits()
			}
		} else {
			p.col = 1
			if idx := m.listIndexAt(msg.Y, vp, ctop, len(p.commits)); idx >= 0 {
				double := idx == m.clickRow && m.clickCol == 1 &&
					time.Since(time.UnixMilli(m.lastClick)) < doubleClickMs*time.Millisecond
				p.ccursor = idx
				m.clickRow, m.clickCol, m.lastClick = idx, 1, time.Now().UnixMilli()
				if double {
					m.clickRow, m.lastClick = -1, 0
					chosen := p.normalizePick(p.commits[idx].ref)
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
}

// handleReattachMouse handles mouse events while the outdated processing mode
// is active: wheel scrolls the diff without moving the cursor or preview,
// a left click on a commentable line moves the cursor and enters pre-attach,
// and a double-click on the same line attaches directly without the pre-attach
// confirmation stage. Non-code rows and header areas are ignored.
func (m model) handleReattachMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	if msg.Action == tea.MouseActionMotion {
		if m.pendingConfirm != confirmNone {
			return m, nil
		}
		line := m.bodyLineAt(msg.Y)
		if line < 0 || line >= m.diffVisibleRows() {
			m.hoverRow = 0
			return m, nil
		}
		vp := m.diffViewport()
		if idx := m.listIndexAt(msg.Y, vp, m.diffTop(), len(m.diffDisplay)); idx >= 0 {
			m.hoverRow = idx + 1
		} else {
			m.hoverRow = 0
		}
		return m, nil
	}
	if msg.Action == tea.MouseActionPress && (msg.Button == tea.MouseButtonWheelDown || msg.Button == tea.MouseButtonWheelUp) {
		if m.pendingConfirm != confirmNone {
			armed := m.pendingConfirm
			m.pendingConfirm = confirmNone
			m.setNotice(armed.cancelNotice())
			return m, nil
		}
		if msg.Button == tea.MouseButtonWheelDown {
			m.scrollDiff(3)
		} else {
			m.scrollDiff(-3)
		}
		return m, nil
	}
	if msg.Action != tea.MouseActionPress || msg.Button != tea.MouseButtonLeft {
		return m, nil
	}
	// A press while a confirmation is armed cancels it (matching the
	// "any other key cancel" prompt) instead of acting on the diff.
	if m.pendingConfirm != confirmNone {
		armed := m.pendingConfirm
		m.pendingConfirm = confirmNone
		m.setNotice(armed.cancelNotice())
		return m, nil
	}
	// Only rows actually drawn above the bottom info card are click targets;
	// clicks on the card area must not map to hidden rows below the viewport.
	line := m.bodyLineAt(msg.Y)
	if line < 0 || line >= m.diffVisibleRows() {
		return m, nil
	}
	vp := m.diffViewport()
	idx := m.listIndexAt(msg.Y, vp, m.diffTop(), len(m.diffDisplay))
	if idx < 0 || idx >= len(m.diffDisplay) {
		return m, nil
	}
	d := m.diffDisplay[idx]
	if d.isComment || d.isEditor || d.isPreAttach {
		return m, nil
	}
	codeLine := m.logicalLine(d.codeIdx)
	mt := diffLineMeta{}
	if codeLine >= 0 && codeLine < len(m.diffMeta) {
		mt = m.diffMeta[codeLine]
	}
	double := d.codeIdx == m.clickCode && m.lastClick > 0 &&
		time.Since(time.UnixMilli(m.lastClick)) < doubleClickMs*time.Millisecond
	m.clickCode, m.clickRow, m.lastClick = d.codeIdx, idx, time.Now().UnixMilli()
	if double {
		m.clickCode = -1
		m.clickRow, m.lastClick = -1, 0
		if !m.preAttachAllowed(mt) {
			return m, nil
		}
		m.diffCur = codeLine
		m.ensureDiffCursorVisible(m.diffVisibleRows())
		m.confirmReattachTarget(mt.old, mt.new)
		return m, nil
	}
	// Refuse before moving the cursor so a rejected click leaves the
	// selection and any active pre-attach preview on the same line.
	if !m.preAttachAllowed(mt) {
		return m, nil
	}
	m.diffCur = codeLine
	m.ensureDiffCursorVisible(m.diffVisibleRows())
	m.setPreAttach(mt)
	return m, nil
}

// handleDiffMouse is the diff page's non-header mouse logic: wheel scrolls,
// clicks move the line cursor, double-click comments or toggles a card fold.
func (m model) handleDiffMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonWheelDown {
		m.scrollDiff(3)
		return m, nil
	}
	if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonWheelUp {
		m.scrollDiff(-3)
		return m, nil
	}
	if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonLeft && !m.editor.open {
		vp := m.diffViewport()
		idx := m.listIndexAt(msg.Y, vp, m.diffTop(), len(m.diffDisplay))
		if idx < 0 || idx >= len(m.diffDisplay) {
			return m, nil
		}
		d := m.diffDisplay[idx]
		m.diffCur = m.logicalLine(d.codeIdx)
		m.ensureDiffCursorVisible(m.diffVisibleRows())
		// A double-click on a code line without a comment opens the
		// comment editor, as on GitHub's diff view. A double-click on a
		// line that already has a comment (folded or expanded), or on its
		// card, toggles that comment's folded state. Folded comments have
		// no summary row, so the highlighted code line itself is the
		// double-click target; `i` edits an existing comment.
		double := idx == m.clickRow && m.lastClick > 0 &&
			time.Since(time.UnixMilli(m.lastClick)) < doubleClickMs*time.Millisecond
		m.clickRow, m.lastClick = idx, time.Now().UnixMilli()
		if !double {
			return m, nil
		}
		m.clickRow = -1
		if d.comment != nil {
			m.toggleCommentFoldAt(d.comment.Old, d.comment.New)
			return m, nil
		}
		return m, m.openCommentEditor()
	}
	return m, nil
}
