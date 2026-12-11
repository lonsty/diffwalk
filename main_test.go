package main

import (
	"strings"
	"testing"
)

func TestFuzzyScore(t *testing.T) {
	cases := []struct {
		name    string
		s       string
		query   string
		wantOK  bool
		wantSub string
	}{
		{"empty query matches", "origin/master", "", true, ""},
		{"prefix", "origin/master", "ori", true, ""},
		{"ordered subsequence", "origin/feature/retro_review-workflow", "rtw", true, ""},
		{"case insensitive", "Origin/Feature", "of", true, ""},
		{"out of order", "master", "rtm", false, ""},
		{"missing rune", "master", "mx", false, ""},
		{"empty string no query", "", "", true, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, ok := fuzzyScore(c.s, c.query)
			if ok != c.wantOK {
				t.Fatalf("fuzzyScore(%q, %q) matched=%v, want %v", c.s, c.query, ok, c.wantOK)
			}
		})
	}

	// An earlier, tighter match must score lower than a scattered one.
	early, _ := fuzzyScore("abcxxxx", "abc")
	late, _ := fuzzyScore("xxxxabc", "abc")
	if early >= late {
		t.Fatalf("early match scored %d, later match %d; early should be cheaper", early, late)
	}

	contiguous, _ := fuzzyScore("abcdef", "abc")
	spread, _ := fuzzyScore("axbxcx", "abc")
	if contiguous >= spread {
		t.Fatalf("contiguous %d vs spread %d; contiguous should be cheaper", contiguous, spread)
	}
}

func TestIsNoisy(t *testing.T) {
	noisy := []string{
		"go.sum", "package-lock.json", "yarn.lock", "pnpm-lock.yaml", "uv.lock", "Cargo.lock",
		"deep/dir/foo.sum", "a/b/c_test.go", "proto/x.pb.go", "lib/y.gen.go",
		"static/app.min.js", "static/app.min.css",
	}
	for _, p := range noisy {
		if !isNoisy(p) {
			t.Errorf("isNoisy(%q) = false, want true", p)
		}
	}
	clean := []string{"main.go", "README.md", "internal/logic/x.go", "testdata/a.json"}
	for _, p := range clean {
		if isNoisy(p) {
			t.Errorf("isNoisy(%q) = true, want false", p)
		}
	}
}

func TestBuildTreeOrderAndNesting(t *testing.T) {
	files := []FileEntry{
		{Path: "b/z.go"},
		{Path: "a/y.go"},
		{Path: "a/sub/x.go"},
		{Path: "root.go"},
	}
	tree := buildTree(files)
	annotate(tree)

	// Directories first, then files, each alphabetically.
	if got := describe(tree); got != "a/ b/ root.go" {
		t.Fatalf("top level = %s, want a/ b/ root.go", got)
	}
	if tree[2].IsDir || tree[2].Name != "root.go" {
		t.Fatalf("last top-level entry = %s, want the root.go file", tree[2].Name)
	}
	if len(tree[0].Children) != 2 {
		t.Fatalf("a/ has %d children, want 2", len(tree[0].Children))
	}
	// In a/: the "sub" directory comes before the y.go file.
	if tree[0].Children[0].Name != "sub" || !tree[0].Children[0].IsDir {
		t.Fatalf("a/ children = %s", describe(tree[0].Children))
	}
	if n := tree[0].Children[0].Children; len(n) != 1 || n[0].Name != "x.go" || n[0].Path != "a/sub/x.go" {
		t.Fatalf("a/sub children = %s", describe(n))
	}
}

func TestAnnotateCounts(t *testing.T) {
	tree := buildTree([]FileEntry{
		{Path: "a/1.go"}, {Path: "a/2.go", Reviewed: true}, {Path: "b/3.go"},
	})
	files, reviewed := annotate(tree)
	if files != 3 || reviewed != 1 {
		t.Fatalf("annotate = %d files, %d reviewed; want 3, 1", files, reviewed)
	}
	for _, n := range tree {
		if n.IsDir && n.Name == "a" && (n.Files != 2 || n.Reviewed != 1) {
			t.Fatalf("a/ = %d/%d, want 1/2", n.Reviewed, n.Files)
		}
	}
}

func TestVisibleRowsHonoursExpansion(t *testing.T) {
	tree := buildTree([]FileEntry{{Path: "a/1.go"}, {Path: "a/2.go"}, {Path: "b/3.go"}})
	var rows []row
	visibleRows(tree, 0, nil, &rows)
	// a/, a/1.go, a/2.go, b/, b/3.go
	if len(rows) != 5 {
		t.Fatalf("got %d rows, want 5: %v", len(rows), rowNames(rows))
	}

	tree[0].Expanded = false
	rows = rows[:0]
	visibleRows(tree, 0, nil, &rows)
	if len(rows) != 3 {
		t.Fatalf("after collapsing a/: %d rows, want 3: %v", len(rows), rowNames(rows))
	}
}

func TestStatusOf(t *testing.T) {
	cases := []struct {
		f    FileEntry
		want byte
	}{
		{FileEntry{IsNew: true}, 'A'},
		{FileEntry{IsDeleted: true}, 'D'},
		{FileEntry{}, 'M'},
		{FileEntry{IsNew: true, IsDeleted: true}, 'A'}, // added wins: it never existed before
	}
	for _, c := range cases {
		if got := statusOf(&c.f); got != c.want {
			t.Errorf("statusOf(%+v) = %c, want %c", c.f, got, c.want)
		}
	}
}

func TestRefLabelAndRev(t *testing.T) {
	cases := []struct {
		ref   Ref
		want  string
		rev   string
		label string
	}{
		{Ref{}, "", "", "working tree"},
		{Ref{Branch: "master"}, "master", "master", "master"},
		{Ref{Branch: "feat", Commit: "abc123def456", Short: "abc123d"}, "abc123def456", "feat@abc123d", ""},
	}
	for _, c := range cases {
		if got := c.ref.rev(); got != c.want {
			t.Errorf("%+v.rev() = %q, want %q", c.ref, got, c.want)
		}
		if c.label != "" && c.ref.Label() != c.label {
			t.Errorf("%+v.Label() = %q, want %q", c.ref, c.ref.Label(), c.label)
		}
	}
	// A commit without a resolved short hash falls back to a truncated hash.
	got := Ref{Branch: "x", Commit: "0123456789abcdef"}.Label()
	if got != "x@01234567" {
		t.Errorf("Label() = %q, want x@01234567", got)
	}
}

func TestWidthOfMatchesAnsiStringWidth(t *testing.T) {
	inputs := []string{
		"",
		"plain ascii",
		"\033[38;5;75mcoloured\033[39m",
		"\033[1mbold\033[22m and \033[2mfaint\033[22m",
		"中文两列",
		"mixed 中文 and ascii",
		"\033[38;5;114m* \033[39m\033[38;5;51mmaster\033[39m",
		"", // PUA icon, width 1
		"\033[0K",
	}
	for _, in := range inputs {
		if got, want := widthOf(in), vw(in); got != want {
			t.Errorf("widthOf(%q) = %d, ansi.StringWidth = %d", in, got, want)
		}
	}
}

func TestFitWidthExact(t *testing.T) {
	inputs := []string{"", "short", "exactly ten", "中文中文中文", "\033[38;5;51mcyan\033[39m"}
	for _, in := range inputs {
		for _, w := range []int{0, 1, 5, 12, 40} {
			out := fitWidth(in, w)
			if got := widthOf(out); got != w && w >= widthOf(in) {
				t.Errorf("fitWidth(%q, %d) has width %d", in, w, got)
			}
		}
	}
}

func TestEmptyTreeLinesDistinguishesStates(t *testing.T) {
	m := model{width: 80, height: 20, source: Ref{Branch: "master"}}
	lines := strings.Join(m.emptyTreeLines(), "\n")
	if !strings.Contains(stripANSI(lines), "no changes") {
		t.Fatalf("no files should say no changes:\n%s", stripANSI(lines))
	}

	m.files = []FileEntry{{Path: "go.sum", IsNoisy: true}}
	lines = strings.Join(m.emptyTreeLines(), "\n")
	if !strings.Contains(stripANSI(lines), "only generated files changed") {
		t.Fatalf("hidden-only should name the filter:\n%s", stripANSI(lines))
	}
	if strings.Contains(stripANSI(lines), "no changes") {
		t.Fatalf("hidden-only must not claim nothing changed:\n%s", stripANSI(lines))
	}
}

func TestScaffoldHasStableHeight(t *testing.T) {
	m := model{width: 60, height: 16, headName: "master", headHash: "abc1234"}
	for _, body := range []string{"", "one", "1\n2\n3", strings.Repeat("x\n", 40)} {
		out := m.scaffold(" title", "", body, "hint", "")
		if got := len(strings.Split(out, "\n")); got != m.height {
			t.Fatalf("body %q: %d lines, want %d", body, got, m.height)
		}
	}
}

func describe(ns []*TreeNode) string {
	var b strings.Builder
	for _, n := range ns {
		if b.Len() > 0 {
			b.WriteString(" ")
		}
		b.WriteString(n.Name)
		if n.IsDir {
			b.WriteString("/")
		}
	}
	return b.String()
}

func rowNames(rs []row) []string {
	out := make([]string, len(rs))
	for i, r := range rs {
		out[i] = r.node.Name
	}
	return out
}
