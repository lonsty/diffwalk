package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/comment"
	"github.com/lonsty/diffwalk/internal/store"
)

// seedScopesForMatch creates two stored scopes: one with a comment (mr) and
// one empty (range).
func seedScopesForMatch(t *testing.T, r cliRepo) {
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
	if _, err := db.CreateComment(store.NewComment{
		Scope: spec.key, Mode: "two-dot", Kind: spec.kind, Base: spec.base,
		Path: "a.txt", New: 2, Quote: "TWO", Blob: repo.Fingerprint("", "a.txt"), Body: "note",
	}, store.Actor{Name: "ann", Source: comment.SourceHuman}); err != nil {
		t.Fatal(err)
	}
	// An empty scope with a distinct key.
	db.RecordBase("origin/master...feature/other", "0123456789abcdef0123456789abcdef01234567")
}

func TestCommentScopesMatchAndUpdatedAt(t *testing.T) {
	r := newCLIRepo(t)
	seedScopesForMatch(t, r)
	// Without --match both scopes list, each with updatedAt and comments.
	code, out, errs := r.run(t, "", "scopes", "--jsonl")
	if code != 0 {
		t.Fatalf("scopes jsonl: code=%d stderr=%q", code, errs)
	}
	var all []cliScope
	for _, line := range nonEmptyLines(out) {
		var sc cliScope
		if err := json.Unmarshal([]byte(line), &sc); err != nil {
			t.Fatalf("scope jsonl decode: %v\n%s", err, line)
		}
		all = append(all, sc)
	}
	if len(all) != 2 {
		t.Fatalf("scopes = %+v, want 2", all)
	}
	for _, sc := range all {
		if sc.UpdatedAt == "" {
			t.Fatalf("scope missing updatedAt: %+v", sc)
		}
	}
	// --match filters by key/kind/mode terms (all must match).
	code, out, errs = r.run(t, "", "scopes", "--match", "feature/other", "--jsonl")
	if code != 0 {
		t.Fatalf("scopes match: code=%d stderr=%q", code, errs)
	}
	lines := nonEmptyLines(out)
	if len(lines) != 1 || !strings.Contains(lines[0], "feature/other") {
		t.Fatalf("match jsonl = %q", out)
	}
	// Multi-term AND, case-insensitive.
	code, out, _ = r.run(t, "", "scopes", "--match", "FEATURE other", "--jsonl")
	if code != 0 || len(nonEmptyLines(out)) != 1 {
		t.Fatalf("multi-term match = %q", out)
	}
	code, out, _ = r.run(t, "", "scopes", "--match", "feature zzz", "--jsonl")
	if code != 0 || strings.TrimSpace(out) != "" {
		t.Fatalf("non-matching terms = %q", out)
	}
	// Combined with --empty and --prune --dry-run: only the matching empty
	// scope is a prune candidate.
	code, out, errs = r.run(t, "", "scopes", "--prune", "--empty", "--match", "feature", "--dry-run", "--as", "Claude")
	if code != 0 {
		t.Fatalf("prune dry-run match: code=%d stderr=%q", code, errs)
	}
	if !strings.Contains(out, "feature/other would be pruned") || strings.Contains(out, "master...feature/x would be pruned") {
		t.Fatalf("prune match output = %q", out)
	}
	// A named key outside the match is treated as not found (no output).
	code, out, _ = r.run(t, "", "scopes", "--prune", "--match", "feature/other", "--dry-run", "--as", "Claude", "master...feature/x")
	if code != 0 || strings.Contains(out, "master...feature/x") {
		t.Fatalf("named key outside match: code=%d out=%q", code, out)
	}
	// Text listing respects --match too.
	code, out, _ = r.run(t, "", "scopes", "--match", "feature/other")
	if code != 0 || !strings.Contains(out, "feature/other") || strings.Contains(out, "master...feature/x") {
		t.Fatalf("scopes text match = %q", out)
	}
}
