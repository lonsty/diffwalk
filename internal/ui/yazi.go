package ui

import (
	"fmt"
	"os/exec"

	tea "github.com/charmbracelet/bubbletea"
)

// yaziLookPath finds the yazi executable; it is a variable so tests can
// simulate a missing installation without touching PATH.
var yaziLookPath = exec.LookPath

// yaziMissingNotice is the status-bar text shown when yazi is not installed.
const yaziMissingNotice = "yazi not found · install yazi to browse all files"

// yaziDoneMsg reports that an ExecProcess-run yazi exited (err is nil on a
// clean exit).
type yaziDoneMsg struct{ err error }

// newYaziCmd builds the yazi command rooted at the repository directory. The
// resolved executable path is passed explicitly so it does not depend on PATH
// changes after the initial lookup.
func newYaziCmd(path, dir string) *exec.Cmd {
	cmd := exec.Command(path, dir)
	cmd.Dir = dir
	return cmd
}

// openYazi handles the v key on the tree and diff pages: it hands the
// terminal to yazi rooted at the repository so the user can browse every file
// in the current head, then returns to the unchanged diffwalk page when yazi
// exits. Without yazi installed it leaves the page alone and explains how to
// get the feature.
func (m model) openYazi() (tea.Model, tea.Cmd) {
	mm := m
	if m.repo == nil || m.repo.Dir == "" {
		mm.setNotice(yaziMissingNotice)
		return mm, nil
	}
	path, err := yaziLookPath("yazi")
	if err != nil || path == "" {
		mm.setNotice(yaziMissingNotice)
		return mm, nil
	}
	cmd := newYaziCmd(path, m.repo.Dir)
	return mm, tea.ExecProcess(cmd, func(err error) tea.Msg {
		return yaziDoneMsg{err: err}
	})
}

// treeYazi is the keymap handler for v on the file tree page.
func (m model) treeYazi(k string) (tea.Model, tea.Cmd) {
	return m.openYazi()
}

// diffYazi is the keymap handler for v on the diff page.
func (m model) diffYazi(k string) (tea.Model, tea.Cmd) {
	return m.openYazi()
}

// applyYaziDone handles the end of a yazi session: errors are reported in the
// status bar, and mouse reporting is turned back on because ExecProcess's
// terminal release disables it while RestoreTerminal does not re-enable it.
// The page, cursor, diff content and comments are left untouched.
func (m *model) applyYaziDone(msg yaziDoneMsg) tea.Cmd {
	m.setNotice(yaziDoneError(msg.err))
	if m.diffEditorOpen() {
		return nil
	}
	return func() tea.Msg { return tea.EnableMouseAllMotion() }
}

// yaziDoneError renders an exit error for diagnostics; kept separate so the
// message text is stable for tests and users.
func yaziDoneError(err error) string {
	if err == nil {
		return ""
	}
	return fmt.Sprintf("yazi failed: %v", err)
}
