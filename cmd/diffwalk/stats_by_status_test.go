package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/diff"
)

// newStatusStatsRepo builds a repo whose feature branch has one added (A),
// one modified (M) and one deleted (D) file, each with distinct line counts.
func newStatusStatsRepo(t *testing.T) string {
	t.Helper()
	t.Setenv("DIFFWALK_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("DIFFWALK_BASE", "")
	t.Setenv("DIFFWALK_COMPARE", "")
	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t",
			"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	write := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	run("init", "-q", "-b", "master")
	write("mod.txt", "one\ntwo\n")
	write("del.txt", "a\nb\n")
	run("add", "-A")
	run("commit", "-qm", "base")
	run("checkout", "-qb", "feature/x")
	write("mod.txt", "one\nTWO\nthree\n") // M: +2 -1
	write("add.txt", "new\nlines\n")      // A: +2
	run("rm", "-q", "del.txt")            // D: -2
	run("add", "-A")
	run("commit", "-qm", "feature")
	return dir
}

func statsStatusesOf(t *testing.T, out string) statsResult {
	t.Helper()
	var res statsResult
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("stats json: %v\n%s", err, out)
	}
	if !res.ByStatus || res.Statuses == nil {
		t.Fatalf("byStatus/statuses missing: %+v", res)
	}
	return res
}

func TestStatsByStatusTextAndJSON(t *testing.T) {
	dir := newStatusStatsRepo(t)
	code, out, errs := runStats(t, dir, "--by-status")
	if code != 0 {
		t.Fatalf("stats --by-status: code=%d stderr=%q", code, errs)
	}
	// Default order is status letter ascending: A, D, M.
	if !strings.Contains(out, "status") || !strings.Contains(out, "A") {
		t.Fatalf("status table missing:\n%s", out)
	}
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	var table []string
	for i, l := range lines {
		if strings.HasPrefix(l, "status") {
			table = lines[i:]
			break
		}
	}
	// Default order follows fileStatusRank A, D, M (same as mark list/review).
	if len(table) != 4 || !strings.HasPrefix(table[1], "A") || !strings.HasPrefix(table[2], "D") || !strings.HasPrefix(table[3], "M") {
		t.Fatalf("status table = %q", table)
	}
	if !strings.Contains(table[1], "+2") || !strings.Contains(table[3], "+2") || !strings.Contains(table[3], "-1") {
		t.Fatalf("status table numbers = %q", table)
	}
	// JSON carries byStatus and the statuses rows with the same counts.
	code, jout, errs := runStats(t, dir, "--by-status", "--json")
	if code != 0 {
		t.Fatalf("stats --by-status --json: code=%d stderr=%q", code, errs)
	}
	res := statsStatusesOf(t, jout)
	if res.Dirs != nil {
		t.Fatalf("by-status should not carry dirs: %+v", res.Dirs)
	}
	byKey := map[string]statsStatusJSON{}
	for _, st := range *res.Statuses {
		byKey[st.Status] = st
	}
	if a := byKey["A"]; a.Files != 1 || a.Added != 2 || a.Deleted != 0 || a.LowAttention != 0 {
		t.Fatalf("A row = %+v", a)
	}
	if d := byKey["D"]; d.Files != 1 || d.Added != 0 || d.Deleted != 2 {
		t.Fatalf("D row = %+v", d)
	}
	if m := byKey["M"]; m.Files != 1 || m.Added != 2 || m.Deleted != 1 {
		t.Fatalf("M row = %+v", m)
	}
	// No --by-status: byStatus/statuses omitted from JSON.
	_, plain, _ := runStats(t, dir, "--json")
	if strings.Contains(plain, "byStatus") || strings.Contains(plain, "statuses") {
		t.Fatalf("plain --json leaked byStatus: %s", plain)
	}
}

func TestStatsByStatusSortPageJSONL(t *testing.T) {
	dir := newStatusStatsRepo(t)
	// Sort by deleted: D (2) then M (1) then A (0).
	code, out, _ := runStats(t, dir, "--by-status", "--sort", "deleted", "--json")
	if code != 0 {
		t.Fatalf("sort deleted failed")
	}
	res := statsStatusesOf(t, out)
	if got := []string{(*res.Statuses)[0].Status, (*res.Statuses)[1].Status, (*res.Statuses)[2].Status}; got[0] != "D" || got[1] != "M" || got[2] != "A" {
		t.Fatalf("sort deleted order = %v", got)
	}
	// Reverse flips it; offset/limit page the reversed order.
	code, out, _ = runStats(t, dir, "--by-status", "--sort", "deleted", "--reverse", "--offset", "1", "--limit", "1", "--json")
	if code != 0 {
		t.Fatalf("paged failed")
	}
	res = statsStatusesOf(t, out)
	if len(*res.Statuses) != 1 || (*res.Statuses)[0].Status != "M" {
		t.Fatalf("paged rows = %+v", *res.Statuses)
	}
	// JSONL emits one status object per line in the sorted/paged order.
	code, lout, errs := runStats(t, dir, "--by-status", "--jsonl")
	if code != 0 {
		t.Fatalf("jsonl: code=%d stderr=%q", code, errs)
	}
	jl := nonEmptyLines(lout)
	if len(jl) != 3 {
		t.Fatalf("jsonl lines = %v", jl)
	}
	_, jout, _ := runStats(t, dir, "--by-status", "--json")
	ref := statsStatusesOf(t, jout)
	for i, r := range *ref.Statuses {
		var got statsStatusJSON
		if err := json.Unmarshal([]byte(jl[i]), &got); err != nil || got != r {
			t.Fatalf("jsonl line %d = %s, want %+v", i, jl[i], r)
		}
	}
	// Conflict with --by-dir and rules for depth/limit/offset/jsonl.
	if code, _, errs := runStats(t, dir, "--by-dir", "--by-status"); code != 2 || !strings.Contains(errs, "--by-dir cannot be combined with --by-status") {
		t.Fatalf("by-dir+by-status: code=%d errs=%q", code, errs)
	}
	if code, _, errs := runStats(t, dir, "--by-status", "--depth", "2"); code != 2 || !strings.Contains(errs, "--depth only applies with --by-dir") {
		t.Fatalf("by-status --depth: code=%d errs=%q", code, errs)
	}
	if code, _, errs := runStats(t, dir, "--by-status", "--limit", "1", "--offset", "0", "--jsonl"); code != 0 {
		t.Fatalf("by-status with limit/offset/jsonl: code=%d errs=%q", code, errs)
	}
	if code, _, errs := runStats(t, dir, "--by-status", "--json", "--jsonl"); code != 2 || !strings.Contains(errs, "--jsonl cannot be combined with --json") {
		t.Fatalf("by-status json+jsonl: code=%d errs=%q", code, errs)
	}
	// Out-of-range page keeps the header only (text) and no JSONL lines.
	code, out, _ = runStats(t, dir, "--by-status", "--offset", "99")
	if code != 0 || !strings.Contains(out, "status") || strings.Contains(out, "\nA") {
		t.Fatalf("out-of-range text = %q", out)
	}
	if code, out, _ := runStats(t, dir, "--by-status", "--offset", "99", "--jsonl"); code != 0 || strings.TrimSpace(out) != "" {
		t.Fatalf("out-of-range jsonl = %q", out)
	}
}

func TestStatsByStatusEmptyAndCompletion(t *testing.T) {
	dir := newStatusStatsRepo(t)
	// Empty change set: text is "no files", JSON still carries byStatus/statuses: [].
	code, out, errs := runStats(t, dir, "--by-status", "--head", "HEAD", "--base", "HEAD")
	if code != 0 || out != "no files\n" {
		t.Fatalf("empty text: code=%d out=%q errs=%q", code, out, errs)
	}
	code, jout, _ := runStats(t, dir, "--by-status", "--head", "HEAD", "--base", "HEAD", "--json")
	if code != 0 {
		t.Fatalf("empty json failed")
	}
	res := statsStatusesOf(t, jout)
	if len(*res.Statuses) != 0 {
		t.Fatalf("empty statuses = %+v", *res.Statuses)
	}
	for _, shell := range []string{"bash", "zsh", "fish"} {
		var o, e strings.Builder
		cc := &completionCLI{stdout: &o, stderr: &e}
		if code := cc.run([]string{shell}); code != 0 {
			t.Fatalf("completion %s failed: %s", shell, e.String())
		}
		script := o.String()
		found := false
		// The stats flags line itself does not repeat the command name (the
		// surrounding branch names stats), so check the stats block.
		if i := strings.Index(script, `"${cmd}" == "stats"`); i >= 0 {
			block := script[i:]
			if j := strings.Index(block, "esac; return"); j >= 0 {
				block = block[:j]
			} else if j := strings.Index(block, "esac; return 0; fi"); j >= 0 {
				block = block[:j]
			}
			if strings.Contains(block, "--by-status") && strings.Contains(block, "--by-dir") && strings.Contains(block, "--jsonl") {
				found = true
			}
		}
		if !found {
			// fish: the stats line names the subcommand plus the flags.
			for _, line := range strings.Split(script, "\n") {
				if strings.Contains(line, "seen_subcommand_from stats") && strings.Contains(line, "--by-status") && strings.Contains(line, "--by-dir") {
					found = true
				}
			}
		}
		if !found {
			t.Fatalf("%s completion missing stats --by-status", shell)
		}
	}
}

func TestStatsByStatusRankAndDuplicateSort(t *testing.T) {
	// Untracked files group under "?" and sort after R/M (file list order),
	// never before "A" as raw ASCII would.
	rows := buildStatsStatuses([]diff.FileEntry{
		{Path: "u.txt", Status: diff.Untracked, Added: 0},
		{Path: "a.txt", Status: diff.Added, Added: 2},
		{Path: "z.txt", Status: 0, Added: 1}, // zero status displays as M
	})
	if len(rows) != 3 || rows[0].Status != "A" || rows[1].Status != "M" || rows[2].Status != "?" {
		t.Fatalf("status rows = %+v", rows)
	}
	// Sorting duplicate-named rows must not collapse or duplicate them.
	dup := []statsDirJSON{{Dir: "x", Files: 1}, {Dir: "x", Files: 2}}
	sortStatsDirs(dup, "files", false)
	if len(dup) != 2 || dup[0].Files != 2 || dup[1].Files != 1 {
		t.Fatalf("duplicate dir rows after sort = %+v", dup)
	}
}
