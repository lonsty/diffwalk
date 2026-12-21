package ui

import (
	"errors"
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/claude"
	"github.com/lonsty/diffwalk/internal/git"
)

// bodyRows returns the page body rows with ANSI stripped and trailing blanks
// trimmed.
func bodyRows(m model) []string {
	lines := strings.Split(stripANSI(m.View()), "\n")
	if len(lines) < 2+m.bodyHeight() {
		return nil
	}
	body := make([]string, 0, m.bodyHeight())
	for _, ln := range lines[2 : 2+m.bodyHeight()] {
		body = append(body, strings.TrimRight(ln, " "))
	}
	return body
}

// findCenteredLine returns the index of the body row containing want and
// asserts the row is horizontally centred (margins differ by at most one).
func findCenteredLine(t *testing.T, m model, body []string, want string) int {
	t.Helper()
	idx := -1
	for i, ln := range body {
		if strings.Contains(ln, want) {
			idx = i
			break
		}
	}
	if idx < 0 {
		t.Fatalf("empty state %q missing from body:\n%s", want, strings.Join(body, "\n"))
	}
	ln := body[idx]
	left := len(ln) - len(strings.TrimLeft(ln, " "))
	right := m.width - vw(ln)
	if d := left - right; d < -1 || d > 1 {
		t.Fatalf("empty state %q not horizontally centred: left pad %d, right pad %d: %q", want, left, right, ln)
	}
	if vw(ln) > m.width {
		t.Fatalf("empty state row overflows width %d: %q", m.width, ln)
	}
	return idx
}

// assertVerticallyCentered checks that a block occupying [top, top+height)
// within bodyH rows leaves equally many blank rows above and below (off by
// at most one).
func assertVerticallyCentered(t *testing.T, top, height, bodyH int, label string) {
	t.Helper()
	above, below := top, bodyH-top-height
	if d := above - below; d < -1 || d > 1 {
		t.Fatalf("%s not vertically centred: %d rows above, %d below (body %d)", label, above, below, bodyH)
	}
}

// nonBlankSpan returns the first and last non-empty row indices in body.
func nonBlankSpan(body []string) (first, last int) {
	first, last = -1, -1
	for i, ln := range body {
		if strings.TrimSpace(ln) == "" {
			continue
		}
		if first < 0 {
			first = i
		}
		last = i
	}
	return first, last
}

// TestEmptyStatesCenteredAcrossPages guards that every page's empty state is
// centred horizontally and vertically in its region at narrow and wide widths.
func TestEmptyStatesCenteredAcrossPages(t *testing.T) {
	widths := []int{20, 40, 100}
	for _, w := range widths {
		t.Run("repo-empty", func(t *testing.T) {
			m := NewRepoPicker(t.TempDir(), DefaultOptions())
			m.width, m.height = w, 20
			m = runCmd(m, m.Init())
			body := bodyRows(m)
			idx := findCenteredLine(t, m, body, "no repositories")
			assertVerticallyCentered(t, idx, 3, m.bodyHeight(), "repo empty state")
		})
		t.Run("repo-filter-no-match", func(t *testing.T) {
			m := repoFilterTestModel(t)
			m.width, m.height = w, 20
			m.rps.filter = "zzz"
			m.rps.refreshRows()
			body := bodyRows(m)
			idx := findCenteredLine(t, m, body, "no repositories")
			assertVerticallyCentered(t, idx, 3, m.bodyHeight(), "repo filter no-match")
		})
		t.Run("claude-empty", func(t *testing.T) {
			m := claudeTestModel(t)
			m.width, m.height = w, 20
			m.cur = pageClaude
			m.claudePage.discover = func(string) []claude.Session { return nil }
			m.rescanClaude()
			body := bodyRows(m)
			idx := findCenteredLine(t, m, body, "no running")
			assertVerticallyCentered(t, idx, 3, m.bodyHeight(), "claude empty state")
		})
		t.Run("help-no-match", func(t *testing.T) {
			m := testModel(0)
			m.width, m.height = w, 14
			m = pressKey(m, "?")
			m = pressKey(m, "/")
			for _, r := range "zzzz" {
				m = pressKey(m, string(r))
			}
			body := bodyRows(m)
			findCenteredLine(t, m, body, "no keys")
			first, last := nonBlankSpan(body)
			if first < 0 {
				t.Fatal("help no-match body is blank")
			}
			assertVerticallyCentered(t, first, last-first+1, m.bodyHeight(), "help no-match")
		})
		t.Run("diff-no-changes", func(t *testing.T) {
			m := diffModelWithLines(t, unifiedLines())
			m.width, m.height = w, 20
			m.diffLoading = false
			m.diffLines = nil
			m.diffDisplay = nil
			m.diffPlain = nil
			body := bodyRows(m)
			idx := findCenteredLine(t, m, body, "no changes")
			assertVerticallyCentered(t, idx, 3, m.bodyHeight(), "diff empty state")
		})
		t.Run("diff-error", func(t *testing.T) {
			m := diffModelWithLines(t, unifiedLines())
			m.width, m.height = w, 20
			m.diffLoading = true
			nm, _ := m.Update(diffLoadedMsg{path: m.diffPath, gen: m.diffGen, scope: m.rangeKey(), err: errors.New("boom")})
			m = nm.(model)
			body := bodyRows(m)
			idx := findCenteredLine(t, m, body, "diff failed")
			assertVerticallyCentered(t, idx, 3, m.bodyHeight(), "diff error block")
		})
		t.Run("tree-empty", func(t *testing.T) {
			m := testModel(0)
			m.width, m.height = w, 20
			m.source = git.Ref{Branch: "master"}
			body := bodyRows(m)
			idx := findCenteredLine(t, m, body, "no changes")
			// The tree root line occupies body row 0; the empty block is
			// centred in the remaining rows below it.
			if idx < 2 {
				t.Fatalf("tree empty state too close to root line:\n%s", strings.Join(body, "\n"))
			}
			above, below := idx-1, m.bodyHeight()-idx-3
			if d := above - below; d < -1 || d > 1 {
				t.Fatalf("tree empty state not centred in remaining region: %d above, %d below", above, below)
			}
		})
	}
}

// TestPickerEmptyColumnsCentered guards that an empty branch or commit column
// centres its message in the column without leading-space fake centring.
func TestPickerEmptyColumnsCentered(t *testing.T) {
	m := openPickerModel(t)
	m.width, m.height = 100, 24
	// Clear branches (filter matches nothing) and commits so both columns
	// show their empty state.
	m.picker.branches = nil
	m.picker.commits = nil
	m.picker.filter = "zzz"
	body := bodyRows(m)
	if len(body) != m.bodyHeight() {
		t.Fatalf("picker body has %d lines, want %d", len(body), m.bodyHeight())
	}
	leftW, _ := m.pickerColumns()
	// Row 0 is the column header; the remaining rows are the data window.
	leftFound, rightFound := -1, -1
	for i, ln := range body[1:] {
		if leftFound < 0 && strings.Contains(ln, "no match") {
			leftFound = i + 1
		}
		if rightFound < 0 && strings.Contains(ln, "no commits") {
			rightFound = i + 1
		}
	}
	if leftFound < 0 {
		t.Fatalf("picker left column missing 'no match':\n%s", strings.Join(body, "\n"))
	}
	if rightFound < 0 {
		t.Fatalf("picker right column missing 'no commits':\n%s", strings.Join(body, "\n"))
	}
	if leftFound != rightFound {
		t.Fatalf("both empty columns should centre at the same row: left=%d right=%d", leftFound, rightFound)
	}
	assertVerticallyCentered(t, leftFound-1, 1, len(body)-1, "picker empty column")
	// Pad rows to the full column width so the │ separator stays aligned on
	// every data row, including the blank padding rows above and below the
	// centred message.
	for i, ln := range body[1:] {
		sep := strings.Index(ln, "│")
		if sep < 0 {
			t.Fatalf("body row %d missing separator: %q", i+1, ln)
		}
		if got := vw(strings.TrimRight(ln[:sep], "")); got != leftW+1 {
			t.Fatalf("body row %d separator at column %d, want %d: %q", i+1, got, leftW+1, ln)
		}
	}
	// Left column message has no leading fake pad beyond centring.
	leftText := strings.SplitN(body[leftFound], " │ ", 2)[0]
	leftPad := len(leftText) - len(strings.TrimLeft(leftText, " "))
	wantPad := max(0, (leftW-vw(strings.TrimSpace(leftText)))/2)
	if leftPad != wantPad {
		t.Fatalf("left column pad = %d, want centred %d: %q", leftPad, wantPad, leftText)
	}
}
