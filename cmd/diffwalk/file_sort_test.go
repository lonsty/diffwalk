package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMarkListSortAndReverse(t *testing.T) {
	r := newMarkRepo(t)
	// Default order is path ascending: a.txt, b.txt, pkg/x_test.go.
	code, out, errs := runMark(t, r.dir, "list")
	if code != 0 {
		t.Fatalf("list: code=%d stderr=%q", code, errs)
	}
	if got := markListPaths(t, r.dir); strings.Join(got, ",") != "a.txt,b.txt,pkg/x_test.go" {
		t.Fatalf("default order = %v", got)
	}
	// Size: a.txt (+1 -1 = 2) > b.txt (+1 -0) == pkg/x_test.go (+1 -0), ties
	// by path.
	if got := markListPaths(t, r.dir, "--sort", "size"); strings.Join(got, ",") != "a.txt,b.txt,pkg/x_test.go" {
		t.Fatalf("size order = %v", got)
	}
	// Reverse flips the whole order (including ties).
	if got := markListPaths(t, r.dir, "--sort", "size", "--reverse"); strings.Join(got, ",") != "pkg/x_test.go,b.txt,a.txt" {
		t.Fatalf("size reverse = %v", got)
	}
	// Path reverse.
	if got := markListPaths(t, r.dir, "--reverse"); strings.Join(got, ",") != "pkg/x_test.go,b.txt,a.txt" {
		t.Fatalf("path reverse = %v", got)
	}
	// Status: all M, ties by path; text rows follow the sorted order too.
	code, out, _ = runMark(t, r.dir, "list", "--sort", "status")
	if code != 0 || strings.Index(out, "pkg/x_test.go") < strings.Index(out, "a.txt") {
		t.Fatalf("status text order wrong:\n%s", out)
	}
	// Unknown sort value exits 2 and lists the keys.
	if code, _, errs := runMark(t, r.dir, "list", "--sort", "bogus"); code != 2 || !strings.Contains(errs, "path, size, added, deleted, status, low, reviewed, unreviewed") {
		t.Fatalf("unknown sort: code=%d stderr=%q", code, errs)
	}
	// --sort/--reverse rejected with --stale and --scope.
	if code, _, errs := runMark(t, r.dir, "list", "--stale", "--sort", "size"); code != 2 || !strings.Contains(errs, "--stale cannot be combined with --sort or --reverse") {
		t.Fatalf("stale sort: code=%d stderr=%q", code, errs)
	}
	if code, _, errs := runMark(t, r.dir, "list", "--scope", "x", "--reverse"); code != 2 || !strings.Contains(errs, "--scope cannot be combined with --sort or --reverse") {
		t.Fatalf("scope reverse: code=%d stderr=%q", code, errs)
	}
	// Default output is unchanged compared to an explicit --sort path.
	_, explicit, _ := runMark(t, r.dir, "list", "--sort", "path")
	_, def, _ := runMark(t, r.dir, "list")
	if explicit != def {
		t.Fatalf("--sort path differs from default")
	}
	// --stale/--scope reject even --sort path (the flag itself is invalid there).
	if code, _, errs := runMark(t, r.dir, "list", "--stale", "--sort", "path"); code != 2 || !strings.Contains(errs, "--stale cannot be combined with --sort or --reverse") {
		t.Fatalf("stale sort path: code=%d stderr=%q", code, errs)
	}
	if code, _, errs := runMark(t, r.dir, "list", "--scope", "x", "--sort", "path"); code != 2 || !strings.Contains(errs, "--scope cannot be combined with --sort or --reverse") {
		t.Fatalf("scope sort path: code=%d stderr=%q", code, errs)
	}
}

func markListPaths(t *testing.T, dir string, args ...string) []string {
	t.Helper()
	code, out, errs := runMark(t, dir, append([]string{"list", "--json"}, args...)...)
	if code != 0 {
		t.Fatalf("list json %v: code=%d stderr=%q", args, code, errs)
	}
	var res markListResult
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("json: %v", err)
	}
	paths := make([]string, len(res.Files))
	for i, f := range res.Files {
		paths[i] = f.Path
	}
	return paths
}

func TestCommentReviewSortAndReverse(t *testing.T) {
	r := newReviewRepo(t)
	// Default JSON order path ascending.
	code, out, errs := r.run(t, "", "review", "--json")
	if code != 0 {
		t.Fatalf("review json: code=%d stderr=%q", code, errs)
	}
	var res reviewResult
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatal(err)
	}
	got := make([]string, len(res.Files))
	for i, f := range res.Files {
		got[i] = f.Path
	}
	if strings.Join(got, ",") != "a.txt,b.txt,pkg/x_test.go" {
		t.Fatalf("default = %v", got)
	}
	// size: pkg/x_test.go (+1 -0), a.txt (+1 -1)?? compute: a.txt +1 -1 = 2,
	// b.txt +1 -1 = 2, pkg/x_test.go +1 -0 = 1 → ties by path: a.txt, b.txt,
	// pkg/x_test.go.
	code, out, _ = r.run(t, "", "review", "--sort", "size", "--json")
	if code != 0 {
		t.Fatal("review sort size failed")
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatal(err)
	}
	if res.Files[0].Path != "a.txt" || res.Files[1].Path != "b.txt" || res.Files[2].Path != "pkg/x_test.go" {
		t.Fatalf("size order = %+v", res.Files)
	}
	// Reverse: pkg/x_test.go, b.txt, a.txt.
	code, out, _ = r.run(t, "", "review", "--sort", "size", "--reverse", "--json")
	if code != 0 {
		t.Fatal("review sort reverse failed")
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatal(err)
	}
	if res.Files[0].Path != "pkg/x_test.go" || res.Files[2].Path != "a.txt" {
		t.Fatalf("reverse order = %+v", res.Files)
	}
	// Text rows follow the sorted order.
	code, text, _ := r.run(t, "", "review", "--reverse")
	if code != 0 || strings.Index(text, "pkg/x_test.go") > strings.Index(text, "a.txt") {
		t.Fatalf("text reverse order wrong:\n%s", text)
	}
	// Markdown Files section follows the sorted order; Comments stays
	// path/line sorted.
	r.seedComment(t, "a thread")
	code, md, _ := r.run(t, "", "review", "--markdown", "--reverse")
	if code != 0 {
		t.Fatalf("markdown reverse failed")
	}
	iPkg := strings.Index(md, "- [ ] `pkg/x_test.go`")
	iA := strings.Index(md, "- [ ] `a.txt`")
	if iPkg < 0 || iA < 0 || iPkg > iA {
		t.Fatalf("markdown files not reversed:\n%s", md)
	}
	if !strings.Contains(md, "## Comments") {
		t.Fatalf("comments section missing:\n%s", md)
	}
	// Unknown sort exits 2.
	if code, _, errs := r.run(t, "", "review", "--sort", "bogus"); code != 2 || !strings.Contains(errs, "use path, size, added, deleted, status, low, reviewed, unreviewed, comments") {
		t.Fatalf("unknown sort: code=%d stderr=%q", code, errs)
	}
	// Default output byte-identical to explicit --sort path.
	_, def, _ := r.run(t, "", "review")
	_, explicit, _ := r.run(t, "", "review", "--sort", "path")
	if def != explicit {
		t.Fatalf("--sort path changed default text")
	}
}

func TestSortFileRowsUnit(t *testing.T) {
	rows := []fileSortRow{
		{"b.txt", "M", 5, 0, 0, 0, 0, 0, 0, 0},
		{"a.txt", "A", 1, 1, 0, 0, 0, 0, 0, 0},
		{"c.txt", "D", 0, 9, 0, 0, 0, 0, 0, 0},
		{"d.txt", "M", 5, 0, 0, 0, 0, 0, 0, 0},
	}
	cp := func() []fileSortRow { return append([]fileSortRow{}, rows...) }
	paths := func(rs []fileSortRow) string {
		out := make([]string, len(rs))
		for i, r := range rs {
			out[i] = r.path
		}
		return strings.Join(out, ",")
	}
	rs := cp()
	sortFileRows(rs, "size", false)
	if paths(rs) != "c.txt,b.txt,d.txt,a.txt" {
		t.Fatalf("size = %s", paths(rs))
	}
	rs = cp()
	sortFileRows(rs, "added", false)
	if paths(rs) != "b.txt,d.txt,a.txt,c.txt" {
		t.Fatalf("added = %s", paths(rs))
	}
	rs = cp()
	sortFileRows(rs, "deleted", false)
	if paths(rs) != "c.txt,a.txt,b.txt,d.txt" {
		t.Fatalf("deleted = %s", paths(rs))
	}
	rs = cp()
	sortFileRows(rs, "status", false)
	if paths(rs) != "a.txt,c.txt,b.txt,d.txt" {
		t.Fatalf("status = %s", paths(rs))
	}
	rs = cp()
	sortFileRows(rs, "path", true)
	if paths(rs) != "d.txt,c.txt,b.txt,a.txt" {
		t.Fatalf("path reverse = %s", paths(rs))
	}
}

func TestSortFileRowsUntrackedLast(t *testing.T) {
	rows := []fileSortRow{
		{"znew.txt", "?", 0, 0, 0, 0, 0, 0, 0, 0},
		{"a.txt", "M", 1, 0, 0, 0, 0, 0, 0, 0},
		{"b.txt", "A", 1, 0, 0, 0, 0, 0, 0, 0},
		{"c.txt", "D", 0, 1, 0, 0, 0, 0, 0, 0},
		{"d.txt", "R", 0, 0, 0, 0, 0, 0, 0, 0},
	}
	sortFileRows(rows, "status", false)
	got := make([]string, len(rows))
	for i, r := range rows {
		got[i] = r.path
	}
	if strings.Join(got, ",") != "b.txt,c.txt,a.txt,d.txt,znew.txt" {
		t.Fatalf("status order = %v", got)
	}
}

func TestMarkListSortStatusUntrackedOrder(t *testing.T) {
	r := newMarkRepo(t)
	if err := os.WriteFile(filepath.Join(r.dir, "znew.txt"), []byte("new\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := markListPaths(t, r.dir, "--sort", "status")
	// Untracked '?' must come last even though '?' < 'A' in ASCII.
	if got[len(got)-1] != "znew.txt" {
		t.Fatalf("untracked not last: %v", got)
	}
}
