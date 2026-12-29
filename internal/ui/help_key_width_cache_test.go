package ui

import (
	"testing"
)

func TestHelpKeyWidthCachedMatchesFullScan(t *testing.T) {
	want := helpKeyCol
	for _, e := range keymap {
		if e.HelpSec == "" || e.Keys == "" {
			continue
		}
		if kw := vw(e.Keys) + 1; kw > want {
			want = kw
		}
	}
	if got := helpKeyWidth(); got != want {
		t.Fatalf("helpKeyWidth() = %d, want %d", got, want)
	}
	if got := computeHelpKeyWidth(); got != want {
		t.Fatalf("computeHelpKeyWidth() = %d, want %d", got, want)
	}
	for i := 0; i < 3; i++ {
		if got := helpKeyWidth(); got != want {
			t.Fatalf("repeat %d: helpKeyWidth() = %d, want %d", i, got, want)
		}
	}
}

func TestHelpDescWidthUsesCachedKeyWidth(t *testing.T) {
	m := model{width: 100}
	want := 100 - (3 + helpKeyWidth())
	if got := m.helpDescWidth(); got != want {
		t.Fatalf("helpDescWidth() = %d, want %d", got, want)
	}
	m.width = 1
	if got := m.helpDescWidth(); got != 1 {
		t.Fatalf("narrow helpDescWidth() = %d, want 1", got)
	}
}
