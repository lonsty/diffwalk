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

// summaryByAuthorRepo builds a repo on feature/x changing a.txt and pkg/a.go
// with comments by three authors plus an empty-author thread:
//
//	ann:    2 open (a.txt), 1 open (pkg/a.go)
//	bob:    1 open (pkg/a.go), 1 resolved (pkg/a.go)
//	claude: 1 outdated (pkg/a.go, stale blob)
//	"":     1 open (a.txt) -> unknown
func summaryByAuthorRepo(t *testing.T) cliRepo {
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
		full := filepath.Join(r.dir, name)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	runGit("checkout", "-q", "master")
	write("pkg/a.go", "package pkg\n// a\n")
	runGit("add", "-A")
	runGit("commit", "-qm", "more base")
	runGit("checkout", "-q", "feature/x")
	write("pkg/a.go", "package pkg\n// A\n")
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
	ann := store.Actor{Name: "ann", Source: comment.SourceHuman}
	bob := store.Actor{Name: "bob", Source: comment.SourceHuman}
	claude := store.Actor{Name: "claude", Source: comment.SourceClaude}
	empty := store.Actor{Name: "", Source: comment.SourceHuman}
	mk := func(actor store.Actor, path string, line int, quote string, resolved bool, stale bool, body string) {
		t.Helper()
		blob := repo.Fingerprint("", path)
		if stale {
			blob = "stale-blob"
		}
		c, err := db.CreateComment(store.NewComment{
			Scope: spec.key, Mode: "two-dot", Kind: spec.kind, Base: spec.base,
			Path: path, New: line, Quote: quote, Blob: blob, Body: body,
		}, actor)
		if err != nil {
			t.Fatal(err)
		}
		if resolved {
			if _, err := db.SetResolved(c.ID, true, claude); err != nil {
				t.Fatal(err)
			}
		}
	}
	mk(ann, "a.txt", 2, "TWO", false, false, "a1")
	mk(ann, "a.txt", 1, "one", false, false, "a2")
	mk(ann, "pkg/a.go", 2, "// A", false, false, "pa1")
	mk(bob, "pkg/a.go", 1, "package pkg", false, false, "pa2")
	mk(bob, "pkg/a.go", 2, "// A", true, false, "pa3")
	mk(claude, "pkg/a.go", 2, "// A", false, true, "pa4")
	mk(empty, "a.txt", 2, "TWO", false, false, "a3")
	return r
}

func summaryAuthorsOf(t *testing.T, out string) map[string]cliAuthorCounts {
	t.Helper()
	var res cliSummary
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("summary json: %v\n%s", err, out)
	}
	if !res.ByAuthor || res.Authors == nil {
		t.Fatalf("byAuthor/authors missing: %+v", res)
	}
	if res.ByDir || res.Dirs != nil || res.Depth != 0 {
		t.Fatalf("by-dir fields leaked into by-author: %+v", res)
	}
	if res.Paths == nil || len(res.Paths) != 0 {
		t.Fatalf("paths should stay []: %+v", res.Paths)
	}
	out2 := map[string]cliAuthorCounts{}
	for _, a := range *res.Authors {
		out2[a.Author] = a
	}
	return out2
}

func summaryAuthorOrder(t *testing.T, out string) []string {
	t.Helper()
	var res cliSummary
	if err := json.Unmarshal([]byte(out), &res); err != nil || res.Authors == nil {
		t.Fatalf("summary json: %v\n%s", err, out)
	}
	names := make([]string, len(*res.Authors))
	for i, a := range *res.Authors {
		names[i] = a.Author
	}
	return names
}

func summaryTextAuthors(out string) []string {
	var names []string
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		if strings.HasPrefix(line, "scope:") || strings.HasPrefix(line, "total:") || line == "" {
			continue
		}
		names = append(names, strings.Fields(line)[0])
	}
	return names
}

func TestCommentSummaryByAuthor(t *testing.T) {
	r := summaryByAuthorRepo(t)
	// Default: path sort by author name ascending: ann, bob, claude, unknown.
	code, out, errs := r.run(t, "", "summary", "--by-author", "--json")
	if code != 0 {
		t.Fatalf("by-author json: code=%d stderr=%q", code, errs)
	}
	authors := summaryAuthorsOf(t, out)
	if got := strings.Join(summaryAuthorOrder(t, out), ","); got != "ann,bob,claude,unknown" {
		t.Fatalf("default author order = %s", got)
	}
	want := map[string]cliAuthorCounts{
		"ann":     {Author: "ann", Total: 3, Open: 3},
		"bob":     {Author: "bob", Total: 2, Open: 1, Resolved: 1},
		"claude":  {Author: "claude", Total: 1, Outdated: 1},
		"unknown": {Author: "unknown", Total: 1, Open: 1},
	}
	for k, w := range want {
		if authors[k] != w {
			t.Fatalf("author %s = %+v, want %+v", k, authors[k], w)
		}
	}
	// Header counts stay the full range totals (7 comments).
	var res cliSummary
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatal(err)
	}
	if res.Counts.Total != 7 || res.Counts.Open != 5 || res.Counts.Resolved != 1 || res.Counts.Outdated != 1 {
		t.Fatalf("counts = %+v", res.Counts)
	}
	if !strings.Contains(out, `"byAuthor": true`) || strings.Contains(out, `"dirs"`) {
		t.Fatalf("by-author json shape wrong:\n%s", out)
	}

	// Text follows the same order and format.
	code, text, errs := r.run(t, "", "summary", "--by-author")
	if code != 0 {
		t.Fatalf("by-author text: code=%d stderr=%q", code, errs)
	}
	if got := strings.Join(summaryTextAuthors(text), ","); got != "ann,bob,claude,unknown" {
		t.Fatalf("text authors = %s", got)
	}
	for _, line := range []string{
		"ann  total 3 · open 3 · resolved 0 · outdated 0",
		"bob  total 2 · open 1 · resolved 1 · outdated 0",
		"claude  total 1 · open 0 · resolved 0 · outdated 1",
		"unknown  total 1 · open 1 · resolved 0 · outdated 0",
		"total: 7 (open 5, resolved 1, outdated 1)",
	} {
		if !strings.Contains(text, line) {
			t.Fatalf("text missing %q:\n%s", line, text)
		}
	}

	// JSONL: one author object per line in the same order.
	code, out, errs = r.run(t, "", "summary", "--by-author", "--jsonl", "--sort", "total")
	if code != 0 {
		t.Fatalf("by-author jsonl: code=%d stderr=%q", code, errs)
	}
	lines := nonEmptyLines(out)
	if len(lines) != 4 {
		t.Fatalf("jsonl lines = %v", lines)
	}
	var first cliAuthorCounts
	if err := json.Unmarshal([]byte(lines[0]), &first); err != nil || first.Author != "ann" || first.Total != 3 {
		t.Fatalf("jsonl first = %s (%v)", lines[0], err)
	}

	// --sort total: ann (3), bob (2), claude (1) and unknown (1) ties by name.
	code, out, _ = r.run(t, "", "summary", "--by-author", "--json", "--sort", "total")
	if code != 0 {
		t.Fatalf("sort total failed")
	}
	if got := strings.Join(summaryAuthorOrder(t, out), ","); got != "ann,bob,claude,unknown" {
		t.Fatalf("sort total = %s", got)
	}
	// --sort open --reverse: bob/unknown (1) before... reverse flips final
	// order: unknown, claude? claude has 0 open so open desc is ann(3),
	// bob(1), unknown(1), claude(0); reversed = claude, unknown, bob, ann.
	code, out, _ = r.run(t, "", "summary", "--by-author", "--json", "--sort", "open", "--reverse")
	if code != 0 {
		t.Fatalf("sort open reverse failed")
	}
	if got := strings.Join(summaryAuthorOrder(t, out), ","); got != "claude,unknown,bob,ann" {
		t.Fatalf("sort open reverse = %s", got)
	}

	// Paging after sort: offset 1 limit 2 on total -> bob, claude.
	code, out, _ = r.run(t, "", "summary", "--by-author", "--json", "--sort", "total", "--offset", "1", "--limit", "2")
	if code != 0 {
		t.Fatalf("page failed")
	}
	if got := strings.Join(summaryAuthorOrder(t, out), ","); got != "bob,claude" {
		t.Fatalf("page = %s", got)
	}
	var page cliSummary
	if err := json.Unmarshal([]byte(out), &page); err != nil {
		t.Fatal(err)
	}
	if page.Limit == nil || *page.Limit != 2 || page.Offset == nil || *page.Offset != 1 || page.Counts.Total != 7 {
		t.Fatalf("page echo = %+v", page)
	}
	// Explicit --offset 0 echoed.
	code, out, _ = r.run(t, "", "summary", "--by-author", "--json", "--offset", "0", "--limit", "1")
	if code != 0 || !strings.Contains(out, `"offset": 0`) || !strings.Contains(out, `"limit": 1`) {
		t.Fatalf("offset 0 echo missing: code=%d\n%s", code, out)
	}
	// Out-of-range page: authors [], counts full.
	code, out, _ = r.run(t, "", "summary", "--by-author", "--json", "--offset", "99")
	if code != 0 || !strings.Contains(out, `"authors": []`) || !strings.Contains(out, `"total": 7`) {
		t.Fatalf("out of range: code=%d\n%s", code, out)
	}
	code, out, _ = r.run(t, "", "summary", "--by-author", "--jsonl", "--offset", "99")
	if code != 0 || strings.TrimSpace(out) != "" {
		t.Fatalf("out of range jsonl: code=%d out=%q", code, out)
	}

	// Filters: --status open counts only open threads per author; --author bob
	// narrows to bob.
	code, out, _ = r.run(t, "", "summary", "--by-author", "--json", "--status", "open")
	if code != 0 {
		t.Fatalf("status open failed")
	}
	openAuthors := summaryAuthorsOf(t, out)
	if openAuthors["ann"].Total != 3 || openAuthors["bob"].Total != 1 || openAuthors["bob"].Resolved != 0 || openAuthors["unknown"].Total != 1 {
		t.Fatalf("status open authors = %+v", openAuthors)
	}
	if _, ok := openAuthors["claude"]; ok {
		t.Fatalf("claude has no open comments: %+v", openAuthors)
	}
	code, out, _ = r.run(t, "", "summary", "--by-author", "--json", "--author", "bob")
	if code != 0 {
		t.Fatalf("author filter failed")
	}
	bobOnly := summaryAuthorsOf(t, out)
	if len(bobOnly) != 1 || bobOnly["bob"].Total != 2 {
		t.Fatalf("author filter = %+v", bobOnly)
	}

	// --author unknown selects the blank-author bucket.
	code, out, _ = r.run(t, "", "summary", "--by-author", "--json", "--author", "unknown")
	if code != 0 {
		t.Fatalf("author unknown filter failed")
	}
	unk := summaryAuthorsOf(t, out)
	if len(unk) != 1 || unk["unknown"].Total != 1 || unk["unknown"].Open != 1 {
		t.Fatalf("author unknown filter = %+v", unk)
	}

	// Case/whitespace variants group together (case-insensitive like --author
	// filtering); the first-seen trimmed spelling is the display name.
	t.Setenv("DIFFWALK_HOME", r.home)
	repo2, err := discoverIn(r.dir)
	if err != nil {
		t.Fatal(err)
	}
	db2, err := store.Open(repo2)
	if err != nil {
		t.Fatal(err)
	}
	spec2, err := deriveScope(repo2, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range []string{"Ann", "  ann  "} {
		if _, err := db2.CreateComment(store.NewComment{
			Scope: spec2.key, Mode: "two-dot", Kind: spec2.kind, Base: spec2.base,
			Path: "a.txt", New: 1, Quote: "one", Blob: repo2.Fingerprint("", "a.txt"), Body: "variant " + a,
		}, store.Actor{Name: a, Source: comment.SourceHuman}); err != nil {
			t.Fatal(err)
		}
	}
	db2.Close()
	code, out, errs = r.run(t, "", "summary", "--by-author", "--json", "--author", "ann")
	if code != 0 {
		t.Fatalf("variants summary: code=%d stderr=%q", code, errs)
	}
	variants := summaryAuthorsOf(t, out)
	if len(variants) != 1 {
		t.Fatalf("case variants split into %+v", variants)
	}
	for name, ac := range variants {
		if ac.Total != 5 || ac.Open != 5 || (name != "ann" && name != "Ann") {
			t.Fatalf("variant bucket %q = %+v", name, ac)
		}
	}

	// Conflicts and invalid values exit 2.
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"summary", "--by-author", "--by-dir"}, "--by-dir cannot be combined with --by-author"},
		{[]string{"summary", "--by-author", "--sort", "updated"}, "--sort updated only applies without --by-author"},
		{[]string{"summary", "--by-author", "--depth", "2"}, "--depth only applies with --by-dir"},
		{[]string{"summary", "--by-author", "--limit", "0"}, "--limit needs a positive integer"},
	} {
		code, _, errs := r.run(t, "", tc.args...)
		if code != 2 || !strings.Contains(errs, tc.want) {
			t.Fatalf("summary %v: code=%d stderr=%q want %q", tc.args, code, errs, tc.want)
		}
	}

	// Completion advertises --by-author for summary (bash/zsh comment:summary
	// line and fish summary line) but never for stats.
	for _, shell := range []string{"bash", "zsh", "fish"} {
		var o, e strings.Builder
		cc := &completionCLI{stdout: &o, stderr: &e}
		if code := cc.run([]string{shell}); code != 0 {
			t.Fatalf("completion %s failed: %s", shell, e.String())
		}
		script := o.String()
		summaryFound := false
		for _, line := range strings.Split(script, "\n") {
			switch shell {
			case "bash":
				if strings.Contains(line, `"comment:summary")`) {
					summaryFound = true
					if !strings.Contains(line, "--by-author") {
						t.Fatalf("bash comment:summary missing --by-author: %s", line)
					}
				}
			case "zsh":
				if strings.Contains(line, `"comment:summary")`) {
					summaryFound = true
					if !strings.Contains(line, "--by-author") {
						t.Fatalf("zsh comment:summary missing --by-author: %s", line)
					}
				}
			case "fish":
				if strings.Contains(line, `-n '__fish_seen_subcommand_from comment; and __fish_seen_subcommand_from summary; and not __fish_seen_subcommand_from`) {
					summaryFound = true
					if !strings.Contains(line, "--by-author") {
						t.Fatalf("fish summary list missing --by-author: %s", line)
					}
				}
			}
			if strings.Contains(line, "--by-dir") && strings.Contains(line, "--by-author") && strings.Contains(line, "stats") {
				t.Fatalf("%s stats line advertises --by-author: %s", shell, line)
			}
		}
		if !summaryFound {
			t.Fatalf("%s completion missing summary flag list", shell)
		}
	}
}
