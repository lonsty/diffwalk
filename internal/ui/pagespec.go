package ui

import (
	"fmt"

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
	// TitleSegs is the structured form of Title used to clip the title by
	// segment priority when the terminal is narrow (context and badge survive,
	// stats and detail shed first). Pages that build their title from
	// pageTitle segments set it alongside Title.
	TitleSegs func(m model) []pageTitleSeg
	Right     func(m model) string
	// Chips marks the right block as the clickable source/target ref chips.
	// Pages without refs (the repository picker) leave it false; the
	// framework skips chip hover and clicks for them.
	Chips bool
	Quick func(m model) []quickAction
	Hint  func(m model) string
	Tail  func(m model) string
	// Badge returns the left mode badge text for the footer status bar ("" when
	// the page has no active mode/input context). The framework renders it as
	// the fixed left segment; the hint keeps only the keycap copy.
	Badge  func(m model) string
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

// segsTitle builds a page's title string from its TitleSegs declaration, so
// the structured segments and the full title always come from one source.
func segsTitle(m model) string {
	if spec := m.pageSpec(); spec.TitleSegs != nil {
		return m.pageTitle(spec.TitleSegs(m)...)
	}
	return ""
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
		return diffPage
	case pagePicker:
		return pickerPage
	case pageRepo:
		return repoPickerPage
	case pageClaude:
		return claudePage
	}
	return treePage
}

// ---- shared pieces ----

// summaryRight is the right block of pages without ref chips: the scan root
// of the repository picker (and the help overlay over it).
func summaryRight(m model) string {
	return fg(m.theme.Dim, shortHome(m.startDir))
}

// helpPage is the help overlay's prebuilt declaration skeleton: title "help",
// no quick block, scroll-aware hint/tail and the help keymap as its view.
// helpPageSpec fills in the right block and chip/badge capability inherited
// from the page underneath.
var helpPage pageSpec

func init() {
	helpPage = pageSpec{
		Title:     segsTitle,
		TitleSegs: func(m model) []pageTitleSeg { return []pageTitleSeg{{text: "help"}} },
		View:      func(m model) string { return m.viewHelp() },
		Quick:     func(m model) []quickAction { return nil },
		QuickOff:  true,
		Badge: func(m model) string {
			if m.helpSearching {
				return "search"
			}
			return ""
		},
		Hint: func(m model) string {
			if m.helpSearching {
				return hintGroup(m.hintFor("search-type"), m.hintFor("search-backspace"), m.hintFor("search-keep"), m.hintFor("search-clear"))
			}
			if m.helpTotalLines() > m.bodyHeight() {
				return hintGroup(m.hintFor("help-search"), m.hintFor("help-scroll"), m.hintFor("help-close"))
			}
			return hintGroup(m.hintFor("help-search"), m.hintFor("help-close"))
		},
		Tail: func(m model) string {
			lines, bodyH := m.helpTotalLines(), m.bodyHeight()
			query := ""
			if m.helpQuery != "" {
				query = " /" + m.helpQuery
			}
			if lines <= bodyH {
				return query + " "
			}
			off := clamp(m.helpOff, 0, max(0, lines-bodyH))
			end := min(off+bodyH, lines)
			return fmt.Sprintf("%s %d-%d/%d ", query, off+1, end, lines)
		},
		Keys: func(m model, k string) (tea.Model, tea.Cmd, bool) {
			nm, cmd := m.updateHelp(k)
			return nm, cmd, true
		},
	}
}

// helpPageSpec returns the help overlay declaration: the package-level help
// skeleton with the right block and chip/badge capabilities inherited from
// the page underneath.
func helpPageSpec(m model) pageSpec {
	base := m.underlyingPageSpec()
	spec := helpPage
	spec.Right = base.Right
	spec.Chips = base.Chips
	spec.Badge = func(m model) string {
		switch {
		case m.helpSearching:
			return "search"
		case m.helpQuery != "":
			return "search " + m.helpQuery
		}
		if base.Badge != nil {
			return base.Badge(m)
		}
		return ""
	}
	return spec
}

var treePage pageSpec

func init() {
	treePage = pageSpec{
		Title: segsTitle,
		TitleSegs: func(m model) []pageTitleSeg {
			files, reviewed, lowAttention := m.counts()
			stats := countNoun(files, "file") + fmt.Sprintf(" · %d reviewed", reviewed)
			if comments := formatCommentCounts(m.rangeCommentCounts()); comments != "" {
				stats += " · " + comments
			}
			if m.showAll && lowAttention > 0 {
				stats += fmt.Sprintf(" · %d low-attention", lowAttention)
			} else if !m.showAll && lowAttention > 0 {
				stats += fmt.Sprintf(" · %d hidden", lowAttention)
			}
			return []pageTitleSeg{{text: "tree"}, {text: stats}, {text: m.modeBadge(m.compareLabel()), raw: true, badge: true}}
		},
		Right: func(m model) string { return m.headerChips() },
		Chips: true,
		Badge: func(m model) string {
			switch {
			case m.headerEditing():
				return "input"
			case m.filterMode || m.filter != "":
				if m.filter == "" {
					return "filter"
				}
				return "filter " + m.filter
			}
			return ""
		},
		View: func(m model) string { return m.viewTree() },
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
			if m.filterMode {
				return hintGroup(m.hintFor("filter-type"), m.hintFor("filter-backspace"), m.hintFor("filter-keep"), m.hintFor("filter-clear"))
			}
			if m.headerEditing() {
				return hintGroup(m.hintFor("tree-input-n"), m.hintFor("tree-input-apply"), m.hintFor("tree-input-cancel"))
			}
			show := "show hidden"
			if m.showAll {
				show = "hide hidden"
			}
			// Space toggles reviewed on a file and folds a directory; the
			// footer follows the row under the cursor.
			space := "reviewed"
			if cur := m.currentNode(); cur != nil && cur.IsDir {
				space = "fold"
			}
			return hintGroup(
				m.hintFor("tree-move"),
				m.hintFor("tree-open"),
				m.hintDescFor("tree-reviewed", space),
				m.hintDescFor("tree-show-hidden", show),
				m.hintFor("tree-compare"),
				m.hintFor("tree-source-target"),
				m.hintFor("tree-help"),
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
			// keys; "?" and the back keys (esc/q) are shared via backStep.
			// Filter input is handled in handlePageKey before these shared
			// keys so typing digits/"?" never fires quick actions or help.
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

var diffPage pageSpec

func init() {
	diffPage = pageSpec{
		Title: segsTitle,
		TitleSegs: func(m model) []pageTitleSeg {
			return []pageTitleSeg{
				{text: "diff"},
				{text: m.diffDetail(), body: true},
				{text: m.diffMode(), body: true, fixed: true},
				{text: m.modeBadge(m.compareLabel()), raw: true, badge: true},
			}
		},
		Right: func(m model) string { return m.headerChips() },
		Chips: true,
		Badge: func(m model) string {
			switch {
			case m.diffOutdatedActive():
				if m.hasPreAttach {
					return "pre-attach " + m.reattachSummary()
				}
				return "outdated " + m.reattachSummary()
			case m.diffSearching():
				return "search"
			case m.diffEditorOpen():
				return "edit"
			}
			return ""
		},
		View: func(m model) string { return m.viewDiff() },
		Status: func(m model) (string, string) {
			if m.diffLoading {
				return "rendering…", m.theme.Dim
			}
			if m.diffErr != "" {
				return "diff failed: " + m.diffErr, m.theme.Deleted
			}
			return "", ""
		},
		Quick: func(m model) []quickAction { return nil },
		Hint: func(m model) string {
			if m.diffEditorOpen() {
				return hintGroup(m.hintFor("editor-save"), m.hintFor("editor-newline"), m.hintFor("editor-cancel"))
			}
			if m.diffSearching() {
				return hintGroup(m.hintFor("search-type"), m.hintFor("search-backspace"), m.hintFor("search-keep"), m.hintFor("search-clear"))
			}
			if m.diffOutdatedActive() {
				if m.pendingConfirm == confirmDeleteComment {
					return hintGroup(m.hintFor("confirm-delete"), m.hintFor("confirm-cancel"))
				}
				if m.hasPreAttach {
					return hintGroup(m.hintFor("outdated-attach"), m.hintFor("outdated-cancel"))
				}
				// The mouse actions have no keycap; name them in dim text
				// after the keymap hints so entering the mode explains them.
				return hintGroup(
					m.hintFor("outdated-move"),
					m.hintFor("outdated-attach"),
					m.hintFor("outdated-skip"),
					m.hintFor("outdated-prev"),
					m.hintFor("outdated-resolve"),
					m.hintFor("outdated-delete"),
					m.hintFor("outdated-cancel"),
					fg(m.theme.Dim, "click pre-attach · double-click attach"),
				)
			}
			return hintGroup(
				m.hintFor("diff-move"),
				m.hintFor("diff-comment"),
				m.hintFor("diff-reply"),
				m.hintFor("diff-outdated"),
				m.hintFor("diff-export"),
				m.hintFor("diff-send"),
				m.hintFor("diff-help"),
			)
		},
		Tail: func(m model) string {
			tail := ""
			if s, _ := statOf(m.diffFile, m.theme); s != "" {
				tail = stripANSI(s) + "  "
			}
			if counts := m.fileCommentCounts(m.diffPath); counts.Total() > 0 {
				tail += formatCommentCounts(counts) + "  "
			}
			if m.searchMode || m.searchQuery != "" {
				if m.searchQuery != "" && len(m.searchHits) == 0 {
					// No hit: a bare 0/0 reads like a broken counter; name
					// the state in place without covering the footer hints.
					tail += fmt.Sprintf(" /%s  no match  ", m.searchQuery)
				} else {
					tail += fmt.Sprintf(" /%s  %d/%d  ", m.searchQuery, matchDisplay(m.searchHits, m.searchIdx), len(m.searchHits))
				}
			}
			tail += fmt.Sprintf("%d/%d ", min(m.diffOff+1, len(m.diffDisplay)), len(m.diffDisplay))
			return tail
		},
		Keys: func(m model, k string) (tea.Model, tea.Cmd, bool) {
			// Search input is a modal (modalTextInput) handled before page
			// keys; the page keymap only sees keys outside the input.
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

var pickerPage pageSpec

func init() {
	pickerPage = pageSpec{
		Title: segsTitle,
		TitleSegs: func(m model) []pageTitleSeg {
			if m.picker.mode != pickerModeRange {
				return []pageTitleSeg{{text: "refs"}, {text: m.picker.mode.String()}}
			}
			which := "source"
			if m.picker.editing == targetHead {
				which = "target"
			}
			return []pageTitleSeg{{text: "refs"}, {text: which + " ref"}}
		},
		Right: func(m model) string { return m.headerChips() },
		Chips: true,
		Badge: func(m model) string {
			switch {
			case m.textInputKind() == inputPickerSearch:
				return "search"
			case m.picker.selAnchor >= 0 && m.picker.mode != pickerModeRange:
				return "select"
			}
			return ""
		},
		View: func(m model) string { return m.viewPicker() },
		Status: func(m model) (string, string) {
			if m.picker.commitsLoading {
				return "loading commits…", m.theme.Dim
			}
			return "", ""
		},
		Quick: func(m model) []quickAction { return nil },
		Hint: func(m model) string {
			if m.textInputKind() == inputPickerSearch {
				return hintGroup(m.hintFor("search-type"), m.hintFor("search-backspace"), m.hintFor("search-keep"), m.hintFor("search-clear"))
			}
			if m.picker.mode != pickerModeRange {
				return hintGroup(
					m.hintFor("picker-move"),
					m.hintFor("picker-select"),
					m.hintFor("picker-pick"),
					m.hintFor("picker-mode"),
					m.hintFor("picker-cancel"),
				)
			}
			return hintGroup(
				m.hintFor("picker-move"),
				m.hintFor("picker-column"),
				m.hintFor("picker-select"),
				m.hintFor("picker-pick"),
				m.hintFor("picker-mode"),
				m.hintFor("picker-cancel"),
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
			vp := m.pickerViewport()
			if p.mode != pickerModeRange {
				top := vp.clamp(p.coffset, len(p.commits))
				if idx := m.listIndexAt(msg.Y, vp, top, len(p.commits)); idx >= 0 {
					m.hoverRow, m.hoverCol = idx+1, 1
				}
				return m
			}
			leftW, _ := m.pickerColumns()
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

var repoPickerPage pageSpec

func init() {
	repoPickerPage = pageSpec{
		Title: segsTitle,
		TitleSegs: func(m model) []pageTitleSeg {
			total := repoCount(m.rps.tree)
			stats := countNoun(total, "repo")
			if m.rps.filtering() {
				stats = fmt.Sprintf("%d/%d repo", m.rps.visibleRepoCount(), total)
				if total != 1 {
					stats += "s"
				}
			}
			return []pageTitleSeg{{text: "repos"}, {text: stats}}
		},
		Right: summaryRight,
		Chips: false,
		Badge: func(m model) string {
			switch {
			case m.rps.filterMode || m.rps.filter != "":
				if m.rps.filter == "" {
					return "filter"
				}
				return "filter " + m.rps.filter
			}
			return ""
		},
		View: func(m model) string { return m.viewRepoPicker() },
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
			if m.rps.filterMode {
				return hintGroup(m.hintFor("filter-type"), m.hintFor("filter-backspace"), m.hintFor("filter-keep"), m.hintFor("filter-clear"))
			}
			if m.rps.filtering() {
				// While a filter is kept the filtered view lays every group
				// open and fold/back are no-ops, so the folded-tree hint would
				// advertise keys that do nothing.
				return hintGroup(
					m.hintFor("repo-move"),
					m.hintFor("repo-open"),
					m.hintDescFor("repo-filter", "edit filter"),
					m.hintFor("filter-clear"),
					m.hintFor("repo-quit"),
				)
			}
			return hintGroup(
				m.hintFor("repo-move"),
				m.hintFor("repo-open"),
				m.hintFor("repo-filter"),
				m.hintFor("repo-rescan"),
				m.hintFor("repo-help"),
				m.hintFor("repo-quit"),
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

var claudePage pageSpec

func init() {
	claudePage = pageSpec{
		Title: segsTitle,
		TitleSegs: func(m model) []pageTitleSeg {
			return []pageTitleSeg{{text: "claude"}, {text: countNoun(len(m.claudePage.sessions), "session")}}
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
				m.hintFor("claude-move"),
				m.hintFor("claude-send"),
				m.hintFor("claude-rescan"),
				m.hintFor("claude-cancel"),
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
	if m.listClick.hit(row, clickNow()) {
		m.cursor = row
		if n.IsDir {
			n.Expanded = !n.Expanded
			m.refreshRows()
			return m, nil
		}
		return m, m.openDiff(n)
	}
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
	// and the commit column starts at leftW+3. Modes commit/commits show the
	// commit list across the full width.
	onLeft := p.mode == pickerModeRange && msg.X < leftW
	commitX := msg.X
	if p.mode == pickerModeRange {
		commitX = msg.X - (leftW + 3)
	}

	isPress := msg.Action == tea.MouseActionPress
	isRelease := msg.Action == tea.MouseActionRelease
	commitRow := -1
	if !onLeft {
		if idx := m.listIndexAt(msg.Y, vp, ctop, len(p.commits)); idx >= 0 {
			commitRow = idx
		}
	}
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
				double := m.listClick.hit(idx*2+0, clickNow())
				p.bcursor = idx
				p.wantCommit = ""
				if double {
					// Double-click on a branch picks that branch's default
					// value directly: the working tree when editing the
					// target and the branch is checked out, otherwise the
					// branch tip (its latest commit).
					chosen := p.branchDefault(idx)
					m.clearCommitRange()
					if p.editing == targetSource {
						m.source = chosen
					} else {
						m.target = chosen
					}
					return m.finishPick()
				}
				return m, p.loadCommits()
			}
			return m, nil
		}
		p.col = 1
		_ = commitX
		if commitRow >= 0 {
			inCommitMode := p.mode != pickerModeRange
			if msg.Shift && p.ccursor >= 0 && p.ccursor < len(p.commits) && inCommitMode {
				// Shift+click extends a contiguous selection from the cursor.
				if p.selAnchor < 0 {
					p.selAnchor = p.ccursor
				}
				p.selFocus = commitRow
				p.ccursor = commitRow
				return m, nil
			}
			double := m.listClick.hit(commitRow*2+1, clickNow())
			p.ccursor = commitRow
			if inCommitMode {
				if double {
					return m.pickerApplyCommitSelection()
				}
				// Press in commit mode starts a drag selection; a release on
				// the same row without dragging applies that single commit.
				p.selAnchor = commitRow
				p.selFocus = commitRow
				p.dragging = true
				return m, nil
			}
			if double {
				chosen := p.normalizePick(p.commits[commitRow].ref)
				m.clearCommitRange()
				if p.editing == targetSource {
					m.source = chosen
				} else {
					m.target = chosen
				}
				return m.finishPick()
			}
		}
	case msg.Action == tea.MouseActionMotion && p.dragging && !onLeft:
		// Dragging across commit rows extends the contiguous selection.
		if commitRow >= 0 {
			p.selFocus = commitRow
			if commitRow != p.ccursor {
				p.ccursor = commitRow
				return m, p.maybeMoreCommits(false)
			}
		}
	case isRelease && p.dragging:
		p.dragging = false
		if commitRow >= 0 {
			p.selFocus = commitRow
			if p.mode != pickerModeRange && p.selAnchor >= 0 {
				// Release applies the clicked commit or the dragged range.
				return m.pickerApplyCommitSelection()
			}
		} else if p.mode == pickerModeCommits && p.selAnchor >= 0 && p.selFocus != p.selAnchor {
			// Released outside the rows after dragging: apply what was selected.
			return m.pickerApplyCommitSelection()
		}
	}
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
		if !m.listClick.hit(idx, clickNow()) {
			return m, nil
		}
		if d.comment != nil {
			m.toggleCommentFoldAt(d.comment.Old, d.comment.New)
			return m, nil
		}
		return m, m.openCommentEditor()
	}
	return m, nil
}
