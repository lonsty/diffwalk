package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// globPathRepo builds a cliRepo whose feature branch changes a.txt and three
// files under pkg/ and docs/, with one comment seeded on each changed file.
func globPathRepo(t *testing.T) cliRepo {
	t.Helper()
	r := newCLIRepo(t)
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = r.dir
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t",
			"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	// Base commit: the extra files exist so the feature branch can edit them.
	if err := os.MkdirAll(filepath.Join(r.dir, "pkg"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(r.dir, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, r.dir, "pkg/x_test.go", "package pkg\n")
	writeTestFile(t, r.dir, "pkg/x.go", "package pkg\n")
	writeTestFile(t, r.dir, "docs/guide.md", "guide\n")
	// Commit them on top of the feature branch so they are part of the head
	// and then change each line 2.
	git("add", "-A")
	git("commit", "-qm", "base files")
	writeTestFile(t, r.dir, "pkg/x_test.go", "package pkg\n// test\n")
	writeTestFile(t, r.dir, "pkg/x.go", "package pkg\n// code\n")
	writeTestFile(t, r.dir, "docs/guide.md", "guide\nmore\n")
	git("add", "-A")
	git("commit", "-qm", "change files")
	for _, path := range []string{"a.txt", "pkg/x_test.go", "pkg/x.go", "docs/guide.md"} {
		if code, out, errs := r.run(t, "", "add", "--path", path, "--new", "2", "--as", "Claude", "--message", "note "+path); code != 0 {
			t.Fatalf("add %s: code=%d out=%q errs=%q", path, code, out, errs)
		}
	}
	return r
}

// listPaths returns the distinct comment paths from comment list --json for
// the given extra flags, sorted.
func listPaths(t *testing.T, r cliRepo, args ...string) []string {
	t.Helper()
	code, out, errs := r.run(t, "", append([]string{"list", "--json"}, args...)...)
	if code != 0 {
		t.Fatalf("list %v: code=%d errs=%q", args, code, errs)
	}
	var res []struct {
		Path string `json:"path"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("json: %v\n%s", err, out)
	}
	seen := map[string]bool{}
	var paths []string
	for _, c := range res {
		if !seen[c.Path] {
			seen[c.Path] = true
			paths = append(paths, c.Path)
		}
	}
	sort.Strings(paths)
	return paths
}

// TestCommentPathGlobAndPrefix: comment --path keeps the plain directory
// prefix semantics and adds gitignore-style globs (* ? [ ], ** across
// segments), with several values forming a union.
func TestCommentPathGlobAndPrefix(t *testing.T) {
	r := globPathRepo(t)
	eq := func(got []string, want ...string) bool {
		if len(got) != len(want) {
			return false
		}
		for i := range got {
			if got[i] != want[i] {
				return false
			}
		}
		return true
	}
	// Plain prefix keeps the whole directory (prefix semantics).
	if got := listPaths(t, r, "--path", "pkg"); !eq(got, "pkg/x.go", "pkg/x_test.go") {
		t.Fatalf("prefix pkg = %v", got)
	}
	if got := listPaths(t, r, "--path", "pkg/"); !eq(got, "pkg/x.go", "pkg/x_test.go") {
		t.Fatalf("prefix pkg/ = %v", got)
	}
	// Glob **/*_test.go matches only the test file.
	if got := listPaths(t, r, "--path", "**/*_test.go"); !eq(got, "pkg/x_test.go") {
		t.Fatalf("glob **/*_test.go = %v", got)
	}
	// Within one segment * matches every .go file in pkg (x.go and
	// x_test.go), not the docs file.
	if got := listPaths(t, r, "--path", "pkg/*.go"); !eq(got, "pkg/x.go", "pkg/x_test.go") {
		t.Fatalf("glob pkg/*.go = %v", got)
	}
	// ? wildcard and leading ./ on a glob.
	if got := listPaths(t, r, "--path", "./docs/gu?de.md"); !eq(got, "docs/guide.md") {
		t.Fatalf("glob ./docs/gu?de.md = %v", got)
	}
	// Character class.
	if got := listPaths(t, r, "--path", "**/x[_.]*"); !eq(got, "pkg/x.go", "pkg/x_test.go") {
		t.Fatalf("class glob = %v", got)
	}
	// Union of a glob and a plain prefix.
	if got := listPaths(t, r, "--path", "**/*_test.go", "--path", "docs"); !eq(got, "docs/guide.md", "pkg/x_test.go") {
		t.Fatalf("union glob+prefix = %v", got)
	}
	// A comma inside a character class stays part of one glob pattern
	// (like mark/stats --path), not a comma-separated filter list.
	if got := listPaths(t, r, "--path", "pkg/x[_,]*"); !eq(got, "pkg/x_test.go") {
		t.Fatalf("comma class glob = %v", got)
	}
	// Comma-separated plain prefixes still split as before.
	if got := listPaths(t, r, "--path", "docs,pkg"); !eq(got, "docs/guide.md", "pkg/x.go", "pkg/x_test.go") {
		t.Fatalf("comma prefixes = %v", got)
	}
	// summary / export / review share the same matcher.
	code, out, errs := r.run(t, "", "summary", "--json", "--path", "**/*_test.go")
	if code != 0 || !strings.Contains(out, `"total": 1`) && !strings.Contains(out, `"total":1`) {
		t.Fatalf("summary glob: code=%d out=%q errs=%q", code, out, errs)
	}
	code, out, errs = r.run(t, "", "export", "--json", "--path", "pkg/x?go")
	if code != 0 || !strings.Contains(out, "pkg/x.go") || strings.Contains(out, "pkg/x_test.go") {
		t.Fatalf("export glob: code=%d out=%q errs=%q", code, out, errs)
	}
	// review keeps every changed file row but filters its comment counts to
	// the glob: docs/** has one open comment, the others none.
	code, out, errs = r.run(t, "", "review", "--json", "--path", "docs/**")
	if code != 0 || !strings.Contains(out, `"total": 1`) {
		t.Fatalf("review glob: code=%d out=%.200q errs=%q", code, out, errs)
	}
	var rv struct {
		Comments struct {
			Total int `json:"total"`
		} `json:"comments"`
		Files []struct {
			Path     string `json:"path"`
			Comments struct {
				Open int `json:"open"`
			} `json:"comments"`
		} `json:"files"`
	}
	if err := json.Unmarshal([]byte(out), &rv); err != nil || rv.Comments.Total != 1 {
		t.Fatalf("review glob json: %v total=%d", err, rv.Comments.Total)
	}
	for _, f := range rv.Files {
		wantOpen := 0
		if f.Path == "docs/guide.md" {
			wantOpen = 1
		}
		if f.Comments.Open != wantOpen {
			t.Fatalf("review glob file %s open=%d want %d", f.Path, f.Comments.Open, wantOpen)
		}
	}
	// delete/reopen --all --dry-run with a glob target only the matching
	// comments.
	code, out, errs = r.run(t, "", "delete", "--all", "--dry-run", "--json", "--path", "**/*_test.go", "--as", "Claude")
	if code != 0 || !strings.Contains(out, `"count": 1`) {
		t.Fatalf("delete --all glob dry-run: code=%d out=%q errs=%q", code, out, errs)
	}
	// Verify the single matched comment is the pkg/x_test.go one by resolving
	// nothing and listing ids.
	code, out, errs = r.run(t, "", "list", "--json", "--path", "**/*_test.go")
	var jsonl []struct {
		Path string `json:"path"`
	}
	if code != 0 || json.Unmarshal([]byte(out), &jsonl) != nil || len(jsonl) != 1 || jsonl[0].Path != "pkg/x_test.go" {
		t.Fatalf("list for delete glob: code=%d out=%q errs=%q", code, out, errs)
	}
}

// TestCommentPathLiteralBracket: a literal directory with brackets matches by
// prefix before any character-class interpretation.
func TestCommentPathLiteralBracket(t *testing.T) {
	r := newCLIRepo(t)
	if err := os.MkdirAll(filepath.Join(r.dir, "app", "[slug]"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, r.dir, "app/[slug]/page.tsx", "page\n")
	gitAdd := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = r.dir
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t",
			"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	gitAdd("add", "-A")
	gitAdd("commit", "-qm", "page")
	writeTestFile(t, r.dir, "app/[slug]/page.tsx", "page\nmore\n")
	gitAdd("add", "-A")
	gitAdd("commit", "-qm", "edit page")
	if code, out, errs := r.run(t, "", "add", "--path", "app/[slug]/page.tsx", "--new", "2", "--as", "Claude", "--message", "bracket"); code != 0 {
		t.Fatalf("add bracket file: code=%d out=%q errs=%q", code, out, errs)
	}
	if got := listPaths(t, r, "--path", "app/[slug]"); len(got) != 1 || got[0] != "app/[slug]/page.tsx" {
		t.Fatalf("literal bracket prefix = %v", got)
	}
	// An unclosed [ is a plain prefix, not an invalid glob.
	if err := os.MkdirAll(filepath.Join(r.dir, "app", "[x]"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, r.dir, "app/[x]/y.ts", "y\n")
	gitAdd("add", "-A")
	gitAdd("commit", "-qm", "x")
	writeTestFile(t, r.dir, "app/[x]/y.ts", "y\nz\n")
	gitAdd("add", "-A")
	gitAdd("commit", "-qm", "x2")
	if code, out, errs := r.run(t, "", "add", "--path", "app/[x]/y.ts", "--new", "2", "--as", "Claude", "--message", "x"); code != 0 {
		t.Fatalf("add [x] file: code=%d out=%q errs=%q", code, out, errs)
	}
	if got := listPaths(t, r, "--path", "app/[x]"); len(got) != 1 || got[0] != "app/[x]/y.ts" {
		t.Fatalf("unclosed bracket prefix = %v", got)
	}
}

// TestCommentPathGlobErrors: malformed glob --path values exit 2 across the
// path-filtering subcommands instead of silently matching nothing, while
// plain prefixes (including trailing slashes) stay valid.
func TestCommentPathGlobErrors(t *testing.T) {
	r := newCLIRepo(t)
	for _, sub := range []string{"list", "export", "summary", "review"} {
		// A glob with a trailing slash matches mark/stats --path validation
		// and exits 2 instead of silently matching nothing.
		code, _, errs := r.run(t, "", sub, "--path", "pkg/*.go/")
		if code != 2 || !strings.Contains(errs, "invalid --path pattern") {
			t.Fatalf("%s --path pkg/*.go/: code=%d errs=%q", sub, code, errs)
		}
		code, _, errs = r.run(t, "", sub, "--path", "pkg/**.go/")
		if code != 2 || !strings.Contains(errs, "invalid --path pattern") {
			t.Fatalf("%s --path trailing slash: code=%d errs=%q", sub, code, errs)
		}
	}
	for _, sub := range []string{"resolve", "reopen", "delete"} {
		code, _, errs := r.run(t, "", sub, "--all", "--as", "Claude", "--path", "pkg/*.go/")
		if code != 2 || !strings.Contains(errs, "invalid --path pattern") {
			t.Fatalf("%s --all --path trailing slash: code=%d errs=%q", sub, code, errs)
		}
	}
	if code, _, errs := r.run(t, "", "send", "--to", "nope", "--path", "pkg/*.go/"); code != 2 || !strings.Contains(errs, "invalid --path pattern") {
		t.Fatalf("send --path trailing slash: code=%d errs=%q", code, errs)
	}
	if code, _, errs := r.run(t, "", "list", "--path", "pkg/"); code != 0 {
		t.Fatalf("plain pkg/ should stay valid: code=%d errs=%q", code, errs)
	}
	// An unclosed [ stays a plain prefix (not a glob), so it is accepted.
	if code, _, errs := r.run(t, "", "list", "--path", "app/[slug"); code != 0 {
		t.Fatalf("unclosed bracket prefix: code=%d errs=%q", code, errs)
	}
}

// TestCommentPathGlobDocs: README documents glob --path for the comment CLI.
func TestCommentPathGlobDocs(t *testing.T) {
	readme, err := os.ReadFile(filepath.Join("..", "..", "README.md"))
	if err != nil {
		t.Fatalf("read README: %v", err)
	}
	if !strings.Contains(string(readme), "a gitignore-style glob with the same") {
		t.Fatal("README missing comment --path glob documentation")
	}
}
