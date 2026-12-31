package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIgnoreCheckRepoLayer(t *testing.T) {
	dir := ignoreRepo(t, map[string]string{
		"go.sum": "x\n", "notes.md": "md\n", "internal/a.go": "package a\n",
	})
	// The repository-local .diffwalkignore is layered on top of the defaults:
	// it can negate a built-in rule and add new ones.
	if err := os.WriteFile(filepath.Join(dir, ".diffwalkignore"), []byte("!go.sum\n*.md\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	code, out, errs := runIgnore(t, dir, "check", "go.sum", "notes.md", "internal/a.go")
	if code != 0 {
		t.Fatalf("check: code=%d stderr=%q\n%s", code, errs, out)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 3 {
		t.Fatalf("lines = %q", out)
	}
	if !strings.Contains(lines[0], "go.sum  not low-attention  line 1: !go.sum") {
		t.Fatalf("go.sum line = %q (local negation must win)", lines[0])
	}
	if !strings.Contains(lines[1], "notes.md  low-attention  line 2: *.md") {
		t.Fatalf("notes.md line = %q", lines[1])
	}
	if !strings.Contains(lines[2], "internal/a.go  normal") {
		t.Fatalf("a.go line = %q", lines[2])
	}
	// JSON source reports the deciding rules' layer.
	code, out, errs = runIgnore(t, dir, "check", "--json", "go.sum", "notes.md")
	if code != 0 {
		t.Fatalf("check json: code=%d stderr=%q", code, errs)
	}
	var items []ignoreCheckItem
	if err := json.Unmarshal([]byte(out), &items); err != nil {
		t.Fatalf("json: %v", err)
	}
	if len(items) != 2 || items[0].Source != "repo" || items[0].Line != 1 || items[1].Source != "repo" || !items[1].LowAttention {
		t.Fatalf("json items = %+v", items)
	}
	// A rule leaving go.sum unmatched after negation reports source repo.
}

func TestIgnoreCheckRepoLayerUnreadable(t *testing.T) {
	dir := ignoreRepo(t, map[string]string{"go.sum": "x\n"})
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	// A directory at .diffwalkignore is reported, not treated as absent.
	if err := os.Mkdir(filepath.Join(dir, ".diffwalkignore"), 0o755); err != nil {
		t.Fatal(err)
	}
	if code, _, errs := runIgnore(t, dir, "check", "go.sum"); code != 2 || !strings.Contains(errs, "directory") {
		t.Fatalf("dir repo ignore: code=%d stderr=%q", code, errs)
	}
	if code, _, errs := runIgnore(t, dir, "rules"); code != 1 || !strings.Contains(errs, "directory") {
		t.Fatalf("dir repo rules: code=%d stderr=%q", code, errs)
	}
	if err := os.Remove(filepath.Join(dir, ".diffwalkignore")); err != nil {
		t.Fatal(err)
	}
	if os.Geteuid() != 0 {
		if err := os.WriteFile(filepath.Join(dir, ".diffwalkignore"), []byte("!go.sum\n"), 0o000); err != nil {
			t.Fatal(err)
		}
		if code, out, errs := runIgnore(t, dir, "check", "--json", "go.sum"); code != 2 || out != "" || errs == "" {
			t.Fatalf("unreadable repo ignore: code=%d out=%q errs=%q", code, out, errs)
		}
		os.Chmod(filepath.Join(dir, ".diffwalkignore"), 0o644)
	}
}

func TestIgnoreRulesPathReportRepoFile(t *testing.T) {
	dir := ignoreRepo(t, map[string]string{"go.sum": "x\n", "notes.md": "md\n"})
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	// No local file yet: repo fields are present but empty/false, base rules
	// are still listed.
	code, out, errs := runIgnore(t, dir, "rules", "--json")
	if code != 0 {
		t.Fatalf("rules json: code=%d stderr=%q", code, errs)
	}
	var rr ignoreRulesResult
	if err := json.Unmarshal([]byte(out), &rr); err != nil {
		t.Fatalf("rules json: %v", err)
	}
	if rr.RepoPath != filepath.Join(dir, ".diffwalkignore") || rr.RepoExists == nil || *rr.RepoExists || len(rr.RepoRules) != 0 {
		t.Fatalf("rules without local = %+v", rr)
	}
	if code, out, _ := runIgnore(t, dir, "rules"); code != 0 || !strings.Contains(out, "repo: "+filepath.Join(dir, ".diffwalkignore")) || !strings.Contains(out, "repo exists: no") {
		t.Fatalf("rules text without local: code=%d out=%q", code, out)
	}
	if err := os.WriteFile(filepath.Join(dir, ".diffwalkignore"), []byte("*.md\n!notes.md\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errs = runIgnore(t, dir, "rules", "--json")
	if code != 0 {
		t.Fatalf("rules json with local: code=%d stderr=%q", code, errs)
	}
	rr = ignoreRulesResult{}
	if err := json.Unmarshal([]byte(out), &rr); err != nil {
		t.Fatalf("rules json: %v", err)
	}
	if rr.RepoExists == nil || !*rr.RepoExists || len(rr.RepoRules) != 2 || rr.RepoRules[0].Pattern != "*.md" || rr.RepoRules[0].Source != "repo" {
		t.Fatalf("rules with local = %+v", rr)
	}
	// The combined rules list contains the local rules after the base ones.
	last := rr.Rules[len(rr.Rules)-1]
	if last.Pattern != "!notes.md" || last.Source != "repo" {
		t.Fatalf("last combined rule = %+v", last)
	}
	code, out, _ = runIgnore(t, dir, "rules")
	if code != 0 || !strings.Contains(out, "repo exists: yes") || !strings.Contains(out, "1: *.md  [repo]") {
		t.Fatalf("rules text with local: code=%d out=%q", code, out)
	}
	code, out, _ = runIgnore(t, dir, "path", "--json")
	var pr ignorePathResult
	if err := json.Unmarshal([]byte(out), &pr); err != nil || code != 0 || pr.RepoPath == "" || pr.RepoExists == nil || !*pr.RepoExists {
		t.Fatalf("path json = %+v (%v)", pr, err)
	}
	if code, out, _ := runIgnore(t, dir, "path"); code != 0 || !strings.Contains(out, "repo exists: yes") {
		t.Fatalf("path text: code=%d out=%q", code, out)
	}
	// Outside a repository the output keeps the original shape (no repo lines
	// and no repo JSON fields).
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if code, out, _ := runIgnore(t, t.TempDir(), "path"); code != 0 || strings.Contains(out, "repo:") {
		t.Fatalf("path outside repo: code=%d out=%q", code, out)
	}
	if code, out, _ := runIgnore(t, t.TempDir(), "path", "--json"); code != 0 || strings.Contains(out, "repo") {
		t.Fatalf("path json outside repo: code=%d out=%q", code, out)
	}
	// Inside a repository without the local file, repoExists is still emitted
	// as false (not omitted) alongside repoPath.
	noLocal := ignoreRepo(t, map[string]string{"a.txt": "x\n"})
	code, out, _ = runIgnore(t, noLocal, "rules", "--json")
	var raw map[string]any
	if err := json.Unmarshal([]byte(out), &raw); err != nil || code != 0 {
		t.Fatalf("rules json without local: %v %q", err, out)
	}
	if v, ok := raw["repoExists"]; !ok || v != false {
		t.Fatalf("repoExists should be present false without local file: %s", out)
	}
	if _, ok := raw["repoRules"]; ok {
		t.Fatalf("repoRules should be omitted without local file: %s", out)
	}
}

// A .diffwalkignore directory must not be reported as an existing file in
// --debug-diff --json; the load error is still reported.
func TestDebugDiffRepoIgnoreDir(t *testing.T) {
	dir := newDebugRepo(t)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("DIFFWALK_HOME", t.TempDir())
	if err := os.Mkdir(filepath.Join(dir, ".diffwalkignore"), 0o755); err != nil {
		t.Fatal(err)
	}
	code, out, _ := runDebugIn(dir, "--json")
	if code != 0 {
		t.Fatalf("debug diff: code=%d", code)
	}
	var rep debugReport
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatalf("json: %v", err)
	}
	if rep.Ignore.RepoExists {
		t.Fatalf("a directory must not count as an existing repo ignore file: %+v", rep.Ignore)
	}
	if rep.Ignore.Error == "" {
		t.Fatalf("directory repo ignore should surface an error: %+v", rep.Ignore)
	}
}

func TestRepoIgnoreAppliesToMarkStatsDebugAndDoctor(t *testing.T) {
	r := newMarkRepo(t)
	// The mark fixture changes pkg/x_test.go (a default low-attention file).
	// A repo-local file that negates *_test.go makes it attention.
	if err := os.WriteFile(filepath.Join(r.dir, ".diffwalkignore"), []byte("!*_test.go\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errs := runMark(t, r.dir, "list", "--json")
	if code != 0 {
		t.Fatalf("mark list: code=%d errs=%q", code, errs)
	}
	var res markListResult
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("mark json: %v", err)
	}
	for _, f := range res.Files {
		if f.Path == "pkg/x_test.go" && f.LowAttention {
			t.Fatalf("repo negation should make pkg/x_test.go attention: %+v", f)
		}
	}
	// stats uses the same effective rules: the split must be 3 attention / 0 low.
	code, sout, errs := runStats(t, r.dir, "--json")
	if code != 0 {
		t.Fatalf("stats: code=%d errs=%q", code, errs)
	}
	var sres statsResult
	if err := json.Unmarshal([]byte(sout), &sres); err != nil {
		t.Fatalf("stats json: %v", err)
	}
	if sres.Files.LowAttention != 0 || sres.Attention.Files != sres.Files.Total || sres.Files.Total == 0 {
		t.Fatalf("stats split = %+v", sres)
	}
	// debug-diff reports the local file and applies it.
	code, dout, derrs := runDebugIn(r.dir, "--json")
	if code != 0 {
		t.Fatalf("debug: code=%d stderr=%q", code, derrs)
	}
	var rep debugReport
	if err := json.Unmarshal([]byte(dout), &rep); err != nil {
		t.Fatalf("debug json: %v", err)
	}
	if !rep.Ignore.RepoExists || rep.Ignore.RepoPath != filepath.Join(r.dir, ".diffwalkignore") {
		t.Fatalf("debug ignore = %+v", rep.Ignore)
	}
	code, dtext, _ := runDebugIn(r.dir)
	if code != 0 || !strings.Contains(dtext, "ignore repo: "+filepath.Join(r.dir, ".diffwalkignore")) || !strings.Contains(dtext, "files     : 4 (0 low-attention)") {
		t.Fatalf("debug text: code=%d out=%q", code, dtext)
	}
	// doctor: a readable local file is reported ok; a directory is fail.
	code, cout, cerrs := runDoctor(t, r.dir)
	if code != 0 {
		t.Fatalf("doctor: code=%d stderr=%q\n%s", code, cerrs, cout)
	}
	if !strings.Contains(cout, "repo: "+filepath.Join(r.dir, ".diffwalkignore")) {
		t.Fatalf("doctor should list the repo ignore file:\n%s", cout)
	}
	if err := os.Remove(filepath.Join(r.dir, ".diffwalkignore")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(r.dir, ".diffwalkignore"), 0o755); err != nil {
		t.Fatal(err)
	}
	code, cout, _ = runDoctor(t, r.dir)
	if code != 1 || !strings.Contains(cout, "ignore") || !strings.Contains(cout, "fail") {
		t.Fatalf("doctor with dir repo ignore: code=%d\n%s", code, cout)
	}
}
