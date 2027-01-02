package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lonsty/diffwalk/internal/comment"
	"github.com/lonsty/diffwalk/internal/store"
)

// TestCommentScopesSortAndReverse builds three scopes with distinct comment
// counts and update times and checks every --sort key, --reverse and the
// --empty combination in both text and JSON output.
func TestCommentScopesSortAndReverse(t *testing.T) {
	r := newCLIRepo(t)
	r.seedComment(t, "first")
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
	scopeA := spec.key
	scopeB := "3dot:" + spec.key
	scopeC := "zz:extra"
	actor := store.Actor{Name: "ann", Source: comment.SourceHuman}
	mk := func(scope, body string) {
		t.Helper()
		if _, err := db.CreateComment(store.NewComment{
			Scope: scope, Mode: "three-dot", Kind: "mr", Base: spec.base,
			Path: "a.txt", New: 2, Quote: "TWO", Blob: repo.Fingerprint("", "a.txt"), Body: body,
		}, actor); err != nil {
			t.Fatal(err)
		}
	}
	// scopeA has 1 comment (first); scopeB gets 3; scopeC stays empty.
	// Order of activity (oldest -> newest): scopeC (create+delete),
	// scopeB (3 comments), scopeA (latest comment), so the default updated
	// sort is scopeA, scopeB, scopeC.
	cTmp, err := db.CreateComment(store.NewComment{
		Scope: scopeC, Mode: "three-dot", Kind: "mr", Base: spec.base,
		Path: "a.txt", New: 2, Quote: "TWO", Blob: repo.Fingerprint("", "a.txt"), Body: "tmp",
	}, actor)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.DeleteComment(cTmp.ID); err != nil {
		t.Fatal(err)
	}
	time.Sleep(3 * time.Millisecond)
	for _, b := range []string{"b1", "b2", "b3"} {
		mk(scopeB, b)
		time.Sleep(3 * time.Millisecond)
	}
	mk(scopeA, "a2")
	db.Close()

	keysOf := func(out string) []string {
		t.Helper()
		var items []cliScope
		if err := json.Unmarshal([]byte(out), &items); err != nil {
			t.Fatalf("scopes json invalid: %v\n%s", err, out)
		}
		keys := make([]string, 0, len(items))
		for _, it := range items {
			keys = append(keys, it.Key)
		}
		return keys
	}
	textKeys := func(out string) []string {
		t.Helper()
		var keys []string
		for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
			if line == "" {
				continue
			}
			keys = append(keys, strings.Fields(line)[0])
		}
		return keys
	}
	eq := func(name string, got, want []string) {
		t.Helper()
		if len(got) != len(want) {
			t.Fatalf("%s = %v, want %v", name, got, want)
		}
		for i := range got {
			if got[i] != want[i] {
				t.Fatalf("%s = %v, want %v", name, got, want)
			}
		}
	}

	// Default order: updated desc -> scopeA (latest), scopeB, scopeC.
	wantUpdated := []string{scopeA, scopeB, scopeC}
	code, out, errs := r.run(t, "", "scopes")
	if code != 0 {
		t.Fatalf("default scopes: code=%d stderr=%q", code, errs)
	}
	eq("default text", textKeys(out), wantUpdated)
	code, out, errs = r.run(t, "", "scopes", "--sort", "updated", "--json")
	if code != 0 {
		t.Fatalf("--sort updated json: code=%d stderr=%q", code, errs)
	}
	eq("--sort updated json", keysOf(out), wantUpdated)

	// --sort comments desc: scopeB (3), scopeA (2), scopeC (0).
	wantComments := []string{scopeB, scopeA, scopeC}
	code, out, errs = r.run(t, "", "scopes", "--sort", "comments")
	if code != 0 {
		t.Fatalf("--sort comments text: code=%d stderr=%q", code, errs)
	}
	eq("--sort comments text", textKeys(out), wantComments)
	code, out, errs = r.run(t, "", "scopes", "--sort", "comments", "--json")
	if code != 0 {
		t.Fatalf("--sort comments json: code=%d stderr=%q", code, errs)
	}
	eq("--sort comments json", keysOf(out), wantComments)

	// --sort key asc: scopeA ("master..." or branch...), scopeB ("3dot:..."), scopeC ("zz:extra").
	// Compare against a locally computed sorted list so the test does not
	// assume the derived key's lexical position relative to the others.
	wantKey := append([]string(nil), scopeA, scopeB, scopeC)
	for i := 1; i < len(wantKey); i++ {
		for j := i; j > 0 && wantKey[j] < wantKey[j-1]; j-- {
			wantKey[j], wantKey[j-1] = wantKey[j-1], wantKey[j]
		}
	}
	code, out, errs = r.run(t, "", "scopes", "--sort", "key")
	if code != 0 {
		t.Fatalf("--sort key text: code=%d stderr=%q", code, errs)
	}
	eq("--sort key text", textKeys(out), wantKey)
	code, out, errs = r.run(t, "", "scopes", "--sort", "key", "--json")
	if code != 0 {
		t.Fatalf("--sort key json: code=%d stderr=%q", code, errs)
	}
	eq("--sort key json", keysOf(out), wantKey)

	// --reverse flips the final order in both modes.
	wantRev := reverseStrings(wantComments)
	code, out, errs = r.run(t, "", "scopes", "--sort", "comments", "--reverse")
	if code != 0 {
		t.Fatalf("reverse text: code=%d stderr=%q", code, errs)
	}
	eq("--sort comments --reverse text", textKeys(out), wantRev)
	code, out, errs = r.run(t, "", "scopes", "--sort", "comments", "--reverse", "--json")
	if code != 0 {
		t.Fatalf("reverse json: code=%d stderr=%q", code, errs)
	}
	eq("--sort comments --reverse json", keysOf(out), wantRev)
	code, out, errs = r.run(t, "", "scopes", "--sort", "key", "--reverse", "--json")
	if code != 0 {
		t.Fatalf("key reverse json: code=%d stderr=%q", code, errs)
	}
	eq("--sort key --reverse json", keysOf(out), reverseStrings(wantKey))

	// --empty combines with --sort/--reverse: only scopeC remains.
	code, out, errs = r.run(t, "", "scopes", "--empty", "--sort", "comments", "--reverse", "--json")
	if code != 0 {
		t.Fatalf("empty sort json: code=%d stderr=%q", code, errs)
	}
	eq("empty sort json", keysOf(out), []string{scopeC})
	code, out, errs = r.run(t, "", "scopes", "--empty", "--sort", "key", "--reverse")
	if code != 0 || !strings.HasPrefix(strings.TrimSpace(out), scopeC+"  ") {
		t.Fatalf("empty sort text: code=%d out=%q stderr=%q", code, out, errs)
	}

	// --sort updated --reverse flips the default order too.
	code, out, errs = r.run(t, "", "scopes", "--sort", "updated", "--reverse", "--json")
	if code != 0 {
		t.Fatalf("updated reverse json: code=%d stderr=%q", code, errs)
	}
	eq("--sort updated --reverse json", keysOf(out), reverseStrings(wantUpdated))

	// Listing with the new flags is read-only: the database file is unchanged.
	dbFile := filepath.Join(r.home, "diffwalk.db")
	before, err := os.ReadFile(dbFile)
	if err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"scopes", "--sort", "comments"},
		{"scopes", "--sort", "key", "--reverse", "--json"},
		{"scopes", "--empty", "--sort", "comments", "--json"},
	} {
		if code, _, errs := r.run(t, "", args...); code != 0 {
			t.Fatalf("%v: code=%d stderr=%q", args, code, errs)
		}
	}
	after, err := os.ReadFile(dbFile)
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Fatalf("scopes listing with --sort/--reverse modified the database")
	}

	// Unknown sort value and empty value fail with exit 2 and list choices.
	code, _, errs = r.run(t, "", "scopes", "--sort", "nope")
	if code != 2 || !strings.Contains(errs, "unknown --sort") || !strings.Contains(errs, "updated, comments, bookmarks, key") {
		t.Fatalf("unknown sort: code=%d stderr=%q", code, errs)
	}
	code, _, errs = r.run(t, "", "scopes", "--sort=")
	if code != 2 || !strings.Contains(errs, "--sort") {
		t.Fatalf("empty sort: code=%d stderr=%q", code, errs)
	}
	// --sort/--reverse with --prune are rejected and delete nothing.
	for _, extra := range [][]string{{"--sort", "key"}, {"--reverse"}} {
		args := append([]string{"scopes", "--prune", "--as", "Claude"}, extra...)
		code, _, errs = r.run(t, "", args...)
		wantFlag := "--sort"
		if extra[0] == "--reverse" {
			wantFlag = "--reverse"
		}
		if code != 2 || !strings.Contains(errs, wantFlag) || !strings.Contains(errs, "only applies when listing") {
			t.Fatalf("%v with --prune: code=%d stderr=%q", extra, code, errs)
		}
	}
	// The empty scope survived the rejected prune calls.
	code, out, errs = r.run(t, "", "scopes", "--empty", "--json")
	if code != 0 || !strings.Contains(out, scopeC) {
		t.Fatalf("empty scope deleted by rejected prune: code=%d out=%q stderr=%q", code, out, errs)
	}
}

// TestSortScopesTieBreakers checks equal comment counts and equal update
// times break ties by key ascending, and that reverse flips the final order.
func TestSortScopesTieBreakers(t *testing.T) {
	at := time.Date(2026, 12, 30, 8, 0, 0, 0, time.UTC)
	later := at.Add(time.Hour)
	keys := func(in []store.ScopeInfo) []string {
		var out []string
		for _, si := range in {
			out = append(out, si.Key)
		}
		return out
	}
	mk := func() []store.ScopeInfo {
		return []store.ScopeInfo{
			{Key: "b", Comments: 2, UpdatedAt: at},
			{Key: "a", Comments: 2, UpdatedAt: at},
			{Key: "c", Comments: 2, UpdatedAt: later},
		}
	}
	// comments: equal counts -> key ascending; reverse flips to descending.
	in := mk()
	sortScopes(in, "comments", false)
	if got := strings.Join(keys(in), ","); got != "a,b,c" {
		t.Fatalf("comments tie order = %s, want a,b,c", got)
	}
	in = mk()
	sortScopes(in, "comments", true)
	if got := strings.Join(keys(in), ","); got != "c,b,a" {
		t.Fatalf("comments reverse tie order = %s, want c,b,a", got)
	}
	// updated: equal times (a,b) -> key ascending after the newer c.
	in = mk()
	sortScopes(in, "updated", false)
	if got := strings.Join(keys(in), ","); got != "c,a,b" {
		t.Fatalf("updated tie order = %s, want c,a,b", got)
	}
	in = mk()
	sortScopes(in, "updated", true)
	if got := strings.Join(keys(in), ","); got != "b,a,c" {
		t.Fatalf("updated reverse tie order = %s, want b,a,c", got)
	}
	// key: plain ascending / reversed.
	in = mk()
	sortScopes(in, "key", false)
	if got := strings.Join(keys(in), ","); got != "a,b,c" {
		t.Fatalf("key order = %s, want a,b,c", got)
	}
	in = mk()
	sortScopes(in, "key", true)
	if got := strings.Join(keys(in), ","); got != "c,b,a" {
		t.Fatalf("key reverse order = %s, want c,b,a", got)
	}
}

// TestCommentScopesSortCompletion checks the shell scripts advertise the new
// scopes flags and --sort value hints.
func TestCommentScopesSortCompletion(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish"} {
		code, out, errs := runCompletion(t, shell)
		if code != 0 || errs != "" {
			t.Fatalf("%s completion: code=%d stderr=%q", shell, code, errs)
		}
		for _, want := range []string{"--sort", "updated", "comments", "key", "--reverse"} {
			if !strings.Contains(out, want) {
				t.Fatalf("%s completion missing %q", shell, want)
			}
		}
	}
	// The scopes subcommand's own flag list carries the options.
	var scopesFlags []string
	for _, g := range completionGroups {
		if g.name == "comment" {
			scopesFlags = optNames(g.subOpts["scopes"])
		}
	}
	flags := strings.Join(scopesFlags, " ")
	if !strings.Contains(flags, "--sort") || !strings.Contains(flags, "--reverse") {
		t.Fatalf("scopes completion flags = %q", flags)
	}
	// The sort values are declared on the --sort option and offered after it.
	var scopesSortVals []string
	for _, g := range completionGroups {
		if g.name == "comment" {
			for _, o := range g.subOpts["scopes"] {
				if o.name == "--sort" {
					scopesSortVals = o.values
				}
			}
		}
	}
	if got := strings.Join(scopesSortVals, " "); got != "updated comments bookmarks key" {
		t.Fatalf("scopes --sort values = %q", got)
	}
}

func reverseStrings(in []string) []string {
	out := append([]string(nil), in...)
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out
}
