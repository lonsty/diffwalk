package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/comment"
	"github.com/lonsty/diffwalk/internal/store"
)

// summarySortRepo builds a feature-branch repo with three changed files and
// seeds comments with distinct statuses:
//
//	a.txt: 2 open, most recently updated
//	b.txt: 3 resolved
//	c.txt: 2 open + 1 outdated
func summarySortRepo(t *testing.T) cliRepo {
	t.Helper()
	r := newCLIRepo(t)
	runGit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = r.dir
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	write := func(name, body string) {
		if err := os.WriteFile(filepath.Join(r.dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	runGit("checkout", "-q", "master")
	write("b.txt", "b1\nb2\nb3\n")
	write("c.txt", "c1\nc2\nc3\n")
	runGit("add", "-A")
	runGit("commit", "-qm", "more base")
	runGit("checkout", "-q", "feature/x")
	write("b.txt", "b1\nB2\nb3\n")
	write("c.txt", "c1\nC2\nc3\n")
	runGit("add", "-A")
	runGit("commit", "-qm", "more feature")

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
	// Line 2 of each file is the modified line; the quote and blob must match
	// what outdatedMap compares (file fingerprint plus the line's quote).
	quoteOf := map[string]map[int]string{
		"a.txt": {1: "one", 2: "TWO"},
		"b.txt": {1: "b1", 2: "B2", 3: "b3"},
		"c.txt": {1: "c1", 2: "C2"},
	}
	mk := func(path string, line int, resolved bool, blob, body string) {
		t.Helper()
		if blob == "" {
			blob = repo.Fingerprint("", path)
		}
		q := quoteOf[path][line]
		c, err := db.CreateComment(store.NewComment{
			Scope: spec.key, Mode: "two-dot", Kind: spec.kind, Base: spec.base,
			Path: path, New: line, Quote: q, Blob: blob, Body: body,
		}, store.Actor{Name: "ann", Source: comment.SourceHuman})
		if err != nil {
			t.Fatal(err)
		}
		if resolved {
			if _, err := db.SetResolved(c.ID, true, store.Actor{Name: "Claude", Source: comment.SourceClaude}); err != nil {
				t.Fatal(err)
			}
		}
	}
	// a.txt: 2 open; updated order is by insertion time, with a newest.
	mk("a.txt", 2, false, "", "a1")
	mk("a.txt", 1, false, "", "a2")
	mk("b.txt", 2, true, "", "b1")
	mk("b.txt", 1, true, "", "b2")
	mk("b.txt", 3, true, "", "b3")
	mk("c.txt", 2, false, "", "c1")
	mk("c.txt", 1, false, "", "c2")
	// c.txt third comment: a stale blob makes it outdated.
	mk("c.txt", 2, false, "stale-blob", "c3")
	return r
}

func summaryOrder(t *testing.T, r cliRepo, args ...string) []string {
	t.Helper()
	code, out, errs := r.run(t, "", args...)
	if code != 0 {
		t.Fatalf("summary %v: code=%d errs=%q", args, code, errs)
	}
	var res cliSummary
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("summary %v json: %v\n%s", args, err, out)
	}
	order := make([]string, len(res.Paths))
	for i, p := range res.Paths {
		order[i] = p.Path
	}
	return order
}

func TestCommentSummarySortKeysAndReverse(t *testing.T) {
	r := summarySortRepo(t)
	// Sanity on the seeded counts.
	code, out, errs := r.run(t, "", "summary", "--json")
	if code != 0 {
		t.Fatalf("summary: code=%d errs=%q", code, errs)
	}
	var res cliSummary
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("json: %v\n%s", err, out)
	}
	byPath := map[string]cliPathCounts{}
	for _, p := range res.Paths {
		byPath[p.Path] = p
	}
	if byPath["a.txt"].Open != 2 || byPath["b.txt"].Resolved != 3 || byPath["c.txt"].Outdated != 1 || byPath["c.txt"].Open != 2 {
		t.Fatalf("seeded counts = %+v", byPath)
	}
	if byPath["a.txt"].Total != 2 || byPath["b.txt"].Total != 3 || byPath["c.txt"].Total != 3 {
		t.Fatalf("totals = %+v", byPath)
	}
	// Default path ascending.
	if got := summaryOrder(t, r, "summary", "--json"); strings.Join(got, ",") != "a.txt,b.txt,c.txt" {
		t.Fatalf("path order = %v", got)
	}
	if got := summaryOrder(t, r, "summary", "--json", "--reverse"); strings.Join(got, ",") != "c.txt,b.txt,a.txt" {
		t.Fatalf("path reverse = %v", got)
	}
	// total descending: b (3) and c (3) tie by path, then a (2).
	if got := summaryOrder(t, r, "summary", "--json", "--sort", "total"); strings.Join(got, ",") != "b.txt,c.txt,a.txt" {
		t.Fatalf("total order = %v", got)
	}
	if got := summaryOrder(t, r, "summary", "--json", "--sort", "total", "--reverse"); strings.Join(got, ",") != "a.txt,c.txt,b.txt" {
		t.Fatalf("total reverse = %v", got)
	}
	// open descending: a (2) and c (2) tie by path, then b (0).
	if got := summaryOrder(t, r, "summary", "--json", "--sort", "open"); strings.Join(got, ",") != "a.txt,c.txt,b.txt" {
		t.Fatalf("open order = %v", got)
	}
	// resolved descending: b first, then a/c tie by path.
	if got := summaryOrder(t, r, "summary", "--json", "--sort", "resolved"); strings.Join(got, ",") != "b.txt,a.txt,c.txt" {
		t.Fatalf("resolved order = %v", got)
	}
	if got := summaryOrder(t, r, "summary", "--json", "--sort", "resolved", "--reverse"); strings.Join(got, ",") != "c.txt,a.txt,b.txt" {
		t.Fatalf("resolved reverse = %v", got)
	}
	// outdated descending: c first, then a/b tie by path.
	if got := summaryOrder(t, r, "summary", "--json", "--sort", "outdated"); strings.Join(got, ",") != "c.txt,a.txt,b.txt" {
		t.Fatalf("outdated order = %v", got)
	}
	// updated descending: c was updated last (its resolve/set calls), then b,
	// then a; reverse flips. Only assert the reverse is the exact reversal of
	// the forward order so timing ties cannot make the test flaky.
	upd := summaryOrder(t, r, "summary", "--json", "--sort", "updated")
	if len(upd) != 3 {
		t.Fatalf("updated order = %v", upd)
	}
	updRev := summaryOrder(t, r, "summary", "--json", "--sort", "updated", "--reverse")
	if len(updRev) != 3 || updRev[0] != upd[2] || updRev[1] != upd[1] || updRev[2] != upd[0] {
		t.Fatalf("updated reverse = %v (forward %v)", updRev, upd)
	}

	// Text and jsonl follow the same order as json.
	code, textOut, _ := r.run(t, "", "summary", "--sort", "resolved")
	if code != 0 {
		t.Fatalf("text summary failed")
	}
	var textPaths []string
	for _, ln := range strings.Split(strings.TrimSpace(textOut), "\n") {
		if i := strings.Index(ln, "  total "); i > 0 {
			textPaths = append(textPaths, ln[:i])
		}
	}
	if strings.Join(textPaths, ",") != "b.txt,a.txt,c.txt" {
		t.Fatalf("text order = %v\n%s", textPaths, textOut)
	}
	code, jsonlOut, _ := r.run(t, "", "summary", "--sort", "outdated", "--jsonl")
	if code != 0 {
		t.Fatalf("jsonl summary failed")
	}
	var jsonlPaths []string
	for _, ln := range strings.Split(strings.TrimSpace(jsonlOut), "\n") {
		var pc cliPathCounts
		if err := json.Unmarshal([]byte(ln), &pc); err != nil {
			t.Fatalf("jsonl: %v", err)
		}
		jsonlPaths = append(jsonlPaths, pc.Path)
	}
	if strings.Join(jsonlPaths, ",") != "c.txt,a.txt,b.txt" {
		t.Fatalf("jsonl order = %v", jsonlPaths)
	}
	// Status filter combines with sort: open-only leaves a (2) then c (2).
	if got := summaryOrder(t, r, "summary", "--json", "--status", "open", "--sort", "open"); strings.Join(got, ",") != "a.txt,c.txt" {
		t.Fatalf("filtered open order = %v", got)
	}
	// Unknown sort value exits 2.
	if code, _, errs := r.run(t, "", "summary", "--sort", "nope"); code != 2 || !strings.Contains(errs, "unknown --sort") {
		t.Fatalf("unknown sort: code=%d errs=%q", code, errs)
	}
	// Completion offers the new values and --reverse.
	var o, e strings.Builder
	cc := &completionCLI{stdout: &o, stderr: &e}
	if code := cc.run([]string{"bash"}); code != 0 {
		t.Fatalf("completion bash failed")
	}
	script := o.String()
	// bash's flat compgen list offers the value words; zsh/fish use flag=value
	// hints.
	for _, want := range []string{"open", "resolved", "outdated", "--reverse"} {
		if !strings.Contains(script, want) {
			t.Fatalf("completion bash missing %q", want)
		}
	}
	if !strings.Contains(script, "resolved outdated unresolved author updated") {
		t.Fatalf("completion bash missing summary sort value words")
	}
}
