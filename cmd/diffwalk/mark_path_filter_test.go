package main

import (
	"encoding/json"
	"strings"
	"testing"
)

// TestMarkAddRemovePathPattern: --path selects changed files by glob and
// combines with --stdin as a union; no match exits 0 with a pattern notice.
func TestMarkAddRemovePathPattern(t *testing.T) {
	r := newMarkRepo(t)
	// newMarkRepo: a.txt, b.txt, pkg/x_test.go.
	code, out, errs := runMark(t, r.dir, "add", "--path", "*.txt", "--json")
	if code != 0 {
		t.Fatalf("add --path: code=%d stderr=%q", code, errs)
	}
	var res markSetResult
	if err := json.Unmarshal([]byte(out), &res); err != nil || res.Count != 2 || res.Action != "marked" {
		t.Fatalf("add --path json = %+v err=%v", res, err)
	}
	if strings.Join(res.Paths, ",") != "a.txt,b.txt" {
		t.Fatalf("matched paths = %v", res.Paths)
	}
	// pkg/** matches the nested file.
	code, out, _ = runMark(t, r.dir, "add", "--path", "pkg/**", "--json")
	res = markSetResult{}
	if err := json.Unmarshal([]byte(out), &res); err != nil || code != 0 || res.Count != 1 || res.Paths[0] != "pkg/x_test.go" {
		t.Fatalf("add pkg/** = %+v code=%d err=%v", res, code, err)
	}
	// remove --path unmarks the matching files.
	code, out, _ = runMark(t, r.dir, "remove", "--path", "*.txt", "--json")
	res = markSetResult{}
	if err := json.Unmarshal([]byte(out), &res); err != nil || code != 0 || res.Count != 2 || res.Action != "unmarked" {
		t.Fatalf("remove --path = %+v code=%d err=%v", res, code, err)
	}
	// No match: text notice and JSON count 0, exit 0.
	code, out, errs = runMark(t, r.dir, "add", "--path", "*.md")
	if code != 0 || !strings.Contains(out, "no files match *.md") {
		t.Fatalf("no match text: code=%d out=%q errs=%q", code, out, errs)
	}
	code, out, _ = runMark(t, r.dir, "add", "--path", "*.md", "--json")
	res = markSetResult{}
	if err := json.Unmarshal([]byte(out), &res); err != nil || code != 0 || res.Count != 0 || len(res.Paths) != 0 {
		t.Fatalf("no match json = %+v code=%d err=%v", res, code, err)
	}
	// --path combines with --stdin as a union.
	c := &markCLI{stdout: &strings.Builder{}, stderr: &strings.Builder{}, stdin: strings.NewReader("a.txt\n"), dir: r.dir}
	var outb, errb strings.Builder
	c.stdout, c.stderr = &outb, &errb
	code = c.run([]string{"add", "--path", "pkg/**", "--stdin", "--json"})
	res = markSetResult{}
	if err := json.Unmarshal([]byte(outb.String()), &res); err != nil || code != 0 || res.Count != 2 {
		t.Fatalf("union = %+v code=%d stderr=%q", res, code, errb.String())
	}
	if strings.Join(res.Paths, ",") != "a.txt,pkg/x_test.go" {
		t.Fatalf("union paths = %v", res.Paths)
	}
	// Mutexes exit 2.
	for _, args := range [][]string{
		{"add", "--all", "--path", "*.txt"},
		{"add", "--path", "*.txt", "a.txt"},
		{"remove", "--path"},
		{"add", "--path", "--json"},
		{"add", "--path="},
		{"add", "--path", "*.txt", "--path="},
		{"add", "--path", "[a"},
	} {
		if code, _, errs := runMark(t, r.dir, args...); code != 2 || errs == "" {
			t.Fatalf("%v: code=%d errs=%q", args, code, errs)
		}
	}
	// A pattern containing a comma stays one whole pattern.
	code, out, errs = runMark(t, r.dir, "add", "--path", "[a,b].txt", "--json")
	res = markSetResult{}
	if err := json.Unmarshal([]byte(out), &res); err != nil || code != 0 || res.Count != 2 || strings.Join(res.Paths, ",") != "a.txt,b.txt" {
		t.Fatalf("comma pattern = %+v code=%d errs=%q", res, code, errs)
	}
}

func TestMatchMarkGlob(t *testing.T) {
	cases := []struct {
		path, pat string
		want      bool
	}{
		{"a.txt", "*.txt", true},
		{"pkg/x_test.go", "*.go", false},
		{"pkg/x_test.go", "pkg/*.go", true},
		{"pkg/x_test.go", "pkg/**", true},
		{"pkg/sub/y.go", "pkg/**", true},
		{"pkg/sub/y.go", "**/y.go", true},
		{"a.txt", "**", true},
		{"a.txt", "**/*.txt", true},
		{"pkg/a.go", "pkg/?.go", true},
		{"pkg/ab.go", "pkg/?.go", false},
		{"A.txt", "a.txt", false},
	}
	for _, c := range cases {
		if got := matchMarkGlob(c.path, c.pat); got != c.want {
			t.Fatalf("matchMarkGlob(%q,%q) = %v, want %v", c.path, c.pat, got, c.want)
		}
	}
}
