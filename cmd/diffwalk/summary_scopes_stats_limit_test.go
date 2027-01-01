package main

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/lonsty/diffwalk/internal/comment"
	"github.com/lonsty/diffwalk/internal/store"
)

func summaryPathsOf(t *testing.T, out string) []string {
	t.Helper()
	var res cliSummary
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("summary json: %v\n%s", err, out)
	}
	paths := make([]string, len(res.Paths))
	for i, p := range res.Paths {
		paths[i] = p.Path
	}
	return paths
}

func summaryTextPaths(out string) []string {
	var paths []string
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		if strings.HasPrefix(line, "scope:") || strings.HasPrefix(line, "total:") || line == "" {
			continue
		}
		paths = append(paths, strings.Fields(line)[0])
	}
	return paths
}

func TestCommentSummaryLimitOffset(t *testing.T) {
	r := summaryByDirRepo(t)
	check := func(name string, got []string, want string) {
		t.Helper()
		if strings.Join(got, ",") != want {
			t.Fatalf("%s = %v, want %s", name, got, want)
		}
	}
	// Path order: a.txt (2), pkg/a.go (2), pkg/sub/b.go (2), tools/c.go (1).
	code, out, errs := r.run(t, "", "summary", "--json")
	if code != 0 {
		t.Fatalf("summary json: code=%d stderr=%q", code, errs)
	}
	check("all paths", summaryPathsOf(t, out), "a.txt,pkg/a.go,pkg/sub/b.go,tools/c.go")

	code, out, errs = r.run(t, "", "summary", "--json", "--limit", "2")
	if code != 0 {
		t.Fatalf("limit 2: code=%d stderr=%q", code, errs)
	}
	check("limit 2", summaryPathsOf(t, out), "a.txt,pkg/a.go")
	var res cliSummary
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatal(err)
	}
	if res.Limit == nil || *res.Limit != 2 || res.Offset != nil {
		t.Fatalf("limit echo = %v/%v", res.Limit, res.Offset)
	}
	if res.Counts.Total != 7 || res.Counts.Open != 3 || res.Counts.Resolved != 3 || res.Counts.Outdated != 1 {
		t.Fatalf("counts not full: %+v", res.Counts)
	}

	// Offset 1 + limit 1.
	code, out, _ = r.run(t, "", "summary", "--json", "--offset", "1", "--limit", "1")
	if code != 0 {
		t.Fatalf("offset limit failed")
	}
	check("offset 1 limit 1", summaryPathsOf(t, out), "pkg/a.go")
	var res2 cliSummary
	if err := json.Unmarshal([]byte(out), &res2); err != nil {
		t.Fatal(err)
	}
	if res2.Limit == nil || *res2.Limit != 1 || res2.Offset == nil || *res2.Offset != 1 || res2.Counts.Total != 7 {
		t.Fatalf("offset/limit echo = %+v", res2)
	}
	// Explicit --offset 0 is echoed.
	code, out, _ = r.run(t, "", "summary", "--json", "--offset", "0", "--limit", "1")
	if code != 0 || !strings.Contains(out, `"offset": 0`) || !strings.Contains(out, `"limit": 1`) {
		t.Fatalf("offset 0 echo missing:\n%s", out)
	}

	// Sort happens before paging: total open desc puts the 2-open a.txt first,
	// then the two 1-open paths (pkg/a.go, tools/c.go? tools is 0 open 1
	// outdated), ties by path.
	code, out, _ = r.run(t, "", "summary", "--json", "--sort", "open", "--reverse", "--offset", "1")
	if code != 0 {
		t.Fatalf("sort open failed")
	}
	allSortedCode, allSortedOut, _ := r.run(t, "", "summary", "--json", "--sort", "open", "--reverse")
	if allSortedCode != 0 {
		t.Fatalf("sort open all failed")
	}
	allSorted := summaryPathsOf(t, allSortedOut)
	if got := summaryPathsOf(t, out); strings.Join(got, ",") != strings.Join(allSorted[1:], ",") {
		t.Fatalf("sorted offset = %v, want %v", got, allSorted[1:])
	}

	// Text: headers stay full, only the page rows follow.
	code, text, errs := r.run(t, "", "summary", "--offset", "1", "--limit", "1")
	if code != 0 {
		t.Fatalf("text page: code=%d stderr=%q", code, errs)
	}
	if !strings.Contains(text, "total: 7 (open 3, resolved 3, outdated 1)") {
		t.Fatalf("text total not full:\n%s", text)
	}
	check("text page", summaryTextPaths(text), "pkg/a.go")

	// JSONL prints only the page rows.
	code, out, errs = r.run(t, "", "summary", "--jsonl", "--sort", "total", "--offset", "1", "--limit", "2")
	if code != 0 {
		t.Fatalf("jsonl page: code=%d stderr=%q", code, errs)
	}
	lines := nonEmptyLines(out)
	if len(lines) != 2 {
		t.Fatalf("jsonl page lines = %v", lines)
	}
	var p0 cliPathCounts
	if err := json.Unmarshal([]byte(lines[0]), &p0); err != nil || p0.Path == "" {
		t.Fatalf("jsonl line 0 = %s (%v)", lines[0], err)
	}

	// --by-dir pages the dir rows (default dir order: ".", "pkg", "tools").
	code, out, _ = r.run(t, "", "summary", "--by-dir", "--json", "--offset", "1", "--limit", "1")
	if code != 0 {
		t.Fatalf("by-dir page failed")
	}
	if got := strings.Join(summaryDirOrder(t, out), ","); got != "pkg" {
		t.Fatalf("by-dir page = %s", got)
	}
	var bd cliSummary
	if err := json.Unmarshal([]byte(out), &bd); err != nil || bd.Counts.Total != 7 || bd.Limit == nil || *bd.Limit != 1 || bd.Offset == nil || *bd.Offset != 1 {
		t.Fatalf("by-dir page res = %+v (%v)", bd, err)
	}
	code, out, _ = r.run(t, "", "summary", "--by-dir", "--jsonl", "--limit", "2")
	if code != 0 {
		t.Fatalf("by-dir jsonl failed")
	}
	lines = nonEmptyLines(out)
	if len(lines) != 2 {
		t.Fatalf("by-dir jsonl lines = %v", lines)
	}
	var d0 cliDirCounts
	if err := json.Unmarshal([]byte(lines[0]), &d0); err != nil || d0.Dir != "." {
		t.Fatalf("by-dir jsonl line 0 = %s (%v)", lines[0], err)
	}
	code, text, _ = r.run(t, "", "summary", "--by-dir", "--limit", "1")
	if code != 0 || !strings.Contains(text, ".  total 2") || strings.Contains(text, "\npkg  total") {
		t.Fatalf("by-dir text page:\n%s", text)
	}

	// Out-of-range: paths/dirs are [], JSONL silent, text keeps only headers.
	code, out, _ = r.run(t, "", "summary", "--json", "--offset", "99")
	if code != 0 {
		t.Fatalf("out of range json: code=%d", code)
	}
	if !strings.Contains(out, `"paths": []`) || !strings.Contains(out, `"total": 7`) {
		t.Fatalf("out of range json:\n%s", out)
	}
	code, out, _ = r.run(t, "", "summary", "--by-dir", "--json", "--offset", "99")
	if code != 0 || !strings.Contains(out, `"dirs": []`) {
		t.Fatalf("out of range by-dir json: code=%d\n%s", code, out)
	}
	code, out, _ = r.run(t, "", "summary", "--jsonl", "--offset", "99")
	if code != 0 || strings.TrimSpace(out) != "" {
		t.Fatalf("out of range jsonl: code=%d out=%q", code, out)
	}
	code, text, _ = r.run(t, "", "summary", "--offset", "99")
	if code != 0 || len(summaryTextPaths(text)) != 0 || !strings.Contains(text, "total: 7") {
		t.Fatalf("out of range text: code=%d\n%s", code, text)
	}

	// Invalid values exit 2.
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"summary", "--limit", "0"}, "--limit needs a positive integer"},
		{[]string{"summary", "--limit", "x"}, "--limit needs a positive integer"},
		{[]string{"summary", "--offset", "-1"}, "--offset needs a non-negative integer"},
		{[]string{"summary", "--offset", "x"}, "--offset needs a non-negative integer"},
	} {
		code, _, errs := r.run(t, "", tc.args...)
		if code != 2 || !strings.Contains(errs, tc.want) {
			t.Fatalf("summary %v: code=%d stderr=%q want %q", tc.args, code, errs, tc.want)
		}
	}
}

func TestCommentScopesLimitOffset(t *testing.T) {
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
		if strings.Join(got, ",") != strings.Join(want, ",") {
			t.Fatalf("%s = %v, want %v", name, got, want)
		}
	}
	// comments sort: scopeB (3), scopeA (2), scopeC (0).
	code, out, errs := r.run(t, "", "scopes", "--sort", "comments", "--json")
	if code != 0 {
		t.Fatalf("scopes sort: code=%d stderr=%q", code, errs)
	}
	all := keysOf(out)
	eq("all", all, []string{scopeB, scopeA, scopeC})
	// Page after sort: offset 1 limit 1 -> scopeA.
	code, out, errs = r.run(t, "", "scopes", "--sort", "comments", "--offset", "1", "--limit", "1", "--json")
	if code != 0 {
		t.Fatalf("scopes page json: code=%d stderr=%q", code, errs)
	}
	eq("page json", keysOf(out), []string{scopeA})
	// Text page follows.
	code, text, errs := r.run(t, "", "scopes", "--sort", "comments", "--limit", "2")
	if code != 0 {
		t.Fatalf("scopes page text: code=%d stderr=%q", code, errs)
	}
	eq("page text", textKeys(text), []string{scopeB, scopeA})
	// Reverse then page.
	code, out, _ = r.run(t, "", "scopes", "--sort", "comments", "--reverse", "--limit", "1", "--json")
	if code != 0 {
		t.Fatalf("scopes reverse page failed")
	}
	eq("reverse page", keysOf(out), []string{scopeC})
	// Out-of-range page: empty JSON array; text says the page is empty
	// instead of claiming no scopes are stored.
	code, out, _ = r.run(t, "", "scopes", "--offset", "99", "--json")
	if code != 0 || strings.TrimSpace(out) != "[]" {
		t.Fatalf("out of range json: code=%d out=%q", code, out)
	}
	code, out, _ = r.run(t, "", "scopes", "--offset", "99")
	if code != 0 || strings.TrimSpace(out) != "no scopes on this page" {
		t.Fatalf("out of range text: code=%d out=%q", code, out)
	}
	code, out, _ = r.run(t, "", "scopes", "--empty", "--offset", "99")
	if code != 0 || strings.TrimSpace(out) != "no empty scopes on this page" {
		t.Fatalf("out of range empty text: code=%d out=%q", code, out)
	}
	// --empty combined with paging: only scopeC is empty.
	code, out, _ = r.run(t, "", "scopes", "--empty", "--json")
	if code != 0 {
		t.Fatalf("empty json failed")
	}
	eq("empty", keysOf(out), []string{scopeC})
	// Invalid values and --prune conflicts exit 2.
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"scopes", "--limit", "0"}, "--limit needs a positive integer"},
		{[]string{"scopes", "--offset", "-1"}, "--offset needs a non-negative integer"},
		{[]string{"scopes", "--prune", "--limit", "1"}, "--limit only applies when listing (not with --prune)"},
		{[]string{"scopes", "--prune", "--offset", "1"}, "--offset only applies when listing (not with --prune)"},
	} {
		code, _, errs := r.run(t, "", tc.args...)
		if code != 2 || !strings.Contains(errs, tc.want) {
			t.Fatalf("scopes %v: code=%d stderr=%q want %q", tc.args, code, errs, tc.want)
		}
	}
}

func TestStatsByDirLimitOffset(t *testing.T) {
	dir, _ := newStatsRepo(t)
	// Default dir order: ".", "pkg", "sub".
	code, out, errs := runStats(t, dir, "--by-dir", "--json")
	if code != 0 {
		t.Fatalf("stats by-dir json: code=%d stderr=%q", code, errs)
	}
	var all statsResult
	if err := json.Unmarshal([]byte(out), &all); err != nil {
		t.Fatalf("json: %v", err)
	}
	if all.Dirs == nil || len(*all.Dirs) != 3 {
		t.Fatalf("all dirs = %+v", all.Dirs)
	}
	dirNames := func(res statsResult) string {
		var names []string
		if res.Dirs != nil {
			for _, d := range *res.Dirs {
				names = append(names, d.Dir)
			}
		}
		return strings.Join(names, ",")
	}
	if got := dirNames(all); got != ".,pkg,sub" {
		t.Fatalf("all dirs order = %s", got)
	}
	// Sort files desc then page offset 1 limit 1: order is "." (4 files:
	// a, go.sum, z, bin), "pkg" (1 file), "sub" (1 file)? pkg and sub both
	// 1 file so ties by name: pkg, sub -> offset 1 limit 1 is pkg.
	code, out, errs = runStats(t, dir, "--by-dir", "--sort", "files", "--offset", "1", "--limit", "1", "--json")
	if code != 0 {
		t.Fatalf("stats page json: code=%d stderr=%q", code, errs)
	}
	var page statsResult
	if err := json.Unmarshal([]byte(out), &page); err != nil {
		t.Fatalf("page json: %v", err)
	}
	if got := dirNames(page); got != "pkg" {
		t.Fatalf("page dirs = %s", got)
	}
	if page.Limit == nil || *page.Limit != 1 || page.Offset == nil || *page.Offset != 1 {
		t.Fatalf("limit/offset echo = %v/%v", page.Limit, page.Offset)
	}
	if page.Files.Total != all.Files.Total || page.Added != all.Added || page.Deleted != all.Deleted ||
		page.Attention != all.Attention || page.Low != all.Low {
		t.Fatalf("summary changed by paging: page=%+v all=%+v", page, all)
	}
	// Explicit --offset 0 is echoed.
	code, out, _ = runStats(t, dir, "--by-dir", "--json", "--offset", "0", "--limit", "2")
	if code != 0 || !strings.Contains(out, `"offset": 0`) || !strings.Contains(out, `"limit": 2`) {
		t.Fatalf("offset 0 echo missing: code=%d\n%s", code, out)
	}
	var zero statsResult
	if err := json.Unmarshal([]byte(out), &zero); err != nil || dirNames(zero) != ".,pkg" {
		t.Fatalf("offset 0 dirs = %s (%v)", dirNames(zero), err)
	}
	// Without --by-dir the flags are rejected.
	if code, _, errs := runStats(t, dir, "--limit", "1"); code != 2 || !strings.Contains(errs, "--limit only applies with --by-dir, --by-status or --by-file") {
		t.Fatalf("no by-dir limit: code=%d errs=%q", code, errs)
	}
	if code, _, errs := runStats(t, dir, "--offset", "1"); code != 2 || !strings.Contains(errs, "--offset only applies with --by-dir, --by-status or --by-file") {
		t.Fatalf("no by-dir offset: code=%d errs=%q", code, errs)
	}
	// Invalid values exit 2.
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"--by-dir", "--limit", "0"}, "--limit needs a positive integer"},
		{[]string{"--by-dir", "--limit", "x"}, "--limit needs a positive integer"},
		{[]string{"--by-dir", "--offset", "-1"}, "--offset needs a non-negative integer"},
	} {
		code, _, errs := runStats(t, dir, tc.args...)
		if code != 2 || !strings.Contains(errs, tc.want) {
			t.Fatalf("stats %v: code=%d errs=%q want %q", tc.args, code, errs, tc.want)
		}
	}
	// Out-of-range page keeps only the table header; JSON dirs is [].
	code, text, errs := runStats(t, dir, "--by-dir", "--offset", "99")
	if code != 0 {
		t.Fatalf("out of range text: code=%d stderr=%q", code, errs)
	}
	if !strings.Contains(text, "files     : 6") || !strings.Contains(text, "\ndir ") {
		t.Fatalf("out of range text lost header/totals:\n%s", text)
	}
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "." || trimmed == "pkg" || trimmed == "sub" || strings.HasPrefix(trimmed, "pkg ") || strings.HasPrefix(trimmed, "sub ") {
			t.Fatalf("out of range text still lists dir rows:\n%s", text)
		}
	}
	code, out, _ = runStats(t, dir, "--by-dir", "--json", "--offset", "99")
	if code != 0 || !strings.Contains(out, `"dirs": []`) || !strings.Contains(out, `"total": 6`) {
		t.Fatalf("out of range json: code=%d\n%s", code, out)
	}
	// --reverse then paging: reverse puts sub,pkg,. and offset 1 limit 1 is pkg.
	code, out, errs = runStats(t, dir, "--by-dir", "--reverse", "--offset", "1", "--limit", "1", "--json")
	if code != 0 {
		t.Fatalf("reverse page json: code=%d stderr=%q", code, errs)
	}
	var rev statsResult
	if err := json.Unmarshal([]byte(out), &rev); err != nil || dirNames(rev) != "pkg" {
		t.Fatalf("reverse page dirs = %s (%v)", dirNames(rev), err)
	}
	// --depth 2 aggregates before paging: ".", "pkg", "sub" (sub/b.txt has
	// only 2 segments, so depth 2 keeps it under sub); limit 2 gives .,pkg.
	code, out, errs = runStats(t, dir, "--by-dir", "--depth", "2", "--limit", "2", "--json")
	if code != 0 {
		t.Fatalf("depth page json: code=%d stderr=%q", code, errs)
	}
	var dep statsResult
	if err := json.Unmarshal([]byte(out), &dep); err != nil || dirNames(dep) != ".,pkg" {
		t.Fatalf("depth page dirs = %s (%v)", dirNames(dep), err)
	}
	// Default JSON (no paging) carries neither field.
	code, out, _ = runStats(t, dir, "--by-dir", "--json")
	if code != 0 || strings.Contains(out, `"limit"`) || strings.Contains(out, `"offset"`) {
		t.Fatalf("default by-dir json mentions limit/offset:\n%s", out)
	}
}

func TestCompletionSummaryScopesStatsLimitOffset(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish"} {
		var o, e strings.Builder
		cc := &completionCLI{stdout: &o, stderr: &e}
		if code := cc.run([]string{shell}); code != 0 {
			t.Fatalf("completion %s failed: %s", shell, e.String())
		}
		script := o.String()
		// stats is a flat top-level command in every shell: its flag list
		// (the line mentioning --by-dir) must carry --limit/--offset.
		statsFound := false
		for _, line := range strings.Split(script, "\n") {
			if !strings.Contains(line, "--by-dir") {
				continue
			}
			if !strings.Contains(line, "--limit") || !strings.Contains(line, "--offset") {
				t.Fatalf("%s stats flag line missing limit/offset: %s", shell, line)
			}
			statsFound = true
		}
		if !statsFound {
			t.Fatalf("%s completion missing stats --by-dir flag list", shell)
		}
		// comment summary / scopes appear in the group's subFlags tables.
		for _, sub := range []string{"summary", "scopes"} {
			key := "comment:" + sub
			found := false
			for _, line := range strings.Split(script, "\n") {
				if strings.Contains(line, `"`+key+`"`) || (shell == "fish" && strings.Contains(line, `-n '__fish_seen_subcommand_from comment; and __fish_seen_subcommand_from `+sub+`;`)) {
					found = true
					if shell == "fish" && strings.Contains(line, "-l '") {
						continue
					}
					if !strings.Contains(line, "--limit") || !strings.Contains(line, "--offset") {
						t.Fatalf("%s %s line missing limit/offset: %s", shell, key, line)
					}
				}
			}
			if !found {
				t.Fatalf("%s completion missing %s", shell, key)
			}
		}
	}
}
