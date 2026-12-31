package main

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/comment"
	"github.com/lonsty/diffwalk/internal/store"
)

// moveBatchRepo builds a repo with a.txt modified (base "one\ntwo\n" ->
// feature "one\nTWO\n") and d.txt deleted on the feature branch, so both
// populated and empty anchors are available, and seeds two comments:
// a.txt new:2 (modified line) and a.txt new:1 (context line).
func moveBatchRepo(t *testing.T) (cliRepo, string, string) {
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
	runGit("checkout", "-q", "master")
	os.WriteFile(filepath.Join(r.dir, "d.txt"), []byte("a\nb\nc\n"), 0o644)
	runGit("add", "d.txt")
	runGit("commit", "-qm", "d on master")
	runGit("checkout", "-q", "feature/x")
	one := r.seedComment(t, "first")
	// Seed the second comment on d.txt line 1 (old side) so the two start on
	// different files and neither occupies a.txt line 2 afterwards.
	code, out, errs := r.run(t, "", "add", "--path", "d.txt", "--old", "1", "--as", "ann", "--message", "second", "--json")
	if code != 0 {
		t.Fatalf("seed add: code=%d out=%q errs=%q", code, out, errs)
	}
	var created cliComment
	if err := json.Unmarshal([]byte(out), &created); err != nil || created.ID == "" {
		t.Fatalf("seed add json: %v %q", err, out)
	}
	return r, one, created.ID
}

func TestCommentMoveStdinBatchEmptyFlagAndTrailingJSON(t *testing.T) {
	r, one, _ := moveBatchRepo(t)
	good := `{"id":"` + one + `","path":"a.txt","old":2}`
	// An explicit empty value flag still counts as supplied and must be
	// rejected with --stdin (previously --path= slipped past the guard).
	for _, args := range [][]string{
		{"move", "--stdin", "--path=", "--as", "Claude"},
		{"move", "--stdin", "--new=", "--as", "Claude"},
		{"move", "--stdin", "--old=", "--as", "Claude"},
		{"move", "--stdin", "--scope=", "--as", "Claude"},
	} {
		code, out, errs := r.run(t, good+"\n", args...)
		// --path= is rejected earlier by the shared flag parser ("needs a
		// value"); the other empty values reach the --stdin guard.
		if code != 2 || out != "" || !strings.Contains(errs, "needs a value") && !strings.Contains(errs, "cannot be combined with") {
			t.Fatalf("%v: code=%d out=%q errs=%q", args, code, out, errs)
		}
	}
	// Two JSON objects on one line must not silently drop the second.
	code, out, errs := r.run(t, good+good+"\n", "move", "--stdin", "--as", "Claude")
	if code != 2 || out != "" || !strings.Contains(errs, "line 1: invalid JSON") {
		t.Fatalf("trailing json: code=%d out=%q errs=%q", code, out, errs)
	}
	// The comment was not moved by any rejected batch.
	_, jout, _ := r.run(t, "", "show", one, "--json")
	var cm cliComment
	if err := json.Unmarshal([]byte(jout), &cm); err != nil || cm.Path != "a.txt" || cm.New != 2 {
		t.Fatalf("comment moved despite rejected batch: %+v (%v)", cm, err)
	}
}

func TestCommentMoveStdinBatch(t *testing.T) {
	r, one, two := moveBatchRepo(t)
	// Move one to a.txt old:2 (deleted line) and two to a.txt old:1 (context).
	stdin := `{"id":"` + one + `","path":"a.txt","old":2}
{"id":"` + two + `","path":"a.txt","old":1}

`
	code, out, errs := r.run(t, stdin, "move", "--stdin", "--as", "Claude")
	if code != 0 {
		t.Fatalf("batch move: code=%d stderr=%q out=%q", code, errs, out)
	}
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != 2 || !strings.HasPrefix(lines[0], "moved ") || !strings.HasPrefix(lines[1], "moved ") {
		t.Fatalf("batch move text out = %q", out)
	}
	if !strings.Contains(lines[0], one) || !strings.Contains(lines[0], "a.txt") || !strings.Contains(lines[1], two) {
		t.Fatalf("batch move lines = %q", lines)
	}
	// Both comments now sit on a.txt with the expected anchors.
	_, jout, _ := r.run(t, "", "list", "--json")
	var list []cliComment
	if err := json.Unmarshal([]byte(jout), &list); err != nil || len(list) != 2 {
		t.Fatalf("list = %d (%v)\n%s", len(list), err, jout)
	}
	byID := map[string]cliComment{}
	for _, cm := range list {
		byID[cm.ID] = cm
	}
	if c := byID[one]; c.Path != "a.txt" || c.Old != 2 || c.New != 0 || c.Quote != "two" {
		t.Fatalf("moved one = %+v", c)
	}
	if c := byID[two]; c.Path != "a.txt" || c.Old != 1 || c.New != 1 || c.Quote != "one" {
		t.Fatalf("moved two = %+v", c)
	}
}

func TestCommentMoveStdinBatchJSONAndMessagesPreserved(t *testing.T) {
	r, one, two := moveBatchRepo(t)
	// Give one a reply and resolve state that must survive the batch move.
	if code, _, errs := r.run(t, "", "reply", one, "--as", "Claude", "--message", "ack", "--resolve"); code != 0 {
		t.Fatalf("reply: %d %q", code, errs)
	}
	stdin := `{"id":"` + one + `","path":"d.txt","old":3}` + "\n"
	code, out, errs := r.run(t, stdin, "move", "--stdin", "--as", "Claude", "--json")
	if code != 0 {
		t.Fatalf("batch move json: code=%d stderr=%q", code, errs)
	}
	var arr []cliComment
	if err := json.Unmarshal([]byte(out), &arr); err != nil || len(arr) != 1 {
		t.Fatalf("batch move json = %v\n%s", err, out)
	}
	if arr[0].ID != one || arr[0].Path != "d.txt" || arr[0].Old != 3 || arr[0].New != 0 || len(arr[0].Messages) != 2 || !arr[0].Resolved {
		t.Fatalf("moved = %+v", arr[0])
	}
	// Two stays untouched.
	_, js, _ := r.run(t, "", "show", two, "--json")
	var got cliComment
	if err := json.Unmarshal([]byte(js), &got); err != nil || got.Path != "d.txt" || got.Old != 1 {
		t.Fatalf("untouched two = %+v %v", got, err)
	}
}

func TestCommentMoveStdinBatchErrors(t *testing.T) {
	r, one, two := moveBatchRepo(t)
	cases := []struct {
		stdin string
		args  []string
		code  int
		want  string
	}{
		{"", []string{"move", "--stdin", "--as", "Claude"}, 2, "no moves on standard input"},
		{"\n  \n", []string{"move", "--stdin", "--as", "Claude"}, 2, "no moves on standard input"},
		{"not json\n", []string{"move", "--stdin", "--as", "Claude"}, 2, "line 1: invalid JSON"},
		{`{"path":"a.txt","new":1}` + "\n", []string{"move", "--stdin", "--as", "Claude"}, 2, "line 1: id is required"},
		{`{"id":"` + one + `","new":1}` + "\n", []string{"move", "--stdin", "--as", "Claude"}, 2, "line 1: path is required"},
		{`{"id":"` + one + `","path":"a.txt"}` + "\n", []string{"move", "--stdin", "--as", "Claude"}, 2, "line 1: need exactly one of new or old"},
		{`{"id":"` + one + `","path":"a.txt","new":1,"old":1}` + "\n", []string{"move", "--stdin", "--as", "Claude"}, 2, "line 1: need exactly one of new or old"},
		{`{"id":"` + one + `","path":"a.txt","new":0}` + "\n", []string{"move", "--stdin", "--as", "Claude"}, 2, "line 1: new needs a positive line number"},
		{`{"id":"` + one + `","path":"a.txt","old":-1}` + "\n", []string{"move", "--stdin", "--as", "Claude"}, 2, "line 1: old needs a positive line number"},
		// Duplicate id in the batch.
		{`{"id":"` + one + `","path":"a.txt","new":1}` + "\n" + `{"id":"` + one + `","path":"a.txt","old":1}` + "\n", []string{"move", "--stdin", "--as", "Claude"}, 2, "line 2: duplicate id"},
		// --stdin combos and positional ids.
		{`{"id":"` + one + `","path":"a.txt","new":1}` + "\n", []string{"move", one, "--stdin", "--as", "Claude"}, 2, "--stdin does not take comment ids"},
		{`{"id":"` + one + `","path":"a.txt","new":1}` + "\n", []string{"move", "--stdin", "--path", "a.txt", "--as", "Claude"}, 2, "--stdin cannot be combined with --path"},
		{`{"id":"` + one + `","path":"a.txt","new":1}` + "\n", []string{"move", "--stdin", "--new", "1", "--as", "Claude"}, 2, "--stdin cannot be combined with --new"},
		{`{"id":"` + one + `","path":"a.txt","new":1}` + "\n", []string{"move", "--stdin", "--old", "1", "--as", "Claude"}, 2, "--stdin cannot be combined with --old"},
		// Unknown id (exit 1, names line).
		{`{"id":"cmissing1","path":"a.txt","new":1}` + "\n", []string{"move", "--stdin", "--as", "Claude"}, 1, "line 1: comment \"cmissing1\" not found"},
		// Path or line missing from the diff (exit 1, names line).
		{`{"id":"` + one + `","path":"nope.txt","new":1}` + "\n", []string{"move", "--stdin", "--as", "Claude"}, 1, "line 1: path \"nope.txt\" is not in the change set"},
		{`{"id":"` + one + `","path":"a.txt","new":99}` + "\n", []string{"move", "--stdin", "--as", "Claude"}, 1, "line 1: line new:99 is not in this file's diff"},
	}
	for _, c := range cases {
		code, out, errs := r.run(t, c.stdin, c.args...)
		if code != c.code || !strings.Contains(errs, c.want) {
			t.Fatalf("args %v stdin %q: code=%d (want %d) stderr=%q out=%q", c.args, c.stdin, code, c.code, errs, out)
		}
	}
	// Rejected batches changed nothing: one is still on a.txt new:2, two on d.txt old:1.
	_, js, _ := r.run(t, "", "show", one, "--json")
	var got cliComment
	if err := json.Unmarshal([]byte(js), &got); err != nil || got.Path != "a.txt" || got.New != 2 || got.Old != 0 {
		t.Fatalf("one changed by rejected batches: %+v %v", got, err)
	}
	_, js, _ = r.run(t, "", "show", two, "--json")
	got = cliComment{}
	if err := json.Unmarshal([]byte(js), &got); err != nil || got.Path != "d.txt" || got.Old != 1 {
		t.Fatalf("two changed by rejected batches: %+v %v", got, err)
	}
	// Explicit --scope is rejected as a --stdin conflict (exit 2) before stdin is used.
	if code, _, errs := r.run(t, "", "move", "--stdin", "--scope", "master...feature/x", "--as", "Claude"); code != 2 || !strings.Contains(errs, "--stdin cannot be combined with --scope") {
		t.Fatalf("explicit scope: code=%d errs=%q", code, errs)
	}
}

func TestCommentMoveStdinBatchDuplicateTargetAndConflict(t *testing.T) {
	r, one, two := moveBatchRepo(t)
	// Two rows targeting the same physical anchor: rejected, nothing moves.
	stdin := `{"id":"` + one + `","path":"a.txt","new":1}` + "\n" + `{"id":"` + two + `","path":"a.txt","old":1}` + "\n"
	code, out, errs := r.run(t, stdin, "move", "--stdin", "--as", "Claude")
	if code != 2 || !strings.Contains(errs, "line 2: duplicate anchor") {
		t.Fatalf("duplicate target: code=%d out=%q errs=%q", code, out, errs)
	}
	_, js, _ := r.run(t, "", "show", one, "--json")
	var got cliComment
	if err := json.Unmarshal([]byte(js), &got); err != nil || got.Path != "a.txt" || got.New != 2 {
		t.Fatalf("one moved by duplicate batch: %+v %v", got, err)
	}
	// A row targeting the line of a comment that is itself being moved away
	// in the same batch still conflicts (existing anchors are checked before
	// the transaction), so the whole batch aborts.
	stdin = `{"id":"` + one + `","path":"d.txt","old":2}` + "\n" + `{"id":"` + two + `","path":"a.txt","new":2}` + "\n"
	code, out, errs = r.run(t, stdin, "move", "--stdin", "--as", "Claude")
	if code != 1 || !strings.Contains(errs, "line 2:") || !strings.Contains(errs, one) {
		t.Fatalf("conflict: code=%d out=%q errs=%q", code, out, errs)
	}
	// Nothing moved: one stays on a.txt new:2, two on d.txt old:1.
	_, js, _ = r.run(t, "", "show", one, "--json")
	got = cliComment{}
	if err := json.Unmarshal([]byte(js), &got); err != nil || got.Path != "a.txt" || got.New != 2 {
		t.Fatalf("one moved by conflict batch: %+v %v", got, err)
	}
	_, js, _ = r.run(t, "", "show", two, "--json")
	got = cliComment{}
	if err := json.Unmarshal([]byte(js), &got); err != nil || got.Path != "d.txt" || got.Old != 1 {
		t.Fatalf("two moved by conflict batch: %+v %v", got, err)
	}
	// Moving a comment onto its own current anchor is allowed (excluded self).
	stdin = `{"id":"` + one + `","path":"a.txt","new":2}` + "\n"
	if code, out, errs := r.run(t, stdin, "move", "--stdin", "--as", "Claude"); code != 0 {
		t.Fatalf("self anchor: code=%d out=%q errs=%q", code, out, errs)
	}
}

func TestCommentMoveStdinBatchScopeMismatch(t *testing.T) {
	r, one, _ := moveBatchRepo(t)
	// Seed a comment in a foreign scope (a different scope key) via the store.
	t.Setenv("DIFFWALK_HOME", r.home)
	repo, err := discoverIn(r.dir)
	if err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	foreign, err := db.CreateComment(store.NewComment{
		Scope: "foreign-scope", Mode: "two-dot", Kind: "worktree", Base: "",
		Path: "a.txt", New: 2, Quote: "TWO", Blob: repo.Fingerprint("", "a.txt"), Body: "foreign",
	}, store.Actor{Name: "ann", Source: comment.SourceHuman})
	db.Close()
	if err != nil {
		t.Fatal(err)
	}
	stdin := `{"id":"` + one + `","path":"a.txt","new":1}` + "\n" + `{"id":"` + foreign.ID + `","path":"a.txt","new":1}` + "\n"
	code, out, errs := r.run(t, stdin, "move", "--stdin", "--as", "Claude")
	if code != 1 || !strings.Contains(errs, "line 2: comment "+foreign.ID+" belongs to scope foreign-scope") {
		t.Fatalf("scope mismatch: code=%d out=%q errs=%q", code, out, errs)
	}
	// Row 1 must not have moved.
	_, js, _ := r.run(t, "", "show", one, "--json")
	var got cliComment
	if err := json.Unmarshal([]byte(js), &got); err != nil || got.New != 2 || got.Old != 0 || got.Path != "a.txt" {
		t.Fatalf("one moved by scope batch: %+v %v", got, err)
	}
}

func TestStoreUpdateAnchorsAtomic(t *testing.T) {
	r, one, two := moveBatchRepo(t)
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
	// A batch whose second id is missing must roll back the first update.
	_, err = db.UpdateAnchors([]store.AnchorUpdate{
		{ID: one, Path: "a.txt", Old: 1, New: 1, Quote: "one", Blob: "b1"},
		{ID: "cmissing1", Path: "a.txt", Old: 1, New: 1, Quote: "one", Blob: "b1"},
	})
	var missing *store.MissingCommentError
	if err == nil || !errors.As(err, &missing) || missing.ID != "cmissing1" {
		t.Fatalf("UpdateAnchors missing: err=%v", err)
	}
	cm, err := db.GetComment(one)
	if err != nil || cm.New != 2 || cm.Old != 0 || cm.Path != "a.txt" {
		t.Fatalf("rollback left partial update: %+v %v", cm, err)
	}
	// Empty batch is a no-op returning an empty non-nil slice.
	out, err := db.UpdateAnchors(nil)
	if err != nil || out == nil || len(out) != 0 {
		t.Fatalf("empty batch: %v %v", out, err)
	}
	// Valid batch returns updated comments in order.
	out, err = db.UpdateAnchors([]store.AnchorUpdate{
		{ID: one, Path: "a.txt", Old: 1, New: 1, Quote: "one", Blob: "b1"},
		{ID: two, Path: "a.txt", Old: 2, New: 0, Quote: "two", Blob: "b2"},
	})
	if err != nil || len(out) != 2 || out[0].ID != one || out[1].ID != two || out[0].New != 1 || out[1].Old != 2 {
		t.Fatalf("UpdateAnchors valid = %+v err=%v", out, err)
	}
}
