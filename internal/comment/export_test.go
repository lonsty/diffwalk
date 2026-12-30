package comment

import (
	"strings"
	"testing"
	"time"

	"github.com/lonsty/diffwalk/internal/git"
)

func ts(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return t
}

func rootMsg(author, body string, at time.Time) Message {
	return Message{Seq: 1, Author: author, Source: SourceHuman, Body: body, CreatedAt: at}
}

func TestFormatThreadsAndCLIHints(t *testing.T) {
	t0 := ts("2026-12-20T01:00:00Z")
	comments := map[string]map[string]Comment{
		"b.go": {
			"cbbbbbbb": {ID: "cbbbbbbb", Old: 6, New: 7, Quote: "b line", Author: "ann", CreatedAt: t0,
				Messages: []Message{
					rootMsg("ann", "fix b\nsecond line", t0),
					{Seq: 2, Author: "Claude", Source: SourceClaude, Body: "done in b.go", CreatedAt: t0.Add(time.Minute)},
				}},
		},
		"a.go": {
			"caaaaaaa": {ID: "caaaaaaa", Old: 0, New: 42, Quote: "a line", Author: "ann", CreatedAt: t0,
				Messages: []Message{rootMsg("ann", "fix a", t0)}},
			"caaaaaab": {ID: "caaaaaab", Old: 3, New: 0, Quote: "gone", Author: "ann", CreatedAt: t0,
				Messages: []Message{rootMsg("ann", "deleted note", t0)}},
		},
	}
	got := Format("svc", "master..WT", git.Ref{Branch: "master"}, git.Ref{}, git.CompareTwoDot, comments)
	want := `# diffwalk review comments
repo: svc | scope: master..WT | base: master | head: working tree | compare: two-dot | comments: 3
list with: diffwalk comment list --scope master..WT
reply with: diffwalk comment reply <id> --as Claude --message <text> [--resolve]
edit with: diffwalk comment edit <id> [--seq N] --as Claude --message <text>
delete with: diffwalk comment delete <id> --seq N --as Claude
resolve with: diffwalk comment resolve <id> --as Claude
leave open: no command needed; reply without --resolve keeps the thread open

## a.go

### [caaaaaab] old:3
> gone

**ann** (2026-12-20T01:00:00Z):
deleted note

### [caaaaaaa] new:42
> a line

**ann** (2026-12-20T01:00:00Z):
fix a

## b.go

### [cbbbbbbb] new:7 old:6
> b line

**ann** (2026-12-20T01:00:00Z):
fix b
second line

**Claude** (2026-12-20T01:01:00Z):
done in b.go
`
	if got != want {
		t.Fatalf("Format mismatch:\n--- got ---\n%s\n--- want ---\n%s", got, want)
	}
	if !strings.Contains(got, "diffwalk comment reply") || !strings.Contains(got, "diffwalk comment resolve") {
		t.Fatal("missing CLI hints")
	}
}

func TestFormatThreeDotEmptyAndSkipsResolved(t *testing.T) {
	if got := Format("svc", "3dot:main...feat", git.Ref{Branch: "main"}, git.Ref{Branch: "feat"}, git.CompareThreeDot, map[string]map[string]Comment{}); !strings.Contains(got, "compare: three-dot") || !strings.Contains(got, "comments: 0") {
		t.Fatalf("header wrong:\n%s", got)
	}
	got := Format("svc", "3dot:main...feat", git.Ref{Branch: "main"}, git.Ref{Branch: "feat"}, git.CompareThreeDot, map[string]map[string]Comment{
		"a.go": {
			"caaaaaaa": {ID: "caaaaaaa", New: 1, Resolved: true, Messages: []Message{{Seq: 1, Author: "ann", Body: "done"}}},
			"caaaaaab": {ID: "caaaaaab", New: 2, Messages: []Message{{Seq: 1, Author: "ann", Body: "open"}}},
		},
	})
	if strings.Contains(got, "done") || !strings.Contains(got, "comments: 1") || strings.Contains(got, "[caaaaaaa]") {
		t.Fatalf("resolved should be skipped:\n%s", got)
	}
}

func TestFormatWithOptionsIncludeResolved(t *testing.T) {
	comments := map[string]map[string]Comment{
		"a.go": {
			"caaaaaaa": {ID: "caaaaaaa", New: 1, Resolved: true, Messages: []Message{{Seq: 1, Author: "ann", Body: "done"}}},
			"caaaaaab": {ID: "caaaaaab", New: 2, Messages: []Message{{Seq: 1, Author: "ann", Body: "open"}}},
		},
	}
	// Zero options must be byte-identical to Format.
	zero := FormatWithOptions("svc", "master..WT", git.Ref{Branch: "master"}, git.Ref{}, git.CompareTwoDot, comments, FormatOptions{})
	if want := Format("svc", "master..WT", git.Ref{Branch: "master"}, git.Ref{}, git.CompareTwoDot, comments); zero != want {
		t.Fatalf("zero options differ from Format:\ngot  %q\nwant %q", zero, want)
	}
	got := FormatWithOptions("svc", "master..WT", git.Ref{Branch: "master"}, git.Ref{}, git.CompareTwoDot, comments, FormatOptions{IncludeResolved: true})
	if !strings.Contains(got, "comments: 2") || !strings.Contains(got, "[caaaaaaa]") || !strings.Contains(got, "done") || !strings.Contains(got, "[caaaaaab]") {
		t.Fatalf("IncludeResolved omitted a thread or count:\n%s", got)
	}
	// Ordering stays path/line: new:1 (resolved) before new:2 (open).
	if strings.Index(got, "[caaaaaaa]") > strings.Index(got, "[caaaaaab]") {
		t.Fatalf("resolved thread out of order:\n%s", got)
	}
	// FormatWithOptionsCount reports the rendered entry count.
	if text, n := FormatWithOptionsCount("svc", "master..WT", git.Ref{Branch: "master"}, git.Ref{}, git.CompareTwoDot, comments, FormatOptions{}); text != zero || n != 1 {
		t.Fatalf("default count: text equal=%v n=%d, want 1", text == zero, n)
	}
	if _, n := FormatWithOptionsCount("svc", "master..WT", git.Ref{Branch: "master"}, git.Ref{}, git.CompareTwoDot, comments, FormatOptions{IncludeResolved: true}); n != 2 {
		t.Fatalf("include-resolved count = %d, want 2", n)
	}
}
