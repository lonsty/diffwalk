package ui

import (
	"strings"
	"testing"
)

func TestScaffoldLinesMatchesScaffold(t *testing.T) {
	m := testModel(20)
	m.width, m.height = 100, 30
	bodies := [][]string{
		{"one", "two", "three"},
		{},
		{strings.Repeat("x", 200), "short"},
		make([]string, m.bodyHeight()+5),
		make([]string, m.bodyHeight()),
	}
	for i := range bodies[3] {
		bodies[3][i] = "line " + itoa(i)
	}
	for i := range bodies[4] {
		bodies[4][i] = "row " + itoa(i)
	}
	for _, lines := range bodies {
		got := m.scaffoldLines(append([]string(nil), lines...))
		want := m.scaffold(strings.Join(lines, "\n"))
		if got != want {
			t.Fatalf("scaffoldLines differs for %d lines:\ngot:  %q\nwant: %q", len(lines), got, want)
		}
	}
	// Embedded newlines become separate physical rows like the old path.
	withNL := []string{"first", "a\nb", "last"}
	got := m.scaffoldLines(append([]string(nil), withNL...))
	want := m.scaffold(strings.Join(withNL, "\n"))
	if got != want {
		t.Fatalf("embedded newline mismatch:\ngot:  %q\nwant: %q", got, want)
	}
	if n := len(strings.Split(got, "\n")); n != m.height {
		t.Fatalf("embedded newline frame height = %d, want %d", n, m.height)
	}
	// Narrow terminal still truncates rows to width and keeps frame height.
	m.width = 40
	got = m.scaffoldLines([]string{strings.Repeat("y", 120), "short"})
	want = m.scaffold(strings.Join([]string{strings.Repeat("y", 120), "short"}, "\n"))
	if got != want {
		t.Fatalf("narrow scaffoldLines mismatch")
	}
	if n := len(strings.Split(got, "\n")); n != m.height {
		t.Fatalf("narrow frame height = %d, want %d", n, m.height)
	}
	// Spare rows are padded and extra rows truncated to exact frame height.
	if got := len(strings.Split(m.scaffoldLines([]string{"one"}), "\n")); got != m.height {
		t.Fatalf("scaffoldLines height = %d, want %d", got, m.height)
	}
}
