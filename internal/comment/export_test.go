package comment

import (
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/git"
)

func TestFormatExact(t *testing.T) {
	comments := map[string]map[string]Comment{
		"b.go": {
			"c2": {ID: "c2", Old: 6, New: 7, Quote: "b line", Text: "fix b\nsecond line"},
		},
		"a.go": {
			"c1": {ID: "c1", Old: 0, New: 42, Quote: "a line", Text: "fix a"},
			"c3": {ID: "c3", Old: 3, New: 0, Quote: "gone", Text: "deleted note"},
		},
	}
	got := Format("svc", git.Ref{Branch: "master"}, git.Ref{}, git.CompareTwoDot, comments)
	want := `# diffwalk review comments
repo: svc | source: master | target: working tree | compare: two-dot | comments: 3

## a.go

### [c3] old:3
> gone

deleted note

### [c1] new:42
> a line

fix a

## b.go

### [c2] new:7 old:6
> b line

fix b
second line
`
	if got != want {
		t.Fatalf("Format mismatch:\n--- got ---\n%s\n--- want ---\n%s", got, want)
	}
}

func TestFormatThreeDotEmptyAndSkipsResolved(t *testing.T) {
	if got := Format("svc", git.Ref{Branch: "main"}, git.Ref{Branch: "feat"}, git.CompareThreeDot, map[string]map[string]Comment{}); !strings.Contains(got, "compare: three-dot") || !strings.Contains(got, "comments: 0") {
		t.Fatalf("header wrong:\n%s", got)
	}
	got := Format("svc", git.Ref{Branch: "main"}, git.Ref{Branch: "feat"}, git.CompareThreeDot, map[string]map[string]Comment{
		"a.go": {
			"c1": {ID: "c1", New: 1, Text: "done", Resolved: true},
			"c2": {ID: "c2", New: 2, Text: "open"},
		},
	})
	if strings.Contains(got, "done") || !strings.Contains(got, "comments: 1") || strings.Contains(got, "[c1]") {
		t.Fatalf("resolved should be skipped:\n%s", got)
	}
}
