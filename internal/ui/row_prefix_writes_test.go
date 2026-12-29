package ui

import (
	"testing"

	"github.com/lonsty/diffwalk/internal/diff"
)

func TestStatusLetterSpaceMatchesString(t *testing.T) {
	for _, st := range []byte{'A', 'D', 'M', 'R', '?'} {
		if got, want := statusLetterSpace(st), string(st)+" "; got != want {
			t.Fatalf("statusLetterSpace(%q) = %q, want %q", st, got, want)
		}
	}
	if got, want := statusLetterSpace('X'), "M "; got != want {
		t.Fatalf("statusLetterSpace(X) = %q, want %q", got, want)
	}
}

func TestAddDiffBarMatchesDiffBarFill(t *testing.T) {
	_, base := newModelRepo(t)
	files := []*diff.FileEntry{
		nil,
		{Path: "a", Status: diff.Modified, Added: 3, Deleted: 1},
		{Path: "b", Status: diff.Modified, Added: 50, Deleted: 0},
		{Path: "c", Status: diff.Modified, Added: 0, Deleted: 20},
		{Path: "d", Status: diff.Modified, Added: 1, Deleted: 1},
		{Path: "e", Status: diff.Modified, Added: 30, Deleted: 20, Reviewed: true},
		{Path: "f", Status: diff.Modified, Added: 30, Deleted: 20, LowAttention: true},
		{Path: "g", IsBinary: true},
		{Path: "h", Status: diff.Added},
		{Path: "i", Status: diff.Modified, Added: 12345, Deleted: 67890},
	}
	for _, th := range []Theme{themes["dark"], monoTheme, {Added: "", Deleted: "75"}} {
		for _, width := range []int{10, 20, 40, 60, 100, 200} {
			for _, f := range files {
				m := base
				m.theme = th
				m.maxChange = 100
				barW := diffBarWidthFor(width)
				var b lineBuilder
				m.addDiffBar(&b, f, width, barW)
				got := b.String()
				var ref lineBuilder
				ref.add(fill(m.diffBar(f, width), barW))
				want := ref.String()
				if got != want {
					t.Fatalf("addDiffBar(f=%+v th=%+v width=%d) = %q, want %q", f, th, width, got, want)
				}
				if b.Width() != ref.Width() {
					t.Fatalf("addDiffBar width = %d, want %d", b.Width(), ref.Width())
				}
			}
		}
	}
}

func TestAddColoredKnownAndBoldMatchReference(t *testing.T) {
	for _, th := range []Theme{themes["dark"], monoTheme, {Added: "", Deleted: "75"}} {
		for _, s := range []string{"", " ", "A ", "+57 -11", "✓", "中文"} {
			w := vw(s)
			var got lineBuilder
			got.addColoredKnown(th.Added, s, w)
			var want lineBuilder
			want.add(fg(th.Added, s))
			if got.String() != want.String() {
				t.Fatalf("addColoredKnown(%q) = %q, want %q", s, got.String(), want.String())
			}
			var wantB lineBuilder
			wantB.add(bold(fg(th.Added, s)))
			var gotB lineBuilder
			gotB.addBoldColored(th.Added, s)
			if gotB.String() != wantB.String() {
				t.Fatalf("addBoldColored(%q) = %q, want %q", s, gotB.String(), wantB.String())
			}
		}
	}
}
