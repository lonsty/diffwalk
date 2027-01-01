package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func statsDirsOf(t *testing.T, out string) []statsDirJSON {
	t.Helper()
	var res statsResult
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("stats json: %v\n%s", err, out)
	}
	if res.Dirs == nil {
		t.Fatalf("dirs missing: %+v", res)
	}
	return *res.Dirs
}

func TestStatsByDirJSONL(t *testing.T) {
	dir, _ := newStatsRepo(t)
	// Full list: 3 dirs sorted by name: ".", "pkg", "sub".
	code, out, errs := runStats(t, dir, "--by-dir", "--jsonl")
	if code != 0 {
		t.Fatalf("stats --by-dir --jsonl: code=%d stderr=%q", code, errs)
	}
	lines := nonEmptyLines(out)
	if len(lines) != 3 {
		t.Fatalf("jsonl lines = %v", lines)
	}
	var first statsDirJSON
	if err := json.Unmarshal([]byte(lines[0]), &first); err != nil || first.Dir != "." {
		t.Fatalf("jsonl line 0 = %s (%v)", lines[0], err)
	}
	// The JSONL rows equal the sorted --json dirs rows (same fields, order).
	code, jout, _ := runStats(t, dir, "--by-dir", "--json")
	if code != 0 {
		t.Fatalf("stats --by-dir --json failed")
	}
	dirs := statsDirsOf(t, jout)
	for i, d := range dirs {
		var got statsDirJSON
		if err := json.Unmarshal([]byte(lines[i]), &got); err != nil || got != d {
			t.Fatalf("line %d = %s, want %+v", i, lines[i], d)
		}
	}
	// Sorting, reverse and paging apply before JSONL rows.
	code, out, _ = runStats(t, dir, "--by-dir", "--sort", "files", "--reverse", "--offset", "1", "--limit", "1", "--jsonl")
	if code != 0 {
		t.Fatalf("jsonl paged failed")
	}
	lines = nonEmptyLines(out)
	if len(lines) != 1 {
		t.Fatalf("paged jsonl lines = %v", lines)
	}
	var paged statsDirJSON
	if err := json.Unmarshal([]byte(lines[0]), &paged); err != nil || paged.Dir != "pkg" {
		t.Fatalf("paged jsonl = %s (%v)", lines[0], err)
	}
	// Out-of-range page prints nothing.
	code, out, _ = runStats(t, dir, "--by-dir", "--jsonl", "--offset", "99")
	if code != 0 || strings.TrimSpace(out) != "" {
		t.Fatalf("out of range jsonl: code=%d out=%q", code, out)
	}
	// --jsonl needs --by-dir and conflicts with --json.
	if code, _, errs := runStats(t, dir, "--jsonl"); code != 2 || !strings.Contains(errs, "--jsonl only applies with --by-dir, --by-status or --by-file") {
		t.Fatalf("jsonl without by-dir: code=%d errs=%q", code, errs)
	}
	if code, _, errs := runStats(t, dir, "--by-dir", "--json", "--jsonl"); code != 2 || !strings.Contains(errs, "--jsonl cannot be combined with --json") {
		t.Fatalf("jsonl+json: code=%d errs=%q", code, errs)
	}
}

func TestStatsSortAvgAndAttention(t *testing.T) {
	dir, _ := newStatsRepo(t)
	// Directory rows from the fixture (6 files):
	//   "." : a.txt (+2 -1 = 3), go.sum (+1 -1 = 2, low), z.txt (0), bin.dat (0)
	//         -> 4 files, 5 changed, 1 low -> attention 3, avg 1.25
	//   "pkg": x_test.go (+1, low) -> 1 file, 1 changed, 1 low -> attention 0, avg 1
	//   "sub": b.txt (+1) -> 1 file, 1 changed, 0 low -> attention 1, avg 1
	code, out, errs := runStats(t, dir, "--by-dir", "--json")
	if code != 0 {
		t.Fatalf("stats json: code=%d stderr=%q", code, errs)
	}
	all := statsDirsOf(t, out)
	if len(all) != 3 {
		t.Fatalf("dirs = %+v", all)
	}
	dirOrder := func(args ...string) string {
		t.Helper()
		code, out, errs := runStats(t, dir, append([]string{"--by-dir", "--json"}, args...)...)
		if code != 0 {
			t.Fatalf("stats %v: code=%d stderr=%q", args, code, errs)
		}
		var names []string
		for _, d := range statsDirsOf(t, out) {
			names = append(names, d.Dir)
		}
		return strings.Join(names, ",")
	}
	// avg desc: "." (1.25), then pkg and sub (1) ties by name -> .,pkg,sub.
	if got := dirOrder("--sort", "avg"); got != ".,pkg,sub" {
		t.Fatalf("sort avg = %s", got)
	}
	if got := dirOrder("--sort", "avg", "--reverse"); got != "sub,pkg,." {
		t.Fatalf("sort avg reverse = %s", got)
	}
	// attention desc: "." (3), sub (1), pkg (0) -> .,sub,pkg.
	if got := dirOrder("--sort", "attention"); got != ".,sub,pkg" {
		t.Fatalf("sort attention = %s", got)
	}
	if got := dirOrder("--sort", "attention", "--reverse"); got != "pkg,sub,." {
		t.Fatalf("sort attention reverse = %s", got)
	}
	// JSONL follows the same order.
	code, out, _ = runStats(t, dir, "--by-dir", "--sort", "attention", "--jsonl")
	if code != 0 {
		t.Fatalf("jsonl attention failed")
	}
	lines := nonEmptyLines(out)
	if len(lines) != 3 {
		t.Fatalf("jsonl attention lines = %v", lines)
	}
	var d0 statsDirJSON
	if err := json.Unmarshal([]byte(lines[0]), &d0); err != nil || d0.Dir != "." {
		t.Fatalf("jsonl attention first = %s (%v)", lines[0], err)
	}
	// Unknown --sort lists the new keys.
	if code, _, errs := runStats(t, dir, "--by-dir", "--sort", "bogus"); code != 2 || !strings.Contains(errs, "path, files, added, deleted, low, avg, attention") {
		t.Fatalf("unknown sort: code=%d errs=%q", code, errs)
	}
}

func TestStatsCompletionJSONLAndSort(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish"} {
		var o, e strings.Builder
		cc := &completionCLI{stdout: &o, stderr: &e}
		if code := cc.run([]string{shell}); code != 0 {
			t.Fatalf("completion %s failed: %s", shell, e.String())
		}
		script := o.String()
		// Stats option lists (bash/zsh emit the flag list on the case arm,
		// fish on one complete line) must offer --jsonl and the --sort hints
		// must carry the two new keys.
		jsonlOK := false
		for _, line := range strings.Split(script, "\n") {
			if strings.Contains(line, "--by-author") && strings.Contains(line, "stats") {
				t.Fatalf("%s stats line advertises --by-author: %s", shell, line)
			}
			if strings.Contains(line, "--jsonl --by-dir") || strings.Contains(line, "--json --jsonl --by-dir") {
				jsonlOK = true
			}
		}
		if !jsonlOK {
			t.Fatalf("%s completion missing stats --jsonl option", shell)
		}
		if shell == "zsh" {
			// The zsh summary special block shadows the generic arm; both its
			// flag lists must carry --by-author.
			// Collect the two compadd lines following the summary branch.
			lines := strings.Split(script, "\n")
			found, lists := false, 0
			for i, line := range lines {
				if !strings.Contains(line, `"comment" && "${sub}" == "summary"`) {
					continue
				}
				found = true
				for _, next := range lines[i+1:] {
					if strings.Contains(next, "compadd -- --json") {
						lists++
						if !strings.Contains(next, "--by-author") {
							t.Fatalf("zsh summary special list missing --by-author: %s", next)
						}
					}
					if strings.Contains(next, "esac; return; fi") {
						break
					}
				}
			}
			if !found || lists != 2 {
				t.Fatalf("zsh summary special block not found or lists=%d", lists)
			}
		}
		if !strings.Contains(script, "path files added deleted low avg attention") {
			t.Fatalf("%s completion missing stats --sort avg attention hints", shell)
		}
	}
}
