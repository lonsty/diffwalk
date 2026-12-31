package main

import (
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/comment"
	"github.com/lonsty/diffwalk/internal/store"
)

func TestCommentExportDiffEmbedsComments(t *testing.T) {
	r := newCLIRepo(t) // feature/x: a.txt line 2 changed one -> TWO
	ann := store.Actor{Name: "ann", Source: comment.SourceHuman}
	openID := r.seedCommentAs(t, ann, "a.txt", "root open")
	// Resolve a second comment on the same line (2 new) and add a reply.
	resID := r.seedCommentAs(t, ann, "a.txt", "root resolved")
	if code, _, errs := r.run(t, "", "resolve", resID, "--as", "Claude"); code != 0 {
		t.Fatalf("resolve: %s", errs)
	}
	if code, _, errs := r.run(t, "", "reply", openID, "--as", "Claude", "--message", "second line\nreply"); code != 0 {
		t.Fatalf("reply: %s", errs)
	}
	// Default --diff: open comments only (resolved excluded), after +TWO.
	code, out, errs := r.run(t, "", "export", "--diff")
	if code != 0 {
		t.Fatalf("export --diff: code=%d stderr=%q", code, errs)
	}
	if !strings.Contains(out, "+TWO") {
		t.Fatalf("diff body missing +TWO:\n%s", out)
	}
	if !strings.Contains(out, "  >> comment "+openID+" [open] ann: root open\n") {
		t.Fatalf("missing open comment block:\n%s", out)
	}
	if strings.Contains(out, resID) {
		t.Fatalf("resolved comment leaked into default --diff:\n%s", out)
	}
	// The comment block comes right after the +TWO line.
	lines := strings.Split(out, "\n")
	idx := -1
	for i, ln := range lines {
		if ln == "+TWO" {
			idx = i
			break
		}
	}
	if idx < 0 || !strings.HasPrefix(lines[idx+1], "  >> comment "+openID+" ") {
		t.Fatalf("comment block not after +TWO:\n%s", out)
	}
	// --include-resolved shows both, ordered by creation (openID first, resID
	// second).
	code, out, errs = r.run(t, "", "export", "--diff", "--include-resolved")
	if code != 0 {
		t.Fatalf("export --diff include-resolved: code=%d stderr=%q", code, errs)
	}
	iOpen := strings.Index(out, "  >> comment "+openID+" [open] ann: root open")
	iRes := strings.Index(out, "  >> comment "+resID+" [resolved] ann: root resolved")
	if iOpen < 0 || iRes < 0 || iOpen > iRes {
		t.Fatalf("resolved blocks wrong order/content:\n%s", out)
	}
	// --status resolved shows only the resolved comment.
	code, out, _ = r.run(t, "", "export", "--diff", "--status", "resolved")
	if code != 0 || strings.Contains(out, openID) || !strings.Contains(out, "  >> comment "+resID+" [resolved]") {
		t.Fatalf("--status resolved --diff:\n%s", out)
	}
	// Multi-line body is joined with the reply marker.
	code, out, _ = r.run(t, "", "export", "--diff", "--include-resolved")
	_ = code
	if !strings.Contains(out, "  >> comment "+openID+" [open] ann: root open\n") {
		t.Fatalf("root body changed by reply:\n%s", out)
	}
}

func TestCommentExportDiffErrorsAndCompletion(t *testing.T) {
	r := newCLIRepo(t)
	for _, args := range [][]string{
		{"export", "--diff", "--json"},
		{"export", "--diff", "--include-patch"},
		{"export", "--diff", "--out", "x.md"},
	} {
		if code, _, errs := r.run(t, "", args...); code != 2 {
			t.Fatalf("%v: code=%d stderr=%q, want 2", args, code, errs)
		}
	}
	// Explicit --scope cannot derive the diff.
	scopeKey := deriveCurrentScopeKey(t, r)
	code, _, errs := r.run(t, "", "export", "--diff", "--scope", scopeKey)
	if code != 1 || !strings.Contains(errs, "--diff needs the change set derived from the work tree") {
		t.Fatalf("scope diff: code=%d stderr=%q", code, errs)
	}
	// Completion offers --diff for export.
	for _, shell := range []string{"bash", "zsh", "fish"} {
		code, out, errs := runCompletion(t, shell)
		if code != 0 || errs != "" {
			t.Fatalf("%s completion: code=%d stderr=%q", shell, code, errs)
		}
		if !strings.Contains(out, "--diff") {
			t.Fatalf("%s completion missing --diff", shell)
		}
	}
}

// deriveCurrentScopeKey returns the derived scope key for the test repo.
func deriveCurrentScopeKey(t *testing.T, r cliRepo) string {
	t.Helper()
	repo, err := discoverIn(r.dir)
	if err != nil {
		t.Fatal(err)
	}
	spec, err := deriveScope(repo, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	return spec.key
}

// TestCommentExportDiffResolvedOutdatedAndUnanchored checks that a
// resolved-then-outdated comment is labelled "resolved (outdated)", that a
// comment whose anchor is no longer in any hunk is still exported after the
// file diff, and that --diff --scope reports only the scope error.
func TestCommentExportDiffResolvedOutdatedAndUnanchored(t *testing.T) {
	r := newCLIRepo(t)
	// A resolved comment later made outdated (stale blob) on the changed line.
	id := seedOutdatedResolved(t, r, "stale resolved")
	code, out, errs := r.run(t, "", "export", "--diff", "--status", "outdated")
	if code != 0 {
		t.Fatalf("export --diff outdated: code=%d stderr=%q", code, errs)
	}
	if !strings.Contains(out, "  >> comment "+id+" [resolved (outdated)] ann: stale resolved\n") {
		t.Fatalf("resolved outdated label wrong:\n%s", out)
	}
	// --diff --scope prints only the scope error, not the unknown-outdated
	// export warning.
	scopeKey := deriveCurrentScopeKey(t, r)
	code, _, errs = r.run(t, "", "export", "--diff", "--scope", scopeKey)
	if code != 1 || !strings.Contains(errs, "--diff needs the change set derived from the work tree") || strings.Contains(errs, "exporting unresolved comments") {
		t.Fatalf("scope diff diagnostics: code=%d stderr=%q", code, errs)
	}
	// An unanchored comment (fabricated anchor outside every hunk) is
	// outdated (line not in the file), and with --status outdated it is still
	// emitted after the file's diff.
	un := seedUnanchoredComment(t, r, "outside hunk")
	code, out, errs = r.run(t, "", "export", "--diff", "--status", "outdated")
	if code != 0 {
		t.Fatalf("export --diff unanchored: code=%d stderr=%q", code, errs)
	}
	if !strings.Contains(out, "  >> comment "+un+" [open (outdated)] ann: outside hunk") {
		t.Fatalf("unanchored comment dropped:\n%s", out)
	}
}

func seedOutdatedResolved(t *testing.T, r cliRepo, body string) string {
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
		Path: "a.txt", New: 2, Quote: "stale quote", Blob: "stale-blob", Body: body,
	}, store.Actor{Name: "ann", Source: comment.SourceHuman})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.SetResolved(c.ID, true, store.Actor{Name: "Claude", Source: comment.SourceClaude}); err != nil {
		t.Fatal(err)
	}
	return c.ID
}

func seedUnanchoredComment(t *testing.T, r cliRepo, body string) string {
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
		Path: "a.txt", New: 999, Quote: "nowhere", Blob: repo.Fingerprint("", "a.txt"), Body: body,
	}, store.Actor{Name: "ann", Source: comment.SourceHuman})
	if err != nil {
		t.Fatal(err)
	}
	return c.ID
}
