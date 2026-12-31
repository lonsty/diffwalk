package store

import (
	"errors"
	"testing"
)

func TestAddRepliesAtomic(t *testing.T) {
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
	a, b := mk("a"), mk("b")

	// A missing id anywhere rolls back the whole batch: neither comment gains
	// a reply or changes state.
	inputs := []ReplyInput{
		{ID: a, Body: "r1", Resolve: true},
		{ID: "missing-id", Body: "r2"},
		{ID: b, Body: "r3", Resolve: true},
	}
	var missing *MissingCommentError
	if _, err := db.AddReplies(inputs, actorClaude()); !errors.As(err, &missing) || missing.ID != "missing-id" {
		t.Fatalf("missing id error = %v", err)
	}
	for _, id := range []string{a, b} {
		c, _ := db.GetComment(id)
		if len(c.Messages) != 1 || c.Resolved {
			t.Fatalf("%s changed despite failed batch: %+v", id, c)
		}
	}
	// Empty body is refused before touching the store.
	if _, err := db.AddReplies([]ReplyInput{{ID: a, Body: ""}}, actorClaude()); err == nil {
		t.Fatal("empty body must fail")
	}
	if c, _ := db.GetComment(a); len(c.Messages) != 1 {
		t.Fatalf("empty body wrote a reply: %+v", c.Messages)
	}
	// Empty batch is a no-op.
	if out, err := db.AddReplies(nil, actorClaude()); err != nil || len(out) != 0 {
		t.Fatalf("empty batch = %v err=%v", out, err)
	}

	// Repeated ids append in order with strictly increasing seq; resolve
	// applies to the batched rows; reopen clears it again.
	out, err := db.AddReplies([]ReplyInput{
		{ID: a, Body: "r1"},
		{ID: a, Body: "r2", Resolve: true},
		{ID: b, Body: "r3"},
	}, actorClaude())
	if err != nil || len(out) != 3 {
		t.Fatalf("AddReplies = %+v err=%v", out, err)
	}
	if out[0].ID != a || out[1].ID != a || out[2].ID != b {
		t.Fatalf("order = %+v", out)
	}
	if len(out[0].Messages) != 2 || len(out[1].Messages) != 3 {
		t.Fatalf("seq progression wrong: %+v / %+v", out[0].Messages, out[1].Messages)
	}
	last := out[1].Messages
	if last[1].Seq != 2 || last[1].Body != "r1" || last[2].Seq != 3 || last[2].Body != "r2" || last[2].Author != "Claude" {
		t.Fatalf("messages = %+v", last)
	}
	if !out[1].Resolved || out[1].ResolvedBy != "Claude" {
		t.Fatalf("resolve not applied: %+v", out[1])
	}
	if out[2].Resolved || len(out[2].Messages) != 2 {
		t.Fatalf("b should stay open with one reply: %+v", out[2])
	}
	// Reopen applies to every row in the batch.
	out, err = db.AddReplies([]ReplyInput{{ID: a, Body: "back", Reopen: true}}, actorClaude())
	if err != nil || len(out) != 1 || out[0].Resolved || out[0].ResolvedBy != "" {
		t.Fatalf("reopen = %+v err=%v", out, err)
	}
	// The store persisted everything.
	got, _ := db.GetComment(a)
	if len(got.Messages) != 4 || got.Messages[3].Body != "back" {
		t.Fatalf("persisted = %+v", got.Messages)
	}

	// A comment row with no messages (corrupted or partially deleted) must not
	// get a bogus seq=1 reply attributed to the batch actor.
	orphan, err := db.CreateComment(NewComment{Scope: "s", Mode: "two-dot", Kind: "mr", Base: "b",
		Path: "a.txt", New: 2, Quote: "two", Blob: "blob1", Body: "orphan"}, actorHuman())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.sql.Exec(`DELETE FROM messages WHERE comment_id=?`, orphan.ID); err != nil {
		t.Fatal(err)
	}
	var missingOrphan *MissingCommentError
	if _, err := db.AddReplies([]ReplyInput{{ID: orphan.ID, Body: "hi"}}, actorClaude()); !errors.As(err, &missingOrphan) || missingOrphan.ID != orphan.ID {
		t.Fatalf("orphan comment: err = %v, want MissingCommentError", err)
	}
	if got, _ := db.GetComment(orphan.ID); len(got.Messages) != 0 {
		t.Fatalf("orphan gained messages: %+v", got.Messages)
	}
}
