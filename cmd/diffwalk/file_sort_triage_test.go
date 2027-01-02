package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/store"
)

// seedTriageComment adds one comment on path (new line 2) to the current
// derived scope.
func seedTriageComment(t *testing.T, r cliRepo, path string) {
	t.Helper()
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
	if _, err := db.CreateComment(store.NewComment{
		Scope: spec.key, Mode: "two-dot", Kind: spec.kind, Base: spec.base,
		Path: path, New: 2, Quote: "beta changed", Blob: repo.Fingerprint("", path), Body: "note on " + path,
	}, store.Actor{Name: "ann", Source: "human"}); err != nil {
		t.Fatal(err)
	}
}

// TestCommentReviewTriageSorts checks low/reviewed/unreviewed/comments on
// the review fixture (a.txt, b.txt, pkg/x_test.go — the last is
// low-attention) in text, JSON and JSONL.
func TestCommentReviewTriageSorts(t *testing.T) {
	r := newReviewRepo(t)
	// a.txt: reviewed + 2 comments; b.txt: unreviewed + 0 comments;
	// pkg/x_test.go: unreviewed, low-attention, 0 comments.
	seedTriageComment(t, r, "a.txt")
	seedTriageComment(t, r, "a.txt")
	if code, out, errs := runMark(t, r.dir, "add", "a.txt"); code != 0 {
		t.Fatalf("mark add: code=%d out=%q errs=%q", code, out, errs)
	}
	reviewPaths := func(args ...string) []string {
		t.Helper()
		code, out, errs := r.run(t, "", append([]string{"review", "--json"}, args...)...)
		if code != 0 {
			t.Fatalf("review --json %v: code=%d stderr=%q", args, code, errs)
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
	check := func(name string, got []string, want string) {
		t.Helper()
		if strings.Join(got, ",") != want {
			t.Fatalf("%s = %v, want %s", name, got, want)
		}
	}
	check("comments", reviewPaths("--sort", "comments"), "a.txt,b.txt,pkg/x_test.go")
	check("comments reverse", reviewPaths("--sort", "comments", "--reverse"), "pkg/x_test.go,b.txt,a.txt")
	check("low", reviewPaths("--sort", "low"), "pkg/x_test.go,a.txt,b.txt")
	check("low reverse", reviewPaths("--sort", "low", "--reverse"), "b.txt,a.txt,pkg/x_test.go")
	check("reviewed", reviewPaths("--sort", "reviewed"), "a.txt,b.txt,pkg/x_test.go")
	check("reviewed reverse", reviewPaths("--sort", "reviewed", "--reverse"), "pkg/x_test.go,b.txt,a.txt")
	check("unreviewed", reviewPaths("--sort", "unreviewed"), "b.txt,pkg/x_test.go,a.txt")
	check("unreviewed reverse", reviewPaths("--sort", "unreviewed", "--reverse"), "a.txt,pkg/x_test.go,b.txt")

	// Text rows follow the same order.
	code, text, errs := r.run(t, "", "review", "--sort", "unreviewed")
	if code != 0 {
		t.Fatalf("text unreviewed: code=%d stderr=%q", code, errs)
	}
	if strings.Index(text, "b.txt") > strings.Index(text, "a.txt") {
		t.Fatalf("text unreviewed order wrong:\n%s", text)
	}
	// JSONL file lines follow the sorted order too.
	code, out, errs := r.run(t, "", "review", "--jsonl", "--sort", "low")
	if code != 0 {
		t.Fatalf("jsonl low: code=%d stderr=%q", code, errs)
	}
	var fileOrder []string
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		var obj reviewFileLineJSON
		var raw map[string]json.RawMessage
		if err := json.Unmarshal([]byte(line), &raw); err != nil {
			t.Fatalf("jsonl: %v", err)
		}
		// Header lines carry a "bookmarks" summary object while file lines
		// carry a "bookmarks" count; decode only file lines into the struct.
		if string(raw["type"]) == `"file"` {
			if err := json.Unmarshal([]byte(line), &obj); err != nil {
				t.Fatalf("jsonl file: %v", err)
			}
		}
		if obj.Type == "file" {
			fileOrder = append(fileOrder, obj.Path)
		}
	}
	check("jsonl low", fileOrder, "pkg/x_test.go,a.txt,b.txt")

	// Markdown Files checklist follows the comments sort.
	code, md, errs := r.run(t, "", "review", "--markdown", "--sort", "comments")
	if code != 0 {
		t.Fatalf("markdown comments: code=%d stderr=%q", code, errs)
	}
	iA, iB := strings.Index(md, "`a.txt`"), strings.Index(md, "`b.txt`")
	if iA < 0 || iB < 0 || iA > iB {
		t.Fatalf("markdown files not sorted by comments:\n%s", md)
	}
	// Unknown sort lists all keys and exits 2.
	code, _, errs = r.run(t, "", "review", "--sort", "bogus")
	if code != 2 || !strings.Contains(errs, "low, reviewed, unreviewed, comments") {
		t.Fatalf("unknown sort: code=%d stderr=%q", code, errs)
	}
	// Default output is byte-identical to explicit --sort path.
	_, def, _ := r.run(t, "", "review")
	_, explicit, _ := r.run(t, "", "review", "--sort", "path")
	if def != explicit {
		t.Fatalf("--sort path changed default text")
	}
}

// TestMarkListTriageSorts checks low/reviewed/unreviewed on the mark fixture
// (a.txt, b.txt, pkg/x_test.go with pkg/x_test.go low-attention) and that
// --sort comments is rejected there.
func TestMarkListTriageSorts(t *testing.T) {
	r := newMarkRepo(t)
	if code, out, errs := runMark(t, r.dir, "add", "a.txt"); code != 0 {
		t.Fatalf("mark add: code=%d out=%q errs=%q", code, out, errs)
	}
	check := func(name string, got []string, want string) {
		t.Helper()
		if strings.Join(got, ",") != want {
			t.Fatalf("%s = %v, want %s", name, got, want)
		}
	}
	check("low", markListPaths(t, r.dir, "--sort", "low"), "pkg/x_test.go,a.txt,b.txt")
	check("low reverse", markListPaths(t, r.dir, "--sort", "low", "--reverse"), "b.txt,a.txt,pkg/x_test.go")
	check("reviewed", markListPaths(t, r.dir, "--sort", "reviewed"), "a.txt,b.txt,pkg/x_test.go")
	check("unreviewed", markListPaths(t, r.dir, "--sort", "unreviewed"), "b.txt,pkg/x_test.go,a.txt")
	// JSONL follows the sort.
	code, out, errs := runMark(t, r.dir, "list", "--jsonl", "--sort", "reviewed")
	if code != 0 {
		t.Fatalf("jsonl reviewed: code=%d stderr=%q", code, errs)
	}
	var first markFileJSON
	if err := json.Unmarshal([]byte(strings.Split(strings.TrimSpace(out), "\n")[0]), &first); err != nil {
		t.Fatalf("jsonl: %v", err)
	}
	if first.Path != "a.txt" || !first.Reviewed {
		t.Fatalf("jsonl first = %+v", first)
	}
	// --sort comments is only supported by comment review.
	if code, _, errs := runMark(t, r.dir, "list", "--sort", "comments"); code != 2 || !strings.Contains(errs, "only supported by comment review") {
		t.Fatalf("mark comments sort: code=%d stderr=%q", code, errs)
	}
	if code, _, errs := runMark(t, r.dir, "list", "--sort", "COMMENTS"); code != 2 || !strings.Contains(errs, "only supported by comment review") {
		t.Fatalf("mark comments sort upper: code=%d stderr=%q", code, errs)
	}
	// Unknown sort lists the mark keys (without comments).
	if code, _, errs := runMark(t, r.dir, "list", "--sort", "bogus"); code != 2 || !strings.Contains(errs, "path, size, added, deleted, status, low, reviewed, unreviewed") || strings.Contains(errs, "comments") {
		t.Fatalf("unknown sort: code=%d stderr=%q", code, errs)
	}
}
