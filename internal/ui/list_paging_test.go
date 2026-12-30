package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/claude"
)

func halfPageModel(n int) model {
	m := syntheticModel(n)
	m.width, m.height = 100, 16 // bodyHeight 12, tree prefix 1 => listRows 11, half 5
	return m
}

func TestTreeHalfPageMovesAndClamps(t *testing.T) {
	m := halfPageModel(40)
	m.cur = pageTree
	m.cursor = 0
	m.syncViewport()
	// PgDn moves half the visible rows and keeps the cursor visible.
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyPgDown})
	m = nm.(model)
	if m.cursor != 5 {
		t.Fatalf("PgDn cursor = %d, want 5", m.cursor)
	}
	if m.offset > m.cursor || m.cursor >= m.offset+m.treeViewport().listRows() {
		t.Fatalf("cursor %d not visible in offset %d rows %d", m.cursor, m.offset, m.treeViewport().listRows())
	}
	// Ctrl+D is the same step.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlD})
	m = nm.(model)
	if m.cursor != 10 {
		t.Fatalf("Ctrl+D cursor = %d, want 10", m.cursor)
	}
	// Ctrl+U / PgUp go back.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlU})
	m = nm.(model)
	if m.cursor != 5 {
		t.Fatalf("Ctrl+U cursor = %d, want 5", m.cursor)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyPgUp})
	m = nm.(model)
	if m.cursor != 0 {
		t.Fatalf("PgUp cursor = %d, want 0", m.cursor)
	}
	// PgUp at the top clamps at 0.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyPgUp})
	m = nm.(model)
	if m.cursor != 0 {
		t.Fatalf("PgUp at top cursor = %d, want 0", m.cursor)
	}
	// PgDn at the bottom clamps at the last row.
	m.cursor = len(m.rows) - 1
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyPgDown})
	m = nm.(model)
	if m.cursor != len(m.rows)-1 {
		t.Fatalf("PgDn at end cursor = %d, want %d", m.cursor, len(m.rows)-1)
	}
}

func TestTreeHalfPageEmptyNoop(t *testing.T) {
	m := testModel(0)
	m.cur = pageTree
	m.cursor = 0
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyPgDown})
	m = nm.(model)
	if m.cursor != 0 {
		t.Fatalf("empty tree PgDn cursor = %d, want 0", m.cursor)
	}
}

func TestRepoPickerHalfPage(t *testing.T) {
	m, _ := repoPickerModel(t)
	// Build enough synthetic rows to page through.
	for i := 0; i < 40; i++ {
		m.rps.rows = append(m.rps.rows, m.rps.rows[0])
	}
	m.rps.rows = m.rps.rows[:50]
	m.rps.cursor = 0
	m.width, m.height = 100, 16
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyPgDown})
	m = nm.(model)
	if want := m.repoViewport().halfRows(); m.rps.cursor != want {
		t.Fatalf("repo PgDn cursor = %d, want %d", m.rps.cursor, want)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlU})
	m = nm.(model)
	if m.rps.cursor != 0 {
		t.Fatalf("repo Ctrl+U cursor = %d, want 0", m.rps.cursor)
	}
	m.rps.cursor = 49
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyPgDown})
	m = nm.(model)
	if m.rps.cursor != 49 {
		t.Fatalf("repo PgDn at end cursor = %d, want 49", m.rps.cursor)
	}
}

func TestClaudePickerHalfPage(t *testing.T) {
	m := claudeFilterModel(t)
	sessions := make([]claude.Session, 0, 30)
	for i := 0; i < 30; i++ {
		sessions = append(sessions, claude.Session{
			PID: i + 1, SessionID: "s-" + itoa(i), Name: "s" + itoa(i),
			CWD: "/work/a", Status: "idle", Socket: "/tmp/" + itoa(i) + ".sock", Token: "tok",
		})
	}
	m.claudePage.discover = func(string) []claude.Session { return sessions }
	m.claudePage.sessions = sessions
	m.width, m.height = 100, 16
	m.claudePage.cursor = 0
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyPgDown})
	m = nm.(model)
	if want := m.claudeViewport().halfRows(); m.claudePage.cursor != want {
		t.Fatalf("claude PgDn cursor = %d, want %d", m.claudePage.cursor, want)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyPgUp})
	m = nm.(model)
	if m.claudePage.cursor != 0 {
		t.Fatalf("claude PgUp cursor = %d, want 0", m.claudePage.cursor)
	}
	m.claudePage.cursor = len(sessions) - 1
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlD})
	m = nm.(model)
	if m.claudePage.cursor != len(sessions)-1 {
		t.Fatalf("claude Ctrl+D at end cursor = %d, want %d", m.claudePage.cursor, len(sessions)-1)
	}
}

func TestPickerHalfPageBothColumns(t *testing.T) {
	m := openPickerModel(t)
	m.width, m.height = 100, 16
	// Commit column is focused on open.
	for i := 0; i < 30; i++ {
		m.picker.commits = append(m.picker.commits, m.picker.commits[0])
	}
	m.picker.ccursor = 0
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyPgDown})
	m = nm.(model)
	if want := max(1, m.pickerViewport().listRows()/2); m.picker.ccursor != want {
		t.Fatalf("commit column PgDn cursor = %d, want %d", m.picker.ccursor, want)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyPgUp})
	m = nm.(model)
	if m.picker.ccursor != 0 {
		t.Fatalf("commit column PgUp cursor = %d, want 0", m.picker.ccursor)
	}
	// Branch column: Tab switches focus and paging reloads commits.
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m = nm.(model)
	if m.picker.col != 0 {
		t.Fatalf("Tab col = %d, want 0", m.picker.col)
	}
	for i := 0; i < 30; i++ {
		m.picker.branches = append(m.picker.branches, m.picker.branches[0])
	}
	m.picker.bcursor = 0
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyPgDown})
	m = nm.(model)
	if want := max(1, m.pickerViewport().listRows()/2); m.picker.bcursor != want {
		t.Fatalf("branch column PgDn cursor = %d, want %d", m.picker.bcursor, want)
	}
	nm, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlU})
	m = nm.(model)
	if m.picker.bcursor != 0 {
		t.Fatalf("branch column Ctrl+U cursor = %d, want 0", m.picker.bcursor)
	}
}

func TestPickerHalfPageNoMovementKeepsCommits(t *testing.T) {
	m := openPickerModel(t)
	m.width, m.height = 100, 16
	for i := 0; i < 30; i++ {
		m.picker.commits = append(m.picker.commits, m.picker.commits[0])
	}
	m.picker.col = 0
	m.picker.bcursor = 0
	m.picker.ccursor = 12
	nm, _ := m.Update(tea.KeyMsg{Type: tea.KeyPgUp})
	m = nm.(model)
	if m.picker.bcursor != 0 {
		t.Fatalf("bcursor = %d, want 0", m.picker.bcursor)
	}
	if m.picker.ccursor != 12 {
		t.Fatalf("commit cursor lost on no-op branch PgUp: %d, want 12", m.picker.ccursor)
	}
}
