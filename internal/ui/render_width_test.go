package ui

import (
	"strings"
	"testing"
)

func TestVwStripsLikeStripANSIForStyledText(t *testing.T) {
	cases := []string{
		"\033[38;2;1;2;3mhello\033[0m",
		"\033[1;31m中文\033[0m",
		"\033[48;5;75m╭─ ─╮\033[0m",
		"plain",
		"\033[38;5;75m󰆉\033[0m 2/3",
	}
	for _, s := range cases {
		direct := vw(s)
		stripped := vw(stripANSI(s))
		if direct != stripped {
			t.Fatalf("vw(%q)=%d but vw(stripANSI)=%d", s, direct, stripped)
		}
	}
}

func TestCommentBoxTopWidthStable(t *testing.T) {
	m := testModel(0)
	m.width = 80
	theme := m.theme
	title := fg(theme.CommentMeta, "comment · new 2 · alice")
	old := vw(stripANSI(fg(theme.CommentBorder, "╭─ ") + title + fg(theme.CommentBorder, " ")))
	now := vw(fg(theme.CommentBorder, "╭─ ") + title + fg(theme.CommentBorder, " "))
	if old != now {
		t.Fatalf("label width changed: %d vs %d", old, now)
	}
	for _, w := range []int{40, 60, 80} {
		top := m.commentBoxTop(title, "", w)
		if got := vw(top); got != w {
			t.Fatalf("commentBoxTop width %d rendered %d columns: %q", w, got, top)
		}
		if !strings.HasSuffix(stripANSI(top), "╮") {
			t.Fatalf("commentBoxTop width %d missing corner: %q", w, top)
		}
		dashed := m.dashedBoxTop(title, w)
		if got := vw(dashed); got != w {
			t.Fatalf("dashedBoxTop width %d rendered %d columns: %q", w, got, dashed)
		}
	}
	// Narrow widths clip rather than overflow.
	if got := vw(m.commentBoxTop(title, "", 20)); got > 20 {
		t.Fatalf("narrow commentBoxTop overflowed: %d columns", got)
	}
}
