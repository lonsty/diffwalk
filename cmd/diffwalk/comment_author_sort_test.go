package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/comment"
	"github.com/lonsty/diffwalk/internal/store"
)

// authorSortRepo seeds a.txt, b.txt and c.txt with ann, bob and a blank
// author comment.
func authorSortRepo(t *testing.T) cliRepo {
	t.Helper()
	r := newCLIRepo(t)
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
	mk := func(path, author, body string) {
		t.Helper()
		if _, err := db.CreateComment(store.NewComment{
			Scope: spec.key, Mode: "two-dot", Kind: spec.kind, Base: spec.base,
			Path: path, New: 2, Quote: "TWO", Blob: repo.Fingerprint("", path),
			Body: body,
		}, store.Actor{Name: author, Source: comment.SourceHuman}); err != nil {
			t.Fatal(err)
		}
	}
	mk("a.txt", "bob", "bob on a")
	mk("a.txt", "ann", "ann on a")
	mk("b.txt", "", "blank author on b")
	mk("c.txt", "Ann", "mixed case Ann on c")
	return r
}

func TestCommentListSortAuthor(t *testing.T) {
	r := authorSortRepo(t)
	ids := func(args ...string) []string {
		t.Helper()
		code, out, errs := r.run(t, "", append([]string{"list"}, args...)...)
		if code != 0 {
			t.Fatalf("list %v: code=%d errs=%q", args, code, errs)
		}
		var got []string
		for _, ln := range strings.Split(strings.TrimSpace(out), "\n") {
			var it cliComment
			if err := json.Unmarshal([]byte(ln), &it); err != nil {
				t.Fatal(err)
			}
			got = append(got, it.Author+"@"+it.Path)
		}
		return got
	}
	got := ids("--jsonl", "--sort", "author")
	want := []string{"ann@a.txt", "Ann@c.txt", "bob@a.txt", "@b.txt"}
	// ann and Ann share the same case-insensitive key; the tie-break is path
	// order (a.txt before c.txt).
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("author order = %v, want %v", got, want)
	}
	rev := ids("--jsonl", "--sort", "author", "--reverse")
	for i := range rev {
		if rev[i] != want[len(want)-1-i] {
			t.Fatalf("reverse = %v", rev)
		}
	}
	// Unknown sort lists author.
	if code, _, errs := r.run(t, "", "list", "--sort", "bogus"); code != 2 || !strings.Contains(errs, "author") {
		t.Fatalf("unknown sort: code=%d errs=%q", code, errs)
	}
}

func TestCommentSummarySortAuthor(t *testing.T) {
	r := authorSortRepo(t)
	order := func(args ...string) []string {
		t.Helper()
		code, out, errs := r.run(t, "", append([]string{"summary", "--json"}, args...)...)
		if code != 0 {
			t.Fatalf("summary %v: code=%d errs=%q", args, code, errs)
		}
		var res cliSummary
		if err := json.Unmarshal([]byte(out), &res); err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, p := range res.Paths {
			got = append(got, p.Path)
		}
		if res.Authors != nil {
			for _, a := range *res.Authors {
				got = append(got, a.Author)
			}
		}
		return got
	}
	// Paths: a.txt has ann+bob (min ann), c.txt Ann (ann), b.txt unknown.
	// a and c tie on "ann" -> path a before c; unknown last.
	if got := strings.Join(order("--sort", "author"), ","); got != "a.txt,c.txt,b.txt" {
		t.Fatalf("author path order = %s", got)
	}
	if got := strings.Join(order("--sort", "author", "--reverse"), ","); got != "b.txt,c.txt,a.txt" {
		t.Fatalf("author reverse = %s", got)
	}
	// --by-author sorts by author name: ann, bob, unknown (the mixed-case Ann
	// shares ann's key and is the same author group).
	if got := strings.Join(order("--by-author", "--sort", "author"), ","); got != "ann,bob,unknown" {
		t.Fatalf("by-author order = %s", got)
	}
	// JSONL and text follow.
	code, out, errs := r.run(t, "", "summary", "--sort", "author", "--jsonl")
	if code != 0 {
		t.Fatalf("summary jsonl: code=%d errs=%q", code, errs)
	}
	var paths []string
	for _, ln := range strings.Split(strings.TrimSpace(out), "\n") {
		var pc cliPathCounts
		if err := json.Unmarshal([]byte(ln), &pc); err != nil {
			t.Fatal(err)
		}
		paths = append(paths, pc.Path)
	}
	if strings.Join(paths, ",") != "a.txt,c.txt,b.txt" {
		t.Fatalf("jsonl order = %v", paths)
	}
	if code, _, errs := r.run(t, "", "summary", "--sort", "bogus"); code != 2 || !strings.Contains(errs, "author") {
		t.Fatalf("unknown sort: code=%d errs=%q", code, errs)
	}
}

func TestAuthorSortCompletion(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish"} {
		code, out, errs := runCompletion(t, shell)
		if code != 0 || errs != "" {
			t.Fatalf("%s: code=%d errs=%q", shell, code, errs)
		}
		if !strings.Contains(out, "path total open resolved outdated unresolved author updated") {
			t.Fatalf("%s missing summary author sort hint", shell)
		}
		// Each shell's line formats words differently (fish/flat bash use
		// spaces, zsh quotes each token); strip quotes and check the list
		// --sort sequence.
		flat := strings.Join(strings.Fields(strings.NewReplacer("'", " ", "\"", " ").Replace(out)), " ")
		if !strings.Contains(flat, "replies author unresolved open outdated") {
			t.Fatalf("%s missing list author sort hint", shell)
		}
	}
}
