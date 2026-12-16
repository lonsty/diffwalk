package ui

import (
	"strconv"
	"strings"
)

// diffLineMeta describes one rendered diff line: its source line numbers and
// whether a review comment can be attached to it.
type diffLineMeta struct {
	old          int
	new          int
	commentable  bool
	continuation bool // wrapped visual line of the previous long code line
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
	for _, ln := range plain {
		if strings.HasPrefix(ln, "│") {
			return parseSideBySideMeta(plain, width)
		}
	}
	hasUnified := false
	for _, ln := range plain {
		if _, ok := parseUnifiedMeta(ln); ok {
			hasUnified = true
			break
		}
	}
	if hasUnified {
		return parseUnifiedMetaLines(plain)
	}
	return parseRawUnifiedMeta(plain)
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

// parseHunkStart extracts old and new start lines from "@@ -a,b +c,d @@".
func parseHunkStart(line string) (oldLine, newLine int) {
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

// anchorKey identifies a comment's line: the new-side line number when it has
// one (context and added lines), otherwise the old-side number (deleted lines).
func anchorKey(old, new int) string {
	if new > 0 {
		return "n:" + strconv.Itoa(new)
	}
	return "o:" + strconv.Itoa(old)
}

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
