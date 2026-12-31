package diff

import (
	"strconv"
	"strings"
	"testing"
)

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

// refBuildTree is the old Split/Join implementation kept as the behavioural
// reference for BuildTree.
func refBuildTree(files []FileEntry) []*TreeNode {
	root := &TreeNode{IsDir: true, Expanded: true}
	for i := range files {
		f := files[i]
		parts := strings.Split(f.Path, "/")
		cur := root
		for idx, part := range parts {
			if idx == len(parts)-1 {
				cur.Children = append(cur.Children, &TreeNode{
					Name: part, Path: f.Path, File: &files[i],
				})
				continue
			}
			dirPath := strings.Join(parts[:idx+1], "/")
			var next *TreeNode
			for _, c := range cur.Children {
				if c.IsDir && c.Path == dirPath {
					next = c
					break
				}
			}
			if next == nil {
				next = &TreeNode{Name: part, Path: dirPath, IsDir: true, Expanded: true}
				cur.Children = append(cur.Children, next)
			}
			cur = next
		}
	}
	sortTree(root)
	return root.Children
}

func treeSignature(ns []*TreeNode) []string {
	var out []string
	var walk func(ns []*TreeNode, depth int)
	walk = func(ns []*TreeNode, depth int) {
		for _, n := range ns {
			kind := "f"
			if n.IsDir {
				kind = "d"
			}
			line := kind + "|" + n.Name + "|" + n.Path + "|" + strconv.FormatBool(n.Expanded)
			if n.File == nil {
				line += "|nofile"
			} else {
				line += "|" + n.File.Path + "|" + strconv.Itoa(int(n.File.Status)) + "|" + n.File.OldPath
			}
			out = append(out, line)
			walk(n.Children, depth+1)
		}
	}
	walk(ns, 0)
	return out
}

func visibleRowSignature(ns []*TreeNode) []string {
	var rows []Row
	VisibleRows(ns, 0, nil, &rows)
	var out []string
	for _, r := range rows {
		line := r.Node.Name + "|" + strconv.Itoa(r.Depth) + "|" + strconv.FormatBool(r.Last)
		for _, m := range r.More {
			line += "|" + strconv.FormatBool(m)
		}
		out = append(out, line)
	}
	return out
}

func TestBuildTreeMatchesReference(t *testing.T) {
	pathSets := [][]string{
		{"a.go"},
		{"pkg/a.go", "pkg/b.go", "pkg/sub/c.go", "other/d.go"},
		{"a/b/c/d/e.go", "a/b/c/f.go", "a/b/g.go"},
		{"/leading/x.go", "leading/y.go"},
		{"double//slash/x.go", "double/slash/y.go"},
		{"", "a.go"},
		{"sp ace/file name.go", "sp ace/sub/中 文.go"},
		{"z.go", "a.go", "m/b.go", "m/a.go", "b.go"},
	}
	for _, paths := range pathSets {
		files := make([]FileEntry, len(paths))
		for i, p := range paths {
			files[i] = FileEntry{Path: p, Added: i, Deleted: 0}
		}
		got := BuildTree(files)
		want := refBuildTree(files)
		gotAnnotF, gotAnnotR := Annotate(got)
		wantAnnotF, wantAnnotR := Annotate(want)
		if gotAnnotF != wantAnnotF || gotAnnotR != wantAnnotR {
			t.Fatalf("Annotate(%v) = (%d,%d), want (%d,%d)", paths, gotAnnotF, gotAnnotR, wantAnnotF, wantAnnotR)
		}
		gs, ws := treeSignature(got), treeSignature(want)
		if strings.Join(gs, "\n") != strings.Join(ws, "\n") {
			t.Fatalf("tree mismatch for %v:\ngot:\n%s\nwant:\n%s", paths, strings.Join(gs, "\n"), strings.Join(ws, "\n"))
		}
		gs, ws = visibleRowSignature(got), visibleRowSignature(want)
		if strings.Join(gs, "\n") != strings.Join(ws, "\n") {
			t.Fatalf("VisibleRows mismatch for %v:\ngot:\n%s\nwant:\n%s", paths, strings.Join(gs, "\n"), strings.Join(ws, "\n"))
		}
	}
}

func BenchmarkBuildTree(b *testing.B) {
	files := make([]FileEntry, 2000)
	for i := range files {
		files[i] = FileEntry{Path: "pkg" + strconv.Itoa(i%17) + "/sub" + strconv.Itoa(i%5) + "/file_" + strconv.Itoa(i) + ".go"}
	}
	for i := 0; i < b.N; i++ {
		_ = BuildTree(files)
	}
}

func BenchmarkRefBuildTree(b *testing.B) {
	files := make([]FileEntry, 2000)
	for i := range files {
		files[i] = FileEntry{Path: "pkg" + strconv.Itoa(i%17) + "/sub" + strconv.Itoa(i%5) + "/file_" + strconv.Itoa(i) + ".go"}
	}
	for i := 0; i < b.N; i++ {
		_ = refBuildTree(files)
	}
}

func TestPruneTreeMatchesBuildTree(t *testing.T) {
	files := []FileEntry{
		{Path: "pkg/a/x.go", Status: Modified, Added: 1},
		{Path: "pkg/a/y.go", Status: Modified, Added: 2},
		{Path: "pkg/b/z.go", Status: Modified, Added: 3},
		{Path: "top.go", Status: Modified, Added: 4},
		{Path: "empty/mid/deep.go", Status: Added, Added: 5},
	}
	base := BuildTree(files)
	for mask := 0; mask < 1<<len(files); mask++ {
		keep := func(f *FileEntry) bool {
			if f == nil {
				return true
			}
			for i := range files {
				if f.Path == files[i].Path {
					return mask&(1<<i) != 0
				}
			}
			return false
		}
		pruned := PruneTree(base, keep)
		var visible []FileEntry
		for i, f := range files {
			if mask&(1<<i) != 0 {
				visible = append(visible, f)
			}
		}
		want := BuildTree(visible)
		ps, ws := treeSignature(pruned), treeSignature(want)
		if strings.Join(ps, "\n") != strings.Join(ws, "\n") {
			t.Fatalf("mask=%b pruned mismatch:\ngot:\n%s\nwant:\n%s", mask, strings.Join(ps, "\n"), strings.Join(ws, "\n"))
		}
		pf, pr := Annotate(pruned)
		wf, wr := Annotate(want)
		if pf != wf || pr != wr {
			t.Fatalf("mask=%b Annotate = (%d,%d), want (%d,%d)", mask, pf, pr, wf, wr)
		}
		vp, vw := visibleRowSignature(pruned), visibleRowSignature(want)
		if strings.Join(vp, "\n") != strings.Join(vw, "\n") {
			t.Fatalf("mask=%b VisibleRows mismatch", mask)
		}
		// Shared file nodes: PruneTree must reuse the base file node pointers.
		baseByPath := map[*TreeNode]bool{}
		var markBase func([]*TreeNode)
		markBase = func(ns []*TreeNode) {
			for _, n := range ns {
				baseByPath[n] = true
				markBase(n.Children)
			}
		}
		markBase(base)
		var checkShared func([]*TreeNode)
		checkShared = func(ns []*TreeNode) {
			for _, n := range ns {
				if !n.IsDir {
					if !baseByPath[n] {
						t.Fatalf("mask=%b file node %q not shared from base tree", mask, n.Path)
					}
				} else {
					checkShared(n.Children)
				}
			}
		}
		checkShared(pruned)
	}
}

func TestPruneTreeSharesFileNodes(t *testing.T) {
	files := []FileEntry{{Path: "a/x.go"}, {Path: "a/y.go"}}
	base := BuildTree(files)
	pruned := PruneTree(base, func(f *FileEntry) bool { return f != nil && f.Path == "a/x.go" })
	if len(pruned) != 1 || len(pruned[0].Children) != 1 {
		t.Fatalf("pruned = %+v", pruned)
	}
	if pruned[0].Children[0] != base[0].Children[0] {
		t.Fatal("PruneTree must reuse the base file node pointer")
	}
}

func TestSortTreeOrders(t *testing.T) {
	files := []FileEntry{
		{Path: "dir/z.go", Status: Modified, Added: 1, Deleted: 0},
		{Path: "dir/a.go", Status: Added, Added: 2, Deleted: 0},
		{Path: "b.go", Status: Modified, Added: 5, Deleted: 5},
		{Path: "a.go", Status: Deleted, Added: 0, Deleted: 1},
		{Path: "c.go", Status: Added, Added: 8, Deleted: 2},
		{Path: "d.go", Status: Modified, Added: 10, Deleted: 0},
		{Path: "e.go", Status: Renamed, Added: 0, Deleted: 0},
	}
	base := BuildTree(files)
	nameOrder := VisibleRowsPaths(base)
	// Name order is the default and SortTree must not change it.
	if got := VisibleRowsPaths(SortTreeRecursive(base, SortName)); strings.Join(got, ",") != strings.Join(nameOrder, ",") {
		t.Fatalf("SortName changed order: %v vs %v", got, nameOrder)
	}
	// Changes: files by total desc, ties name; directories still first, and
	// directory siblings stay name-ordered. Totals: d 10, b 10 (d.go before
	// b.go? no: tie -> name, so b.go before d.go? b=5+5=10, d=10+0=10, tie ->
	// b.go then d.go), c 10? c=8+2=10 too -> b.go, c.go, d.go, a.go 1, e.go 0.
	ch := VisibleRowsPaths(SortTreeRecursive(BuildTree(files), SortChanges))
	if got := strings.Join(ch, ","); got != "dir,dir/a.go,dir/z.go,b.go,c.go,d.go,a.go,e.go" {
		t.Fatalf("changes order = %s", got)
	}
	// Status: A, M, D, R, ? ties name. dir files: a.go Added, z.go Modified.
	st := VisibleRowsPaths(SortTreeRecursive(BuildTree(files), SortStatus))
	if got := strings.Join(st, ","); got != "dir,dir/a.go,dir/z.go,c.go,b.go,d.go,a.go,e.go" {
		t.Fatalf("status order = %s", got)
	}
	// Input slices are not mutated.
	if got := VisibleRowsPaths(base); strings.Join(got, ",") != strings.Join(nameOrder, ",") {
		t.Fatalf("input tree mutated: %v", got)
	}
	if SortName.Label() != "name" || SortChanges.Label() != "changes" || SortStatus.Label() != "status" ||
		SortLow.Label() != "low" || SortReviewed.Label() != "reviewed" || SortUnreviewed.Label() != "unreviewed" {
		t.Fatalf("labels = %q %q %q %q %q %q", SortName.Label(), SortChanges.Label(), SortStatus.Label(), SortLow.Label(), SortReviewed.Label(), SortUnreviewed.Label())
	}
	if SortName.NextSort() != SortChanges || SortChanges.NextSort() != SortStatus ||
		SortStatus.NextSort() != SortLow || SortLow.NextSort() != SortReviewed ||
		SortReviewed.NextSort() != SortUnreviewed || SortUnreviewed.NextSort() != SortName {
		t.Fatal("NextSort cycle wrong")
	}
	if SortName.PrevSort() != SortUnreviewed || SortUnreviewed.PrevSort() != SortReviewed ||
		SortReviewed.PrevSort() != SortLow || SortLow.PrevSort() != SortStatus ||
		SortStatus.PrevSort() != SortChanges || SortChanges.PrevSort() != SortName {
		t.Fatal("PrevSort cycle wrong")
	}
	// low/reviewed/unreviewed keep directories first, put matching files
	// ahead of the rest and break ties by name.
	triage := []FileEntry{
		{Path: "dir/plain.go", Status: Modified},
		{Path: "dir/low.go", Status: Modified, LowAttention: true},
		{Path: "zlow.go", Status: Modified, LowAttention: true, Reviewed: true},
		{Path: "arev.go", Status: Modified, Reviewed: true},
		{Path: "unrev.go", Status: Modified},
	}
	if got := strings.Join(VisibleRowsPaths(SortTreeRecursive(BuildTree(triage), SortLow)), ","); got != "dir,dir/low.go,dir/plain.go,zlow.go,arev.go,unrev.go" {
		t.Fatalf("low order = %s", got)
	}
	if got := strings.Join(VisibleRowsPaths(SortTreeRecursive(BuildTree(triage), SortReviewed)), ","); got != "dir,dir/low.go,dir/plain.go,arev.go,zlow.go,unrev.go" {
		t.Fatalf("reviewed order = %s", got)
	}
	if got := strings.Join(VisibleRowsPaths(SortTreeRecursive(BuildTree(triage), SortUnreviewed)), ","); got != "dir,dir/low.go,dir/plain.go,unrev.go,arev.go,zlow.go" {
		t.Fatalf("unreviewed order = %s", got)
	}
}

func VisibleRowsPaths(nodes []*TreeNode) []string {
	var rows []Row
	VisibleRows(nodes, 0, nil, &rows)
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		if r.Node.IsDir {
			out = append(out, "dir")
			continue
		}
		out = append(out, r.Node.Path)
	}
	return out
}

func TestSortTreePruneKeepsOrder(t *testing.T) {
	files := []FileEntry{
		{Path: "a.go", Status: Modified, Added: 1},
		{Path: "b.go", Status: Modified, Added: 9},
		{Path: "c.go", Status: Modified, Added: 4},
	}
	sorted := SortTreeRecursive(BuildTree(files), SortChanges)
	pruned := PruneTree(sorted, func(f *FileEntry) bool { return f.Path != "b.go" })
	if got := strings.Join(VisibleRowsPaths(pruned), ","); got != "c.go,a.go" {
		t.Fatalf("pruned order = %s", got)
	}
}

func TestSortTreeRecursiveDoesNotMutateInput(t *testing.T) {
	files := []FileEntry{
		{Path: "dir/z.go", Added: 1},
		{Path: "dir/a.go", Added: 10},
	}
	base := BuildTree(files)
	before := VisibleRowsPaths(base)
	sorted := SortTreeRecursive(base, SortChanges)
	if got := VisibleRowsPaths(sorted); strings.Join(got, ",") != "dir,dir/a.go,dir/z.go" {
		t.Fatalf("sorted = %v", got)
	}
	if after := VisibleRowsPaths(base); strings.Join(after, ",") != strings.Join(before, ",") {
		t.Fatalf("input tree mutated by sort: %v -> %v", before, after)
	}
	// Zero status displays as Modified and sorts with Modified.
	zero := BuildTree([]FileEntry{{Path: "a.go"}, {Path: "b.go", Status: Modified}, {Path: "c.go", Status: Added}})
	if got := strings.Join(VisibleRowsPaths(SortTreeRecursive(zero, SortStatus)), ","); got != "c.go,a.go,b.go" {
		t.Fatalf("zero-status sort = %s", got)
	}
}
