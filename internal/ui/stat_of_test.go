package ui

import (
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/diff"
)

// refStatOf is the old statOf built from per-segment fg and a joined slice.
func refStatOf(f *diff.FileEntry, th Theme) (string, int) {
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
	return strings.Join(parts, ""), plain
}

func TestStatOfMatchesReference(t *testing.T) {
	files := []*diff.FileEntry{
		nil,
		{Status: diff.Modified},
		{Status: diff.Modified, Added: 0, Deleted: 5},
		{Status: diff.Modified, Added: 5, Deleted: 0},
		{Status: diff.Modified, Added: 3, Deleted: 4},
		{Status: diff.Modified, Added: 12345, Deleted: 67890},
		{IsBinary: true},
		{Status: diff.Added},
		{Status: diff.Added, Added: 10},
		{Status: diff.Deleted},
		{Status: diff.Deleted, Deleted: 7},
		{Status: diff.Untracked},
		{Status: diff.Untracked, Added: 2},
	}
	themes := []Theme{themes["dark"], monoTheme, {Added: "", Deleted: ""}, {Added: "75", Deleted: "167"}, {Added: "#112233", Deleted: "196"}}
	for _, th := range themes {
		for _, f := range files {
			got, gotW := statOf(f, th)
			want, wantW := refStatOf(f, th)
			if got != want || gotW != wantW {
				t.Errorf("statOf(%+v, %+v) = (%q, %d), want (%q, %d)", f, th, got, gotW, want, wantW)
			}
			if f != nil && got != "" && gotW != vw(got) {
				t.Errorf("statOf width = %d, vw = %d for %q", gotW, vw(got), got)
			}
		}
	}
}
