package ui

import (
	"bytes"
	"os"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/claude"
)

// overviewFilterModel builds a tree-page model holding an open comment on
// a.txt ("fix the parser bug") and a resolved comment on b.txt ("rename
// variable"), plus a clipOut buffer and commentsDir so y can be observed.
// Both comments live in the store so the overview's reread keeps them (the
// comments map holds filtered-to-range paths, matching what LoadComments
// returns for the current scope).
func overviewFilterModel(t *testing.T) (model, *bytes.Buffer) {
	t.Helper()
	_, m := newModelRepo(t)
	m.width, m.height = 100, 30
	m.cur = pageTree
	m.comments = map[string]map[string]Comment{}
	m.commentsDir = t.TempDir()
	addTestComment(t, &m, "a.txt", 2, "fix the parser bug")
	rc := addTestComment(t, &m, "b.txt", 1, "rename variable")
	if _, err := m.store.SetResolved(rc.ID, true, m.actor); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	m.clipOut = &buf
	return m, &buf
}

// pressOverviewKey sends one key to the model and returns the new model.
func pressOverviewKey(m model, k tea.KeyMsg) model {
	nm, _ := m.Update(k)
	return nm.(model)
}

// typeOverviewFilter opens the overview, types "/" query and keeps it with
// Enter.
func typeOverviewFilter(m model, query string) model {
	if m.cur != pageComments {
		m = pressOverviewKey(m, keyRune('C'))
	}
	m = pressOverviewKey(m, keyRune('/'))
	for _, r := range query {
		m = pressOverviewKey(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	// The filter matches live; Enter keeps it (and leaves the input).
	m = pressOverviewKey(m, tea.KeyMsg{Type: tea.KeyEnter})
	return m
}

// cycleOverviewState cycles the overview state filter with s (n times).
func cycleOverviewState(m model, n int) model {
	for i := 0; i < n; i++ {
		m = pressOverviewKey(m, keyRune('s'))
	}
	return m
}

func keyRune(r rune) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}}
}

// TestOverviewExportTextFilter checks that a text filter narrows what y
// exports to the clipboard and the git-dir copy file.
func TestOverviewExportTextFilter(t *testing.T) {
	m, buf := overviewFilterModel(t)
	m = typeOverviewFilter(m, "parser")
	if m.cur != pageComments {
		t.Fatalf("cur = %v", m.cur)
	}
	if !m.overviewFilterActive() {
		t.Fatal("filter should be active")
	}
	m = pressOverviewKey(m, keyRune('y'))
	text := m.exported
	if !strings.Contains(text, "fix the parser bug") {
		t.Fatalf("filtered export missing matching comment: %q", text)
	}
	if strings.Contains(text, "rename variable") {
		t.Fatalf("filtered export leaked non-matching comment: %q", text)
	}
	if got := buf.String(); got != clipboardSequence(text) {
		t.Fatalf("clipboard sequence mismatch: %q", got)
	}
	if !strings.Contains(m.notice, "exported 1 comment (filtered)") {
		t.Fatalf("notice = %q", m.notice)
	}
	// The .git copy holds the same filtered text.
	rawBytes, err := os.ReadFile(m.commentsCopyPath())
	if err != nil {
		t.Fatal(err)
	}
	if string(rawBytes) != text {
		t.Fatalf("copy file differs from exported text")
	}
}

// TestOverviewExportStateFilterResolved checks that the resolved state filter
// renders the resolved thread (FormatWithOptions IncludeResolved).
func TestOverviewExportStateFilterResolved(t *testing.T) {
	m, _ := overviewFilterModel(t)
	m = pressOverviewKey(m, keyRune('C'))
	m = cycleOverviewState(m, 2) // all -> open -> resolved
	if m.commentsPage.stateFilter != commentsFilterResolved {
		t.Fatalf("state filter = %v", m.commentsPage.stateFilter)
	}
	vis := m.commentsVisible()
	if len(vis) != 1 || vis[0].path != "b.txt" {
		t.Fatalf("visible = %+v", vis)
	}
	m = pressOverviewKey(m, keyRune('y'))
	text := m.exported
	if !strings.Contains(text, "rename variable") {
		t.Fatalf("resolved state export missing thread: %q", text)
	}
	if strings.Contains(text, "fix the parser bug") {
		t.Fatalf("resolved state export included open thread: %q", text)
	}
	if !strings.Contains(m.notice, "exported 1 comment (filtered)") {
		t.Fatalf("notice = %q", m.notice)
	}
}

// TestOverviewExportUnfilteredUnchanged checks that without a filter y keeps
// the original bytes and notice (no "(filtered)" suffix), exporting only open
// comments via the default path.
func TestOverviewExportUnfilteredUnchanged(t *testing.T) {
	m, _ := overviewFilterModel(t)
	m = pressOverviewKey(m, keyRune('C'))
	want, ok := m.exportText()
	if !ok {
		t.Fatal("exportText should be true")
	}
	m = pressOverviewKey(m, keyRune('y'))
	if m.exported != want {
		t.Fatalf("unfiltered export changed:\n got %q\nwant %q", m.exported, want)
	}
	_ = want
	if strings.Contains(m.notice, "(filtered)") {
		t.Fatalf("unfiltered notice marked filtered: %q", m.notice)
	}
}

// TestOverviewExportEmptyVisible checks the no-visible-row notices for y and Y
// and that neither writes the clipboard nor opens the Claude picker.
func TestOverviewExportEmptyVisible(t *testing.T) {
	m, buf := overviewFilterModel(t)
	m = typeOverviewFilter(m, "zzz-no-match")
	if vis := m.commentsVisible(); len(vis) != 0 {
		t.Fatalf("visible = %+v", vis)
	}
	m = pressOverviewKey(m, keyRune('y'))
	if buf.Len() != 0 {
		t.Fatalf("empty visible export wrote clipboard: %q", buf.String())
	}
	if m.notice != "no visible comments to export" {
		t.Fatalf("y notice = %q", m.notice)
	}
	m.claudePage.discover = func(string) []claude.Session { return nil }
	m = pressOverviewKey(m, keyRune('Y'))
	if m.cur != pageComments {
		t.Fatalf("Y opened picker with no visible comments: cur=%v", m.cur)
	}
	if m.notice != "no visible comments to send" {
		t.Fatalf("Y notice = %q", m.notice)
	}
}

// TestOverviewSendUsesFilteredText checks that Y under a filter enters the
// picker and sends only the visible comment; without a filter it still sends
// the full open comment set.
func TestOverviewSendUsesFilteredText(t *testing.T) {
	m, _ := overviewFilterModel(t)
	sessions := []claude.Session{
		{PID: 1, SessionID: "aaaaaaaa-1", Name: "repo-session", CWD: m.repo.Dir, Status: "idle", Socket: "/tmp/a.sock", Token: "tok"},
		{PID: 2, SessionID: "bbbbbbbb-2", Name: "other", CWD: m.repo.Dir, Status: "busy", Socket: "/tmp/b.sock", Token: "tok2"},
	}
	m.claudePage.discover = func(string) []claude.Session { return sessions }
	m.claudePage.alive = func(claude.Session) bool { return true }
	var sentText string
	m.claudePage.send = func(s claude.Session, text string) error {
		sentText = text
		return nil
	}
	m = typeOverviewFilter(m, "parser")
	m = pressOverviewKey(m, keyRune('Y'))
	if m.cur != pageClaude {
		t.Fatalf("Y should open picker, cur=%v", m.cur)
	}
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if cmd == nil {
		t.Fatal("enter should start send")
	}
	m = runCmd(m, cmd)
	if !strings.Contains(sentText, "fix the parser bug") {
		t.Fatalf("sent text missing visible comment: %q", sentText)
	}
	if strings.Contains(sentText, "rename variable") {
		t.Fatalf("sent text leaked filtered-out comment: %q", sentText)
	}

	// Unfiltered: sends the full exportText (open comments only).
	m2, _ := overviewFilterModel(t)
	m2.claudePage.discover = func(string) []claude.Session { return sessions }
	m2.claudePage.alive = func(claude.Session) bool { return true }
	sentText = ""
	m2.claudePage.send = func(s claude.Session, text string) error {
		sentText = text
		return nil
	}
	m2 = pressOverviewKey(m2, keyRune('C'))
	m2 = pressOverviewKey(m2, keyRune('Y'))
	nm, cmd = m2.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m2 = nm.(model)
	if cmd == nil {
		t.Fatal("unfiltered enter should start send")
	}
	m2 = runCmd(m2, cmd)
	if !strings.Contains(sentText, "fix the parser bug") || strings.Contains(sentText, "rename variable") {
		t.Fatalf("unfiltered sent text = %q", sentText)
	}
}

// TestOverviewExportUnresolvedFilterIncludesOutdated checks the unresolved
// state filter (open + outdated) exports both open and outdated rows and keeps
// resolved rows out.
func TestOverviewExportUnresolvedFilterIncludesOutdated(t *testing.T) {
	m, _ := overviewFilterModel(t)
	// Mark the open a.txt comment outdated so unresolved has one open and one
	// outdated row.
	for path, byID := range m.comments {
		if path != "a.txt" {
			continue
		}
		m.outdatedComments = map[string]map[string]bool{path: {}}
		for id := range byID {
			m.outdatedComments[path][id] = true
		}
	}
	// Keep the outdated map in memory across the overview's rereadComments:
	// rereadComments preserves entries in m.comments, and outdatedComments is
	// not touched by it.
	m = pressOverviewKey(m, keyRune('C'))
	m = cycleOverviewState(m, 4) // all -> open -> resolved -> outdated -> unresolved
	if m.commentsPage.stateFilter != commentsFilterUnresolved {
		t.Fatalf("state filter = %v", m.commentsPage.stateFilter)
	}
	if len(m.commentsVisible()) != 1 {
		t.Fatalf("visible = %+v", m.commentsVisible())
	}
	m = pressOverviewKey(m, keyRune('y'))
	if !strings.Contains(m.exported, "fix the parser bug") {
		t.Fatalf("unresolved export missing outdated comment: %q", m.exported)
	}
	if strings.Contains(m.exported, "rename variable") {
		t.Fatalf("unresolved export included resolved comment: %q", m.exported)
	}
	if !strings.Contains(m.notice, "(filtered)") {
		t.Fatalf("unresolved notice = %q", m.notice)
	}
}

// TestOverviewSendNoticeFilteredAndJump checks that the send notice carries the
// filtered count with a "(filtered)" suffix, and that a diff opened from a
// filtered overview (jump) still sends the normal open comments with Y.
func TestOverviewSendNoticeFilteredAndJump(t *testing.T) {
	m, _ := overviewFilterModel(t)
	m.width, m.height = 100, 30
	sessions := []claude.Session{
		{PID: 1, SessionID: "aaaaaaaa-1", Name: "repo-session", CWD: m.repo.Dir, Status: "idle", Socket: "/tmp/a.sock", Token: "tok"},
	}
	m.claudePage.discover = func(string) []claude.Session { return sessions }
	m.claudePage.alive = func(claude.Session) bool { return true }
	var sentText string
	m.claudePage.send = func(s claude.Session, text string) error {
		sentText = text
		return nil
	}
	m = typeOverviewFilter(m, "parser")
	if vis := m.commentsVisible(); len(vis) != 1 {
		t.Fatalf("visible = %+v", vis)
	}
	m = pressOverviewKey(m, keyRune('Y'))
	if m.cur != pageClaude {
		t.Fatalf("Y should open picker, cur=%v", m.cur)
	}
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if cmd == nil {
		t.Fatal("enter should start send")
	}
	m = runCmd(m, cmd)
	if !strings.Contains(sentText, "fix the parser bug") || strings.Contains(sentText, "rename variable") {
		t.Fatalf("filtered send text = %q", sentText)
	}
	if !strings.Contains(m.notice, "sent 1 comment to repo-session (filtered)") {
		t.Fatalf("filtered send notice = %q", m.notice)
	}
}

// TestOverviewJumpDiffSendUsesOpenComments: from a filtered overview, Enter
// jumps to a matching comment's diff; Y there sends the normal open comments
// (not the overview's filtered rows), matching y on the diff page.
func TestOverviewJumpDiffSendUsesOpenComments(t *testing.T) {
	m, _ := overviewFilterModel(t)
	m.width, m.height = 100, 30
	sessions := []claude.Session{
		{PID: 1, SessionID: "aaaaaaaa-1", Name: "repo-session", CWD: m.repo.Dir, Status: "idle", Socket: "/tmp/a.sock", Token: "tok"},
	}
	m.claudePage.discover = func(string) []claude.Session { return sessions }
	m.claudePage.alive = func(claude.Session) bool { return true }
	var sentText string
	m.claudePage.send = func(s claude.Session, text string) error {
		sentText = text
		return nil
	}
	// Filter to the resolved b.txt comment, jump into its diff, then press Y.
	m = typeOverviewFilter(m, "variable")
	if vis := m.commentsVisible(); len(vis) != 1 || vis[0].path != "b.txt" {
		t.Fatalf("visible = %+v", vis)
	}
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	m = runCmd(m, cmd)
	if m.cur != pageDiff {
		t.Fatalf("enter should jump to the diff, cur=%v", m.cur)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'Y'}})
	m = nm.(model)
	if m.cur != pageClaude {
		t.Fatalf("Y on jump diff should open picker, cur=%v", m.cur)
	}
	nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if cmd == nil {
		t.Fatal("enter should start send")
	}
	m = runCmd(m, cmd)
	if !strings.Contains(sentText, "fix the parser bug") || strings.Contains(sentText, "rename variable") {
		t.Fatalf("jump diff send text = %q", sentText)
	}
	if !strings.Contains(m.notice, "sent 1 comment to repo-session") || strings.Contains(m.notice, "(filtered)") {
		t.Fatalf("jump diff send notice = %q", m.notice)
	}
}
