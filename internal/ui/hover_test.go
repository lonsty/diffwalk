package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/git"
)

func TestThemeHoverDistinctFromSelection(t *testing.T) {
	for name, th := range themes {
		if th.HoverBg == "" || th.SelBg == "" {
			t.Errorf("%s: HoverBg/SelBg must be set", name)
		}
		if th.HoverBg == th.SelBg {
			t.Errorf("%s: HoverBg and SelBg are identical (%s)", name, th.SelBg)
		}
	}
}

func TestTreeHoverHighlightsAndClears(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 80, 20
	// Hover the second file row: 0-based screen Y = 4 (title, rule, root,
	// first row, second row). The cursor stays on the first row.
	m.cursor = 0
	nm, _ := m.Update(tea.MouseMsg{Action: tea.MouseActionMotion, Button: tea.MouseButtonNone, X: 5, Y: 4})
	m = nm.(model)
	if m.hoverRow != 2 {
		t.Fatalf("hoverRow = %d, want 2", m.hoverRow)
	}
	out := m.View()
	if !strings.Contains(out, "\x1b[48;5;"+m.theme.HoverBg+"m") {
		t.Fatalf("hovered row should use HoverBg:\n%q", out)
	}
	// Selected row still uses the deeper background.
	if !strings.Contains(m.View(), "\x1b[48;5;"+m.theme.SelBg+"m") {
		t.Fatalf("selected row should use SelBg")
	}
	// Moving off the list clears hover.
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionMotion, Button: tea.MouseButtonNone, X: 5, Y: 0})
	m = nm.(model)
	if m.hoverRow != 0 {
		t.Fatalf("hover over title should clear row hover, got %d", m.hoverRow)
	}
	// Hover again then a key clears it.
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionMotion, Button: tea.MouseButtonNone, X: 5, Y: 4})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	m = nm.(model)
	if m.hoverRow != 0 {
		t.Fatalf("keypress should clear hover, got %d", m.hoverRow)
	}
}

func TestTreeHoverKeepsRowWidthStable(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 80, 20
	plainRows := strings.Split(stripANSI(m.View()), "\n")
	nm, _ := m.Update(tea.MouseMsg{Action: tea.MouseActionMotion, Button: tea.MouseButtonNone, X: 5, Y: 4})
	m = nm.(model)
	hoverRows := strings.Split(stripANSI(m.View()), "\n")
	for i := range plainRows {
		if len(plainRows[i]) != len(hoverRows[i]) {
			t.Fatalf("row %d width changed under hover: %d vs %d", i, len(plainRows[i]), len(hoverRows[i]))
		}
	}
}

func TestRefChipHoverLightHighlight(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 30
	lo, _, dlo, _ := m.refChipZones()
	nm, _ := m.Update(tea.MouseMsg{Action: tea.MouseActionMotion, Button: tea.MouseButtonNone, X: lo, Y: 0})
	m = nm.(model)
	if m.hoverChip != 1 {
		t.Fatalf("hoverChip = %d, want 1 (base chip)", m.hoverChip)
	}
	if !strings.Contains(m.View(), "\x1b[48;5;"+m.theme.HoverBg+"m") {
		t.Fatalf("hovered chip should use HoverBg")
	}
	// Hovering the head chip switches the hover target.
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionMotion, Button: tea.MouseButtonNone, X: dlo, Y: 0})
	m = nm.(model)
	if m.hoverChip != 2 {
		t.Fatalf("hoverChip = %d, want 2 (head chip)", m.hoverChip)
	}
	// A click still opens the picker for the chip under the pointer.
	nm, cmd := m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: dlo, Y: 0})
	m = runCmd(nm.(model), cmd)
	if m.cur != pagePicker || m.picker.editing != editHead {
		t.Fatalf("click head chip: cur=%v editing=%v", m.cur, m.picker.editing)
	}
}

func TestRepoPickerHoverUsesHoverBg(t *testing.T) {
	m, _ := repoPickerModel(t)
	m.width, m.height = 100, 20
	// body rows start at Y=2 (title, rule); hover row 2 so it is not the
	// selected row.
	nm, _ := m.Update(tea.MouseMsg{Action: tea.MouseActionMotion, Button: tea.MouseButtonNone, X: 5, Y: 3})
	m = nm.(model)
	if m.hoverRow != 2 {
		t.Fatalf("repo picker hoverRow = %d, want 2", m.hoverRow)
	}
	if !strings.Contains(m.View(), "\x1b[48;5;"+m.theme.HoverBg+"m") {
		t.Fatalf("hovered repo row should use HoverBg")
	}
}

func TestPickerHoverPerColumn(t *testing.T) {
	m := openPickerModel(t)
	m.picker.commits = append(m.picker.commits, m.picker.commits[0])
	leftW, _ := m.pickerColumns()
	// Body: title(0), rule(1), column header(2), first data row(3).
	nm, _ := m.Update(tea.MouseMsg{Action: tea.MouseActionMotion, Button: tea.MouseButtonNone, X: 2, Y: 3})
	m = nm.(model)
	if m.hoverRow != 1 || m.hoverCol != 0 {
		t.Fatalf("hover over branch column: row=%d col=%d, want 1/0", m.hoverRow, m.hoverCol)
	}
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionMotion, Button: tea.MouseButtonNone, X: leftW + 4, Y: 4})
	m = nm.(model)
	if m.hoverRow != 2 || m.hoverCol != 1 {
		t.Fatalf("hover over commit column: row=%d col=%d, want 2/1", m.hoverRow, m.hoverCol)
	}
	// The hovered commit row gets HoverBg, and the gutter separator is not a row.
	if !strings.Contains(m.View(), "\x1b[48;5;"+m.theme.HoverBg+"m") {
		t.Fatalf("hovered picker row should use HoverBg")
	}
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionMotion, Button: tea.MouseButtonNone, X: leftW + 1, Y: 3})
	m = nm.(model)
	if m.hoverRow != 0 {
		t.Fatalf("hover over the column separator should clear row hover, got %d", m.hoverRow)
	}
}

func TestRepoLeafUsesRepoIcon(t *testing.T) {
	dir := t.TempDir()
	m := NewRepoPicker(dir, DefaultOptions())
	m.width, m.height = 100, 20
	entries := []repoEntry{
		{Info: git.RepoInfo{Path: "/root/go/repo", Rel: "go/repo", Name: "repo"}, Status: git.RepoStatus{Branch: "master"}},
		{Info: git.RepoInfo{Path: "/root/go/main.go", Rel: "go/main.go", Name: "main.go"}, Status: git.RepoStatus{Branch: "master"}},
	}
	m.rps.tree = buildRepoTree(entries)
	m.rps.refreshRows()
	for _, r := range m.rps.rows {
		if r.Node.IsDir || r.Node.Entry == nil {
			continue
		}
		line := stripANSI(m.renderRepoRow(r, false, false, 60))
		if !strings.Contains(line, iconRepo) {
			t.Fatalf("repo row should use the repository icon:\n%q", line)
		}
		if strings.Contains(line, iconDefault) {
			t.Fatalf("repo row must not fall back to the generic file icon:\n%q", line)
		}
		// Even a repo whose directory name has an extension uses repoIcon.
		if r.Node.Name == "main.go" && strings.Contains(line, iconByExt[".go"]) {
			t.Fatalf("repo named like a source file must still use the repo icon:\n%q", line)
		}
	}

	// With icons off there is no PUA glyph and the width stays aligned.
	m.opts.Icons = false
	widths := map[int]bool{}
	for _, r := range m.rps.rows {
		line := m.renderRepoRow(r, false, false, 60)
		widths[widthOf(stripANSI(line))] = true
		for _, ru := range stripANSI(line) {
			if ru >= 0xE000 && ru <= 0xF8FF {
				t.Fatalf("icons off still emitted a PUA glyph in %q", stripANSI(line))
			}
		}
	}
	if len(widths) != 1 {
		t.Fatalf("rows with icons off have differing widths: %v", widths)
	}
}

func TestDeltaArgsKeepTrueColourAndLayout(t *testing.T) {
	args := deltaArgs(120, "dark", layoutAuto)
	has := func(list []string, want string) bool {
		for _, a := range list {
			if a == want {
				return true
			}
		}
		return false
	}
	for _, a := range args {
		if a == "--true-color=never" || a == "--true-color=false" {
			t.Fatalf("delta args %v must keep true-colour output", args)
		}
		if strings.HasPrefix(a, "--side-by-side") {
			t.Fatalf("narrow diff should stay unified: %v", args)
		}
	}
	if !has(args, "--no-gitconfig") {
		t.Fatalf("delta args must isolate the user's delta gitconfig: %v", args)
	}
	if !has(args, "--dark") || has(args, "--light") {
		t.Fatalf("dark theme should pass --dark only: %v", args)
	}
	if light := deltaArgs(120, "light", layoutAuto); !has(light, "--light") || has(light, "--dark") {
		t.Fatalf("light theme should pass --light only: %v", light)
	}
	wide := deltaArgs(200, "dark", layoutAuto)
	if !has(wide, "--side-by-side") {
		t.Fatalf("wide diff should use side-by-side: %v", wide)
	}
	if has(wide, "--side-by-side=hunk") {
		t.Fatalf("wide diff should use full side-by-side, not per-hunk: %v", wide)
	}
	// Tabs expand to four spaces in every layout/theme so indented code
	// does not inherit delta's eight-space default.
	for _, list := range [][]string{args, deltaArgs(120, "light", layoutAuto), wide} {
		found := false
		for i := 0; i+1 < len(list); i++ {
			if list[i] == "--tabs" && list[i+1] == "4" {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("delta args must expand tabs to 4 spaces: %v", list)
		}
	}
}

func TestTrimWidthDoesNotPad(t *testing.T) {
	if got := trimWidth("short", 40); got != "short" {
		t.Fatalf("trimWidth added padding: %q", got)
	}
	if got := trimWidth(strings.Repeat("中", 30), 20); vw(got) > 20 {
		t.Fatalf("trimWidth(%q) width = %d, want <= 20", got, vw(got))
	}
}

// TestRefChipHoverFooterShowsScope guards the fixed hover slot layout in the
// footer middle segment: role, value, state, click hint and full scope key,
// with confirmations/notices winning while active and the scope key clipped
// from the right on narrow terminals.
func TestRefChipHoverFooterShowsScope(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 140, 30
	m.headInfo = git.HeadInfo{Branch: "feature/x", Hash: "1c13fce123", Short: "1c13fce"}
	m.base = git.Ref{Branch: "origin/master", Short: "8729f0f"}
	m.head = git.Ref{}
	m.rangeScope = "origin/master...feature/x"
	m.width, m.height = 140, 30
	scope := "origin/master...feature/x"
	lo, _, dlo, _ := m.refChipZones()

	nm, _ := m.Update(tea.MouseMsg{Action: tea.MouseActionMotion, Button: tea.MouseButtonNone, X: lo, Y: 0})
	m = nm.(model)
	wantBase := "base origin/master · branch tip · click to open picker · scope " + scope
	if got := footerText(m); !strings.Contains(got, wantBase) {
		t.Fatalf("base hover footer = %q, want %q", got, wantBase)
	}
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionMotion, Button: tea.MouseButtonNone, X: dlo, Y: 0})
	m = nm.(model)
	wantHead := "head feature/x · working tree · click to open picker · scope " + scope
	if got := footerText(m); !strings.Contains(got, wantHead) {
		t.Fatalf("head hover footer = %q, want %q", got, wantHead)
	}
	// A transient notice wins over hover, and hover text returns afterwards.
	m.setNotice("saved")
	if got := footerText(m); !strings.Contains(got, "saved") || strings.Contains(got, "click to open picker") {
		t.Fatalf("notice should win over hover: %q", got)
	}
	m.notice = ""
	if got := footerText(m); !strings.Contains(got, wantHead) {
		t.Fatalf("hover footer should return after notice: %q", got)
	}
	// Narrow terminal clips the scope key from the right, never the role.
	m.width = 40
	_, _, narrowHead, _ := m.refChipZones()
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionMotion, Button: tea.MouseButtonNone, X: narrowHead, Y: 0})
	m = nm.(model)
	if m.hoverChip != 2 {
		t.Fatalf("narrow hover failed, hoverChip=%d at x=%d", m.hoverChip, narrowHead)
	}
	got := footerText(m)
	if !strings.HasPrefix(strings.TrimSpace(got), "head feature/x") {
		t.Fatalf("narrow footer lost the role prefix: %q", got)
	}
	if strings.Contains(got, "scope ") {
		t.Fatalf("narrow footer should clip the scope tail: %q", got)
	}
	// Moving the pointer off clears the hover text.
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionMotion, Button: tea.MouseButtonNone, X: 0, Y: 5})
	m = nm.(model)
	if strings.Contains(footerText(m), "click to open picker") {
		t.Fatalf("stale hover footer after mouse leave: %q", footerText(m))
	}
}

// TestRefChipHoverPinnedAndRangeStates guards the status vocabulary for pinned
// MR view suffixes and range commit endpoints.
func TestRefChipHoverPinnedAndRangeStates(t *testing.T) {
	m := testModel(0)
	m.width = 140
	m.repo = &git.Repository{Dir: t.TempDir()}
	m.headInfo = git.HeadInfo{Branch: "feature/x", Hash: "1c13fce123", Short: "1c13fce"}
	m.base = git.Ref{Branch: "origin/master", Commit: "5b914ab", Short: "5b914ab", Behind: 1}
	m.head = git.Ref{Branch: "feature/x"}
	if got := m.chipHoverText(1); !strings.Contains(got, "base origin/master@5b914ab · pinned 1 behind tip") || !strings.HasSuffix(got, "scope origin/master...feature/x") {
		t.Fatalf("pinned MR base hover = %q", got)
	}
	m.base = git.Ref{Branch: "origin/master"}
	m.head = git.Ref{Branch: "feature/x", Commit: "d02eb61", Short: "d02eb61", Behind: 2}
	if got := m.chipHoverText(2); !strings.Contains(got, "head feature/x@d02eb61 · pinned 2 behind tip") {
		t.Fatalf("pinned MR head hover = %q", got)
	}
	// Range same-branch pinned endpoint.
	m.base = git.Ref{Branch: "feature/x", Commit: "d02eb61", Short: "d02eb61", Behind: 2}
	m.head = git.Ref{Branch: "feature/x"}
	if got := m.chipHoverText(1); !strings.Contains(got, "base feature/x@d02eb61 · commit 2 behind tip") {
		t.Fatalf("range pinned base hover = %q", got)
	}
	// Pure commit endpoint has no branch name in the scope key.
	m.base = git.Ref{Commit: "abc1234def", Short: "abc1234"}
	m.head = git.Ref{Commit: "def5678abc", Short: "def5678"}
	if got := m.chipHoverText(1); !strings.Contains(got, "base abc1234 · commit") || !strings.HasSuffix(got, "scope abc1234def..def5678abc") {
		t.Fatalf("pure commit range hover = %q", got)
	}
}

// footerText returns the rendered bottom status line with ANSI stripped.
func footerText(m model) string {
	lines := strings.Split(stripANSI(m.View()), "\n")
	if len(lines) == 0 {
		return ""
	}
	return lines[len(lines)-1]
}

// TestRefChipHoverYieldsToPageStatus guards that a page-level error or loading
// status takes the footer middle segment ahead of chip hover text.
func TestRefChipHoverYieldsToPageStatus(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 140, 30
	m.rangeScope = "master...feature/x"
	m.headInfo = git.HeadInfo{Branch: "feature/x", Hash: "1c13fce123", Short: "1c13fce"}
	m.base = git.Ref{Branch: "master"}
	m.head = git.Ref{}
	lo, _, _, _ := m.refChipZones()
	nm, _ := m.Update(tea.MouseMsg{Action: tea.MouseActionMotion, Button: tea.MouseButtonNone, X: lo, Y: 0})
	m = nm.(model)
	if !strings.Contains(footerText(m), "click to open picker") {
		t.Fatalf("baseline hover text missing: %q", footerText(m))
	}
	m.listErr = "git diff failed"
	if got := footerText(m); !strings.Contains(got, "git diff failed") || strings.Contains(got, "click to open picker") {
		t.Fatalf("page error should win over hover: %q", got)
	}
	m.listErr = ""
	m.reloading = true
	if got := footerText(m); !strings.Contains(got, "loading") {
		t.Fatalf("loading status should win over hover: %q", got)
	}
}

// TestRefChipClickWholeSpan guards that the whole base and head spans (keycap,
// chip body, MR view suffix, WT suffix) open the matching picker, including
// clicks on the view suffix outside ‹› and on the WT glyph.
func TestRefChipClickWholeSpan(t *testing.T) {
	cases := []struct {
		name     string
		base     git.Ref
		head     git.Ref
		edit     pickTarget
		wantBase string
		wantHead string
	}{
		{"MR view suffix and WT", git.Ref{Branch: "origin/master", Commit: "5b914ab", Short: "5b914ab", Behind: 1}, git.Ref{}, editBase, "b ‹origin/master› @5b914ab⇣1", " ... h ‹feature/x› wt"},
		{"range endpoints", git.Ref{Branch: "feature/x", Commit: "f1a2b3c", Short: "f1a2b3c", Behind: 1}, git.Ref{}, editHead, "b ‹feature/x@f1a2b3c⇣1›", " .. h ‹feature/x› wt"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, m := newModelRepo(t)
			m.width, m.height = 120, 30
			m.opts.Icons = false
			m.headInfo = git.HeadInfo{Branch: "feature/x", Hash: "1c13fce123", Short: "1c13fce"}
			m.base, m.head = c.base, c.head
			lo, hi, dlo, dhi := m.refChipZones()
			header := stripANSI(strings.Split(m.View(), "\n")[0])
			if !strings.Contains(header, c.wantBase) || !strings.Contains(header, c.wantHead) {
				t.Fatalf("header = %q, want %q ... %q", header, c.wantBase, c.wantHead)
			}
			// Every cell of each zone maps to its side's hover target.
			for x := lo; x < hi; x++ {
				if got := m.hoverChipAt(tea.MouseMsg{X: x, Y: 0}); got != 1 {
					t.Fatalf("base span x=%d (%d..%d) hover = %d, want 1", x, lo, hi, got)
				}
			}
			for x := dlo; x < dhi; x++ {
				if got := m.hoverChipAt(tea.MouseMsg{X: x, Y: 0}); got != 2 {
					t.Fatalf("head span x=%d (%d..%d) hover = %d, want 2", x, dlo, dhi, got)
				}
			}
			// Clicking the last cell (view suffix / WT glyph) opens the picker.
			x, want := lo, editBase
			if c.edit == editHead {
				x, want = dhi-1, editHead
			}
			nm, cmd := m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: x, Y: 0})
			mm := runCmd(nm.(model), cmd)
			if mm.cur != pagePicker || mm.picker.editing != want {
				t.Fatalf("click x=%d: cur=%v editing=%v, want picker %v", x, mm.cur, mm.picker.editing, want)
			}
		})
	}
}

// TestRefChipNarrowFallbackKeepsWT guards the narrow-width order: drop the MR
// view suffix first, then shorten branch names, keeping the WT glyph.
func TestRefChipNarrowFallbackKeepsWT(t *testing.T) {
	_, m := newModelRepo(t)
	m.headInfo = git.HeadInfo{Branch: "very-long-feature-branch-name", Hash: "1c13fce123", Short: "1c13fce"}
	m.base = git.Ref{Branch: "origin/main", Commit: "5b914ab", Short: "5b914ab", Behind: 1}
	m.head = git.Ref{}
	m.opts.Icons = false
	// Full width: view suffix and WT both render.
	m.width = 160
	full := stripANSI(m.headerChips())
	if !strings.Contains(full, "@5b914ab⇣1") || !strings.Contains(full, "wt") {
		t.Fatalf("full chips = %q, want view suffix and wt", full)
	}
	// Slightly narrower: view suffix drops before any branch shortening.
	m.width = vw(full)
	mid := stripANSI(m.headerChips())
	if strings.Contains(mid, "@5b914ab⇣1") {
		t.Fatalf("view suffix should drop first: %q", mid)
	}
	if !strings.Contains(mid, "very-long-feature-branch-name") || !strings.HasSuffix(mid, "wt") {
		t.Fatalf("names and WT should survive after dropping view: %q", mid)
	}
	// Very narrow: branch names shrink with an ellipsis, WT stays.
	for w := 50; w >= 24; w-- {
		m.width = w
		chips := stripANSI(m.headerChips())
		if !strings.HasSuffix(chips, "wt") {
			t.Fatalf("width %d lost the WT suffix: %q", w, chips)
		}
		if strings.Contains(chips, "…") {
			// Ellipsis only appears once the full names no longer fit.
			if vw(chips) == 0 || vw(chips) > m.width-1 {
				t.Fatalf("width %d chips overflow: %q (%d)", w, chips, vw(chips))
			}
		}
	}
	// The rendered header never overflows any width.
	for w := 80; w >= 16; w-- {
		m.width, m.height = w, 20
		hdr := strings.Split(m.View(), "\n")[0]
		if vw(hdr) > w {
			t.Fatalf("width %d header overflows: %d > %d: %q", w, vw(hdr), w, stripANSI(hdr))
		}
	}
}

// TestRenderAndHoverChipSpawnNoGit guards that rendering the header and moving
// the pointer across the chips never starts git subprocesses, including for a
// range comparison whose base is a branch name.
func TestRenderAndHoverChipSpawnNoGit(t *testing.T) {
	repo, m := newModelRepo(t)
	m.width, m.height = 120, 30
	m.base = git.Ref{Branch: "master"}
	m.head = git.Ref{Branch: "master"}
	if err := m.Reload(); err != nil {
		t.Fatal(err)
	}
	m.width, m.height = 120, 30
	var calls int
	// Reload/refreshQuickPicks already populated headInfo; rendering from here on
	// must stay git-free even when a range base is a branch tip name.
	repo.OnCommand = func(args []string) { calls++; t.Logf("git %v", args) }
	_ = m.View()
	lo, _, _, dhi := m.refChipZones()
	for x := lo; x <= dhi; x++ {
		nm, _ := m.Update(tea.MouseMsg{Action: tea.MouseActionMotion, Button: tea.MouseButtonNone, X: x, Y: 0})
		mm := nm.(model)
		_ = mm.View()
	}
	repo.OnCommand = nil
	if calls != 0 {
		t.Fatalf("render and chip hover started %d git processes, want 0", calls)
	}
}

// TestChipHoverFooterUsesLoadedScopeUntilReload guards that the hover footer
// and export header stay consistent with the comments loaded for the current
// change list during a pending async reload, instead of mixing the new live
// identity with the old comments.
func TestChipHoverFooterUsesLoadedScopeUntilReload(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 140, 30
	m.rangeScope = "master...feature/x"
	m.headInfo = git.HeadInfo{Branch: "feature/x", Hash: "1c13fce123", Short: "1c13fce"}
	m.base = git.Ref{Branch: "master"}
	m.head = git.Ref{}
	if got := m.chipHoverText(1); !strings.HasSuffix(got, "scope master...feature/x") {
		t.Fatalf("loaded hover scope = %q", got)
	}
	// Switching compare mode before the reload lands changes the live key; the
	// footer still describes the loaded comments until the new result arrives.
	m.compare = git.CompareThreeDot
	if got := m.chipHoverText(1); !strings.HasSuffix(got, "scope master...feature/x") {
		t.Fatalf("pending-reload hover scope = %q, want loaded scope", got)
	}
	m.rangeScope = "3dot:master...feature/x"
	if got := m.chipHoverText(1); !strings.HasSuffix(got, "scope 3dot:master...feature/x") {
		t.Fatalf("post-reload hover scope = %q", got)
	}
}
