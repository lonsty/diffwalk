package store

import (
	"errors"
	"testing"
	"time"
)

func TestEditMessagesAtomic(t *testing.T) {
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
	a, b := mk("root a"), mk("root b")
	if _, err := db.AddReply(a, "reply 1", actorClaude(), false, false); err != nil {
		t.Fatal(err)
	}
	if _, err := db.AddReply(a, "reply 2", actorClaude(), false, false); err != nil {
		t.Fatal(err)
	}

	// Empty batch is a no-op.
	if out, err := db.EditMessages(nil); err != nil || len(out) != 0 {
		t.Fatalf("empty batch = %v err=%v", out, err)
	}
	// Defensive validation happens before any write.
	for _, e := range []MessageEdit{{ID: a, Seq: 1, Body: ""}, {ID: a, Seq: 0, Body: "x"}} {
		if _, err := db.EditMessages([]MessageEdit{e}); err == nil {
			t.Fatalf("invalid edit %+v must fail", e)
		}
	}
	if got, err := db.GetComment(a); err != nil || len(got.Messages) == 0 || got.Messages[0].Body != "root a" {
		t.Fatalf("invalid edit wrote body: %+v (%v)", got.Messages, err)
	}

	// A missing comment rolls back the whole batch, including a valid edit
	// before it.
	var missing *MissingCommentError
	if _, err := db.EditMessages([]MessageEdit{{ID: a, Seq: 1, Body: "changed"}, {ID: "missing-id", Seq: 1, Body: "x"}}); !errors.As(err, &missing) || missing.ID != "missing-id" {
		t.Fatalf("missing id error = %v", err)
	}
	if got, err := db.GetComment(a); err != nil || len(got.Messages) == 0 || got.Messages[0].Body != "root a" {
		t.Fatalf("missing id rollback failed: %+v (%v)", got.Messages, err)
	}
	// A missing message seq rolls back too and reports the thread shape.
	var msgMissing *MessageNotFoundError
	if _, err := db.EditMessages([]MessageEdit{{ID: b, Seq: 1, Body: "changed b"}, {ID: a, Seq: 9, Body: "x"}}); !errors.As(err, &msgMissing) || msgMissing.ID != a || msgMissing.Seq != 9 || msgMissing.Count != 3 || msgMissing.MaxSeq != 3 {
		t.Fatalf("missing seq error = %+v", err)
	}
	if got, err := db.GetComment(b); err != nil || len(got.Messages) == 0 || got.Messages[0].Body != "root b" {
		t.Fatalf("missing seq rollback failed: %+v (%v)", got.Messages, err)
	}

	// Capture pre-edit timestamps to verify edits keep message times and
	// refresh the comment's updated_at.
	before, err := db.GetComment(a)
	if err != nil {
		t.Fatalf("before snapshot: %v", err)
	}
	if len(before.Messages) != 3 {
		t.Fatalf("before messages = %+v", before.Messages)
	}
	rootCreated := before.Messages[0].CreatedAt
	// Sleep past the millisecond clock so updated_at must advance.
	time.Sleep(5 * time.Millisecond)

	// Valid batch: multiple edits on the same comment and across comments.
	out, err := db.EditMessages([]MessageEdit{
		{ID: a, Seq: 1, Body: "new root"},
		{ID: a, Seq: 3, Body: "new reply 2"},
		{ID: b, Seq: 1, Body: "new b"},
	})
	if err != nil || len(out) != 3 {
		t.Fatalf("EditMessages = %+v err=%v", out, err)
	}
	if out[0].Messages[0].Body != "new root" || out[1].Messages[2].Body != "new reply 2" || out[2].Messages[0].Body != "new b" {
		t.Fatalf("edited messages wrong: %+v / %+v / %+v", out[0].Messages, out[1].Messages, out[2].Messages)
	}
	// The reply keeps its author, seq and position; the root keeps its author.
	if out[1].Messages[0].Author != "ann" || out[1].Messages[2].Author != "Claude" || out[1].Messages[2].Seq != 3 || out[1].Messages[2].Body != "new reply 2" {
		t.Fatalf("metadata changed: %+v", out[1].Messages)
	}
	if !out[1].Messages[0].CreatedAt.Equal(rootCreated) {
		t.Fatalf("message created_at changed: got %v want %v", out[1].Messages[0].CreatedAt, rootCreated)
	}
	got, err := db.GetComment(a)
	if err != nil || len(got.Messages) != 3 || got.Messages[1].Body != "reply 1" || got.Messages[1].Seq != 2 {
		t.Fatalf("untouched message changed: %+v (%v)", got.Messages, err)
	}
	if !got.UpdatedAt.After(before.UpdatedAt) {
		t.Fatalf("updated_at not refreshed: before=%v after=%v", before.UpdatedAt, got.UpdatedAt)
	}
}
