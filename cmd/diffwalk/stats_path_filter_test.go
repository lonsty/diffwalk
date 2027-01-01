package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestStatsPathFilter: --path keeps only matching files across the summary,
// the by-dir/by-status aggregations, sorting, paging and JSON/JSONL output.
func TestStatsPathFilter(t *testing.T) {
	dir, _ := newStatsRepo(t)
	// Everything under sub/ only (sub/b.txt, 1 added).
	code, out, errs := runStats(t, dir, "--path", "sub/**")
	if code != 0 {
		t.Fatalf("stats --path sub/**: code=%d stderr=%q", code, errs)
	}
	if !strings.Contains(out, "files     : 1 (0 low-attention)") || !strings.Contains(out, "added     : +1") {
		t.Fatalf("filtered summary:\n%s", out)
	}
	// --by-dir follows the filter: only sub appears.
	code, out, _ = runStats(t, dir, "--path", "sub/**", "--by-dir")
	if code != 0 || !strings.Contains(out, "sub") || strings.Contains(out, "\n.  ") {
		t.Fatalf("filtered by-dir:\n%s", out)
	}
	// Union of two patterns: a.txt and pkg/x_test.go.
	code, out, _ = runStats(t, dir, "--path", "a.txt", "--path", "pkg/*", "--json")
	var res statsResult
	if err := json.Unmarshal([]byte(out), &res); err != nil || code != 0 {
		t.Fatalf("union json: code=%d err=%v out=%q", code, err, out)
	}
	if res.Files.Total != 2 || res.Files.LowAttention != 1 {
		t.Fatalf("union = %+v", res.Files)
	}
	// Comma in a pattern is not a split (character class): [a,z].txt matches
	// both a.txt and z.txt.
	code, out, _ = runStats(t, dir, "--path", "[a,z].txt", "--json")
	var charset statsResult
	if err := json.Unmarshal([]byte(out), &charset); err != nil || code != 0 || charset.Files.Total != 2 {
		t.Fatalf("charset = %+v code=%d err=%v out=%q", charset.Files, code, err, out)
	}
	// --path=PATTERN form and ** across segments (cmd/** matches nothing here).
	code, out, _ = runStats(t, dir, "--path=**/b.txt", "--by-status", "--json")
	var bs statsResult
	if err := json.Unmarshal([]byte(out), &bs); err != nil || code != 0 || bs.Files.Total != 1 || bs.Statuses == nil || len(*bs.Statuses) != 1 {
		t.Fatalf("by-status filtered = %+v code=%d err=%v", bs, code, err)
	}
	// Filtering happens before sorting and paging: a filtered, sorted,
	// paged request still reports the filtered summary and the paged rows.
	code, out, _ = runStats(t, dir, "--by-dir", "--path", "sub/**", "--sort", "files", "--limit", "1", "--offset", "0", "--json")
	var fp statsResult
	if err := json.Unmarshal([]byte(out), &fp); err != nil || code != 0 || fp.Files.Total != 1 || fp.Dirs == nil || len(*fp.Dirs) != 1 || (*fp.Dirs)[0].Dir != "sub" {
		t.Fatalf("filtered+sorted+paged = %+v code=%d err=%v", fp, code, err)
	}
	// JSONL emits the filtered rows (one dir row: sub).
	code, out, _ = runStats(t, dir, "--by-dir", "--jsonl", "--path", "sub/**")
	if code != 0 || strings.Count(strings.TrimSpace(out), "\n") != 0 || !strings.Contains(out, `"dir":"sub"`) {
		t.Fatalf("jsonl filtered: code=%d out=%q", code, out)
	}
	// No match: text says no files (exit 0), JSON counts are zero with empty dirs.
	code, out, _ = runStats(t, dir, "--path", "nope/**")
	if code != 0 || strings.TrimSpace(out) != "no files" {
		t.Fatalf("no match text: code=%d out=%q", code, out)
	}
	code, out, _ = runStats(t, dir, "--path", "nope/**", "--by-dir", "--json")
	var empty statsResult
	if err := json.Unmarshal([]byte(out), &empty); err != nil || code != 0 || empty.Files.Total != 0 || empty.Dirs == nil || len(*empty.Dirs) != 0 {
		t.Fatalf("no match json = %+v code=%d err=%v", empty, code, err)
	}
}

// TestStatsPathFilterErrors: invalid globs and missing values exit 2, and help
// wins over a missing --path value.
func TestStatsPathFilterErrors(t *testing.T) {
	dir, _ := newStatsRepo(t)
	for _, args := range [][]string{
		{"--path", "["},
		{"--path", "dir/[a"},
		{"--path"},
		{"--path="},
	} {
		code, out, errs := runStats(t, dir, args...)
		if code != 2 || out != "" || errs == "" {
			t.Fatalf("%v: code=%d out=%q errs=%q", args, code, out, errs)
		}
	}
	code, out, errs := runStats(t, dir, "--path", "--help")
	if code != 0 || !strings.Contains(out, "diffwalk stats") || errs != "" {
		t.Fatalf("help priority: code=%d out=%.80q errs=%q", code, out, errs)
	}
	// --path --json reports the missing value, not a json-mode run.
	if code, _, errs := runStats(t, dir, "--path", "--json"); code != 2 || !strings.Contains(errs, "needs a value") {
		t.Fatalf("--path --json: code=%d errs=%q", code, errs)
	}
}

// TestStatsPathFilterDocsAndCompletion: the stats completion and usage mention
// --path in every shell, and the README documents it.
func TestStatsPathFilterDocsAndCompletion(t *testing.T) {
	readme, err := os.ReadFile(filepath.Join("..", "..", "README.md"))
	if err != nil {
		t.Fatalf("read README: %v", err)
	}
	if !strings.Contains(string(readme), "--path PATTERN") || !strings.Contains(string(readme), "diffwalk stats") {
		t.Fatalf("README missing stats --path documentation")
	}
	for _, shell := range []string{"bash", "zsh", "fish"} {
		_, out, _ := runCompletion(t, shell)
		found := false
		for _, line := range strings.Split(out, "\n") {
			// The stats flag list line carries --by-dir and --path together.
			if strings.Contains(line, "--by-dir") && strings.Contains(line, "--path") {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("%s stats completion missing --path", shell)
		}
	}
	dir, _ := newStatsRepo(t)
	if _, out, _ := runStats(t, dir, "--help"); !strings.Contains(out, "--path PATTERN") {
		t.Fatalf("stats usage missing --path")
	}
}
