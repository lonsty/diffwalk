package ui

import (
	"fmt"
	"strings"

	"github.com/lonsty/diffwalk/internal/diff"
)

// stripANSI removes ANSI SGR sequences. Only SGR (ESC [ ... m) sequences are
// produced by this program and by delta, so a simple state machine suffices
// for display purposes.
func stripANSI(s string) string {
	var b strings.Builder
	inEsc := false
	for _, r := range s {
		if r == '\033' {
			inEsc = true
			continue
		}
		if inEsc {
			if r == 'm' {
				inEsc = false
			}
			continue
		}
		b.WriteRune(r)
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
