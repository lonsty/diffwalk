package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/git"
)

// clickScreenRow dispatches a click on a 0-based screen row (bubbletea
// MouseMsg.Y) and returns the resulting model.
func clickScreenRow(m model, y int) model {
	nm, _ := m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 5, Y: y})
	return nm.(model)
}

func TestViewportTreeClickMatchesDrawnRow(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 80, 14
	// Click every body row of the tree and check the selection lands on the
	// row that was rendered there, both at the top and after scrolling.
	for _, scroll := range []int{0, 3} {
		for i := 0; i < scroll; i++ {
			nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyDown})
			m = nm.(model)
		}
		vp := m.treeViewport()
		top := vp.top(m.offset, m.cursor, len(m.rows))
		for screenY := 0; screenY < m.height; screenY++ {
			if screenY == 0 {
				continue // header row: quick buttons and ref chips, not list rows
			}
			before := m
			after := clickScreenRow(before, screenY)
			want := before.listIndexAt(screenY, vp, top, len(before.rows))
			if want < 0 {
				if after.cursor != before.cursor {
					t.Fatalf("click outside list (y=%d) moved cursor %d -> %d", screenY, before.cursor, after.cursor)
				}
				continue
			}
			if after.cursor != want {
				t.Fatalf("scroll=%d y=%d selected row %d, want %d", scroll, screenY, after.cursor, want)
			}
		}
	}
}

// TestChipZonesMatchRenderedColumns guards that the ref-chip click zones are
// the exact 0-based columns the chips occupy in the rendered title bar.
func TestChipZonesMatchRenderedColumns(t *testing.T) {
	for _, compare := range []git.CompareMode{git.CompareTwoDot, git.CompareThreeDot} {
		m := testModel(0)
		m.compare = compare
		m.width = 100
		m.base = git.Ref{Branch: "origin/master", Short: "8729f0f"}
		m.head = git.Ref{Branch: "add-repo-picker", Short: "294a197"}
		header := strings.Split(stripANSI(m.View()), "\n")[0]
		sep := " .. "
		if compare == git.CompareThreeDot {
			sep = " ... "
		}
		if !strings.Contains(header, "b ‹origin/master›"+sep+"h ‹add-repo-picker›") {
			t.Fatalf("compare %v: header missing range separator %q: %q", compare, sep, header)
		}
		runes := []rune(header)
		var opens, closes []int
		for i, r := range runes {
			switch r {
			case '‹':
				opens = append(opens, i)
			case '›':
				closes = append(closes, i)
			}
		}
		// The title prefix uses › as separators; only the last two › belong to chips.
		if len(opens) != 2 || len(closes) < 2 {
			t.Fatalf("compare %v: expected 2 chips, found opens=%v closes=%v", compare, opens, closes)
		}
		closes = closes[len(closes)-2:]
		lo, hi, dlo, dhi := m.refChipZones()
		// Each zone covers the shortcut keycap ("b " / "h ") plus the chip.
		if lo != opens[0]-2 || hi != closes[0]+1 {
			t.Errorf("compare %v: base zone [%d,%d), rendered keycap+chip [%d,%d]", compare, lo, hi, opens[0]-2, closes[0]+1)
		}
		if dlo != opens[1]-2 || dhi != closes[1]+1 {
			t.Errorf("compare %v: head zone [%d,%d), rendered keycap+chip [%d,%d]", compare, dlo, dhi, opens[1]-2, closes[1]+1)
		}
		slo, shi := m.refChipSepZone()
		sepStart := closes[0] + 2
		sepEnd := sepStart + vw(strings.TrimSpace(sep))
		if slo != sepStart || shi != sepEnd || string(runes[slo:shi]) != strings.TrimSpace(sep) {
			t.Errorf("compare %v: sep zone [%d,%d) rendered %q, want [%d,%d) %q", compare, slo, shi, string(runes[slo:shi]), sepStart, sepEnd, strings.TrimSpace(sep))
		}
		// The spaces flanking the dots are outside the separator zone.
		if slo < 1 || shi >= len(runes) || runes[slo-1] != ' ' || runes[shi] != ' ' {
			t.Errorf("compare %v: separator zone must exclude the surrounding spaces: %q", compare, string(runes[slo:shi]))
		}
	}
}

// TestRenderedSelectedMatchesClick guards the invariant that has regressed
// before: clicking the row drawn with the selection highlight must keep (or
// move to) that same row.
func TestRenderedSelectedMatchesClick(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 80, 14
	for i := 0; i < 3; i++ {
		nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyDown})
		m = nm.(model)
	}
	// The first tree row is screen line 3 (title, rule, root).
	selY := -1
	for i, ln := range strings.Split(m.View(), "\n") {
		if i >= 3 && strings.Contains(ln, "\x1b[48;5;") {
			selY = i
			break
		}
	}
	if selY < 0 {
		t.Fatal("no selected row rendered")
	}
	if after := clickScreenRow(m, selY); after.cursor != m.cursor {
		t.Fatalf("click on rendered selected row %d selected %d instead of %d", selY, after.cursor, m.cursor)
	}
}

func TestViewportRepoPickerClickMatchesDrawnRow(t *testing.T) {
	m, _ := repoPickerModel(t)
	m.width, m.height = 100, 14
	m.rps.rows = nil
	m.rps.tree = buildRepoTree(make([]repoEntry, 0))
	m.rps.refreshRows()
	// Re-scan to get real rows.
	m = runCmd(m, scanRepos(m.startDir, m.rps.gen))
	// Scroll partway down so the offset path is exercised too.
	for i := 0; i < 3; i++ {
		nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
		m = nm.(model)
	}
	vp := m.repoViewport()
	top := vp.top(m.rps.offset, m.rps.cursor, len(m.rps.rows))
	for screenY := 0; screenY < m.height; screenY++ {
		before := m
		after := clickScreenRow(before, screenY)
		want := before.listIndexAt(screenY, vp, top, len(before.rps.rows))
		if want < 0 {
			continue
		}
		if after.rps.cursor != want {
			t.Fatalf("y=%d selected row %d, want %d", screenY, after.rps.cursor, want)
		}
	}
}

func TestViewportPickerClickMatchesDrawnRow(t *testing.T) {
	repo, m := newModelRepo(t)
	_ = repo
	nm, cmd := m.openPicker(editBase)
	m = nm.(model)
	m = runCmd(m, cmd)
	m.width, m.height = 100, 12
	m.picker.branches = append(m.picker.branches,
		refItem{kind: refBranch, ref: git.Ref{Branch: "bbb"}},
		refItem{kind: refBranch, ref: git.Ref{Branch: "ccc"}},
		refItem{kind: refBranch, ref: git.Ref{Branch: "ddd"}},
	)
	nm2, _ := m.Update(tea.WindowSizeMsg{Width: m.width, Height: m.height})
	m = nm2.(model)
	// Scrolling down past the viewport height must keep click mapping aligned.
	for i := 0; i < 20; i++ {
		nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
		m = nm.(model)
	}
	vp := m.pickerViewport()
	top := vp.top(m.picker.boffset, m.picker.bcursor, len(m.picker.visibleBranches()))
	// First data row is below the 1-line column header: screen row 3.
	for screenY := 3; screenY < m.height-2; screenY++ {
		before := m
		after := clickScreenRow(before, screenY)
		want := before.listIndexAt(screenY, vp, top, len(before.picker.visibleBranches()))
		if want < 0 {
			continue
		}
		if after.picker.bcursor != want {
			t.Fatalf("y=%d selected %d, want %d", screenY, after.picker.bcursor, want)
		}
	}
}
