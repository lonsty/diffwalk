package store

import (
	"errors"
	"testing"
)

func TestSetResolvedEachBatch(t *testing.T) {
	t.Setenv("DIFFWALK_HOME", t.TempDir())
	repo, _ := testRepo(t)
	db, _ := Open(repo)
	defer db.Close()
	mk := func(body string) string {
		c, err := db.CreateComment(NewComment{Scope: "s", Mode: "two-dot", Kind: "mr", Base: "b",
			Path: "a.txt", New: 2, Quote: "two", Blob: "blob1", Body: body}, actorHuman())
		if err != nil {
			t.Fatal(err)
		}
		return c.ID
	}
	a, b, c := mk("a"), mk("b"), mk("c")

	// Empty batch is a no-op.
	if out, scopes, err := db.SetResolvedEach(nil, actorClaude()); err != nil || len(out) != 0 || len(scopes) != 0 {
		t.Fatalf("empty batch = %v %v %v", out, scopes, err)
	}
	// Mixed batch: resolve a, keep b resolved-through-false (reopen), and
	// reopen c (already open).
	out, scopes, err := db.SetResolvedEach([]ResolveInput{{ID: a, Resolved: true}, {ID: b, Resolved: false}, {ID: c, Resolved: false}}, actorClaude())
	if err != nil {
		t.Fatalf("mixed batch: %v", err)
	}
	if len(out) != 3 || out[0].ID != a || !out[0].Resolved || out[0].ResolvedBy != "Claude" ||
		out[1].ID != b || out[1].Resolved || out[2].ID != c || out[2].Resolved {
		t.Fatalf("mixed out = %+v", out)
	}
	if len(scopes) != 3 || scopes[0] != "s" || scopes[1] != "s" || scopes[2] != "s" {
		t.Fatalf("scopes = %v", scopes)
	}
	// Resolved state persisted; reopening clears resolver fields.
	if got, err := db.GetComment(a); err != nil || !got.Resolved || got.ResolvedBy == "" {
		t.Fatalf("a after resolve = %+v (%v)", got, err)
	}
	if _, _, err := db.SetResolvedEach([]ResolveInput{{ID: a, Resolved: false}}, actorClaude()); err != nil {
		t.Fatalf("reopen a: %v", err)
	}
	if got, err := db.GetComment(a); err != nil || got.Resolved || got.ResolvedBy != "" {
		t.Fatalf("a after reopen = %+v (%v)", got, err)
	}
	// A missing id in the middle rolls the whole batch back.
	if got, _ := db.GetComment(b); got.Resolved {
		t.Fatalf("setup: b should start open")
	}
	var missing *MissingCommentError
	if _, _, err := db.SetResolvedEach([]ResolveInput{{ID: a, Resolved: true}, {ID: "missing-id", Resolved: true}, {ID: b, Resolved: true}}, actorClaude()); !errors.As(err, &missing) || missing.ID != "missing-id" {
		t.Fatalf("missing id error = %v", err)
	}
	for _, id := range []string{a, b} {
		got, err := db.GetComment(id)
		if err != nil || got.Resolved {
			t.Fatalf("rollback left %s resolved: %+v (%v)", id, got, err)
		}
	}
}
