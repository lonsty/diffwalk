package ui

import (
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/diff"
)

// refDiffBar is the previous diffBar (colour then stripANSI+faint when dimmed).
func refDiffBar(m model, f *diff.FileEntry, width int) string {
	if f == nil || f.IsBinary || m.maxChange <= 0 {
		return ""
	}
	total := f.Added + f.Deleted
	if total <= 0 {
		return ""
	}
	maxW := diffBarWidthFor(width)
	barLen := int(float64(total)/float64(m.maxChange)*float64(maxW) + 0.5)
	if barLen < 1 {
		barLen = 1
	}
	if barLen > maxW {
		barLen = maxW
	}
	var plus int
	switch {
	case f.Added == 0:
		plus = 0
	case f.Deleted == 0:
		plus = barLen
	case barLen == 1:
		if f.Added >= f.Deleted {
			plus = 1
		}
	default:
		plus = int(float64(f.Added)/float64(total)*float64(barLen) + 0.5)
		if plus < 1 {
			plus = 1
		}
		if plus > barLen-1 {
			plus = barLen - 1
		}
	}
	minus := barLen - plus
	var b strings.Builder
	if plus > 0 {
		b.WriteString(fg(m.theme.Added, strings.Repeat("+", plus)))
	}
	if minus > 0 {
		b.WriteString(fg(m.theme.Deleted, strings.Repeat("-", minus)))
	}
	bar := b.String()
	if f.Reviewed || f.LowAttention {
		bar = faint(stripANSI(bar))
	}
	return bar
}

func TestStatOfPlainAndColouredMatch(t *testing.T) {
	th := themes["dark"]
	files := []*diff.FileEntry{
		nil,
		{IsBinary: true},
		{Status: diff.Added},
		{Status: diff.Added, Added: 4},
		{Status: diff.Deleted},
		{Status: diff.Deleted, Added: 1, Deleted: 2},
		{Status: diff.Untracked},
		{Status: diff.Untracked, Added: 3},
		{Status: diff.Modified, Added: 5, Deleted: 0},
		{Status: diff.Modified, Added: 0, Deleted: 7},
		{Status: diff.Modified, Added: 12, Deleted: 34},
	}
	for _, f := range files {
		plain, pw := statOfPlain(f)
		col, cw := statOf(f, th)
		if plain != stripANSI(col) {
			t.Fatalf("statOfPlain(%+v) = %q, stripANSI(statOf) = %q", f, plain, stripANSI(col))
		}
		if pw != cw || pw != len(plain) {
			t.Fatalf("width mismatch for %+v: plain=%d col=%d len=%d", f, pw, cw, len(plain))
		}
	}
}

func TestDiffBarMatchesReference(t *testing.T) {
	m := testModel(0)
	m.maxChange = 40
	m.width = 100
	files := []*diff.FileEntry{
		nil,
		{IsBinary: true, Added: 5, Deleted: 5},
		{Added: 3, Deleted: 1},
		{Added: 0, Deleted: 0},
		{Added: 30, Deleted: 10},
		{Added: 30, Deleted: 10, Reviewed: true},
		{Added: 30, Deleted: 10, LowAttention: true},
		{Added: 1, Deleted: 40, Reviewed: true},
	}
	for _, th := range []Theme{themes["dark"], themes["light"], monoTheme} {
		m.theme = th
		for _, width := range []int{20, 40, 100, 160} {
			for _, f := range files {
				got := m.diffBar(f, width)
				want := refDiffBar(m, f, width)
				if got != want {
					t.Fatalf("theme=%s width=%d file=%+v: diffBar = %q, want %q", th.Name, width, f, got, want)
				}
			}
		}
	}
}
