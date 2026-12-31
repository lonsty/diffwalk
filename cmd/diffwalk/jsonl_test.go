package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeRepoFile(dir, name, body string) error {
	return os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644)
}

func TestMarkListJSONL(t *testing.T) {
	r := newMarkRepo(t)
	if code, _, errs := runMark(t, r.dir, "add", "a.txt"); code != 0 {
		t.Fatalf("mark add: %s", errs)
	}
	code, out, errs := runMark(t, r.dir, "list", "--jsonl")
	if code != 0 {
		t.Fatalf("list --jsonl: code=%d errs=%q", code, errs)
	}
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("lines = %d: %q", len(lines), out)
	}
	var first markFileJSON
	if err := json.Unmarshal([]byte(lines[0]), &first); err != nil {
		t.Fatalf("line 0 json: %v (%q)", err, lines[0])
	}
	if first.Path != "a.txt" || !first.Reviewed {
		t.Fatalf("first row = %+v", first)
	}
	// Compact single-line objects: no indentation and no trailing whitespace.
	for i, ln := range lines {
		if strings.HasPrefix(ln, " ") || strings.HasPrefix(ln, "{ ") {
			t.Fatalf("line %d not compact: %q", i, ln)
		}
		if strings.HasSuffix(ln, " ") {
			t.Fatalf("line %d has trailing whitespace: %q", i, ln)
		}
	}
	// --jsonl follows the same sort order as --json's files array.
	code, jout, _ := runMark(t, r.dir, "list", "--json", "--sort", "path")
	if code != 0 {
		t.Fatalf("list --json failed")
	}
	var res markListResult
	if err := json.Unmarshal([]byte(jout), &res); err != nil {
		t.Fatalf("json: %v", err)
	}
	code, lout, _ := runMark(t, r.dir, "list", "--jsonl", "--sort", "path")
	if code != 0 {
		t.Fatalf("list --jsonl --sort failed")
	}
	llines := strings.Split(strings.TrimRight(lout, "\n"), "\n")
	if len(llines) != len(res.Files) {
		t.Fatalf("jsonl lines = %d, json files = %d", len(llines), len(res.Files))
	}
	for i, f := range res.Files {
		var got markFileJSON
		if err := json.Unmarshal([]byte(llines[i]), &got); err != nil || got != f {
			t.Fatalf("line %d = %+v, want %+v (err %v)", i, got, f, err)
		}
	}
	// Conflicting filters are still rejected before any output.
	code, out, errs = runMark(t, r.dir, "list", "--jsonl", "--unreviewed", "--reviewed")
	if code != 2 || !strings.Contains(errs, "mutually exclusive") {
		t.Fatalf("conflicting filters: code=%d errs=%q", code, errs)
	}
	// --low-attention keeps the test file, so it is not empty; --reviewed
	// before any mark on a second repo is. Mark only a.txt then filter by a
	// path with no rows via --reviewed --low-attention (no low file is
	// reviewed): still prints rows. Use a repo where the low file is not in
	// the change set instead: --reviewed on the fresh repo prints nothing.
	fresh := newMarkRepo(t)
	code, out, errs = runMark(t, fresh.dir, "list", "--jsonl", "--reviewed")
	if code != 0 || out != "" {
		t.Fatalf("empty filter: code=%d out=%q errs=%q", code, out, errs)
	}
	code, out, errs = runMark(t, fresh.dir, "list", "--jsonl", "--low-attention")
	if code != 0 || !strings.Contains(out, "pkg/x_test.go") {
		t.Fatalf("low-attention filter: code=%d out=%q errs=%q", code, out, errs)
	}
	// --jsonl with --json is a usage error.
	code, _, errs = runMark(t, r.dir, "list", "--json", "--jsonl")
	if code != 2 || !strings.Contains(errs, "--jsonl cannot be combined with --json") {
		t.Fatalf("mutex: code=%d errs=%q", code, errs)
	}
}

func TestMarkListJSONLStaleAndScope(t *testing.T) {
	r := newMarkRepo(t)
	if code, _, errs := runMark(t, r.dir, "add", "--all"); code != 0 {
		t.Fatalf("mark add --all: %s", errs)
	}
	// Nothing stale yet: jsonl prints nothing.
	code, out, errs := runMark(t, r.dir, "list", "--stale", "--jsonl")
	if code != 0 || out != "" {
		t.Fatalf("stale jsonl (none): code=%d out=%q errs=%q", code, out, errs)
	}
	// Mark something stale by dropping the mark from the stored scope via a
	// second scope? Simpler: change the file content so its fingerprint no
	// longer matches, then list --stale --jsonl should emit a stale line.
	if err := writeRepoFile(r.dir, "a.txt", "one\nCHANGED\n"); err != nil {
		t.Fatal(err)
	}
	code, out, errs = runMark(t, r.dir, "list", "--stale", "--jsonl")
	if code != 0 {
		t.Fatalf("stale jsonl: code=%d errs=%q", code, errs)
	}
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != 1 {
		t.Fatalf("stale lines = %d: %q", len(lines), out)
	}
	var line markPathLineJSON
	if err := json.Unmarshal([]byte(lines[0]), &line); err != nil {
		t.Fatalf("stale json: %v", err)
	}
	if line.Path != "a.txt" || !line.Stale || line.Stored {
		t.Fatalf("stale line = %+v", line)
	}
	// --scope --jsonl emits one stored line per path. Use the real current
	// scope key from mark list --json so the stored set is non-empty.
	code, sout, errs := runMark(t, r.dir, "list", "--json")
	if code != 0 {
		t.Fatalf("list --json: code=%d errs=%q", code, errs)
	}
	var listRes markListResult
	if err := json.Unmarshal([]byte(sout), &listRes); err != nil {
		t.Fatalf("list json: %v", err)
	}
	code, out, errs = runMark(t, r.dir, "list", "--scope", listRes.Scope, "--jsonl")
	if code != 0 {
		t.Fatalf("scope jsonl: code=%d errs=%q", code, errs)
	}
	slines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(slines) != 3 {
		t.Fatalf("scope jsonl lines = %d, want 3 (a, b, pkg/x_test.go): %q", len(slines), out)
	}
	for _, ln := range slines {
		var got markPathLineJSON
		if err := json.Unmarshal([]byte(ln), &got); err != nil || !got.Stored || got.Stale {
			t.Fatalf("scope line = %+v (%v)", got, err)
		}
	}
	// An unknown scope has no stored paths: jsonl prints nothing.
	code, out, errs = runMark(t, r.dir, "list", "--scope", "nonexistent-key", "--jsonl")
	if code != 0 || out != "" {
		t.Fatalf("unknown scope jsonl: code=%d out=%q errs=%q", code, out, errs)
	}
	code, _, errs = runMark(t, r.dir, "list", "--stale", "--jsonl", "--json")
	if code != 2 || !strings.Contains(errs, "--jsonl cannot be combined with --json") {
		t.Fatalf("stale mutex: code=%d errs=%q", code, errs)
	}
}

func TestReviewJSONLHeaderFileCheck(t *testing.T) {
	r := newReviewRepo(t)
	r.seedComment(t, "root note")
	if code, _, errs := runMark(t, r.dir, "add", "a.txt"); code != 0 {
		t.Fatalf("mark add: %s", errs)
	}
	code, out, errs := r.run(t, "", "review", "--jsonl")
	if code != 0 {
		t.Fatalf("review --jsonl: code=%d stderr=%q", code, errs)
	}
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	// header + 3 changed files (a.txt, b.txt, pkg/x_test.go)
	if len(lines) != 4 {
		t.Fatalf("lines = %d: %q", len(lines), out)
	}
	var header reviewHeaderLineJSON
	if err := json.Unmarshal([]byte(lines[0]), &header); err != nil {
		t.Fatalf("header json: %v", err)
	}
	if header.Type != "header" || header.Marks.Files != 3 || header.Comments.Total != 1 {
		t.Fatalf("header = %+v", header)
	}
	// Compare the file lines with --json's files array.
	_, jout, _ := r.run(t, "", "review", "--json")
	var res reviewResult
	if err := json.Unmarshal([]byte(jout), &res); err != nil {
		t.Fatalf("json: %v", err)
	}
	if len(res.Files) != 3 {
		t.Fatalf("json files = %d", len(res.Files))
	}
	for i, want := range res.Files {
		var got reviewFileLineJSON
		if err := json.Unmarshal([]byte(lines[i+1]), &got); err != nil {
			t.Fatalf("file line %d: %v", i, err)
		}
		if got.Type != "file" || got.reviewFileJSON != want {
			t.Fatalf("file line %d = %+v, want %+v", i, got, want)
		}
	}
	// --check appends a trailing check line and keeps the exit code.
	code, out, errs = r.run(t, "", "review", "--jsonl", "--check")
	if code != 1 {
		t.Fatalf("pending --check exit = %d, want 1 (stderr %q)", code, errs)
	}
	lines = strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != 5 {
		t.Fatalf("check lines = %d: %q", len(lines), out)
	}
	var chk reviewCheckLineJSON
	if err := json.Unmarshal([]byte(lines[4]), &chk); err != nil {
		t.Fatalf("check line json: %v", err)
	}
	if chk.Type != "check" || chk.OK || chk.Unreviewed != 2 || chk.Open != 1 {
		t.Fatalf("check line = %+v", chk)
	}
	// Mutex with --json and --markdown.
	for _, args := range [][]string{{"review", "--jsonl", "--json"}, {"review", "--jsonl", "--markdown"}} {
		code, _, errs = r.run(t, "", args...)
		if code != 2 || !strings.Contains(errs, "--jsonl cannot be combined") {
			t.Fatalf("%v: code=%d errs=%q", args, code, errs)
		}
	}
}
