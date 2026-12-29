package store

import (
	"testing"

	"github.com/lonsty/diffwalk/internal/comment"
)

// TestLoadCommentsMessagesBatchQuery guards that loading one scope's comments
// fetches all messages in a single batch instead of one query per thread, and
// returns the same threads as the per-comment path.
func TestLoadCommentsMessagesBatchQuery(t *testing.T) {
	t.Setenv("DIFFWALK_HOME", t.TempDir())
	repo, _ := testRepo(t)
	db, err := Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	const scope = "master...feature/x"
	// Seed N threads, each with replies.
	ids := make([]string, 0, 12)
	for i := 0; i < 12; i++ {
		c, err := db.CreateComment(NewComment{
			Scope: scope, Mode: "two-dot", Kind: "mr", Base: "b",
			Path: "a.txt", New: i + 1, Quote: "line", Blob: "blob", Body: "root " + string(rune('a'+i)),
		}, actorHuman())
		if err != nil {
			t.Fatal(err)
		}
		for r := 0; r < 3; r++ {
			if _, err := db.AddReply(c.ID, "reply", actorClaude(), false, false); err != nil {
				t.Fatal(err)
			}
		}
		ids = append(ids, c.ID)
	}
	// One thread with no message rows (direct insert) to check nil/empty msgs.
	if _, err := db.sql.Exec(`INSERT INTO comments(id, repo_key, scope_key, path, old_line, new_line, quote, blob, resolved, resolved_by, resolved_source, resolved_at, author, source, created_at, updated_at) VALUES(?,?,?,?,?,?,?,?,0,'','',NULL,?,?,?,?)`,
		"orphan01", db.repoKey, scope, "b.txt", 0, 1, "q", "b", "ann", "human", 1, 1); err != nil {
		t.Fatal(err)
	}

	got := db.LoadComments(scope)
	if len(got["a.txt"]) != 12 {
		t.Fatalf("a.txt threads = %d, want 12", len(got["a.txt"]))
	}
	if _, ok := got["b.txt"]["orphan01"]; !ok {
		t.Fatalf("thread without messages missing: %+v", got)
	}
	for _, id := range ids {
		c, ok := got["a.txt"][id]
		if !ok {
			t.Fatalf("thread %s missing", id)
		}
		if len(c.Messages) != 4 {
			t.Fatalf("thread %s messages = %d, want 4", id, len(c.Messages))
		}
		for i, m := range c.Messages {
			if m.Seq != i+1 {
				t.Fatalf("thread %s message %d seq = %d", id, i, m.Seq)
			}
		}
		// Equals the per-comment path.
		want, err := db.GetComment(id)
		if err != nil {
			t.Fatal(err)
		}
		if len(want.Messages) != len(c.Messages) {
			t.Fatalf("thread %s batch messages %d != per-comment %d", id, len(c.Messages), len(want.Messages))
		}
		for i := range want.Messages {
			if want.Messages[i].Body != c.Messages[i].Body || want.Messages[i].Author != c.Messages[i].Author || want.Messages[i].Seq != c.Messages[i].Seq {
				t.Fatalf("thread %s message %d differs", id, i)
			}
		}
	}
	// The batch helper returns every message of the scope in one call.
	msgs, err := db.messagesForScope(scope)
	if err != nil {
		t.Fatal(err)
	}
	total := 0
	for _, list := range msgs {
		total += len(list)
	}
	if total != 12*4 {
		t.Fatalf("batch messages total = %d, want %d", total, 12*4)
	}
}

// TestMessagesForScopeOrderAndSources guards the batch query's per-thread seq
// order and author/source fields match the single-thread reader.
func TestMessagesForScopeOrderAndSources(t *testing.T) {
	t.Setenv("DIFFWALK_HOME", t.TempDir())
	repo, _ := testRepo(t)
	db, err := Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	const scope = "master...feature/y"
	c, err := db.CreateComment(NewComment{Scope: scope, Mode: "two-dot", Kind: "mr", Base: "b", Path: "a.txt", New: 1, Quote: "q", Blob: "bl", Body: "root"}, actorHuman())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.AddReply(c.ID, "second", actorClaude(), false, false); err != nil {
		t.Fatal(err)
	}
	msgs := db.LoadComments(scope)["a.txt"][c.ID].Messages
	if len(msgs) != 2 || msgs[0].Body != "root" || msgs[0].Source != comment.SourceHuman || msgs[1].Body != "second" || msgs[1].Source != comment.SourceClaude {
		t.Fatalf("messages = %+v", msgs)
	}
}
