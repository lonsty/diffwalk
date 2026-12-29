package ui

import (
	"testing"

	"github.com/lonsty/diffwalk/internal/comment"
	"github.com/lonsty/diffwalk/internal/diff"
)

func TestMakeStatusTokenKnownMatchesScan(t *testing.T) {
	for _, text := range []string{
		fg("75", "✓"), fg("75", "low"), faint("+57 -11"), faint("bin"),
		"\x1b[38;5;114m+57\x1b[39m \x1b[38;5;167m-11\x1b[39m",
	} {
		ref := makeStatusToken(text)
		got := makeStatusTokenKnown(text, ref.w, ref.simple)
		if got != ref {
			t.Fatalf("makeStatusTokenKnown(%q) = %+v, want %+v", text, got, ref)
		}
	}
}

func TestFileCommentCountsFastPathMatchesCount(t *testing.T) {
	_, m := newModelRepo(t)
	// No comments at all.
	if got := m.fileCommentCounts("a.go"); got != (commentCounts{}) {
		t.Fatalf("no-comment counts = %+v, want zero", got)
	}
	// Outdated map entry without a comment thread: Count iterates only the
	// comment map, so the result is still the zero count.
	m.outdatedComments = map[string]map[string]bool{"old.go": {"n:1": true}}
	if got := m.fileCommentCounts("old.go"); got != (commentCounts{}) {
		t.Fatalf("outdated-only counts = %+v, want zero", got)
	}
	// Real comments with and without outdated state.
	m.comments = map[string]map[string]Comment{
		"a.go": {
			"n:1": {ID: "n:1", New: 1, Messages: []Message{{Seq: 1, Body: "c"}}},
			"n:2": {ID: "n:2", New: 2, Resolved: true, Messages: []Message{{Seq: 1, Body: "c"}}},
		},
		"b.go": {
			"n:3": {ID: "n:3", New: 1, Messages: []Message{{Seq: 1, Body: "c"}}},
		},
	}
	m.outdatedComments = map[string]map[string]bool{"a.go": {"n:1": true}}
	for _, path := range []string{"a.go", "b.go", "none.go"} {
		got := m.fileCommentCounts(path)
		want := comment.Count(m.comments[path], m.outdatedComments[path])
		if got != want {
			t.Fatalf("fileCommentCounts(%q) = %+v, want %+v", path, got, want)
		}
	}
}

func TestStatusZoneSeparatorWidthIsThree(t *testing.T) {
	for _, th := range []Theme{themes["dark"], themes["light"], monoTheme, {Faint: "", Added: "75"}} {
		m := testModel(0)
		m.theme = th
		if got := vw(fg(th.Faint, " · ")); got != 3 {
			t.Fatalf("separator width for %+v = %d, want 3", th, got)
		}
	}
}

func TestAppendStatusTokensFixedWidthsMatchScan(t *testing.T) {
	files := []*diff.FileEntry{
		{Path: "a.go", Status: diff.Modified, Added: 3, Deleted: 1},
		{Path: "b.go", Status: diff.Modified, Added: 3, Deleted: 1, Reviewed: true},
		{Path: "c.lock", Status: diff.Modified, Added: 9, Deleted: 0, LowAttention: true},
		{Path: "d.go", Status: diff.Added},
		{Path: "e.go", IsBinary: true},
	}
	for _, th := range []Theme{themes["dark"], monoTheme, {Reviewed: "", LowAttention: "75"}} {
		m := testModel(0)
		m.theme = th
		for _, f := range files {
			tokens := m.appendStatusTokens(nil, f)
			texts := m.fileStatusZone(f)
			if len(tokens) != len(texts) {
				t.Fatalf("tokens %d vs fileStatusZone %d", len(tokens), len(texts))
			}
			for i, tok := range tokens {
				if tok.text != texts[i] {
					t.Fatalf("token %d text = %q, want %q", i, tok.text, texts[i])
				}
				w, simple := widthOfSimple(tok.text)
				if !simple {
					w = vw(tok.text)
				}
				if tok.w != w || tok.simple != simple {
					t.Fatalf("token %d (%q) width/simple = (%d,%v), want (%d,%v)", i, tok.text, tok.w, tok.simple, w, simple)
				}
			}
		}
	}
}

func TestMakeStatusTokenKnownFixedWidthsMatchScan(t *testing.T) {
	// Every fixed-width token the row builder constructs must agree with the
	// generic scan under the built-in themes and mono.
	for _, th := range []Theme{themes["dark"], themes["light"], monoTheme, {Reviewed: "", LowAttention: "75"}} {
		m := testModel(0)
		m.theme = th
		cases := []struct {
			text string
			w    int
		}{
			{fg(th.Reviewed, "✓"), 1},
			{fg(th.LowAttention, "low"), 3},
			{faint("+57 -11"), 7},
			{faint("bin"), 3},
		}
		for _, c := range cases {
			tok := makeStatusTokenKnown(c.text, c.w, true)
			ref := makeStatusToken(c.text)
			if tok.w != c.w || tok.w != ref.w || tok.simple != ref.simple || !ref.simple {
				t.Fatalf("theme %+v token %q: known=%+v ref=%+v", th, c.text, tok, ref)
			}
		}
	}
}

func TestStatusZoneSeparatorWidthFromScanIsThree(t *testing.T) {
	// renderRow assumes the separator " · " is three simple columns; guard
	// that assumption for every built-in theme and for custom empty colours.
	for _, th := range []Theme{themes["dark"], themes["light"], monoTheme, {Faint: ""}, {Faint: "75"}} {
		sep := fg(th.Faint, " · ")
		if got := vw(sep); got != 3 {
			t.Fatalf("separator width for theme %+v = %d, want 3", th, got)
		}
		if _, simple := widthOfSimple(sep); !simple {
			t.Fatalf("separator for theme %+v is not simple-width", th)
		}
	}
}
