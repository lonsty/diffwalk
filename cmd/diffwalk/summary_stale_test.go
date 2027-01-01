package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestCommentSummaryStaleOnlyOutdated(t *testing.T) {
	r := summaryByDirRepo(t)
	// Baseline: --status outdated gives per-path outdated counts; --stale must
	// match them and show zero for the other types.
	code, baseOut, errs := r.run(t, "", "summary", "--status", "outdated", "--json")
	if code != 0 {
		t.Fatalf("summary --status outdated: code=%d stderr=%q", code, errs)
	}
	var base cliSummary
	if err := json.Unmarshal([]byte(baseOut), &base); err != nil {
		t.Fatal(err)
	}
	if base.Counts.Outdated == 0 {
		t.Fatalf("fixture has no outdated comments: %+v", base.Counts)
	}
	code, out, errs := r.run(t, "", "summary", "--stale", "--json")
	if code != 0 {
		t.Fatalf("summary --stale: code=%d stderr=%q", code, errs)
	}
	var res cliSummary
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("json: %v\n%s", err, out)
	}
	if !res.Stale {
		t.Fatalf("stale flag missing from json:\n%s", out)
	}
	if res.Counts.Total != base.Counts.Outdated || res.Counts.Outdated != base.Counts.Outdated || res.Counts.Open != 0 || res.Counts.Resolved != 0 {
		t.Fatalf("stale counts = %+v, outdated = %d", res.Counts, base.Counts.Outdated)
	}
	if len(res.Paths) != len(base.Paths) {
		t.Fatalf("stale paths = %+v, want same rows as --status outdated %+v", res.Paths, base.Paths)
	}
	for i, p := range res.Paths {
		if p.Path != base.Paths[i].Path || p.Outdated != base.Paths[i].Outdated || p.Open != 0 || p.Resolved != 0 || p.Total != p.Outdated {
			t.Fatalf("stale row %d = %+v, want outdated %+v", i, p, base.Paths[i])
		}
	}
	// Text: header has total + stale lines.
	code, text, errs := r.run(t, "", "summary", "--stale")
	if code != 0 {
		t.Fatalf("summary --stale text: code=%d stderr=%q", code, errs)
	}
	if !strings.Contains(text, "stale: ") || !strings.Contains(text, fmt.Sprintf("outdated %d", base.Counts.Outdated)) {
		t.Fatalf("stale text header missing:\n%s", text)
	}
	// JSONL: same rows as JSON paths.
	code, out, errs = r.run(t, "", "summary", "--stale", "--jsonl")
	if code != 0 {
		t.Fatalf("summary --stale --jsonl: code=%d stderr=%q", code, errs)
	}
	lines := nonEmptyLines(out)
	if len(lines) != len(res.Paths) {
		t.Fatalf("jsonl lines = %d, want %d", len(lines), len(res.Paths))
	}
}

func TestCommentSummaryStaleByDirAndMutex(t *testing.T) {
	r := summaryByDirRepo(t)
	code, out, errs := r.run(t, "", "summary", "--stale", "--by-dir", "--depth", "2", "--json")
	if code != 0 {
		t.Fatalf("stale by-dir depth: code=%d stderr=%q", code, errs)
	}
	var res cliSummary
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatal(err)
	}
	if !res.Stale || !res.ByDir || res.Dirs == nil {
		t.Fatalf("stale by-dir shape = %+v", res)
	}
	total := 0
	for _, d := range *res.Dirs {
		total += d.Outdated
		if d.Open != 0 || d.Resolved != 0 || d.Total != d.Outdated {
			t.Fatalf("stale dir row = %+v", d)
		}
	}
	if total != res.Counts.Outdated {
		t.Fatalf("dir outdated sum = %d, counts = %d", total, res.Counts.Outdated)
	}
	// --stale and --by-author are mutually exclusive (exit 2).
	code, _, errs = r.run(t, "", "summary", "--stale", "--by-author")
	if code != 2 || !strings.Contains(errs, "--stale cannot be combined with --by-author") {
		t.Fatalf("stale by-author: code=%d errs=%q", code, errs)
	}
	// --stale --sort author is rejected (no author row field in stale mode).
	code, _, errs = r.run(t, "", "summary", "--stale", "--sort", "author")
	if code != 2 || !strings.Contains(errs, "--sort author only applies without --stale") {
		t.Fatalf("stale sort author: code=%d errs=%q", code, errs)
	}
	// Explicit --scope (outdated unknown) exits 1 with the stale-specific hint,
	// even when --status is also passed.
	scopeKey := "master...feature/x"
	code, _, errs = r.run(t, "", "summary", "--stale", "--scope", scopeKey)
	if code != 1 || !strings.Contains(errs, "--stale cannot tell outdated state") {
		t.Fatalf("stale explicit scope: code=%d errs=%q", code, errs)
	}
	code, _, errs = r.run(t, "", "summary", "--stale", "--status", "outdated", "--scope", scopeKey)
	if code != 1 || !strings.Contains(errs, "--stale cannot tell outdated state") {
		t.Fatalf("stale+status explicit scope: code=%d errs=%q", code, errs)
	}
}

// TestCommentSummaryStaleEmpty: no outdated comments yields zero counts and a
// stale header line, with an empty paths array in JSON.
func TestCommentSummaryStaleEmpty(t *testing.T) {
	r := newCLIRepo(t)
	r.seedComment(t, "still current")
	code, out, errs := r.run(t, "", "summary", "--stale", "--json")
	if code != 0 {
		t.Fatalf("stale empty: code=%d stderr=%q", code, errs)
	}
	var res cliSummary
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatal(err)
	}
	if !res.Stale || res.Counts.Total != 0 || res.Counts.Outdated != 0 || len(res.Paths) != 0 {
		t.Fatalf("stale empty json = %+v", res)
	}
	code, text, errs := r.run(t, "", "summary", "--stale")
	if code != 0 || !strings.Contains(text, "stale: 0 outdated") {
		t.Fatalf("stale empty text: code=%d errs=%q\n%s", code, errs, text)
	}
}

// TestCompletionSummaryAdvertisesStale: all three generated scripts list
// --stale in the comment summary flag words.
func TestCompletionSummaryAdvertisesStale(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish"} {
		code, out, errs := runCompletion(t, shell)
		if code != 0 || errs != "" {
			t.Fatalf("%s completion: code=%d stderr=%q", shell, code, errs)
		}
		found := false
		for _, line := range strings.Split(out, "\n") {
			isSummary := false
			switch shell {
			case "bash":
				isSummary = strings.Contains(line, `"summary":`) || strings.Contains(line, `"comment:summary"`)
			case "zsh":
				isSummary = strings.Contains(line, `"comment:summary"`) || strings.Contains(line, `\"${sub}\" == \"summary\"`)
			case "fish":
				isSummary = strings.Contains(line, "__fish_seen_subcommand_from summary")
			}
			if isSummary && strings.Contains(line, "--stale") {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("%s completion does not advertise --stale for comment summary", shell)
		}
	}
}
