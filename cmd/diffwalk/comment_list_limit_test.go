package main

import (
	"encoding/json"
	"strings"
	"testing"
)

// With three comments on distinct a.txt anchors (new:1, old:2, new:2),
// limit/offset page the ordered JSON/JSONL/text/count outputs consistently.
func TestCommentListLimitOffsetJSONAndCount(t *testing.T) {
	r := newCLIRepo(t)
	// Five anchors on a.txt: new:1 (context), old:2 (deleted), new:2
	// (modified), plus d.txt old:1/old:2. Build them with add --json so every
	// comment gets a real anchor.
	type anchor struct {
		path string
		flag string
		line string
		body string
	}
	anchors := []anchor{
		{"a.txt", "--new", "1", "body one"},
		{"a.txt", "--old", "2", "body two"},
		{"a.txt", "--new", "2", "body three"},
	}
	var ids []string
	for _, a := range anchors {
		code, out, errs := r.run(t, "", "add", "--path", a.path, a.flag, a.line, "--as", "ann", "--message", a.body, "--json")
		if code != 0 {
			t.Fatalf("seed %v: code=%d out=%q stderr=%q", a, code, out, errs)
		}
		var cm cliComment
		if err := json.Unmarshal([]byte(out), &cm); err != nil || cm.ID == "" {
			t.Fatalf("seed json %v: %v %q", a, err, out)
		}
		ids = append(ids, cm.ID)
	}
	// Path order sorts a.txt line 1 (new:1), line 2 old:2, line 2 new:2.
	all := listIDs(t, r, "list", "--json")
	if len(all) != 3 {
		t.Fatalf("all ids = %v", all)
	}
	if got := listIDs(t, r, "list", "--json", "--limit", "2"); len(got) != 2 || got[0] != all[0] || got[1] != all[1] {
		t.Fatalf("limit 2 = %v, all = %v", got, all)
	}
	if got := listIDs(t, r, "list", "--json", "--offset", "1"); len(got) != 2 || got[0] != all[1] || got[1] != all[2] {
		t.Fatalf("offset 1 = %v, all = %v", got, all)
	}
	if got := listIDs(t, r, "list", "--json", "--offset", "1", "--limit", "1"); len(got) != 1 || got[0] != all[1] {
		t.Fatalf("offset 1 limit 1 = %v", got)
	}
	// --reverse then page: the reversed order is sliced.
	rev := listIDs(t, r, "list", "--json", "--reverse")
	if got := listIDs(t, r, "list", "--json", "--reverse", "--limit", "2"); len(got) != 2 || got[0] != rev[0] || got[1] != rev[1] {
		t.Fatalf("reverse limit 2 = %v, rev = %v", got, rev)
	}
	// JSONL follows the same page.
	code, jout, errs := r.run(t, "", "list", "--jsonl", "--offset", "1", "--limit", "2")
	if code != 0 {
		t.Fatalf("jsonl page: code=%d stderr=%q", code, errs)
	}
	lines := nonEmptyLines(jout)
	if len(lines) != 2 || !strings.Contains(lines[0], all[1]) || !strings.Contains(lines[1], all[2]) {
		t.Fatalf("jsonl page = %v", lines)
	}
	// --count counts the page.
	code, out, _ := r.run(t, "", "list", "--count", "--offset", "1", "--limit", "2")
	if code != 0 || strings.TrimSpace(out) != "2 comments" {
		t.Fatalf("count page = %q", out)
	}
	// Out-of-range page is empty for every output mode.
	if got := listIDs(t, r, "list", "--json", "--offset", "99"); len(got) != 0 {
		t.Fatalf("out of range json = %v", got)
	}
	code, out, _ = r.run(t, "", "list", "--count", "--offset", "99")
	if code != 0 || strings.TrimSpace(out) != "0 comments" {
		t.Fatalf("count out of range = %q", out)
	}
	// Text output lists exactly the page rows.
	code, out, _ = r.run(t, "", "list", "--offset", "1", "--limit", "1")
	if code != 0 {
		t.Fatalf("text page: code=%d", code)
	}
	if strings.Contains(out, all[0]) || !strings.Contains(out, all[1]) || strings.Contains(out, all[2]) {
		t.Fatalf("text page = %q, all=%v", out, all)
	}
}

func listIDs(t *testing.T, r cliRepo, args ...string) []string {
	t.Helper()
	code, out, errs := r.run(t, "", args...)
	if code != 0 {
		t.Fatalf("%v: code=%d stderr=%q", args, code, errs)
	}
	var arr []cliComment
	if err := json.Unmarshal([]byte(out), &arr); err != nil {
		t.Fatalf("%v json: %v\n%s", args, err, out)
	}
	ids := make([]string, len(arr))
	for i, c := range arr {
		ids[i] = c.ID
	}
	return ids
}

func nonEmptyLines(s string) []string {
	var out []string
	for _, ln := range strings.Split(strings.TrimRight(s, "\n"), "\n") {
		if strings.TrimSpace(ln) != "" {
			out = append(out, ln)
		}
	}
	return out
}

// Pagination combines with filters: a filtered result is paged after filtering.
func TestCommentListLimitWithFilters(t *testing.T) {
	r := newCLIRepo(t)
	// Three distinct anchors: new:1 (context), old:2 (deleted), new:2.
	seeds := []struct{ flag, line, body string }{
		{"--new", "1", "alpha note"},
		{"--old", "2", "beta note"},
		{"--new", "2", "alpha again"},
	}
	for i, sd := range seeds {
		if code, out, errs := r.run(t, "", "add", "--path", "a.txt", sd.flag, sd.line, "--as", "ann", "--message", sd.body); code != 0 {
			t.Fatalf("seed %d: code=%d out=%q stderr=%q", i, code, out, errs)
		}
	}
	// --text alpha matches two comments; limit 1 returns one of them.
	got := listIDs(t, r, "list", "--json", "--text", "alpha", "--limit", "1")
	if len(got) != 1 {
		t.Fatalf("text+limit ids = %v", got)
	}
	code, out, _ := r.run(t, "", "list", "--count", "--text", "alpha")
	if code != 0 || strings.TrimSpace(out) != "2 comments" {
		t.Fatalf("text count = %q", out)
	}
	code, out, _ = r.run(t, "", "list", "--count", "--text", "alpha", "--limit", "1")
	if code != 0 || strings.TrimSpace(out) != "1 comment" {
		t.Fatalf("text+limit count = %q", out)
	}
}

func TestCommentListLimitUsageErrors(t *testing.T) {
	r := newCLIRepo(t)
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"list", "--limit", "0"}, "--limit needs a positive integer"},
		{[]string{"list", "--limit", "-2"}, "--limit needs a positive integer"},
		{[]string{"list", "--limit", "abc"}, "--limit needs a positive integer"},
		{[]string{"list", "--offset", "-1"}, "--offset needs a non-negative integer"},
		{[]string{"list", "--offset", "x"}, "--offset needs a non-negative integer"},
		{[]string{"list", "--limit", "1.5"}, "--limit needs a positive integer"},
		{[]string{"list", "--offset", "1.5"}, "--offset needs a non-negative integer"},
	}
	for _, c := range cases {
		code, out, errs := r.run(t, "", c.args...)
		if code != 2 || out != "" || !strings.Contains(errs, c.want) {
			t.Fatalf("args %v: code=%d out=%q errs=%q", c.args, code, out, errs)
		}
	}
	// --offset 0 is valid and keeps the full list.
	if code, _, errs := r.run(t, "", "list", "--offset", "0", "--json"); code != 0 {
		t.Fatalf("offset 0: code=%d stderr=%q", code, errs)
	}
}
