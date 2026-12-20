package ui

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/claude"
	"github.com/lonsty/diffwalk/internal/git"
)

func TestPageSpecChromeMatchesExpected(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 120, 30

	// Tree
	m.cur = pageTree
	spec := m.pageSpec()
	if !strings.Contains(stripANSI(spec.Title(m)), "tree") ||
		!strings.Contains(stripANSI(spec.Title(m)), "files ·") {
		t.Fatalf("tree title = %q", stripANSI(spec.Title(m)))
	}
	if !strings.Contains(stripANSI(spec.Right(m)), "‹") {
		t.Fatalf("tree right = %q", stripANSI(spec.Right(m)))
	}
	if len(spec.Quick(m)) == 0 {
		t.Fatalf("tree quick actions = %d, want > 0", len(spec.Quick(m)))
	}
	if !strings.Contains(stripANSI(spec.Hint(m)), "reviewed") {
		t.Fatalf("tree hint = %q", spec.Hint(m))
	}
	if !strings.Contains(spec.Tail(m), "rows ") {
		t.Fatalf("tree tail = %q", spec.Tail(m))
	}

	// Diff
	m.cur = pageDiff
	m.diffPath = "a.txt"
	m.diffFile = nil
	spec = m.pageSpec()
	if !strings.Contains(stripANSI(spec.Title(m)), "diff") {
		t.Fatalf("diff title = %q", stripANSI(spec.Title(m)))
	}
	if len(spec.Quick(m)) != 0 {
		t.Fatalf("diff quick actions = %d, want 0", len(spec.Quick(m)))
	}
	if !strings.Contains(spec.Hint(m), "comment") {
		t.Fatalf("diff hint = %q", spec.Hint(m))
	}
	if !strings.Contains(spec.Tail(m), "/") {
		t.Fatalf("diff tail = %q", spec.Tail(m))
	}

	// Picker
	m.cur = pagePicker
	spec = m.pageSpec()
	if !strings.Contains(stripANSI(spec.Title(m)), "refs") {
		t.Fatalf("picker title = %q", stripANSI(spec.Title(m)))
	}
	if len(spec.Quick(m)) != 0 {
		t.Fatalf("picker quick actions = %d, want 0", len(spec.Quick(m)))
	}
	if !strings.Contains(stripANSI(spec.Hint(m)), "pick") || strings.TrimSpace(stripANSI(spec.Tail(m))) == "" {
		t.Fatalf("picker hint=%q tail=%q", spec.Hint(m), spec.Tail(m))
	}

	// Help overlay
	m.cur = pageTree
	m.showHelp = true
	spec = m.pageSpec()
	if !strings.Contains(stripANSI(spec.Title(m)), "help") {
		t.Fatalf("help title = %q", stripANSI(spec.Title(m)))
	}
	if len(spec.Quick(m)) != 0 || !spec.QuickOff {
		t.Fatalf("help quick actions = %d off=%v, want 0/true", len(spec.Quick(m)), spec.QuickOff)
	}

	// Repository picker
	rm, _ := repoPickerModel(t)
	rm.cur = pageRepo
	spec = rm.pageSpec()
	if !strings.Contains(stripANSI(spec.Title(rm)), "repos") {
		t.Fatalf("repo title = %q", stripANSI(spec.Title(rm)))
	}
	if len(spec.Quick(rm)) != 0 {
		t.Fatalf("repo quick actions = %d, want 0", len(spec.Quick(rm)))
	}
	if strings.Contains(stripANSI(spec.Right(rm)), "‹") {
		t.Fatalf("repo right should be scan root, not chips: %q", stripANSI(spec.Right(rm)))
	}
}

func TestTreeQuickActionsKeysAndLabels(t *testing.T) {
	m := newQuickModel(t, 6)
	actions := treeQuickActions(m)
	if len(actions) != 2 {
		t.Fatalf("tree actions = %d, want 2", len(actions))
	}
	if actions[0].Key != 1 || actions[1].Key != 2 {
		t.Fatalf("tree keys = %d %d", actions[0].Key, actions[1].Key)
	}
	if !actions[1].Editable || actions[1].Prefix != "last " || actions[1].Default != "1" {
		t.Fatalf("last action = %+v, want editable with prefix/default", actions[1])
	}
}

func TestHeaderLayoutFromSpecWithoutPageType(t *testing.T) {
	m := newQuickModel(t, 6)
	m.width, m.height = 120, 30

	// A synthetic page spec on the diff page proves the header layout and
	// action rendering come from the declaration, not from pageTree.
	ran := false
	spec := pageSpec{
		Title: func(model) string { return " synthetic" },
		Right: func(model) string { return "R" },
		Quick: func(model) []quickAction {
			return []quickAction{{
				Key:   7,
				Label: "act",
				Run: func(mm model, _ string) (tea.Model, tea.Cmd, bool) {
					ran = true
					return mm, nil, true
				},
			}}
		},
	}
	hl := m.computeHeaderFor(spec, spec.Title(m))
	if hl.shown != 1 || !strings.Contains(stripANSI(hl.quick), "⁷ act") {
		t.Fatalf("synthetic quick block: shown=%d quick=%q", hl.shown, stripANSI(hl.quick))
	}
	mm := &m
	if _, _, ok := mm.runQuickActionFor(spec, 7); !ok || !ran {
		t.Fatalf("synthetic action did not run: ok=%v ran=%v", ok, ran)
	}
}

func TestQuickActionKeysUnavailableOnPagesWithoutActions(t *testing.T) {
	m := newQuickModel(t, 6)
	m.cur = pageDiff
	m.diffLines = []string{"a"}
	m.diffPlain = []string{"a"}
	prev := m.source
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
	m = nm.(model)
	if m.source != prev || cmd != nil {
		t.Fatalf("diff digit must not run tree actions: %+v cmd=%v", m.source, cmd)
	}
	if _, ok := m.quickActionByKey(2); ok {
		t.Fatal("diff page must declare no quick actions")
	}
	// Hover/click on the header where tree would have quick buttons does
	// nothing on diff.
	if btn := m.quickButtonAt(tea.MouseMsg{X: 70, Y: 0}); btn != 0 {
		t.Fatalf("diff quickButtonAt = %d, want 0", btn)
	}
	// Sanity: tree still declares them.
	m.cur = pageTree
	if _, ok := m.quickActionByKey(2); !ok {
		t.Fatal("tree page should declare action 2")
	}
}

func TestPagespecHandlersDriveHoverAndKeys(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 20
	// Tree keys via spec
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	m = nm.(model)
	if !m.showAll {
		t.Fatal("tree key a should toggle low-attention via spec handler")
	}
	// Tree mouse via spec: click a row and check it becomes the selection. Start
	// the cursor elsewhere so a no-op click cannot pass by accident.
	if len(m.rows) == 0 {
		t.Skip("no rows")
	}
	row := len(m.rows) - 1
	if row == 0 && len(m.rows) == 1 {
		// Single row: click it after moving the cursor is not needed; still
		// verify the click maps to the list by choosing the first row with a
		// non-zero start offset below.
		row = 0
	}
	m.cursor = 0
	y := row + 3 // header=0, rule=1, root=2, first list row=3
	if row == 0 {
		// With only one row the cursor is already on it; clicking a body row
		// outside the list must not move it, and the list row click maps to 0.
		nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 5, Y: y})
		m = nm.(model)
		if m.cursor != 0 {
			t.Fatalf("tree mouse via spec selected %d, want 0", m.cursor)
		}
	} else {
		nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 5, Y: y})
		m = nm.(model)
		if m.cursor != row {
			t.Fatalf("tree mouse via spec selected %d, want %d", m.cursor, row)
		}
	}
	// Switching to diff and back keeps the right handlers.
	m.cur = pageDiff
	m.diffLines = []string{"a"}
	m.diffPlain = []string{"a"}
	m.diffDisplay = []diffDisplay{{codeIdx: 0}}
	m.diffCur = 0
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelDown, X: 5, Y: 5})
	m = nm.(model)
	if m.cur != pageDiff {
		t.Fatalf("wheel on diff changed page: %v", m.cur)
	}
}

func TestUpdateTreeStillReachableViaSpec(t *testing.T) {
	_, m := newModelRepo(t)
	m.cursor = 0
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	m = nm.(model)
	if m.cursor == 0 && len(m.rows) > 1 {
		t.Fatal("j should move tree cursor through spec keys handler")
	}
}

func TestTreeTailFitsViewport(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 10 // bodyHeight 6; tree shows root + 5 list rows
	m.showAll = true
	m.rebuild()
	for len(m.rows) < 12 {
		m.rows = append(m.rows, m.rows[0])
	}
	tail := m.pageSpec().Tail(m)
	wantRows := m.treeViewport().listRows()
	var a, b int
	if _, err := fmt.Sscanf(tail, " %d/%d · rows %d-%d ", new(int), new(int), &a, &b); err != nil {
		t.Fatalf("unexpected tail %q: %v", tail, err)
	}
	if b-a+1 != wantRows {
		t.Fatalf("tail %q shows %d rows, viewport fits %d", tail, b-a+1, wantRows)
	}
}

// TestFrameworkDrivenBySyntheticSpec checks the declaration shape the
// framework relies on: a pageSpec can supply its own status, view, right
// block, chips flag and quick actions without naming an existing page type.
// (The framework's dispatch itself is exercised by the existing per-page
// tests and TestHeaderLayoutFromSpecWithoutPageType.)
func TestFrameworkDrivenBySyntheticSpec(t *testing.T) {
	m := newQuickModel(t, 6)
	m.width, m.height = 120, 30
	ran := false
	spec := pageSpec{
		Title: func(model) string { return " syn" },
		Right: func(model) string { return "RIGHT" },
		Chips: false,
		Hint:  func(model) string { return "hint text" },
		Tail:  func(model) string { return " tail " },
		Status: func(model) (string, string) {
			return "synthetic status", "1"
		},
		View: func(model) string { return "SYNTHETIC VIEW" },
		Quick: func(model) []quickAction {
			return []quickAction{{
				Key:   7,
				Label: "act",
				Run: func(mm model, _ string) (tea.Model, tea.Cmd, bool) {
					ran = true
					return mm, nil, true
				},
			}}
		},
		Keys: func(m model, k string) (tea.Model, tea.Cmd, bool) {
			return m, nil, true
		},
	}
	if text, _ := spec.Status(m); text != "synthetic status" {
		t.Fatalf("synthetic status = %q", text)
	}
	if got := spec.View(m); got != "SYNTHETIC VIEW" {
		t.Fatalf("synthetic view = %q", got)
	}
	if spec.Chips {
		t.Fatal("synthetic Chips should be false")
	}
	mm := m
	if _, _, ok := mm.runQuickActionFor(spec, 7); !ok || !ran {
		t.Fatalf("synthetic quick action did not run: ok=%v ran=%v", ok, ran)
	}
	// Every built-in page declares a view and a status generator.
	for _, page := range []page{pageTree, pageDiff, pagePicker, pageRepo, pageClaude} {
		mm := m
		mm.cur = page
		mm.showHelp = false
		sp := mm.pageSpec()
		if sp.View == nil {
			t.Errorf("page %v declares no View", page)
		}
		if sp.Status == nil {
			t.Errorf("page %v declares no Status", page)
		}
	}
	mm.showHelp = true
	if mm.pageSpec().View == nil {
		t.Error("help overlay declares no View")
	}
}

// TestFrameworkDispatchesQuickActionBeforePageKeys checks a digit mapping to
// a declared quick action is consumed by the framework before the page Keys
// handler sees it, and a page without actions still receives the digit.
func TestFrameworkDispatchesQuickActionBeforePageKeys(t *testing.T) {
	m := newQuickModel(t, 6)
	m.width, m.height = 120, 30
	before := m.source
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'1'}})
	m = nm.(model)
	if m.source == before && cmd == nil {
		t.Fatal("framework did not dispatch quick action 1 before page keys")
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
	m = nm.(model)
	if !m.headerEditing() {
		t.Fatal("framework did not dispatch quick action 2 before page keys")
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	// On diff (no declared actions) the digit falls through to the page Keys
	// and does not touch the refs.
	m.cur = pageDiff
	m.diffLines = []string{"a"}
	m.diffPlain = []string{"a"}
	srcBefore := m.source
	nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
	m = nm.(model)
	if m.source != srcBefore || cmd != nil {
		t.Fatalf("digit on page without actions ran a quick action: %+v cmd=%v", m.source, cmd)
	}
	if _, ok := m.quickActionByKey(2); ok {
		t.Fatal("diff page must declare no quick actions")
	}
}

// TestChipsCapabilityFromSpec checks the header chips hover/click is enabled
// only when the page declaration says its right block is chips.
func TestChipsCapabilityFromSpec(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 30
	if !m.pageSpec().Chips {
		t.Fatal("tree page should declare Chips=true")
	}
	lo, _, _, _ := m.refChipZones()
	if chip := m.hoverChipAt(tea.MouseMsg{X: lo, Y: 0}); chip != 1 {
		t.Fatalf("tree chip hover = %d, want 1", chip)
	}
	// Help overlay under the tree page inherits chips from the page beneath.
	m.showHelp = true
	if !m.pageSpec().Chips {
		t.Fatal("help over tree should inherit Chips=true")
	}
	m.showHelp = false
	// Repository picker declares no chips.
	rm, _ := repoPickerModel(t)
	rm.width, rm.height = 100, 30
	if rm.pageSpec().Chips {
		t.Fatal("repo picker should declare Chips=false")
	}
	if chip := rm.hoverChipAt(tea.MouseMsg{X: 90, Y: 0}); chip != 0 {
		t.Fatalf("repo picker chip hover = %d, want 0", chip)
	}
	rm.showHelp = true
	if rm.pageSpec().Chips {
		t.Fatal("help over repo picker should inherit Chips=false")
	}
}

// TestStatusBarFromPageDeclaration verifies each page's error/loading text is
// produced by its own declaration and the framework keeps the priority order.
func TestStatusBarFromPageDeclaration(t *testing.T) {
	cases := []struct {
		name  string
		setup func(t *testing.T) model
		want  string
	}{
		{
			name: "tree reload error",
			setup: func(t *testing.T) model {
				_, m := newModelRepo(t)
				m.listErr = "boom"
				return m
			},
			want: "git failed: boom",
		},
		{
			name: "tree ignore error",
			setup: func(t *testing.T) model {
				_, m := newModelRepo(t)
				m.ignoreErr = "denied"
				return m
			},
			want: "ignore config: denied",
		},
		{
			name: "tree reloading",
			setup: func(t *testing.T) model {
				_, m := newModelRepo(t)
				m.reloading = true
				return m
			},
			want: "reloading…",
		},
		{
			name: "diff rendering",
			setup: func(t *testing.T) model {
				_, m := newModelRepo(t)
				m.cur = pageDiff
				m.diffLoading = true
				return m
			},
			want: "rendering…",
		},
		{
			name: "picker loading commits",
			setup: func(t *testing.T) model {
				_, m := newModelRepo(t)
				m.cur = pagePicker
				m.picker.commitsLoading = true
				return m
			},
			want: "loading commits…",
		},
		{
			name: "claude sending",
			setup: func(t *testing.T) model {
				_, m := newModelRepo(t)
				m.cur = pageClaude
				m.claudePage.sending = true
				return m
			},
			want: "sending…",
		},
		{
			name: "repo scan error",
			setup: func(t *testing.T) model {
				m := NewRepoPicker("/no/such/dir-for-diffwalk-test", DefaultOptions())
				m.width, m.height = 80, 20
				m.rps.err = "nope"
				return m
			},
			want: "scan failed: nope",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m := c.setup(t)
			if got, _ := m.statusBarText(); got != c.want {
				t.Fatalf("status = %q, want %q", got, c.want)
			}
		})
	}
	// Page status takes priority over a transient notice, and the notice
	// shows when the page has no status.
	_, m := newModelRepo(t)
	m.listErr = "boom"
	m.notice = "temp notice"
	if got, _ := m.statusBarText(); got != "git failed: boom" {
		t.Fatalf("status priority = %q, want page error first", got)
	}
	m.listErr = ""
	if got, _ := m.statusBarText(); got != "temp notice" {
		t.Fatalf("status with no page feedback = %q, want notice", got)
	}
}

// TestFooterPriorityUnified verifies the status bar priority order is the same
// for every page: confirmation prompt > editor discard prompt > page status >
// transient notice > page hint, and mode/context hints come from the page
// declaration as keycaps (no framework hard-coded mode branch).
func TestFooterPriorityUnified(t *testing.T) {
	m := outdatedModeModel(t, 2)
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = nm.(model)
	// Mode hint comes from the diff page declaration, not statusBarText.
	if got, _ := m.statusBarText(); got != "" {
		t.Fatalf("mode status bar should be empty (hint drives it), got %q", got)
	}
	if badge := m.pageSpec().Badge(m); !strings.Contains(badge, "outdated c1 1/2") {
		t.Fatalf("mode badge = %q, want outdated c1 1/2", badge)
	}
	hint := stripANSI(m.pageSpec().Hint(m))
	for _, want := range []string{"attach", "next", "prev", "resolve", "delete", "cancel"} {
		if !strings.Contains(hint, want) {
			t.Fatalf("mode hint missing %q: %q", want, hint)
		}
	}
	// A transient notice takes priority over the mode hint and disappears to
	// restore it.
	m.setNotice("skipped c1")
	if got, _ := m.statusBarText(); got != "skipped c1" {
		t.Fatalf("notice priority = %q", got)
	}
	// Page status (error/loading) takes priority over a notice.
	m.diffLoading = true
	if got, _ := m.statusBarText(); got != "rendering…" {
		t.Fatalf("page status priority = %q", got)
	}
	m.diffLoading = false
	// Confirmation prompt takes priority over everything.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = nm.(model)
	if got, _ := m.statusBarText(); !strings.Contains(got, "delete comment?") {
		t.Fatalf("confirm priority = %q", got)
	}
	// Footer hints for mode are keycap-styled like the idle hints.
	if !strings.Contains(m.pageSpec().Hint(m), m.theme.Dim) {
		t.Fatalf("mode hint label should use Dim style")
	}
}

// TestDiffIdleHintUsesOutdatedName verifies the idle diff hint labels m as
// outdated (not reattach).
func TestDiffIdleHintUsesOutdatedName(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width, m.height = 120, 30
	hint := stripANSI(m.pageSpec().Hint(m))
	if !strings.Contains(hint, "outdated") {
		t.Fatalf("diff idle hint should mention outdated: %q", hint)
	}
	if strings.Contains(hint, "reattach") {
		t.Fatalf("diff idle hint should not say reattach: %q", hint)
	}
}

// TestCountNounSingularAndPlural guards that titles and notices use the
// singular noun when the count is 1 and the plural otherwise.
func TestCountNounSingularAndPlural(t *testing.T) {
	if got := countNoun(1, "file"); got != "1 file" {
		t.Fatalf("countNoun(1, file) = %q", got)
	}
	if got := countNoun(0, "file"); got != "0 files" {
		t.Fatalf("countNoun(0, file) = %q", got)
	}
	if got := countNoun(3, "repo"); got != "3 repos" {
		t.Fatalf("countNoun(3, repo) = %q", got)
	}
	// Single-file tree title uses "1 file".
	m := testModel(1)
	m.width, m.height = 120, 30
	title := stripANSI(m.pageSpec().Title(m))
	if !strings.Contains(title, "1 file ·") || strings.Contains(title, "1 files") {
		t.Fatalf("single-file tree title = %q", title)
	}
	// Single repo and single session titles.
	rm := repoFilterTestModel(t)
	rm.width, rm.height = 120, 30
	rm.rps.filter = "diffwalk"
	rm.rps.refreshRows()
	if title := stripANSI(rm.pageSpec().Title(rm)); !strings.Contains(title, "1/3 repos") {
		t.Fatalf("filtered repo title (total 3) = %q", title)
	}
	rm.rps.tree = buildRepoTree([]repoEntry{{Info: git.RepoInfo{Path: "/root/only", Rel: "only", Name: "only"}}})
	annotateRepos(rm.rps.tree)
	rm.rps.filter = ""
	rm.rps.refreshRows()
	if title := stripANSI(rm.pageSpec().Title(rm)); !strings.Contains(title, "1 repo") || strings.Contains(title, "1 repos") {
		t.Fatalf("single-repo title = %q", title)
	}
	cm := claudeTestModel(t)
	cm.cur = pageClaude
	cm.claudePage.sessions = []claude.Session{{PID: 1, Name: "s"}}
	if title := stripANSI(cm.pageSpec().Title(cm)); !strings.Contains(title, "1 session") || strings.Contains(title, "1 sessions") {
		t.Fatalf("single-session title = %q", title)
	}
}
