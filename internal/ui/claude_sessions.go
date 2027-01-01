package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/claude"
)

// claudeState is the state of the Claude session picker page.
type claudeState struct {
	sessions     []claude.Session
	cursor       int
	offset       int
	sending      bool
	err          string
	filterMode   bool   // filter input is active
	filter       string // case-insensitive substring query over name/CWD/session id
	filterCursor int    // rune cursor in the filter input
	// filterAnchorCursor/filterAnchorPID remember the selected session when
	// the filter was entered so clearing the filter returns to it.
	filterAnchorCursor int
	filterAnchorPID    int
	filterAnchorOK     bool
	// discover overrides claude.DefaultSessions in tests; nil uses the real
	// session registry.
	discover func(currentCWD string) []claude.Session
	// send overrides claude.Send in tests.
	send func(claude.Session, string) error
	// alive overrides claude.Alive in tests.
	alive func(claude.Session) bool
	// filtered marks the pending send text as the comments overview's
	// filtered visible set (Y pressed on the overview with a filter active);
	// it survives an overview jump so a diff opened from the filtered list
	// keeps sending the filtered set until the picker closes.
	filtered bool
}

// claudeSentMsg reports the outcome of an async send.
type claudeSentMsg struct {
	name     string
	err      error
	count    int  // comments sent (the filtered visible count when filtered)
	filtered bool // the send used the overview's filtered visible set
	skipped  string
}

// claudeVisibleSessions returns the displayed session list: every session
// when no filter is kept, otherwise the sessions matching the filter in the
// original order. All rendering, navigation and the send target read this
// list so they always agree.
func (m model) claudeVisibleSessions() []claude.Session {
	s := m.claudePage
	if !m.claudeFilterActive() {
		return s.sessions
	}
	out := make([]claude.Session, 0, len(s.sessions))
	for _, sess := range s.sessions {
		if sess.MatchQuery(s.filter) {
			out = append(out, sess)
		}
	}
	return out
}

// claudeSessions loads the running Claude sessions, using the injectable
// discover function when present.
func (m model) claudeSessions() []claude.Session {
	cwd := ""
	if m.repo != nil {
		cwd = m.repo.Dir
	}
	discover := m.claudePage.discover
	if discover == nil {
		discover = claude.DefaultSessions
	}
	return discover(cwd)
}

// openClaudePicker opens the session picker when there are active comments
// to send.
func (m model) openClaudePicker() (tea.Model, tea.Cmd) {
	// The overview's filtered visible set applies only when Y is pressed on
	// the overview itself; a diff opened from a filtered overview (prevPage
	// == pageComments via the jump) still sends the normal open comments.
	fromOverview := m.cur == pageComments && m.overviewFilterActive()
	if fromOverview {
		if !m.overviewHasVisible() {
			m.setNotice("no visible comments to send")
			return m, nil
		}
	} else if m.rangeCommentCounts().Open == 0 {
		m.setNotice(m.noActiveNotice() + " to send")
		return m, nil
	}
	m.claudePage.filtered = fromOverview
	if !m.claudePage.sending {
		// A diff opened from the comments overview returns to that opener
		// after the picker closes, matching the diff back step.
		if m.cur == pageDiff && m.diffFromOverview {
			m.prevPage = pageComments
		} else {
			m.prevPage = m.cur
		}
	}
	m.claudePage.sessions = m.claudeSessions()
	m.claudePage.cursor = 0
	m.claudePage.offset = 0
	m.claudePage.err = ""
	m.claudePage.filterMode = false
	m.claudePage.filter = ""
	m.claudePage.filterCursor = 0
	m.resetTransient()
	m.listClick.reset()
	m.cur = pageClaude
	return m, nil
}

// closeClaudePicker closes the picker. A send already in flight still reports
// its result, but no longer changes the page the user moved on to.
func (m model) closeClaudePicker() (tea.Model, tea.Cmd) {
	m.claudePage.filtered = false
	if m.prevPage == pageComments && m.cur == pageClaude {
		// Returning to the overview from the picker does not pass through
		// closeDiff; clear the diff-origin flag and restore the selection.
		m.diffFromOverview = false
	}
	m.listClick.reset()
	m.claudePage.filterMode = false
	m.claudePage.filter = ""
	m.claudePage.filterCursor = 0
	m.claudePage.filterAnchorOK = false
	m.claudePage.filterAnchorPID = 0
	m.cur = m.prevPage
	return m, nil
}

// claudeViewport describes the picker page's visible window: session rows
// fill the body (the heading is not repeated there).
func (m model) claudeViewport() viewport {
	return viewport{height: m.bodyHeight(), prefix: 0}
}

func (m *model) syncClaudeViewport() {
	vp := m.claudeViewport()
	s := &m.claudePage
	s.offset = vp.top(s.offset, s.cursor, len(m.claudeVisibleSessions()))
}

func (m *model) rescanClaude() {
	s := &m.claudePage
	s.sessions = m.claudeSessions()
	// The kept filter stays and applies to the refreshed list.
	s.cursor = clamp(s.cursor, 0, max(0, len(m.claudeVisibleSessions())-1))
	s.offset = 0
	s.err = ""
}

// sendToSelected returns the async command that writes the comments copy and
// sends the export text to the selected session.
func (m *model) sendToSelected() tea.Cmd {
	s := &m.claudePage
	visible := m.claudeVisibleSessions()
	if s.sending || len(visible) == 0 {
		return nil
	}
	sess := visible[clamp(s.cursor, 0, len(visible)-1)]
	var text string
	var ok bool
	count, filtered := 0, false
	skipped := ""
	if s.filtered {
		text, ok = m.overviewFilteredText()
		if ok {
			count, filtered = len(m.commentsVisibleCached()), true
		} else {
			s.err = "no visible comments to send"
		}
	} else {
		text, ok = m.exportText()
		if ok {
			count = m.rangeCommentCounts().Open
			resolved, outdated := m.skippedCommentCounts()
			skipped = skipSummary(resolved, outdated)
		} else {
			s.err = m.noActiveNotice() + " to send"
		}
	}
	if !ok {
		return nil
	}
	s.sending = true
	s.err = ""
	m.exported = text
	send := s.send
	if send == nil {
		send = claude.Send
	}
	alive := s.alive
	if alive == nil {
		alive = claude.Alive
	}
	name := sess.DisplayName()
	// The copy write and the socket send run together in the async command
	// so a slow or hung endpoint never blocks the UI. The copy is written
	// first and kept even if the send fails.
	return func() tea.Msg {
		copyPath, copyErr := m.writeCommentsCopy(text)
		var err error
		if !sess.Sendable() {
			err = fmt.Errorf("session is not sendable (missing protocol fields or key)")
		} else if alive(sess) {
			err = send(sess, text)
		} else {
			err = fmt.Errorf("session is no longer running")
		}
		if err == nil && copyErr != nil {
			err = fmt.Errorf("sent, but saving %s failed: %v", shortHome(copyPath), copyErr)
		}
		return claudeSentMsg{name: name, err: err, count: count, filtered: filtered, skipped: skipped}
	}
}

// updateClaudePicker dispatches a Claude-session-picker key through the
// keymap table.
func (m model) updateClaudePicker(k string) (tea.Model, tea.Cmd) {
	nm, cmd, _ := m.dispatchContext(ctxClaude, k)
	return nm, cmd
}

func (m model) claudeMove(k string) (tea.Model, tea.Cmd) {
	s := &m.claudePage
	switch k {
	case "up", "k":
		if s.cursor > 0 {
			s.cursor--
		}
	case "down", "j":
		if s.cursor < len(m.claudeVisibleSessions())-1 {
			s.cursor++
		}
	case "home", "g":
		s.cursor = 0
	case "end", "G":
		s.cursor = max(0, len(m.claudeVisibleSessions())-1)
	}
	return m, nil
}

// claudeHalfPage moves the Claude session cursor half a visible page up or
// down (PgUp/Ctrl+U, PgDn/Ctrl+D) within the visible (filtered) sessions.
func (m model) claudeHalfPage(k string) (tea.Model, tea.Cmd) {
	vis := m.claudeVisibleSessions()
	if len(vis) == 0 {
		return m, nil
	}
	delta := m.claudeViewport().halfRows()
	if k == "pgup" || k == "ctrl+u" {
		delta = -delta
	}
	m.claudePage.cursor = clamp(m.claudePage.cursor+delta, 0, len(vis)-1)
	m.syncClaudeViewport()
	return m, nil
}

// claudeStartFilter enters the filter input, keeping any existing query so
// pressing / again edits it (the tree/repo filter behavior). The selected
// session is remembered so clearing the filter returns to it.
func (m model) claudeStartFilter(k string) (tea.Model, tea.Cmd) {
	s := &m.claudePage
	if !s.filterAnchorOK {
		s.filterAnchorCursor = s.cursor
		s.filterAnchorOK = true
		vis := m.claudeVisibleSessions()
		if s.cursor >= 0 && s.cursor < len(vis) {
			s.filterAnchorPID = vis[s.cursor].PID
		} else {
			s.filterAnchorPID = 0
		}
	}
	s.filterMode = true
	s.filterCursor = len([]rune(s.filter))
	s.cursor, s.offset = 0, 0
	return m, nil
}

// clearClaudeFilter clears the kept query and the input state, restoring the
// session selected when the filter started (by PID, falling back to the
// remembered row).
func (m *model) clearClaudeFilter() {
	s := &m.claudePage
	s.filterMode = false
	s.filter = ""
	s.filterCursor = 0
	if s.filterAnchorOK {
		vis := m.claudeVisibleSessions()
		row := clamp(s.filterAnchorCursor, 0, max(0, len(vis)-1))
		if s.filterAnchorPID != 0 {
			for i, sess := range vis {
				if sess.PID == s.filterAnchorPID {
					row = i
					break
				}
			}
		}
		s.cursor = row
		s.offset = 0
		s.filterAnchorOK = false
		s.filterAnchorPID = 0
	}
}

// claudeFilterActive reports whether a non-blank filter query is in effect
// (an all-whitespace query behaves like no filter).
func (m model) claudeFilterActive() bool {
	return strings.TrimSpace(m.claudePage.filter) != ""
}

func (m model) claudeSend(k string) (tea.Model, tea.Cmd) {
	if m.claudePage.sending {
		return m, nil
	}
	if cmd := m.sendToSelected(); cmd != nil {
		return m, cmd
	}
	return m, nil
}

func (m model) claudeRescan(k string) (tea.Model, tea.Cmd) {
	if !m.claudePage.sending {
		m.rescanClaude()
	}
	return m, nil
}

func (m model) viewClaudePicker() string {
	bodyH := m.bodyHeight()
	w := m.width
	s := &m.claudePage
	visible := m.claudeVisibleSessions()
	vp := m.claudeViewport()
	start := vp.clamp(s.offset, len(visible))

	lines := make([]string, 0, bodyH)
	if len(visible) == 0 {
		// Empty state is centred in the body like every other page. While the
		// filter input is active r/esc edit the query instead of rescanning or
		// leaving, so the hint names the input keys.
		if m.claudeFilterActive() && len(s.sessions) > 0 {
			hint := "Esc clear filter · r rescan"
			if s.filterMode {
				hint = "type to filter · ⏎ keep · esc clear"
			}
			lines = append(lines, centerBlock([]string{
				fg(m.theme.Body, "no sessions match \""+s.filter+"\""),
				fg(m.theme.Faint, hint),
			}, w, bodyH)...)
		} else {
			hint := "r rescan · esc back"
			if m.claudeFilterActive() {
				hint = "esc clear filter · r rescan"
			}
			lines = append(lines, centerBlock([]string{
				fg(m.theme.Body, "no running Claude sessions"),
				fg(m.theme.Dim, "only sessions already open in Claude Code can receive comments"),
				fg(m.theme.Faint, hint),
			}, w, bodyH)...)
		}
	}
	for i := start; i < len(visible) && len(lines) < bodyH; i++ {
		lines = append(lines, m.renderClaudeRow(visible[i], i == s.cursor, m.hoverRow == i+1, w))
	}
	for len(lines) < bodyH {
		lines = append(lines, "")
	}

	return m.scaffoldLines(lines)
}

func (m model) renderClaudeRow(sess claude.Session, selected, hovered bool, width int) string {
	bg := highlightBg(m.theme, selected, hovered)
	var b lineBuilder
	b.prealloc(width)
	if bg != "" {
		b.highlighted(bg)
	}
	q := strings.TrimSpace(m.claudePage.filter)
	// When a filter is active and the unnamed session's short display name
	// matched only a term that falls outside it (a later session-id slice),
	// show the full ID so the highlighted match is visible in the row.
	label := sess.DisplayName()
	if q != "" && strings.TrimSpace(sess.Name) == "" && sess.SessionID != "" && label == sess.SessionID[:min(8, len(sess.SessionID))] {
		if !matchesQueryTerms(strings.ToLower(label), queryTerms(q)) && matchesQueryTerms(strings.ToLower(sess.SessionID), queryTerms(q)) {
			label = sess.SessionID
		}
	}
	if q != "" {
		b.add(" ")
		b.writeMatchText(m.theme.Accent, false, m.theme.Accent, label, queryMatchSpans(label, q))
	} else {
		b.addColored(m.theme.Accent, " "+label)
	}
	b.add("  ")
	status := sess.Status
	if status == "" {
		status = "unknown"
	}
	if !sess.Sendable() {
		status += " (not sendable)"
	}
	b.addColored(m.theme.Dim, status)
	if sess.CWD != "" {
		cwd := shortHome(sess.CWD)
		if strings.IndexByte(cwd, '\033') >= 0 {
			b.add("  " + fg(m.theme.Faint, cwd))
		} else {
			b.add("  ")
			if q != "" {
				b.writeMatchText(m.theme.Faint, false, m.theme.Accent, cwd, queryMatchSpans(cwd, q))
			} else {
				b.addColored(m.theme.Faint, cwd)
			}
		}
	}
	return b.StringPadded(width)
}

// handleClaudeMouse implements click, double-click and wheel on the session
// picker.
func (m model) handleClaudeMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	s := &m.claudePage
	isPress := msg.Action == tea.MouseActionPress
	visible := len(m.claudeVisibleSessions())
	if isPress && msg.Button == tea.MouseButtonWheelDown {
		vp := m.claudeViewport()
		s.offset = vp.scroll(s.offset, visible, 3)
		return m, nil
	}
	if isPress && msg.Button == tea.MouseButtonWheelUp {
		vp := m.claudeViewport()
		s.offset = vp.scroll(s.offset, visible, -3)
		return m, nil
	}
	if !isPress || msg.Button != tea.MouseButtonLeft {
		return m, nil
	}
	vp := m.claudeViewport()
	top := vp.clamp(s.offset, visible)
	row := m.listIndexAt(msg.Y, vp, top, visible)
	if row < 0 {
		return m, nil
	}
	if m.listClick.hit(row, clickNow()) {
		s.cursor = row
		if s.sending {
			return m, nil
		}
		if cmd := m.sendToSelected(); cmd != nil {
			return m, cmd
		}
		return m, nil
	}
	s.cursor = row
	return m, nil
}

// handleClaudeSent applies the result of an async send.
func (m model) handleClaudeSent(msg claudeSentMsg) (tea.Model, tea.Cmd) {
	m.claudePage.sending = false
	if m.cur == pageClaude {
		m.cur = m.prevPage
	}
	if msg.err != nil {
		m.setNotice(fmt.Sprintf("send to %s failed: %v", msg.name, msg.err))
		return m, nil
	}
	// The copy path is part of the send contract; report it in the notice.
	note := fmt.Sprintf("sent %s to %s", countNoun(msg.count, "comment"), msg.name) + msg.skipped
	if msg.filtered {
		note += " (filtered)"
	}
	if p := m.commentsCopyPath(); p != "" {
		note += " · copy: " + shortHome(p)
	}
	m.setNotice(note)
	return m, nil
}

// hoverClaudeAt updates hover state for the session picker.
func (m model) hoverClaudeAt(msg tea.MouseMsg) model {
	s := &m.claudePage
	visible := len(m.claudeVisibleSessions())
	if visible == 0 {
		return m
	}
	vp := m.claudeViewport()
	top := vp.clamp(s.offset, visible)
	if idx := m.listIndexAt(msg.Y, vp, top, visible); idx >= 0 {
		m.hoverRow = idx + 1
	}
	return m
}
