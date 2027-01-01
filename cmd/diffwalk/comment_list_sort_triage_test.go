package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/comment"
	"github.com/lonsty/diffwalk/internal/store"
)

func TestCommentListSortTriageOpenOutdated(t *testing.T) {
	// A repo with three changed files gives one open, one resolved and one
	// outdated comment, so each triage key has a unique expected order.
	r := newCLIRepo(t)
	// Add two more changed files to the feature branch.
	for _, name := range []string{"b.txt", "c.txt"} {
		if err := writeRepoFile(r.dir, name, "one\ntwo\n"); err != nil {
			t.Fatal(err)
		}
	}
	runGit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = r.dir
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	runGit("add", "-A")
	runGit("commit", "-qm", "add b c")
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
	mk := func(path, body, blob string, resolved bool) string {
		t.Helper()
		c, err := db.CreateComment(store.NewComment{
			Scope: spec.key, Mode: "two-dot", Kind: spec.kind, Base: spec.base,
			Path: path, New: 1, Quote: "one", Blob: blob, Body: body,
		}, store.Actor{Name: "ann", Source: comment.SourceHuman})
		if err != nil {
			t.Fatal(err)
		}
		if resolved {
			if _, err := db.SetResolved(c.ID, true, store.Actor{Name: "ann", Source: comment.SourceHuman}); err != nil {
				t.Fatal(err)
			}
		}
		return c.ID
	}
	// Files a/b/c are changed; d.txt is not, so its comment is outdated.
	blobA := repo.Fingerprint("", "a.txt")
	blobB := repo.Fingerprint("", "b.txt")
	openID := mk("a.txt", "open a", blobA, false)
	resID := mk("b.txt", "resolved b", blobB, true)
	outID := mk("c.txt", "outdated c", "stale-blob", false)
	order := func(args ...string) []string {
		t.Helper()
		code, out, errs := r.run(t, "", append([]string{"list", "--json"}, args...)...)
		if code != 0 {
			t.Fatalf("list %v: code=%d errs=%q", args, code, errs)
		}
		var items []cliComment
		if err := json.Unmarshal([]byte(out), &items); err != nil {
			t.Fatal(err)
		}
		ids := make([]string, 0, len(items))
		for _, it := range items {
			ids = append(ids, it.ID)
		}
		return ids
	}
	// Default path order: a(open), b(resolved), c(outdated).
	if got := order(); len(got) != 3 || got[0] != openID || got[1] != resID || got[2] != outID {
		t.Fatalf("default order = %v", got)
	}
	// unresolved: open + outdated before resolved; tie-break path order puts
	// open (a) then outdated (c), then resolved (b).
	if got := order("--sort", "unresolved"); len(got) != 3 || got[0] != openID || got[1] != outID || got[2] != resID {
		t.Fatalf("unresolved order = %v, want a c b", got)
	}
	// open: open first, then the rest in path order.
	if got := order("--sort", "open"); len(got) != 3 || got[0] != openID || got[1] != resID || got[2] != outID {
		t.Fatalf("open order = %v", got)
	}
	// outdated: outdated first, then the rest in path order.
	if got := order("--sort", "outdated"); len(got) != 3 || got[0] != outID || got[1] != openID || got[2] != resID {
		t.Fatalf("outdated order = %v (open=%s res=%s out=%s)", got, openID, resID, outID)
	}
	// --reverse flips each order.
	if got := order("--sort", "outdated", "--reverse"); len(got) != 3 || got[0] != resID || got[1] != openID || got[2] != outID {
		t.Fatalf("outdated reverse = %v", got)
	}
	// Text and JSONL follow the same order; unknown sort lists all keys.
	code, text, errs := r.run(t, "", "list", "--sort", "outdated")
	if code != 0 {
		t.Fatalf("text: %d %q", code, errs)
	}
	if !strings.Contains(text, outID) {
		t.Fatalf("text outdated missing row:\n%s", text)
	}
	code, lout, errs := r.run(t, "", "list", "--sort", "unresolved", "--jsonl")
	if code != 0 {
		t.Fatalf("jsonl: %d %q", code, errs)
	}
	var jsonlIDs []string
	for _, line := range strings.Split(strings.TrimSpace(lout), "\n") {
		var it cliComment
		if err := json.Unmarshal([]byte(line), &it); err != nil {
			t.Fatal(err)
		}
		jsonlIDs = append(jsonlIDs, it.ID)
	}
	if got := order("--sort", "unresolved"); strings.Join(jsonlIDs, ",") != strings.Join(got, ",") {
		t.Fatalf("jsonl order = %v, want %v", jsonlIDs, got)
	}
	if code, _, errs := r.run(t, "", "list", "--sort", "bogus"); code != 2 || !strings.Contains(errs, "unresolved") || !strings.Contains(errs, "open") || !strings.Contains(errs, "outdated") {
		t.Fatalf("unknown sort: code=%d errs=%q", code, errs)
	}
	// Explicit --scope cannot derive outdated state: open/outdated fail exit 1.
	if code, _, errs := r.run(t, "", "list", "--scope", spec.key, "--sort", "outdated"); code != 1 || !strings.Contains(errs, "--sort outdated") || !strings.Contains(errs, "--scope") {
		t.Fatalf("explicit scope outdated sort: code=%d errs=%q", code, errs)
	}
	if code, _, errs := r.run(t, "", "list", "--scope", spec.key, "--sort", "open"); code != 1 || !strings.Contains(errs, "--sort open") {
		t.Fatalf("explicit scope open sort: code=%d errs=%q", code, errs)
	}
	// unresolved does not need outdated state and still lists under --scope.
	if code, out, errs := r.run(t, "", "list", "--scope", spec.key, "--sort", "unresolved", "--json"); code != 0 || !strings.Contains(out, resID) {
		t.Fatalf("explicit scope unresolved sort: code=%d out=%q errs=%q", code, out, errs)
	}
	// Both --status and a state-dependent --sort under --scope name both.
	if code, _, errs := r.run(t, "", "list", "--scope", spec.key, "--sort", "outdated", "--status", "open"); code != 1 || !strings.Contains(errs, "--status and --sort outdated") {
		t.Fatalf("both known error: code=%d errs=%q", code, errs)
	}
	// A resolved comment that is also outdated counts as unresolved (outdated
	// wins over resolved, matching the TUI and --status unresolved).
	r2 := newCLIRepo(t)
	t.Setenv("DIFFWALK_HOME", r2.home)
	repo2, err := discoverIn(r2.dir)
	if err != nil {
		t.Fatal(err)
	}
	db2, err := store.Open(repo2)
	if err != nil {
		t.Fatal(err)
	}
	defer db2.Close()
	spec2, err := deriveScope(repo2, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	blob := repo2.Fingerprint("", "a.txt")
	mk2 := func(body, blob string, resolved bool) string {
		c, err := db2.CreateComment(store.NewComment{
			Scope: spec2.key, Mode: "two-dot", Kind: spec2.kind, Base: spec2.base,
			Path: "a.txt", New: 2, Quote: "TWO", Blob: blob, Body: body,
		}, store.Actor{Name: "ann", Source: comment.SourceHuman})
		if err != nil {
			t.Fatal(err)
		}
		if resolved {
			if _, err := db2.SetResolved(c.ID, true, store.Actor{Name: "ann", Source: comment.SourceHuman}); err != nil {
				t.Fatal(err)
			}
		}
		return c.ID
	}
	plainResolved := mk2("plain resolved", blob, true)
	_ = mk2("open one", blob, false)
	resolvedOutdated := mk2("resolved outdated", "stale-blob", true)
	idsFor := func(out string) []string {
		var ids []string
		for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
			var it cliComment
			if err := json.Unmarshal([]byte(line), &it); err != nil {
				t.Fatal(err)
			}
			ids = append(ids, it.ID)
		}
		return ids
	}
	code, out, errs := r2.run(t, "", "list", "--sort", "unresolved", "--jsonl")
	if code != 0 {
		t.Fatalf("resolved-outdated unresolved sort: code=%d errs=%q", code, errs)
	}
	ids := idsFor(out)
	if len(ids) != 3 || ids[len(ids)-1] != plainResolved {
		t.Fatalf("unresolved forward: got %v, want plain resolved (%s) last", ids, plainResolved)
	}
	if !containsID(ids[:2], resolvedOutdated) {
		t.Fatalf("unresolved forward: resolved outdated %s not in unresolved group: %v", resolvedOutdated, ids)
	}
	code, out, errs = r2.run(t, "", "list", "--sort", "unresolved", "--reverse", "--jsonl")
	if code != 0 {
		t.Fatalf("resolved-outdated reverse: code=%d errs=%q", code, errs)
	}
	rev := idsFor(out)
	if len(rev) != 3 || rev[0] != plainResolved {
		t.Fatalf("unresolved reverse: got %v, want plain resolved (%s) first", rev, plainResolved)
	}
	// --status unresolved agrees: the resolved-outdated row is listed.
	code, out, errs = r2.run(t, "", "list", "--status", "unresolved", "--jsonl")
	if code != 0 || !containsID(idsFor(out), resolvedOutdated) || containsID(idsFor(out), plainResolved) {
		t.Fatalf("status unresolved: code=%d out=%q errs=%q", code, out, errs)
	}
}

func TestCommentListSortTriageCompletion(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish"} {
		var o, e strings.Builder
		cc := &completionCLI{stdout: &o, stderr: &e}
		if code := cc.run([]string{shell}); code != 0 {
			t.Fatalf("completion %s failed: %s", shell, e.String())
		}
		script := o.String()
		found := false
		for _, line := range strings.Split(script, "\n") {
			if !strings.Contains(line, "comment:list") && !strings.Contains(line, "subcommand_from list") {
				continue
			}
			joined := line
			for _, q := range []string{"'", "\""} {
				joined = strings.ReplaceAll(joined, q, " ")
			}
			fields := strings.Fields(joined)
			pos := -1
			for i, f := range fields {
				if f == "replies" {
					pos = i
					break
				}
			}
			if !strings.Contains(line, "--sort") || pos < 0 || pos+4 >= len(fields) {
				continue
			}
			if fields[pos+1] == "author" && fields[pos+2] == "unresolved" && fields[pos+3] == "open" && fields[pos+4] == "outdated" {
				found = true
			}
		}
		if !found {
			t.Fatalf("%s completion missing list --sort triage keys", shell)
		}
	}
}
