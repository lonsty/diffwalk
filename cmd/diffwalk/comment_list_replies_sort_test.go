package main

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/lonsty/diffwalk/internal/comment"
	"github.com/lonsty/diffwalk/internal/store"
)

func TestCommentListSortReplies(t *testing.T) {
	r := newCLIRepo(t)
	ann := store.Actor{Name: "ann", Source: comment.SourceHuman}
	a1 := r.seedCommentAs(t, ann, "a.txt", "one message")
	b1 := r.seedCommentAs(t, ann, "a.txt", "three messages")
	c1 := r.seedCommentAs(t, ann, "a.txt", "two messages")
	// b1 gets two replies (3 messages), c1 one reply (2 messages).
	for _, msg := range []string{"r1", "r2"} {
		if code, _, errs := r.run(t, "", "reply", b1, "--as", "ann", "--message", msg); code != 0 {
			t.Fatalf("reply b1: %d %q", code, errs)
		}
	}
	if code, _, errs := r.run(t, "", "reply", c1, "--as", "ann", "--message", "r1"); code != 0 {
		t.Fatalf("reply c1: %d %q", code, errs)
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
	got := order("--sort", "replies")
	// b1 (3) first, c1 (2) second, a1 (1) last; equal counts fall back to
	// the default path/line/created/id order.
	if len(got) != 3 || got[0] != b1 || got[1] != c1 || got[2] != a1 {
		t.Fatalf("replies order = %v, want %v %v %v", got, b1, c1, a1)
	}
	rev := order("--sort", "replies", "--reverse")
	if len(rev) != 3 || rev[0] != a1 || rev[1] != c1 || rev[2] != b1 {
		t.Fatalf("replies reverse = %v", rev)
	}
	// Text and --jsonl follow the same order; --count is unaffected.
	code, text, errs := r.run(t, "", "list", "--sort", "replies")
	if code != 0 {
		t.Fatalf("text: code=%d errs=%q", code, errs)
	}
	lines := strings.Split(strings.TrimSpace(text), "\n")
	// The first line is the scope header; the comment lines follow.
	if len(lines) != 4 || !strings.HasPrefix(lines[1], b1+" ") || !strings.HasPrefix(lines[3], a1+" ") {
		t.Fatalf("text replies order:\n%s", text)
	}
	code, jsonl, errs := r.run(t, "", "list", "--jsonl", "--sort", "replies")
	if code != 0 {
		t.Fatalf("jsonl: code=%d errs=%q", code, errs)
	}
	var jsonlIDs []string
	for _, line := range strings.Split(strings.TrimSpace(jsonl), "\n") {
		var it cliComment
		if err := json.Unmarshal([]byte(line), &it); err != nil {
			t.Fatalf("jsonl: %v", err)
		}
		jsonlIDs = append(jsonlIDs, it.ID)
	}
	if strings.Join(jsonlIDs, ",") != strings.Join(got, ",") {
		t.Fatalf("jsonl order = %v, want %v", jsonlIDs, got)
	}
	if code, out, _ := r.run(t, "", "list", "--count", "--sort", "replies"); code != 0 || out != "3 comments\n" {
		t.Fatalf("count replies: code=%d out=%q", code, out)
	}
	// Unknown sort lists replies among the accepted keys.
	if code, _, errs := r.run(t, "", "list", "--sort", "bogus"); code != 2 || !strings.Contains(errs, "replies") {
		t.Fatalf("unknown sort: code=%d stderr=%q", code, errs)
	}
	// --sort replies combines with --status and --reverse.
	if got := order("--sort", "replies", "--status", "open", "--reverse"); len(got) != 3 || got[0] != a1 {
		t.Fatalf("replies filtered reverse = %v", got)
	}
}

// TestCommentListSortRepliesTieBreak checks equal message counts keep the
// default path/line/created/id order.
func TestCommentListSortRepliesTieBreak(t *testing.T) {
	r := newCLIRepo(t)
	ann := store.Actor{Name: "ann", Source: comment.SourceHuman}
	a1 := r.seedCommentAs(t, ann, "a.txt", "first")
	time.Sleep(5 * time.Millisecond)
	a2 := r.seedCommentAs(t, ann, "a.txt", "second")
	code, out, errs := r.run(t, "", "list", "--json", "--sort", "replies")
	if code != 0 {
		t.Fatalf("list: code=%d errs=%q", code, errs)
	}
	var items []cliComment
	if err := json.Unmarshal([]byte(out), &items); err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 || items[0].ID != a1 || items[1].ID != a2 {
		t.Fatalf("tie order = %+v", items)
	}
}
