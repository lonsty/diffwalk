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
