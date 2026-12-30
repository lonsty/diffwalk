package ui

import (
	"os"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/claude"
)

func claudeFilterModel(t *testing.T) model {
	t.Helper()
	m := claudeTestModel(t)
	sessions := []claude.Session{
		{PID: 1, SessionID: "aaaaaaaa-1", Name: "alpha", CWD: "/work/a", Status: "idle", Socket: "/tmp/a.sock", Token: "tok"},
		{PID: 2, SessionID: "9f8e7d6c-2", Name: "", CWD: "/work/b", Status: "busy", Socket: "/tmp/b.sock", Token: "tok"},
		{PID: 3, SessionID: "cccccccc-3", Name: "gamma", CWD: "/elsewhere", Status: "idle", Socket: "/tmp/c.sock", Token: "tok"},
	}
	m.claudePage.discover = func(string) []claude.Session { return sessions }
	m.claudePage.alive = func(claude.Session) bool { return true }
	m.claudePage.send = func(claude.Session, string) error { return nil }
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'Y'}})
	m = nm.(model)
	if m.cur != pageClaude {
		t.Fatalf("Y should open picker, cur=%v", m.cur)
	}
	return m
}

func typeRunes(m model, s string) model {
	for _, r := range s {
		nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = nm.(model)
	}
	return m
}

func TestClaudePickerFilterMatchAndMove(t *testing.T) {
	m := claudeFilterModel(t)
	// / enters filter input; the default hint switches to the input hints.
	m = typeRunes(m, "/")
	if !m.claudePage.filterMode || m.textInputKind() != inputClaudeFilter {
		t.Fatalf("filterMode=%v kind=%v", m.claudePage.filterMode, m.textInputKind())
	}
	hint := stripANSI(m.pageSpec().Hint(m))
	if !strings.Contains(hint, "type to filter") || !strings.Contains(hint, "keep") {
		t.Fatalf("filter-mode hint = %q", hint)
	}
	// Typing stays in the query (case-insensitive match by name); the input
	// stays active until Enter.
	m = typeRunes(m, "ALP")
	if m.claudePage.filter != "ALP" || !m.claudePage.filterMode {
		t.Fatalf("filter=%q mode=%v", m.claudePage.filter, m.claudePage.filterMode)
	}
	vis := m.claudeVisibleSessions()
	if len(vis) != 1 || vis[0].Name != "alpha" {
		t.Fatalf("visible = %+v", vis)
	}
	if b := m.pageSpec().Badge(m); b != "filter ALP" {
		t.Fatalf("badge = %q", b)
	}
	title := stripANSI(m.pageSpec().Title(m))
	if !strings.Contains(title, "1 session · 1 of 3") {
		t.Fatalf("title = %q", title)
	}
	if tail := stripANSI(m.pageSpec().Tail(m)); !strings.Contains(tail, "1/1") {
		t.Fatalf("tail = %q", tail)
	}
	// Backspace edits the query while the input is active.
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyBackspace})
	m = nm.(model)
	if m.claudePage.filter != "AL" {
		t.Fatalf("after backspace filter = %q", m.claudePage.filter)
	}
	// Enter keeps the query and closes the input without sending.
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if m.claudePage.filterMode || cmd != nil || m.cur != pageClaude {
		t.Fatalf("enter in input: mode=%v cur=%v cmd=%v", m.claudePage.filterMode, m.cur, cmd)
	}
	if m.claudePage.filter != "AL" {
		t.Fatalf("enter should keep filter, got %q", m.claudePage.filter)
	}
	// With the input closed, j/G move within the visible list only.
	m.claudePage.filter = "a" // matches alpha and gamma
	vis = m.claudeVisibleSessions()
	if len(vis) != 2 {
		t.Fatalf("visible 'a' = %+v", vis)
	}
	m = typeRunes(m, "jjjG")
	if m.claudePage.cursor != 1 {
		t.Fatalf("cursor = %d, want 1 (clamped to visible list)", m.claudePage.cursor)
	}
	m = typeRunes(m, "gk")
	if m.claudePage.cursor != 0 {
		t.Fatalf("cursor after g k = %d, want 0", m.claudePage.cursor)
	}
	// Enter on the visible row sends to that visible session: with the
	// filter "a" the visible list is [alpha, gamma]; the cursor is on alpha,
	// so the send target is alpha (not the unfiltered list's first row is
	// also alpha; move to the second visible row to prove the target follows
	// the visible list, since gamma is not adjacent in the unfiltered list).
	nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if cmd == nil || !m.claudePage.sending {
		t.Fatalf("enter after filter should send: cmd=%v sending=%v", cmd != nil, m.claudePage.sending)
	}
	m.executeAndReset(t, cmd)
	// The send returned to the previous page; reopen the picker and re-apply
	// the filter, then j moves to gamma (unfiltered index 2).
	if m.cur != pageDiff {
		t.Fatalf("after send result cur=%v, want pageDiff", m.cur)
	}
	m.claudePage.filter = "a"
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'Y'}})
	m = nm.(model)
	m.claudePage.filter = "a"
	m.claudePage.cursor = 0
	m = typeRunes(m, "j")
	var target string
	m.claudePage.send = func(s claude.Session, text string) error {
		target = s.Name
		return nil
	}
	nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if cmd == nil {
		t.Fatal("enter on second visible row should send")
	}
	m.executeAndReset(t, cmd)
	if target != "gamma" {
		t.Fatalf("sent to %q, want visible second row gamma", target)
	}
	// Matching by session id prefix and by CWD.
	m.claudePage.filter = "9F8E"
	if vis := m.claudeVisibleSessions(); len(vis) != 1 || vis[0].PID != 2 {
		t.Fatalf("session-id filter visible = %+v", vis)
	}
	m.claudePage.filter = "work/b"
	if vis := m.claudeVisibleSessions(); len(vis) != 1 || vis[0].PID != 2 {
		t.Fatalf("cwd filter visible = %+v", vis)
	}
}

func TestClaudePickerFilterEscOrderAndEmpty(t *testing.T) {
	m := claudeFilterModel(t)
	// Filter with no match: empty state, no send, title 0 of 3.
	m.claudePage.filter = "zzz"
	m.claudePage.cursor = 0
	view := stripANSI(m.View())
	if !strings.Contains(view, `no sessions match "zzz"`) || !strings.Contains(view, "Esc clear filter") {
		t.Fatalf("empty filter view = %q", view)
	}
	if cmd := m.sendToSelected(); cmd != nil {
		t.Fatal("send with no visible sessions must not run")
	}
	if title := stripANSI(m.pageSpec().Title(m)); !strings.Contains(title, "0 sessions · 0 of 3") {
		t.Fatalf("empty title = %q", title)
	}
	// First Esc clears the kept filter and stays; second closes the picker.
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.cur != pageClaude || m.claudePage.filter != "" {
		t.Fatalf("first esc: cur=%v filter=%q", m.cur, m.claudePage.filter)
	}
	if len(m.claudeVisibleSessions()) != 3 {
		t.Fatalf("visible after clear = %d", len(m.claudeVisibleSessions()))
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.cur == pageClaude {
		t.Fatal("second esc should close the picker")
	}
	// Reopening starts with no filter; rescan keeps a kept filter.
	m = typeRunes(m, "Y")
	m = typeRunes(m, "/x")
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	m.claudePage.filter = "gamma"
	m = typeRunes(m, "r")
	if m.claudePage.filter != "gamma" || len(m.claudeVisibleSessions()) != 1 {
		t.Fatalf("rescan should keep filter: %q visible=%d", m.claudePage.filter, len(m.claudeVisibleSessions()))
	}
	// Esc clears the kept filter first; closing the picker then clears it.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.claudePage.filter != "" {
		t.Fatalf("esc should clear filter first, got %q", m.claudePage.filter)
	}
	// Filter again, then close without clearing via a forced close path: the
	// filter is reset on close.
	m.claudePage.filter = "gamma"
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.claudePage.filter != "" || m.cur != pageClaude {
		t.Fatalf("esc should clear kept filter first: filter=%q cur=%v", m.claudePage.filter, m.cur)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.cur == pageClaude || m.claudePage.filter != "" {
		t.Fatalf("second esc should close cleanly: cur=%v filter=%q", m.cur, m.claudePage.filter)
	}
}

func TestClaudePickerFilterInputConsumesPageKeys(t *testing.T) {
	m := claudeFilterModel(t)
	m = typeRunes(m, "/")
	// r, q, ? typed into the query; neither rescans, closes or opens help.
	m = typeRunes(m, "rq?")
	if m.claudePage.filter != "rq?" || m.cur != pageClaude || m.showHelp || m.claudePage.filterMode == false {
		t.Fatalf("filter=%q cur=%v help=%v mode=%v", m.claudePage.filter, m.cur, m.showHelp, m.claudePage.filterMode)
	}
	// Esc inside the input clears and exits the input without leaving page.
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.cur != pageClaude || m.claudePage.filterMode || m.claudePage.filter != "" {
		t.Fatalf("esc in input: cur=%v mode=%v filter=%q", m.cur, m.claudePage.filterMode, m.claudePage.filter)
	}
	// A noticed keymap entry exists and resolves in help/README.
	if e := keymapByID["claude-filter"]; e == nil || e.Keys != "/" || e.Short != "filter" {
		t.Fatalf("claude-filter entry = %+v", e)
	}
}

func TestClaudeMatchQuery(t *testing.T) {
	s := claude.Session{PID: 1, SessionID: "9f8e7d6c-2", Name: "", CWD: "/Work/A"}
	cases := []struct {
		q    string
		want bool
	}{
		{"", true}, {"  ", true}, {"9f8e", true}, {"9F8E", true}, {"work/a", true},
		{"9f8e7d6c-2", true}, {"alpha", false}, {"9f8e7d6c", true},
	}
	for _, tc := range cases {
		if got := s.MatchQuery(tc.q); got != tc.want {
			t.Fatalf("MatchQuery(%q) = %v, want %v", tc.q, got, tc.want)
		}
	}
	named := claude.Session{PID: 2, SessionID: "cccccccc-3", Name: "gamma", CWD: "/elsewhere"}
	if !named.MatchQuery("gam") || !named.MatchQuery("cccc") {
		t.Fatalf("named session should match its name and session id")
	}
}

// executeAndReset runs a send command and applies its result to the model.
func (m *model) executeAndReset(t *testing.T, cmd tea.Cmd) {
	t.Helper()
	msg := cmd()
	nm, _ := m.Update(msg)
	*m = nm.(model)
}

func TestClaudePickerFilterAnchorWhitespaceAndHome(t *testing.T) {
	m := claudeFilterModel(t)
	// Move to gamma (row 2), press / and Esc immediately: selection restored.
	m = typeRunes(m, "jj")
	if m.claudePage.cursor != 2 {
		t.Fatalf("cursor = %d, want 2", m.claudePage.cursor)
	}
	m = typeRunes(m, "/")
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.claudePage.cursor != 2 {
		t.Fatalf("cursor after / then esc = %d, want 2", m.claudePage.cursor)
	}
	// Same when a filter is kept then cleared.
	m = typeRunes(m, "/gam")
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if m.claudePage.cursor != 2 {
		t.Fatalf("cursor after clearing kept filter = %d, want 2", m.claudePage.cursor)
	}
	// Whitespace-only query behaves as no filter: no badge, no N of M, list intact.
	m = typeRunes(m, "/ ")
	if len(m.claudeVisibleSessions()) != 3 {
		t.Fatalf("space query visible = %d", len(m.claudeVisibleSessions()))
	}
	if b := m.pageSpec().Badge(m); b != "filter" {
		t.Fatalf("space query badge = %q", b)
	}
	if title := stripANSI(m.pageSpec().Title(m)); strings.Contains(title, " of ") {
		t.Fatalf("space query title = %q", title)
	}
	// The displayed ~ path form matches.
	home, err := os.UserHomeDir()
	if err == nil && home != "" {
		m.claudePage.sessions = append(m.claudePage.sessions, claude.Session{PID: 9, SessionID: "home-9", CWD: home + "/work/repo"})
		m.claudePage.filter = "~/work/repo"
		vis := m.claudeVisibleSessions()
		if len(vis) != 1 || vis[0].PID != 9 {
			t.Fatalf("short home query visible = %+v", vis)
		}
	}
	// Empty-state hint while the input is active names the input keys.
	m = typeRunes(m, "/zzz")
	view := stripANSI(m.View())
	if !strings.Contains(view, "type to filter") || strings.Contains(view, "r rescan") {
		t.Fatalf("active-input empty hint wrong: %q", view)
	}
}
