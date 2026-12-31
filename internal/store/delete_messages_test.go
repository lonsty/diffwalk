package store

import (
	"errors"
	"testing"
)

func TestDeleteMessagesAtomic(t *testing.T) {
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
	if _, err := db.AddReply(a, "a reply 1", actorClaude(), false, false); err != nil {
		t.Fatal(err)
	}
	if _, err := db.AddReply(a, "a reply 2", actorClaude(), false, false); err != nil {
		t.Fatal(err)
	}
	if _, err := db.AddReply(b, "b reply 1", actorClaude(), false, false); err != nil {
		t.Fatal(err)
	}

	// Empty batch is a no-op.
	if out, scopes, err := db.DeleteMessages(nil); err != nil || len(out) != 0 || len(scopes) != 0 {
		t.Fatalf("empty batch = %v %v err=%v", out, scopes, err)
	}

	// A missing message rolls the whole batch back, including the valid thread
	// delete before it.
	var msgMissing *MessageNotFoundError
	if _, _, err := db.DeleteMessages([]MessageDelete{{ID: b, Seq: 0}, {ID: a, Seq: 9}}); !errors.As(err, &msgMissing) || msgMissing.ID != a || msgMissing.Seq != 9 {
		t.Fatalf("missing message error = %v", err)
	}
	if got, err := db.GetComment(b); err != nil || len(got.Messages) != 2 {
		t.Fatalf("rollback lost thread b: %+v (%v)", got.Messages, err)
	}

	// A missing id rolls back too.
	var missing *MissingCommentError
	if _, _, err := db.DeleteMessages([]MessageDelete{{ID: a, Seq: 2}, {ID: "missing-id", Seq: 0}}); !errors.As(err, &missing) || missing.ID != "missing-id" {
		t.Fatalf("missing id error = %v", err)
	}
	if got, err := db.GetComment(a); err != nil || len(got.Messages) != 3 {
		t.Fatalf("rollback lost message on a: %+v (%v)", got.Messages, err)
	}

	// seq 1 (root) is rejected and rolls back.
	var rootErr *RootMessageDeleteError
	if _, _, err := db.DeleteMessages([]MessageDelete{{ID: b, Seq: 0}, {ID: a, Seq: 1}}); !errors.As(err, &rootErr) || rootErr.ID != a {
		t.Fatalf("root delete error = %v", err)
	}
	if _, err := db.GetComment(b); err != nil {
		t.Fatalf("rollback lost thread b after root error: %v", err)
	}

	// Mixed batch in input order: delete thread b, then a's message 2.
	out, scopes, err := db.DeleteMessages([]MessageDelete{{ID: b, Seq: 0}, {ID: a, Seq: 2}})
	if err != nil {
		t.Fatalf("mixed batch: %v", err)
	}
	if len(out) != 2 || out[0].ID != b || len(out[0].Messages) != 2 || out[1].ID != a {
		t.Fatalf("batch out = %+v", out)
	}
	// a keeps root and message 3 (no renumbering), b is gone.
	if _, err := db.GetComment(b); !errors.Is(err, ErrCommentNotFound) {
		t.Fatalf("b still exists: %v", err)
	}
	got, err := db.GetComment(a)
	if err != nil || len(got.Messages) != 2 || got.Messages[0].Seq != 1 || got.Messages[1].Seq != 3 {
		t.Fatalf("a after msg delete = %+v (%v)", got.Messages, err)
	}
	if len(scopes) != 2 || scopes[0] != "s" || scopes[1] != "s" {
		t.Fatalf("scopes = %v", scopes)
	}
	// The scope updated_at advanced because of the deletes.
	var at int64
	if err := db.sql.QueryRow(`SELECT updated_at FROM scopes WHERE repo_key=? AND scope_key=?`, db.repoKey, "s").Scan(&at); err != nil || at <= 0 {
		t.Fatalf("scope updated_at = %d (%v)", at, err)
	}
	// Deleting a message that is already gone reports MessageNotFoundError.
	if _, _, err := db.DeleteMessages([]MessageDelete{{ID: a, Seq: 2}}); !errors.As(err, &msgMissing) {
		t.Fatalf("repeat message delete = %v", err)
	}
	// Deleting the whole thread removes the comment and its messages.
	out, scopes, err = db.DeleteMessages([]MessageDelete{{ID: a, Seq: 0}})
	if err != nil || len(out) != 1 || out[0].ID != a || len(scopes) != 1 {
		t.Fatalf("thread delete = %+v %v %v", out, scopes, err)
	}
	if _, err := db.GetComment(a); !errors.Is(err, ErrCommentNotFound) {
		t.Fatalf("a still exists: %v", err)
	}
}

// TestDeleteMessagesThreadAdvancesScope checks a whole-thread delete moves the
// scope's updated_at forward (the scope lookup must happen before the comment
// row is removed).
func TestDeleteMessagesThreadAdvancesScope(t *testing.T) {
	t.Setenv("DIFFWALK_HOME", t.TempDir())
	repo, _ := testRepo(t)
	db, _ := Open(repo)
	defer db.Close()
	c, err := db.CreateComment(NewComment{Scope: "s", Mode: "two-dot", Kind: "mr", Base: "b",
		Path: "a.txt", New: 2, Quote: "two", Blob: "blob1", Body: "root"}, actorHuman())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.sql.Exec(`UPDATE scopes SET updated_at=1 WHERE repo_key=? AND scope_key=?`, db.repoKey, "s"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := db.DeleteMessages([]MessageDelete{{ID: c.ID, Seq: 0}}); err != nil {
		t.Fatalf("thread delete: %v", err)
	}
	var at int64
	if err := db.sql.QueryRow(`SELECT updated_at FROM scopes WHERE repo_key=? AND scope_key=?`, db.repoKey, "s").Scan(&at); err != nil || at <= 1 {
		t.Fatalf("scope updated_at = %d, want > 1 (%v)", at, err)
	}
}
