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

func TestMarkPruneDropsStaleKeepsValid(t *testing.T) {
	r := newMarkRepo(t)
	// Mark all three changed files reviewed.
	if code, out, errs := runMark(t, r.dir, "add", "--all"); code != 0 {
		t.Fatalf("add --all: code=%d out=%q stderr=%q", code, out, errs)
	}
	// Make a.txt's content change after the mark (fingerprint goes stale),
	// and commit a removal of b.txt so its path leaves the change list.
	if err := os.WriteFile(filepath.Join(r.dir, "a.txt"), []byte("one\nTWO\nchanged again\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Prune preview (dry-run) lists only the stale paths and writes nothing.
	code, out, errs := runMark(t, r.dir, "prune", "--dry-run", "--json")
	if code != 0 {
		t.Fatalf("prune dry-run: code=%d stderr=%q", code, errs)
	}
	var res markSetResult
	if err := json.Unmarshal([]byte(out), &res); err != nil || res.Action != "pruned" || !res.DryRun || res.Count != 1 || len(res.Paths) != 1 || res.Paths[0] != "a.txt" {
		t.Fatalf("prune dry-run json = %+v (%v)\n%s", res, err, out)
	}
	// The stale mark is still stored after a dry run.
	if code, out, _ := runMark(t, r.dir, "list", "--stale"); code != 0 || !strings.Contains(out, "a.txt") {
		t.Fatalf("after dry-run list --stale = %q", out)
	}
	// Real prune deletes it in one pass.
	code, out, errs = runMark(t, r.dir, "prune")
	if code != 0 || out != "a.txt  pruned\n" {
		t.Fatalf("prune: code=%d out=%q stderr=%q", code, out, errs)
	}
	if code, out, _ := runMark(t, r.dir, "list", "--stale"); code != 0 || !strings.Contains(out, "no files") {
		t.Fatalf("after prune list --stale = %q", out)
	}
	// b.txt and pkg/x_test.go still verify as reviewed.
	code, jout, _ := runMark(t, r.dir, "list", "--json")
	var list markListResult
	if err := json.Unmarshal([]byte(jout), &list); err != nil || code != 0 {
		t.Fatalf("list json: %v", err)
	}
	byPath := map[string]markFileJSON{}
	for _, f := range list.Files {
		byPath[f.Path] = f
	}
	if byPath["a.txt"].Reviewed || !byPath["b.txt"].Reviewed || !byPath["pkg/x_test.go"].Reviewed {
		t.Fatalf("after prune marks = %+v", byPath)
	}
	// Pruning again with nothing stale is a no-op and says so.
	code, out, _ = runMark(t, r.dir, "prune")
	if code != 0 || out != "no files\n" {
		t.Fatalf("second prune: code=%d out=%q", code, out)
	}
	code, out, _ = runMark(t, r.dir, "prune", "--json")
	res = markSetResult{}
	if err := json.Unmarshal([]byte(out), &res); err != nil || code != 0 || res.Count != 0 || res.Paths == nil || res.Action != "pruned" || res.DryRun {
		t.Fatalf("empty prune json = %+v (%v)\n%s", res, err, out)
	}
}

// A mark whose path left the change list (removed file) is stale too and is
// pruned while marks on files still in the range stay.
func TestMarkPruneDropsPathLeftChangeList(t *testing.T) {
	r := newMarkRepo(t)
	if code, out, errs := runMark(t, r.dir, "add", "b.txt"); code != 0 {
		t.Fatalf("add b.txt: code=%d out=%q stderr=%q", code, out, errs)
	}
	// Commit b.txt back to its base content so it leaves the change list;
	// the stored mark for b.txt is now stale.
	runGit := func(args ...string) {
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
	runGit("checkout", "master", "--", "b.txt")
	if code, out, _ := runMark(t, r.dir, "list", "--stale"); code != 0 || !strings.Contains(out, "b.txt") {
		t.Fatalf("list --stale before prune = %q", out)
	}
	code, out, errs := runMark(t, r.dir, "prune", "--json")
	var res markSetResult
	if err := json.Unmarshal([]byte(out), &res); err != nil || code != 0 || res.Count != 1 || len(res.Paths) != 1 || res.Paths[0] != "b.txt" {
		t.Fatalf("prune left-path: code=%d out=%q stderr=%q", code, out, errs)
	}
	if code, out, _ := runMark(t, r.dir, "list", "--stale"); code != 0 || !strings.Contains(out, "no files") {
		t.Fatalf("list --stale after prune = %q", out)
	}
}

// Prune on a scope with no marks at all creates no database.
func TestMarkPruneReadOnlyWhenNothingToDo(t *testing.T) {
	r := newMarkRepo(t)
	code, out, errs := runMark(t, r.dir, "prune", "--json")
	if code != 0 || !strings.Contains(out, `"count": 0`) {
		t.Fatalf("empty prune: code=%d out=%q stderr=%q", code, out, errs)
	}
	path := filepath.Join(r.home, "diffwalk.db")
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("prune with no marks created the database (stat err=%v)", err)
	}
}

func TestMarkPruneUsageErrors(t *testing.T) {
	r := newMarkRepo(t)
	cases := [][]string{
		{"prune", "--scope", "x"},
		{"prune", "extra"},
		{"prune", "--bogus"},
		{"prune", "--base"},
	}
	for _, args := range cases {
		code, out, errs := runMark(t, r.dir, args...)
		if code != 2 || out != "" || errs == "" {
			t.Fatalf("args %v: code=%d out=%q errs=%q", args, code, out, errs)
		}
	}
	// Help accepts the new subcommand.
	if code, out, _ := runMark(t, r.dir, "help"); code != 0 || !strings.Contains(out, "diffwalk mark prune") {
		t.Fatalf("help missing prune: code=%d", code)
	}
	if code, out, _ := runMark(t, r.dir, "--help"); code != 0 || !strings.Contains(out, "diffwalk mark prune") {
		t.Fatalf("--help missing prune: code=%d", code)
	}
}

// A store read failure must abort prune instead of treating every stored path
// as stale (and never delete a valid mark).
func TestMarkPruneAbortsOnReadError(t *testing.T) {
	r := newMarkRepo(t)
	if code, out, errs := runMark(t, r.dir, "add", "a.txt"); code != 0 {
		t.Fatalf("add a.txt: code=%d out=%q stderr=%q", code, out, errs)
	}
	// Replace the database with garbage so the read-only open fails (corrupt
	// header) and prune exits 1 without reporting any path.
	path := filepath.Join(r.home, "diffwalk.db")
	if err := os.WriteFile(path, []byte("not a sqlite database"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errs := runMark(t, r.dir, "prune")
	if code != 1 || out != "" || errs == "" {
		t.Fatalf("corrupt prune: code=%d out=%q errs=%q", code, out, errs)
	}
}

// StaleMarks reports stale fingerprints, removed paths and read errors.
func TestStoreStaleMarks(t *testing.T) {
	r := newMarkRepo(t)
	if code, out, errs := runMark(t, r.dir, "add", "--all"); code != 0 {
		t.Fatalf("add --all: code=%d out=%q stderr=%q", code, out, errs)
	}
	repo, err := discoverFromDir(r.dir)
	if err != nil {
		t.Fatal(err)
	}
	spec, err := deriveScope(repo, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	db, err := store.OpenReadOnly(repo)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	// a.txt left the change list (files slice omits it): it is stale.
	files := []string{"b.txt", "pkg/x_test.go"}
	fps := store.PathFingerprints(repo, spec.base, spec.head, []string{"pkg/x_test.go"})
	// b.txt's fingerprint is missing (stale); pkg/x_test.go matches.
	stored, err := db.StaleMarks(spec.key, files, fps)
	if err != nil {
		t.Fatalf("StaleMarks: %v", err)
	}
	if len(stored) != 2 || stored[0] != "a.txt" || stored[1] != "b.txt" {
		t.Fatalf("StaleMarks = %v, want [a.txt b.txt]", stored)
	}
	// Empty scope key is a no-op, not an error.
	if out, err := db.StaleMarks("", files, fps); err != nil || out != nil {
		t.Fatalf("StaleMarks empty scope = %v %v", out, err)
	}
}

// A failed stdout write makes prune exit 1 instead of reporting success.
func TestMarkPruneWriteError(t *testing.T) {
	r := newMarkRepo(t)
	if code, out, errs := runMark(t, r.dir, "add", "a.txt"); code != 0 {
		t.Fatalf("add a.txt: code=%d out=%q stderr=%q", code, out, errs)
	}
	if err := os.WriteFile(filepath.Join(r.dir, "a.txt"), []byte("one\nTWO\nagain\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var errb bytes.Buffer
	c := &markCLI{stdout: failWriter{}, stderr: &errb, dir: r.dir}
	if code := c.run([]string{"prune", "--dry-run"}); code != 1 || errb.Len() == 0 {
		t.Fatalf("prune fail writer: code=%d stderr=%q", code, errb.String())
	}
	errb.Reset()
	c = &markCLI{stdout: failWriter{}, stderr: &errb, dir: r.dir}
	if code := c.run([]string{"prune", "--dry-run"}); code != 1 {
		// The first run pruned nothing (dry-run), so this repeats the path
		// and still must fail on the write.
		t.Fatalf("second fail writer: code=%d", code)
	}
}
