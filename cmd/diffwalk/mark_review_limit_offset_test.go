package main

import (
	"encoding/json"
	"strings"
	"testing"
)

// TestPageRowsUnit pins the generic pageRows helper: nil/out-of-range pages
// are empty non-nil slices, offset slices from the front and limit caps the
// grown page.
func TestPageRowsUnit(t *testing.T) {
	rows := []string{"a", "b", "c"}
	cases := []struct {
		offset, limit int
		want          string
	}{
		{0, 0, "a,b,c"},
		{0, 2, "a,b"},
		{1, 0, "b,c"},
		{1, 1, "b"},
		{2, 5, "c"},
		{3, 0, ""},
		{99, 2, ""},
		{0, 99, "a,b,c"},
	}
	for _, c := range cases {
		got := pageRows(rows, c.offset, c.limit)
		if got == nil {
			t.Fatalf("pageRows(%d,%d) returned nil", c.offset, c.limit)
		}
		if strings.Join(got, ",") != c.want {
			t.Fatalf("pageRows(%d,%d) = %v, want %s", c.offset, c.limit, got, c.want)
		}
	}
	if got := pageRows([]string(nil), 0, 2); got == nil || len(got) != 0 {
		t.Fatalf("nil rows page = %#v", got)
	}
}

// TestMarkListLimitOffset pages the mark list fixture (a.txt, b.txt and the
// low-attention pkg/x_test.go) in text, --json and --jsonl, keeps the totals
// full and rejects --stale/--scope combinations.
func TestMarkListLimitOffset(t *testing.T) {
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
	all := markListPaths(t, r.dir)
	check("all", all, "a.txt,b.txt,pkg/x_test.go")
	check("limit 2", markListPaths(t, r.dir, "--limit", "2"), "a.txt,b.txt")
	check("offset 1", markListPaths(t, r.dir, "--offset", "1"), "b.txt,pkg/x_test.go")
	check("offset 1 limit 1", markListPaths(t, r.dir, "--offset", "1", "--limit", "1"), "b.txt")
	// Sorting happens before paging: low puts pkg/x_test.go first.
	check("sort low limit 2", markListPaths(t, r.dir, "--sort", "low", "--limit", "2"), "pkg/x_test.go,a.txt")
	check("sort low reverse offset 1", markListPaths(t, r.dir, "--sort", "low", "--reverse", "--offset", "1"), "a.txt,pkg/x_test.go")
	// Filters happen before paging: --unreviewed drops a.txt (reviewed),
	// then offset/limit page the remaining two rows.
	check("unreviewed offset 1", markListPaths(t, r.dir, "--unreviewed", "--offset", "1"), "pkg/x_test.go")
	check("reviewed limit 1", markListPaths(t, r.dir, "--reviewed", "--limit", "1"), "a.txt")

	// JSON rows carry the page but keep the full filtered totals and note the
	// limit/offset that were applied.
	code, out, errs := runMark(t, r.dir, "list", "--json", "--sort", "low", "--limit", "1", "--offset", "1")
	if code != 0 {
		t.Fatalf("json page: code=%d stderr=%q", code, errs)
	}
	var res markListResult
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("json: %v", err)
	}
	if len(res.Files) != 1 || res.Files[0].Path != "a.txt" {
		t.Fatalf("json page files = %+v", res.Files)
	}
	if res.Total != 3 || res.Reviewed != 1 || res.Unreviewed != 2 {
		t.Fatalf("totals = total %d reviewed %d unreviewed %d", res.Total, res.Reviewed, res.Unreviewed)
	}
	if res.Limit == nil || *res.Limit != 1 || res.Offset == nil || *res.Offset != 1 {
		t.Fatalf("limit/offset = %v/%v", res.Limit, res.Offset)
	}
	// An explicit --offset 0 is still echoed rather than dropped.
	code, out, errs = runMark(t, r.dir, "list", "--json", "--offset", "0", "--limit", "1")
	if code != 0 {
		t.Fatalf("json offset 0: code=%d stderr=%q", code, errs)
	}
	var zero markListResult
	if err := json.Unmarshal([]byte(out), &zero); err != nil {
		t.Fatalf("json offset 0: %v", err)
	}
	if zero.Offset == nil || *zero.Offset != 0 || zero.Limit == nil || *zero.Limit != 1 || len(zero.Files) != 1 {
		t.Fatalf("offset 0 = %+v", zero)
	}
	if !strings.Contains(out, `"offset": 0`) || !strings.Contains(out, `"limit": 1`) {
		t.Fatalf("offset 0 json missing fields:\n%s", out)
	}
	// Without limit/offset the fields are omitted from JSON.
	code, out, errs = runMark(t, r.dir, "list", "--json")
	if code != 0 {
		t.Fatalf("json all: code=%d stderr=%q", code, errs)
	}
	if strings.Contains(out, `"limit"`) || strings.Contains(out, `"offset"`) {
		t.Fatalf("default json mentions limit/offset:\n%s", out)
	}

	// JSONL prints only the page rows.
	code, out, errs = runMark(t, r.dir, "list", "--jsonl", "--sort", "low", "--limit", "2")
	if code != 0 {
		t.Fatalf("jsonl page: code=%d stderr=%q", code, errs)
	}
	lines := nonEmptyLines(out)
	if len(lines) != 2 || !strings.Contains(lines[0], "pkg/x_test.go") || !strings.Contains(lines[1], "a.txt") {
		t.Fatalf("jsonl page = %v", lines)
	}

	// Text prints only the page rows.
	code, text, errs := runMark(t, r.dir, "list", "--offset", "1", "--limit", "1")
	if code != 0 {
		t.Fatalf("text page: code=%d stderr=%q", code, errs)
	}
	if !strings.Contains(text, "b.txt") || strings.Contains(text, "a.txt") || strings.Contains(text, "pkg/x_test.go") {
		t.Fatalf("text page = %q", text)
	}

	// Out-of-range pages are empty and exit 0.
	code, out, _ = runMark(t, r.dir, "list", "--json", "--offset", "99")
	if code != 0 {
		t.Fatalf("out of range json: code=%d", code)
	}
	var empty markListResult
	if err := json.Unmarshal([]byte(out), &empty); err != nil {
		t.Fatalf("empty json: %v", err)
	}
	if empty.Files == nil || len(empty.Files) != 0 || empty.Total != 3 || empty.Offset == nil || *empty.Offset != 99 {
		t.Fatalf("out of range = %+v", empty)
	}
	if !strings.Contains(out, `"files": []`) {
		t.Fatalf("out of range json files not []:\n%s", out)
	}
	code, out, _ = runMark(t, r.dir, "list", "--jsonl", "--offset", "99")
	if code != 0 || strings.TrimSpace(out) != "" {
		t.Fatalf("out of range jsonl: code=%d out=%q", code, out)
	}
	code, out, _ = runMark(t, r.dir, "list", "--offset", "99")
	if code != 0 || strings.TrimSpace(out) != "no files" {
		t.Fatalf("out of range text: code=%d out=%q", code, out)
	}

	// Invalid values and combinations exit 2.
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"list", "--limit", "0"}, "--limit needs a positive integer"},
		{[]string{"list", "--limit", "x"}, "--limit needs a positive integer"},
		{[]string{"list", "--limit"}, "needs a value"},
		{[]string{"list", "--offset", "-1"}, "--offset needs a non-negative integer"},
		{[]string{"list", "--offset", "x"}, "--offset needs a non-negative integer"},
		{[]string{"list", "--stale", "--limit", "1"}, "--stale cannot be combined with --limit or --offset"},
		{[]string{"list", "--scope", "k", "--offset", "1"}, "--scope cannot be combined with --limit or --offset"},
	} {
		code, _, errs := runMark(t, r.dir, tc.args...)
		if code != 2 || !strings.Contains(errs, tc.want) {
			t.Fatalf("mark %v: code=%d stderr=%q want %q", tc.args, code, errs, tc.want)
		}
	}
	// --limit 0 is rejected even before a stale/scope conflict is reported.
	if code, _, errs := runMark(t, r.dir, "list", "--stale", "--limit", "0"); code != 2 || !strings.Contains(errs, "--limit needs a positive integer") {
		t.Fatalf("stale limit 0: code=%d stderr=%q", code, errs)
	}
}

// TestCommentReviewLimitOffset pages review's file rows in text, --json,
// --jsonl and --markdown while the mark/comment counts, --check gate and
// Markdown Comments section stay full.
func TestCommentReviewLimitOffset(t *testing.T) {
	r := newReviewRepo(t)
	seedTriageComment(t, r, "a.txt")
	seedTriageComment(t, r, "b.txt")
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
	check("all", reviewPaths(), "a.txt,b.txt,pkg/x_test.go")
	check("limit 1", reviewPaths("--limit", "1"), "a.txt")
	check("offset 1 limit 1", reviewPaths("--offset", "1", "--limit", "1"), "b.txt")
	check("sort comments offset 1", reviewPaths("--sort", "comments", "--offset", "1"), "b.txt,pkg/x_test.go")
	check("sort low limit 1", reviewPaths("--sort", "low", "--limit", "1"), "pkg/x_test.go")
	check("sort low reverse limit 1", reviewPaths("--sort", "low", "--reverse", "--limit", "1"), "b.txt")

	// JSON page keeps full marks/comments counts and the check gate.
	code, out, errs := r.run(t, "", "review", "--json", "--limit", "1", "--check")
	if code != 1 {
		t.Fatalf("check pending: code=%d stderr=%q", code, errs)
	}
	var res reviewResult
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("json: %v", err)
	}
	if len(res.Files) != 1 || res.Files[0].Path != "a.txt" {
		t.Fatalf("files = %+v", res.Files)
	}
	if res.Limit == nil || *res.Limit != 1 || res.Offset != nil {
		t.Fatalf("limit/offset echo = %v/%v", res.Limit, res.Offset)
	}
	// An explicit --offset 0 is echoed too.
	code, out, errs = r.run(t, "", "review", "--json", "--offset", "0", "--limit", "1")
	if code != 0 {
		t.Fatalf("review json offset 0: code=%d stderr=%q", code, errs)
	}
	var zero reviewResult
	if err := json.Unmarshal([]byte(out), &zero); err != nil {
		t.Fatalf("review json offset 0: %v", err)
	}
	if zero.Offset == nil || *zero.Offset != 0 || zero.Limit == nil || *zero.Limit != 1 || len(zero.Files) != 1 {
		t.Fatalf("review offset 0 = %+v", zero)
	}
	if res.Marks.Files != 3 || res.Marks.Reviewed != 0 || res.Marks.Unreviewed != 3 || res.Marks.LowAttention != 1 {
		t.Fatalf("marks = %+v", res.Marks)
	}
	// The seeds' fingerprints are not the changed files' blobs, so both
	// threads count as outdated; only their total matters here.
	if res.Comments.Total != 2 || res.Comments.Open+res.Comments.Resolved+res.Comments.Outdated != 2 {
		t.Fatalf("comments = %+v", res.Comments)
	}
	if res.Check == nil || res.Check.OK || res.Check.Unreviewed != 3 || res.Check.Open != res.Comments.Open || res.Check.Outdated != res.Comments.Outdated {
		t.Fatalf("check = %+v", res.Check)
	}
	// Row counts stay per-file, so b.txt leaving the page does not change
	// a.txt's row.
	if res.Files[0].Comments.Open+res.Files[0].Comments.Resolved+res.Files[0].Comments.Outdated != 1 {
		t.Fatalf("a.txt row comments = %+v", res.Files[0].Comments)
	}

	// JSONL prints the header and check for the full range, files for the page.
	code, out, errs = r.run(t, "", "review", "--jsonl", "--offset", "1", "--limit", "1")
	if code != 0 {
		t.Fatalf("jsonl page: code=%d stderr=%q", code, errs)
	}
	lines := nonEmptyLines(out)
	if len(lines) != 2 || !strings.Contains(lines[0], `"type":"header"`) || !strings.Contains(lines[1], `"path":"b.txt"`) {
		t.Fatalf("jsonl page = %v", lines)
	}
	if !strings.Contains(lines[0], `"files":3`) || !strings.Contains(lines[0], `"limit":1`) || !strings.Contains(lines[0], `"offset":1`) {
		t.Fatalf("jsonl header marks/limit not full: %s", lines[0])
	}

	code, out, errs = r.run(t, "", "review", "--json")
	if code != 0 {
		t.Fatalf("review json all: code=%d stderr=%q", code, errs)
	}
	if strings.Contains(out, `"limit"`) || strings.Contains(out, `"offset"`) {
		t.Fatalf("default review json mentions limit/offset:\n%s", out)
	}

	// Text prints headers and only the page row.
	code, text, errs := r.run(t, "", "review", "--limit", "1")
	if code != 0 {
		t.Fatalf("text page: code=%d stderr=%q", code, errs)
	}
	if !strings.Contains(text, "a.txt") || strings.Contains(text, "b.txt") || strings.Contains(text, "pkg/x_test.go") {
		t.Fatalf("text page = %q", text)
	}
	if !strings.Contains(text, "marks   : 3 files") {
		t.Fatalf("text header counts not full:\n%s", text)
	}

	// Markdown pages ## Files but keeps every comment in ## Comments.
	code, md, errs := r.run(t, "", "review", "--markdown", "--limit", "1")
	if code != 0 {
		t.Fatalf("markdown page: code=%d stderr=%q", code, errs)
	}
	filesPart, commentsPart, hasComments := strings.Cut(md, "## Comments")
	if !hasComments {
		t.Fatalf("markdown missing Comments section:\n%s", md)
	}
	if !strings.Contains(filesPart, "`a.txt`") || strings.Contains(filesPart, "`b.txt`") || strings.Contains(filesPart, "`pkg/x_test.go`") {
		t.Fatalf("markdown Files not paged:\n%s", md)
	}
	if !strings.Contains(commentsPart, "`b.txt` new:2") || !strings.Contains(commentsPart, "`a.txt` new:2") {
		t.Fatalf("markdown Comments lost paged-out file:\n%s", md)
	}

	// Out-of-range pages: empty files, full header, exit 0.
	code, out, errs = r.run(t, "", "review", "--json", "--offset", "99")
	if code != 0 {
		t.Fatalf("out of range json: code=%d stderr=%q", code, errs)
	}
	var empty reviewResult
	if err := json.Unmarshal([]byte(out), &empty); err != nil {
		t.Fatalf("empty json: %v", err)
	}
	if empty.Files == nil || len(empty.Files) != 0 || empty.Marks.Files != 3 {
		t.Fatalf("out of range = %+v", empty)
	}
	if !strings.Contains(out, `"files": []`) {
		t.Fatalf("out of range files not []:\n%s", out)
	}
	code, out, _ = r.run(t, "", "review", "--jsonl", "--offset", "99")
	if code != 0 {
		t.Fatalf("out of range jsonl: code=%d", code)
	}
	if lines := nonEmptyLines(out); len(lines) != 1 || !strings.Contains(lines[0], `"type":"header"`) {
		t.Fatalf("out of range jsonl = %v", lines)
	}
	code, out, _ = r.run(t, "", "review", "--offset", "99")
	if code != 0 || !strings.Contains(out, "no files") {
		t.Fatalf("out of range text: code=%d out=%q", code, out)
	}

	// Invalid values exit 2.
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"--limit", "0"}, "--limit needs a positive integer"},
		{[]string{"--limit", "-2"}, "--limit needs a positive integer"},
		{[]string{"--offset", "-1"}, "--offset needs a non-negative integer"},
		{[]string{"--offset", "x"}, "--offset needs a non-negative integer"},
	} {
		code, _, errs := r.run(t, "", append([]string{"review"}, tc.args...)...)
		if code != 2 || !strings.Contains(errs, tc.want) {
			t.Fatalf("review %v: code=%d stderr=%q want %q", tc.args, code, errs, tc.want)
		}
	}
}

// TestCompletionLimitOffsetFlags asserts the three shells advertise --limit
// and --offset for both mark list and comment review.
func TestCompletionLimitOffsetFlags(t *testing.T) {
	groups := []completionGroup{completionGroupByName("comment"), completionGroupByName("mark")}
	for _, shell := range []string{"bash", "zsh", "fish"} {
		var o, e strings.Builder
		cc := &completionCLI{stdout: &o, stderr: &e}
		if code := cc.run([]string{shell}); code != 0 {
			t.Fatalf("completion %s failed: %s", shell, e.String())
		}
		script := o.String()
		for _, g := range groups {
			sub := "review"
			if g.name == "mark" {
				sub = "list"
			}
			// bash/zsh list the subcommand's flags on one quoted line.
			key := g.name + ":" + sub
			found := false
			for _, line := range strings.Split(script, "\n") {
				if strings.Contains(line, `"`+key+`"`) || (shell == "fish" && strings.Contains(line, `-n '__fish_seen_subcommand_from `+g.name+`; and __fish_seen_subcommand_from `+sub+`;`)) {
					found = true
					if shell == "fish" && strings.Contains(line, "-l '") {
						continue // per-flag value hint lines follow the flag list
					}
					if !strings.Contains(line, "--limit") || !strings.Contains(line, "--offset") {
						t.Fatalf("%s %s completion line missing limit/offset: %s", shell, key, line)
					}
				}
			}
			if !found {
				t.Fatalf("%s completion missing %s", shell, key)
			}
		}
		if !strings.Contains(script, "--limit") || !strings.Contains(script, "--offset") {
			t.Fatalf("%s completion missing --limit/--offset", shell)
		}
	}
}
