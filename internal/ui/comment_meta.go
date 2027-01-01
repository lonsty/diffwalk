package ui

import (
	"strconv"
	"strings"

	"github.com/lonsty/diffwalk/internal/comment"
)

// diffLineMeta describes one rendered diff line: its source line numbers and
// whether a review comment can be attached to it.
type diffLineMeta struct {
	old          int
	new          int
	commentable  bool
	continuation bool // wrapped visual line of the previous long code line
	groupEnd     bool // last visual row of a wrapped code line group
	quote        string
}

// parseDiffMeta maps each rendered, ANSI-stripped diff line to its source line
// numbers. It understands three shapes:
//
//   - delta unified with --line-numbers: "  1 ⋮  1 │code"
//   - delta side-by-side: "│  1 │code sp │  1 │code"
//   - raw unified diff (delta missing): "@@ -a,b +c,d @@" with +/-/space rows
//
// Lines without a line number (hunk headers, "\ No newline" markers, raw diff
// metadata) are not commentable. Wrapped side-by-side continuation lines have
// no numbers and inherit the previous commentable line's numbers.
func parseDiffMeta(plain []string, width int) []diffLineMeta {
	if len(plain) == 0 {
		return nil
	}
	var out []diffLineMeta
	sideBySide := false
	for _, ln := range plain {
		if strings.HasPrefix(ln, "│") {
			sideBySide = true
			break
		}
	}
	if sideBySide {
		out = parseSideBySideMeta(plain, width)
	} else {
		// Parse unified in one pass and remember whether any line matched, so
		// detecting the format does not parse every line a second time. When
		// no line parses as unified, fall back to raw unified parsing.
		out = parseUnifiedMetaLines(plain)
		hasUnified := false
		for i := range out {
			if out[i].commentable {
				hasUnified = true
				break
			}
		}
		if !hasUnified {
			out = parseRawUnifiedMeta(plain)
		}
	}
	markGroupEnds(out)
	return out
}

// markGroupEnds marks the last visual row of every wrapped code line group.
// A side-by-side code line that wraps becomes one numbered row followed by
// zero or more continuation rows sharing its anchor; only the group's last row
// carries groupEnd so an inline comment card is attached once, below the whole
// wrapped line. Rows that do not wrap are their own group end.
func markGroupEnds(meta []diffLineMeta) {
	for i := range meta {
		if !meta[i].commentable {
			continue
		}
		meta[i].groupEnd = true
		if i+1 < len(meta) {
			n := meta[i+1]
			if n.continuation && n.old == meta[i].old && n.new == meta[i].new {
				meta[i].groupEnd = false
			}
		}
	}
}

// parseUnifiedMeta parses one delta unified line: old ⋮ new │code.
func parseUnifiedMeta(line string) (diffLineMeta, bool) {
	if strings.HasPrefix(line, "@@") || strings.HasPrefix(line, `\`) {
		return diffLineMeta{}, false
	}
	sep := strings.Index(line, "⋮")
	if sep < 0 {
		return diffLineMeta{}, false
	}
	bar := strings.Index(line[sep:], "│")
	if bar < 0 {
		return diffLineMeta{}, false
	}
	bar += sep
	oldTxt := strings.TrimSpace(line[:sep])
	newTxt := strings.TrimSpace(line[sep+len("⋮") : bar])
	// Reject lines where the gutter is not purely digits/spaces (this avoids
	// matching arbitrary code that happens to contain both glyphs).
	if !digitsOrEmpty(oldTxt) || !digitsOrEmpty(newTxt) {
		return diffLineMeta{}, false
	}
	if oldTxt == "" && newTxt == "" {
		return diffLineMeta{}, false
	}
	m := diffLineMeta{
		old:         atoiOrZero(oldTxt),
		new:         atoiOrZero(newTxt),
		commentable: true,
		quote:       strings.TrimRight(line[bar+len("│"):], " \t"),
	}
	return m, true
}

func parseUnifiedMetaLines(plain []string) []diffLineMeta {
	out := make([]diffLineMeta, len(plain))
	for i, ln := range plain {
		if m, ok := parseUnifiedMeta(ln); ok {
			out[i] = m
		}
	}
	return out
}

// parseSideBySideMeta parses delta's side-by-side rows. The layout is:
//
//	│<old>│<left code padded>│<new>│<right code>
//
// where the middle separator sits at column width/2.
func parseSideBySideMeta(plain []string, width int) []diffLineMeta {
	out := make([]diffLineMeta, len(plain))
	mid := width / 2
	var prev struct {
		valid    bool
		old, new int
		quote    string
	}
	for i, ln := range plain {
		if strings.HasPrefix(ln, "@@") || strings.HasPrefix(ln, `\`) {
			prev.valid = false
			continue
		}
		if !strings.HasPrefix(ln, "│") {
			prev.valid = false
			continue
		}
		// Find the closing bar of the left number gutter. The leading bar is
		// three bytes in UTF-8, so search after its full byte length.
		lead := len("│")
		endLRel := strings.Index(ln[lead:], "│")
		if endLRel < 0 {
			continue
		}
		endL := lead + endLRel
		// Byte indexes in ln are safe here because the gutter prefix is ASCII
		// plus multi-byte box bars; locate the mid separator by scanning for
		// the │ at or just past the center column. Delta pads one side with
		// spaces to a fixed column, so the separator is the nearest │ at or
		// after floor(width/2) (falling back a column when the right gutter is
		// empty and the left code ends right before it).
		midByte := sideMidBar(ln, mid)
		if midByte < 0 {
			continue
		}
		endRRel := strings.Index(ln[midByte+len("│"):], "│")
		if endRRel < 0 {
			continue
		}
		endR := midByte + len("│") + endRRel
		oldTxt := strings.TrimSpace(ln[lead:endL])
		newTxt := strings.TrimSpace(ln[midByte+lead : endR])
		leftCode := ln[endL+lead : midByte]
		rightCode := ln[endR+lead:]
		if !digitsOrEmpty(oldTxt) || !digitsOrEmpty(newTxt) {
			continue
		}
		m := diffLineMeta{old: atoiOrZero(oldTxt), new: atoiOrZero(newTxt)}
		if m.old > 0 || m.new > 0 {
			m.commentable = true
			if m.new > 0 {
				m.quote = cleanSideQuote(rightCode)
			} else {
				m.quote = cleanSideQuote(leftCode)
			}
			prev.valid, prev.old, prev.new, prev.quote = true, m.old, m.new, m.quote
			out[i] = m
			continue
		}
		// No numbers on either side: a wrapped continuation row when one side
		// carries content, otherwise an alignment blank row.
		l := strings.TrimSpace(strings.TrimSuffix(strings.TrimRight(leftCode, " "), "↵"))
		r := strings.TrimSpace(strings.TrimSuffix(strings.TrimRight(rightCode, " "), "↵"))
		if (l == "" && r == "") || !prev.valid {
			continue
		}
		m.old, m.new = prev.old, prev.new
		m.commentable = true
		m.continuation = true
		m.quote = prev.quote
		out[i] = m
	}
	return out
}

func cleanSideQuote(s string) string {
	s = strings.TrimRight(s, " ")
	s = strings.TrimSuffix(s, "↵")
	return strings.TrimRight(s, " ")
}

// sideMidBar locates the byte offset of the side-by-side middle separator,
// the │ at the center column (or the first │ at/after it when delta's column
// padding shifts the bar by a cell for wide characters).
func sideMidBar(line string, mid int) int {
	for i, r := range line {
		if r != '│' {
			continue
		}
		col := vw(line[:i])
		if col == mid {
			return i
		}
		if col > mid {
			// Allow a one-column drift for wide runes before the bar.
			if col == mid+1 {
				return i
			}
			return -1
		}
	}
	return -1
}

// parseRawUnifiedMeta handles a plain unified diff when delta is unavailable.
func parseRawUnifiedMeta(plain []string) []diffLineMeta {
	out := make([]diffLineMeta, len(plain))
	oldLine, newLine := 0, 0
	inHunk := false
	for i, ln := range plain {
		if strings.HasPrefix(ln, "@@") {
			oldLine, newLine = parseHunkStart(ln)
			inHunk = true
			continue
		}
		if !inHunk {
			continue
		}
		if strings.HasPrefix(ln, `\`) {
			continue
		}
		if strings.HasPrefix(ln, "+") {
			out[i] = diffLineMeta{new: newLine, commentable: true, quote: ln[1:]}
			newLine++
			continue
		}
		if strings.HasPrefix(ln, "-") {
			out[i] = diffLineMeta{old: oldLine, commentable: true, quote: ln[1:]}
			oldLine++
			continue
		}
		if strings.HasPrefix(ln, " ") {
			out[i] = diffLineMeta{old: oldLine, new: newLine, commentable: true, quote: ln[1:]}
			oldLine++
			newLine++
			continue
		}
		// Empty or metadata lines inside a hunk are not commentable.
	}
	return out
}

// parseRawDiffLineTexts maps each commentable line anchor of a raw unified
// diff to its complete original line text: everything after the diff prefix,
// with the trailing "\r" removed but tabs and trailing spaces preserved.
// Context lines are keyed by their new-side anchor (anchorKey uses new when
// present); deleted lines use their old-side anchor. Rendering through delta
// can wrap or truncate long lines, so comments capture their quote from here
// when the raw diff is available.
func parseRawDiffLineTexts(raw string) map[string]string {
	if raw == "" {
		return nil
	}
	out := map[string]string{}
	oldLine, newLine := 0, 0
	inHunk := false
	for _, ln := range strings.Split(raw, "\n") {
		ln = strings.TrimSuffix(ln, "\r")
		if strings.HasPrefix(ln, "@@") {
			oldLine, newLine = parseHunkStart(ln)
			inHunk = true
			continue
		}
		if !inHunk {
			continue
		}
		if strings.HasPrefix(ln, `\`) {
			continue
		}
		switch {
		case strings.HasPrefix(ln, "+"):
			out[anchorKey(0, newLine)] = ln[1:]
			newLine++
		case strings.HasPrefix(ln, "-"):
			out[anchorKey(oldLine, 0)] = ln[1:]
			oldLine++
		case strings.HasPrefix(ln, " "):
			out[anchorKey(oldLine, newLine)] = ln[1:]
			oldLine++
			newLine++
		}
	}
	return out
}

// parseHunkStart extracts old and new start lines from "@@ -a,b +c,d @@".
func parseHunkStart(line string) (oldLine, newLine int) {
	if i := strings.Index(line, "@@"); i >= 0 {
		if j := strings.Index(line[i+2:], "@@"); j >= 0 {
			// Only the range part between the two "@@" markers belongs to the
			// header; trailing context (e.g. a function signature with "-1")
			// must not overwrite the parsed start lines.
			line = line[:i+2+j]
		}
	}
	fields := strings.Fields(line)
	for _, f := range fields {
		if strings.HasPrefix(f, "-") && len(f) > 1 {
			oldLine = atoiOrZero(strings.SplitN(f[1:], ",", 2)[0])
		}
		if strings.HasPrefix(f, "+") && len(f) > 1 {
			newLine = atoiOrZero(strings.SplitN(f[1:], ",", 2)[0])
		}
	}
	return
}

// sameCommentLine reports whether rendered rows a and b are the same logical
// code line: the same row, or rows of one wrapped line group (side-by-side
// continuations inherit their anchor). Selection and comment actions treat a
// wrapped line as one unit.
func (m model) sameCommentLine(a, b int) bool {
	if a == b {
		return true
	}
	if a < 0 || b < 0 || a >= len(m.diffMeta) || b >= len(m.diffMeta) {
		return false
	}
	ma, mb := m.diffMeta[a], m.diffMeta[b]
	if !ma.commentable || !mb.commentable {
		return false
	}
	if ma.old != mb.old || ma.new != mb.new {
		return false
	}
	return ma.continuation || mb.continuation
}

// logicalLine returns the first rendered row of the wrapped group row belongs
// to. Rows outside a wrapped group map to themselves. Keyboard movement and
// clicks normalize the diff cursor through this so a wrapped line counts as
// one logical line, matching the whole-group selection highlight.
func (m model) logicalLine(i int) int {
	if i < 0 || i >= len(m.diffMeta) {
		return i
	}
	mi := m.diffMeta[i]
	if !mi.commentable {
		return i
	}
	for i > 0 {
		prev := m.diffMeta[i-1]
		// A continuation row directly follows the row it continues and shares
		// its anchor, so walking back while the current row is a continuation
		// lands on the numbered row that starts the group.
		if !mi.continuation || !prev.commentable || prev.old != mi.old || prev.new != mi.new {
			break
		}
		i--
		mi = prev
	}
	return i
}

// logicalLineByDelta returns the rendered row one logical line above (dir<0)
// or below (dir>0) row, landing on the first row of that line's group. It
// returns row itself when no further logical line exists.
func (m model) logicalLineByDelta(row, dir int) int {
	if len(m.diffMeta) == 0 {
		return row
	}
	row = clamp(row, 0, len(m.diffMeta)-1)
	if dir < 0 {
		prev := m.logicalLine(row)
		if prev <= 0 {
			return prev
		}
		return m.logicalLine(prev - 1)
	}
	// Step past the current group's continuation rows, then land on the next
	// row whatever it is (a numbered line, a hunk header, or a non-commentable
	// line); the next group's first row is itself.
	i := m.logicalLine(row)
	for i+1 < len(m.diffMeta) && m.diffMeta[i+1].commentable && m.diffMeta[i+1].continuation &&
		m.diffMeta[i+1].old == m.diffMeta[i].old && m.diffMeta[i+1].new == m.diffMeta[i].new {
		i++
	}
	if i+1 < len(m.diffMeta) {
		return i + 1
	}
	return i
}

// anchorKey identifies a comment's line: the new-side line number when it has
// one (context and added lines), otherwise the old-side number (deleted lines).
func anchorKey(old, new int) string { return comment.AnchorKey(old, new) }

func digitsOrEmpty(s string) bool {
	if s == "" {
		return true
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func atoiOrZero(s string) int {
	n, _ := strconv.Atoi(strings.TrimSpace(s))
	return n
}

// parseRawDiffHunks splits a raw unified diff into its hunks: each entry starts
// at an "@@" header line and runs up to the line before the next "@@" header
// (or the end of the diff), keeping a trailing newline on the final line. File
// headers ("diff --git", index, ---, +++ and rename metadata) are excluded, and
// the real line text is kept verbatim (no delta decoration or wrapping).
func parseRawDiffHunks(raw string) []string {
	if raw == "" {
		return nil
	}
	raw = strings.TrimSuffix(raw, "\n")
	var hunks []string
	var cur []string
	for _, ln := range strings.Split(raw, "\n") {
		if rawHunkHeader(ln) {
			if len(cur) > 0 {
				hunks = append(hunks, strings.Join(cur, "\n")+"\n")
			}
			cur = []string{ln}
			continue
		}
		if len(cur) > 0 {
			cur = append(cur, ln)
		}
	}
	if len(cur) > 0 {
		hunks = append(hunks, strings.Join(cur, "\n")+"\n")
	}
	return hunks
}

// rawHunkHeader reports whether a raw diff line is a hunk header using the
// same shape findHunksPlain accepts, so diffRawHunks stays aligned with
// diffHunks even when a body line happens to start with "@@".
func rawHunkHeader(ln string) bool {
	return strings.HasPrefix(ln, "@@ ") || ln == "@@"
}
