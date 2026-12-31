package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/comment"
	"github.com/lonsty/diffwalk/internal/store"
)

// countJSONRepo builds a repo whose current scope holds 2 open, 1 resolved
// and 1 outdated comment (the outdated one anchored to a stale blob).
func countJSONRepo(t *testing.T) cliRepo {
	t.Helper()
	r := newCLIRepo(t)
	r.seedComment(t, "open one")
	r.seedComment(t, "open two")
	resID := r.seedComment(t, "resolved one")
	if code, _, errs := r.run(t, "", "resolve", resID, "--as", "Claude"); code != 0 {
		t.Fatalf("resolve: %q", errs)
	}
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
		Path: "a.txt", New: 2, Quote: "TWO", Blob: "stale-blob", Body: "outdated one",
	}, store.Actor{Name: "ann", Source: comment.SourceHuman}); err != nil {
		t.Fatal(err)
	}
	return r
}

func decodeListCounts(t *testing.T, out string) cliListCounts {
	t.Helper()
	var cnt cliListCounts
	if err := json.Unmarshal([]byte(out), &cnt); err != nil {
		t.Fatalf("count json: %v\n%s", err, out)
	}
	return cnt
}

func TestCommentListCountJSON(t *testing.T) {
	r := countJSONRepo(t)
	code, out, errs := r.run(t, "", "list", "--count", "--json")
	if code != 0 {
		t.Fatalf("count json: code=%d stderr=%q", code, errs)
	}
	cnt := decodeListCounts(t, out)
	if cnt.Total != 4 || cnt.Open != 2 || cnt.Resolved != 1 || cnt.Outdated != 1 || !cnt.OutdatedKnown {
		t.Fatalf("counts = %+v\n%s", cnt, out)
	}
	// The text --count agrees with total and is unchanged.
	code, text, _ := r.run(t, "", "list", "--count")
	if code != 0 || strings.TrimSpace(text) != "4 comments" {
		t.Fatalf("text count = %q", text)
	}

	// Filters apply to the breakdown: --status open, --status unresolved.
	code, out, _ = r.run(t, "", "list", "--count", "--json", "--status", "open")
	if code != 0 {
		t.Fatalf("status open count failed")
	}
	if cnt := decodeListCounts(t, out); cnt.Total != 2 || cnt.Open != 2 || cnt.Resolved != 0 || cnt.Outdated != 0 {
		t.Fatalf("status open = %+v", cnt)
	}
	code, out, _ = r.run(t, "", "list", "--count", "--json", "--status", "unresolved")
	if code != 0 {
		t.Fatalf("unresolved count failed")
	}
	if cnt := decodeListCounts(t, out); cnt.Total != 3 || cnt.Open != 2 || cnt.Outdated != 1 {
		t.Fatalf("unresolved = %+v", cnt)
	}
	// Text filter narrows too.
	code, out, _ = r.run(t, "", "list", "--count", "--json", "--text", "resolved")
	if code != 0 {
		t.Fatalf("text filter count failed")
	}
	if cnt := decodeListCounts(t, out); cnt.Total != 1 || cnt.Resolved != 1 {
		t.Fatalf("text filter = %+v", cnt)
	}

	// Paging applies after filtering/sorting: --limit 1 keeps one entry.
	code, out, _ = r.run(t, "", "list", "--count", "--json", "--limit", "1")
	if code != 0 {
		t.Fatalf("paged count failed")
	}
	paged := decodeListCounts(t, out)
	if paged.Total != 1 || paged.Open+paged.Resolved+paged.Outdated != 1 {
		t.Fatalf("paged = %+v", paged)
	}
	code, text, _ = r.run(t, "", "list", "--count", "--limit", "1")
	if code != 0 || strings.TrimSpace(text) != "1 comment" {
		t.Fatalf("paged text count = %q", text)
	}
	// Out-of-range page is an all-zero object.
	code, out, _ = r.run(t, "", "list", "--count", "--json", "--offset", "99")
	if code != 0 {
		t.Fatalf("out of range count failed")
	}
	if cnt := decodeListCounts(t, out); cnt.Total != 0 || cnt.Open != 0 || cnt.Resolved != 0 || cnt.Outdated != 0 {
		t.Fatalf("out of range = %+v", cnt)
	}
}

// TestCommentListCountJSONOutdatedUnknown: an explicit --scope that cannot
// derive outdated state reports outdatedKnown false and outdated 0.
func TestCommentListCountJSONOutdatedUnknown(t *testing.T) {
	r := countJSONRepo(t)
	t.Setenv("DIFFWALK_HOME", r.home)
	repo, err := discoverIn(r.dir)
	if err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	spec, err := deriveScope(repo, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	other := "3dot:" + spec.key
	actor := store.Actor{Name: "ann", Source: comment.SourceHuman}
	if _, err := db.CreateComment(store.NewComment{
		Scope: other, Mode: "three-dot", Kind: "mr", Base: spec.base,
		Path: "a.txt", New: 2, Quote: "TWO", Blob: repo.Fingerprint("", "a.txt"), Body: "other open",
	}, actor); err != nil {
		t.Fatal(err)
	}
	if _, err := db.CreateComment(store.NewComment{
		Scope: other, Mode: "three-dot", Kind: "mr", Base: spec.base,
		Path: "a.txt", New: 2, Quote: "TWO", Blob: repo.Fingerprint("", "a.txt"), Body: "other resolved",
	}, actor); err != nil {
		t.Fatal(err)
	}
	db.Close()
	// List the other scope via the CLI to find the thread to resolve.
	code, out, errs := r.run(t, "", "list", "--scope", other, "--json")
	if code != 0 {
		t.Fatalf("other scope list: %q", errs)
	}
	var cmds []cliComment
	if err := json.Unmarshal([]byte(out), &cmds); err != nil || len(cmds) != 2 {
		t.Fatalf("other scope comments = %s (%v)", out, err)
	}
	// Resolve the second other-scope thread directly through the store
	// (resolve with an explicit --scope needs --all; this test only covers the
	// count shape, not the resolve CLI path).
	db2, err := store.Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	for _, cm := range cmds {
		if len(cm.Messages) > 0 && cm.Messages[0].Body == "other resolved" {
			if _, err := db2.SetResolved(cm.ID, true, actor); err != nil {
				t.Fatal(err)
			}
		}
	}
	db2.Close()
	code, out, errs = r.run(t, "", "list", "--scope", other, "--count", "--json")
	if code != 0 {
		t.Fatalf("other scope count: code=%d stderr=%q", code, errs)
	}
	cnt := decodeListCounts(t, out)
	if cnt.OutdatedKnown || cnt.Outdated != 0 || cnt.Total != 2 || cnt.Open != 1 || cnt.Resolved != 1 {
		t.Fatalf("other scope count = %+v\n%s", cnt, out)
	}
}

func TestCommentListCountJSONRejectsJSONL(t *testing.T) {
	r := countJSONRepo(t)
	code, _, errs := r.run(t, "", "list", "--count", "--jsonl")
	if code != 2 || !strings.Contains(errs, "--jsonl cannot be combined with --json or --count") {
		t.Fatalf("count+jsonl: code=%d errs=%q", code, errs)
	}
}
