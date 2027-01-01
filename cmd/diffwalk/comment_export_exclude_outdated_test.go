package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/comment"
	"github.com/lonsty/diffwalk/internal/store"
)

// seedCommentWithQuote creates a fresh human comment on a.txt line 2 with a
// caller-chosen quote so it stays current after the file was edited.
func seedCommentWithQuote(t *testing.T, r cliRepo, body, quote string) string {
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
		Path: "a.txt", New: 2, Quote: quote, Blob: repo.Fingerprint("", "a.txt"), Body: body,
	}, store.Actor{Name: "ann", Source: comment.SourceHuman})
	if err != nil {
		t.Fatal(err)
	}
	return c.ID
}

func writeTestFile(t *testing.T, dir, rel, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, rel), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestCommentExportExcludeOutdated: --exclude-outdated drops outdated comments
// from every export form, is rejected with --status outdated, and needs a
// derived scope (outdated state) to work.
func TestCommentExportExcludeOutdated(t *testing.T) {
	r := newCLIRepo(t)
	openID := r.seedComment(t, "still open")
	staleID := r.seedComment(t, "will go stale")
	resolvedID := r.seedComment(t, "resolved note")
	if code, _, errs := r.run(t, "", "resolve", resolvedID, "--as", "Claude"); code != 0 {
		t.Fatalf("resolve: %s", errs)
	}
	// Edit a.txt so the three seeded comments (quote "TWO") become outdated,
	// then add fresh open/resolved comments anchored to the edited text.
	writeTestFile(t, r.dir, "a.txt", "one\nTWO edited\n")
	freshID := seedCommentWithQuote(t, r, "fresh open", "TWO edited")
	freshResolvedID := seedCommentWithQuote(t, r, "fresh resolved", "TWO edited")
	if code, _, errs := r.run(t, "", "resolve", freshResolvedID, "--as", "Claude"); code != 0 {
		t.Fatalf("resolve fresh: %s", errs)
	}
	_ = openID
	_ = staleID
	_ = resolvedID
	// Sanity: list --status outdated sees the outdated ones.
	code, listOut, errs := r.run(t, "", "list", "--status", "outdated", "--json")
	if code != 0 || !strings.Contains(listOut, staleID) {
		t.Fatalf("outdated list: code=%d errs=%q out=%q", code, errs, listOut)
	}
	// Default export skips outdated anyway; with --include-resolved it would
	// include resolved comments but not outdated; --status unresolved +
	// --exclude-outdated keeps only the fresh open comment.
	code, out, errs := r.run(t, "", "export", "--status", "unresolved", "--exclude-outdated")
	if code != 0 {
		t.Fatalf("export exclude-outdated: code=%d errs=%q", code, errs)
	}
	if !strings.Contains(out, freshID) {
		t.Fatalf("fresh open comment missing:\n%s", out)
	}
	if strings.Contains(out, staleID) {
		t.Fatalf("outdated comment not excluded:\n%s", out)
	}
	// --status resolved --include-resolved still works with --exclude-outdated
	// and drops only outdated rows.
	code, out, errs = r.run(t, "", "export", "--status", "resolved", "--include-resolved", "--exclude-outdated")
	if code != 0 || !strings.Contains(out, freshResolvedID) || strings.Contains(out, freshID) || strings.Contains(out, staleID) {
		t.Fatalf("resolved export: code=%d errs=%q\n%s", code, errs, out)
	}
	// JSON and JSONL exports honour the flag too.
	code, jout, _ := r.run(t, "", "export", "--json", "--status", "unresolved", "--exclude-outdated")
	if code != 0 || !strings.Contains(jout, freshID) || strings.Contains(jout, staleID) {
		t.Fatalf("json export with exclude: code=%d\n%s", code, jout)
	}
	code, lout, _ := r.run(t, "", "export", "--jsonl", "--status", "unresolved", "--exclude-outdated")
	if code != 0 || !strings.Contains(lout, freshID) || strings.Contains(lout, staleID) {
		t.Fatalf("jsonl export with exclude: code=%d\n%s", code, lout)
	}
	// --diff output and --out - also drop the outdated comment.
	code, dout, _ := r.run(t, "", "export", "--diff", "--status", "unresolved", "--exclude-outdated")
	if code != 0 || strings.Contains(dout, staleID) {
		t.Fatalf("diff export with exclude: code=%d\n%s", code, dout)
	}
	code, oout, _ := r.run(t, "", "export", "--status", "unresolved", "--exclude-outdated", "--out", "-")
	if code != 0 || !strings.Contains(oout, freshID) || strings.Contains(oout, staleID) {
		t.Fatalf("out - export with exclude: code=%d\n%s", code, oout)
	}
	// Mutex: --status outdated + --exclude-outdated exits 2.
	code, _, errs = r.run(t, "", "export", "--status", "outdated", "--exclude-outdated")
	if code != 2 || !strings.Contains(errs, "--exclude-outdated cannot be combined with --status outdated") {
		t.Fatalf("mutex: code=%d errs=%q", code, errs)
	}
	// Explicit --scope (outdated unknown) exits 1 with the specific hint.
	code, _, errs = r.run(t, "", "export", "--scope", "master...feature/x", "--exclude-outdated")
	if code != 1 || !strings.Contains(errs, "--exclude-outdated cannot tell outdated state") {
		t.Fatalf("explicit scope: code=%d errs=%q", code, errs)
	}
}
