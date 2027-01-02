package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/diff"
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
	// Chips marks the right block as the clickable base/head ref chips.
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
	case pageComments:
		return commentsPage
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
		Title: segsTitle,
		TitleSegs: func(m model) []pageTitleSeg {
			matched, total := m.helpMatchCounts()
			stat := countNoun(matched, "key")
			if strings.TrimSpace(m.helpQuery) != "" {
				stat = itoa(matched) + "/" + countNoun(total, "key")
			}
			return []pageTitleSeg{{text: "help"}, {text: stat}}
		},
		View:     func(m model) string { return m.viewHelp() },
		Quick:    func(m model) []quickAction { return nil },
		QuickOff: true,
		Badge: func(m model) string {
			if m.helpSearching {
				return "search"
			}
			return ""
		},
		Hint: func(m model) string {
			if m.helpSearching {
				return m.hintGroupItems(hint("search-type"), hint("search-backspace"), hint("search-keep"), hint("search-clear"))
			}
			if m.helpTotalLines() > m.bodyHeight() {
				return m.hintGroupItems(hint("help-search"), hint("help-scroll"), hint("help-sections"), hint("help-close"))
			}
			return m.hintGroupItems(hint("help-search"), hint("help-sections"), hint("help-close"))
		},
		Tail: func(m model) string {
			lines, bodyH := m.helpTotalLines(), m.bodyHeight()
			query := ""
			if m.helpQuery != "" {
				query = " /" + m.helpQuery
				if m.helpSearching {
					query += "_"
				}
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

// treeSortHint shows the sort hint only when a non-default order is active,
// so the default footer keeps its previous width and the help hint is not
// clipped on 100-column terminals.
func treeSortHint(m model) hintItem {
	if m.treeSort == diff.SortName {
		return hintItem{id: "tree-sort", desc: "", hasDesc: true, skip: true}
	}
	return hintWithDesc("tree-sort", "sort: "+m.treeSort.Label())
}

// commentsSortHint shows the sort hint only when a non-default comment sort
// is active, so the default overview footer keeps its previous width.
func commentsSortHint(m model) hintItem {
	if m.commentsPage.sort.label() == "path" {
		return hintItem{id: "comments-sort", desc: "", hasDesc: true, skip: true}
	}
	return hintWithDesc("comments-sort", "sort: "+m.commentsPage.sort.label())
}

var treePage pageSpec

func init() {
	treePage = pageSpec{
		Title: segsTitle,
		TitleSegs: func(m model) []pageTitleSeg {
			files, reviewed, lowAttention := m.counts()
			var b strings.Builder
			b.Grow(128 + len(m.revFilter.label()))
			b.WriteString(countNoun(files, "file"))
			b.WriteString(" · ")
			b.WriteString(itoa(reviewed))
			b.WriteString(" reviewed")
			if comments := formatCommentCounts(m.rangeCommentCounts()); comments != "" {
				b.WriteString(" · ")
				b.WriteString(comments)
			}
			if lowAttention > 0 {
				b.WriteString(" · ")
				b.WriteString(itoa(lowAttention))
				if m.showAll {
					b.WriteString(" low-attention")
				} else {
					b.WriteString(" hidden")
				}
			}
			if m.revFilter != filterAll {
				b.WriteString(" · ")
				b.WriteString(m.revFilter.label())
				b.WriteString(" only")
			}
			segs := []pageTitleSeg{{text: "tree"}, {text: b.String()}, {text: m.modeBadge(m.compareLabel()), raw: true, badge: true}}
			if m.diffIgnoreWS {
				segs = append(segs, pageTitleSeg{text: m.modeBadge("ignore-ws"), raw: true, badge: true})
			}
			return segs
		},
		Right: func(m model) string { return m.headerChips() },
		Chips: true,
		Badge: func(m model) string {
			switch {
			case m.headerEditing():
				return "input"
			case m.filterMode || treeFilterActive(m):
				if strings.TrimSpace(m.filter) == "" {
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
			if m.opts.ConfigErr != "" {
				return "config: " + m.opts.ConfigErr, errColor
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
				return m.hintGroupItems(hint("filter-type"), hint("filter-backspace"), hint("filter-keep"), hint("filter-clear"))
			}
			if m.headerEditing() {
				return m.hintGroupItems(hint("tree-input-n"), hint("tree-input-apply"), hint("tree-input-cancel"))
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
			filterDesc := "filter: " + m.revFilter.label()
			return m.hintGroupItems(
				hint("tree-move"),
				hint("tree-open"),
				hintWithDesc("tree-reviewed", space),
				hintWithDesc("tree-show-hidden", show),
				hintWithDesc("tree-review-filter-state", filterDesc),
				hint("tree-ignore-whitespace"),
				treeSortHint(m),
				hint("tree-compare"),
				hint("tree-refs"),
				hint("tree-help"),
			)
		},
		Tail: func(m model) string {
			if len(m.rows) == 0 {
				return ""
			}
			start := m.treeTop()
			end := min(start+m.treeViewport().listRows(), len(m.rows))
			var b strings.Builder
			b.Grow(40 + len(itoa(len(m.rows))))
			b.WriteByte(' ')
			b.WriteString(itoa(m.cursor + 1))
			b.WriteByte('/')
			b.WriteString(itoa(len(m.rows)))
			b.WriteString(" · rows ")
			b.WriteString(itoa(start + 1))
			b.WriteByte('-')
			b.WriteString(itoa(end))
			b.WriteByte(' ')
			return b.String()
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
			segs := []pageTitleSeg{
				{text: "diff"},
				{text: m.diffDetail(), body: true},
			}
			if num, total, ok := m.diffCurrentHunkNumber(); ok {
				segs = append(segs, pageTitleSeg{text: fmt.Sprintf("hunk %d/%d", num, total)})
			}
			segs = append(segs,
				pageTitleSeg{text: m.diffMode(), body: true, fixed: true},
				pageTitleSeg{text: m.modeBadge(m.compareLabel()), raw: true, badge: true},
				pageTitleSeg{text: m.modeBadge(m.layout.label()), raw: true, badge: true},
				pageTitleSeg{text: m.diffWhitespaceBadge(), raw: true, badge: true},
			)
			return segs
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
			case m.jumpOpen:
				if m.jumpInput == "" {
					return "line"
				}
				return "line " + m.jumpInput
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
			if m.jumpOpen {
				return m.hintGroupItems(hint("jump-type"), hint("jump-backspace"), hint("jump-apply"), hint("jump-cancel"))
			}
			if m.diffEditorOpen() {
				return m.hintGroupItems(hint("editor-save"), hint("editor-newline"), hint("editor-cancel"))
			}
			if m.diffSearching() {
				keep := hint("search-keep")
				if m.searchFallbackAvailable() {
					keep = hintWithDesc("search-keep", "whole file")
				}
				return m.hintGroupItems(hint("search-type"), hint("search-backspace"), keep, hint("search-clear"))
			}
			if m.diffOutdatedActive() {
				if m.pendingConfirm == confirmDeleteComment || m.pendingConfirm == confirmDeleteComments {
					return m.hintGroupItems(hint("confirm-delete"), hint("confirm-cancel"))
				}
				if m.hasPreAttach {
					return m.hintGroupItems(hint("outdated-attach"), hint("outdated-cancel"))
				}
				// The mouse actions have no keycap; name them in dim text
				// after the keymap hints so entering the mode explains them.
				return m.hintGroupItems(
					hint("outdated-move"),
					hint("outdated-attach"),
					hint("outdated-skip"),
					hint("outdated-prev"),
					hint("outdated-resolve"),
					hint("outdated-delete"),
					hint("outdated-cancel"),
					hintRawText(fg(m.theme.Dim, "click pre-attach · double-click attach")),
				)
			}
			bookDesc := "bookmark"
			if n := m.fileBookmarkCount(m.diffPath); n > 0 {
				bookDesc = "bookmark (" + itoa(n) + ")"
			}
			return m.hintGroupItems(
				hint("diff-move"),
				hint("diff-comment"),
				hint("diff-reply"),
				hint("diff-outdated"),
				hint("diff-layout"),
				hint("diff-whitespace"),
				hint("diff-export"),
				hint("diff-send"),
				hint("diff-reviewed"),
				hintWithDesc("diff-bookmark-state", bookDesc),
				hint("diff-help"),
			)
		},
		Tail: func(m model) string {
			stat, _ := statOf(m.diffFile, m.theme)
			statPlain := stripANSI(stat)
			var b strings.Builder
			b.Grow(64 + len(statPlain) + len(m.searchQuery))
			if statPlain != "" {
				b.WriteString(statPlain)
				b.WriteString("  ")
			}
			if counts := m.fileCommentCounts(m.diffPath); counts.Total() > 0 {
				b.WriteString(formatCommentCounts(counts))
				b.WriteString("  ")
			}
			if m.searchMode || strings.TrimSpace(m.searchQuery) != "" {
				b.WriteString(" /")
				b.WriteString(m.searchQuery)
				if strings.TrimSpace(m.searchQuery) == "" {
					// Blank input while typing (or a blank committed query):
					// no search and no counter.
					b.WriteString("  ")
				} else if len(m.searchHits) == 0 {
					// No hit: a bare 0/0 reads like a broken counter; name
					// the state in place without covering the footer hints.
					// When the head-side whole file has matches, report them
					// so Enter's fallback is discoverable.
					if m.searchFallbackAvailable() {
						b.WriteString("  no match in diff · ")
						b.WriteString(countNoun(m.fileHits, "line"))
						b.WriteString(" in file  ")
					} else {
						b.WriteString("  no match  ")
					}
				} else {
					b.WriteString("  ")
					b.WriteString(itoa(matchDisplay(m.searchHits, m.searchIdx)))
					b.WriteByte('/')
					b.WriteString(itoa(len(m.searchHits)))
					b.WriteString("  ")
				}
			}
			if m.diffHOff > 0 {
				b.WriteString("col ")
				b.WriteString(itoa(m.diffHOff))
				b.WriteString("  ")
			}
			b.WriteString(itoa(min(m.diffOff+1, len(m.diffDisplay))))
			b.WriteByte('/')
			b.WriteString(itoa(len(m.diffDisplay)))
			b.WriteByte(' ')
			return b.String()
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
			which := "base"
			if m.picker.editing == editHead {
				which = "head"
			}
			return []pageTitleSeg{{text: "refs"}, {text: which + " ref"}}
		},
		Right: func(m model) string { return m.headerChips() },
		Chips: true,
		Badge: func(m model) string {
			if m.textInputKind() == inputPickerSearch {
				return "search"
			}
			return ""
		},
		View: func(m model) string { return m.viewPicker() },
		Status: func(m model) (string, string) {
			if m.picker.commitsLoading || m.picker.loadingMore {
				return "loading commits…", m.theme.Dim
			}
			return "", ""
		},
		Quick: func(m model) []quickAction { return nil },
		Hint: func(m model) string {
			if m.textInputKind() == inputPickerSearch {
				return m.hintGroupItems(hint("search-type"), hint("search-backspace"), hint("search-keep"), hint("search-clear"))
			}
			return m.hintGroupItems(
				hint("picker-move"),
				hint("picker-column"),
				hint("picker-search"),
				hint("picker-pick"),
				hint("picker-side"),
				hint("picker-reload"),
				hint("picker-cancel"),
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

var repoPickerPage pageSpec

func init() {
	repoPickerPage = pageSpec{
		Title: segsTitle,
		TitleSegs: func(m model) []pageTitleSeg {
			total := m.repoPickerTotal()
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
				return m.hintGroupItems(hint("filter-type"), hint("filter-backspace"), hint("filter-keep"), hint("filter-clear"))
			}
			if m.rps.filtering() {
				// While a filter is kept the filtered view lays every group
				// open and fold/back are no-ops, so the folded-tree hint would
				// advertise keys that do nothing.
				return m.hintGroupItems(
					hint("repo-move"),
					hint("repo-open"),
					hintWithDesc("repo-filter", "edit filter"),
					hint("filter-clear"),
					hint("repo-quit"),
				)
			}
			return m.hintGroupItems(
				hint("repo-move"),
				hint("repo-open"),
				hint("repo-filter"),
				hint("repo-rescan"),
				hint("repo-help"),
				hint("repo-quit"),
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

var commentsPage pageSpec

func init() {
	commentsPage = pageSpec{
		Title: segsTitle,
		TitleSegs: func(m model) []pageTitleSeg {
			vis := m.commentsVisibleCached()
			visible := len(vis)
			detail := countNoun(visible, "comment")
			if m.commentFilterActive() || m.commentsStateFiltered() {
				detail += " · " + itoa(visible) + " of " + itoa(len(m.commentRowsCached()))
			}
			if m.commentsStateFiltered() {
				detail += " · " + m.commentsPage.stateFilter.label() + " only"
			}
			segs := []pageTitleSeg{{text: "comments"}, {text: detail}}
			// The status breakdown is its own segment so a narrow title sheds
			// only the breakdown instead of the whole detail segment.
			if counts, ok := m.commentsVisibleStatusCounts(vis); ok {
				segs = append(segs, pageTitleSeg{text: "open " + itoa(counts.Open) + " · outdated " + itoa(counts.Outdated) + " · resolved " + itoa(counts.Resolved)})
			}
			return segs
		},
		Right: func(m model) string { return m.headerChips() },
		Chips: true,
		View:  func(m model) string { return m.viewComments() },
		Status: func(m model) (string, string) {
			if m.listErr != "" {
				return "git failed: " + m.listErr, m.theme.Deleted
			}
			if m.reloading {
				return "reloading…", m.theme.Dim
			}
			return "", ""
		},
		Quick: func(m model) []quickAction { return nil },
		Badge: func(m model) string {
			if m.editor.open {
				return "edit"
			}
			var parts []string
			if m.commentFilterActive() {
				parts = append(parts, "filter "+m.commentsPage.filter)
			} else if m.commentsPage.filterMode {
				parts = append(parts, "filter")
			}
			if m.commentsStateFiltered() {
				parts = append(parts, "state: "+m.commentsPage.stateFilter.label())
			}
			return strings.Join(parts, " · ")
		},
		Hint: func(m model) string {
			if m.editor.open {
				return m.hintGroupItems(hint("editor-save"), hint("editor-newline"), hint("editor-cancel"))
			}
			if m.commentsPage.filterMode {
				return m.hintGroupItems(hint("filter-type"), hint("filter-backspace"), hint("filter-keep"), hint("filter-clear"))
			}
			if m.pendingConfirm == confirmDeleteComment || m.pendingConfirm == confirmDeleteComments {
				return m.hintGroupItems(hint("confirm-delete"), hint("confirm-cancel"))
			}
			return m.hintGroupItems(hint("comments-move"), hint("comments-open"), hint("comments-filter"), hint("comments-help"), commentsSortHint(m), hint("comments-reload"), hint("comments-resolve"), hint("comments-delete"), hint("comments-cancel"))
		},
		Tail: func(m model) string {
			vis := m.commentsVisibleCached()
			if len(vis) == 0 {
				return ""
			}
			vp := m.commentsViewport()
			start := vp.clamp(m.commentsPage.offset, len(vis))
			end := min(start+vp.listRows(), len(vis))
			return fmt.Sprintf(" %d/%d · rows %d-%d ", m.commentsPage.cursor+1, len(vis), start+1, end)
		},
		Keys: func(m model, k string) (tea.Model, tea.Cmd, bool) {
			nm, cmd := m.updateComments(k)
			return nm, cmd, true
		},
		Hover: func(m model, msg tea.MouseMsg) model {
			return m.hoverCommentsAt(msg)
		},
		Mouse: func(m model, msg tea.MouseMsg) (tea.Model, tea.Cmd, bool) {
			nm, cmd := m.handleCommentsMouse(msg)
			return nm, cmd, true
		},
	}
}

var claudePage pageSpec

func init() {
	claudePage = pageSpec{
		Title: segsTitle,
		TitleSegs: func(m model) []pageTitleSeg {
			visible := len(m.claudeVisibleSessions())
			detail := countNoun(visible, "session")
			if m.claudeFilterActive() {
				detail += " · " + itoa(visible) + " of " + itoa(len(m.claudePage.sessions))
			}
			return []pageTitleSeg{{text: "claude"}, {text: detail}}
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
		Badge: func(m model) string {
			if m.claudeFilterActive() {
				return "filter " + strings.TrimSpace(m.claudePage.filter)
			}
			if m.claudePage.filterMode {
				return "filter"
			}
			return ""
		},
		Hint: func(m model) string {
			if m.claudePage.filterMode {
				return m.hintGroupItems(
					hint("filter-type"),
					hint("filter-backspace"),
					hint("filter-keep"),
					hint("filter-clear"),
				)
			}
			return m.hintGroupItems(
				hint("claude-move"),
				hint("claude-filter"),
				hint("claude-send"),
				hint("claude-rescan"),
				hint("claude-help"),
				hint("claude-cancel"),
			)
		},
		Tail: func(m model) string {
			visible := m.claudeVisibleSessions()
			if len(visible) == 0 {
				return ""
			}
			vp := m.claudeViewport()
			start := vp.clamp(m.claudePage.offset, len(visible))
			end := min(start+vp.listRows(), len(visible))
			return fmt.Sprintf(" %d/%d · rows %d-%d ", m.claudePage.cursor+1, len(visible), start+1, end)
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
		m.diffFromOverview = false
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
			beforeOffset := p.coffset
			p.coffset = vp.scroll(p.coffset, len(p.commits), 3)
			// At the loaded bottom (the viewport cannot move further, or the
			// commit column fits the viewport so the offset stays 0), wheel
			// down requests the next page.
			maxTop := max(0, len(p.commits)-vp.listRows())
			if p.coffset == maxTop || (maxTop == 0 && beforeOffset == 0) {
				return m, m.commitWheelPaged()
			}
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
					// head and the branch is checked out, otherwise the
					// branch tip (its latest commit).
					chosen := p.branchDefault(idx)
					if p.editing == editBase {
						m.base = chosen
					} else {
						m.head = chosen
					}
					return m.finishPick()
				}
				return m, p.loadCommits(m)
			}
		} else {
			p.col = 1
			if idx := m.listIndexAt(msg.Y, vp, ctop, len(p.commits)); idx >= 0 {
				double := m.listClick.hit(idx*2+1, clickNow())
				p.ccursor = idx
				if double {
					chosen := p.normalizePick(p.commits[idx].ref)
					if p.editing == editBase {
						m.base = chosen
					} else {
						m.head = chosen
					}
					return m.finishPick()
				}
			}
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
		// double-click line; `i` edits an existing comment.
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
