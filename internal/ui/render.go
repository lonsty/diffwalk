package ui

import (
	"fmt"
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

func itoa(n int) string { return fmt.Sprint(n) }

// countNoun renders a count with its English noun in the right number:
// "1 file", "2 files", "0 files". Used for title and notice copy.
func countNoun(n int, singular string) string {
	if n == 1 {
		return "1 " + singular
	}
	return strconv.Itoa(n) + " " + singular + "s"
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
	fields := strings.Split(params, ";")
	kept := make([]string, 0, len(fields))
	reset := false
	for i := 0; i < len(fields); i++ {
		f := fields[i]
		if f == "" {
			reset = true
			continue
		}
		n, err := strconv.Atoi(f)
		if err != nil {
			kept = append(kept, f)
			continue
		}
		switch n {
		case 0:
			reset = true
			kept = append(kept, "0")
		case 48:
			// 48;2;r;g;b (5 values total) or 48;5;n (3 values total).
			if i+1 < len(fields) {
				switch strings.SplitN(fields[i+1], ":", 2)[0] {
				case "2":
					i += 4
				case "5":
					i += 2
				default:
					i++
				}
			}
		case 49:
			// default background: dropped while highlighted
		case 38, 58:
			// Extended foreground / underline colour: keep it together with its
			// arguments so an RGB triple whose components include 0 is not
			// mistaken for a reset.
			kept = append(kept, f)
			if i+1 < len(fields) {
				switch strings.SplitN(fields[i+1], ":", 2)[0] {
				case "2":
					end := i + 5
					if end > len(fields) {
						end = len(fields)
					}
					kept = append(kept, fields[i+1:end]...)
					i = end - 1
				case "5":
					end := i + 3
					if end > len(fields) {
						end = len(fields)
					}
					kept = append(kept, fields[i+1:end]...)
					i = end - 1
				default:
					kept = append(kept, fields[i+1])
					i++
				}
			}
		default:
			kept = append(kept, f)
		}
	}
	if len(kept) == 0 {
		return "", reset
	}
	return strings.Join(kept, ";"), reset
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

// statOf returns (coloured stat, visible width).
func statOf(f *diff.FileEntry, th Theme) (string, int) {
	if f == nil {
		return "", 0
	}
	if f.IsBinary {
		return fg(th.Dim, "bin"), 3
	}
	if f.Status == diff.Added {
		if f.Added == 0 && f.Deleted == 0 {
			return fg(th.Added, "A"), 1
		}
	}
	if f.Status == diff.Deleted {
		return fg(th.Deleted, "D"), 1
	}
	if f.Status == diff.Untracked && f.Added == 0 && f.Deleted == 0 {
		return fg(th.Untracked, "?"), 1
	}
	var parts []string
	plain := 0
	if f.Added > 0 {
		s := "+" + itoa(f.Added)
		parts = append(parts, fg(th.Added, s))
		plain += len(s)
	}
	if f.Deleted > 0 {
		s := "-" + itoa(f.Deleted)
		if len(parts) > 0 {
			parts = append(parts, " ")
			plain++
		}
		parts = append(parts, fg(th.Deleted, s))
		plain += len(s)
	}
	if len(parts) == 0 {
		return "", 0
	}
	return strings.Join(parts, ""), plain
}
