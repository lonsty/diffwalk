package ui

import (
	"bytes"
	"os"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/claude"
	"github.com/lonsty/diffwalk/internal/git"
)

func TestFormatCommentsExact(t *testing.T) {
	comments := map[string]map[string]Comment{
		"b.go": {
			"n:7": {Old: 6, New: 7, Quote: "b line", Text: "fix b\nsecond line"},
		},
		"a.go": {
			"n:42": {Old: 0, New: 42, Quote: "a line", Text: "fix a"},
			"o:3":  {Old: 3, New: 0, Quote: "gone", Text: "deleted note"},
		},
	}
	got := formatComments("svc", git.Ref{Branch: "master"}, git.Ref{}, git.CompareTwoDot, comments)
	want := `# diffwalk review comments
repo: svc | source: master | target: working tree | compare: two-dot | comments: 3

## a.go

### old:3
> gone

deleted note

### new:42
> a line

fix a

## b.go

### new:7 old:6
> b line

fix b
second line
`
	if got != want {
		t.Fatalf("formatComments mismatch:\n--- got ---\n%s\n--- want ---\n%s", got, want)
	}
}

func TestFormatCommentsThreeDotAndEmpty(t *testing.T) {
	if got := formatComments("svc", git.Ref{Branch: "main"}, git.Ref{Branch: "feat"}, git.CompareThreeDot, map[string]map[string]Comment{}); !strings.Contains(got, "compare: three-dot") || !strings.Contains(got, "comments: 0") {
		t.Fatalf("header wrong:\n%s", got)
	}
}

// claudeTestModel builds a diff model with comments and an injectable
// session list/send.
func claudeTestModel(t *testing.T) model {
	t.Helper()
	m := diffModelWithLines(t, unifiedLines())
	m.diffCur = 3
	m.setComment(0, 2, "TWO", "fix this")
	m.commentsDir = t.TempDir()
	var buf bytes.Buffer
	m.clipOut = &buf
	return m
}

func TestYWithoutCommentsDoesNotOpenPicker(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'Y'}})
	m = nm.(model)
	if cmd != nil {
		t.Fatal("no command expected without comments")
	}
	if m.cur != pageDiff || !strings.Contains(m.notice, "no comments") {
		t.Fatalf("cur=%v notice=%q", m.cur, m.notice)
	}
}

func TestClaudePickerListsAndSends(t *testing.T) {
	m := claudeTestModel(t)
	sessions := []claude.Session{
		{PID: 1, SessionID: "aaaaaaaa-1", Name: "repo-session", CWD: m.repo.Dir, Status: "idle", Socket: "/tmp/a.sock", Token: "tok"},
		{PID: 2, SessionID: "bbbbbbbb-2", Name: "other", CWD: "/other", Status: "busy", Socket: "/tmp/b.sock", Token: "tok2"},
	}
	m.claudePage.discover = func(cwd string) []claude.Session { return sessions }
	m.claudePage.alive = func(claude.Session) bool { return true }
	sent := make([]claude.Session, 0)
	var sentText string
	m.claudePage.send = func(s claude.Session, text string) error {
		sent = append(sent, s)
		sentText = text
		return nil
	}
	m.claudePage.alive = func(claude.Session) bool { return true }
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'Y'}})
	m = nm.(model)
	if m.cur != pageClaude {
		t.Fatalf("Y should open picker, cur=%v", m.cur)
	}
	if len(m.claudePage.sessions) != 2 {
		t.Fatalf("sessions = %d", len(m.claudePage.sessions))
	}
	// View renders both sessions.
	view := stripANSI(m.View())
	if !strings.Contains(view, "repo-session") || !strings.Contains(view, "other") {
		t.Fatalf("picker view missing sessions:\n%s", view)
	}
	// Move to second session and confirm.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	m = nm.(model)
	if m.claudePage.cursor != 1 {
		t.Fatalf("cursor = %d", m.claudePage.cursor)
	}
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if cmd == nil {
		t.Fatal("enter should start a send command")
	}
	if !m.claudePage.sending {
		t.Fatal("sending flag not set")
	}
	m = runCmd(m, cmd)
	if m.cur != pageDiff {
		t.Fatalf("after send cur = %v, want diff", m.cur)
	}
	if len(sent) != 1 || sent[0].Name != "other" {
		t.Fatalf("sent = %+v", sent)
	}
	if !strings.Contains(sentText, "fix this") || !strings.Contains(sentText, "a.txt") {
		t.Fatalf("sent text missing comment:\n%s", sentText)
	}
	if !strings.Contains(m.notice, "sent 1 comments to other") {
		t.Fatalf("notice = %q", m.notice)
	}
}

func TestClaudePickerCancelDoesNotSend(t *testing.T) {
	m := claudeTestModel(t)
	m.claudePage.discover = func(string) []claude.Session {
		return []claude.Session{{PID: 1, SessionID: "a", Name: "s", Socket: "/tmp/a.sock", Token: "t"}}
	}
	called := false
	m.claudePage.send = func(claude.Session, string) error { called = true; return nil }
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'Y'}})
	m = nm.(model)
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = nm.(model)
	if cmd != nil || called {
		t.Fatal("esc must not send")
	}
	if m.cur != pageDiff {
		t.Fatalf("esc should return to diff, cur=%v", m.cur)
	}
}

func TestClaudePickerEmptyState(t *testing.T) {
	m := claudeTestModel(t)
	m.claudePage.discover = func(string) []claude.Session { return nil }
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'Y'}})
	m = nm.(model)
	if m.cur != pageClaude {
		t.Fatalf("cur = %v", m.cur)
	}
	view := stripANSI(m.View())
	if !strings.Contains(view, "no running Claude sessions") {
		t.Fatalf("empty state missing:\n%s", view)
	}
}

func TestClaudePickerSendFailureNoticeAndCopyKept(t *testing.T) {
	m := claudeTestModel(t)
	m.claudePage.discover = func(string) []claude.Session {
		return []claude.Session{{PID: 1, SessionID: "a", Name: "s", Socket: "/tmp/a.sock", Token: "t"}}
	}
	m.claudePage.send = func(claude.Session, string) error { return errString("connection refused") }
	m.claudePage.alive = func(claude.Session) bool { return true }
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'Y'}})
	m = nm.(model)
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = runCmd(nm.(model), cmd)
	if m.cur != pageDiff {
		t.Fatalf("cur = %v", m.cur)
	}
	if !strings.Contains(m.notice, "failed") || !strings.Contains(m.notice, "connection refused") {
		t.Fatalf("notice = %q", m.notice)
	}
	// The copy is written before sending and remains on failure.
	if _, err := os.ReadFile(m.commentsCopyPath()); err != nil {
		t.Fatalf("copy missing after failed send: %v", err)
	}
}

func TestClaudePickerUnsendableSession(t *testing.T) {
	m := claudeTestModel(t)
	m.claudePage.discover = func(string) []claude.Session {
		return []claude.Session{{PID: 1, SessionID: "a", Name: "s", Socket: "/tmp/a.sock"}} // no token
	}
	sent := false
	m.claudePage.send = func(claude.Session, string) error { sent = true; return nil }
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'Y'}})
	m = nm.(model)
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("enter should still surface the unsendable error")
	}
	m = runCmd(nm.(model), cmd)
	if sent {
		t.Fatal("unsendable session must not call send")
	}
	if !strings.Contains(m.notice, "failed") {
		t.Fatalf("notice = %q", m.notice)
	}
}

func TestTreeYExportsAndYSends(t *testing.T) {
	repo, _ := newModelRepo(t)
	m := diffModelWithLines(t, unifiedLines())
	m.store = NewReviewStore(repo)
	m.repo = repo
	m.clipOut = &bytes.Buffer{}
	m.commentsDir = t.TempDir()
	m.setComment(0, 2, "TWO", "note")
	// Go to tree page and press y.
	m.closeDiff()
	if m.cur != pageTree {
		t.Fatalf("cur = %v", m.cur)
	}
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'y'}})
	m = nm.(model)
	if !strings.Contains(m.notice, "exported 1 comments") {
		t.Fatalf("tree y notice = %q", m.notice)
	}
	// Y from tree opens picker with prevPage=tree.
	m.claudePage.discover = func(string) []claude.Session {
		return []claude.Session{{PID: 1, SessionID: "a", Name: "s", Socket: "/tmp/a.sock", Token: "t"}}
	}
	m.claudePage.send = func(claude.Session, string) error { return nil }
	m.claudePage.alive = func(claude.Session) bool { return true }
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'Y'}})
	m = nm.(model)
	if m.cur != pageClaude {
		t.Fatalf("tree Y cur = %v", m.cur)
	}
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = runCmd(nm.(model), cmd)
	if m.cur != pageTree {
		t.Fatalf("after send from tree cur = %v, want tree", m.cur)
	}
}

func TestClaudePickerMouseAndHover(t *testing.T) {
	m := claudeTestModel(t)
	m.claudePage.discover = func(string) []claude.Session {
		sessions := make([]claude.Session, 0, 4)
		for i := 0; i < 4; i++ {
			sessions = append(sessions, claude.Session{PID: i + 1, SessionID: string(rune('a' + i)), Name: "s" + string(rune('0'+i)), Socket: "/tmp/x.sock", Token: "t"})
		}
		return sessions
	}
	m.claudePage.send = func(claude.Session, string) error { return nil }
	m.claudePage.alive = func(claude.Session) bool { return true }
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'Y'}})
	m = nm.(model)
	// Hover second row: title=0, rule=1, first session=2, second=3.
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionMotion, Button: tea.MouseButtonNone, X: 5, Y: 3})
	m = nm.(model)
	if m.hoverRow != 2 {
		t.Fatalf("hoverRow = %d, want 2", m.hoverRow)
	}
	// Click third row selects it.
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 5, Y: 4})
	m = nm.(model)
	if m.claudePage.cursor != 2 {
		t.Fatalf("clicked cursor = %d, want 2", m.claudePage.cursor)
	}
	// Double-click sends.
	nm, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 5, Y: 4})
	m = nm.(model)
	if m.cur != pageClaude || !m.claudePage.sending {
		t.Fatalf("double-click should start send: cur=%v sending=%v", m.cur, m.claudePage.sending)
	}
}

type errString string

func (e errString) Error() string { return string(e) }

func TestHelpListsCommentExportAndClaudeKeys(t *testing.T) {
	m := testModel(0)
	help := stripANSI(strings.Join(m.helpLines(), "\n"))
	for _, want := range []string{
		"i", "comment on the current line",
		"} {", "next / previous comment",
		"x", "mark the comment under the cursor resolved",
		"d", "delete the comment under the cursor",
		"y", "export unresolved comments",
		"Y", "send unresolved comments to a running Claude Code session",
		"enter", "shift+enter", "esc", "ctrl+s",
		"claude sessions", "rescan running sessions",
	} {
		if !strings.Contains(help, want) {
			t.Fatalf("help missing %q:\n%s", want, help)
		}
	}
}

func TestEditorEnterSavesShiftEnterNewline(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.diffCur = 3
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("a")})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter, Alt: true})
	m = nm.(model)
	if !m.editor.open {
		t.Fatal("shift+enter should insert a newline, not save")
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("b")})
	m = nm.(model)
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = nm.(model)
	if m.editor.open {
		t.Fatal("enter should save and close the editor")
	}
	if c, ok := m.commentFor(0, 2); !ok || c.Text != "a\nb" {
		t.Fatalf("comment = %+v ok=%v", c, ok)
	}
}

func TestDiffFooterShowsHintAndCount(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	plain := stripANSI(m.viewDiff())
	for _, want := range []string{"i comment", "y export", "Y send"} {
		if !strings.Contains(plain, want) {
			t.Fatalf("diff footer missing %q:\n%s", want, plain)
		}
	}
	m.setComment(0, 2, "TWO", "note")
	m.rebuildDiffDisplay()
	if !strings.Contains(stripANSI(m.viewDiff()), "1 comments") {
		t.Fatal("diff footer missing comment count")
	}
}

func TestClaudePickerNavigationAndRescan(t *testing.T) {
	m := claudeTestModel(t)
	count := 3
	m.claudePage.discover = func(string) []claude.Session {
		sessions := make([]claude.Session, 0, count)
		for i := 0; i < count; i++ {
			sessions = append(sessions, claude.Session{PID: i + 1, SessionID: "s", Name: "s" + string(rune('a'+i)), Socket: "/tmp/x.sock", Token: "t"})
		}
		return sessions
	}
	m.claudePage.alive = func(claude.Session) bool { return true }
	m.claudePage.send = func(claude.Session, string) error { return nil }
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'Y'}})
	m = nm.(model)
	// G to the end, k up, g home, j down.
	for _, r := range []rune{'G', 'k', 'g', 'j'} {
		nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = nm.(model)
	}
	if m.claudePage.cursor != 1 {
		t.Fatalf("cursor = %d, want 1", m.claudePage.cursor)
	}
	// r rescans and picks up a changed list.
	count = 1
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	m = nm.(model)
	if len(m.claudePage.sessions) != 1 || m.claudePage.cursor != 0 {
		t.Fatalf("after rescan sessions=%d cursor=%d", len(m.claudePage.sessions), m.claudePage.cursor)
	}
	// l sends just like enter.
	nm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'l'}})
	if cmd == nil {
		t.Fatal("l should send to the selected session")
	}
	m = runCmd(nm.(model), cmd)
	if m.cur != pageDiff || !strings.Contains(m.notice, "sent 1 comments") {
		t.Fatalf("cur=%v notice=%q", m.cur, m.notice)
	}
}
