package ui

import (
	"reflect"
	"testing"
)

func TestFindHunksPlainMatchesFindHunks(t *testing.T) {
	lines := []string{
		"@@ -1,2 +1,3 @@ func hi() {",
		"\033[38;5;75m@@ -10,2 +10,3 @@\033[39m",
		"\033[38;5;75m 1 ⋮ 1 │a @@ inline\033[39m",
		"@@",
		"\033[2m@@\033[0m",
		"@@x not a heading",
		"plain text",
	}
	plain := plainTexts(lines)
	got := findHunksPlain(plain)
	want := findHunks(lines)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("findHunksPlain = %v, findHunks = %v", got, want)
	}
	if len(got) != 4 || got[0] != 0 || got[1] != 1 || got[2] != 3 || got[3] != 4 {
		t.Fatalf("hunks = %v, want [0 1 3 4]", got)
	}
}

func TestApplyDiffLoadedHunkIndicesUsePlainText(t *testing.T) {
	m := diffModelWithLines(t, []string{
		"\033[38;5;75m@@ -1 +1 @@\033[39m",
		"  1 ⋮  1 │code",
		"\033[38;5;75m@@ -5 +5 @@\033[39m",
		"  5 ⋮  5 │more",
	})
	if len(m.diffHunks) != 2 || m.diffHunks[0] != 0 || m.diffHunks[1] != 2 {
		t.Fatalf("diffHunks = %v, want [0 2]", m.diffHunks)
	}
}
