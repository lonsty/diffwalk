package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/git"
)

func treeReviewAllModel(t *testing.T) model {
	m, _ := treeReviewAllRepoModel(t)
	return m
}

func treeReviewAllRepoModel(t *testing.T) (model, *git.Repository) {
	t.Helper()
	repo, m := newModelRepo(t)
	m.width, m.height = 100, 30
	m.cur = pageTree
	m.cursor = 0
	return m, repo
}

func TestTreeReviewedAllMarksAndClears(t *testing.T) {
	m := treeReviewAllModel(t)
	if len(m.files) == 0 {
		t.Fatal("setup: no files")
	}
	n := len(m.files)
	m = pressKey(m, "V")
	for _, f := range m.files {
		if !f.Reviewed {
			t.Fatalf("V did not mark %s reviewed", f.Path)
		}
	}
	if want := "marked " + countNoun(n, "file") + " reviewed"; m.notice != want {
		t.Fatalf("mark notice = %q, want %q", m.notice, want)
	}
	// Directory counters follow.
	for _, r := range m.rows {
		if r.Node.IsDir && r.Node.Files > 0 && r.Node.Reviewed != r.Node.Files {
			t.Fatalf("dir %s reviewed %d/%d after V", r.Node.Path, r.Node.Reviewed, r.Node.Files)
		}
	}
	// Second V clears everything (all were reviewed).
	m = pressKey(m, "V")
	for _, f := range m.files {
		if f.Reviewed {
			t.Fatalf("second V left %s reviewed", f.Path)
		}
	}
	if want := "cleared " + countNoun(n, "reviewed mark"); m.notice != want {
		t.Fatalf("clear notice = %q, want %q", m.notice, want)
	}
}

func TestTreeReviewedAllPartialMarksRemaining(t *testing.T) {
	m := treeReviewAllModel(t)
	if len(m.files) < 2 {
		t.Fatal("setup: need at least two files")
	}
	// Mark one file reviewed first; V then marks the rest (not clears).
	m.cursor = firstFileRow(m)
	m = pressKey(m, " ")
	if !m.files[0].Reviewed && !m.files[1].Reviewed {
		// cursor may be on a row whose file is not files[0]; find any reviewed.
		t.Fatal("setup: space did not mark a file")
	}
	m = pressKey(m, "V")
	for _, f := range m.files {
		if !f.Reviewed {
			t.Fatalf("V with a partial set should mark all, %s unreviewed", f.Path)
		}
	}
	if !strings.HasPrefix(m.notice, "marked ") {
		t.Fatalf("notice = %q, want marked ...", m.notice)
	}
}

func TestTreeReviewedAllFilteredViewRebuilds(t *testing.T) {
	m := treeReviewAllModel(t)
	// Filter to unreviewed only: all files visible.
	m = pressKey(m, "u")
	if m.revFilter != filterUnreviewed {
		t.Fatalf("revFilter = %v, want unreviewed", m.revFilter)
	}
	if len(m.rows) == 0 {
		t.Fatal("setup: unreviewed filter should show rows")
	}
	m.cursor = len(m.rows) - 1
	m = pressKey(m, "V")
	if len(m.rows) != 0 {
		t.Fatalf("unreviewed-only filter should be empty after V, rows=%d", len(m.rows))
	}
	if m.cursor != 0 {
		t.Fatalf("cursor = %d, want clamped 0", m.cursor)
	}
	// Clear again and the rows return.
	m = pressKey(m, "V")
	if len(m.rows) == 0 {
		t.Fatal("rows did not return after clearing marks under unreviewed filter")
	}
}

func TestTreeReviewedAllEmptyNoop(t *testing.T) {
	m := testModel(0)
	m.cur = pageTree
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'V'}})
	m = nm.(model)
	if m.notice != "" {
		t.Fatalf("empty tree V notice = %q, want empty", m.notice)
	}
}

func TestTreeReviewedAllPersistsAcrossRestart(t *testing.T) {
	m, repo := treeReviewAllRepoModel(t)
	m = pressKey(m, "V")
	for _, f := range m.files {
		if !f.Reviewed {
			t.Fatalf("setup: %s not reviewed", f.Path)
		}
	}
	m2, err := New(repo, "HEAD", OptionsFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range m2.files {
		if !f.Reviewed {
			t.Fatalf("mark for %s not restored after restart", f.Path)
		}
	}
}
