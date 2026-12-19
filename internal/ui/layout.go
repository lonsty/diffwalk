package ui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/lonsty/diffwalk/internal/git"
)

const (
	hdrH  = 2 // header (title + quick block + refs) + rule
	footH = 2 // rule + footer
)

func (m model) bodyHeight() int {
	h := m.height - hdrH - footH
	if h < 1 {
		h = 1
	}
	return h
}

func (m model) View() string {
	if m.quit {
		return ""
	}
	if m.width == 0 {
		return "loading…"
	}
	if view := m.pageSpec().View; view != nil {
		return view(m)
	}
	return ""
}

// statusBarText returns the feedback shown in the bottom status bar for the
// current page, in priority order: an armed confirmation prompt, the comment
// editor discard prompt, the page's own error/loading status, then the
// transient notice. The confirmation prompt comes first so a second press never
// happens without the user seeing what it will do, even while a page-level
// error is showing. An empty string means the bar shows the page's hint
// (including mode/input context keycaps provided by the page declaration).
func (m model) statusBarText() (text, color string) {
	if m.pendingConfirm != confirmNone {
		return m.pendingConfirm.prompt(), m.theme.Body
	}
	if m.editor.confirmDiscard {
		return "discard unsaved comment? Esc confirm · any other key keep editing", m.theme.Body
	}
	if spec := m.pageSpec(); spec.Status != nil {
		if text, color := spec.Status(m); text != "" {
			return text, color
		}
	}
	if m.notice != "" {
		return m.notice, m.theme.Body
	}
	return "", ""
}

// footerBadge renders the footer's left mode badge: bracketed, accent-coloured
// and bold so a mode or input context is always visible at the start of the
// status bar, independent of the hint/feedback in the middle segment.
func (m model) footerBadge(label string) string {
	return fg(m.theme.Accent, "[") + bold(fg(m.theme.Accent, label)) + fg(m.theme.Accent, "]")
}

// footerLine lays out the three-segment status bar: the left mode badge
// (empty when idle), the middle main segment (confirmation prompt, error/
// loading status, transient notice or the page's keycap hint) and the right
// position/statistics tail. Badge and tail keep their own columns; only the
// middle segment is clipped so the three never overlap and the line never
// exceeds the terminal width.
func (m model) footerLine(badgeLabel, main, tail string) string {
	w := m.width
	if w < 1 {
		return ""
	}
	// The right position/statistics tail keeps its rightmost columns first;
	// when the width is too narrow for badge + tail, the badge is clipped from
	// the right before the tail is touched. Only the middle segment is
	// sacrificed to fit.
	tailSeg := ""
	if tail != "" {
		tailSeg = fg(m.theme.Dim, strings.TrimSpace(tail))
		if vw(tailSeg) > w {
			tailSeg = ansi.TruncateLeft(tailSeg, vw(tailSeg)-w, "")
		}
	}
	tailSpace := 0
	if tailSeg != "" {
		tailSpace = 1
		if vw(tailSeg)+tailSpace > w {
			tailSpace = 0
			if vw(tailSeg) > w {
				tailSeg = ansi.TruncateLeft(tailSeg, vw(tailSeg)-w, "")
			}
		}
	}
	badgeSeg := ""
	if badgeLabel != "" {
		badgeSeg = " " + m.footerBadge(badgeLabel) + " "
		if maxW := w - vw(tailSeg) - tailSpace; vw(badgeSeg) > maxW {
			if maxW <= 0 {
				badgeSeg = ""
			} else {
				badgeSeg = clip(badgeSeg, maxW)
			}
		}
	}
	if main != "" && badgeSeg == "" {
		main = " " + main
	}
	avail := w - vw(badgeSeg) - vw(tailSeg) - tailSpace
	if avail < 0 {
		avail = 0
	}
	main = clip(main, avail)
	content := badgeSeg + main
	if tailSeg == "" {
		return fill(content, w)
	}
	pad := w - vw(content) - vw(tailSeg) - tailSpace
	if pad < 0 {
		pad = 0
	}
	return content + strings.Repeat(" ", pad+tailSpace) + tailSeg
}

func (m model) rule() string { return fg(m.theme.Rule, strings.Repeat("─", m.width)) }

// keyHint formats one keycap + description pair for footer hints: the key is
// bright bold body text, the description is dim (btop-style key bar).
func (m model) keyHint(keys, desc string) string {
	if desc == "" {
		return bold(fg(m.theme.Body, keys))
	}
	return bold(fg(m.theme.Body, keys)) + " " + fg(m.theme.Dim, desc)
}

// hintGroup joins formatted key-hint groups with two spaces.
func hintGroup(groups ...string) string {
	return strings.Join(groups, "  ")
}

// modeBadge renders the compare mode as a bracketed status badge.
func (m model) modeBadge(label string) string {
	return fg(m.theme.Faint, "[") + fg(m.theme.Dim, label) + fg(m.theme.Faint, "]")
}

// pageTitleSeg is one segment of a header title. By default segments after
// the first render Dim; body keeps them in Body colour (page detail such as
// the diff file or mode); raw passes pre-styled markup through untouched (the
// mode badge).
type pageTitleSeg struct {
	text string
	body bool
	raw  bool
}

// pageTitle is the left half of every page's title bar. The first segment is
// the page context (bold body); the rest are secondary statistics/detail
// (dim), joined with one separator. The application name is no longer
// prefixed: each page starts with where the user is.
func (m model) pageTitle(segs ...pageTitleSeg) string {
	title := ""
	first := true
	for _, seg := range segs {
		if seg.text == "" {
			continue
		}
		if first {
			title = " " + bold(fg(m.theme.Body, seg.text))
			first = false
			continue
		}
		title += fg(m.theme.Faint, " › ")
		switch {
		case seg.raw:
			title += seg.text
		case seg.body:
			title += fg(m.theme.Body, seg.text)
		default:
			title += fg(m.theme.Dim, seg.text)
		}
	}
	if title == "" {
		title = " "
	}
	return title
}

// scaffold assembles a page. Every page uses it, so the chrome — title bar,
// separators, footer, and their heights — cannot drift apart.
//
// The body is forced to exactly bodyHeight() lines. A page that returned one
// line too many would push the lower rule and footer down, which is visible
// as a jump when switching pages.
func (m model) scaffold(body string) string {
	spec := m.pageSpec()
	title := ""
	if spec.Title != nil {
		title = spec.Title(m)
	}
	hint, tail := "", ""
	if spec.Hint != nil {
		hint = spec.Hint(m)
	}
	if spec.Tail != nil {
		tail = spec.Tail(m)
	}
	bodyH := m.bodyHeight()
	lines := strings.Split(body, "\n")
	if len(lines) != bodyH {
		fixed := make([]string, bodyH)
		for i := range fixed {
			if i < len(lines) {
				fixed[i] = lines[i]
			}
		}
		lines = fixed
	}
	// Keep every body row within the terminal width. Short rows are left
	// short: bubbletea's renderer appends an erase-to-end-of-line sequence
	// when it paints them, so padding them with spaces only inflates the
	// bytes sent per frame (most noticeably over SSH). Rows that carry a
	// selection or hover background pad themselves so the highlight spans
	// the full width.
	for i, ln := range lines {
		lines[i] = trimWidth(ln, m.width)
	}

	main := hint
	if status, statusColor := m.statusBarText(); status != "" {
		main = fg(statusColor, status)
	}
	badgeLabel := ""
	if spec.Badge != nil {
		badgeLabel = spec.Badge(m)
	}
	hintLine := m.footerLine(badgeLabel, main, tail)
	return m.renderHeaderWithTitle(title) + "\n" +
		m.rule() + "\n" +
		strings.Join(lines, "\n") + "\n" +
		m.rule() + "\n" +
		hintLine
}

// refChipZones returns the 0-based column ranges occupied by the two ref chips
// in the rendered header row, so a click on the row can open the matching
// picker. Chips are the rightmost block; the quick block (when shown) sits to
// their left. When the chips are wider than the header the right block is
// clipped from the right, so the zones are clamped to the same rendered extent.
func (m model) refChipZones() (srcLo, srcHi, dstLo, dstHi int) {
	src := m.chipSpan(m.source, "source")
	arrow := fg(m.theme.Dim, " → ")
	dst := m.chipSpan(m.target, "target")
	rw := vw(src) + vw(arrow) + vw(dst)
	avail := max(0, m.width-1)
	offset := max(0, avail-rw)
	srcLo = min(offset, avail)
	srcHi = min(offset+vw(src), avail)
	dstLo = min(offset+vw(src)+vw(arrow), avail)
	dstHi = min(offset+vw(src)+vw(arrow)+vw(dst), avail)
	return srcLo, srcHi, dstLo, dstHi
}

// headerChips renders both ends with their shortcut keycaps. When the picker
// is open, the side being edited is boxed so the click has visible feedback.
func (m model) headerChips() string {
	src := m.chipSpanStyled(m.source, "source")
	dst := m.chipSpanStyled(m.target, "target")
	return src + fg(m.theme.Dim, " → ") + dst
}

func (m model) chipSpanStyled(ref git.Ref, which string) string {
	span := m.chipSpan(ref, which)
	hovered := (which == "source" && m.hoverChip == 1) ||
		(which == "target" && m.hoverChip == 2)
	if hovered {
		return bgc(m.theme.HoverBg, span)
	}
	if m.cur != pagePicker {
		return span
	}
	active := (which == "source" && m.picker.editing == targetSource) ||
		(which == "target" && m.picker.editing == targetHead)
	if !active {
		return span
	}
	return bgc(m.theme.SelBg, span)
}

// refChipParts splits one end of the comparison into what the chip shows:
// name, hash (empty at the branch tip) and the "~N" suffix when a pinned
// commit is N behind the branch tip. A commit at the branch's latest commit
// shows just the branch name (a pinned tip follows the branch), except the
// target side when it is the checked-out branch and the working tree is dirty:
// then the hash distinguishes the tip from the uncommitted changes.
func (m model) refChipParts(ref git.Ref, which string) (name, hash string, behind int) {
	switch {
	case ref.Branch == "" && ref.Commit == "":
		if which == "source" {
			return "unset", "", 0
		}
		// the target defaults to the working tree
		return "working tree", "", 0
	case ref.Branch == "":
		return refShort(ref), "", 0
	case ref.Commit == "":
		if which == "target" && m.head.Branch != "" && ref.Branch == m.head.Branch &&
			m.statusOK && !m.status.Clean() {
			return ref.Branch, m.head.Short, 0
		}
		return ref.Branch, "", 0
	}
	atTip := ref.AtTip || (m.head.Hash != "" && ref.Commit == m.head.Hash && ref.Branch == m.head.Branch)
	if atTip {
		if which == "target" && m.head.Branch != "" && ref.Branch == m.head.Branch &&
			m.statusOK && !m.status.Clean() {
			short := refShort(ref)
			if short == "" {
				short = m.head.Short
			}
			return ref.Branch, short, 0
		}
		return ref.Branch, "", 0
	}
	return ref.Branch, refShort(ref), ref.Behind
}

func refShort(ref git.Ref) string {
	if ref.Short != "" {
		return ref.Short
	}
	if len(ref.Commit) > 8 {
		return ref.Commit[:8]
	}
	return ref.Commit
}

// refChip renders one end of the comparison as a clickable-looking chip.
// Clicking it opens the picker for that side (handled in handleMouse).
func (m model) refChip(ref git.Ref, which string) string {
	name, hash, behind := m.refChipParts(ref, which)

	// Neutral body colour for the chip name: the accent stays reserved for
	// focus/title context instead of being spent on every header chip.
	out := fg(m.theme.Body, name)
	if hash != "" {
		out += fg(m.theme.Dim, "@") + fg(m.theme.Hash, hash)
	}
	if behind > 0 {
		out += fg(m.theme.Dim, " ~"+itoa(behind))
	}
	return fg(m.theme.Faint, "‹") + underline(out) + fg(m.theme.Faint, "›")
}

// chipKeycap renders the shortcut keycap shown before a ref chip (s for the
// source, t for the target). Clicking the keycap acts like clicking the chip.
func (m model) chipKeycap(which string) string {
	k := "s"
	if which == "target" {
		k = "t"
	}
	return bold(fg(m.theme.Body, k))
}

// chipSpan renders keycap + space + chip for one side; both are part of the
// chip's click and hover zone.
func (m model) chipSpan(ref git.Ref, which string) string {
	return m.chipKeycap(which) + " " + m.refChip(ref, which)
}

// centerLines centres each line horizontally within width, without adding
// vertical padding.
func centerLines(lines []string, width int) []string {
	out := make([]string, 0, len(lines))
	for _, ln := range lines {
		pad := max(0, (width-widthOf(ln))/2)
		out = append(out, strings.Repeat(" ", pad)+ln)
	}
	return out
}

// centerBlock pads a short block of lines with blank rows above and below,
// and centres each line horizontally.
func centerBlock(lines []string, width, height int) []string {
	out := make([]string, 0, height)
	top := max(0, (height-len(lines))/2)
	for i := 0; i < top; i++ {
		out = append(out, "")
	}
	out = append(out, centerLines(lines, width)...)
	for len(out) < height {
		out = append(out, "")
	}
	return out[:height]
}
