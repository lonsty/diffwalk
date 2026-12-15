package diff

import (
	"strings"
	"testing"
)

func TestIsNoisy(t *testing.T) {
	noisy := []string{
		"go.sum", "package-lock.json", "yarn.lock", "pnpm-lock.yaml", "uv.lock", "Cargo.lock",
		"deep/dir/foo.sum", "a/b/c_test.go", "proto/x.pb.go", "lib/y.gen.go",
		"static/app.min.js", "static/app.min.css",
	}
	for _, p := range noisy {
		if !IsNoisy(p) {
			t.Errorf("IsNoisy(%q) = false, want true", p)
		}
	}
	clean := []string{"main.go", "README.md", "internal/logic/x.go", "testdata/a.json"}
	for _, p := range clean {
		if IsNoisy(p) {
			t.Errorf("IsNoisy(%q) = true, want false", p)
		}
	}
}

func TestBuildTreeOrderAndNesting(t *testing.T) {
	files := []FileEntry{
		{Path: "b/z.go", Status: Modified},
		{Path: "a/y.go", Status: Modified},
		{Path: "a/sub/x.go", Status: Modified},
		{Path: "root.go", Status: Modified},
	}
	tree := BuildTree(files)
	Annotate(tree)

	if got := describe(tree); got != "a/ b/ root.go" {
		t.Fatalf("top level = %s, want a/ b/ root.go", got)
	}
	if tree[2].IsDir || tree[2].Name != "root.go" {
		t.Fatalf("last top-level entry = %s, want the root.go file", tree[2].Name)
	}
	if len(tree[0].Children) != 2 {
		t.Fatalf("a/ has %d children, want 2", len(tree[0].Children))
	}
	if tree[0].Children[0].Name != "sub" || !tree[0].Children[0].IsDir {
		t.Fatalf("a/ children = %s", describe(tree[0].Children))
	}
	if n := tree[0].Children[0].Children; len(n) != 1 || n[0].Name != "x.go" || n[0].Path != "a/sub/x.go" {
		t.Fatalf("a/sub children = %s", describe(n))
	}
}

func TestAnnotateCounts(t *testing.T) {
	tree := BuildTree([]FileEntry{
		{Path: "a/1.go"}, {Path: "a/2.go", Reviewed: true}, {Path: "b/3.go"},
	})
	files, reviewed := Annotate(tree)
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
	tree := BuildTree([]FileEntry{{Path: "a/1.go"}, {Path: "a/2.go"}, {Path: "b/3.go"}})
	var rows []Row
	VisibleRows(tree, 0, nil, &rows)
	if len(rows) != 5 {
		t.Fatalf("got %d rows, want 5", len(rows))
	}

	tree[0].Expanded = false
	rows = rows[:0]
	VisibleRows(tree, 0, nil, &rows)
	if len(rows) != 3 {
		t.Fatalf("after collapsing a/: %d rows, want 3", len(rows))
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
