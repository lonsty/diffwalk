package ui

import (
	"strings"
	"testing"
)

func TestDiffEmptyStateReusesPlainLines(t *testing.T) {
	cases := []struct {
		name  string
		text  []string
		empty bool
	}{
		{"only no changes", []string{"\x1b[2m(no changes)\x1b[0m"}, true},
		{"blank lines only", []string{"", "   ", "\x1b[2m  \x1b[0m"}, true},
		{"has code line", []string{"\x1b[2m(no changes)\x1b[0m", "added line"}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := diffModelWithLines(t, tc.text)
			for i := 0; i < 3; i++ {
				out := stripANSI(m.View())
				gotEmpty := strings.Contains(out, "no changes in this file")
				if gotEmpty != tc.empty {
					t.Fatalf("render %d: empty=%v want %v:\n%s", i, gotEmpty, tc.empty, out)
				}
			}
		})
	}
}

func TestDiffEmptyStateFallbackWithoutPlainLines(t *testing.T) {
	// A model built directly (without applyDiffLoaded) sets only diffLines.
	m := model{
		cur:       pageDiff,
		width:     100,
		height:    30,
		theme:     DefaultOptions().Theme,
		opts:      DefaultOptions(),
		diffLines: []string{"\x1b[2m(no changes)\x1b[0m"},
	}
	if out := stripANSI(m.View()); !strings.Contains(out, "no changes in this file") {
		t.Fatalf("fallback empty detection failed:\n%s", out)
	}
	m.diffLines = []string{"real content"}
	if out := stripANSI(m.View()); strings.Contains(out, "no changes in this file") {
		t.Fatalf("fallback non-empty detection failed:\n%s", out)
	}
}
