package ui

import (
	"strings"

	"github.com/lonsty/diffwalk/internal/comment"
)

// comment_card.go holds comment card, pre-attach preview card and box
// rendering helpers shared by the diff view: borders, wrapping and rows.

// commentCardRows is the card height for a comment at the current width: a
// top border, header, each wrapped body line, and a bottom border. Folded
// comments collapse to a single summary row.
func commentCardRows(text string, folded bool, width int) int {
	if folded {
		return 1
	}
	return 2 + len(wrapCommentLines(text, commentContentWidth(width)))
}

// commentContentWidth is the text width inside a comment card or editor box
// of the given total width: left/right borders and one column of padding on
// each side are excluded. Boxes span the diff area from its left edge, so a
// box of width W has content width W-4.
func commentContentWidth(width int) int {
	w := width - 4
	if w < 4 {
		w = 4
	}
	return w
}

// wrapCommentLines breaks a comment body into visible lines fitting width
// columns (display width aware), preserving the author's own line breaks.
func wrapCommentLines(text string, width int) []string {
	if width < 4 {
		width = 4
	}
	src := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	var out []string
	for _, ln := range src {
		if vw(ln) <= width {
			out = append(out, ln)
			continue
		}
		// Hard-wrap on rune boundaries; a comment is prose, not code, and
		// breaking exactly at the column keeps the card width predictable.
		cur := ""
		curW := 0
		for _, r := range ln {
			rw := 1
			if isWide(r) {
				rw = 2
			}
			if curW+rw > width && cur != "" {
				out = append(out, cur)
				cur, curW = "", 0
			}
			cur += string(r)
			curW += rw
		}
		out = append(out, cur)
	}
	if len(out) == 0 {
		out = []string{""}
	}
	return out
}

// commentBoxTop renders the rounded top border of a comment card or editor
// box: the left/right border colour, a styled title segment, an optional
// location label, and the dashed rule filling up to the corner.
func (m model) commentBoxTop(title, loc string, width int) string {
	bc := m.theme.CommentBorder
	label := fg(bc, "╭─ ") + title
	if loc != "" {
		label += fg(m.theme.Dim, "  "+loc)
	}
	label += fg(bc, " ")
	used := vw(stripANSI(label))
	rule := max(0, width-used-1)
	return trimWidth(label+fg(bc, strings.Repeat("─", rule)+"╮"), width)
}

// commentBoxBottom renders the rounded bottom border of a card/editor box.
func (m model) commentBoxBottom(width int) string {
	rule := strings.Repeat("─", max(0, width-2))
	return trimWidth(fg(m.theme.CommentBorder, "╰"+rule+"╯"), width)
}

// commentBoxRow wraps one interior row in the side borders and fills the
// whole interior (one column of padding on each side) with bg. content must
// already fit inner columns.
func (m model) commentBoxRow(content string, inner, width int, bg string) string {
	row := fg(m.theme.CommentBorder, "│") + bgc(bg, " "+content+" ") + fg(m.theme.CommentBorder, "│")
	return trimWidth(row, width)
}

// dashedBoxTop renders the dashed variant of commentBoxTop used by the
// pre-attach preview card: light dashed corners/rule with the same title
// layout.
func (m model) dashedBoxTop(title string, width int) string {
	bc := m.theme.CommentBorder
	label := fg(bc, "╭┄ ") + title + fg(bc, " ")
	used := vw(stripANSI(label))
	rule := max(0, width-used-1)
	return trimWidth(label+fg(bc, strings.Repeat("┄", rule)+"╮"), width)
}

// dashedBoxBottom renders the dashed bottom border of the pre-attach card.
func (m model) dashedBoxBottom(width int) string {
	rule := strings.Repeat("┄", max(0, width-2))
	return trimWidth(fg(m.theme.CommentBorder, "╰"+rule+"╯"), width)
}

// dashedBoxRow wraps one interior row of the pre-attach card with dashed side
// borders and the comment background.
func (m model) dashedBoxRow(content string, inner, width int, bg string) string {
	row := fg(m.theme.CommentBorder, "┆") + bgc(bg, " "+content+" ") + fg(m.theme.CommentBorder, "┆")
	return trimWidth(row, width)
}

// renderPreAttachRow renders one row of the dashed pre-attach preview card
// below the pre-attach target line.
func (m model) renderPreAttachRow(d diffDisplay, width int) string {
	lines := m.preAttachCardLines(width)
	if d.cardRow < 0 || d.cardRow >= len(lines) {
		return ""
	}
	return lines[d.cardRow]
}

// renderCommentCardRow renders one row of an inline comment card. Cards mimic
// GitHub's PR review comment box: a complete rounded border, a header with the
// shared comment icon and line label, wrapped body lines on the theme's
// comment background filling the interior between the borders, and a rounded
// bottom border. Folded comments add no rows (their code line is highlighted
// instead).
func (m model) renderCommentCardRow(d diffDisplay, width int, hovered bool) string {
	c := d.comment
	if c == nil {
		return ""
	}
	bg := m.theme.CommentBg
	if hovered {
		bg = m.theme.CommentHoverBg
	}
	inner := commentContentWidth(width)
	switch d.cardRow {
	case 0:
		// Top border: ╭─ 󰆉 new 2 ──────╮ (resolved: ✓ resolved · new 2)
		loc := comment.LocationShort(c)
		var marker string
		if c.Resolved {
			marker = fg(m.theme.Added, "✓ resolved") + fg(m.theme.Dim, " · "+loc)
		} else {
			marker = fg(m.theme.CommentMeta, commentIcon(m.opts.Icons)+" "+loc)
		}
		return m.commentBoxTop(marker, "", width)
	case d.cardRows - 1:
		return m.commentBoxBottom(width)
	default:
		lines := wrapCommentLines(c.Text, inner)
		idx := d.cardRow - 1
		text := ""
		if idx >= 0 && idx < len(lines) {
			text = lines[idx]
		}
		textColor := m.theme.CommentFg
		if c.Resolved {
			textColor = m.theme.Dim
		}
		body := fitWidth(fg(textColor, text), inner)
		return m.commentBoxRow(body, inner, width, bg)
	}
}

// clipPlain clips a plain (no ANSI) string to width columns.
func clipPlain(s string, width int) string {
	if width <= 0 {
		return ""
	}
	if vw(s) <= width {
		return s
	}
	return ansiTruncatePlain(s, width-1)
}
