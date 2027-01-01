package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/comment"
)

func TestCommentsOverviewTitleStatusCounts(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 20
	m.cur = pageTree
	m.comments = map[string]map[string]Comment{}
	open := addTestComment(t, &m, "a.txt", 1, "open one")
	resolved := addTestComment(t, &m, "b.txt", 1, "done one")
	resolved.Resolved = true
	resolved.ResolvedBy = "ann"
	resolved.ResolvedSource = comment.SourceHuman
	m.comments["b.txt"][resolved.ID] = resolved
	if _, err := m.store.SetResolved(resolved.ID, true, m.actor); err != nil {
		t.Fatal(err)
	}
	out := addTestComment(t, &m, "c.txt", 1, "old one")
	m.outdatedComments = map[string]map[string]bool{"c.txt": {out.ID: true}}
	_ = open
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'C'}})
	m = nm.(model)

	title := stripANSI(m.pageSpec().Title(m))
	if !strings.Contains(title, "3 comments") || !strings.Contains(title, "open 1 · outdated 1 · resolved 1") {
		t.Fatalf("title = %q", title)
	}
	// State filter to unresolved: counts follow visible rows (resolved 0).
	m.commentsPage.stateFilter = commentsFilterUnresolved
	title = stripANSI(m.pageSpec().Title(m))
	if !strings.Contains(title, "unresolved only") || !strings.Contains(title, "2 of 3") || !strings.Contains(title, "open 1 · outdated 1 · resolved 0") {
		t.Fatalf("filtered title = %q", title)
	}
	// Text filter with no match: breakdown omitted.
	m.commentsPage.filter = "zzz"
	title = stripANSI(m.pageSpec().Title(m))
	if strings.Contains(title, "open ") {
		t.Fatalf("empty visible set should omit breakdown: %q", title)
	}
	// Resolving the open comment updates the breakdown.
	m.commentsPage.filter = ""
	m.commentsPage.stateFilter = commentsFilterAll
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	m = nm.(model)
	m.cur = pageComments
	title = stripANSI(m.pageSpec().Title(m))
	if !strings.Contains(title, "open 0 · outdated 1 · resolved 2") {
		t.Fatalf("after resolve title = %q", title)
	}
}

func TestCommentsOverviewTitleBreakdownShedsSeparately(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 80, 20
	m.cur = pageTree
	m.comments = map[string]map[string]Comment{}
	addTestComment(t, &m, "a.txt", 1, "a very long comment body that fills the row")
	addTestComment(t, &m, "b.txt", 2, "another long comment body for the title width")
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'C'}})
	m = nm.(model)
	title := stripANSI(m.pageSpec().Title(m))
	// At 80 columns the detail segment fits; the breakdown has its own segment.
	segs := m.pageSpec().TitleSegs(m)
	if len(segs) != 3 || !strings.HasPrefix(segs[2].text, "open 2") {
		t.Fatalf("title segs = %+v", segs)
	}
	// When the breakdown alone overflows the budget, fitPageTitle sheds it
	// whole while keeping the page context and detail segment.
	narrow := m.fitPageTitle(vw(" comments › 2 comments")+2, segs)
	if !strings.Contains(stripANSI(narrow), "2 comments") {
		t.Fatalf("narrow title lost the count: %q", stripANSI(narrow))
	}
	if strings.Contains(stripANSI(narrow), "outdated ") {
		t.Fatalf("narrow title should shed the breakdown: %q", stripANSI(narrow))
	}
	_ = title
}
