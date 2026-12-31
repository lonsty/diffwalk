package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

func runMarkIn(t *testing.T, dir, stdin string, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	c := &markCLI{stdout: &out, stderr: &errb, stdin: strings.NewReader(stdin), dir: dir}
	code := c.run(args)
	return code, out.String(), errb.String()
}

func TestMarkStdinNewlineAndNull(t *testing.T) {
	r := newMarkRepo(t)
	// Newline-separated stdin with surrounding blanks: trimmed, empty ignored.
	code, out, errs := runMarkIn(t, r.dir, "  a.txt \n\nb.txt\n", "add", "--stdin")
	if code != 0 {
		t.Fatalf("stdin add: code=%d stderr=%q", code, errs)
	}
	if out != "a.txt reviewed\nb.txt reviewed\n" {
		t.Fatalf("stdin add out=%q", out)
	}
	// Those are now reviewed in list.
	code, out, _ = runMark(t, r.dir, "list", "--reviewed", "--json")
	var res markListResult
	if err := json.Unmarshal([]byte(out), &res); err != nil || code != 0 || res.Reviewed != 2 {
		t.Fatalf("after stdin add: code=%d res=%+v err=%v", code, res, err)
	}
	// --null reads verbatim NUL-separated records and NUL-terminates output.
	code, out, errs = runMarkIn(t, r.dir, "pkg/x_test.go\x00", "add", "--stdin", "--null")
	if code != 0 {
		t.Fatalf("null add: code=%d stderr=%q", code, errs)
	}
	if out != "pkg/x_test.go reviewed\x00" {
		t.Fatalf("null out=%q", out)
	}
	// NUL mode keeps whitespace inside a path; positions + stdin merge with
	// dedup, positional first.
	code, out, errs = runMarkIn(t, r.dir, "a.txt\nb.txt\n", "add", "b.txt", "--stdin", "--json")
	if code != 0 {
		t.Fatalf("mixed add: code=%d stderr=%q", code, errs)
	}
	var setRes markSetResult
	if err := json.Unmarshal([]byte(out), &setRes); err != nil || setRes.Count != 2 || setRes.Paths[0] != "b.txt" || setRes.Paths[1] != "a.txt" {
		t.Fatalf("mixed json = %+v (%v)", setRes, err)
	}
	// remove via stdin unmarks.
	code, out, _ = runMarkIn(t, r.dir, "a.txt\n", "remove", "--stdin")
	if code != 0 || out != "a.txt unreviewed\n" {
		t.Fatalf("stdin remove: code=%d out=%q", code, out)
	}
	// dry-run with stdin writes nothing.
	code, out, _ = runMarkIn(t, r.dir, "a.txt\n", "remove", "--stdin", "--dry-run")
	if code != 0 || out != "a.txt would be unmarked\n" {
		t.Fatalf("stdin dry-run: code=%d out=%q", code, out)
	}
	// After the real remove, a.txt is unreviewed and b.txt stays reviewed;
	// the dry-run preview must not change either.
	if code, out, _ := runMark(t, r.dir, "list", "--reviewed"); code != 0 || !strings.Contains(out, "b.txt") || strings.Contains(out, "a.txt") {
		t.Fatalf("dry-run changed reviewed marks: %q", out)
	}
	if code, out, _ := runMark(t, r.dir, "list", "--unreviewed"); code != 0 || !strings.Contains(out, "a.txt") {
		t.Fatalf("a.txt should be unreviewed after remove: %q", out)
	}
}

func TestMarkStdinErrors(t *testing.T) {
	r := newMarkRepo(t)
	cases := []struct {
		stdin string
		args  []string
		want  string
	}{
		{"", []string{"add", "--all", "--stdin"}, "--all and explicit paths or --stdin are mutually exclusive"},
		{"a.txt", []string{"add", "--all", "a.txt", "--stdin"}, "--all and explicit paths or --stdin are mutually exclusive"},
		{"a.txt", []string{"add", "--null", "a.txt"}, "--null is only supported with --stdin"},
		{"a.txt", []string{"add", "--stdin", "--null", "--json"}, "--null cannot be combined with --json"},
		{"\n  \n", []string{"add", "--stdin"}, "no paths on standard input"},
		{"", []string{"add"}, "need at least one changed file path"},
		{"missing.txt\n", []string{"add", "--stdin"}, "not a changed file"},
		{"", []string{"add", "--stdin"}, "no paths on standard input"},
	}
	for _, c := range cases {
		code, _, errs := runMarkIn(t, r.dir, c.stdin, c.args...)
		if code != 2 || !strings.Contains(errs, c.want) {
			t.Fatalf("%v: code=%d stderr=%q want %q", c.args, code, errs, c.want)
		}
	}
	// nil stdin with --stdin reports the missing stream (exit 2).
	var out, errb bytes.Buffer
	c := &markCLI{stdout: &out, stderr: &errb, dir: r.dir}
	if code := c.run([]string{"add", "--stdin"}); code != 2 || !strings.Contains(errb.String(), "needs a standard input stream") {
		t.Fatalf("nil stdin: code=%d stderr=%q", code, errb.String())
	}
	// The database is untouched by all failed attempts.
	if code, out, _ := runMark(t, r.dir, "list", "--reviewed"); code != 0 || !strings.Contains(out, "no files") {
		t.Fatalf("failed stdin commands wrote marks: %q", out)
	}
}

func TestMarkStdinNullKeepsWhitespacePath(t *testing.T) {
	r := newMarkRepo(t)
	// NUL mode keeps the record verbatim (no TrimSpace): a leading-space
	// path is not a changed file and is rejected naming the verbatim path.
	code, _, errs := runMarkIn(t, r.dir, " a.txt\x00", "add", "--stdin", "--null")
	if code != 2 || !strings.Contains(errs, `" a.txt"`) {
		t.Fatalf("null verbatim path: code=%d stderr=%q", code, errs)
	}
	// Newline mode trims the same input and accepts it.
	code, out, _ := runMarkIn(t, r.dir, " a.txt \n", "add", "--stdin")
	if code != 0 || out != "a.txt reviewed\n" {
		t.Fatalf("newline trimmed path: code=%d out=%q", code, out)
	}
}

// panicReader fails the test if anything reads from it.
type panicReader struct{ t *testing.T }

func (r panicReader) Read([]byte) (int, error) {
	r.t.Helper()
	r.t.Fatalf("stdin was read before the repository check")
	return 0, nil
}

func TestMarkStdinDoesNotBlockBeforeRepoCheck(t *testing.T) {
	nonRepo := t.TempDir()
	var out, errb bytes.Buffer
	c := &markCLI{stdout: &out, stderr: &errb, stdin: panicReader{t: t}, dir: nonRepo}
	if code := c.run([]string{"add", "--stdin"}); code != 1 || !strings.Contains(errb.String(), "not inside a git work tree") {
		t.Fatalf("non-repo stdin: code=%d stderr=%q", code, errb.String())
	}
}

func TestMarkStdinRootRelativeFromSubdirAndStrayNewline(t *testing.T) {
	r := newMarkRepo(t)
	sub := filepath.Join(r.dir, "pkg")
	// git diff -z --name-only from a subdirectory emits repo-root-relative
	// paths: pkg/x_test.go must resolve to the changed file.
	code, out, errs := runMarkIn(t, sub, "pkg/x_test.go\x00", "add", "--stdin", "--null")
	if code != 0 || out != "pkg/x_test.go reviewed\x00" {
		t.Fatalf("root-relative stdin from subdir: code=%d out=%q stderr=%q", code, out, errs)
	}
	// A trailing newline after the final NUL record is ignored.
	code, out, errs = runMarkIn(t, r.dir, "a.txt\x00\n", "add", "--stdin", "--null")
	if code != 0 || out != "a.txt reviewed\x00" {
		t.Fatalf("trailing newline after NUL: code=%d out=%q stderr=%q", code, out, errs)
	}
	// Empty stdin with a positional path is still an error (nothing from stdin).
	code, _, errs = runMarkIn(t, r.dir, "\n", "add", "a.txt", "--stdin")
	if code != 2 || !strings.Contains(errs, "no paths on standard input") {
		t.Fatalf("empty stdin with positional: code=%d stderr=%q", code, errs)
	}
}

func TestMarkStdinOutputWriteFailure(t *testing.T) {
	r := newMarkRepo(t)
	var errb bytes.Buffer
	c := &markCLI{stdout: failWriter{}, stderr: &errb, stdin: strings.NewReader("a.txt\n"), dir: r.dir}
	if code := c.run([]string{"add", "--stdin"}); code != 1 || !strings.Contains(errb.String(), "write") && errb.Len() == 0 {
		t.Fatalf("write failure: code=%d stderr=%q", code, errb.String())
	}
}

type failWriter struct{}

func (failWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

// TestMarkStdinJSONLLines checks JSONL {"path"} rows (alone, mixed with plain
// paths, and piped from mark list --jsonl) plus error handling with line
// numbers.
func TestMarkStdinJSONLLines(t *testing.T) {
	r := newMarkRepo(t)
	// JSONL rows mark a.txt and b.txt; blank lines skipped.
	input := "{\"path\":\"a.txt\"}\n\n{\"path\":\"b.txt\"}\n"
	code, out, errs := runMarkIn(t, r.dir, input, "add", "--stdin")
	if code != 0 || out != "a.txt reviewed\nb.txt reviewed\n" {
		t.Fatalf("jsonl add: code=%d out=%q stderr=%q", code, out, errs)
	}
	if got := markListPaths(t, r.dir, "--reviewed"); strings.Join(got, ",") != "a.txt,b.txt" {
		t.Fatalf("reviewed = %v", got)
	}
	// A marked mark list --jsonl output piped straight back into remove
	// unmarks every row (other fields ignored).
	code, listing, errs := runMark(t, r.dir, "list", "--jsonl")
	if code != 0 {
		t.Fatalf("list --jsonl: code=%d stderr=%q", code, errs)
	}
	code, out, errs = runMarkIn(t, r.dir, listing, "remove", "--stdin")
	if code != 0 || !strings.Contains(out, "a.txt unreviewed") || !strings.Contains(out, "pkg/x_test.go unreviewed") {
		t.Fatalf("piped remove: code=%d out=%q stderr=%q", code, out, errs)
	}
	if got := markListPaths(t, r.dir, "--reviewed"); len(got) != 0 {
		t.Fatalf("still reviewed: %v", got)
	}
	// Mixed plain and JSONL lines; duplicates deduped.
	code, out, errs = runMarkIn(t, r.dir, "a.txt\n{\"path\":\"b.txt\"}\n{\"path\":\"a.txt\"}\n", "add", "--stdin")
	if code != 0 || out != "a.txt reviewed\nb.txt reviewed\n" {
		t.Fatalf("mixed add: code=%d out=%q stderr=%q", code, out, errs)
	}
	// JSONL rows with the full markFileJSON field set are accepted.
	full := `{"path":"pkg/x_test.go","status":"M","added":1,"deleted":0,"lowAttention":true,"reviewed":false}` + "\n"
	code, out, errs = runMarkIn(t, r.dir, full, "add", "--stdin")
	if code != 0 || out != "pkg/x_test.go reviewed\n" {
		t.Fatalf("full jsonl add: code=%d out=%q stderr=%q", code, out, errs)
	}
	// --dry-run works with JSONL input.
	code, out, _ = runMarkIn(t, r.dir, `{"path":"a.txt"}`, "remove", "--stdin", "--dry-run")
	if code != 0 || out != "a.txt would be unmarked\n" {
		t.Fatalf("jsonl dry-run: code=%d out=%q", code, out)
	}
	if got := markListPaths(t, r.dir, "--reviewed"); len(got) != 3 {
		t.Fatalf("dry-run changed marks: %v", got)
	}
	// Errors exit 2 naming the line and write nothing.
	for _, tc := range []struct{ input, want string }{
		{"{\"id\":\"a.txt\"}\n{\"path\":\"b.txt\"}", "line 1: invalid JSON"},
		{"{\"path\":\"a.txt\"}\n{\"path\":\"\"}", "line 2: path is required"},
		{"{\"path\":\"a.txt\"}\n{\"path\":\"b.txt\",\"path\":\"c.txt\"}", "line 2: invalid JSON: duplicate key"},
		{"{\"PATH\":\"a.txt\"}", "line 1: invalid JSON"},
		{"{\"path\":\"a.txt\"} trailing", "line 1: invalid JSON"},
	} {
		code, _, errs := runMarkIn(t, r.dir, tc.input, "remove", "--stdin")
		if code != 2 || !strings.Contains(errs, tc.want) {
			t.Fatalf("input %q: code=%d stderr=%q (want %q)", tc.input, code, errs, tc.want)
		}
	}
	if got := markListPaths(t, r.dir, "--reviewed"); len(got) != 3 {
		t.Fatalf("errors changed marks: %v", got)
	}
	// Ignored fields may hold any JSON type, and --stale/--scope jsonl rows
	// (extra stale/stored fields) pipe in too.
	for _, input := range []string{
		`{"path":"a.txt","added":"3"}` + "\n",
		`{"path":"a.txt","stale":true}` + "\n",
		`{"path":"a.txt","stored":true}` + "\n",
	} {
		if code, out, errs := runMarkIn(t, r.dir, input, "remove", "--stdin"); code != 0 || out != "a.txt unreviewed\n" {
			t.Fatalf("input %q: code=%d out=%q stderr=%q", input, code, out, errs)
		}
	}
	// --null mode does NOT parse JSONL: a NUL-separated JSON record is kept
	// verbatim as a path and fails the changed-file check instead of being
	// decoded to a.txt.
	code, _, errs = runMarkIn(t, r.dir, `{"path":"a.txt"}`+"\x00", "add", "--stdin", "--null")
	if code != 2 || !strings.Contains(errs, "not a changed file") {
		t.Fatalf("null json literal: code=%d stderr=%q", code, errs)
	}
	// Plain NUL-separated path still works.
	code, _, _ = runMarkIn(t, r.dir, "a.txt\x00", "add", "--stdin", "--null")
	if code != 0 {
		t.Fatalf("null add failed")
	}
	if got := markListPaths(t, r.dir, "--reviewed"); len(got) != 3 {
		t.Fatalf("reviewed after null add = %v", got)
	}
}
