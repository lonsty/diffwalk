package ui

import (
	"strings"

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
	if m.showHelp {
		return m.viewHelp()
	}
	switch m.cur {
	case pageDiff:
		return m.viewDiff()
	case pagePicker:
		return m.viewPicker()
	case pageRepo:
		return m.viewRepoPicker()
	case pageClaude:
		return m.viewClaudePicker()
	}
	return m.viewTree()
}

// statusBarText returns the feedback shown in the bottom status bar for the
// current page, in priority order: errors, then ongoing loading, then the
// transient notice. An empty string means the bar shows the page's hint.
func (m model) statusBarText() (text, color string) {
	errColor := m.theme.Deleted
	switch m.cur {
	case pageTree:
		if m.listErr != "" {
			return "git failed: " + m.listErr, errColor
		}
		if m.ignoreErr != "" {
			return "ignore config: " + m.ignoreErr, errColor
		}
		if m.reloading {
			return "reloading…", m.theme.Dim
		}
	case pageRepo:
		if m.rps.err != "" {
			return "scan failed: " + m.rps.err, errColor
		}
		if m.rps.openErr != "" {
			return m.rps.openErr, errColor
		}
		if m.rps.loading {
			return "scanning repositories…", m.theme.Dim
		}
	case pagePicker:
		if m.picker.commitsLoading {
			return "loading commits…", m.theme.Dim
		}
	case pageClaude:
		if m.claudePage.err != "" {
			return m.claudePage.err, errColor
		}
		if m.claudePage.sending {
			return "sending…", m.theme.Dim
		}
	case pageDiff:
		if m.diffLoading {
			return "rendering…", m.theme.Dim
		}
	}
	if m.notice != "" {
		return m.notice, m.theme.Accent
	}
	return "", ""
}

// bar lays out left and right text on one line.
func (m model) bar(left, right string) string {
	w := m.width
	if right == "" {
		return fill(clip(left, w), w)
	}
	rw := vw(right)
	left = clip(left, max(0, w-rw-2))
	return fill(left, max(0, w-rw-1)) + right + " "
}

func (m model) rule() string { return fg(m.theme.Rule, strings.Repeat("─", m.width)) }

// pageTitle is the left half of every page's title bar. Segments are joined
// with one separator so the pages share a rhythm: app › page › detail.
func (m model) pageTitle(segs ...string) string {
	title := " " + bold(fg(m.theme.Accent, "diffwalk"))
	for _, seg := range segs {
		if seg == "" {
			continue
		}
		title += fg(m.theme.Faint, " › ") + fg(m.theme.Body, seg)
	}
	return title
}

// scaffold assembles a page. Every page uses it, so the chrome — title bar,
// separators, footer, and their heights — cannot drift apart.
//
// The body is forced to exactly bodyHeight() lines. A page that returned one
// line too many would push the lower rule and footer down, which is visible
// as a jump when switching pages.
func (m model) scaffold(title, right, body, hint, tail string) string {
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

	var hintLine string
	if status, statusColor := m.statusBarText(); status != "" {
		hintLine = fg(statusColor, " "+status)
	} else {
		hintLine = fg(m.theme.Dim, " "+hint)
	}
	if tail != "" {
		hintLine = m.bar(hintLine, fg(m.theme.Dim, tail))
	} else {
		hintLine = fill(hintLine, m.width)
	}
	return m.headerRow(title, right) + "\n" +
		m.rule() + "\n" +
		strings.Join(lines, "\n") + "\n" +
		m.rule() + "\n" +
		hintLine
}

// headerRow lays the header out from the shared three-block layout.
func (m model) headerRow(title, right string) string {
	// right is derived from state so mouse zones and rendering agree; the
	// argument is kept for pages that still pass it.
	return m.renderHeaderWithTitle(title)
}

// refChipZones returns the 0-based column ranges occupied by the two ref chips
// in the rendered header row, so a click on the row can open the matching
// picker. Chips are the rightmost block; the quick block (when shown) sits to
// their left.
func (m model) refChipZones() (srcLo, srcHi, dstLo, dstHi int) {
	src := m.refChip(m.source, "source")
	arrow := fg(m.theme.Dim, " → ")
	dst := m.refChip(m.target, "target")
	rw := vw(src) + vw(arrow) + vw(dst)
	start := m.width - 1 - rw // chips end one column before the last cell
	return start, start + vw(src),
		start + vw(src) + vw(arrow), start + vw(src) + vw(arrow) + vw(dst)
}

// titleRight is what the title bar shows on the right: the scan root on the
// repo picker page (no repository is selected yet), ref chips elsewhere.
func (m model) titleRight() string {
	if m.cur == pageRepo || m.repo == nil {
		return fg(m.theme.Dim, shortHome(m.startDir))
	}
	return m.headerChips()
}

// headerChips renders both ends. When the picker is open, the side being
// edited is boxed so the click has visible feedback.
func (m model) headerChips() string {
	src := m.refChipStyled(m.source, "source")
	dst := m.refChipStyled(m.target, "target")
	return src + fg(m.theme.Dim, " → ") + dst
}

func (m model) refChipStyled(ref git.Ref, which string) string {
	chip := m.refChip(ref, which)
	hovered := (which == "source" && m.hoverChip == 1) ||
		(which == "target" && m.hoverChip == 2)
	if hovered {
		return bgc(m.theme.HoverBg, chip)
	}
	if m.cur != pagePicker {
		return chip
	}
	active := (which == "source" && m.picker.editing == targetSource) ||
		(which == "target" && m.picker.editing == targetHead)
	if !active {
		return chip
	}
	return bgc(m.theme.SelBg, chip)
}

// refChipParts splits one end of the comparison into what the chip shows:
// name, hash (empty unless a commit is pinned) and the "~N" suffix when the
// pinned commit is N behind the branch tip. A branch-only ref has no hash: it
// means the branch's latest commit.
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
		return ref.Branch, "", 0
	default:
		return ref.Branch, refShort(ref), ref.Behind
	}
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

	nameColor := m.theme.Chip
	if which == "target" && ref.Branch == "" && ref.Commit == "" {
		nameColor = m.theme.Body
	}

	out := fg(nameColor, name)
	if hash != "" {
		out += fg(m.theme.Dim, "@") + fg(m.theme.Hash, hash)
	}
	if behind > 0 {
		out += fg(m.theme.Dim, " ~"+itoa(behind))
	}
	return fg(m.theme.Faint, "‹") + underline(out) + fg(m.theme.Faint, "›")
}

// centerBlock pads a short block of lines with blank rows above and below,
// and centres each line horizontally.
func centerBlock(lines []string, width, height int) []string {
	out := make([]string, 0, height)
	top := max(0, (height-len(lines))/2)
	for i := 0; i < top; i++ {
		out = append(out, "")
	}
	for _, ln := range lines {
		pad := max(0, (width-widthOf(ln))/2)
		out = append(out, strings.Repeat(" ", pad)+ln)
	}
	for len(out) < height {
		out = append(out, "")
	}
	return out[:height]
}
