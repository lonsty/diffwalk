package ui

import (
	"strconv"
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/diff"
)

// refStatOfPlain is the pre-stack-buffer implementation (strings.Builder +
// strconv.Itoa).
func refStatOfPlain(f *diff.FileEntry) (string, int) {
	switch statKindOf(f) {
	case statNone:
		return "", 0
	case statBin:
		return "bin", 3
	case statAdded:
		return "A", 1
	case statDeleted:
		return "D", 1
	case statUntracked:
		return "?", 1
	}
	var p strings.Builder
	if f.Added > 0 {
		p.WriteByte('+')
		p.WriteString(strconv.Itoa(f.Added))
	}
	if f.Deleted > 0 {
		if p.Len() > 0 {
			p.WriteByte(' ')
		}
		p.WriteByte('-')
		p.WriteString(strconv.Itoa(f.Deleted))
	}
	plain := p.String()
	return plain, len(plain)
}

func statTestFiles() []*diff.FileEntry {
	return []*diff.FileEntry{
		nil,
		{IsBinary: true},
		{Status: diff.Added},
		{Status: diff.Added, Added: 1},
		{Status: diff.Added, Added: 12345},
		{Status: diff.Deleted},
		{Status: diff.Deleted, Deleted: 3},
		{Status: diff.Deleted, Added: 1, Deleted: 2},
		{Status: diff.Untracked},
		{Status: diff.Untracked, Added: 7},
		{Status: diff.Modified},
		{Status: diff.Modified, Added: 5},
		{Status: diff.Modified, Deleted: 9},
		{Status: diff.Modified, Added: 12, Deleted: 34},
		{Status: diff.Modified, Added: 1, Deleted: 1, Reviewed: true},
		{Status: diff.Modified, Added: 100, Deleted: 0, LowAttention: true},
	}
}

func TestStatOfPlainMatchesReference(t *testing.T) {
	for _, f := range statTestFiles() {
		got, gw := statOfPlain(f)
		want, ww := refStatOfPlain(f)
		if got != want || gw != ww {
			t.Fatalf("statOfPlain(%+v) = %q (%d), want %q (%d)", f, got, gw, want, ww)
		}
	}
}

func TestStatFaintMatchesReference(t *testing.T) {
	for _, f := range statTestFiles() {
		got, gw := statFaint(f)
		plain, pw := refStatOfPlain(f)
		want := ""
		if plain != "" {
			want = faint(plain)
		}
		if got != want || gw != pw {
			t.Fatalf("statFaint(%+v) = %q (%d), want %q (%d)", f, got, gw, want, pw)
		}
	}
}

// TestDirCountLabelMatchesReference checks dirCountLabel matches the old
// fg/bold construction and that rendered directory rows match the reference.
func TestDirCountLabelMatchesReference(t *testing.T) {
	files := []diff.FileEntry{
		{Path: "pkg/a.go", Status: diff.Modified, Added: 1},
		{Path: "pkg/b.go", Status: diff.Modified, Added: 2},
	}
	for _, th := range []Theme{themes["dark"], themes["light"], monoTheme, {Dir: "75", Dim: "240", Body: "252", Reviewed: "244", Faint: "238", Guide: "238"}} {
		for _, rev := range []bool{false, true} {
			m := model{files: files, width: 80, height: 10, opts: DefaultOptions()}
			m.theme = th
			files[0].Reviewed = rev
			m.rebuild()
			row := m.rows[0]
			if !row.Node.IsDir {
				t.Fatal("first row is not a directory")
			}
			got := m.renderRow(row, false, false, 80)
			if want := refRenderRowZoneWidth(m, row, false, false, 80); got != want {
				t.Fatalf("theme=%s rev=%v dir %s: row differs from reference:\ngot  %q\nwant %q", th.Name, rev, row.Node.Name, got, want)
			}
			n := row.Node
			var plain, wantStyled string
			switch {
			case n.Files > 0 && n.Reviewed == n.Files:
				plain = itoa(n.Files) + "/" + itoa(n.Files)
				wantStyled = fg(th.Reviewed, plain)
			case n.Files > 0 && n.Reviewed > 0:
				plain = itoa(n.Reviewed) + "/" + itoa(n.Files)
				wantStyled = bold(fg(th.Body, plain))
			case n.Files > 0:
				plain = itoa(n.Files)
				wantStyled = fg(th.Dim, plain)
			default:
				continue
			}
			label, lw := dirCountLabel(n, th)
			if label != wantStyled || lw != len(plain) {
				t.Fatalf("theme=%s dirCountLabel(%+v) = %q (%d), want %q (%d)", th.Name, n, label, lw, wantStyled, len(plain))
			}
			if !strings.Contains(got, wantStyled) {
				t.Fatalf("theme=%s rev=%v dir %s: row missing label %q:\n%q", th.Name, rev, n.Name, wantStyled, got)
			}
		}
	}
}

// TestAppendStatusTokensMatchesReference checks the full token slice
// (dimmed rows now go through statFaint) against the old token construction:
// the stat token is the last token whenever statOf/statOfPlain yields one.
func TestAppendStatusTokensMatchesReference(t *testing.T) {
	m := syntheticModel(20)
	for _, th := range []Theme{themes["dark"], themes["light"], monoTheme} {
		m.theme = th
		for _, f := range statTestFiles() {
			if f == nil {
				// appendStatusTokens requires a non-nil file (renderRow never
				// passes one); the nil-entry stat helpers are covered above.
				continue
			}
			got := m.appendStatusTokens(nil, f)
			var wantText string
			wantWidth := 0
			if f.Reviewed || f.LowAttention {
				if plain, w := refStatOfPlain(f); plain != "" {
					wantText, wantWidth = faint(plain), w
				}
			} else {
				wantText, wantWidth = refStatOf(f, th)
			}
			if wantText == "" {
				for _, tok := range got {
					if strings.Contains(tok.text, "+") || strings.Contains(tok.text, "\033[2m") && !strings.Contains(tok.text, "low") {
						t.Fatalf("unexpected stat token %q for %+v", tok.text, f)
					}
				}
				continue
			}
			if len(got) == 0 {
				t.Fatalf("no tokens for %+v, want stat token %q", f, wantText)
			}
			last := got[len(got)-1]
			if last.text != wantText || last.w != wantWidth || !last.simple {
				t.Fatalf("last token for %+v = %q (w=%d simple=%v), want %q (w=%d simple=true)", f, last.text, last.w, last.simple, wantText, wantWidth)
			}
		}
	}
}

func BenchmarkStatOf(b *testing.B) {
	f := &diff.FileEntry{Status: diff.Modified, Added: 123, Deleted: 45}
	th := themes["dark"]
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_, _ = statOf(f, th)
	}
}

func BenchmarkRefStatOf(b *testing.B) {
	f := &diff.FileEntry{Status: diff.Modified, Added: 123, Deleted: 45}
	th := themes["dark"]
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_, _ = refStatOf(f, th)
	}
}

func BenchmarkStatFaint(b *testing.B) {
	f := &diff.FileEntry{Status: diff.Modified, Added: 123, Deleted: 45, Reviewed: true}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_, _ = statFaint(f)
	}
}

func BenchmarkRefStatFaint(b *testing.B) {
	f := &diff.FileEntry{Status: diff.Modified, Added: 123, Deleted: 45, Reviewed: true}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		plain, _ := refStatOfPlain(f)
		_ = faint(plain)
	}
}
