package ui

import (
	"fmt"
	"strings"

	"github.com/lonsty/diffwalk/internal/comment"
)

// comment_card.go holds comment card, pre-attach preview card and box
// rendering helpers shared by the diff view: borders, wrapping and rows.

// commentCardRows is the card height for a comment thread at the current
// width: a top border, every wrapped body line (all messages), and a bottom
// border. Folded comments collapse to a single summary row.
func (m model) commentCardRows(c *Comment, folded bool, width int) int {
	if folded {
		return 1
	}
	return 2 + len(m.commentCardBodyLines(c, commentContentWidth(width)))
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
	return wrapTextLines(text, width)
}

// wrapTextLines is the width-exact word-wrapper behind wrapCommentLines: it
// breaks at the last space that fits, hard-wraps words longer than width, and
// keeps explicit newlines. width below 1 is treated as 1. Callers that render
// into a narrower column (such as the help page on a tiny terminal) use it
// directly so no line exceeds the requested width.
func wrapTextLines(text string, width int) []string {
	if width < 1 {
		width = 1
	}
	src := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	var out []string
	for _, ln := range src {
		if vw(ln) <= width {
			out = append(out, ln)
			continue
		}
		// Word-wrap on rune boundaries: break after the last space when one
		// fits, and hard-wrap only when a word itself exceeds the width.
		rs := []rune(ln)
		start := 0
		curW := 0
		lastSpace := -1
		for i := 0; i < len(rs); i++ {
			rw := 1
			if isWide(rs[i]) {
				rw = 2
			}
			if curW+rw > width && i > start {
				breakAt := i
				if lastSpace >= start {
					breakAt = lastSpace + 1
				}
				out = append(out, string(rs[start:breakAt]))
				start = breakAt
				curW = 0
				lastSpace = -1
				for j := breakAt; j < i; j++ {
					if isWide(rs[j]) {
						curW += 2
					} else {
						curW++
					}
					if rs[j] == ' ' {
						lastSpace = j
					}
				}
				// The breaking rune is reconsidered on the new row.
				i--
				continue
			}
			if rs[i] == ' ' {
				lastSpace = i
			}
			curW += rw
		}
		out = append(out, string(rs[start:]))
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
	used := vw(label)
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
	used := vw(label)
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

// cardBodyRow is one interior row of a comment thread card: either a message
// body line or a divider separating messages (carrying the reply's author and
// time).
type cardBodyRow struct {
	text    string // body text, or the divider's label ("author · time")
	divider bool
}

// sanitizeLabel flattens a label to a single printable line: CR/LF become
// spaces and other control characters are dropped, so a reply author with a
// newline cannot break the one-row card layout.
func sanitizeLabel(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == '\r' || r == '\n' || r == '\t':
			b.WriteByte(' ')
		case r < 0x20 || (r >= 0x7f && r < 0xa0):
			// drop control characters
		default:
			b.WriteRune(r)
		}
	}
	return strings.TrimSpace(b.String())
}

// commentCardMessageLabel formats a reply's author and creation time for its
// divider label.
func commentCardMessageLabel(msg Message) string {
	author := sanitizeLabel(msg.Author)
	if author == "" {
		author = "unknown"
	}
	if msg.CreatedAt.IsZero() {
		return author
	}
	return author + " · " + msg.CreatedAt.Local().Format("2006-01-02 15:04")
}

// cardWrapCache memoizes commentCardBodyRows per (comment content key, inner
// width) so rendering each visible card row and the height calculation share
// one wrapping pass. It is a shared pointer because model is copied by value;
// misses are keyed on a fingerprint of the thread content, so edits/replies/
// resolve changes invalidate naturally without manual clearing.
type cardWrapCache struct {
	entries map[string][]cardBodyRow
	// outdated caches the rendered row slices of the outdated-mode bottom
	// info card and pre-attach preview card keyed on all inputs that affect
	// them, so height measurement and rendering share one computation.
	outdated map[string][]string
}

// cardContentKey fingerprints the fields commentCardBodyRows output depends on.
// Length-prefixed fields keep different message splits from colliding on the
// separator. Resolved/ResolvedBy are part of the key because divider rows carry
// the resolved styling state.
func cardContentKey(c *Comment, inner int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%d|", inner)
	msgs := c.Messages
	if len(msgs) == 0 {
		msgs = []Message{{Seq: 1, Author: c.RootAuthor(), Body: c.RootText()}}
	}
	fmt.Fprintf(&b, "%d|%t|", len(msgs), c.Resolved)
	for _, msg := range msgs {
		fmt.Fprintf(&b, "%d|%d:%s|%d:%s|%d|%d:%s|", msg.Seq,
			len(msg.Author), msg.Author, len(msg.Source), msg.Source,
			msg.CreatedAt.UnixNano(), len(msg.Body), msg.Body)
	}
	return b.String()
}

// commentCardBodyRows builds the interior rows of a comment thread card,
// reusing the per-content cache when available. A model without the shared
// cache (directly constructed in tests) computes uncached.
func (m model) commentCardBodyRows(c *Comment, inner int) []cardBodyRow {
	if m.cardWrapCache == nil {
		return m.commentCardBodyRowsRaw(c, inner)
	}
	key := cardContentKey(c, inner)
	if rows, ok := m.cardWrapCache.entries[key]; ok {
		return rows
	}
	rows := m.commentCardBodyRowsRaw(c, inner)
	if m.cardWrapCache.entries == nil {
		m.cardWrapCache.entries = map[string][]cardBodyRow{}
	}
	m.cardWrapCache.entries[key] = rows
	return rows
}

// commentCardBodyRowsRaw builds the interior rows of a comment thread card: the
// root message's wrapped body first (its author and location live in the card
// header), then for every reply a divider carrying its author and time
// followed by its wrapped body. When the thread has no messages the root
// author and text are rendered as a single message.
func (m model) commentCardBodyRowsRaw(c *Comment, inner int) []cardBodyRow {
	var rows []cardBodyRow
	msgs := c.Messages
	if len(msgs) == 0 {
		msgs = []Message{{Seq: 1, Author: c.RootAuthor(), Body: c.RootText()}}
	}
	for i, msg := range msgs {
		if i > 0 {
			rows = append(rows, cardBodyRow{text: commentCardMessageLabel(msg), divider: true})
		}
		for _, ln := range wrapCommentLines(msg.Body, inner) {
			rows = append(rows, cardBodyRow{text: ln})
		}
	}
	return rows
}

// commentCardBodyLines returns the plain texts of the card's interior rows.
func (m model) commentCardBodyLines(c *Comment, inner int) []string {
	rows := m.commentCardBodyRows(c, inner)
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = r.text
	}
	return out
}

// renderCardDivider renders a message divider row: a dim horizontal rule with
// the reply's author and time label, filling the inner width. The label is
// trimmed with the grapheme-aware width measurement and the assembled row is
// clipped to inner, so wide/emoji labels cannot overflow the card border.
func (m model) renderCardDivider(label string, inner int, resolved bool) string {
	label = trimWidth(label, max(1, inner-4))
	text := "─ " + label + " "
	used := vw(text)
	rest := inner - used
	if rest < 1 {
		rest = 1
	}
	rule := strings.Repeat("─", rest)
	labelColor := m.theme.CommentMeta
	if resolved {
		labelColor = m.theme.Dim
	}
	return fitWidth(fg(m.theme.Dim, "─")+" "+fg(labelColor, label)+" "+fg(m.theme.Dim, rule), inner)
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
	inner := commentContentWidth(width)
	switch d.cardRow {
	case 0:
		// Top border: ╭─ 󰆉 7k2m6qxa · new 2 · ann ──────╮
		// resolved:     ✓ resolved · Claude · 7k2m6qxa · new 2
		loc := comment.LocationShort(c)
		idPart := ""
		if c.ID != "" {
			idPart = c.ID + " · "
		}
		var marker string
		if c.Resolved {
			who := "resolved"
			if c.ResolvedBy != "" {
				who = "resolved · " + sanitizeLabel(c.ResolvedBy)
			}
			marker = fg(m.theme.Added, "✓ "+who) + fg(m.theme.Dim, " · "+idPart+loc)
		} else {
			author := sanitizeLabel(c.RootAuthor())
			meta := commentIcon(m.opts.Icons) + " " + idPart + loc
			if author != "" {
				meta += " · " + author
			}
			marker = fg(m.theme.CommentMeta, meta)
		}
		return m.commentBoxTop(marker, "", width)
	case d.cardRows - 1:
		return m.commentBoxBottom(width)
	default:
		return m.renderCommentCardBodyRow(d, width, hovered, inner, m.commentCardBodyRows(c, inner))
	}
}

// renderCommentCardBodyRow renders one interior body/divider row of an inline
// comment card using an already-fetched row list, so callers rendering several
// rows of the same card build the body-rows cache key once.
func (m model) renderCommentCardBodyRow(d diffDisplay, width int, hovered bool, inner int, rows []cardBodyRow) string {
	c := d.comment
	if c == nil {
		return ""
	}
	bg := m.theme.CommentBg
	if hovered {
		bg = m.theme.CommentHoverBg
	}
	idx := d.cardRow - 1
	var row cardBodyRow
	if idx >= 0 && idx < len(rows) {
		row = rows[idx]
	}
	if row.divider {
		return m.commentBoxRow(m.renderCardDivider(row.text, inner, c.Resolved), inner, width, bg)
	}
	textColor := m.theme.CommentFg
	if c.Resolved {
		textColor = m.theme.Dim
	}
	body := fitWidth(fg(textColor, row.text), inner)
	return m.commentBoxRow(body, inner, width, bg)
}
