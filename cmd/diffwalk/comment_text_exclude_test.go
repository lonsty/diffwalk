package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/comment"
	"github.com/lonsty/diffwalk/internal/store"
)

// TestCommentTextExcludeTerm guards --text !term excludes threads whose root
// or reply body contains the needle, combined with include terms (OR) by
// AND, across list/export/summary/review/send/resolve --all/delete --all.
func TestCommentTextExcludeTerm(t *testing.T) {
	r := newCLIRepo(t)
	claude := storeActorClaude()
	retryID := r.seedCommentAs(t, claude, "a.txt", "Please Retry this call")
	fixedID := r.seedCommentAs(t, claude, "a.txt", "retry is done now")
	if code, _, errs := r.run(t, "", "reply", fixedID, "--as", "Claude", "--message", "WIP still"); code != 0 {
		t.Fatalf("seed reply: %d %q", code, errs)
	}
	otherID := r.seedCommentAs(t, claude, "a.txt", "unrelated note")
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

	// Include + exclude: only threads with retry and without wip.
	code, out, errs := r.run(t, "", "list", "--json", "--text", "retry", "--text", "!wip")
	if code != 0 {
		t.Fatalf("list --text !wip: code=%d errs=%q", code, errs)
	}
	got := idsOf(out)
	if !got[retryID] || got[fixedID] || got[otherID] || len(got) != 1 {
		t.Fatalf("list --text retry !wip = %v, want only %s", got, retryID)
	}

	// Pure exclusion keeps every thread without the excluded word.
	code, out, _ = r.run(t, "", "list", "--json", "--text", "!retry")
	if code != 0 {
		t.Fatalf("pure exclude: code=%d", code)
	}
	got = idsOf(out)
	if got[retryID] || got[fixedID] || !got[otherID] {
		t.Fatalf("list --text !retry = %v, want only %s", got, otherID)
	}

	// Bare "!" and "!!" stay literal include terms.
	code, out, _ = r.run(t, "", "list", "--json", "--text", "!")
	if code != 0 {
		t.Fatalf("bare !: code=%d", code)
	}
	if len(idsOf(out)) != 0 {
		t.Fatalf("bare ! should match nothing: %s", out)
	}
	code, out, _ = r.run(t, "", "list", "--json", "--text", "!!")
	if code != 0 || len(idsOf(out)) != 0 {
		t.Fatalf("!! should match nothing: %s", out)
	}

	// --text needs a value still rejects empty/blank as before.
	if code, _, errs := r.run(t, "", "list", "--text="); code != 2 || !strings.Contains(errs, "--text needs a value") {
		t.Fatalf("--text=: code=%d errs=%q", code, errs)
	}
	if code, _, errs := r.run(t, "", "list", "--text", "  "); code != 2 || !strings.Contains(errs, "--text needs a value") {
		t.Fatalf("--text blank: code=%d errs=%q", code, errs)
	}

	// export excludes matching threads from the Markdown and JSON.
	code, out, _ = r.run(t, "", "export", "--json", "--text", "!retry")
	if code != 0 {
		t.Fatalf("export exclude: code=%d", code)
	}
	if strings.Contains(out, "Please Retry") || !strings.Contains(out, "unrelated note") {
		t.Fatalf("export --text !retry = %s", out)
	}

	// summary counts only the surviving threads.
	code, out, _ = r.run(t, "", "summary", "--json", "--text", "!retry")
	if code != 0 {
		t.Fatalf("summary exclude: code=%d", code)
	}
	var sum cliSummary
	if err := json.Unmarshal([]byte(out), &sum); err != nil || sum.Counts.Total != 1 {
		t.Fatalf("summary --text !retry = %+v (%v)", sum, err)
	}

	// review filters its comment counts the same way (three threads total,
	// two excluded by "!retry" leaving only otherID).
	code, out, _ = r.run(t, "", "review", "--json", "--text", "!retry")
	if code != 0 {
		t.Fatalf("review exclude: code=%d", code)
	}
	var rev reviewResult
	if err := json.Unmarshal([]byte(out), &rev); err != nil || rev.Comments.Total != 1 || rev.Comments.Open != 1 {
		t.Fatalf("review --text !retry = %+v (%v)", rev, err)
	}

	// send --dry-run uses the same filtered set: a real session fixture so
	// the command reaches the count instead of failing target resolution.
	fix := newSendConfigDir(t, "aaaaaaaa-1111-2222-3333-444444444444", "alpha", r.dir, "idle", "tok-a")
	t.Setenv("CLAUDE_CONFIG_DIR", fix.dir)
	code, out, errs = r.run(t, "", "send", "--to", "alpha", "--dry-run", "--json", "--text", "!retry")
	if code != 0 {
		t.Fatalf("send dry-run !retry: code=%d errs=%q", code, errs)
	}
	var sent cliSendResult
	if err := json.Unmarshal([]byte(out), &sent); err != nil || sent.Count != 1 {
		t.Fatalf("send --text !retry = %+v (%v)", sent, err)
	}

	// An exclusion that matches nothing keeps every thread, and the =! form
	// parses the same way.
	code, out, _ = r.run(t, "", "list", "--json", "--text", "!zzz")
	if code != 0 || len(idsOf(out)) != 3 {
		t.Fatalf("list --text !zzz = %s (code=%d)", out, code)
	}
	code, out, _ = r.run(t, "", "list", "--json", "--text=!wip")
	if code != 0 || len(idsOf(out)) != 2 {
		t.Fatalf("list --text=!wip = %s (code=%d)", out, code)
	}
	// A value with only whitespace after "!" stays a literal include term.
	code, out, _ = r.run(t, "", "list", "--json", "--text", "! ")
	if code != 0 || len(idsOf(out)) != 0 {
		t.Fatalf("list --text '! ' = %s (code=%d)", out, code)
	}

	// resolve --all --text !wip skips the excluded thread.
	code, _, errs = r.run(t, "", "resolve", "--all", "--text", "!wip", "--as", "Claude")
	if code != 0 {
		t.Fatalf("resolve --all --text !wip: code=%d errs=%q", code, errs)
	}
	// fixedID (wip reply) stays open; retryID and otherID resolve.
	for _, tc := range []struct {
		id     string
		closed bool
	}{{fixedID, false}, {retryID, true}, {otherID, true}} {
		_, js, _ := r.run(t, "", "show", tc.id, "--json")
		var c cliComment
		if json.Unmarshal([]byte(js), &c) != nil || c.Resolved != tc.closed {
			t.Fatalf("resolve !wip: %s resolved=%v want %v", tc.id, c.Resolved, tc.closed)
		}
	}

	// delete --all --text !wip --dry-run leaves everything in place.
	code, out, _ = r.run(t, "", "delete", "--all", "--text", "!wip", "--dry-run", "--json", "--as", "Claude")
	if code != 0 {
		t.Fatalf("delete --all --text !wip dry-run: code=%d", code)
	}
	var bulk cliBulkResult
	if err := json.Unmarshal([]byte(out), &bulk); err != nil || bulk.Count != 2 || !bulk.DryRun {
		t.Fatalf("delete dry-run !wip = %+v (%v)", bulk, err)
	}

	// reopen --all --text !wip reopens the two resolved threads but not the
	// excluded wip one (fixedID was never resolved, so it stays as is).
	code, _, errs = r.run(t, "", "reopen", "--all", "--text", "!wip", "--as", "Claude")
	if code != 0 {
		t.Fatalf("reopen --all --text !wip: code=%d errs=%q", code, errs)
	}
	for _, tc := range []struct {
		id     string
		closed bool
	}{{fixedID, false}, {retryID, false}, {otherID, false}} {
		_, js, _ := r.run(t, "", "show", tc.id, "--json")
		var c cliComment
		if json.Unmarshal([]byte(js), &c) != nil || c.Resolved != tc.closed {
			t.Fatalf("reopen !wip: %s resolved=%v want %v", tc.id, c.Resolved, tc.closed)
		}
	}
}

func storeActorClaude() store.Actor {
	return store.Actor{Name: "Claude", Source: comment.SourceClaude}
}

// TestCommentScopesMatchExcludeTerm guards scopes --match !term excludes
// matching scopes and combines with include terms (AND); prune follows.
func TestCommentScopesMatchExcludeTerm(t *testing.T) {
	r := newCLIRepo(t)
	seedScopesForMatch(t, r)
	// Existing scopes: master...feature/x (has a comment) and
	// origin/master...feature/other (empty). Exclude "other".
	code, out, errs := r.run(t, "", "scopes", "--match", "feature !other", "--jsonl")
	if code != 0 {
		t.Fatalf("scopes match !other: code=%d errs=%q", code, errs)
	}
	lines := nonEmptyLines(out)
	if len(lines) != 1 || strings.Contains(out, "other") {
		t.Fatalf("scopes --match feature !other = %q", out)
	}
	// A bare "!" stays a literal term (no scope contains it).
	code, out, _ = r.run(t, "", "scopes", "--match", "!", "--jsonl")
	if code != 0 || strings.TrimSpace(out) != "" {
		t.Fatalf("scopes --match ! = %q", out)
	}
	// prune --match respects the exclusion: the only empty scope (feature/other)
	// is excluded by !other, so nothing is selected.
	code, out, _ = r.run(t, "", "scopes", "--prune", "--empty", "--match", "feature !other", "--dry-run", "--json", "--as", "Claude")
	if code != 0 || strings.Contains(out, "feature/other") {
		t.Fatalf("prune --match feature !other = %s (code=%d)", out, code)
	}
	// Include-only prune candidate still selected to prove the exclusion did it.
	code, out, _ = r.run(t, "", "scopes", "--prune", "--empty", "--match", "feature", "--dry-run", "--json", "--as", "Claude")
	if code != 0 || !strings.Contains(out, "feature/other") {
		t.Fatalf("prune --match feature = %s (code=%d)", out, code)
	}
}
