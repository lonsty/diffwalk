package ui

import (
	"strconv"
	"strings"

	"github.com/lonsty/diffwalk/internal/diff"
)

// stripANSI removes ANSI escape sequences (CSI sequences such as SGR and
// cursor-forward), returning the visible text.
func stripANSI(s string) string {
	var b strings.Builder
	esc := 0 // 0 text, 1 saw ESC, 2 inside CSI
	for _, r := range s {
		switch esc {
		case 0:
			if r == '\033' {
				esc = 1
			} else {
				b.WriteRune(r)
			}
		case 1:
			if r == '[' {
				esc = 2
			} else {
				esc = 0
			}
		case 2:
			if r >= 0x40 && r <= 0x7e {
				esc = 0
			}
		}
	}
	return b.String()
}

// plainTexts returns the visible text of each rendered diff line.
func plainTexts(lines []string) []string {
	out := make([]string, len(lines))
	for i, ln := range lines {
		out[i] = stripANSI(ln)
	}
	return out
}

func itoa(n int) string { return strconv.Itoa(n) }

// countNoun renders a count with its English noun in the right number:
// "1 file", "2 files", "0 files". Used for title and notice copy.
func countNoun(n int, singular string) string {
	var b strings.Builder
	b.Grow(len(singular) + 8)
	b.WriteString(strconv.Itoa(n))
	b.WriteByte(' ')
	b.WriteString(singular)
	if n != 1 {
		b.WriteByte('s')
	}
	return b.String()
}

// highlightBg returns the highlight background for a selected or hovered
// row, or "" when the row is plain or the theme cannot represent the colour
// (NO_COLOR/mono). Shared by the row renderers that build the background
// inline through lineBuilder.highlighted and by withHover.
func highlightBg(th Theme, selected, hovered bool) string {
	bg := ""
	switch {
	case selected:
		bg = th.SelBg
	case hovered:
		bg = th.HoverBg
	}
	if bg == "" || sgrBgOpen(bg) == "" {
		return ""
	}
	return bg
}

// withHover applies the two-level selection feedback to a rendered row:
// the selected row gets the deeper SelBg, a hovered-but-unselected row the
// lighter HoverBg. Both wrap the full-width row, so the row width never
// changes when the highlight moves.
//
// delta's own colour sequences end with SGR 0 (a full reset that also clears
// the background), so simply wrapping the line in a background leaves only the
// prefix before the first reset highlighted. The background is therefore
// re-applied after every reset so the highlight spans the entire row.
func withHover(line string, selected, hovered bool, th Theme) string {
	bg := ""
	switch {
	case selected:
		bg = th.SelBg
	case hovered:
		bg = th.HoverBg
	default:
		return line
	}
	return applyBg(line, bg)
}

// sgrBgOpen returns the SGR sequence that sets the background bg, accepting a
// 256-colour index or a "#rrggbb" true-colour value, or "" when bg cannot be
// represented. An invalid background is left alone rather than emitting a
// malformed SGR that the terminal would ignore.
func sgrBgOpen(bg string) string {
	if bg == "" {
		return ""
	}
	return sgrBgOpenSeq(bg)
}

// applyBg wraps line in the 256-colour background bg and keeps that background
// across delta's own colour codes. delta emits a foreground/background SGR for
// almost every token, and either an SGR 0 reset or another background colour
// (e.g. the dark red/green added/deleted backgrounds) would clear the
// highlight, leaving only the gutter before the first reset highlighted.
//
// Background parameters are stripped from every SGR sequence while the rest of
// the attributes (foreground, bold, ...) stay; after a reset the highlight is
// re-asserted. delta's erase-to-end-of-line (CSI 0K) fill is dropped because
// it would erase to the terminal edge with the highlight background instead of
// the diff width the row is padded to.
func applyBg(line, bg string) string {
	open := sgrBgOpen(bg)
	if open == "" {
		return line
	}
	var b strings.Builder
	if strings.IndexByte(line, '\033') < 0 {
		// The scan below only special-cases CSI sequences introduced by
		// ESC '[' (0x1b); without any 0x1b byte it copies every byte of line
		// verbatim and appends the reset, so build open+line+reset directly.
		// All ANSI escape sequences start with ESC (0x1b), so a line with no
		// 0x1b cannot contain one.
		return open + line + "\033[49m"
	}
	b.Grow(len(line) + 16)
	b.WriteString(open)
	for i := 0; i < len(line); {
		if line[i] == '\033' && i+1 < len(line) && line[i+1] == '[' {
			end := i + 2
			for end < len(line) && (line[end] < 0x40 || line[end] > 0x7e) {
				end++
			}
			if end < len(line) {
				final := line[end]
				params := line[i+2 : end]
				switch final {
				case 'm':
					kept, reset := stripBgParams(params)
					if kept != "" {
						b.WriteString("\033[")
						b.WriteString(kept)
						b.WriteString("m")
					} else if reset {
						b.WriteString("\033[0m")
					}
					if reset {
						b.WriteString(open)
					}
					i = end + 1
					continue
				case 'K':
					// Erase-in-line fill: the caller pads the row itself.
					i = end + 1
					continue
				}
				b.WriteString(line[i : end+1])
				i = end + 1
				continue
			}
		}
		b.WriteByte(line[i])
		i++
	}
	b.WriteString("\033[49m")
	return b.String()
}

// stripBgParams removes background-colour parameters from an SGR parameter
// list (48;2;r;g;b, 48;5;n, 48 and 49), keeping every other attribute. It
// returns the remaining SGR parameters and whether the sequence contained a
// reset (SGR 0 or an empty parameter list), so the caller can re-assert its
// background after the reset.
func stripBgParams(params string) (string, bool) {
	if params == "" {
		return "", true
	}
	// Single forward scan over the ';'-separated fields: each field is a
	// slice of params (no field-slice allocation, no SplitN) and kept
	// parameters are written straight to one pre-sized builder. Skipped
	// background fields are consumed as they are read, never re-scanned.
	var b strings.Builder
	b.Grow(len(params))
	pos, more := 0, true
	next := func() (field string, ok bool) {
		if !more {
			return "", false
		}
		start := pos
		if j := strings.IndexByte(params[start:], ';'); j >= 0 {
			pos = start + j + 1
			return params[start : start+j], true
		}
		more = false
		pos = len(params)
		return params[start:], true
	}
	consume := func(n int) {
		for k := 0; k < n; k++ {
			if _, ok := next(); !ok {
				return
			}
		}
	}
	kind := func(field string) string {
		if j := strings.IndexByte(field, ':'); j >= 0 {
			return field[:j]
		}
		return field
	}
	kept := 0
	write := func(f string) {
		if kept > 0 {
			b.WriteByte(';')
		}
		b.WriteString(f)
		kept++
	}
	reset := false
	for {
		f, ok := next()
		if !ok {
			break
		}
		if f == "" {
			reset = true
			continue
		}
		n, err := strconv.Atoi(f)
		if err != nil {
			write(f)
			continue
		}
		switch n {
		case 0:
			reset = true
			write("0")
		case 48:
			// 48;2;r;g;b (5 values total) or 48;5;n (3 values total).
			if f1, ok := next(); ok {
				switch kind(f1) {
				case "2":
					consume(3)
				case "5":
					consume(1)
				}
			}
		case 49:
			// default background: dropped while highlighted
		case 38, 58:
			// Extended foreground / underline colour: keep it together with its
			// arguments so an RGB triple whose components include 0 is not
			// mistaken for a reset.
			write(f)
			if f1, ok := next(); ok {
				write(f1)
				switch kind(f1) {
				case "2":
					for k := 0; k < 3; k++ {
						if arg, ok := next(); ok {
							write(arg)
						}
					}
				case "5":
					if arg, ok := next(); ok {
						write(arg)
					}
				}
			}
		default:
			write(f)
		}
	}
	if kept == 0 {
		return "", reset
	}
	return b.String(), reset
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// statKind is the classification shared by statOf and statOfPlain so their
// forms cannot drift apart.
type statKind int

const (
	statNone statKind = iota
	statBin
	statAdded
	statDeleted
	statUntracked
	statCounts
)

// statKindOf classifies a file's stat without building any text.
func statKindOf(f *diff.FileEntry) statKind {
	if f == nil {
		return statNone
	}
	if f.IsBinary {
		return statBin
	}
	if f.Status == diff.Added && f.Added == 0 && f.Deleted == 0 {
		return statAdded
	}
	if f.Status == diff.Deleted {
		return statDeleted
	}
	if f.Status == diff.Untracked && f.Added == 0 && f.Deleted == 0 {
		return statUntracked
	}
	if f.Added > 0 || f.Deleted > 0 {
		return statCounts
	}
	return statNone
}

// appendStatDigits appends "+N", "-M" or "+N -M" for a counts-kind file
// into buf using stack-buffered strconv.AppendInt (no temporary strings) and
// returns the extended slice.
func appendStatDigits(buf []byte, f *diff.FileEntry) []byte {
	wrote := false
	if f.Added > 0 {
		buf = append(buf, '+')
		buf = strconv.AppendInt(buf, int64(f.Added), 10)
		wrote = true
	}
	if f.Deleted > 0 {
		if wrote {
			buf = append(buf, ' ')
		}
		buf = append(buf, '-')
		buf = strconv.AppendInt(buf, int64(f.Deleted), 10)
	}
	return buf
}

// statOfPlain returns the unstyled stat text for a file and its visible
// width: "bin", "A", "D", "?", "+N", "-M", or "+N -M" (empty for a file with
// no stat). It is the plain form statOf wraps in colour, so callers that
// display it dimmed (reviewed / low-attention) can faint it directly instead
// of stripping the colour back out.
func statOfPlain(f *diff.FileEntry) (string, int) {
	switch statKindOf(f) {
	case statNone:
		return "", 0
	case statBin:
		return "bin", 3
	case statAdded:
		return "A", 1
	case statDeleted:
		return "D", 1
	case statUntracked:
		return "?", 1
	}
	var buf [32]byte
	out := appendStatDigits(buf[:0], f)
	return string(out), len(out)
}

// statFaint returns the dimmed plain stat ("\033[2m+3 -1\033[22m") and its
// visible width in one allocation, without building an intermediate plain
// string or calling faint.
func statFaint(f *diff.FileEntry) (string, int) {
	switch statKindOf(f) {
	case statNone:
		return "", 0
	case statBin:
		return faint("bin"), 3
	case statAdded:
		return faint("A"), 1
	case statDeleted:
		return faint("D"), 1
	case statUntracked:
		return faint("?"), 1
	}
	var buf [48]byte
	out := append(buf[:0], sgrFaint...)
	digits := len(out)
	out = appendStatDigits(out, f)
	w := len(out) - digits
	out = append(out, sgrUnfaint...)
	return string(out), w
}

// statOf returns (coloured stat, visible width).
func statOf(f *diff.FileEntry, th Theme) (string, int) {
	switch statKindOf(f) {
	case statNone:
		return "", 0
	case statBin:
		return fg(th.Dim, "bin"), 3
	case statAdded:
		return fg(th.Added, "A"), 1
	case statDeleted:
		return fg(th.Deleted, "D"), 1
	case statUntracked:
		return fg(th.Untracked, "?"), 1
	}
	// Single pre-sized builder instead of a []string and per-segment fg
	// concatenations: the stat is at most sign+digits, space, sign+digits,
	// plus two truecolor SGR opens and their resets. Digits are written from
	// a stack buffer so no temporary itoa strings are allocated.
	var b strings.Builder
	b.Grow(64)
	var dbuf [24]byte
	plain := 0
	writeSeg := func(sign byte, n int, color string) {
		open := sgrFgOpen(color)
		if open != "" {
			b.WriteString(open)
		}
		b.WriteByte(sign)
		digits := strconv.AppendInt(dbuf[:0], int64(n), 10)
		b.Write(digits)
		if open != "" {
			b.WriteString("\033[39m")
		}
		plain += 1 + len(digits)
	}
	wrote := false
	if f.Added > 0 {
		writeSeg('+', f.Added, th.Added)
		wrote = true
	}
	if f.Deleted > 0 {
		if wrote {
			b.WriteByte(' ')
			plain++
		}
		writeSeg('-', f.Deleted, th.Deleted)
	}
	return b.String(), plain
}
