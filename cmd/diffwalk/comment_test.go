package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/comment"
	"github.com/lonsty/diffwalk/internal/store"
)

type cliRepo struct {
	dir  string
	home string
}

func newCLIRepo(t *testing.T) cliRepo {
	t.Helper()
	home := t.TempDir()
	t.Setenv("DIFFWALK_HOME", home)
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
	run("init", "-q", "-b", "master")
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("one\ntwo\n"), 0o644)
	run("add", "-A")
	run("commit", "-qm", "base")
	run("checkout", "-qb", "feature/x")
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("one\nTWO\n"), 0o644)
	run("add", "-A")
	run("commit", "-qm", "feature")
	return cliRepo{dir: dir, home: home}
}

func (r cliRepo) run(t *testing.T, stdin string, args ...string) (int, string, string) {
	t.Helper()
	t.Setenv("DIFFWALK_HOME", r.home)
	var out, errb bytes.Buffer
	c := &commentCLI{stdout: &out, stderr: &errb, stdin: strings.NewReader(stdin), dir: r.dir}
	code := c.run(args)
	return code, out.String(), errb.String()
}

// seedComment creates a human comment through the store so CLI tests have an
// existing thread to act on.
func (r cliRepo) seedComment(t *testing.T, body string) string {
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
	c, err := db.CreateComment(store.NewComment{
		Scope: spec.key, Mode: "two-dot", Kind: spec.kind, Base: spec.base,
		Path: "a.txt", New: 2, Quote: "TWO", Blob: repo.Fingerprint("", "a.txt"), Body: body,
	}, store.Actor{Name: "ann", Source: comment.SourceHuman})
	if err != nil {
		t.Fatal(err)
	}
	return c.ID
}

func TestCommentCLIUsageAndErrors(t *testing.T) {
	r := newCLIRepo(t)
	if code, _, errs := r.run(t, ""); code == 0 || !strings.Contains(errs, "usage") {
		t.Fatalf("no subcommand: code=%d stderr=%q", code, errs)
	}
	if code, _, errs := r.run(t, "", "bogus"); code == 0 || !strings.Contains(errs, "unknown subcommand") {
		t.Fatalf("unknown subcommand: code=%d stderr=%q", code, errs)
	}
	if code, _, _ := r.run(t, "", "reply", "cnotexist", "--message", "x"); code == 0 {
		t.Fatal("reply without --as must fail")
	}
	id := r.seedComment(t, "root note")
	if code, _, errs := r.run(t, "", "reply", id, "--as", "Claude", "--message", "   "); code == 0 {
		t.Fatalf("empty reply accepted: %s", errs)
	}
	if code, _, errs := r.run(t, "", "reply", id, "--as", "Claude", "--message", "x", "--resolve", "--reopen"); code == 0 {
		t.Fatalf("mutually exclusive flags accepted: %s", errs)
	}
	if code, _, errs := r.run(t, "", "resolve", "cdoesnot", "--as", "Claude"); code == 0 || !strings.Contains(errs, "not found") {
		t.Fatalf("unknown id resolve: code=%d stderr=%q", code, errs)
	}
	if code, _, errs := r.run(t, "", "show", "nope"); code == 0 || !strings.Contains(errs, "not found") {
		t.Fatalf("unknown id show: code=%d stderr=%q", code, errs)
	}
}

func TestCommentCLIListShowReplyResolveReopenDelete(t *testing.T) {
	r := newCLIRepo(t)
	id := r.seedComment(t, "root note")

	// list text and JSON.
	code, out, errs := r.run(t, "", "list")
	if code != 0 || !strings.Contains(out, id) || !strings.Contains(out, "root note") || !strings.Contains(out, "1 message") {
		t.Fatalf("list text: code=%d out=%q errs=%q", code, out, errs)
	}
	code, out, _ = r.run(t, "", "list", "--json")
	if code != 0 {
		t.Fatalf("list json failed")
	}
	var items []cliComment
	if err := json.Unmarshal([]byte(out), &items); err != nil {
		t.Fatalf("list json invalid: %v\n%s", err, out)
	}
	if len(items) != 1 || items[0].ID != id || items[0].Author != "ann" || items[0].Source != "human" || len(items[0].Messages) != 1 {
		t.Fatalf("list json = %+v", items)
	}

	// reply keeping open.
	code, out, _ = r.run(t, "", "reply", id, "--as", "Claude", "--message", "looking into it")
	if code != 0 || !strings.Contains(out, id) || !strings.Contains(out, "open") {
		t.Fatalf("reply: code=%d out=%q", code, out)
	}
	// resolve by Claude.
	code, out, _ = r.run(t, "", "resolve", id, "--as", "Claude")
	if code != 0 || !strings.Contains(out, "resolved by Claude") {
		t.Fatalf("resolve: code=%d out=%q", code, out)
	}
	code, out, _ = r.run(t, "", "show", id, "--json")
	var one cliComment
	if err := json.Unmarshal([]byte(out), &one); err != nil {
		t.Fatalf("show json: %v", err)
	}
	if !one.Resolved || one.ResolvedBy != "Claude" || one.ResolvedSource != "claude" || len(one.Messages) != 2 || one.Messages[1].Author != "Claude" || one.Messages[1].Source != "claude" {
		t.Fatalf("show after reply+resolve = %+v", one)
	}
	// reply with --reopen reopens in the same transaction.
	code, out, _ = r.run(t, "", "reply", id, "--as", "Claude", "--message", "reopening", "--reopen")
	if code != 0 || !strings.Contains(out, "open") {
		t.Fatalf("reply --reopen: code=%d out=%q", code, out)
	}
	_, out, _ = r.run(t, "", "show", id, "--json")
	json.Unmarshal([]byte(out), &one)
	if one.Resolved || one.ResolvedBy != "" || len(one.Messages) != 3 {
		t.Fatalf("after reopen = %+v", one)
	}
	// reply with --resolve one step.
	code, out, _ = r.run(t, "", "reply", id, "--as", "Claude", "--message", "fixed", "--resolve")
	if code != 0 || !strings.Contains(out, "resolved") {
		t.Fatalf("reply --resolve: code=%d out=%q", code, out)
	}
	_, out, _ = r.run(t, "", "show", id, "--json")
	json.Unmarshal([]byte(out), &one)
	if !one.Resolved || one.ResolvedBy != "Claude" || len(one.Messages) != 4 {
		t.Fatalf("after reply --resolve = %+v", one)
	}
	// reopen command.
	code, out, _ = r.run(t, "", "reopen", id, "--as", "Claude")
	if code != 0 || !strings.Contains(out, "reopened by Claude") {
		t.Fatalf("reopen: code=%d out=%q", code, out)
	}
	// reply from stdin.
	code, out, _ = r.run(t, "line1\nline2\n", "reply", id, "--as", "Claude", "--message", "-")
	if code != 0 {
		t.Fatalf("stdin reply: %q", out)
	}
	_, out, _ = r.run(t, "", "show", id, "--json")
	json.Unmarshal([]byte(out), &one)
	if len(one.Messages) != 5 || one.Messages[4].Body != "line1\nline2" {
		t.Fatalf("stdin reply message = %+v", one.Messages[4])
	}
	// delete removes the whole thread.
	code, out, _ = r.run(t, "", "delete", id, "--as", "Claude")
	if code != 0 || !strings.Contains(out, "deleted") {
		t.Fatalf("delete: code=%d out=%q", code, out)
	}
	code, _, errs = r.run(t, "", "show", id)
	if code == 0 || !strings.Contains(errs, "not found") {
		t.Fatalf("show after delete: code=%d errs=%q", code, errs)
	}
}

func TestCommentCLIListDoesNotMutate(t *testing.T) {
	r := newCLIRepo(t)
	id := r.seedComment(t, "note")
	dbFile := filepath.Join(r.home, "diffwalk.db")
	before, err := os.ReadFile(dbFile)
	if err != nil {
		t.Fatal(err)
	}
	beforeInfo, _ := os.Stat(dbFile)
	r.run(t, "", "list")
	r.run(t, "", "list", "--json")
	r.run(t, "", "show", id)
	after, _ := os.ReadFile(dbFile)
	afterInfo, _ := os.Stat(dbFile)
	if !bytes.Equal(before, after) && afterInfo.ModTime() != beforeInfo.ModTime() {
		t.Fatal("list/show changed the database")
	}
}

func TestCommentCLIScopeExplicitAndCrossRepo(t *testing.T) {
	r := newCLIRepo(t)
	id := r.seedComment(t, "note")
	// Explicit scope lists nothing for an unknown scope but still succeeds.
	code, out, _ := r.run(t, "", "list", "--scope", "master...feature/other")
	if code != 0 || !strings.Contains(out, "no comments") {
		t.Fatalf("explicit scope list: code=%d out=%q", code, out)
	}
	// A second repository cannot act on the first repository's comment.
	r2 := newCLIRepo(t)
	code, _, errs := r2.run(t, "", "resolve", id, "--as", "Claude")
	if code == 0 || !strings.Contains(errs, "not found") {
		t.Fatalf("cross-repo resolve: code=%d errs=%q", code, errs)
	}
}

func TestCommentCLIOutdatedDerived(t *testing.T) {
	r := newCLIRepo(t)
	id := r.seedComment(t, "note")
	// Modify the working tree so the comment becomes outdated; list marks it.
	os.WriteFile(filepath.Join(r.dir, "a.txt"), []byte("one\nTWO edited\n"), 0o644)
	code, out, errs := r.run(t, "", "list", "--json")
	if code != 0 {
		t.Fatalf("list failed: %s", errs)
	}
	var items []cliComment
	if err := json.Unmarshal([]byte(out), &items); err != nil || len(items) != 1 {
		t.Fatalf("items = %+v err=%v", items, err)
	}
	if items[0].ID != id || !items[0].Outdated {
		t.Fatalf("outdated flag = %+v", items[0])
	}
}

func TestCommentCLICompareEnvAndTargetAndRefValidation(t *testing.T) {
	r := newCLIRepo(t)
	id := r.seedComment(t, "note")

	// DIFFWALK_COMPARE=three-dot selects the 3dot: scope like the TUI.
	t.Setenv("DIFFWALK_COMPARE", "three-dot")
	code, out, _ := r.run(t, "", "list")
	if code != 0 || !strings.Contains(out, "3dot:master...feature/x") {
		t.Fatalf("three-dot env scope: code=%d out=%q", code, out)
	}
	t.Setenv("DIFFWALK_COMPARE", "")
	code, out, _ = r.run(t, "", "list")
	if code != 0 || !strings.Contains(out, id) {
		t.Fatalf("two-dot list: code=%d out=%q", code, out)
	}

	// --target branch tip derives the same MR scope as the working tree.
	code, out, _ = r.run(t, "", "list", "--target", "feature/x", "--json")
	if code != 0 || !strings.Contains(out, id) {
		t.Fatalf("branch target list: code=%d out=%q", code, out)
	}

	// Unresolvable refs are rejected rather than producing a bogus scope.
	if code, _, errs := r.run(t, "", "list", "--target", "no-such-ref"); code == 0 || !strings.Contains(errs, "cannot resolve") {
		t.Fatalf("bad target: code=%d errs=%q", code, errs)
	}
	if code, _, errs := r.run(t, "", "list", "--base", "no-such-ref"); code == 0 || !strings.Contains(errs, "cannot resolve") {
		t.Fatalf("bad base: code=%d errs=%q", code, errs)
	}

	// A commit hash is pinned as a commit ref, not treated as a branch name.
	commit := strings.TrimSpace(gitOut(t, r.dir, "rev-parse", "HEAD"))
	code, out, _ = r.run(t, "", "list", "--base", commit)
	if code != 0 || strings.Contains(out, " ... ") || strings.Contains(out, commit+"...") {
		t.Fatalf("pinned base should produce a range scope: code=%d out=%q", code, out)
	}
}

func gitOut(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return string(out)
}

func TestCommentCLIShowReportsScopeAndOutdated(t *testing.T) {
	r := newCLIRepo(t)
	id := r.seedComment(t, "note")
	// Not outdated yet: show --json reports the scope and outdated=false.
	code, out, errs := r.run(t, "", "show", id, "--json")
	if code != 0 {
		t.Fatalf("show json failed: %s", errs)
	}
	var one cliComment
	if err := json.Unmarshal([]byte(out), &one); err != nil {
		t.Fatalf("show json: %v", err)
	}
	if one.Scope != "master...feature/x" || one.Outdated || one.OutdatedUnknown {
		t.Fatalf("show before edit = %+v", one)
	}
	// Modify the working tree so the comment becomes outdated; show derives
	// the same scope and reports it.
	os.WriteFile(filepath.Join(r.dir, "a.txt"), []byte("one\nTWO edited\n"), 0o644)
	code, out, _ = r.run(t, "", "show", id, "--json")
	if code != 0 {
		t.Fatalf("show json after edit failed")
	}
	json.Unmarshal([]byte(out), &one)
	if one.Scope != "master...feature/x" || !one.Outdated || one.OutdatedUnknown {
		t.Fatalf("show after edit = %+v", one)
	}
	// Text output carries the scope and outdated marker.
	_, out, _ = r.run(t, "", "show", id)
	if !strings.Contains(out, "scope: master...feature/x") || !strings.Contains(out, "(outdated)") {
		t.Fatalf("show text = %q", out)
	}
	// Showing against a different explicit scope leaves outdated unknown.
	code, out, _ = r.run(t, "", "show", id, "--scope", "master...feature/other", "--json")
	if code != 0 {
		t.Fatalf("show other scope failed")
	}
	json.Unmarshal([]byte(out), &one)
	if one.Scope != "master...feature/x" || one.Outdated || !one.OutdatedUnknown {
		t.Fatalf("show other scope = %+v", one)
	}
}

func TestCommentCLIListStatusFilter(t *testing.T) {
	r := newCLIRepo(t)
	openID := r.seedComment(t, "open note")
	resolvedID := r.seedComment(t, "resolved note")
	outdatedID := r.seedComment(t, "outdated note")
	if code, _, errs := r.run(t, "", "resolve", resolvedID, "--as", "Claude"); code != 0 {
		t.Fatalf("resolve failed: %s", errs)
	}
	// Resolve the outdated note too, so it stays in the outdated type even
	// though it is resolved.
	if code, _, errs := r.run(t, "", "resolve", outdatedID, "--as", "Claude"); code != 0 {
		t.Fatalf("resolve outdated failed: %s", errs)
	}
	// Move only the outdated note's quote: re-seed is keyed on the same
	// target line, so change the file line text to mark all three outdated?
	// Instead create the outdated comment by editing after seeding a fresh
	// commit-free comment on a different line is not possible here; modify
	// the working tree first and verify all three become outdated, then
	// revert to test open/resolved.
	os.WriteFile(filepath.Join(r.dir, "a.txt"), []byte("one\nTWO edited\n"), 0o644)

	ids := func(out string) []string {
		var items []cliComment
		if err := json.Unmarshal([]byte(out), &items); err != nil {
			t.Fatalf("json: %v (%q)", err, out)
		}
		var got []string
		for _, it := range items {
			got = append(got, it.ID)
		}
		return got
	}
	// All three are outdated now.
	code, out, errs := r.run(t, "", "list", "--status", "outdated", "--json")
	if code != 0 {
		t.Fatalf("outdated filter failed: %s", errs)
	}
	if got := ids(out); len(got) != 3 {
		t.Fatalf("outdated filter = %v, want 3", got)
	}
	if code, out, _ := r.run(t, "", "list", "--status", "open", "--json"); code != 0 || len(ids(out)) != 0 {
		t.Fatalf("open filter should be empty when all outdated: code=%d out=%q", code, out)
	}
	// Restore the line: open/resolved are distinguishable again.
	os.WriteFile(filepath.Join(r.dir, "a.txt"), []byte("one\nTWO\n"), 0o644)
	code, out, _ = r.run(t, "", "list", "--status", "open", "--json")
	if got := ids(out); code != 0 || len(got) != 1 || got[0] != openID {
		t.Fatalf("open filter = %v, want [%s]", got, openID)
	}
	code, out, _ = r.run(t, "", "list", "--status", "resolved", "--json")
	// The restored outdatedID was resolved while outdated, so it is active
	// resolved again now: both resolved comments match.
	resolvedGot := ids(out)
	if code != 0 || len(resolvedGot) != 2 || !containsID(resolvedGot, resolvedID) || !containsID(resolvedGot, outdatedID) {
		t.Fatalf("resolved filter = %v, want %s and %s", resolvedGot, resolvedID, outdatedID)
	}
	// Comma-separated and repeated forms union the types.
	code, out, _ = r.run(t, "", "list", "--status", "open,resolved", "--json")
	if got := ids(out); code != 0 || len(got) != 3 {
		t.Fatalf("multi status = %v, want 3", got)
	}
	code, out, _ = r.run(t, "", "list", "--status", "open", "--status", "resolved", "--json")
	if got := ids(out); code != 0 || len(got) != 3 {
		t.Fatalf("repeated --status = %v, want 3", got)
	}
	// Human-readable output also filters.
	code, out, _ = r.run(t, "", "list", "--status", "open")
	if code != 0 || !strings.Contains(out, openID) || strings.Contains(out, resolvedID) {
		t.Fatalf("text open filter = code %d out %q", code, out)
	}
	// Empty result keeps the scope line and says no comments.
	code, out, _ = r.run(t, "", "list", "--status", "outdated")
	if code != 0 || !strings.Contains(out, "scope:") || !strings.Contains(out, "no comments") {
		t.Fatalf("empty status text = code %d out %q", code, out)
	}
	// Unknown status value is rejected with exit 2.
	code, _, errs = r.run(t, "", "list", "--status", "bogus")
	if code != 2 || !strings.Contains(errs, "unknown --status") {
		t.Fatalf("unknown status: code=%d errs=%q", code, errs)
	}
	// Explicit scope without a derived range cannot classify status.
	code, _, errs = r.run(t, "", "list", "--scope", "master...feature/x", "--status", "open")
	if code != 1 || !strings.Contains(errs, "--status") {
		t.Fatalf("unknown-state status filter: code=%d errs=%q", code, errs)
	}
}

func containsID(ids []string, want string) bool {
	for _, id := range ids {
		if id == want {
			return true
		}
	}
	return false
}

func TestCommentCLIListStatusEmptyValueRejected(t *testing.T) {
	r := newCLIRepo(t)
	r.seedComment(t, "note")
	if code, _, errs := r.run(t, "", "list", "--status="); code != 2 || !strings.Contains(errs, "--status needs a value") {
		t.Fatalf("empty --status=: code=%d errs=%q", code, errs)
	}
	if code, _, errs := r.run(t, "", "list", "--status", " "); code != 2 {
		t.Fatalf("blank --status: code=%d errs=%q", code, errs)
	}
}

// TestCommentCLICommitAndCommitsScope guards --commit REF and --commits
// OLDEST..NEWEST derive the same commit/commits scopes the TUI uses and list
// comments stored under them.
func TestCommentCLICommitAndCommitsScope(t *testing.T) {
	r := newCLIRepo(t)
	// Create a second commit on feature/x so there are two commits to range.
	cmd := exec.Command("git", "commit", "-qam", "feature two")
	cmd.Dir = r.dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t",
		"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
	os.WriteFile(filepath.Join(r.dir, "a.txt"), []byte("one\nTHREE\n"), 0o644)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git commit: %v\n%s", err, out)
	}
	repo, err := discoverIn(r.dir)
	if err != nil {
		t.Fatal(err)
	}
	head := strings.TrimSpace(func() string {
		c := exec.Command("git", "rev-parse", "HEAD")
		c.Dir = r.dir
		out, _ := c.Output()
		return string(out)
	}())
	spec, err := deriveScopeRange(repo, "", "", "", head, "")
	if err != nil {
		t.Fatal(err)
	}
	if spec.kind != "commit" {
		t.Fatalf("--commit kind = %q, want commit", spec.kind)
	}
	db, err := store.Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	db.CreateComment(store.NewComment{
		Scope: spec.key, Mode: "two-dot", Kind: spec.kind, Base: spec.base,
		Path: "a.txt", New: 2, Quote: "THREE", Blob: repo.Fingerprint("", "a.txt"), Body: "commit note",
	}, store.Actor{Name: "ann", Source: comment.SourceHuman})
	db.Close()

	code, out, errOut := r.run(t, "", "list", "--commit", head)
	if code != 0 || !strings.Contains(out, "commit note") {
		t.Fatalf("list --commit: code=%d out=%q err=%q", code, out, errOut)
	}
	// --commits OLDEST..NEWEST covers both commits and uses the commits kind.
	oldest := strings.TrimSpace(func() string {
		c := exec.Command("git", "rev-parse", "HEAD~1")
		c.Dir = r.dir
		o, _ := c.Output()
		return string(o)
	}())
	rng, err := deriveScopeRange(repo, "", "", "", "", oldest+".."+head)
	if err != nil {
		t.Fatal(err)
	}
	if rng.kind != "commits" {
		t.Fatalf("--commits kind = %q, want commits", rng.kind)
	}
	code, out, errOut = r.run(t, "", "list", "--commits", oldest+".."+head)
	if code != 0 || !strings.Contains(out, "no comments") {
		t.Fatalf("list --commits should use its own scope: code=%d out=%q err=%q", code, out, errOut)
	}
	// Bad range syntax and conflicting flags fail.
	if code, _, _ := r.run(t, "", "list", "--commits", "nope"); code != 1 {
		t.Fatalf("bad --commits should exit 1, got %d", code)
	}
	if code, _, _ := r.run(t, "", "list", "--commits", oldest+"..."+head); code != 1 {
		t.Fatalf("three-dot --commits should exit 1, got %d", code)
	}
	if code, _, _ := r.run(t, "", "list", "--commit", head, "--commits", oldest+".."+head); code != 1 {
		t.Fatalf("conflicting flags should exit 1, got %d", code)
	}
}
