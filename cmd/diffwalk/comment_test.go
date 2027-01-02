package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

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

	// --head branch tip derives the same MR scope as the working tree.
	code, out, _ = r.run(t, "", "list", "--head", "feature/x", "--json")
	if code != 0 || !strings.Contains(out, id) {
		t.Fatalf("branch head list: code=%d out=%q", code, out)
	}

	// Unresolvable refs are rejected rather than producing a bogus scope.
	if code, _, errs := r.run(t, "", "list", "--head", "no-such-ref"); code == 0 || !strings.Contains(errs, "cannot resolve") {
		t.Fatalf("bad head: code=%d errs=%q", code, errs)
	}
	if code, _, errs := r.run(t, "", "list", "--base", "no-such-ref"); code == 0 || !strings.Contains(errs, "cannot resolve") {
		t.Fatalf("bad base: code=%d errs=%q", code, errs)
	}

	// A commit hash has no branch name, so it is a pinned commit and the
	// comparison falls back to a range key; the working-tree head is WT.
	commit := strings.TrimSpace(gitOut(t, r.dir, "rev-parse", "HEAD"))
	code, out, _ = r.run(t, "", "list", "--base", commit)
	if code != 0 || strings.Contains(out, " ... ") || strings.Contains(out, commit+"...") {
		t.Fatalf("pinned base should produce a range scope: code=%d out=%q", code, out)
	}
	if !strings.Contains(out, "scope: "+commit+"..WT") {
		t.Fatalf("pinned base scope must use the commit as base and WT head: code=%d out=%q", code, out)
	}

	// --head as a commit hash pins the head end to that commit instead of
	// silently falling back to the working tree.
	baseCommit := strings.TrimSpace(gitOut(t, r.dir, "rev-parse", "master"))
	code, out, _ = r.run(t, "", "list", "--base", "master", "--head", baseCommit)
	if code != 0 || strings.Contains(out, "WT") || !strings.Contains(out, baseCommit+".."+baseCommit) {
		t.Fatalf("commit head scope must resolve the commit, not the working tree: code=%d out=%q", code, out)
	}
	if code, out, _ = r.run(t, "", "list", "--base", commit, "--head", baseCommit); code != 0 || strings.Contains(out, "WT") || !strings.Contains(out, commit+".."+baseCommit) {
		t.Fatalf("commit pair scope must resolve both ends: code=%d out=%q", code, out)
	}

	// Branch names on both ends form the MR; a commit hash on one end has no
	// branch identity, so that pair stays a range key.
	if code, out, _ = r.run(t, "", "list", "--base", "master", "--head", "feature/x", "--json"); code != 0 || !strings.Contains(out, `"scope": "master...feature/x"`) {
		t.Fatalf("branch pair scope: code=%d out=%q", code, out)
	}

	// A detached HEAD working tree has no checked-out branch to form an MR
	// with; its key is a commit range ending in WT.
	run := func(args ...string) {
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
	head := strings.TrimSpace(gitOut(t, r.dir, "rev-parse", "HEAD"))
	run("checkout", "-q", "--detach", head)
	defer run("checkout", "-q", "feature/x")
	masterHash := strings.TrimSpace(gitOut(t, r.dir, "rev-parse", "master"))
	code, out, _ = r.run(t, "", "list")
	scopeLine, _, _ := strings.Cut(out, "\n")
	if code != 0 || scopeLine != "scope: "+masterHash+"..WT" {
		t.Fatalf("detached HEAD scope must be a commit range: code=%d out=%q", code, out)
	}
	if strings.Contains(out, id) {
		t.Fatalf("detached HEAD leaked MR comments: %q", out)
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
	// head line, so change the file line text to mark all three outdated?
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

func TestCommentCLIExportMatchesFormat(t *testing.T) {
	r := newCLIRepo(t)
	id := r.seedComment(t, "please fix")
	// Add a resolved comment that must be skipped by the default export.
	repo, err := discoverIn(r.dir)
	if err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	spec, err := deriveScope(repo, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	resolved, err := db.CreateComment(store.NewComment{
		Scope: spec.key, Mode: "two-dot", Kind: spec.kind, Base: spec.base,
		Path: "a.txt", New: 1, Quote: "one", Blob: repo.Fingerprint("", "a.txt"), Body: "done",
	}, store.Actor{Name: "ann", Source: comment.SourceHuman})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.SetResolved(resolved.ID, true, store.Actor{Name: "ann", Source: comment.SourceHuman}); err != nil {
		t.Fatal(err)
	}
	db.Close()

	code, out, errs := r.run(t, "", "export")
	if code != 0 {
		t.Fatalf("export: code=%d stderr=%q", code, errs)
	}
	if !strings.Contains(out, "# diffwalk review comments") || !strings.Contains(out, "["+id+"]") {
		t.Fatalf("export output missing header/id: %q", out)
	}
	if strings.Contains(out, "["+resolved.ID+"]") {
		t.Fatalf("resolved comment exported: %q", out)
	}
	if !strings.Contains(out, "list with: diffwalk comment list --scope "+spec.key) {
		t.Fatalf("export header missing list hint: %q", out)
	}

	// --out writes the same text to a file and confirms on stdout.
	outPath := filepath.Join(t.TempDir(), "comments.md")
	code, out2, errs := r.run(t, "", "export", "--out", outPath)
	if code != 0 {
		t.Fatalf("export --out: code=%d stderr=%q", code, errs)
	}
	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != out {
		t.Fatalf("file export differs from stdout:\nfile: %q\nstdout: %q", string(data), out)
	}
	if !strings.Contains(out2, outPath) {
		t.Fatalf("--out confirmation missing path: %q", out2)
	}

	// Unknown status -> exit 2.
	code, _, errs = r.run(t, "", "export", "--status", "bogus")
	if code != 2 || !strings.Contains(errs, "unknown --status") {
		t.Fatalf("bogus status: code=%d stderr=%q", code, errs)
	}
	// --status= (empty) -> exit 2.
	code, _, errs = r.run(t, "", "export", "--status=")
	if code != 2 || !strings.Contains(errs, "needs a value") {
		t.Fatalf("empty status: code=%d stderr=%q", code, errs)
	}
	// Export does not modify the database.
	db, err = store.Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if got := len(db.LoadComments(spec.key)["a.txt"]); got != 2 {
		t.Fatalf("export changed comment count: %d, want 2", got)
	}
}

func TestCommentCLIExportStatusFilterAndEmpty(t *testing.T) {
	r := newCLIRepo(t)
	// No comments: export prints the header and no bodies.
	code, out, errs := r.run(t, "", "export")
	if code != 0 {
		t.Fatalf("empty export: code=%d stderr=%q", code, errs)
	}
	if !strings.Contains(out, "comments: 0") {
		t.Fatalf("empty export output: %q", out)
	}
	id := r.seedComment(t, "fix")
	// --status resolved yields no bodies (resolved threads are skipped).
	code, out, errs = r.run(t, "", "export", "--status", "resolved")
	if code != 0 {
		t.Fatalf("resolved export: code=%d stderr=%q", code, errs)
	}
	if strings.Contains(out, "["+id+"]") {
		t.Fatalf("open comment exported under --status resolved: %q", out)
	}
	code, out, errs = r.run(t, "", "export", "--status", "open")
	if code != 0 || !strings.Contains(out, "["+id+"]") {
		t.Fatalf("open export: code=%d stderr=%q out=%q", code, errs, out)
	}
	// --scope from another repository still writes header with no comments.
	code, out, errs = r.run(t, "", "export", "--scope", "master...other")
	if code != 0 || !strings.Contains(out, "comments: 0") {
		t.Fatalf("other scope export: code=%d stderr=%q out=%q", code, errs, out)
	}
}

func TestCommentCLIExportScopeHeaderRefsAndOutDir(t *testing.T) {
	r := newCLIRepo(t)
	r.seedComment(t, "note")
	// --scope branch-pair key keeps the branch labels in the header.
	code, out, errs := r.run(t, "", "export", "--scope", "master...feature")
	if code != 0 {
		t.Fatalf("scope export: code=%d stderr=%q", code, errs)
	}
	if !strings.Contains(errs, "outdated state is unknown") {
		t.Fatalf("expected unknown-outdated warning, stderr=%q", errs)
	}
	if !strings.Contains(out, "base: master") || !strings.Contains(out, "head: feature") {
		t.Fatalf("scope header refs wrong: %q", out)
	}
	// 3dot prefix is stripped from the key before deriving labels.
	code, out, errs = r.run(t, "", "export", "--scope", "3dot:master...feature")
	if code != 0 {
		t.Fatalf("3dot scope export: code=%d stderr=%q", code, errs)
	}
	if !strings.Contains(out, "base: master") || !strings.Contains(out, "head: feature") {
		t.Fatalf("3dot scope header refs wrong: %q", out)
	}
	// Pinned commit range key uses short hashes.
	code, out, errs = r.run(t, "", "export", "--scope", "0123456789abcdef..abcdef0123456789")
	if code != 0 {
		t.Fatalf("range scope export: code=%d stderr=%q", code, errs)
	}
	if !strings.Contains(out, "base: 01234567") || !strings.Contains(out, "head: abcdef01") {
		t.Fatalf("range scope header refs wrong: %q", out)
	}
	// --out creates missing parent directories.
	nested := filepath.Join(t.TempDir(), "sub", "dir", "comments.md")
	code, _, errs = r.run(t, "", "export", "--out", nested)
	if code != 0 {
		t.Fatalf("nested --out: code=%d stderr=%q", code, errs)
	}
	if _, err := os.Stat(nested); err != nil {
		t.Fatalf("nested export file missing: %v", err)
	}
	// --status with unknown outdated state is rejected.
	code, _, errs = r.run(t, "", "export", "--scope", "master...feature", "--status", "open")
	if code != 1 || !strings.Contains(errs, "outdated state") {
		t.Fatalf("status with unknown outdated: code=%d stderr=%q", code, errs)
	}
}

func TestCommentCLIScopesEmptyAndArgs(t *testing.T) {
	r := newCLIRepo(t)
	code, out, errs := r.run(t, "", "scopes")
	if code != 0 || !strings.Contains(out, "no stored scopes") {
		t.Fatalf("empty scopes text: code=%d out=%q errs=%q", code, out, errs)
	}
	code, out, errs = r.run(t, "", "scopes", "--json")
	if code != 0 || strings.TrimSpace(out) != "[]" {
		t.Fatalf("empty scopes json: code=%d out=%q errs=%q", code, out, errs)
	}
	code, _, errs = r.run(t, "", "scopes", "--bogus")
	if code != 2 || !strings.Contains(errs, "unknown flag") {
		t.Fatalf("bogus flag: code=%d stderr=%q", code, errs)
	}
	code, _, errs = r.run(t, "", "scopes", "extra")
	if code != 2 || !strings.Contains(errs, "unexpected argument") {
		t.Fatalf("extra arg: code=%d stderr=%q", code, errs)
	}
}

func TestCommentCLIScopesListsOrderedScopes(t *testing.T) {
	r := newCLIRepo(t)
	firstID := r.seedComment(t, "first")
	t.Setenv("DIFFWALK_HOME", r.home)
	repo, err := discoverIn(r.dir)
	if err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	spec, err := deriveScope(repo, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	secondKey := "3dot:" + spec.key
	if _, err := db.CreateComment(store.NewComment{
		Scope: secondKey, Mode: "three-dot", Kind: "mr", Base: spec.base,
		Path: "a.txt", New: 2, Quote: "TWO", Blob: repo.Fingerprint("", "a.txt"), Body: "second",
	}, store.Actor{Name: "ann", Source: comment.SourceHuman}); err != nil {
		t.Fatal(err)
	}
	db.Close()

	// Same-millisecond writes order by key; sleep briefly so the 3dot scope
	// is deterministically the most recently updated one.
	time.Sleep(5 * time.Millisecond)
	code, out, errs := r.run(t, "", "scopes")
	if code != 0 {
		t.Fatalf("scopes text: code=%d stderr=%q", code, errs)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 2 {
		t.Fatalf("scopes text lines = %d: %q", len(lines), out)
	}
	// Newest update first: the 3dot scope was inserted last.
	if !strings.HasPrefix(lines[0], secondKey) || !strings.Contains(lines[0], "[mr]") || !strings.Contains(lines[0], "three-dot") || !strings.Contains(lines[0], "1 comment") {
		t.Fatalf("first scope line = %q", lines[0])
	}
	if !strings.HasPrefix(lines[1], spec.key) {
		t.Fatalf("second scope line = %q", lines[1])
	}
	if !strings.Contains(lines[0], "base "+spec.base[:8]) || !strings.Contains(lines[0], "updated ") {
		t.Fatalf("scope line missing base/updated: %q", lines[0])
	}

	code, out, errs = r.run(t, "", "scopes", "--json")
	if code != 0 {
		t.Fatalf("scopes json: code=%d stderr=%q", code, errs)
	}
	var items []cliScope
	if err := json.Unmarshal([]byte(out), &items); err != nil {
		t.Fatalf("scopes json invalid: %v\n%s", err, out)
	}
	if len(items) != 2 || items[0].Key != secondKey || items[0].Mode != "three-dot" || items[0].Kind != "mr" || items[0].Base != spec.base || items[0].Comments != 1 || items[0].UpdatedAt == "" {
		t.Fatalf("scopes json = %+v", items)
	}
	if items[1].Key != spec.key || items[1].Mode != "two-dot" || items[1].Kind != "mr" || items[1].Comments != 1 {
		t.Fatalf("second scopes json = %+v", items[1])
	}
	// JSON keys match the documented contract and updatedAt is RFC3339 UTC.
	var raw []map[string]any
	if err := json.Unmarshal([]byte(out), &raw); err != nil {
		t.Fatalf("scopes json shape: %v", err)
	}
	wantKeys := []string{"key", "mode", "kind", "base", "comments", "bookmarks", "marks", "updatedAt"}
	if len(raw[0]) != len(wantKeys) {
		t.Fatalf("scopes json keys = %v, want %v", raw[0], wantKeys)
	}
	for _, k := range wantKeys {
		if _, ok := raw[0][k]; !ok {
			t.Fatalf("scopes json missing key %q: %v", k, raw[0])
		}
	}
	if _, err := time.Parse(time.RFC3339, raw[0]["updatedAt"].(string)); err != nil {
		t.Fatalf("updatedAt not RFC3339: %v", err)
	}
	if _, err := time.Parse(time.RFC3339, raw[1]["updatedAt"].(string)); err != nil {
		t.Fatalf("updatedAt not RFC3339: %v", err)
	}
	// Read-only: listing twice keeps the same output and leaves the database
	// file untouched.
	dbFile := filepath.Join(r.home, "diffwalk.db")
	before, err := os.ReadFile(dbFile)
	if err != nil {
		t.Fatal(err)
	}
	beforeInfo, _ := os.Stat(dbFile)
	code, out2, _ := r.run(t, "", "scopes", "--json")
	if code != 0 || out2 != out {
		t.Fatalf("scopes changed after listing:\nfirst: %s\nsecond: %s", out, out2)
	}
	after, _ := os.ReadFile(dbFile)
	afterInfo, _ := os.Stat(dbFile)
	if !bytes.Equal(before, after) && afterInfo.ModTime() != beforeInfo.ModTime() {
		t.Fatal("scopes changed the database")
	}
	// Comment activity bumps the owning scope's updatedAt: reply to the older
	// two-dot scope and it moves to the top.
	if code, _, errs := r.run(t, "", "reply", firstID, "--as", "Claude", "--message", "ping"); code != 0 {
		t.Fatalf("reply failed: %d %q", code, errs)
	}
	time.Sleep(5 * time.Millisecond)
	code, out, errs = r.run(t, "", "scopes")
	if code != 0 || !strings.HasPrefix(out, spec.key+"  ") {
		t.Fatalf("scope order after reply: code=%d stderr=%q out=%q", code, errs, out)
	}
}

func TestCommentCLIListEmptyHintsStoredScopes(t *testing.T) {
	r := newCLIRepo(t)
	// New repo, no scopes: only "no comments".
	code, out, errs := r.run(t, "", "list")
	if code != 0 || !strings.Contains(out, "no comments") || strings.Contains(out, "stored scopes") {
		t.Fatalf("empty repo list: code=%d out=%q errs=%q", code, out, errs)
	}
	id := r.seedComment(t, "note")
	code, out, errs = r.run(t, "", "list", "--scope", "master...missing")
	if code != 0 || !strings.Contains(out, "no comments") {
		t.Fatalf("missing scope list: code=%d out=%q errs=%q", code, out, errs)
	}
	if !strings.Contains(out, "stored scopes: ") || !strings.Contains(out, "master...feature/x") || !strings.Contains(out, "diffwalk comment scopes") {
		t.Fatalf("missing stored scopes hint: %q", out)
	}
	// A status filter that empties a non-empty scope must not hint scopes.
	code, out, errs = r.run(t, "", "list", "--status", "outdated")
	if code != 0 || strings.Contains(out, "stored scopes") {
		t.Fatalf("filtered empty list should not hint: code=%d out=%q errs=%q", code, out, errs)
	}
	// The current scope itself (which has comments) is never echoed back.
	if code, _, _ := r.run(t, "", "resolve", id, "--as", "Claude"); code != 0 {
		t.Fatal("resolve failed")
	}
	code, out, _ = r.run(t, "", "list", "--scope", "master...missing")
	if code != 0 || !strings.Contains(out, "master...feature/x") {
		t.Fatalf("other scope with comment should be hinted: %q", out)
	}
	// JSON output stays [] for an empty selection.
	code, out, errs = r.run(t, "", "list", "--json", "--scope", "master...missing")
	if code != 0 || strings.TrimSpace(out) != "[]" {
		t.Fatalf("empty json list: code=%d out=%q errs=%q", code, out, errs)
	}
	// Non-empty list has no hint line.
	code, out, _ = r.run(t, "", "list")
	if code != 0 || strings.Contains(out, "stored scopes") {
		t.Fatalf("non-empty list should not hint: %q", out)
	}
	// More than three stored scopes truncates the hint with an ellipsis.
	t.Setenv("DIFFWALK_HOME", r.home)
	repo, err := discoverIn(r.dir)
	if err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"master...z1", "master...z2", "master...z3"} {
		if _, err := db.CreateComment(store.NewComment{
			Scope: k, Mode: "two-dot", Kind: "mr", Base: "b",
			Path: "a.txt", New: 2, Quote: "TWO", Blob: repo.Fingerprint("", "a.txt"), Body: k,
		}, store.Actor{Name: "ann", Source: comment.SourceHuman}); err != nil {
			t.Fatal(err)
		}
	}
	db.Close()
	code, out, errs = r.run(t, "", "list", "--scope", "master...missing")
	if code != 0 {
		t.Fatalf("many scopes list: code=%d errs=%q", code, errs)
	}
	var hint string
	for _, ln := range strings.Split(out, "\n") {
		if strings.HasPrefix(ln, "stored scopes:") {
			hint = ln
		}
	}
	if hint == "" || !strings.HasSuffix(strings.TrimSuffix(hint, " · run diffwalk comment scopes"), ", …") {
		t.Fatalf("hint should truncate after three keys: %q", hint)
	}
	if got := strings.Count(strings.SplitN(hint, " · run", 2)[0], "master..."); got != 3 {
		t.Fatalf("hint should list 3 keys, got %d: %q", got, hint)
	}
}

func TestCommentCLIListHintQuotesCommaScopeKeys(t *testing.T) {
	r := newCLIRepo(t)
	t.Setenv("DIFFWALK_HOME", r.home)
	repo, err := discoverIn(r.dir)
	if err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.CreateComment(store.NewComment{
		Scope: "master...a,b", Mode: "two-dot", Kind: "mr", Base: "b",
		Path: "a.txt", New: 2, Quote: "TWO", Blob: repo.Fingerprint("", "a.txt"), Body: "x",
	}, store.Actor{Name: "ann", Source: comment.SourceHuman}); err != nil {
		t.Fatal(err)
	}
	db.Close()
	code, out, errs := r.run(t, "", "list")
	if code != 0 || !strings.Contains(out, `stored scopes: "master...a,b" · run`) {
		t.Fatalf("comma scope hint not quoted: code=%d out=%q errs=%q", code, out, errs)
	}
}

func TestCommentCLIPathFilter(t *testing.T) {
	r := newCLIRepo(t)
	// Add dir/b.txt to the feature branch so comments can target two paths.
	os.MkdirAll(filepath.Join(r.dir, "dir"), 0o755)
	os.WriteFile(filepath.Join(r.dir, "dir", "b.txt"), []byte("bee\n"), 0o644)
	os.WriteFile(filepath.Join(r.dir, "dirty.txt"), []byte("dirt\n"), 0o644)
	for _, args := range [][]string{{"add", "-A"}, {"commit", "-qm", "more files"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = r.dir
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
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
	spec, err := deriveScope(repo, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	var aID, bID, dID string
	for _, item := range []struct {
		path, quote string
		dst         *string
	}{{"a.txt", "one", &aID}, {"dir/b.txt", "bee", &bID}, {"dirty.txt", "dirt", &dID}} {
		c, err := db.CreateComment(store.NewComment{
			Scope: spec.key, Mode: "two-dot", Kind: spec.kind, Base: spec.base,
			Path: item.path, New: 1, Quote: item.quote, Blob: repo.Fingerprint("", item.path), Body: "note on " + item.path,
		}, store.Actor{Name: "ann", Source: comment.SourceHuman})
		if err != nil {
			t.Fatal(err)
		}
		*item.dst = c.ID
	}
	db.Close()

	check := func(args []string, want, notWant []string) {
		t.Helper()
		code, out, errs := r.run(t, "", args...)
		if code != 0 {
			t.Fatalf("%v: code=%d stderr=%q", args, code, errs)
		}
		for _, w := range want {
			if !strings.Contains(out, w) {
				t.Fatalf("%v: output missing %q: %q", args, w, out)
			}
		}
		for _, nw := range notWant {
			if strings.Contains(out, nw) {
				t.Fatalf("%v: output should not contain %q: %q", args, nw, out)
			}
		}
	}
	check([]string{"list", "--path", "a.txt"}, []string{aID}, []string{bID, dID})
	check([]string{"list", "--path", "dir"}, []string{bID}, []string{aID, dID})
	check([]string{"list", "--path", "dir/"}, []string{bID}, []string{aID, dID})
	// A directory prefix must not match a sibling with the same text prefix.
	check([]string{"list", "--path", "dir"}, []string{bID}, []string{dID})
	check([]string{"list", "--path", "a.txt,dir"}, []string{aID, bID}, []string{dID})
	check([]string{"list", "--path", "a.txt", "--path", "dirty.txt"}, []string{aID, dID}, []string{bID})
	// JSON list respects the filter.
	code, out, errs := r.run(t, "", "list", "--json", "--path", "dir")
	if code != 0 {
		t.Fatalf("json path list: code=%d errs=%q", code, errs)
	}
	var items []cliComment
	if err := json.Unmarshal([]byte(out), &items); err != nil || len(items) != 1 || items[0].Path != "dir/b.txt" {
		t.Fatalf("json path list = %+v err=%v", items, err)
	}
	// No match: no stored-scopes hint, and export has a header with 0 comments.
	check([]string{"list", "--path", "missing.go"}, []string{"no comments"}, []string{"stored scopes", aID})
	code, out, errs = r.run(t, "", "export", "--path", "missing.go")
	if code != 0 || !strings.Contains(out, "comments: 0") || strings.Contains(out, "] new:") {
		t.Fatalf("export missing path: code=%d out=%q errs=%q", code, out, errs)
	}
	// Export filters to the requested path and combines with --status.
	code, out, errs = r.run(t, "", "export", "--path", "dir")
	if code != 0 || !strings.Contains(out, "["+bID+"]") || strings.Contains(out, "["+aID+"]") || !strings.Contains(out, "comments: 1") {
		t.Fatalf("export dir path: code=%d out=%q errs=%q", code, out, errs)
	}
	if code, _, _ := r.run(t, "", "resolve", aID, "--as", "Claude"); code != 0 {
		t.Fatal("resolve failed")
	}
	check([]string{"list", "--status", "open", "--path", "a.txt"}, nil, []string{aID})
	check([]string{"list", "--status", "open", "--path", "a.txt", "--path", "dir"}, []string{bID}, []string{aID, dID})
	// Normalized path forms match the same files.
	check([]string{"list", "--path", "dir//"}, []string{bID}, []string{aID, dID})
	check([]string{"list", "--path", "./dir/"}, []string{bID}, []string{aID, dID})
	// A root-only filter matches nothing and does not hint stored scopes.
	check([]string{"list", "--path", "/"}, []string{"no comments"}, []string{"stored scopes", aID})
	// Empty --path= and whitespace-only --path are rejected with exit code 2.
	for _, sub := range []string{"list", "export"} {
		for _, arg := range []string{"--path=", "--path=,", "--path= "} {
			code, _, errs := r.run(t, "", sub, arg)
			if code != 2 || !strings.Contains(errs, "--path needs a value") {
				t.Fatalf("%s %s: code=%d stderr=%q", sub, arg, code, errs)
			}
		}
	}
	// JSON list with a no-match path is [].
	code, out, _ = r.run(t, "", "list", "--json", "--path", "missing.go")
	if code != 0 || strings.TrimSpace(out) != "[]" {
		t.Fatalf("json no-match path: code=%d out=%q", code, out)
	}
}

func TestCommentCLIResolveManyAndAll(t *testing.T) {
	r := newCLIRepo(t)
	id1 := r.seedComment(t, "one")
	id2 := r.seedComment(t, "two")
	t.Logf("ids: %q %q", id1, id2)
	// Missing id rolls the whole batch back.
	code, _, errs := r.run(t, "", "resolve", id1, "missing", "--as", "Claude")
	if code != 1 || !strings.Contains(errs, "not found") || !strings.Contains(errs, "missing") || !strings.Contains(errs, "rolls back") {
		t.Fatalf("missing batch: code=%d stderr=%q", code, errs)
	}
	code, out, _ := r.run(t, "", "list", "--json")
	if code != 0 || strings.Contains(out, `"resolved": true`) {
		t.Fatalf("rollback failed: %q", out)
	}
	// Multiple ids (one comma-separated pair) resolve together.
	code, out, errs = r.run(t, "", "resolve", id1+","+id2, "--as", "Claude")
	if code != 0 {
		t.Fatalf("resolve many: code=%d stderr=%q", code, errs)
	}
	for _, id := range []string{id1, id2} {
		if !strings.Contains(out, id+" resolved by Claude") {
			t.Fatalf("resolve output missing %s: %q", id, out)
		}
	}
	// Check the derived outdated state of the seeded comments first; if the
	// fixture's comments are outdated, reopen --all would skip them by design.
	code, out, _ = r.run(t, "", "list", "--json", "--status", "outdated")
	if code != 0 || strings.TrimSpace(out) != "[]" {
		t.Fatalf("seeded comments unexpectedly outdated: %q", out)
	}
	code, out, _ = r.run(t, "", "list", "--json", "--status", "resolved")
	t.Logf("resolved before reopen: %s", out)
	code, out, _ = r.run(t, "", "list", "--json")
	t.Logf("all before reopen: %s", out)
	// --all reopen brings both back, JSON shape included.
	code, out, errs = r.run(t, "", "reopen", "--all", "--json", "--as", "Claude")
	if code != 0 {
		t.Fatalf("reopen all: code=%d stderr=%q", code, errs)
	}
	var res cliBulkResult
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("bulk json invalid: %v\n%s", err, out)
	}
	if res.Action != "reopened" || res.Count != 2 || len(res.IDs) != 2 || res.Scope == "" {
		t.Fatalf("bulk json = %+v", res)
	}
	// Running reopen --all again finds nothing.
	code, out, _ = r.run(t, "", "reopen", "--all", "--as", "Claude")
	if code != 0 || !strings.Contains(out, "no resolved comments") {
		t.Fatalf("reopen all empty: code=%d out=%q", code, out)
	}
	// resolve --all resolves the open comments and prints one line each.
	code, out, errs = r.run(t, "", "resolve", "--all", "--as", "Claude")
	if code != 0 || strings.Count(out, "resolved by Claude") != 2 {
		t.Fatalf("resolve all: code=%d out=%q stderr=%q", code, out, errs)
	}
	code, out, _ = r.run(t, "", "resolve", "--all", "--as", "Claude")
	if code != 0 || !strings.Contains(out, "no open comments") {
		t.Fatalf("resolve all empty: code=%d out=%q", code, out)
	}
	// --all with --json on empty scope returns an empty id list.
	code, out, _ = r.run(t, "", "resolve", "--all", "--json", "--as", "Claude")
	if code != 0 {
		t.Fatalf("resolve all empty json: code=%d", code)
	}
	var empty cliBulkResult
	if err := json.Unmarshal([]byte(out), &empty); err != nil || empty.Count != 0 || len(empty.IDs) != 0 || empty.Action != "resolved" {
		t.Fatalf("empty bulk json = %+v err=%v", empty, err)
	}
	// Mutually exclusive flags and missing ids/actor are usage errors.
	code, _, errs = r.run(t, "", "resolve", id1, "--all", "--as", "Claude")
	if code != 2 || !strings.Contains(errs, "mutually exclusive") {
		t.Fatalf("all+id: code=%d stderr=%q", code, errs)
	}
	code, _, errs = r.run(t, "", "resolve", "--as", "Claude")
	if code != 2 || !strings.Contains(errs, "at least one comment id") {
		t.Fatalf("no id: code=%d stderr=%q", code, errs)
	}
	code, _, errs = r.run(t, "", "resolve", id1)
	if code != 2 || !strings.Contains(errs, "--as") {
		t.Fatalf("no actor: code=%d stderr=%q", code, errs)
	}
	// --all with an explicit --scope has unknown outdated state and fails.
	code, _, errs = r.run(t, "", "resolve", "--all", "--scope", "master...other", "--as", "Claude")
	if code != 1 || !strings.Contains(errs, "explicit --scope") {
		t.Fatalf("all explicit scope: code=%d stderr=%q", code, errs)
	}
	// Explicit-id mode rejects scope flags instead of silently ignoring them.
	for _, flag := range []string{"--scope=x", "--base=master", "--head=feature/x", "--compare=three-dot"} {
		code, _, errs = r.run(t, "", "resolve", id1, flag, "--as", "Claude")
		if code != 2 || !strings.Contains(errs, "only applies with --all") {
			t.Fatalf("explicit id + %s: code=%d stderr=%q", flag, code, errs)
		}
	}
	// Explicit-id --json reports the common scope when all ids share one.
	code, out, errs = r.run(t, "", "resolve", id1, id2, "--json", "--as", "Claude")
	if code != 0 {
		t.Fatalf("resolve json: code=%d stderr=%q", code, errs)
	}
	var res2 cliBulkResult
	if err := json.Unmarshal([]byte(out), &res2); err != nil || res2.Scope == "" || res2.Count != 2 || res2.Action != "resolved" {
		t.Fatalf("explicit bulk json = %+v err=%v", res2, err)
	}
}

func TestCommentCLIBulkResolvePathFilter(t *testing.T) {
	r := newCLIRepo(t)
	os.MkdirAll(filepath.Join(r.dir, "dir"), 0o755)
	os.WriteFile(filepath.Join(r.dir, "dir", "b.txt"), []byte("bee\n"), 0o644)
	for _, args := range [][]string{{"add", "-A"}, {"commit", "-qm", "more files"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = r.dir
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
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
	spec, err := deriveScope(repo, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	var aID, bID string
	for _, item := range []struct {
		path, quote string
		dst         *string
	}{{"a.txt", "one", &aID}, {"dir/b.txt", "bee", &bID}} {
		c, err := db.CreateComment(store.NewComment{
			Scope: spec.key, Mode: "two-dot", Kind: spec.kind, Base: spec.base,
			Path: item.path, New: 1, Quote: item.quote, Blob: repo.Fingerprint("", item.path), Body: "note on " + item.path,
		}, store.Actor{Name: "ann", Source: comment.SourceHuman})
		if err != nil {
			t.Fatal(err)
		}
		*item.dst = c.ID
	}
	db.Close()

	state := func(id string) bool {
		t.Helper()
		code, out, errs := r.run(t, "", "show", id, "--json")
		if code != 0 {
			t.Fatalf("show %s: code=%d errs=%q", id, code, errs)
		}
		var cm cliComment
		if err := json.Unmarshal([]byte(out), &cm); err != nil {
			t.Fatalf("show json: %v", err)
		}
		return cm.Resolved
	}
	// --path dir resolves only the directory comment, normalizing the form.
	code, out, errs := r.run(t, "", "resolve", "--all", "--path", "./dir/", "--json", "--as", "Claude")
	if code != 0 {
		t.Fatalf("resolve --all --path dir: code=%d stderr=%q", code, errs)
	}
	var res cliBulkResult
	if err := json.Unmarshal([]byte(out), &res); err != nil || res.Count != 1 || len(res.IDs) != 1 || res.IDs[0] != bID {
		t.Fatalf("bulk resolve path json = %+v err=%v", res, err)
	}
	if !state(bID) || state(aID) {
		t.Fatalf("resolve --path dir state: a=%v b=%v", state(aID), state(bID))
	}
	// Reopen with comma-separated paths only touches the open-target set.
	code, out, errs = r.run(t, "", "reopen", "--all", "--path", "a.txt,dir", "--as", "Claude")
	if code != 0 || !strings.Contains(out, bID+" reopened by Claude") {
		t.Fatalf("reopen --all --path a.txt,dir: code=%d out=%q errs=%q", code, out, errs)
	}
	if state(bID) {
		t.Fatalf("reopen --path should reopen dir comment")
	}
	// No match: no change, empty message and empty JSON ids.
	code, out, _ = r.run(t, "", "resolve", "--all", "--path", "missing.go", "--as", "Claude")
	if code != 0 || !strings.Contains(out, "no open comments") {
		t.Fatalf("no-match resolve: code=%d out=%q", code, out)
	}
	if state(aID) || state(bID) {
		t.Fatalf("no-match resolve changed state")
	}
	// reopen --all --path missing prints its own empty message and JSON.
	code, out, _ = r.run(t, "", "reopen", "--all", "--path", "missing.go", "--as", "Claude")
	if code != 0 || !strings.Contains(out, "no resolved comments") {
		t.Fatalf("reopen no-match: code=%d out=%q", code, out)
	}
	code, out, _ = r.run(t, "", "reopen", "--all", "--path", "missing.go", "--json", "--as", "Claude")
	var emptyRes cliBulkResult
	if code != 0 || json.Unmarshal([]byte(out), &emptyRes) != nil || emptyRes.Count != 0 || len(emptyRes.IDs) != 0 || emptyRes.Action != "reopened" {
		t.Fatalf("reopen no-match json: code=%d out=%q", code, out)
	}
	// Reopen --all filtered to dir reopens only the dir comment via JSON.
	if code, _, _ := r.run(t, "", "resolve", bID, "--as", "Claude"); code != 0 {
		t.Fatal("resolve b failed")
	}
	code, out, errs = r.run(t, "", "reopen", "--all", "--path", "dir", "--json", "--as", "Claude")
	if code != 0 || json.Unmarshal([]byte(out), &res) != nil || res.Count != 1 || len(res.IDs) != 1 || res.IDs[0] != bID {
		t.Fatalf("reopen path json: code=%d out=%q errs=%q", code, out, errs)
	}
	// Empty --path= and explicit-id mode reject --path (flags validated first).
	code, _, errs = r.run(t, "", "resolve", "--all", "--path=", "--as", "Claude")
	if code != 2 || !strings.Contains(errs, "--path needs a value") {
		t.Fatalf("--path=: code=%d stderr=%q", code, errs)
	}
	for _, args := range [][]string{{"resolve", aID, "--path", "dir"}, {"resolve", aID, "--path="}, {"resolve", "--path", "dir"}} {
		code, _, errs = r.run(t, "", append(args, "--as", "Claude")...)
		if code != 2 || !strings.Contains(errs, "--path only applies with --all") {
			t.Fatalf("%v: code=%d stderr=%q", args, code, errs)
		}
	}
}

func TestCommentCLIListCount(t *testing.T) {
	r := newCLIRepo(t)
	code, out, errs := r.run(t, "", "list", "--count")
	if code != 0 || strings.TrimSpace(out) != "0 comments" {
		t.Fatalf("count empty: code=%d out=%q errs=%q", code, out, errs)
	}
	id1 := r.seedComment(t, "one")
	r.seedComment(t, "two")
	code, out, errs = r.run(t, "", "list", "--count")
	if code != 0 || strings.TrimSpace(out) != "2 comments" {
		t.Fatalf("count two: code=%d out=%q errs=%q", code, out, errs)
	}
	// --count --json prints the status breakdown object (see
	// comment_list_count_json_test.go); --jsonl stays mutually exclusive.
	code, out, errs = r.run(t, "", "list", "--count", "--json")
	if code != 0 || !strings.Contains(out, `"total": 2`) || !strings.Contains(out, `"open": 2`) {
		t.Fatalf("count+json: code=%d out=%q errs=%q", code, out, errs)
	}
	// 1 comment singular after resolving one and filtering by status.
	if code, _, _ := r.run(t, "", "resolve", id1, "--as", "Claude"); code != 0 {
		t.Fatal("resolve failed")
	}
	code, out, _ = r.run(t, "", "list", "--count", "--status", "open")
	if code != 0 || strings.TrimSpace(out) != "1 comment" {
		t.Fatalf("count open: code=%d out=%q", code, out)
	}
	// A path filter with no match still counts 0 and prints no scope hint.
	code, out, _ = r.run(t, "", "list", "--count", "--path", "missing.go")
	if code != 0 || strings.TrimSpace(out) != "0 comments" || strings.Contains(out, "stored scopes") {
		t.Fatalf("count path miss: code=%d out=%q", code, out)
	}
}

func TestCommentCLIExportJSON(t *testing.T) {
	r := newCLIRepo(t)
	id := r.seedComment(t, "please fix")
	code, md, errs := r.run(t, "", "export")
	if code != 0 {
		t.Fatalf("export md: code=%d stderr=%q", code, errs)
	}
	code, out, errs := r.run(t, "", "export", "--json")
	if code != 0 {
		t.Fatalf("export json: code=%d stderr=%q", code, errs)
	}
	var res cliExportResult
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("export json invalid: %v\n%s", err, out)
	}
	if res.Repo == "" || res.Scope == "" || res.Compare != "two-dot" || res.Count != 1 || len(res.IDs) != 1 || res.IDs[0] != id {
		t.Fatalf("export json = %+v", res)
	}
	if len(res.Comments) != 1 || res.Comments[0].ID != id || res.Comments[0].Path != "a.txt" || len(res.Comments[0].Messages) != 1 {
		t.Fatalf("export json comments = %+v", res.Comments)
	}
	if res.Text != md {
		t.Fatalf("export json text differs from markdown:\njson: %q\nmd:   %q", res.Text, md)
	}
	// Documented keys are present in the raw JSON.
	var raw map[string]any
	if err := json.Unmarshal([]byte(out), &raw); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"repo", "scope", "base", "head", "compare", "comments", "ids", "count", "text"} {
		if _, ok := raw[k]; !ok {
			t.Fatalf("export json missing key %q: %v", k, raw)
		}
	}
	// --out writes the same JSON atomically.
	outPath := filepath.Join(t.TempDir(), "out.json")
	code, confirm, errs := r.run(t, "", "export", "--json", "--out", outPath)
	if code != 0 || !strings.Contains(confirm, outPath) {
		t.Fatalf("export json --out: code=%d out=%q stderr=%q", code, confirm, errs)
	}
	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != out {
		t.Fatalf("out file differs from stdout json")
	}
	// Empty selection: count 0 and empty arrays (not null).
	code, out, _ = r.run(t, "", "export", "--json", "--path", "missing.go")
	if code != 0 {
		t.Fatalf("empty export json: code=%d", code)
	}
	if strings.Contains(out, `"comments": null`) || strings.Contains(out, `"ids": null`) || !strings.Contains(out, `"count": 0`) {
		t.Fatalf("empty export json shape: %q", out)
	}
	var empty cliExportResult
	if err := json.Unmarshal([]byte(out), &empty); err != nil || empty.Count != 0 || len(empty.IDs) != 0 || len(empty.Comments) != 0 {
		t.Fatalf("empty export json = %+v err=%v", empty, err)
	}
	// Markdown keeps skipping resolved threads, while --json reports the
	// status-filtered set (matching list --json --status resolved).
	if code, _, _ := r.run(t, "", "resolve", id, "--as", "Claude"); code != 0 {
		t.Fatal("resolve failed")
	}
	code, out, _ = r.run(t, "", "export", "--json", "--status", "resolved")
	if code != 0 {
		t.Fatalf("resolved export json: code=%d", code)
	}
	var resolvedRes cliExportResult
	if err := json.Unmarshal([]byte(out), &resolvedRes); err != nil || resolvedRes.Count != 1 || len(resolvedRes.IDs) != 1 || resolvedRes.IDs[0] != id {
		t.Fatalf("resolved export json = %+v err=%v", resolvedRes, err)
	}
	// The Markdown text for resolved-only still has no bodies.
	if strings.Contains(resolvedRes.Text, "### [") {
		t.Fatalf("resolved markdown text should skip resolved threads: %q", resolvedRes.Text)
	}
	// Default JSON export excludes the resolved comment (open set).
	code, out, _ = r.run(t, "", "export", "--json")
	if code != 0 {
		t.Fatalf("default export json: code=%d", code)
	}
	var openRes cliExportResult
	if err := json.Unmarshal([]byte(out), &openRes); err != nil || openRes.Count != 0 {
		t.Fatalf("default export json after resolve = %+v err=%v", openRes, err)
	}
}

func TestCommentCLIEdit(t *testing.T) {
	r := newCLIRepo(t)
	id := r.seedComment(t, "original root")
	if code, out, errs := r.run(t, "", "reply", id, "--as", "Claude", "--message", "a reply"); code != 0 {
		t.Fatalf("seed reply: code=%d out=%q errs=%q", code, out, errs)
	}
	// Edit replaces the root and keeps id, replies and the open state.
	code, out, errs := r.run(t, "", "edit", id, "--as", "Claude", "--message", "clarified root")
	if code != 0 || !strings.Contains(out, "edited "+id) || !strings.Contains(out, "(message 1, open)") {
		t.Fatalf("edit: code=%d out=%q errs=%q", code, out, errs)
	}
	_, out, _ = r.run(t, "", "show", id, "--json")
	var one cliComment
	if err := json.Unmarshal([]byte(out), &one); err != nil {
		t.Fatal(err)
	}
	if one.ID != id || one.Path != "a.txt" || one.New != 2 || one.Quote != "TWO" {
		t.Fatalf("edit changed anchor: %+v", one)
	}
	if len(one.Messages) != 2 || one.Messages[0].Body != "clarified root" || one.Messages[1].Body != "a reply" {
		t.Fatalf("edit messages = %+v", one.Messages)
	}
	if one.Messages[0].Author != "ann" || one.Messages[0].Source != "human" {
		t.Fatalf("edit changed root author: %+v", one.Messages[0])
	}
	// A resolved comment keeps its resolved state and reports it.
	if code, _, _ := r.run(t, "", "resolve", id, "--as", "Claude"); code != 0 {
		t.Fatal("resolve failed")
	}
	code, out, _ = r.run(t, "", "edit", id, "--as", "Claude", "--message", "second pass")
	if code != 0 || !strings.Contains(out, "(message 1, resolved)") {
		t.Fatalf("edit resolved: code=%d out=%q", code, out)
	}
	code, out, errs = r.run(t, "", "show", id, "--json")
	if code != 0 {
		t.Fatalf("show after edit: code=%d errs=%q", code, errs)
	}
	if err := json.Unmarshal([]byte(out), &one); err != nil {
		t.Fatalf("show json after edit: %v", err)
	}
	if !one.Resolved || one.ResolvedBy != "Claude" || one.Messages[0].Body != "second pass" || len(one.Messages) != 2 {
		t.Fatalf("edit after resolve = %+v", one)
	}
	// --message - reads stdin and trims surrounding whitespace.
	code, out, _ = r.run(t, "\n  multi\nline\n\n", "edit", id, "--as", "Claude", "--message", "-")
	if code != 0 || !strings.Contains(out, "edited "+id) {
		t.Fatalf("edit stdin: code=%d out=%q", code, out)
	}
	code, out, errs = r.run(t, "", "show", id, "--json")
	if code != 0 {
		t.Fatalf("show after stdin edit: code=%d errs=%q", code, errs)
	}
	if err := json.Unmarshal([]byte(out), &one); err != nil {
		t.Fatalf("show json after stdin edit: %v", err)
	}
	if one.Messages[0].Body != "multi\nline" {
		t.Fatalf("edit stdin body = %q", one.Messages[0].Body)
	}
	// Usage and lookup errors.
	if code, _, errs := r.run(t, "", "edit", id, "--message", "x"); code != 2 || !strings.Contains(errs, "--as") {
		t.Fatalf("edit without --as: code=%d errs=%q", code, errs)
	}
	if code, _, errs := r.run(t, "", "edit", id, "--as", "Claude"); code != 2 || !strings.Contains(errs, "--message is required") {
		t.Fatalf("edit without --message: code=%d errs=%q", code, errs)
	}
	if code, _, errs := r.run(t, "", "edit", id, "--as", "Claude", "--message", "   "); code != 2 || !strings.Contains(errs, "empty") {
		t.Fatalf("edit empty message: code=%d errs=%q", code, errs)
	}
	if code, _, _ := r.run(t, "", "edit", "--as", "Claude", "--message", "x"); code != 2 {
		t.Fatalf("edit without id: code=%d", code)
	}
	if code, _, _ := r.run(t, "", "edit", id, "extra", "--as", "Claude", "--message", "x"); code != 2 {
		t.Fatalf("edit extra arg: code=%d", code)
	}
	if code, _, errs := r.run(t, "", "edit", "cnotexist", "--as", "Claude", "--message", "x"); code != 1 || !strings.Contains(errs, "not found") {
		t.Fatalf("edit unknown id: code=%d errs=%q", code, errs)
	}
	// Editing counts as scope activity: the edited scope moves back to the
	// front of the scopes list after another scope was touched later.
	t.Setenv("DIFFWALK_HOME", r.home)
	repo, err := discoverIn(r.dir)
	if err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	spec, err := deriveScope(repo, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	otherKey := "3dot:" + spec.key
	if _, err := db.CreateComment(store.NewComment{
		Scope: otherKey, Mode: "three-dot", Kind: "mr", Base: spec.base,
		Path: "a.txt", New: 2, Quote: "TWO", Blob: repo.Fingerprint("", "a.txt"), Body: "other",
	}, store.Actor{Name: "ann", Source: comment.SourceHuman}); err != nil {
		t.Fatal(err)
	}
	db.Close()
	_, out, _ = r.run(t, "", "scopes")
	if lines := strings.Split(strings.TrimSpace(out), "\n"); len(lines) != 2 || !strings.HasPrefix(lines[0], otherKey) {
		t.Fatalf("setup: other scope should be newest: %q", out)
	}
	time.Sleep(5 * time.Millisecond)
	if code, _, errs := r.run(t, "", "edit", id, "--as", "Claude", "--message", "touch activity"); code != 0 {
		t.Fatalf("edit activity failed: %d %q", code, errs)
	}
	_, out, _ = r.run(t, "", "scopes")
	if lines := strings.Split(strings.TrimSpace(out), "\n"); len(lines) != 2 || !strings.HasPrefix(lines[0], spec.key) {
		t.Fatalf("edit did not touch the scope activity time: %q", out)
	}
}

func (r cliRepo) seedCommentAs(t *testing.T, actor store.Actor, path string, body string) string {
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
	line, quote := 2, "TWO"
	if path != "a.txt" {
		line, quote = 1, "one"
	}
	c, err := db.CreateComment(store.NewComment{
		Scope: spec.key, Mode: "two-dot", Kind: spec.kind, Base: spec.base,
		Path: path, New: line, Quote: quote, Blob: repo.Fingerprint("", path), Body: body,
	}, actor)
	if err != nil {
		t.Fatal(err)
	}
	return c.ID
}

func TestCommentCLIAuthorFilter(t *testing.T) {
	r := newCLIRepo(t)
	// A second directory file so --path can be combined with --author.
	os.MkdirAll(filepath.Join(r.dir, "dir"), 0o755)
	os.WriteFile(filepath.Join(r.dir, "dir/b.txt"), []byte("one\n"), 0o644)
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
	runGit("add", "-A", "dir/b.txt")
	runGit("commit", "-qm", "add dir/b")

	ann := store.Actor{Name: "ann", Source: comment.SourceHuman}
	claude := store.Actor{Name: "Claude", Source: comment.SourceClaude}
	annID := r.seedCommentAs(t, ann, "a.txt", "ann note")
	claudeID := r.seedCommentAs(t, claude, "a.txt", "claude note")
	dirClaudeID := r.seedCommentAs(t, claude, "dir/b.txt", "claude dir note")
	// One reply by Claude on ann's thread must not make ann's comment match
	// the Claude author filter: the filter reads the root author only.
	if code, _, errs := r.run(t, "", "reply", annID, "--as", "Claude", "--message", "reply"); code != 0 {
		t.Fatalf("seed reply: %d %q", code, errs)
	}

	idsOf := func(out string) []string {
		var items []cliComment
		if err := json.Unmarshal([]byte(out), &items); err != nil {
			t.Fatalf("invalid json: %v\n%s", err, out)
		}
		ids := make([]string, 0, len(items))
		for _, it := range items {
			ids = append(ids, it.ID)
		}
		return ids
	}
	sameSet := func(got []string, want ...string) bool {
		if len(got) != len(want) {
			return false
		}
		for _, w := range want {
			found := false
			for _, g := range got {
				if g == w {
					found = true
					break
				}
			}
			if !found {
				return false
			}
		}
		return true
	}

	// Case-insensitive root-author filtering.
	for _, a := range []string{"Claude", "claude", "CLAUDE"} {
		code, out, errs := r.run(t, "", "list", "--json", "--author", a)
		if code != 0 {
			t.Fatalf("list --author %s: %d %q", a, code, errs)
		}
		if got := idsOf(out); !sameSet(got, claudeID, dirClaudeID) {
			t.Fatalf("list --author %s ids = %v, want [%s %s]", a, got, claudeID, dirClaudeID)
		}
	}
	// Repeatable author flags union.
	code, out, errs := r.run(t, "", "list", "--json", "--author", "ann", "--author", "Claude")
	if code != 0 || !sameSet(idsOf(out), annID, claudeID, dirClaudeID) {
		t.Fatalf("repeat authors ids = %v errs=%q", idsOf(out), errs)
	}
	// An author name containing a comma stays one name (no comma splitting).
	commaID := r.seedCommentAs(t, store.Actor{Name: "Doe, John", Source: comment.SourceHuman}, "a.txt", "comma name")
	code, out, errs = r.run(t, "", "list", "--json", "--author", "Doe, John")
	if code != 0 || !sameSet(idsOf(out), commaID) {
		t.Fatalf("comma-name author ids = %v errs=%q", idsOf(out), errs)
	}
	code, out, errs = r.run(t, "", "list", "--json", "--author", "ann,Claude")
	if code != 0 || len(idsOf(out)) != 0 {
		t.Fatalf("comma-separated value must be a single unmatched name: %v errs=%q", idsOf(out), errs)
	}
	if code, _, _ := r.run(t, "", "delete", commaID, "--as", "Claude"); code != 0 {
		t.Fatal("delete commaID failed")
	}
	// Text output mirrors the filter.
	code, out, _ = r.run(t, "", "list", "--author", "ann")
	if code != 0 || !strings.Contains(out, annID) || strings.Contains(out, claudeID) {
		t.Fatalf("list text --author ann = %q", out)
	}
	// Combined with --path and --status (AND).
	code, out, _ = r.run(t, "", "list", "--json", "--author", "Claude", "--path", "dir")
	if code != 0 || !sameSet(idsOf(out), dirClaudeID) {
		t.Fatalf("author+path ids = %v", idsOf(out))
	}
	if code, _, _ := r.run(t, "", "resolve", claudeID, "--as", "Claude"); code != 0 {
		t.Fatal("resolve failed")
	}
	code, out, _ = r.run(t, "", "list", "--json", "--author", "Claude", "--status", "open")
	if code != 0 || !sameSet(idsOf(out), dirClaudeID) {
		t.Fatalf("author+status open ids = %v", idsOf(out))
	}
	code, out, _ = r.run(t, "", "list", "--json", "--author", "Claude", "--status", "resolved")
	if code != 0 || !sameSet(idsOf(out), claudeID) {
		t.Fatalf("author+status resolved ids = %v", idsOf(out))
	}
	// Reopen so the export checks below see Claude's open comments.
	if code, _, errs := r.run(t, "", "reopen", claudeID, "--as", "Claude"); code != 0 {
		t.Fatalf("reopen claudeID: %d %q", code, errs)
	}
	// No match: no stored-scopes hint, even though another populated scope
	// exists (seed one so the hint would otherwise appear).
	t.Setenv("DIFFWALK_HOME", r.home)
	repo, err := discoverIn(r.dir)
	if err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	spec, err := deriveScope(repo, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	otherKey := "3dot:" + spec.key
	if _, err := db.CreateComment(store.NewComment{
		Scope: otherKey, Mode: "three-dot", Kind: "mr", Base: spec.base,
		Path: "a.txt", New: 2, Quote: "TWO", Blob: repo.Fingerprint("", "a.txt"), Body: "other scope",
	}, ann); err != nil {
		t.Fatal(err)
	}
	db.Close()
	// Sanity: the hint does appear for an unfiltered miss with the seeded scope.
	if _, hintOut, _ := r.run(t, "", "list", "--scope", "missing...key"); !strings.Contains(hintOut, "stored scopes") {
		t.Fatalf("setup: expected stored scopes hint for another scope, got %q", hintOut)
	}
	code, out, errs = r.run(t, "", "list", "--author", "nobody")
	if code != 0 || !strings.Contains(out, "no comments") || strings.Contains(out, "stored scopes") {
		t.Fatalf("author miss: code=%d out=%q errs=%q", code, out, errs)
	}
	code, out, _ = r.run(t, "", "list", "--json", "--author", "nobody")
	if code != 0 || strings.TrimSpace(out) != "[]" {
		t.Fatalf("author miss json: code=%d out=%q", code, out)
	}
	// Empty values rejected.
	if code, _, errs := r.run(t, "", "list", "--author="); code != 2 || !strings.Contains(errs, "--author needs a value") {
		t.Fatalf("list --author=: code=%d errs=%q", code, errs)
	}
	if code, _, _ := r.run(t, "", "export", "--author="); code != 2 {
		t.Fatalf("export --author=: code=%d", code)
	}
	for _, blank := range []string{"", " ", " , "} {
		if code, _, errs := r.run(t, "", "list", "--author", blank); code != 2 || !strings.Contains(errs, "--author needs a value") {
			t.Fatalf("list --author %q: code=%d errs=%q", blank, code, errs)
		}
	}
	if code, _, errs := r.run(t, "", "export", "--author", " , "); code != 2 || !strings.Contains(errs, "--author needs a value") {
		t.Fatalf("export --author blank: code=%d errs=%q", code, errs)
	}
	// export text and JSON honour the author filter.
	code, md, errs := r.run(t, "", "export", "--author", "Claude")
	if code != 0 || !strings.Contains(md, claudeID) || strings.Contains(md, annID) {
		t.Fatalf("export --author Claude: code=%d errs=%q md=%q", code, errs, md)
	}
	code, out, errs = r.run(t, "", "export", "--json", "--author", "Claude")
	if code != 0 {
		t.Fatalf("export json --author: code=%d errs=%q", code, errs)
	}
	var res cliExportResult
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatal(err)
	}
	if res.Count != 2 || !sameSet(res.IDs, claudeID, dirClaudeID) || res.Text != md {
		t.Fatalf("export json --author = %+v", res)
	}
	// export no match: header only.
	code, md, _ = r.run(t, "", "export", "--author", "nobody")
	if code != 0 || !strings.Contains(md, "comments: 0") || strings.Contains(md, "### [") {
		t.Fatalf("export author miss: code=%d md=%q", code, md)
	}
	// resolve --all --author narrows the batch.
	if code, _, errs := r.run(t, "", "resolve", "--all", "--author", "Claude", "--as", "Claude"); code != 0 {
		t.Fatalf("resolve --all --author: %d %q", code, errs)
	}
	_, out, _ = r.run(t, "", "show", annID, "--json")
	var one cliComment
	if err := json.Unmarshal([]byte(out), &one); err != nil {
		t.Fatal(err)
	}
	if one.Resolved {
		t.Fatal("resolve --all --author Claude resolved ann's comment")
	}
	_, out, _ = r.run(t, "", "show", claudeID, "--json")
	json.Unmarshal([]byte(out), &one)
	if !one.Resolved || one.ResolvedBy != "Claude" {
		t.Fatalf("claudeID after resolve --all --author: %+v", one)
	}
	// reopen --all --author narrows the reopen batch too.
	code, out, errs = r.run(t, "", "reopen", "--all", "--author", "Claude", "--json", "--as", "Claude")
	if code != 0 {
		t.Fatalf("reopen --all --author: %d %q", code, errs)
	}
	var bulk cliBulkResult
	if err := json.Unmarshal([]byte(out), &bulk); err != nil {
		t.Fatalf("reopen bulk json: %v\n%s", err, out)
	}
	if bulk.Action != "reopened" || bulk.Count != 2 || !sameSet(bulk.IDs, claudeID, dirClaudeID) {
		t.Fatalf("reopen --all --author json = %+v", bulk)
	}
	_, out, _ = r.run(t, "", "list", "--json", "--author", "Claude", "--status", "open")
	if got := idsOf(out); !sameSet(got, claudeID, dirClaudeID) {
		t.Fatalf("claude open after reopen --all --author = %v", got)
	}
	// Explicit-id mode rejects --author; --all empty value rejected.
	if code, _, errs := r.run(t, "", "resolve", annID, "--author", "ann", "--as", "Claude"); code != 2 || !strings.Contains(errs, "--author only applies with --all") {
		t.Fatalf("explicit-id --author: code=%d errs=%q", code, errs)
	}
	if code, _, errs := r.run(t, "", "reopen", annID, "--author", "ann", "--as", "Claude"); code != 2 || !strings.Contains(errs, "--author only applies with --all") {
		t.Fatalf("explicit-id reopen --author: code=%d errs=%q", code, errs)
	}
	if code, _, errs := r.run(t, "", "resolve", "--all", "--author=", "--as", "Claude"); code != 2 || !strings.Contains(errs, "--author needs a value") {
		t.Fatalf("resolve --all --author=: code=%d errs=%q", code, errs)
	}
}

func TestCommentCLISummary(t *testing.T) {
	r := newCLIRepo(t)
	// Empty scope: text and JSON.
	code, out, errs := r.run(t, "", "summary")
	if code != 0 || !strings.Contains(out, "scope: master...feature/x") || !strings.Contains(out, "total: 0 (open 0, resolved 0, outdated 0)") {
		t.Fatalf("empty summary: code=%d out=%q errs=%q", code, out, errs)
	}
	code, out, errs = r.run(t, "", "summary", "--json")
	if code != 0 {
		t.Fatalf("empty summary json: code=%d errs=%q", code, errs)
	}
	var sum cliSummary
	if err := json.Unmarshal([]byte(out), &sum); err != nil {
		t.Fatalf("summary json invalid: %v\n%s", err, out)
	}
	if sum.Scope != "master...feature/x" || sum.Compare != "two-dot" || !sum.OutdatedKnown || sum.Counts != (cliCounts{}) || sum.Paths == nil || len(sum.Paths) != 0 {
		t.Fatalf("empty summary json = %+v (raw %s)", sum, out)
	}
	if !strings.Contains(out, `"paths": []`) {
		t.Fatalf("empty paths must encode as []: %s", out)
	}

	// Two files: a.txt has open + resolved, dir/b.txt has one open.
	os.MkdirAll(filepath.Join(r.dir, "dir"), 0o755)
	os.WriteFile(filepath.Join(r.dir, "dir/b.txt"), []byte("one\n"), 0o644)
	cmd := exec.Command("git", "add", "-A", "dir/b.txt")
	cmd.Dir = r.dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
	if outb, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git add: %v\n%s", err, outb)
	}
	cmd = exec.Command("git", "commit", "-qm", "add dir/b")
	cmd.Dir = r.dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
	if outb, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git commit: %v\n%s", err, outb)
	}
	anchor := store.Actor{Name: "ann", Source: comment.SourceHuman}
	t.Setenv("DIFFWALK_HOME", r.home)
	repo, err := discoverIn(r.dir)
	if err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	spec, err := deriveScope(repo, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	seed := func(path string, line int, quote, body string) string {
		t.Helper()
		c, err := db.CreateComment(store.NewComment{
			Scope: spec.key, Mode: "two-dot", Kind: spec.kind, Base: spec.base,
			Path: path, New: line, Quote: quote, Blob: repo.Fingerprint("", path), Body: body,
		}, anchor)
		if err != nil {
			t.Fatal(err)
		}
		return c.ID
	}
	seed("a.txt", 2, "TWO", "open a")
	resolvedID := seed("a.txt", 1, "one", "resolved a")
	if _, err := db.SetResolved(resolvedID, true, anchor); err != nil {
		t.Fatal(err)
	}
	seed("dir/b.txt", 1, "one", "open b")
	db.Close()

	code, out, errs = r.run(t, "", "summary")
	if code != 0 {
		t.Fatalf("summary text: code=%d errs=%q", code, errs)
	}
	wantLines := []string{
		"scope: master...feature/x",
		"total: 3 (open 2, resolved 1, outdated 0)",
		"a.txt  total 2 · open 1 · resolved 1 · outdated 0",
		"dir/b.txt  total 1 · open 1 · resolved 0 · outdated 0",
	}
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != len(wantLines) {
		t.Fatalf("summary lines = %q", lines)
	}
	for i, w := range wantLines {
		if lines[i] != w {
			t.Fatalf("summary line %d = %q, want %q", i, lines[i], w)
		}
	}
	code, out, errs = r.run(t, "", "summary", "--json")
	if code != 0 {
		t.Fatalf("summary json: code=%d errs=%q", code, errs)
	}
	if err := json.Unmarshal([]byte(out), &sum); err != nil {
		t.Fatal(err)
	}
	if sum.Repo == "" || sum.Base != "master" || sum.Head != "working tree" || !sum.OutdatedKnown {
		t.Fatalf("summary json header = %+v", sum)
	}
	if sum.Counts != (cliCounts{Total: 3, Open: 2, Resolved: 1, Outdated: 0}) {
		t.Fatalf("summary counts = %+v", sum.Counts)
	}
	if len(sum.Paths) != 2 || sum.Paths[0] != (cliPathCounts{Path: "a.txt", Total: 2, Open: 1, Resolved: 1}) || sum.Paths[1] != (cliPathCounts{Path: "dir/b.txt", Total: 1, Open: 1}) {
		t.Fatalf("summary paths = %+v", sum.Paths)
	}
	// Raw JSON keys are all present.
	var raw map[string]any
	if err := json.Unmarshal([]byte(out), &raw); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"repo", "scope", "base", "head", "compare", "outdatedKnown", "counts", "paths"} {
		if _, ok := raw[k]; !ok {
			t.Fatalf("summary json missing key %q: %v", k, raw)
		}
	}

	// Commit an edited a.txt: the head-side blob changes, so both a.txt
	// comments (open and resolved) become outdated while dir/b.txt stays open.
	os.WriteFile(filepath.Join(r.dir, "a.txt"), []byte("one\nTWO edited\n"), 0o644)
	for _, args := range [][]string{{"add", "a.txt"}, {"commit", "-qm", "edit a"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = r.dir
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if outb, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, outb)
		}
	}
	code, out, errs = r.run(t, "", "summary", "--json")
	if code != 0 {
		t.Fatalf("summary after edit: code=%d errs=%q", code, errs)
	}
	var sumEdited cliSummary
	if err := json.Unmarshal([]byte(out), &sumEdited); err != nil {
		t.Fatalf("summary json after edit: %v\n%s", err, out)
	}
	sum = sumEdited
	if len(sum.Paths) != 2 {
		t.Fatalf("summary paths after edit = %+v", sum.Paths)
	}
	if sum.Counts != (cliCounts{Total: 3, Open: 1, Resolved: 0, Outdated: 2}) {
		t.Fatalf("summary outdated counts = %+v", sum.Counts)
	}
	if sum.Paths[0] != (cliPathCounts{Path: "a.txt", Total: 2, Open: 0, Resolved: 0, Outdated: 2}) {
		t.Fatalf("summary outdated a.txt = %+v", sum.Paths[0])
	}
	// Explicit --scope with unknown outdated state: outdated counts as 0 and
	// the text/JSON mark it unknown.
	code, out, errs = r.run(t, "", "summary", "--scope", spec.key)
	if code != 0 || !strings.Contains(out, "outdated unknown") || !strings.Contains(out, "total: 3 (open 2, resolved 1)") {
		t.Fatalf("summary unknown outdated text: code=%d out=%q errs=%q", code, out, errs)
	}
	code, out, errs = r.run(t, "", "summary", "--scope", spec.key, "--json")
	if code != 0 {
		t.Fatalf("summary --scope json: code=%d errs=%q", code, errs)
	}
	if err := json.Unmarshal([]byte(out), &sum); err != nil {
		t.Fatalf("summary --scope json: %v\n%s", err, out)
	}
	if sum.OutdatedKnown || sum.Counts != (cliCounts{Total: 3, Open: 2, Resolved: 1, Outdated: 0}) {
		t.Fatalf("summary unknown outdated json = %+v", sum)
	}

	// Extra positional argument is a usage error.
	if code, _, errs := r.run(t, "", "summary", "extra"); code != 2 || !strings.Contains(errs, "unexpected argument") {
		t.Fatalf("summary extra arg: code=%d errs=%q", code, errs)
	}
	// Summary does not modify the database.
	dbFile := filepath.Join(r.home, "diffwalk.db")
	before, err := os.ReadFile(dbFile)
	if err != nil {
		t.Fatal(err)
	}
	beforeInfo, _ := os.Stat(dbFile)
	r.run(t, "", "summary")
	r.run(t, "", "summary", "--json")
	r.run(t, "", "summary", "--scope", spec.key, "--json")
	after, err := os.ReadFile(dbFile)
	if err != nil {
		t.Fatal(err)
	}
	afterInfo, err := os.Stat(dbFile)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) || afterInfo.ModTime() != beforeInfo.ModTime() || afterInfo.Size() != beforeInfo.Size() {
		t.Fatal("summary changed the database file")
	}
}

func TestCommentCLIExportIncludeResolved(t *testing.T) {
	r := newCLIRepo(t)
	openID := r.seedComment(t, "open note")
	resolvedID := r.seedComment(t, "resolved note")
	if code, _, errs := r.run(t, "", "resolve", resolvedID, "--as", "Claude"); code != 0 {
		t.Fatalf("resolve seed: %d %q", code, errs)
	}
	// Default export keeps skipping resolved threads.
	code, md, errs := r.run(t, "", "export")
	if code != 0 || !strings.Contains(md, "comments: 1") || !strings.Contains(md, openID) || strings.Contains(md, resolvedID) {
		t.Fatalf("default export: code=%d errs=%q md=%q", code, errs, md)
	}
	// --include-resolved pulls resolved threads into the default set and body.
	code, inc, errs := r.run(t, "", "export", "--include-resolved")
	if code != 0 || errs != "" {
		t.Fatalf("include-resolved export: code=%d errs=%q", code, errs)
	}
	if !strings.Contains(inc, "comments: 2") || !strings.Contains(inc, openID) || !strings.Contains(inc, resolvedID) || !strings.Contains(inc, "resolved note") {
		t.Fatalf("include-resolved md = %q", inc)
	}
	// JSON mirrors the same set and text.
	code, out, errs := r.run(t, "", "export", "--json", "--include-resolved")
	if code != 0 || errs != "" {
		t.Fatalf("include-resolved json: code=%d errs=%q", code, errs)
	}
	var res cliExportResult
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("json: %v\n%s", err, out)
	}
	if res.Count != 2 || len(res.IDs) != 2 || res.Text != inc {
		t.Fatalf("include-resolved json = %+v", res)
	}
	// --out writes the same body.
	outPath := filepath.Join(t.TempDir(), "out.md")
	code, confirm, errs := r.run(t, "", "export", "--include-resolved", "--out", outPath)
	if code != 0 || !strings.Contains(confirm, outPath) || errs != "" {
		t.Fatalf("include-resolved --out: code=%d out=%q errs=%q", code, confirm, errs)
	}
	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != inc {
		t.Fatalf("out file differs from stdout")
	}
	// --status open ignores --include-resolved for selection.
	code, openOnly, _ := r.run(t, "", "export", "--status", "open", "--include-resolved")
	if code != 0 || strings.Contains(openOnly, resolvedID) || !strings.Contains(openOnly, openID) {
		t.Fatalf("status open include-resolved md = %q", openOnly)
	}
	// --status resolved without the flag: header only + stderr notice.
	code, hdrOnly, errs := r.run(t, "", "export", "--status", "resolved")
	if code != 0 || !strings.Contains(hdrOnly, "scope: master...feature/x") || strings.Contains(hdrOnly, "### [") {
		t.Fatalf("status resolved md: code=%d out=%q", code, hdrOnly)
	}
	if !strings.Contains(errs, "resolved threads are skipped by the Markdown export") {
		t.Fatalf("status resolved stderr = %q", errs)
	}
	// JSON also prints the notice.
	code, out, errs = r.run(t, "", "export", "--json", "--status", "resolved")
	if code != 0 || !strings.Contains(errs, "the Markdown text field skips resolved threads") || strings.Contains(errs, "use --json") {
		t.Fatalf("status resolved json stderr: code=%d errs=%q", code, errs)
	}
	var rj cliExportResult
	if err := json.Unmarshal([]byte(out), &rj); err != nil || rj.Count != 1 || rj.IDs[0] != resolvedID {
		t.Fatalf("status resolved json = %+v err=%v", rj, err)
	}
	// With --include-resolved the resolved thread is rendered and no notice.
	code, mdRes, errs := r.run(t, "", "export", "--status", "resolved", "--include-resolved")
	if code != 0 || errs != "" || !strings.Contains(mdRes, resolvedID) || !strings.Contains(mdRes, "resolved note") {
		t.Fatalf("status resolved include-resolved: code=%d errs=%q md=%q", code, errs, mdRes)
	}
	// Empty resolved selection prints no notice.
	if code, _, _ := r.run(t, "", "reopen", resolvedID, "--as", "Claude"); code != 0 {
		t.Fatal("reopen failed")
	}
	code, mdEmpty, errs := r.run(t, "", "export", "--status", "resolved")
	if code != 0 || errs != "" || strings.Contains(mdEmpty, "### [") {
		t.Fatalf("resolved empty: code=%d errs=%q md=%q", code, errs, mdEmpty)
	}
	// open+resolved has bodies, so no notice even without the flag.
	code, mdBoth, errs := r.run(t, "", "export", "--status", "open,resolved")
	if code != 0 || errs != "" || !strings.Contains(mdBoth, openID) {
		t.Fatalf("open,resolved: code=%d errs=%q md=%q", code, errs, mdBoth)
	}
	// Unknown flags still rejected.
	if code, _, errs := r.run(t, "", "export", "--include-resolved=yes"); code != 2 || !strings.Contains(errs, "does not take a value") {
		t.Fatalf("include-resolved with value: code=%d errs=%q", code, errs)
	}
	// An unknown bool-looking flag still gets the did-you-mean suggestion.
	if code, _, errs := r.run(t, "", "export", "--include-resovled"); code != 2 || !strings.Contains(errs, "unknown flag") || !strings.Contains(errs, "--include-resolved") {
		t.Fatalf("unknown flag suggestion: code=%d errs=%q", code, errs)
	}

	// A scope with only resolved comments: the default export is empty and
	// prints no notice (the notice is only for an explicit --status resolved).
	r2 := newCLIRepo(t)
	onlyResolved := r2.seedComment(t, "done note")
	if code, _, _ := r2.run(t, "", "resolve", onlyResolved, "--as", "Claude"); code != 0 {
		t.Fatal("resolve failed")
	}
	code, out, errs = r2.run(t, "", "export")
	if code != 0 || errs != "" || strings.Contains(out, "### [") {
		t.Fatalf("default export resolved-only: code=%d errs=%q out=%q", code, errs, out)
	}
	code, out, errs = r2.run(t, "", "export", "--include-resolved")
	if code != 0 || errs != "" || !strings.Contains(out, "### ["+onlyResolved+"]") {
		t.Fatalf("default include-resolved resolved-only: code=%d errs=%q out=%q", code, errs, out)
	}

	// A resolved comment whose own quote or body contains the literal
	// "### [" must not suppress the resolved-only notice: the notice is
	// driven by the rendered count, not by scanning the Markdown.
	r3 := newCLIRepo(t)
	t.Setenv("DIFFWALK_HOME", r3.home)
	repo, err := discoverIn(r3.dir)
	if err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	spec, err := deriveScope(repo, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	tricky, err := db.CreateComment(store.NewComment{
		Scope: spec.key, Mode: "two-dot", Kind: spec.kind, Base: spec.base,
		Path: "a.txt", New: 2, Quote: "TWO", Blob: repo.Fingerprint("", "a.txt"),
		Body: "see markdown ### [heading](x) in the doc",
	}, store.Actor{Name: "ann", Source: comment.SourceHuman})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.SetResolved(tricky.ID, true, store.Actor{Name: "Claude", Source: comment.SourceClaude}); err != nil {
		t.Fatal(err)
	}
	db.Close()
	code, out, errs = r3.run(t, "", "export", "--status", "resolved")
	if code != 0 || !strings.Contains(errs, "resolved threads are skipped by the Markdown export") || strings.Contains(out, "### [") {
		t.Fatalf("resolved-only with ### [ body: code=%d errs=%q out=%q", code, errs, out)
	}
}

func TestCommentCLIBulkDryRun(t *testing.T) {
	r := newCLIRepo(t)
	ann := store.Actor{Name: "ann", Source: comment.SourceHuman}
	claude := store.Actor{Name: "Claude", Source: comment.SourceClaude}
	id1 := r.seedComment(t, "one")
	id2 := r.seedCommentAs(t, claude, "a.txt", "two")
	resolvedID := r.seedCommentAs(t, claude, "a.txt", "already resolved")
	if code, _, _ := r.run(t, "", "resolve", resolvedID, "--as", "Claude"); code != 0 {
		t.Fatal("seed resolve failed")
	}
	// resolve --all --dry-run: text preview, nothing changes.
	code, out, errs := r.run(t, "", "resolve", "--all", "--dry-run", "--as", "Claude")
	if code != 0 {
		t.Fatalf("dry-run resolve --all: code=%d errs=%q", code, errs)
	}
	if got := strings.Split(strings.TrimSpace(out), "\n"); len(got) != 2 || !strings.Contains(out, "would be resolved by Claude") {
		t.Fatalf("dry-run text = %q", out)
	}
	_, out, _ = r.run(t, "", "list", "--json", "--status", "open")
	var items []cliComment
	if err := json.Unmarshal([]byte(out), &items); err != nil || len(items) != 2 {
		t.Fatalf("open comments after dry-run = %d (%v)", len(items), err)
	}

	// --json preview carries dryRun: true and the target ids.
	code, out, errs = r.run(t, "", "resolve", "--all", "--dry-run", "--json", "--as", "Claude")
	if code != 0 {
		t.Fatalf("dry-run json: code=%d errs=%q", code, errs)
	}
	var raw map[string]any
	if err := json.Unmarshal([]byte(out), &raw); err != nil {
		t.Fatalf("dry-run json invalid: %v\n%s", err, out)
	}
	if raw["dryRun"] != true || raw["action"] != "resolved" || raw["count"].(float64) != 2 {
		t.Fatalf("dry-run json = %v", raw)
	}
	var bulk cliBulkResult
	if err := json.Unmarshal([]byte(out), &bulk); err != nil {
		t.Fatal(err)
	}
	if len(bulk.IDs) != 2 || !containsID(bulk.IDs, id1) || !containsID(bulk.IDs, id2) {
		t.Fatalf("dry-run ids = %v", bulk.IDs)
	}
	// Normal-mode JSON has no dryRun key and real past-tense text.
	code, out, _ = r.run(t, "", "resolve", "--all", "--json", "--as", "Claude")
	if code != 0 {
		t.Fatalf("real resolve json: code=%d", code)
	}
	if strings.Contains(out, `"dryRun"`) {
		t.Fatalf("normal JSON must not include dryRun: %s", out)
	}
	// reopen --all --dry-run --author Claude: only Claude's resolved comment.
	code, out, errs = r.run(t, "", "reopen", "--all", "--dry-run", "--author", "Claude", "--as", "Claude")
	if code != 0 || !strings.Contains(out, resolvedID) || !strings.Contains(out, "would be reopened by Claude") {
		t.Fatalf("reopen dry-run --author: code=%d out=%q errs=%q", code, out, errs)
	}
	_, out, _ = r.run(t, "", "show", resolvedID, "--json")
	var one cliComment
	if err := json.Unmarshal([]byte(out), &one); err != nil || !one.Resolved {
		t.Fatalf("reopen dry-run changed state: %+v err=%v", one, err)
	}

	// Empty selection preview: text says no open comments, JSON has dryRun.
	if code, _, _ := r.run(t, "", "resolve", "--all", "--as", "Claude"); code != 0 {
		t.Fatal("resolve --all failed")
	}
	code, out, errs = r.run(t, "", "resolve", "--all", "--dry-run", "--as", "Claude")
	if code != 0 || strings.TrimSpace(out) != "no open comments" {
		t.Fatalf("empty dry-run: code=%d out=%q errs=%q", code, out, errs)
	}
	code, out, errs = r.run(t, "", "resolve", "--all", "--dry-run", "--json", "--as", "Claude")
	if code != 0 {
		t.Fatalf("empty dry-run json: code=%d errs=%q", code, errs)
	}
	var rawEmpty map[string]any
	if err := json.Unmarshal([]byte(out), &rawEmpty); err != nil {
		t.Fatalf("empty dry-run json invalid: %v\n%s", err, out)
	}
	if rawEmpty["dryRun"] != true || rawEmpty["count"].(float64) != 0 || rawEmpty["ids"] == nil {
		t.Fatalf("empty dry-run json = %v", rawEmpty)
	}
	if !strings.Contains(out, `"ids": []`) {
		t.Fatalf("empty dry-run ids must be []: %s", out)
	}

	// Explicit ids: preview lists each id, writes nothing.
	if code, _, _ := r.run(t, "", "reopen", id1, "--as", "Claude"); code != 0 {
		t.Fatal("reopen id1 failed")
	}
	code, out, errs = r.run(t, "", "resolve", id1, id2, "--dry-run", "--as", "Claude")
	if code != 0 || !strings.Contains(out, id1+" would be resolved by Claude") || !strings.Contains(out, id2+" would be resolved by Claude") {
		t.Fatalf("explicit dry-run: code=%d out=%q errs=%q", code, out, errs)
	}
	_, out, _ = r.run(t, "", "show", id1, "--json")
	json.Unmarshal([]byte(out), &one)
	if one.Resolved {
		t.Fatalf("explicit dry-run resolved id1: %+v", one)
	}
	// A missing explicit id fails the preview with code 1 and names the id.
	code, _, errs = r.run(t, "", "resolve", id1, "cmissing1", "--dry-run", "--as", "Claude")
	if code != 1 || !strings.Contains(errs, "not found") || !strings.Contains(errs, "cmissing1") {
		t.Fatalf("explicit dry-run missing id: code=%d errs=%q", code, errs)
	}
	_, out, _ = r.run(t, "", "show", id1, "--json")
	json.Unmarshal([]byte(out), &one)
	if one.Resolved {
		t.Fatalf("missing-id dry-run changed id1: %+v", one)
	}

	// Dry-run does not touch scope updatedAt: create a newer scope first and
	// confirm the dry-run does not reorder the scopes list.
	t.Setenv("DIFFWALK_HOME", r.home)
	repo, err := discoverIn(r.dir)
	if err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	spec, err := deriveScope(repo, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	otherKey := "3dot:" + spec.key
	if _, err := db.CreateComment(store.NewComment{
		Scope: otherKey, Mode: "three-dot", Kind: "mr", Base: spec.base,
		Path: "a.txt", New: 2, Quote: "TWO", Blob: repo.Fingerprint("", "a.txt"), Body: "other",
	}, ann); err != nil {
		t.Fatal(err)
	}
	db.Close()
	if _, orderOut, _ := r.run(t, "", "scopes"); !strings.HasPrefix(strings.TrimSpace(orderOut), otherKey) {
		t.Fatalf("setup: other scope should be first: %q", orderOut)
	}
	// Compare the JSON updatedAt values directly (no sleep needed: a dry-run
	// write would bump the scope's updatedAt beyond the other scope's).
	_, beforeJSON, _ := r.run(t, "", "scopes", "--json")
	var beforeScopes []cliScope
	if err := json.Unmarshal([]byte(beforeJSON), &beforeScopes); err != nil {
		t.Fatal(err)
	}
	if code, _, _ := r.run(t, "", "reopen", "--all", "--dry-run", "--as", "Claude"); code != 0 {
		t.Fatal("dry-run reopen failed")
	}
	_, afterJSON, _ := r.run(t, "", "scopes", "--json")
	var afterScopes []cliScope
	if err := json.Unmarshal([]byte(afterJSON), &afterScopes); err != nil {
		t.Fatal(err)
	}
	if len(beforeScopes) != 2 || len(afterScopes) != 2 {
		t.Fatalf("scopes before=%+v after=%+v", beforeScopes, afterScopes)
	}
	for i := range beforeScopes {
		if beforeScopes[i] != afterScopes[i] {
			t.Fatalf("dry-run changed scope %q: before=%+v after=%+v", beforeScopes[i].Key, beforeScopes[i], afterScopes[i])
		}
	}
	if _, orderOut, _ := r.run(t, "", "scopes"); !strings.HasPrefix(strings.TrimSpace(orderOut), otherKey) {
		t.Fatalf("dry-run touched scope updatedAt: %q", orderOut)
	}
}

func TestCommentCLIShowMultipleIDs(t *testing.T) {
	r := newCLIRepo(t)
	claude := store.Actor{Name: "Claude", Source: comment.SourceClaude}
	ann := store.Actor{Name: "ann", Source: comment.SourceHuman}
	id1 := r.seedComment(t, "first note")
	id2 := r.seedCommentAs(t, claude, "a.txt", "second note")
	// Single id text is unchanged: starts with id: and ends with one newline.
	code, single, errs := r.run(t, "", "show", id1)
	if code != 0 || !strings.HasPrefix(single, "id: "+id1+"\n") || !strings.HasSuffix(single, "    first note\n") {
		t.Fatalf("single show: code=%d out=%q errs=%q", code, single, errs)
	}
	// Multiple ids: blocks in input order, blank line between, no trailing gap.
	code, both, errs := r.run(t, "", "show", id1, id2)
	if code != 0 {
		t.Fatalf("multi show: code=%d errs=%q", code, errs)
	}
	_, s2, _ := r.run(t, "", "show", id2)
	if both != single+"\n"+s2 {
		t.Fatalf("multi show text mismatch:\ngot  %q\nwant %q", both, single+"\n"+s2)
	}
	// Comma-separated and duplicate ids behave the same.
	code, comma, _ := r.run(t, "", "show", id1+","+id2)
	if code != 0 || comma != both {
		t.Fatalf("comma show differs: %q vs %q", comma, both)
	}
	code, dedup, _ := r.run(t, "", "show", id1, id2, id1)
	if code != 0 || dedup != both {
		t.Fatalf("dedup show differs: %q vs %q", dedup, both)
	}
	// JSON: single object, multiple array in order.
	var out string
	code, out, errs = r.run(t, "", "show", id1, "--json")
	if code != 0 {
		t.Fatalf("single json show: code=%d errs=%q", code, errs)
	}
	var one cliComment
	if err := json.Unmarshal([]byte(out), &one); err != nil || one.ID != id1 || one.Author != "ann" {
		t.Fatalf("single json = %+v err=%v", one, err)
	}
	code, out, errs = r.run(t, "", "show", id1, id2, "--json")
	if code != 0 {
		t.Fatalf("multi json show: code=%d errs=%q", code, errs)
	}
	var many []cliComment
	if err := json.Unmarshal([]byte(out), &many); err != nil || len(many) != 2 || many[0].ID != id1 || many[1].ID != id2 {
		t.Fatalf("multi json = %+v err=%v\n%s", many, err, out)
	}
	if many[1].Author != "Claude" || many[1].Source != "claude" || many[1].Messages[0].Body != "second note" {
		t.Fatalf("multi json second = %+v", many[1])
	}
	// Missing id: exit 1 naming it, no partial stdout.
	code, out, errs = r.run(t, "", "show", id1, "cmissing1")
	if code != 1 || !strings.Contains(errs, "cmissing1") || !strings.Contains(errs, "not found") || out != "" {
		t.Fatalf("missing id show: code=%d out=%q errs=%q", code, out, errs)
	}
	// No id: usage error 2.
	code, _, errs = r.run(t, "", "show")
	if code != 2 || !strings.Contains(errs, "need at least one comment id") {
		t.Fatalf("show without id: code=%d errs=%q", code, errs)
	}
	// Comment in another scope: its own scope is reported and outdated is
	// unknown relative to the evaluated scope.
	t.Setenv("DIFFWALK_HOME", r.home)
	repo, err := discoverIn(r.dir)
	if err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	spec, err := deriveScope(repo, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	other, err := db.CreateComment(store.NewComment{
		Scope: "3dot:" + spec.key, Mode: "three-dot", Kind: "mr", Base: spec.base,
		Path: "a.txt", New: 2, Quote: "TWO", Blob: repo.Fingerprint("", "a.txt"), Body: "other scope",
	}, ann)
	if err != nil {
		t.Fatal(err)
	}
	db.Close()
	code, out, errs = r.run(t, "", "show", id1, other.ID, "--json")
	if code != 0 {
		t.Fatalf("cross-scope show: code=%d errs=%q", code, errs)
	}
	many = nil
	if err := json.Unmarshal([]byte(out), &many); err != nil || len(many) != 2 {
		t.Fatalf("cross-scope json: %+v err=%v", many, err)
	}
	if many[0].Scope != spec.key || many[0].OutdatedUnknown {
		t.Fatalf("first comment scope/outdated = %+v", many[0])
	}
	if many[1].Scope != "3dot:"+spec.key || !many[1].OutdatedUnknown {
		t.Fatalf("other-scope comment = %+v", many[1])
	}
}

func TestCommentCLIEmptyFlagValues(t *testing.T) {
	r := newCLIRepo(t)
	id := r.seedComment(t, "note")
	dbFile := filepath.Join(r.home, "diffwalk.db")
	before, err := os.ReadFile(dbFile)
	if err != nil {
		t.Fatal(err)
	}

	cases := [][]string{
		{"list", "--scope="},
		{"list", "--scope", ""},
		{"list", "--scope", "   "},
		{"list", "--base="},
		{"list", "--head="},
		{"list", "--compare="},
		{"export", "--scope="},
		{"export", "--base="},
		{"export", "--out="},
		{"export", "--out", ""},
		{"export", "--head", "  "},
		{"summary", "--scope="},
		{"summary", "--compare="},
		{"show", id, "--scope="},
		{"show", id, "--base="},
		{"reply", id, "--as", "Claude", "--message", "x", "--as="},
		{"edit", id, "--as", "Claude", "--message", "x", "--as="},
		{"resolve", id, "--as="},
		{"reopen", "--all", "--as", "Claude", "--scope="},
		{"delete", id, "--as="},
		{"delete", id, "--as", "  "},
	}
	for _, args := range cases {
		code, out, errs := r.run(t, "", args...)
		if code != 2 || !strings.Contains(errs, "needs a value") || out != "" {
			t.Fatalf("args %v: code=%d out=%q errs=%q", args, code, out, errs)
		}
	}
	// Each case names the exact flag in its error: derive the expected
	// "flag --<name> needs a value" text from the arguments themselves.
	for _, args := range [][]string{
		{"list", "--scope="},
		{"list", "--scope", "  "},
		{"export", "--out="},
		{"summary", "--compare="},
		{"delete", id, "--as="},
	} {
		flag := ""
		for _, a := range args {
			if n := strings.TrimPrefix(a, "--"); strings.HasPrefix(a, "--") && strings.Contains(n, "=") {
				flag = n[:strings.Index(n, "=")]
			} else if strings.HasPrefix(a, "--") && (a == "--scope" || a == "--compare") {
				flag = strings.TrimPrefix(a, "--")
			}
		}
		code, _, errs := r.run(t, "", args...)
		if code != 2 || !strings.Contains(errs, "flag --"+flag+" needs a value") {
			t.Fatalf("args %v: code=%d errs=%q, want flag --%s needs a value", args, code, errs, flag)
		}
	}
	// --message= and separate empty --message keep the command's own
	// empty-message error (the parser does not intercept --message).
	if code, _, errs := r.run(t, "", "reply", id, "--as", "Claude", "--message="); code != 2 || !strings.Contains(errs, "reply message is empty") {
		t.Fatalf("reply --message=: code=%d errs=%q", code, errs)
	}
	if code, _, errs := r.run(t, "", "reply", id, "--as", "Claude", "--message", ""); code != 2 || !strings.Contains(errs, "reply message is empty") {
		t.Fatalf("reply --message empty: code=%d errs=%q", code, errs)
	}
	if code, _, errs := r.run(t, "", "edit", id, "--as", "Claude", "--message="); code != 2 || !strings.Contains(errs, "comment message is empty") {
		t.Fatalf("edit --message=: code=%d errs=%q", code, errs)
	}
	if code, _, errs := r.run(t, "", "edit", id, "--as", "Claude", "--message", "  "); code != 2 || !strings.Contains(errs, "comment message is empty") {
		t.Fatalf("edit --message blank: code=%d errs=%q", code, errs)
	}
	// --out= must not create a file or print Markdown.
	if code, out, _ := r.run(t, "", "export", "--out="); code != 2 || strings.Contains(out, "diffwalk review comments") {
		t.Fatalf("export --out= wrote stdout: code=%d out=%q", code, out)
	}
	// None of the rejected calls changed the database.
	after, err := os.ReadFile(dbFile)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatal("rejected empty flag values modified the database")
	}
	// A non-empty --message still works, and --message - reads stdin.
	if code, out, errs := r.run(t, "", "edit", id, "--as", "Claude", "--message", "ok"); code != 0 || !strings.Contains(out, "edited "+id) {
		t.Fatalf("edit non-empty message: code=%d out=%q errs=%q", code, out, errs)
	}
	if code, out, errs := r.run(t, "stdin body\n", "edit", id, "--as", "Claude", "--message", "-"); code != 0 || !strings.Contains(out, "edited "+id) {
		t.Fatalf("edit stdin message: code=%d out=%q errs=%q", code, out, errs)
	}
}

func TestCommentCLISummaryFilters(t *testing.T) {
	r := newCLIRepo(t)
	os.MkdirAll(filepath.Join(r.dir, "dir"), 0o755)
	os.WriteFile(filepath.Join(r.dir, "dir/b.txt"), []byte("one\n"), 0o644)
	cmd := exec.Command("git", "add", "-A", "dir/b.txt")
	cmd.Dir = r.dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
	if outb, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git add: %v\n%s", err, outb)
	}
	cmd = exec.Command("git", "commit", "-qm", "add dir/b")
	cmd.Dir = r.dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
	if outb, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git commit: %v\n%s", err, outb)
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
	spec, err := deriveScope(repo, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	ann := store.Actor{Name: "ann", Source: comment.SourceHuman}
	claude := store.Actor{Name: "Claude", Source: comment.SourceClaude}
	seed := func(actor store.Actor, path string, line int, quote, body string) string {
		t.Helper()
		c, err := db.CreateComment(store.NewComment{
			Scope: spec.key, Mode: "two-dot", Kind: spec.kind, Base: spec.base,
			Path: path, New: line, Quote: quote, Blob: repo.Fingerprint("", path), Body: body,
		}, actor)
		if err != nil {
			t.Fatal(err)
		}
		return c.ID
	}
	seed(ann, "a.txt", 2, "TWO", "ann open a")
	seed(claude, "a.txt", 1, "one", "claude open a")
	resolvedDir := seed(claude, "dir/b.txt", 1, "one", "claude resolved dir")
	if _, err := db.SetResolved(resolvedDir, true, claude); err != nil {
		t.Fatal(err)
	}
	db.Close()

	checkMatchesList := func(args ...string) {
		t.Helper()
		code, out, errs := r.run(t, "", append([]string{"summary", "--json"}, args...)...)
		if code != 0 {
			t.Fatalf("summary %v: code=%d errs=%q", args, code, errs)
		}
		var sum cliSummary
		if err := json.Unmarshal([]byte(out), &sum); err != nil {
			t.Fatalf("summary json %v: %v\n%s", args, err, out)
		}
		code, countOut, errs := r.run(t, "", append([]string{"list", "--count"}, args...)...)
		if code != 0 {
			t.Fatalf("list --count %v: code=%d errs=%q", args, code, errs)
		}
		want := strings.TrimSpace(countOut)
		if got := itoaOrZero(sum.Counts.Total); !strings.HasPrefix(want, got+" ") {
			t.Fatalf("summary %v total=%d, list --count=%q", args, sum.Counts.Total, want)
		}
		// Compare every path's open/resolved/outdated split with list --json.
		listCode, listOut, listErrs := r.run(t, "", append([]string{"list", "--json"}, args...)...)
		if listCode != 0 {
			t.Fatalf("list --json %v: code=%d errs=%q", args, listCode, listErrs)
		}
		var items []cliComment
		if err := json.Unmarshal([]byte(listOut), &items); err != nil {
			t.Fatalf("list json %v: %v", args, err)
		}
		wantPaths := map[string]cliPathCounts{}
		for _, it := range items {
			pc := wantPaths[it.Path]
			pc.Path = it.Path
			pc.Total++
			switch commentStatusType(it.Resolved, it.Outdated) {
			case "outdated":
				pc.Outdated++
			case "resolved":
				pc.Resolved++
			default:
				pc.Open++
			}
			wantPaths[it.Path] = pc
		}
		if len(sum.Paths) != len(wantPaths) {
			t.Fatalf("summary %v paths=%+v, list path set=%+v", args, sum.Paths, wantPaths)
		}
		pathTotal := 0
		for _, pc := range sum.Paths {
			if pc.Total != pc.Open+pc.Resolved+pc.Outdated || pc.Total == 0 {
				t.Fatalf("summary %v path counts inconsistent: %+v", args, pc)
			}
			if wantPaths[pc.Path] != pc {
				t.Fatalf("summary %v path %q = %+v, list says %+v", args, pc.Path, pc, wantPaths[pc.Path])
			}
			pathTotal += pc.Total
		}
		if pathTotal != sum.Counts.Total {
			t.Fatalf("summary %v paths total %d != counts.total %d", args, pathTotal, sum.Counts.Total)
		}
		var wantTotal cliCounts
		for _, pc := range wantPaths {
			wantTotal.Total += pc.Total
			wantTotal.Open += pc.Open
			wantTotal.Resolved += pc.Resolved
			wantTotal.Outdated += pc.Outdated
		}
		if sum.Counts != wantTotal {
			t.Fatalf("summary %v counts=%+v, list says %+v", args, sum.Counts, wantTotal)
		}
	}
	checkMatchesList("--author", "Claude")
	checkMatchesList("--author", "ann")
	checkMatchesList("--path", "dir")
	checkMatchesList("--status", "open")
	checkMatchesList("--status", "resolved")
	checkMatchesList("--author", "Claude", "--path", "dir", "--status", "resolved")
	checkMatchesList("--author", "Claude", "--path", "a.txt", "--status", "open")

	// Combined filtered counts are exact.
	code, out, _ := r.run(t, "", "summary", "--json", "--author", "Claude", "--path", "dir")
	if code != 0 {
		t.Fatalf("summary filtered: code=%d", code)
	}
	var sum cliSummary
	if err := json.Unmarshal([]byte(out), &sum); err != nil {
		t.Fatal(err)
	}
	if sum.Counts != (cliCounts{Total: 1, Resolved: 1}) || len(sum.Paths) != 1 || sum.Paths[0].Path != "dir/b.txt" {
		t.Fatalf("summary filtered = %+v", sum)
	}
	// A filter that matches nothing: zero counts, empty paths.
	code, out, _ = r.run(t, "", "summary", "--json", "--author", "nobody")
	json.Unmarshal([]byte(out), &sum)
	if code != 0 || sum.Counts != (cliCounts{}) || sum.Paths == nil || len(sum.Paths) != 0 {
		t.Fatalf("summary no match = %+v (raw %s)", sum, out)
	}
	// Text summary with filter shows only matching paths.
	code, textOut, _ := r.run(t, "", "summary", "--path", "dir")
	if code != 0 || !strings.Contains(textOut, "total: 1 (open 0, resolved 1, outdated 0)") || !strings.Contains(textOut, "dir/b.txt  total 1") || strings.Contains(textOut, "a.txt") {
		t.Fatalf("summary text --path dir = %q", textOut)
	}
	// Validation errors.
	if code, _, errs := r.run(t, "", "summary", "--status="); code != 2 || !strings.Contains(errs, "--status needs a value") {
		t.Fatalf("summary --status=: code=%d errs=%q", code, errs)
	}
	if code, _, errs := r.run(t, "", "summary", "--path="); code != 2 || !strings.Contains(errs, "--path needs a value") {
		t.Fatalf("summary --path=: code=%d errs=%q", code, errs)
	}
	if code, _, errs := r.run(t, "", "summary", "--author="); code != 2 || !strings.Contains(errs, "--author needs a value") {
		t.Fatalf("summary --author=: code=%d errs=%q", code, errs)
	}
	if code, _, errs := r.run(t, "", "summary", "--status", "bogus"); code != 2 || !strings.Contains(errs, "status") {
		t.Fatalf("summary --status bogus: code=%d errs=%q", code, errs)
	}
	if code, _, errs := r.run(t, "", "summary", "--scope", spec.key, "--status", "open"); code != 1 || !strings.Contains(errs, "drop --scope") {
		t.Fatalf("summary --scope --status: code=%d errs=%q", code, errs)
	}

	// Commit an edited a.txt: both a.txt comments turn outdated. Cover the
	// outdated class, comma/repeated --status and combined filters.
	os.WriteFile(filepath.Join(r.dir, "a.txt"), []byte("one\nTWO edited\n"), 0o644)
	for _, args := range [][]string{{"add", "a.txt"}, {"commit", "-qm", "edit a"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = r.dir
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if outb, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, outb)
		}
	}
	checkMatchesList("--status", "outdated")
	checkMatchesList("--status", "open,outdated")
	checkMatchesList("--status", "open", "--status", "resolved")
	checkMatchesList("--status", "outdated", "--author", "ann")
	checkMatchesList("--status", "resolved", "--path", "dir")
	checkMatchesList("--author", "Claude")
	code, out, _ = r.run(t, "", "summary", "--json", "--status", "outdated")
	json.Unmarshal([]byte(out), &sum)
	if code != 0 || sum.Counts != (cliCounts{Total: 2, Outdated: 2}) || len(sum.Paths) != 1 || sum.Paths[0].Path != "a.txt" {
		t.Fatalf("summary outdated = %+v (raw %s)", sum, out)
	}
}

func itoaOrZero(n int) string { return strconv.Itoa(n) }

func TestCommentCLIAdd(t *testing.T) {
	r := newCLIRepo(t)
	// Add a third line on the feature branch so new:3 is an added line.
	os.WriteFile(filepath.Join(r.dir, "a.txt"), []byte("one\nTWO\nthree\n"), 0o644)
	for _, args := range [][]string{{"add", "a.txt"}, {"commit", "-qm", "third line"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = r.dir
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if outb, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, outb)
		}
	}
	count := func() int {
		code, out, errs := r.run(t, "", "list", "--count")
		if code != 0 {
			t.Fatalf("list --count: %d %q", code, errs)
		}
		n, _ := strconv.Atoi(strings.Fields(out)[0])
		return n
	}

	// Added line (new side only).
	code, out, errs := r.run(t, "", "add", "--path", "a.txt", "--new", "2", "--as", "Claude", "--message", "missing error check")
	if code != 0 || !strings.HasPrefix(out, "added ") || !strings.HasSuffix(out, " (a.txt new 2, open)\n") {
		t.Fatalf("add new: code=%d out=%q errs=%q", code, out, errs)
	}
	id := strings.Fields(out)[1]
	code, js, errs := r.run(t, "", "show", id, "--json")
	if code != 0 {
		t.Fatalf("show --json: %d %q", code, errs)
	}
	var got cliComment
	if err := json.Unmarshal([]byte(js), &got); err != nil {
		t.Fatalf("show json: %v\n%s", err, js)
	}
	if got.Old != 0 || got.New != 2 || got.Quote != "TWO" || got.Blob == "" || got.Author != "Claude" || got.Source != "claude" ||
		len(got.Messages) != 1 || got.Messages[0].Body != "missing error check" || got.Resolved {
		t.Fatalf("created comment = %+v", got)
	}
	_, listText, _ := r.run(t, "", "list")
	if !strings.Contains(listText, id) || !strings.Contains(listText, "missing error check") {
		t.Fatalf("list missing new comment: %q", listText)
	}
	if count() != 1 {
		t.Fatalf("count after add = %d", count())
	}

	// Context line records both old and new anchors.
	code, out, errs = r.run(t, "", "add", "--path", "a.txt", "--new", "1", "--as", "Claude", "--message", "context note")
	if code != 0 {
		t.Fatalf("add context: code=%d out=%q errs=%q", code, out, errs)
	}
	ctxID := strings.Fields(out)[1]
	_, js, _ = r.run(t, "", "show", ctxID, "--json")
	got = cliComment{}
	json.Unmarshal([]byte(js), &got)
	if got.Old != 1 || got.New != 1 || got.Quote != "one" || got.Blob == "" {
		t.Fatalf("context comment = %+v", got)
	}

	// Deleted line (old side) uses the base blob and quote.
	code, out, errs = r.run(t, "", "add", "--path", "a.txt", "--old", "2", "--as", "Claude", "--message", "why removed")
	if code != 0 || !strings.HasSuffix(out, " (a.txt old 2, open)\n") {
		t.Fatalf("add old: code=%d out=%q errs=%q", code, out, errs)
	}
	oldID := strings.Fields(out)[1]
	_, js, _ = r.run(t, "", "show", oldID, "--json")
	got = cliComment{}
	json.Unmarshal([]byte(js), &got)
	if got.Old != 2 || got.New != 0 || got.Quote != "two" || got.Blob == "" {
		t.Fatalf("deleted-line comment = %+v", got)
	}

	// Duplicate active anchor is rejected naming the existing id.
	code, out, errs = r.run(t, "", "add", "--path", "a.txt", "--new", "2", "--as", "Claude", "--message", "again")
	if code != 1 || out != "" || !strings.Contains(errs, id) || !strings.Contains(errs, "reply") {
		t.Fatalf("duplicate active: code=%d out=%q errs=%q", code, out, errs)
	}

	// JSON + stdin multi-line message.
	code, js, errs = r.run(t, "line one\nline two\n", "add", "--path", "a.txt", "--new", "3", "--as", "Claude", "--message", "-", "--json")
	if code != 0 {
		t.Fatalf("add json stdin: code=%d errs=%q", code, errs)
	}
	got = cliComment{}
	if err := json.Unmarshal([]byte(js), &got); err != nil || got.ID == "" || got.Messages[0].Body != "line one\nline two" {
		t.Fatalf("json stdin = %+v err=%v", got, err)
	}

	// Explicit --base/--head still derive the scope.
	code, out, errs = r.run(t, "", "add", "--path", "a.txt", "--new", "2", "--base", "master", "--head", "feature/x", "--as", "Claude", "--message", "other")
	if code != 1 || !strings.Contains(errs, "already has comment") {
		t.Fatalf("explicit refs duplicate: code=%d out=%q errs=%q", code, out, errs)
	}

	before := count()
	errCases := []struct {
		args []string
		want string
	}{
		{[]string{"add", "--new", "2", "--as", "Claude", "--message", "x"}, "--path is required"},
		{[]string{"add", "--path", "a.txt", "--as", "Claude", "--message", "x"}, "need --new N or --old N"},
		{[]string{"add", "--path", "a.txt", "--new", "2", "--old", "2", "--as", "Claude", "--message", "x"}, "mutually exclusive"},
		{[]string{"add", "--path", "a.txt", "--new", "0", "--as", "Claude", "--message", "x"}, "positive line number"},
		{[]string{"add", "--path", "a.txt", "--new", "abc", "--as", "Claude", "--message", "x"}, "positive line number"},
		{[]string{"add", "--path", "a.txt", "--old", "-1", "--as", "Claude", "--message", "x"}, "positive line number"},
		{[]string{"add", "--path", "a.txt", "--new", "2", "--message", "x"}, "--as <name> is required"},
		{[]string{"add", "--path", "a.txt", "--new", "2", "--as", "Claude"}, "--message is required"},
		{[]string{"add", "--path", "a.txt", "--new", "2", "--as", "Claude", "--message", "   "}, "comment message is empty"},
		{[]string{"add", "--path", "a.txt", "--new", "2", "--as", "Claude", "--message", "x", "extra"}, "unexpected argument"},
	}
	for _, tc := range errCases {
		code, out, errs := r.run(t, "", tc.args...)
		if code != 2 || out != "" || !strings.Contains(errs, tc.want) {
			t.Fatalf("args %v: code=%d out=%q errs=%q want %q", tc.args, code, out, errs, tc.want)
		}
	}
	if count() != before {
		t.Fatalf("failed add changed count: %d -> %d", before, count())
	}
	// Targets that need the repo state fail with exit 1.
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"add", "--path", "nope.txt", "--new", "1", "--as", "Claude", "--message", "x"}, "not in the change set"},
		{[]string{"add", "--path", "a.txt", "--new", "99", "--as", "Claude", "--message", "x"}, "not in this file's diff"},
		{[]string{"add", "--path", "a.txt", "--old", "99", "--as", "Claude", "--message", "x"}, "not in this file's diff"},
		{[]string{"add", "--path", "a.txt", "--new", "1", "--scope", "master...feature/x", "--as", "Claude", "--message", "x"}, "explicit --scope"},
	} {
		code, _, errs := r.run(t, "", tc.args...)
		if code != 1 || !strings.Contains(errs, tc.want) {
			t.Fatalf("args %v: code=%d errs=%q want %q", tc.args, code, errs, tc.want)
		}
	}
	if count() != before {
		t.Fatalf("failed add changed count: %d -> %d", before, count())
	}

	// The JSON/stdin comment on line 3 is now reported as outdated once its
	// blob no longer matches, without adding another comment.
	thirdID := got.ID
	// Make it outdated by rewriting the comment's blob directly.
	t.Setenv("DIFFWALK_HOME", r.home)
	repo, err := discoverIn(r.dir)
	if err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.UpdateAnchor(thirdID, "a.txt", 0, 3, "stale", "oldblob"); err != nil {
		t.Fatal(err)
	}
	db.Close()
	code, out, errs = r.run(t, "", "add", "--path", "a.txt", "--new", "3", "--as", "Claude", "--message", "dup outdated")
	if code != 1 || !strings.Contains(errs, thirdID) || !strings.Contains(errs, "outdated") {
		t.Fatalf("duplicate outdated: code=%d out=%q errs=%q", code, out, errs)
	}
}

// TestCommentCLIAddGlobAndHunkEdges covers paths with glob characters (the
// file diff must use a literal pathspec so a sibling matching the glob is not
// quoted instead), the hunk-end rule (a second file block's headers are not
// source lines), blank context lines under diff.suppressBlankEmpty, and the
// stdin order of the --scope rejection.
func TestCommentCLIAddGlobAndHunkEdges(t *testing.T) {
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
	// Two changed files: a1.txt sorts before a[1].txt lexically.
	os.WriteFile(filepath.Join(r.dir, "a1.txt"), []byte("A\nB\n"), 0o644)
	os.WriteFile(filepath.Join(r.dir, "a[1].txt"), []byte("X\nY\n"), 0o644)
	// blank.txt exists on master so changing it yields a context hunk whose
	// blank line is emitted bare with diff.suppressBlankEmpty.
	runGit("checkout", "-q", "master")
	os.WriteFile(filepath.Join(r.dir, "blank.txt"), []byte("head\n\ntail\nmid\nend\n"), 0o644)
	runGit("add", "blank.txt")
	runGit("commit", "-qm", "blank on master")
	runGit("checkout", "-q", "feature/x")
	os.WriteFile(filepath.Join(r.dir, "a1.txt"), []byte("A\nBB\n"), 0o644)
	os.WriteFile(filepath.Join(r.dir, "a[1].txt"), []byte("X\nYY\n"), 0o644)
	runGit("add", "a1.txt", "a[1].txt")
	runGit("commit", "-qm", "modify glob files")
	// Track blank.txt at the master content in the index, then edit the
	// worktree so the diff against master is a context hunk with a blank line.
	os.WriteFile(filepath.Join(r.dir, "blank.txt"), []byte("head\n\ntail\nmid\nend\n"), 0o644)
	runGit("add", "blank.txt")
	os.WriteFile(filepath.Join(r.dir, "blank.txt"), []byte("head\n\ntail\nmid\nend changed\n"), 0o644)

	code, out, errs := r.run(t, "", "add", "--path", "a[1].txt", "--new", "2", "--as", "Claude", "--message", "glob path")
	if code != 0 {
		t.Fatalf("add glob path: code=%d out=%q errs=%q", code, out, errs)
	}
	id := strings.Fields(out)[1]
	_, js, _ := r.run(t, "", "show", id, "--json")
	var got cliComment
	if err := json.Unmarshal([]byte(js), &got); err != nil || got.Quote != "YY" || got.Path != "a[1].txt" || got.Outdated {
		t.Fatalf("glob comment = %+v err=%v", got, err)
	}

	// With diff.suppressBlankEmpty a blank context line is emitted as a bare
	// empty line and must still advance both side counters.
	runGit("config", "diff.suppressBlankEmpty", "true")
	code, out, errs = r.run(t, "", "add", "--path", "blank.txt", "--new", "2", "--as", "Claude", "--message", "blank ctx")
	if code != 0 {
		t.Fatalf("add blank context: code=%d out=%q errs=%q", code, out, errs)
	}
	blankID := strings.Fields(out)[1]
	_, js, _ = r.run(t, "", "show", blankID, "--json")
	got = cliComment{}
	if err := json.Unmarshal([]byte(js), &got); err != nil || got.Old != 2 || got.New != 2 || got.Quote != "" {
		t.Fatalf("blank context comment = %+v err=%v", got, err)
	}
	// The changed line after the blank context line keeps its true number 5.
	code, out, errs = r.run(t, "", "add", "--path", "blank.txt", "--new", "5", "--as", "Claude", "--message", "after blank")
	if code != 0 {
		t.Fatalf("add after blank: code=%d out=%q errs=%q", code, out, errs)
	}
	afterID := strings.Fields(out)[1]
	_, js, _ = r.run(t, "", "show", afterID, "--json")
	got = cliComment{}
	if err := json.Unmarshal([]byte(js), &got); err != nil || got.Old != 0 || got.New != 5 || got.Quote != "end changed" {
		t.Fatalf("after-blank comment = %+v err=%v", got, err)
	}

	// --scope with --message - fails before reading stdin: a reader that
	// reports an error would surface as a stdin read error otherwise.
	t.Setenv("DIFFWALK_HOME", r.home)
	var outb, errb bytes.Buffer
	c := &commentCLI{stdout: &outb, stderr: &errb, stdin: errReader{}, dir: r.dir}
	code = c.run([]string{"add", "--path", "a.txt", "--new", "1", "--scope", "master...feature/x", "--as", "Claude", "--message", "-"})
	if code != 1 || !strings.Contains(errb.String(), "explicit --scope") || strings.Contains(errb.String(), "stdin") {
		t.Fatalf("scope before stdin: code=%d stderr=%q", code, errb.String())
	}
}

type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, os.ErrClosed }

func TestCommentCLIMove(t *testing.T) {
	r := newCLIRepo(t)
	// Feature branch: line 2 modified (old 2 / new 2), line 1 context, line 3 added.
	os.WriteFile(filepath.Join(r.dir, "a.txt"), []byte("one\nTWO\nthree\n"), 0o644)
	for _, args := range [][]string{{"add", "a.txt"}, {"commit", "-qm", "third line"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = r.dir
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if outb, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, outb)
		}
	}
	runGit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = r.dir
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if outb, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, outb)
		}
	}
	// d.txt exists on master and is deleted on the feature branch, giving a
	// pure deleted-line diff (old-only anchors).
	runGit("checkout", "-q", "master")
	os.WriteFile(filepath.Join(r.dir, "d.txt"), []byte("a\nb\nc\n"), 0o644)
	runGit("add", "d.txt")
	runGit("commit", "-qm", "d on master")
	runGit("checkout", "-q", "feature/x")
	id := r.seedComment(t, "root note")
	if code, _, errs := r.run(t, "", "reply", id, "--as", "Claude", "--message", "ack", "--resolve"); code != 0 {
		t.Fatalf("reply: %d %q", code, errs)
	}

	// Move to context line 1: id, messages and resolved state stay; quote and
	// blob follow the new line.
	code, out, errs := r.run(t, "", "move", id, "--path", "a.txt", "--new", "1", "--as", "Claude")
	if code != 0 || out != "moved "+id+" (a.txt new 1)\n" {
		t.Fatalf("move: code=%d out=%q errs=%q", code, out, errs)
	}
	code, js, errs := r.run(t, "", "show", id, "--json")
	if code != 0 {
		t.Fatalf("show: %d %q", code, errs)
	}
	var got cliComment
	if err := json.Unmarshal([]byte(js), &got); err != nil {
		t.Fatalf("show json: %v", err)
	}
	if got.New != 1 || got.Old != 1 || got.Quote != "one" || got.Blob == "" || !got.Resolved || len(got.Messages) != 2 || got.Messages[0].Body != "root note" {
		t.Fatalf("moved comment = %+v", got)
	}
	if got.Outdated || got.OutdatedUnknown {
		t.Fatalf("moved comment outdated flags = %+v", got)
	}
	// Moving to its own current anchor is allowed (idempotent refresh).
	if code, _, errs := r.run(t, "", "move", id, "--path", "a.txt", "--new", "1", "--as", "Claude"); code != 0 {
		t.Fatalf("move to same anchor: %d %q", code, errs)
	}

	// --new on the modified line anchors the new side (name refetched in case
	// the seed already matched).
	other := r.seedCommentAs(t, store.Actor{Name: "Claude", Source: comment.SourceClaude}, "a.txt", "other note")
	code, js, errs = r.run(t, "", "move", other, "--path", "a.txt", "--new", "2", "--as", "Claude", "--json")
	if code != 0 {
		t.Fatalf("move modified: code=%d errs=%q", code, errs)
	}
	got = cliComment{}
	json.Unmarshal([]byte(js), &got)
	if got.Old != 0 || got.New != 2 || got.Quote != "TWO" {
		t.Fatalf("modified move = %+v", got)
	}

	// A comment on line 2 cannot be moved onto line 1 (occupied by id).
	code, out, errs = r.run(t, "", "move", other, "--path", "a.txt", "--new", "1", "--as", "Claude")
	if code != 1 || out != "" || !strings.Contains(errs, id) || !strings.Contains(errs, "already has comment") {
		t.Fatalf("conflict move: code=%d out=%q errs=%q", code, out, errs)
	}
	// Other is still on line 2.
	_, js, _ = r.run(t, "", "show", other, "--json")
	got = cliComment{}
	json.Unmarshal([]byte(js), &got)
	if got.New != 2 || got.Old != 0 {
		t.Fatalf("conflicting move changed anchor: %+v", got)
	}

	// JSON output on the old-side (deleted line) anchor in another file:
	// the comment moves to that path.
	code, js, errs = r.run(t, "", "move", other, "--path", "d.txt", "--old", "2", "--as", "Claude", "--json")
	if code != 0 {
		t.Fatalf("move old json: code=%d errs=%q", code, errs)
	}
	got = cliComment{}
	if err := json.Unmarshal([]byte(js), &got); err != nil || got.ID != other || got.Path != "d.txt" || got.Old != 2 || got.New != 0 || got.Quote != "b" {
		t.Fatalf("old-side move = %+v err=%v", got, err)
	}

	// A resolved outdated conflict suggests deleting rather than resolving.
	if code, _, errs := r.run(t, "", "resolve", other, "--as", "Claude"); code != 0 {
		t.Fatalf("resolve other: %d %q", code, errs)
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
	if _, err := db.UpdateAnchor(other, "d.txt", 2, 0, "stale", "oldblob"); err != nil {
		t.Fatal(err)
	}
	db.Close()
	code, _, errs = r.run(t, "", "move", id, "--path", "d.txt", "--old", "2", "--as", "Claude")
	if code != 1 || !strings.Contains(errs, other) || !strings.Contains(errs, "delete") || strings.Contains(errs, "resolve or delete") {
		t.Fatalf("resolved outdated conflict: code=%d errs=%q", code, errs)
	}
	// Restore other to its real deleted-line anchor for the rest of the test.
	t.Setenv("DIFFWALK_HOME", r.home)
	repo, _ = discoverIn(r.dir)
	db, _ = store.Open(repo)
	blob := repo.Fingerprints("master", []string{"d.txt"})["d.txt"]
	if _, err := db.UpdateAnchor(other, "d.txt", 2, 0, "b", blob); err != nil {
		t.Fatal(err)
	}
	db.Close()

	// Usage errors exit 2; unknown id, missing path/line and explicit scope
	// exit 1; nothing changes on failure.
	if code, _, _ := r.run(t, "", "move", "--path", "a.txt", "--new", "1", "--as", "Claude"); code != 2 {
		t.Fatalf("no id: code=%d", code)
	}
	if code, _, _ := r.run(t, "", "move", id, "extra", "--path", "a.txt", "--new", "1", "--as", "Claude"); code != 2 {
		t.Fatalf("two ids: code=%d", code)
	}
	usageCases := [][]string{
		{"move", id, "--new", "1", "--as", "Claude"},
		{"move", id, "--path", "a.txt", "--as", "Claude"},
		{"move", id, "--path", "a.txt", "--new", "1", "--old", "1", "--as", "Claude"},
		{"move", id, "--path", "a.txt", "--new", "0", "--as", "Claude"},
		{"move", id, "--path", "a.txt", "--new", "1", "--message", "x"},
		{"move", id, "--path", "a.txt", "--new", "1", "--as", "Claude", "--bogus"},
	}
	for _, args := range usageCases {
		if code, _, _ := r.run(t, "", args...); code != 2 {
			t.Fatalf("args %v: code=%d want 2", args, code)
		}
	}
	if code, _, errs := r.run(t, "", "move", "cmissing1", "--path", "a.txt", "--new", "1", "--as", "Claude"); code != 1 || !strings.Contains(errs, "cmissing1") {
		t.Fatalf("missing id move: code=%d errs=%q", code, errs)
	}
	if code, _, errs := r.run(t, "", "move", id, "--path", "a.txt", "--new", "99", "--as", "Claude"); code != 1 || !strings.Contains(errs, "not in this file's diff") {
		t.Fatalf("missing line move: code=%d errs=%q", code, errs)
	}
	if code, _, errs := r.run(t, "", "move", id, "--path", "a.txt", "--new", "1", "--scope", "master...feature/x", "--as", "Claude"); code != 1 || !strings.Contains(errs, "explicit --scope") {
		t.Fatalf("scope move: code=%d errs=%q", code, errs)
	}
	// Unchanged after failures: other comment still on the deleted line.
	_, js, _ = r.run(t, "", "show", other, "--json")
	got = cliComment{}
	json.Unmarshal([]byte(js), &got)
	if got.Old != 2 || got.New != 0 || got.Path != "d.txt" {
		t.Fatalf("failed moves changed comment: %+v", got)
	}
}

func TestCommentCLITextFilter(t *testing.T) {
	r := newCLIRepo(t)
	os.MkdirAll(filepath.Join(r.dir, "dir"), 0o755)
	os.WriteFile(filepath.Join(r.dir, "dir/b.txt"), []byte("one\n"), 0o644)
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
	runGit("add", "-A", "dir/b.txt")
	runGit("commit", "-qm", "add dir/b")
	ann := store.Actor{Name: "ann", Source: comment.SourceHuman}
	claude := store.Actor{Name: "Claude", Source: comment.SourceClaude}
	aID := r.seedCommentAs(t, ann, "a.txt", "Please Retry this call")
	bID := r.seedCommentAs(t, claude, "a.txt", "looks fine")
	cID := r.seedCommentAs(t, claude, "dir/b.txt", "a,b pair and TODO here")
	plainID := r.seedCommentAs(t, ann, "dir/b.txt", "nothing special")
	if code, _, errs := r.run(t, "", "reply", bID, "--as", "Claude", "--message", "will retry later"); code != 0 {
		t.Fatalf("seed reply: %d %q", code, errs)
	}
	idsOf := func(out string) map[string]bool {
		var items []cliComment
		if err := json.Unmarshal([]byte(out), &items); err != nil {
			t.Fatalf("invalid json: %v\n%s", err, out)
		}
		got := map[string]bool{}
		for _, it := range items {
			got[it.ID] = true
		}
		return got
	}
	// Substring, case-insensitive across root and reply bodies.
	code, out, errs := r.run(t, "", "list", "--json", "--text", "retry")
	var items []cliComment
	if code != 0 || json.Unmarshal([]byte(out), &items) != nil || len(items) != 2 {
		t.Fatalf("--text retry: code=%d errs=%q out=%s", code, errs, out)
	}
	got := idsOf(out)
	if !got[aID] || !got[bID] || len(got) != 2 {
		t.Fatalf("--text retry matches = %v, want %s %s", got, aID, bID)
	}
	// Multiple --text values OR (root "Retry" or root "todo"); each flag is a
	// whole value, so "a,b" matches the comma text.
	code, out, _ = r.run(t, "", "list", "--json", "--text", "todo", "--text", "retry")
	got = idsOf(out)
	if code != 0 || len(got) != 3 || !got[cID] {
		t.Fatalf("OR text = %v (code %d)", got, code)
	}
	code, out, _ = r.run(t, "", "list", "--json", "--text", "a,b")
	got = idsOf(out)
	if code != 0 || len(got) != 1 || !got[cID] {
		t.Fatalf("comma text = %v, want only %s", got, cID)
	}
	// Combined with --author and --path (AND).
	code, out, _ = r.run(t, "", "list", "--json", "--text", "retry", "--author", "Claude")
	got = idsOf(out)
	if code != 0 || len(got) != 1 || !got[bID] {
		t.Fatalf("text+author = %v", got)
	}
	code, out, _ = r.run(t, "", "list", "--json", "--text", "todo", "--path", "dir")
	got = idsOf(out)
	if code != 0 || len(got) != 1 || !got[cID] {
		t.Fatalf("text+path = %v", got)
	}
	code, out, _ = r.run(t, "", "list", "--json", "--text", "nothing", "--status", "open")
	got = idsOf(out)
	if code != 0 || len(got) != 1 || !got[plainID] {
		t.Fatalf("text+status = %v", got)
	}
	// --count agrees with the filtered JSON length.
	code, out, _ = r.run(t, "", "list", "--count", "--text", "retry")
	if code != 0 || out != "2 comments\n" {
		t.Fatalf("count text: code=%d out=%q", code, out)
	}
	// Filtered empty list omits stored scopes hint.
	_, otherOut, _ := r.run(t, "", "list")
	if code, out, _ := r.run(t, "", "list", "--text", "nomatchzz"); code != 0 || out != "scope: master...feature/x\nno comments\n" {
		t.Fatalf("empty text list: code=%d out=%q (full list was %q)", code, out, otherOut)
	}
	// Export only includes matching threads.
	code, out, _ = r.run(t, "", "export", "--text", "retry")
	if code != 0 || !strings.Contains(out, aID) || !strings.Contains(out, bID) || strings.Contains(out, cID) {
		t.Fatalf("export --text: code=%d out=%q", code, out)
	}
	// Summary counts match the filtered list.
	code, out, _ = r.run(t, "", "summary", "--json", "--text", "retry")
	var sum cliSummary
	if code != 0 || json.Unmarshal([]byte(out), &sum) != nil || sum.Counts != (cliCounts{Total: 2, Open: 2}) || len(sum.Paths) != 1 {
		t.Fatalf("summary --text: code=%d out=%s", code, out)
	}
	// resolve --all --text only resolves matching comments.
	code, _, errs = r.run(t, "", "resolve", "--all", "--text", "retry", "--as", "Claude")
	if code != 0 {
		t.Fatalf("resolve --all --text: %d %q", code, errs)
	}
	_, openOut, _ := r.run(t, "", "list", "--json", "--status", "open")
	openSet := idsOf(openOut)
	if openSet[aID] || openSet[bID] || !openSet[cID] || !openSet[plainID] {
		t.Fatalf("open after resolve text = %v", openSet)
	}
	// Parameter errors: blank value, explicit-id rejection.
	for _, args := range [][]string{
		{"list", "--text="},
		{"list", "--text", "  "},
		{"export", "--text="},
		{"summary", "--text", " "},
		{"resolve", cID, "--text", "x", "--as", "Claude"},
		{"reopen", cID, "--text", "x", "--as", "Claude"},
		{"resolve", "--all", "--text=", "--as", "Claude"},
	} {
		code, _, errs := r.run(t, "", args...)
		if code != 2 {
			t.Fatalf("args %v: code=%d errs=%q want 2", args, code, errs)
		}
		if !strings.Contains(errs, "--text") {
			t.Fatalf("args %v: stderr %q does not mention --text", args, errs)
		}
	}
	// Leading/trailing spaces in --text are significant.
	r2 := newCLIRepo(t)
	spID := r2.seedComment(t, "retryable call")
	sp2 := r2.seedCommentAs(t, claude, "a.txt", "please  retry now")
	code, out, _ = r2.run(t, "", "list", "--json", "--text", " retry")
	var spItems []cliComment
	if code != 0 || json.Unmarshal([]byte(out), &spItems) != nil || len(spItems) != 1 || spItems[0].ID != sp2 {
		t.Fatalf("leading space text: code=%d out=%s (spID=%s)", code, out, spID)
	}
	// A blank companion value is skipped while the real value filters, and
	// --text is not split on commas.
	code, out, _ = r.run(t, "", "list", "--json", "--text", "todo", "--text", "  ")
	got = idsOf(out)
	if code != 0 || len(got) != 1 || !got[cID] {
		t.Fatalf("text with blank companion = %v (code %d)", got, code)
	}
	// export --json carries the filtered set in comments/ids/count
	// (include-resolved because the resolve --all --text above resolved them).
	code, out, _ = r.run(t, "", "export", "--json", "--include-resolved", "--text", "retry")
	var exp cliExportResult
	if code != 0 || json.Unmarshal([]byte(out), &exp) != nil || exp.Count != 2 || len(exp.IDs) != 2 || len(exp.Comments) != 2 {
		t.Fatalf("export --json --text: code=%d out=%s", code, out)
	}
	// reopen --all --text matches a reply-only thread body.
	code, _, errs = r.run(t, "", "reopen", "--all", "--text", "will retry later", "--as", "Claude")
	if code != 0 {
		t.Fatalf("reopen --all --text: %d %q", code, errs)
	}
	_, openOut2, _ := r.run(t, "", "list", "--json", "--status", "open")
	if set := idsOf(openOut2); !set[bID] {
		t.Fatalf("reply-only match not reopened: %v", set)
	}
	// resolve --all --text --dry-run previews without changing state.
	code, dryOut, errs := r.run(t, "", "resolve", "--all", "--text", "todo", "--dry-run", "--as", "Claude")
	if code != 0 || !strings.Contains(dryOut, cID) || !strings.Contains(dryOut, "would be resolved") {
		t.Fatalf("dry-run text: code=%d out=%q errs=%q", code, dryOut, errs)
	}
	// list --json without --text is unchanged (4 comments).
	_, allOut, _ := r.run(t, "", "list", "--json")
	if n := len(idsOf(allOut)); n != 4 {
		t.Fatalf("all comments = %d, want 4", n)
	}
}

func TestCommentCLIListSort(t *testing.T) {
	r := newCLIRepo(t)
	os.MkdirAll(filepath.Join(r.dir, "dir"), 0o755)
	os.WriteFile(filepath.Join(r.dir, "dir/b.txt"), []byte("one\n"), 0o644)
	runGit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = r.dir
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	runGit("add", "-A", "dir/b.txt")
	runGit("commit", "-qm", "add dir/b")
	claude := store.Actor{Name: "Claude", Source: comment.SourceClaude}
	ann := store.Actor{Name: "ann", Source: comment.SourceHuman}
	// Two comments on a.txt (new 2), one on dir/b.txt (new 1).
	a1 := r.seedCommentAs(t, ann, "a.txt", "a one")
	time.Sleep(5 * time.Millisecond)
	a2 := r.seedCommentAs(t, claude, "a.txt", "a two")
	time.Sleep(5 * time.Millisecond)
	b1 := r.seedCommentAs(t, claude, "dir/b.txt", "b one")
	time.Sleep(15 * time.Millisecond)
	// Resolve b1 and reply to a2 so their states and update times differ.
	if code, _, errs := r.run(t, "", "resolve", b1, "--as", "Claude"); code != 0 {
		t.Fatalf("resolve b1: %d %q", code, errs)
	}
	if code, _, errs := r.run(t, "", "reply", a2, "--as", "Claude", "--message", "later"); code != 0 {
		t.Fatalf("reply a2: %d %q", code, errs)
	}
	order := func(args ...string) []string {
		t.Helper()
		code, out, errs := r.run(t, "", append([]string{"list", "--json"}, args...)...)
		if code != 0 {
			t.Fatalf("list %v: code=%d errs=%q", args, code, errs)
		}
		var items []cliComment
		if err := json.Unmarshal([]byte(out), &items); err != nil {
			t.Fatalf("list json: %v", err)
		}
		ids := make([]string, 0, len(items))
		for _, it := range items {
			ids = append(ids, it.ID)
		}
		return ids
	}
	// Default (path) order: a.txt new2 a1/a2 (created order, same timestamp
	// step by seed order) then dir/b.txt.
	pathOrder := order()
	if len(pathOrder) != 3 || pathOrder[0] != a1 || pathOrder[1] != a2 || pathOrder[2] != b1 {
		t.Fatalf("default path order = %v, want %v %v %v", pathOrder, a1, a2, b1)
	}
	// updated: the untouched a1 is oldest; a2 and b1 were both updated later.
	upd := order("--sort", "updated")
	if len(upd) != 3 || upd[0] != a1 {
		t.Fatalf("updated order = %v", upd)
	}
	if !((upd[1] == a2 && upd[2] == b1) || (upd[1] == b1 && upd[2] == a2)) {
		t.Fatalf("updated order = %v", upd)
	}
	// reverse flips the path order.
	rev := order("--reverse")
	if len(rev) != 3 || rev[0] != b1 || rev[2] != a1 || rev[1] != a2 {
		t.Fatalf("reverse order = %v", rev)
	}
	// status: open (a1, a2) before resolved (b1).
	st := order("--sort", "status")
	if len(st) != 3 || st[0] != a1 || st[1] != a2 || st[2] != b1 {
		t.Fatalf("status order = %v", st)
	}
	stRev := order("--sort", "status", "--reverse")
	if len(stRev) != 3 || stRev[0] != b1 || stRev[2] != a1 {
		t.Fatalf("status reverse = %v", stRev)
	}
	// line sort: dir/b.txt line1 before a.txt line2.
	ln := order("--sort", "line")
	if len(ln) != 3 || ln[0] != b1 {
		t.Fatalf("line order = %v", ln)
	}
	// created sort matches path order for these seeds (same created-at
	// source); --reverse flips it.
	cr := order("--sort", "created")
	if len(cr) != 3 || cr[2] != b1 {
		t.Fatalf("created order = %v", cr)
	}
	// Text output uses the same order as JSON.
	code, text, _ := r.run(t, "", "list", "--sort", "status", "--reverse")
	if code != 0 {
		t.Fatalf("text list: %d", code)
	}
	if iB, iA1 := strings.Index(text, b1), strings.Index(text, a1); iB < 0 || iA1 < 0 || iB > iA1 {
		t.Fatalf("text status reverse order wrong:\n%s", text)
	}
	// --sort is trimmed and case-insensitive.
	if got := order("--sort", " Updated "); len(got) != 3 || got[0] != a1 {
		t.Fatalf("Updated order = %v", got)
	}
	// --sort status needs a derivable scope (outdated state known): an
	// explicit --scope fails like --status.
	_, scopesOut, _ := r.run(t, "", "scopes", "--json")
	var scopes []cliScope
	if err := json.Unmarshal([]byte(scopesOut), &scopes); err != nil || len(scopes) == 0 {
		t.Fatalf("scopes json: %v %q", err, scopesOut)
	}
	if code, _, errs := r.run(t, "", "list", "--scope", scopes[0].Key, "--sort", "status"); code != 1 || !strings.Contains(errs, "--sort status") || !strings.Contains(errs, "--scope") {
		t.Fatalf("explicit-scope status sort: code=%d errs=%q", code, errs)
	}
	// --count ignores sorting; unknown and empty --sort fail with 2.
	if code, out, _ := r.run(t, "", "list", "--count", "--sort", "updated"); code != 0 || out != "3 comments\n" {
		t.Fatalf("count sort: code=%d out=%q", code, out)
	}
	for _, args := range [][]string{
		{"list", "--sort", "bogus"},
		{"list", "--sort="},
		{"summary", "--sort", "bogus"},
		{"summary", "--sort="},
	} {
		code, _, errs := r.run(t, "", args...)
		if code != 2 {
			t.Fatalf("args %v: code=%d errs=%q want 2", args, code, errs)
		}
		if len(args) > 2 && args[0] == "list" && args[2] == "bogus" && (!strings.Contains(errs, "path") || !strings.Contains(errs, "status")) {
			t.Fatalf("list unknown sort message = %q", errs)
		}
	}
}

func TestCommentCLISummarySort(t *testing.T) {
	r := newCLIRepo(t)
	os.MkdirAll(filepath.Join(r.dir, "zdir"), 0o755)
	os.WriteFile(filepath.Join(r.dir, "zdir/b.txt"), []byte("one\n"), 0o644)
	runGit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = r.dir
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	runGit("add", "-A", "zdir/b.txt")
	runGit("commit", "-qm", "add zdir/b")
	claude := store.Actor{Name: "Claude", Source: comment.SourceClaude}
	ann := store.Actor{Name: "ann", Source: comment.SourceHuman}
	// a.txt has 1 comment, zdir/b.txt has 2; then the a.txt comment is updated
	// last so "updated" puts a.txt first while "total" puts zdir/b.txt first.
	a1 := r.seedCommentAs(t, ann, "a.txt", "a one")
	r.seedCommentAs(t, claude, "zdir/b.txt", "b one")
	r.seedCommentAs(t, claude, "zdir/b.txt", "b two")
	time.Sleep(15 * time.Millisecond)
	if code, _, errs := r.run(t, "", "reply", a1, "--as", "Claude", "--message", "touch"); code != 0 {
		t.Fatalf("reply: %d %q", code, errs)
	}
	pathsOf := func(args ...string) []string {
		t.Helper()
		code, out, errs := r.run(t, "", append([]string{"summary", "--json"}, args...)...)
		if code != 0 {
			t.Fatalf("summary %v: %d %q", args, code, errs)
		}
		var sum cliSummary
		if err := json.Unmarshal([]byte(out), &sum); err != nil {
			t.Fatalf("summary json: %v", err)
		}
		paths := make([]string, 0, len(sum.Paths))
		for _, p := range sum.Paths {
			paths = append(paths, p.Path)
		}
		return paths
	}
	if got := pathsOf(); len(got) != 2 || got[0] != "a.txt" || got[1] != "zdir/b.txt" {
		t.Fatalf("default summary paths = %v", got)
	}
	if got := pathsOf("--sort", "total"); len(got) != 2 || got[0] != "zdir/b.txt" || got[1] != "a.txt" {
		t.Fatalf("summary total paths = %v", got)
	}
	if got := pathsOf("--sort", "updated"); len(got) != 2 || got[0] != "a.txt" || got[1] != "zdir/b.txt" {
		t.Fatalf("summary updated paths = %v", got)
	}
	// Text output follows the same order.
	code, out, _ := r.run(t, "", "summary", "--sort", "total")
	if code != 0 || strings.Index(out, "zdir/b.txt") > strings.Index(out, "a.txt") {
		t.Fatalf("summary text total order:\n%s", out)
	}
	// --sort updated only considers comments left after --status: resolving
	// a1 hides its late update, so the newest open comment (zdir/b.txt) wins.
	if code, _, errs := r.run(t, "", "resolve", a1, "--as", "Claude"); code != 0 {
		t.Fatalf("resolve a1: %d %q", code, errs)
	}
	if got := pathsOf("--status", "open", "--sort", "updated"); len(got) != 1 || got[0] != "zdir/b.txt" {
		t.Fatalf("summary filtered updated paths = %v", got)
	}
}

func TestCommentCLIBulkDelete(t *testing.T) {
	r := newCLIRepo(t)
	os.MkdirAll(filepath.Join(r.dir, "dir"), 0o755)
	os.WriteFile(filepath.Join(r.dir, "dir/b.txt"), []byte("one\n"), 0o644)
	runGit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = r.dir
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	runGit("add", "-A", "dir/b.txt")
	runGit("commit", "-qm", "add dir/b")
	claude := store.Actor{Name: "Claude", Source: comment.SourceClaude}
	ann := store.Actor{Name: "ann", Source: comment.SourceHuman}
	c1 := r.seedCommentAs(t, ann, "a.txt", "one")
	c2 := r.seedCommentAs(t, ann, "a.txt", "two")
	c3 := r.seedCommentAs(t, claude, "dir/b.txt", "three")
	exists := func(id string) bool {
		t.Helper()
		code, _, _ := r.run(t, "", "show", id, "--json")
		return code == 0
	}
	// Multiple ids (space + comma, duplicate dropped) delete atomically.
	code, out, errs := r.run(t, "", "delete", c1+","+c2, c1, "--as", "Claude")
	if code != 0 || strings.Count(out, "deleted") != 2 || !strings.Contains(out, c1+" deleted") || !strings.Contains(out, c2+" deleted") {
		t.Fatalf("multi delete: code=%d out=%q errs=%q", code, out, errs)
	}
	if exists(c1) || exists(c2) || !exists(c3) {
		t.Fatalf("multi delete existence: c1=%v c2=%v c3=%v", exists(c1), exists(c2), exists(c3))
	}
	// Missing id rolls the whole batch back and names the id.
	c4 := r.seedCommentAs(t, ann, "a.txt", "four")
	code, _, errs = r.run(t, "", "delete", c4, "missing", "--as", "Claude")
	if code != 1 || !strings.Contains(errs, "missing") || !strings.Contains(errs, "rolls back") {
		t.Fatalf("missing batch: code=%d errs=%q", code, errs)
	}
	if !exists(c4) {
		t.Fatal("rollback should keep c4")
	}
	// --json shape with the shared scope; single id keeps text "deleted".
	code, out, errs = r.run(t, "", "delete", c4, "--json", "--as", "Claude")
	if code != 0 {
		t.Fatalf("json delete: code=%d errs=%q", code, errs)
	}
	var res cliBulkResult
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("delete json: %v\n%s", err, out)
	}
	if res.Action != "deleted" || res.Count != 1 || len(res.IDs) != 1 || res.IDs[0] != c4 || res.Scope == "" || res.DryRun {
		t.Fatalf("delete json = %+v", res)
	}
	if exists(c4) {
		t.Fatal("c4 should be deleted")
	}
	// --dry-run (explicit id) previews without deleting.
	code, out, errs = r.run(t, "", "delete", c3, "--dry-run", "--as", "Claude")
	if code != 0 || out != c3+" would be deleted by Claude\n" {
		t.Fatalf("dry-run text: code=%d out=%q errs=%q", code, out, errs)
	}
	if !exists(c3) {
		t.Fatal("dry-run must not delete")
	}
	code, out, _ = r.run(t, "", "delete", c3, "--dry-run", "--json", "--as", "Claude")
	if code != 0 || json.Unmarshal([]byte(out), &res) != nil || !res.DryRun || res.Count != 1 || res.IDs[0] != c3 || res.Action != "deleted" {
		t.Fatalf("dry-run json: code=%d out=%q", code, out)
	}
	// --all with filters: only dir comments by Claude are selected; dry-run
	// first, then real.
	code, out, errs = r.run(t, "", "delete", "--all", "--path", "dir", "--author", "Claude", "--dry-run", "--as", "Claude")
	if code != 0 || out != c3+" would be deleted by Claude\n" {
		t.Fatalf("dry-run all: code=%d out=%q errs=%q", code, out, errs)
	}
	if !exists(c3) {
		t.Fatal("dry-run --all must not delete")
	}
	code, out, errs = r.run(t, "", "delete", "--all", "--path", "dir", "--author", "Claude", "--json", "--as", "Claude")
	if code != 0 || json.Unmarshal([]byte(out), &res) != nil || res.Count != 1 || res.IDs[0] != c3 || res.Scope == "" || res.Action != "deleted" {
		t.Fatalf("all delete json: code=%d out=%q errs=%q", code, out, errs)
	}
	if exists(c3) {
		t.Fatal("c3 should be deleted by --all")
	}
	// --all with no match prints "no comments" and empty JSON ids; unknown
	// --status and empty flags exit 2.
	code, out, _ = r.run(t, "", "delete", "--all", "--as", "Claude")
	if code != 0 || strings.TrimSpace(out) != "no comments" {
		t.Fatalf("empty all: code=%d out=%q", code, out)
	}
	code, out, _ = r.run(t, "", "delete", "--all", "--json", "--as", "Claude")
	if code != 0 || json.Unmarshal([]byte(out), &res) != nil || res.Count != 0 || len(res.IDs) != 0 {
		t.Fatalf("empty all json: code=%d out=%q", code, out)
	}
	code, _, errs = r.run(t, "", "delete", "--all", "--status", "bogus", "--as", "Claude")
	if code != 2 || !strings.Contains(errs, "unknown --status") {
		t.Fatalf("unknown status: code=%d errs=%q", code, errs)
	}
	for _, args := range [][]string{
		{"delete", "--all", "--status=", "--as", "Claude"},
		{"delete", "--all", "--path=", "--as", "Claude"},
		{"delete", "--as", "Claude"},
		{"delete", "--all", c3, "--as", "Claude"},
	} {
		code, _, errs = r.run(t, "", args...)
		if code == 0 {
			t.Fatalf("%v accepted: %q", args, errs)
		}
	}
	// Explicit-id mode rejects scope/filter flags with the --all hint.
	for _, flags := range [][]string{
		{"--scope=x"}, {"--base=master"}, {"--status", "open"}, {"--path=dir"}, {"--author=ann"}, {"--text=x"},
	} {
		args := append([]string{"delete", c3}, flags...)
		code, _, errs = r.run(t, "", append(args, "--as", "Claude")...)
		if code != 2 || !strings.Contains(errs, "only applies with --all") {
			t.Fatalf("explicit + %v: code=%d errs=%q", flags, code, errs)
		}
	}
	// --all with an explicit --scope cannot tell outdated state and fails.
	_, scopesOut, _ := r.run(t, "", "scopes", "--json")
	var scopes []cliScope
	if err := json.Unmarshal([]byte(scopesOut), &scopes); err != nil || len(scopes) == 0 {
		t.Fatalf("scopes json: %v %q", err, scopesOut)
	}
	code, _, errs = r.run(t, "", "delete", "--all", "--scope", scopes[0].Key, "--as", "Claude")
	if code != 1 || !strings.Contains(errs, "explicit --scope") {
		t.Fatalf("all explicit scope: code=%d errs=%q", code, errs)
	}
	// dry-run --all does not touch scope activity time.
	time.Sleep(5 * time.Millisecond)
	_, scopesBefore, _ := r.run(t, "", "scopes")
	if code, _, errs := r.run(t, "", "delete", "--all", "--dry-run", "--json", "--as", "Claude"); code != 0 {
		t.Fatalf("dry-run all json: %d %q", code, errs)
	}
	_, scopesAfter, _ := r.run(t, "", "scopes")
	if scopesBefore != scopesAfter {
		t.Fatalf("dry-run changed scope activity:\nbefore: %q\nafter:  %q", scopesBefore, scopesAfter)
	}
}

func TestCommentCLIEditReply(t *testing.T) {
	r := newCLIRepo(t)
	id := r.seedComment(t, "root note")
	if code, _, errs := r.run(t, "", "reply", id, "--as", "Claude", "--message", "first reply"); code != 0 {
		t.Fatalf("seed reply: %d %q", code, errs)
	}
	// reply --json prints the updated comment object.
	code, out, errs := r.run(t, "", "reply", id, "--as", "Claude", "--message", "second reply", "--json")
	if code != 0 {
		t.Fatalf("reply json: code=%d errs=%q", code, errs)
	}
	var obj cliComment
	if err := json.Unmarshal([]byte(out), &obj); err != nil {
		t.Fatalf("reply json invalid: %v\n%s", err, out)
	}
	if obj.ID != id || obj.Scope == "" || len(obj.Messages) != 3 || obj.Messages[2].Body != "second reply" || obj.Path != "a.txt" {
		t.Fatalf("reply json = %+v", obj)
	}
	// edit --seq 2 replaces only reply 1; root and reply 2 stay.
	code, out, errs = r.run(t, "", "edit", id, "--seq", "2", "--as", "Claude", "--message", "fixed typo")
	if code != 0 || out != "edited "+id+" (message 2, open)\n" {
		t.Fatalf("edit seq 2: code=%d out=%q errs=%q", code, out, errs)
	}
	code, out, _ = r.run(t, "", "show", id, "--json")
	if code != 0 || json.Unmarshal([]byte(out), &obj) != nil {
		t.Fatalf("show after seq edit: code=%d out=%q", code, out)
	}
	if len(obj.Messages) != 3 || obj.Messages[0].Body != "root note" || obj.Messages[1].Body != "fixed typo" ||
		obj.Messages[2].Body != "second reply" || obj.Messages[1].Author != "Claude" || obj.Messages[0].Author != "ann" {
		t.Fatalf("messages after seq edit = %+v", obj.Messages)
	}
	// edit --seq 1 is the root edit with --json output.
	code, out, errs = r.run(t, "", "edit", id, "--seq", "1", "--as", "Claude", "--message", "new root", "--json")
	if code != 0 {
		t.Fatalf("edit seq1 json: code=%d errs=%q", code, errs)
	}
	if err := json.Unmarshal([]byte(out), &obj); err != nil || obj.Messages[0].Body != "new root" || obj.Messages[1].Body != "fixed typo" || obj.Scope == "" {
		t.Fatalf("edit seq1 json = %+v err=%v", obj, err)
	}
	// edit --seq 3 via stdin.
	code, out, errs = r.run(t, "  multi\nline\n", "edit", id, "--seq", "3", "--as", "Claude", "--message", "-")
	if code != 0 || !strings.Contains(out, "(message 3, open)") {
		t.Fatalf("edit seq3 stdin: code=%d out=%q errs=%q", code, out, errs)
	}
	_, out, _ = r.run(t, "", "show", id, "--json")
	json.Unmarshal([]byte(out), &obj)
	if obj.Messages[2].Body != "multi\nline" {
		t.Fatalf("seq3 body = %q", obj.Messages[2].Body)
	}
	// Invalid or out-of-range seq values.
	for _, args := range [][]string{
		{"edit", id, "--seq", "0", "--as", "Claude", "--message", "x"},
		{"edit", id, "--seq", "-1", "--as", "Claude", "--message", "x"},
		{"edit", id, "--seq", "abc", "--as", "Claude", "--message", "x"},
		{"edit", id, "--seq=", "--as", "Claude", "--message", "x"},
		{"edit", id, "--seq", "--as", "Claude", "--message", "x"},
	} {
		code, _, errs = r.run(t, "", args...)
		if code != 2 || errs == "" {
			t.Fatalf("%v: code=%d errs=%q", args, code, errs)
		}
	}
	code, _, errs = r.run(t, "", "edit", id, "--seq", "9", "--as", "Claude", "--message", "x")
	if code != 2 || !strings.Contains(errs, "no message 9") || !strings.Contains(errs, "3 messages") {
		t.Fatalf("seq out of range: code=%d errs=%q", code, errs)
	}
	code, _, errs = r.run(t, "", "edit", "cnotexist", "--seq", "2", "--as", "Claude", "--message", "x")
	if code != 1 || !strings.Contains(errs, "not found") {
		t.Fatalf("unknown id seq edit: code=%d errs=%q", code, errs)
	}
	// edit/reply --json derive outdated state like show --json.
	code, out, _ = r.run(t, "", "reply", id, "--as", "Claude", "--message", "json check", "--json")
	if code != 0 || json.Unmarshal([]byte(out), &obj) != nil || obj.Outdated || obj.OutdatedUnknown {
		t.Fatalf("reply json outdated fields = %+v out=%q", obj, out)
	}
	// Make the comment outdated (edit the quoted line in the work tree), then
	// show --json and edit --json must agree on outdated=true.
	os.WriteFile(filepath.Join(r.dir, "a.txt"), []byte("one\nCHANGED\n"), 0o644)
	code, showOut, _ := r.run(t, "", "show", id, "--json")
	var shown cliComment
	if code != 0 || json.Unmarshal([]byte(showOut), &shown) != nil || !shown.Outdated {
		t.Fatalf("show json after worktree edit = %+v code=%d out=%q", shown, code, showOut)
	}
	code, out, errs = r.run(t, "", "edit", id, "--seq", "2", "--as", "Claude", "--message", "outdated edit", "--json")
	if code != 0 || json.Unmarshal([]byte(out), &obj) != nil || !obj.Outdated || obj.OutdatedUnknown {
		t.Fatalf("edit json outdated = %+v code=%d errs=%q out=%q", obj, code, errs, out)
	}
	// reply error paths keep their exit codes with --json.
	code, _, errs = r.run(t, "", "reply", id, "--json", "--as", "Claude", "--message", "  ")
	if code != 2 || !strings.Contains(errs, "empty") {
		t.Fatalf("reply json empty: code=%d errs=%q", code, errs)
	}
	code, _, errs = r.run(t, "", "reply", "cnotexist", "--json", "--as", "Claude", "--message", "x")
	if code != 1 || !strings.Contains(errs, "not found") {
		t.Fatalf("reply json unknown: code=%d errs=%q", code, errs)
	}
	// Reply edits refresh scope activity time.
	t.Setenv("DIFFWALK_HOME", r.home)
	repo, err := discoverIn(r.dir)
	if err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	spec, err := deriveScope(repo, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	otherKey := "3dot:" + spec.key
	if _, err := db.CreateComment(store.NewComment{
		Scope: otherKey, Mode: "three-dot", Kind: "mr", Base: spec.base,
		Path: "a.txt", New: 2, Quote: "TWO", Blob: repo.Fingerprint("", "a.txt"), Body: "other",
	}, store.Actor{Name: "ann", Source: comment.SourceHuman}); err != nil {
		t.Fatal(err)
	}
	db.Close()
	time.Sleep(5 * time.Millisecond)
	if code, _, errs := r.run(t, "", "edit", id, "--seq", "2", "--as", "Claude", "--message", "touch"); code != 0 {
		t.Fatalf("reply edit activity: %d %q", code, errs)
	}
	_, out, _ = r.run(t, "", "scopes")
	if lines := strings.Split(strings.TrimSpace(out), "\n"); len(lines) != 2 || !strings.HasPrefix(lines[0], spec.key) {
		t.Fatalf("reply edit did not touch scope activity: %q", out)
	}
}

func TestCommentCLIDeleteMessage(t *testing.T) {
	r := newCLIRepo(t)
	id := r.seedComment(t, "root note")
	for _, msg := range []string{"first reply", "second reply", "third reply"} {
		if code, _, errs := r.run(t, "", "reply", id, "--as", "Claude", "--message", msg); code != 0 {
			t.Fatalf("seed reply: %d %q", code, errs)
		}
	}
	// Delete a middle reply: text output and seq stability.
	code, out, errs := r.run(t, "", "delete", id, "--seq", "2", "--as", "Claude")
	if code != 0 || out != "deleted "+id+" message 2 (3 messages)\n" {
		t.Fatalf("delete seq 2: code=%d out=%q errs=%q", code, out, errs)
	}
	_, showOut, _ := r.run(t, "", "show", id, "--json")
	var obj cliComment
	if code != 0 || json.Unmarshal([]byte(showOut), &obj) != nil {
		t.Fatalf("show json: code=%d out=%q", code, showOut)
	}
	if len(obj.Messages) != 3 || obj.Messages[0].Seq != 1 || obj.Messages[1].Seq != 3 || obj.Messages[2].Seq != 4 {
		t.Fatalf("messages after delete = %+v", obj.Messages)
	}
	if obj.Messages[0].Body != "root note" || obj.Messages[1].Body != "second reply" || obj.Messages[2].Body != "third reply" {
		t.Fatalf("wrong messages: %+v", obj.Messages)
	}
	// Delete the last reply with --json; object matches show --json shape.
	code, out, errs = r.run(t, "", "delete", id, "--seq", "4", "--as", "Claude", "--json")
	if code != 0 {
		t.Fatalf("delete seq 4 json: code=%d errs=%q", code, errs)
	}
	var jobj cliComment
	if err := json.Unmarshal([]byte(out), &jobj); err != nil {
		t.Fatalf("delete json invalid: %v\n%s", err, out)
	}
	if jobj.ID != id || jobj.Scope == "" || jobj.Path != "a.txt" || len(jobj.Messages) != 2 || jobj.Messages[1].Seq != 3 {
		t.Fatalf("delete json obj = %+v", jobj)
	}
	if jobj.OutdatedUnknown {
		t.Fatalf("derived outdated unknown: %+v", jobj)
	}
	// Root, zero, non-numeric, empty and out-of-range seq are usage errors.
	for _, args := range [][]string{
		{"delete", id, "--seq", "1", "--as", "Claude"},
		{"delete", id, "--seq", "0", "--as", "Claude"},
		{"delete", id, "--seq", "-2", "--as", "Claude"},
		{"delete", id, "--seq", "abc", "--as", "Claude"},
		{"delete", id, "--seq=", "--as", "Claude"},
		{"delete", id, "--seq", "9", "--as", "Claude"},
	} {
		code, _, errs = r.run(t, "", args...)
		if code != 2 || errs == "" {
			t.Fatalf("%v: code=%d errs=%q", args, code, errs)
		}
	}
	code, _, errs = r.run(t, "", "delete", id, "--seq", "1", "--as", "Claude")
	if !strings.Contains(errs, "root message") {
		t.Fatalf("root delete message: %q", errs)
	}
	code, _, errs = r.run(t, "", "delete", id, "--seq", "9", "--as", "Claude")
	if !strings.Contains(errs, "no message 9") || !strings.Contains(errs, "2 messages") {
		t.Fatalf("out of range message: %q", errs)
	}
	// Missing --as, unknown id and batch/mode conflicts.
	code, _, errs = r.run(t, "", "delete", id, "--seq", "3")
	if code != 2 || !strings.Contains(errs, "--as") {
		t.Fatalf("missing --as: code=%d errs=%q", code, errs)
	}
	code, _, errs = r.run(t, "", "delete", id, "--seq", "3", "--as", "Claude", "--all")
	if code != 2 {
		t.Fatalf("--seq --all: code=%d errs=%q", code, errs)
	}
	code, _, errs = r.run(t, "", "delete", id, "cother", "--seq", "3", "--as", "Claude")
	if code != 2 {
		t.Fatalf("--seq two ids: code=%d errs=%q", code, errs)
	}
	code, _, errs = r.run(t, "", "delete", id, "--seq", "3", "--as", "Claude", "--status", "open")
	if code != 2 || !strings.Contains(errs, "only applies with --all") {
		t.Fatalf("--seq --status: code=%d errs=%q", code, errs)
	}
	code, _, errs = r.run(t, "", "delete", "cnotexist", "--seq", "2", "--as", "Claude")
	if code != 1 || !strings.Contains(errs, "not found") {
		t.Fatalf("unknown id: code=%d errs=%q", code, errs)
	}
	// Resolved state survives deleting a reply; scope activity time refreshes.
	code, _, _ = r.run(t, "", "resolve", id, "--as", "Claude")
	if code != 0 {
		t.Fatal("resolve failed")
	}
	code, out, errs = r.run(t, "", "delete", id, "--seq", "3", "--as", "Claude", "--json")
	if code != 0 {
		t.Fatalf("delete resolved thread reply: code=%d errs=%q", code, errs)
	}
	if err := json.Unmarshal([]byte(out), &obj); err != nil || !obj.Resolved || len(obj.Messages) != 1 {
		t.Fatalf("resolved thread after delete = %+v err=%v", obj, err)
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
	spec, err := deriveScope(repo, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	otherKey := "3dot:" + spec.key
	if _, err := db.CreateComment(store.NewComment{
		Scope: otherKey, Mode: "three-dot", Kind: "mr", Base: spec.base,
		Path: "a.txt", New: 2, Quote: "TWO", Blob: repo.Fingerprint("", "a.txt"), Body: "other",
	}, store.Actor{Name: "ann", Source: comment.SourceHuman}); err != nil {
		t.Fatal(err)
	}
	db.Close()
	if code, _, _ := r.run(t, "", "reply", id, "--as", "Claude", "--message", "again"); code != 0 {
		t.Fatal("seed reply for activity check failed")
	}
	// Scope activity moves the edited scope to the front of the scope list.
	time.Sleep(5 * time.Millisecond)
	if code, _, errs := r.run(t, "", "delete", id, "--seq", "2", "--as", "Claude"); code != 0 {
		t.Fatalf("delete for activity check: code=%d errs=%q", code, errs)
	}
	_, out, _ = r.run(t, "", "scopes")
	if lines := strings.Split(strings.TrimSpace(out), "\n"); len(lines) != 2 || !strings.HasPrefix(lines[0], spec.key) {
		t.Fatalf("reply delete did not touch scope activity: %q", out)
	}
}

func TestCommentCLIReplySeqAfterDelete(t *testing.T) {
	r := newCLIRepo(t)
	id := r.seedComment(t, "root note")
	for _, msg := range []string{"first", "second"} {
		if code, _, errs := r.run(t, "", "reply", id, "--as", "Claude", "--message", msg); code != 0 {
			t.Fatalf("seed reply: %d %q", code, errs)
		}
	}
	if code, _, errs := r.run(t, "", "delete", id, "--seq", "2", "--as", "Claude"); code != 0 {
		t.Fatalf("delete seq 2: %d %q", code, errs)
	}
	// The next reply gets seq 4 (after the highest seq 3), and the text output
	// reports that seq, not the message count.
	code, out, errs := r.run(t, "", "reply", id, "--as", "Claude", "--message", "third")
	if code != 0 || out != "replied to "+id+" (message 4, open)\n" {
		t.Fatalf("reply after gap: code=%d out=%q errs=%q", code, out, errs)
	}
	// Duplicate/blank ids are rejected in --seq mode.
	for _, args := range [][]string{
		{"delete", id, id, "--seq", "3", "--as", "Claude"},
		{"delete", " ", "--seq", "3", "--as", "Claude"},
	} {
		if code, _, _ := r.run(t, "", args...); code != 2 {
			t.Fatalf("%v: code=%d", args, code)
		}
	}
	// Out-of-range message reports the gap-aware max seq too.
	if _, _, errs := r.run(t, "", "delete", id, "--seq", "9", "--as", "Claude"); !strings.Contains(errs, "no message 9") || !strings.Contains(errs, "3 messages") {
		t.Fatalf("out of range after gap: %q", errs)
	}
}

func TestCommentCLIListJSONL(t *testing.T) {
	r := newCLIRepo(t)
	os.MkdirAll(filepath.Join(r.dir, "dir"), 0o755)
	os.WriteFile(filepath.Join(r.dir, "dir/b.txt"), []byte("one\n"), 0o644)
	runGit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = r.dir
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	runGit("add", "-A", "dir/b.txt")
	runGit("commit", "-qm", "add dir/b")
	ann := store.Actor{Name: "ann", Source: comment.SourceHuman}
	r.seedCommentAs(t, ann, "a.txt", "a one")
	r.seedCommentAs(t, ann, "a.txt", "a two")
	r.seedCommentAs(t, ann, "dir/b.txt", "b one")
	// Empty scope: --jsonl writes nothing at all.
	code, out, errs := r.run(t, "", "list", "--jsonl", "--path", "missing.go")
	if code != 0 || out != "" {
		t.Fatalf("empty jsonl: code=%d out=%q errs=%q", code, out, errs)
	}
	// Each line is one compact JSON object identical to the --json array
	// elements, in the same filtered/sorted order.
	code, jout, errs := r.run(t, "", "list", "--json", "--sort", "created")
	if code != 0 {
		t.Fatalf("list --json: code=%d errs=%q", code, errs)
	}
	var want []cliComment
	if err := json.Unmarshal([]byte(jout), &want); err != nil {
		t.Fatalf("json: %v", err)
	}
	code, lout, errs := r.run(t, "", "list", "--jsonl", "--sort", "created")
	if code != 0 {
		t.Fatalf("list --jsonl: code=%d errs=%q", code, errs)
	}
	if n := strings.Count(lout, "\n"); n != len(want) {
		t.Fatalf("jsonl newline count = %d, want %d:\n%s", n, len(want), lout)
	}
	lines := strings.Split(strings.TrimSuffix(lout, "\n"), "\n")
	if len(lines) != len(want) {
		t.Fatalf("jsonl lines = %d, want %d:\n%s", len(lines), len(want), lout)
	}
	for i, ln := range lines {
		if ln == "" || strings.HasPrefix(ln, " ") || strings.Contains(ln, "\r") || strings.HasSuffix(ln, " ") {
			t.Fatalf("line %d is not compact: %q", i, ln)
		}
		var got cliComment
		if err := json.Unmarshal([]byte(ln), &got); err != nil {
			t.Fatalf("line %d invalid JSON: %v", i, err)
		}
		if !reflect.DeepEqual(got, want[i]) {
			t.Fatalf("line %d = %+v, want %+v", i, got, want[i])
		}
	}
	// Reverse and path filter match --json order too.
	code, lout, _ = r.run(t, "", "list", "--jsonl", "--sort", "created", "--reverse", "--path", "a.txt")
	if code != 0 {
		t.Fatalf("filtered jsonl failed")
	}
	var gotIDs []string
	for _, ln := range strings.Split(strings.TrimRight(lout, "\n"), "\n") {
		var got cliComment
		if err := json.Unmarshal([]byte(ln), &got); err != nil {
			t.Fatal(err)
		}
		gotIDs = append(gotIDs, got.ID)
	}
	code, jout, _ = r.run(t, "", "list", "--json", "--sort", "created", "--reverse", "--path", "a.txt")
	var wantF []cliComment
	if err := json.Unmarshal([]byte(jout), &wantF); err != nil {
		t.Fatal(err)
	}
	if len(gotIDs) != len(wantF) {
		t.Fatalf("filtered jsonl = %d, want %d", len(gotIDs), len(wantF))
	}
	for i := range gotIDs {
		if gotIDs[i] != wantF[i].ID {
			t.Fatalf("filtered order[%d] = %s, want %s", i, gotIDs[i], wantF[i].ID)
		}
	}
	// Mutually exclusive with --json and --count.
	if code, _, errs := r.run(t, "", "list", "--jsonl", "--json"); code != 2 || !strings.Contains(errs, "cannot be combined") {
		t.Fatalf("jsonl+json: code=%d errs=%q", code, errs)
	}
	if code, _, errs := r.run(t, "", "list", "--jsonl", "--count"); code != 2 || !strings.Contains(errs, "cannot be combined") {
		t.Fatalf("jsonl+count: code=%d errs=%q", code, errs)
	}
	if code, _, errs := r.run(t, "", "list", "--json", "--count", "--jsonl"); code != 2 || !strings.Contains(errs, "cannot be combined") {
		t.Fatalf("three-way conflict: code=%d errs=%q", code, errs)
	}

}

func TestCommentCLISummaryJSONL(t *testing.T) {
	r := newCLIRepo(t)
	os.MkdirAll(filepath.Join(r.dir, "dir"), 0o755)
	os.WriteFile(filepath.Join(r.dir, "dir/b.txt"), []byte("one\n"), 0o644)
	cmd := exec.Command("git", "add", "-A", "dir/b.txt")
	cmd.Dir = r.dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git add: %v %s", err, out)
	}
	cmd = exec.Command("git", "commit", "-qm", "add dir/b")
	cmd.Dir = r.dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git commit: %v %s", err, out)
	}
	ann := store.Actor{Name: "ann", Source: comment.SourceHuman}
	r.seedCommentAs(t, ann, "a.txt", "a one")
	r.seedCommentAs(t, ann, "a.txt", "a two")
	r.seedCommentAs(t, ann, "dir/b.txt", "b one")
	// Empty scope writes nothing.
	code, out, errs := r.run(t, "", "summary", "--jsonl", "--path", "missing.go")
	if code != 0 || out != "" {
		t.Fatalf("empty summary jsonl: code=%d out=%q errs=%q", code, out, errs)
	}
	// Lines match the --json paths in order and fields.
	code, jout, errs := r.run(t, "", "summary", "--json", "--sort", "total")
	if code != 0 {
		t.Fatalf("summary json: code=%d errs=%q", code, errs)
	}
	var sum cliSummary
	if err := json.Unmarshal([]byte(jout), &sum); err != nil {
		t.Fatal(err)
	}
	code, lout, errs := r.run(t, "", "summary", "--jsonl", "--sort", "total")
	if code != 0 {
		t.Fatalf("summary jsonl: code=%d errs=%q", code, errs)
	}
	lines := strings.Split(strings.TrimRight(lout, "\n"), "\n")
	if len(lines) != len(sum.Paths) {
		t.Fatalf("summary jsonl lines = %d, want %d", len(lines), len(sum.Paths))
	}
	for i, ln := range lines {
		var pc cliPathCounts
		if err := json.Unmarshal([]byte(ln), &pc); err != nil {
			t.Fatalf("line %d: %v", i, err)
		}
		want := sum.Paths[i]
		want.LatestUpdated = time.Time{}
		if !reflect.DeepEqual(pc, want) {
			t.Fatalf("line %d = %+v, want %+v", i, pc, want)
		}
		if strings.Contains(ln, "LatestUpdated") {
			t.Fatalf("internal field leaked: %s", ln)
		}
	}
	// Mutually exclusive with --json.
	if code, _, errs := r.run(t, "", "summary", "--jsonl", "--json"); code != 2 || !strings.Contains(errs, "cannot be combined") {
		t.Fatalf("summary jsonl+json: code=%d errs=%q", code, errs)
	}
}

// seedEmptyScope stores an empty scope row (marks and base, no comments).
func (r cliRepo) seedEmptyScope(t *testing.T, key string) {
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
	db.SaveMarks(key, "two-dot", "mr", repo.Fingerprint("", "a.txt"), map[string]bool{"a.txt": true}, nil, []string{"a.txt"}, map[string]string{"a.txt": "fp"})
}

func TestCommentCLIScopesEmptyFilter(t *testing.T) {
	r := newCLIRepo(t)
	r.seedComment(t, "one")
	r.seedEmptyScope(t, "master...empty/x")
	r.seedEmptyScope(t, "master...empty/y")
	t.Setenv("DIFFWALK_HOME", r.home)
	repo, _ := discoverIn(r.dir)
	db, _ := store.Open(repo)
	spec, err := deriveScope(repo, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	db.Close()

	code, out, errs := r.run(t, "", "scopes", "--empty")
	if code != 0 {
		t.Fatalf("scopes --empty: code=%d stderr=%q", code, errs)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 2 {
		t.Fatalf("scopes --empty lines = %d: %q", len(lines), out)
	}
	for _, l := range lines {
		if !strings.HasPrefix(l, "master...empty/") || !strings.Contains(l, "0 comments") {
			t.Fatalf("non-empty scope listed: %q", l)
		}
		if strings.HasPrefix(l, spec.key) {
			t.Fatalf("commented scope listed by --empty: %q", l)
		}
	}
	code, out, errs = r.run(t, "", "scopes", "--empty", "--json")
	if code != 0 {
		t.Fatalf("scopes --empty --json: code=%d stderr=%q", code, errs)
	}
	var items []cliScope
	if err := json.Unmarshal([]byte(out), &items); err != nil {
		t.Fatalf("scopes --empty json invalid: %v\n%s", err, out)
	}
	if len(items) != 2 {
		t.Fatalf("scopes --empty json = %+v", items)
	}
	for _, it := range items {
		if it.Comments != 0 || !strings.HasPrefix(it.Key, "master...empty/") || it.UpdatedAt == "" {
			t.Fatalf("empty scope item = %+v", it)
		}
	}
	// --empty is read-only: the database file is unchanged.
	dbFile := filepath.Join(r.home, "diffwalk.db")
	before, err := os.ReadFile(dbFile)
	if err != nil {
		t.Fatal(err)
	}
	if code, _, errs := r.run(t, "", "scopes", "--empty"); code != 0 {
		t.Fatalf("repeat --empty: %d %q", code, errs)
	}
	after, err := os.ReadFile(dbFile)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatal("scopes --empty changed the database")
	}

	// No empty scopes: text says no empty scopes, JSON is [].
	r2 := newCLIRepo(t)
	r2.seedComment(t, "only")
	code, out, errs = r2.run(t, "", "scopes", "--empty")
	if code != 0 || !strings.Contains(out, "no empty scopes") {
		t.Fatalf("no empty scopes text: code=%d out=%q errs=%q", code, out, errs)
	}
	code, out, errs = r2.run(t, "", "scopes", "--empty", "--json")
	if code != 0 || strings.TrimSpace(out) != "[]" {
		t.Fatalf("no empty scopes json: code=%d out=%q errs=%q", code, out, errs)
	}
	// --empty still rejects extra arguments and unknown flags.
	code, _, errs = r.run(t, "", "scopes", "--empty", "extra")
	if code != 2 || !strings.Contains(errs, "unexpected argument") {
		t.Fatalf("--empty extra arg: code=%d stderr=%q", code, errs)
	}
}

func TestCommentCLIScopesPrune(t *testing.T) {
	r := newCLIRepo(t)
	keepID := r.seedComment(t, "keep me")
	r.seedEmptyScope(t, "master...empty/a")
	r.seedEmptyScope(t, "master...empty/b")
	t.Setenv("DIFFWALK_HOME", r.home)
	repo, _ := discoverIn(r.dir)
	db, _ := store.Open(repo)
	spec, err := deriveScope(repo, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	db.Close()
	scopeCount := func() int {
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
		return len(db.ListScopes())
	}
	marksLeft := func(key string) bool {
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
		return db.LoadMarks(key, []string{"a.txt"}, map[string]string{"a.txt": "fp"})["a.txt"]
	}

	// Flag dependency errors.
	if code, _, errs := r.run(t, "", "scopes", "--as", "Claude"); code != 2 || !strings.Contains(errs, "only applies with --prune") {
		t.Fatalf("--as without --prune: code=%d stderr=%q", code, errs)
	}
	if code, _, errs := r.run(t, "", "scopes", "--dry-run"); code != 2 || !strings.Contains(errs, "only applies with --prune") {
		t.Fatalf("--dry-run without --prune: code=%d stderr=%q", code, errs)
	}
	if code, _, errs := r.run(t, "", "scopes", "--prune"); code != 2 || !strings.Contains(errs, "--as") {
		t.Fatalf("--prune without --as: code=%d stderr=%q", code, errs)
	}

	// dry-run previews both empty scopes and deletes nothing.
	code, out, errs := r.run(t, "", "scopes", "--prune", "--as", "Claude", "--dry-run")
	if code != 0 {
		t.Fatalf("prune dry-run: code=%d stderr=%q", code, errs)
	}
	for _, k := range []string{"master...empty/a", "master...empty/b"} {
		if !strings.Contains(out, k+" would be pruned by Claude") {
			t.Fatalf("dry-run output missing %q: %q", k, out)
		}
	}
	if strings.Contains(out, spec.key) {
		t.Fatalf("dry-run selected commented scope: %q", out)
	}
	if scopeCount() != 3 || !marksLeft("master...empty/a") {
		t.Fatal("dry-run deleted data")
	}
	code, out, errs = r.run(t, "", "scopes", "--prune", "--as", "Claude", "--dry-run", "--json")
	if code != 0 {
		t.Fatalf("prune dry-run json: code=%d stderr=%q", code, errs)
	}
	var dry cliScopePruneResult
	if err := json.Unmarshal([]byte(out), &dry); err != nil {
		t.Fatalf("prune dry-run json invalid: %v\n%s", err, out)
	}
	if dry.Action != "pruned" || dry.Scope != "" || dry.Count != 2 || !dry.DryRun || len(dry.Scopes) != 2 {
		t.Fatalf("prune dry-run json = %+v", dry)
	}
	if scopeCount() != 3 {
		t.Fatal("dry-run json deleted data")
	}

	// Naming a commented scope rejects the whole batch.
	code, _, errs = r.run(t, "", "scopes", "--prune", "--as", "Claude", spec.key, "master...empty/a")
	if code != 2 || !strings.Contains(errs, spec.key) || !strings.Contains(errs, "still has 1 comment") {
		t.Fatalf("prune commented scope: code=%d stderr=%q", code, errs)
	}
	if scopeCount() != 3 || !marksLeft("master...empty/a") {
		t.Fatal("rejected prune deleted data")
	}

	// Real prune removes all empty scopes, leaves the commented one.
	code, out, errs = r.run(t, "", "scopes", "--prune", "--as", "Claude")
	if code != 0 {
		t.Fatalf("prune: code=%d stderr=%q", code, errs)
	}
	if !strings.Contains(out, "master...empty/a pruned by Claude") || !strings.Contains(out, "master...empty/b pruned by Claude") {
		t.Fatalf("prune output = %q", out)
	}
	if scopeCount() != 1 || marksLeft("master...empty/a") {
		t.Fatalf("prune left scopes=%d marks=%v", scopeCount(), marksLeft("master...empty/a"))
	}
	code, out, _ = r.run(t, "", "list")
	if code != 0 || !strings.Contains(out, keepID) {
		t.Fatalf("commented scope lost after prune: code=%d out=%q", code, out)
	}

	// Only named empty keys are pruned; unknown keys are ignored.
	r.seedEmptyScope(t, "master...empty/c")
	r.seedEmptyScope(t, "master...empty/d")
	code, out, errs = r.run(t, "", "scopes", "--prune", "--as", "Claude", "master...empty/c", "master...missing")
	if code != 0 {
		t.Fatalf("prune named: code=%d stderr=%q", code, errs)
	}
	if !strings.Contains(out, "master...empty/c pruned by Claude") || strings.Contains(out, "master...empty/d") {
		t.Fatalf("prune named output = %q", out)
	}
	if scopeCount() != 2 {
		t.Fatalf("scopes after named prune = %d", scopeCount())
	}

	// JSON shape for a real prune.
	code, out, errs = r.run(t, "", "scopes", "--prune", "--as", "Claude", "--json")
	if code != 0 {
		t.Fatalf("prune json: code=%d stderr=%q", code, errs)
	}
	var res cliScopePruneResult
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("prune json invalid: %v\n%s", err, out)
	}
	if res.Action != "pruned" || res.Scope != "" || res.Count != 1 || res.DryRun || len(res.Scopes) != 1 || res.Scopes[0] != "master...empty/d" {
		t.Fatalf("prune json = %+v", res)
	}
	// A blank scope key positional argument is rejected.
	if code, _, errs := r.run(t, "", "scopes", "--prune", "--as", "Claude", ""); code != 2 || !strings.Contains(errs, "needs a value") {
		t.Fatalf("blank prune key: code=%d stderr=%q", code, errs)
	}
	// Nothing left to prune: text says no empty scopes, JSON has empty scopes.
	code, out, errs = r.run(t, "", "scopes", "--prune", "--as", "Claude")
	if code != 0 || !strings.Contains(out, "no empty scopes") {
		t.Fatalf("no empty scopes prune: code=%d out=%q errs=%q", code, out, errs)
	}
	code, out, errs = r.run(t, "", "scopes", "--prune", "--as", "Claude", "--json")
	if code != 0 {
		t.Fatalf("no empty scopes prune json: code=%d stderr=%q", code, errs)
	}
	var raw map[string]any
	if err := json.Unmarshal([]byte(out), &raw); err != nil {
		t.Fatalf("prune json shape: %v", err)
	}
	if raw["count"].(float64) != 0 || len(raw["scopes"].([]any)) != 0 {
		t.Fatalf("empty prune json = %v", raw)
	}
	if _, ok := raw["dryRun"]; ok {
		t.Fatalf("dryRun present without --dry-run: %v", raw)
	}
}
