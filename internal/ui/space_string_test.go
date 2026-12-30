package ui

import (
	"strings"
	"testing"
	"unsafe"
)

func TestSpaceStringMatchesStringsRepeat(t *testing.T) {
	for n := -2; n <= 1200; n++ {
		if got, want := spaceString(n), strings.Repeat(" ", max(0, n)); got != want {
			t.Fatalf("spaceString(%d) = %q, want %q", n, got, want)
		}
		if got, want := repeatRule(n), strings.Repeat("─", max(0, n)); got != want {
			t.Fatalf("repeatRule(%d) len %d", n, len(got))
		}
		if got, want := repeatDash(n), strings.Repeat("┄", max(0, n)); got != want {
			t.Fatalf("repeatDash(%d) len %d", n, len(got))
		}
	}
	// The common-width slices share the same backing buffer (no allocation).
	a := spaceString(64)
	b := spaceString(32)
	if unsafe.StringData(a) != unsafe.StringData(b) {
		t.Fatalf("spaceString slices do not share the backing buffer")
	}
	if got := testing.AllocsPerRun(100, func() { _ = spaceString(120) }); got != 0 {
		t.Fatalf("spaceString(120) allocs = %v, want 0", got)
	}
}

// benchSink keeps benchmark results live so the compiler cannot elide the
// allocation (otherwise both benchmarks report 0 allocs).
var benchSink string

func BenchmarkSpaceString(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		benchSink = spaceString(120)
	}
}

func BenchmarkRefSpaceString(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		benchSink = strings.Repeat(" ", 120)
	}
}
