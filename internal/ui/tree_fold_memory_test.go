package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// pressTreeKey sends a real key message (tab/enter/space are not runes).
func pressTreeKey(m model, t tea.KeyType) model {
	nm, _ := m.Update(tea.KeyMsg{Type: t})
	return nm.(model)
}

// treeFoldModel builds a model with nested directories: pkg/ (holding
// pkg/sub/a.txt and pkg/b.txt) and top-level z.txt.
func treeFoldModel(t *testing.T) model {
	t.Helper()
	return treeModelWithDir(t)
}

// findDirRow returns the row index for directory path, or -1.
func findDirRow(m model, path string) int {
	for i, r := range m.rows {
		if r.Node != nil && r.Node.IsDir && r.Node.Path == path {
			return i
		}
	}
	return -1
}

// TestTreeFoldSurvivesRebuilds guards that folding a directory stays folded
// across filter typing/clearing, low-attention toggle and reload, and that
// explicitly expanding it clears the memory.
func TestTreeFoldSurvivesRebuilds(t *testing.T) {
	m := treeFoldModel(t)
	m.width, m.height = 120, 30

	dirRow := findDirRow(m, "pkg")
	if dirRow < 0 {
		t.Fatalf("setup: no pkg/ dir row in %v", rowPaths(m))
	}
	m.cursor = dirRow
	m = pressTreeKey(m, tea.KeyTab)
	if cur := m.currentNode(); cur == nil || cur.IsDir == false || cur.Expanded {
		t.Fatalf("setup: tab should fold pkg/: %+v", cur)
	}
	if findDirRow(m, "pkg") < 0 {
		t.Fatal("folded pkg/ should still have a row")
	}
	// Child row is hidden.
	for _, r := range m.rows {
		if r.Node != nil && strings.HasPrefix(r.Node.Path, "pkg/") && !r.Node.IsDir {
			t.Fatalf("folded directory should hide child %q", r.Node.Path)
		}
	}

	// Type a filter character, then clear it: pkg/ stays folded.
	m = pressKey(m, "/")
	m = pressKey(m, "p")
	if i := findDirRow(m, "pkg"); i >= 0 && m.rows[i].Node.Expanded {
		t.Fatal("filter typing re-expanded folded pkg/")
	}
	m = pressKey(m, "esc")
	dirRow = findDirRow(m, "pkg")
	if dirRow < 0 || m.rows[dirRow].Node.Expanded {
		t.Fatalf("clearing the filter re-expanded folded pkg/: %+v", m.rows)
	}

	// Toggle low-attention display: pkg/ stays folded.
	m = pressKey(m, "a")
	dirRow = findDirRow(m, "pkg")
	if dirRow < 0 || m.rows[dirRow].Node.Expanded {
		t.Fatal("low-attention toggle re-expanded folded pkg/")
	}

	// Reload keeps it folded.
	m.cursor = findDirRow(m, "pkg")
	if err := m.Reload(); err != nil {
		t.Fatal(err)
	}
	if dirRow := findDirRow(m, "pkg"); dirRow < 0 || m.rows[dirRow].Node.Expanded {
		t.Fatalf("reload re-expanded folded pkg/: %v", rowPaths(m))
	}

	// Directory hidden by a non-matching filter then restored by clearing:
	// the fold memory survives while it is hidden.
	m.cursor = findDirRow(m, "pkg")
	m = pressKey(m, "/")
	m = pressKey(m, "b") // matches pkg/b.txt, keeps pkg/
	m = pressKey(m, "esc")
	if i := findDirRow(m, "pkg"); i < 0 || m.rows[i].Node.Expanded {
		t.Fatal("pkg/ should be folded after filter clear")
	}

	// Explicit expand clears the memory: fold again, then expand with enter.
	m.cursor = findDirRow(m, "pkg")
	m = pressTreeKey(m, tea.KeyEnter)
	if cur := m.currentNode(); cur == nil || !cur.IsDir || !cur.Expanded {
		t.Fatalf("enter on folded dir should expand it: %+v", cur)
	}
	m.showAll = !m.showAll
	m.rebuild()
	if i := findDirRow(m, "pkg"); i < 0 || !m.rows[i].Node.Expanded {
		t.Fatal("explicitly expanded dir should stay expanded across rebuild")
	}
}

// rowPaths lists the node paths of visible rows for diagnostics.
func rowPaths(m model) []string {
	out := make([]string, 0, len(m.rows))
	for _, r := range m.rows {
		if r.Node != nil {
			out = append(out, r.Node.Path)
		}
	}
	return out
}
