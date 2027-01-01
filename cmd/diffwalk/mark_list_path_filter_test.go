package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestMarkListPathFilter: --path narrows the listed files, the reviewed/
// unreviewed/lowAttention counts, the --count output, sorting/paging and the
// JSONL rows, and combines with the state filters.
func TestMarkListPathFilter(t *testing.T) {
	r := newMarkRepo(t)
	// newMarkRepo: a.txt, b.txt, pkg/x_test.go (low-attention), no marks yet.
	if code, _, errs := runMark(t, r.dir, "add", "a.txt", "b.txt"); code != 0 {
		t.Fatalf("mark add: %s", errs)
	}
	// Only a.txt: one reviewed file.
	code, out, errs := runMark(t, r.dir, "list", "--path", "a.txt", "--json")
	if code != 0 {
		t.Fatalf("list --path: code=%d stderr=%q", code, errs)
	}
	var res markListResult
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("json: %v\n%s", err, out)
	}
	if res.Total != 1 || res.Reviewed != 1 || res.Unreviewed != 0 || len(res.Files) != 1 || res.Files[0].Path != "a.txt" {
		t.Fatalf("filtered list = %+v", res)
	}
	// Recursive glob keeps pkg/x_test.go (one unreviewed low-attention file).
	code, out, _ = runMark(t, r.dir, "list", "--path", "pkg/**", "--json")
	res = markListResult{}
	if err := json.Unmarshal([]byte(out), &res); err != nil || code != 0 || res.Total != 1 || res.Unreviewed != 1 || res.LowAttention != 1 || res.Files[0].Path != "pkg/x_test.go" {
		t.Fatalf("pkg glob = %+v code=%d err=%v", res, code, err)
	}
	// --count reports the filtered totals (pre-paging).
	code, out, _ = runMark(t, r.dir, "list", "--path", "a.txt", "--count", "--json")
	var cnt markCountResult
	if err := json.Unmarshal([]byte(out), &cnt); err != nil || code != 0 || cnt.Total != 1 || cnt.Reviewed != 1 || cnt.Unreviewed != 0 {
		t.Fatalf("filtered count = %+v code=%d err=%v", cnt, code, err)
	}
	code, out, _ = runMark(t, r.dir, "list", "--path", "*.txt", "--count")
	if code != 0 || strings.TrimSpace(out) != "2 files" {
		t.Fatalf("glob count text: code=%d out=%q", code, out)
	}
	// Union of patterns and intersection with --reviewed/--unreviewed.
	code, out, _ = runMark(t, r.dir, "list", "--path", "a.txt", "--path", "pkg/*", "--jsonl")
	lines := nonEmptyLines(out)
	if code != 0 || len(lines) != 2 || !strings.Contains(lines[0], `"path":"a.txt"`) || !strings.Contains(lines[1], `"path":"pkg/x_test.go"`) {
		t.Fatalf("union jsonl = %q code=%d", out, code)
	}
	code, out, _ = runMark(t, r.dir, "list", "--path", "*.txt", "--unreviewed", "--json")
	res = markListResult{}
	if err := json.Unmarshal([]byte(out), &res); err != nil || code != 0 || res.Total != 0 || len(res.Files) != 0 {
		t.Fatalf("intersection unreviewed = %+v code=%d err=%v", res, code, err)
	}
	// Sorting and paging act on the filtered rows.
	code, out, _ = runMark(t, r.dir, "list", "--path", "*.txt", "--sort", "path", "--reverse", "--limit", "1", "--json")
	res = markListResult{}
	if err := json.Unmarshal([]byte(out), &res); err != nil || code != 0 || res.Total != 2 || len(res.Files) != 1 || res.Files[0].Path != "b.txt" {
		t.Fatalf("sorted paged = %+v code=%d err=%v", res, code, err)
	}
	// No match: text says no files, JSON has zero counts and an empty array.
	code, out, _ = runMark(t, r.dir, "list", "--path", "nope/**")
	if code != 0 || strings.TrimSpace(out) != "no files" {
		t.Fatalf("no match text: code=%d out=%q", code, out)
	}
	code, out, _ = runMark(t, r.dir, "list", "--path", "nope/**", "--json")
	res = markListResult{}
	if err := json.Unmarshal([]byte(out), &res); err != nil || code != 0 || res.Total != 0 || res.Files == nil || len(res.Files) != 0 {
		t.Fatalf("no match json = %+v code=%d err=%v", res, code, err)
	}
	// Comma stays part of the glob (character class), not a split.
	code, out, _ = runMark(t, r.dir, "list", "--path", "[a,b].txt", "--count")
	if code != 0 || strings.TrimSpace(out) != "2 files" {
		t.Fatalf("charset glob: code=%d out=%q", code, out)
	}
}

// TestMarkListPathFilterErrors: invalid globs, missing values and the
// --stale/--scope mutexes exit 2; help wins over a missing --path value.
func TestMarkListPathFilterErrors(t *testing.T) {
	r := newMarkRepo(t)
	for _, args := range [][]string{
		{"list", "--path"},
		{"list", "--path", "["},
		{"list", "--path=dir/["},
		{"list", "--path", "sub/**", "--stale"},
		{"list", "--path", "sub/**", "--scope", "master...feature/x"},
	} {
		code, out, errs := runMark(t, r.dir, args...)
		if code != 2 || out != "" || errs == "" {
			t.Fatalf("%v: code=%d out=%q errs=%q", args, code, out, errs)
		}
	}
	code, out, errs := runMark(t, r.dir, "list", "--path", "--help")
	if code != 0 || !strings.Contains(out, "diffwalk mark list") || errs != "" {
		t.Fatalf("help priority: code=%d out=%.80q errs=%q", code, out, errs)
	}
	if code, _, errs := runMark(t, r.dir, "list", "--path", "--json"); code != 2 || !strings.Contains(errs, "needs a value") {
		t.Fatalf("--path --json: code=%d errs=%q", code, errs)
	}
}

// TestMarkListPathFilterDocsAndCompletion: completion, usage and README
// document mark list --path.
func TestMarkListPathFilterDocsAndCompletion(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish"} {
		_, out, _ := runCompletion(t, shell)
		found := false
		for _, ln := range strings.Split(out, "\n") {
			if (strings.Contains(ln, `"mark:list"`) || strings.Contains(ln, "mark:list") || (strings.Contains(ln, "mark") && strings.Contains(ln, "list") && strings.Contains(ln, "reviewed"))) && strings.Contains(ln, "--path") {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("%s mark:list completion missing --path", shell)
		}
	}
	r := newMarkRepo(t)
	if _, out, _ := runMark(t, r.dir, "list", "--help"); !strings.Contains(out, "--path PATTERN") {
		t.Fatal("mark usage missing --path PATTERN")
	}
	readme, err := os.ReadFile(filepath.Join("..", "..", "README.md"))
	if err != nil {
		t.Fatalf("read README: %v", err)
	}
	// The mark list prose documents the --path glob semantics.
	if !strings.Contains(string(readme), "`--path PATTERN` (repeatable, the same gitignore-style glob as") {
		t.Fatalf("README missing mark list --path paragraph")
	}
}

// TestMarkGlobNormalization: leading "./" is stripped from the pattern (like
// the path), trailing/duplicate slashes and empty patterns are rejected.
func TestMarkGlobNormalization(t *testing.T) {
	r := newMarkRepo(t)
	code, out, _ := runMark(t, r.dir, "list", "--path", "./a.txt", "--count")
	if code != 0 || strings.TrimSpace(out) != "1 files" {
		t.Fatalf("dot-slash pattern: code=%d out=%q", code, out)
	}
	for _, pat := range []string{"/", "pkg/", "a//b", "./"} {
		if code, _, errs := runMark(t, r.dir, "list", "--path", pat); code != 2 || !strings.Contains(errs, "invalid pattern") {
			t.Fatalf("pattern %q: code=%d errs=%q", pat, code, errs)
		}
	}
}
