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
		t.Fatalf("hoverChip = %d, want 1 (source chip)", m.hoverChip)
	}
	if !strings.Contains(m.View(), "\x1b[48;5;"+m.theme.HoverBg+"m") {
		t.Fatalf("hovered chip should use HoverBg")
	}
	// Hovering the target chip switches the hover target.
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionMotion, Button: tea.MouseButtonNone, X: dlo, Y: 0})
	m = nm.(model)
	if m.hoverChip != 2 {
		t.Fatalf("hoverChip = %d, want 2 (target chip)", m.hoverChip)
	}
	// A click still opens the picker for the chip under the pointer.
	nm, cmd := m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: dlo, Y: 0})
	m = runCmd(nm.(model), cmd)
	if m.cur != pagePicker || m.picker.editing != targetHead {
		t.Fatalf("click target chip: cur=%v editing=%v", m.cur, m.picker.editing)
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
	args := deltaArgs(120, "dark")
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
	if light := deltaArgs(120, "light"); !has(light, "--light") || has(light, "--dark") {
		t.Fatalf("light theme should pass --light only: %v", light)
	}
	wide := deltaArgs(200, "dark")
	if !has(wide, "--side-by-side") {
		t.Fatalf("wide diff should use side-by-side: %v", wide)
	}
	if has(wide, "--side-by-side=hunk") {
		t.Fatalf("wide diff should use full side-by-side, not per-hunk: %v", wide)
	}
	// Tabs expand to four spaces in every layout/theme so indented code
	// does not inherit delta's eight-space default.
	for _, list := range [][]string{args, deltaArgs(120, "light"), wide} {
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
