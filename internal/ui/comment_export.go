package ui

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/lonsty/diffwalk/internal/comment"
)

// comment_export.go holds comment export: clipboard OSC 52, the
// .git/diffwalk/comments.md copy, send text and the skip/no-open notices.

// clipboardSequence returns the OSC 52 sequence that writes text to the system
// clipboard. Inside tmux the sequence is wrapped in tmux's DCS passthrough
// form so it reaches the outer terminal.
func clipboardSequence(text string) string {
	seq := ansi.SetSystemClipboard(text)
	if os.Getenv("TMUX") != "" {
		return "\x1bPtmux;\x1b" + seq + "\x1b\\"
	}
	return seq
}

// commentsCopyPath is where the exported comments Markdown is saved.
func (m model) commentsCopyPath() string {
	if m.commentsDir != "" {
		return filepath.Join(m.commentsDir, "comments.md")
	}
	if m.repo == nil {
		return ""
	}
	return filepath.Join(m.repo.GitDir(), "diffwalk", "comments.md")
}

// writeCommentsCopy writes text to the git-dir copy atomically.
func (m model) writeCommentsCopy(text string) (string, error) {
	path := m.commentsCopyPath()
	if path == "" {
		return "", fmt.Errorf("no repository for comments copy")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return path, err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(text), 0o644); err != nil {
		return path, err
	}
	if err := os.Rename(tmp, path); err != nil {
		return path, err
	}
	return path, nil
}

// exportableComments returns a copy of the current range's active unresolved
// comments, keyed by path and id. Outdated and resolved comments are skipped.
func (m model) exportableComments() map[string]map[string]Comment {
	out := map[string]map[string]Comment{}
	for path, byFile := range m.comments {
		for id, c := range byFile {
			if c.Resolved || m.isOutdated(path, id) {
				continue
			}
			if out[path] == nil {
				out[path] = map[string]Comment{}
			}
			out[path][id] = c
		}
	}
	return out
}

// skippedCommentCounts returns how many resolved and outdated comments the
// current range skips on export/send, using the disjoint three-type counts:
// resolved only counts non-outdated resolved comments and outdated counts all
// outdated comments (including resolved outdated ones).
func (m model) skippedCommentCounts() (resolved, outdated int) {
	c := m.rangeCommentCounts()
	return c.Resolved, c.Outdated
}

// skipSummary renders " (M resolved, K outdated skipped)" for notices.
func skipSummary(resolved, outdated int) string {
	var parts []string
	if resolved > 0 {
		parts = append(parts, fmt.Sprintf("%d resolved", resolved))
	}
	if outdated > 0 {
		parts = append(parts, fmt.Sprintf("%d outdated", outdated))
	}
	if len(parts) == 0 {
		return ""
	}
	return " (" + strings.Join(parts, ", ") + " skipped)"
}

// noActiveNotice explains why export/send has nothing to do, using the
// three-type vocabulary (open / resolved / outdated).
func (m model) noActiveNotice() string {
	c := m.rangeCommentCounts()
	if c.Total() == 0 {
		return "no comments"
	}
	if c.Open == 0 && c.Outdated > 0 {
		return fmt.Sprintf("no open comments (%d outdated)", c.Outdated)
	}
	return "no open comments"
}

// exportText builds the current range's export text and reports whether any
// open (active unresolved) comments exist.
func (m model) exportText() (string, bool) {
	if m.rangeCommentCounts().Open == 0 {
		return "", false
	}
	repoName := m.projectName()
	// Export the scope the loaded comments belong to (displayScope), so the
	// header and list-with hint always match the comment bodies below even if
	// an async reload is still pending.
	return comment.Format(repoName, m.displayScope(), m.base, m.head, m.compare, m.exportableComments()), true
}

// overviewFilterActive reports whether the comments overview has a text or
// state filter narrowing its visible rows.
func (m model) overviewFilterActive() bool {
	return m.commentFilterActive() || m.commentsPage.stateFilter != commentsFilterAll
}

// overviewFilteredText builds the export text of the comments overview's
// visible rows while a text or state filter is active; ok is false when the
// filtered visible set is empty. Resolved rows stay rendered when the state
// filter admits them.
func (m model) overviewFilteredText() (text string, ok bool) {
	vis := m.commentsVisibleCached()
	if len(vis) == 0 {
		return "", false
	}
	selected := map[string]map[string]Comment{}
	includeResolved := false
	for _, row := range vis {
		if selected[row.path] == nil {
			selected[row.path] = map[string]Comment{}
		}
		selected[row.path][row.c.ID] = row.c
		if row.c.Resolved {
			includeResolved = true
		}
	}
	opts := comment.FormatOptions{IncludeResolved: includeResolved}
	return comment.FormatWithOptions(m.projectName(), m.displayScope(), m.base, m.head, m.compare, selected, opts), true
}

// overviewHasVisible reports whether the comments overview has at least one
// visible row under its active text/state filter.
func (m model) overviewHasVisible() bool {
	return len(m.commentsVisibleCached()) > 0
}

// exportComments copies all comments to the clipboard (OSC 52), writes the
// git-dir copy, and sets the notice. On the comments overview with a text or
// state filter active, only the visible rows are exported.
func (m *model) exportComments() {
	if m.cur == pageComments && m.overviewFilterActive() {
		text, ok := m.overviewFilteredText()
		if !ok {
			m.setNotice("no visible comments to export")
			return
		}
		n := len(m.commentsVisibleCached())
		out := m.clipOut
		if out == nil {
			out = os.Stdout
		}
		_, _ = io.WriteString(out, clipboardSequence(text))
		path, err := m.writeCommentsCopy(text)
		m.exported = text
		if err != nil {
			m.setNotice(fmt.Sprintf("exported %s (filtered) to clipboard; copy failed: %v", countNoun(n, "comment"), err))
			return
		}
		m.setNotice("exported " + countNoun(n, "comment") + " (filtered) → " + shortHome(path))
		return
	}
	text, ok := m.exportText()
	if !ok {
		m.setNotice(m.noActiveNotice() + " to export")
		return
	}
	n := m.rangeCommentCounts().Open
	resolved, outdated := m.skippedCommentCounts()
	out := m.clipOut
	if out == nil {
		out = os.Stdout
	}
	_, _ = io.WriteString(out, clipboardSequence(text))
	path, err := m.writeCommentsCopy(text)
	m.exported = text
	if err != nil {
		m.setNotice(fmt.Sprintf("exported %s to clipboard; copy failed: %v", countNoun(n, "comment"), err))
		return
	}
	note := "exported " + countNoun(n, "comment") + skipSummary(resolved, outdated)
	m.setNotice(note + " → " + shortHome(path))
}
