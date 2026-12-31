package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCommentReviewCheckExitCodes(t *testing.T) {
	r := newReviewRepo(t)
	// Nothing reviewed, no comments: fails with pending line.
	code, out, errs := r.run(t, "", "review", "--check")
	if code != 1 || !strings.Contains(out, "check   : pending (3 unreviewed, 0 open, 0 outdated)") {
		t.Fatalf("pending check: code=%d out=%q stderr=%q", code, out, errs)
	}
	// JSON carries the check object.
	code, out, _ = r.run(t, "", "review", "--check", "--json")
	var res reviewResult
	if err := json.Unmarshal([]byte(out), &res); err != nil || code != 1 {
		t.Fatalf("check json: code=%d err=%v\n%s", code, err, out)
	}
	if res.Check == nil || res.Check.OK || res.Check.Unreviewed != 3 || res.Check.Open != 0 || res.Check.Outdated != 0 {
		t.Fatalf("check json field = %+v", res.Check)
	}
	// Mark all files reviewed: passes.
	if code, _, errs := runMark(t, r.dir, "add", "--all"); code != 0 {
		t.Fatalf("mark add --all: code=%d stderr=%q", code, errs)
	}
	code, out, errs = r.run(t, "", "review", "--check")
	if code != 0 || !strings.Contains(out, "check   : ok") {
		t.Fatalf("ok check: code=%d out=%q stderr=%q", code, out, errs)
	}
	code, out, _ = r.run(t, "", "review", "--check", "--json")
	if err := json.Unmarshal([]byte(out), &res); err != nil || code != 0 || res.Check == nil || !res.Check.OK {
		t.Fatalf("ok json: code=%d err=%v check=%+v", code, err, res.Check)
	}
	// Add an open comment: fails again with open count.
	id := r.seedComment(t, "needs fixing")
	code, out, _ = r.run(t, "", "review", "--check")
	if code != 1 || !strings.Contains(out, "check   : pending (0 unreviewed, 1 open, 0 outdated)") {
		t.Fatalf("open pending: code=%d out=%q", code, out)
	}
	// Resolve it: passes again.
	if code, _, errs := r.run(t, "", "resolve", id, "--as", "Claude"); code != 0 {
		t.Fatalf("resolve: code=%d stderr=%q", code, errs)
	}
	if code, out, _ := r.run(t, "", "review", "--check"); code != 0 || !strings.Contains(out, "check   : ok") {
		t.Fatalf("after resolve: code=%d out=%q", code, out)
	}
}

func TestCommentReviewCheckOutdatedCounts(t *testing.T) {
	r := newReviewRepo(t)
	if code, _, errs := runMark(t, r.dir, "add", "--all"); code != 0 {
		t.Fatalf("mark add --all: code=%d stderr=%q", code, errs)
	}
	r.seedComment(t, "stale thread")
	// Editing a.txt makes the comment outdated (and the mark stale too).
	if err := os.WriteFile(filepath.Join(r.dir, "a.txt"), []byte("one\nTWO\nchanged\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, _ := r.run(t, "", "review", "--check", "--json")
	var res reviewResult
	if err := json.Unmarshal([]byte(out), &res); err != nil || code != 1 {
		t.Fatalf("outdated check: code=%d err=%v\n%s", code, err, out)
	}
	if res.Check == nil || res.Check.OK || res.Check.Outdated != 1 || res.Check.Open != 0 || res.Check.Unreviewed != 1 {
		t.Fatalf("outdated check = %+v", res.Check)
	}
	code, out, _ = r.run(t, "", "review", "--check")
	if code != 1 || !strings.Contains(out, "check   : pending (1 unreviewed, 0 open, 1 outdated)") {
		t.Fatalf("outdated text: code=%d out=%q", code, out)
	}
}

func TestCommentReviewCheckFiltersModesAndReadOnly(t *testing.T) {
	r := newReviewRepo(t)
	// Filters narrow open/outdated counts but not unreviewed files.
	id := r.seedComment(t, "thread on a")
	_ = id
	code, out, _ := r.run(t, "", "review", "--check", "--path", "b.txt", "--json")
	var res reviewResult
	if err := json.Unmarshal([]byte(out), &res); err != nil || code != 1 {
		t.Fatalf("filtered check: code=%d err=%v", code, err)
	}
	if res.Check == nil || res.Check.Open != 0 || res.Check.Unreviewed != 3 {
		t.Fatalf("filtered check = %+v", res.Check)
	}
	// --markdown with --check: report unchanged (no check line), exit code follows.
	if code, _, errs := runMark(t, r.dir, "add", "--all"); code != 0 {
		t.Fatalf("mark add --all: code=%d stderr=%q", code, errs)
	}
	code, md, _ := r.run(t, "", "review", "--check", "--markdown")
	if code != 1 || strings.Contains(md, "check   :") || !strings.HasPrefix(md, "# Review: ") {
		t.Fatalf("markdown check: code=%d md=%q", code, md)
	}
	_, mdPlain, _ := r.run(t, "", "review", "--markdown")
	if md != mdPlain {
		t.Fatalf("--check changed markdown output")
	}
	// Without --check the default output is unchanged and exits 0 even with
	// pending work.
	code, plain, _ := r.run(t, "", "review")
	if code != 0 || strings.Contains(plain, "check   :") {
		t.Fatalf("plain review changed: code=%d out=%q", code, plain)
	}
	code, js, _ := r.run(t, "", "review", "--json")
	if code != 0 || strings.Contains(js, `"check"`) {
		t.Fatalf("plain json carries check: code=%d\n%s", code, js[:min(200, len(js))])
	}
	// Empty range passes under --check.
	code, out, errs := r.run(t, "", "review", "--check", "--base", "feature/x", "--head", "feature/x")
	if code != 0 || !strings.Contains(out, "no files") || !strings.Contains(out, "check   : ok") {
		t.Fatalf("empty check: code=%d out=%q stderr=%q", code, out, errs)
	}
	// Read-only on a fresh home: no database created.
	r2 := newReviewRepo(t)
	code, _, errs = r2.run(t, "", "review", "--check", "--json")
	if code != 1 || errs != "" {
		t.Fatalf("fresh check: code=%d stderr=%q", code, errs)
	}
	if _, err := os.Stat(filepath.Join(r2.home, "diffwalk.db")); !os.IsNotExist(err) {
		t.Fatalf("review --check created the database: %v", err)
	}
	// --markdown --out --check exit code follows too.
	outPath := filepath.Join(t.TempDir(), "r.md")
	code, out, _ = r.run(t, "", "review", "--check", "--markdown", "--out", outPath)
	if code != 1 || !strings.Contains(out, "exported review to "+outPath) {
		t.Fatalf("markdown out check: code=%d out=%q", code, out)
	}
}

func TestCommentReviewCheckUsageErrors(t *testing.T) {
	r := newReviewRepo(t)
	for _, args := range [][]string{
		{"review", "--check", "extra"},
		{"review", "--check", "--status", "bogus"},
		{"review", "--check", "--scope", "x"},
		{"review", "--check=yes"},
	} {
		if code, _, errs := r.run(t, "", args...); code != 2 || errs == "" {
			t.Fatalf("%v: code=%d stderr=%q", args, code, errs)
		}
	}
	_ = r
}

func TestCommentReviewCheckOffRangeThreadsStillPending(t *testing.T) {
	r := newReviewRepo(t)
	// Seed a comment on b.txt, revert b.txt so it leaves the change list,
	// mark everything else reviewed: the off-range open thread still fails
	// the gate even though the visible summary counts changed files only.
	r.seedCommentAt(t, "b.txt", 1, "off-range thread")
	cmd := exec.Command("git", "checkout", "master", "--", "b.txt")
	cmd.Dir = r.dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("revert b.txt: %v\n%s", err, out)
	}
	if code, _, errs := runMark(t, r.dir, "add", "--all"); code != 0 {
		t.Fatalf("mark add --all: code=%d stderr=%q", code, errs)
	}
	code, out, _ := r.run(t, "", "review", "--check", "--json")
	var res reviewResult
	if err := json.Unmarshal([]byte(out), &res); err != nil || code != 1 {
		t.Fatalf("off-range check: code=%d err=%v\n%s", code, err, out)
	}
	// The reverted file changed content, so the off-range thread is outdated
	// (resolved or not) and must still fail the gate.
	if res.Check == nil || res.Check.OK || res.Check.Open+res.Check.Outdated != 1 {
		t.Fatalf("off-range check = %+v", res.Check)
	}
	code, out, _ = r.run(t, "", "review", "--check")
	if code != 1 || !strings.Contains(out, "check   : pending (0 unreviewed, 0 open, 1 outdated)") {
		t.Fatalf("off-range text: code=%d out=%q", code, out)
	}
}

func TestCommentReviewCheckResolvedOutdatedStillPending(t *testing.T) {
	r := newReviewRepo(t)
	id := r.seedComment(t, "will go outdated")
	if code, _, errs := runMark(t, r.dir, "add", "--all"); code != 0 {
		t.Fatalf("mark add --all: code=%d stderr=%q", code, errs)
	}
	if err := os.WriteFile(filepath.Join(r.dir, "a.txt"), []byte("one\nTWO\nchanged\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Resolving an outdated thread does not clear its outdated class: the
	// gate still treats it as pending until it is deleted or reattached.
	if code, _, errs := r.run(t, "", "resolve", id, "--as", "Claude"); code != 0 {
		t.Fatalf("resolve: code=%d stderr=%q", code, errs)
	}
	if code, _, errs := runMark(t, r.dir, "add", "--all"); code != 0 {
		t.Fatalf("re-mark: code=%d stderr=%q", code, errs)
	}
	code, out, _ := r.run(t, "", "review", "--check", "--json")
	var res reviewResult
	if err := json.Unmarshal([]byte(out), &res); err != nil || code != 1 {
		t.Fatalf("resolved-outdated check: code=%d err=%v", code, err)
	}
	if res.Check == nil || res.Check.OK || res.Check.Outdated != 1 || res.Check.Open != 0 {
		t.Fatalf("resolved-outdated check = %+v", res.Check)
	}
	// Deleting it clears the gate.
	if code, _, errs := r.run(t, "", "delete", id, "--as", "Claude"); code != 0 {
		t.Fatalf("delete: code=%d stderr=%q", code, errs)
	}
	if code, _, _ := r.run(t, "", "review", "--check"); code != 0 {
		t.Fatalf("after delete still pending")
	}
}
