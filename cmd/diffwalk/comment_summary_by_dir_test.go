package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/comment"
	"github.com/lonsty/diffwalk/internal/store"
)

// summaryByDirRepo builds a repo whose changed files live in several
// directories: root a.txt (2 open), pkg/a.go (1 open + 1 resolved),
// pkg/sub/b.go (2 resolved), tools/c.go (1 outdated via stale blob).
func summaryByDirRepo(t *testing.T) cliRepo {
	t.Helper()
	r := newCLIRepo(t)
	runGit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = r.dir
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	write := func(name, body string) {
		full := filepath.Join(r.dir, name)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	runGit("checkout", "-q", "master")
	write("pkg/a.go", "package pkg\n// a\n")
	write("pkg/sub/b.go", "package sub\n// b\n")
	write("tools/c.go", "package tools\n// c\n")
	runGit("add", "-A")
	runGit("commit", "-qm", "more base")
	runGit("checkout", "-q", "feature/x")
	write("pkg/a.go", "package pkg\n// A\n")
	write("pkg/sub/b.go", "package sub\n// B\n")
	write("tools/c.go", "package tools\n// C\n")
	runGit("add", "-A")
	runGit("commit", "-qm", "more feature")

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
	ann := store.Actor{Name: "ann", Source: comment.SourceHuman}
	claude := store.Actor{Name: "Claude", Source: comment.SourceClaude}
	mk := func(path string, line int, quote string, resolved bool, stale bool, body string) {
		t.Helper()
		blob := repo.Fingerprint("", path)
		if stale {
			blob = "stale-blob"
		}
		c, err := db.CreateComment(store.NewComment{
			Scope: spec.key, Mode: "two-dot", Kind: spec.kind, Base: spec.base,
			Path: path, New: line, Quote: quote, Blob: blob, Body: body,
		}, ann)
		if err != nil {
			t.Fatal(err)
		}
		if resolved {
			if _, err := db.SetResolved(c.ID, true, claude); err != nil {
				t.Fatal(err)
			}
		}
	}
	mk("a.txt", 2, "TWO", false, false, "a1")
	mk("a.txt", 1, "one", false, false, "a2")
	mk("pkg/a.go", 2, "// A", false, false, "pa1")
	mk("pkg/a.go", 1, "package pkg", true, false, "pa2")
	mk("pkg/sub/b.go", 2, "// B", true, false, "psb1")
	mk("pkg/sub/b.go", 1, "package sub", true, false, "psb2")
	mk("tools/c.go", 2, "// C", false, true, "tc1")
	return r
}

func summaryDirOrder(t *testing.T, out string) []string {
	t.Helper()
	var res cliSummary
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("summary json: %v\n%s", err, out)
	}
	if res.Dirs == nil {
		t.Fatalf("dirs missing: %+v", res)
	}
	dirs := make([]string, len(*res.Dirs))
	for i, d := range *res.Dirs {
		dirs[i] = d.Dir
	}
	return dirs
}

func TestCommentSummaryByDir(t *testing.T) {
	r := summaryByDirRepo(t)
	// Baseline (no --by-dir): 4 paths, 7 comments total.
	code, out, errs := r.run(t, "", "summary", "--json")
	if code != 0 {
		t.Fatalf("summary: code=%d errs=%q", code, errs)
	}
	var base cliSummary
	if err := json.Unmarshal([]byte(out), &base); err != nil {
		t.Fatalf("json: %v", err)
	}
	if base.ByDir || base.Dirs != nil || base.Depth != 0 || len(base.Paths) != 4 || base.Counts.Total != 7 {
		t.Fatalf("baseline = %+v", base)
	}

	// depth 1: "." (a.txt 2 open), pkg (3 files? pkg+a.go and sub/b.go -> 4
	// comments: pa 2 + psb 2), tools (1 outdated).
	code, out, errs = r.run(t, "", "summary", "--by-dir", "--json")
	if code != 0 {
		t.Fatalf("by-dir: code=%d errs=%q", code, errs)
	}
	var res cliSummary
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("json: %v\n%s", err, out)
	}
	if !res.ByDir || res.Depth != 1 || len(res.Paths) != 0 || res.Dirs == nil || len(*res.Dirs) != 3 || res.Counts.Total != 7 {
		t.Fatalf("by-dir = %+v", res)
	}
	byDir := map[string]cliDirCounts{}
	for _, d := range *res.Dirs {
		byDir[d.Dir] = d
	}
	if byDir["."].Total != 2 || byDir["."].Open != 2 ||
		byDir["pkg"].Total != 4 || byDir["pkg"].Open != 1 || byDir["pkg"].Resolved != 3 ||
		byDir["tools"].Total != 1 || byDir["tools"].Outdated != 1 {
		t.Fatalf("by-dir groups = %+v", byDir)
	}
	// Default order is dir ascending: ".", "pkg", "tools".
	if got := strings.Join(summaryDirOrder(t, out), ","); got != ".,pkg,tools" {
		t.Fatalf("default dir order = %s", got)
	}
	// paths is an explicit empty array in JSON.
	var raw map[string]any
	if err := json.Unmarshal([]byte(out), &raw); err != nil {
		t.Fatal(err)
	}
	if arr, ok := raw["paths"].([]any); !ok || len(arr) != 0 {
		t.Fatalf("paths not empty array: %#v", raw["paths"])
	}

	// depth 2: pkg splits into "pkg" (a.go: 2) and "pkg/sub" (b.go: 2).
	code, out, errs = r.run(t, "", "summary", "--by-dir", "--depth", "2", "--json")
	if code != 0 {
		t.Fatalf("depth 2: code=%d errs=%q", code, errs)
	}
	if got := strings.Join(summaryDirOrder(t, out), ","); got != ".,pkg,pkg/sub,tools" {
		t.Fatalf("depth 2 dirs = %s", got)
	}
	var res2 cliSummary
	if err := json.Unmarshal([]byte(out), &res2); err != nil || res2.Depth != 2 {
		t.Fatalf("depth 2 res = %+v (%v)", res2, err)
	}
	// depth larger than any path keeps parent directories.
	code, out, _ = r.run(t, "", "summary", "--by-dir", "--depth", "9", "--json")
	if code != 0 {
		t.Fatalf("depth 9 failed")
	}
	if got := strings.Join(summaryDirOrder(t, out), ","); got != ".,pkg,pkg/sub,tools" {
		t.Fatalf("depth 9 dirs = %s", got)
	}

	// Sort by total desc: pkg (4), ".", tools (2? no: "." 2 vs tools 1) -> pkg, ., tools; reverse flips.
	code, out, _ = r.run(t, "", "summary", "--by-dir", "--sort", "total", "--json")
	if code != 0 {
		t.Fatalf("sort total failed")
	}
	if got := strings.Join(summaryDirOrder(t, out), ","); got != "pkg,.,tools" {
		t.Fatalf("sort total = %s", got)
	}
	code, out, _ = r.run(t, "", "summary", "--by-dir", "--sort", "total", "--reverse", "--json")
	if code != 0 {
		t.Fatalf("sort total reverse failed")
	}
	if got := strings.Join(summaryDirOrder(t, out), ","); got != "tools,.,pkg" {
		t.Fatalf("sort total reverse = %s", got)
	}

	// Text output: header total plus one directory line per group.
	code, text, errs := r.run(t, "", "summary", "--by-dir", "--sort", "total")
	if code != 0 {
		t.Fatalf("text: code=%d errs=%q", code, errs)
	}
	lines := strings.Split(strings.TrimSpace(text), "\n")
	if len(lines) != 5 || !strings.Contains(lines[1], "total: 7") || !strings.HasPrefix(lines[2], "pkg  total 4") || !strings.HasPrefix(lines[4], "tools  total 1") {
		t.Fatalf("text output:\n%s", text)
	}
	if strings.Contains(text, "a.txt") || strings.Contains(text, "pkg/a.go") {
		t.Fatalf("text by-dir still lists file paths:\n%s", text)
	}

	// JSONL: one dir object per line in sorted order.
	code, jsonl, errs := r.run(t, "", "summary", "--by-dir", "--sort", "total", "--jsonl")
	if code != 0 {
		t.Fatalf("jsonl: code=%d errs=%q", code, errs)
	}
	var jsonlDirs []string
	for _, ln := range strings.Split(strings.TrimSpace(jsonl), "\n") {
		var dc cliDirCounts
		if err := json.Unmarshal([]byte(ln), &dc); err != nil {
			t.Fatalf("jsonl: %v", err)
		}
		jsonlDirs = append(jsonlDirs, dc.Dir)
	}
	if strings.Join(jsonlDirs, ",") != "pkg,.,tools" {
		t.Fatalf("jsonl dirs = %v", jsonlDirs)
	}

	// Filters apply before aggregation: --status resolved leaves pkg 3
	// resolved only.
	code, out, errs = r.run(t, "", "summary", "--by-dir", "--status", "resolved", "--json")
	if code != 0 {
		t.Fatalf("filtered: code=%d errs=%q", code, errs)
	}
	var filt cliSummary
	if err := json.Unmarshal([]byte(out), &filt); err != nil {
		t.Fatalf("filtered json: %v", err)
	}
	if filt.Dirs == nil || len(*filt.Dirs) != 1 || (*filt.Dirs)[0].Dir != "pkg" || (*filt.Dirs)[0].Resolved != 3 || filt.Counts.Total != 3 {
		t.Fatalf("filtered = %+v", filt)
	}
	// --path filter narrows before group: pkg/sub only -> pkg group 2.
	code, out, _ = r.run(t, "", "summary", "--by-dir", "--path", "pkg/sub", "--json")
	if code != 0 {
		t.Fatalf("path filter failed")
	}
	if got := strings.Join(summaryDirOrder(t, out), ","); got != "pkg" {
		t.Fatalf("path filtered dirs = %s", got)
	}
}

func TestCommentSummaryByDirErrors(t *testing.T) {
	r := summaryByDirRepo(t)
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"--depth", "2"}, "--depth only applies with --by-dir"},
		{[]string{"--depth", "0"}, "--depth only applies with --by-dir"},
		{[]string{"--by-dir", "--depth", "0"}, "--depth needs a positive integer"},
		{[]string{"--by-dir", "--depth", "x"}, "--depth needs a positive integer"},
		{[]string{"--by-dir", "--sort", "updated"}, "--sort updated only applies without --by-dir"},
		{[]string{"--by-dir", "--sort", "bogus"}, "unknown --sort"},
	}
	for _, tc := range cases {
		code, _, errs := r.run(t, "", append([]string{"summary"}, tc.args...)...)
		if code != 2 || !strings.Contains(errs, tc.want) {
			t.Fatalf("summary %v: code=%d stderr=%q (want %q)", tc.args, code, errs, tc.want)
		}
	}
	// Empty result with --by-dir: text prints the header only (no dir lines),
	// JSON has empty dirs and paths arrays.
	code, out, _ := r.run(t, "", "summary", "--by-dir", "--path", "nope", "--json")
	if code != 0 || !strings.Contains(out, `"dirs"`) || !strings.Contains(out, `"paths": []`) {
		t.Fatalf("empty by-dir json: code=%d out=%q", code, out)
	}
	code, out, _ = r.run(t, "", "summary", "--by-dir", "--path", "nope", "--jsonl")
	if code != 0 || strings.TrimSpace(out) != "" {
		t.Fatalf("empty by-dir jsonl: code=%d out=%q", code, out)
	}
	// Completion offers --by-dir/--depth and treats summary --depth as a
	// value option in zsh/fish.
	for _, shell := range []string{"bash", "zsh", "fish"} {
		code, out, errs := runCompletion(t, shell)
		if code != 0 || errs != "" {
			t.Fatalf("%s completion: code=%d stderr=%q", shell, code, errs)
		}
		if !strings.Contains(out, "--by-dir") || !strings.Contains(out, "--depth") {
			t.Fatalf("%s completion missing --by-dir/--depth", shell)
		}
	}
	_, zsh, _ := runCompletion(t, "zsh")
	if !strings.Contains(zsh, `"${cmd}" == "comment" && "${sub}" == "summary"`) || !strings.Contains(zsh, "--depth|--scope|--base|--head|--compare") {
		t.Fatalf("zsh comment summary value guard missing")
	}
	_, fish, _ := runCompletion(t, "fish")
	if !strings.Contains(fish, "comment; and __fish_seen_subcommand_from summary; and not __fish_seen_subcommand_from --depth") {
		t.Fatalf("fish comment summary value guard missing")
	}
	// Default (no --by-dir) output is unchanged: no byDir/dirs/depth keys.
	code, out, _ = r.run(t, "", "summary", "--json")
	if code != 0 || strings.Contains(out, "byDir") || strings.Contains(out, "dirs") || strings.Contains(out, "depth") {
		t.Fatalf("default json changed: %q", out)
	}
}
