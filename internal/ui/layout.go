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
	if m.editor.confirmQuit {
		return "quit diffwalk? Ctrl+C confirm · any other key keep editing", m.theme.Body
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
	// fixed marks a short state label (the diff mode) that is dropped whole
	// rather than truncated mid-word when the title is clipped.
	fixed bool
	// badge marks a fixed state badge (the compare mode); when a title is
	// clipped to fit the terminal it survives after the page context while
	// statistics and detail segments are dropped first.
	badge bool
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
		title += m.renderTitleSeg(seg)
	}
	if title == "" {
		title = " "
	}
	return title
}

// renderTitleSeg styles one non-first title segment.
func (m model) renderTitleSeg(seg pageTitleSeg) string {
	switch {
	case seg.raw:
		return seg.text
	case seg.body:
		return fg(m.theme.Body, seg.text)
	default:
		return fg(m.theme.Dim, seg.text)
	}
}

// fitPageTitle renders segs within budget columns. When the full title does
// not fit, it keeps the page context and any badge segments and sheds the
// middle segments from the right: a detail (body) segment is truncated with
// an ellipsis when only it overflows, and trailing statistics segments are
// dropped whole. The badge survives unless even the context plus badge cannot
// fit, in which case the result is clipped as a last resort.
func (m model) fitPageTitle(budget int, segs []pageTitleSeg) string {
	full := m.pageTitle(segs...)
	if budget <= 0 {
		return ""
	}
	if vw(full) <= budget {
		return full
	}
	var first *pageTitleSeg
	var mids, badges []pageTitleSeg
	for _, seg := range segs {
		if seg.text == "" {
			continue
		}
		if first == nil {
			s := seg
			first = &s
			continue
		}
		if seg.badge {
			badges = append(badges, seg)
		} else {
			mids = append(mids, seg)
		}
	}
	if first == nil {
		return clip(full, budget)
	}
	sep := fg(m.theme.Faint, " › ")
	sepW := vw(sep)
	firstRendered := " " + bold(fg(m.theme.Body, first.text))
	build := func(kept []string, badgeParts []string) string {
		t := firstRendered
		for _, k := range kept {
			t += sep + k
		}
		for _, b := range badgeParts {
			t += sep + b
		}
		return t
	}
	badgeParts := make([]string, 0, len(badges))
	for _, b := range badges {
		badgeParts = append(badgeParts, m.renderTitleSeg(b))
	}
	base := build(nil, badgeParts)
	if vw(base) > budget {
		// Even context plus badge cannot fit (a very narrow terminal): drop
		// the badge and clip the context as a last resort.
		return clip(build(nil, nil), budget)
	}
	rem := budget - vw(base)
	var kept []string
	for _, seg := range mids {
		cost := sepW + vw(seg.text)
		if cost <= rem {
			kept = append(kept, m.renderTitleSeg(seg))
			rem -= cost
			continue
		}
		if seg.body && !seg.fixed && rem-sepW >= 6 {
			// A detail segment shrinks with an ellipsis instead of vanishing;
			// measure and truncate through ansi so emoji and combining
			// graphemes count the same way vw does. Too little room only
			// shows "…" and is omitted.
			avail := rem - sepW
			if vw(seg.text) > avail {
				truncated := ansi.Truncate(seg.text, avail, "…")
				if vw(truncated) <= avail && vw(stripANSI(truncated)) >= 4 {
					kept = append(kept, fg(m.theme.Body, truncated))
				}
			}
		}
		break
	}
	return build(kept, badgeParts)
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
// their left. The zones are derived from the same header layout that renders
// the row, so they match the drawn columns at every width.
func (m model) refChipZones() (srcLo, srcHi, dstLo, dstHi int) {
	z := m.refChipLayout()
	return z.srcLo, z.srcHi, z.dstLo, z.dstHi
}

// refChipLayout holds the rendered 0-based column range of each header chip
// piece: base chip span, range separator, and head chip span. The separator
// zone covers only the dots; the spaces on either side stay plain and are not
// clickable.
type refChipLayout struct {
	srcLo, srcHi int
	sepLo, sepHi int
	dstLo, dstHi int
}

func (m model) refChipLayout() refChipLayout {
	hl := m.computeHeader(m.headerTitle())
	rbw := vw(hl.rightBlock)
	chipsStart := hl.start
	if hl.shown > 0 {
		// The right block also holds the quick buttons and a separator; the
		// chips sit at its tail.
		chipsStart = hl.start + vw(hl.rightBlock) - vw(hl.right)
	}
	if rbw > m.width-1 {
		// renderHeaderWithTitle clips the right block from the right edge and
		// drops the title; chips start at its left edge (column 0).
		chipsStart = 0
	}
	avail := max(0, m.width-1)
	src := m.chipSpan(m.base, "base")
	srcW := vw(src)
	sepText := m.chipSeparatorText()
	sepGap := vw(m.chipSeparator()) - vw(sepText)
	sepW := vw(sepText)
	dst := m.chipSpan(m.head, "head")
	dstW := vw(dst)
	// Leading space before the dots, as rendered by headerChips.
	lead := sepGap / 2
	if vw(m.chipSeparator())-vw(sepText) == 1 {
		lead = 1
	}
	sepStart := chipsStart + srcW + lead
	sepEnd := sepStart + sepW
	dstStart := chipsStart + srcW + sepGap + sepW
	clamp := func(v int) int { return max(0, min(v, avail)) }
	z := refChipLayout{
		srcLo: clamp(chipsStart),
		srcHi: clamp(chipsStart + srcW),
		sepLo: clamp(sepStart),
		sepHi: clamp(sepEnd),
		dstLo: clamp(dstStart),
		dstHi: clamp(dstStart + dstW),
	}
	// A piece clipped entirely off the header has no hit zone.
	if z.sepLo >= z.sepHi {
		z.sepLo, z.sepHi = 0, 0
	}
	return z
}

// refChipSepZone returns the clickable range of the .. / ... separator between
// the two chips; an empty range means the separator is clipped off-screen.
func (m model) refChipSepZone() (lo, hi int) {
	z := m.refChipLayout()
	return z.sepLo, z.sepHi
}

// chipSeparatorText is the bare range notation between the chips: git's
// two-dot (base..head) or three-dot (base...head) comparison.
func (m model) chipSeparatorText() string {
	if m.compare == git.CompareThreeDot {
		return "..."
	}
	return ".."
}

// chipSeparator renders the separator with one plain space on each side so it
// keeps visual distance from the chips. The spaces stay outside the hover and
// click zone.
func (m model) chipSeparator() string {
	return " " + m.chipSeparatorText() + " "
}

// headerChips renders both ends with their shortcut keycaps. When the picker
// is open, the side being edited is boxed so the click has visible feedback.
func (m model) headerChips() string {
	src := m.chipSpanStyled(m.base, "base")
	sep := fg(m.theme.Dim, m.chipSeparatorText())
	if m.hoverChip == 3 {
		sep = bgc(m.theme.HoverBg, sep)
	}
	dst := m.chipSpanStyled(m.head, "head")
	return src + " " + sep + " " + dst
}

func (m model) chipSpanStyled(ref git.Ref, which string) string {
	span := m.chipSpan(ref, which)
	hovered := (which == "base" && m.hoverChip == 1) ||
		(which == "head" && m.hoverChip == 2)
	if hovered {
		return bgc(m.theme.HoverBg, span)
	}
	if m.cur != pagePicker {
		return span
	}
	active := (which == "base" && m.picker.editing == editBase) ||
		(which == "head" && m.picker.editing == editHead)
	if !active {
		return span
	}
	return bgc(m.theme.SelBg, span)
}

// refChipParts splits one end of the comparison into what the chip shows:
// name, hash (empty at the branch tip) and the "⇣N" suffix when a pinned
// commit is N behind the branch tip. A commit at the branch's latest commit
// shows just the branch name (a pinned tip follows the branch), except the
// head side when it is the checked-out branch and the working tree is dirty:
// then the hash distinguishes the tip from the uncommitted changes.
func (m model) refChipParts(ref git.Ref, which string) (name, hash string, behind int) {
	switch {
	case ref.Branch == "" && ref.Commit == "":
		if which == "base" {
			return "unset", "", 0
		}
		// the head defaults to the working tree
		return "working tree", "", 0
	case ref.Branch == "":
		return refShort(ref), "", 0
	case ref.Commit == "":
		if which == "head" && m.headInfo.Branch != "" && ref.Branch == m.headInfo.Branch &&
			m.statusOK && !m.status.Clean() {
			return ref.Branch, m.headInfo.Short, 0
		}
		return ref.Branch, "", 0
	}
	atTip := ref.AtTip || (m.headInfo.Hash != "" && ref.Commit == m.headInfo.Hash && ref.Branch == m.headInfo.Branch)
	if atTip {
		if which == "head" && m.headInfo.Branch != "" && ref.Branch == m.headInfo.Branch &&
			m.statusOK && !m.status.Clean() {
			short := refShort(ref)
			if short == "" {
				short = m.headInfo.Short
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
		out += fg(m.theme.Dim, " ⇣"+itoa(behind))
	}
	return fg(m.theme.Faint, "‹") + underline(out) + fg(m.theme.Faint, "›")
}

// chipKeycap renders the shortcut keycap shown before a ref chip (b for the
// base, h for the head). Clicking the keycap acts like clicking the chip.
func (m model) chipKeycap(which string) string {
	k := "b"
	if which == "head" {
		k = "h"
	}
	return bold(fg(m.theme.Body, k))
}

// chipSpan renders keycap + space + chip for one side; both are part of the
// chip's click and hover zone.
func (m model) chipSpan(ref git.Ref, which string) string {
	return m.chipKeycap(which) + " " + m.refChip(ref, which)
}

// centerLines centres each line horizontally within width, without adding
// vertical padding. Empty states and other short blocks are centred with
// centerBlock so no list page parks its explanation at the top-left corner.
func centerLines(lines []string, width int) []string {
	out := make([]string, 0, len(lines))
	for _, ln := range lines {
		pad := max(0, (width-widthOf(ln))/2)
		out = append(out, strings.Repeat(" ", pad)+ln)
	}
	return out
}

// centerBlock pads a short block of lines with blank rows above and below,
// and centres each line horizontally. It is the shared empty-state layout
// for every page: the block sits in the middle of the region it belongs to.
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
