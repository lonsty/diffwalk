package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/comment"
	"github.com/lonsty/diffwalk/internal/store"
)

func seedResolveThread(t *testing.T, r cliRepo, body string, resolved bool) string {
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
	if resolved {
		if _, err := db.SetResolved(c.ID, true, store.Actor{Name: "ann", Source: comment.SourceHuman}); err != nil {
			t.Fatal(err)
		}
	}
	return c.ID
}

func resolvedMap(t *testing.T, r cliRepo) map[string]bool {
	t.Helper()
	code, out, errs := r.run(t, "", "list", "--json")
	if code != 0 {
		t.Fatalf("list: code=%d errs=%q", code, errs)
	}
	var items []cliComment
	if err := json.Unmarshal([]byte(out), &items); err != nil {
		t.Fatalf("list json: %v", err)
	}
	m := map[string]bool{}
	for _, it := range items {
		m[it.ID] = it.Resolved
	}
	return m
}

func TestCommentResolveBatchMixed(t *testing.T) {
	r := newCLIRepo(t)
	c1 := seedResolveThread(t, r, "one", false)
	c2 := seedResolveThread(t, r, "two", true)
	input := `{"id":"` + c1 + `","resolve":true}` + "\n" + `{"id":"` + c2 + `","resolve":false}` + "\n"
	code, out, errs := r.run(t, input, "resolve", "--stdin", "--as", "Claude")
	if code != 0 {
		t.Fatalf("resolve --stdin: code=%d stderr=%q", code, errs)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 2 || lines[0] != c1+" resolved by Claude" || lines[1] != c2+" reopened by Claude" {
		t.Fatalf("text output = %q", out)
	}
	m := resolvedMap(t, r)
	if !m[c1] || m[c2] {
		t.Fatalf("states = %v, want c1 resolved / c2 open", m)
	}
	// JSON output is an array with the updated comment objects.
	code, out, errs = r.run(t, `{"id":"`+c2+`","resolve":true}`+"\n", "resolve", "--stdin", "--as", "Claude", "--json")
	if code != 0 {
		t.Fatalf("json: code=%d stderr=%q", code, errs)
	}
	var items []cliComment
	if err := json.Unmarshal([]byte(out), &items); err != nil || len(items) != 1 || items[0].ID != c2 || !items[0].Resolved || items[0].ResolvedBy != "Claude" {
		t.Fatalf("json items = %+v (%v)", items, err)
	}
	// reopen --stdin uses the subcommand default when resolve is omitted.
	code, out, errs = r.run(t, `{"id":"`+c1+`"}`+"\n", "reopen", "--stdin", "--as", "Claude")
	if code != 0 || strings.TrimSpace(out) != c1+" reopened by Claude" {
		t.Fatalf("reopen --stdin: code=%d out=%q stderr=%q", code, out, errs)
	}
	if m := resolvedMap(t, r); m[c1] {
		t.Fatalf("c1 still resolved after reopen --stdin")
	}
	// resolve --stdin default resolves; per-row false reopens.
	code, out, errs = r.run(t, `{"id":"`+c1+`"}`+"\n"+`{"id":"`+c2+`","resolve":false}`+"\n", "resolve", "--stdin", "--as", "Claude")
	if code != 0 {
		t.Fatalf("resolve default: code=%d stderr=%q", code, errs)
	}
	if lines := strings.Split(strings.TrimSpace(out), "\n"); len(lines) != 2 || lines[0] != c1+" resolved by Claude" || lines[1] != c2+" reopened by Claude" {
		t.Fatalf("resolve default out = %q", out)
	}
	if m := resolvedMap(t, r); !m[c1] || m[c2] {
		t.Fatalf("states after default = %v", m)
	}
}

func TestCommentResolveBatchErrorsAndRollback(t *testing.T) {
	r := newCLIRepo(t)
	c1 := seedResolveThread(t, r, "one", false)
	c2 := seedResolveThread(t, r, "two", false)
	// Missing id on line 2 rolls back the valid line 1.
	input := `{"id":"` + c1 + `"}` + "\n" + `{"id":"cmissing"}` + "\n"
	code, _, errs := r.run(t, input, "resolve", "--stdin", "--as", "Claude")
	if code != 1 || !strings.Contains(errs, "line 2:") || !strings.Contains(errs, "batch rolled back, nothing changed") {
		t.Fatalf("missing rollback: code=%d stderr=%q", code, errs)
	}
	if m := resolvedMap(t, r); m[c1] || m[c2] {
		t.Fatalf("rollback changed state: %v", m)
	}
	// Same for reopen when the target is already open (still exists, so no
	// error) and a missing id rollback.
	code, _, errs = r.run(t, `{"id":"`+c1+`"}`+"\n"+`{"id":"cmissing"}`+"\n", "reopen", "--stdin", "--as", "Claude")
	if code != 1 || !strings.Contains(errs, "line 2:") || !strings.Contains(errs, "batch rolled back, nothing changed") {
		t.Fatalf("reopen rollback: code=%d stderr=%q", code, errs)
	}
	// Parse-time errors exit 2.
	for _, tc := range []struct{ input, want string }{
		{`{"id":"` + c1 + `","resolve":"yes"}`, "resolve needs true or false"},
		{`{"id":"` + c1 + `","resolve":null}`, "resolve needs true or false"},
		{`{"id":"` + c1 + `","resolve":1}`, "resolve needs true or false"},
		{`{"id":"` + c1 + `"}` + "\n" + `{"id":"` + c1 + `"}`, "line 2: duplicate action"},
		{`{"id":"` + c1 + `","bogus":1}`, "invalid JSON"},
		{`{"id":"` + c1 + `","resolve":true,"resolve":false}`, "duplicate key"},
		{`{"id":"` + c1 + `","ID":"` + c2 + `"}`, "unknown field"},
		{`{"ID":"` + c1 + `"}`, "unknown field"},
		{`{"id":""}`, "id is required"},
		{"", "no actions on standard input"},
		{"  \n", "no actions on standard input"},
		{`{"id":"` + c1 + `"} trailing`, "invalid JSON"},
	} {
		code, _, errs := r.run(t, tc.input, "resolve", "--stdin", "--as", "Claude")
		if code != 2 || !strings.Contains(errs, tc.want) {
			t.Fatalf("input %q: code=%d stderr=%q (want %q)", tc.input, code, errs, tc.want)
		}
	}
	// Flag conflicts exit 2.
	for _, args := range [][]string{
		{"resolve", "--stdin", c1, "--as", "Claude"},
		{"resolve", "--stdin", "--all", "--as", "Claude"},
		{"resolve", "--stdin", "--dry-run", "--as", "Claude"},
		{"resolve", "--stdin", "--text", "x", "--as", "Claude"},
		{"resolve", "--stdin", "--path", "a.txt", "--as", "Claude"},
		{"resolve", "--stdin", "--scope", "x", "--as", "Claude"},
		{"reopen", "--stdin", "--all", "--as", "Claude"},
		{"reopen", "--stdin", "--base", "master", "--as", "Claude"},
		{"resolve", "--stdin"},
	} {
		code, _, errs := r.run(t, `{"id":"`+c1+`"}`, args...)
		if code != 2 {
			t.Fatalf("%v: code=%d stderr=%q, want 2", args, code, errs)
		}
	}
	if m := resolvedMap(t, r); m[c1] || m[c2] {
		t.Fatalf("rejected calls changed state: %v", m)
	}
	// --as is required.
	if code, _, errs := r.run(t, `{"id":"`+c1+`"}`, "resolve", "--stdin"); code != 2 || !strings.Contains(errs, "--as") {
		t.Fatalf("missing --as: code=%d stderr=%q", code, errs)
	}
}

func TestCommentResolveBatchCompletion(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish"} {
		code, out, errs := runCompletion(t, shell)
		if code != 0 || errs != "" {
			t.Fatalf("%s completion: code=%d stderr=%q", shell, code, errs)
		}
		if !strings.Contains(out, "--stdin") {
			t.Fatalf("%s completion missing --stdin", shell)
		}
	}
	var resFlags []string
	for _, g := range completionGroups {
		if g.name == "comment" {
			resFlags = append(resFlags, g.subFlags["resolve"]...)
			resFlags = append(resFlags, g.subFlags["reopen"]...)
		}
	}
	joined := strings.Join(resFlags, " ")
	if strings.Count(joined, "--stdin") != 2 {
		t.Fatalf("resolve/reopen completion flags missing --stdin: %s", joined)
	}
}
