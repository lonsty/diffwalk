package ui

import (
	"fmt"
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

// withHover applies the two-level selection feedback to a rendered row:
// the selected row gets the deeper SelBg, a hovered-but-unselected row the
// lighter HoverBg. Both wrap the full-width row, so the row width never
// changes when the highlight moves.
func withHover(line string, selected, hovered bool, th Theme) string {
	if selected {
		return bgc(th.SelBg, line)
	}
	if hovered {
		return bgc(th.HoverBg, line)
	}
	return line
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

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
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
