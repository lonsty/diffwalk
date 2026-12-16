package ui

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/claude"
)

// claudeState is the state of the Claude session picker page.
type claudeState struct {
	sessions []claude.Session
	cursor   int
	offset   int
	sending  bool
	err      string
	clickRow int
	lastClk  int64
	// discover overrides claude.DefaultSessions in tests; nil uses the real
	// session registry.
	discover func(currentCWD string) []claude.Session
	// send overrides claude.Send in tests.
	send func(claude.Session, string) error
	// alive overrides claude.Alive in tests.
	alive func(claude.Session) bool
}

// claudeSentMsg reports the outcome of an async send.
type claudeSentMsg struct {
	name string
	err  error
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

// openClaudePicker opens the session picker when there are comments to send.
func (m model) openClaudePicker() (tea.Model, tea.Cmd) {
	if m.unresolvedCommentCount() == 0 {
		m.notice = "no comments to send"
		return m, nil
	}
	if !m.claudePage.sending {
		m.prevPage = m.cur
	}
	m.claudePage.sessions = m.claudeSessions()
	m.claudePage.cursor = 0
	m.claudePage.offset = 0
	m.claudePage.err = ""
	m.claudePage.clickRow = -1
	m.claudePage.lastClk = 0
	m.cur = pageClaude
	return m, nil
}

// closeClaudePicker closes the picker. A send already in flight still reports
// its result, but no longer changes the page the user moved on to.
func (m model) closeClaudePicker() (tea.Model, tea.Cmd) {
	m.cur = m.prevPage
	return m, nil
}

// claudeViewport describes the picker page's visible window: a root/header
// line plus the session rows.
func (m model) claudeViewport() viewport {
	prefix := 0 // the "running Claude sessions" header line
	if len(m.claudePage.sessions) > 0 {
		prefix = 1
		if m.claudePage.err != "" {
			prefix++
		}
	}
	return viewport{height: m.bodyHeight(), prefix: prefix}
}

func (m *model) syncClaudeViewport() {
	vp := m.claudeViewport()
	s := &m.claudePage
	s.offset = vp.top(s.offset, s.cursor, len(s.sessions))
}

func (m *model) rescanClaude() {
	s := &m.claudePage
	s.sessions = m.claudeSessions()
	s.cursor = clamp(s.cursor, 0, max(0, len(s.sessions)-1))
	s.offset = 0
	s.err = ""
}

// sendToSelected returns the async command that writes the comments copy and
// sends the export text to the selected session.
func (m *model) sendToSelected() tea.Cmd {
	s := &m.claudePage
	if s.sending || len(s.sessions) == 0 {
		return nil
	}
	sess := s.sessions[clamp(s.cursor, 0, len(s.sessions)-1)]
	text, ok := m.exportText()
	if !ok {
		s.err = "no comments to send"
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
		return claudeSentMsg{name: name, err: err}
	}
}

func (m model) updateClaudePicker(k string) (tea.Model, tea.Cmd) {
	s := &m.claudePage
	switch k {
	case "up", "k":
		if s.cursor > 0 {
			s.cursor--
		}
	case "down", "j":
		if s.cursor < len(s.sessions)-1 {
			s.cursor++
		}
	case "home", "g":
		s.cursor = 0
	case "end", "G":
		s.cursor = max(0, len(s.sessions)-1)
	case "enter", "l", "right":
		if s.sending {
			return m, nil
		}
		if cmd := m.sendToSelected(); cmd != nil {
			return m, cmd
		}
		return m, nil
	case "r":
		if !s.sending {
			m.rescanClaude()
		}
		return m, nil
	case "esc", "q", "h", "left":
		return m.closeClaudePicker()
	case "?":
		m.showHelp = true
		m.helpOff = 0
		return m, nil
	}
	return m, nil
}

func (m model) viewClaudePicker() string {
	bodyH := m.bodyHeight()
	w := m.width
	s := &m.claudePage
	vp := m.claudeViewport()
	start := vp.top(s.offset, s.cursor, len(s.sessions))

	lines := make([]string, 0, bodyH)
	root := " " + bold(fg(m.theme.Accent, "running Claude sessions"))
	lines = append(lines, fill(root, w))
	if s.err != "" {
		lines = append(lines, fill("   "+fg(m.theme.Deleted, s.err), w))
	}
	if len(s.sessions) == 0 {
		lines = append(lines, centerBlock([]string{
			fg(m.theme.Body, "no running Claude sessions"),
			fg(m.theme.Dim, "only sessions already open in Claude Code can receive comments"),
			fg(m.theme.Faint, "r rescan · esc back"),
		}, w, max(1, bodyH-len(lines)))...)
	}
	for i := start; i < len(s.sessions) && len(lines) < bodyH; i++ {
		lines = append(lines, m.renderClaudeRow(s.sessions[i], i == s.cursor, m.hoverRow == i+1, w))
	}
	for len(lines) < bodyH {
		lines = append(lines, "")
	}

	stats := fmt.Sprintf("%d sessions", len(s.sessions))
	if s.sending {
		stats = "sending…"
	}
	title := m.pageTitle("claude", stats)
	right := m.titleRight()
	hint := "↑↓ move  ⏎ send  r rescan  esc cancel"
	pos := ""
	if len(s.sessions) > 0 {
		end := min(start+vp.listRows(), len(s.sessions))
		pos = fmt.Sprintf(" %d/%d · rows %d-%d ", s.cursor+1, len(s.sessions), start+1, end)
	}
	return m.scaffold(title, right, strings.Join(lines, "\n"), hint, pos)
}

func (m model) renderClaudeRow(sess claude.Session, selected, hovered bool, width int) string {
	var b lineBuilder
	b.add(fg(m.theme.Accent, " "+sess.DisplayName()))
	b.add("  ")
	status := sess.Status
	if status == "" {
		status = "unknown"
	}
	if !sess.Sendable() {
		status += " (not sendable)"
	}
	b.add(fg(m.theme.Dim, status))
	if sess.CWD != "" {
		b.add("  " + fg(m.theme.Faint, shortHome(sess.CWD)))
	}
	line := b.String()
	if pad := width - b.Width(); pad > 0 {
		line += strings.Repeat(" ", pad)
	}
	return withHover(line, selected, hovered, m.theme)
}

// handleClaudeMouse implements click, double-click and wheel on the session
// picker.
func (m model) handleClaudeMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	s := &m.claudePage
	isPress := msg.Action == tea.MouseActionPress
	if isPress && msg.Button == tea.MouseButtonWheelDown {
		s.cursor = min(s.cursor+3, max(0, len(s.sessions)-1))
		return m, nil
	}
	if isPress && msg.Button == tea.MouseButtonWheelUp {
		s.cursor = max(0, s.cursor-3)
		return m, nil
	}
	if !isPress || msg.Button != tea.MouseButtonLeft {
		return m, nil
	}
	vp := m.claudeViewport()
	top := vp.top(s.offset, s.cursor, len(s.sessions))
	row := m.listIndexAt(msg.Y, vp, top, len(s.sessions))
	if row < 0 {
		return m, nil
	}
	if row == s.clickRow && s.lastClk > 0 &&
		time.Since(time.UnixMilli(s.lastClk)) < doubleClickMs*time.Millisecond {
		s.cursor = row
		s.clickRow = -1
		if s.sending {
			return m, nil
		}
		if cmd := m.sendToSelected(); cmd != nil {
			return m, cmd
		}
		return m, nil
	}
	s.clickRow = row
	s.lastClk = time.Now().UnixMilli()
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
		m.notice = fmt.Sprintf("send to %s failed: %v", msg.name, msg.err)
		return m, nil
	}
	// The copy path is part of the send contract; report it in the notice.
	note := fmt.Sprintf("sent %d comments to %s", m.unresolvedCommentCount(), msg.name)
	if p := m.commentsCopyPath(); p != "" {
		note += " · copy: " + shortHome(p)
	}
	m.notice = note
	return m, nil
}

// hoverClaudeAt updates hover state for the session picker.
func (m model) hoverClaudeAt(msg tea.MouseMsg) model {
	s := &m.claudePage
	if len(s.sessions) == 0 {
		return m
	}
	vp := m.claudeViewport()
	top := vp.top(s.offset, s.cursor, len(s.sessions))
	if idx := m.listIndexAt(msg.Y, vp, top, len(s.sessions)); idx >= 0 {
		m.hoverRow = idx + 1
	}
	return m
}
