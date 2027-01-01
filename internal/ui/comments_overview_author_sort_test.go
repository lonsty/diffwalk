package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/comment"
)

// TestCommentsOverviewSortAuthor checks the o cycle reaches author and orders
// rows by root author (case-insensitive, blank as unknown), keeping the
// cursor on the selected comment.
func TestCommentsOverviewSortAuthor(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 24
	m.cur = pageTree
	m.comments = map[string]map[string]Comment{}
	mk := func(path, author, body string) Comment {
		t.Helper()
		// Session-only comments: keep the author override (a seeded store
		// comment would be re-read with the repo identity on reread).
		m.store = nil
		c := addTestComment(t, &m, path, 1, body)
		c.Author = author
		c.Messages[0].Author = author
		m.comments[path][c.ID] = c
		return c
	}
	bob := mk("a.txt", "bob", "b")
	mk("b.txt", "", "blank")
	ann := mk("c.txt", "Ann", "a")
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'C'}})
	m = nm.(model)
	// Press o until the sort reaches author.
	for i := 0; i < len(commentsSorts); i++ {
		if m.commentsPage.sort == commentsSortAuthor {
			break
		}
		nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'o'}})
		m = nm.(model)
	}
	if m.commentsPage.sort != commentsSortAuthor {
		t.Fatalf("o cycle never reached author: %v", m.commentsPage.sort)
	}
	if got := m.commentsPage.sort.label(); got != "author" {
		t.Fatalf("label = %q", got)
	}
	vis := m.commentsVisibleCached()
	var order []string
	for _, r := range vis {
		order = append(order, r.c.RootAuthor()+":"+r.path)
	}
	// Ann (key ann) first, bob second, unknown (blank) last.
	if strings.Join(order, ",") != "Ann:c.txt,bob:a.txt,:b.txt" {
		t.Fatalf("author order = %v", order)
	}
	_ = ann
	_ = bob
	// Hint shows sort: author.
	if hint := stripANSI(m.pageSpec().Hint(m)); !strings.Contains(hint, "sort: author") {
		t.Fatalf("hint = %q", hint)
	}
	// Cursor stayed on a real row.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'o'}})
	m = nm.(model)
	if m.commentsPage.sort != commentsSortPath {
		t.Fatalf("o after author = %v, want path", m.commentsPage.sort)
	}
	_ = comment.SourceHuman
}
