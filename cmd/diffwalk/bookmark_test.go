package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/store"
)

type bookmarkRepo struct {
	dir  string
	home string
}

// newBookmarkRepo builds a repo with master and feature/x changing a.txt
// (lines 2 and 4) and b.txt (line 1), so both new- and old-side anchors exist.
func newBookmarkRepo(t *testing.T) bookmarkRepo {
	t.Helper()
	home := t.TempDir()
	t.Setenv("DIFFWALK_HOME", home)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("DIFFWALK_BASE", "")
	t.Setenv("DIFFWALK_COMPARE", "")
	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t",
			"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	write := func(name, body string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	run("init", "-q", "-b", "master")
	write("a.txt", "one\ntwo\nthree\nfour\n")
	write("b.txt", "beta\n")
	run("add", "-A")
	run("commit", "-qm", "base")
	run("checkout", "-qb", "feature/x")
	write("a.txt", "one\nTWO\nthree\nFOUR\n")
	write("b.txt", "beta changed\n")
	run("add", "-A")
	run("commit", "-qm", "feature")
	return bookmarkRepo{dir: dir, home: home}
}

func runBookmark(t *testing.T, dir string, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	c := &bookmarkCLI{stdout: &out, stderr: &errb, dir: dir}
	code := c.run(args)
	return code, out.String(), errb.String()
}

// bookmarkScope returns the derived scope key for r.
func bookmarkScope(t *testing.T, r bookmarkRepo) string {
	t.Helper()
	t.Setenv("DIFFWALK_HOME", r.home)
	repo, err := discoverIn(r.dir)
	if err != nil {
		t.Fatal(err)
	}
	spec, err := deriveScope(repo, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	return spec.key
}

func TestBookmarkListEmptyDoesNotCreateDB(t *testing.T) {
	r := newBookmarkRepo(t)
	code, out, errs := runBookmark(t, r.dir, "list")
	if code != 0 || out != "no bookmarks\n" || errs != "" {
		t.Fatalf("empty list: code=%d out=%q err=%q", code, out, errs)
	}
	if _, err := os.Stat(filepath.Join(r.home, "diffwalk.db")); err == nil {
		t.Fatal("list created the database")
	}
	code, out, errs = runBookmark(t, r.dir, "list", "--json")
	if code != 0 {
		t.Fatalf("empty list json: code=%d err=%q", code, errs)
	}
	var res bookmarkListResult
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("list json invalid: %v\n%s", err, out)
	}
	if res.Scope == "" || res.Base == "" || res.Head == "" || res.Compare != "two-dot" || len(res.Bookmarks) != 0 || res.Stored {
		t.Fatalf("empty list json = %+v", res)
	}
	if _, err := os.Stat(filepath.Join(r.home, "diffwalk.db")); err == nil {
		t.Fatal("list --json created the database")
	}
}

func TestBookmarkAddRemoveIdempotentAndDryRun(t *testing.T) {
	r := newBookmarkRepo(t)
	t.Setenv("DIFFWALK_HOME", r.home)
	code, out, errs := runBookmark(t, r.dir, "add", "a.txt:2", "--json")
	if code != 0 {
		t.Fatalf("add: code=%d err=%q", code, errs)
	}
	var res bookmarkSetResult
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("add json invalid: %v\n%s", err, out)
	}
	if res.Action != "bookmarked" || res.Path != "a.txt" || res.New != 2 || res.Old != 0 || res.AnchorKey != "n:2" || !res.Changed || res.Scope == "" {
		t.Fatalf("add json = %+v", res)
	}
	code, out, _ = runBookmark(t, r.dir, "add", "a.txt:2", "--json")
	if code != 0 {
		t.Fatalf("re-add code=%d", code)
	}
	res = bookmarkSetResult{}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatal(err)
	}
	if res.Changed || res.Action != "bookmarked" {
		t.Fatalf("idempotent add = %+v", res)
	}
	code, out, errs = runBookmark(t, r.dir, "add", "a.txt:2")
	if code != 0 || out != "already bookmarked a.txt:2\n" {
		t.Fatalf("idempotent add text: code=%d out=%q err=%q", code, out, errs)
	}
	// Add an old-side bookmark through --path/--old.
	code, out, errs = runBookmark(t, r.dir, "add", "--path", "b.txt", "--old", "1")
	if code != 0 || out != "bookmarked b.txt:1\n" {
		t.Fatalf("add old: code=%d out=%q err=%q", code, out, errs)
	}
	// Dry-run removal reports the change without deleting.
	code, out, errs = runBookmark(t, r.dir, "remove", "a.txt:2", "--dry-run", "--json")
	if code != 0 {
		t.Fatalf("remove dry-run: code=%d err=%q", code, errs)
	}
	res = bookmarkSetResult{}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("remove dry-run json invalid: %v\n%s", err, out)
	}
	if res.Action != "unbookmarked" || !res.Changed || !res.DryRun || res.AnchorKey != "n:2" {
		t.Fatalf("remove dry-run json = %+v", res)
	}
	code, out, _ = runBookmark(t, r.dir, "list")
	if code != 0 || !strings.Contains(out, "a.txt:2  new 2") || !strings.Contains(out, "b.txt:1  old 1") {
		t.Fatalf("list after dry-run = %q", out)
	}
	// Removing a missing bookmark is a no-op that says so in both forms.
	code, out, errs = runBookmark(t, r.dir, "remove", "a.txt:4", "--dry-run")
	if code != 0 || out != "already unbookmarked a.txt:4\n" {
		t.Fatalf("dry-run no-op: code=%d out=%q err=%q", code, out, errs)
	}
	// Real removal, then removing it again.
	code, out, errs = runBookmark(t, r.dir, "remove", "--path", "a.txt", "--new", "2")
	if code != 0 || out != "unbookmarked a.txt:2\n" {
		t.Fatalf("remove: code=%d out=%q err=%q", code, out, errs)
	}
	code, out, errs = runBookmark(t, r.dir, "remove", "a.txt:2")
	if code != 0 || out != "already unbookmarked a.txt:2\n" {
		t.Fatalf("remove missing: code=%d out=%q err=%q", code, out, errs)
	}
	code, out, _ = runBookmark(t, r.dir, "list")
	if code != 0 || strings.Contains(out, "a.txt") || !strings.Contains(out, "b.txt:1  old 1") {
		t.Fatalf("list after remove = %q", out)
	}
}

func TestBookmarkListSortFilterJSONL(t *testing.T) {
	r := newBookmarkRepo(t)
	t.Setenv("DIFFWALK_HOME", r.home)
	for _, tok := range []string{"a.txt:4", "b.txt:1", "a.txt:2"} {
		if code, _, errs := runBookmark(t, r.dir, "add", tok); code != 0 {
			t.Fatalf("add %s: code=%d err=%q", tok, code, errs)
		}
	}
	code, out, errs := runBookmark(t, r.dir, "list", "--json")
	if code != 0 {
		t.Fatalf("list json: code=%d err=%q", code, errs)
	}
	var res bookmarkListResult
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("list json invalid: %v\n%s", err, out)
	}
	if len(res.Bookmarks) != 3 || res.Bookmarks[0].Path != "a.txt" || res.Bookmarks[0].Line != 2 ||
		res.Bookmarks[1].Path != "a.txt" || res.Bookmarks[1].Line != 4 || res.Bookmarks[2].Path != "b.txt" {
		t.Fatalf("default order = %+v", res.Bookmarks)
	}
	if res.Scope == "" || res.Base == "" || res.Head == "" || res.Compare != "two-dot" {
		t.Fatalf("list json header = %+v", res)
	}
	// --sort line interleaves paths; --reverse flips.
	code, out, _ = runBookmark(t, r.dir, "list", "--sort", "line")
	if code != 0 {
		t.Fatalf("sort line code=%d", code)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 3 || !strings.HasPrefix(lines[0], "b.txt:1") || !strings.HasPrefix(lines[1], "a.txt:2") || !strings.HasPrefix(lines[2], "a.txt:4") {
		t.Fatalf("sort line out = %q", out)
	}
	code, out, _ = runBookmark(t, r.dir, "list", "--sort", "line", "--reverse")
	if code != 0 {
		t.Fatalf("reverse code=%d", code)
	}
	lines = strings.Split(strings.TrimSpace(out), "\n")
	if !strings.HasPrefix(lines[0], "a.txt:4") || !strings.HasPrefix(lines[2], "b.txt:1") {
		t.Fatalf("reverse out = %q", out)
	}
	// --path keeps matching entries; --jsonl prints one object per line.
	code, out, _ = runBookmark(t, r.dir, "list", "--path", "a.txt", "--jsonl")
	if code != 0 {
		t.Fatalf("jsonl code=%d", code)
	}
	jl := strings.Split(strings.TrimSpace(out), "\n")
	if len(jl) != 2 {
		t.Fatalf("jsonl lines = %d: %q", len(jl), out)
	}
	for _, ln := range jl {
		var e bookmarkEntryJSON
		if err := json.Unmarshal([]byte(ln), &e); err != nil || e.Path != "a.txt" || e.AnchorKey == "" {
			t.Fatalf("jsonl row = %q err=%v", ln, err)
		}
	}
	// No match prints no bookmarks.
	code, out, _ = runBookmark(t, r.dir, "list", "--path", "*.go")
	if code != 0 || out != "no bookmarks\n" {
		t.Fatalf("no match: code=%d out=%q", code, out)
	}
}

func TestBookmarkListExplicitScope(t *testing.T) {
	r := newBookmarkRepo(t)
	scope := bookmarkScope(t, r)
	if code, _, errs := runBookmark(t, r.dir, "add", "a.txt:2"); code != 0 {
		t.Fatalf("add: code=%d err=%q", code, errs)
	}
	code, out, errs := runBookmark(t, r.dir, "list", "--scope", scope, "--json")
	if code != 0 {
		t.Fatalf("list --scope: code=%d err=%q", code, errs)
	}
	var res bookmarkListResult
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("list --scope json invalid: %v\n%s", err, out)
	}
	if !res.Stored || res.Scope != scope || res.Base != "" || res.Head != "" || res.Compare != "" || len(res.Bookmarks) != 1 || res.Bookmarks[0].AnchorKey != "n:2" {
		t.Fatalf("list --scope json = %+v", res)
	}
	// Unknown scope lists nothing and does not create a database on a fresh home.
	r2 := newBookmarkRepo(t)
	code, out, _ = runBookmark(t, r2.dir, "list", "--scope", "3dot:nope...x", "--json")
	if code != 0 {
		t.Fatalf("unknown scope: code=%d out=%q", code, out)
	}
	if _, err := os.Stat(filepath.Join(r2.home, "diffwalk.db")); err == nil {
		t.Fatal("list --scope created the database")
	}
}

func TestBookmarkClearOutputsAndDryRun(t *testing.T) {
	r := newBookmarkRepo(t)
	t.Setenv("DIFFWALK_HOME", r.home)
	// clear on an empty store never creates the database.
	code, out, errs := runBookmark(t, r.dir, "clear", "--json")
	if code != 0 {
		t.Fatalf("empty clear: code=%d err=%q", code, errs)
	}
	var cres bookmarkClearResult
	if err := json.Unmarshal([]byte(out), &cres); err != nil || cres.Action != "cleared" || cres.Count != 0 || len(cres.Paths) != 0 || cres.Scope == "" {
		t.Fatalf("empty clear json = %+v err=%v", cres, err)
	}
	if _, err := os.Stat(filepath.Join(r.home, "diffwalk.db")); err == nil {
		t.Fatal("empty clear created the database")
	}
	for _, args := range [][]string{{"add", "b.txt:1"}, {"add", "--path", "b.txt", "--old", "1"}, {"add", "a.txt:2"}} {
		if code, _, errs := runBookmark(t, r.dir, args...); code != 0 {
			t.Fatalf("%v: code=%d err=%q", args, code, errs)
		}
	}
	// Dry-run previews in path/line/anchor order and leaves bookmarks intact.
	code, out, errs = runBookmark(t, r.dir, "clear", "--dry-run")
	if code != 0 {
		t.Fatalf("clear dry-run: code=%d err=%q", code, errs)
	}
	wantRows := []string{"a.txt:2  new 2  would be cleared", "b.txt:1  new 1  would be cleared", "b.txt:1  old 1  would be cleared"}
	gotRows := strings.Split(strings.TrimSpace(out), "\n")
	if len(gotRows) != len(wantRows) {
		t.Fatalf("clear dry-run rows = %q", gotRows)
	}
	for i := range wantRows {
		if gotRows[i] != wantRows[i] {
			t.Fatalf("clear dry-run rows = %q, want %q", gotRows, wantRows)
		}
	}
	if code, out, _ = runBookmark(t, r.dir, "list"); code != 0 || !strings.Contains(out, "a.txt:2") || !strings.Contains(out, "b.txt:1") {
		t.Fatalf("dry-run removed bookmarks: %q", out)
	}
	// Real clear reports the sorted paths and count, then empties the scope.
	code, out, errs = runBookmark(t, r.dir, "clear", "--json")
	if code != 0 {
		t.Fatalf("clear: code=%d err=%q", code, errs)
	}
	cres = bookmarkClearResult{}
	if err := json.Unmarshal([]byte(out), &cres); err != nil {
		t.Fatalf("clear json invalid: %v\n%s", err, out)
	}
	if cres.Action != "cleared" || cres.Count != 3 || cres.DryRun ||
		strings.Join(cres.Paths, ",") != "a.txt:2,b.txt:1,b.txt:1" || cres.Paths[0] != "a.txt:2" {
		t.Fatalf("clear json = %+v", cres)
	}
	code, out, _ = runBookmark(t, r.dir, "list")
	if code != 0 || out != "no bookmarks\n" {
		t.Fatalf("list after clear = %q", out)
	}
	// Real text clear.
	if code, _, _ := runBookmark(t, r.dir, "add", "a.txt:2"); code != 0 {
		t.Fatalf("re-add code=%d", code)
	}
	code, out, errs = runBookmark(t, r.dir, "clear")
	if code != 0 || out != "a.txt:2  new 2  cleared\n" {
		t.Fatalf("text clear: code=%d out=%q err=%q", code, out, errs)
	}
	code, out, _ = runBookmark(t, r.dir, "clear")
	if code != 0 || out != "no bookmarks\n" {
		t.Fatalf("second text clear: code=%d out=%q", code, out)
	}
}

func TestBookmarkArgumentsAndExitCodes(t *testing.T) {
	r := newBookmarkRepo(t)
	t.Setenv("DIFFWALK_HOME", r.home)
	cases := []struct {
		args []string
		code int
		want string
	}{
		{[]string{"help"}, 0, "usage:"},
		{[]string{"list", "--help"}, 0, "usage:"},
		{[]string{"add", "-h"}, 0, "usage:"},
		{[]string{"bogus"}, 2, ""},
		{[]string{"list", "--sort", "bogus"}, 2, "unknown sort"},
		{[]string{"list", "extra"}, 2, "unexpected argument"},
		{[]string{"list", "--json", "--jsonl"}, 2, "--jsonl cannot be combined"},
		{[]string{"list", "--path", "["}, 2, ""},
		{[]string{"add", "--scope", "k", "a.txt:2"}, 2, "--scope is only supported by list"},
		{[]string{"remove", "--scope", "k", "a.txt:2"}, 2, "--scope is only supported by list"},
		{[]string{"clear", "--scope", "k"}, 2, "--scope is only supported by list"},
		{[]string{"list", "--scope", "k", "--base", "master"}, 2, "--base cannot be combined with --scope"},
		{[]string{"list", "--scope", "k", "--head", "x"}, 2, "--head cannot be combined with --scope"},
		{[]string{"list", "--scope", "k", "--compare", "three-dot"}, 2, "--compare cannot be combined with --scope"},
		{[]string{"add", "a.txt"}, 2, "PATH:LINE"},
		{[]string{"add", "a.txt:0"}, 2, "positive integer"},
		{[]string{"add", "--path", "a.txt"}, 2, "exactly one of --new N or --old M"},
		{[]string{"add", "--path", "a.txt", "--new", "2", "--old", "2"}, 2, "exactly one of --new N or --old M"},
		{[]string{"add", "a.txt:2", "--path", "a.txt", "--new", "2"}, 2, "cannot be combined with a PATH:LINE"},
		{[]string{"add"}, 2, "need one PATH:LINE"},
	}
	for _, tc := range cases {
		code, out, errs := runBookmark(t, r.dir, tc.args...)
		if code != tc.code {
			t.Errorf("%v: code=%d want %d (out=%q err=%q)", tc.args, code, tc.code, out, errs)
			continue
		}
		combined := out + errs
		if tc.want != "" && !strings.Contains(combined, tc.want) {
			t.Errorf("%v: output missing %q: out=%q err=%q", tc.args, tc.want, out, errs)
		}
	}
	// Anchors must exist in the derived change set/diff.
	if code, _, errs := runBookmark(t, r.dir, "add", "other.txt:1"); code != 1 || !strings.Contains(errs, "is not in the change set") {
		t.Fatalf("unchanged path: code=%d err=%q", code, errs)
	}
	if code, _, errs := runBookmark(t, r.dir, "add", "a.txt:99"); code != 1 || !strings.Contains(errs, "new:99 is not in this file's diff") {
		t.Fatalf("bad new line: code=%d err=%q", code, errs)
	}
	if code, _, errs := runBookmark(t, r.dir, "add", "--path", "a.txt", "--old", "99"); code != 1 || !strings.Contains(errs, "old:99 is not in this file's diff") {
		t.Fatalf("bad old line: code=%d err=%q", code, errs)
	}
	if code, _, errs := runBookmark(t, r.dir, "remove", "other.txt:1"); code != 1 || !strings.Contains(errs, "is not in the change set") {
		t.Fatalf("remove unchanged path: code=%d err=%q", code, errs)
	}
	// Outside a git repository: exit 1.
	if code, _, errs := runBookmark(t, t.TempDir(), "list"); code != 1 || errs == "" {
		t.Fatalf("outside repo: code=%d err=%q", code, errs)
	}
	// Relative path from a subdirectory resolves to the repo-relative path.
	sub := filepath.Join(r.dir, "sub")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if code, _, errs := runBookmark(t, sub, "add", "../a.txt:2"); code != 0 {
		t.Fatalf("subdir add: code=%d err=%q", code, errs)
	}
	code, out, _ := runBookmark(t, r.dir, "list")
	if code != 0 || !strings.Contains(out, "a.txt:2  new 2") {
		t.Fatalf("subdir path not normalized: %q", out)
	}
}

func TestBookmarkClearKeepsOtherScopes(t *testing.T) {
	r := newBookmarkRepo(t)
	scope := bookmarkScope(t, r)
	if code, _, errs := runBookmark(t, r.dir, "add", "a.txt:2"); code != 0 {
		t.Fatalf("add: code=%d err=%q", code, errs)
	}
	t.Setenv("DIFFWALK_HOME", r.home)
	repo, err := discoverIn(r.dir)
	if err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.SetBookmark("other...scope", "two-dot", "mr", "b", "a.txt", "n:2", true); err != nil {
		t.Fatal(err)
	}
	db.Close()
	if code, _, errs := runBookmark(t, r.dir, "clear"); code != 0 {
		t.Fatalf("clear: code=%d err=%q", code, errs)
	}
	if code, out, _ := runBookmark(t, r.dir, "list"); code != 0 || out != "no bookmarks\n" {
		t.Fatalf("current scope not cleared: %q", out)
	}
	code, out, _ := runBookmark(t, r.dir, "list", "--scope", "other...scope", "--json")
	if code != 0 {
		t.Fatalf("list other scope: code=%d out=%q", code, out)
	}
	var res bookmarkListResult
	if err := json.Unmarshal([]byte(out), &res); err != nil || len(res.Bookmarks) != 1 || res.Scope != "other...scope" {
		t.Fatalf("other scope cleared: %+v err=%v", res, err)
	}
	// The current scope's own key is unaffected by clearing another scope.
	code, out, _ = runBookmark(t, r.dir, "list", "--scope", scope, "--json")
	if code != 0 {
		t.Fatalf("list current scope: code=%d out=%q", code, out)
	}
}
