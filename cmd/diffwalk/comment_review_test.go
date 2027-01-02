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

// newReviewRepo builds a repo on feature/x changing a.txt and b.txt (plus a
// low-attention test file), with DIFFWALK_HOME pointing to an empty dir.
func newReviewRepo(t *testing.T) cliRepo {
	t.Helper()
	home := t.TempDir()
	cfg := t.TempDir()
	t.Setenv("DIFFWALK_HOME", home)
	t.Setenv("XDG_CONFIG_HOME", cfg)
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
		full := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	run("init", "-q", "-b", "master")
	write("a.txt", "one\ntwo\n")
	write("b.txt", "beta\n")
	write("pkg/x_test.go", "package pkg\n")
	run("add", "-A")
	run("commit", "-qm", "base")
	run("checkout", "-qb", "feature/x")
	write("a.txt", "one\nTWO\n")
	write("b.txt", "beta changed\n")
	write("pkg/x_test.go", "package pkg\n// changed\n")
	run("add", "-A")
	run("commit", "-qm", "feature")
	return cliRepo{dir: dir, home: home}
}

func TestCommentReviewPanelTextAndJSON(t *testing.T) {
	r := newReviewRepo(t)
	// Seed one open comment on a.txt and mark a.txt reviewed.
	id := r.seedComment(t, "root note")
	if code, out, errs := runMark(t, r.dir, "add", "a.txt"); code != 0 {
		t.Fatalf("mark add: code=%d out=%q errs=%q", code, out, errs)
	}
	code, out, errs := r.run(t, "", "review")
	if code != 0 {
		t.Fatalf("review: code=%d stderr=%q", code, errs)
	}
	for _, want := range []string{
		"scope   : master...feature/x (mr)",
		"base    : master",
		"head    : working tree",
		"compare : two-dot",
		"comments: 1 (open 1, resolved 0, outdated 0)",
		"marks   : 3 files · 1 reviewed · 2 unreviewed · 1 low",
		"bookmarks: 0 (0 files, 0 stale)",
		"reviewed  M  a.txt  comments: 1 open, 0 resolved, 0 outdated  bookmarks: 0",
		"unreviewed  M  b.txt  comments: 0 open, 0 resolved, 0 outdated  bookmarks: 0",
		"unreviewed  M  pkg/x_test.go  comments: 0 open, 0 resolved, 0 outdated  bookmarks: 0  low",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("review text missing %q:\n%s", want, out)
		}
	}
	_ = id
	// JSON shape and counts.
	code, out, errs = r.run(t, "", "review", "--json")
	if code != 0 {
		t.Fatalf("review json: code=%d stderr=%q", code, errs)
	}
	var res reviewResult
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("review json invalid: %v\n%s", err, out)
	}
	if res.Comments.Total != 1 || res.Comments.Open != 1 || res.Comments.Resolved != 0 || res.Comments.Outdated != 0 {
		t.Fatalf("comments = %+v", res.Comments)
	}
	if res.Marks.Files != 3 || res.Marks.Reviewed != 1 || res.Marks.Unreviewed != 2 || res.Marks.LowAttention != 1 {
		t.Fatalf("marks = %+v", res.Marks)
	}
	if len(res.Files) != 3 || res.Files[0].Path != "a.txt" || res.Files[1].Path != "b.txt" || res.Files[2].Path != "pkg/x_test.go" {
		t.Fatalf("files order = %+v", res.Files)
	}
	if !res.Files[0].Reviewed || res.Files[0].Comments.Open != 1 || !res.Files[2].LowAttention {
		t.Fatalf("a.txt / x_test.go = %+v / %+v", res.Files[0], res.Files[2])
	}
}

func TestCommentReviewFiltersOnlyComments(t *testing.T) {
	r := newReviewRepo(t)
	// One thread on a.txt with a reply, and one resolved thread on b.txt.
	idA := r.seedComment(t, "open thread")
	idB := r.seedCommentAt(t, "b.txt", 1, "resolved thread")
	if code, _, errs := r.run(t, "", "reply", idA, "--as", "Claude", "--message", "a reply"); code != 0 {
		t.Fatalf("reply: code=%d stderr=%q", code, errs)
	}
	if code, _, errs := r.run(t, "", "resolve", idB, "--as", "Claude"); code != 0 {
		t.Fatalf("resolve: code=%d stderr=%q", code, errs)
	}
	// --status open keeps only open comments; files stay, marks unchanged.
	// a.txt has the open root + reply (both counted), b.txt contributes none.
	code, out, errs := r.run(t, "", "review", "--status", "open", "--json")
	if code != 0 {
		t.Fatalf("review --status open: code=%d stderr=%q", code, errs)
	}
	var res reviewResult
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("json: %v\n%s", err, out)
	}
	if res.Comments.Total != 1 || res.Comments.Open != 1 || res.Comments.Resolved != 0 || res.Comments.Outdated != 0 {
		t.Fatalf("--status open comments = %+v", res.Comments)
	}
	if len(res.Files) != 3 || res.Files[1].Path != "b.txt" || res.Files[1].Comments.Open != 0 || res.Files[1].Comments.Resolved != 0 {
		t.Fatalf("b.txt should stay with zero counts: %+v", res.Files)
	}
	if res.Files[0].Comments.Open != 1 {
		t.Fatalf("a.txt open = %+v", res.Files[0].Comments)
	}
	// --path narrows comment counts only: only a.txt's open thread.
	code, out, _ = r.run(t, "", "review", "--path", "a.txt", "--json")
	if code != 0 {
		t.Fatalf("review --path failed")
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("json: %v", err)
	}
	if res.Comments.Total != 1 || len(res.Files) != 3 || res.Files[1].Comments.Open != 0 {
		t.Fatalf("--path: comments=%+v files=%d", res.Comments, len(res.Files))
	}
	// Mark a.txt reviewed after the filters: marks counts unaffected.
	if code, _, _ := runMark(t, r.dir, "add", "a.txt"); code != 0 {
		t.Fatal("mark add failed")
	}
	// --text narrows to the thread containing "open thread".
	code, out, _ = r.run(t, "", "review", "--text", "open thread", "--json")
	if code != 0 {
		t.Fatalf("review --text failed")
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("json: %v", err)
	}
	if res.Comments.Total != 1 || res.Files[0].Comments.Open != 1 || res.Marks.Reviewed != 1 || res.Marks.Unreviewed != 2 {
		t.Fatalf("--text: comments=%+v marks=%+v", res.Comments, res.Marks)
	}
	// Fingerprint invalidation: editing a.txt makes its mark stale.
	if err := os.WriteFile(filepath.Join(r.dir, "a.txt"), []byte("one\nTWO\nagain\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, _ = r.run(t, "", "review", "--json")
	if code != 0 {
		t.Fatalf("review after edit failed")
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("json: %v", err)
	}
	if res.Marks.Reviewed != 0 || res.Marks.Unreviewed != 3 || res.Files[0].Reviewed {
		t.Fatalf("after edit marks=%+v a.txt=%+v", res.Marks, res.Files[0])
	}
}

func TestCommentReviewReadOnlyAndErrors(t *testing.T) {
	r := newReviewRepo(t)
	dbPath := filepath.Join(r.home, "diffwalk.db")
	// Database missing: review succeeds with zero counts and creates nothing.
	code, out, errs := r.run(t, "", "review")
	if code != 0 {
		t.Fatalf("review without db: code=%d stderr=%q", code, errs)
	}
	if !strings.Contains(out, "comments: 0 (open 0, resolved 0, outdated 0)") || !strings.Contains(out, "marks   : 3 files · 0 reviewed · 3 unreviewed · 1 low") {
		t.Fatalf("review without db text:\n%s", out)
	}
	code, out, errs = r.run(t, "", "review", "--json")
	if code != 0 {
		t.Fatalf("review --json without db: code=%d stderr=%q", code, errs)
	}
	var res reviewResult
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("json: %v\n%s", err, out)
	}
	if res.Comments.Total != 0 || res.Marks.Files != 3 {
		t.Fatalf("review without db = %+v", res)
	}
	if entries, _ := os.ReadDir(r.home); len(entries) != 0 {
		t.Fatalf("review created files in DIFFWALK_HOME: %v", entries)
	}
	if _, err := os.Stat(dbPath); !os.IsNotExist(err) {
		t.Fatalf("review created the database: %v", err)
	}
	// Usage errors exit 2.
	for _, args := range [][]string{
		{"review", "--scope", "x"},
		{"review", "--status", "bogus"},
		{"review", "extra"},
		{"review", "--path"},
	} {
		if code, _, errs := r.run(t, "", args...); code != 2 || errs == "" {
			t.Fatalf("%v: code=%d stderr=%q", args, code, errs)
		}
	}
	if code, _, errs := r.run(t, "", "review", "--scope", "x"); code != 2 || !strings.Contains(errs, "--scope is not supported") {
		t.Fatalf("review --scope message: code=%d stderr=%q", code, errs)
	}
	// Empty change range prints headers + no files.
	code, out, errs = r.run(t, "", "review", "--base", "feature/x", "--head", "feature/x")
	if code != 0 || !strings.Contains(out, "no files") || !strings.Contains(out, "marks   : 0 files · 0 reviewed · 0 unreviewed · 0 low") {
		t.Fatalf("empty review: code=%d out=%q stderr=%q", code, out, errs)
	}
	code, out, _ = r.run(t, "", "review", "--base", "feature/x", "--head", "feature/x", "--json")
	if code != 0 {
		t.Fatalf("empty review json failed")
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil || res.Files == nil || len(res.Files) != 0 || res.Marks.Files != 0 {
		t.Fatalf("empty review json = %+v (%v)", res, err)
	}
	// Outside a repo fails with exit 1.
	nonRepo := t.TempDir()
	var outb, errb strings.Builder
	c := &commentCLI{stdout: &outb, stderr: &errb, stdin: strings.NewReader(""), dir: nonRepo}
	if code := c.run([]string{"review"}); code != 1 || errb.Len() == 0 {
		t.Fatalf("non-repo: code=%d stderr=%q", code, errb.String())
	}
}

func TestMarkListStaleAndScope(t *testing.T) {
	r := newMarkRepo(t)
	// Mark a.txt, then edit it so the mark is stale (fingerprint mismatch).
	if code, _, errs := runMark(t, r.dir, "add", "a.txt"); code != 0 {
		t.Fatalf("add: code=%d stderr=%q", code, errs)
	}
	code, out, errs := runMark(t, r.dir, "list", "--stale")
	if code != 0 || !strings.Contains(out, "no files") {
		t.Fatalf("stale before edit: code=%d out=%q stderr=%q", code, out, errs)
	}
	if err := os.WriteFile(filepath.Join(r.dir, "a.txt"), []byte("one\nTWO\nmore\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errs = runMark(t, r.dir, "list", "--stale")
	if code != 0 || strings.TrimSpace(out) != "a.txt  stale" {
		t.Fatalf("stale after edit: code=%d out=%q stderr=%q", code, out, errs)
	}
	code, out, errs = runMark(t, r.dir, "list", "--stale", "--json")
	if code != 0 {
		t.Fatalf("stale json: code=%d stderr=%q", code, errs)
	}
	var stale markStaleResult
	if err := json.Unmarshal([]byte(out), &stale); err != nil || !stale.Stale || stale.Total != 1 || len(stale.Paths) != 1 || stale.Paths[0] != "a.txt" || stale.Scope == "" {
		t.Fatalf("stale json = %+v (%v)", stale, err)
	}
	// clear drops the stale mark, after which --stale is empty again.
	if code, _, errs := runMark(t, r.dir, "clear"); code != 0 {
		t.Fatalf("clear: code=%d stderr=%q", code, errs)
	}
	code, out, _ = runMark(t, r.dir, "list", "--stale")
	if code != 0 || !strings.Contains(out, "no files") {
		t.Fatalf("stale after clear: code=%d out=%q", code, out)
	}

	// --scope lists stored marks without deriving the comparison.
	if code, _, errs := runMark(t, r.dir, "add", "--all"); code != 0 {
		t.Fatalf("add --all: code=%d stderr=%q", code, errs)
	}
	code, out, _ = runMark(t, r.dir, "list", "--json")
	var listRes markListResult
	if err := json.Unmarshal([]byte(out), &listRes); err != nil {
		t.Fatalf("list json: %v", err)
	}
	key := listRes.Scope
	code, out, errs = runMark(t, r.dir, "list", "--scope", key)
	if code != 0 {
		t.Fatalf("list --scope: code=%d stderr=%q", code, errs)
	}
	for _, want := range []string{"a.txt  stored", "b.txt  stored", "pkg/x_test.go  stored"} {
		if !strings.Contains(out, want) {
			t.Fatalf("--scope text missing %q:\n%s", want, out)
		}
	}
	code, out, errs = runMark(t, r.dir, "list", "--scope", key, "--json")
	if code != 0 {
		t.Fatalf("list --scope json: code=%d stderr=%q", code, errs)
	}
	var stored markStoredResult
	if err := json.Unmarshal([]byte(out), &stored); err != nil || !stored.Stored || stored.Scope != key || stored.Total != 3 || len(stored.Paths) != 3 {
		t.Fatalf("--scope json = %+v (%v)", stored, err)
	}
	// An unknown scope key is an empty result, not an error.
	code, out, _ = runMark(t, r.dir, "list", "--scope", "no-such-key")
	if code != 0 || !strings.Contains(out, "no files") {
		t.Fatalf("unknown scope: code=%d out=%q", code, out)
	}
	code, out, _ = runMark(t, r.dir, "list", "--scope", "no-such-key", "--json")
	if code != 0 || !strings.Contains(out, `"paths": []`) || !strings.Contains(out, `"total": 0`) {
		t.Fatalf("unknown scope json: code=%d out=%q", code, out)
	}
	// Mutual exclusions exit 2.
	for _, args := range [][]string{
		{"list", "--stale", "--scope", key},
		{"list", "--stale", "--reviewed"},
		{"list", "--stale", "--low-attention"},
		{"list", "--scope", key, "--unreviewed"},
	} {
		if code, _, errs := runMark(t, r.dir, args...); code != 2 || errs == "" {
			t.Fatalf("%v: code=%d stderr=%q", args, code, errs)
		}
	}
	// add/remove/clear still reject --scope.
	if code, _, errs := runMark(t, r.dir, "add", "--all", "--scope", key); code != 2 || !strings.Contains(errs, "--scope is not supported") {
		t.Fatalf("add --scope: code=%d stderr=%q", code, errs)
	}
	// --scope on a fresh DIFFWALK_HOME: no database is created.
	r2 := newMarkRepo(t)
	code, out, errs = runMark(t, r2.dir, "list", "--scope", "master...feature/x")
	if code != 0 || !strings.Contains(out, "no files") || errs != "" {
		t.Fatalf("scope fresh: code=%d out=%q errs=%q", code, out, errs)
	}
	if _, err := os.Stat(filepath.Join(r2.home, "diffwalk.db")); !os.IsNotExist(err) {
		t.Fatalf("list --scope created the database: %v", err)
	}
}

// seedCommentAt creates a human comment on path at new line through the
// store so review filter tests can place threads on several files.
func (r cliRepo) seedCommentAt(t *testing.T, path string, line int, body string) string {
	t.Helper()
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
	quote := "beta changed"
	blob := repo.Fingerprint("", path)
	if path == "a.txt" {
		quote = "TWO"
	}
	c, err := db.CreateComment(store.NewComment{
		Scope: spec.key, Mode: "two-dot", Kind: spec.kind, Base: spec.base,
		Path: path, New: line, Quote: quote, Blob: blob, Body: body,
	}, store.Actor{Name: "ann", Source: comment.SourceHuman})
	if err != nil {
		t.Fatal(err)
	}
	return c.ID
}

func TestMarkListScopeJSONFields(t *testing.T) {
	r := newMarkRepo(t)
	if code, _, errs := runMark(t, r.dir, "add", "--all"); code != 0 {
		t.Fatalf("add --all: code=%d stderr=%q", code, errs)
	}
	_, out, _ := runMark(t, r.dir, "list", "--json")
	var lr markListResult
	if err := json.Unmarshal([]byte(out), &lr); err != nil {
		t.Fatal(err)
	}
	code, out, errs := runMark(t, r.dir, "list", "--scope", lr.Scope, "--json")
	if code != 0 {
		t.Fatalf("scope json: code=%d stderr=%q", code, errs)
	}
	var raw map[string]any
	if err := json.Unmarshal([]byte(out), &raw); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"scope", "stored", "total", "paths"} {
		if _, ok := raw[k]; !ok {
			t.Fatalf("missing key %q in %s", k, out)
		}
	}
	if raw["stored"] != true || raw["scope"] != lr.Scope {
		t.Fatalf("unexpected scope json: %s", out)
	}
	// --stale JSON fields.
	code, out, errs = runMark(t, r.dir, "list", "--stale", "--json")
	if code != 0 {
		t.Fatalf("stale json: code=%d stderr=%q", code, errs)
	}
	var sraw map[string]any
	if err := json.Unmarshal([]byte(out), &sraw); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"scope", "base", "head", "compare", "total", "stale", "paths"} {
		if _, ok := sraw[k]; !ok {
			t.Fatalf("missing key %q in %s", k, out)
		}
	}
	if sraw["stale"] != true || sraw["total"].(float64) != 0 {
		t.Fatalf("unexpected stale json: %s", out)
	}
}

func TestCommentReviewUsageListed(t *testing.T) {
	r := newReviewRepo(t)
	code, out, _ := r.run(t, "", "--help")
	if code != 0 || !strings.Contains(out, "diffwalk comment review") {
		t.Fatalf("comment usage missing review: code=%d out=%q", code, out[:min(200, len(out))])
	}
	code, out, _ = runMark(t, r.dir, "help")
	if code != 0 || !strings.Contains(out, "--stale") || !strings.Contains(out, "--scope KEY") {
		t.Fatalf("mark usage missing options: code=%d out=%q", code, out)
	}
}

func TestCommentReviewCountsOnlyChangedFiles(t *testing.T) {
	r := newReviewRepo(t)
	// Comment on a.txt, then revert a.txt to the base content so it leaves
	// the change list while its thread stays in the scope.
	r.seedComment(t, "stale thread")
	cmd := exec.Command("git", "checkout", "master", "--", "a.txt")
	cmd.Dir = r.dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("revert a.txt: %v\n%s", err, out)
	}
	code, out, errs := r.run(t, "", "review", "--json")
	if code != 0 {
		t.Fatalf("review json: code=%d stderr=%q", code, errs)
	}
	var res reviewResult
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("json: %v\n%s", err, out)
	}
	if res.Comments.Total != 0 || res.Comments.Open != 0 {
		t.Fatalf("header counted a comment on a file outside the change list: %+v", res.Comments)
	}
	sum := 0
	for _, f := range res.Files {
		sum += f.Comments.Open + f.Comments.Resolved + f.Comments.Outdated
		if f.Path == "a.txt" {
			t.Fatalf("a.txt should have left the change list: %+v", res.Files)
		}
	}
	if sum != res.Comments.Total {
		t.Fatalf("header total %d != sum of file rows %d", res.Comments.Total, sum)
	}
}

func TestMarkListScopeRejectsComparisonFlags(t *testing.T) {
	r := newMarkRepo(t)
	for _, args := range [][]string{
		{"list", "--scope", "x", "--base", "master"},
		{"list", "--scope", "x", "--head", "master"},
		{"list", "--scope", "x", "--compare", "three-dot"},
	} {
		if code, _, errs := runMark(t, r.dir, args...); code != 2 || !strings.Contains(errs, "cannot be combined") {
			t.Fatalf("%v: code=%d stderr=%q", args, code, errs)
		}
	}
}
