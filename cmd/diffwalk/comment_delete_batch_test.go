package main

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/lonsty/diffwalk/internal/comment"
	"github.com/lonsty/diffwalk/internal/store"
)

func seedDeleteThread(t *testing.T, r cliRepo, body string, replies int) string {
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
	for i := 0; i < replies; i++ {
		if _, err := db.AddReply(c.ID, "reply", store.Actor{Name: "Claude", Source: comment.SourceClaude}, false, false); err != nil {
			t.Fatal(err)
		}
	}
	return c.ID
}

func listIDsAt(t *testing.T, r cliRepo) []string {
	t.Helper()
	code, out, errs := r.run(t, "", "list", "--json")
	if code != 0 {
		t.Fatalf("list: code=%d errs=%q", code, errs)
	}
	var items []cliComment
	if err := json.Unmarshal([]byte(out), &items); err != nil {
		t.Fatalf("list json: %v", err)
	}
	ids := make([]string, len(items))
	for i, it := range items {
		ids[i] = it.ID
	}
	return ids
}

func TestCommentDeleteBatchMixed(t *testing.T) {
	r := newCLIRepo(t)
	c1 := seedDeleteThread(t, r, "thread one", 0)
	c2 := seedDeleteThread(t, r, "thread two", 2)
	c3 := seedDeleteThread(t, r, "thread three", 1)
	input := `{"id":"` + c1 + `"}` + "\n" + `{"id":"` + c2 + `","seq":2}` + "\n"
	code, out, errs := r.run(t, input, "delete", "--stdin", "--as", "Claude")
	if code != 0 {
		t.Fatalf("delete --stdin: code=%d stderr=%q", code, errs)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 2 || lines[0] != c1+" deleted" || !strings.HasPrefix(lines[1], "deleted "+c2+" message 2 (2 messages)") {
		t.Fatalf("text output = %q", out)
	}
	ids := listIDsAt(t, r)
	if len(ids) != 2 {
		t.Fatalf("remaining ids = %v, want c2,c3", ids)
	}
	// c2's message 2 was deleted; the root and remaining reply stay.
	code, out, errs = r.run(t, "", "show", c2, "--json")
	if code != 0 {
		t.Fatalf("show c2: code=%d errs=%q", code, errs)
	}
	var item cliComment
	if err := json.Unmarshal([]byte(out), &item); err != nil {
		t.Fatalf("show json: %v", err)
	}
	if len(item.Messages) != 2 || item.Messages[0].Seq != 1 || item.Messages[1].Seq != 3 {
		t.Fatalf("c2 messages = %+v", item.Messages)
	}
	_ = c3
}

func TestCommentDeleteBatchJSONAndMessageOnly(t *testing.T) {
	r := newCLIRepo(t)
	c1 := seedDeleteThread(t, r, "thread one", 1)
	input := `{"id":"` + c1 + `","seq":2}` + "\n"
	code, out, errs := r.run(t, input, "delete", "--stdin", "--as", "Claude", "--json")
	if code != 0 {
		t.Fatalf("delete --stdin --json: code=%d stderr=%q", code, errs)
	}
	var items []cliComment
	if err := json.Unmarshal([]byte(out), &items); err != nil {
		t.Fatalf("json: %v\n%s", err, out)
	}
	if len(items) != 1 || items[0].ID != c1 || len(items[0].Messages) != 1 {
		t.Fatalf("json items = %+v", items)
	}
	// An empty thread delete removes all rows for the scope.
	code, out, errs = r.run(t, `{"id":"`+c1+`"}`, "delete", "--stdin", "--as", "Claude", "--json")
	if code != 0 {
		t.Fatalf("thread delete json: code=%d stderr=%q", code, errs)
	}
	if err := json.Unmarshal([]byte(out), &items); err != nil || len(items) != 1 || items[0].ID != c1 || len(items[0].Messages) != 1 {
		t.Fatalf("thread delete items = %+v (%v)", items, err)
	}
	if ids := listIDsAt(t, r); len(ids) != 0 {
		t.Fatalf("ids after delete = %v", ids)
	}
}

func TestCommentDeleteBatchRollbackAndErrors(t *testing.T) {
	r := newCLIRepo(t)
	c1 := seedDeleteThread(t, r, "thread one", 0)
	c2 := seedDeleteThread(t, r, "thread two", 0)
	// First row valid, second row missing id -> whole batch rolled back.
	input := `{"id":"` + c1 + `"}` + "\n" + `{"id":"cmissing"}` + "\n"
	code, _, errs := r.run(t, input, "delete", "--stdin", "--as", "Claude")
	if code != 1 || !strings.Contains(errs, "line 2:") || !strings.Contains(errs, "batch rolled back, nothing deleted") {
		t.Fatalf("missing rollback: code=%d stderr=%q", code, errs)
	}
	if ids := listIDsAt(t, r); len(ids) != 2 {
		t.Fatalf("rollback left ids = %v, want 2", ids)
	}
	// Missing message seq -> rollback naming the line.
	input = `{"id":"` + c1 + `"}` + "\n" + `{"id":"` + c2 + `","seq":5}` + "\n"
	code, _, errs = r.run(t, input, "delete", "--stdin", "--as", "Claude")
	if code != 1 || !strings.Contains(errs, "line 2:") || !strings.Contains(errs, "batch rolled back, nothing deleted") {
		t.Fatalf("missing message rollback: code=%d stderr=%q", code, errs)
	}
	if ids := listIDsAt(t, r); len(ids) != 2 {
		t.Fatalf("rollback left ids = %v, want 2", ids)
	}
	// Duplicate row and invalid seq values are rejected at parse time (exit 2).
	for _, tc := range []struct{ input, want string }{
		{`{"id":"` + c1 + `"}` + "\n" + `{"id":"` + c1 + `"}`, "line 2: duplicate delete"},
		{`{"id":"` + c1 + `","seq":2}` + "\n" + `{"id":"` + c1 + `","seq":2}`, "line 2: duplicate delete"},
		{`{"id":"` + c1 + `","seq":1}`, "seq needs a message number >= 2"},
		{`{"id":"` + c1 + `","seq":0}`, "seq needs a message number >= 2"},
		{`{"id":"` + c1 + `","seq":null}`, "seq needs a message number >= 2"},
		{`{"id":"` + c1 + `","seq":"2"}`, "seq needs a message number >= 2"},
		{`{"id":""}`, "id is required"},
		{"", "no deletes on standard input"},
		{"  \n\n", "no deletes on standard input"},
		{`{"id":"` + c1 + `"} {"id":"` + c2 + `"}`, "invalid JSON"},
		{`{"id":"` + c1 + `"} trailing`, "invalid JSON"},
		{`{"id":"` + c1 + `","sq":2}`, "invalid JSON"},
		{`{"id":"` + c1 + `","id":"` + c1 + `"}`, "duplicate key"},
		{`{"ID":"` + c1 + `"}`, "unknown field"},
	} {
		code, _, errs := r.run(t, tc.input, "delete", "--stdin", "--as", "Claude")
		if code != 2 || !strings.Contains(errs, tc.want) {
			t.Fatalf("input %q: code=%d stderr=%q (want %q)", tc.input, code, errs, tc.want)
		}
	}
	// Flag conflicts exit 2.
	for _, args := range [][]string{
		{"delete", "--stdin", c1, "--as", "Claude"},
		{"delete", "--stdin", "--all", "--as", "Claude"},
		{"delete", "--stdin", "--seq", "2", "--as", "Claude"},
		{"delete", "--stdin", "--dry-run", "--as", "Claude"},
		{"delete", "--stdin", "--status", "open", "--as", "Claude"},
		{"delete", "--stdin", "--scope", "x", "--as", "Claude"},
		{"delete", "--stdin", "--base", "master", "--as", "Claude"},
		{"delete", "--stdin"},
	} {
		code, _, errs := r.run(t, `{"id":"`+c1+`"}`, args...)
		if code != 2 {
			t.Fatalf("%v: code=%d stderr=%q, want 2", args, code, errs)
		}
	}
	// Nothing was deleted by the rejected calls.
	if ids := listIDsAt(t, r); len(ids) != 2 {
		t.Fatalf("ids after errors = %v, want 2", ids)
	}
	// --as is required.
	if code, _, errs := r.run(t, `{"id":"`+c1+`"}`, "delete", "--stdin"); code != 2 || !strings.Contains(errs, "--as") {
		t.Fatalf("missing --as: code=%d stderr=%q", code, errs)
	}
}

func TestCommentDeleteBatchCompletion(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish"} {
		code, out, errs := runCompletion(t, shell)
		if code != 0 || errs != "" {
			t.Fatalf("%s completion: code=%d stderr=%q", shell, code, errs)
		}
		if !strings.Contains(out, "--stdin") {
			t.Fatalf("%s completion missing --stdin", shell)
		}
	}
	_ = time.Now
}
