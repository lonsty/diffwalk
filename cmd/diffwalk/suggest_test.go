package main

import (
	"strings"
	"testing"
)

func TestSuggestNearestBasics(t *testing.T) {
	cands := []string{"list", "export", "summary", "scopes", "review", "show"}
	if got := suggestNearest("lis", cands, 2); len(got) != 1 || got[0] != "list" {
		t.Fatalf("lis => %v, want [list]", got)
	}
	if got := suggestNearest("lsit", cands, 2); len(got) != 1 || got[0] != "list" {
		t.Fatalf("lsit (transposition) => %v, want [list]", got)
	}
	if got := suggestNearest("zzzzzz", cands, 2); len(got) != 0 {
		t.Fatalf("far input should not suggest: %v", got)
	}
	if got := suggestNearest("l", cands, 2); len(got) != 0 {
		t.Fatalf("single char should not suggest: %v", got)
	}
	if got := suggestNearest("list", cands, 2); len(got) != 0 {
		t.Fatalf("exact match should not suggest: %v", got)
	}
	// Case-insensitive and capped at the limit.
	got := suggestNearest("SUMMRY", cands, 1)
	if len(got) != 1 || got[0] != "summary" {
		t.Fatalf("SUMMRY => %v", got)
	}
}

func TestSuggestNotesAndFlags(t *testing.T) {
	if got := suggestNote("lis", []string{"list", "show"}); got != " (did you mean \"list\"?)" {
		t.Fatalf("suggestNote = %q", got)
	}
	if got := suggestNote("zzzz", []string{"list"}); got != "" {
		t.Fatalf("no close candidate note = %q, want empty", got)
	}
	if got := suggestFlagNote("jason", []string{"json", "jsonl", "sort"}); !strings.Contains(got, "--json") {
		t.Fatalf("suggestFlagNote = %q", got)
	}
	// Multiple candidates joined with " or ".
	note := suggestFlagNote("jsonx", []string{"json", "jsonl", "sort"})
	if !strings.Contains(note, " or ") {
		t.Fatalf("multi candidate note = %q", note)
	}
}

func TestUnknownSubcommandAndFlagSuggestions(t *testing.T) {
	nonRepo := t.TempDir()
	home := t.TempDir()
	t.Setenv("DIFFWALK_HOME", home)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	cases := []struct {
		run  func() (int, string, string)
		want []string
	}{
		{func() (int, string, string) {
			var o, e strings.Builder
			code := (&commentCLI{stdout: &o, stderr: &e, dir: nonRepo}).run([]string{"lis"})
			return code, o.String(), e.String()
		}, []string{"unknown subcommand \"lis\"", "did you mean \"list\"?"}},
		{func() (int, string, string) {
			var o, e strings.Builder
			code := (&commentCLI{stdout: &o, stderr: &e, dir: nonRepo}).run([]string{"list", "--jason"})
			return code, o.String(), e.String()
		}, []string{"unknown flag --jason", "did you mean --json"}},
		{func() (int, string, string) {
			var o, e strings.Builder
			code := (&markCLI{stdout: &o, stderr: &e, dir: nonRepo}).run([]string{"addd"})
			return code, o.String(), e.String()
		}, []string{"unknown subcommand \"addd\"", "did you mean \"add\"?"}},
		{func() (int, string, string) {
			var o, e strings.Builder
			code := (&bookmarkCLI{stdout: &o, stderr: &e, dir: nonRepo}).run([]string{"chekcs"})
			return code, o.String(), e.String()
		}, []string{"unknown subcommand \"chekcs\"", "did you mean \"checks\"?"}},
		{func() (int, string, string) {
			var o, e strings.Builder
			code := (&ignoreCLI{stdout: &o, stderr: &e, dir: nonRepo}).run([]string{"rulez"})
			return code, o.String(), e.String()
		}, []string{"unknown subcommand \"rulez\"", "did you mean \"rules\"?"}},
		{func() (int, string, string) {
			var o, e strings.Builder
			code := (&configCLI{stdout: &o, stderr: &e}).run([]string{"sho"})
			return code, o.String(), e.String()
		}, []string{"unknown subcommand \"sho\"", "did you mean \"show\"?"}},
		{func() (int, string, string) {
			code, out, errs := runHelp(t, "commnet")
			return code, out, errs
		}, []string{"unknown topic \"commnet\"", "did you mean \"comment\"?"}},
		{func() (int, string, string) {
			code, out, errs := runHelp(t, "comment", "lis")
			return code, out, errs
		}, []string{"unknown subcommand \"lis\"", "did you mean \"list\"?"}},
	}
	for _, tc := range cases {
		code, out, errs := tc.run()
		if code != 2 || out != "" {
			t.Fatalf("case %v: code=%d out=%q", tc.want, code, out)
		}
		for _, w := range tc.want {
			if !strings.Contains(errs, w) {
				t.Fatalf("stderr missing %q:\n%s", w, errs)
			}
		}
	}
	// A far-off name stays clean: no did-you-mean noise.
	var o, e strings.Builder
	if code := (&commentCLI{stdout: &o, stderr: &e, dir: nonRepo}).run([]string{"zzzzzzzz"}); code != 2 || strings.Contains(e.String(), "did you mean") {
		t.Fatalf("far subcommand suggestions = %q", e.String())
	}
}

// TestSuggestionReviewFixes guards the review findings: per-candidate
// threshold, case-different exact match, bool=value error, empty try list,
// completion help candidate, and valid help topics only.
func TestSuggestionReviewFixes(t *testing.T) {
	cands := []string{"scopes", "sessions", "add"}
	if got := suggestNearest("scop", cands, 2); len(got) == 0 || got[0] != "scopes" {
		t.Fatalf("scop should suggest scopes (candidate len >4 allows distance 2): %v", got)
	}
	if got := suggestNearest("addxy", cands, 2); len(got) != 0 {
		// distance 2 to a 3-char candidate is over the <=1 threshold
		t.Fatalf("addxy should not suggest add: %v", got)
	}
	if got := suggestNearest("JSON", []string{"json", "jsonl"}, 2); len(got) == 0 || got[0] != "json" {
		t.Fatalf("JSON should suggest canonical json: %v", got)
	}
	nonRepo := t.TempDir()
	t.Setenv("DIFFWALK_HOME", t.TempDir())
	var o, e strings.Builder
	if code := (&commentCLI{stdout: &o, stderr: &e, dir: nonRepo}).run([]string{"list", "--json=true"}); code != 2 || !strings.Contains(e.String(), "does not take a value") {
		t.Fatalf("--json=true: code=%d stderr=%q", code, e.String())
	}
	if code, _, errs := runHelp(t, "doctor", "bogus"); code != 2 || strings.Contains(errs, "(try: )") {
		t.Fatalf("empty try list: code=%d stderr=%q", code, errs)
	}
	// help topics only suggest valid top-level topics (group names + keys/help/version)
	for _, g := range []string{"comment", "mark", "bookmark", "ignore", "stats", "config", "doctor", "completion", "keys"} {
		if got := suggestNearest(g, helpTopicCandidates(), 2); len(got) != 0 {
			t.Fatalf("valid topic %q suggested for itself: %v", g, got)
		}
	}
	if code, _, errs := runHelp(t, "lis"); code != 2 || strings.Contains(errs, "did you mean") {
		t.Fatalf("help lis should not suggest a subcommand as a top-level topic: %q", errs)
	}
	e.Reset()
	if code := (&completionCLI{stdout: &o, stderr: &e}).run([]string{"hel"}); code != 2 || !strings.Contains(e.String(), "help") {
		t.Fatalf("completion hel suggestion: code=%d stderr=%q", code, e.String())
	}
}
