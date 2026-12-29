package ui

import (
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/diff"
)

func TestMakeStatusTokenWidthMatchesVW(t *testing.T) {
	for _, text := range []string{
		fg("75", "✓"),
		fg("75", commentIcon(true)+" 2/3"),
		fg("75", commentIcon(false)+" 12/12"),
		faint("+57 -11"),
		"\x1b[38;5;114m+57\x1b[39m \x1b[38;5;167m-11\x1b[39m",
		"low", "bin", "A", "D", "?", "", "中文", "e\u0301", "👍🏽",
	} {
		tok := makeStatusToken(text)
		if tok.text != text {
			t.Fatalf("text = %q, want %q", tok.text, text)
		}
		if tok.w != vw(text) {
			t.Fatalf("makeStatusToken(%q).w = %d, vw = %d", text, tok.w, tok.w)
		}
	}
}

func TestStatusTokenJoinAndWidthMatchReference(t *testing.T) {
	m := testModel(0)
	sep := fg(m.theme.Faint, " · ")
	sepW := vw(sep)
	tokenSets := [][]string{
		{fg(m.theme.Added, "+1")},
		{fg(m.theme.Reviewed, "✓"), fg(m.theme.CommentMeta, commentIcon(true)+" 2/3"), faint("+57 -11")},
		{fg(m.theme.Reviewed, "✓"), fg(m.theme.LowAttention, "low"), faint("bin")},
		{"e\u0301", "👍🏽"},
	}
	for _, texts := range tokenSets {
		tokens := make([]statusToken, len(texts))
		for i, tx := range texts {
			tokens[i] = makeStatusToken(tx)
		}
		simple := statusTokensSimple(tokens)
		for from := 0; from < len(tokens); from++ {
			got, gotW := statusZoneJoin(tokens, from, sep, sepW)
			want := strings.Join(texts[from:], sep)
			if got != want {
				t.Fatalf("statusZoneJoin from %d = %q, want %q", from, got, want)
			}
			if wantW := vw(want); gotW != wantW {
				t.Fatalf("statusZoneJoin width from %d = %d, want %d", from, gotW, wantW)
			}
			if simple && gotW != statusZoneWidth(tokens, from, sepW) {
				t.Fatalf("statusZoneWidth from %d = %d, want %d", from, statusZoneWidth(tokens, from, sepW), gotW)
			}
		}
	}
}

func TestFitStatusTokenFromMatchesFitTokens(t *testing.T) {
	m := testModel(0)
	sepW := vw(fg(m.theme.Faint, " · "))
	texts := []string{
		fg(m.theme.Reviewed, "✓"),
		fg(m.theme.CommentMeta, commentIcon(true)+" 2/3"),
		fg(m.theme.LowAttention, "low"),
		fg(m.theme.Added, "+57") + " " + fg(m.theme.Deleted, "-11"),
	}
	tokens := make([]statusToken, len(texts))
	for i, tx := range texts {
		tokens[i] = makeStatusToken(tx)
	}
	for avail := -10; avail <= 80; avail++ {
		gotFrom := fitStatusTokenFrom(tokens, avail, sepW)
		want := m.fitTokens(append([]string(nil), texts...), avail)
		if len(tokens)-gotFrom != len(want) {
			t.Fatalf("avail=%d: fitStatusTokenFrom kept %d tokens, want %d", avail, len(tokens)-gotFrom, len(want))
		}
		for i := range want {
			if tokens[gotFrom+i].text != want[i] {
				t.Fatalf("avail=%d token %d mismatch: %q vs %q", avail, i, tokens[gotFrom+i].text, want[i])
			}
		}
	}
}

func TestRenderRowStatusTokensMatchReference(t *testing.T) {
	files := []diff.FileEntry{
		{Path: "pkg/sub/a.go", Status: diff.Modified, Added: 3, Deleted: 1, Reviewed: true},
		{Path: "pkg/sub/b.go", Status: diff.Added, Added: 10},
		{Path: "lock/yarn.lock", Status: diff.Modified, Added: 50, Deleted: 20, LowAttention: true},
		{Path: "pkg/sub/c.go", Status: diff.Deleted, Deleted: 4, Reviewed: true, LowAttention: true},
		{Path: "中文/文件名.go", Status: diff.Modified, Added: 2, Deleted: 2},
	}
	m := model{files: files, width: 100, height: 40, opts: DefaultOptions()}
	m.theme = m.opts.Theme
	m.maxChange = 50
	m.comments = map[string]map[string]Comment{
		"pkg/sub/a.go": {"n:1": {ID: "n:1", New: 1, Messages: []Message{{Seq: 1, Body: "c"}}}},
		"pkg/sub/b.go": {"n:1": {ID: "n:1", New: 1, Resolved: true, Messages: []Message{{Seq: 1, Body: "c"}}}},
	}
	m.rebuild()
	for _, icons := range []bool{false, true} {
		m.opts.Icons = icons
		for _, th := range []Theme{themes["dark"], monoTheme} {
			m.theme = th
			for _, width := range []int{8, 14, 20, 30, 40, 60, 100, 120} {
				for _, selected := range []bool{false, true} {
					for _, hovered := range []bool{false, true} {
						for _, r := range m.rows {
							got := m.renderRow(r, selected, hovered, width)
							if vw(got) > width {
								t.Fatalf("renderRow overflows width: got %d > %d: %q", vw(got), width, stripANSI(got))
							}
							want := trimWidth(refRenderRowZoneWidth(m, r, selected, hovered, width), width)
							if got != want {
								t.Fatalf("icons=%v width=%d sel=%v hov=%v row=%q mismatch\ngot:  %q\nwant: %q", icons, width, selected, hovered, r.Node.Path, got, want)
							}
						}
					}
				}
			}
		}
	}
}
