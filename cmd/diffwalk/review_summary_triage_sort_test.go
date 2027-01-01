package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/comment"
	"github.com/lonsty/diffwalk/internal/store"
)

// reviewTriageRepo extends newReviewRepo with comments whose statuses differ
// per file:
//
//	a.txt: 1 open
//	b.txt: 2 outdated (stale blob)
//	pkg/x_test.go: 1 resolved, low-attention
func reviewTriageRepo(t *testing.T) cliRepo {
	t.Helper()
	r := newReviewRepo(t)
	t.Setenv("DIFFWALK_HOME", r.home)
	repo, err := discoverIn(r.dir)
	if err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	spec, err := deriveScope(repo, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	mk := func(path string, resolved bool, blob, quote, body string) {
		t.Helper()
		if blob == "" {
			blob = repo.Fingerprint("", path)
		}
		c, err := db.CreateComment(store.NewComment{
			Scope: spec.key, Mode: "two-dot", Kind: spec.kind, Base: spec.base,
			Path: path, New: 2, Quote: quote, Blob: blob, Body: body,
		}, store.Actor{Name: "ann", Source: comment.SourceHuman})
		if err != nil {
			t.Fatal(err)
		}
		if resolved {
			if _, err := db.SetResolved(c.ID, true, store.Actor{Name: "ann", Source: comment.SourceHuman}); err != nil {
				t.Fatal(err)
			}
		}
	}
	mk("a.txt", false, "", "TWO", "open on a")
	mk("b.txt", false, "stale-blob", "beta", "outdated 1 on b")
	mk("b.txt", false, "stale-blob", "beta", "outdated 2 on b")
	mk("pkg/x_test.go", true, "", "// changed", "resolved on x")
	return r
}

func reviewFilePaths(t *testing.T, r cliRepo, args ...string) []string {
	t.Helper()
	code, out, errs := r.run(t, "", append([]string{"review", "--json"}, args...)...)
	if code != 0 {
		t.Fatalf("review --json %v: code=%d errs=%q", args, code, errs)
	}
	var res reviewResult
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("json: %v", err)
	}
	paths := make([]string, len(res.Files))
	for i, f := range res.Files {
		paths[i] = f.Path
	}
	return paths
}

func reviewJSONLPaths(t *testing.T, r cliRepo, args ...string) []string {
	t.Helper()
	code, out, errs := r.run(t, "", append([]string{"review", "--jsonl"}, args...)...)
	if code != 0 {
		t.Fatalf("review --jsonl %v: code=%d errs=%q", args, code, errs)
	}
	var paths []string
	for _, ln := range strings.Split(strings.TrimSpace(out), "\n") {
		if ln == "" {
			continue
		}
		var line struct {
			Type string `json:"type"`
			Path string `json:"path"`
		}
		if err := json.Unmarshal([]byte(ln), &line); err != nil {
			t.Fatalf("jsonl: %v (%s)", err, ln)
		}
		if line.Type == "file" {
			paths = append(paths, line.Path)
		}
	}
	return paths
}

func TestCommentReviewTriageSortsOpenOutdatedUnresolved(t *testing.T) {
	r := reviewTriageRepo(t)
	eq := func(name string, got []string, want string) {
		t.Helper()
		if strings.Join(got, ",") != want {
			t.Fatalf("%s = %v, want %s", name, got, want)
		}
	}
	eq("open", reviewFilePaths(t, r, "--sort", "open"), "a.txt,b.txt,pkg/x_test.go")
	eq("outdated", reviewFilePaths(t, r, "--sort", "outdated"), "b.txt,a.txt,pkg/x_test.go")
	eq("unresolved", reviewFilePaths(t, r, "--sort", "unresolved"), "b.txt,a.txt,pkg/x_test.go")
	eq("unresolved reverse", reviewFilePaths(t, r, "--sort", "unresolved", "--reverse"), "pkg/x_test.go,a.txt,b.txt")
	eq("jsonl unresolved", reviewJSONLPaths(t, r, "--sort", "unresolved"), "b.txt,a.txt,pkg/x_test.go")
	// Markdown ## Files follows the same order.
	code, md, errs := r.run(t, "", "review", "--markdown", "--sort", "outdated")
	if code != 0 {
		t.Fatalf("review --markdown: code=%d errs=%q", code, errs)
	}
	bi := strings.Index(md, "`b.txt`")
	ai := strings.Index(md, "`a.txt`")
	xi := strings.Index(md, "`pkg/x_test.go`")
	if !(bi > 0 && ai > bi && xi > ai) {
		t.Fatalf("markdown outdated order wrong: b=%d a=%d x=%d\n%s", bi, ai, xi, md)
	}
	// Default output is unchanged (path order).
	eq("default", reviewFilePaths(t, r), "a.txt,b.txt,pkg/x_test.go")
	// Unknown sort lists the new keys.
	if code, _, errs := r.run(t, "", "review", "--sort", "bogus"); code != 2 || !strings.Contains(errs, "open, outdated, unresolved") {
		t.Fatalf("unknown sort: code=%d errs=%q", code, errs)
	}
}

func TestMarkListRejectsCommentSortKeys(t *testing.T) {
	r := newMarkRepo(t)
	for _, key := range []string{"open", "outdated", "unresolved"} {
		code, _, errs := runMark(t, r.dir, "list", "--sort", key)
		if code != 2 || !strings.Contains(errs, "--sort "+key+" is only supported by comment review") {
			t.Fatalf("mark list --sort %s: code=%d stderr=%q", key, code, errs)
		}
	}
	// The unknown-key list stays without the review-only keys.
	if code, _, errs := runMark(t, r.dir, "list", "--sort", "bogus"); code != 2 || strings.Contains(errs, "use path, size, added, deleted, status, low, reviewed, unreviewed, open") {
		t.Fatalf("unknown sort: code=%d stderr=%q", code, errs)
	}
}

func TestCommentSummarySortUnresolved(t *testing.T) {
	r := summarySortRepo(t)
	// a.txt: 2 open, b.txt: 3 resolved, c.txt: 2 open + 1 outdated.
	if got := summaryOrder(t, r, "summary", "--json", "--sort", "unresolved"); strings.Join(got, ",") != "c.txt,a.txt,b.txt" {
		t.Fatalf("unresolved order = %v", got)
	}
	if got := summaryOrder(t, r, "summary", "--json", "--sort", "unresolved", "--reverse"); strings.Join(got, ",") != "b.txt,a.txt,c.txt" {
		t.Fatalf("unresolved reverse = %v", got)
	}
	// Text and JSONL follow the same order.
	code, text, errs := r.run(t, "", "summary", "--sort", "unresolved")
	if code != 0 {
		t.Fatalf("summary text: code=%d errs=%q", code, errs)
	}
	ti := strings.Index(text, "c.txt")
	ai := strings.Index(text, "a.txt")
	bi := strings.Index(text, "b.txt")
	if !(ti >= 0 && ai > ti && bi > ai) {
		t.Fatalf("summary text unresolved order wrong:\n%s", text)
	}
	code, out, errs := r.run(t, "", "summary", "--sort", "unresolved", "--jsonl")
	if code != 0 {
		t.Fatalf("summary jsonl: code=%d errs=%q", code, errs)
	}
	var got []string
	for _, ln := range strings.Split(strings.TrimSpace(out), "\n") {
		var pc cliPathCounts
		if err := json.Unmarshal([]byte(ln), &pc); err != nil {
			t.Fatal(err)
		}
		got = append(got, pc.Path)
	}
	if strings.Join(got, ",") != "c.txt,a.txt,b.txt" {
		t.Fatalf("summary jsonl order = %v", got)
	}
	// Unknown sort lists the new key.
	if code, _, errs := r.run(t, "", "summary", "--sort", "nope"); code != 2 || !strings.Contains(errs, "unresolved") {
		t.Fatalf("unknown sort: code=%d errs=%q", code, errs)
	}
}

func TestReviewSummaryTriageCompletion(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish"} {
		code, out, errs := runCompletion(t, shell)
		if code != 0 || errs != "" {
			t.Fatalf("%s: code=%d stderr=%q", shell, code, errs)
		}
		// The summary --sort value hints list unresolved.
		if !strings.Contains(out, "path total open resolved outdated unresolved author updated") {
			t.Fatalf("%s missing summary unresolved sort hint", shell)
		}
		if !strings.Contains(out, "path size added deleted status low reviewed unreviewed comments open outdated unresolved") {
			t.Fatalf("%s missing review triage sort hint", shell)
		}
	}
}

// TestReviewTriageSortUnit covers the sortFileRows branches on synthetic rows.
func TestReviewTriageSortUnit(t *testing.T) {
	rows := func() []fileSortRow {
		return []fileSortRow{
			{path: "a.txt", open: 1, outdated: 0, comments: 3},
			{path: "b.txt", open: 0, outdated: 2, comments: 2},
			{path: "c.txt", open: 0, outdated: 0, comments: 0},
			{path: "d.txt", open: 1, outdated: 1, comments: 4},
		}
	}
	paths := func(rs []fileSortRow) string {
		out := make([]string, len(rs))
		for i, r := range rs {
			out[i] = r.path
		}
		return strings.Join(out, ",")
	}
	rs := rows()
	sortFileRows(rs, "open", false)
	if got := paths(rs); got != "a.txt,d.txt,b.txt,c.txt" {
		t.Fatalf("open = %s", got)
	}
	rs = rows()
	sortFileRows(rs, "outdated", false)
	if got := paths(rs); got != "b.txt,d.txt,a.txt,c.txt" {
		t.Fatalf("outdated = %s", got)
	}
	// unresolved ties (b and d both 2) fall back to path: b before d.
	rs = rows()
	sortFileRows(rs, "unresolved", false)
	if got := paths(rs); got != "b.txt,d.txt,a.txt,c.txt" {
		t.Fatalf("unresolved tie order = %s", got)
	}
}
